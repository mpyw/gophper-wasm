/* GOPHPER: users, groups, file metadata, locks and the host name, from the host.
 *
 * WASI has none of these. The host answers with its own: the uid gophper
 * runs as, its user database, flock(2) on the host file, and its name.
 * Scripts then see what native PHP would, such as the user Composer warns
 * about when it is root.
 */
#include "gophper_compat.h"

#include <errno.h>
#include <utime.h>
#include <time.h>
#include <sys/statvfs.h>
#include <grp.h>
#include <pwd.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <limits.h>
#include <stdio.h>
#include <sys/file.h>
#include <sys/resource.h>
#include <sys/stat.h>
#include <sys/utsname.h>
#include <unistd.h>

#define GOPHPER_IMPORT(name) __attribute__((import_module("gophper"), import_name(name)))

/* What user_get looks up. Shared with gophper's internal/hostsys. See ABI.md. */
enum {
	GOPHPER_USER_BY_ID = 1,
	GOPHPER_USER_BY_NAME = 2,
	GOPHPER_GROUP_BY_ID = 3,
	GOPHPER_GROUP_BY_NAME = 4,
};

/* user_get returns the length of the entry, more than cap to ask for more
 * room, or -errno. user_ids writes uid, gid and then up to cap groups, and
 * returns the number of groups. */
GOPHPER_IMPORT("user_ids") int32_t host_user_ids(int32_t *ids, int32_t cap);
GOPHPER_IMPORT("user_get") int32_t host_user_get(int32_t kind, int32_t id, const char *name, int32_t name_len, char *out, int32_t cap);
GOPHPER_IMPORT("file_lock") int32_t host_file_lock(int32_t fd, const char *path, int32_t path_len, int32_t op);
GOPHPER_IMPORT("file_unlock") int32_t host_file_unlock(int32_t fd);
GOPHPER_IMPORT("host_name") int32_t host_host_name(char *out, int32_t cap);
GOPHPER_IMPORT("host_uname") int32_t host_host_uname(char *out, int32_t cap);
GOPHPER_IMPORT("host_usage") int32_t host_host_usage(int32_t who, int64_t *out);
GOPHPER_IMPORT("load_average") int32_t host_load_average(double *out);
GOPHPER_IMPORT("stdio_stat") int32_t host_stdio_stat(int32_t fd, uint32_t *out);
GOPHPER_IMPORT("path_stat") int32_t host_path_stat(const char *path, int32_t path_len, int32_t follow, uint32_t *out);
GOPHPER_IMPORT("path_mkfifo") int32_t host_path_mkfifo(const char *path, int32_t path_len, int32_t mode);
GOPHPER_IMPORT("path_times") int32_t host_path_times(const char *path, int32_t path_len, int64_t atime, int64_t mtime);
GOPHPER_IMPORT("path_space") int32_t host_path_space(const char *path, int32_t path_len, uint64_t *out);
GOPHPER_IMPORT("path_access") int32_t host_path_access(const char *path, int32_t path_len, int32_t mode);
GOPHPER_IMPORT("path_chmod") int32_t host_path_chmod(const char *path, int32_t path_len, int32_t mode);
GOPHPER_IMPORT("path_chown") int32_t host_path_chown(const char *path, int32_t path_len, int32_t uid, int32_t gid, int32_t follow);

int gophper_fd_resolve(int fd);
bool gophper_signal_restarts(void);
const char *gophper_fd_path(int fd, int *flags);
int __real_stat(const char *__restrict, struct stat *__restrict);
int __real_lstat(const char *__restrict, struct stat *__restrict);
int __real_access(const char *, int);

/* getrusage of the host process. WASI's clock for CPU time is the wall's. */
int __wrap_getrusage(int who, struct rusage *ru)
{
	int64_t u[16] = {0};
	int err = host_host_usage(who == RUSAGE_CHILDREN, u);
	if (err != 0) {
		errno = err;
		return -1;
	}
	*ru = (struct rusage){
		.ru_utime = {.tv_sec = u[0] / 1000000, .tv_usec = u[0] % 1000000},
		.ru_stime = {.tv_sec = u[1] / 1000000, .tv_usec = u[1] % 1000000},
		.ru_maxrss = (long) u[2], .ru_ixrss = (long) u[3], .ru_idrss = (long) u[4], .ru_isrss = (long) u[5],
		.ru_minflt = (long) u[6], .ru_majflt = (long) u[7], .ru_nswap = (long) u[8],
		.ru_inblock = (long) u[9], .ru_oublock = (long) u[10], .ru_msgsnd = (long) u[11], .ru_msgrcv = (long) u[12],
		.ru_nsignals = (long) u[13], .ru_nvcsw = (long) u[14], .ru_nivcsw = (long) u[15],
	};
	return 0;
}

