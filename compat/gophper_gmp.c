/* GOPHPER: the functions of GMP that ext/gmp calls, on top of libtommath.
 *
 * GMP is under the LGPL, which a statically linked wasm module cannot easily
 * follow. libtommath is in the public domain. This file was written from GMP's
 * manual and from what GMP answers, not from its source.
 *
 * libtommath has fast multiplication, but divides, converts and takes a GCD in
 * quadratic time or worse. So these are done here, by algorithms that split
 * the numbers in halves and multiply.
 *
 * A number is limited to 2^31 bits, as libtommath counts bits in an int. As in
 * GMP, there is no way to report a failure: a larger result, a lack of memory
 * and a division by zero end the process. */
#include <limits.h>
#include <math.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <tommath.h>

#include "gmp.h"

typedef private_mp_word word; /* holds the product of two digits */
#if MP_DIGIT_BIT > 31
typedef __int128 sword;
#else
typedef int64_t sword;
#endif

#define BITS MP_DIGIT_BIT
#define MAX_USED (INT_MAX / BITS - 2)
/* The digits that a 64-bit number takes. */
#define SMALL_DIGITS ((64 + BITS - 1) / BITS)

/* From these digits on, splitting pays off. */
#ifndef DIV_CUTOFF
#define DIV_CUTOFF 30
#endif
/* Up to here, libtommath has a fast reduction for odd moduli. */
#define BARRETT_CUTOFF 256

_Static_assert(sizeof(__mpz_struct) == sizeof(mp_int), "mpz_t is an mp_int");
_Static_assert(_Alignof(__mpz_struct) == _Alignof(mp_int), "mpz_t is an mp_int");
_Static_assert(offsetof(__mpz_struct, _mp_d) == offsetof(mp_int, dp), "mpz_t is an mp_int");

/* The digits of an mp_int from used on are always 0. libtommath expects it. */
#define M(z) ((mp_int *) (z))
#define C(z) ((const mp_int *) (z))

const char *const gmp_version = "6.3.0";

/* Memory */

static _Noreturn void die(const char *message)
{
	fputs(message, stderr);
	fflush(stderr);
	abort();
}

static _Noreturn void overflow(void)
{
	die("gmp: overflow in mpz type\n");
}

static _Noreturn void divide_by_zero(void)
{
	die("gmp: division by zero\n");
}

static void *default_alloc(size_t size)
{
	void *mem = malloc(size ? size : 1);
	if (!mem) {
		die("GNU MP: Cannot allocate memory\n");
	}
	return mem;
}

static void *default_realloc(void *mem, size_t old_size, size_t size)
{
	(void) old_size;
	mem = realloc(mem, size ? size : 1);
	if (!mem) {
		die("GNU MP: Cannot reallocate memory\n");
	}
	return mem;
}

static void default_free(void *mem, size_t size)
{
	(void) size;
	free(mem);
}

static void *(*mem_alloc)(size_t) = default_alloc;
static void *(*mem_realloc)(void *, size_t, size_t) = default_realloc;
static void (*mem_free)(void *, size_t) = default_free;

void mp_set_memory_functions(void *(*a)(size_t), void *(*r)(void *, size_t, size_t), void (*f)(void *, size_t))
{
	mem_alloc = a ? a : default_alloc;
	mem_realloc = r ? r : default_realloc;
	mem_free = f ? f : default_free;
}

void mp_get_memory_functions(void *(**a)(size_t), void *(**r)(void *, size_t, size_t), void (**f)(void *, size_t))
{
	if (a) {
		*a = mem_alloc;
	}
	if (r) {
		*r = mem_realloc;
	}
	if (f) {
		*f = mem_free;
	}
}

/* libtommath calls these if it is built with -DMP_MALLOC=gophper_gmp_malloc
 * and so on. They do not return NULL, so none of its error paths run. */
void *gophper_gmp_malloc(size_t size);
void *gophper_gmp_realloc(void *mem, size_t old_size, size_t size);
void *gophper_gmp_calloc(size_t count, size_t size);
void gophper_gmp_free(void *mem, size_t size);

void *gophper_gmp_malloc(size_t size)
{
	return mem_alloc(size);
}

void *gophper_gmp_realloc(void *mem, size_t old_size, size_t size)
{
	return mem ? mem_realloc(mem, old_size, size) : mem_alloc(size);
}

void *gophper_gmp_calloc(size_t count, size_t size)
{
	size_t bytes;
	if (__builtin_mul_overflow(count, size, &bytes)) {
		overflow();
	}
	if (mem_alloc == default_alloc) {
		void *mem = calloc(bytes ? bytes : 1, 1);
		if (!mem) {
			die("GNU MP: Cannot allocate memory\n");
		}
		return mem;
	}
	return memset(mem_alloc(bytes), 0, bytes);
}

void gophper_gmp_free(void *mem, size_t size)
{
	if (mem) {
		mem_free(mem, size);
	}
}

/* Helpers */

static void check(mp_err err)
{
	if (err == MP_MEM) {
		die("GNU MP: Cannot allocate memory\n");
	}
	if (err != MP_OKAY) {
		overflow();
	}
}

static void init(mp_int *a, int digits)
{
	if (digits > MAX_USED) {
		overflow();
	}
	check(mp_init_size(a, digits));
}

static void init2(mp_int *a, mp_int *b)
{
	init(a, 8);
	init(b, 8);
}

static void clear2(mp_int *a, mp_int *b)
{
	mp_clear(a);
	mp_clear(b);
}

static void room(mp_int *a, int64_t digits)
{
	if (digits > MAX_USED) {
		overflow();
	}
	if (a->alloc < digits) {
		check(mp_grow(a, (int) digits));
	}
}

/* finish sets the size after n digits were written, and clears those above. */
static void finish(mp_int *a, int n, mp_sign sign)
{
	for (int i = n; i < a->used; i++) {
		a->dp[i] = 0;
	}
	a->used = n;
	a->sign = sign;
	mp_clamp(a);
}

static void copy(mp_int *a, const mp_int *b)
{
	check(mp_copy(b, a));
}

static bool is_zero(const mp_int *a)
{
	return a->used == 0;
}

static bool is_odd(const mp_int *a)
{
	return a->used > 0 && (a->dp[0] & 1);
}

static bool is_neg(const mp_int *a)
{
	return a->sign == MP_NEG;
}

static bool is_one(const mp_int *a) /* or -1 */
{
	return a->used == 1 && a->dp[0] == 1;
}

static mp_int magnitude(const mp_int *a)
{
	mp_int v = *a;
	v.sign = MP_ZPOS;
	return v;
}

/* part views the digits [from, to) of a as a number. It is only for reading,
 * and ends with the next change of a. */
static mp_int part(const mp_int *a, int from, int to)
{
	mp_int v = {0};
	v.dp = a->dp + from;
	v.used = v.alloc = to - from;
	v.sign = MP_ZPOS;
	while (v.used > 0 && v.dp[v.used - 1] == 0) {
		v.used--;
	}
	return v;
}

/* small views a 64-bit number, which it puts into d. */
static mp_int small(mp_digit d[SMALL_DIGITS], uint64_t x)
{
	mp_int v = {0};
	v.dp = d;
	v.alloc = SMALL_DIGITS;
	v.sign = MP_ZPOS;
	for (int i = 0; i < SMALL_DIGITS; i++) {
		d[i] = (mp_digit) (x & MP_MASK);
		x >>= BITS;
		if (d[i]) {
			v.used = i + 1;
		}
	}
	return v;
}

static void set_u64(mp_int *a, uint64_t x)
{
	mp_digit d[SMALL_DIGITS];
	mp_int v = small(d, x);
	copy(a, &v);
}

static void add(mp_int *c, const mp_int *a, const mp_int *b)
{
	/* First, as libtommath sets the sign before it allocates. */
	room(c, (int64_t) (a->used > b->used ? a->used : b->used) + 1);
	check(mp_add(a, b, c));
}

static void sub(mp_int *c, const mp_int *a, const mp_int *b)
{
	/* First, as libtommath sets the sign before it allocates. */
	room(c, (int64_t) (a->used > b->used ? a->used : b->used) + 1);
	check(mp_sub(a, b, c));
}

static void add_small(mp_int *c, const mp_int *a, uint64_t x, bool negative)
{
	mp_digit d[SMALL_DIGITS];
	mp_int v = small(d, x);
	if (negative && x) {
		v.sign = MP_NEG;
	}
	add(c, a, &v);
}

static void mul(mp_int *c, const mp_int *a, const mp_int *b)
{
	if ((int64_t) a->used + b->used > MAX_USED) {
		overflow();
	}
	check(a == b ? mp_sqr(a, c) : mp_mul(a, b, c));
}

static void mul_small(mp_int *c, const mp_int *a, uint64_t x)
{
	mp_digit d[SMALL_DIGITS];
	mp_int v = small(d, x);
	mul(c, a, &v);
}

static void shift_left(mp_int *c, const mp_int *a, uint64_t bits)
{
	if (is_zero(a)) {
		mp_zero(c);
		return;
	}
	if (bits / BITS + (uint64_t) a->used + 1 > MAX_USED) {
		overflow();
	}
	check(mp_mul_2d(a, (int) bits, c));
}

static void shift_right(mp_int *c, const mp_int *a, uint64_t bits) /* towards 0 */
{
	if (bits >= (uint64_t) a->used * BITS) {
		mp_zero(c);
		return;
	}
	check(mp_div_2d(a, (int) bits, c, NULL));
}

