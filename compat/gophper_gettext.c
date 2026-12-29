/* GOPHPER: gettext(3), for ext/gettext.
 *
 * wasi-libc leaves out musl's libintl, which knows neither LANGUAGE nor other
 * codesets anyway. GNU's is under the LGPL. This is written from the manual of
 * GNU gettext, and does what glibc does.
 *
 * A .mo file is not trusted: every offset in it is checked when it is used,
 * and no loop or stack depth depends on its contents without a limit.
 *
 * What a function returns is valid until the next call. glibc never frees a
 * catalog. This does, once the file has changed or is long unused. PHP copies
 * every result at once. */
#include <errno.h>
#include <fcntl.h>
#include <iconv.h>
#include <inttypes.h>
#include <langinfo.h>
#include <limits.h>
#include <locale.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <time.h>
#include <unistd.h>

#include <libintl.h>

#define DEFAULT_DOMAIN "messages"
#define DEFAULT_DIR "/usr/share/locale"

/* Plural expressions.
 *
 * "plural=" in a catalog's header holds a C expression of n. It is compiled to
 * code for a stack machine, so that evaluating it takes no recursion. */

enum {
	PLURAL_NESTING = 64,
	/* Each level of nesting holds one value for each level of precedence. */
	PLURAL_STACK = (PLURAL_NESTING + 1) * 8,
};

enum plural_op {
	OP_NUMBER, OP_N, OP_NOT, OP_BOOL,
	OP_MUL, OP_DIV, OP_MOD, OP_ADD, OP_SUB,
	OP_LT, OP_LE, OP_GT, OP_GE, OP_EQ, OP_NE,
	/* Jumps. ZERO takes the value. AND and OR keep it if they jump. */
	OP_JUMP, OP_ZERO, OP_AND, OP_OR,
};

struct plural_step {
	enum plural_op op;
	uint64_t arg; /* a number, or where to jump */
};

struct plural {
	struct plural_step *steps; /* NULL: n != 1 */
	size_t count, cap;
	uint64_t forms;
};

struct plural_parser {
	struct plural *out;
	const char *at;
	int depth;
	bool failed;
};

static size_t plural_emit(struct plural_parser *p, enum plural_op op, uint64_t arg)
{
	struct plural *out = p->out;
	if (p->failed) {
		return 0;
	}
	if (out->count == out->cap) {
		size_t cap = out->cap ? out->cap * 2 : 32;
		struct plural_step *grown = realloc(out->steps, cap * sizeof(*grown));
		if (grown == NULL) {
			p->failed = true;
			return 0;
		}
		out->steps = grown;
		out->cap = cap;
	}
	out->steps[out->count] = (struct plural_step){op, arg};
	return out->count++;
}

/* plural_land makes the jump at step go to what comes next. */
static void plural_land(struct plural_parser *p, size_t step)
{
	if (!p->failed) {
		p->out->steps[step].arg = p->out->count;
	}
}

static void plural_blank(struct plural_parser *p)
{
	while (*p->at == ' ' || *p->at == '\t') {
		p->at++;
	}
}

static bool plural_take(struct plural_parser *p, const char *token)
{
	plural_blank(p);
	size_t len = strlen(token);
	if (strncmp(p->at, token, len) != 0) {
		return false;
	}
	p->at += len;
	return true;
}

static void plural_ternary(struct plural_parser *p);

static void plural_unary(struct plural_parser *p)
{
	unsigned nots = 0;
	for (;;) {
		plural_blank(p);
		if (*p->at != '!') {
			break;
		}
		p->at++;
		nots++;
	}
	if (*p->at == 'n') {
		p->at++;
		plural_emit(p, OP_N, 0);
	} else if (*p->at >= '0' && *p->at <= '9') {
		uint64_t v = 0;
		while (*p->at >= '0' && *p->at <= '9') {
			v = v * 10 + (uint64_t) (*p->at++ - '0');
		}
		plural_emit(p, OP_NUMBER, v);
	} else if (*p->at == '(' && p->depth < PLURAL_NESTING) {
		p->at++;
		p->depth++;
		plural_ternary(p);
		p->depth--;
		if (!plural_take(p, ")")) {
			p->failed = true;
		}
	} else {
		p->failed = true;
	}
	if (nots > 0) {
		plural_emit(p, nots % 2 ? OP_NOT : OP_BOOL, 0);
	}
}

/* The binary operators, the loosest first. One that starts with another comes
 * before it. */
static const struct {
	const char *token;
	enum plural_op op;
	int level;
} plural_binary[] = {
	{"||", OP_OR, 0}, {"&&", OP_AND, 1}, {"==", OP_EQ, 2}, {"!=", OP_NE, 2},
	{"<=", OP_LE, 3}, {">=", OP_GE, 3}, {"<", OP_LT, 3}, {">", OP_GT, 3},
	{"+", OP_ADD, 4}, {"-", OP_SUB, 4}, {"*", OP_MUL, 5}, {"/", OP_DIV, 5}, {"%", OP_MOD, 5},
};

