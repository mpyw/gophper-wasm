/* GOPHPER: POSIX record locks, and the shared memory of SQLite's WAL mode.
 *
 * Locks: fcntl(F_SETLK) and fcntl(F_GETLK) go to the host. It takes locks
 * that exclude other instances and other processes. See ABI.md.
 *
 * Shared memory: processes that use a database in WAL mode share an index of
 * the WAL file, the wal-index. They map the file DATABASE-shm. wasm cannot
 * map a file. Here a mapping is a private copy, which goes to the file and
 * comes from it at the points where SQLite orders memory: its locks and its
 * barriers. SQLite's own unix VFS does the rest.
 *
 * Why that is enough. The names are those of SQLite's wal.c.
 *
 * - All memory that SQLite writes there has exclusive locks that cover it:
 *   WRITE for the header and the hash tables, READ(i) for aReadMark[i], and
 *   for nBackfill READ(0), or all others while no checkpoint can have it.
 *   An exclusive lock reads the file after it is taken, and
 *   its changes are written before it is released. So nobody misses a
 *   change, and nobody's change is overwritten: only what changed since the
 *   last read is written, never the rest.
 * - Header: a writer writes copy 2, a barrier, then copy 1. The barrier here
 *   writes the hash tables, then copy 2. Copy 1 follows at the unlock.
 *   A reader compares both, so it never takes a header whose tables are
 *   not there. If the writer dies in between, the copies differ, and the
 *   next one to take WRITE runs the recovery, as after any crash.
 * - Readers take no lock to read the header. Their barrier reads the header,
 *   and then the tables if it changed. This order matters: the tables are at
 *   least as new as the header. What is newer in them lies past mxFrame,
 *   where a reader never looks.
 * - The WAL starts over, or a recovery or a checkpoint runs, while a reader
 *   chooses its READ(i): wal.c has a barrier after it holds the lock, and
 *   then compares the header and aReadMark[i] again. Each header differs
 *   from all before it, in its salt or in iChange. Once the reader
 *   holds READ(i), nobody may replace the frames it uses.
 * - nBackfill as a reader sees it can be old. It then takes some pages from
 *   the WAL that are in the database too. They are the same.
 * - A checkpoint reads each aReadMark[i] without a lock, and it can be old.
 *   A reader that chose its mark later has compared the header since. So its
 *   mark is not below the header the checkpoint has, and the checkpoint does
 *   not pass it. mxFrame can be old too, where the checkpoint then cuts the
 *   file to the size of its snapshot. A native one can do so just before the
 *   writer commits. The pages it cuts off are in the WAL.
 * - A read-only -shm: nothing is ever written, as SQLite changes nothing
 *   there. With no other process on it, SQLite builds an index in its heap.
 * - locking_mode=EXCLUSIVE: SQLite writes without locks on the -shm, as
 *   nobody else can have the database. The lock that ends the mode writes
 *   all changes first.
 *
 * This needs reads and writes of a file that agree with its mappings. On
 * Linux and macOS they do. Windows does not promise it.
 */
#include "gophper_compat.h"

#include <errno.h>
#include <fcntl.h>
#include <stdarg.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <unistd.h>

#define GOPHPER_IMPORT(name) __attribute__((import_module("gophper"), import_name(name)))

/* type is F_RDLCK, F_WRLCK or F_UNLCK. len 0 is up to any end of the file. */
GOPHPER_IMPORT("file_range_lock") int32_t host_file_range_lock(int32_t fd, const char *path, int32_t path_len, int32_t type, int64_t start, int64_t len);
GOPHPER_IMPORT("file_range_test") int32_t host_file_range_test(int32_t fd, const char *path, int32_t path_len, int32_t type, int64_t start, int64_t len, int64_t *out);
GOPHPER_IMPORT("file_range_close") int32_t host_file_range_close(int32_t fd);

const char *gophper_fd_path(int fd, int *flags);
int gophper_range_fcntl(int fd, int cmd, struct flock *l);
void gophper_range_close(int fd);
int gophper_shm_fcntl(int fd, int cmd, ...);
void *gophper_shm_mmap(void *addr, size_t len, int prot, int flags, int fd, off_t off);
int gophper_shm_munmap(void *addr, size_t len);
void gophper_shm_barrier(int fd);

/* Record locks */

/* Which fds took a record lock, so that close() tells the host. */
static unsigned char gophper_ranged[1024 / 8];

/* gophper_range_fcntl is fcntl(F_SETLK) or fcntl(F_GETLK) for a file. */
int gophper_range_fcntl(int fd, int cmd, struct flock *l)
{
	if (l->l_whence != SEEK_SET) {
		errno = EINVAL;
		return -1;
	}
	int flags;
	const char *path = gophper_fd_path(fd, &flags);
	if (path == NULL) {
		path = "";
	}
	int32_t n = (int32_t) strlen(path);
	int64_t held[4] = {F_UNLCK, 0, 0, 0};
	int err = cmd == F_GETLK
		? host_file_range_test(fd, path, n, l->l_type, l->l_start, l->l_len, held)
		: host_file_range_lock(fd, path, n, l->l_type, l->l_start, l->l_len);
	if (err == ENOENT) {
		/* No host file, so PHP cannot write it, and nobody else has it. */
		err = 0;
	}
	if (err != 0) {
		errno = err;
		return -1;
	}
	if (cmd == F_GETLK) {
		l->l_type = (short) held[0];
		if (l->l_type != F_UNLCK) {
			l->l_start = held[1];
			l->l_len = held[2];
			l->l_pid = (pid_t) held[3];
		}
	} else if (fd < 1024) {
		gophper_ranged[fd / 8] |= (unsigned char) (1u << (fd % 8));
	}
	return 0;
}

