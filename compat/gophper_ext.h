/* GOPHPER: PHP extensions written in Go. What the gophper_ext_*.c files
 * share. ABI.md describes the encoding and the calls. */
#ifndef GOPHPER_EXT_H
#define GOPHPER_EXT_H

#include "php.h"
#include "zend_smart_str.h"
#include <stdint.h>

#define GOPHPER_IMPORT(name) __attribute__((import_module("gophper"), import_name(name)))

GOPHPER_IMPORT("ext_defs") int32_t host_ext_defs(char *out, int32_t cap);
GOPHPER_IMPORT("ext_problem") void host_ext_problem(const char *msg, int32_t len);
GOPHPER_IMPORT("fn_request") void host_fn_request(int32_t phase);
GOPHPER_IMPORT("fn_call") int32_t host_fn_call(int32_t id, int32_t depth, const char *args, int32_t len);
GOPHPER_IMPORT("fn_resume") int32_t host_fn_resume(int32_t depth, const char *reply, int32_t len);
GOPHPER_IMPORT("fn_take") int32_t host_fn_take(char *out, int32_t cap);
GOPHPER_IMPORT("fn_collect") int32_t host_fn_collect(void);
GOPHPER_IMPORT("obj_release") void host_obj_release(int64_t handle);

/* Function flags. */
#define GOPHPER_FN_STATIC 1
#define GOPHPER_FN_ABSTRACT 2
#define GOPHPER_FN_PRIVATE 4
#define GOPHPER_FN_DEPRECATED 8
#define GOPHPER_FN_METHOD 16 /* $this goes first */
#define GOPHPER_FN_BINDS 32 /* a constructor: the result is what $this holds */
#define GOPHPER_FN_CLOSURE 64 /* the handle of the Go function goes first */

/* Parameter flags. */
#define GOPHPER_ARG_REF 1
#define GOPHPER_ARG_OUT 2
#define GOPHPER_ARG_VARIADIC 4
#define GOPHPER_ARG_SENSITIVE 8
#define GOPHPER_ARG_DEFAULT 16
#define GOPHPER_ARG_CALLABLE 32 /* goes as a Closure, which has its scope */

/* Class flags. */
#define GOPHPER_CLASS_FINAL 1
#define GOPHPER_CLASS_CLONE 2
#define GOPHPER_CLASS_SERIALIZE 4
#define GOPHPER_CLASS_PLAIN 16 /* an exception that has no Go value */
#define GOPHPER_CLASS_ADAPTS 8 /* an interface that PHP code may implement */

/* What an object can do. */
#define GOPHPER_IS_CALLABLE 1
#define GOPHPER_IS_TRAVERSABLE 2

/* Go functions the host always has. */
#define GOPHPER_CALL_CLONE (-1)
#define GOPHPER_CALL_NEXT (-2)
#define GOPHPER_CALL_READ (-3)
#define GOPHPER_CALL_WRITE (-4)
#define GOPHPER_CALL_SEEK (-5)
#define GOPHPER_CALL_CLOSE (-6)

typedef struct {
	const char *name, *type, *def;
	uint32_t flags;
} gophper_arg;

typedef struct {
	const char *where; /* file:line of the definition in Go */
	const char *name, *ret, *doc, *deprecated;
	uint32_t id, flags, required, argc;
	gophper_arg *args;
} gophper_func;

typedef struct {
	const char *where, *name, *type;
	const char *value, *value_end; /* encoded */
} gophper_const;

typedef struct {
	const char *where, *name, *type, *doc;
	gophper_func *get, *set; /* set may be NULL */
} gophper_prop;

typedef struct {
	const char *where, *name, *parent, *doc;
	uint32_t ext;
	uint8_t kind; /* 'c'lass, 'i'nterface, 'e'num */
	uint8_t backing; /* 's' or 'i' */
	uint32_t flags, iface_count, const_count, case_count, func_count, prop_count;
	const char **ifaces;
	gophper_const *consts, *cases;
	gophper_func *funcs;
	gophper_prop *props;
	zend_class_entry *ce;
	zend_object_handlers handlers;
} gophper_class;

