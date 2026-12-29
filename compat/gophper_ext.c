/* GOPHPER: PHP extensions written in Go. See gophper_ext.h.
 *
 * At startup, patches/0010 calls gophper_ext_register(). It reads the
 * definitions from the host (ext_defs), checks them all, and registers a
 * module for each extension. An engine error this early ends the process,
 * so the checks come first, and what they find goes to ext_problem. */
#include "gophper_ext.h"
#include "zend_attributes.h"
#include "zend_closures.h"
#include "zend_constants.h"
#include "zend_enum.h"
#include "zend_exceptions.h"
#include "zend_extensions.h"
#include "zend_inheritance.h"
#include "zend_interfaces.h"
#include "zend_modules.h"
#include "zend_property_hooks.h"
#include "zend_system_id.h"
#include "ext/session/php_session.h"

typedef struct {
	const char *where, *name, *version;
	uint32_t func_count, const_count;
	gophper_func *funcs;
	gophper_const *consts;
	zend_module_entry *module;
} gophper_ext;

static gophper_ext *exts;
static uint32_t ext_count;
static bool defaults_checked;

gophper_class *gophper_classes;
uint32_t gophper_class_count;
/* The signatures of Go functions that PHP gets as values. */
static gophper_func *closure_defs;
zend_internal_function *gophper_closures;
uint32_t gophper_closure_count;

static bool has_problem;

static void problem(const char *where, const char *format, ...) ZEND_ATTRIBUTE_FORMAT(printf, 2, 3);
static void problem(const char *where, const char *format, ...)
{
	va_list args;
	va_start(args, format);
	char *msg, *line;
	zend_vspprintf(&msg, 0, format, args);
	va_end(args);
	int n = zend_spprintf(&line, 0, "%s: %s", where, msg);
	host_ext_problem(line, n);
	efree(msg);
	efree(line);
	has_problem = true;
}

/* stop_on_problem ends the instance. The host returns the problems. */
static void stop_on_problem(void)
{
	if (has_problem) {
		exit(1);
	}
}

/* ---- Reading the definitions ---- */

static void read_func(gophper_reader *r, gophper_func *f)
{
	f->where = gophper_read_str(r, NULL);
	f->name = gophper_read_str(r, NULL);
	f->id = gophper_read_u32(r);
	f->flags = gophper_read_u32(r);
	f->ret = gophper_read_str(r, NULL);
	f->doc = gophper_read_str(r, NULL);
	f->deprecated = gophper_read_str(r, NULL);
	f->required = gophper_read_u32(r);
	f->argc = gophper_read_u32(r);
	if (r->bad) {
		f->argc = 0;
	}
	f->args = pecalloc(f->argc + 1, sizeof *f->args, 1);
	for (uint32_t i = 0; i < f->argc; i++) {
		gophper_arg *a = &f->args[i];
		a->name = gophper_read_str(r, NULL);
		a->type = gophper_read_str(r, NULL);
		a->flags = gophper_read_u32(r);
		a->def = gophper_read_str(r, NULL);
	}
}

static void read_const(gophper_reader *r, gophper_const *c)
{
	uint32_t len;
	c->where = gophper_read_str(r, NULL);
	c->name = gophper_read_str(r, NULL);
	c->type = gophper_read_str(r, NULL);
	c->value = gophper_read_str(r, &len);
	c->value_end = c->value + len;
}

/* read_count reads how many of something follow, and makes room. */
static void *read_count(gophper_reader *r, uint32_t *n, size_t size)
{
	*n = gophper_read_u32(r);
	if (r->bad || *n > (size_t) (r->end - r->p)) {
		r->bad = true;
		*n = 0;
	}
	return pecalloc((size_t) *n + 1, size, 1);
}