/* low64 gives 64 bits of |a|, from a bit on. */
static uint64_t low64(const mp_int *a, int from)
{
	int i = from / BITS, shift = -(from % BITS);
	uint64_t x = 0;
	for (; i < a->used && shift < 64; i++, shift += BITS) {
		x |= shift < 0 ? (uint64_t) a->dp[i] >> -shift : (uint64_t) a->dp[i] << shift;
	}
	return x;
}

static bool fits_u64(const mp_int *a)
{
	return !is_neg(a) && mp_count_bits(a) <= 64;
}

/* Division */

/* school is Knuth's algorithm D. It leaves the remainder of u by v in u, which
 * has m + n digits and room for one more. The top bit of v is set, and n > 1.
 * The quotient has m + 1 digits. */
static void school(mp_digit *q, mp_digit *u, int m, const mp_digit *v, int n)
{
	const mp_digit v1 = v[n - 1], v2 = v[n - 2];
	u[m + n] = 0;
	for (int j = m; j >= 0; j--) {
		mp_digit *w = u + j;
		word top = (word) w[n] << BITS | w[n - 1];
		word guess, rest;
		if (w[n] >= v1) {
			guess = MP_MASK;
			rest = top - guess * v1;
		} else {
			guess = top / v1;
			rest = top - guess * v1;
		}
		while (rest <= MP_MASK && guess * v2 > (rest << BITS | w[n - 2])) {
			guess--;
			rest += v1;
		}
		word carry = 0;
		for (int i = 0; i < n; i++) {
			carry += guess * v[i];
			mp_digit d = w[i] - (mp_digit) (carry & MP_MASK);
			carry = (carry >> BITS) + (d >> (sizeof(d) * CHAR_BIT - 1));
			w[i] = d & MP_MASK;
		}
		mp_digit d = w[n] - (mp_digit) carry;
		w[n] = d & MP_MASK;
		if (d >> (sizeof(d) * CHAR_BIT - 1)) {
			guess--;
			mp_digit c = 0;
			for (int i = 0; i < n; i++) {
				c += w[i] + v[i];
				w[i] = c & MP_MASK;
				c >>= BITS;
			}
			w[n] = (w[n] + c) & MP_MASK;
		}
		q[j] = (mp_digit) guess;
	}
}

/* join sets r to high * 2^(BITS * k) plus the k low digits of a. */
static void join(mp_int *r, const mp_int *high, const mp_int *a, int k)
{
	int n = high->used + k;
	room(r, n);
	memmove(r->dp + k, high->dp, sizeof(mp_digit) * (size_t) high->used);
	memcpy(r->dp, a->dp, sizeof(mp_digit) * (size_t) k);
	finish(r, n, MP_ZPOS);
}

/* div_split divides positive numbers. The top bit of b's top digit is set.
 * q and r are neither a nor b. */
static void div_split(mp_int *q, mp_int *r, const mp_int *a, const mp_int *b)
{
	int n = b->used, m = a->used - n;
	if (mp_cmp_mag(a, b) == MP_LT) {
		copy(r, a);
		mp_zero(q);
		return;
	}
	if (n < DIV_CUTOFF || m < DIV_CUTOFF) {
		room(r, a->used + 1);
		copy(r, a);
		room(q, m + 1);
		school(q->dp, r->dp, m, b->dp, n);
		finish(q, m + 1, MP_ZPOS);
		finish(r, r->used, MP_ZPOS);
		return;
	}
	mp_int t, u;
	init2(&t, &u);
	if (m < n) {
		/* Divide by the top m digits only. The others make the quotient
		 * too large by a few at most. */
		int k = n - m;
		mp_int a1 = part(a, k, a->used), b1 = part(b, k, n), b0 = part(b, 0, k);
		div_split(q, &t, &a1, &b1);
		join(r, &t, a, k);
		mul(&t, q, &b0);
		sub(r, r, &t);
		while (is_neg(r)) {
			add_small(q, q, 1, true);
			add(r, r, b);
		}
	} else {
		/* First the high part of a, then its remainder with the rest. */
		int k = m / 2;
		mp_int a1 = part(a, k, a->used), high;
		init(&high, 8);
		div_split(&high, &t, &a1, b);
		join(&u, &t, a, k);
		div_split(q, r, &u, b);
		room(q, k); /* join reads k digits. */
		join(&t, &high, q, k);
		mp_exch(q, &t);
		mp_clear(&high);
	}
	clear2(&t, &u);
}

static mp_digit div_digit(mp_digit *q, const mp_digit *a, int n, mp_digit b)
{
	word rest = 0;
	for (int i = n - 1; i >= 0; i--) {
		rest = rest << BITS | a[i];
		mp_digit d = (mp_digit) (rest / b);
		rest -= (word) d * b;
		if (q) {
			q[i] = d;
		}
	}
	return (mp_digit) rest;
}

/* divide rounds towards 0. The remainder has the sign of a. q or r may be
 * NULL, a or b. */
static void divide(mp_int *q, mp_int *r, const mp_int *a, const mp_int *b)
{
	mp_int x, y, tq, tr;
	mp_sign qs = a->sign == b->sign ? MP_ZPOS : MP_NEG, rs = a->sign;
	if (is_zero(b)) {
		divide_by_zero();
	}
	if (mp_cmp_mag(a, b) == MP_LT) {
		if (r) {
			copy(r, a);
		}
		if (q) {
			mp_zero(q);
		}
		return;
	}
	if (b->used == 1) {
		mp_digit d = b->dp[0], rest;
		int n = a->used;
		if (q) {
			room(q, n);
		}
		rest = div_digit(q ? q->dp : NULL, a->dp, n, d);
		if (q) {
			finish(q, n, qs);
		}
		if (r) {
			set_u64(r, rest);
			if (rest) {
				r->sign = rs;
			}
		}
		return;
	}
	int shift = (BITS - mp_count_bits(b) % BITS) % BITS;
	init(&x, a->used + 2);
	init(&y, b->used);
	init2(&tq, &tr);
	mp_int am = magnitude(a), bm = magnitude(b);
	shift_left(&x, &am, (uint64_t) shift);
	shift_left(&y, &bm, (uint64_t) shift);
	div_split(&tq, &tr, &x, &y);
	if (q) {
		tq.sign = is_zero(&tq) ? MP_ZPOS : qs;
		mp_exch(q, &tq);
	}
	if (r) {
		shift_right(&tr, &tr, (uint64_t) shift);
		tr.sign = is_zero(&tr) ? MP_ZPOS : rs;
		mp_exch(r, &tr);
	}
	clear2(&x, &y);
	clear2(&tq, &tr);
}

/* modulo gives a result from 0 to |b| - 1. */
static void modulo(mp_int *r, const mp_int *a, const mp_int *b)
{
	mp_int t;
	init(&t, 8);
	divide(NULL, &t, a, b);
	if (is_neg(&t)) {
		mp_int bm = magnitude(b);
		add(&t, &t, &bm);
	}
	mp_exch(r, &t);
	mp_clear(&t);
}

enum rounding { TO_ZERO, DOWN, UP };

static void divide_rounded(mpz_ptr q, mpz_ptr r, mpz_srcptr a, mpz_srcptr b, enum rounding mode)
{
	mp_int tq, tr;
	init2(&tq, &tr);
	divide(&tq, &tr, C(a), C(b));
	if (!is_zero(&tr) && mode != TO_ZERO && (is_neg(&tr) == is_neg(C(b))) == (mode == UP)) {
		add_small(&tq, &tq, 1, mode == DOWN);
		if (mode == UP) {
			sub(&tr, &tr, C(b));
		} else {
			add(&tr, &tr, C(b));
		}
	}
	if (q) {
		mp_exch(M(q), &tq);
	}
	if (r) {
		mp_exch(M(r), &tr);
	}
	clear2(&tq, &tr);
}

void mpz_tdiv_q(mpz_ptr q, mpz_srcptr a, mpz_srcptr b)
{
	divide_rounded(q, NULL, a, b, TO_ZERO);
}

void mpz_tdiv_r(mpz_ptr r, mpz_srcptr a, mpz_srcptr b)
{
	divide_rounded(NULL, r, a, b, TO_ZERO);
}

void mpz_tdiv_qr(mpz_ptr q, mpz_ptr r, mpz_srcptr a, mpz_srcptr b)
{
	divide_rounded(q, r, a, b, TO_ZERO);
}

void mpz_fdiv_q(mpz_ptr q, mpz_srcptr a, mpz_srcptr b)
{
	divide_rounded(q, NULL, a, b, DOWN);
}

void mpz_fdiv_r(mpz_ptr r, mpz_srcptr a, mpz_srcptr b)
{
	divide_rounded(NULL, r, a, b, DOWN);
}

void mpz_fdiv_qr(mpz_ptr q, mpz_ptr r, mpz_srcptr a, mpz_srcptr b)
{
	divide_rounded(q, r, a, b, DOWN);
}

void mpz_cdiv_q(mpz_ptr q, mpz_srcptr a, mpz_srcptr b)
{
	divide_rounded(q, NULL, a, b, UP);
}

void mpz_cdiv_r(mpz_ptr r, mpz_srcptr a, mpz_srcptr b)
{
	divide_rounded(NULL, r, a, b, UP);
}

void mpz_cdiv_qr(mpz_ptr q, mpz_ptr r, mpz_srcptr a, mpz_srcptr b)
{
	divide_rounded(q, r, a, b, UP);
}

void mpz_mod(mpz_ptr r, mpz_srcptr a, mpz_srcptr b)
{
	modulo(M(r), C(a), C(b));
}

/* If b does not divide a, this rounds towards 0. GMP's result has no meaning
 * then. */
void mpz_divexact(mpz_ptr q, mpz_srcptr a, mpz_srcptr b)
{
	divide_rounded(q, NULL, a, b, TO_ZERO);
}

