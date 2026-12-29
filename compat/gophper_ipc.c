/* GOPHPER: System V IPC for wasm32-wasip1: shared memory, semaphores and
 * message queues, for ext/shmop and ext/sysv*.
 *
 * WASI has none. The host keeps the objects, and the PHP instances of its
 * process share them. It undoes the SEM_UNDO operations and detaches the
 * segments when an instance ends, however it ends.
 *
 * The host cannot put its memory into the instance's. <sys/shm.h> says how
 * the extensions copy parts of a segment instead.
 */
#include "gophper_compat.h"

#include <errno.h>
#include <limits.h>
#include <signal.h>
#include <stdarg.h>
#include <stdint.h>
#include <stdlib.h>
#include <sys/ipc.h>
#include <sys/msg.h>
#include <sys/sem.h>
#include <sys/shm.h>
#include <sys/stat.h>

#define GOPHPER_IMPORT(name) __attribute__((import_module("gophper"), import_name(name)))

/* Kinds of object. Shared with gophper's internal/hostipc. See ABI.md. */
enum {
	GOPHPER_IPC_SHM = 1,
	GOPHPER_IPC_SEM = 2,
	GOPHPER_IPC_MSG = 3,
};

/* The get functions return an id, shm_attach a handle, sem_ctl a value and
 * msg_receive a length, or -errno. The others return 0 or an errno. */
GOPHPER_IMPORT("shm_get") int32_t host_shm_get(int32_t key, int64_t size, int32_t flags);
GOPHPER_IMPORT("shm_attach") int32_t host_shm_attach(int32_t id, int32_t flags, uint64_t *size);
GOPHPER_IMPORT("shm_detach") int32_t host_shm_detach(int32_t handle);
GOPHPER_IMPORT("shm_read") int32_t host_shm_read(int32_t handle, int64_t off, void *buf, uint32_t len);
GOPHPER_IMPORT("shm_write") int32_t host_shm_write(int32_t handle, int64_t off, const void *buf, uint32_t len);
GOPHPER_IMPORT("shm_lock") int32_t host_shm_lock(int32_t handle, int32_t on);
GOPHPER_IMPORT("sem_get") int32_t host_sem_get(int32_t key, int32_t n, int32_t flags);
GOPHPER_IMPORT("sem_op") int32_t host_sem_op(int32_t id, const struct sembuf *ops, uint32_t n);
GOPHPER_IMPORT("sem_ctl") int32_t host_sem_ctl(int32_t id, int32_t num, int32_t cmd, int32_t arg);
GOPHPER_IMPORT("msg_get") int32_t host_msg_get(int32_t key, int32_t flags);
GOPHPER_IMPORT("msg_send") int32_t host_msg_send(int32_t id, const void *msg, uint32_t len, int32_t flags);
GOPHPER_IMPORT("msg_receive") int32_t host_msg_receive(int32_t id, void *msg, uint32_t len, int64_t type, int32_t flags);
GOPHPER_IMPORT("ipc_stat") int32_t host_ipc_stat(int32_t kind, int32_t id, int64_t *out);
GOPHPER_IMPORT("ipc_set") int32_t host_ipc_set(int32_t kind, int32_t id, uint32_t uid, uint32_t gid, uint32_t mode, int64_t qbytes);
GOPHPER_IMPORT("ipc_remove") int32_t host_ipc_remove(int32_t kind, int32_t id);

_Static_assert(sizeof(struct sembuf) == 6, "the host reads struct sembuf");

/* gophper_ret turns 0 or an errno into what a C function returns. */
static int gophper_ret(int32_t err)
{
	if (err != 0) {
		errno = err;
		return -1;
	}
	return 0;
}

/* gophper_value does so for a value or -errno. */
static int gophper_value(int32_t n)
{
	return n < 0 ? gophper_ret(-n) : n;
}

/* gophper_take_signals runs the handlers of the signals the host has
 * pending, or the default action, which ends the instance. A native process
 * does so before a blocking call and when a signal ends it. PHP's own code
 * only tries again after EINTR, and would not get to its interrupt check. */
static void gophper_take_signals(void)
{
	sigset_t none;
	sigemptyset(&none);
	sigprocmask(SIG_BLOCK, &none, NULL);
}

/* ftok(3), as glibc has it. The host has no inode numbers on Windows, and for
 * files that are not on its disk. The path stands for the file then. */
key_t ftok(const char *path, int proj)
{
	struct stat st;
	if (stat(path, &st) != 0) {
		return -1;
	}
	uint32_t file = ((uint32_t) st.st_ino & 0xffff) | (((uint32_t) st.st_dev & 0xff) << 16);
	if (st.st_ino == 0) {
		char full[PATH_MAX];
		uint32_t hash = 2166136261u; /* FNV-1a */
		for (const char *p = realpath(path, full) ? full : path; *p; p++) {
			hash = (hash ^ (unsigned char) *p) * 16777619u;
		}
		file = (hash ^ (hash >> 24)) & 0xffffff;
	}
	return (key_t) (file | (((uint32_t) proj & 0xff) << 24));
}

