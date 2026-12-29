/* GOPHPER: force-included into SQLite's amalgamation. scripts/deps.sh.
 *
 * For WASI, SQLite takes away what plain WASI lacks: POSIX locks, WAL, file
 * modes and process IDs. compat/ has all of them. So SQLite must not see
 * that this is WASI, and gets its normal "unix" VFS. */
#ifndef GOPHPER_SQLITE_H
#define GOPHPER_SQLITE_H

/* These need __wasi__, or declare what the macros below replace. */
#include <fcntl.h>
#include <stddef.h>
#include <sys/ioctl.h>
#include <sys/mman.h>
#include <sys/stat.h>
#include <sys/time.h>
#include <unistd.h>

#undef __wasi__

/* compat/gophper_sqlite.c */
int gophper_shm_fcntl(int fd, int cmd, ...);
void *gophper_shm_mmap(void *addr, size_t len, int prot, int flags, int fd, off_t off);
int gophper_shm_munmap(void *addr, size_t len);
/* scripts/deps.sh adds the call to unixShmBarrier(). */
void gophper_shm_barrier(int fd);

#define fcntl gophper_shm_fcntl
#define mmap gophper_shm_mmap
#define munmap gophper_shm_munmap
/* Only for the page size. WASI's is 64 KiB, and SQLite would map regions of
 * 32 KiB in pairs. A process that maps them one by one makes a shorter file,
 * which SQLite here would then take for an empty one. */
#define sysconf(name) 4096L

#endif
