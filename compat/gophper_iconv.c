/* GOPHPER: what musl's iconv lacks, on top of it.
 *
 * musl knows neither //IGNORE nor //TRANSLIT, writes "*" for a character that
 * the target lacks, and cannot write the Chinese and Korean encodings that it
 * reads. PHP code expects what glibc and GNU libiconv do. This takes over
 * iconv_open, iconv and iconv_close with --wrap, for ext/iconv and libxml2.
 *
 * One character at a time goes through UTF-32. Text that needs none of this
 * goes to musl in blocks. */
#include "gophper_compat.h"

#include <errno.h>
#include <iconv.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

#include <unicode/unorm2.h>

#include "gophper_iconv_tables.h"

iconv_t __real_iconv_open(const char *, const char *);
size_t __real_iconv(iconv_t, char **__restrict, size_t *__restrict, char **__restrict, size_t *__restrict);
int __real_iconv_close(iconv_t);

#define NONE ((iconv_t) -1)
#define FAIL ((size_t) -1)

enum encoder { BY_MUSL, BY_TABLE, BY_REVERSE, GB18030 };

typedef struct {
	iconv_t dec;           /* from the source to UTF-32LE */
	iconv_t enc;           /* from UTF-32LE to the target */
	iconv_t direct;        /* from the source to the target, if blocks may go there */
	const uint16_t *from_table, *to_table;
	uint16_t *reverse;     /* a code point to its two bytes, in the target */
	uint16_t *four;        /* the same in GB18030, if the source is that */
	enum encoder encoder;
	bool ignore, translit;
	bool from_gb18030;
	bool from_eucjp, to_eucjp; /* musl lacks the three-byte characters */
	/* A character that was read, but had no room. musl may have read an
	 * escape sequence after it too, so it cannot be read again. */
	uint32_t held[2];
	int held_count;
	size_t held_size;
	uint8_t bom[4], bom_len; /* still to write */
	bool jis;              /* the target is ISO-2022-JP */
	char mode[3];          /* its character set now, as in ESC ( B */
} conv;

