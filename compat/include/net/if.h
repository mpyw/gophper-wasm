/* GOPHPER: wasi-libc has no <net/if.h>. compat/gophper_net.c asks the host
 * for its network interfaces. */
#ifndef _GOPHPER_NET_IF_H
#define _GOPHPER_NET_IF_H

#include <sys/socket.h>

#ifdef __cplusplus
extern "C" {
#endif

#define IF_NAMESIZE 16
#define IFNAMSIZ IF_NAMESIZE

struct if_nameindex {
	unsigned int if_index;
	char *if_name;
};

unsigned int if_nametoindex(const char *);
char *if_indextoname(unsigned int, char *);
struct if_nameindex *if_nameindex(void);
void if_freenameindex(struct if_nameindex *);

#define IFF_UP          0x1
#define IFF_BROADCAST   0x2
#define IFF_DEBUG       0x4
#define IFF_LOOPBACK    0x8
#define IFF_POINTOPOINT 0x10
#define IFF_NOTRAILERS  0x20
#define IFF_RUNNING     0x40
#define IFF_NOARP       0x80
#define IFF_PROMISC     0x100
#define IFF_ALLMULTI    0x200
#define IFF_MULTICAST   0x1000

struct ifreq {
	union {
		char ifrn_name[IFNAMSIZ];
	} ifr_ifrn;
	union {
		struct sockaddr ifru_addr;
		short int ifru_flags;
		int ifru_ivalue;
		int ifru_mtu;
	} ifr_ifru;
};

#define ifr_name    ifr_ifrn.ifrn_name
#define ifr_addr    ifr_ifru.ifru_addr
#define ifr_flags   ifr_ifru.ifru_flags
#define ifr_mtu     ifr_ifru.ifru_mtu
#define ifr_ifindex ifr_ifru.ifru_ivalue

struct ifconf {
	int ifc_len;
	union {
		char *ifcu_buf;
		struct ifreq *ifcu_req;
	} ifc_ifcu;
};

#define ifc_buf ifc_ifcu.ifcu_buf
#define ifc_req ifc_ifcu.ifcu_req

/* The requests of ioctl(2) for them, which Linux has in <sys/ioctl.h>. */
#define SIOCGIFNAME  0x8910
#define SIOCGIFCONF  0x8912
#define SIOCGIFFLAGS 0x8913
#define SIOCGIFADDR  0x8915
#define SIOCGIFMTU   0x8921
#define SIOCGIFINDEX 0x8933

#ifdef __cplusplus
}
#endif

#endif
