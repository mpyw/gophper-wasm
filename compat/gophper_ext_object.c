/* GOPHPER: objects that cross between PHP and Go. See gophper_ext.h.
 *
 * A Go value that is a PHP object stays in Go. The PHP object knows its
 * number, in a table here: an exception's layout has no room for one. The
 * same number gives the same object while that lives.
 *
 * A PHP object, closure or stream that Go holds stays here, in a table that
 * counts how often its number went to Go. Go's garbage collector gives the
 * count back, so a number on its way to Go keeps the value alive. */
#include "gophper_ext.h"
#include "zend_enum.h"
#include "zend_exceptions.h"
#include "zend_closures.h"
#include "zend_interfaces.h"
#include "ext/date/php_date.h"
#include "php_streams.h"

/* Go numbers by object handle, and objects by Go number. */
static HashTable *go_by_object, *object_by_go;

/* What Go holds. */
typedef struct {
	zval val;
	uint32_t count;
} held;
static HashTable *held_by_id, *id_by_object;
static uint32_t held_next;
/* It counts requests, so that a number of the last request is not one of
 * this. */
static uint32_t generation = 1;

zend_class_entry *gophper_closure_ce;
static zend_object_handlers closure_handlers;

static HashTable *table(HashTable **t, dtor_func_t dtor)
{
	if (!*t) {
		ALLOC_HASHTABLE(*t);
		zend_hash_init(*t, 8, NULL, dtor, 0);
	}
	return *t;
}

/* ---- Go values ---- */

bool gophper_bind(zend_object *obj, uint64_t handle)
{
	if (gophper_go_handle(obj, NULL)) {
		host_obj_release((int64_t) handle);
		return false;
	}
	zval v;
	ZVAL_LONG(&v, (zend_long) handle);
	zend_hash_index_update(table(&go_by_object, NULL), obj->handle, &v);
	ZVAL_PTR(&v, obj);
	zend_hash_index_update(table(&object_by_go, NULL), (zend_ulong) handle, &v);
	return true;
}

bool gophper_go_handle(const zend_object *obj, uint64_t *handle)
{
	zval *v = go_by_object ? zend_hash_index_find(go_by_object, obj->handle) : NULL;
	if (v && handle) {
		*handle = (uint64_t) Z_LVAL_P(v);
	}
	return v != NULL;
}

/* gophper_unbind runs when the object goes away. */
static void unbind(zend_object *obj)
{
	uint64_t handle;
	if (gophper_go_handle(obj, &handle)) {
		zend_hash_index_del(go_by_object, obj->handle);
		zend_hash_index_del(object_by_go, (zend_ulong) handle);
		host_obj_release((int64_t) handle);
	}
}

static void go_free(zend_object *obj)
{
	unbind(obj);
	zend_object_std_dtor(obj);
}

static zend_object *go_clone(zend_object *old)
{
	zend_object *obj = zend_objects_new(old->ce);
	object_properties_init(obj, old->ce);
	uint64_t handle;
	if (!gophper_go_handle(old, &handle)) {
		zend_throw_error(NULL, "Cannot clone an object of class %s that was never constructed", ZSTR_VAL(old->ce->name));
		return obj;
	}
	smart_str s = {0};
	zval result;
	gophper_put_u64(&s, handle);
	if (gophper_host_call(GOPHPER_CALL_CLONE, &s, &result)) {
		gophper_bind(obj, (uint64_t) Z_LVAL(result));
		/* It copies what a PHP subclass added, and calls __clone. */
		zend_objects_clone_members(obj, old);
	}
	return obj;
}

/* go_properties adds the values of Go properties for var_dump() and casts,
 * where PHP leaves hooks out. Those of a PHP subclass stay out. */