static void read_class(gophper_reader *r, gophper_class *c)
{
	c->ext = gophper_read_u32(r);
	c->kind = gophper_read_u8(r);
	c->backing = gophper_read_u8(r);
	c->where = gophper_read_str(r, NULL);
	c->name = gophper_read_str(r, NULL);
	c->flags = gophper_read_u32(r);
	c->parent = gophper_read_str(r, NULL);
	c->doc = gophper_read_str(r, NULL);
	c->ifaces = read_count(r, &c->iface_count, sizeof *c->ifaces);
	for (uint32_t i = 0; i < c->iface_count; i++) {
		c->ifaces[i] = gophper_read_str(r, NULL);
	}
	c->consts = read_count(r, &c->const_count, sizeof *c->consts);
	for (uint32_t i = 0; i < c->const_count; i++) {
		read_const(r, &c->consts[i]);
	}
	c->cases = read_count(r, &c->case_count, sizeof *c->cases);
	for (uint32_t i = 0; i < c->case_count; i++) {
		read_const(r, &c->cases[i]);
	}
	c->funcs = read_count(r, &c->func_count, sizeof *c->funcs);
	for (uint32_t i = 0; i < c->func_count; i++) {
		read_func(r, &c->funcs[i]);
	}
	c->props = read_count(r, &c->prop_count, sizeof *c->props);
	for (uint32_t i = 0; i < c->prop_count; i++) {
		gophper_prop *p = &c->props[i];
		p->where = gophper_read_str(r, NULL);
		p->name = gophper_read_str(r, NULL);
		p->type = gophper_read_str(r, NULL);
		p->doc = gophper_read_str(r, NULL);
		uint8_t hooks = gophper_read_u8(r);
		p->get = pecalloc(1, sizeof *p->get, 1);
		read_func(r, p->get);
		if (hooks == 2) {
			p->set = pecalloc(1, sizeof *p->set, 1);
			read_func(r, p->set);
		}
	}
}

static bool read_defs(gophper_reader *r)
{
	ext_count = gophper_read_u32(r);
	exts = pecalloc(ext_count + 1, sizeof *exts, 1);
	for (uint32_t i = 0; i < ext_count && !r->bad; i++) {
		gophper_ext *e = &exts[i];
		e->where = gophper_read_str(r, NULL);
		e->name = gophper_read_str(r, NULL);
		e->version = gophper_read_str(r, NULL);
		e->const_count = gophper_read_u32(r);
		e->consts = pecalloc(e->const_count + 1, sizeof *e->consts, 1);
		for (uint32_t j = 0; j < e->const_count && !r->bad; j++) {
			read_const(r, &e->consts[j]);
		}
		e->func_count = gophper_read_u32(r);
		e->funcs = pecalloc(e->func_count + 1, sizeof *e->funcs, 1);
		for (uint32_t j = 0; j < e->func_count && !r->bad; j++) {
			read_func(r, &e->funcs[j]);
		}
	}
	gophper_classes = read_count(r, &gophper_class_count, sizeof *gophper_classes);
	for (uint32_t i = 0; i < gophper_class_count && !r->bad; i++) {
		read_class(r, &gophper_classes[i]);
		r->bad = r->bad || gophper_classes[i].ext >= ext_count;
	}
	closure_defs = read_count(r, &gophper_closure_count, sizeof *closure_defs);
	for (uint32_t i = 0; i < gophper_closure_count; i++) {
		read_func(r, &closure_defs[i]);
	}
	return !r->bad && r->p == r->end;
}

/* ---- Types ---- */

static const struct {
	const char *name;
	uint32_t mask;
} type_names[] = {
	{"null", MAY_BE_NULL},
	{"bool", MAY_BE_BOOL},
	{"false", MAY_BE_FALSE},
	{"true", MAY_BE_TRUE},
	{"int", MAY_BE_LONG},
	{"float", MAY_BE_DOUBLE},
	{"string", MAY_BE_STRING},
	{"array", MAY_BE_ARRAY},
	{"object", MAY_BE_OBJECT},
	{"callable", MAY_BE_CALLABLE},
	{"iterable", _ZEND_TYPE_ITERABLE_BIT},
	{"mixed", MAY_BE_ANY},
	{"void", MAY_BE_VOID},
};

/* parse_type turns "int|User|null" into the form internal functions use.
 * The class names are joined by "|" again. */
