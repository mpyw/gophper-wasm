/* GOPHPER: both SAPIs in one binary. The host sets GOPHPER_SAPI to php-cgi
 * for the CGI one. argv[0] cannot tell them apart: it names PHP_BINARY. */
#include <stdlib.h>
#include <string.h>

int gophper_cli_main(int argc, char **argv);
int gophper_cgi_main(int argc, char **argv);

int main(int argc, char **argv)
{
	const char *sapi = getenv("GOPHPER_SAPI");
	int cgi = sapi != NULL && strcmp(sapi, "php-cgi") == 0;
	/* Scripts and child processes must not see it. */
	unsetenv("GOPHPER_SAPI");
	return cgi ? gophper_cgi_main(argc, argv) : gophper_cli_main(argc, argv);
}
