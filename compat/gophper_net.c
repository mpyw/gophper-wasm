/* GOPHPER: sockets and DNS for wasm32-wasip1, backed by the Go host.
 *
 * wasip1 cannot open sockets, and the host's poll_oneoff cannot wait on files
 * the host provides. So sockets live entirely in the host (gophper's internal/hostnet), and
 * this file routes the POSIX calls there:
 *
 * - socket() reserves a real WASI fd by opening /.gophper/socket, so the
 *   number never collides with a file. The host keys the socket by that fd.
 * - read, write, recv, send, close, poll, select, fcntl, ioctl, accept and
 *   shutdown are linked with --wrap. Calls on a socket fd go to the host.
 *   Calls on any other fd go to wasi-libc (__real_*).
 * - Addresses cross the boundary as text ("1.2.3.4:80", "[::1]:80" or a
 *   path). Families, types, flags and options have Linux's numbers there,
 *   so the host never depends on wasi-libc's struct layouts or constants.
 *   Errors come back as WASI errno.
 * - A file descriptor in a control message (SCM_RIGHTS) needs a number here,
 *   so the host hands out handles, and sock_adopt gives each a number.
 */
#include "gophper_compat.h"

#include <arpa/inet.h>
#include <errno.h>
#include <fcntl.h>
#include <ifaddrs.h>
#include <limits.h>
#include <linux/filter.h>
#include <net/if.h>
#include <netdb.h>
#include <netinet/in.h>
#include <netinet/tcp.h>
#include <poll.h>
#include <stdarg.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/ioctl.h>
#include <sys/select.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <sys/uio.h>
#include <sys/un.h>
#include <time.h>
#include <unistd.h>

#define GOPHPER_IMPORT(name) __attribute__((import_module("gophper"), import_name(name)))

/* The host's numbers where wasi-libc has others. See ABI.md. */
enum {
	GOPHPER_AF_UNIX = 1,
	GOPHPER_AF_INET = 2,
	GOPHPER_AF_INET6 = 10,
};
enum {
	GOPHPER_SOCK_STREAM = 1,
	GOPHPER_SOCK_DGRAM = 2,
	GOPHPER_SOCK_RAW = 3,
	GOPHPER_SOCK_RDM = 4,
	GOPHPER_SOCK_SEQPACKET = 5,
};
enum {
	GOPHPER_MSG_OOB = 0x1,
	GOPHPER_MSG_PEEK = 0x2,
	GOPHPER_MSG_WAITALL = 0x100,
};
enum {
	GOPHPER_POLL_IN = 1,
	GOPHPER_POLL_OUT = 2,
	GOPHPER_POLL_HUP = 4,
	GOPHPER_POLL_ERR = 8,
	GOPHPER_POLL_PRI = 16,
	GOPHPER_POLL_FILE = 32, /* the fd is WASI's, not a socket */
};
enum {
	GOPHPER_SOL_SOCKET = 1,
	GOPHPER_SO_RCVTIMEO = 20,
	GOPHPER_SO_SNDTIMEO = 21,
};

/* Room for the text of an address: a path of 108 bytes, or a relative one
 * and the working directory. */
#define GOPHPER_ADDR_MAX 512

/* Return a WASI errno, or 0. The int32_t ones return a count, or -errno. */
GOPHPER_IMPORT("sock_open") int32_t host_sock_open(int32_t fd, int32_t family, int32_t type, int32_t protocol);
GOPHPER_IMPORT("sock_close") int32_t host_sock_close(int32_t fd);
GOPHPER_IMPORT("sock_connect") int32_t host_sock_connect(int32_t fd, const char *addr, int32_t addr_len, int32_t nonblock);
GOPHPER_IMPORT("sock_bind") int32_t host_sock_bind(int32_t fd, const char *addr, int32_t addr_len);
GOPHPER_IMPORT("sock_listen") int32_t host_sock_listen(int32_t fd, int32_t backlog);
GOPHPER_IMPORT("sock_accept") int32_t host_sock_accept(int32_t fd, int32_t new_fd, int32_t nonblock);
GOPHPER_IMPORT("sock_recv") int32_t host_sock_recv(int32_t fd, void *buf, int32_t len, int32_t flags, char *from, int32_t from_cap, int32_t *from_len);
GOPHPER_IMPORT("sock_send") int32_t host_sock_send(int32_t fd, const void *buf, int32_t len, int32_t flags, const char *to, int32_t to_len);
GOPHPER_IMPORT("sock_shutdown") int32_t host_sock_shutdown(int32_t fd, int32_t how);
GOPHPER_IMPORT("sock_name") int32_t host_sock_name(int32_t fd, int32_t peer, char *out, int32_t out_cap, int32_t *out_len);
GOPHPER_IMPORT("sock_getopt") int32_t host_sock_getopt(int32_t fd, int32_t level, int32_t opt, void *value, int32_t cap, uint32_t *len);
GOPHPER_IMPORT("sock_setopt") int32_t host_sock_setopt(int32_t fd, int32_t level, int32_t opt, const void *value, int32_t len);
GOPHPER_IMPORT("sock_poll") int32_t host_sock_poll(int32_t *fds, int32_t *events, int32_t *revents, int32_t n, int32_t timeout_ms);
GOPHPER_IMPORT("sock_available") int32_t host_sock_available(int32_t fd);
GOPHPER_IMPORT("sock_pair") int32_t host_sock_pair(int32_t a, int32_t b, int32_t type, int32_t protocol);
GOPHPER_IMPORT("sock_sendmsg") int32_t host_sock_sendmsg(int32_t fd, const void *buf, int32_t len, int32_t flags, const char *to, int32_t to_len, const void *ctl, int32_t ctl_len);
GOPHPER_IMPORT("sock_recvmsg") int32_t host_sock_recvmsg(int32_t fd, void *buf, int32_t len, int32_t flags, char *from, int32_t from_cap, int32_t *from_len, void *ctl, int32_t ctl_cap, int32_t *ctl_len, int32_t *out_flags);
GOPHPER_IMPORT("sock_adopt") int32_t host_sock_adopt(int32_t handle, int32_t fd);
GOPHPER_IMPORT("sock_atmark") int32_t host_sock_atmark(int32_t fd);
GOPHPER_IMPORT("net_interfaces") int32_t host_net_interfaces(char *out, int32_t out_cap);
GOPHPER_IMPORT("dns_lookup") int32_t host_dns_lookup(const char *name, int32_t name_len, int32_t family, char *out, int32_t out_cap);
GOPHPER_IMPORT("dns_reverse") int32_t host_dns_reverse(const char *addr, int32_t addr_len, char *out, int32_t out_cap);

ssize_t __real_read(int, void *, size_t);
ssize_t __real_write(int, const void *, size_t);
ssize_t __real_readv(int, const struct iovec *, int);
ssize_t __real_writev(int, const struct iovec *, int);
ssize_t __real_recv(int, void *, size_t, int);
ssize_t __real_send(int, const void *, size_t, int);
int __real_close(int);
int __real_poll(struct pollfd *, nfds_t, int);
int __real_select(int, fd_set *, fd_set *, fd_set *, struct timeval *);
int __real_fcntl(int, int, ...);
int __real_ioctl(int, int, ...);
int __real_accept(int, struct sockaddr *__restrict, socklen_t *__restrict);
int __real_accept4(int, struct sockaddr *__restrict, socklen_t *__restrict, int);
int __real_shutdown(int, int);

/* compat/gophper_fd.c: fd aliases from dup(2). Every wrapper resolves its
 * fd first, so a duplicate of a socket is that socket. */
int gophper_fd_resolve(int fd);
bool gophper_fd_close_name(int fd, int *target, bool *last);
int gophper_fd_fcntl_dupfd(int fd);
void gophper_fd_forget(int fd);
void gophper_lock_release(int fd);
/* compat/gophper_sqlite.c: record locks. */
int gophper_range_fcntl(int fd, int cmd, struct flock *l);
void gophper_range_close(int fd);
/* The fd whose record locks always succeed. See __wrap_fcntl. */
static int gophper_fcntl_private_fd = -1;

#define GOPHPER_RESOLVE(fd)              \
	do {                                 \
		(fd) = gophper_fd_resolve(fd);   \
		if ((fd) < 0) {                  \
			return -1;                   \
		}                                \
	} while (0)

/* The socket table: which fds are host sockets, and their local state. */

struct gophper_socket {
	bool used;
	bool nonblock;
	/* One end of a pipe(2), or a file from another process. Only read,
	 * write, poll and the like work on it, as on Linux. */
	bool pipe;
	int family;
	int type;
};

static struct gophper_socket *gophper_sockets;
static int gophper_sockets_cap;

static struct gophper_socket *gophper_socket_get(int fd)
{
	if (fd < 0 || fd >= gophper_sockets_cap || !gophper_sockets[fd].used) {
		return NULL;
	}
	return &gophper_sockets[fd];
}

static struct gophper_socket *gophper_socket_add(int fd)
{
	if (fd >= gophper_sockets_cap) {
		int cap = gophper_sockets_cap ? gophper_sockets_cap : 64;
		while (cap <= fd) {
			cap *= 2;
		}
		struct gophper_socket *grown = realloc(gophper_sockets, cap * sizeof(*grown));
		if (grown == NULL) {
			return NULL;
		}
		memset(grown + gophper_sockets_cap, 0, (cap - gophper_sockets_cap) * sizeof(*grown));
		gophper_sockets = grown;
		gophper_sockets_cap = cap;
	}
	memset(&gophper_sockets[fd], 0, sizeof(gophper_sockets[fd]));
	gophper_sockets[fd].used = true;
	return &gophper_sockets[fd];
}

bool gophper_signal_restarts(void); /* gophper_signal.c */
static int gophper_fail(int err)
{
	if (err == EINTR) {
		/* A signal's action comes before the call returns. The default one
		 * may end PHP, which would print a warning about the call first. */
		(void) gophper_signal_restarts();
	}
	errno = err;
	return -1;
}

/* gophper_socket_only is gophper_socket_get for the calls that take nothing
 * but sockets. It fails with ENOTSOCK for a pipe or a file. */
static struct gophper_socket *gophper_socket_only(int fd)
{
	struct gophper_socket *s = gophper_socket_get(fd);
	if (s == NULL || s->pipe) {
		errno = ENOTSOCK;
		return NULL;
	}
	return s;
}

/* gophper_socket_kind tells gophper_fd.c and gophper_proc.c what fd is:
 * 0 for neither, 1 for a socket, 2 for a pipe. fd must be resolved. */
int gophper_socket_kind(int fd)
{
	struct gophper_socket *s = gophper_socket_get(fd);
	return s == NULL ? 0 : s->pipe ? 2 : 1;
}

/* gophper_pipe_add marks fd, a reserved placeholder, as a pipe end. */
bool gophper_pipe_add(int fd)
{
	struct gophper_socket *s = gophper_socket_add(fd);
	if (s == NULL) {
		return false;
	}
	s->pipe = true;
	s->family = AF_UNIX;
	s->type = SOCK_STREAM;
	return true;
}

/* Opens a placeholder file to reserve an fd number for a new socket. */
static int gophper_socket_reserve(void)
{
	return open("/.gophper/socket", O_RDONLY);
}

static int gophper_host_family(int family)
{
	switch (family) {
	case AF_UNIX: return GOPHPER_AF_UNIX;
	case AF_INET: return GOPHPER_AF_INET;
	case AF_INET6: return GOPHPER_AF_INET6;
	}
	return -1;
}