/* Setting and getting */

void mpz_init(mpz_ptr z)
{
	init(M(z), 8);
}

void mpz_clear(mpz_ptr z)
{
	mp_clear(M(z));
}

void mpz_set(mpz_ptr z, mpz_srcptr a)
{
	copy(M(z), C(a));
}

void mpz_set_ui(mpz_ptr z, uint64_t x)
{
	set_u64(M(z), x);
}

void mpz_set_si(mpz_ptr z, int64_t x)
{
	set_u64(M(z), x < 0 ? -(uint64_t) x : (uint64_t) x);
	if (x < 0) {
		M(z)->sign = MP_NEG;
	}
}

uint64_t mpz_get_ui(mpz_srcptr a)
{
	return low64(C(a), 0);
}

int64_t mpz_get_si(mpz_srcptr a)
{
	uint64_t x = low64(C(a), 0);
	if (is_neg(C(a))) {
		return -1 - (int64_t) ((x - 1) & INT64_MAX);
	}
	return (int64_t) (x & INT64_MAX);
}

int mpz_fits_ulong_p(mpz_srcptr a)
{
	return fits_u64(C(a));
}

int mpz_fits_slong_p(mpz_srcptr a)
{
	return mp_count_bits(C(a)) <= 64 && low64(C(a), 0) <= (uint64_t) INT64_MAX + is_neg(C(a));
}

/* As in GMP, this rounds towards 0. */
double mpz_get_d(mpz_srcptr a)
{
	int bits = mp_count_bits(C(a)), from = bits > 53 ? bits - 53 : 0;
	double d = ldexp((double) (low64(C(a), from) & ((UINT64_C(1) << 53) - 1)), from);
	return is_neg(C(a)) ? -d : d;
}

int mpz_sgn(mpz_srcptr a)
{
	return is_zero(C(a)) ? 0 : is_neg(C(a)) ? -1 : 1;
}

int mpz_odd_p(mpz_srcptr a)
{
	return is_odd(C(a));
}

int mpz_cmp(mpz_srcptr a, mpz_srcptr b)
{
	return mp_cmp(C(a), C(b));
}

int mpz_cmp_ui(mpz_srcptr a, uint64_t x)
{
	mp_digit d[SMALL_DIGITS];
	mp_int v = small(d, x);
	return mp_cmp(C(a), &v);
}

/* Strings */

/* The powers of a base for the splitting: pow[i] has 2^i times `digits`
 * digits. */
typedef struct {
	unsigned base;
	int digits;    /* that fit into an mp_digit */
	mp_digit unit; /* base^digits */
	int count;
	mp_int pow[32];
} powers;

static void powers_init(powers *p, unsigned base)
{
	p->base = base;
	p->digits = 1;
	p->unit = base;
	while ((word) p->unit * base <= MP_MASK) {
		p->unit *= base;
		p->digits++;
	}
	p->count = 1;
	init(&p->pow[0], 8);
	set_u64(&p->pow[0], p->unit);
}

static const mp_int *powers_get(powers *p, int i)
{
	while (p->count <= i) {
		init(&p->pow[p->count], 8);
		mul(&p->pow[p->count], &p->pow[p->count - 1], &p->pow[p->count - 1]);
		p->count++;
	}
	return &p->pow[i];
}

static void powers_clear(powers *p)
{
	while (p->count) {
		mp_clear(&p->pow[--p->count]);
	}
}

/* Up to 2^SMALL_LEVEL digits, the simple conversion is faster. */
#define SMALL_LEVEL 5

/* write_digits writes a, which is below base^(digits * 2^level), and returns
 * the end. Leading zeros are written if pad is set. */
static char *write_digits(char *out, const mp_int *a, powers *p, int level, bool pad, const char *alphabet)
{
	if (level > SMALL_LEVEL) {
		mp_int q, r;
		init2(&q, &r);
		divide(&q, &r, a, powers_get(p, level - 1));
		if (pad || !is_zero(&q)) {
			out = write_digits(out, &q, p, level - 1, pad, alphabet);
			pad = true;
		}
		out = write_digits(out, &r, p, level - 1, pad, alphabet);
		clear2(&q, &r);
		return out;
	}
	mp_digit d[(1 << SMALL_LEVEL) + 1];
	char text[(1 << SMALL_LEVEL) * BITS];
	int n = a->used, size = p->digits << level, at = size;
	memcpy(d, a->dp, sizeof(mp_digit) * (size_t) n);
	while (n) {
		mp_digit rest = div_digit(d, d, n, p->unit);
		while (n && d[n - 1] == 0) {
			n--;
		}
		for (int i = 0; i < p->digits && (n || rest); i++) {
			text[--at] = alphabet[rest % p->base];
			rest /= p->base;
		}
	}
	while (pad && at) {
		text[--at] = alphabet[0];
	}
	memcpy(out, text + at, (size_t) (size - at));
	return out + (size - at);
}

/* The exact number of digits, or one more. */
size_t mpz_sizeinbase(mpz_srcptr a, int base)
{
	int bits = mp_count_bits(C(a));
	if (bits == 0) {
		return 1;
	}
	if ((base & (base - 1)) == 0) {
		int log = __builtin_ctz((unsigned) base);
		return ((size_t) bits + (size_t) log - 1) / (size_t) log;
	}
	/* The margin is for the rounding. */
	return (size_t) (bits / log2(base) + 1e-6) + 1;
}

char *mpz_get_str(char *out, int base, mpz_srcptr a)
{
	const char *alphabet = "0123456789abcdefghijklmnopqrstuvwxyz";
	if (base > 36) {
		alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz";
	} else if (base < -1) {
		base = -base;
		alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ";
		if (base > 36) {
			return NULL;
		}
	} else if (base < 2) {
		base = 10;
	}
	if (base > 62) {
		return NULL;
	}

	size_t size = mpz_sizeinbase(a, base) + 2;
	char *text = out ? out : mem_alloc(size), *end = text;
	if (is_neg(C(a))) {
		*end++ = '-';
	}
	mp_int v = magnitude(C(a));
	if (is_zero(&v)) {
		*end++ = '0';
	} else if ((base & (base - 1)) == 0) {
		int log = __builtin_ctz((unsigned) base);
		for (int i = (int) mpz_sizeinbase(a, base) - 1; i >= 0; i--) {
			/* i * log is below the number of bits, so it fits. */
			*end++ = alphabet[low64(&v, i * log) & (unsigned) (base - 1)];
		}
	} else {
		powers p;
		powers_init(&p, (unsigned) base);
		/* The first level that is surely enough. */
		double unit_bits = p.digits * log2(base) * (1 - 1e-9);
		int level = 0;
		while (mp_count_bits(&v) > ldexp(unit_bits, level)) {
			level++;
		}
		end = write_digits(end, &v, &p, level, false, alphabet);
		powers_clear(&p);
	}
	*end++ = '\0';
	if (!out && (size_t) (end - text) != size) {
		text = mem_realloc(text, size, (size_t) (end - text));
	}
	return text;
}

/* read_digits sets a to n digits, the first of which is the highest. */
static void read_digits(mp_int *a, const uint8_t *text, size_t n, powers *p)
{
	size_t small_size = (size_t) p->digits << SMALL_LEVEL;
	if (n > small_size) {
		int level = SMALL_LEVEL;
		while (((size_t) p->digits << (level + 1)) < n) {
			level++;
		}
		size_t low = (size_t) p->digits << level;
		mp_int high, t;
		init2(&high, &t);
		read_digits(&high, text, n - low, p);
		read_digits(a, text + (n - low), low, p);
		mul(&t, &high, powers_get(p, level));
		add(a, a, &t);
		clear2(&high, &t);
		return;
	}
	int used = 0;
	room(a, (1 << SMALL_LEVEL) + 1);
	while (n) {
		/* The first unit has what is left over. */
		size_t count = n % (size_t) p->digits;
		if (count == 0) {
			count = (size_t) p->digits;
		}
		mp_digit value = 0, unit = 1;
		for (size_t i = 0; i < count; i++) {
			value = value * p->base + *text++;
			unit *= p->base;
		}
		n -= count;
		word carry = value;
		for (int i = 0; i < used; i++) {
			carry += (word) a->dp[i] * unit;
			a->dp[i] = (mp_digit) (carry & MP_MASK);
			carry >>= BITS;
		}
		if (carry) {
			a->dp[used++] = (mp_digit) carry;
		}
	}
	finish(a, used, MP_ZPOS);
}

static bool is_space(char c)
{
	return c == ' ' || (c >= '\t' && c <= '\r');
}

static int digit_value(char c, int base)
{
	if (c >= '0' && c <= '9') {
		return c - '0';
	}
	if (c >= 'A' && c <= 'Z') {
		return c - 'A' + 10;
	}
	if (c >= 'a' && c <= 'z') {
		return c - 'a' + (base > 36 ? 36 : 10);
	}
	return INT_MAX;
}

