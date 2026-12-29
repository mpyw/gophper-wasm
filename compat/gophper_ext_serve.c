/* GOPHPER: what a Go function asks of PHP. See gophper_ext.h.
 *
 * A request is an operation, and its operands. The reply is 'R' and the
 * result, 'X' and an exception (its class, its message, the object, and its
 * Go value or null), or 'E' once PHP is ending. */
#include "gophper_ext.h"
#include "zend_exceptions.h"
#include "zend_interfaces.h"
#include "zend_iterators.h"
#include "php_streams.h"

/* Iterators that Go is reading, by number. */
static HashTable *iterators;
static uint32_t iterator_next;

typedef struct {
	zend_object_iterator *it;
	bool started;
} reading;

static void reading_dtor(zval *zv)
{
	reading *g = Z_PTR_P(zv);
	zend_iterator_dtor(g->it);
	efree(g);
}

void gophper_serve_rshutdown(void)
{
	if (iterators) {
		HashTable *old = iterators;
		iterators = NULL;
		zend_try {
			zend_hash_destroy(old);
			FREE_HASHTABLE(old);
		} zend_end_try();
	}
}

void gophper_serve_deactivate(void)
{
	iterators = NULL;
}

/* read_args reads a count and the values. */
static zval *read_args(gophper_reader *r, uint32_t *argc)
{
	uint32_t n = gophper_read_u32(r);
	*argc = 0;
	if (r->bad || n > (size_t) (r->end - r->p)) {
		r->bad = true;
		return NULL;
	}
	zval *args = safe_emalloc(n, sizeof *args, 1);
	for (; *argc < n; ++*argc) {
		if (!gophper_decode(r, &args[*argc])) {
			break;
		}
	}
	return args;
}

static void free_args(zval *args, uint32_t argc)
{
	for (uint32_t i = 0; i < argc; i++) {
		zval_ptr_dtor(&args[i]);
	}
	if (args) {
		efree(args);
	}
}

/* call_value calls fn, from outside any class: the method that called the Go
 * function does not lend its access. type is what the result must be, by the
 * rules of a function written in PHP. */
static void call_value(zval *fn, uint32_t argc, zval *args, const char *type, zval *out)
{
	zend_fcall_info_cache fcc;
	char *error = NULL;
	if (!zend_is_callable_at_frame(fn, NULL, NULL, 0, &fcc, &error)) {
		if (Z_TYPE_P(fn) == IS_STRING) {
			zend_throw_error(NULL, "Call to undefined function %s()", Z_STRVAL_P(fn));
		} else {
			zend_throw_error(NULL, "Go called a value that is not callable: %s", error ? error : "");
		}
	} else {
		zend_fcall_info fci = {0};
		fci.size = sizeof fci;
		ZVAL_COPY_VALUE(&fci.function_name, fn);
		fci.retval = out;
		fci.params = args;
		fci.param_count = argc;
		zend_call_function(&fci, &fcc);
	}
	if (error) {
		efree(error);
	}
	if (EG(exception)) {
		return;
	}
	if (Z_ISREF_P(out)) {
		zend_unwrap_reference(out);
	}
	if (*type) {
		zend_type want = gophper_type(type);
		if (!zend_check_type_ex(&want, out, true, false) && !EG(exception)) {
			zend_string *name = zend_type_to_string(want);
			zend_type_error("The callback must return %s, %s returned", ZSTR_VAL(name), zend_zval_value_name(out));
			zend_string_release(name);
		}
	}
}

static void call_function(gophper_reader *r, zval *out)
{
	zval fn;
	if (!gophper_decode(r, &fn)) {
		return;
	}
	const char *type = gophper_read_str(r, NULL);
	uint32_t argc;
	zval *args = read_args(r, &argc);
	if (!EG(exception)) {
		call_value(&fn, argc, args, type, out);
	}
	free_args(args, argc);
	zval_ptr_dtor(&fn);
}

/* call_magic calls __call, if a call from outside the class would. PHP's own
 * lookup sees a private method when a method of the class called Go. */
static bool call_magic(zend_object *obj, const char *name, uint32_t len, uint32_t argc, zval *args, zval *out)
{
	zend_function *f = zend_hash_str_find_ptr_lc(&obj->ce->function_table, name, len);
	if (!obj->ce->__call || (f && (f->common.fn_flags & ZEND_ACC_PUBLIC))) {
		return false;
	}
	zval params[2];
	ZVAL_STRINGL(&params[0], name, len);
	array_init_size(&params[1], argc);
	for (uint32_t i = 0; i < argc; i++) {
		Z_TRY_ADDREF(args[i]);
		add_next_index_zval(&params[1], &args[i]);
	}
	zend_call_known_instance_method(obj->ce->__call, obj, out, 2, params);
	if (!EG(exception) && Z_ISREF_P(out)) {
		zend_unwrap_reference(out);
	}
	zval_ptr_dtor(&params[0]);
	zval_ptr_dtor(&params[1]);
	return true;
}