static void plural_level(struct plural_parser *p, int level)
{
	if (level > 5) {
		plural_unary(p);
		return;
	}
	plural_level(p, level + 1);
	while (!p->failed) {
		size_t i, count = sizeof(plural_binary) / sizeof(plural_binary[0]);
		for (i = 0; i < count; i++) {
			if (plural_binary[i].level == level && plural_take(p, plural_binary[i].token)) {
				break;
			}
		}
		if (i == count) {
			return;
		}
		enum plural_op op = plural_binary[i].op;
		if (op == OP_AND || op == OP_OR) {
			size_t jump = plural_emit(p, op, 0);
			plural_level(p, level + 1);
			plural_land(p, jump);
			plural_emit(p, OP_BOOL, 0);
		} else {
			plural_level(p, level + 1);
			plural_emit(p, op, 0);
		}
	}
}

/* plural_ternary reads a chain a ? b : c ? d : e in a loop: languages with
 * many forms write one. */
static void plural_ternary(struct plural_parser *p)
{
	/* The jumps to the end, each with the one before it in arg. */
	size_t last = SIZE_MAX;
	plural_level(p, 0);
	while (!p->failed && plural_take(p, "?")) {
		size_t zero = plural_emit(p, OP_ZERO, 0);
		if (p->depth >= PLURAL_NESTING) {
			p->failed = true;
			return;
		}
		p->depth++;
		plural_ternary(p);
		p->depth--;
		if (!plural_take(p, ":")) {
			p->failed = true;
			return;
		}
		last = plural_emit(p, OP_JUMP, last);
		plural_land(p, zero);
		plural_level(p, 0);
	}
	while (!p->failed && last != SIZE_MAX) {
		size_t before = (size_t) p->out->steps[last].arg;
		plural_land(p, last);
		last = before;
	}
}

static void plural_default(struct plural *out)
{
	free(out->steps);
	*out = (struct plural){.forms = 2};
}

/* plural_parse reads "nplurals=" and "plural=" from a catalog's header. A
 * header without them, or with a mistake in them, means n != 1. */
static void plural_parse(struct plural *out, const char *header)
{
	plural_default(out);
	const char *forms = header ? strstr(header, "nplurals=") : NULL;
	const char *rule = header ? strstr(header, "plural=") : NULL;
	if (forms == NULL || rule == NULL) {
		return;
	}
	forms += strlen("nplurals=");
	while (*forms == ' ' || *forms == '\t') {
		forms++;
	}
	if (*forms < '0' || *forms > '9') {
		return;
	}
	struct plural_parser p = {.out = out, .at = rule + strlen("plural=")};
	plural_ternary(&p);
	plural_blank(&p);
	if (p.failed || (*p.at != ';' && *p.at != '\n' && *p.at != '\0')) {
		plural_default(out);
		return;
	}
	out->forms = strtoull(forms, NULL, 10);
}

/* plural_form returns which form the count n takes. */
static uint64_t plural_form(const struct plural *rule, uint64_t n)
{
	uint64_t stack[PLURAL_STACK];
	size_t top = 0;
	if (rule->steps == NULL) {
		return n != 1;
	}
	/* Jumps lead forward only, so this ends. */
	for (size_t i = 0; i < rule->count; i++) {
		const struct plural_step *s = &rule->steps[i];
		if (s->op <= OP_N) {
			if (top == PLURAL_STACK) {
				return 0;
			}
			stack[top++] = s->op == OP_N ? n : s->arg;
			continue;
		}
		uint64_t b = stack[top - 1];
		switch (s->op) {
		case OP_NOT: stack[top - 1] = !b; continue;
		case OP_BOOL: stack[top - 1] = b != 0; continue;
		case OP_JUMP: i = (size_t) s->arg - 1; continue;
		case OP_ZERO:
			top--;
			if (b == 0) {
				i = (size_t) s->arg - 1;
			}
			continue;
		case OP_AND:
		case OP_OR:
			if ((b != 0) == (s->op == OP_OR)) {
				i = (size_t) s->arg - 1;
			} else {
				top--;
			}
			continue;
		default: break;
		}
		uint64_t a = stack[--top - 1];
		switch (s->op) {
		case OP_MUL: a *= b; break;
		/* A division by zero ends a native program. It would trap here. */
		case OP_DIV: if (b == 0) return 0; a /= b; break;
		case OP_MOD: if (b == 0) return 0; a %= b; break;
		case OP_ADD: a += b; break;
		case OP_SUB: a -= b; break;
		case OP_LT: a = a < b; break;
		case OP_LE: a = a <= b; break;
		case OP_GT: a = a > b; break;
		case OP_GE: a = a >= b; break;
		case OP_EQ: a = a == b; break;
		default: a = a != b; break;
		}
		stack[top - 1] = a;
	}
	return stack[0] < rule->forms ? stack[0] : 0;
}

/* Catalogs: .mo files in memory. */

/* A string that depends on the system, such as "%<PRIu64> bytes", put
 * together for this one. */
struct dynamic {
	char *id, *text;
	size_t text_len;
};

struct converted {
	char *text; /* NULL: not converted yet, or not possible */
	size_t len;
	bool done;
};

struct catalog {
	struct catalog *next;
	char *path;
	int refs;
	unsigned checked; /* the generation in which the file was looked at */