/* The load averages of 1, 5 and 15 minutes. Windows has none. */
int getloadavg(double loadavg[], int nelem)
{
	double all[3];
	int32_t n = host_load_average(all);
	if (n < 0) {
		errno = -n;
		return -1;
	}
	nelem = nelem < 0 ? 0 : nelem > 3 ? 3 : nelem;
	memcpy(loadavg, all, (size_t) nelem * sizeof *all);
	return nelem;
}

/* Users and groups */

#define GOPHPER_GROUPS_MAX 64

static bool gophper_ids_loaded;
static int32_t gophper_ids[2 + GOPHPER_GROUPS_MAX];
static int gophper_ngroups;

static void gophper_load_ids(void)
{
	if (!gophper_ids_loaded) {
		int32_t n = host_user_ids(gophper_ids, GOPHPER_GROUPS_MAX);
		gophper_ngroups = n < 0 ? 0 : n > GOPHPER_GROUPS_MAX ? GOPHPER_GROUPS_MAX : n;
		gophper_ids_loaded = true;
	}
}

uid_t getuid(void) { gophper_load_ids(); return (uid_t) gophper_ids[0]; }
uid_t geteuid(void) { return getuid(); }
gid_t getgid(void) { gophper_load_ids(); return (gid_t) gophper_ids[1]; }
gid_t getegid(void) { return getgid(); }

int getgroups(int size, gid_t list[])
{
	gophper_load_ids();
	if (size == 0) {
		return gophper_ngroups;
	}
	if (size < gophper_ngroups) {
		errno = EINVAL;
		return -1;
	}
	for (int i = 0; i < gophper_ngroups; i++) {
		list[i] = (gid_t) gophper_ids[2 + i];
	}
	return gophper_ngroups;
}

/* gophper_lookup asks the host for an entry: NUL-separated fields, in
 * buf. It returns the number of bytes, or -errno. */
static int gophper_lookup(int kind, int32_t id, const char *name, char *buf, size_t len)
{
	int32_t n = host_user_get(kind, id, name, name ? (int32_t) strlen(name) : 0, buf, (int32_t) len);
	if (n < 0) {
		return n;
	}
	return (size_t) n > len ? -ERANGE : n;
}

/* gophper_fields splits buf into count NUL-terminated fields. */
static bool gophper_fields(char *buf, int n, char **fields, int count)
{
	char *p = buf, *end = buf + n;
	for (int i = 0; i < count; i++) {
		if (p >= end) {
			return false;
		}
		fields[i] = p;
		p += strlen(p) + 1;
	}
	return true;
}

static int gophper_passwd(int kind, uid_t uid, const char *name, struct passwd *pw, char *buf, size_t len, struct passwd **result)
{
	*result = NULL;
	int n = gophper_lookup(kind, (int32_t) uid, name, buf, len);
	if (n < 0) {
		/* Not found is no error, as with getpwuid_r(3). */
		return n == -ENOENT ? 0 : -n;
	}
	char *f[7];
	if (!gophper_fields(buf, n, f, 7)) {
		return EIO;
	}
	*pw = (struct passwd){
		.pw_name = f[0],
		.pw_passwd = f[1],
		.pw_uid = (uid_t) strtoul(f[2], NULL, 10),
		.pw_gid = (gid_t) strtoul(f[3], NULL, 10),
		.pw_gecos = f[4],
		.pw_dir = f[5],
		.pw_shell = f[6],
	};
	*result = pw;
	return 0;
}