static zend_type parse_type(const char *type, uint32_t extra)
{
	uint32_t mask = extra;
	char *classes = NULL;
	size_t classes_len = 0;
	for (const char *p = type; *p;) {
		size_t n = strcspn(p, "|");
		bool found = false;
		for (size_t i = 0; i < sizeof type_names / sizeof *type_names; i++) {
			if (strlen(type_names[i].name) == n && !strncasecmp(type_names[i].name, p, n)) {
				mask |= type_names[i].mask;
				found = true;
				break;
			}
		}
		if (!found) {
			classes = perealloc(classes, classes_len + n + 2, 1);
			if (classes_len) {
				classes[classes_len++] = '|';
			}
			memcpy(classes + classes_len, p, n);
			classes_len += n;
			classes[classes_len] = '\0';
		}
		p += n;
		p += *p == '|';
	}
	if (classes) {
		return (zend_type) ZEND_TYPE_INIT_CLASS_CONST_MASK(classes, mask);
	}
	return (zend_type) ZEND_TYPE_INIT_MASK(mask);
}

/* gophper_type gives the form that values are checked against. The types
 * come from the definitions, so there are only so many. */
zend_type gophper_type(const char *type)
{
	static HashTable types;
	static bool ready;
	if (!ready) {
		ready = true;
		zend_hash_init(&types, 8, NULL, NULL, 1);
	}
	zend_arg_info *info = zend_hash_str_find_ptr(&types, type, strlen(type));
	if (!info) {
		zend_internal_arg_info in = {.name = "value", .type = parse_type(pestrdup(type, 1), 0)};
		info = pecalloc(1, sizeof *info, 1);
		zend_convert_internal_arg_info(info, &in, false, true);
		zend_hash_str_add_new_ptr(&types, type, strlen(type), info);
	}
	return info->type;
}

gophper_class *gophper_class_of(const zend_class_entry *ce)
{
	for (uint32_t i = 0; i < gophper_class_count; i++) {
		if (gophper_classes[i].ce == ce) {
			return &gophper_classes[i];
		}
	}
	return NULL;
}

/* ---- Registering ---- */

static void fill_entry(zend_function_entry *fe, const gophper_func *f)
{
	zend_internal_arg_info *info = pecalloc(f->argc + 1, sizeof *info, 1);
	/* The first is the number of required parameters and the return type. */
	info[0].name = (const char *) (uintptr_t) f->required;
	if (*f->ret) {
		info[0].type = parse_type(f->ret, 0);
	}
	for (uint32_t i = 0; i < f->argc; i++) {
		const gophper_arg *a = &f->args[i];
		info[i + 1].name = a->name;
		info[i + 1].type = parse_type(a->type, _ZEND_ARG_INFO_FLAGS(
			(a->flags & GOPHPER_ARG_REF) != 0, (a->flags & GOPHPER_ARG_VARIADIC) != 0, 0));
		info[i + 1].default_value = (a->flags & GOPHPER_ARG_DEFAULT) ? a->def : NULL;
	}
	*fe = (zend_function_entry) {
		.fname = f->name,
		.handler = (f->flags & GOPHPER_FN_ABSTRACT) ? NULL : ZEND_FN(gophper_call),
		.arg_info = info,
		.num_args = f->argc,
		.flags = ((f->flags & GOPHPER_FN_PRIVATE) ? ZEND_ACC_PRIVATE : ZEND_ACC_PUBLIC)
			| ((f->flags & GOPHPER_FN_STATIC) ? ZEND_ACC_STATIC : 0)
			| ((f->flags & GOPHPER_FN_ABSTRACT) ? ZEND_ACC_ABSTRACT : 0)
			| ((f->flags & GOPHPER_FN_DEPRECATED) ? ZEND_ACC_DEPRECATED : 0),
		.doc_comment = *f->doc ? f->doc : NULL,
	};
}

/* attach gives a registered function what a zend_function_entry has no
 * place for. */
static void attach(zend_function *zf, const gophper_func *f)
{
	zf->internal_function.reserved[gophper_func_slot] = (void *) f;
	if (f->flags & GOPHPER_FN_DEPRECATED) {
		bool has_message = *f->deprecated != '\0';
		zend_attribute *attr = zend_add_function_attribute(zf, ZSTR_KNOWN(ZEND_STR_DEPRECATED_CAPITALIZED), has_message);
		if (has_message) {
			attr->args[0].name = ZSTR_KNOWN(ZEND_STR_MESSAGE);
			ZVAL_STR(&attr->args[0].value, zend_string_init_interned(f->deprecated, strlen(f->deprecated), 1));
		}
	}
	for (uint32_t i = 0; i < f->argc; i++) {
		if (f->args[i].flags & GOPHPER_ARG_SENSITIVE) {
			zend_add_parameter_attribute(zf, i, ZSTR_KNOWN(ZEND_STR_SENSITIVEPARAMETER), 0);
		}
	}
}