/* gophper_range_close drops the instance's record locks on the file that fd
 * was, as POSIX does when a process closes any fd of it. Call it after the
 * fd is closed. */
void gophper_range_close(int fd)
{
	if (fd >= 1024) {
		host_file_range_close(fd);
	} else if (fd >= 0 && (gophper_ranged[fd / 8] & (1u << (fd % 8)))) {
		gophper_ranged[fd / 8] &= (unsigned char) ~(1u << (fd % 8));
		host_file_range_close(fd);
	}
}

/* The wal-index */

/* Its layout, from the top of wal.c. The format is fixed: all versions of
 * SQLite that use a database at once share it. */
enum {
	/* Two copies of the header. */
	SHM_HEADER = 96,
	/* The bytes that hold no data, only locks, start here. Windows refuses
	 * to read them while another process locks them. */
	SHM_LOCKS = 120,
	/* nBackfillAttempted, then the hash table of the first region. */
	SHM_ATTEMPTED = 128,
	SHM_TABLE = 136,
	/* The lock on writing. */
	SHM_WRITE_LOCK = 120,
};

/* The parts that change together, in the order to write them. nBackfill goes
 * with aReadMark[0], which is always 0: the kernel copies 8 aligned bytes at
 * once, but not always 4, and half an nBackfill would be a wrong one. Half
 * an aReadMark[i] does no harm, as readers check it under its lock. */
static const struct {
	unsigned char at, len;
} shm_parts[] = {{48, 48}, {0, 48}, {96, 8}, {104, 4}, {108, 4}, {112, 4}, {116, 4}, {SHM_ATTEMPTED, 8}};

/* A mapping of a part of a -shm file. */
struct shm_region {
	struct shm_region *next;
	int fd;
	off_t at;
	size_t len;
	/* What SQLite sees, and what the file had at the last synchronization. */
	char *mem, *base;
};

static struct shm_region *shm_regions;

/* shm_next returns the first region of fd from r on. */
static struct shm_region *shm_next(struct shm_region *r, int fd)
{
	while (r != NULL && r->fd != fd) {
		r = r->next;
	}
	return r;
}

static struct shm_region *shm_first(int fd)
{
	return shm_next(shm_regions, fd);
}

/* shm_header returns the region with the header. */
static struct shm_region *shm_header(int fd)
{
	struct shm_region *r = shm_first(fd);
	while (r != NULL && r->at != 0) {
		r = shm_next(r->next, fd);
	}
	return r;
}

/* shm_load reads the bytes from from to to of r. Past the end of the file
 * they are zero. */
static bool shm_load(struct shm_region *r, size_t from, size_t to)
{
	size_t at = from;
	while (at < to) {
		ssize_t n = pread(r->fd, r->mem + at, to - at, r->at + (off_t) at);
		if (n < 0 && errno == EINTR) {
			continue;
		}
		if (n < 0) {
			return false;
		}
		if (n == 0) {
			memset(r->mem + at, 0, to - at);
			break;
		}
		at += (size_t) n;
	}
	memcpy(r->base + from, r->mem + from, to - from);
	return true;
}

/* shm_store writes the bytes from from to to of r. */
static bool shm_store(struct shm_region *r, size_t from, size_t to)
{
	size_t at = from;
	while (at < to) {
		ssize_t n = pwrite(r->fd, r->mem + at, to - at, r->at + (off_t) at);
		if (n < 0 && errno == EINTR) {
			continue;
		}
		if (n <= 0) {
			return false;
		}
		at += (size_t) n;
	}
	memcpy(r->base + from, r->mem + from, to - from);
	return true;
}

/* shm_push_table writes what changed in the hash table of r, from the first
 * change to the last. Only one that holds WRITE has changes, so what lies
 * between them is its own too. */
static bool shm_push_table(struct shm_region *r)
{
	const uint64_t *mem = (const uint64_t *) (const void *) r->mem;
	const uint64_t *base = (const uint64_t *) (const void *) r->base;
	size_t from = (r->at == 0 ? SHM_TABLE : 0) / sizeof(*mem), to = r->len / sizeof(*mem);
	while (from < to && mem[from] == base[from]) {
		from++;
	}
	while (from < to && mem[to - 1] == base[to - 1]) {
		to--;
	}
	return from == to || shm_store(r, from * sizeof(*mem), to * sizeof(*mem));
}

/* shm_push writes what changed to the file. The tables come first: a header
 * must not promise frames that are not there. They are looked at only if
 * the header changed, or for tables. */