static int gophper_guest_family(int family)
{
	switch (family) {
	case GOPHPER_AF_UNIX: return AF_UNIX;
	case GOPHPER_AF_INET: return AF_INET;
	case GOPHPER_AF_INET6: return AF_INET6;
	}
	return AF_UNSPEC;
}

static const struct {
	int guest, host;
} gophper_types[] = {
	{SOCK_STREAM, GOPHPER_SOCK_STREAM}, {SOCK_DGRAM, GOPHPER_SOCK_DGRAM}, {SOCK_RAW, GOPHPER_SOCK_RAW},
	{SOCK_RDM, GOPHPER_SOCK_RDM}, {SOCK_SEQPACKET, GOPHPER_SOCK_SEQPACKET},
};
#define GOPHPER_TYPES ((int) (sizeof(gophper_types) / sizeof(gophper_types[0])))

static int gophper_host_type(int type)
{
	for (int i = 0; i < GOPHPER_TYPES; i++) {
		if (gophper_types[i].guest == type) {
			return gophper_types[i].host;
		}
	}
	return -1;
}

static int gophper_guest_type(int type)
{
	for (int i = 0; i < GOPHPER_TYPES; i++) {
		if (gophper_types[i].host == type) {
			return gophper_types[i].guest;
		}
	}
	return 0;
}

/* Address conversion */

static int gophper_addr_to_text(const struct sockaddr *sa, socklen_t len, char *out, size_t cap)
{
	char ip[INET6_ADDRSTRLEN];

	if (sa == NULL) {
		return gophper_fail(EFAULT);
	}
	switch (sa->sa_family) {
	case AF_INET: {
		const struct sockaddr_in *in = (const struct sockaddr_in *) sa;
		if (len < sizeof(*in) || inet_ntop(AF_INET, &in->sin_addr, ip, sizeof(ip)) == NULL) {
			return gophper_fail(EINVAL);
		}
		return snprintf(out, cap, "%s:%u", ip, ntohs(in->sin_port));
	}
	case AF_INET6: {
		const struct sockaddr_in6 *in6 = (const struct sockaddr_in6 *) sa;
		if (len < sizeof(*in6) || inet_ntop(AF_INET6, &in6->sin6_addr, ip, sizeof(ip)) == NULL) {
			return gophper_fail(EINVAL);
		}
		if (in6->sin6_scope_id != 0) {
			return snprintf(out, cap, "[%s%%%u]:%u", ip, in6->sin6_scope_id, ntohs(in6->sin6_port));
		}
		return snprintf(out, cap, "[%s]:%u", ip, ntohs(in6->sin6_port));
	}
	case AF_UNIX: {
		const struct sockaddr_un *un = (const struct sockaddr_un *) sa;
		size_t max = len > offsetof(struct sockaddr_un, sun_path) ? len - offsetof(struct sockaddr_un, sun_path) : 0;
		if (max > sizeof(un->sun_path)) {
			max = sizeof(un->sun_path);
		}
		if (max > 0 && un->sun_path[0] == '\0') {
			/* An abstract name of Linux: all of it counts, NULs too. A
			 * path that is empty, as PHP passes it, is one of no length. */
			memcpy(out, un->sun_path, max);
			return (int) max;
		}
		int plen = (int) strnlen(un->sun_path, max);
		/* The host maps paths as the mounts do, and knows no working
		 * directory: chdir() happens here. So the directory goes before a
		 * relative path, with a NUL between: the name stays the relative one. */
		int n;
		if (plen > 0 && un->sun_path[0] != '/') {
			char cwd[PATH_MAX];
			if (getcwd(cwd, sizeof(cwd)) == NULL) {
				return -1;
			}
			n = snprintf(out, cap, "%s%c%.*s", cwd, 0, plen, un->sun_path);
		} else {
			n = snprintf(out, cap, "%.*s", plen, un->sun_path);
		}
		/* snprintf returns the length it would have written: the callers
		 * would pass the host bytes past the end of out. */
		if (n < 0 || (size_t) n >= cap) {
			return gophper_fail(ENAMETOOLONG);
		}
		return n;
	}
	}
	return gophper_fail(EAFNOSUPPORT);
}

/* Parses the n bytes of "1.2.3.4:80", "[::1]:80", "[fe80::1%2]:80" or a path,
 * as the host formats them. text has room for one more byte. No text is no
 * address. */
static void gophper_text_to_addr(char *text, int n, int family, struct sockaddr *sa, socklen_t *len)
{
	struct sockaddr_storage ss;
	socklen_t size = 0;

	if (sa == NULL || len == NULL) {
		return;
	}
	memset(&ss, 0, sizeof(ss));
	text[n] = '\0';
	if (family == AF_UNIX) {
		struct sockaddr_un *un = (struct sockaddr_un *) &ss;
		if (n > (int) sizeof(un->sun_path)) {
			n = sizeof(un->sun_path);
		}
		un->sun_family = AF_UNIX;
		memcpy(un->sun_path, text, n);
		size = offsetof(struct sockaddr_un, sun_path) + n;
		if (n > 0 && text[0] != '\0' && n < (int) sizeof(un->sun_path)) {
			size++; /* the NUL after a path */
		}
	} else if (n > 0) {
		char *colon = strrchr(text, ':');
		unsigned port = colon ? (unsigned) atoi(colon + 1) : 0;
		if (colon) {
			*colon = '\0';
		}
		if (text[0] == '[') {
			struct sockaddr_in6 *in6 = (struct sockaddr_in6 *) &ss;
			text[strlen(text) - 1] = '\0';
			char *zone = strchr(text, '%');
			if (zone) {
				*zone = '\0';
				in6->sin6_scope_id = strtoul(zone + 1, NULL, 10);
			}
			in6->sin6_family = AF_INET6;
			in6->sin6_port = htons(port);
			inet_pton(AF_INET6, text + 1, &in6->sin6_addr);
			size = sizeof(*in6);
		} else {
			struct sockaddr_in *in = (struct sockaddr_in *) &ss;
			in->sin_family = AF_INET;
			in->sin_port = htons(port);
			inet_pton(AF_INET, text, &in->sin_addr);
			size = sizeof(*in);
		}
	}
	memcpy(sa, &ss, size < *len ? size : *len);
	*len = size;
}

/* socket(2) and friends */

int socket(int domain, int type, int protocol)
{
	bool nonblock = (type & SOCK_NONBLOCK) != 0;
	int base = type & ~(SOCK_NONBLOCK | SOCK_CLOEXEC);
	int family = gophper_host_family(domain), host_type = gophper_host_type(base);

	if (family < 0) {
		return gophper_fail(EAFNOSUPPORT);
	}
	if (host_type < 0) {
		return gophper_fail(EPROTONOSUPPORT);
	}
	int fd = gophper_socket_reserve();
	if (fd < 0) {
		return -1;
	}
	struct gophper_socket *s = gophper_socket_add(fd);
	if (s == NULL) {
		__real_close(fd);
		return gophper_fail(ENOMEM);
	}
	int err = host_sock_open(fd, family, host_type, protocol);
	if (err != 0) {
		s->used = false;
		__real_close(fd);
		return gophper_fail(err);
	}
	s->nonblock = nonblock;
	s->family = domain;
	s->type = base;
	return fd;
}

int socketpair(int domain, int type, int protocol, int sv[2])
{
	int base = type & ~(SOCK_NONBLOCK | SOCK_CLOEXEC);
	int host_type = gophper_host_type(base);
	if (domain != AF_UNIX) {
		return gophper_fail(gophper_host_family(domain) < 0 ? EAFNOSUPPORT : EOPNOTSUPP);
	}
	if (host_type < 0) {
		return gophper_fail(EPROTONOSUPPORT);
	}
	int fds[2] = {gophper_socket_reserve(), -1};
	if (fds[0] < 0) {
		return -1;
	}
	fds[1] = gophper_socket_reserve();
	if (fds[1] < 0) {
		__real_close(fds[0]);
		return -1;
	}
	for (int i = 0; i < 2; i++) {
		struct gophper_socket *s = gophper_socket_add(fds[i]);
		if (s == NULL) {
			close(fds[0]);
			close(fds[1]);
			return gophper_fail(ENOMEM);
		}
		s->nonblock = (type & SOCK_NONBLOCK) != 0;
		s->family = AF_UNIX;
		s->type = base;
	}
	int err = host_sock_pair(fds[0], fds[1], host_type, protocol);
	if (err != 0) {
		close(fds[0]);
		close(fds[1]);
		return gophper_fail(err);
	}
	sv[0] = fds[0];
	sv[1] = fds[1];
	return 0;
}

int connect(int fd, const struct sockaddr *addr, socklen_t len)
{
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_only(fd);
	char text[GOPHPER_ADDR_MAX];

	if (s == NULL) {
		return -1;
	}
	int n = gophper_addr_to_text(addr, len, text, sizeof(text));
	if (n < 0) {
		return -1;
	}
	int err = host_sock_connect(fd, text, n, s->nonblock);
	return err ? gophper_fail(err) : 0;
}

int bind(int fd, const struct sockaddr *addr, socklen_t len)
{
	GOPHPER_RESOLVE(fd);
	char text[GOPHPER_ADDR_MAX];

	if (gophper_socket_only(fd) == NULL) {
		return -1;
	}
	int n = gophper_addr_to_text(addr, len, text, sizeof(text));
	if (n < 0) {
		return -1;
	}
	int err = host_sock_bind(fd, text, n);
	return err ? gophper_fail(err) : 0;
}

int listen(int fd, int backlog)
{
	GOPHPER_RESOLVE(fd);
	if (gophper_socket_only(fd) == NULL) {
		return -1;
	}
	int err = host_sock_listen(fd, backlog);
	return err ? gophper_fail(err) : 0;
}

static bool gophper_goes_on(int err, int fd, int timeout);

static int gophper_accept(int fd, struct sockaddr *addr, socklen_t *len, int flags)
{
	struct gophper_socket *s = gophper_socket_only(fd);
	if (s == NULL) {
		return -1;
	}
	int new_fd = gophper_socket_reserve();

	if (new_fd < 0) {
		return -1;
	}
	struct gophper_socket *ns = gophper_socket_add(new_fd);
	if (ns == NULL) {
		__real_close(new_fd);
		return gophper_fail(ENOMEM);
	}
	/* gophper_socket_add may move the table. */
	s = gophper_socket_get(fd);
	int err;
	do {
		err = host_sock_accept(fd, new_fd, s->nonblock);
	} while (gophper_goes_on(err, fd, SO_RCVTIMEO));
	if (err != 0) {
		ns->used = false;
		__real_close(new_fd);
		return gophper_fail(err);
	}
	ns->nonblock = (flags & SOCK_NONBLOCK) != 0;
	ns->family = s->family;
	ns->type = s->type;
	if (addr != NULL && len != NULL) {
		getpeername(new_fd, addr, len);
	}
	return new_fd;
}

int __wrap_accept(int fd, struct sockaddr *__restrict addr, socklen_t *__restrict len)
{
	GOPHPER_RESOLVE(fd);
	if (gophper_socket_get(fd) == NULL) {
		return __real_accept(fd, addr, len);
	}
	return gophper_accept(fd, addr, len, 0);
}

int __wrap_accept4(int fd, struct sockaddr *__restrict addr, socklen_t *__restrict len, int flags)
{
	GOPHPER_RESOLVE(fd);
	if (gophper_socket_get(fd) == NULL) {
		return __real_accept4(fd, addr, len, flags);
	}
	return gophper_accept(fd, addr, len, flags);
}