static int gophper_group(int kind, gid_t gid, const char *name, struct group *gr, char *buf, size_t len, struct group **result)
{
	*result = NULL;
	/* The members are written after the entry, as a NULL-terminated array. */
	size_t room = len / 2;
	int n = gophper_lookup(kind, (int32_t) gid, name, buf, room);
	if (n < 0) {
		return n == -ENOENT ? 0 : -n;
	}
	char *f[4];
	if (!gophper_fields(buf, n, f, 4)) {
		return EIO;
	}
	size_t count = 0;
	for (char *p = f[3]; *p; p++) {
		count += *p == ',';
	}
	count += f[3][0] != '\0';
	uintptr_t at = ((uintptr_t) (buf + n) + sizeof(char *) - 1) & ~(uintptr_t) (sizeof(char *) - 1);
	char **mem = (char **) at;
	if ((char *) (mem + count + 1) > buf + len) {
		return ERANGE;
	}
	size_t i = 0;
	for (char *p = f[3]; f[3][0] != '\0' && p != NULL; i++) {
		mem[i] = p;
		p = strchr(p, ',');
		if (p != NULL) {
			*p++ = '\0';
		}
	}
	mem[i] = NULL;
	*gr = (struct group){
		.gr_name = f[0],
		.gr_passwd = f[1],
		.gr_gid = (gid_t) strtoul(f[2], NULL, 10),
		.gr_mem = mem,
	};
	*result = gr;
	return 0;
}

int getpwuid_r(uid_t uid, struct passwd *pw, char *buf, size_t len, struct passwd **result)
{
	return gophper_passwd(GOPHPER_USER_BY_ID, uid, NULL, pw, buf, len, result);
}

int getpwnam_r(const char *name, struct passwd *pw, char *buf, size_t len, struct passwd **result)
{
	return gophper_passwd(GOPHPER_USER_BY_NAME, 0, name, pw, buf, len, result);
}

int getgrgid_r(gid_t gid, struct group *gr, char *buf, size_t len, struct group **result)
{
	return gophper_group(GOPHPER_GROUP_BY_ID, gid, NULL, gr, buf, len, result);
}

int getgrnam_r(const char *name, struct group *gr, char *buf, size_t len, struct group **result)
{
	return gophper_group(GOPHPER_GROUP_BY_NAME, 0, name, gr, buf, len, result);
}

static struct passwd gophper_pw;
static char gophper_pw_buf[4096];
static struct group gophper_gr;
static char gophper_gr_buf[16384];

struct passwd *getpwuid(uid_t uid)
{
	struct passwd *r;
	errno = getpwuid_r(uid, &gophper_pw, gophper_pw_buf, sizeof(gophper_pw_buf), &r);
	return r;
}

struct passwd *getpwnam(const char *name)
{
	struct passwd *r;
	errno = getpwnam_r(name, &gophper_pw, gophper_pw_buf, sizeof(gophper_pw_buf), &r);
	return r;
}

struct group *getgrgid(gid_t gid)
{
	struct group *r;
	errno = getgrgid_r(gid, &gophper_gr, gophper_gr_buf, sizeof(gophper_gr_buf), &r);
	return r;
}

struct group *getgrnam(const char *name)
{
	struct group *r;
	errno = getgrnam_r(name, &gophper_gr, gophper_gr_buf, sizeof(gophper_gr_buf), &r);
	return r;
}

char *getlogin(void)
{
	struct passwd *pw = getpwuid(getuid());
	return pw ? pw->pw_name : NULL;
}

/* flock(2) */

/* Which fds hold a host lock, so that close() releases it. */
static unsigned char gophper_locked[1024 / 8];

int flock(int fd, int op)
{
	int t = gophper_fd_resolve(fd);
	if (t < 0) {
		return -1;
	}
	int flags;
	const char *path = gophper_fd_path(t, &flags);
	if (path == NULL) {
		/* Not a file from open(), such as a socket. */
		errno = EINVAL;
		return -1;
	}
	int err;
	do {
		err = host_file_lock(t, path, (int32_t) strlen(path), op);
	} while (err == EINTR && gophper_signal_restarts());
	if (err != 0) {
		errno = err;
		return -1;
	}
	if (t < 1024) {
		if (op & LOCK_UN) {
			gophper_locked[t / 8] &= (unsigned char) ~(1u << (t % 8));
		} else {
			gophper_locked[t / 8] |= (unsigned char) (1u << (t % 8));
		}
	}
	return 0;
}

/* gophper_lock_release drops the host lock of fd, which is being closed. */
void gophper_lock_release(int fd)
{
	if (fd >= 0 && fd < 1024 && (gophper_locked[fd / 8] & (1u << (fd % 8)))) {
		gophper_locked[fd / 8] &= (unsigned char) ~(1u << (fd % 8));
		host_file_unlock(fd);
	}
}

