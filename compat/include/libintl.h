/* GOPHPER: message catalogs. wasi-libc leaves out musl's libintl, and GNU's
 * is under the LGPL. gophper_gettext.c implements these. */
#ifndef _LIBINTL_H
#define _LIBINTL_H

#ifdef __cplusplus
extern "C" {
#endif

/* The count is unsigned long elsewhere. That has 32 bits in wasm32, and PHP's
 * integers have 64. */
typedef unsigned long long gophper_gettext_count;

char *textdomain(const char *domain);
char *bindtextdomain(const char *domain, const char *dir);
char *bind_textdomain_codeset(const char *domain, const char *codeset);

char *gettext(const char *msgid);
char *dgettext(const char *domain, const char *msgid);
char *dcgettext(const char *domain, const char *msgid, int category);
char *ngettext(const char *msgid, const char *plural, gophper_gettext_count n);
char *dngettext(const char *domain, const char *msgid, const char *plural, gophper_gettext_count n);
char *dcngettext(const char *domain, const char *msgid, const char *plural, gophper_gettext_count n, int category);

#ifdef __cplusplus
}
#endif

#endif