/* The fields that ipc_stat writes for every kind come first. */
enum { GOPHPER_PERM_FIELDS = 6, GOPHPER_STAT_FIELDS = 14 };

static struct ipc_perm gophper_perm(const int64_t *f)
{
	return (struct ipc_perm){
		.__key = (key_t) f[0],
		.uid = (uid_t) f[1],
		.gid = (gid_t) f[2],
		.cuid = (uid_t) f[3],
		.cgid = (gid_t) f[4],
		.mode = (mode_t) f[5],
	};
}

/* Shared memory */

/* gophper_shm comes right before the address that shmat() returned. */
struct gophper_shm {
	struct gophper_shm *next;
	int32_t handle;
	uint64_t size;
};
_Static_assert(sizeof(struct gophper_shm) % 16 == 0, "the copy must be aligned as malloc() aligns");

static struct gophper_shm *gophper_shms;

static const struct gophper_shm *gophper_shm_of(const void *addr)
{
	return (const struct gophper_shm *) addr - 1;
}

static void gophper_shm_check(int32_t err)
{
	if (err != 0) {
		__builtin_trap();
	}
}

int shmget(key_t key, uint64_t size, int flags)
{
	return gophper_value(host_shm_get(key, size > INT64_MAX ? -1 : (int64_t) size, flags));
}

void *shmat(int id, const void *addr, int flags)
{
	uint64_t size;
	if (addr != NULL) {
		/* Only malloc() chooses addresses here. */
		errno = EINVAL;
		return (void *) -1;
	}
	int handle = gophper_value(host_shm_attach(id, flags, &size));
	if (handle < 0) {
		return (void *) -1;
	}
	uint64_t copy = flags & SHM_GOPHPER_NOCOPY ? 0 : size;
	struct gophper_shm *s = NULL;
	if (copy <= PTRDIFF_MAX - sizeof(*s)) {
		s = malloc(sizeof(*s) + (size_t) copy);
	}
	if (s == NULL) {
		host_shm_detach(handle);
		errno = ENOMEM;
		return (void *) -1;
	}
	*s = (struct gophper_shm){.next = gophper_shms, .handle = handle, .size = size};
	gophper_shms = s;
	return s + 1;
}

int shmdt(const void *addr)
{
	/* ext/shmop calls it with addresses that shmat() never gave. */
	struct gophper_shm **link = &gophper_shms;
	while (*link != NULL && (const void *) (*link + 1) != addr) {
		link = &(*link)->next;
	}
	struct gophper_shm *s = *link;
	if (s == NULL) {
		errno = EINVAL;
		return -1;
	}
	*link = s->next;
	int32_t err = host_shm_detach(s->handle);
	free(s);
	return gophper_ret(err);
}

int shmctl(int id, int cmd, struct shmid_ds *buf)
{
	int64_t f[GOPHPER_STAT_FIELDS];
	switch (cmd) {
	case IPC_STAT:
		if (gophper_ret(host_ipc_stat(GOPHPER_IPC_SHM, id, f)) != 0) {
			return -1;
		}
		*buf = (struct shmid_ds){
			.shm_perm = gophper_perm(f),
			.shm_segsz = (uint64_t) f[GOPHPER_PERM_FIELDS],
			.shm_atime = f[GOPHPER_PERM_FIELDS + 1],
			.shm_dtime = f[GOPHPER_PERM_FIELDS + 2],
			.shm_ctime = f[GOPHPER_PERM_FIELDS + 3],
			.shm_cpid = (pid_t) f[GOPHPER_PERM_FIELDS + 4],
			.shm_lpid = (pid_t) f[GOPHPER_PERM_FIELDS + 5],
			.shm_nattch = (shmatt_t) f[GOPHPER_PERM_FIELDS + 6],
		};
		return 0;
	case IPC_SET:
		return gophper_ret(host_ipc_set(GOPHPER_IPC_SHM, id, buf->shm_perm.uid, buf->shm_perm.gid, buf->shm_perm.mode, 0));
	case IPC_RMID:
		return gophper_ret(host_ipc_remove(GOPHPER_IPC_SHM, id));
	}
	errno = EINVAL;
	return -1;
}

uint64_t gophper_shm_size(const void *addr)
{
	return gophper_shm_of(addr)->size;
}

void gophper_shm_read(const void *addr, uint64_t off, void *buf, size_t len)
{
	gophper_shm_check(host_shm_read(gophper_shm_of(addr)->handle, (int64_t) off, buf, len));
}

void gophper_shm_write(const void *addr, uint64_t off, const void *buf, size_t len)
{
	gophper_shm_check(host_shm_write(gophper_shm_of(addr)->handle, (int64_t) off, buf, len));
}

void gophper_shm_pull(void *addr, size_t off, size_t len)
{
	gophper_shm_read(addr, off, (char *) addr + off, len);
}

