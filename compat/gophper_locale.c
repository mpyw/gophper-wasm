/* GOPHPER: locales for setlocale() and what reads the C library's.
 *
 * wasi-libc takes any name for a locale and has the rules of C for each. The
 * data of ICU, which intl needs too, has the real ones. A name is known if ICU
 * knows it. Every locale is in UTF-8.
 *
 * These wrap the functions of wasi-libc: setlocale, localeconv, nl_langinfo
 * and strcoll, and __nl_langinfo_l, which its strftime uses. */
#define U_NO_DEFAULT_INCLUDE_UTF_HEADERS 1
#include <ctype.h>
#include <langinfo.h>
#include <limits.h>
#include <locale.h>
#include <stdlib.h>
#include <string.h>
#include <strings.h>
#include <unicode/ucol.h>
#include <unicode/ucurr.h>
#include <unicode/udat.h>
#include <unicode/uloc.h>
#include <unicode/unum.h>
#include <unicode/ures.h>
#include <unicode/ustring.h>

char *__real_setlocale(int category, const char *name);
struct lconv *__real_localeconv(void);
char *__real___nl_langinfo_l(nl_item item, locale_t loc);
char *__real_nl_langinfo(nl_item item);

/* The longest name that wasi-libc keeps is 23 bytes. */
enum { NAME_MAX_ = 64, TEXT = 128 };

static int is_c(const char *name)
{
	return name == NULL || !strcmp(name, "C") || !strcmp(name, "POSIX") || !strcasecmp(name, "C.UTF-8") || !strcasecmp(name, "C.UTF8");
}

/* icu_name turns language[_territory][.codeset][@modifier] into ICU's name.
 * It returns 0 for another codeset than UTF-8, as @euro has, and for what is a
 * name to ICU only: deu_deu is de_DE there. PHP code tries such names for
 * Windows, and expects no other system to know them. */
static int icu_name(const char *name, char *out)
{
	size_t n = strcspn(name, ".@");
	const char *codeset = name + n, *modifier = strchr(name, '@');
	const char *script = "";

	if (n < 2 || n >= NAME_MAX_ - 8) return 0;
	if (*codeset == '.') {
		size_t len = strcspn(++codeset, "@");
		if (!(len == 5 && !strncasecmp(codeset, "UTF-8", 5)) && !(len == 4 && !strncasecmp(codeset, "UTF8", 4))) return 0;
	}
	if (modifier != NULL) {
		if (!strcmp(modifier, "@latin")) script = "_Latn";
		else if (!strcmp(modifier, "@cyrillic")) script = "_Cyrl";
		else if (strcmp(modifier, "@euro") != 0 || *(name + n) != '.') return 0;
	}
	size_t language = strcspn(name, "_.@");
	size_t territory = n - language;
	for (size_t i = 0; i < language; i++) {
		if (name[i] < 'a' || name[i] > 'z') return 0;
	}
	if (language == 3) {
		char code[4] = {name[0], name[1], name[2], 0}, canonical[NAME_MAX_];
		UErrorCode status = U_ZERO_ERROR;
		if (uloc_getLanguage(code, canonical, sizeof(canonical), &status) != 3) return 0;
	}
	if (territory != 0) {
		const char *t = name + language + 1;
		int letters = territory == 3 && isupper((unsigned char) t[0]) && isupper((unsigned char) t[1]);
		int digits = territory == 4 && isdigit((unsigned char) t[0]) && isdigit((unsigned char) t[1]) && isdigit((unsigned char) t[2]);
		if (!letters && !digits) return 0;
	}
	memcpy(out, name, language);
	strcpy(out + language, script);
	strncat(out, name + language, n - language);
	return 1;
}

/* known tells whether ICU has the locale, and not only its language. */
static int known(const char *name)
{
	char id[NAME_MAX_];
	UErrorCode status = U_ZERO_ERROR;

	if (!icu_name(name, id)) return 0;
	UResourceBundle *bundle = ures_open(NULL, id, &status);
	ures_close(bundle);
	return status == U_ZERO_ERROR;
}

