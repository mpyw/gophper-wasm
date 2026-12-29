/* GOPHPER: the encoding of PHP values for the Go host. See gophper_ext.h. */
#include "gophper_ext.h"
#include "zend_exceptions.h"

/* Nesting deeper than this is refused, as a guard against cycles. */
#define GOPHPER_MAX_DEPTH 512

#define GOPHPER_READ(type) \
	type v = 0; \
	if (r->bad || (size_t) (r->end - r->p) < sizeof v) { \
		r->bad = true; \
		return 0; \
	} \
	memcpy(&v, r->p, sizeof v); \
	r->p += sizeof v; \
	return v

uint8_t gophper_read_u8(gophper_reader *r) { GOPHPER_READ(uint8_t); }
uint32_t gophper_read_u32(gophper_reader *r) { GOPHPER_READ(uint32_t); }
uint64_t gophper_read_u64(gophper_reader *r) { GOPHPER_READ(uint64_t); }

const char *gophper_read_str(gophper_reader *r, uint32_t *len)
{
	uint32_t n = gophper_read_u32(r);
	if (r->bad || (size_t) (r->end - r->p) <= n) {
		r->bad = true;
		n = 0;
	}
	if (len) {
		*len = n;
	}
	if (r->bad) {
		return "";
	}
	const char *s = r->p;
	r->p += (size_t) n + 1;
	return s;
}

void gophper_put_u32(smart_str *s, uint32_t v) { smart_str_appendl(s, (const char *) &v, sizeof v); }
void gophper_put_u64(smart_str *s, uint64_t v) { smart_str_appendl(s, (const char *) &v, sizeof v); }

void gophper_oom(void)
{
	zend_handle_delayed_oom();
	if (!EG(exception)) {
		zend_throw_unwind_exit();
	}
}

/* over_limit notices the limit when many small values pass it together. */
static bool over_limit(void)
{
	if (EXPECTED(EG(delayed_oom).state != ZEND_OOM_STATE_PENDING)) {
		return false;
	}
	gophper_oom();
	return true;
}

bool gophper_put_str(smart_str *s, const char *p, size_t n)
{
	if (smart_str_falloc(s, n + sizeof(uint32_t) + 1, false, true) == (size_t) -1) {
		gophper_oom();
		return false;
	}
	/* falloc only made room. */
	gophper_put_u32(s, (uint32_t) n);
	smart_str_appendl(s, p, n);
	smart_str_appendc(s, '\0');
	return true;
}

static bool encode(smart_str *s, zval *zv, int depth)
{
	if (depth > GOPHPER_MAX_DEPTH) {
		zend_throw_error(NULL, "Value nested too deeply for a Go function");
		return false;
	}
	ZVAL_DEREF(zv);
	switch (Z_TYPE_P(zv)) {
	case IS_UNDEF:
	case IS_NULL:
		smart_str_appendc(s, 'N');
		return true;
	case IS_FALSE:
		smart_str_appendc(s, 'F');
		return true;
	case IS_TRUE:
		smart_str_appendc(s, 'T');
		return true;
	case IS_LONG:
		smart_str_appendc(s, 'i');
		gophper_put_u64(s, (uint64_t) (int64_t) Z_LVAL_P(zv));
		return true;
	case IS_DOUBLE: {
		uint64_t bits;
		memcpy(&bits, &Z_DVAL_P(zv), sizeof bits);
		smart_str_appendc(s, 'd');
		gophper_put_u64(s, bits);
		return true;
	}
	case IS_STRING:
		smart_str_appendc(s, 's');
		return gophper_put_str(s, Z_STRVAL_P(zv), Z_STRLEN_P(zv));
	case IS_ARRAY: {
		smart_str_appendc(s, 'a');
		gophper_put_u32(s, zend_hash_num_elements(Z_ARRVAL_P(zv)));
		zend_ulong index;
		zend_string *key;
		zval *val;
		ZEND_HASH_FOREACH_KEY_VAL(Z_ARRVAL_P(zv), index, key, val) {
			if (key) {
				smart_str_appendc(s, 's');
				gophper_put_str(s, ZSTR_VAL(key), ZSTR_LEN(key));
			} else {
				smart_str_appendc(s, 'i');
				/* zend_ulong has 32 bits here, and the index may be negative. */
				gophper_put_u64(s, (uint64_t) (int64_t) (zend_long) index);
			}
			if (!encode(s, val, depth + 1) || over_limit()) {
				return false;
			}
		} ZEND_HASH_FOREACH_END();
		return true;
	}
	case IS_OBJECT:
		return gophper_encode_object(s, zv);
	case IS_RESOURCE:
		return gophper_encode_resource(s, zv);
	}
	ZEND_UNREACHABLE();
}

