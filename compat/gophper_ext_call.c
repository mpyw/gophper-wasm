/* GOPHPER: calls from PHP to Go, and Go's requests back. See gophper_ext.h.
 *
 * The host never calls into the guest. fn_call starts the Go function and
 * returns its first message: its result, an exception, or a request to run
 * something in PHP. The guest serves a request and passes the reply to
 * fn_resume, which returns the next message. */
#include "gophper_ext.h"
#include "zend_exceptions.h"
#include "zend_constants.h"
#include "zend_closures.h"
#include "zend_interfaces.h"

/* Where a zend_internal_function keeps its gophper_func. */
int gophper_func_slot;

/* Names each call, for fn_resume. Fibers can end calls in any order. */
static int32_t last_call;

/* Defaults that are constant expressions, by their zend_arg_info. An enum
 * case is an object of the request, so they last one request. */
static HashTable *default_cache;

/* The callback that ran last called exit(), or its fiber was freed while it
 * was suspended in there, which PHP does with an exception much like exit()'s.
 * converse takes it for its call, and it goes on once that Go function has
 * returned, whatever it returns. */
static gophper_exit exit_pending;

/* How much memory PHP uses when Go next looks for values it can give back. */
static size_t collect_at;

void gophper_call_rshutdown(void)
{
	/* A fatal error may have left them so. */
	exit_pending = GOPHPER_NO_EXIT;
}

void gophper_call_deactivate(void)
{
	gophper_call_rshutdown();
	default_cache = NULL;
	collect_at = 0;
}

/* gophper_default evaluates the default of parameter i. */
zend_result gophper_default(zval *out, const zend_function *f, uint32_t i)
{
	const zend_arg_info *info = &f->internal_function.arg_info[i];
	zend_ulong key = (zend_ulong) (uintptr_t) info;
	zval *cached = default_cache ? zend_hash_index_find(default_cache, key) : NULL;
	if (cached) {
		ZVAL_COPY(out, cached);
		return SUCCESS;
	}
	if (zend_get_default_from_internal_arg_info(out, info) == FAILURE) {
		if (!EG(exception)) {
			zend_throw_error(NULL, "Bad default value of $%s", ZSTR_VAL(info->name));
		}
		return FAILURE;
	}
	if (Z_TYPE_P(out) != IS_CONSTANT_AST) {
		return SUCCESS;
	}
	if (zval_update_constant_ex(out, f->common.scope) == FAILURE) {
		zval_ptr_dtor_nogc(out);
		ZVAL_UNDEF(out);
		return FAILURE;
	}
	if (!default_cache) {
		ALLOC_HASHTABLE(default_cache);
		zend_hash_init(default_cache, 8, NULL, ZVAL_PTR_DTOR, 0);
	}
	Z_TRY_ADDREF_P(out);
	zend_hash_index_add_new(default_cache, key, out);
	return SUCCESS;
}

/* gophper_check_args applies the rules of a function written in PHP, except
 * that extra arguments are an error, as for any internal function. */
static bool check_args(zend_execute_data *execute_data)
{
	const zend_function *f = EX(func);
	uint32_t argc = ZEND_NUM_ARGS(), max = f->common.num_args;
	bool variadic = (f->common.fn_flags & ZEND_ACC_VARIADIC) != 0;
	if (argc < f->common.required_num_args) {
		zend_missing_arg_error(execute_data);
		return false;
	}
	if (argc > max && !variadic) {
		zend_wrong_parameters_count_error(f->common.required_num_args, max);
		return false;
	}
	if (ZEND_CALL_INFO(execute_data) & ZEND_CALL_HAS_EXTRA_NAMED_PARAMS) {
		zend_unexpected_extra_named_error();
		return false;
	}
	for (uint32_t i = 0; i < argc; i++) {
		const zend_arg_info *info = &f->internal_function.arg_info[MIN(i, max)];
		zval *arg = ZEND_CALL_ARG(execute_data, i + 1);
		if (!ZEND_TYPE_IS_SET(info->type)) {
			continue;
		}
		bool ok = zend_check_type_ex(&info->type, arg, false, false);
		if (EG(exception)) {
			return false;
		}
		if (!ok) {
			zend_verify_arg_error(f, info, i + 1, arg);
			return false;
		}
	}
	return true;
}

/* encode_callable sends a Closure, so that a private method, or a name such
 * as "parent::f", still works when Go calls it later. */