static bool shm_push(int fd, bool tables)
{
	struct shm_region *h = shm_header(fd);
	if (h == NULL) {
		return true;
	}
	if (tables || memcmp(h->mem, h->base, SHM_HEADER) != 0) {
		for (struct shm_region *r = shm_first(fd); r != NULL; r = shm_next(r->next, fd)) {
			if (!shm_push_table(r)) {
				return false;
			}
		}
	}
	for (size_t i = 0; i < sizeof(shm_parts) / sizeof(*shm_parts); i++) {
		size_t at = shm_parts[i].at, len = shm_parts[i].len;
		if (memcmp(h->mem + at, h->base + at, len) == 0 || shm_store(h, at, at + len)) {
			continue;
		}
		if (at != SHM_ATTEMPTED) {
			return false;
		}
		/* Windows refuses this one: a lock lies on it. Only SQLite's
		 * snapshots use the value, and PHP has none. */
		memcpy(h->base + at, h->mem + at, len);
	}
	return true;
}

/* shm_load_table reads the hash table of r. */
static bool shm_load_table(struct shm_region *r)
{
	return shm_load(r, r->at == 0 ? SHM_ATTEMPTED : 0, r->len);
}

/* shm_pull reads the header, and the tables if it changed, or for tables.
 * On failure the header is gone, so that SQLite trusts nothing here: it asks
 * for the lock on writing, which fails too. */
static bool shm_pull(int fd, bool tables)
{
	struct shm_region *h = shm_header(fd);
	if (h == NULL) {
		return true;
	}
	char before[SHM_HEADER];
	memcpy(before, h->base, sizeof(before));
	bool ok = shm_load(h, 0, SHM_LOCKS);
	if (ok && (tables || memcmp(before, h->base, sizeof(before)) != 0)) {
		for (struct shm_region *r = shm_first(fd); ok && r != NULL; r = shm_next(r->next, fd)) {
			ok = shm_load_table(r);
		}
	}
	if (!ok) {
		memset(h->mem, 0, SHM_HEADER);
		memset(h->base, 0, SHM_HEADER);
	}
	return ok;
}

/* gophper_shm_barrier is a memory barrier for the mappings of fd. SQLite
 * takes no error from it. After a failed write the changes wait for the
 * unlock, which can fail. */
void gophper_shm_barrier(int fd)
{
	if (shm_push(fd, false)) {
		shm_pull(fd, false);
	}
}

/* gophper_shm_fcntl is SQLite's fcntl(). */
int gophper_shm_fcntl(int fd, int cmd, ...)
{
	va_list ap;
	va_start(ap, cmd);
	void *arg = va_arg(ap, void *);
	va_end(ap);

	if (cmd != F_SETLK || shm_first(fd) == NULL) {
		return fcntl(fd, cmd, arg);
	}
	struct flock *l = arg;
	bool writing = l->l_start <= SHM_WRITE_LOCK && l->l_start + l->l_len > SHM_WRITE_LOCK;
	if (l->l_type != F_WRLCK) {
		/* A shared lock ends locking_mode=EXCLUSIVE. If the changes cannot be
		 * written, keep the lock: others wait, rather than read an index
		 * that lacks them. */
		if (!shm_push(fd, writing || l->l_type == F_RDLCK)) {
			errno = EIO;
			return -1;
		}
		return fcntl(fd, cmd, l);
	}
	int r = fcntl(fd, cmd, l);
	/* The tables can have changed under the same header: a writer that died
	 * or rolled back leaves entries for frames that nobody committed. */
	if (r == 0 && !(shm_push(fd, false) && shm_pull(fd, writing))) {
		l->l_type = F_UNLCK;
		fcntl(fd, cmd, l); /* The first error is the one to report. */
		errno = EIO;
		return -1;
	}
	return r;
}

/* gophper_shm_mmap is SQLite's mmap(), which maps only -shm files. */
void *gophper_shm_mmap(void *addr, size_t len, int prot, int flags, int fd, off_t off)
{
	(void) addr;
	(void) prot;
	(void) flags;
	struct shm_region *r = calloc(1, sizeof(*r));
	char *mem = calloc(2, len);
	if (r == NULL || mem == NULL) {
		free(r);
		free(mem);
		errno = ENOMEM;
		return MAP_FAILED;
	}
	*r = (struct shm_region){.fd = fd, .at = off, .len = len, .mem = mem, .base = mem + len};
	if ((off == 0 && !shm_load(r, 0, SHM_LOCKS)) || !shm_load_table(r)) {
		free(r);
		free(mem);
		errno = EIO;
		return MAP_FAILED;
	}
	r->next = shm_regions;
	shm_regions = r;
	return mem;
}

int gophper_shm_munmap(void *addr, size_t len)
{
	(void) len;
	for (struct shm_region **p = &shm_regions; *p != NULL; p = &(*p)->next) {
		struct shm_region *r = *p;
		if (r->mem == addr) {
			*p = r->next;
			free(r->mem);
			free(r);
			return 0;
		}
	}
	errno = EINVAL;
	return -1;
}