/* A cursor over encoded data. A read past the end sets bad. */
typedef struct {
	const char *p, *end;
	bool bad;
} gophper_reader;

uint8_t gophper_read_u8(gophper_reader *r);
uint32_t gophper_read_u32(gophper_reader *r);
uint64_t gophper_read_u64(gophper_reader *r);
/* The string is followed by a NUL, and stays inside the data. */
const char *gophper_read_str(gophper_reader *r, uint32_t *len);

void gophper_put_u32(smart_str *s, uint32_t v);
void gophper_put_u64(smart_str *s, uint64_t v);
/* gophper_oom ends the script as PHP does when it is over memory_limit. An
 * allocation without it, of more than twice the limit, ends the process. */
void gophper_oom(void);
/* It returns false, and calls gophper_oom, if there is no memory for it. */
bool gophper_put_str(smart_str *s, const char *p, size_t n);

/* Both return false with an exception thrown. */
bool gophper_encode(smart_str *s, zval *zv);
bool gophper_decode(gophper_reader *r, zval *out);

/* gophper_ext.c */
extern gophper_class *gophper_classes;
extern uint32_t gophper_class_count;
extern zend_internal_function *gophper_closures;
extern uint32_t gophper_closure_count;
extern zend_class_entry *gophper_closure_ce;
zend_type gophper_type(const char *type);
gophper_class *gophper_class_of(const zend_class_entry *ce);

/* gophper_ext_object.c: objects that Go holds, and Go values that PHP
 * objects stand for. */
void gophper_object_init(void);
void gophper_object_handlers(gophper_class *c, const zend_object_handlers *parent);
/* gophper_bind returns false, and lets go of the Go value, if the object
 * stands for one already. */
bool gophper_bind(zend_object *obj, uint64_t handle);
bool gophper_go_handle(const zend_object *obj, uint64_t *handle);
bool gophper_encode_object(smart_str *s, zval *zv);
/* gophper_encode_held encodes an object as one that Go holds, even one that
 * stands for a Go value. */
void gophper_encode_held(smart_str *s, zval *zv);
bool gophper_encode_resource(smart_str *s, zval *zv);
void gophper_decode_special(gophper_reader *r, uint8_t tag, zval *out);
void gophper_release(uint64_t handle, uint32_t count);
/* gophper_holding reports whether Go holds any value. */
bool gophper_holding(void);
/* An encoding that fails halfway must undo what it made Go hold. Encodings
 * nest, as one may run PHP code. */
uint32_t gophper_hold_begin(void);
void gophper_hold_commit(uint32_t begin);
void gophper_hold_undo(uint32_t begin);
void gophper_object_deactivate(void);

/* gophper_ext_iter.c: iterators and streams written in Go. */
void gophper_iter_init(void);
void gophper_iterator(zval *out, uint64_t handle);
void gophper_stream(zval *out, uint64_t handle, uint32_t flags);
/* gophper_stream_rshutdown closes the streams that are still open, while PHP
 * code can run. */
void gophper_stream_rshutdown(void);
void gophper_stream_deactivate(void);

/* gophper_ext_serve.c: what Go asks of PHP. */
void gophper_serve(gophper_reader *r, smart_str *reply);
void gophper_serve_rshutdown(void);
void gophper_serve_deactivate(void);

ZEND_FUNCTION(gophper_call);
/* gophper_host_call runs one of the functions above on a Go value. It
 * returns false with an exception thrown. */
bool gophper_host_call(int32_t id, smart_str *args, zval *out);
extern int gophper_func_slot;

/* Per-request state of gophper_ext_call.c. */
void gophper_call_rshutdown(void);
void gophper_call_deactivate(void);
typedef enum { GOPHPER_NO_EXIT, GOPHPER_EXIT, GOPHPER_GRACEFUL_EXIT } gophper_exit;
void gophper_exit_later(bool graceful);
zend_result gophper_default(zval *out, const zend_function *f, uint32_t i);

#endif