bool gophper_encode(smart_str *s, zval *zv)
{
	return encode(s, zv, 0);
}

/* On failure, out is left undefined and r->bad is set. */
static void decode(gophper_reader *r, zval *out, int depth)
{
	ZVAL_UNDEF(out);
	uint8_t tag = gophper_read_u8(r);
	if (depth > GOPHPER_MAX_DEPTH) {
		r->bad = true;
	}
	if (r->bad) {
		return;
	}
	switch (tag) {
	case 'N':
		ZVAL_NULL(out);
		return;
	case 'F':
		ZVAL_FALSE(out);
		return;
	case 'T':
		ZVAL_TRUE(out);
		return;
	case 'i': {
		uint64_t v = gophper_read_u64(r);
		ZVAL_LONG(out, (zend_long) v);
		return;
	}
	case 'd': {
		uint64_t bits = gophper_read_u64(r);
		double d;
		memcpy(&d, &bits, sizeof d);
		ZVAL_DOUBLE(out, d);
		return;
	}
	case 's': {
		uint32_t n;
		const char *p = gophper_read_str(r, &n);
		if (r->bad) {
			return;
		}
		if (n <= 1) {
			ZVAL_STRINGL_FAST(out, p, n);
			return;
		}
		zend_string *str = zend_string_falloc(n, false, true);
		if (!str) {
			gophper_oom();
			r->bad = true;
			return;
		}
		memcpy(ZSTR_VAL(str), p, n);
		ZSTR_VAL(str)[n] = '\0';
		ZVAL_NEW_STR(out, str);
		return;
	}
	case 'a': {
		uint32_t n = gophper_read_u32(r);
		/* An entry takes two bytes at least. */
		if (r->bad || n > (size_t) (r->end - r->p) / 2) {
			r->bad = true;
			return;
		}
		if (n == 0) {
			ZVAL_EMPTY_ARRAY(out);
			return;
		}
		if (!array_finit_size_ex(out, n, *r->p == 'i') || over_limit()) {
			gophper_oom();
			zval_ptr_dtor(out);
			ZVAL_UNDEF(out);
			r->bad = true;
			return;
		}
		for (uint32_t i = 0; i < n; i++) {
			zval val;
			uint8_t kind = gophper_read_u8(r);
			if (kind == 'i') {
				zend_ulong index = (zend_ulong) gophper_read_u64(r);
				decode(r, &val, depth + 1);
				if (!r->bad && !over_limit()) {
					zend_hash_index_update(Z_ARRVAL_P(out), index, &val);
					continue;
				}
			} else if (kind == 's') {
				uint32_t len;
				const char *key = gophper_read_str(r, &len);
				decode(r, &val, depth + 1);
				if (!r->bad && !over_limit()) {
					zend_symtable_str_update(Z_ARRVAL_P(out), key, len, &val);
					continue;
				}
			}
			r->bad = true;
			zval_ptr_dtor(out);
			ZVAL_UNDEF(out);
			return;
		}
		return;
	}
	default:
		gophper_decode_special(r, tag, out);
	}
}

bool gophper_decode(gophper_reader *r, zval *out)
{
	decode(r, out, 0);
	if (r->bad || EG(exception)) {
		zval_ptr_dtor(out);
		ZVAL_NULL(out);
		if (!EG(exception)) {
			zend_throw_error(NULL, "Bad value from a Go function");
		}
		return false;
	}
	return true;
}