/* persist makes a decoded value last as long as the process. */
static void persist(zval *zv)
{
	if (Z_TYPE_P(zv) == IS_STRING) {
		zend_string *s = zend_string_init_interned(Z_STRVAL_P(zv), Z_STRLEN_P(zv), 1);
		zval_ptr_dtor(zv);
		ZVAL_INTERNED_STR(zv, s);
	} else if (Z_TYPE_P(zv) == IS_ARRAY) {
		HashTable *src = Z_ARRVAL_P(zv), *dst = pemalloc(sizeof *dst, 1);
		zend_hash_init(dst, zend_hash_num_elements(src), NULL, ZVAL_INTERNAL_PTR_DTOR, 1);
		zend_ulong index;
		zend_string *key;
		zval *val;
		ZEND_HASH_FOREACH_KEY_VAL(src, index, key, val) {
			zval copy;
			ZVAL_COPY(&copy, val);
			persist(&copy);
			if (key) {
				zend_hash_add_new(dst, zend_string_init_interned(ZSTR_VAL(key), ZSTR_LEN(key), 1), &copy);
			} else {
				zend_hash_index_add_new(dst, index, &copy);
			}
		} ZEND_HASH_FOREACH_END();
		zval_ptr_dtor(zv);
		/* Immutable, so that no request counts or frees it. */
		GC_SET_REFCOUNT(dst, 2);
		GC_ADD_FLAGS(dst, GC_IMMUTABLE);
		ZVAL_ARR(zv, dst);
		Z_TYPE_FLAGS_P(zv) = 0;
	}
}

static bool constant_exists(const char *name)
{
	const char *slash = strrchr(name, '\\');
	size_t len = strlen(name);
	zend_string *key = zend_string_init(name, len, 0);
	if (slash) {
		zend_str_tolower(ZSTR_VAL(key), slash - name);
	}
	bool exists = zend_hash_exists(EG(zend_constants), key) || zend_get_special_const(name, len) != NULL;
	zend_string_release(key);
	return exists;
}

static void check_defs(void)
{
	for (uint32_t i = 0; i < ext_count; i++) {
		const gophper_ext *e = &exts[i];
		if (zend_hash_str_find_ptr_lc(&module_registry, e->name, strlen(e->name))) {
			problem(e->where, "extension %s: PHP already has an extension of this name", e->name);
		}
		for (uint32_t j = 0; j < e->func_count; j++) {
			if (zend_hash_str_find_ptr_lc(CG(function_table), e->funcs[j].name, strlen(e->funcs[j].name))) {
				problem(e->funcs[j].where, "function %s: PHP already has a function of this name", e->funcs[j].name);
			}
		}
		for (uint32_t j = 0; j < e->const_count; j++) {
			if (constant_exists(e->consts[j].name)) {
				problem(e->consts[j].where, "constant %s: PHP already has a constant of this name", e->consts[j].name);
			}
		}
	}
}