static int gophper_name(int fd, int peer, struct sockaddr *addr, socklen_t *len)
{
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_only(fd);
	char text[GOPHPER_ADDR_MAX];
	int32_t n = 0;

	if (s == NULL) {
		return -1;
	}
	int err = host_sock_name(fd, peer, text, sizeof(text) - 1, &n);
	if (err != 0) {
		return gophper_fail(err);
	}
	gophper_text_to_addr(text, n, s->family, addr, len);
	return 0;
}

int getsockname(int fd, struct sockaddr *__restrict addr, socklen_t *__restrict len)
{
	return gophper_name(fd, 0, addr, len);
}

int getpeername(int fd, struct sockaddr *__restrict addr, socklen_t *__restrict len)
{
	return gophper_name(fd, 1, addr, len);
}

/* gophper_option gives the host's numbers for an option. The others are the
 * same on both sides. */
static void gophper_option(int *level, int *name)
{
	if (*level != SOL_SOCKET) {
		return;
	}
	*level = GOPHPER_SOL_SOCKET;
	switch (*name) {
	case SO_RCVTIMEO: *name = GOPHPER_SO_RCVTIMEO; break;
	case SO_SNDTIMEO: *name = GOPHPER_SO_SNDTIMEO; break;
	}
}

int getsockopt(int fd, int level, int name, void *__restrict value, socklen_t *__restrict len)
{
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_only(fd);

	if (s == NULL) {
		return -1;
	}
	if (value == NULL || len == NULL) {
		return gophper_fail(EFAULT);
	}
	if (level == SOL_SOCKET && (name == SO_TYPE || name == SO_DOMAIN)) {
		int v = name == SO_TYPE ? s->type : s->family;
		if (*len > sizeof(v)) {
			*len = sizeof(v);
		}
		memcpy(value, &v, *len);
		return 0;
	}
	gophper_option(&level, &name);
	uint32_t n = 0;
	int err = host_sock_getopt(fd, level, name, value, *len > INT32_MAX ? INT32_MAX : (int32_t) *len, &n);
	if (err != 0) {
		return gophper_fail(err);
	}
	*len = n;
	return 0;
}

/* Appends the address in ss, without its family and port, to a value for the
 * host. Returns the new length, or -1. */
static int gophper_group_addr(char *out, int at, const struct sockaddr_storage *ss, int family)
{
	if (ss->ss_family != family) {
		return gophper_fail(EINVAL);
	}
	if (family == AF_INET6) {
		memcpy(out + at, &((const struct sockaddr_in6 *) ss)->sin6_addr, 16);
		return at + 16;
	}
	memcpy(out + at, &((const struct sockaddr_in *) ss)->sin_addr, 4);
	return at + 4;
}

int setsockopt(int fd, int level, int name, const void *value, socklen_t len)
{
	GOPHPER_RESOLVE(fd);
	if (gophper_socket_only(fd) == NULL) {
		return -1;
	}
	if (value == NULL && len > 0) {
		return gophper_fail(EFAULT);
	}
	/* The values that hold an address or a pointer are packed for the host. */
	char group[sizeof(uint32_t) + 2 * 16];
	if (level == IPPROTO_IP || level == IPPROTO_IPV6) {
		int family = level == IPPROTO_IP ? AF_INET : AF_INET6;
		int n = sizeof(uint32_t);
		switch (name) {
		case MCAST_JOIN_GROUP:
		case MCAST_LEAVE_GROUP: {
			const struct group_req *req = value;
			if (len < sizeof(*req)) {
				return gophper_fail(EINVAL);
			}
			memcpy(group, &req->gr_interface, sizeof(uint32_t));
			n = gophper_group_addr(group, n, &req->gr_group, family);
			break;
		}
		case MCAST_JOIN_SOURCE_GROUP:
		case MCAST_LEAVE_SOURCE_GROUP:
		case MCAST_BLOCK_SOURCE:
		case MCAST_UNBLOCK_SOURCE: {
			const struct group_source_req *req = value;
			if (len < sizeof(*req)) {
				return gophper_fail(EINVAL);
			}
			memcpy(group, &req->gsr_interface, sizeof(uint32_t));
			n = gophper_group_addr(group, n, &req->gsr_group, family);
			if (n > 0) {
				n = gophper_group_addr(group, n, &req->gsr_source, family);
			}
			break;
		}
		default:
			n = 0;
		}
		if (n < 0) {
			return -1;
		}
		if (n > 0) {
			value = group;
			len = n;
		}
	} else if (level == SOL_SOCKET && name == SO_ATTACH_REUSEPORT_CBPF) {
		const struct sock_fprog *prog = value;
		if (len != sizeof(*prog)) {
			return gophper_fail(EINVAL);
		}
		len = prog->len * sizeof(*prog->filter);
		value = prog->filter;
	}
	gophper_option(&level, &name);
	int err = host_sock_setopt(fd, level, name, value, len > INT32_MAX ? INT32_MAX : (int32_t) len);
	return err ? gophper_fail(err) : 0;
}

int sockatmark(int fd)
{
	GOPHPER_RESOLVE(fd);
	if (gophper_socket_only(fd) == NULL) {
		return -1;
	}
	int32_t n = host_sock_atmark(fd);
	return n < 0 ? gophper_fail(-n) : n;
}

/* Data transfer */

static const struct {
	int guest, host;
} gophper_flags[] = {
	{MSG_OOB, GOPHPER_MSG_OOB}, {MSG_PEEK, GOPHPER_MSG_PEEK}, {MSG_WAITALL, GOPHPER_MSG_WAITALL},
};
#define GOPHPER_FLAGS ((int) (sizeof(gophper_flags) / sizeof(gophper_flags[0])))

/* gophper_msg_flags gives the host's bits. The others are the same. */
static int gophper_msg_flags(const struct gophper_socket *s, int flags)
{
	int out = flags;
	for (int i = 0; i < GOPHPER_FLAGS; i++) {
		out &= ~gophper_flags[i].guest;
	}
	for (int i = 0; i < GOPHPER_FLAGS; i++) {
		if (flags & gophper_flags[i].guest) {
			out |= gophper_flags[i].host;
		}
	}
	return s->nonblock ? out | MSG_DONTWAIT : out;
}

/* gophper_goes_on tells whether a blocking call that a signal ended goes on:
 * after handlers with SA_RESTART, unless the socket has a timeout, which would
 * start again. See signal(7). */
static bool gophper_goes_on(int err, int fd, int timeout)
{
	if (err != EINTR) {
		return false;
	}
	struct timeval tv = {0};
	socklen_t len = sizeof(tv);
	if (getsockopt(fd, SOL_SOCKET, timeout, &tv, &len) != 0 || tv.tv_sec != 0 || tv.tv_usec != 0) {
		return false;
	}
	return gophper_signal_restarts();
}

static ssize_t gophper_result(int32_t n)
{
	return n < 0 ? gophper_fail(-n) : n;
}

static ssize_t gophper_recv(struct gophper_socket *s, int fd, void *buf, size_t len, int flags, struct sockaddr *from, socklen_t *from_len)
{
	char text[GOPHPER_ADDR_MAX];
	int32_t text_len = 0;
	int32_t n;
	do {
		n = host_sock_recv(fd, buf, len > INT32_MAX ? INT32_MAX : (int32_t) len, gophper_msg_flags(s, flags), text, sizeof(text) - 1, &text_len);
	} while (gophper_goes_on(-n, fd, SO_RCVTIMEO));

	if (n >= 0 && from != NULL && from_len != NULL) {
		if (text_len == 0) {
			*from_len = 0; /* a stream, or a sender with no name */
		} else {
			gophper_text_to_addr(text, text_len, s->family, from, from_len);
		}
	}
	return gophper_result(n);
}

static ssize_t gophper_send(struct gophper_socket *s, int fd, const void *buf, size_t len, int flags, const struct sockaddr *to, socklen_t to_len)
{
	char text[GOPHPER_ADDR_MAX];
	int n = 0;

	if (to != NULL) {
		n = gophper_addr_to_text(to, to_len, text, sizeof(text));
		if (n < 0) {
			return -1;
		}
	}
	int32_t sent;
	do {
		sent = host_sock_send(fd, buf, len > INT32_MAX ? INT32_MAX : (int32_t) len, gophper_msg_flags(s, flags), to ? text : NULL, n);
	} while (gophper_goes_on(-sent, fd, SO_SNDTIMEO));
	return gophper_result(sent);
}

ssize_t __wrap_read(int fd, void *buf, size_t len);
ssize_t __wrap_write(int fd, const void *buf, size_t len);

/* gophper_stdio_socket tells whether fd is a standard stream that the host has
 * a socket for, as proc_open() gives with "socket". PHP uses it as one. */
static bool gophper_stdio_socket(int fd)
{
	struct stat st;
	return fd >= 0 && fd <= STDERR_FILENO && fstat(fd, &st) == 0 && S_ISSOCK(st.st_mode);
}

ssize_t __wrap_recv(int fd, void *buf, size_t len, int flags)
{
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_get(fd);
	if (s == NULL) {
		if (gophper_stdio_socket(fd)) {
			/* Peeking asks whether the other end has gone. A read tells. */
			return flags & MSG_PEEK ? gophper_fail(EAGAIN) : __wrap_read(fd, buf, len);
		}
		return __real_recv(fd, buf, len, flags);
	}
	return s->pipe ? gophper_fail(ENOTSOCK) : gophper_recv(s, fd, buf, len, flags, NULL, NULL);
}

ssize_t __wrap_send(int fd, const void *buf, size_t len, int flags)
{
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_get(fd);
	if (s == NULL) {
		if (gophper_stdio_socket(fd)) {
			return __wrap_write(fd, buf, len);
		}
		return __real_send(fd, buf, len, flags);
	}
	return s->pipe ? gophper_fail(ENOTSOCK) : gophper_send(s, fd, buf, len, flags, NULL, 0);
}

ssize_t recvfrom(int fd, void *__restrict buf, size_t len, int flags, struct sockaddr *__restrict from, socklen_t *__restrict from_len)
{
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_only(fd);
	return s ? gophper_recv(s, fd, buf, len, flags, from, from_len) : -1;
}

ssize_t sendto(int fd, const void *buf, size_t len, int flags, const struct sockaddr *to, socklen_t to_len)
{
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_only(fd);
	return s ? gophper_send(s, fd, buf, len, flags, to, to_len) : -1;
}


/* The files whose reads never wait, a bit for each fd. gophper_fd_opened
 * clears it. */
static uint32_t gophper_regular[32];

void gophper_fd_opened(int fd)
{
	if (fd >= 0 && fd < 1024) {
		gophper_regular[fd / 32] &= ~(1u << (fd % 32));
	}
}

const char *gophper_fd_path(int fd, int *flags); /* gophper_fd.c */
bool gophper_stdio_reads(int fd); /* gophper_sys.c */

/* gophper_wait_input waits for a file of WASI's to have input, where the host
 * can. WASI's own read would sit out a signal: Ctrl-C during fgets(STDIN) did
 * nothing. It returns false, with errno set, for an interrupt, and for an
 * output that nothing can be read from. */