int mpz_set_str(mpz_ptr z, const char *s, int base)
{
	if (base != 0 && (base < 2 || base > 62)) {
		return -1;
	}
	while (is_space(*s)) {
		s++;
	}
	bool negative = *s == '-';
	s += negative;
	if (digit_value(*s, base ? base : 10) >= (base ? base : 10)) {
		return -1;
	}
	if (base == 0) {
		base = 10;
		if (*s == '0') {
			base = 8;
			s++;
			if (*s == 'x' || *s == 'X') {
				base = 16;
				s++;
			} else if (*s == 'b' || *s == 'B') {
				base = 2;
				s++;
			}
		}
	}

	size_t size = strlen(s) + 1, n = 0;
	uint8_t *digits = mem_alloc(size);
	for (; *s; s++) {
		if (is_space(*s)) {
			continue;
		}
		int d = digit_value(*s, base);
		if (d >= base) {
			mem_free(digits, size);
			return -1;
		}
		if (n || d) { /* no leading zeros */
			digits[n++] = (uint8_t) d;
		}
	}

	mp_int a;
	init(&a, 8);
	if ((base & (base - 1)) == 0) {
		int log = __builtin_ctz((unsigned) base), used = 0, held = 0;
		word hold = 0;
		room(&a, (int64_t) ((uint64_t) n * (unsigned) log / BITS + 1));
		for (size_t i = n; i--;) {
			hold |= (word) digits[i] << held;
			held += log;
			if (held >= BITS) {
				a.dp[used++] = (mp_digit) (hold & MP_MASK);
				hold >>= BITS;
				held -= BITS;
			}
		}
		a.dp[used++] = (mp_digit) hold;
		finish(&a, used, MP_ZPOS);
	} else {
		if ((double) n * log2(base) > (double) MAX_USED * BITS) {
			overflow();
		}
		powers p;
		powers_init(&p, (unsigned) base);
		read_digits(&a, digits, n, &p);
		powers_clear(&p);
	}
	mem_free(digits, size);
	if (negative && !is_zero(&a)) {
		a.sign = MP_NEG;
	}
	mp_exch(M(z), &a);
	mp_clear(&a);
	return 0;
}

/* The place of a word's byte in memory. Word 0 and byte 0 are the lowest. */
static size_t byte_at(size_t word_i, size_t byte_i, size_t count, int order, size_t size, int endian)
{
	return (order > 0 ? count - 1 - word_i : word_i) * size + (endian > 0 ? size - 1 - byte_i : byte_i);
}

void mpz_import(mpz_ptr z, size_t count, int order, size_t size, int endian, size_t nails, const void *data)
{
	const uint8_t *bytes = data;
	size_t bits = 8 * size - nails;
	mp_int a;
	word hold = 0;
	int held = 0, used = 0;
	if ((double) count * (double) bits > (double) MAX_USED * BITS) {
		overflow();
	}
	init(&a, (int) (count * bits / BITS) + 1);
	for (size_t i = 0; i < count; i++) {
		size_t left = bits;
		for (size_t j = 0; left; j++) {
			int take = left < 8 ? (int) left : 8;
			hold |= (word) (bytes[byte_at(i, j, count, order, size, endian)] & ((1 << take) - 1)) << held;
			held += take;
			left -= (size_t) take;
			if (held >= BITS) {
				a.dp[used++] = (mp_digit) (hold & MP_MASK);
				hold >>= BITS;
				held -= BITS;
			}
		}
	}
	a.dp[used++] = (mp_digit) hold;
	finish(&a, used, MP_ZPOS);
	mp_exch(M(z), &a);
	mp_clear(&a);
}

void *mpz_export(void *data, size_t *count_out, int order, size_t size, int endian, size_t nails, mpz_srcptr z)
{
	const mp_int *a = C(z);
	size_t bits = 8 * size - nails;
	size_t count = is_zero(a) ? 0 : ((size_t) mp_count_bits(a) - 1) / bits + 1;
	if (count_out) {
		*count_out = count;
	}
	if (count == 0) {
		return data;
	}
	if (!data) {
		size_t total;
		if (__builtin_mul_overflow(count, size, &total)) {
			overflow();
		}
		data = mem_alloc(total);
	}
	uint8_t *bytes = data;
	word hold = 0;
	int held = 0, next = 0;
	for (size_t i = 0; i < count; i++) {
		size_t left = bits;
		for (size_t j = 0; j < size; j++) {
			int take = left < 8 ? (int) left : 8;
			if (held < take) {
				hold |= (word) (next < a->used ? a->dp[next] : 0) << held;
				next++;
				held += BITS;
			}
			bytes[byte_at(i, j, count, order, size, endian)] = (uint8_t) (hold & (word) ((1 << take) - 1));
			hold >>= take;
			held -= take;
			left -= (size_t) take;
		}
	}
	return data;
}

/* Sums, products and bits */

void mpz_neg(mpz_ptr z, mpz_srcptr a)
{
	copy(M(z), C(a));
	if (!is_zero(M(z))) {
		M(z)->sign = is_neg(M(z)) ? MP_ZPOS : MP_NEG;
	}
}

void mpz_abs(mpz_ptr z, mpz_srcptr a)
{
	copy(M(z), C(a));
	M(z)->sign = MP_ZPOS;
}

void mpz_com(mpz_ptr z, mpz_srcptr a) /* -a - 1 */
{
	mpz_neg(z, a);
	add_small(M(z), M(z), 1, true);
}

void mpz_add(mpz_ptr z, mpz_srcptr a, mpz_srcptr b)
{
	add(M(z), C(a), C(b));
}

void mpz_add_ui(mpz_ptr z, mpz_srcptr a, uint64_t b)
{
	add_small(M(z), C(a), b, false);
}

void mpz_sub(mpz_ptr z, mpz_srcptr a, mpz_srcptr b)
{
	sub(M(z), C(a), C(b));
}

void mpz_mul(mpz_ptr z, mpz_srcptr a, mpz_srcptr b)
{
	mul(M(z), C(a), C(b));
}

void mpz_mul_2exp(mpz_ptr z, mpz_srcptr a, mp_bitcnt_t bits)
{
	shift_left(M(z), C(a), bits);
}

void mpz_fdiv_q_2exp(mpz_ptr z, mpz_srcptr a, mp_bitcnt_t bits)
{
	bool negative = is_neg(C(a));
	bool inexact = negative && bits > (uint64_t) mp_cnt_lsb(C(a));
	shift_right(M(z), C(a), bits);
	if (inexact) {
		add_small(M(z), M(z), 1, true);
	}
}

/* libtommath's bit operations do not clear the digits above a shorter result.
 * So they write to a new number. */
static void bit_operation(mpz_ptr z, mpz_srcptr a, mpz_srcptr b, mp_err (*f)(const mp_int *, const mp_int *, mp_int *))
{
	mp_int t;
	init(&t, (C(a)->used > C(b)->used ? C(a)->used : C(b)->used) + 1);
	check(f(C(a), C(b), &t));
	mp_exch(M(z), &t);
	mp_clear(&t);
}

void mpz_and(mpz_ptr z, mpz_srcptr a, mpz_srcptr b)
{
	bit_operation(z, a, b, mp_and);
}

void mpz_ior(mpz_ptr z, mpz_srcptr a, mpz_srcptr b)
{
	bit_operation(z, a, b, mp_or);
}

void mpz_xor(mpz_ptr z, mpz_srcptr a, mpz_srcptr b)
{
	bit_operation(z, a, b, mp_xor);
}

/* Negative numbers have endless ones at the top. Up to the lowest 1, -x has
 * the same bits as x. Above it, they are the opposite. */
int mpz_tstbit(mpz_srcptr z, mp_bitcnt_t i)
{
	const mp_int *a = C(z);
	bool bit = i < (uint64_t) a->used * BITS && (a->dp[i / BITS] >> (i % BITS) & 1);
	if (is_neg(a) && i > (uint64_t) mp_cnt_lsb(a)) {
		bit = !bit;
	}
	return bit;
}

static void set_bit(mpz_ptr z, mp_bitcnt_t i, bool value)
{
	mp_int *a = M(z), bit;
	if (mpz_tstbit(z, i) == value) {
		return;
	}
	if (!is_neg(a)) {
		if (i / BITS >= MAX_USED) {
			overflow();
		}
		int at = (int) (i / BITS);
		room(a, at + 1);
		a->dp[at] ^= (mp_digit) 1 << (i % BITS);
		if (at >= a->used) {
			a->used = at + 1;
		}
		mp_clamp(a);
		return;
	}
	init(&bit, 8);
	set_u64(&bit, 1);
	shift_left(&bit, &bit, i);
	if (value) {
		add(a, a, &bit);
	} else {
		sub(a, a, &bit);
	}
	mp_clear(&bit);
}

void mpz_setbit(mpz_ptr z, mp_bitcnt_t i)
{
	set_bit(z, i, true);
}

void mpz_clrbit(mpz_ptr z, mp_bitcnt_t i)
{
	set_bit(z, i, false);
}

/* find gives the first bit of |a| with that value, from a place on. */
static mp_bitcnt_t find(const mp_int *a, mp_bitcnt_t from, bool value)
{
	uint64_t end = (uint64_t) a->used * BITS;
	if (from >= end) {
		return value ? UINT64_MAX : from;
	}
	int i = (int) (from / BITS);
	mp_digit d = (value ? a->dp[i] : ~a->dp[i] & MP_MASK) >> (from % BITS);
	if (d) {
		return from + (unsigned) __builtin_ctzll(d);
	}
	while (++i < a->used) {
		d = value ? a->dp[i] : ~a->dp[i] & MP_MASK;
		if (d) {
			return (uint64_t) i * BITS + (unsigned) __builtin_ctzll(d);
		}
	}
	return value ? UINT64_MAX : end;
}

static mp_bitcnt_t scan(const mp_int *a, mp_bitcnt_t from, bool value)
{
	if (!is_neg(a)) {
		return find(a, from, value);
	}
	mp_bitcnt_t lowest = (mp_bitcnt_t) mp_cnt_lsb(a);
	if (from <= lowest) {
		if (value) {
			return lowest;
		}
		if (from < lowest) {
			return from;
		}
		from++;
	}
	return find(a, from, !value);
}

