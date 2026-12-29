/* GOPHPER: the part of GMP's interface that PHP's ext/gmp uses, on top of
 * libtommath. GMP itself is under the LGPL. See gophper_gmp.c.
 *
 * GMP's "long" is 64 bits here, as it is where PHP has 64-bit integers. In
 * wasm32, C's long has only 32. */
#ifndef GOPHPER_GMP_H
#define GOPHPER_GMP_H

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

/* The version of GMP whose behaviour this follows. */
#define __GNU_MP_VERSION 6
#define __GNU_MP_VERSION_MINOR 3
#define __GNU_MP_VERSION_PATCHLEVEL 0
#define __GNU_MP__ 6

/* PHP shows this in error messages, and checks its limits against it. */
#define GMP_NUMB_BITS 64
#define GMP_LIMB_BITS 64
#define GMP_NAIL_BITS 0

typedef uint64_t mp_limb_t;
typedef uint64_t mp_bitcnt_t;

/* The same layout as libtommath's mp_int. Only gophper_gmp.c looks inside. */
typedef struct {
	int _mp_used, _mp_alloc;
	int _mp_neg;
	void *_mp_d;
} __mpz_struct;
typedef __mpz_struct mpz_t[1];
typedef __mpz_struct *mpz_ptr;
typedef const __mpz_struct *mpz_srcptr;

typedef struct {
	uint32_t _mp_words[624];
	int _mp_next;
} __gmp_randstate_struct;
typedef __gmp_randstate_struct gmp_randstate_t[1];
typedef __gmp_randstate_struct *gmp_randstate_ptr;

/* As in GMP, the symbols have other names than the functions. */
#define gmp_version __gmp_version
#define mp_set_memory_functions __gmp_set_memory_functions
#define mp_get_memory_functions __gmp_get_memory_functions
#define gmp_randinit_mt __gmp_randinit_mt
#define gmp_randseed __gmp_randseed
#define gmp_randseed_ui __gmp_randseed_ui
#define gmp_randclear __gmp_randclear
#define mpz_init __gmpz_init
#define mpz_clear __gmpz_clear
#define mpz_set __gmpz_set
#define mpz_set_si __gmpz_set_si
#define mpz_set_ui __gmpz_set_ui
#define mpz_set_str __gmpz_set_str
#define mpz_get_si __gmpz_get_si
#define mpz_get_ui __gmpz_get_ui
#define mpz_get_d __gmpz_get_d
#define mpz_get_str __gmpz_get_str
#define mpz_sizeinbase __gmpz_sizeinbase
#define mpz_fits_slong_p __gmpz_fits_slong_p
#define mpz_fits_si_p __gmpz_fits_slong_p
#define mpz_fits_ulong_p __gmpz_fits_ulong_p
#define mpz_fits_ui_p __gmpz_fits_ulong_p
#define mpz_cmp __gmpz_cmp
#define mpz_cmp_ui __gmpz_cmp_ui
#define mpz_sgn __gmpz_sgn
#define mpz_odd_p __gmpz_odd_p
#define mpz_even_p(z) (!mpz_odd_p(z))
#define mpz_neg __gmpz_neg
#define mpz_abs __gmpz_abs
#define mpz_com __gmpz_com
#define mpz_add __gmpz_add
#define mpz_add_ui __gmpz_add_ui
#define mpz_sub __gmpz_sub
#define mpz_mul __gmpz_mul
#define mpz_mul_2exp __gmpz_mul_2exp
#define mpz_tdiv_q __gmpz_tdiv_q
#define mpz_tdiv_r __gmpz_tdiv_r
#define mpz_tdiv_qr __gmpz_tdiv_qr
#define mpz_fdiv_q __gmpz_fdiv_q
#define mpz_fdiv_r __gmpz_fdiv_r
#define mpz_fdiv_qr __gmpz_fdiv_qr
#define mpz_fdiv_q_2exp __gmpz_fdiv_q_2exp
#define mpz_cdiv_q __gmpz_cdiv_q
#define mpz_cdiv_r __gmpz_cdiv_r
#define mpz_cdiv_qr __gmpz_cdiv_qr
#define mpz_mod __gmpz_mod
#define mpz_divexact __gmpz_divexact
#define mpz_and __gmpz_and
#define mpz_ior __gmpz_ior
#define mpz_xor __gmpz_xor
#define mpz_setbit __gmpz_setbit
#define mpz_clrbit __gmpz_clrbit
#define mpz_tstbit __gmpz_tstbit
#define mpz_scan0 __gmpz_scan0
#define mpz_scan1 __gmpz_scan1
#define mpz_popcount __gmpz_popcount
#define mpz_hamdist __gmpz_hamdist
#define mpz_pow_ui __gmpz_pow_ui
#define mpz_powm __gmpz_powm
#define mpz_powm_sec __gmpz_powm_sec
#define mpz_sqrt __gmpz_sqrt
#define mpz_sqrtrem __gmpz_sqrtrem
#define mpz_root __gmpz_root
#define mpz_rootrem __gmpz_rootrem
#define mpz_perfect_square_p __gmpz_perfect_square_p
#define mpz_perfect_power_p __gmpz_perfect_power_p
#define mpz_probab_prime_p __gmpz_probab_prime_p
#define mpz_nextprime __gmpz_nextprime
#define mpz_prevprime __gmpz_prevprime
#define mpz_gcd __gmpz_gcd
#define mpz_gcdext __gmpz_gcdext
#define mpz_lcm __gmpz_lcm
#define mpz_invert __gmpz_invert
#define mpz_jacobi __gmpz_jacobi
#define mpz_legendre __gmpz_jacobi
#define mpz_kronecker __gmpz_jacobi
#define mpz_fac_ui __gmpz_fac_ui
#define mpz_bin_ui __gmpz_bin_ui
#define mpz_import __gmpz_import
#define mpz_export __gmpz_export
#define mpz_urandomb __gmpz_urandomb
#define mpz_urandomm __gmpz_urandomm