char *__wrap_setlocale(int category, const char *name)
{
	/* An empty name asks for the environment's. One with semicolons is what
	 * setlocale(LC_ALL, NULL) returned. */
	if (name != NULL && *name != '\0' && strchr(name, ';') == NULL && !is_c(name) && !known(name)) return NULL;
	return __real_setlocale(category, name);
}

/* current writes the ICU name of a category's locale. It returns 0 if that is
 * the C locale. */
static int current(int category, char *id)
{
	const char *name = __real_setlocale(category, NULL);
	return !is_c(name) && icu_name(name, id);
}

static void to_utf8(char *out, const UChar *text, int32_t len)
{
	UErrorCode status = U_ZERO_ERROR;
	int32_t n = 0;
	u_strToUTF8(out, TEXT, &n, text, len, &status);
	if (U_FAILURE(status) || n >= TEXT) out[0] = '\0';
}

static void symbol(const UNumberFormat *format, UNumberFormatSymbol which, char *out)
{
	UChar text[TEXT];
	UErrorCode status = U_ZERO_ERROR;
	int32_t n = unum_getSymbol(format, which, text, TEXT, &status);
	to_utf8(out, text, U_FAILURE(status) ? 0 : n);
}

/* grouping has the size of the last group, then that of the others. */
static void grouping(const UNumberFormat *format, char *out)
{
	int first = unum_getAttribute(format, UNUM_GROUPING_SIZE), others = unum_getAttribute(format, UNUM_SECONDARY_GROUPING_SIZE);

	out[0] = out[1] = out[2] = '\0';
	if (unum_getAttribute(format, UNUM_GROUPING_USED) && first > 0) {
		out[0] = (char)first;
		out[1] = (char)(others > 0 ? others : first);
	}
}

static struct {
	char id[NAME_MAX_];
	char point[TEXT], separator[TEXT], groups[3];
} numeric;

static struct {
	char id[NAME_MAX_];
	char code[TEXT], symbol[TEXT], point[TEXT], separator[TEXT], groups[3], minus[TEXT];
	char digits, precedes, spaced;
} monetary;

static int load_numeric(void)
{
	char id[NAME_MAX_];
	UErrorCode status = U_ZERO_ERROR;

	if (!current(LC_NUMERIC, id)) return 0;
	if (!strcmp(id, numeric.id)) return 1;
	UNumberFormat *format = unum_open(UNUM_DECIMAL, NULL, 0, id, NULL, &status);
	if (U_FAILURE(status)) return 0;
	symbol(format, UNUM_DECIMAL_SEPARATOR_SYMBOL, numeric.point);
	symbol(format, UNUM_GROUPING_SEPARATOR_SYMBOL, numeric.separator);
	grouping(format, numeric.groups);
	unum_close(format);
	strcpy(numeric.id, id);
	return 1;
}

static int is_space(UChar c)
{
	return c == ' ' || c == 0xA0 || c == 0x202F;
}

static int load_monetary(void)
{
	char id[NAME_MAX_];
	UChar text[TEXT] = {0};
	UErrorCode status = U_ZERO_ERROR;

	if (!current(LC_MONETARY, id)) return 0;
	if (!strcmp(id, monetary.id)) return 1;
	UNumberFormat *format = unum_open(UNUM_CURRENCY, NULL, 0, id, NULL, &status);
	if (U_FAILURE(status)) return 0;
	symbol(format, UNUM_CURRENCY_SYMBOL, monetary.symbol);
	symbol(format, UNUM_MONETARY_SEPARATOR_SYMBOL, monetary.point);
	symbol(format, UNUM_MONETARY_GROUPING_SEPARATOR_SYMBOL, monetary.separator);
	symbol(format, UNUM_MINUS_SIGN_SYMBOL, monetary.minus);
	grouping(format, monetary.groups);

	/* Where the symbol goes, from a pattern such as "#,##0.00 ¤". */
	unum_toPattern(format, 0, text, TEXT - 1, &status);
	const UChar *sign = u_strchr(text, 0xA4), *digits = u_strpbrk(text, u"#0");
	monetary.precedes = sign != NULL && digits != NULL && sign < digits;
	monetary.spaced = sign != NULL && (monetary.precedes ? is_space(sign[1]) : sign > text && is_space(sign[-1]));
	unum_close(format);

	/* The code has a space at its end, for between it and the number. */
	status = U_ZERO_ERROR;
	int32_t n = ucurr_forLocale(id, text, TEXT - 1, &status);
	if (U_FAILURE(status)) n = 0;
	text[n] = 0;
	monetary.digits = n > 0 ? (char)ucurr_getDefaultFractionDigits(text, &status) : CHAR_MAX;
	if (n > 0) text[n++] = ' ';
	to_utf8(monetary.code, text, n);
	strcpy(monetary.id, id);
	return 1;
}