static HashTable *go_properties(zend_object *obj, zend_prop_purpose purpose)
{
	bool ready = gophper_go_handle(obj, NULL);
	if ((purpose == ZEND_PROP_PURPOSE_DEBUG && obj->ce->__debugInfo)
	 || (ready && purpose != ZEND_PROP_PURPOSE_DEBUG && purpose != ZEND_PROP_PURPOSE_ARRAY_CAST)) {
		return zend_std_get_properties_for(obj, purpose);
	}
	HashTable *props = zend_array_dup(zend_std_get_properties(obj));
	if (!ready) {
		return props;
	}
	zend_property_info *info;
	zend_string *name;
	ZEND_HASH_FOREACH_STR_KEY_PTR(&obj->ce->properties_info, name, info) {
		if (!info->hooks || !(info->flags & ZEND_ACC_PUBLIC) || !info->hooks[ZEND_PROPERTY_HOOK_GET] || !gophper_class_of(info->ce)) {
			continue;
		}
		zval rv;
		ZVAL_UNDEF(&rv);
		zval *val = obj->handlers->read_property(obj, name, BP_VAR_R, NULL, &rv);
		if (EG(exception)) {
			break;
		}
		Z_TRY_ADDREF_P(val);
		zend_hash_update(props, name, val);
		if (val == &rv) {
			zval_ptr_dtor(&rv);
		}
	} ZEND_HASH_FOREACH_END();
	return props;
}

void gophper_object_handlers(gophper_class *c, const zend_object_handlers *parent)
{
	c->handlers = *parent;
	c->handlers.free_obj = go_free;
	c->handlers.clone_obj = (c->flags & GOPHPER_CLASS_CLONE) ? go_clone : NULL;
	c->handlers.compare = zend_objects_not_comparable;
	c->handlers.get_properties_for = go_properties;
}

void gophper_object_init(void)
{
	zend_class_entry ce;
	INIT_CLASS_ENTRY(ce, "Gophper\\Function", NULL);
	gophper_closure_ce = zend_register_internal_class_with_flags(&ce, NULL,
		ZEND_ACC_FINAL | ZEND_ACC_NOT_SERIALIZABLE | ZEND_ACC_NO_DYNAMIC_PROPERTIES);
	closure_handlers = std_object_handlers;
	closure_handlers.free_obj = go_free;
	closure_handlers.clone_obj = NULL;
	gophper_closure_ce->default_object_handlers = &closure_handlers;
}

/* ---- PHP values that Go holds ---- */

static void held_dtor(zval *zv)
{
	held *h = Z_PTR_P(zv);
	if (id_by_object && Z_TYPE(h->val) == IS_OBJECT) {
		zend_hash_index_del(id_by_object, Z_OBJ_HANDLE(h->val));
	}
	zval_ptr_dtor(&h->val);
	efree(h);
}

/* What unfinished encodings made Go hold, the newest last. */
static uint32_t *hold_log, hold_log_len, hold_log_cap;

static void log_hold(uint32_t id)
{
	if (hold_log_len == hold_log_cap) {
		hold_log_cap = hold_log_cap ? hold_log_cap * 2 : 16;
		hold_log = safe_erealloc(hold_log, hold_log_cap, sizeof *hold_log, 0);
	}
	hold_log[hold_log_len++] = id;
}

uint32_t gophper_hold_begin(void)
{
	return hold_log_len;
}

void gophper_hold_commit(uint32_t begin)
{
	hold_log_len = begin;
}

void gophper_hold_undo(uint32_t begin)
{
	while (hold_log_len > begin) {
		/* This may run a destructor, which may encode. */
		gophper_release(((uint64_t) generation << 32) | hold_log[--hold_log_len], 1);
	}
}

bool gophper_holding(void)
{
	return held_by_id && zend_hash_num_elements(held_by_id) > 0;
}

static uint64_t hold(zval *zv)
{
	table(&held_by_id, held_dtor);
	zval *known = Z_TYPE_P(zv) == IS_OBJECT ? zend_hash_index_find(table(&id_by_object, NULL), Z_OBJ_HANDLE_P(zv)) : NULL;
	held *h = known ? zend_hash_index_find_ptr(held_by_id, Z_LVAL_P(known)) : NULL;
	if (h) {
		h->count++;
		log_hold((uint32_t) Z_LVAL_P(known));
		return ((uint64_t) generation << 32) | (uint32_t) Z_LVAL_P(known);
	}
	h = emalloc(sizeof *h);
	ZVAL_COPY(&h->val, zv);
	h->count = 1;
	uint32_t id = ++held_next;
	zend_hash_index_add_new_ptr(held_by_id, id, h);
	if (Z_TYPE_P(zv) == IS_OBJECT) {
		zval v;
		ZVAL_LONG(&v, id);
		zend_hash_index_update(id_by_object, Z_OBJ_HANDLE_P(zv), &v);
	}
	log_hold(id);
	return ((uint64_t) generation << 32) | id;
}