static void call_method(gophper_reader *r, zval *obj, zval *out)
{
	uint32_t len, argc;
	const char *name = gophper_read_str(r, &len);
	zval *args = read_args(r, &argc);
	if (!EG(exception) && !call_magic(Z_OBJ_P(obj), name, len, argc, args, out)) {
		zval fn;
		array_init_size(&fn, 2);
		Z_ADDREF_P(obj);
		add_next_index_zval(&fn, obj);
		add_next_index_stringl(&fn, name, len);
		if (!zend_is_callable_at_frame(&fn, NULL, NULL, 0, NULL, NULL)) {
			zend_throw_error(NULL, "Call to undefined method %s::%s()", ZSTR_VAL(Z_OBJCE_P(obj)->name), name);
		} else {
			call_value(&fn, argc, args, "", out);
		}
		zval_ptr_dtor(&fn);
	}
	free_args(args, argc);
}

static void make_object(gophper_reader *r, zval *out)
{
	uint32_t len, argc;
	const char *class = gophper_read_str(r, &len);
	zval *args = read_args(r, &argc);
	zend_string *name = zend_string_init(class, len, 0);
	zend_class_entry *ce = EG(exception) ? NULL : zend_lookup_class(name);
	if (!ce) {
		if (!EG(exception)) {
			zend_throw_error(NULL, "Class \"%s\" not found", class);
		}
	} else if (object_init_ex(out, ce) == SUCCESS) {
		const zend_class_entry *scope = EG(fake_scope);
		EG(fake_scope) = gophper_closure_ce;
		zend_function *ctor = Z_OBJ_HT_P(out)->get_constructor(Z_OBJ_P(out));
		EG(fake_scope) = scope;
		if (ctor) {
			zend_call_known_function(ctor, Z_OBJ_P(out), ce, NULL, argc, args, NULL);
		} else if (argc > 0 && !EG(exception)) {
			zend_throw_error(NULL, "Class %s has no constructor to pass arguments to", class);
		}
		if (EG(exception)) {
			zend_object_store_ctor_failed(Z_OBJ_P(out));
		}
	}
	zend_string_release(name);
	free_args(args, argc);
}

static void property(gophper_reader *r, zval *obj, bool set, zval *out)
{
	uint32_t len;
	const char *name = gophper_read_str(r, &len);
	zend_string *key = zend_string_init(name, len, 0);
	/* From outside, as call_value does. This class has no properties and no
	 * relatives, so it sees what is public. */
	const zend_class_entry *scope = EG(fake_scope);
	if (set) {
		zval val;
		if (gophper_decode(r, &val)) {
			EG(fake_scope) = gophper_closure_ce;
			Z_OBJ_HT_P(obj)->write_property(Z_OBJ_P(obj), key, &val, NULL);
			EG(fake_scope) = scope;
			zval_ptr_dtor(&val);
		}
	} else {
		zval rv;
		ZVAL_UNDEF(&rv);
		EG(fake_scope) = gophper_closure_ce;
		zval *val = Z_OBJ_HT_P(obj)->read_property(Z_OBJ_P(obj), key, BP_VAR_R, NULL, &rv);
		EG(fake_scope) = scope;
		if (!EG(exception)) {
			ZVAL_COPY_DEREF(out, val);
		}
		if (val == &rv) {
			zval_ptr_dtor(&rv);
		}
	}
	zend_string_release(key);
}

static void iter_open(zval *obj, zval *out)
{
	zend_class_entry *ce = Z_OBJCE_P(obj);
	zend_object_iterator *it = ce->get_iterator ? ce->get_iterator(ce, obj, 0) : NULL;
	if (EG(exception)) {
		if (it) {
			zend_iterator_dtor(it);
		}
		return;
	}
	if (!it) {
		zend_throw_error(NULL, "An object of class %s cannot be iterated", ZSTR_VAL(ce->name));
		return;
	}
	if (!iterators) {
		ALLOC_HASHTABLE(iterators);
		zend_hash_init(iterators, 8, NULL, reading_dtor, 0);
	}
	reading *g = emalloc(sizeof *g);
	g->it = it;
	g->started = false;
	zend_hash_index_add_new_ptr(iterators, ++iterator_next, g);
	ZVAL_LONG(out, iterator_next);
}

/* iter_next gives [key, value], or null at the end. */
static void iter_next(uint32_t id, zval *out)
{
	reading *g = iterators ? zend_hash_index_find_ptr(iterators, id) : NULL;
	ZVAL_NULL(out);
	if (!g) {
		return;
	}
	zend_object_iterator *it = g->it;
	if (!g->started) {
		g->started = true;
		it->index = 0;
		if (it->funcs->rewind) {
			it->funcs->rewind(it);
		}
	} else {
		it->index++;
		it->funcs->move_forward(it);
	}
	if (EG(exception) || it->funcs->valid(it) != SUCCESS || EG(exception)) {
		return;
	}
	zval *val = it->funcs->get_current_data(it), key;
	if (EG(exception) || !val) {
		return;
	}
	if (it->funcs->get_current_key) {
		ZVAL_UNDEF(&key);
		it->funcs->get_current_key(it, &key);
		if (EG(exception)) {
			zval_ptr_dtor(&key);
			return;
		}
	} else {
		ZVAL_LONG(&key, it->index);
	}
	array_init_size(out, 2);
	add_next_index_zval(out, &key);
	ZVAL_DEREF(val);
	Z_TRY_ADDREF_P(val);
	add_next_index_zval(out, val);
}

