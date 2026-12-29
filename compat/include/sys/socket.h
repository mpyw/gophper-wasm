/* GOPHPER: wasi-libc's <sys/socket.h> leaves out socket(), connect() and the
 * rest on wasip1. compat/gophper_net.c implements them through the host.
 * Declaring them here, and not only in the force-included gophper_compat.h,
 * lets a library's configure find them, as it would on Linux.
 *
 * It also leaves out most constants. They have Linux's values here, except
 * where those are taken: AF_*, SOCK_*, SHUT_*, SOL_SOCKET, MSG_PEEK and
 * MSG_WAITALL are wasi-libc's own. */
#ifndef _GOPHPER_SYS_SOCKET_H
#define _GOPHPER_SYS_SOCKET_H

#include_next <sys/socket.h>

#ifndef PF_UNIX
#define PF_UNIX AF_UNIX
#endif
#define PF_LOCAL AF_UNIX
#define AF_LOCAL AF_UNIX

/* 5 and 6 are SOCK_DGRAM and SOCK_STREAM. */
#define SOCK_RAW 3
#define SOCK_RDM 4
#define SOCK_SEQPACKET 7

/* Bits that MSG_PEEK (1) and MSG_WAITALL (2) leave free. wasi-libc's
 * MSG_TRUNC is 1 too, for an output flag of its own recv(). */
#undef MSG_TRUNC
#define MSG_DONTROUTE    0x0004
#define MSG_CTRUNC       0x0008
#define MSG_OOB          0x0010
#define MSG_TRUNC        0x0020
#define MSG_DONTWAIT     0x0040
#define MSG_EOR          0x0080
#define MSG_FIN          0x0200
#define MSG_SYN          0x0400
#define MSG_CONFIRM      0x0800
#define MSG_RST          0x1000
#define MSG_ERRQUEUE     0x2000
#define MSG_NOSIGNAL     0x4000
#define MSG_MORE         0x8000
#define MSG_WAITFORONE   0x10000
#define MSG_ZEROCOPY     0x4000000
#define MSG_FASTOPEN     0x20000000
#define MSG_CMSG_CLOEXEC 0x40000000

#define SO_DEBUG 1
#define SO_REUSEADDR 2
#define SO_ERROR 4
#define SO_DONTROUTE 5
#define SO_BROADCAST 6
#define SO_SNDBUF 7
#define SO_RCVBUF 8
#define SO_KEEPALIVE 9
#define SO_OOBINLINE 10
#define SO_NO_CHECK 11
#define SO_PRIORITY 12
#define SO_LINGER 13
#define SO_REUSEPORT 15
#define SO_PASSCRED 16
#define SO_PEERCRED 17
#define SO_RCVLOWAT 18
#define SO_SNDLOWAT 19
#define SO_BINDTODEVICE 25
#define SO_DETACH_FILTER 27
#define SO_TIMESTAMP 29
#define SO_ACCEPTCONN 30
#define SO_SNDBUFFORCE 32
#define SO_RCVBUFFORCE 33
#define SO_MARK 36
#define SO_PROTOCOL 38
#define SO_DOMAIN 39
#define SO_RXQ_OVFL 40
#define SO_PEEK_OFF 42
#define SO_BUSY_POLL 46
#define SO_BPF_EXTENSIONS 48
#define SO_INCOMING_CPU 49
#define SO_ATTACH_REUSEPORT_CBPF 51
#define SO_MEMINFO 55
#define SO_ZEROCOPY 60
#define SO_BINDTOIFINDEX 62
/* With a 64-bit time_t on a 32-bit CPU. */
#define SO_RCVTIMEO 66
#define SO_SNDTIMEO 67
#define SO_DETACH_REUSEPORT_BPF 68
#define SO_DETACH_BPF SO_DETACH_FILTER

#define SOL_IP 0
#define SOL_TCP 6
#define SOL_UDP 17
#define SOL_IPV6 41
#define SOL_ICMPV6 58
#define SOL_RAW 255

#define SOMAXCONN 128

/* Control messages, as in musl. */
#define SCM_RIGHTS 0x01
#define SCM_CREDENTIALS 0x02
#define SCM_TIMESTAMP SO_TIMESTAMP

struct cmsghdr {
	socklen_t cmsg_len;
	int cmsg_level;
	int cmsg_type;
};

#define __CMSG_LEN(cmsg) (((cmsg)->cmsg_len + sizeof(long) - 1) & ~(long)(sizeof(long) - 1))
#define __CMSG_NEXT(cmsg) ((unsigned char *)(cmsg) + __CMSG_LEN(cmsg))
#define __MHDR_END(mhdr) ((unsigned char *)(mhdr)->msg_control + (mhdr)->msg_controllen)

#define CMSG_DATA(cmsg) ((unsigned char *) (((struct cmsghdr *)(cmsg)) + 1))
#define CMSG_NXTHDR(mhdr, cmsg) ((cmsg)->cmsg_len < sizeof (struct cmsghdr) || \
	__CMSG_LEN(cmsg) + sizeof(struct cmsghdr) >= (size_t) (__MHDR_END(mhdr) - (unsigned char *)(cmsg)) \
	? 0 : (struct cmsghdr *)__CMSG_NEXT(cmsg))
#define CMSG_FIRSTHDR(mhdr) ((size_t) (mhdr)->msg_controllen >= sizeof (struct cmsghdr) ? (struct cmsghdr *) (mhdr)->msg_control : (struct cmsghdr *) 0)

#define CMSG_ALIGN(len) (((len) + sizeof (size_t) - 1) & (size_t) ~(sizeof (size_t) - 1))
#define CMSG_SPACE(len) (CMSG_ALIGN (len) + CMSG_ALIGN (sizeof (struct cmsghdr)))
#define CMSG_LEN(len)   (CMSG_ALIGN (sizeof (struct cmsghdr)) + (len))

#ifdef __cplusplus
extern "C" {
#endif

int socket(int, int, int);
int socketpair(int, int, int, int[2]);
int connect(int, const struct sockaddr *, socklen_t);
int bind(int, const struct sockaddr *, socklen_t);
int listen(int, int);
int getsockname(int, struct sockaddr *__restrict, socklen_t *__restrict);
int getpeername(int, struct sockaddr *__restrict, socklen_t *__restrict);
ssize_t sendto(int, const void *, size_t, int, const struct sockaddr *, socklen_t);
ssize_t recvfrom(int, void *__restrict, size_t, int, struct sockaddr *__restrict, socklen_t *__restrict);
ssize_t sendmsg(int, const struct msghdr *, int);
ssize_t recvmsg(int, struct msghdr *, int);
int getsockopt(int, int, int, void *__restrict, socklen_t *__restrict);
int setsockopt(int, int, int, const void *, socklen_t);
int sockatmark(int);

#ifdef __cplusplus
}
#endif

#endif