	/* What stat said of the file. */
	bool exists;
	dev_t dev;
	ino_t ino;
	off_t size;
	struct timespec mtime;

	unsigned char *data; /* NULL: no file, or not a catalog */
	size_t len;
	bool swapped; /* the file has the other byte order */
	uint32_t count, ids, texts; /* the strings, and where their tables are */
	uint32_t hash_size, hash;   /* hash_size 0: no table */
	struct dynamic *dynamic;    /* sorted by id */
	size_t dynamic_count;
	char *charset;
	struct plural plural;

	/* The texts in the codeset asked for last, by number. */
	char *codeset;
	iconv_t conv;
	struct converted *converted;
};

#define NO_CONV ((iconv_t) -1)

static uint32_t mo_u32(const struct catalog *c, uint64_t at)
{
	uint32_t v;
	if (at > c->len || c->len - at < sizeof(v)) {
		return 0;
	}
	memcpy(&v, c->data + at, sizeof(v));
	return c->swapped ? __builtin_bswap32(v) : v;
}

static bool mo_has(const struct catalog *c, uint64_t at, uint64_t len)
{
	return at <= c->len && len <= c->len - at;
}

/* mo_string returns string i of a table, or NULL for one that is not in the
 * file or does not end with a NUL. */
static const char *mo_string(const struct catalog *c, uint32_t table, uint32_t i, size_t *len)
{
	uint64_t entry = table + (uint64_t) i * 8;
	if (!mo_has(c, entry, 8)) {
		return NULL;
	}
	uint32_t n = mo_u32(c, entry), at = mo_u32(c, entry + 4);
	if (!mo_has(c, at, (uint64_t) n + 1) || c->data[(size_t) at + n] != '\0') {
		return NULL;
	}
	*len = n;
	return (const char *) c->data + at;
}

/* System-dependent strings. A catalog names C's format macros in them. */

#define PRI_WIDTH(c, w) {"PRI" #c #w, PRI##c##w}, {"PRI" #c "LEAST" #w, PRI##c##LEAST##w}, {"PRI" #c "FAST" #w, PRI##c##FAST##w}
#define PRI(c) PRI_WIDTH(c, 8), PRI_WIDTH(c, 16), PRI_WIDTH(c, 32), PRI_WIDTH(c, 64), {"PRI" #c "MAX", PRI##c##MAX}, {"PRI" #c "PTR", PRI##c##PTR}

static const struct {
	const char *name, *value;
} mo_macros[] = {
	PRI(d), PRI(i), PRI(o), PRI(u), PRI(x), PRI(X),
	{"I", ""}, /* glibc's flag for other digits */
};

static const char *mo_macro(const struct catalog *c, uint32_t table, uint32_t i)
{
	size_t len;
	const char *name = mo_string(c, table, i, &len);
	/* Its length counts the NUL, unlike those of other strings. */
	if (name == NULL) {
		uint64_t entry = table + (uint64_t) i * 8;
		uint32_t n = mo_u32(c, entry), at = mo_u32(c, entry + 4);
		if (!mo_has(c, entry, 8) || n == 0 || !mo_has(c, at, n) || c->data[(size_t) at + n - 1] != '\0') {
			return NULL;
		}
		name = (const char *) c->data + at;
	}
	for (size_t k = 0; k < sizeof(mo_macros) / sizeof(mo_macros[0]); k++) {
		if (strcmp(name, mo_macros[k].name) == 0) {
			return mo_macros[k].value;
		}
	}
	return NULL;
}

/* mo_dynamic_string puts one together. budget limits the bytes of all of
 * them, since strings of a bad file may share their parts. */
static char *mo_dynamic_string(const struct catalog *c, uint32_t at, uint32_t macros, uint32_t macro_count, size_t *len, size_t *budget)
{
	char *out = NULL;
	size_t n = 0;
	uint32_t text = mo_u32(c, at);
	for (uint64_t part = (uint64_t) at + 4;; part += 8) {
		if (!mo_has(c, part, 8)) {
			break;
		}
		uint32_t size = mo_u32(c, part), macro = mo_u32(c, part + 4);
		bool last = macro == UINT32_MAX;
		const char *value = last ? "" : macro < macro_count ? mo_macro(c, macros, macro) : NULL;
		if (value == NULL || !mo_has(c, text, size)) {
			break;
		}
		size_t more = size + strlen(value);
		if (more + 8 > *budget) {
			break;
		}
		*budget -= more + 8;
		char *grown = realloc(out, n + more + 1);
		if (grown == NULL) {
			break;
		}
		out = grown;
		memcpy(out + n, c->data + text, size);
		memcpy(out + n + size, value, strlen(value) + 1);
		n += more;
		text += size;
		if (last) {
			if (n == 0 || out[n - 1] != '\0') {
				break;
			}
			*len = n - 1;
			return out;
		}
	}
	free(out);
	return NULL;
}

static int mo_dynamic_order(const void *a, const void *b)
{
	return strcmp(((const struct dynamic *) a)->id, ((const struct dynamic *) b)->id);
}

