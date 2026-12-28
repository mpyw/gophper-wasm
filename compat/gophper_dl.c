/* GOPHPER: dlopen(3) for the sake of extension= and dl(), which report its
 * message. Every extension is built in, and no other can be loaded. */
#include "gophper_compat.h"

#include <dlfcn.h>
#include <stddef.h>

void *dlopen(const char *path, int mode)
{
	(void) path;
	(void) mode;
	return NULL;
}

void *dlsym(void *restrict handle, const char *restrict name)
{
	(void) handle;
	(void) name;
	return NULL;
}

int dlclose(void *handle)
{
	(void) handle;
	return 0;
}

char *dlerror(void)
{
	return "extensions are built in, and no others can be loaded";
}