void gophper_release(uint64_t handle, uint32_t count)
{
	if ((uint32_t) (handle >> 32) != generation || !held_by_id) {
		return;
	}
	held *h = zend_hash_index_find_ptr(held_by_id, (uint32_t) handle);
	if (h && (h->count -= MIN(count, h->count)) == 0) {
		zend_hash_index_del(held_by_id, (uint32_t) handle);
	}
}

void gophper_object_deactivate(void)
{
	held_by_id = id_by_object = go_by_object = object_by_go = NULL;
	hold_log = NULL;
	hold_log_len = hold_log_cap = 0;
	generation++;
	held_next = 0;
}

/* ---- Encoding ---- */

static void encode_time(smart_str *s, zend_object *obj)
{
	timelib_time *t = php_date_obj_from_obj(obj)->time;
	gophper_put_u64(s, (uint64_t) t->sse);
	gophper_put_u32(s, (uint32_t) t->us);
	if (t->zone_type == TIMELIB_ZONETYPE_ID) {
		gophper_put_str(s, t->tz_info->name, strlen(t->tz_info->name));
		return;
	}
	gophper_put_str(s, "", 0);
	gophper_put_u32(s, (uint32_t) (t->z + (t->zone_type == TIMELIB_ZONETYPE_ABBR ? t->dst * 3600 : 0)));
}

/* put_class writes the name of the class and what the object can do. Go asks
 * for it where PHP has not checked the type, as inside an array. */
static void put_class(smart_str *s, zval *zv)
{
	zend_class_entry *ce = Z_OBJCE_P(zv);
	gophper_put_str(s, ZSTR_VAL(ce->name), ZSTR_LEN(ce->name));
	smart_str_appendc(s, (char) ((zend_is_callable(zv, 0, NULL) ? GOPHPER_IS_CALLABLE : 0)
		| (instanceof_function(ce, zend_ce_traversable) ? GOPHPER_IS_TRAVERSABLE : 0)));
}

void gophper_encode_held(smart_str *s, zval *zv)
{
	smart_str_appendc(s, 'p');
	gophper_put_u64(s, hold(zv));
	smart_str_appendc(s, 'o');
	put_class(s, zv);
}

bool gophper_encode_object(smart_str *s, zval *zv)
{
	zend_object *obj = Z_OBJ_P(zv);
	zend_class_entry *ce = obj->ce;
	uint64_t handle;
	if (obj->handlers->free_obj == go_free && ce != gophper_closure_ce) {
		if (!gophper_go_handle(obj, &handle)) {
			zend_throw_error(NULL, "The object of class %s is not ready, because its constructor failed or was not called", ZSTR_VAL(ce->name));
			return false;
		}
		/* Held too, as the object of a result may have no other owner. */
		smart_str_appendc(s, 'g');
		gophper_put_u64(s, handle);
		gophper_put_u64(s, hold(zv));
		put_class(s, zv);
		return true;
	}
	if (ce->ce_flags & ZEND_ACC_ENUM) {
		gophper_class *c = gophper_class_of(ce);
		if (c) {
			zend_string *name = Z_STR_P(zend_enum_fetch_case_name(obj));
			smart_str_appendc(s, 'e');
			gophper_put_u32(s, (uint32_t) (c - gophper_classes));
			gophper_put_str(s, ZSTR_VAL(name), ZSTR_LEN(name));
			return true;
		}
	}
	bool date = instanceof_function(ce, php_date_get_interface_ce());
	if (date && !php_date_obj_from_obj(obj)->time) {
		zend_throw_error(NULL, "The %s object has not been correctly initialized by its constructor", ZSTR_VAL(ce->name));
		return false;
	}
	if (!date) {
		gophper_encode_held(s, zv);
		return true;
	}
	smart_str_appendc(s, 'p');
	gophper_put_u64(s, hold(zv));
	smart_str_appendc(s, 'd');
	put_class(s, zv);
	encode_time(s, obj);
	return true;
}

bool gophper_encode_resource(smart_str *s, zval *zv)
{
	if (Z_RES_TYPE_P(zv) != php_file_le_stream() && Z_RES_TYPE_P(zv) != php_file_le_pstream()) {
		zend_type_error("A Go function can take a resource only if it is an open stream");
		return false;
	}
	smart_str_appendc(s, 'p');
	gophper_put_u64(s, hold(zv));
	smart_str_appendc(s, 'r');
	gophper_put_str(s, "", 0);
	smart_str_appendc(s, 0);
	return true;
}

