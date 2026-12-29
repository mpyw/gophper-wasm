/* GOPHPER: wasi-libc has functions for SIG_IGN and SIG_ERR. PHP gives scripts
 * SIG_IGN as an int, which is 1 everywhere. */
#ifndef GOPHPER_SIGNAL_H
#define GOPHPER_SIGNAL_H

#include_next <signal.h>

#undef SIG_IGN
#undef SIG_ERR
#define SIG_IGN ((void (*)(int)) 1)
#define SIG_ERR ((void (*)(int)) (intptr_t) -1)

#endif
