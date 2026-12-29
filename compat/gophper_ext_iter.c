/* GOPHPER: iterators and streams written in Go. See gophper_ext.h. */
#include "gophper_ext.h"
#include "zend_exceptions.h"
#include "zend_interfaces.h"
#include "php_streams.h"

/* ---- Gophper\Iterator ---- */

typedef struct {
	uint64_t handle; /* 0 once it is over */
	bool started, moved, running;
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
	/* A destructor may look at the iterator again. */
	zval old[2];
	for (int i = 0; i < 2; i++) {
		ZVAL_COPY_VALUE(&old[i], &it->pair[i]);
		ZVAL_UNDEF(&it->pair[i]);
	}
	for (int i = 0; i < 2; i++) {
		zval_ptr_dtor(&old[i]);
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
	if (it->running) {
		/* Its own Go function asked, through PHP. It goes on. */
		zend_throw_error(NULL, "Cannot resume an already running iterator");
		return;
	}
	it->started = true;
	it->running = true;
	iter_clear(it);
	if (!it->handle || EG(exception)) {
		it->running = false;
		return;
	}
	smart_str s = {0};
	zval next;
	gophper_put_u64(&s, it->handle);
	bool ok = gophper_host_call(GOPHPER_CALL_NEXT, &s, &next);
	it->running = false;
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

typedef struct go_stream {
	uint64_t handle;
	uint32_t flags; /* 1 readable, 2 writable, 4 seekable */
	bool busy; /* PHP's buffer waits for a read or a seek */
	php_stream *stream;
	struct go_stream *prev, *next;
} go_stream;

/* The open ones, the newest first. */
static go_stream *streams;

static void stream_unlink(go_stream *g)
{
	if (g->prev) {
		g->prev->next = g->next;
	} else if (streams == g) {
		streams = g->next;
	}
	if (g->next) {
		g->next->prev = g->prev;
	}
	g->prev = g->next = NULL;
}

/* stream_call keeps the stream open for as long as Go uses it: the Go code
 * may call PHP, which may call fclose(). */
static bool stream_call(php_stream *stream, int32_t id, smart_str *s, zval *out)
{
	go_stream *g = stream->abstract;
	bool moves = id != GOPHPER_CALL_WRITE;
	ZVAL_NULL(out);
	if (EG(flags) & EG_FLAGS_IN_RESOURCE_SHUTDOWN) {
		/* An exception would have nowhere to go. */
		smart_str_free(s);
		return false;
	}
	if (g->busy && (moves || (g->flags & 4))) {
		smart_str_free(s);
		zend_throw_error(NULL, "Cannot use a stream while its Go code runs");
		return false;
	}
	uint32_t no_fclose = stream->flags & PHP_STREAM_FLAG_NO_FCLOSE;
	bool busy = g->busy;
	stream->flags |= PHP_STREAM_FLAG_NO_FCLOSE;
	g->busy = busy || moves;
	bool ok = gophper_host_call(id, s, out);
	g->busy = busy;
	stream->flags = (stream->flags & ~PHP_STREAM_FLAG_NO_FCLOSE) | no_fclose;
	return ok;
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
	stream_unlink(g);
	/* Go closes it on release, if this does not. */
	bool ok = stream_call(stream, GOPHPER_CALL_CLOSE, &s, &out);
	zval_ptr_dtor(&out);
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
	go_stream *g = ecalloc(1, sizeof *g);
	g->handle = handle;
	g->flags = flags;
	const char *mode = (flags & 3) == 3 ? "r+b" : (flags & 2) ? "wb" : "rb";
	php_stream *stream = php_stream_alloc(&stream_ops, g, NULL, mode);
	if (!(flags & 4)) {
		stream->flags |= PHP_STREAM_FLAG_NO_SEEK;
	}
	g->stream = stream;
	g->next = streams;
	if (streams) {
		streams->prev = g;
	}
	streams = g;
	php_stream_to_zval(stream, out);
}

void gophper_stream_rshutdown(void)
{
	while (streams) {
		go_stream *g = streams;
		stream_unlink(g);
		g->busy = false; /* a fatal error may have left it so */
		zend_try {
			zend_list_close(g->stream->res);
		} zend_end_try();
	}
}

void gophper_stream_deactivate(void)
{
	streams = NULL;
}