static void check_func_defaults(const zend_function *zf, const gophper_func *f)
{
	const char *class = zf->common.scope ? ZSTR_VAL(zf->common.scope->name) : "";
	const char *colons = *class ? "::" : "";
	/* An exception needs a function that runs. */
	zend_execute_data frame = {0};
	frame.func = (zend_function *) zf;
	frame.prev_execute_data = EG(current_execute_data);
	EG(current_execute_data) = &frame;
	for (uint32_t k = 0; k < f->argc; k++) {
		if (!(f->args[k].flags & GOPHPER_ARG_DEFAULT) || (f->args[k].flags & GOPHPER_ARG_OUT)) {
			continue;
		}
		zval val;
		ZVAL_UNDEF(&val);
		const zend_arg_info *info = &zf->internal_function.arg_info[k];
		if (gophper_default(&val, zf, k) == FAILURE) {
			zend_string *msg = NULL;
			if (EG(exception)) {
				zval rv;
				msg = zval_get_string(zend_read_property_ex(zend_ce_error, EG(exception), ZSTR_KNOWN(ZEND_STR_MESSAGE), 1, &rv));
				zend_clear_exception();
			}
			problem(f->where, "%s%s%s: default of $%s: %s", class, colons, f->name, f->args[k].name, msg ? ZSTR_VAL(msg) : "not a constant expression");
			if (msg) {
				zend_string_release(msg);
			}
		} else if (ZEND_TYPE_IS_SET(info->type) && !zend_check_type_ex(&info->type, &val, true, true)) {
			zend_string *want = zend_type_to_string(info->type);
			problem(f->where, "%s%s%s: default of $%s is %s, but the type is %s", class, colons, f->name, f->args[k].name, zend_zval_value_name(&val), ZSTR_VAL(want));
			zend_string_release(want);
		}
		zval_ptr_dtor(&val);
	}
	EG(current_execute_data) = frame.prev_execute_data;
}

/* check_defaults evaluates every default before the first request runs. A
 * constant expression may name an enum case, which is an object, and those
 * need a request. */
static void check_defaults(void)
{
	for (uint32_t i = 0; i < ext_count; i++) {
		for (uint32_t j = 0; j < exts[i].func_count; j++) {
			const gophper_func *f = &exts[i].funcs[j];
			const zend_function *zf = zend_hash_str_find_ptr_lc(CG(function_table), f->name, strlen(f->name));
			if (zf) { /* disable_functions may have taken it away. */
				check_func_defaults(zf, f);
			}
		}
	}
	for (uint32_t i = 0; i < gophper_class_count; i++) {
		const gophper_class *c = &gophper_classes[i];
		for (uint32_t j = 0; j < c->func_count; j++) {
			check_func_defaults(zend_hash_str_find_ptr_lc(&c->ce->function_table, c->funcs[j].name, strlen(c->funcs[j].name)), &c->funcs[j]);
		}
	}
	stop_on_problem();
}

/* The first extension's module carries the request hooks for all. */
static PHP_RINIT_FUNCTION(gophper_ext)
{
	host_fn_request(1);
	if (!defaults_checked) {
		defaults_checked = true;
		check_defaults();
	}
	return SUCCESS;
}

/* PHP code can run for the last time here. After this, PHP calls nothing
 * written in PHP, and an exception ends the process.
 *
 * The session is saved first, because its own shutdown comes after this one
 * and its handler may be PHP code that calls Go. */
static PHP_RSHUTDOWN_FUNCTION(gophper_ext)
{
	gophper_call_rshutdown();
	if (PS(session_status) == php_session_active) {
		zend_try {
			php_session_flush(true);
		} zend_catch {
			PS(session_status) = php_session_none;
		} zend_end_try();
	}
	/* A destructor may open a stream, and closing one may make objects. */
	for (int i = 0; i < 2; i++) {
		gophper_stream_rshutdown();
		zend_try {
			zend_objects_store_call_destructors(&EG(objects_store));
		} zend_catch {
			zend_objects_store_mark_destructed(&EG(objects_store));
		} zend_end_try();
	}
	gophper_serve_rshutdown();
	gophper_call_rshutdown();
	return SUCCESS;
}

/* The objects are gone, and the memory manager frees the rest at once. So
 * this only forgets: a zval in these tables may point at a freed object. */
static zend_result gophper_ext_post_deactivate(void)
{
	gophper_call_deactivate();
	gophper_serve_deactivate();
	gophper_stream_deactivate();
	gophper_object_deactivate();
	host_fn_request(0);
	return SUCCESS;
}

static void register_ext(gophper_ext *e, bool first)
{
	zend_module_entry *m = pemalloc(sizeof *m, 1);
	*m = (zend_module_entry) {
		STANDARD_MODULE_HEADER,
		e->name,
		NULL, NULL, NULL,
		first ? PHP_RINIT(gophper_ext) : NULL,
		first ? PHP_RSHUTDOWN(gophper_ext) : NULL,
		NULL,
		*e->version ? e->version : NULL,
		0, NULL, NULL, NULL,
		first ? gophper_ext_post_deactivate : NULL,
		STANDARD_MODULE_PROPERTIES_EX,
	};
	e->module = zend_register_module_ex(m, MODULE_PERSISTENT);
	zend_startup_module_ex(e->module);
}

