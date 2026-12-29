/* GOPHPER: iterators and streams written in Go. See gophper_ext.h. */
#include "gophper_ext.h"
#include "zend_exceptions.h"
#include "zend_interfaces.h"
#include "php_streams.h"

/* ---- Gophper\Iterator ---- */

typedef struct {
	uint64_t handle; /* 0 once it is over */
	bool started, moved;
	zval pair[2]; /* key and value */
	zend_object std;
} go_iter;

static zend_class_entry *iter_ce;
static zend_object_handlers iter_handlers;

static go_iter *iter_of(zend_object *obj)
{
	return (go_iter *) ((char *) obj - offsetof(go_iter, std));
}

static zend_object *iter_new(zend_class_entry *ce)
{
	go_iter *it = zend_object_alloc(sizeof *it, ce);
	zend_object_std_init(&it->std, ce);
	object_properties_init(&it->std, ce);
	return &it->std;
}

static void iter_clear(go_iter *it)
{
	for (int i = 0; i < 2; i++) {
		zval_ptr_dtor(&it->pair[i]);
		ZVAL_UNDEF(&it->pair[i]);
	}
}

static void iter_end(go_iter *it)
{
	uint64_t handle = it->handle;
	it->handle = 0;
	if (handle) {
		host_obj_release((int64_t) handle);
	}
}

static void iter_free(zend_object *obj)
{
	iter_end(iter_of(obj));
	iter_clear(iter_of(obj));
	zend_object_std_dtor(obj);
}

static HashTable *iter_gc(zend_object *obj, zval **t, int *n)
{
	*t = iter_of(obj)->pair;
	*n = 2;
	return obj->properties;
}

static void iter_fetch(go_iter *it)
{
	it->started = true;
	iter_clear(it);
	if (!it->handle) {
		return;
	}
	smart_str s = {0};
	zval next;
	gophper_put_u64(&s, it->handle);
	bool ok = gophper_host_call(GOPHPER_CALL_NEXT, &s, &next);
	if (ok && Z_TYPE(next) == IS_ARRAY) {
		for (int i = 0; i < 2; i++) {
			ZVAL_COPY(&it->pair[i], zend_hash_index_find(Z_ARRVAL(next), i));
		}
	} else {
		iter_end(it);
	}
	zval_ptr_dtor(&next);
}

static go_iter *iter_this(zend_execute_data *execute_data)
{
	go_iter *it = iter_of(Z_OBJ_P(ZEND_THIS));
	if (!it->started) {
		iter_fetch(it);
	}
	return it;
}

ZEND_BEGIN_ARG_WITH_RETURN_TYPE_INFO_EX(ai_mixed, 0, 0, IS_MIXED, 0)
ZEND_END_ARG_INFO()
ZEND_BEGIN_ARG_WITH_RETURN_TYPE_INFO_EX(ai_void, 0, 0, IS_VOID, 0)
ZEND_END_ARG_INFO()
ZEND_BEGIN_ARG_WITH_RETURN_TYPE_INFO_EX(ai_bool, 0, 0, _IS_BOOL, 0)
ZEND_END_ARG_INFO()

static ZEND_METHOD(GophperIterator, current)
{
	ZEND_PARSE_PARAMETERS_NONE();
	go_iter *it = iter_this(execute_data);
	if (!Z_ISUNDEF(it->pair[1])) {
		RETURN_COPY(&it->pair[1]);
	}
}

static ZEND_METHOD(GophperIterator, key)
{
	ZEND_PARSE_PARAMETERS_NONE();
	go_iter *it = iter_this(execute_data);
	if (!Z_ISUNDEF(it->pair[0])) {
		RETURN_COPY(&it->pair[0]);
	}
}

static ZEND_METHOD(GophperIterator, next)
{
	ZEND_PARSE_PARAMETERS_NONE();
	go_iter *it = iter_this(execute_data);
	if (!EG(exception)) {
		it->moved = true;
		iter_fetch(it);
	}
}

static ZEND_METHOD(GophperIterator, valid)
{
	ZEND_PARSE_PARAMETERS_NONE();
	RETURN_BOOL(!Z_ISUNDEF(iter_this(execute_data)->pair[1]));
}

static ZEND_METHOD(GophperIterator, rewind)
{
	ZEND_PARSE_PARAMETERS_NONE();
	go_iter *it = iter_of(Z_OBJ_P(ZEND_THIS));
	if (it->started && !it->handle) {
		/* The words of Generator, which can run once too. */
		zend_throw_exception(NULL, "Cannot traverse an already closed generator", 0);
	} else if (it->moved) {
		zend_throw_exception(NULL, "Cannot rewind a generator that was already run", 0);
	} else {
		iter_this(execute_data);
	}
}

static const zend_function_entry iter_methods[] = {
	ZEND_ME(GophperIterator, current, ai_mixed, ZEND_ACC_PUBLIC)
	ZEND_ME(GophperIterator, key, ai_mixed, ZEND_ACC_PUBLIC)
	ZEND_ME(GophperIterator, next, ai_void, ZEND_ACC_PUBLIC)
	ZEND_ME(GophperIterator, valid, ai_bool, ZEND_ACC_PUBLIC)
	ZEND_ME(GophperIterator, rewind, ai_void, ZEND_ACC_PUBLIC)
	ZEND_FE_END
};