void gophper_shm_push(const void *addr, size_t off, size_t len)
{
	gophper_shm_write(addr, off, (const char *) addr + off, len);
}

void gophper_shm_lock(const void *addr)
{
	gophper_shm_check(host_shm_lock(gophper_shm_of(addr)->handle, 1));
}

void gophper_shm_unlock(const void *addr)
{
	gophper_shm_check(host_shm_lock(gophper_shm_of(addr)->handle, 0));
}

/* Semaphores */

/* As a program defines it. */
union gophper_semun {
	int val;
	struct semid_ds *buf;
	unsigned short *array;
};

int semget(key_t key, int n, int flags)
{
	return gophper_value(host_sem_get(key, n, flags));
}

int semop(int id, struct sembuf *ops, size_t n)
{
	gophper_take_signals();
	int32_t err = host_sem_op(id, ops, n);
	if (err == EINTR) {
		gophper_take_signals();
	}
	return gophper_ret(err);
}

int semctl(int id, int num, int cmd, ...)
{
	union gophper_semun arg = {0};
	switch (cmd) {
	case IPC_STAT:
	case IPC_SET:
	case GETALL:
	case SETALL:
	case SETVAL: {
		va_list ap;
		va_start(ap, cmd);
		arg = va_arg(ap, union gophper_semun);
		va_end(ap);
	}
	}
	int64_t f[GOPHPER_STAT_FIELDS];
	switch (cmd) {
	case IPC_STAT:
		if (gophper_ret(host_ipc_stat(GOPHPER_IPC_SEM, id, f)) != 0) {
			return -1;
		}
		*arg.buf = (struct semid_ds){
			.sem_perm = gophper_perm(f),
			.sem_otime = f[GOPHPER_PERM_FIELDS],
			.sem_ctime = f[GOPHPER_PERM_FIELDS + 1],
			.sem_nsems = (unsigned long) f[GOPHPER_PERM_FIELDS + 2],
		};
		return 0;
	case IPC_SET:
		return gophper_ret(host_ipc_set(GOPHPER_IPC_SEM, id, arg.buf->sem_perm.uid, arg.buf->sem_perm.gid, arg.buf->sem_perm.mode, 0));
	case IPC_RMID:
		return gophper_ret(host_ipc_remove(GOPHPER_IPC_SEM, id));
	case GETALL:
	case SETALL:
		return gophper_value(host_sem_ctl(id, num, cmd, (int32_t) (intptr_t) arg.array));
	}
	return gophper_value(host_sem_ctl(id, num, cmd, arg.val));
}

/* Message queues */

int msgget(key_t key, int flags)
{
	return gophper_value(host_msg_get(key, flags));
}

int msgsnd(int id, const void *msg, size_t len, int flags)
{
	gophper_take_signals();
	int32_t err = host_msg_send(id, msg, len, flags);
	if (err == EINTR) {
		gophper_take_signals();
	}
	return gophper_ret(err);
}

ssize_t msgrcv(int id, void *msg, size_t len, int64_t type, int flags)
{
	gophper_take_signals();
	/* No message is as long as INT32_MAX. */
	int32_t n = host_msg_receive(id, msg, len > INT32_MAX ? INT32_MAX : (uint32_t) len, type, flags);
	if (n == -EINTR) {
		gophper_take_signals();
	}
	return gophper_value(n);
}

int msgctl(int id, int cmd, struct msqid_ds *buf)
{
	int64_t f[GOPHPER_STAT_FIELDS];
	switch (cmd) {
	case IPC_STAT:
		if (gophper_ret(host_ipc_stat(GOPHPER_IPC_MSG, id, f)) != 0) {
			return -1;
		}
		*buf = (struct msqid_ds){
			.msg_perm = gophper_perm(f),
			.msg_stime = f[GOPHPER_PERM_FIELDS],
			.msg_rtime = f[GOPHPER_PERM_FIELDS + 1],
			.msg_ctime = f[GOPHPER_PERM_FIELDS + 2],
			.msg_cbytes = (msglen_t) f[GOPHPER_PERM_FIELDS + 3],
			.msg_qnum = (msgqnum_t) f[GOPHPER_PERM_FIELDS + 4],
			.msg_qbytes = (msglen_t) f[GOPHPER_PERM_FIELDS + 5],
			.msg_lspid = (pid_t) f[GOPHPER_PERM_FIELDS + 6],
			.msg_lrpid = (pid_t) f[GOPHPER_PERM_FIELDS + 7],
		};
		return 0;
	case IPC_SET:
		return gophper_ret(host_ipc_set(GOPHPER_IPC_MSG, id, buf->msg_perm.uid, buf->msg_perm.gid, buf->msg_perm.mode, (int64_t) buf->msg_qbytes));
	case IPC_RMID:
		return gophper_ret(host_ipc_remove(GOPHPER_IPC_MSG, id));
	}
	errno = EINVAL;
	return -1;
}