mp_bitcnt_t mpz_scan0(mpz_srcptr a, mp_bitcnt_t from)
{
	return scan(C(a), from, false);
}

mp_bitcnt_t mpz_scan1(mpz_srcptr a, mp_bitcnt_t from)
{
	return scan(C(a), from, true);
}

mp_bitcnt_t mpz_popcount(mpz_srcptr z)
{
	const mp_int *a = C(z);
	mp_bitcnt_t n = 0;
	if (is_neg(a)) {
		return UINT64_MAX;
	}
	for (int i = 0; i < a->used; i++) {
		n += (unsigned) __builtin_popcountll(a->dp[i]);
	}
	return n;
}

mp_bitcnt_t mpz_hamdist(mpz_srcptr a, mpz_srcptr b)
{
	mpz_t t;
	if (is_neg(C(a)) != is_neg(C(b))) {
		return UINT64_MAX;
	}
	mpz_init(t);
	mpz_xor(t, a, b);
	mp_bitcnt_t n = mpz_popcount(t);
	mpz_clear(t);
	return n;
}

/* Powers and roots */

void mpz_pow_ui(mpz_ptr z, mpz_srcptr base, uint64_t e)
{
	const mp_int *b = C(base);
	bool negative = is_neg(b) && (e & 1);
	mp_int odd, r;
	if (e == 0) {
		mpz_set_ui(z, 1);
		return;
	}
	if (is_zero(b)) {
		mpz_set_ui(z, 0);
		return;
	}
	init2(&odd, &r);
	int twos = mp_cnt_lsb(b);
	shift_right(&odd, b, (uint64_t) twos);
	odd.sign = MP_ZPOS;
	set_u64(&r, 1);
	if (!is_one(&odd) || twos) {
		/* The result has at least this many bits. */
		if ((double) (mp_count_bits(b) - 1) * (double) e > (double) MAX_USED * BITS) {
			overflow();
		}
	}
	if (!is_one(&odd)) {
		for (int i = 63 - __builtin_clzll(e); i >= 0; i--) {
			mul(&r, &r, &r);
			if (e >> i & 1) {
				mul(&r, &r, &odd);
			}
		}
	}
	shift_left(&r, &r, twos ? (uint64_t) twos * e : 0);
	r.sign = negative ? MP_NEG : MP_ZPOS;
	mp_exch(M(z), &r);
	clear2(&odd, &r);
}

/* The modulus p, and 2^(2 * BITS * n) / p for its n digits. */
typedef struct {
	const mp_int *p;
	mp_int inverse, q, t;
} barrett;

static void reduce(mp_int *a, barrett *b) /* 0 <= a < p^2 */
{
	int n = b->p->used;
	if (a->used < n) {
		return;
	}
	mp_int high = part(a, n - 1, a->used);
	mul(&b->q, &high, &b->inverse);
	mp_rshd(&b->q, n + 1);
	mul(&b->t, &b->q, b->p);
	sub(a, a, &b->t);
	while (mp_cmp_mag(a, b->p) != MP_LT) {
		sub(a, a, b->p);
	}
}

/* powm_big is for a large modulus, where libtommath's reductions, which are
 * quadratic, take longer than two multiplications. It wants 0 <= g < p. */
static void powm_big(mp_int *r, const mp_int *g, const mp_int *e, const mp_int *p)
{
	int bits = mp_count_bits(e), window = bits < 24 ? 1 : bits < 80 ? 3 : bits < 700 ? 4 : bits < 2000 ? 5 : 6;
	barrett b;
	mp_int odd[32], square; /* g, g^3, g^5 ... */
	b.p = p;
	init(&b.inverse, 8);
	init2(&b.q, &b.t);
	init(&square, 8);
	set_u64(&b.t, 1);
	shift_left(&b.t, &b.t, 2 * (uint64_t) p->used * BITS);
	divide(&b.inverse, NULL, &b.t, p);

	init(&odd[0], g->used);
	copy(&odd[0], g);
	if (window > 1) {
		mul(&square, g, g);
		reduce(&square, &b);
	}
	for (int i = 1; i < 1 << (window - 1); i++) {
		init(&odd[i], 8);
		mul(&odd[i], &odd[i - 1], &square);
		reduce(&odd[i], &b);
	}

	mp_int a;
	init(&a, 8);
	set_u64(&a, 1);
	for (int i = bits - 1; i >= 0;) {
		int from = i;
		if (low64(e, i) & 1) {
			from = i - window + 1 > 0 ? i - window + 1 : 0;
			while (!(low64(e, from) & 1)) {
				from++;
			}
		}
		for (int j = i; j >= from; j--) {
			mul(&a, &a, &a);
			reduce(&a, &b);
		}
		unsigned value = (unsigned) (low64(e, from) & ((UINT64_C(1) << (i - from + 1)) - 1));
		if (value) {
			mul(&a, &a, &odd[value / 2]);
			reduce(&a, &b);
		}
		i = from - 1;
	}
	mp_exch(r, &a);
	mp_clear(&a);
	for (int i = 0; i < 1 << (window - 1); i++) {
		mp_clear(&odd[i]);
	}
	clear2(&b.inverse, &square);
	clear2(&b.q, &b.t);
}

void mpz_powm(mpz_ptr z, mpz_srcptr base, mpz_srcptr exponent, mpz_srcptr modulus)
{
	mp_int e = magnitude(C(exponent)), p = magnitude(C(modulus)), g;
	if (is_zero(&p)) {
		divide_by_zero();
	}
	init(&g, 8);
	if (is_neg(C(exponent))) {
		if (!mpz_invert((mpz_ptr) &g, base, modulus)) {
			divide_by_zero();
		}
	} else {
		modulo(&g, C(base), &p);
	}
	if (is_one(&p)) {
		mp_zero(&g);
	} else if (is_zero(&e)) {
		set_u64(&g, 1);
	} else if (p.used >= BARRETT_CUTOFF) {
		powm_big(&g, &g, &e, &p);
	} else {
		check(mp_exptmod(&g, &e, &p, &g));
	}
	mp_exch(M(z), &g);
	mp_clear(&g);
}

/* The result is right, but the time depends on the numbers, unlike in GMP. */
void mpz_powm_sec(mpz_ptr z, mpz_srcptr base, mpz_srcptr exponent, mpz_srcptr modulus)
{
	mpz_powm(z, base, exponent, modulus);
}

/* Each step doubles the number of right bits. For a step from e bits to d,
 * with s = (a's bits - 1) / 2, it holds that (x - 1)^2 < a / 4^(s - d) <
 * (x + 1)^2. */
static void square_root(mp_int *root, const mp_int *a)
{
	mp_int x, t;
	if (is_zero(a)) {
		mp_zero(root);
		return;
	}
	init2(&x, &t);
	set_u64(&x, 1);
	int s = (mp_count_bits(a) - 1) / 2, d = 0;
	for (int i = s ? 31 - __builtin_clz((unsigned) s) : -1; i >= 0; i--) {
		int e = d;
		d = s >> i;
		shift_right(&t, a, (uint64_t) (2 * (int64_t) s - e - d + 1));
		divide(&t, NULL, &t, &x);
		shift_left(&x, &x, (uint64_t) (d - e - 1));
		add(&x, &x, &t);
	}
	mul(&t, &x, &x);
	if (mp_cmp_mag(&t, a) == MP_GT) {
		add_small(&x, &x, 1, true);
	}
	mp_exch(root, &x);
	clear2(&x, &t);
}

void mpz_sqrt(mpz_ptr root, mpz_srcptr a)
{
	if (is_neg(C(a))) {
		die("gmp: square root of a negative number\n");
	}
	square_root(M(root), C(a));
}

void mpz_sqrtrem(mpz_ptr root, mpz_ptr rest, mpz_srcptr a)
{
	mp_int s, r;
	if (is_neg(C(a))) {
		die("gmp: square root of a negative number\n");
	}
	init2(&s, &r);
	square_root(&s, C(a));
	mul(&r, &s, &s);
	sub(&r, C(a), &r);
	mp_exch(M(root), &s);
	mp_exch(M(rest), &r);
	clear2(&s, &r);
}

/* positive_root sets x to the root of a > 0, rounded down, by Newton's method
 * from above. A shorter root of a's top gives the start. */
static void positive_root(mp_int *x, const mp_int *a, uint64_t n)
{
	int bits = mp_count_bits(a);
	if (n >= (uint64_t) bits) {
		set_u64(x, 1);
		return;
	}
	mp_int t, y;
	init2(&t, &y);
	int root_bits = (int) (((uint64_t) bits - 1) / n) + 1;
	if (root_bits <= 40) {
		int from = bits > 64 ? bits - 64 : 0;
		double log = (log2((double) low64(a, from)) + from) / (double) n;
		set_u64(x, (uint64_t) (exp2(log) * (1 + 0x1p-40)) + 1);
	} else {
		int low = root_bits / 2 - 2;
		shift_right(&t, a, (uint64_t) low * n);
		positive_root(x, &t, n);
		add_small(x, x, 1, false);
		shift_left(x, x, (uint64_t) low);
	}
	for (;;) {
		/* y = ((n - 1) * x + a / x^(n - 1)) / n */
		mpz_pow_ui((mpz_ptr) &t, (mpz_srcptr) x, n - 1);
		divide(&t, NULL, a, &t);
		mul_small(&y, x, n - 1);
		add(&y, &y, &t);
		mp_digit d[SMALL_DIGITS];
		mp_int v = small(d, n);
		divide(&y, NULL, &y, &v);
		if (mp_cmp_mag(&y, x) != MP_LT) {
			break;
		}
		mp_exch(x, &y);
	}
	clear2(&t, &y);
}