static void mo_load_dynamic(struct catalog *c)
{
	uint32_t macro_count = mo_u32(c, 28), macros = mo_u32(c, 32), count = mo_u32(c, 36);
	uint32_t ids = mo_u32(c, 40), texts = mo_u32(c, 44);
	if (count == 0 || !mo_has(c, ids, (uint64_t) count * 4) || !mo_has(c, texts, (uint64_t) count * 4)) {
		return;
	}
	c->dynamic = calloc(count, sizeof(*c->dynamic));
	if (c->dynamic == NULL) {
		return;
	}
	size_t budget = c->len > SIZE_MAX / 8 ? SIZE_MAX : c->len * 4 + 4096;
	for (uint32_t i = 0; i < count; i++) {
		struct dynamic d;
		size_t id_len;
		d.id = mo_dynamic_string(c, mo_u32(c, ids + (uint64_t) i * 4), macros, macro_count, &id_len, &budget);
		if (d.id == NULL) {
			continue;
		}
		d.text = mo_dynamic_string(c, mo_u32(c, texts + (uint64_t) i * 4), macros, macro_count, &d.text_len, &budget);
		if (d.text == NULL) {
			free(d.id);
			continue;
		}
		c->dynamic[c->dynamic_count++] = d;
	}
	qsort(c->dynamic, c->dynamic_count, sizeof(*c->dynamic), mo_dynamic_order);
}

/* mo_hash is P. J. Weinberger's hash function, which msgfmt fills the table
 * of a catalog with. */
static uint32_t mo_hash(const char *s)
{
	uint32_t h = 0;
	for (; *s != '\0'; s++) {
		h = (h << 4) + (unsigned char) *s;
		uint32_t high = h & 0xf0000000;
		h ^= high >> 24;
		h ^= high;
	}
	return h;
}

/* mo_find returns the number of the text for id, or -1. The texts of the
 * system-dependent strings come after the others. */
static int64_t mo_find(const struct catalog *c, const char *id)
{
	size_t len;
	/* An id with a plural has the plural after a NUL, so the end of the first
	 * string is what counts. */
	if (c->hash_size > 2) {
		uint32_t h = mo_hash(id), at = h % c->hash_size, step = 1 + h % (c->hash_size - 2);
		for (uint32_t tries = 0; tries < c->hash_size; tries++) {
			uint32_t entry = mo_u32(c, c->hash + (uint64_t) at * 4);
			if (entry == 0) {
				break;
			}
			if (entry <= c->count) {
				const char *s = mo_string(c, c->ids, entry - 1, &len);
				if (s != NULL && strcmp(s, id) == 0) {
					return entry - 1;
				}
			}
			at = (uint32_t) (((uint64_t) at + step) % c->hash_size);
		}
	} else {
		uint32_t low = 0, high = c->count;
		while (low < high) {
			uint32_t mid = low + (high - low) / 2;
			const char *s = mo_string(c, c->ids, mid, &len);
			int order = s ? strcmp(id, s) : -1;
			if (order == 0) {
				return mid;
			}
			if (order < 0) {
				high = mid;
			} else {
				low = mid + 1;
			}
		}
	}
	size_t low = 0, high = c->dynamic_count;
	while (low < high) {
		size_t mid = low + (high - low) / 2;
		int order = strcmp(id, c->dynamic[mid].id);
		if (order == 0) {
			return (int64_t) c->count + (int64_t) mid;
		}
		if (order < 0) {
			high = mid;
		} else {
			low = mid + 1;
		}
	}
	return -1;
}

static const char *mo_text(const struct catalog *c, int64_t i, size_t *len)
{
	if (i < c->count) {
		return mo_string(c, c->texts, (uint32_t) i, len);
	}
	*len = c->dynamic[i - c->count].text_len;
	return c->dynamic[i - c->count].text;
}

static void catalog_forget_codeset(struct catalog *c)
{
	if (c->converted != NULL) {
		for (size_t i = 0; i < c->count + c->dynamic_count; i++) {
			free(c->converted[i].text);
		}
		free(c->converted);
		c->converted = NULL;
	}
	if (c->conv != NO_CONV) {
		iconv_close(c->conv);
		c->conv = NO_CONV;
	}
	free(c->codeset);
	c->codeset = NULL;
}

static void catalog_unload(struct catalog *c)
{
	catalog_forget_codeset(c);
	for (size_t i = 0; i < c->dynamic_count; i++) {
		free(c->dynamic[i].id);
		free(c->dynamic[i].text);
	}
	free(c->dynamic);
	c->dynamic = NULL;
	c->dynamic_count = 0;
	free(c->charset);
	c->charset = NULL;
	free(c->plural.steps);
	c->plural = (struct plural){0};
	free(c->data);
	c->data = NULL;
	c->len = 0;
}

/* catalog_parse checks the header of the file in c->data, and drops a file
 * that is not a catalog. */