static bool encode_callable(smart_str *s, zval *arg)
{
	ZVAL_DEREF(arg);
	if (Z_TYPE_P(arg) != IS_STRING && Z_TYPE_P(arg) != IS_ARRAY) {
		return gophper_encode(s, arg);
	}
	zval closure;
	ZVAL_UNDEF(&closure);
	zend_call_method_with_1_params(NULL, zend_ce_closure, NULL, "fromcallable", &closure, arg);
	bool ok = !EG(exception) && gophper_encode(s, &closure);
	zval_ptr_dtor(&closure);
	return ok;
}

static bool encode_args(smart_str *s, zend_execute_data *execute_data, const gophper_func *def)
{
	const zend_function *f = EX(func);
	if (def->flags & GOPHPER_FN_METHOD) {
		/* The number of a class with a Go value is enough. The call keeps
		 * $this alive, so Go need not hold it. */
		uint64_t handle;
		if (gophper_go_handle(Z_OBJ_P(ZEND_THIS), &handle)) {
			smart_str_appendc(s, 'g');
			gophper_put_u64(s, handle);
			gophper_put_u64(s, 0);
			gophper_put_str(s, "", 0);
			smart_str_appendc(s, 0);
		} else if (!gophper_encode(s, ZEND_THIS)) {
			return false;
		}
	} else if (def->flags & GOPHPER_FN_CLOSURE) {
		uint64_t handle = 0;
		gophper_go_handle(Z_OBJ_P(ZEND_THIS), &handle);
		gophper_put_u64(s, handle);
	}
	uint32_t argc = ZEND_NUM_ARGS(), total = MAX(argc, f->common.num_args);
	gophper_put_u32(s, total);
	for (uint32_t i = 0; i < total; i++) {
		const gophper_arg *arg = &def->args[MIN(i, def->argc - 1)];
		if (arg->flags & GOPHPER_ARG_OUT) {
			smart_str_appendc(s, 'N');
			continue;
		}
		if (i < argc) {
			zval *val = ZEND_CALL_ARG(execute_data, i + 1);
			if (!((arg->flags & GOPHPER_ARG_CALLABLE) ? encode_callable(s, val) : gophper_encode(s, val))) {
				return false;
			}
			continue;
		}
		zval def_value;
		if (gophper_default(&def_value, f, i) == FAILURE) {
			return false;
		}
		bool ok = gophper_encode(s, &def_value);
		zval_ptr_dtor(&def_value);
		if (!ok) {
			return false;
		}
	}
	return true;
}

/* throw_message throws what Go returned: a PHP exception as it was ('X'),
 * a message with a class ('x'), or a Go error that is a class ('y'). */
static void throw_message(uint8_t kind, gophper_reader *r)
{
	zval ex, prev;
	ZVAL_UNDEF(&ex);
	if (kind == 'X') {
		if (gophper_decode(r, &ex)) {
			zend_throw_exception_object(&ex);
		}
		return;
	}
	uint32_t class_len = 0, len;
	const char *class = "";
	if (kind == 'x') {
		class = gophper_read_str(r, &class_len);
	} else if (!gophper_decode(r, &ex)) {
		return;
	}
	const char *msg = gophper_read_str(r, &len);
	if (!gophper_decode(r, &prev)) {
		zval_ptr_dtor(&ex);
		return;
	}
	if (kind == 'x') {
		zend_string *name = zend_string_init(class, class_len, 0);
		zend_class_entry *ce = zend_lookup_class(name);
		zend_string_release(name);
		if (EG(exception)) {
			zval_ptr_dtor(&prev);
			return;
		}
		if (!ce || !instanceof_function(ce, zend_ce_throwable) || (ce->ce_flags & ZEND_ACC_UNINSTANTIABLE)) {
			zend_throw_error(NULL, "Go threw \"%s\", which is not a class of exceptions: %s", class, msg);
			zval_ptr_dtor(&prev);
			return;
		}
		object_init_ex(&ex, ce);
	}
	if (Z_TYPE(ex) != IS_OBJECT || !instanceof_function(Z_OBJCE(ex), zend_ce_throwable)) {
		zval_ptr_dtor(&ex);
		zval_ptr_dtor(&prev);
		zend_throw_error(NULL, "Bad exception from a Go function");
		return;
	}
	zval message;
	ZVAL_STRINGL(&message, msg, len);
	zend_class_entry *base = instanceof_function(Z_OBJCE(ex), zend_ce_exception) ? zend_ce_exception : zend_ce_error;
	zend_update_property_ex(base, Z_OBJ(ex), ZSTR_KNOWN(ZEND_STR_MESSAGE), &message);
	zval_ptr_dtor(&message);
	if (Z_TYPE(prev) == IS_OBJECT) {
		zend_exception_set_previous(Z_OBJ(ex), Z_OBJ(prev));
	}
	zend_throw_exception_object(&ex);
}

