/* GOPHPER: dlopen(3) for the sake of extension= and dl(), which report its
 * message. Every extension is built in, and no other can be loaded. */
#include "gophper_compat.h"

#include <dlfcn.h>
#include <stddef.h>
#include <string.h>

void *dlopen(const char *path, int mode)
{
	(void) path;
	(void) mode;
	return NULL;
}

/* ext/readline asks for this function by its name, for php -a. */
void *php_cli_get_shell_callbacks(void);

void *dlsym(void *restrict handle, const char *restrict name)
{
	(void) handle;
	if (strcmp(name, "php_cli_get_shell_callbacks") == 0) {
		return (void *) php_cli_get_shell_callbacks;
	}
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