/* root_rest sets r to the root, rounded towards 0, and rest to a - r^n. */
static void root_rest(mp_int *r, mp_int *rest, const mp_int *a, uint64_t n)
{
	if (n == 0) {
		divide_by_zero();
	}
	if (is_neg(a) && !(n & 1)) {
		die("gmp: even root of a negative number\n");
	}
	if (is_zero(a)) {
		mp_zero(r);
		mp_zero(rest);
		return;
	}
	mp_int v = magnitude(a);
	if (n == 1) {
		copy(r, &v);
	} else if (n == 2) {
		square_root(r, &v);
	} else {
		positive_root(r, &v, n);
	}
	r->sign = a->sign;
	mpz_pow_ui((mpz_ptr) rest, (mpz_srcptr) r, n);
	sub(rest, a, rest);
}

int mpz_root(mpz_ptr root, mpz_srcptr a, uint64_t n)
{
	mp_int r, rest;
	init2(&r, &rest);
	root_rest(&r, &rest, C(a), n);
	int exact = is_zero(&rest);
	if (root) {
		mp_exch(M(root), &r);
	}
	clear2(&r, &rest);
	return exact;
}

void mpz_rootrem(mpz_ptr root, mpz_ptr rest_out, mpz_srcptr a, uint64_t n)
{
	mp_int r, rest;
	init2(&r, &rest);
	root_rest(&r, &rest, C(a), n);
	mp_exch(M(root), &r);
	mp_exch(M(rest_out), &rest);
	clear2(&r, &rest);
}

static mp_digit mod_digit(const mp_int *a, mp_digit b) /* of |a| */
{
	return div_digit(NULL, a->dp, a->used, b);
}

int mpz_perfect_square_p(mpz_srcptr z)
{
	const mp_int *a = C(z);
	if (is_zero(a)) {
		return 1;
	}
	if (is_neg(a) || (mp_cnt_lsb(a) & 1)) {
		return 0;
	}
	/* Most others are no squares modulo these: 5 * 7 * 9 * 11 * 13 * 17. */
	static const uint8_t moduli[] = {5, 7, 9, 11, 13, 17};
	mp_digit rest = mod_digit(a, 765765);
	for (size_t i = 0; i < sizeof(moduli); i++) {
		unsigned m = moduli[i], x = (unsigned) (rest % m), y = 0;
		while (y < m && y * y % m != x) {
			y++;
		}
		if (y == m) {
			return 0;
		}
	}
	return mpz_root(NULL, z, 2);
}

/* Primes */

static uint32_t pow_mod32(uint64_t b, uint32_t e, uint32_t m) /* m is not 0 */
{
	uint64_t r = 1 % m;
	for (b %= m; e; e >>= 1) {
		if (e & 1) {
			r = r * b % m;
		}
		b = b * b % m;
	}
	return (uint32_t) r;
}

/* is_prime32 is Miller and Rabin's test. With these bases it is exact. */
static bool is_prime32(uint32_t n)
{
	static const uint8_t bases[] = {2, 7, 61};
	if (n < 2 || (n % 2 == 0 && n != 2)) {
		return false;
	}
	int s = __builtin_ctz(n - 1 ? n - 1 : 1);
	for (size_t i = 0; i < sizeof(bases) && n > 2; i++) {
		if (bases[i] == n) {
			return true;
		}
		uint64_t x = pow_mod32(bases[i], (n - 1) >> s, n);
		bool passed = x == 1 || x == n - 1;
		for (int j = 1; j < s && !passed; j++) {
			x = x * x % n;
			passed = x == n - 1;
		}
		if (!passed) {
			return false;
		}
	}
	return true;
}

static uint32_t next_prime32(uint32_t n) /* far from the end of the range */
{
	do {
		n++;
	} while (!is_prime32(n));
	return n;
}

/* miller_rabin tells whether n - 1 = d * 2^s passes for a base. */
static bool miller_rabin(const mp_int *n, const mp_int *base)
{
	mp_int last, x;
	bool passed;
	init2(&last, &x);
	add_small(&last, n, 1, true);
	int s = mp_cnt_lsb(&last);
	shift_right(&x, &last, (uint64_t) s);
	mpz_powm((mpz_ptr) &x, (mpz_srcptr) base, (mpz_srcptr) &x, (mpz_srcptr) n);
	passed = is_one(&x) || mp_cmp_mag(&x, &last) == MP_EQ;
	for (int i = 1; i < s && !passed; i++) {
		mul(&x, &x, &x);
		modulo(&x, &x, n);
		passed = mp_cmp_mag(&x, &last) == MP_EQ;
	}
	clear2(&last, &x);
	return passed;
}

/* lucas is the extra strong Lucas test. See Grantham, "Frobenius
 * pseudoprimes", and Baillie and Wagstaff. n is odd and not a square. */
static bool lucas(const mp_int *n)
{
	mp_int d, v, w, t, two;
	uint32_t p = 3;
	bool passed = false;
	init2(&d, &v);
	init2(&w, &t);
	init(&two, 8);
	for (;; p++) { /* until (p^2 - 4 | n) is -1 */
		set_u64(&d, (uint64_t) p * p - 4);
		int j = mpz_jacobi((mpz_srcptr) &d, (mpz_srcptr) n);
		if (j < 0) {
			break;
		}
		modulo(&t, &d, n);
		if (j == 0 && !is_zero(&t)) {
			goto done; /* They have a factor in common. */
		}
	}
	add_small(&d, n, 1, false);
	int s = mp_cnt_lsb(&d);
	shift_right(&d, &d, (uint64_t) s);

	/* v and w are V(k) and V(k + 1), for the top bits k of d. */
	set_u64(&two, 2);
	set_u64(&v, 2);
	set_u64(&w, p);
	for (int i = mp_count_bits(&d) - 1; i >= 0; i--) {
		bool bit = low64(&d, i) & 1;
		mul(&t, &v, &w);
		add_small(&t, &t, p, true);
		modulo(bit ? &v : &w, &t, n);
		mp_int *same = bit ? &w : &v;
		mul(same, same, same);
		sub(same, same, &two);
		modulo(same, same, n);
	}
	/* U(d) = 0 with V(d) = 2 or -2. U is (2 * V(d + 1) - p * V(d)) / D. */
	mul_small(&t, &w, 2);
	mul_small(&w, &v, p);
	sub(&t, &t, &w);
	modulo(&t, &t, n);
	if (is_zero(&t)) {
		add(&w, &v, &two);
		passed = mp_cmp_mag(&v, &two) == MP_EQ || mp_cmp_mag(&w, n) == MP_EQ;
	}
	for (int i = 0; i < s && !passed; i++) {
		passed = is_zero(&v);
		mul(&v, &v, &v);
		sub(&v, &v, &two);
		modulo(&v, &v, n);
	}
done:
	clear2(&d, &v);
	clear2(&w, &t);
	mp_clear(&two);
	return passed;
}

/* prime_test is the test of Baillie, Pomerance, Selfridge and Wagstaff. No
 * composite number is known that passes. n > 2^32 has no small factors. */
static bool prime_test(const mp_int *n)
{
	mp_digit d[SMALL_DIGITS];
	mp_int two = small(d, 2);
	return miller_rabin(n, &two) && !mpz_perfect_square_p((mpz_srcptr) n) && lucas(n);
}

/* GMP calls primes up to this one certain. */
#define CERTAIN UINT64_C(0x8bffffffffff7)

static int certainty(const mp_int *prime)
{
	return fits_u64(prime) && low64(prime, 0) <= CERTAIN ? 2 : 1;
}

int mpz_probab_prime_p(mpz_srcptr z, int reps)
{
	mp_int n = magnitude(C(z));
	if (mp_count_bits(&n) <= 32) {
		return is_prime32((uint32_t) low64(&n, 0)) ? 2 : 0;
	}
	if (!is_odd(&n)) {
		return 0;
	}
	uint32_t limit = n.used < 20 ? 200 : 2000;
	for (uint32_t p = 3; p < limit;) {
		/* several primes at once */
		uint32_t product = 1, first = p;
		while (p < limit && (uint64_t) product * p < (1 << 28)) {
			product *= p;
			p = next_prime32(p);
		}
		uint32_t rest = (uint32_t) mod_digit(&n, product);
		for (uint32_t q = first; q < p; q = next_prime32(q)) {
			if (rest % q == 0) {
				return 0;
			}
		}
	}
	if (!prime_test(&n)) {
		return 0;
	}
	int certain = certainty(&n);
	/* The test counts for 24 rounds, as GMP's manual says. */
	if (certain == 1 && reps > 24) {
		gmp_randstate_t state;
		mpz_t base;
		gmp_randinit_mt(state);
		gmp_randseed(state, (mpz_srcptr) &n);
		mpz_init(base);
		for (int i = 24; i < reps && certain; i++) {
			do {
				mpz_urandomm(base, state, (mpz_srcptr) &n);
			} while (mpz_cmp_ui(base, 1) <= 0);
			if (!miller_rabin(&n, C(base))) {
				certain = 0;
			}
		}
		mpz_clear(base);
	}
	return certain;
}

/* near_prime finds the prime next to a > 2^32, up or down. A sieve removes
 * most of the candidates, which are odd. */
