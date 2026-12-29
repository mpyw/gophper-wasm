/* GOPHPER: the options of Linux's <linux/udp.h>. They work on a Linux host
 * only. */
#ifndef _GOPHPER_LINUX_UDP_H
#define _GOPHPER_LINUX_UDP_H

#define UDP_CORK    1
#define UDP_SEGMENT 103
#define UDP_GRO     104

/* From Linux's net/udplite.h, which has no copy for programs. */
#define UDPLITE_SEND_CSCOV 10
#define UDPLITE_RECV_CSCOV 11

#endif
