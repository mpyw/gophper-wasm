/* GOPHPER: shadows wasi-libc's sockaddr_storage, whose 48 bytes hold no
 * sockaddr_un. This one has 128, as everywhere else. */
#ifndef __wasilibc___struct_sockaddr_storage_h
#define __wasilibc___struct_sockaddr_storage_h

#include <__typedef_sa_family_t.h>

struct sockaddr_storage {
  __attribute__((aligned(__BIGGEST_ALIGNMENT__))) sa_family_t ss_family;
  char __ss_data[128 - sizeof(sa_family_t)];
};

#endif