/* plain copies the name in lower case, without punctuation. */
static bool plain(char *out, size_t cap, const char *name, size_t len)
{
	size_t n = 0;
	for (size_t i = 0; i < len; i++) {
		char c = name[i];
		if (c >= 'A' && c <= 'Z') {
			c += 'a' - 'A';
		}
		if ((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')) {
			if (n + 1 >= cap) {
				return false;
			}
			out[n++] = c;
		}
	}
	out[n] = '\0';
	return true;
}

static bool is_one_of(const char *name, const char *list)
{
	for (; *list; list += strlen(list) + 1) {
		if (strcmp(name, list) == 0) {
			return true;
		}
	}
	return false;
}

/* parse reads a name and its suffixes, and maps aliases to musl's names. */
static bool parse(char *out, size_t cap, const char *name, conv *c)
{
	const char *slash = strchr(name, '/');
	size_t len = slash ? (size_t) (slash - name) : strlen(name);
	if (!plain(out, cap, name, len)) {
		return false;
	}
	while (slash) {
		const char *word = slash + strspn(slash, "/");
		slash = strchr(word, '/');
		char suffix[16];
		if (!plain(suffix, sizeof suffix, word, slash ? (size_t) (slash - word) : strlen(word))) {
			continue; /* As glibc, pass over a suffix that means nothing. */
		}
		if (strcmp(suffix, "ignore") == 0) {
			c->ignore = true;
		} else if (strcmp(suffix, "translit") == 0) {
			c->translit = true;
		}
	}
	static const char *const alias[][2] = {
		{"", "utf8"}, {"l1", "latin1"}, {"ansix341968", "ascii"}, {"646", "ascii"},
		{"windows31j", "cp932"}, {"mskanji", "cp932"}, {"eucjpwin", "eucjp"}, {"uhc", "cp949"},
		{"euccn", "gb2312"}, {"cp950", "big5"}, {"ibm437", "cp437"}, {"ibm850", "cp850"},
		{"ibm866", "cp866"}, {"ibm858", "cp858"},
	};
	for (size_t i = 0; i < sizeof alias / sizeof *alias; i++) {
		if (strcmp(out, alias[i][0]) == 0) {
			strcpy(out, alias[i][1]);
			break;
		}
	}
	return true;
}

static const uint16_t *table_of(const char *name)
{
	for (size_t i = 0; i < sizeof gophper_iconv_tables / sizeof *gophper_iconv_tables; i++) {
		if (is_one_of(name, gophper_iconv_tables[i].names)) {
			return gophper_iconv_tables[i].high;
		}
	}
	return NULL;
}

/* make_reverse turns musl's decoder of a double-byte encoding around. */
static uint16_t *make_reverse(const char *name)
{
	iconv_t dec = __real_iconv_open("UTF-32LE", name);
	uint16_t *map = dec == NONE ? NULL : calloc(0x10000, sizeof *map);
	if (map == NULL) {
		if (dec != NONE) {
			__real_iconv_close(dec);
			errno = ENOMEM;
		}
		return NULL;
	}
	for (unsigned lead = 0x81; lead < 0xff; lead++) {
		for (unsigned trail = 0x40; trail < 0xff; trail++) {
			char in[2] = {(char) lead, (char) trail}, *ip = in;
			uint32_t cp[2];
			char *op = (char *) cp;
			size_t il = 2, ol = sizeof cp;
			if (__real_iconv(dec, &ip, &il, &op, &ol) == 0 && ol == 4 && cp[0] < 0x10000 && map[cp[0]] == 0) {
				map[cp[0]] = (uint16_t) (lead << 8 | trail);
			}
		}
	}
	__real_iconv_close(dec);
	return map;
}

int __wrap_iconv_close(iconv_t cd)
{
	conv *c = (conv *) cd;
	if (c->dec != NONE) {
		__real_iconv_close(c->dec);
	}
	if (c->enc != NONE) {
		__real_iconv_close(c->enc);
	}
	if (c->direct != NONE) {
		__real_iconv_close(c->direct);
	}
	free(c->reverse);
	if (c->four != c->reverse) {
		free(c->four);
	}
	free(c);
	return 0;
}

iconv_t __wrap_iconv_open(const char *to, const char *from)
{
	conv *c = calloc(1, sizeof *c), unused = {0};
	char target[32], source[32];
	if (c == NULL) {
		return NONE;
	}
	c->dec = c->enc = c->direct = NONE;
	/* Suffixes count on the target only. */
	if (!parse(target, sizeof target, to, c) || !parse(source, sizeof source, from, &unused)) {
		goto unknown;
	}

	c->from_table = table_of(source);
	if (!c->from_table && (c->dec = __real_iconv_open("UTF-32LE", source)) == NONE) {
		goto fail;
	}
	/* Whether the state of the source depends on what came before. */
	bool stateful = is_one_of(source, "utf16\0utf32\0ucs2\0iso2022jp\0");
	c->from_gb18030 = strcmp(source, "gb18030") == 0;
	c->from_eucjp = strcmp(source, "eucjp") == 0;
	c->to_eucjp = strcmp(target, "eucjp") == 0;
	if (c->from_gb18030 && !(c->four = make_reverse(source))) {
		goto fail;
	}

	bool marked = false;
	if (strcmp(target, "utf16") == 0) {
		/* As glibc: a byte order mark, and little-endian. */
		strcpy(target, "utf16le");
		memcpy(c->bom, "\xff\xfe", c->bom_len = 2);
		marked = true;
	} else if (strcmp(target, "utf32") == 0) {
		strcpy(target, "utf32le");
		memcpy(c->bom, "\xff\xfe\0\0", c->bom_len = 4);
		marked = true;
	} else if (strcmp(target, "ucs2") == 0) {
		strcpy(target, "ucs2le");
	}
	c->jis = strcmp(target, "iso2022jp") == 0;
	memcpy(c->mode, "\x1b(B", 3);

	if ((c->to_table = table_of(target))) {
		c->encoder = BY_TABLE;
	} else if (is_one_of(target, "gb2312\0gbk\0cp936\0gb18030\0big5\0big5hkscs\0euckr\0cp949\0ksc5601\0")) {
		c->encoder = strcmp(target, "gb18030") == 0 ? GB18030 : BY_REVERSE;
		uint16_t *map = make_reverse(target);
		if (!map) {
			goto fail;
		}
		c->reverse = map;
	} else if ((c->enc = __real_iconv_open(target, "UTF-32LE")) == NONE) {
		goto fail;
	}
	if (c->dec != NONE && c->enc != NONE && !marked && !c->jis && !stateful && !c->from_gb18030) {
		c->direct = __real_iconv_open(target, source);
	}
	return (iconv_t) c;

unknown:
	errno = EINVAL;
fail:;
	int err = errno;
	__wrap_iconv_close((iconv_t) c);
	errno = err;
	return NONE;
}

/* in_four_bytes tells whether GB18030 writes a character below U+10000 in four
 * bytes. They number these in order. The first part of the private use area
 * has two bytes, which musl does not know. */
static bool in_four_bytes(const uint16_t *map, uint32_t cp)
{
	return map[cp] == 0 && !(cp >= 0xd800 && cp < 0xe766);
}

/* read_four reads four bytes of GB18030. musl misreads those after U+D7FF. */
static int read_four(conv *c, char **in, size_t *left, uint32_t *cp)
{
	const unsigned char *b = (const unsigned char *) *in;
	if (*left < 4) {
		errno = EINVAL;
		return -1;
	}
	uint32_t n = ((b[0] - 0x81u) * 10 + (b[1] - 0x30u)) * 1260 + (b[2] - 0x81u) * 10 + (b[3] - 0x30u);
	bool valid = b[2] >= 0x81 && b[2] <= 0xfe && b[3] >= 0x30 && b[3] <= 0x39;
	if (valid && n >= 189000 && n < 189000 + 0x100000) {
		*cp = n - 189000 + 0x10000;
	} else {
		uint32_t i = 0x80;
		for (uint32_t k = n; valid && i < 0x10000; i++) {
			if (in_four_bytes(c->four, i) && k-- == 0) {
				break;
			}
		}
		if (!valid || i == 0x10000) {
			errno = EILSEQ;
			return -1;
		}
		*cp = i;
	}
	*in += 4;
	*left -= 4;
	return 1;
}

/* decode reads one character, which may be two code points. It returns how
 * many, 0 at the end of the text, or -1 with errno. *start is where its bytes
 * begin, after any escape sequence. */
static int decode(conv *c, char **in, size_t *left, uint32_t cp[2], char **start, size_t *start_left)
{
	*start = *in;
	*start_left = *left;
	if (*left == 0) {
		return 0;
	}
	if (c->from_table) {
		unsigned char b = (unsigned char) **in;
		if (b >= 0x80 && c->from_table[b - 0x80] == 0) {
			errno = EILSEQ;
			return -1;
		}
		cp[0] = b < 0x80 ? b : c->from_table[b - 0x80];
		(*in)++;
		(*left)--;
		return 1;
	}
	if (c->from_gb18030 && *left > 1 && (unsigned char) **in > 0x80 && (unsigned char) **in < 0xff
			&& (*in)[1] >= '0' && (*in)[1] <= '9') {
		return read_four(c, in, left, cp);
	}
	if (c->from_eucjp && (unsigned char) **in == 0x8f) {
		const unsigned char *b = (const unsigned char *) *in;
		if (*left < 3) {
			errno = *left == 2 && (b[1] < 0xa1 || b[1] == 0xff) ? EILSEQ : EINVAL;
			return -1;
		}
		bool valid = b[1] >= 0xa1 && b[1] < 0xff && b[2] >= 0xa1 && b[2] < 0xff;
		cp[0] = valid ? gophper_iconv_jisx0212[(b[1] - 0xa1) * 94 + b[2] - 0xa1] : 0;
		if (cp[0] == 0) {
			errno = EILSEQ;
			return -1;
		}
		*in += 3;
		*left -= 3;
		return 1;
	}
	/* With no room, musl takes only what stands before the character. */
	for (size_t room = 0; room <= 8; room += 4) {
		char *op = (char *) cp;
		size_t ol = room;
		size_t r = __real_iconv(c->dec, in, left, &op, &ol);
		int n = (int) ((room - ol) / 4);
		if (n > 0) {
			return n;
		}
		if (r != FAIL) {
			return 0;
		}
		if (errno != E2BIG) {
			return -1;
		}
		if (room == 0) {
			*start = *in;
			*start_left = *left;
		}
	}
	errno = EILSEQ;
	return -1;
}

/* encode writes one code point to out, which has 16 bytes, and returns the
 * length, or 0 if the target lacks it. */
static size_t encode(conv *c, uint32_t cp, char *out)
{
	if (c->encoder != BY_MUSL && cp < 0x80) {
		out[0] = (char) cp;
		return 1;
	}
	switch (c->encoder) {
	case BY_MUSL: {
		char *ip = (char *) &cp, *op = out;
		size_t il = 4, ol = 16;
		if (__real_iconv(c->enc, &ip, &il, &op, &ol) == 0) {
			return 16 - ol;
		}
		for (int i = 0; c->to_eucjp && i < 94 * 94; i++) {
			if (gophper_iconv_jisx0212[i] == cp) {
				out[0] = (char) 0x8f;
				out[1] = (char) (0xa1 + i / 94);
				out[2] = (char) (0xa1 + i % 94);
				return 3;
			}
		}
		return 0;
	}
	case BY_TABLE:
		for (int i = 0; i < 128; i++) {
			if (c->to_table[i] == cp) {
				out[0] = (char) (0x80 + i);
				return 1;
			}
		}
		return 0;
	case BY_REVERSE:
	case GB18030:
		if (cp < 0x10000 && c->reverse[cp]) {
			out[0] = (char) (c->reverse[cp] >> 8);
			out[1] = (char) c->reverse[cp];
			return 2;
		}
		if (c->encoder != GB18030 || (cp >= 0xd800 && cp < 0xe766) || cp > 0x10ffff) {
			return 0;
		}
		/* Four bytes: a number that counts what two bytes cannot write. */
		uint32_t n = cp - 0x10000 + 189000;
		if (cp < 0x10000) {
			n = 0;
			for (uint32_t i = 0x80; i < cp; i++) {
				n += in_four_bytes(c->reverse, i);
			}
		}
		out[3] = (char) (0x30 + n % 10);
		out[2] = (char) (0x81 + n / 10 % 126);
		out[1] = (char) (0x30 + n / 1260 % 10);
		out[0] = (char) (0x81 + n / 12600);
		return 4;
	}
	return 0;
}

/* transliterate writes something close to a character that the target lacks. */
static size_t transliterate(conv *c, uint32_t cp, char *out, size_t cap)
{
	static const struct { uint16_t cp; const char *text; } table[] = {
		{0x00a0, " "}, {0x00a9, "(C)"}, {0x00ab, "<<"}, {0x00ad, "-"}, {0x00ae, "(R)"}, {0x00b4, "'"},
		{0x00b5, "u"}, {0x00b7, "."}, {0x00b8, ","}, {0x00bb, ">>"}, {0x00c6, "AE"}, {0x00d0, "D"},
		{0x00d7, "x"}, {0x00d8, "O"}, {0x00de, "TH"}, {0x00df, "ss"}, {0x00e6, "ae"}, {0x00f0, "d"},
		{0x00f7, ":"}, {0x00f8, "o"}, {0x00fe, "th"}, {0x0110, "D"}, {0x0111, "d"}, {0x0126, "H"},
		{0x0127, "h"}, {0x0131, "i"}, {0x0138, "q"}, {0x0141, "L"}, {0x0142, "l"}, {0x014a, "N"},
		{0x014b, "n"}, {0x0152, "OE"}, {0x0153, "oe"}, {0x0166, "T"}, {0x0167, "t"}, {0x0192, "f"},
		{0x02c6, "^"}, {0x02dc, "~"}, {0x1e9e, "SS"}, {0x2010, "-"}, {0x2011, "-"}, {0x2012, "-"},
		{0x2013, "-"}, {0x2014, "-"}, {0x2015, "-"}, {0x2018, "'"}, {0x2019, "'"}, {0x201a, ","},
		{0x201b, "'"}, {0x201c, "\""}, {0x201d, "\""}, {0x201e, ",,"}, {0x201f, "\""}, {0x2020, "+"},
		{0x2022, "o"}, {0x2028, "\n"}, {0x2029, "\n"}, {0x2032, "'"}, {0x2033, "\""}, {0x2039, "<"},
		{0x203a, ">"}, {0x2044, "/"}, {0x20ac, "EUR"}, {0x2190, "<-"}, {0x2192, "->"}, {0x21d0, "<="},
		{0x21d2, "=>"}, {0x2212, "-"}, {0x2215, "/"}, {0x2216, "\\"}, {0x2217, "*"}, {0x2223, "|"},
		{0x2236, ":"}, {0x223c, "~"}, {0x2264, "<="}, {0x2265, ">="}, {0x2500, "-"}, {0x2502, "|"},
		{0x3000, " "}, {0xfeff, ""},
	};
	for (size_t i = 0; i < sizeof table / sizeof *table; i++) {
		if (table[i].cp == cp) {
			size_t n = 0;
			for (const char *p = table[i].text; *p; p++) {
				n += encode(c, (uint32_t) *p, out + n);
			}
			return n;
		}
	}
	/* The letter without its accents, or a compatible form, such as 1 for a
	 * circled 1. All of it has to fit the target. */
	UErrorCode err = U_ZERO_ERROR;
	const UNormalizer2 *nfkd = unorm2_getNFKDInstance(&err);
	if (U_FAILURE(err)) {
		/* ICU's data is not there. The accents are in its code. */
		err = U_ZERO_ERROR;
		nfkd = unorm2_getNFDInstance(&err);
	}
	UChar parts[32];
	int32_t len = U_SUCCESS(err) ? unorm2_getDecomposition(nfkd, (UChar32) cp, parts, 32, &err) : -1;
	size_t n = 0;
	if (U_SUCCESS(err) && len > 0) {
		for (int32_t i = 0; i < len;) {
			UChar32 part;
			U16_NEXT(parts, i, len, part);
			if (part >= 0x300 && part < 0x370) {
				continue; /* an accent */
			}
			size_t k = n + 16 <= cap ? encode(c, (uint32_t) (part == 0x2044 ? '/' : part), out + n) : 0;
			if (k == 0) {
				n = 0;
				break;
			}
			n += k;
		}
	}
	return n > 0 ? n : encode(c, '?', out);
}

/* one converts a character. It returns how many it could not write as they
 * are, or FAIL with errno, and then the input stands before the character. */
static size_t one(conv *c, char **in, size_t *left, char **out, size_t *room, bool *end)
{
	uint32_t cp[2];
	char *start, buf[512];
	size_t start_left, n = 0, changed = 0;
	int count = c->held_count;
	if (count > 0 && *left >= c->held_size) {
		memcpy(cp, c->held, sizeof cp);
		start = *in;
		start_left = *left;
		*in += c->held_size;
		*left -= c->held_size;
	} else {
		count = decode(c, in, left, cp, &start, &start_left);
	}
	c->held_count = 0;
	if (count < 0) {
		if (errno == EILSEQ && c->ignore) {
			(*in)++;
			(*left)--;
			return 1;
		}
		return FAIL;
	}
	if (count == 0) {
		*end = true;
		return 0;
	}
	int err = 0;
	for (int i = 0; i < count; i++) {
		size_t k = encode(c, cp[i], buf + n);
		if (k == 0) {
			if (c->translit) {
				k = transliterate(c, cp[i], buf + n, sizeof buf - 64);
			} else if (!c->ignore) {
				err = EILSEQ;
				break;
			}
			changed++;
		}
		n += k;
	}
	char mode[3];
	memcpy(mode, c->mode, 3);
	if (c->jis && !err) {
		/* musl goes back to ASCII after each character. Do it when needed. */
		char all[512];
		size_t m = 0;
		for (size_t i = 0; i < n;) {
			const char *set = "\x1b(B";
			size_t size = 1;
			if (buf[i] == '\x1b' && i + 3 < n) {
				set = buf + i;
				size = set[1] == '$' ? 2 : 1;
			}
			if (memcmp(mode, set, 3) != 0) {
				memcpy(mode, set, 3);
				memcpy(all + m, set, 3);
				m += 3;
			}
			if (set == buf + i) {
				memcpy(all + m, buf + i + 3, size);
				i += 3 + size + 3;
			} else {
				all[m] = buf[i++];
			}
			m += size;
		}
		memcpy(buf, all, n = m);
	}
	if (!err && n + c->bom_len > *room) {
		err = E2BIG;
	}
	if (err) {
		if (err == E2BIG) {
			memcpy(c->held, cp, sizeof cp);
			c->held_count = count;
			c->held_size = start_left - *left;
		}
		*in = start;
		*left = start_left;
		errno = err;
		return FAIL;
	}
	memcpy(c->mode, mode, 3);
	memcpy(*out, c->bom, c->bom_len);
	memcpy(*out + c->bom_len, buf, n);
	*out += c->bom_len + n;
	*room -= c->bom_len + n;
	c->bom_len = 0;
	return changed;
}

/* block lets musl convert as much as it can without a change. */
static void block(conv *c, char **in, size_t *left, char **out, size_t *room)
{
	while (*left > 0 && *room > 0) {
		char *ip = *in, *op = *out;
		size_t size = *left < 4096 ? *left : 4096, il = size, ol = *room;
		size_t r = __real_iconv(c->direct, &ip, &il, &op, &ol);
		size_t took = size - il;
		if (r == FAIL && took > 0) {
			/* An error hides the number of changes. The part before it is fine
			 * on its own. */
			ip = *in, op = *out, il = took, ol = *room;
			r = __real_iconv(c->direct, &ip, &il, &op, &ol);
		}
		if (r != 0 || took == 0) {
			return;
		}
		*in += took;
		*left -= took;
		*out = op;
		*room = ol;
		if (took < size && *left <= 4096) {
			return;
		}
	}
}

size_t __wrap_iconv(iconv_t cd, char **__restrict in, size_t *__restrict left, char **__restrict out, size_t *__restrict room)
{
	conv *c = (conv *) cd;
	if (!in || !*in) {
		/* Back to the first state. */
		c->held_count = 0;
		if (memcmp(c->mode, "\x1b(B", 3) != 0) {
			if (out && *out) {
				if (*room < 3) {
					errno = E2BIG;
					return FAIL;
				}
				memcpy(*out, "\x1b(B", 3);
				*out += 3;
				*room -= 3;
			}
			memcpy(c->mode, "\x1b(B", 3);
		}
		return 0;
	}
	size_t changed = 0;
	bool end = false;
	while (*left > 0 && !end) {
		if (c->direct != NONE && c->held_count == 0) {
			block(c, in, left, out, room);
			if (*left == 0) {
				break;
			}
		}
		/* A stretch by hand, so that a text full of changes is not tried in
		 * blocks for each of them. */
		for (int i = 0; i < 64 && *left > 0 && !end; i++) {
			size_t r = one(c, in, left, out, room, &end);
			if (r == FAIL) {
				return FAIL;
			}
			changed += r;
		}
	}
	return changed;
}