static void throw_ready(zend_execute_data *execute_data)
{
	zend_throw_error(NULL, "%s::%s() was called on an object that is ready already",
		ZSTR_VAL(EX(func)->common.scope->name), ZSTR_VAL(EX(func)->common.function_name));
}

/* can_bind reports whether a constructor makes the Go value that $this
 * needs. PHP code can call the one of a grandparent, which makes another. */
static bool can_bind(zend_execute_data *execute_data)
{
	zend_class_entry *scope = EX(func)->common.scope, *ce = Z_OBJCE_P(ZEND_THIS);
	if (gophper_go_handle(Z_OBJ_P(ZEND_THIS), NULL)) {
		throw_ready(execute_data);
		return false;
	}
	while (ce && !gophper_class_of(ce)) {
		ce = ce->parent;
	}
	if (ce && ce != scope) {
		zend_throw_error(NULL, "%s::%s() cannot make an object of class %s, because it is a %s in Go",
			ZSTR_VAL(scope->name), ZSTR_VAL(EX(func)->common.function_name), ZSTR_VAL(Z_OBJCE_P(ZEND_THIS)->name), ZSTR_VAL(ce->name));
		return false;
	}
	return true;
}

/* bind_result makes $this stand for the Go value that a constructor
 * returned. An exception also gets its message. */
static void bind_result(zend_execute_data *execute_data, gophper_reader *r)
{
	zval val;
	if (!gophper_decode(r, &val)) {
		return;
	}
	zval *handle = &val, *msg = NULL;
	if (Z_TYPE(val) == IS_ARRAY) {
		msg = zend_hash_index_find(Z_ARRVAL(val), 1);
		handle = zend_hash_index_find(Z_ARRVAL(val), 0);
	}
	bool bound = gophper_bind(Z_OBJ_P(ZEND_THIS), (uint64_t) Z_LVAL_P(handle));
	if (!bound) {
		/* The Go function called PHP, which called the constructor. */
		throw_ready(execute_data);
	} else if (msg) {
		zend_class_entry *base = instanceof_function(Z_OBJCE_P(ZEND_THIS), zend_ce_exception) ? zend_ce_exception : zend_ce_error;
		zend_update_property_ex(base, Z_OBJ_P(ZEND_THIS), ZSTR_KNOWN(ZEND_STR_MESSAGE), msg);
	}
	zval_ptr_dtor(&val);
}

/* finish takes the last message of a call. */
static void finish(zend_execute_data *execute_data, const gophper_func *def, zval *return_value, uint8_t kind, gophper_reader *r)
{
	if (kind != 'r') {
		throw_message(kind, r);
		return;
	}
	const zend_function *f = EX(func);
	/* Everything is read before anything is assigned. A destructor of the old
	 * value may call Go, which then forgets what this message names. */
	uint32_t refs = gophper_read_u32(r), got = 0;
	struct ref { uint32_t arg; zval val; } *list = refs ? safe_emalloc(refs, sizeof *list, 0) : NULL;
	for (; got < refs; got++) {
		list[got].arg = gophper_read_u32(r);
		if (!gophper_decode(r, &list[got].val)) {
			break;
		}
	}
	if (got == refs) {
		if (def->flags & GOPHPER_FN_BINDS) {
			bind_result(execute_data, r);
		} else {
			gophper_decode(r, return_value);
		}
	}
	for (uint32_t i = 0; i < got; i++) {
		uint32_t n = list[i].arg;
		zval *arg = n < ZEND_NUM_ARGS() ? ZEND_CALL_ARG(execute_data, n + 1) : NULL;
		if (!EG(exception) && arg && Z_ISREF_P(arg)) {
			zend_try_assign_typed_ref_zval(Z_REF_P(arg), &list[i].val);
		} else {
			zval_ptr_dtor(&list[i].val);
		}
	}
	if (list) {
		efree(list);
	}
	if (EG(exception) || (def->flags & GOPHPER_FN_BINDS)) {
		return;
	}
	if (!(f->common.fn_flags & ZEND_ACC_HAS_RETURN_TYPE)) {
		return;
	}
	/* The optimizer trusts the declared type, so a wrong value must not
	 * leave here. */
	const zend_arg_info *ret = f->internal_function.arg_info - 1;
	bool ok = ZEND_TYPE_CONTAINS_CODE(ret->type, IS_VOID)
		? Z_TYPE_P(return_value) == IS_NULL
		: zend_check_type_ex(&ret->type, return_value, true, true);
	if (!ok && !EG(exception)) {
		zend_verify_return_error(f, return_value);
	}
}