static void stream_op(gophper_reader *r, uint8_t op, zval *res, zval *out)
{
	php_stream *stream = Z_TYPE_P(res) == IS_RESOURCE ? zend_fetch_resource2_ex(res, NULL, php_file_le_stream(), php_file_le_pstream()) : NULL;
	if (!stream) {
		if (op != 'l') {
			zend_throw_error(NULL, "The stream is closed");
		}
		return;
	}
	switch (op) {
	case 'r': {
		uint32_t n = gophper_read_u32(r); /* 1 MiB at most */
		zend_string *s = zend_string_alloc(n, 0);
		ssize_t got = php_stream_read(stream, ZSTR_VAL(s), n);
		if (got > 0) {
			ZSTR_LEN(s) = (size_t) got;
			ZSTR_VAL(s)[got] = '\0';
			ZVAL_STR(out, s);
			return;
		}
		zend_string_release(s);
		/* null is the end, and false a failure. */
		ZVAL_BOOL(out, false);
		if (got == 0) {
			ZVAL_NULL(out);
			if (!php_stream_eof(stream)) {
				ZVAL_EMPTY_STRING(out);
			}
		}
		return;
	}
	case 'w': {
		uint32_t len;
		const char *p = gophper_read_str(r, &len);
		ZVAL_LONG(out, php_stream_write(stream, p, len));
		return;
	}
	case 'k': {
		zend_off_t offset = (zend_off_t) gophper_read_u64(r);
		int whence = (int) gophper_read_u32(r);
		/* A float, exact up to 2**53. */
		ZVAL_DOUBLE(out, php_stream_seek(stream, offset, whence) == 0 ? (double) php_stream_tell(stream) : -1.0);
		return;
	}
	case 'l':
		if (stream->flags & PHP_STREAM_FLAG_NO_FCLOSE) {
			zend_throw_error(NULL, "The stream is in use, and cannot be closed now");
			return;
		}
		php_stream_close(stream);
	}
}

static void serve(gophper_reader *r, uint8_t op, zval *out)
{
	zval target;
	switch (op) {
	case 'f':
		call_function(r, out);
		return;
	case 'N':
		make_object(r, out);
		return;
	case 'n':
		iter_next(gophper_read_u32(r), out);
		return;
	case 'x':
		if (iterators) {
			zend_hash_index_del(iterators, gophper_read_u32(r));
		}
		return;
	}
	if (!gophper_decode(r, &target)) {
		return;
	}
	switch (op) {
	case 'm':
		call_method(r, &target, out);
		break;
	case 'G':
	case 'P':
		property(r, &target, op == 'P', out);
		break;
	case 'i':
		iter_open(&target, out);
		break;
	default:
		stream_op(r, op, &target, out);
	}
	zval_ptr_dtor(&target);
}

void gophper_serve(gophper_reader *r, smart_str *reply)
{
	zval out;
	ZVAL_NULL(&out);
	serve(r, gophper_read_u8(r), &out);
	uint32_t begin = gophper_hold_begin();
	if (!EG(exception)) {
		smart_str_appendc(reply, 'R');
		if (gophper_encode(reply, &out)) {
			gophper_hold_commit(begin);
			zval_ptr_dtor(&out);
			return;
		}
		gophper_hold_undo(begin);
	}
	zval_ptr_dtor(&out);
	smart_str_free(reply);
	zend_object *ex = EG(exception);
	if (zend_is_unwind_exit(ex) || zend_is_graceful_exit(ex)) {
		bool graceful = zend_is_graceful_exit(ex);
		zend_clear_exception();
		gophper_exit_later(graceful);
		smart_str_appendc(reply, 'E');
		return;
	}
	/* Out of the way while Go runs. Go may return it, and then it is thrown
	 * again, as the same object. */
	zval val, rv;
	ZVAL_OBJ_COPY(&val, ex);
	zend_clear_exception();
	zend_class_entry *base = instanceof_function(ex->ce, zend_ce_exception) ? zend_ce_exception : zend_ce_error;
	zend_string *msg = zval_get_string(zend_read_property_ex(base, ex, ZSTR_KNOWN(ZEND_STR_MESSAGE), 1, &rv));
	smart_str_appendc(reply, 'X');
	gophper_put_str(reply, ZSTR_VAL(ex->ce->name), ZSTR_LEN(ex->ce->name));
	gophper_put_str(reply, ZSTR_VAL(msg), ZSTR_LEN(msg));
	/* The object itself, and the Go value if it stands for one. */
	gophper_encode_held(reply, &val);
	gophper_hold_commit(begin);
	uint64_t handle;
	if (gophper_go_handle(ex, &handle)) {
		smart_str_appendc(reply, 'g');
		gophper_put_u64(reply, handle);
	} else {
		smart_str_appendc(reply, 'N');
	}
	zend_string_release(msg);
	zval_ptr_dtor(&val);
}