static void register_members(gophper_ext *e)
{
	EG(current_module) = e->module;
	for (uint32_t i = 0; i < e->const_count; i++) {
		gophper_reader r = {e->consts[i].value, e->consts[i].value_end, false};
		zend_constant c;
		gophper_decode(&r, &c.value);
		persist(&c.value);
		ZEND_CONSTANT_SET_FLAGS(&c, CONST_PERSISTENT | CONST_NO_FILE_CACHE, e->module->module_number);
		c.name = zend_string_init_interned(e->consts[i].name, strlen(e->consts[i].name), 1);
		zend_register_constant(&c);
	}
	zend_function_entry *fes = pecalloc(e->func_count + 1, sizeof *fes, 1);
	for (uint32_t i = 0; i < e->func_count; i++) {
		fill_entry(&fes[i], &e->funcs[i]);
	}
	zend_register_functions(NULL, fes, NULL, MODULE_PERSISTENT);
	for (uint32_t i = 0; i < e->func_count; i++) {
		attach(zend_hash_str_find_ptr_lc(CG(function_table), e->funcs[i].name, strlen(e->funcs[i].name)), &e->funcs[i]);
	}
	EG(current_module) = NULL;
}

/* ---- Classes ---- */

/* While classes register, every error of the engine is a problem of the
 * definition being registered. The engine makes most of the checks: methods
 * that an interface needs, their signatures, and names. */
static const char *registering;

static void registering_error(int type, zend_string *file, const uint32_t line, zend_string *message)
{
	problem(registering, "%s", ZSTR_VAL(message));
	if (type & (E_ERROR | E_CORE_ERROR | E_COMPILE_ERROR)) {
		stop_on_problem();
	}
}

/* only_adapted refuses PHP code that implements a Go interface which has no
 * adapter: a Go function could not use the object. */
static int only_adapted(zend_class_entry *iface, zend_class_entry *ce)
{
	const gophper_class *c = gophper_class_of(iface);
	if (ce->type == ZEND_USER_CLASS && !(ce->ce_flags & ZEND_ACC_INTERFACE) && !(c->flags & GOPHPER_CLASS_ADAPTS)
		&& !(ce->parent && instanceof_function(ce->parent, iface))) {
		zend_error_noreturn(E_ERROR, "Class %s cannot implement interface %s, which only classes written in Go can",
			ZSTR_VAL(ce->name), ZSTR_VAL(iface->name));
	}
	return SUCCESS;
}

static zend_class_entry *find_class(const char *name)
{
	return zend_hash_str_find_ptr_lc(CG(class_table), name, strlen(name));
}

static zend_function_entry *method_entries(const gophper_class *c)
{
	zend_function_entry *fes = pecalloc(c->func_count + 1, sizeof *fes, 1);
	for (uint32_t i = 0; i < c->func_count; i++) {
		fill_entry(&fes[i], &c->funcs[i]);
	}
	return fes;
}

static void read_value(const gophper_const *c, zval *out)
{
	gophper_reader r = {c->value, c->value_end, false};
	gophper_decode(&r, out);
	persist(out);
}

/* make_function makes a function that is in no table. */
static zend_internal_function *make_function(const gophper_func *f, zend_class_entry *scope, const char *name)
{
	zend_function_entry fe;
	fill_entry(&fe, f);
	zend_internal_function *zf = pecalloc(1, sizeof *zf, 1);
	zend_arg_info *info = pecalloc(f->argc + 1, sizeof *info, 1);
	for (uint32_t i = 0; i <= f->argc; i++) {
		zend_convert_internal_arg_info(&info[i], &fe.arg_info[i], i == 0, true);
	}
	bool variadic = f->argc > 0 && (f->args[f->argc - 1].flags & GOPHPER_ARG_VARIADIC);
	zf->type = ZEND_INTERNAL_FUNCTION;
	zf->fn_flags = ZEND_ACC_PUBLIC | (*f->ret ? ZEND_ACC_HAS_RETURN_TYPE : 0)
		| (f->argc ? ZEND_ACC_HAS_TYPE_HINTS : 0) | (variadic ? ZEND_ACC_VARIADIC : 0);
	zf->function_name = zend_string_init_interned(name, strlen(name), 1);
	zf->doc_comment = *f->doc ? zend_string_init_interned(f->doc, strlen(f->doc), 1) : NULL;
	zf->scope = scope;
	zf->num_args = f->argc - variadic;
	zf->required_num_args = f->required;
	zf->arg_info = info + 1;
	zf->handler = ZEND_FN(gophper_call);
	zf->module = EG(current_module);
	zend_set_function_arg_flags((zend_function *) zf);
	attach((zend_function *) zf, f);
	return zf;
}