struct lconv *__wrap_localeconv(void)
{
	static struct lconv conv;

	conv = *__real_localeconv();
	if (load_numeric()) {
		conv.decimal_point = numeric.point;
		conv.thousands_sep = numeric.separator;
		conv.grouping = numeric.groups;
	}
	if (load_monetary()) {
		conv.int_curr_symbol = monetary.code;
		conv.currency_symbol = monetary.symbol;
		conv.mon_decimal_point = monetary.point;
		conv.mon_thousands_sep = monetary.separator;
		conv.mon_grouping = monetary.groups;
		conv.negative_sign = monetary.minus;
		conv.int_frac_digits = conv.frac_digits = monetary.digits;
		conv.p_cs_precedes = conv.n_cs_precedes = conv.int_p_cs_precedes = conv.int_n_cs_precedes = monetary.precedes;
		conv.p_sep_by_space = conv.n_sep_by_space = conv.int_p_sep_by_space = conv.int_n_sep_by_space = monetary.spaced;
		/* The sign goes before the number and its symbol. */
		conv.p_sign_posn = conv.n_sign_posn = conv.int_p_sign_posn = conv.int_n_sign_posn = 1;
	}
	return &conv;
}

/* The names and formats of LC_TIME, by nl_item, from ABDAY_1 to T_FMT_AMPM. */
enum { TIME_FIRST = ABDAY_1, TIME_COUNT = T_FMT_AMPM - ABDAY_1 + 1 };
static struct {
	char id[NAME_MAX_];
	char text[TIME_COUNT][TEXT];
} times;

static void names(const UDateFormat *format, UDateFormatSymbolType type, int from, int count, nl_item first)
{
	for (int i = 0; i < count; i++) {
		UChar text[TEXT];
		UErrorCode status = U_ZERO_ERROR;
		int32_t n = udat_getSymbols(format, type, from + i, text, TEXT, &status);
		to_utf8(times.text[first - TIME_FIRST + i], text, U_FAILURE(status) ? 0 : n);
	}
}

/* conversion is strftime's for a field of n letters in ICU's pattern. */
static const char *conversion(UChar letter, int n)
{
	switch (letter) {
	case 'y': case 'u': case 'r': return "%Y";
	case 'M': case 'L': return n > 3 ? "%B" : n == 3 ? "%b" : "%m";
	case 'd': return "%d";
	case 'E': case 'c': return n > 3 ? "%A" : "%a";
	case 'H': case 'k': return "%H";
	case 'h': case 'K': return "%I";
	case 'm': return "%M";
	case 's': return "%S";
	case 'a': case 'b': case 'B': return "%p";
	}
	return "";
}