/* The host name */

int __wrap_gethostname(char *name, size_t len)
{
	char buf[256];
	int32_t n = host_host_name(buf, sizeof(buf) - 1);
	if (n < 0) {
		errno = -n;
		return -1;
	}
	buf[n] = '\0';
	if ((size_t) n >= len) {
		errno = ENAMETOOLONG;
		return -1;
	}
	memcpy(name, buf, (size_t) n + 1);
	return 0;
}

int __wrap_uname(struct utsname *u)
{
	memset(u, 0, sizeof(*u));
	(void) __wrap_gethostname(u->nodename, sizeof(u->nodename)); /* Empty if it has none. */
	char buf[4 * sizeof(u->sysname)];
	if (host_host_uname(buf, sizeof(buf)) < 0) {
		/* Windows. A script must not take it for that: PHP has Unix paths. */
		strcpy(u->sysname, "WASI");
		strcpy(u->release, "0.0.0");
		strcpy(u->version, "0.0.0");
		strcpy(u->machine, "wasm32");
		return 0;
	}
	const char *from = buf;
	char *const to[] = {u->sysname, u->release, u->version, u->machine};
	for (size_t i = 0; i < sizeof(to) / sizeof(*to); i++) {
		strcpy(to[i], from);
		from += strlen(from) + 1;
	}
	return 0;
}

/* gophper_os is PHP_OS, and gophper_os_family PHP_OS_FAMILY: the system PHP
 * runs on, not the one it was built for. */
const char *gophper_os(void)
{
	static struct utsname u;
	if (!u.sysname[0]) {
		(void) __wrap_uname(&u); /* It cannot fail. */
	}
	return u.sysname;
}

const char *gophper_os_family(void)
{
	static const char *const families[][2] = {
		{"Linux", "Linux"}, {"Darwin", "Darwin"}, {"SunOS", "Solaris"}, {"AIX", "AIX"},
		{"FreeBSD", "BSD"}, {"NetBSD", "BSD"}, {"OpenBSD", "BSD"}, {"DragonFly", "BSD"},
	};
	for (size_t i = 0; i < sizeof(families) / sizeof(*families); i++) {
		if (strcmp(gophper_os(), families[i][0]) == 0) {
			return families[i][1];
		}
	}
	return "Unknown";
}

/* File metadata. WASI reports no permissions or owners, and cannot change
 * them. The host does, on the file behind the path. A path with no host
 * file, such as the host's mounts of php.ini, keeps what WASI reports. */

/* gophper_abs makes path absolute, against the working directory. It is NULL
 * with an errno for a path that names nothing, or is too long: a cut one could
 * be another file. */
static const char *gophper_abs(const char *path, char *buf, size_t len)
{
	if (path[0] == '/') {
		return path;
	}
	if (path[0] == '\0') {
		errno = ENOENT;
		return NULL;
	}
	char cwd[PATH_MAX];
	if (getcwd(cwd, sizeof(cwd)) == NULL) {
		return NULL;
	}
	if ((size_t) snprintf(buf, len, "%s/%s", cwd, path) >= len) {
		errno = ENAMETOOLONG;
		return NULL;
	}
	return buf;
}

/* An empty path is no file. To wasi-libc it is the working directory, and
 * chdir() and stat() would work. */
int __real___wasilibc_find_relpath_alloc(const char *path, const char **abs, char **relative, size_t *len, int can_realloc);
int __wrap___wasilibc_find_relpath_alloc(const char *path, const char **abs, char **relative, size_t *len, int can_realloc)
{
	if (path[0] == '\0') {
		errno = ENOENT;
		return -1;
	}
	return __real___wasilibc_find_relpath_alloc(path, abs, relative, len, can_realloc);
}

/* wasi-libc keeps the path as it is, and getcwd() would return "/a/b/..". */
int __real_chdir(const char *path);
int __wrap_chdir(const char *path)
{
	if (path[0] == '\0') {
		errno = ENOENT;
		return -1;
	}
	char real[PATH_MAX];
	return realpath(path, real) != NULL ? __real_chdir(real) : -1;
}

