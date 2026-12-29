/* GOPHPER: shared memory, which compat/gophper_ipc.c keeps in the host.
 *
 * A wasm pointer reaches nothing outside the instance's own memory. So
 * shmat() gives a copy with undefined contents, and its user calls
 * gophper_shm_pull() before it reads a part, and gophper_shm_push() after it
 * changed one. */
#ifndef _GOPHPER_SYS_SHM_H
#define _GOPHPER_SYS_SHM_H

#include <stdint.h>
#include <sys/ipc.h>
#include <time.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef unsigned long shmatt_t;

struct shmid_ds {
	struct ipc_perm shm_perm;
	uint64_t shm_segsz; /* size_t has 32 bits, but a segment can be larger. */
	time_t shm_atime;
	time_t shm_dtime;
	time_t shm_ctime;
	pid_t shm_cpid;
	pid_t shm_lpid;
	shmatt_t shm_nattch;
};

#define SHM_R 0400
#define SHM_W 0200

#define SHM_RDONLY 010000
#define SHM_RND    020000
/* GOPHPER: no copy. Only the gophper_shm_* functions can use the address. */
#define SHM_GOPHPER_NOCOPY 0x40000000

#define SHM_DEST 01000

#define SHMLBA 65536

int shmget(key_t, uint64_t, int);
void *shmat(int, const void *, int);
int shmdt(const void *);
int shmctl(int, int, struct shmid_ds *);

/* These take an address from shmat(). A range outside the segment, or a
 * change of a read-only one, traps, as it would crash native code. */
uint64_t gophper_shm_size(const void *addr);
void gophper_shm_read(const void *addr, uint64_t off, void *buf, size_t len);
void gophper_shm_write(const void *addr, uint64_t off, const void *buf, size_t len);
/* Copy a part of the segment to the same place in the copy, and back. */
void gophper_shm_pull(void *addr, size_t off, size_t len);
void gophper_shm_push(const void *addr, size_t off, size_t len);
/* Between them, no other instance reads or writes the segment. Nothing in
 * between may wait, or leave with longjmp, as emalloc() can. One segment at a
 * time. */
void gophper_shm_lock(const void *addr);
void gophper_shm_unlock(const void *addr);

#ifdef __cplusplus
}
#endif

#endif