static zend_function *make_hook(zend_class_entry *ce, zend_property_info *info, const gophper_func *f, const char *kind)
{
	char *name;
	zend_spprintf(&name, 0, "$%s::%s", ZSTR_VAL(info->name), kind);
	zend_internal_function *zf = make_function(f, ce, name);
	zf->prop_info = info;
	efree(name);
	return (zend_function *) zf;
}

/* add_property adds a property with hooks and no storage of its own. */
static void add_property(zend_class_entry *ce, const gophper_prop *p)
{
	registering = p->where;
	zval none;
	ZVAL_UNDEF(&none);
	zend_property_info *info = zend_declare_typed_property(ce,
		zend_string_init_interned(p->name, strlen(p->name), 1), &none,
		ZEND_ACC_PUBLIC | ZEND_ACC_VIRTUAL | ZEND_ACC_FINAL,
		*p->doc ? zend_string_init_interned(p->doc, strlen(p->doc), 1) : NULL, *p->type ? gophper_type(p->type) : (zend_type) ZEND_TYPE_INIT_NONE(0));
	info->hooks = pecalloc(1, ZEND_PROPERTY_HOOK_STRUCT_SIZE, 1);
	info->hooks[ZEND_PROPERTY_HOOK_GET] = make_hook(ce, info, p->get, "get");
	if (p->set) {
		info->hooks[ZEND_PROPERTY_HOOK_SET] = make_hook(ce, info, p->set, "set");
	}
	ce->num_hooked_props++;
}