static bool gophper_wait_input(int fd)
{
	if (fd < 0 || (fd < 1024 && (gophper_regular[fd / 32] & (1u << (fd % 32))))) {
		return true;
	}
	__wasi_fdstat_t st;
	if (__wasi_fd_fdstat_get(fd, &st) != 0) {
		return true; /* the read tells */
	}
	if (st.fs_filetype == __WASI_FILETYPE_REGULAR_FILE || st.fs_filetype == __WASI_FILETYPE_DIRECTORY) {
		if (fd < 1024) {
			gophper_regular[fd / 32] |= 1u << (fd % 32);
		}
		return true;
	}
	int flags;
	if ((fd == STDOUT_FILENO || fd == STDERR_FILENO) && !gophper_fd_path(fd, &flags) && !gophper_stdio_reads(fd)) {
		errno = EBADF;
		return false;
	}
	if (st.fs_flags & __WASI_FDFLAGS_NONBLOCK) {
		return true;
	}
	int32_t want = GOPHPER_POLL_IN | GOPHPER_POLL_FILE, got = 0, r;
	do {
		r = host_sock_poll(&fd, &want, &got, 1, -1);
	} while (r == -EINTR && gophper_signal_restarts());
	if (r < 0 && r != -ENOTSUP) {
		errno = -r;
		return false;
	}
	return true;
}

ssize_t __wrap_read(int fd, void *buf, size_t len)
{
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_get(fd);
	if (s) {
		return gophper_recv(s, fd, buf, len, 0, NULL, NULL);
	}
	return len == 0 || gophper_wait_input(fd) ? __real_read(fd, buf, len) : -1;
}

ssize_t __wrap_write(int fd, const void *buf, size_t len)
{
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_get(fd);
	return s ? gophper_send(s, fd, buf, len, 0, NULL, 0) : __real_write(fd, buf, len);
}

/* One buffer in place of several, since a call to the host takes one: a
 * datagram goes and comes in one call. */
struct gophper_joined {
	char *buf;
	size_t len;
	bool own;
};

static bool gophper_join(struct gophper_joined *j, const struct iovec *iov, int iovcnt)
{
	*j = (struct gophper_joined){0};
	if (iovcnt == 1) {
		j->buf = iov[0].iov_base;
		j->len = iov[0].iov_len;
		return true;
	}
	for (int i = 0; i < iovcnt; i++) {
		if (iov[i].iov_len > INT32_MAX - j->len) {
			errno = EINVAL;
			return false;
		}
		j->len += iov[i].iov_len;
	}
	if (j->len == 0) {
		return true;
	}
	j->own = true;
	j->buf = malloc(j->len);
	return j->buf != NULL; /* malloc sets ENOMEM */
}

static void gophper_gather(struct gophper_joined *j, const struct iovec *iov, int iovcnt)
{
	size_t at = 0;
	for (int i = 0; j->own && i < iovcnt; i++) {
		if (iov[i].iov_len > 0) {
			memcpy(j->buf + at, iov[i].iov_base, iov[i].iov_len);
			at += iov[i].iov_len;
		}
	}
}

/* Puts the first n bytes where iov says. n may be more than there is room
 * for, as MSG_TRUNC reports it. */
static void gophper_scatter(struct gophper_joined *j, const struct iovec *iov, int iovcnt, ssize_t n)
{
	size_t at = 0, end = n < 0 ? 0 : (size_t) n < j->len ? (size_t) n : j->len;
	for (int i = 0; j->own && i < iovcnt && at < end; i++) {
		size_t part = iov[i].iov_len < end - at ? iov[i].iov_len : end - at;
		if (part > 0) {
			memcpy(iov[i].iov_base, j->buf + at, part);
			at += part;
		}
	}
}

static void gophper_unjoin(struct gophper_joined *j)
{
	if (j->own) {
		int err = errno;
		free(j->buf);
		errno = err;
	}
}

ssize_t __wrap_readv(int fd, const struct iovec *iov, int iovcnt)
{
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_get(fd);
	if (s == NULL) {
		return gophper_wait_input(fd) ? __real_readv(fd, iov, iovcnt) : -1;
	}
	struct gophper_joined j;
	if (!gophper_join(&j, iov, iovcnt)) {
		return -1;
	}
	ssize_t n = gophper_recv(s, fd, j.buf, j.len, 0, NULL, NULL);
	gophper_scatter(&j, iov, iovcnt, n);
	gophper_unjoin(&j);
	return n;
}

ssize_t __wrap_writev(int fd, const struct iovec *iov, int iovcnt)
{
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_get(fd);
	if (s == NULL) {
		return __real_writev(fd, iov, iovcnt);
	}
	struct gophper_joined j;
	if (!gophper_join(&j, iov, iovcnt)) {
		return -1;
	}
	gophper_gather(&j, iov, iovcnt);
	ssize_t n = gophper_send(s, fd, j.buf, j.len, 0, NULL, 0);
	gophper_unjoin(&j);
	return n;
}

/* Messages with control data. The host takes a struct cmsghdr as wasm32 lays
 * it out, but the level of a socket option is Linux's, and each descriptor of
 * SCM_RIGHTS is two numbers:
 *
 * - Sent: the fd, and -1 for a socket or a pipe. Anything else may have no
 *   file on the host. A duplicate of it stays open here, and is the second
 *   number. If the message comes back to this instance, that duplicate is
 *   what the receiver gets.
 * - Received: a handle for sock_adopt or -1, and such a duplicate or -1. */

/* The duplicates in messages not received yet. A message to another process
 * never comes back, so the oldest ones go once there are too many. */
static int gophper_kept[256];
static int gophper_kept_count;

/* Takes fd out of the list, and returns whether it was there. */
static bool gophper_kept_take(int fd)
{
	for (int i = 0; i < gophper_kept_count; i++) {
		if (gophper_kept[i] == fd) {
			gophper_kept_count--;
			memmove(&gophper_kept[i], &gophper_kept[i + 1], (gophper_kept_count - i) * sizeof(int));
			return true;
		}
	}
	return false;
}

static void gophper_kept_drop(int fd)
{
	if (gophper_kept_take(fd)) {
		host_sock_close(fd);
		close(fd);
	}
}

/* Returns a duplicate of fd to keep, or -1. */
static int gophper_keep(int fd)
{
	int kept = dup(fd);
	if (kept < 0) {
		return -1;
	}
	if (gophper_kept_count == (int) (sizeof(gophper_kept) / sizeof(gophper_kept[0]))) {
		gophper_kept_drop(gophper_kept[0]);
	}
	gophper_kept[gophper_kept_count++] = kept;
	return kept;
}

/* The control messages for the host. Its descriptors take twice the room. */
struct gophper_control {
	char *buf;
	int len;
	/* The kept duplicates among them, to drop when the call fails. */
	int *kept;
	int nkept;
};

static void gophper_control_free(struct gophper_control *c, bool failed)
{
	int err = errno;
	for (int i = 0; failed && i < c->nkept; i++) {
		gophper_kept_drop(c->kept[i]);
	}
	free(c->kept);
	free(c->buf);
	errno = err;
}

static bool gophper_control_make(struct gophper_control *c, const struct msghdr *msg)
{
	*c = (struct gophper_control){0};
	if (msg->msg_control == NULL || msg->msg_controllen < sizeof(struct cmsghdr)) {
		return true;
	}
	if (msg->msg_controllen > INT32_MAX / 4) {
		errno = ENOBUFS;
		return false;
	}
	c->buf = calloc(2, CMSG_ALIGN(msg->msg_controllen));
	c->kept = calloc(msg->msg_controllen / sizeof(int), sizeof(int));
	if (c->buf == NULL || c->kept == NULL) {
		return false;
	}
	const char *end = (const char *) msg->msg_control + msg->msg_controllen;
	for (struct cmsghdr *from = CMSG_FIRSTHDR(msg); from != NULL; from = CMSG_NXTHDR(msg, from)) {
		if (from->cmsg_len < sizeof(*from) || from->cmsg_len > (size_t) (end - (const char *) from)) {
			errno = EINVAL;
			return false;
		}
		struct cmsghdr *to = (struct cmsghdr *) (c->buf + c->len);
		*to = *from;
		size_t len = from->cmsg_len - sizeof(*from);
		if (from->cmsg_level == SOL_SOCKET) {
			to->cmsg_level = GOPHPER_SOL_SOCKET;
		}
		if (from->cmsg_level == SOL_SOCKET && from->cmsg_type == SCM_RIGHTS) {
			int32_t *pair = (int32_t *) CMSG_DATA(to);
			const int *fds = (const int *) CMSG_DATA(from);
			for (size_t i = 0; i < len / sizeof(int); i++) {
				int fd = gophper_fd_resolve(fds[i]);
				/* F_GETFL fails for a closed one. F_GETFD never does. */
				if (fd < 0 || __real_fcntl(fd, F_GETFL) < 0) {
					errno = EBADF;
					return false;
				}
				pair[2 * i] = fd;
				pair[2 * i + 1] = -1;
				if (gophper_socket_get(fd) == NULL) {
					int kept = gophper_keep(fd);
					if (kept < 0) {
						return false;
					}
					pair[2 * i + 1] = c->kept[c->nkept++] = kept;
				}
			}
			len = len / sizeof(int) * 2 * sizeof(int32_t);
			to->cmsg_len = sizeof(*to) + len;
		} else {
			memcpy(CMSG_DATA(to), CMSG_DATA(from), len);
		}
		c->len += CMSG_ALIGN(sizeof(*to) + len);
	}
	return true;
}

ssize_t sendmsg(int fd, const struct msghdr *msg, int flags)
{
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_only(fd);
	char to[GOPHPER_ADDR_MAX];
	int to_len = 0;

	if (s == NULL) {
		return -1;
	}
	if (msg->msg_name != NULL && msg->msg_namelen > 0) {
		to_len = gophper_addr_to_text(msg->msg_name, msg->msg_namelen, to, sizeof(to));
		if (to_len < 0) {
			return -1;
		}
	}
	struct gophper_joined j;
	if (!gophper_join(&j, msg->msg_iov, msg->msg_iovlen)) {
		return -1;
	}
	gophper_gather(&j, msg->msg_iov, msg->msg_iovlen);
	struct gophper_control c;
	ssize_t n = -1;
	if (gophper_control_make(&c, msg)) {
		/* dup(2) may have moved the table. */
		s = gophper_socket_get(fd);
		n = gophper_result(host_sock_sendmsg(fd, j.buf, j.len > INT32_MAX ? INT32_MAX : (int32_t) j.len,
			gophper_msg_flags(s, flags), to, to_len, c.buf, c.len));
	}
	gophper_control_free(&c, n < 0);
	gophper_unjoin(&j);
	return n;
}

/* gophper_adopt returns a fd for a received descriptor, or -1. */
static int gophper_adopt(int32_t handle, int32_t kept)
{
	if (handle < 0) {
		if (kept >= 0) {
			gophper_kept_take(kept); /* The host has forgotten it. */
		}
		return kept;
	}
	int fd = gophper_socket_reserve();
	struct gophper_socket *s = fd < 0 ? NULL : gophper_socket_add(fd);
	if (s == NULL) {
		host_sock_adopt(handle, -1);
		if (fd >= 0) {
			__real_close(fd);
		}
		return -1;
	}
	int32_t r = host_sock_adopt(handle, fd);
	if (r < 0) {
		s->used = false;
		__real_close(fd);
		return -1;
	}
	s->pipe = r == 0;
	s->family = r == 0 ? AF_UNIX : gophper_guest_family(r >> 8);
	s->type = r == 0 ? SOCK_STREAM : gophper_guest_type(r & 0xff);
	return fd;
}

/* Copies the host's control messages to the caller, as far as they fit.
 * Returns whether some did not. Descriptors left out are closed, as the
 * kernel does. */