/* give_back lets go of the values in a list: those that Go is done with. For
 * a message, it runs after the rest, which may name them. */
static void give_back(const char *list)
{
	gophper_reader r = {list, list + sizeof(uint32_t), false};
	uint32_t n = gophper_read_u32(&r);
	r.end += (size_t) n * (sizeof(uint64_t) + sizeof(uint32_t));
	while (n-- > 0) {
		uint64_t handle = gophper_read_u64(&r);
		gophper_release(handle, gophper_read_u32(&r));
	}
}

#define COLLECT_FIRST (8 << 20)
#define COLLECT_STEP (1 << 20)

/* collect asks Go for the values that it is done with. Only Go's garbage
 * collector knows, and it does not see how much memory they take here. So
 * PHP asks when it has grown to twice the size, or halfway to its limit. */
static void collect(void)
{
	size_t used = zend_memory_usage(false), limit = PG(memory_limit) > 0 ? (size_t) PG(memory_limit) : SIZE_MAX;
	if (!collect_at) {
		collect_at = MIN(COLLECT_FIRST, limit / 2);
	}
	if (used < collect_at || !gophper_holding()) {
		return;
	}
	int32_t len = host_fn_collect();
	char *list = femalloc((size_t) len, true);
	if (!list) {
		char none;
		host_fn_take(&none, 0);
		gophper_oom();
		return;
	}
	host_fn_take(list, len);
	give_back(list);
	efree(list);
	used = zend_memory_usage(false);
	size_t room = limit > used ? (limit - used) / 2 : 0;
	collect_at = used + MAX(COLLECT_STEP, MIN(MAX(used, COLLECT_FIRST), room));
}

/* converse runs a call to its end, serving what the Go function asks. n is
 * what fn_call returned: the length of the last message, or for a request,
 * -1 minus its length. The caller frees the last message.
 *
 * A bailout must not leave the Go function waiting. It gets 'E' for this
 * request and any more, and the bailout goes on once it has returned. */
static char *converse(int32_t first, int32_t call, gophper_reader *out, uint8_t *out_kind, gophper_exit *out_exiting)
{
	volatile int32_t n = first;
	volatile gophper_exit exiting = GOPHPER_NO_EXIT;
	volatile bool bail = false;
	char *volatile last = NULL;
	gophper_reader r = {0};
	uint8_t kind = 0;
	zend_try {
		for (;;) {
			bool request = n < 0;
			int32_t len = request ? -1 - n : n;
			char *buf = femalloc((size_t) len + 1, true);
			if (!buf) {
				/* An empty message takes its place, and PHP ends. */
				char none;
				host_fn_take(&none, 0);
				gophper_oom();
				if (request) {
					zend_clear_exception();
					exiting = GOPHPER_EXIT;
					n = host_fn_resume(call, "E", 1);
					continue;
				}
				kind = 'r';
				last = ecalloc(1, 1 + sizeof(uint32_t));
				last[0] = 'r';
				r = (gophper_reader) {last, last, true};
				break;
			}
			host_fn_take(buf, len);
			buf[len] = '\0';
			r = (gophper_reader) {buf, buf + len, false};
			kind = gophper_read_u8(&r);
			for (uint32_t i = gophper_read_u32(&r); i > 0 && !r.bad; i--) {
				gophper_read_u64(&r); /* for give_back */
				gophper_read_u32(&r);
			}
			if (!request) {
				last = buf;
				break;
			}
			smart_str reply = {0};
			gophper_serve(&r, &reply);
			if (exit_pending) {
				/* Destructors may call Go before this call is over. */
				exiting = exit_pending;
				exit_pending = GOPHPER_NO_EXIT;
			}
			give_back(buf + 1);
			efree(buf);
			collect();
			n = host_fn_resume(call, ZSTR_VAL(reply.s), (int32_t) ZSTR_LEN(reply.s));
			smart_str_free(&reply);
		}
	} zend_catch {
		bail = true;
	} zend_end_try();
	if (bail) {
		while (n < 0) {
			n = host_fn_resume(call, "E", 1);
		}
		zend_bailout();
	}
	*out = r;
	*out_kind = kind;
	*out_exiting = exiting;
	return last;
}