int __wrap_statvfs(const char *__restrict path, struct statvfs *__restrict st)
{
	char buf[PATH_MAX];
	const char *abs = gophper_abs(path, buf, sizeof(buf));
	if (abs == NULL) {
		return -1;
	}
	uint64_t out[4];
	int err = host_path_space(abs, (int32_t) strlen(abs), out);
	if (err != 0) {
		errno = err;
		return -1;
	}
	memset(st, 0, sizeof(*st));
	st->f_bsize = st->f_frsize = (unsigned long) out[0];
	st->f_blocks = out[1];
	st->f_bfree = out[2];
	st->f_bavail = out[3];
	st->f_namemax = NAME_MAX;
	return 0;
}

int mkfifo(const char *path, mode_t mode)
{
	char buf[PATH_MAX];
	const char *abs = gophper_abs(path, buf, sizeof(buf));
	if (abs == NULL) {
		return -1;
	}
	int err = host_path_mkfifo(abs, (int32_t) strlen(abs), (int32_t) mode);
	if (err != 0) {
		errno = err;
		return -1;
	}
	return 0;
}

/* WASI has no times before 1970. */
int __real_utime(const char *path, const struct utimbuf *times);
int __wrap_utime(const char *path, const struct utimbuf *times)
{
	char buf[PATH_MAX];
	const char *abs = gophper_abs(path, buf, sizeof(buf));
	if (abs == NULL) {
		return -1;
	}
	time_t now = time(NULL);
	int err = host_path_times(abs, (int32_t) strlen(abs), times ? times->actime : now, times ? times->modtime : now);
	if (err == ENOENT) {
		return __real_utime(path, times); /* no file of the host's */
	}
	if (err != 0) {
		errno = err;
		return -1;
	}
	return 0;
}

/* strptime with what glibc and the BSDs have, and musl lacks: %Z, which skips
 * the name of a time zone, and the day of the week and of the year. */
char *__real_strptime(const char *__restrict s, const char *__restrict format, struct tm *__restrict tm);
char *__wrap_strptime(const char *__restrict s, const char *__restrict format, struct tm *__restrict tm)
{
	char *part = strdup(format), *rest = (char *) s;
	if (part == NULL) {
		return NULL;
	}
	for (char *from = part, *p = part; rest != NULL; p++) {
		if (*p == '%' && p[1] != '\0' && p[1] != 'Z') {
			p++;
		} else if (*p == '\0' || *p == '%') {
			int zone = p[0] == '%' && p[1] == 'Z';
			*p = '\0';
			rest = __real_strptime(rest, from, tm);
			if (!zone) {
				break;
			}
			if (rest != NULL) {
				rest += strspn(rest, " \t\n");
				rest += strcspn(rest, " \t\n");
			}
			from = ++p + 1;
		}
	}
	free(part);
	if (rest != NULL && tm->tm_mday > 0) {
		struct tm day = {.tm_year = tm->tm_year, .tm_mon = tm->tm_mon, .tm_mday = tm->tm_mday};
		if (timegm(&day) != (time_t) -1) {
			tm->tm_wday = day.tm_wday;
			tm->tm_yday = day.tm_yday;
		}
	}
	return rest;
}

/* wasi-libc's answers for any path, even one that is not there. */
long __real_pathconf(const char *path, int name);
long __wrap_pathconf(const char *path, int name)
{
	struct stat st;
	return stat(path, &st) == 0 ? __real_pathconf(path, name) : -1;
}

/* gophper_stat_time restores a time before 1970, which WASI has as a huge
 * unsigned one. */
static void gophper_stat_time(struct timespec *t)
{
	const int64_t second = 1000000000;
	if (t->tv_sec <= INT64_MAX / second) {
		return;
	}
	int64_t ns = (int64_t) ((uint64_t) t->tv_sec * (uint64_t) second + (uint64_t) t->tv_nsec);
	t->tv_sec = ns / second;
	t->tv_nsec = ns % second;
	if (t->tv_nsec < 0) {
		t->tv_sec--;
		t->tv_nsec += second;
	}
}

/* gophper_stat_fill adds what the host knows more of a file to st: the
 * permissions and the owner, a type that WASI lacks, and the blocks. */