static bool gophper_control_take(struct msghdr *msg, char *buf, int len)
{
	size_t room = msg->msg_control == NULL ? 0 : msg->msg_controllen, used = 0;
	struct msghdr all = {.msg_control = buf, .msg_controllen = len};
	bool cut = false;

	for (struct cmsghdr *from = CMSG_FIRSTHDR(&all); from != NULL; from = CMSG_NXTHDR(&all, from)) {
		size_t n = from->cmsg_len - sizeof(*from);
		size_t left = room - used < sizeof(*from) ? 0 : room - used - sizeof(*from);
		bool header = room - used >= sizeof(*from);
		struct cmsghdr *to = header ? (struct cmsghdr *) ((char *) msg->msg_control + used) : NULL;
		if (from->cmsg_level == GOPHPER_SOL_SOCKET) {
			from->cmsg_level = SOL_SOCKET;
		}
		if (from->cmsg_level == SOL_SOCKET && from->cmsg_type == SCM_RIGHTS) {
			const int32_t *pair = (const int32_t *) CMSG_DATA(from);
			size_t got = 0;
			for (size_t i = 0; i < n / (2 * sizeof(int32_t)); i++) {
				int fd = gophper_adopt(pair[2 * i], pair[2 * i + 1]);
				if (fd < 0) {
					cut = true;
				} else if ((got + 1) * sizeof(int) > left) {
					close(fd);
					cut = true;
				} else {
					memcpy(CMSG_DATA(to) + got++ * sizeof(int), &fd, sizeof(fd));
				}
			}
			if (got == 0) {
				continue;
			}
			n = got * sizeof(int);
		} else {
			if (!header) {
				cut = true;
				continue;
			}
			if (n > left) {
				n = left;
				cut = true;
			}
			memcpy(CMSG_DATA(to), CMSG_DATA(from), n);
		}
		to->cmsg_len = sizeof(*to) + n;
		to->cmsg_level = from->cmsg_level;
		to->cmsg_type = from->cmsg_type;
		used += CMSG_ALIGN(to->cmsg_len);
		if (used > room) {
			used = room;
		}
	}
	msg->msg_controllen = used;
	return cut;
}

ssize_t recvmsg(int fd, struct msghdr *msg, int flags)
{
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_only(fd);
	char from[GOPHPER_ADDR_MAX], *ctl = NULL;
	int32_t from_len = 0, ctl_len = 0, got = 0;
	int cap = 0;

	if (s == NULL) {
		return -1;
	}
	if (msg->msg_control != NULL && msg->msg_controllen > 0) {
		/* Descriptors take twice the room. No host has more than this. */
		cap = msg->msg_controllen > 32 << 10 ? 64 << 10 : 2 * CMSG_ALIGN(msg->msg_controllen);
		ctl = malloc(cap);
		if (ctl == NULL) {
			return -1;
		}
	}
	struct gophper_joined j;
	if (!gophper_join(&j, msg->msg_iov, msg->msg_iovlen)) {
		free(ctl);
		return -1;
	}
	ssize_t n = gophper_result(host_sock_recvmsg(fd, j.buf, j.len > INT32_MAX ? INT32_MAX : (int32_t) j.len,
		gophper_msg_flags(s, flags), from, sizeof(from) - 1, &from_len, ctl, cap, &ctl_len, &got));
	if (n >= 0) {
		gophper_scatter(&j, msg->msg_iov, msg->msg_iovlen, n);
		if (msg->msg_name == NULL || from_len == 0) {
			msg->msg_namelen = 0;
		} else {
			gophper_text_to_addr(from, from_len, s->family, msg->msg_name, &msg->msg_namelen);
		}
		msg->msg_flags = got & ~(GOPHPER_MSG_OOB | GOPHPER_MSG_PEEK | GOPHPER_MSG_WAITALL);
		if (got & GOPHPER_MSG_OOB) {
			msg->msg_flags |= MSG_OOB;
		}
		if (gophper_control_take(msg, ctl, ctl_len)) {
			msg->msg_flags |= MSG_CTRUNC;
		}
	}
	gophper_unjoin(&j);
	free(ctl);
	return n;
}

int __wrap_shutdown(int fd, int how)
{
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_get(fd);
	if (s == NULL) {
		return __real_shutdown(fd, how);
	}
	if (s->pipe) {
		return gophper_fail(ENOTSOCK);
	}
	int err = host_sock_shutdown(fd, how == SHUT_RD ? 1 : how == SHUT_WR ? 2 : 3);
	return err ? gophper_fail(err) : 0;
}

int __wrap_close(int fd)
{
	int target;
	bool last;
	if (gophper_fd_close_name(fd, &target, &last)) {
		if (!last) {
			return 0;
		}
		fd = target;
	}
	struct gophper_socket *s = gophper_socket_get(fd);
	if (s != NULL) {
		host_sock_close(fd);
		s->used = false;
	}
	gophper_lock_release(fd);
	if (fd == gophper_fcntl_private_fd) {
		gophper_fcntl_private_fd = -1;
	}
	gophper_fd_forget(fd);
	int r = __real_close(fd);
	gophper_range_close(fd); /* After the close: see ABI.md. */
	return r;
}

/* Record locks go to the host, but for those of opcache's lock file.
 * patches/0011 registers it: the shared memory it guards never leaves the
 * instance, so its locks always succeed. F_SETLKW fails for all others. */
void gophper_fcntl_private_locks(int fd)
{
	gophper_fcntl_private_fd = fd;
}

int __wrap_fcntl(int fd, int cmd, ...)
{
	va_list ap;
	va_start(ap, cmd);
	int arg = va_arg(ap, int);
	va_end(ap);

	if (cmd == F_DUPFD || cmd == F_DUPFD_CLOEXEC) {
		return gophper_fd_fcntl_dupfd(fd);
	}
	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_get(fd);
	if (s == NULL) {
		if (fd == gophper_fcntl_private_fd) {
			switch (cmd) {
			case F_GETLK:
				((struct flock *) (uintptr_t) arg)->l_type = F_UNLCK;
				return 0;
			case F_SETLK:
			case F_SETLKW:
				return 0;
			}
		}
		if (cmd == F_GETLK || cmd == F_SETLK) {
			return gophper_range_fcntl(fd, cmd, (struct flock *) (uintptr_t) arg);
		}
		return __real_fcntl(fd, cmd, arg);
	}
	switch (cmd) {
	case F_GETFL:
		return O_RDWR | (s->nonblock ? O_NONBLOCK : 0);
	case F_SETFL:
		s->nonblock = (arg & O_NONBLOCK) != 0;
		return 0;
	case F_GETFD:
	case F_SETFD:
		return 0;
	}
	return gophper_fail(EINVAL);
}

static int gophper_if_ioctl(int request, void *arg);

int __wrap_ioctl(int fd, int request, ...)
{
	va_list ap;
	va_start(ap, request);
	void *arg = va_arg(ap, void *);
	va_end(ap);

	GOPHPER_RESOLVE(fd);
	struct gophper_socket *s = gophper_socket_get(fd);
	if (s == NULL) {
		return __real_ioctl(fd, request, arg);
	}
	switch (request) {
	case FIONBIO:
		s->nonblock = *(int *) arg != 0;
		return 0;
	case FIONREAD: {
		int32_t n = host_sock_available(fd);
		if (n < 0) {
			return gophper_fail(-n);
		}
		*(int *) arg = n;
		return 0;
	}
	case SIOCGIFNAME:
	case SIOCGIFCONF:
	case SIOCGIFFLAGS:
	case SIOCGIFADDR:
	case SIOCGIFMTU:
	case SIOCGIFINDEX:
		return gophper_if_ioctl(request, arg);
	}
	return gophper_fail(ENOTSUP);
}

/* Waiting */

/* Without sockets, poll() goes to wasi-libc unchanged. With them, the host
 * waits on the sockets. Other fds are checked between short host waits, so
 * a mixed set still notices either side. */
static int gophper_poll(struct pollfd *fds, nfds_t nfds, int timeout);

int __wrap_poll(struct pollfd *fds, nfds_t nfds, int timeout)
{
	bool aliased = false;
	for (nfds_t i = 0; i < nfds && !aliased; i++) {
		aliased = fds[i].fd >= 0 && gophper_fd_resolve(fds[i].fd) != fds[i].fd;
	}
	if (!aliased) {
		return gophper_poll(fds, nfds, timeout);
	}
	struct pollfd *resolved = malloc(nfds * sizeof(*resolved));
	if (resolved == NULL) {
		return gophper_fail(ENOMEM);
	}
	for (nfds_t i = 0; i < nfds; i++) {
		resolved[i] = fds[i];
		if (fds[i].fd >= 0) {
			resolved[i].fd = gophper_fd_resolve(fds[i].fd);
		}
	}
	int n = gophper_poll(resolved, nfds, timeout);
	for (nfds_t i = 0; i < nfds; i++) {
		fds[i].revents = resolved[i].revents;
	}
	free(resolved);
	return n;
}

static int32_t gophper_poll_want(short events)
{
	return ((events & POLLIN) ? GOPHPER_POLL_IN : 0) | ((events & POLLOUT) ? GOPHPER_POLL_OUT : 0) |
		((events & POLLPRI) ? GOPHPER_POLL_PRI : 0);
}

static short gophper_poll_got(int32_t r)
{
	return ((r & GOPHPER_POLL_IN) ? POLLIN : 0) | ((r & GOPHPER_POLL_OUT) ? POLLOUT : 0) |
		((r & GOPHPER_POLL_PRI) ? POLLPRI : 0) | ((r & GOPHPER_POLL_HUP) ? POLLHUP : 0) | ((r & GOPHPER_POLL_ERR) ? POLLERR : 0);
}

/* gophper_host_poll waits for sockets and files in one call of the host's,
 * which a signal ends. It returns what poll(2) does, or -2 where the host
 * cannot wait for one of the files. */
static int gophper_host_poll(struct pollfd *fds, nfds_t nfds, int timeout)
{
	int32_t few[3 * 8], *sfd = nfds <= 8 ? few : malloc(nfds * sizeof(int32_t) * 3);
	if (sfd == NULL) {
		return gophper_fail(ENOMEM);
	}
	int32_t *want = sfd + nfds, *got = sfd + 2 * nfds;
	int n = 0;
	for (nfds_t i = 0; i < nfds; i++) {
		fds[i].revents = 0;
		if (fds[i].fd >= 0) {
			sfd[n] = fds[i].fd;
			want[n++] = gophper_poll_want(fds[i].events) | (gophper_socket_get(fds[i].fd) ? 0 : GOPHPER_POLL_FILE);
		}
	}
	int r = n > 0 ? host_sock_poll(sfd, want, got, n, timeout) : -ENOTSUP;
	if (r > 0) {
		for (nfds_t i = 0, j = 0; i < nfds; i++) {
			if (fds[i].fd >= 0) {
				fds[i].revents = gophper_poll_got(got[j++]);
			}
		}
	}
	if (sfd != few) {
		free(sfd);
	}
	return r == -ENOTSUP ? -2 : r < 0 ? gophper_fail(-r) : r;
}