/* pattern writes the pattern of ICU's date and time style for strftime. */
static void pattern(const char *id, UDateFormatStyle time, UDateFormatStyle date, char *out)
{
	UChar text[TEXT] = {0}, plain[TEXT];
	UErrorCode status = U_ZERO_ERROR;
	int32_t n = 0;
	int quoted = 0;

	UDateFormat *format = udat_open(time, date, id, NULL, 0, NULL, 0, &status);
	if (U_FAILURE(status)) return;
	udat_toPattern(format, 0, text, TEXT - 1, &status);
	udat_close(format);
	if (U_FAILURE(status)) return;
	for (int i = 0; text[i] != 0 && n < TEXT - 3; i++) {
		UChar c = text[i];
		if (c == '\'') {
			if (text[i + 1] == '\'') plain[n++] = text[++i];
			else quoted = !quoted;
		} else if (!quoted && ((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z'))) {
			int count = 1;
			for (; text[i + 1] == c; i++) count++;
			for (const char *p = conversion(c, count); *p; p++) plain[n++] = (UChar)*p;
		} else if (c == '%') {
			plain[n++] = '%';
			plain[n++] = '%';
		} else {
			plain[n++] = c;
		}
	}
	to_utf8(out, plain, n);
}

static int load_times(void)
{
	char id[NAME_MAX_];
	UErrorCode status = U_ZERO_ERROR;

	if (!current(LC_TIME, id)) return 0;
	if (!strcmp(id, times.id)) return 1;
	UDateFormat *format = udat_open(UDAT_DEFAULT, UDAT_DEFAULT, id, NULL, 0, NULL, 0, &status);
	if (U_FAILURE(status)) return 0;
	/* The short names that stand alone have no period where glibc has none. */
	names(format, UDAT_STANDALONE_SHORT_WEEKDAYS, 1, 7, ABDAY_1);
	names(format, UDAT_WEEKDAYS, 1, 7, DAY_1);
	names(format, UDAT_STANDALONE_SHORT_MONTHS, 0, 12, ABMON_1);
	names(format, UDAT_MONTHS, 0, 12, MON_1);
	names(format, UDAT_AM_PMS, 0, 2, AM_STR);
	udat_close(format);
	pattern(id, UDAT_MEDIUM, UDAT_MEDIUM, times.text[D_T_FMT - TIME_FIRST]);
	pattern(id, UDAT_NONE, UDAT_SHORT, times.text[D_FMT - TIME_FIRST]);
	pattern(id, UDAT_MEDIUM, UDAT_NONE, times.text[T_FMT - TIME_FIRST]);
	strcpy(times.text[T_FMT_AMPM - TIME_FIRST], "%I:%M:%S %p");
	strcpy(times.id, id);
	return 1;
}

/* langinfo returns NULL for what does not depend on the locale. */
static char *langinfo(nl_item item)
{
	static char currency[TEXT + 1];

	if (item >= TIME_FIRST && item < TIME_FIRST + TIME_COUNT) {
		if (load_times()) return times.text[item - TIME_FIRST];
	} else if (item == RADIXCHAR || item == THOUSEP) {
		if (load_numeric()) return item == RADIXCHAR ? numeric.point : numeric.separator;
	} else if (item == CRNCYSTR && load_monetary()) {
		currency[0] = monetary.precedes ? '-' : '+';
		strcpy(currency + 1, monetary.symbol);
		return currency;
	}
	return NULL;
}

char *__wrap___nl_langinfo_l(nl_item item, locale_t loc)
{
	char *text = langinfo(item);
	return text != NULL ? text : __real___nl_langinfo_l(item, loc);
}

char *__wrap_nl_langinfo(nl_item item)
{
	/* uselocale() may return LC_GLOBAL_LOCALE, which is no pointer. */
	char *text = langinfo(item);
	return text != NULL ? text : __real_nl_langinfo(item);
}

int __wrap_strcoll(const char *a, const char *b)
{
	static char have[NAME_MAX_];
	static UCollator *collator;
	char id[NAME_MAX_];
	UErrorCode status = U_ZERO_ERROR;

	if (!current(LC_COLLATE, id)) return strcmp(a, b);
	if (strcmp(id, have) != 0) {
		ucol_close(collator);
		have[0] = '\0';
		collator = ucol_open(id, &status);
		if (U_FAILURE(status)) {
			collator = NULL;
			return strcmp(a, b);
		}
		strcpy(have, id);
	}
	UCollationResult order = ucol_strcollUTF8(collator, a, -1, b, -1, &status);
	/* As in glibc, only equal strings compare equal. */
	return U_FAILURE(status) || order == UCOL_EQUAL ? strcmp(a, b) : (int)order;
}