static void catalog_parse(struct catalog *c)
{
	c->swapped = false;
	if (c->len >= 28 && mo_u32(c, 0) == 0xde120495) {
		c->swapped = true;
	}
	uint32_t revision = mo_u32(c, 4);
	if (c->len < 28 || mo_u32(c, 0) != 0x950412de || revision >> 16 > 1) {
		catalog_unload(c);
		return;
	}
	c->count = mo_u32(c, 8);
	c->ids = mo_u32(c, 12);
	c->texts = mo_u32(c, 16);
	c->hash_size = mo_u32(c, 20);
	c->hash = mo_u32(c, 24);
	if (!mo_has(c, c->ids, (uint64_t) c->count * 8) || !mo_has(c, c->texts, (uint64_t) c->count * 8)) {
		catalog_unload(c);
		return;
	}
	if (!mo_has(c, c->hash, (uint64_t) c->hash_size * 4)) {
		c->hash_size = 0;
	}
	if ((revision & 0xffff) >= 1 && c->len >= 48) {
		mo_load_dynamic(c);
	}

	size_t len;
	int64_t i = mo_find(c, "");
	const char *header = i < 0 ? NULL : mo_text(c, i, &len);
	plural_parse(&c->plural, header);
	const char *charset = header ? strstr(header, "charset=") : NULL;
	if (charset != NULL) {
		charset += strlen("charset=");
		c->charset = strndup(charset, strcspn(charset, " \t\n"));
	}
}

static unsigned char *catalog_read(int fd, size_t size)
{
	unsigned char *data = malloc(size + 1);
	size_t n = 0;
	while (data != NULL && n < size) {
		ssize_t r = read(fd, data + n, size - n);
		if (r < 0 && errno == EINTR) {
			continue;
		}
		if (r <= 0) {
			free(data);
			return NULL;
		}
		n += (size_t) r;
	}
	return data;
}

/* catalog_check loads the file if it is new or has changed. */
static void catalog_check(struct catalog *c)
{
	struct stat st;
	if (stat(c->path, &st) != 0 || !S_ISREG(st.st_mode)) {
		catalog_unload(c);
		c->exists = false;
		return;
	}
#ifdef __APPLE__
	struct timespec mtime = st.st_mtimespec;
#else
	struct timespec mtime = st.st_mtim;
#endif
	if (c->exists && c->dev == st.st_dev && c->ino == st.st_ino && c->size == st.st_size &&
		c->mtime.tv_sec == mtime.tv_sec && c->mtime.tv_nsec == mtime.tv_nsec) {
		return;
	}
	catalog_unload(c);
	c->exists = true;
	c->dev = st.st_dev;
	c->ino = st.st_ino;
	c->size = st.st_size;
	c->mtime = mtime;
	/* The file has 32-bit offsets. */
	if (st.st_size < 28 || (uint64_t) st.st_size > INT32_MAX) {
		return;
	}
	int fd = open(c->path, O_RDONLY | O_CLOEXEC);
	if (fd < 0) {
		return;
	}
	c->data = catalog_read(fd, (size_t) st.st_size);
	close(fd);
	if (c->data != NULL) {
		c->len = (size_t) st.st_size;
		catalog_parse(c);
	}
}

/* codeset_same compares two names without case and punctuation. */
static bool codeset_same(const char *a, const char *b)
{
	for (;; a++, b++) {
		while (*a == '-' || *a == '_') {
			a++;
		}
		while (*b == '-' || *b == '_') {
			b++;
		}
		char x = *a >= 'A' && *a <= 'Z' ? (char) (*a + 32) : *a;
		char y = *b >= 'A' && *b <= 'Z' ? (char) (*b + 32) : *b;
		if (x != y) {
			return false;
		}
		if (x == '\0') {
			return true;
		}
	}
}

/* catalog_codeset gets c ready to give texts in codeset. */
static void catalog_codeset(struct catalog *c, const char *codeset)
{
	if (c->codeset != NULL && strcmp(c->codeset, codeset) == 0) {
		return;
	}
	catalog_forget_codeset(c);
	c->codeset = strdup(codeset);
	/* A catalog without a charset, or an unknown one, gives its bytes. */
	if (c->codeset == NULL || c->charset == NULL || codeset_same(c->charset, codeset)) {
		return;
	}
	size_t len = strlen(codeset);
	char *to = malloc(len + sizeof("//TRANSLIT"));
	if (to == NULL) {
		return;
	}
	memcpy(to, codeset, len + 1);
	if (strchr(codeset, '/') == NULL) {
		memcpy(to + len, "//TRANSLIT", sizeof("//TRANSLIT"));
	}
	c->conv = iconv_open(to, c->charset);
	free(to);
}

/* catalog_convert returns a new string, or NULL if that is not possible. All
 * forms of a plural go through at once, with the NULs between them. */
static char *catalog_convert(struct catalog *c, const char *text, size_t len, size_t *out_len)
{
	size_t cap = len * 2 + 16, n = 0;
	char *out = malloc(cap);
	char *in = (char *) text;
	size_t left = len;
	bool flush = false;
	iconv(c->conv, NULL, NULL, NULL, NULL);
	while (out != NULL) {
		char *at = out + n;
		size_t room = cap - n - 4; /* for the NUL, in any codeset */
		size_t r = iconv(c->conv, flush ? NULL : &in, flush ? NULL : &left, &at, &room);
		n = (size_t) (at - out);
		if (r != (size_t) -1) {
			if (flush) {
				memset(out + n, 0, 4);
				*out_len = n;
				return out;
			}
			flush = true;
		} else if (errno == E2BIG && cap < SIZE_MAX / 2) {
			char *grown = realloc(out, cap *= 2);
			if (grown == NULL) {
				break;
			}
			out = grown;
		} else {
			break;
		}
	}
	free(out);
	return NULL;
}