extern const char *const gmp_version;

/* NULL stands for the C library's function. The functions must not return
 * NULL. They are used by libtommath too, if it was built for that. */
void mp_set_memory_functions(void *(*)(size_t), void *(*)(void *, size_t, size_t), void (*)(void *, size_t));
void mp_get_memory_functions(void *(**)(size_t), void *(**)(void *, size_t, size_t), void (**)(void *, size_t));

/* An MT19937, but its seeding is not GMP's: the sequences differ. */
void gmp_randinit_mt(gmp_randstate_ptr);
void gmp_randseed(gmp_randstate_ptr, mpz_srcptr);
void gmp_randseed_ui(gmp_randstate_ptr, uint64_t);
void gmp_randclear(gmp_randstate_ptr);
void mpz_urandomb(mpz_ptr, gmp_randstate_ptr, mp_bitcnt_t);
void mpz_urandomm(mpz_ptr, gmp_randstate_ptr, mpz_srcptr);

void mpz_init(mpz_ptr);
void mpz_clear(mpz_ptr);
void mpz_set(mpz_ptr, mpz_srcptr);
void mpz_set_si(mpz_ptr, int64_t);
void mpz_set_ui(mpz_ptr, uint64_t);
int mpz_set_str(mpz_ptr, const char *, int);
void mpz_import(mpz_ptr, size_t, int, size_t, int, size_t, const void *);

int64_t mpz_get_si(mpz_srcptr);
uint64_t mpz_get_ui(mpz_srcptr);
double mpz_get_d(mpz_srcptr);
char *mpz_get_str(char *, int, mpz_srcptr);
void *mpz_export(void *, size_t *, int, size_t, int, size_t, mpz_srcptr);
size_t mpz_sizeinbase(mpz_srcptr, int);
int mpz_fits_slong_p(mpz_srcptr);
int mpz_fits_ulong_p(mpz_srcptr);

int mpz_cmp(mpz_srcptr, mpz_srcptr);
int mpz_cmp_ui(mpz_srcptr, uint64_t);
int mpz_sgn(mpz_srcptr);
int mpz_odd_p(mpz_srcptr);

void mpz_neg(mpz_ptr, mpz_srcptr);
void mpz_abs(mpz_ptr, mpz_srcptr);
void mpz_com(mpz_ptr, mpz_srcptr);
void mpz_add(mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_add_ui(mpz_ptr, mpz_srcptr, uint64_t);
void mpz_sub(mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_mul(mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_mul_2exp(mpz_ptr, mpz_srcptr, mp_bitcnt_t);

void mpz_tdiv_q(mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_tdiv_r(mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_tdiv_qr(mpz_ptr, mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_fdiv_q(mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_fdiv_r(mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_fdiv_qr(mpz_ptr, mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_fdiv_q_2exp(mpz_ptr, mpz_srcptr, mp_bitcnt_t);
void mpz_cdiv_q(mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_cdiv_r(mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_cdiv_qr(mpz_ptr, mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_mod(mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_divexact(mpz_ptr, mpz_srcptr, mpz_srcptr);

void mpz_and(mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_ior(mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_xor(mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_setbit(mpz_ptr, mp_bitcnt_t);
void mpz_clrbit(mpz_ptr, mp_bitcnt_t);
int mpz_tstbit(mpz_srcptr, mp_bitcnt_t);
mp_bitcnt_t mpz_scan0(mpz_srcptr, mp_bitcnt_t);
mp_bitcnt_t mpz_scan1(mpz_srcptr, mp_bitcnt_t);
mp_bitcnt_t mpz_popcount(mpz_srcptr);
mp_bitcnt_t mpz_hamdist(mpz_srcptr, mpz_srcptr);

void mpz_pow_ui(mpz_ptr, mpz_srcptr, uint64_t);
void mpz_powm(mpz_ptr, mpz_srcptr, mpz_srcptr, mpz_srcptr);
void mpz_powm_sec(mpz_ptr, mpz_srcptr, mpz_srcptr, mpz_srcptr);
void mpz_sqrt(mpz_ptr, mpz_srcptr);
void mpz_sqrtrem(mpz_ptr, mpz_ptr, mpz_srcptr);
int mpz_root(mpz_ptr, mpz_srcptr, uint64_t);
void mpz_rootrem(mpz_ptr, mpz_ptr, mpz_srcptr, uint64_t);
int mpz_perfect_square_p(mpz_srcptr);
int mpz_perfect_power_p(mpz_srcptr);

int mpz_probab_prime_p(mpz_srcptr, int);
void mpz_nextprime(mpz_ptr, mpz_srcptr);
int mpz_prevprime(mpz_ptr, mpz_srcptr);
void mpz_gcd(mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_gcdext(mpz_ptr, mpz_ptr, mpz_ptr, mpz_srcptr, mpz_srcptr);
void mpz_lcm(mpz_ptr, mpz_srcptr, mpz_srcptr);
int mpz_invert(mpz_ptr, mpz_srcptr, mpz_srcptr);
int mpz_jacobi(mpz_srcptr, mpz_srcptr);
void mpz_fac_ui(mpz_ptr, uint64_t);
void mpz_bin_ui(mpz_ptr, mpz_srcptr, uint64_t);

#ifdef __cplusplus
}
#endif

#endif