static int gophper_poll(struct pollfd *fds, nfds_t nfds, int timeout)
{
	int all = gophper_host_poll(fds, nfds, timeout);
	if (all != -2) {
		return all;
	}
	int nsock = 0;
	for (nfds_t i = 0; i < nfds; i++) {
		if (gophper_socket_get(fds[i].fd) != NULL) {
			nsock++;
		}
	}
	if (nsock == 0) {
		return __real_poll(fds, nfds, timeout);
	}

	int nother = (int) nfds - nsock;
	int32_t *sfd = malloc(nsock * sizeof(int32_t) * 3);
	struct pollfd *other = nother > 0 ? malloc(nother * sizeof(struct pollfd)) : NULL;
	if (sfd == NULL || (nother > 0 && other == NULL)) {
		free(sfd);
		free(other);
		return gophper_fail(ENOMEM);
	}
	int32_t *sevents = sfd + nsock, *srevents = sfd + 2 * nsock;

	for (nfds_t i = 0, j = 0, k = 0; i < nfds; i++) {
		fds[i].revents = 0;
		if (gophper_socket_get(fds[i].fd) != NULL) {
			sfd[j] = fds[i].fd;
			sevents[j] = gophper_poll_want(fds[i].events);
			j++;
		} else {
			other[k++] = fds[i];
		}
	}

	struct timespec start;
	clock_gettime(CLOCK_MONOTONIC, &start);
	int ready;
	for (;;) {
		int wait = timeout;
		if (nother > 0) {
			ready = __real_poll(other, nother, 0);
			if (ready != 0) {
				break;
			}
			wait = timeout < 0 || timeout > 10 ? 10 : timeout;
		}
		ready = host_sock_poll(sfd, sevents, srevents, nsock, wait);
		if (ready != 0) {
			break;
		}
		if (timeout >= 0) {
			struct timespec now;
			clock_gettime(CLOCK_MONOTONIC, &now);
			long elapsed = (now.tv_sec - start.tv_sec) * 1000 + (now.tv_nsec - start.tv_nsec) / 1000000;
			if (elapsed >= timeout) {
				break;
			}
		}
	}

	if (ready < 0) {
		free(sfd);
		free(other);
		return gophper_fail(-ready);
	}
	int count = 0;
	for (nfds_t i = 0, j = 0, k = 0; i < nfds; i++) {
		if (gophper_socket_get(fds[i].fd) != NULL) {
			fds[i].revents = gophper_poll_got(srevents[j++]);
		} else {
			fds[i].revents = other[k++].revents;
		}
		if (fds[i].revents != 0) {
			count++;
		}
	}
	free(sfd);
	free(other);
	return count;
}

int __wrap_select(int nfds, fd_set *rfds, fd_set *wfds, fd_set *efds, struct timeval *tv)
{
	if (nfds < 0 || (tv && (tv->tv_sec < 0 || tv->tv_usec < 0))) {
		return gophper_fail(EINVAL);
	}
	bool any = false;
	for (int fd = 0; fd < nfds && !any; fd++) {
		any = (rfds && FD_ISSET(fd, rfds)) || (wfds && FD_ISSET(fd, wfds)) || (efds && FD_ISSET(fd, efds));
	}
	if (!any) {
		return __real_select(nfds, rfds, wfds, efds, tv);
	}

	struct pollfd *fds = calloc(nfds > 0 ? nfds : 1, sizeof(*fds));
	if (fds == NULL) {
		return gophper_fail(ENOMEM);
	}
	int n = 0;
	for (int fd = 0; fd < nfds; fd++) {
		short ev = 0;
		if (rfds && FD_ISSET(fd, rfds)) ev |= POLLIN;
		if (wfds && FD_ISSET(fd, wfds)) ev |= POLLOUT;
		if (efds && FD_ISSET(fd, efds)) ev |= POLLPRI;
		if (ev) {
			fds[n].fd = fd;
			fds[n].events = ev;
			n++;
		}
	}
	/* Rounded up: a timeout under a millisecond must still wait. */
	int timeout = -1;
	if (tv) {
		long long ms = (long long) tv->tv_sec > INT_MAX / 1000 ? INT_MAX : (long long) tv->tv_sec * 1000 + (tv->tv_usec + 999) / 1000;
		timeout = ms > INT_MAX ? INT_MAX : (int) ms;
	}
	int r = __wrap_poll(fds, n, timeout);
	if (r < 0) {
		free(fds);
		return -1;
	}
	if (rfds) FD_ZERO(rfds);
	if (wfds) FD_ZERO(wfds);
	if (efds) FD_ZERO(efds);
	/* As Linux does: an error or a hangup makes a socket readable, and an
	 * error writable, but only in the sets the caller asked for. A failed
	 * connect, waited on for writing, must not turn up as readable too. */
	int count = 0;
	for (int i = 0; i < n; i++) {
		short ev = fds[i].events, rev = fds[i].revents;
		if ((ev & POLLIN) && (rev & (POLLIN | POLLHUP | POLLERR))) { FD_SET(fds[i].fd, rfds); count++; }
		if ((ev & POLLOUT) && (rev & (POLLOUT | POLLERR))) { FD_SET(fds[i].fd, wfds); count++; }
		if ((ev & POLLPRI) && (rev & POLLPRI)) { FD_SET(fds[i].fd, efds); count++; }
	}
	free(fds);
	return count;
}

/* Network interfaces */

struct gophper_if {
	unsigned index, flags;
	int mtu;
	const char *name;
	/* "127.0.0.1/8" and the like, with spaces between. */
	char *addrs;
};

/* Returns the host's list of interfaces, or NULL with errno set. */
static char *gophper_if_list(void)
{
	int32_t cap = 4096;
	for (;;) {
		char *out = malloc(cap + 1);
		if (out == NULL) {
			return NULL;
		}
		int32_t n = host_net_interfaces(out, cap);
		if (n >= 0 && n <= cap) {
			out[n] = '\0';
			return out;
		}
		free(out);
		if (n < 0) {
			errno = -n;
			return NULL;
		}
		cap = n;
	}
}

/* Reads the next line of the list, and changes it. See ABI.md. */
static bool gophper_if_next(char **list, struct gophper_if *out)
{
	char *line = strsep(list, "\n");
	if (line == NULL || *line == '\0') {
		return false;
	}
	char *field[6];
	for (int i = 0; i < 6; i++) {
		field[i] = strsep(&line, "\t");
		if (field[i] == NULL) {
			return false;
		}
	}
	out->index = strtoul(field[0], NULL, 10);
	out->flags = strtoul(field[1], NULL, 10);
	out->mtu = atoi(field[2]);
	out->name = field[3];
	out->addrs = field[5];
	return true;
}

/* Reads the next address and the length of its prefix. */
static bool gophper_if_addr(char **addrs, struct sockaddr_storage *out, int *prefix)
{
	char *text;
	while ((text = strsep(addrs, " ")) != NULL) {
		char *slash = strchr(text, '/');
		if (slash == NULL) {
			continue;
		}
		*slash = '\0';
		*prefix = atoi(slash + 1);
		memset(out, 0, sizeof(*out));
		if (inet_pton(AF_INET, text, &((struct sockaddr_in *) out)->sin_addr) == 1) {
			out->ss_family = AF_INET;
			return true;
		}
		if (inet_pton(AF_INET6, text, &((struct sockaddr_in6 *) out)->sin6_addr) == 1) {
			out->ss_family = AF_INET6;
			return true;
		}
	}
	return false;
}

unsigned int if_nametoindex(const char *name)
{
	char *list = gophper_if_list(), *at = list;
	struct gophper_if i;
	unsigned index = 0;

	if (list == NULL) {
		return 0;
	}
	while (index == 0 && gophper_if_next(&at, &i)) {
		if (strcmp(i.name, name) == 0) {
			index = i.index;
		}
	}
	free(list);
	if (index == 0) {
		errno = ENODEV;
	}
	return index;
}

char *if_indextoname(unsigned int index, char *name)
{
	char *list = gophper_if_list(), *at = list;
	struct gophper_if i;
	char *found = NULL;

	if (list == NULL) {
		return NULL;
	}
	while (found == NULL && gophper_if_next(&at, &i)) {
		if (i.index == index) {
			snprintf(name, IF_NAMESIZE, "%s", i.name);
			found = name;
		}
	}
	free(list);
	if (found == NULL) {
		errno = ENXIO;
	}
	return found;
}

struct if_nameindex *if_nameindex(void)
{
	char *list = gophper_if_list(), *at = list;
	struct gophper_if i;
	size_t n = 0, room = 0;

	if (list == NULL) {
		return NULL;
	}
	for (const char *p = list; *p; p++) {
		n += *p == '\n';
	}
	room = (n + 1) * sizeof(struct if_nameindex) + strlen(list) + 1;
	struct if_nameindex *out = calloc(1, room);
	if (out != NULL) {
		char *names = (char *) (out + n + 1);
		for (size_t k = 0; k < n && gophper_if_next(&at, &i); k++) {
			out[k].if_index = i.index;
			out[k].if_name = strcpy(names, i.name);
			names += strlen(names) + 1;
		}
	}
	free(list);
	return out;
}

void if_freenameindex(struct if_nameindex *list)
{
	free(list);
}

static void gophper_if_mask(struct sockaddr_storage *mask, int family, int prefix)
{
	unsigned char *bytes = family == AF_INET6 ? (unsigned char *) &((struct sockaddr_in6 *) mask)->sin6_addr
		: (unsigned char *) &((struct sockaddr_in *) mask)->sin_addr;
	int size = family == AF_INET6 ? 16 : 4;

	memset(mask, 0, sizeof(*mask));
	mask->ss_family = family;
	for (int i = 0; i < size && prefix > 0; i++, prefix -= 8) {
		bytes[i] = prefix >= 8 ? 0xff : 0xff << (8 - prefix);
	}
}

struct gophper_ifaddrs {
	struct ifaddrs ifa; /* first, for freeifaddrs */
	struct sockaddr_storage addr, mask, broad;
	char name[];
};

/* Appends an entry with room for its addresses. */
static struct gophper_ifaddrs *gophper_ifaddrs_add(struct ifaddrs ***tail, const struct gophper_if *i)
{
	struct gophper_ifaddrs *e = calloc(1, sizeof(*e) + strlen(i->name) + 1);
	if (e == NULL) {
		return NULL;
	}
	e->ifa.ifa_name = strcpy(e->name, i->name);
	e->ifa.ifa_flags = i->flags;
	**tail = &e->ifa;
	*tail = &e->ifa.ifa_next;
	return e;
}

/* As on Linux, each interface has an entry of its own before those of its
 * addresses. It has no address here, since there is no AF_PACKET. */
int getifaddrs(struct ifaddrs **out)
{
	char *list = gophper_if_list(), *at = list;
	struct ifaddrs *head = NULL, **tail = &head;
	struct gophper_if i;

	if (list == NULL) {
		return -1;
	}
	while (gophper_if_next(&at, &i)) {
		struct sockaddr_storage addr;
		int prefix;
		struct gophper_ifaddrs *e = gophper_ifaddrs_add(&tail, &i);
		while (e != NULL && gophper_if_addr(&i.addrs, &addr, &prefix)) {
			e = gophper_ifaddrs_add(&tail, &i);
			if (e == NULL) {
				break;
			}
			e->addr = addr;
			e->ifa.ifa_addr = (struct sockaddr *) &e->addr;
			gophper_if_mask(&e->mask, addr.ss_family, prefix);
			e->ifa.ifa_netmask = (struct sockaddr *) &e->mask;
			if (addr.ss_family == AF_INET && (i.flags & IFF_BROADCAST)) {
				struct sockaddr_in *broad = (struct sockaddr_in *) &e->broad;
				broad->sin_family = AF_INET;
				broad->sin_addr.s_addr = ((struct sockaddr_in *) &addr)->sin_addr.s_addr | ~((struct sockaddr_in *) &e->mask)->sin_addr.s_addr;
				e->ifa.ifa_broadaddr = (struct sockaddr *) broad;
			}
		}
		if (e == NULL) {
			free(list);
			freeifaddrs(head);
			return gophper_fail(ENOMEM);
		}
	}
	free(list);
	*out = head;
	return 0;
}