/* catalog_get returns the translation of id in codeset, or NULL. */
static const char *catalog_get(struct catalog *c, const char *id, const char *codeset, size_t *len)
{
	int64_t i = c->data ? mo_find(c, id) : -1;
	const char *text = i < 0 ? NULL : mo_text(c, i, len);
	if (text == NULL) {
		return NULL;
	}
	catalog_codeset(c, codeset);
	if (c->conv == NO_CONV) {
		return text;
	}
	if (c->converted == NULL) {
		c->converted = calloc(c->count + c->dynamic_count, sizeof(*c->converted));
		if (c->converted == NULL) {
			return NULL;
		}
	}
	struct converted *to = &c->converted[i];
	if (!to->done) {
		to->text = catalog_convert(c, text, *len, &to->len);
		to->done = true;
	}
	*len = to->len;
	return to->text;
}

static struct catalog *catalogs;

/* catalog_open takes over path. */
static struct catalog *catalog_open(char *path)
{
	for (struct catalog *c = catalogs; c != NULL; c = c->next) {
		if (strcmp(c->path, path) == 0) {
			free(path);
			c->refs++;
			return c;
		}
	}
	struct catalog *c = calloc(1, sizeof(*c));
	if (c == NULL) {
		free(path);
		return NULL;
	}
	c->path = path;
	c->refs = 1;
	c->conv = NO_CONV;
	c->next = catalogs;
	catalogs = c;
	return c;
}

static void catalog_close(struct catalog *c)
{
	if (--c->refs > 0) {
		return;
	}
	struct catalog **at = &catalogs;
	while (*at != c) {
		at = &(*at)->next;
	}
	*at = c->next;
	catalog_unload(c);
	free(c->path);
	free(c);
}

/* Domains. */

struct binding {
	struct binding *next;
	char *dir;     /* NULL: the default */
	char *codeset; /* NULL: the locale's */
	char domain[];
};

static struct binding *bindings;
static char default_domain[] = DEFAULT_DOMAIN;
static char *current_domain = default_domain;
static char default_dir[] = DEFAULT_DIR;

/* Files are looked at again when this changes: at each bindtextdomain, which
 * PHP scripts call once a request, and each second. */
static unsigned generation = 1;

static struct binding *binding_get(const char *domain, bool create)
{
	for (struct binding *b = bindings; b != NULL; b = b->next) {
		if (strcmp(b->domain, domain) == 0) {
			return b;
		}
	}
	if (!create) {
		return NULL;
	}
	size_t len = strlen(domain) + 1;
	struct binding *b = calloc(1, sizeof(*b) + len);
	if (b != NULL) {
		memcpy(b->domain, domain, len);
		b->next = bindings;
		bindings = b;
	}
	return b;
}

/* replace sets *at to a copy of value. */
static bool replace(char **at, const char *value)
{
	if (*at != NULL && strcmp(*at, value) == 0) {
		return true;
	}
	char *copy = strdup(value);
	if (copy == NULL) {
		return false;
	}
	free(*at);
	*at = copy;
	return true;
}

char *textdomain(const char *domain)
{
	if (domain == NULL || strcmp(domain, current_domain) == 0) {
		return current_domain;
	}
	char *next = default_domain;
	if (domain[0] != '\0' && strcmp(domain, DEFAULT_DOMAIN) != 0 && (next = strdup(domain)) == NULL) {
		return NULL;
	}
	if (current_domain != default_domain) {
		free(current_domain);
	}
	current_domain = next;
	return current_domain;
}

char *bindtextdomain(const char *domain, const char *dir)
{
	if (domain == NULL || domain[0] == '\0') {
		return NULL;
	}
	struct binding *b = binding_get(domain, dir != NULL);
	if (dir != NULL) {
		if (b == NULL || !replace(&b->dir, dir)) {
			return NULL;
		}
		generation++;
	}
	return b != NULL && b->dir != NULL ? b->dir : default_dir;
}

char *bind_textdomain_codeset(const char *domain, const char *codeset)
{
	if (domain == NULL || domain[0] == '\0') {
		return NULL;
	}
	struct binding *b = binding_get(domain, codeset != NULL);
	if (b == NULL || (codeset != NULL && !replace(&b->codeset, codeset))) {
		return NULL;
	}
	return b->codeset;
}

/* Locales. */

static const char *category_name(int category)
{
	switch (category) {
	case LC_CTYPE: return "LC_CTYPE";
	case LC_NUMERIC: return "LC_NUMERIC";
	case LC_TIME: return "LC_TIME";
	case LC_COLLATE: return "LC_COLLATE";
	case LC_MONETARY: return "LC_MONETARY";
	case LC_MESSAGES: return "LC_MESSAGES";
	}
	return NULL;
}

/* is_c tells whether a locale has no translations. C.UTF-8, musl's default,
 * is one, as in glibc since 2.39. */
static bool is_c(const char *locale)
{
	return strcmp(locale, "C") == 0 || strcmp(locale, "POSIX") == 0 || strncmp(locale, "C.", 2) == 0;
}