static void near_prime(mp_int *r, const mp_int *a, bool up)
{
	int bits = mp_count_bits(a);
	int size = bits < 200 ? 200 : bits > 8000 ? 8000 : bits;
	uint32_t limit = bits < 200 ? 400 : bits > 4000 ? 40000 : (uint32_t) bits * 10;
	uint8_t *composite = mem_alloc((size_t) size);
	mp_int start, n;
	init2(&start, &n);
	add_small(&start, a, is_odd(a) ? 2 : 1, !up);
	for (bool found = false; !found;) {
		memset(composite, 0, (size_t) size);
		for (uint32_t p = 3; p < limit; p = next_prime32(p)) {
			/* start + 2 * i, or start - 2 * i, is 0 modulo p */
			uint32_t rest = (uint32_t) mod_digit(&start, p);
			if (up && rest) {
				rest = p - rest;
			}
			for (uint32_t i = rest % 2 ? (rest + p) / 2 : rest / 2; i < (uint32_t) size; i += p) {
				composite[i] = 1;
			}
		}
		for (int i = 0; i < size && !found; i++) {
			if (!composite[i]) {
				add_small(&n, &start, 2 * (uint64_t) i, !up);
				found = prime_test(&n);
			}
		}
		add_small(&start, &start, 2 * (uint64_t) size, !up);
	}
	mp_exch(r, &n);
	clear2(&start, &n);
	mem_free(composite, (size_t) size);
}

void mpz_nextprime(mpz_ptr z, mpz_srcptr a)
{
	if (is_neg(C(a)) || mpz_cmp_ui(a, 2) < 0) {
		mpz_set_ui(z, 2);
	} else if (mpz_cmp_ui(a, 4294967291) < 0) { /* the last one below 2^32 */
		mpz_set_ui(z, next_prime32((uint32_t) mpz_get_ui(a)));
	} else if (mpz_cmp_ui(a, 4294967311) < 0) { /* the first one above */
		mpz_set_ui(z, 4294967311);
	} else {
		near_prime(M(z), C(a), true);
	}
}

int mpz_prevprime(mpz_ptr z, mpz_srcptr a)
{
	if (mpz_cmp_ui(a, 2) <= 0) {
		return 0;
	}
	if (mpz_cmp_ui(a, 4294967311) > 0) {
		near_prime(M(z), C(a), false);
		return certainty(C(z));
	}
	uint32_t n = mpz_cmp_ui(a, UINT32_MAX) > 0 ? UINT32_MAX : (uint32_t) mpz_get_ui(a);
	do {
		n--;
	} while (!is_prime32(n));
	mpz_set_ui(z, n);
	return 2;
}

int mpz_perfect_power_p(mpz_srcptr z)
{
	const mp_int *a = C(z);
	bool result = false;
	if (is_zero(a) || is_one(a)) {
		return 1;
	}
	/* The exponent divides how often each prime occurs. */
	mp_int v;
	init(&v, a->used);
	unsigned common = (unsigned) mp_cnt_lsb(a);
	shift_right(&v, a, common);
	v.sign = MP_ZPOS;
	uint32_t limit = 1000;
	for (uint32_t p = 3; p < limit && common != 1 && !is_one(&v); p = next_prime32(p)) {
		unsigned count = 0;
		while (mod_digit(&v, p) == 0) {
			int n = v.used;
			div_digit(v.dp, v.dp, n, p);
			mp_clamp(&v);
			count++;
		}
		while (count) { /* the greatest common divisor */
			unsigned t = common % count;
			common = count;
			count = t;
		}
	}
	/* What is left has only primes above 2^9. */
	unsigned last = common ? common : (unsigned) mp_count_bits(&v) / 9 + 1;
	if (common == 1) {
		last = 0;
	}
	for (uint32_t p = is_neg(a) ? 3 : 2; p <= last && !result; p = next_prime32(p)) {
		if (common % p) {
			continue;
		}
		if (is_one(&v)) {
			result = true;
			break;
		}
		/* A power of p is a power of p modulo primes q = 1 (mod p) too. */
		bool possible = true;
		uint32_t q = 1;
		for (int i = 0; i < 3 && possible && p < 10000; i++) {
			do {
				q += p;
			} while (!is_prime32(q));
			uint32_t rest = (uint32_t) mod_digit(&v, q);
			possible = rest == 0 || pow_mod32(rest, (q - 1) / p, q) == 1;
		}
		result = possible && mpz_root(NULL, (mpz_srcptr) &v, p);
	}
	mp_clear(&v);
	return result;
}

/* Common divisors */

/* step sets (x, y) to (a * x + b * y, c * x + d * y), of n digits each. */
static void step(mp_int *x, mp_int *y, int n, const int64_t f[4])
{
	sword cx = 0, cy = 0;
	for (int i = 0; i < n; i++) {
		sword xi = x->dp[i], yi = y->dp[i];
		cx += f[0] * xi + f[1] * yi;
		cy += f[2] * xi + f[3] * yi;
		x->dp[i] = (mp_digit) cx & MP_MASK;
		y->dp[i] = (mp_digit) cy & MP_MASK;
		cx >>= BITS;
		cy >>= BITS;
	}
	finish(x, n, MP_ZPOS);
	finish(y, n, MP_ZPOS);
}

/* gcd is Euclid's algorithm with Lehmer's shortcut: most quotients come from
 * the top 62 bits. It sets g to gcd(|a|, |b|). If s is given, s * |a| = g
 * (mod |b|). */
static void gcd(mp_int *g, mp_int *s, const mp_int *a, const mp_int *b)
{
	const int64_t limit = BITS < 31 ? MP_MASK : INT32_MAX;
	mp_int u, v, s0, s1, q, t;
	init(&u, a->used + 1);
	init(&v, b->used + 1);
	init2(&s0, &s1);
	init2(&q, &t);
	copy(&u, a);
	copy(&v, b);
	u.sign = v.sign = MP_ZPOS;
	set_u64(&s0, 1);
	bool negative = false; /* the sign of s0. s1 has the other one. */
	while (!is_zero(&v)) {
		int bits = mp_count_bits(&u), from = bits > 62 ? bits - 62 : 0;
		if (!s && from == 0 && mp_count_bits(&v) <= 62) {
			uint64_t x = low64(&u, 0), y = low64(&v, 0);
			while (y) {
				uint64_t r = x % y;
				x = y;
				y = r;
			}
			set_u64(&u, x);
			break;
		}
		int64_t x = (int64_t) low64(&u, from), y = (int64_t) low64(&v, from);
		int64_t f[4] = {1, 0, 0, 1};
		bool odd = false;
		if (mp_cmp_mag(&u, &v) == MP_LT) {
			y = 0;
		}
		while (y + f[2] > 0 && y + f[3] > 0) {
			int64_t quotient = (x + f[0]) / (y + f[2]);
			if (quotient != (x + f[1]) / (y + f[3]) || quotient > limit) {
				break;
			}
			int64_t c = f[0] - quotient * f[2], d = f[1] - quotient * f[3], r = x - quotient * y;
			if (c > limit || c < -limit || d > limit || d < -limit) {
				break;
			}
			f[0] = f[2];
			f[1] = f[3];
			f[2] = c;
			f[3] = d;
			x = y;
			y = r;
			odd = !odd;
		}
		if (f[1] == 0) {
			divide(&q, &t, &u, &v);
			mp_exch(&u, &v);
			mp_exch(&v, &t);
			if (s) {
				mul(&t, &q, &s1);
				add(&t, &t, &s0);
				mp_exch(&s0, &s1);
				mp_exch(&s1, &t);
				negative = !negative;
			}
			continue;
		}
		room(&v, u.used);
		step(&u, &v, u.used, f);
		if (s) {
			/* The signs of the factors differ, and so do those of s0 and
			 * s1. So the magnitudes add up. */
			for (int i = 0; i < 4; i++) {
				f[i] = f[i] < 0 ? -f[i] : f[i];
			}
			int n = (s0.used > s1.used ? s0.used : s1.used) + 2;
			room(&s0, n);
			room(&s1, n);
			step(&s0, &s1, n, f);
			negative = negative != odd;
		}
	}
	if (s) {
		s0.sign = negative && !is_zero(&s0) ? MP_NEG : MP_ZPOS;
		mp_exch(s, &s0);
	}
	mp_exch(g, &u);
	clear2(&u, &v);
	clear2(&s0, &s1);
	clear2(&q, &t);
}

void mpz_gcd(mpz_ptr g, mpz_srcptr a, mpz_srcptr b)
{
	gcd(M(g), NULL, C(a), C(b));
}

/* The manual defines s and t: they are the smallest, and there are rules for
 * the cases with two solutions. */
void mpz_gcdext(mpz_ptr g_out, mpz_ptr s_out, mpz_ptr t_out, mpz_srcptr a, mpz_srcptr b)
{
	mp_int g, s, t, bg, am = magnitude(C(a)), bm = magnitude(C(b));
	bool a_neg = is_neg(C(a)), b_neg = is_neg(C(b));
	init2(&g, &s);
	init2(&t, &bg);
	if (is_zero(&bm)) {
		copy(&g, &am);
		set_u64(&s, !is_zero(&am));
	} else {
		gcd(&g, &s, &am, &bm);
		/* s modulo b / g, from -b / 2g (not included) to b / 2g */
		divide(&bg, NULL, &bm, &g);
		modulo(&s, &s, &bg);
		mul_small(&t, &s, 2);
		if (mp_cmp_mag(&t, &bg) == MP_GT) {
			sub(&s, &s, &bg);
		}
		mul(&t, &s, &am);
		sub(&t, &g, &t);
		divide(&t, NULL, &t, &bm);
	}
	if (a_neg && !is_zero(&s)) {
		s.sign = is_neg(&s) ? MP_ZPOS : MP_NEG;
	}
	if (b_neg && !is_zero(&t)) {
		t.sign = is_neg(&t) ? MP_ZPOS : MP_NEG;
	}
	if (t_out) {
		mp_exch(M(t_out), &t);
	}
	if (s_out) {
		mp_exch(M(s_out), &s);
	}
	if (g_out) {
		mp_exch(M(g_out), &g);
	}
	clear2(&g, &s);
	clear2(&t, &bg);
}

