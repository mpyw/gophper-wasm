/* GOPHPER: message queues, which compat/gophper_ipc.c keeps in the host.
 *
 * A message starts with its type, a long in C. That has 32 bits here, and
 * PHP's integers have 64. The type is an int64_t, as on a 64-bit system. */
#ifndef _GOPHPER_SYS_MSG_H
#define _GOPHPER_SYS_MSG_H

#include <stdint.h>
#include <sys/ipc.h>
#include <time.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef uint64_t msgqnum_t;
typedef uint64_t msglen_t;

struct msqid_ds {
	struct ipc_perm msg_perm;
	time_t msg_stime;
	time_t msg_rtime;
	time_t msg_ctime;
	msglen_t msg_cbytes;
	msgqnum_t msg_qnum;
	msglen_t msg_qbytes;
	pid_t msg_lspid;
	pid_t msg_lrpid;
};

struct msgbuf {
	int64_t mtype;
	char mtext[1];
};

#define MSG_NOERROR 010000
#define MSG_EXCEPT  020000

int msgget(key_t, int);
int msgsnd(int, const void *, size_t, int);
ssize_t msgrcv(int, void *, size_t, int64_t, int);
int msgctl(int, int, struct msqid_ds *);

#ifdef __cplusplus
}
#endif

#endif