void freeifaddrs(struct ifaddrs *ifa)
{
	while (ifa != NULL) {
		struct ifaddrs *next = ifa->ifa_next;
		free(ifa);
		ifa = next;
	}
}

/* Finds the first IPv4 address of an interface. */
static bool gophper_if_addr4(struct gophper_if *i, struct sockaddr_storage *addr)
{
	int prefix;
	while (gophper_if_addr(&i->addrs, addr, &prefix)) {
		if (addr->ss_family == AF_INET) {
			return true;
		}
	}
	return false;
}

/* The requests of netdevice(7) that ext/sockets makes for IP_MULTICAST_IF. */
static int gophper_if_ioctl(int request, void *arg)
{
	char *list = gophper_if_list(), *at = list;
	struct ifreq *req = arg;
	struct ifconf *conf = arg;
	struct sockaddr_storage addr;
	struct gophper_if i;
	int used = 0, err = ENODEV;

	if (list == NULL) {
		return -1;
	}
	while (gophper_if_next(&at, &i)) {
		if (request == SIOCGIFCONF) {
			/* Only the interfaces with an IPv4 address, as on Linux. */
			if (gophper_if_addr4(&i, &addr) && (conf->ifc_buf == NULL || used + (int) sizeof(*req) <= conf->ifc_len)) {
				if (conf->ifc_buf != NULL) {
					struct ifreq one = {0};
					snprintf(one.ifr_name, sizeof(one.ifr_name), "%s", i.name);
					memcpy(&one.ifr_addr, &addr, sizeof(one.ifr_addr));
					memcpy(conf->ifc_buf + used, &one, sizeof(one));
				}
				used += sizeof(*req);
			}
			continue;
		}
		if (request == SIOCGIFNAME ? (int) i.index != req->ifr_ifindex : strncmp(i.name, req->ifr_name, IFNAMSIZ - 1) != 0) {
			continue;
		}
		err = 0;
		switch (request) {
		case SIOCGIFNAME:
			snprintf(req->ifr_name, sizeof(req->ifr_name), "%s", i.name);
			break;
		case SIOCGIFFLAGS:
			req->ifr_flags = (short) i.flags;
			break;
		case SIOCGIFADDR:
			if (gophper_if_addr4(&i, &addr)) {
				memcpy(&req->ifr_addr, &addr, sizeof(req->ifr_addr));
			} else {
				err = EADDRNOTAVAIL;
			}
			break;
		case SIOCGIFMTU:
			req->ifr_mtu = i.mtu;
			break;
		case SIOCGIFINDEX:
			req->ifr_ifindex = (int) i.index;
			break;
		}
		break;
	}
	free(list);
	if (request == SIOCGIFCONF) {
		conf->ifc_len = used;
		return 0;
	}
	return err ? gophper_fail(err) : 0;
}

/* DNS */

int h_errno;

/* Looks up name and returns its addresses as a list of "1.2.3.4" lines,
 * or NULL with *err set to an EAI_* code. */
static char *gophper_lookup(const char *name, int family, int *err)
{
	int32_t cap = 1024;
	for (;;) {
		char *out = malloc(cap + 1);
		if (out == NULL) {
			*err = EAI_MEMORY;
			return NULL;
		}
		int32_t n = host_dns_lookup(name, (int32_t) strlen(name), family == AF_INET6 ? 6 : family == AF_INET ? 4 : 0, out, cap);
		if (n >= 0 && n <= cap) {
			out[n] = '\0';
			return out;
		}
		free(out);
		if (n > cap) {
			cap = n;
			continue;
		}
		*err = n == -1 ? EAI_NONAME : EAI_FAIL;
		return NULL;
	}
}

static int gophper_service_port(const char *service, int socktype, int flags)
{
	if (service == NULL || service[0] == '\0') {
		return 0;
	}
	char *end;
	long port = strtol(service, &end, 10);
	if (*end == '\0' && port >= 0 && port <= 65535) {
		return (int) port;
	}
	if (flags & AI_NUMERICSERV) {
		return -1;
	}
	struct servent *se = getservbyname(service, socktype == SOCK_DGRAM ? "udp" : "tcp");
	return se ? ntohs(se->s_port) : -1;
}

static struct addrinfo *gophper_addrinfo(int family, const void *addr, int port, int socktype, int protocol)
{
	struct addrinfo *ai = calloc(1, sizeof(*ai) + sizeof(struct sockaddr_storage));
	if (ai == NULL) {
		return NULL;
	}
	ai->ai_family = family;
	ai->ai_socktype = socktype;
	ai->ai_protocol = protocol;
	ai->ai_addr = (struct sockaddr *) (ai + 1);
	if (family == AF_INET6) {
		struct sockaddr_in6 *in6 = (struct sockaddr_in6 *) ai->ai_addr;
		in6->sin6_family = AF_INET6;
		in6->sin6_port = htons(port);
		memcpy(&in6->sin6_addr, addr, sizeof(in6->sin6_addr));
		ai->ai_addrlen = sizeof(*in6);
	} else {
		struct sockaddr_in *in = (struct sockaddr_in *) ai->ai_addr;
		in->sin_family = AF_INET;
		in->sin_port = htons(port);
		memcpy(&in->sin_addr, addr, sizeof(in->sin_addr));
		ai->ai_addrlen = sizeof(*in);
	}
	return ai;
}

/* gophper_numeric parses an IP address. An IPv6 one may end with its zone,
 * a name or a number: "fe80::1%eth0". */
static int gophper_numeric(const char *text, unsigned char *addr, unsigned *scope)
{
	char ip[INET6_ADDRSTRLEN];
	const char *zone = strchr(text, '%');

	*scope = 0;
	if (inet_pton(AF_INET, text, addr) == 1) {
		return AF_INET;
	}
	if (zone != NULL) {
		if ((size_t) (zone - text) >= sizeof(ip)) {
			return AF_UNSPEC;
		}
		memcpy(ip, text, zone - text);
		ip[zone - text] = '\0';
		text = ip;
	}
	if (inet_pton(AF_INET6, text, addr) != 1) {
		return AF_UNSPEC;
	}
	if (zone != NULL) {
		char *end;
		*scope = strtoul(zone + 1, &end, 10);
		if (end == zone + 1 || *end != '\0') {
			*scope = if_nametoindex(zone + 1);
			if (*scope == 0) {
				return AF_UNSPEC;
			}
		}
	}
	return AF_INET6;
}

int getaddrinfo(const char *__restrict node, const char *__restrict service, const struct addrinfo *__restrict hints, struct addrinfo **__restrict res)
{
	int family = hints ? hints->ai_family : AF_UNSPEC;
	int socktype = hints ? hints->ai_socktype : 0;
	int protocol = hints ? hints->ai_protocol : 0;
	int flags = hints ? hints->ai_flags : 0;
	struct addrinfo *head = NULL, **tail = &head;

	if (node == NULL && service == NULL) {
		return EAI_NONAME;
	}
	if (flags & ~(AI_PASSIVE | AI_CANONNAME | AI_NUMERICHOST | AI_V4MAPPED | AI_ALL | AI_ADDRCONFIG | AI_NUMERICSERV)) {
		return EAI_BADFLAGS;
	}
	if (family != AF_UNSPEC && family != AF_INET && family != AF_INET6) {
		return EAI_FAMILY;
	}

	/* The types and protocols that go together, as musl has them. */
	struct {
		int type, protocol;
	} kinds[2];
	int nkinds = 0;
	switch (socktype) {
	case 0:
		if (protocol != IPPROTO_UDP) {
			kinds[nkinds].type = SOCK_STREAM;
			kinds[nkinds++].protocol = IPPROTO_TCP;
		}
		if (protocol != IPPROTO_TCP) {
			kinds[nkinds].type = SOCK_DGRAM;
			kinds[nkinds++].protocol = IPPROTO_UDP;
		}
		break;
	case SOCK_STREAM:
	case SOCK_DGRAM: {
		int own = socktype == SOCK_STREAM ? IPPROTO_TCP : IPPROTO_UDP;
		if (protocol != 0 && protocol != own) {
			return EAI_SERVICE;
		}
		kinds[nkinds].type = socktype;
		kinds[nkinds++].protocol = own;
		break;
	}
	default:
		if (service != NULL) {
			return EAI_SERVICE;
		}
		kinds[nkinds].type = socktype;
		kinds[nkinds++].protocol = protocol;
	}
	int port = gophper_service_port(service, kinds[0].type, flags);
	if (port < 0) {
		return EAI_SERVICE;
	}

	unsigned char buf[16];
	unsigned scope = 0;
	char *list = NULL;
	/* IPv4 addresses for a caller that wants them inside IPv6 ones. */
	bool mapped = family == AF_INET6 && (flags & AI_V4MAPPED);
	const char *canon = node;
	if (node == NULL) {
		/* The wildcard address for a server, loopback for a client. */
		list = strdup((flags & AI_PASSIVE) ? "0.0.0.0\n::" : "127.0.0.1\n::1");
		mapped = false;
	} else if ((gophper_numeric(node, buf, &scope)) != AF_UNSPEC) {
		list = strdup(node);
	} else if (flags & AI_NUMERICHOST) {
		return EAI_NONAME;
	} else {
		int err = 0;
		list = gophper_lookup(node, mapped ? AF_UNSPEC : family, &err);
		if (list == NULL) {
			return err;
		}
	}
	if (list == NULL) {
		return EAI_MEMORY;
	}
	if (mapped && !(flags & AI_ALL) && strchr(list, ':') != NULL) {
		mapped = false; /* There are real ones. */
	}

	for (char *line = strtok(list, "\n"); line != NULL; line = strtok(NULL, "\n")) {
		int af = gophper_numeric(line, buf, &scope);
		if (af == AF_INET && mapped) {
			memcpy(buf + 12, buf, 4);
			memcpy(buf, "\0\0\0\0\0\0\0\0\0\0\377\377", 12);
			af = AF_INET6;
		}
		if (af == AF_UNSPEC || (family != AF_UNSPEC && family != af)) {
			continue;
		}
		for (int k = 0; k < nkinds; k++) {
			struct addrinfo *ai = gophper_addrinfo(af, buf, port, kinds[k].type, kinds[k].protocol);
			if (ai == NULL) {
				free(list);
				freeaddrinfo(head);
				return EAI_MEMORY;
			}
			if (af == AF_INET6) {
				((struct sockaddr_in6 *) ai->ai_addr)->sin6_scope_id = scope;
			}
			*tail = ai;
			tail = &ai->ai_next;
		}
	}
	free(list);
	if (head == NULL) {
		return EAI_NONAME;
	}
	if ((flags & AI_CANONNAME) && canon != NULL) {
		head->ai_canonname = strdup(canon);
	}
	*res = head;
	return 0;
}

void freeaddrinfo(struct addrinfo *ai)
{
	while (ai != NULL) {
		struct addrinfo *next = ai->ai_next;
		free(ai->ai_canonname);
		free(ai);
		ai = next;
	}
}