int mpz_invert(mpz_ptr z, mpz_srcptr a, mpz_srcptr b)
{
	mp_int g, s, t;
	if (is_zero(C(b))) {
		return 0;
	}
	init2(&g, &s);
	init(&t, 8);
	modulo(&t, C(a), C(b));
	gcd(&g, &s, &t, C(b));
	int found = is_one(&g);
	if (found) {
		modulo(M(z), &s, C(b));
	}
	clear2(&g, &s);
	mp_clear(&t);
	return found;
}

void mpz_lcm(mpz_ptr z, mpz_srcptr a, mpz_srcptr b)
{
	mp_int g;
	if (is_zero(C(a)) || is_zero(C(b))) {
		mpz_set_ui(z, 0);
		return;
	}
	init(&g, 8);
	gcd(&g, NULL, C(a), C(b));
	divide(&g, NULL, C(a), &g);
	mul(M(z), &g, C(b));
	M(z)->sign = MP_ZPOS;
	mp_clear(&g);
}

int mpz_jacobi(mpz_srcptr a, mpz_srcptr b)
{
	int result;
	check(mp_kronecker(C(a), C(b), &result));
	return result;
}

/* Factorials and binomials */

/* product multiplies first, first + stride ... of which there are n > 0. */
static void product(mp_int *r, uint64_t first, uint64_t stride, uint64_t n)
{
	if (n <= 8) {
		set_u64(r, first);
		while (--n) {
			first += stride;
			mul_small(r, r, first);
		}
		return;
	}
	mp_int t;
	init(&t, 8);
	product(r, first, stride, n / 2);
	product(&t, first + n / 2 * stride, stride, n - n / 2);
	mul(r, r, &t);
	mp_clear(&t);
}

void mpz_fac_ui(mpz_ptr z, uint64_t n)
{
	/* n! has more than 2^31 bits from here on. */
	if (n > 100000000) {
		overflow();
	}
	/* n! is 2^(n - popcount(n)) times all odd numbers up to n, up to n / 2,
	 * up to n / 4 ... */
	mp_int r, odd, t;
	init2(&r, &odd);
	init(&t, 8);
	set_u64(&r, 1);
	set_u64(&odd, 1);
	uint64_t done = 1; /* the odd numbers up to it are in odd */
	for (int i = n ? 63 - __builtin_clzll(n) : -1; i >= 0; i--) {
		uint64_t last = ((n >> i) - 1) | 1;
		if (last > done) {
			product(&t, done + 2, 2, (last - done) / 2);
			mul(&odd, &odd, &t);
			done = last;
		}
		mul(&r, &r, &odd);
	}
	shift_left(&r, &r, n - (unsigned) __builtin_popcountll(n));
	mp_exch(M(z), &r);
	clear2(&r, &odd);
	mp_clear(&t);
}

/* big_product multiplies first, first + 1 ... of which there are n > 0. */
static void big_product(mp_int *r, const mp_int *first, uint64_t n)
{
	if (n == 1) {
		copy(r, first);
		return;
	}
	mp_int t, middle;
	init2(&t, &middle);
	big_product(&t, first, n / 2);
	add_small(&middle, first, n / 2, false);
	big_product(r, &middle, n - n / 2);
	mul(r, r, &t);
	clear2(&t, &middle);
}

void mpz_bin_ui(mpz_ptr z, mpz_srcptr n_in, uint64_t k)
{
	mp_int n, top;
	bool negative = false;
	init2(&n, &top);
	copy(&n, C(n_in));
	if (is_neg(&n)) {
		/* bin(-n, k) = (-1)^k * bin(n + k - 1, k) */
		negative = k & 1;
		n.sign = MP_ZPOS;
		add_small(&n, &n, k, false);
		add_small(&n, &n, 1, true);
	}
	if (fits_u64(&n)) {
		uint64_t small_n = low64(&n, 0);
		if (k > small_n) {
			mpz_set_ui(z, 0);
			clear2(&n, &top);
			return;
		}
		if (k > small_n - k) {
			k = small_n - k;
		}
	}
	if (k == 0) {
		set_u64(&top, 1);
	} else {
		/* The product below has at least k * (log2(n) - 1) bits. */
		if ((double) k * (mp_count_bits(&n) - 2) > (double) MAX_USED * BITS) {
			overflow();
		}
		add_small(&n, &n, k - 1, true);
		big_product(&top, &n, k);
		mpz_fac_ui((mpz_ptr) &n, k);
		divide(&top, NULL, &top, &n);
	}
	top.sign = negative ? MP_NEG : MP_ZPOS;
	mp_exch(M(z), &top);
	clear2(&n, &top);
}

/* Random numbers: the MT19937 of Matsumoto and Nishimura, "Mersenne Twister",
 * 1998. GMP has the same, and takes its words in the same way, but does not
 * document how it gets the state from a seed. So this uses the seeding that
 * the authors published in 2002, init_by_array. */

#define MT_WORDS 624

static void seed_words(gmp_randstate_ptr state, const uint32_t *key, size_t n)
{
	uint32_t *w = state->_mp_words;
	size_t i = 1, j = 0;
	w[0] = 19650218;
	for (uint32_t k = 1; k < MT_WORDS; k++) {
		w[k] = 1812433253 * (w[k - 1] ^ w[k - 1] >> 30) + k;
	}
	for (size_t k = n > MT_WORDS ? n : MT_WORDS; k; k--) {
		w[i] = (w[i] ^ (w[i - 1] ^ w[i - 1] >> 30) * 1664525) + key[j] + (uint32_t) j;
		if (++i == MT_WORDS) {
			w[0] = w[MT_WORDS - 1];
			i = 1;
		}
		if (++j == n) {
			j = 0;
		}
	}
	for (int k = MT_WORDS - 1; k; k--) {
		w[i] = (w[i] ^ (w[i - 1] ^ w[i - 1] >> 30) * 1566083941) - (uint32_t) i;
		if (++i == MT_WORDS) {
			w[0] = w[MT_WORDS - 1];
			i = 1;
		}
	}
	w[0] = 0x80000000;
	state->_mp_next = MT_WORDS;
}

static uint32_t next_word(gmp_randstate_ptr state)
{
	uint32_t *w = state->_mp_words;
	if (state->_mp_next == MT_WORDS) {
		for (int i = 0; i < MT_WORDS; i++) {
			uint32_t y = (w[i] & 0x80000000) | (w[(i + 1) % MT_WORDS] & 0x7fffffff);
			w[i] = w[(i + 397) % MT_WORDS] ^ y >> 1 ^ (y & 1 ? 0x9908b0df : 0);
		}
		state->_mp_next = 0;
	}
	uint32_t y = w[state->_mp_next++];
	y ^= y >> 11;
	y ^= y << 7 & 0x9d2c5680;
	y ^= y << 15 & 0xefc60000;
	return y ^ y >> 18;
}

void gmp_randinit_mt(gmp_randstate_ptr state)
{
	gmp_randseed_ui(state, 5489);
}

void gmp_randclear(gmp_randstate_ptr state)
{
	memset(state, 0, sizeof(*state));
	state->_mp_next = MT_WORDS;
}

void gmp_randseed_ui(gmp_randstate_ptr state, uint64_t seed)
{
	mpz_t z;
	mpz_init(z);
	mpz_set_ui(z, seed);
	gmp_randseed(state, z);
	mpz_clear(z);
}

void gmp_randseed(gmp_randstate_ptr state, mpz_srcptr seed)
{
	/* The words of |seed|, then one for their number and the sign. Without
	 * that, seeds such as 2 and 2^32 + 2 give the same state. */
	size_t count = (size_t) mp_count_bits(C(seed)) / 32 + 2, size = 4 * count, n;
	uint32_t *key = mem_alloc(size);
	mpz_export(key, &n, -1, 4, 0, 0, seed);
	key[n] = (uint32_t) n * 2 + is_neg(C(seed));
	n++;
	seed_words(state, key, n);
	mem_free(key, size);
}

void mpz_urandomb(mpz_ptr z, gmp_randstate_ptr state, mp_bitcnt_t bits)
{
	if (bits / BITS >= MAX_USED) {
		overflow();
	}
	mp_int a;
	word hold = 0;
	int held = 0, used = 0;
	init(&a, (int) (bits / BITS) + 2);
	while (bits) {
		uint32_t x = next_word(state);
		int take = bits < 32 ? (int) bits : 32;
		if (take < 32) {
			x &= ((uint32_t) 1 << take) - 1;
		}
		hold |= (word) x << held;
		held += take;
		bits -= (unsigned) take;
		while (held >= BITS) {
			a.dp[used++] = (mp_digit) (hold & MP_MASK);
			hold >>= BITS;
			held -= BITS;
		}
	}
	a.dp[used++] = (mp_digit) hold;
	finish(&a, used, MP_ZPOS);
	mp_exch(M(z), &a);
	mp_clear(&a);
}

void mpz_urandomm(mpz_ptr z, gmp_randstate_ptr state, mpz_srcptr n)
{
	mp_int limit, a;
	if (is_zero(C(n))) {
		divide_by_zero();
	}
	init2(&limit, &a);
	add_small(&limit, C(n), 1, !is_neg(C(n)));
	mp_bitcnt_t bits = (mp_bitcnt_t) mp_count_bits(&limit);
	do {
		mpz_urandomb((mpz_ptr) &a, state, bits);
	} while (mp_cmp_mag(&a, &limit) == MP_GT);
	mp_exch(M(z), &a);
	clear2(&limit, &a);
}