void gophper_exit_later(bool graceful)
{
	exit_pending = graceful ? GOPHPER_GRACEFUL_EXIT : GOPHPER_EXIT;
}

static void leave(gophper_exit exiting)
{
	if (exiting) {
		if (EG(exception)) {
			zend_clear_exception();
		}
		if (exiting == GOPHPER_GRACEFUL_EXIT) {
			zend_throw_graceful_exit();
		} else {
			zend_throw_unwind_exit();
		}
	}
}

/* PHP frees a stream or an iterator while an exception unwinds the stack. The
 * exception waits meanwhile, as it does for a destructor. */
static zend_object *suspend_exception(const zend_op **opline)
{
	zend_object *ex = EG(exception);
	zend_execute_data *ed = EG(current_execute_data);
	*opline = NULL;
	if (!ex) {
		return NULL;
	}
	if (ed) {
		if (ed->func && ZEND_USER_CODE(ed->func->common.type)) {
			zend_rethrow_exception(ed);
		}
		ed->opline = EG(opline_before_exception);
		*opline = EG(opline_before_exception);
	}
	EG(exception) = NULL;
	return ex;
}

static void resume_exception(zend_object *ex, const zend_op *opline)
{
	if (!ex) {
		return;
	}
	if (EG(current_execute_data)) {
		EG(current_execute_data)->opline = EG(exception_op);
		EG(opline_before_exception) = opline;
	}
	if (EG(exception)) {
		zend_exception_set_previous(EG(exception), ex);
	} else {
		EG(exception) = ex;
	}
}

bool gophper_host_call(int32_t id, smart_str *s, zval *out)
{
	const zend_op *opline;
	zend_object *waiting = suspend_exception(&opline);
	int32_t call = ++last_call;
	int32_t n = host_fn_call(id, call, s->s ? ZSTR_VAL(s->s) : "", s->s ? (int32_t) ZSTR_LEN(s->s) : 0);
	smart_str_free(s);
	gophper_reader r;
	uint8_t kind;
	gophper_exit exiting;
	char *buf = converse(n, call, &r, &kind, &exiting);
	ZVAL_NULL(out);
	if (kind == 'r') {
		gophper_read_u32(&r);
		gophper_decode(&r, out);
	} else {
		throw_message(kind, &r);
	}
	give_back(buf + 1);
	efree(buf);
	leave(exiting);
	bool ok = !EG(exception);
	resume_exception(waiting, opline);
	return ok;
}

ZEND_FUNCTION(gophper_call)
{
	const gophper_func *def = EX(func)->internal_function.reserved[gophper_func_slot];
	collect();
	if (EG(exception) || !check_args(execute_data)) {
		RETURN_THROWS();
	}
	if ((def->flags & GOPHPER_FN_BINDS) && !can_bind(execute_data)) {
		RETURN_THROWS();
	}
	smart_str s = {0};
	uint32_t begin = gophper_hold_begin();
	if (!encode_args(&s, execute_data, def)) {
		smart_str_free(&s);
		gophper_hold_undo(begin);
		RETURN_THROWS();
	}
	gophper_hold_commit(begin);
	int32_t call = ++last_call;
	int32_t n = host_fn_call((int32_t) def->id, call, ZSTR_VAL(s.s), (int32_t) ZSTR_LEN(s.s));
	smart_str_free(&s);

	gophper_reader r;
	uint8_t kind;
	gophper_exit exiting;
	char *buf = converse(n, call, &r, &kind, &exiting);
	finish(execute_data, def, return_value, kind, &r);
	give_back(buf + 1);
	efree(buf);
	leave(exiting);
	if (EG(exception)) {
		zval_ptr_dtor(return_value);
		ZVAL_NULL(return_value);
	}
}