int getnameinfo(const struct sockaddr *__restrict sa, socklen_t salen, char *__restrict host, socklen_t hostlen, char *__restrict serv, socklen_t servlen, int flags)
{
	char ip[INET6_ADDRSTRLEN];
	unsigned scope = 0;
	int port;

	if (sa->sa_family == AF_INET) {
		const struct sockaddr_in *in = (const struct sockaddr_in *) sa;
		inet_ntop(AF_INET, &in->sin_addr, ip, sizeof(ip));
		port = ntohs(in->sin_port);
	} else if (sa->sa_family == AF_INET6) {
		const struct sockaddr_in6 *in6 = (const struct sockaddr_in6 *) sa;
		inet_ntop(AF_INET6, &in6->sin6_addr, ip, sizeof(ip));
		port = ntohs(in6->sin6_port);
		scope = in6->sin6_scope_id;
	} else {
		return EAI_FAMILY;
	}
	if (host != NULL && hostlen > 0) {
		int n = (flags & NI_NUMERICHOST) ? -1 : host_dns_reverse(ip, (int32_t) strlen(ip), host, hostlen - 1);
		if (n >= 0) {
			host[n] = '\0';
		} else if (flags & NI_NAMEREQD) {
			return EAI_NONAME;
		} else {
			char name[IF_NAMESIZE];
			if (scope == 0) {
				snprintf(host, hostlen, "%s", ip);
			} else if ((flags & NI_NUMERICSCOPE) || if_indextoname(scope, name) == NULL) {
				snprintf(host, hostlen, "%s%%%u", ip, scope);
			} else {
				snprintf(host, hostlen, "%s%%%s", ip, name);
			}
		}
	}
	if (serv != NULL && servlen > 0) {
		snprintf(serv, servlen, "%d", port);
	}
	return 0;
}

const char *gai_strerror(int code)
{
	switch (code) {
	case EAI_BADFLAGS: return "Bad value for ai_flags";
	case EAI_NONAME: return "Name or service not known";
	case EAI_AGAIN: return "Temporary failure in name resolution";
	case EAI_FAIL: return "Non-recoverable failure in name resolution";
	case EAI_FAMILY: return "Address family not supported";
	case EAI_SERVICE: return "Servname not supported for ai_socktype";
	case EAI_MEMORY: return "Memory allocation failure";
	}
	return "Unknown error";
}

/* gethostbyname and gethostbyaddr return static storage, as in POSIX. */
static struct hostent gophper_hostent;
static char *gophper_hostent_aliases[1];
static char *gophper_hostent_addrs[17];
static struct in_addr gophper_hostent_buf[16];
static char gophper_hostent_name[256];

struct hostent *gethostbyname(const char *name)
{
	struct in_addr a;
	int n = 0;

	if (inet_pton(AF_INET, name, &a) == 1) {
		gophper_hostent_buf[n++] = a;
	} else {
		int err = 0;
		char *list = gophper_lookup(name, AF_INET, &err);
		if (list == NULL) {
			h_errno = err == EAI_NONAME ? HOST_NOT_FOUND : NO_RECOVERY;
			return NULL;
		}
		for (char *line = strtok(list, "\n"); line != NULL && n < 16; line = strtok(NULL, "\n")) {
			if (inet_pton(AF_INET, line, &gophper_hostent_buf[n]) == 1) {
				n++;
			}
		}
		free(list);
		if (n == 0) {
			h_errno = NO_DATA;
			return NULL;
		}
	}
	for (int i = 0; i < n; i++) {
		gophper_hostent_addrs[i] = (char *) &gophper_hostent_buf[i];
	}
	gophper_hostent_addrs[n] = NULL;
	snprintf(gophper_hostent_name, sizeof(gophper_hostent_name), "%s", name);
	gophper_hostent.h_name = gophper_hostent_name;
	gophper_hostent.h_aliases = gophper_hostent_aliases;
	gophper_hostent.h_addrtype = AF_INET;
	gophper_hostent.h_length = sizeof(struct in_addr);
	gophper_hostent.h_addr_list = gophper_hostent_addrs;
	return &gophper_hostent;
}

struct hostent *gethostbyaddr(const void *addr, socklen_t len, int type)
{
	char ip[INET6_ADDRSTRLEN];

	if (inet_ntop(type, addr, ip, sizeof(ip)) == NULL) {
		h_errno = NO_RECOVERY;
		return NULL;
	}
	int n = host_dns_reverse(ip, (int32_t) strlen(ip), gophper_hostent_name, sizeof(gophper_hostent_name) - 1);
	if (n < 0) {
		h_errno = HOST_NOT_FOUND;
		return NULL;
	}
	gophper_hostent_name[n] = '\0';
	memcpy(&gophper_hostent_buf[0], addr, len < sizeof(gophper_hostent_buf[0]) ? len : sizeof(gophper_hostent_buf[0]));
	gophper_hostent_addrs[0] = (char *) &gophper_hostent_buf[0];
	gophper_hostent_addrs[1] = NULL;
	gophper_hostent.h_name = gophper_hostent_name;
	gophper_hostent.h_aliases = gophper_hostent_aliases;
	gophper_hostent.h_addrtype = type;
	gophper_hostent.h_length = len;
	gophper_hostent.h_addr_list = gophper_hostent_addrs;
	return &gophper_hostent;
}

const char *hstrerror(int code)
{
	switch (code) {
	case HOST_NOT_FOUND: return "Unknown host";
	case TRY_AGAIN: return "Host name lookup failure";
	case NO_RECOVERY: return "Unknown server error";
	case NO_DATA: return "No address associated with name";
	}
	return "Unknown error";
}

/* Service and protocol tables: the entries PHP and its extensions ask for. */

static const struct {
	const char *name;
	int port;
	const char *proto;
} gophper_services[] = {
	{"echo", 7, "tcp"}, {"echo", 7, "udp"}, {"discard", 9, "tcp"}, {"discard", 9, "udp"},
	{"daytime", 13, "tcp"}, {"daytime", 13, "udp"}, {"ftp-data", 20, "tcp"}, {"time", 37, "tcp"}, {"time", 37, "udp"},
	{"nicname", 43, "tcp"}, {"whois", 43, "tcp"}, {"tacacs", 49, "tcp"}, {"bootps", 67, "udp"}, {"bootpc", 68, "udp"},
	{"tftp", 69, "udp"}, {"gopher", 70, "tcp"}, {"finger", 79, "tcp"}, {"kerberos", 88, "tcp"}, {"kerberos", 88, "udp"},
	{"sunrpc", 111, "tcp"}, {"sunrpc", 111, "udp"}, {"auth", 113, "tcp"}, {"nntp", 119, "tcp"}, {"snmp", 161, "udp"},
	{"snmptrap", 162, "udp"}, {"syslog", 514, "udp"}, {"ldaps", 636, "tcp"}, {"rsync", 873, "tcp"}, {"ftps", 990, "tcp"},
	{"ftp", 21, "tcp"}, {"ssh", 22, "tcp"}, {"telnet", 23, "tcp"}, {"smtp", 25, "tcp"},
	{"domain", 53, "udp"}, {"domain", 53, "tcp"}, {"http", 80, "tcp"}, {"www", 80, "tcp"}, {"pop3", 110, "tcp"},
	{"ntp", 123, "udp"}, {"imap", 143, "tcp"}, {"ldap", 389, "tcp"}, {"https", 443, "tcp"},
	{"submission", 587, "tcp"}, {"imaps", 993, "tcp"}, {"pop3s", 995, "tcp"},
	{"mysql", 3306, "tcp"}, {"postgresql", 5432, "tcp"}, {"redis", 6379, "tcp"},
};

static struct servent gophper_servent;
static char *gophper_servent_aliases[1];

static struct servent *gophper_servent_fill(int i)
{
	gophper_servent.s_name = (char *) gophper_services[i].name;
	gophper_servent.s_aliases = gophper_servent_aliases;
	gophper_servent.s_port = htons(gophper_services[i].port);
	gophper_servent.s_proto = (char *) gophper_services[i].proto;
	return &gophper_servent;
}

struct servent *getservbyname(const char *name, const char *proto)
{
	for (size_t i = 0; i < sizeof(gophper_services) / sizeof(gophper_services[0]); i++) {
		if (strcmp(gophper_services[i].name, name) == 0 && (proto == NULL || strcmp(gophper_services[i].proto, proto) == 0)) {
			return gophper_servent_fill(i);
		}
	}
	return NULL;
}

struct servent *getservbyport(int port, const char *proto)
{
	for (size_t i = 0; i < sizeof(gophper_services) / sizeof(gophper_services[0]); i++) {
		if (htons(gophper_services[i].port) == port && (proto == NULL || strcmp(gophper_services[i].proto, proto) == 0)) {
			return gophper_servent_fill(i);
		}
	}
	return NULL;
}

/* The usual lines of /etc/protocols, which minimal systems lack. */
static const struct {
	const char *name;
	int number;
	const char *alias;
} gophper_protocols[] = {
	{"ip", 0, "IP"}, {"icmp", 1, "ICMP"}, {"igmp", 2, "IGMP"}, {"ggp", 3, "GGP"}, {"ipencap", 4, "IP-ENCAP"},
	{"tcp", 6, "TCP"}, {"egp", 8, "EGP"}, {"udp", 17, "UDP"}, {"ipv6", 41, "IPv6"}, {"ipv6-route", 43, "IPv6-Route"},
	{"ipv6-frag", 44, "IPv6-Frag"}, {"gre", 47, "GRE"}, {"esp", 50, "IPSEC-ESP"}, {"ah", 51, "IPSEC-AH"},
	{"ipv6-icmp", 58, "IPv6-ICMP"}, {"icmpv6", 58, "ICMPv6"}, {"ipv6-nonxt", 59, "IPv6-NoNxt"},
	{"ipv6-opts", 60, "IPv6-Opts"}, {"ospf", 89, "OSPFIGP"}, {"pim", 103, "PIM"}, {"sctp", 132, "SCTP"},
	{"udplite", 136, "UDPLite"},
};

static struct protoent gophper_protoent;
static char *gophper_protoent_aliases[2];

static struct protoent *gophper_protoent_fill(int i)
{
	gophper_protoent.p_name = (char *) gophper_protocols[i].name;
	gophper_protoent_aliases[0] = (char *) gophper_protocols[i].alias;
	gophper_protoent.p_aliases = gophper_protoent_aliases;
	gophper_protoent.p_proto = gophper_protocols[i].number;
	return &gophper_protoent;
}

struct protoent *getprotobyname(const char *name)
{
	for (size_t i = 0; i < sizeof(gophper_protocols) / sizeof(gophper_protocols[0]); i++) {
		if (strcmp(gophper_protocols[i].name, name) == 0 || strcmp(gophper_protocols[i].alias, name) == 0) {
			return gophper_protoent_fill(i);
		}
	}
	return NULL;
}

struct protoent *getprotobynumber(int number)
{
	for (size_t i = 0; i < sizeof(gophper_protocols) / sizeof(gophper_protocols[0]); i++) {
		if (gophper_protocols[i].number == number) {
			return gophper_protoent_fill(i);
		}
	}
	return NULL;
}

/* As glibc and macOS write an IPv4 address in the last 4 bytes of an IPv6
 * one: ::1.2.3.4. musl does so only after ::ffff:. */
const char *__real_inet_ntop(int af, const void *restrict src, char *restrict dst, socklen_t size);
const char *__wrap_inet_ntop(int af, const void *restrict src, char *restrict dst, socklen_t size)
{
	static const unsigned char zero[12];
	const unsigned char *a = src;
	if (af != AF_INET6 || memcmp(a, zero, sizeof(zero)) != 0 || (a[12] == 0 && a[13] == 0)) {
		return __real_inet_ntop(af, src, dst, size);
	}
	char out[INET6_ADDRSTRLEN];
	int n = snprintf(out, sizeof(out), "::%d.%d.%d.%d", a[12], a[13], a[14], a[15]);
	if ((socklen_t) n >= size) {
		errno = ENOSPC;
		return NULL;
	}
	return memcpy(dst, out, (size_t) n + 1);
}