/* leads_up tells whether a name has .. as a part. A slash is fine: a domain
 * may be in a directory. The files stay in the directory of the domain. */
static bool leads_up(const char *name)
{
	for (;;) {
		size_t len = strcspn(name, "/");
		if (len == 2 && name[0] == '.' && name[1] == '.') {
			return true;
		}
		if (name[len] == '\0') {
			return false;
		}
		name += len + 1;
	}
}

/* output_codeset is what texts are converted to unless
 * bind_textdomain_codeset says so: the codeset in the name of the locale, if
 * it has one. musl itself uses UTF-8 for every locale but C. */
static const char *output_codeset(char *buf, size_t cap)
{
	const char *env = getenv("OUTPUT_CHARSET");
	if (env != NULL && env[0] != '\0') {
		return env;
	}
	const char *name = setlocale(LC_CTYPE, NULL);
	const char *dot = name ? strchr(name, '.') : NULL;
	if (dot != NULL) {
		size_t len = strcspn(dot + 1, "@");
		if (len > 0 && len < cap) {
			memcpy(buf, dot + 1, len);
			buf[len] = '\0';
			return buf;
		}
	}
	return nl_langinfo(CODESET);
}

/* Searches: the catalogs that a domain, a category and a language list lead
 * to, the best one first. They are kept, since scripts ask for the same ones
 * again and again. */

enum { SEARCHES = 32 };

struct search {
	struct search *next;
	char *domain, *dir, *languages;
	int category;
	unsigned checked;
	struct catalog **found;
	size_t count;
};

static struct search *searches; /* the last used first */

static void search_free(struct search *s)
{
	for (size_t i = 0; i < s->count; i++) {
		catalog_close(s->found[i]);
	}
	free(s->found);
	free(s->domain);
	free(s->dir);
	free(s->languages);
	free(s);
}

/* A part of a locale's name, with the character before it. */
struct part {
	const char *s;
	size_t len;
};

static bool search_add(struct search *s, const struct part *parts, size_t count)
{
	const char *category = category_name(s->category);
	size_t len = strlen(s->dir) + strlen(category) + strlen(s->domain) + sizeof("///.mo");
	for (size_t i = 0; i < count; i++) {
		len += parts[i].len;
	}
	char *path = malloc(len), *at = path;
	if (path == NULL) {
		return false;
	}
	at = stpcpy(at, s->dir);
	*at++ = '/';
	for (size_t i = 0; i < count; i++) {
		memcpy(at, parts[i].s, parts[i].len);
		at += parts[i].len;
	}
	*at++ = '/';
	at = stpcpy(at, category);
	*at++ = '/';
	at = stpcpy(at, s->domain);
	stpcpy(at, ".mo");

	struct catalog **grown = realloc(s->found, (s->count + 1) * sizeof(struct catalog *));
	if (grown == NULL) {
		free(path);
		return false;
	}
	s->found = grown;
	s->found[s->count] = catalog_open(path);
	if (s->found[s->count] == NULL) {
		return false;
	}
	s->count++;
	return true;
}

/* search_language adds the files for one language: ll_CC.codeset@modifier,
 * then each name with fewer parts. The modifier goes last, and the codeset
 * goes first. A codeset is tried as written, and in the short form: utf8. */
