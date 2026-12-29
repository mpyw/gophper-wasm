/* GOPHPER: the host's uname(). wasi-libc has room for 64 characters in a
 * field, and macOS has a longer version. See gophper_sys.c. */
#ifndef GOPHPER_SYS_UTSNAME_H
#define GOPHPER_SYS_UTSNAME_H

#ifdef __cplusplus
extern "C" {
#endif

struct utsname {
	char sysname[256];
	char nodename[256];
	char release[256];
	char version[256];
	char machine[256];
	char domainname[256];
};

int uname(struct utsname *);

#ifdef __cplusplus
}
#endif
#endif