void gophper_stat_fill(const char *path, struct stat *st, int follow)
{
	char buf[PATH_MAX];
	const char *abs = gophper_abs(path, buf, sizeof(buf));
	if (abs == NULL) {
		return;
	}
	gophper_stat_time(&st->st_atim);
	gophper_stat_time(&st->st_mtim);
	gophper_stat_time(&st->st_ctim);
	uint32_t out[6];
	if (host_path_stat(abs, (int32_t) strlen(abs), follow, out) != 0) {
		return;
	}
	mode_t type = st->st_mode & S_IFMT;
	st->st_mode = (type != 0 ? type : (mode_t) out[0] & S_IFMT) | ((mode_t) out[0] & ~S_IFMT);
	st->st_blksize = (blksize_t) out[3];
	st->st_blocks = (blkcnt_t) (out[4] | (uint64_t) out[5] << 32);
	st->st_uid = (uid_t) out[1];
	st->st_gid = (gid_t) out[2];
}

/* gophper_stdio_fill does so for a standard stream, whose type WASI cannot
 * always tell. One that is no file of the host is like a pipe. */
void gophper_stdio_fill(int fd, struct stat *st)
{
	uint32_t out[4];
	if (host_stdio_stat(fd, out) == 0) {
		st->st_mode = (mode_t) out[0];
		st->st_uid = (uid_t) out[1];
		st->st_gid = (gid_t) out[2];
	} else if ((st->st_mode & S_IFMT) == 0) {
		st->st_mode = S_IFIFO | 0600;
	}
}

/* gophper_stdio_reads tells whether a standard stream can be read. WASI would
 * wait for input at the end of a pipe that is for output. */
bool gophper_stdio_reads(int fd)
{
	uint32_t out[4];
	return host_stdio_stat(fd, out) == 0 ? out[3] != 0 : fd == STDIN_FILENO;
}

int __wrap_stat(const char *__restrict path, struct stat *__restrict st)
{
	if (__real_stat(path, st) != 0) {
		return -1;
	}
	gophper_stat_fill(path, st, 1);
	return 0;
}

int __wrap_lstat(const char *__restrict path, struct stat *__restrict st)
{
	if (__real_lstat(path, st) != 0) {
		return -1;
	}
	gophper_stat_fill(path, st, 0);
	return 0;
}

int __wrap_access(const char *path, int mode)
{
	if (__real_access(path, F_OK) != 0) {
		return -1;
	}
	if (mode == F_OK) {
		return 0;
	}
	char buf[PATH_MAX];
	const char *abs = gophper_abs(path, buf, sizeof(buf));
	if (abs == NULL) {
		return -1;
	}
	int err = host_path_access(abs, (int32_t) strlen(abs), mode);
	if (err == ENOENT) {
		/* No host file: WASI's answer stands. */
		return __real_access(path, mode);
	}
	if (err != 0) {
		errno = err;
		return -1;
	}
	return 0;
}

static int gophper_result(int err)
{
	if (err != 0) {
		errno = err;
		return -1;
	}
	return 0;
}

int __wrap_chmod(const char *path, mode_t mode)
{
	char buf[PATH_MAX];
	const char *abs = gophper_abs(path, buf, sizeof(buf));
	if (abs == NULL) {
		return -1;
	}
	return gophper_result(host_path_chmod(abs, (int32_t) strlen(abs), (int32_t) mode));
}

int __wrap_fchmod(int fd, mode_t mode)
{
	int flags;
	const char *path = gophper_fd_path(fd, &flags);
	if (path == NULL) {
		errno = EBADF;
		return -1;
	}
	return gophper_result(host_path_chmod(path, (int32_t) strlen(path), (int32_t) mode));
}

static int gophper_chown(const char *path, uid_t owner, gid_t group, int follow)
{
	char buf[PATH_MAX];
	const char *abs = gophper_abs(path, buf, sizeof(buf));
	if (abs == NULL) {
		return -1;
	}
	return gophper_result(host_path_chown(abs, (int32_t) strlen(abs), (int32_t) owner, (int32_t) group, follow));
}

int chown(const char *path, uid_t owner, gid_t group) { return gophper_chown(path, owner, group, 1); }
int lchown(const char *path, uid_t owner, gid_t group) { return gophper_chown(path, owner, group, 0); }

int fchown(int fd, uid_t owner, gid_t group)
{
	int flags;
	const char *path = gophper_fd_path(fd, &flags);
	if (path == NULL) {
		errno = EBADF;
		return -1;
	}
	return gophper_chown(path, owner, group, 1);
}
