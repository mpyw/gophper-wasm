/* GOPHPER: WASI has no wait(2). compat/gophper_proc.c waits on the host. */
#ifndef _SYS_WAIT_H
#define _SYS_WAIT_H

#include <sys/types.h>
#include <stdlib.h> /* W* macros (via gophper_compat.h on WASI) */
#include <sys/resource.h>

#define WSTOPPED 2
#define WEXITED 4
#define WCONTINUED 8
#define WNOWAIT 0x1000000

typedef enum { P_ALL = 0, P_PID = 1, P_PGID = 2, P_PIDFD = 3 } idtype_t;

#ifdef __cplusplus
extern "C" {
#endif

pid_t wait(int *);
pid_t waitpid(pid_t, int *, int);
pid_t wait3(int *, int, struct rusage *);
pid_t wait4(pid_t, int *, int, struct rusage *);
/* waitid is in gophper_compat.h, beside siginfo_t. */

#ifdef __cplusplus
}
#endif

#endif