void gophper_iter_init(void)
{
	zend_class_entry ce;
	INIT_CLASS_ENTRY(ce, "Gophper\\Iterator", iter_methods);
	iter_ce = zend_register_internal_class_with_flags(&ce, NULL,
		ZEND_ACC_FINAL | ZEND_ACC_NOT_SERIALIZABLE | ZEND_ACC_NO_DYNAMIC_PROPERTIES);
	iter_ce->create_object = iter_new;
	iter_handlers = std_object_handlers;
	iter_handlers.offset = offsetof(go_iter, std);
	iter_handlers.free_obj = iter_free;
	iter_handlers.clone_obj = NULL;
	iter_handlers.get_gc = iter_gc;
	iter_ce->default_object_handlers = &iter_handlers;
	zend_class_implements(iter_ce, 1, zend_ce_iterator);
}

void gophper_iterator(zval *out, uint64_t handle)
{
	object_init_ex(out, iter_ce);
	iter_of(Z_OBJ_P(out))->handle = handle;
}

/* ---- Streams ---- */

typedef struct {
	uint64_t handle;
	uint32_t flags; /* 1 readable, 2 writable, 4 seekable */
} go_stream;

static bool stream_call(php_stream *stream, int32_t id, smart_str *s, zval *out)
{
	/* PHP closes streams at the end of a request too, when an exception
	 * has nowhere to go. */
	return gophper_host_call(id, s, out);
}

static void stream_start(php_stream *stream, smart_str *s)
{
	gophper_put_u64(s, ((go_stream *) stream->abstract)->handle);
}

static ssize_t stream_read(php_stream *stream, char *buf, size_t count)
{
	if (!(((go_stream *) stream->abstract)->flags & 1)) {
		php_error_docref(NULL, E_NOTICE, "Stream is not readable");
		return -1;
	}
	smart_str s = {0};
	zval out;
	stream_start(stream, &s);
	gophper_put_u32(&s, (uint32_t) count);
	ssize_t n = -1;
	if (stream_call(stream, GOPHPER_CALL_READ, &s, &out) && Z_TYPE(out) == IS_STRING) {
		n = (ssize_t) MIN(Z_STRLEN(out), count);
		memcpy(buf, Z_STRVAL(out), (size_t) n);
	} else if (!EG(exception)) {
		n = 0; /* the end */
	}
	if (n <= 0) {
		stream->eof = 1;
	}
	zval_ptr_dtor(&out);
	return n;
}

static ssize_t stream_write(php_stream *stream, const char *buf, size_t count)
{
	if (!(((go_stream *) stream->abstract)->flags & 2)) {
		php_error_docref(NULL, E_NOTICE, "Stream is not writable");
		return -1;
	}
	smart_str s = {0};
	zval out;
	stream_start(stream, &s);
	if (!gophper_put_str(&s, buf, count)) {
		smart_str_free(&s);
		return -1;
	}
	return stream_call(stream, GOPHPER_CALL_WRITE, &s, &out) ? (ssize_t) Z_LVAL(out) : -1;
}

static int stream_seek(php_stream *stream, zend_off_t offset, int whence, zend_off_t *newoffset)
{
	smart_str s = {0};
	zval out;
	stream_start(stream, &s);
	gophper_put_u64(&s, (uint64_t) offset);
	gophper_put_u32(&s, (uint32_t) whence);
	if (!stream_call(stream, GOPHPER_CALL_SEEK, &s, &out) || Z_TYPE(out) != IS_DOUBLE) {
		return -1;
	}
	/* A float, because an int has 32 bits. */
	*newoffset = (zend_off_t) Z_DVAL(out);
	stream->eof = 0;
	return 0;
}

static int stream_close(php_stream *stream, int close_handle)
{
	go_stream *g = stream->abstract;
	smart_str s = {0};
	zval out;
	stream_start(stream, &s);
	bool ok = EG(exception) || stream_call(stream, GOPHPER_CALL_CLOSE, &s, &out);
	smart_str_free(&s);
	host_obj_release((int64_t) g->handle);
	efree(g);
	return ok ? 0 : -1;
}

static int stream_flush(php_stream *stream)
{
	return 0;
}

static const php_stream_ops stream_ops = {
	stream_write, stream_read, stream_close, stream_flush, "Go", stream_seek, NULL, NULL, NULL,
};

void gophper_stream(zval *out, uint64_t handle, uint32_t flags)
{
	go_stream *g = emalloc(sizeof *g);
	g->handle = handle;
	g->flags = flags;
	const char *mode = (flags & 3) == 3 ? "r+b" : (flags & 2) ? "wb" : "rb";
	php_stream *stream = php_stream_alloc(&stream_ops, g, NULL, mode);
	if (!(flags & 4)) {
		stream->flags |= PHP_STREAM_FLAG_NO_SEEK;
	}
	php_stream_to_zval(stream, out);
}