static bool search_language(struct search *s, const char *name, size_t len)
{
	const char *end = name + len;
	const char *modifier = memchr(name, '@', len);
	if (modifier == NULL) {
		modifier = end;
	}
	const char *codeset = memchr(name, '.', (size_t) (modifier - name));
	if (codeset == NULL) {
		codeset = modifier;
	}
	const char *territory = memchr(name, '_', (size_t) (codeset - name));
	if (territory == NULL) {
		territory = codeset;
	}
	struct part none = {"", 0};
	struct part ll = {name, (size_t) (territory - name)};
	struct part cc = {territory, (size_t) (codeset - territory)};
	struct part full = {codeset, (size_t) (modifier - codeset)};
	struct part mod = {modifier, (size_t) (end - modifier)};

	/* The short form: letters in lower case and digits, after "iso" if there
	 * are digits only. */
	char *lower = malloc(full.len + sizeof(".iso"));
	if (lower == NULL) {
		return false;
	}
	size_t n = 0;
	bool letters = false;
	for (size_t i = 1; i < full.len; i++) {
		letters |= (codeset[i] | 32) >= 'a' && (codeset[i] | 32) <= 'z';
	}
	if (full.len > 1) {
		n = letters ? 1 : 4;
		memcpy(lower, ".iso", n);
	}
	for (size_t i = 1; i < full.len; i++) {
		char c = codeset[i];
		if (c >= 'A' && c <= 'Z') {
			lower[n++] = (char) (c + 32);
		} else if ((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')) {
			lower[n++] = c;
		}
	}
	struct part shortened = {lower, n};
	bool same = n == full.len && memcmp(lower, codeset, n) == 0;

	const struct part *mods[] = {&mod, &none}, *ccs[] = {&cc, &none}, *sets[] = {&full, &shortened, &none};
	bool ok = true;
	for (int m = mod.len ? 0 : 1; m < 2 && ok; m++) {
		for (int c = cc.len ? 0 : 1; c < 2 && ok; c++) {
			for (int k = full.len ? 0 : 2; k < 3 && ok; k++) {
				if (k == 1 && same) {
					continue;
				}
				struct part parts[] = {ll, *ccs[c], *sets[k], *mods[m]};
				ok = search_add(s, parts, 4);
			}
		}
	}
	free(lower);
	return ok;
}

static struct search *search_new(const char *domain, const char *dir, int category, const char *languages)
{
	struct search *s = calloc(1, sizeof(*s));
	if (s == NULL) {
		return NULL;
	}
	s->category = category;
	s->domain = strdup(domain);
	s->dir = strdup(dir);
	s->languages = strdup(languages);
	bool ok = s->domain != NULL && s->dir != NULL && s->languages != NULL;
	if (ok && leads_up(domain)) {
		return s; /* finds nothing */
	}
	for (char *at = s->languages; ok && *at != '\0';) {
		size_t len = strcspn(at, ":");
		char after = at[len];
		at[len] = '\0';
		bool stop = is_c(at);
		if (!stop && len > 0 && strchr(at, '/') == NULL && !leads_up(at)) {
			ok = search_language(s, at, len);
		}
		at[len] = after;
		if (stop) {
			break;
		}
		at += len + (after != '\0');
	}
	if (!ok) {
		search_free(s);
		return NULL;
	}
	return s;
}

static struct search *search_get(const char *domain, const char *dir, int category, const char *languages)
{
	struct search **at = &searches, *s;
	int count = 0;
	for (; (s = *at) != NULL; at = &s->next, count++) {
		if (s->category == category && strcmp(s->domain, domain) == 0 && strcmp(s->languages, languages) == 0 &&
			strcmp(s->dir, dir) == 0) {
			break;
		}
		if (count == SEARCHES - 1) {
			/* The one used longest ago makes room. */
			*at = NULL;
			search_free(s);
			s = NULL;
			break;
		}
	}
	if (s != NULL) {
		*at = s->next;
	} else if ((s = search_new(domain, dir, category, languages)) == NULL) {
		return NULL;
	}
	s->next = searches;
	searches = s;

	static time_t second;
	struct timespec now;
	if (clock_gettime(CLOCK_MONOTONIC, &now) == 0 && now.tv_sec != second) {
		second = now.tv_sec;
		generation++;
	}
	if (s->checked != generation) {
		s->checked = generation;
		for (size_t i = 0; i < s->count; i++) {
			if (s->found[i]->checked != generation) {
				s->found[i]->checked = generation;
				catalog_check(s->found[i]);
			}
		}
	}
	return s;
}

static const char *translate(const char *domain, const char *id, bool plural, uint64_t n, int category)
{
	if (domain == NULL) {
		domain = current_domain;
	}
	if (category_name(category) == NULL || domain[0] == '\0') {
		return NULL;
	}
	const char *languages = setlocale(category, NULL);
	if (languages == NULL || is_c(languages)) {
		return NULL;
	}
	const char *list = getenv("LANGUAGE");
	if (list != NULL && list[0] != '\0') {
		languages = list;
	}
	const struct binding *b = binding_get(domain, false);
	struct search *s = search_get(domain, b && b->dir ? b->dir : default_dir, category, languages);
	if (s == NULL) {
		return NULL;
	}
	char buf[64];
	const char *codeset = b && b->codeset ? b->codeset : output_codeset(buf, sizeof(buf));
	for (size_t i = 0; i < s->count; i++) {
		size_t len;
		const char *text = catalog_get(s->found[i], id, codeset, &len);
		if (text == NULL) {
			continue;
		}
		if (!plural) {
			return text;
		}
		const char *form = text, *end = text + len;
		for (uint64_t k = plural_form(&s->found[i]->plural, n); k > 0; k--) {
			form += strlen(form) + 1;
			if (form > end) {
				return text; /* The catalog has fewer forms than it says. */
			}
		}
		return form;
	}
	return NULL;
}

char *dcngettext(const char *domain, const char *msgid, const char *plural, gophper_gettext_count n, int category)
{
	int saved = errno;
	const char *text = msgid ? translate(domain, msgid, true, n, category) : NULL;
	errno = saved;
	return (char *) (text ? text : n == 1 ? msgid : plural);
}

char *dcgettext(const char *domain, const char *msgid, int category)
{
	int saved = errno;
	const char *text = msgid ? translate(domain, msgid, false, 0, category) : NULL;
	errno = saved;
	return (char *) (text ? text : msgid);
}

char *dngettext(const char *domain, const char *msgid, const char *plural, gophper_gettext_count n)
{
	return dcngettext(domain, msgid, plural, n, LC_MESSAGES);
}

char *ngettext(const char *msgid, const char *plural, gophper_gettext_count n)
{
	return dcngettext(NULL, msgid, plural, n, LC_MESSAGES);
}

char *dgettext(const char *domain, const char *msgid)
{
	return dcgettext(domain, msgid, LC_MESSAGES);
}

char *gettext(const char *msgid)
{
	return dcgettext(NULL, msgid, LC_MESSAGES);
}