static void register_class(gophper_class *c)
{
	registering = c->where;
	if (find_class(c->name)) {
		problem(c->where, "class %s: PHP already has a class of this name", c->name);
		return;
	}
	zend_class_entry *parent = NULL;
	if (*c->parent && !(parent = find_class(c->parent))) {
		problem(c->where, "class %s: there is no class %s to extend", c->name, c->parent);
		return;
	}
	if (parent && (!(gophper_class_of(parent) || instanceof_function(parent, zend_ce_throwable)) || (parent->ce_flags & (ZEND_ACC_FINAL | ZEND_ACC_INTERFACE | ZEND_ACC_ENUM)))) {
		problem(c->where, "class %s: it cannot extend %s", c->name, c->parent);
		return;
	}
	const zend_function_entry *methods = method_entries(c);
	zend_class_entry ce;
	INIT_CLASS_ENTRY_EX(ce, c->name, strlen(c->name), methods);
	if (c->kind == 'e') {
		c->ce = zend_register_internal_enum(c->name, c->backing == 's' ? IS_STRING : IS_LONG, methods);
		/* PHP sets this for its own enums only as it compiles one. */
		c->ce->ce_flags |= ZEND_ACC_FINAL;
		for (uint32_t i = 0; i < c->case_count; i++) {
			registering = c->cases[i].where;
			zval val;
			read_value(&c->cases[i], &val);
			zend_enum_add_case(c->ce, zend_string_init_interned(c->cases[i].name, strlen(c->cases[i].name), 1), &val);
		}
	} else if (c->kind == 'i') {
		c->ce = zend_register_internal_interface(&ce);
		c->ce->interface_gets_implemented = only_adapted;
	} else {
		c->ce = zend_register_internal_class_with_flags(&ce, parent, ZEND_ACC_NO_DYNAMIC_PROPERTIES
			| ((c->flags & GOPHPER_CLASS_FINAL) ? ZEND_ACC_FINAL : 0)
			| ((c->flags & GOPHPER_CLASS_SERIALIZE) ? 0 : ZEND_ACC_NOT_SERIALIZABLE));
		if (!(c->flags & GOPHPER_CLASS_PLAIN)) {
			gophper_object_handlers(c, parent ? parent->default_object_handlers : &std_object_handlers);
			c->ce->default_object_handlers = &c->handlers;
		}
	}
	registering = c->where;
	if (*c->doc) {
		c->ce->doc_comment = zend_string_init_interned(c->doc, strlen(c->doc), 1);
	}
	for (uint32_t i = 0; i < c->func_count; i++) {
		attach(zend_hash_str_find_ptr_lc(&c->ce->function_table, c->funcs[i].name, strlen(c->funcs[i].name)), &c->funcs[i]);
	}
	for (uint32_t i = 0; i < c->const_count; i++) {
		registering = c->consts[i].where;
		zval val;
		read_value(&c->consts[i], &val);
		zend_declare_typed_class_constant(c->ce, zend_string_init_interned(c->consts[i].name, strlen(c->consts[i].name), 1),
			&val, ZEND_ACC_PUBLIC, NULL, gophper_type(c->consts[i].type));
	}
	for (uint32_t i = 0; i < c->prop_count; i++) {
		add_property(c->ce, &c->props[i]);
	}
	registering = c->where;
	for (uint32_t i = 0; i < c->iface_count; i++) {
		zend_class_entry *iface = find_class(c->ifaces[i]);
		if (!iface || !(iface->ce_flags & ZEND_ACC_INTERFACE)) {
			problem(c->where, "class %s: there is no interface %s", c->name, c->ifaces[i]);
		} else if (c->kind == 'i' || !instanceof_function(c->ce, iface)) {
			zend_class_implements(c->ce, 1, iface);
		}
	}
	if (c->kind == 'c') {
		if (c->ce->num_hooked_props && !c->ce->get_iterator) {
			c->ce->get_iterator = zend_hooked_object_get_iterator;
		}
	}
	if (c->kind != 'i') {
		zend_verify_abstract_class(c->ce);
	}
}

static void register_classes(void)
{
	void (*error_cb)(int, zend_string *, const uint32_t, zend_string *) = zend_error_cb;
	zend_error_cb = registering_error;
	EG(current_module) = exts[0].module;
	gophper_object_init();
	gophper_iter_init();
	gophper_closures = pecalloc(gophper_closure_count + 1, sizeof *gophper_closures, 1);
	for (uint32_t i = 0; i < gophper_closure_count; i++) {
		gophper_closures[i] = *make_function(&closure_defs[i], gophper_closure_ce, "{closure}");
	}
	for (uint32_t i = 0; i < gophper_class_count; i++) {
		EG(current_module) = exts[gophper_classes[i].ext].module;
		register_class(&gophper_classes[i]);
	}
	EG(current_module) = NULL;
	zend_error_cb = error_cb;
	stop_on_problem();
}

/* gophper_ext_register registers the host's extensions. patches/0010 calls
 * it once PHP's own have started. */
void gophper_ext_register(void)
{
	int32_t n = host_ext_defs(NULL, 0);
	if (n <= 0) {
		return;
	}
	/* The definitions stay: PHP's tables point into them. */
	char *defs = pemalloc((size_t) n, 1);
	host_ext_defs(defs, n);
	gophper_reader r = {defs, defs + n, false};
	/* It covers all that compiled code may depend on, so that opcache does
	 * not reuse files across definitions. */
	uint32_t hash_len;
	const char *hash = gophper_read_str(&r, &hash_len);
	if (!read_defs(&r)) {
		problem("gophper", "the extension definitions cannot be read");
		stop_on_problem();
	}
	zend_add_system_entropy("gophper", "extensions", hash, hash_len);
	gophper_func_slot = zend_get_internal_function_extension_handle("gophper");
	check_defs();
	stop_on_problem();
	for (uint32_t i = 0; i < ext_count; i++) {
		register_ext(&exts[i], i == 0);
	}
	register_classes();
	for (uint32_t i = 0; i < ext_count; i++) {
		register_members(&exts[i]);
	}
}