/* ---- Decoding ---- */

static void decode_time(gophper_reader *r, zval *out)
{
	int64_t sec = (int64_t) gophper_read_u64(r);
	int usec = (int) gophper_read_u32(r);
	uint32_t len;
	const char *zone = gophper_read_str(r, &len);
	if (r->bad) {
		return;
	}
	zval utc, zone_obj, name;
	php_date_instantiate(php_date_get_immutable_ce(), &utc);
	/* A zend_long ends in 2038 here. The parser does not. */
	char stamp[32];
	int n = snprintf(stamp, sizeof stamp, "@%lld", (long long) sec);
	if (!php_date_initialize(Z_PHPDATE_P(&utc), stamp, (size_t) n, NULL, NULL, 0)) {
		zval_ptr_dtor(&utc);
		r->bad = true;
		return;
	}
	Z_PHPDATE_P(&utc)->time->us = usec;
	object_init_ex(&zone_obj, php_date_get_timezone_ce());
	ZVAL_STRINGL(&name, zone, len);
	zend_call_known_instance_method_with_1_params(Z_OBJCE(zone_obj)->constructor, Z_OBJ(zone_obj), NULL, &name);
	zval_ptr_dtor(&name);
	if (!EG(exception)) {
		zend_call_method_with_1_params(Z_OBJ(utc), Z_OBJCE(utc), NULL, "settimezone", out, &zone_obj);
	}
	zval_ptr_dtor(&zone_obj);
	zval_ptr_dtor(&utc);
}

void gophper_decode_special(gophper_reader *r, uint8_t tag, zval *out)
{
	switch (tag) {
	case 'p': {
		uint64_t handle = gophper_read_u64(r);
		held *h = !r->bad && (uint32_t) (handle >> 32) == generation && held_by_id
			? zend_hash_index_find_ptr(held_by_id, (uint32_t) handle) : NULL;
		if (h) {
			ZVAL_COPY(out, &h->val);
		} else {
			zend_throw_error(NULL, "A Go function used a PHP value of another request");
		}
		return;
	}
	case 'g': {
		uint64_t handle = gophper_read_u64(r);
		uint32_t class = gophper_read_u32(r);
		if (r->bad || class >= gophper_class_count) {
			break;
		}
		zend_object *obj = object_by_go ? zend_hash_index_find_ptr(object_by_go, (zend_ulong) handle) : NULL;
		if (obj) {
			ZVAL_OBJ_COPY(out, obj);
			return;
		}
		if (object_init_ex(out, gophper_classes[class].ce) == SUCCESS) {
			gophper_bind(Z_OBJ_P(out), handle);
		}
		return;
	}
	case 'e': {
		uint32_t class = gophper_read_u32(r), len;
		const char *name = gophper_read_str(r, &len);
		if (r->bad || class >= gophper_class_count) {
			break;
		}
		zend_string *s = zend_string_init(name, len, 0);
		ZVAL_OBJ_COPY(out, zend_enum_get_case(gophper_classes[class].ce, s));
		zend_string_release(s);
		return;
	}
	case 't':
		decode_time(r, out);
		return;
	case 'c': {
		uint64_t handle = gophper_read_u64(r);
		uint32_t signature = gophper_read_u32(r);
		if (r->bad || signature >= gophper_closure_count) {
			break;
		}
		zval this;
		object_init_ex(&this, gophper_closure_ce);
		gophper_bind(Z_OBJ(this), handle);
		zend_create_fake_closure(out, (zend_function *) &gophper_closures[signature], gophper_closure_ce, gophper_closure_ce, Z_OBJ(this));
		zval_ptr_dtor(&this);
		return;
	}
	case 'I': {
		uint64_t handle = gophper_read_u64(r);
		if (!r->bad) {
			gophper_iterator(out, handle);
		}
		return;
	}
	case 'S': {
		uint64_t handle = gophper_read_u64(r);
		uint32_t flags = gophper_read_u32(r);
		if (!r->bad) {
			gophper_stream(out, handle, flags);
		}
		return;
	}
	}
	r->bad = true;
}
