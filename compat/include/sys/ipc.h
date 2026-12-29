/* GOPHPER: WASI has no System V IPC. compat/gophper_ipc.c asks the host. The
 * numbers are Linux's. */
#ifndef _GOPHPER_SYS_IPC_H
#define _GOPHPER_SYS_IPC_H

#include <sys/types.h>

#ifdef __cplusplus
extern "C" {
#endif

struct ipc_perm {
	key_t __key;
	uid_t uid;
	gid_t gid;
	uid_t cuid;
	gid_t cgid;
	mode_t mode;
};

#define IPC_PRIVATE ((key_t) 0)

#define IPC_CREAT  01000
#define IPC_EXCL   02000
#define IPC_NOWAIT 04000

#define IPC_RMID 0
#define IPC_SET  1
#define IPC_STAT 2

key_t ftok(const char *, int);

#ifdef __cplusplus
}
#endif

#endif
