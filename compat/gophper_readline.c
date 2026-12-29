/* GOPHPER: a line editor with GNU readline's interface, for ext/readline.
 *
 * GNU readline is under the GPL. This is written from its manual, and tested
 * against it. It has the emacs keys, and no inputrc, vi mode or macros.
 *
 * The editor is a state machine that takes one byte at a time, since the
 * callback interface gets no more than that. readline() feeds it in a loop.
 *
 * Input that is no terminal goes through the same editor, as in GNU readline:
 * the line is echoed, and a tab in it completes. The bell goes to stderr.
 *
 * Text is UTF-8 whatever the locale is. The terminal is one that takes ANSI
 * sequences, unless TERM is "dumb" or missing. Then the line stays on one row
 * and scrolls sideways. */
#include "gophper_compat.h"

#include <dirent.h>
#include <errno.h>
#include <fcntl.h>
#include <limits.h>
#include <poll.h>
#include <signal.h>
#include <stdarg.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>
#include <wchar.h>
#include <wctype.h>

#include <readline/history.h>
#include <readline/readline.h>

#define GOPHPER_IMPORT(name) __attribute__((import_module("gophper"), import_name(name)))

/* tty_mode turns raw mode on or off, and returns an errno: ENOTTY if fd is no
 * terminal. In raw mode bytes arrive at once, and without echo. Ctrl-C and
 * Ctrl-\ are bytes too, since the guest could not act on a signal while it
 * reads. Ctrl-Z still stops the process. Output is not changed.
 * tty_size writes the columns and the rows, and returns an errno. */
GOPHPER_IMPORT("tty_mode") int32_t host_tty_mode(int32_t fd, int32_t raw);
GOPHPER_IMPORT("tty_size") int32_t host_tty_size(int32_t fd, int32_t *size);

int gophper_fd_resolve(int fd); /* gophper_fd.c */

#define CTRL(c) ((c) & 0x1f)
#define ESC 27
#define RUBOUT 127

const char *rl_library_version = "8.3 (gophper)";
const char *rl_readline_name = "other";
const char *rl_terminal_name;
char *rl_line_buffer;
int rl_point, rl_end, rl_mark;
int rl_done;
int rl_pending_input;
int rl_erase_empty_line;
char *rl_prompt;
rl_completion_func_t *rl_attempted_completion_function;
int rl_attempted_completion_over;
int rl_completion_append_character = ' ';
int rl_completion_suppress_append;
const char *rl_special_prefixes;

/* Memory. As in GNU readline, no caller could go on without it. */

static void *xrealloc(void *p, size_t size)
{
	p = realloc(p, size ? size : 1);
	if (p == NULL) {
		fputs("readline: out of memory\n", stderr);
		abort();
	}
	return p;
}

static char *xstrndup(const char *s, size_t len)
{
	char *copy = xrealloc(NULL, len + 1);
	memcpy(copy, s, len);
	copy[len] = '\0';
	return copy;
}

static char *xstrdup(const char *s)
{
	return xstrndup(s, strlen(s));
}

struct buffer {
	char *s; /* ends with a NUL, once it has anything */
	size_t len, cap;
};

static void buffer_add(struct buffer *b, const char *s, size_t len)
{
	if (b->len + len + 1 > b->cap) {
		b->cap = (b->len + len + 1) * 2;
		b->s = xrealloc(b->s, b->cap);
	}
	memcpy(b->s + b->len, s, len);
	b->len += len;
	b->s[b->len] = '\0';
}

/* History */

int history_base = 1;
int history_length;

static HIST_ENTRY **entries;
static int entries_cap;

/* An entry that was edited but not accepted, and what it was. Accepting it
 * brings the old text back, and the edits of others stay. */
struct edited {
	HIST_ENTRY *entry;
	char *before;
};

static struct edited *edits;
static int edit_count;

static void edits_forget(void)
{
	for (int i = 0; i < edit_count; i++) {
		free(edits[i].before);
	}
	free(edits);
	edits = NULL;
	edit_count = 0;
}

static const char *edit_before(const HIST_ENTRY *entry)
{
	for (int i = 0; i < edit_count; i++) {
		if (edits[i].entry == entry) {
			return edits[i].before;
		}
	}
	return NULL;
}

static void history_change(HIST_ENTRY *entry, const char *line)
{
	if (strcmp(entry->line, line) == 0) {
		return;
	}
	if (edit_before(entry) == NULL) {
		edits = xrealloc(edits, (size_t) (edit_count + 1) * sizeof(*edits));
		edits[edit_count++] = (struct edited){entry, entry->line};
	} else {
		free(entry->line);
	}
	entry->line = xstrdup(line);
}

void using_history(void)
{
}

void add_history(const char *line)
{
	if (history_length + 1 >= entries_cap) {
		entries_cap = entries_cap ? entries_cap * 2 : 64;
		entries = xrealloc(entries, (size_t) entries_cap * sizeof(HIST_ENTRY *));
	}
	HIST_ENTRY *e = xrealloc(NULL, sizeof(*e));
	*e = (HIST_ENTRY){.line = xstrdup(line)};
	entries[history_length++] = e;
	entries[history_length] = NULL;
}

void clear_history(void)
{
	edits_forget();
	for (int i = 0; i < history_length; i++) {
		free(entries[i]->line);
		free(entries[i]);
	}
	history_length = 0;
	if (entries != NULL) {
		entries[0] = NULL;
	}
}

HIST_ENTRY **history_list(void)
{
	return entries;
}

/* history_file returns a new string: file, or ~/.history. */
static char *history_file(const char *file)
{
	struct buffer path = {0};
	if (file == NULL) {
		const char *home = getenv("HOME");
		buffer_add(&path, home ? home : ".", home ? strlen(home) : 1);
		file = "/.history";
	}
	buffer_add(&path, file, strlen(file));
	return path.s;
}

int read_history(const char *file)
{
	char *path = history_file(file);
	int fd = open(path, O_RDONLY | O_CLOEXEC), err = errno;
	free(path);
	if (fd < 0) {
		return err;
	}
	struct buffer text = {0};
	char block[4096];
	ssize_t n;
	while ((n = read(fd, block, sizeof(block))) > 0 || (n < 0 && errno == EINTR)) {
		if (n > 0) {
			buffer_add(&text, block, (size_t) n);
		}
	}
	err = n < 0 ? errno : 0;
	close(fd);
	for (char *at = text.s; err == 0 && at != NULL && at < text.s + text.len;) {
		size_t len = strcspn(at, "\n");
		char *next = at + len + 1;
		if (len > 0 && at[len - 1] == '\r') {
			len--;
		}
		at[len] = '\0';
		if (len > 0) {
			add_history(at);
		}
		at = next;
	}
	free(text.s);
	return err;
}

static int history_save(const char *file, int from, int flags)
{
	struct buffer text = {0};
	for (int i = from; i < history_length; i++) {
		buffer_add(&text, entries[i]->line, strlen(entries[i]->line));
		buffer_add(&text, "\n", 1);
	}
	char *path = history_file(file);
	int fd = open(path, O_WRONLY | O_CREAT | O_CLOEXEC | flags, 0600), err = fd < 0 ? errno : 0;
	free(path);
	for (size_t done = 0; fd >= 0 && done < text.len;) {
		ssize_t n = write(fd, text.s + done, text.len - done);
		if (n < 0 && errno == EINTR) {
			continue;
		}
		if (n < 0) {
			err = errno;
			break;
		}
		done += (size_t) n;
	}
	free(text.s);
	if (fd >= 0 && close(fd) != 0 && err == 0) {
		err = errno;
	}
	return err;
}

int write_history(const char *file)
{
	return history_save(file, 0, O_TRUNC);
}

/* append_history makes the file if there is none. GNU readline fails then,
 * so that php -a would never save anything. */
int append_history(int count, const char *file)
{
	int from = count < 0 ? history_length : count > history_length ? 0 : history_length - count;
	return history_save(file, from, O_APPEND);
}

/* Characters */

/* utf8_len returns how many bytes the character at s has, and its code point.
 * It is 0 for bytes that are not UTF-8, and -1 if the character goes on after
 * the end. */
static int utf8_len(const char *s, size_t left, wchar_t *point)
{
	const unsigned char *u = (const unsigned char *) s;
	if (left == 0) {
		return 0;
	}
	if (u[0] < 0x80) {
		*point = u[0];
		return 1;
	}
	int len = u[0] >= 0xc2 && u[0] < 0xe0 ? 2 : u[0] >= 0xe0 && u[0] < 0xf0 ? 3 : u[0] >= 0xf0 && u[0] < 0xf5 ? 4 : 0;
	if (len == 0) {
		return 0;
	}
	uint32_t c = u[0] & (0x7f >> len);
	for (int i = 1; i < len; i++) {
		if ((size_t) i >= left) {
			return -1;
		}
		if ((u[i] & 0xc0) != 0x80) {
			return 0;
		}
		c = c << 6 | (u[i] & 0x3f);
		/* Too long a form, a surrogate, or too large. */
		if (i == 1 && ((len == 3 && (c < 0x20 || (c >= 0x360 && c < 0x380))) || (len == 4 && (c < 0x10 || c >= 0x110)))) {
			return 0;
		}
	}
	*point = (wchar_t) c;
	return len;
}

/* char_at returns the length of the character at s, 1 for a stray byte. */
static int char_at(const char *s, size_t left, wchar_t *point)
{
	int len = utf8_len(s, left, point);
	if (len <= 0) {
		*point = -1;
		return left > 0;
	}
	return len;
}

static bool combines(wchar_t c)
{
	return c >= 0x80 && wcwidth(c) == 0;
}

/* next_char returns where the character after the one at i starts. Combining
 * characters belong to the one before them. */
static int next_char(const char *s, int end, int i)
{
	wchar_t c;
	if (i >= end) {
		return end;
	}
	i += char_at(s + i, (size_t) (end - i), &c);
	while (i < end) {
		int len = char_at(s + i, (size_t) (end - i), &c);
		if (!combines(c)) {
			break;
		}
		i += len;
	}
	return i;
}

static int previous_char(const char *s, int end, int i)
{
	wchar_t c;
	while (i > 0) {
		int start = i - 1;
		for (int back = 1; back <= 4 && back <= i; back++) {
			if (utf8_len(s + i - back, (size_t) (end - i + back), &c) == back) {
				start = i - back;
				break;
			}
		}
		i = start;
		char_at(s + i, (size_t) (end - i), &c);
		if (!combines(c)) {
			break;
		}
	}
	return i;
}

static bool in_word(const char *s, int end, int i)
{
	wchar_t c;
	return i < end && char_at(s + i, (size_t) (end - i), &c) > 0 && c != (wchar_t) -1 && iswalnum((wint_t) c);
}

/* The terminal */

static struct {
	bool tty;  /* the input is a terminal */
	bool raw;  /* and it is in raw mode */
	bool ansi; /* the output takes ANSI sequences */
	int cols, rows;
	struct buffer out;
} term;

static void out(const char *s, size_t len)
{
	buffer_add(&term.out, s, len);
}

static void outs(const char *s)
{
	out(s, strlen(s));
}

__attribute__((format(printf, 1, 2))) static void outf(const char *format, ...)
{
	char text[128];
	va_list ap;
	va_start(ap, format);
	int n = vsnprintf(text, sizeof(text), format, ap);
	va_end(ap);
	out(text, n < 0 ? 0 : (size_t) n < sizeof(text) ? (size_t) n : sizeof(text) - 1);
}

static void flush(void)
{
	if (term.out.len > 0) {
		fwrite(term.out.s, 1, term.out.len, stdout);
		term.out.len = 0;
	}
	fflush(stdout);
}

static void ding(void)
{
	flush();
	fputc('\a', stderr);
	fflush(stderr);
}

/* term_measure returns whether the size has changed. */
static bool term_measure(void)
{
	int32_t size[2] = {0, 0};
	int cols = term.cols, rows = term.rows;
	if (host_tty_size(gophper_fd_resolve(1), size) != 0 && host_tty_size(gophper_fd_resolve(0), size) != 0) {
		size[0] = size[1] = 0;
	}
	const char *env;
	if (size[0] <= 0 && (env = getenv("COLUMNS")) != NULL) {
		size[0] = atoi(env);
	}
	if (size[1] <= 0 && (env = getenv("LINES")) != NULL) {
		size[1] = atoi(env);
	}
	term.cols = size[0] <= 0 ? 80 : size[0] < 4 ? 4 : size[0];
	term.rows = size[1] <= 0 ? 24 : size[1] < 2 ? 2 : size[1];
	return term.cols != cols || term.rows != rows;
}

static void term_raw(void)
{
	term.tty = host_tty_mode(gophper_fd_resolve(0), 1) == 0;
	term.raw = term.tty;
}

static void term_start(void)
{
	const char *name = getenv("TERM");
	int32_t size[2];
	term_raw();
	if (name != NULL && name[0] != '\0') {
		term.ansi = strcmp(name, "dumb") != 0;
	} else {
		/* A Windows console sets no TERM. */
		name = "dumb";
		term.ansi = term.tty && host_tty_size(gophper_fd_resolve(1), size) == 0;
	}
	static char *kept;
	if (kept == NULL || strcmp(kept, name) != 0) {
		free(kept);
		kept = xstrdup(name);
	}
	rl_terminal_name = kept;
	term_measure();
	if (term.raw && term.ansi) {
		outs("\033[?2004h"); /* bracketed paste */
	}
}

static void term_stop(void)
{
	if (term.raw) {
		if (term.ansi) {
			outs("\033[?2004l\r");
		}
		flush();
		/* It fails once the run is over. The host has restored it then. */
		host_tty_mode(gophper_fd_resolve(0), 0);
		term.raw = false;
	}
	flush();
}

/* The display
 *
 * A frame is what the prompt and the line look like: cells with their places,
 * the first row being 0. Drawing compares the new frame with the one on the
 * terminal, and writes from the first difference on. */

struct cell {
	int row, col;
	int width; /* 0: the end of a row, at a newline */
	size_t at, len; /* its bytes, in text */
};

struct frame {
	struct cell *cells;
	size_t count, cap;
	struct buffer text;
	size_t lead;          /* the length of what comes before the first cell */
	int prompt_cells;
	bool prompt_colored;  /* it has escape sequences */
	int row, col;         /* the end */
	int cursor_row, cursor_col;
	int margin;           /* the first column on the row, if the row scrolls */
};

static struct {
	struct frame shown, next;
	bool valid; /* the terminal shows the frame */
	int row, col; /* where the cursor is, in the frame */
	bool full;  /* it is after the last column, and has not wrapped yet */
	int top;    /* the first row of the frame on the terminal */
	int bottom; /* the row after the last one */
	bool late;  /* what was typed is not on the terminal yet */
	bool resized; /* the terminal has another size than the frame */
} screen;

static struct cell *frame_cell(struct frame *f, int width, const char *s, size_t len)
{
	if (term.ansi && f->col + width > term.cols) {
		f->row++;
		f->col = 0;
	}
	if (f->count == f->cap) {
		f->cap = f->cap ? f->cap * 2 : 256;
		f->cells = xrealloc(f->cells, f->cap * sizeof(*f->cells));
	}
	struct cell *c = &f->cells[f->count++];
	*c = (struct cell){f->row, f->col, width, f->text.len, len};
	buffer_add(&f->text, s, len);
	f->col += width;
	if (term.ansi && f->col >= term.cols) {
		f->row++;
		f->col = 0;
	}
	return c;
}

/* frame_extend adds bytes that take no room to the last cell. */
static void frame_extend(struct frame *f, const char *s, size_t len)
{
	if (f->count > 0) {
		f->cells[f->count - 1].len += len;
	} else {
		f->lead += len;
	}
	buffer_add(&f->text, s, len);
}

static void frame_char(struct frame *f, const char *s, int len, wchar_t c)
{
	char shown[8];
	int width = c == (wchar_t) -1 ? -1 : wcwidth(c);
	if (c == '\n' && term.ansi) {
		frame_cell(f, 0, "", 0);
		f->row++;
		f->col = 0;
	} else if (c == '\t') {
		do {
			frame_cell(f, 1, " ", 1);
		} while (f->col % 8 != 0);
	} else if ((c >= 0 && c < 32) || c == RUBOUT) {
		shown[0] = (char) (c ^ 64);
		frame_cell(f, 1, "^", 1);
		frame_cell(f, 1, shown, 1);
	} else if (width < 0 && !term.tty) {
		frame_cell(f, 1, s, (size_t) len); /* for the program that reads it */
	} else if (width < 0) {
		for (int i = 0; i < len; i++) {
			snprintf(shown, sizeof(shown), "\\%03o", (unsigned char) s[i]);
			for (int k = 0; k < 4; k++) {
				frame_cell(f, 1, shown + k, 1);
			}
		}
	} else if (width == 0 && f->count > 0 && f->cells[f->count - 1].width > 0) {
		frame_extend(f, s, (size_t) len);
	} else {
		if (width == 2 && term.ansi && f->col == term.cols - 1) {
			frame_cell(f, 1, " ", 1);
		}
		frame_cell(f, width ? width : 1, s, (size_t) len);
	}
}

/* escape_len returns the length of an escape sequence such as a color, or 0. */
static size_t escape_len(const char *s)
{
	if (s[0] != ESC || s[1] != '[') {
		return 0;
	}
	size_t i = 2 + strspn(s + 2, "0123456789;:?");
	return s[i] >= '@' && s[i] <= '~' ? i + 1 : 0;
}

/* frame_prompt adds the prompt. \001 and \002 enclose what takes no room.
 * Prompts for PHP often lack them, so escape sequences take none anyway. */
static void frame_prompt(struct frame *f, const char *prompt)
{
	bool hidden = false;
	for (size_t left = strlen(prompt), len; left > 0; prompt += len, left -= len) {
		wchar_t c;
		if (*prompt == '\001' || *prompt == '\002') {
			hidden = *prompt == '\001';
			len = 1;
		} else if (hidden || (len = escape_len(prompt)) > 0) {
			len = hidden ? 1 : len;
			frame_extend(f, prompt, len);
			f->prompt_colored = true;
		} else if (*prompt == '\t' && !term.tty) {
			len = 1;
			frame_cell(f, 8 - f->col % 8, prompt, len);
		} else if (*prompt != '\t' && ((*prompt > 0 && *prompt < 32) || *prompt == RUBOUT)) {
			len = 1; /* Only the line shows these as ^X. */
			frame_extend(f, prompt, len);
		} else {
			len = (size_t) char_at(prompt, left, &c);
			frame_char(f, prompt, (int) len, c);
		}
	}
	f->prompt_cells = (int) f->count;
}

static void frame_build(struct frame *f, const char *prompt, const char *line, int end, int cursor)
{
	int margin = f->margin;
	struct buffer text = f->text;
	text.len = 0;
	*f = (struct frame){.cells = f->cells, .cap = f->cap, .text = text, .margin = margin};
	frame_prompt(f, prompt);
	f->cursor_row = -1;
	for (int i = 0; i < end;) {
		wchar_t c;
		if (i >= cursor && f->cursor_row < 0) {
			f->cursor_row = f->row;
			f->cursor_col = f->col;
		}
		int len = char_at(line + i, (size_t) (end - i), &c);
		frame_char(f, line + i, len, c);
		i += len;
	}
	if (f->cursor_row < 0) {
		f->cursor_row = f->row;
		f->cursor_col = f->col;
	}
}

static void move_forward(int count)
{
	if (count <= 0) {
		return;
	}
	screen.col += count;
	if (term.tty && count > 1) {
		outf("\033[%dC", count);
		return;
	}
	while (count-- > 0) {
		outs("\033[C");
	}
}

/* move_to moves the cursor within the rows that are on the terminal. */
static void move_to(int row, int col)
{
	if (screen.full) {
		screen.full = false;
		if (row == screen.row + 1 && col == 0) {
			outs(" \r"); /* wraps */
			screen.row = row;
			screen.col = 0;
			return;
		}
		outs("\r");
		screen.col = 0;
	}
	if (row < screen.row) {
		outf("\033[%dA", screen.row - row);
	}
	for (int i = screen.row; i < row; i++) {
		outs("\n");
		screen.col = 0;
	}
	screen.row = row;
	if (col < screen.col) {
		if (col + 1 < screen.col - col) {
			outs("\r");
			screen.col = 0;
		}
		for (; screen.col > col; screen.col--) {
			outs("\b");
		}
	}
	move_forward(col - screen.col);
}

static void clear_right(void)
{
	outs("\033[K");
}

/* write_cell writes a cell where it belongs. */
static void write_cell(const struct frame *f, const struct cell *c)
{
	if (screen.full && c->width > 0 && c->row == screen.row + 1 && c->col == 0) {
		screen.full = false; /* The terminal wraps by itself. */
		screen.row++;
		screen.col = 0;
	} else if (screen.full || c->row != screen.row || c->col != screen.col) {
		move_to(c->row, c->col);
	}
	if (c->width == 0) {
		clear_right();
		outs("\n");
		screen.row++;
		screen.col = 0;
		return;
	}
	out(f->text.s + c->at, c->len);
	screen.col += c->width;
	screen.full = screen.col >= term.cols;
}

static bool same_cell(const struct frame *a, const struct frame *b, size_t i)
{
	const struct cell *x = &a->cells[i], *y = &b->cells[i];
	return x->row == y->row && x->col == y->col && x->width == y->width && x->len == y->len &&
		memcmp(a->text.s + x->at, b->text.s + y->at, x->len) == 0;
}

static bool same_prompt(const struct frame *a, const struct frame *b)
{
	if (a->prompt_cells != b->prompt_cells || a->lead != b->lead || (a->lead && memcmp(a->text.s, b->text.s, a->lead) != 0)) {
		return false;
	}
	for (int i = 0; i < a->prompt_cells; i++) {
		if (!same_cell(a, b, (size_t) i)) {
			return false;
		}
	}
	return true;
}

static void draw_rows(const struct frame *f, size_t first, int bottom)
{
	size_t i = first;
	if (i == 0 && f->lead > 0) {
		out(f->text.s, f->lead);
	}
	for (; i < f->count && f->cells[i].row < bottom; i++) {
		if (f->cells[i].width == 0 && f->cells[i].row == bottom - 1) {
			break; /* A newline would scroll the last row away. */
		}
		write_cell(f, &f->cells[i]);
	}
}

/* draw_window fills the terminal with the part of a long line that starts at
 * row top. */
static void draw_window(const struct frame *f, int top)
{
	size_t first = 0;
	while (first < f->count && f->cells[first].row < top) {
		first++;
	}
	outs("\033[H\033[2J");
	screen.row = top;
	screen.col = 0;
	screen.full = false;
	screen.top = top;
	screen.bottom = f->row + 1 < top + term.rows ? f->row + 1 : top + term.rows;
	draw_rows(f, first, screen.bottom);
	if (screen.bottom == f->row + 1) {
		move_to(f->row, f->col);
	}
}

static void draw_ansi(struct frame *f)
{
	struct frame *old = &screen.shown;
	int total = f->row + 1;
	bool whole = screen.valid && screen.bottom == old->row + 1; /* down to the end */
	if (screen.valid && total > term.rows && f->cursor_row < total - term.rows) {
		/* The cursor is so far up that the end is not on the terminal. */
		int top = screen.top;
		if (f->cursor_row < top) {
			top = f->cursor_row;
		} else if (f->cursor_row >= top + term.rows) {
			top = f->cursor_row - term.rows + 1;
		}
		bool same = old->count == f->count && top == screen.top && screen.bottom == top + term.rows;
		for (size_t i = 0; same && i < f->count; i++) {
			same = same_cell(old, f, i);
		}
		if (!same) {
			draw_window(f, top);
		}
		move_to(f->cursor_row, f->cursor_col);
		return;
	}
	if (screen.valid && (!whole || f->cursor_row < screen.top)) {
		draw_window(f, total > term.rows ? total - term.rows : 0);
		move_to(f->cursor_row, f->cursor_col);
		return;
	}

	size_t first = 0;
	if (screen.valid && (!f->prompt_colored || same_prompt(old, f))) {
		while (first < f->count && first < old->count && same_cell(old, f, first)) {
			first++;
		}
	}
	if (!screen.valid) {
		screen.row = screen.col = screen.top = 0;
		screen.full = false;
	}
	/* Rows above the terminal are gone. */
	while (first < f->count && f->cells[first].row < screen.top) {
		first++;
	}
	bool changed = !screen.valid || first < f->count || first < old->count;
	if (changed) {
		if (screen.valid && first < f->count) {
			move_to(f->cells[first].row, f->cells[first].col);
		}
		draw_rows(f, first, INT_MAX);
		move_to(f->row, f->col);
		if (screen.valid && old->row > f->row) {
			outs("\033[J");
		} else if (screen.valid && old->row == f->row && old->col > f->col) {
			clear_right();
		}
	}
	screen.bottom = total;
	if (total - term.rows > screen.top) {
		screen.top = total - term.rows; /* The terminal has scrolled. */
	}
	if (f->cursor_row < screen.top) {
		draw_window(f, f->cursor_row);
	}
	move_to(f->cursor_row, f->cursor_col);
}

/* draw_dumb keeps the line on one row, and scrolls it. "<" and ">" stand for
 * what is to the left and to the right. */
static void draw_dumb(struct frame *f)
{
	/* The last column stays free, as such a terminal may wrap there. */
	int width = term.cols - 1, step = 2 * width / 3;
	if (f->col < width) {
		f->margin = 0;
	} else if (f->cursor_col - f->margin >= width - (f->margin ? 1 : 0)) {
		f->margin = f->cursor_col - step;
	} else if (f->cursor_col <= f->margin) {
		f->margin = f->cursor_col > 0 ? (f->cursor_col - 1) / step * step : 0;
	}
	bool more = f->col - f->margin >= width + (f->margin ? 0 : 1);
	static struct buffer row, old;
	static int old_width;
	/* The bytes of each column. A wide character has them in its first. */
	static int *starts;
	static int starts_cap;
	if (starts_cap < width + 2) {
		starts_cap = width + 2;
		starts = xrealloc(starts, (size_t) starts_cap * sizeof(*starts));
	}
	row.len = 0;
	int col = 0;
	for (size_t i = 0; i < f->count; i++) {
		const struct cell *c = &f->cells[i];
		int at = c->col - f->margin;
		if (at < 0 || at + c->width > width) {
			continue;
		}
		while (col < at) {
			starts[col++] = (int) row.len;
			buffer_add(&row, " ", 1);
		}
		starts[col++] = (int) row.len;
		if ((at == 0 && f->margin > 0) || (more && at + c->width == width)) {
			buffer_add(&row, at == 0 ? "<" : ">", 1);
			if (c->width == 2) {
				starts[col++] = (int) row.len;
				buffer_add(&row, " ", 1);
			}
			continue;
		}
		buffer_add(&row, f->text.s + c->at, c->len);
		while (col < at + c->width) {
			starts[col++] = (int) row.len;
		}
	}
	starts[col] = (int) row.len;

	int same = 0;
	if (screen.valid) {
		while (same < col && same < old_width && (size_t) starts[same + 1] <= old.len &&
			memcmp(row.s, old.s, (size_t) starts[same + 1]) == 0) {
			same++;
		}
	} else {
		screen.col = 0;
		old_width = 0;
	}
	int target = f->cursor_col - f->margin;
	bool changed = same < col || same < old_width;
	int from = changed ? same : target;
	if (from < screen.col) {
		if (from + 1 < screen.col - from || changed != (from == same)) {
			outs("\r");
			screen.col = 0;
		}
		for (; screen.col > from; screen.col--) {
			outs("\b");
		}
	}
	if (from > screen.col) {
		out(row.s + starts[screen.col], (size_t) (starts[from] - starts[screen.col]));
		screen.col = from;
	}
	if (changed) {
		out(row.s + starts[from], row.len - (size_t) starts[from]);
		screen.col = col;
		for (; screen.col < old_width; screen.col++) {
			outs(" ");
		}
		if (target + 1 < screen.col - target && target < 1) {
			outs("\r");
			screen.col = 0;
		}
		for (; screen.col > target; screen.col--) {
			outs("\b");
		}
		out(row.s + starts[screen.col], (size_t) (starts[target] - starts[screen.col]));
		screen.col = target;
	}
	old.len = 0;
	buffer_add(&old, row.s ? row.s : "", row.len);
	old_width = col;
	screen.row = screen.top = 0;
	screen.bottom = 1;
}

/* The editor */

enum mode {
	NORMAL,
	META,        /* after ESC */
	SEQUENCE,    /* after ESC [ or ESC O */
	CONTROL_X,
	QUOTED,      /* after Ctrl-V */
	SEEK,        /* after Ctrl-], a character to go to */
	SEARCH,      /* Ctrl-R */
	PASTE,
	ASK,         /* "Display all ... possibilities?" */
	MORE,        /* "--More--" */
};

/* What the last command was, for those that go on with it. */
enum last { OTHER, KILL, YANK, YANK_ARGUMENT, COMPLETE, PREFIX };

/* The line before a change. */
struct snapshot {
	char *line;
	int point;
	int from, to; /* for an insertion: where it is now. to is 0 for others */
};

/* The snapshots of a line that the user has left for another one. */
struct undo_list {
	const HIST_ENTRY *entry; /* NULL: the new line */
	struct snapshot *undo;
	int count;
};

static struct {
	bool active;
	bool eof;
	enum mode mode;
	enum last last, now;
	bool drawn; /* the first prompt was drawn */

	int at;      /* the entry that is edited. history_length: the new line */
	char *draft; /* the new line, while another is edited */

	struct snapshot *undo;
	int undo_count;
	struct undo_list *undo_lists;
	int undo_list_count;

	char partial[4]; /* a character whose bytes have not all come */
	int partial_len;
	char sequence[32];
	size_t sequence_len;
	struct buffer paste;
	bool overwrite;

	bool has_count, negative;
	bool counting; /* the last key was a digit of it */
	int count; /* -1: no digits yet */

	int seek_direction;
	int argument_entry; /* for Alt-. */
	int prefix; /* how much of the line PgUp searches for */

	/* Searching */
	int direction;
	bool failed;
	struct buffer pattern;
	int found_at; /* where the match is, in the current entry */
	int search_entry, search_point;
	char *search_line;

	/* The list of completions */
	char **matches;
	int match_count, match_row, match_width;
	bool match_files;
	int rows_left;
} ed;

static int next_entry = -1; /* for Ctrl-O */
static char *last_pattern;

static struct {
	char *slots[10];
	int count, at; /* at: the one that was yanked */
	int yank_start;
} ring;

static rl_vcpfunc_t *callback;
static char *callback_prompt;

static void feed(int c);
static void redraw(void);

int rl_extend_line_buffer(int len)
{
	static int cap;
	if (len < 0) {
		return cap;
	}
	if (rl_line_buffer == NULL || len >= cap) {
		if (len > INT_MAX / 2 - 64) {
			xrealloc(NULL, SIZE_MAX / 2); /* reports it */
		}
		cap = len * 2 + 64;
		bool first = rl_line_buffer == NULL;
		rl_line_buffer = xrealloc(rl_line_buffer, (size_t) cap);
		if (first) {
			rl_line_buffer[0] = '\0';
		}
	}
	return cap;
}

/* sane puts the public variables in order. PHP code can change them. */
static void sane(void)
{
	rl_extend_line_buffer(rl_end > 0 ? rl_end : 0);
	/* A NUL would end the line. Look for one only if the length is news: a
	 * long line would take long otherwise. */
	static int known_end;
	if (rl_end != known_end + 1 && rl_end != known_end) {
		rl_end = (int) strnlen(rl_line_buffer, (size_t) (rl_end > 0 ? rl_end : 0));
	}
	known_end = rl_end;
	rl_line_buffer[rl_end] = '\0';
	rl_point = rl_point < 0 ? 0 : rl_point > rl_end ? rl_end : rl_point;
	rl_mark = rl_mark < 0 ? 0 : rl_mark > rl_end ? rl_end : rl_mark;
	if (ed.at > history_length || ed.at < 0) {
		ed.at = history_length;
	}
}

static void line_set(const char *text, int point)
{
	size_t len = strlen(text);
	if (len > INT_MAX / 4) {
		len = INT_MAX / 4;
	}
	rl_extend_line_buffer((int) len);
	memmove(rl_line_buffer, text, len);
	rl_line_buffer[len] = '\0';
	rl_end = (int) len;
	rl_point = point < 0 || point > rl_end ? rl_end : point;
}

/* Undo */

static void undo_free(struct snapshot *undo, int count)
{
	while (count > 0) {
		free(undo[--count].line);
	}
	free(undo);
}

static void undo_forget(void)
{
	undo_free(ed.undo, ed.undo_count);
	ed.undo = NULL;
	ed.undo_count = 0;
}

static void undo_forget_all(void)
{
	undo_forget();
	while (ed.undo_list_count > 0) {
		struct undo_list *list = &ed.undo_lists[--ed.undo_list_count];
		undo_free(list->undo, list->count);
	}
}

static const HIST_ENTRY *undo_key(void)
{
	return ed.at < history_length ? entries[ed.at] : NULL;
}

/* undo_leave puts the snapshots of the current line away, and undo_enter gets
 * those of the line that is current then. */
static void undo_leave(void)
{
	if (ed.undo_count == 0) {
		return;
	}
	ed.undo_lists = xrealloc(ed.undo_lists, (size_t) (ed.undo_list_count + 1) * sizeof(*ed.undo_lists));
	ed.undo_lists[ed.undo_list_count++] = (struct undo_list){undo_key(), ed.undo, ed.undo_count};
	ed.undo = NULL;
	ed.undo_count = 0;
}

static void undo_enter(void)
{
	for (int i = 0; i < ed.undo_list_count; i++) {
		if (ed.undo_lists[i].entry == undo_key()) {
			ed.undo = ed.undo_lists[i].undo;
			ed.undo_count = ed.undo_lists[i].count;
			ed.undo_lists[i] = ed.undo_lists[--ed.undo_list_count];
			return;
		}
	}
}

static void undo_save(void)
{
	enum { UNDO_LIMIT = 500 };
	if (ed.undo_count == UNDO_LIMIT) {
		free(ed.undo[0].line);
		memmove(ed.undo, ed.undo + 1, (UNDO_LIMIT - 1) * sizeof(*ed.undo));
		ed.undo_count--;
	}
	ed.undo = xrealloc(ed.undo, (size_t) (ed.undo_count + 1) * sizeof(*ed.undo));
	ed.undo[ed.undo_count++] = (struct snapshot){.line = xstrndup(rl_line_buffer, (size_t) rl_end), .point = rl_point};
}

static void undo_back(void)
{
	while (ed.undo_count > 0) {
		struct snapshot s = ed.undo[--ed.undo_count];
		bool changed = strcmp(s.line, rl_line_buffer) != 0;
		if (changed) {
			line_set(s.line, s.point);
		}
		free(s.line);
		if (changed) {
			return;
		}
	}
	ding();
}

/* Changes to the line */

static void insert(const char *text, int len)
{
	if (len > INT_MAX / 4 - rl_end) {
		ding();
		return;
	}
	rl_extend_line_buffer(rl_end + len);
	memmove(rl_line_buffer + rl_point + len, rl_line_buffer + rl_point, (size_t) (rl_end - rl_point + 1));
	memcpy(rl_line_buffer + rl_point, text, (size_t) len);
	rl_end += len;
	rl_point += len;
}

static void cut(int from, int to)
{
	memmove(rl_line_buffer + from, rl_line_buffer + to, (size_t) (rl_end - to + 1));
	rl_end -= to - from;
	rl_point = rl_point >= to ? rl_point - (to - from) : rl_point > from ? from : rl_point;
	rl_mark = rl_mark > rl_end ? rl_end : rl_mark;
}

/* kill cuts text and keeps it for Ctrl-Y. Kills in a row are one text. */
static void kill_text(int from, int to, bool before)
{
	ed.now = KILL;
	if (from == to) {
		return;
	}
	if (ed.last != KILL) {
		undo_save();
	}
	struct buffer text = {0};
	char *joined = ed.last == KILL && ring.count > 0 ? ring.slots[ring.count - 1] : NULL;
	if (joined != NULL && !before) {
		buffer_add(&text, joined, strlen(joined));
	}
	buffer_add(&text, rl_line_buffer + from, (size_t) (to - from));
	if (joined != NULL && before) {
		buffer_add(&text, joined, strlen(joined));
	}
	enum { SLOTS = sizeof(ring.slots) / sizeof(ring.slots[0]) };
	if (joined != NULL) {
		free(joined);
	} else if (ring.count == SLOTS) {
		free(ring.slots[0]);
		memmove(ring.slots, ring.slots + 1, (SLOTS - 1) * sizeof(ring.slots[0]));
	} else {
		ring.count++;
	}
	ring.slots[ring.count - 1] = text.s;
	ring.at = ring.count - 1;
	cut(from, to);
}

static int word_forward(int i)
{
	while (i < rl_end && !in_word(rl_line_buffer, rl_end, i)) {
		i = next_char(rl_line_buffer, rl_end, i);
	}
	while (i < rl_end && in_word(rl_line_buffer, rl_end, i)) {
		i = next_char(rl_line_buffer, rl_end, i);
	}
	return i;
}

static int word_backward(int i)
{
	int before;
	while (i > 0 && !in_word(rl_line_buffer, rl_end, before = previous_char(rl_line_buffer, rl_end, i))) {
		i = before;
	}
	while (i > 0 && in_word(rl_line_buffer, rl_end, before = previous_char(rl_line_buffer, rl_end, i))) {
		i = before;
	}
	return i;
}

/* moved returns where count steps lead, back if count is negative. */
static int moved(int count, bool words)
{
	int i = rl_point;
	for (; count > 0 && i < rl_end; count--) {
		i = words ? word_forward(i) : next_char(rl_line_buffer, rl_end, i);
	}
	for (; count < 0 && i > 0; count++) {
		i = words ? word_backward(i) : previous_char(rl_line_buffer, rl_end, i);
	}
	return i;
}

static void go(int to, bool ring_bell)
{
	if (to == rl_point && ring_bell) {
		ding();
	}
	rl_point = to;
}

static void kill_to(int to)
{
	kill_text(to < rl_point ? to : rl_point, to < rl_point ? rl_point : to, to < rl_point);
	rl_mark = rl_point;
}

static void delete_chars(int count)
{
	int to = moved(count, false);
	if (to == rl_point) {
		ding();
	} else if (ed.has_count) {
		kill_to(to);
	} else {
		undo_save();
		cut(to < rl_point ? to : rl_point, to < rl_point ? rl_point : to);
	}
}

/* insert_undoable inserts text that is undone at once. */
static void insert_undoable(const char *text, int len)
{
	undo_save();
	int from = rl_point;
	insert(text, len);
	ed.undo[ed.undo_count - 1].from = from;
	ed.undo[ed.undo_count - 1].to = rl_point;
}

/* rub_out deletes before the cursor. In overwrite mode, blanks take the place
 * of what goes. */
static void rub_out(int count)
{
	int end = rl_point;
	if (!ed.overwrite || rl_point == rl_end || rl_point == 0) {
		delete_chars(-count);
		return;
	}
	int width = 0, from = moved(-count, false);
	for (int i = from; i < end;) {
		wchar_t c;
		i += char_at(rl_line_buffer + i, (size_t) (rl_end - i), &c);
		width += c == (wchar_t) -1 ? 4 : c < 32 || c == RUBOUT ? 2 : wcwidth(c) > 0 ? wcwidth(c) : 0;
	}
	delete_chars(-count);
	for (int i = 0; i < width; i++) {
		insert(" ", 1);
	}
	rl_point = from;
}

/* type inserts a character that was typed. Up to 20 bytes typed in a row are
 * undone at once. Input that is no terminal has no such limit, since a very
 * long line would leave many copies of itself. */
static void type(const char *s, int len, int count, bool overwrite)
{
	if (count <= 0) {
		return;
	}
	if (count > INT_MAX / 8 / len) {
		ding();
		return;
	}
	struct snapshot *last = ed.undo_count > 0 ? &ed.undo[ed.undo_count - 1] : NULL;
	if (overwrite || last == NULL || last->to == 0 || last->to != rl_point || (last->to - last->from >= 20 && term.tty)) {
		undo_save();
		last = &ed.undo[ed.undo_count - 1];
		last->from = rl_point;
	}
	if (overwrite) {
		cut(rl_point, moved(count, false));
	}
	if (count == 1) {
		insert(s, len);
	} else {
		struct buffer text = {0};
		for (int i = 0; i < count; i++) {
			buffer_add(&text, s, (size_t) len);
		}
		insert(text.s, (int) text.len);
		free(text.s);
	}
	if (!overwrite) {
		last->to = rl_point;
	}
}

static void change_case(int count, char how)
{
	int to = moved(count, true), from = rl_point;
	if (to < from) {
		int swap = from;
		from = to;
		to = swap;
	}
	undo_save();
	struct buffer text = {0};
	bool inside = false;
	for (int i = from; i < to;) {
		wchar_t c;
		int len = char_at(rl_line_buffer + i, (size_t) (to - i), &c);
		bool upper = how == 'u' || (how == 'c' && !inside);
		inside = in_word(rl_line_buffer, rl_end, i);
		wint_t changed = c == (wchar_t) -1 ? (wint_t) c : upper ? towupper((wint_t) c) : towlower((wint_t) c);
		char bytes[8];
		if (c < 0x80 && changed < 0x80 && c >= 0) {
			bytes[0] = (char) changed;
			buffer_add(&text, bytes, 1);
		} else if (changed != (wint_t) c && changed < 0x10000 && changed >= 0x80) {
			int n = 0;
			if (changed >= 0x800) {
				bytes[n++] = (char) (0xe0 | changed >> 12);
				bytes[n++] = (char) (0x80 | (changed >> 6 & 0x3f));
			} else {
				bytes[n++] = (char) (0xc0 | changed >> 6);
			}
			bytes[n++] = (char) (0x80 | (changed & 0x3f));
			buffer_add(&text, bytes, (size_t) n);
		} else {
			buffer_add(&text, rl_line_buffer + i, (size_t) len);
		}
		i += len;
	}
	int point = rl_point;
	cut(from, to);
	rl_point = from;
	insert(text.s ? text.s : "", (int) text.len);
	if (count < 0) {
		rl_point = point < rl_end ? point : rl_end;
	}
	free(text.s);
}

/* swap exchanges the text from a to b with that from c to d. */
static void swap(int a, int b, int c, int d)
{
	undo_save();
	struct buffer text = {0};
	buffer_add(&text, rl_line_buffer + c, (size_t) (d - c));
	buffer_add(&text, rl_line_buffer + b, (size_t) (c - b));
	buffer_add(&text, rl_line_buffer + a, (size_t) (b - a));
	memcpy(rl_line_buffer + a, text.s, text.len);
	free(text.s);
	rl_point = d;
}

static void transpose_chars(void)
{
	int middle = rl_point;
	if (middle == rl_end) {
		middle = previous_char(rl_line_buffer, rl_end, middle);
	}
	int first = previous_char(rl_line_buffer, rl_end, middle);
	if (middle == 0 || first == middle) {
		ding();
		return;
	}
	swap(first, middle, middle, next_char(rl_line_buffer, rl_end, middle));
}

static void transpose_words(void)
{
	int d = word_forward(rl_point);
	int c = word_backward(d);
	int a = word_backward(c);
	int b = word_forward(a);
	if (a == c || b > c) {
		ding();
		return;
	}
	swap(a, b, c, d);
}

/* Moving through the history */

/* entry_leave keeps the edits of the current line. */
static void entry_leave(void)
{
	if (ed.at == history_length) {
		free(ed.draft);
		ed.draft = xstrndup(rl_line_buffer, (size_t) rl_end);
	} else {
		history_change(entries[ed.at], rl_line_buffer);
	}
}

static const char *entry_text(int i)
{
	return i < history_length ? entries[i]->line : ed.draft ? ed.draft : "";
}

static void entry_enter(int i, int point)
{
	undo_leave();
	ed.at = i;
	line_set(entry_text(i), point);
	undo_enter();
}

static void entry_go(int to)
{
	int target = to < 0 ? 0 : to > history_length ? history_length : to;
	if (target == ed.at) {
		ding();
		return;
	}
	entry_leave();
	entry_enter(target, -1);
}

static void line_revert(void)
{
	if (ed.undo_count > 0) {
		line_set(ed.undo[0].line, ed.undo[0].point);
		undo_forget();
	}
}

/* prefix_search goes to the next entry that starts as the text before the
 * cursor does. */
static void prefix_search(int direction)
{
	if (ed.last != PREFIX) {
		ed.prefix = rl_point;
	}
	size_t len = (size_t) ed.prefix;
	ed.now = PREFIX;
	if (len == 0) {
		entry_go(ed.at + direction);
		return;
	}
	for (int i = ed.at + direction; i >= 0 && i < history_length; i += direction) {
		const char *line = entry_text(i);
		if (strncmp(line, rl_line_buffer, len) == 0 && strcmp(line, rl_line_buffer) != 0) {
			entry_leave();
			entry_enter(i, (int) len);
			return;
		}
	}
	ding();
}

/* last_argument finds the last word of a line, as a shell would. */
static void last_argument(const char *line, int *start, int *len)
{
	static const char operators[] = ";&|()<>";
	const char *s = line;
	*start = *len = 0;
	while (*(s += strspn(s, " \t\n")) != '\0') {
		const char *from = s;
		if (strchr(operators, *s) != NULL) {
			s++;
			if (*s != '\0' && s[0] == s[-1]) {
				s++;
			}
		} else {
			char quote = '\0';
			for (; *s != '\0'; s++) {
				if (*s == '\\' && s[1] != '\0' && quote != '\'') {
					s++;
				} else if (quote != '\0') {
					quote = *s == quote ? '\0' : quote;
				} else if (*s == '"' || *s == '\'' || *s == '`') {
					quote = *s;
				} else if (strchr(" \t\n", *s) != NULL || strchr(operators, *s) != NULL) {
					break;
				}
			}
		}
		*start = (int) (from - line);
		*len = (int) (s - from);
	}
}

static void yank_argument(void)
{
	int entry = history_length;
	if (ed.last == YANK_ARGUMENT) {
		entry = ed.argument_entry;
	} else if (ed.at < history_length) {
		entry = ed.at;
	}
	if (history_length == 0 || (entry == 0 && ed.last != YANK_ARGUMENT)) {
		ding();
		return;
	}
	if (entry > 0) {
		entry--;
	}
	int start, len;
	const char *line = entry_text(entry);
	last_argument(line, &start, &len);
	char *word = xstrndup(line + start, (size_t) len);
	if (ed.last == YANK_ARGUMENT) {
		undo_back();
	}
	ed.now = YANK_ARGUMENT;
	ed.argument_entry = entry;
	insert_undoable(word, len);
	free(word);
}

static void yank(void)
{
	if (ring.count == 0) {
		ding();
		return;
	}
	ed.now = YANK;
	ring.yank_start = rl_point;
	insert_undoable(ring.slots[ring.at], (int) strlen(ring.slots[ring.at]));
	rl_mark = ring.yank_start;
}

static void yank_pop(void)
{
	if (ed.last != YANK || ring.count == 0) {
		ding();
		return;
	}
	undo_back();
	ring.at = ring.at > 0 ? ring.at - 1 : ring.count - 1;
	yank();
}

/* Searching */

/* search_find looks for the pattern, starting at a place in the current
 * entry. again skips entries that are the same as that one. */
static void search_find(int at, bool again)
{
	const char *pattern = ed.pattern.s;
	int len = (int) ed.pattern.len;
	char *shown = again ? xstrndup(rl_line_buffer, (size_t) rl_end) : NULL;
	int entry = ed.at;
	bool ok = false;
	for (; entry >= 0 && entry <= history_length; entry += ed.direction) {
		const char *line = entry == ed.search_entry ? ed.search_line : entry_text(entry);
		int size = (int) strlen(line);
		if (entry != ed.at) {
			at = ed.direction < 0 ? size - len : 0;
			if (shown != NULL && strcmp(line, shown) == 0) {
				continue;
			}
		}
		if (ed.direction < 0 && at > size - len) {
			at = size - len;
		}
		for (; at >= 0 && at + len <= size; at += ed.direction) {
			if (memcmp(line + at, pattern, (size_t) len) == 0) {
				ok = true;
				break;
			}
		}
		if (ok) {
			break;
		}
	}
	free(shown);
	ed.failed = !ok;
	if (ok) {
		ed.at = entry;
		ed.found_at = at;
		line_set(entry == ed.search_entry ? ed.search_line : entry_text(entry), at);
	} else {
		ding();
	}
}

static void search_start(int direction)
{
	entry_leave();
	ed.mode = SEARCH;
	ed.direction = direction;
	ed.failed = false;
	ed.pattern.len = 0;
	buffer_add(&ed.pattern, "", 0);
	ed.search_entry = ed.at;
	ed.search_point = rl_point;
	free(ed.search_line);
	ed.search_line = xstrndup(rl_line_buffer, (size_t) rl_end);
	ed.found_at = rl_point;
}

static void search_end(bool keep)
{
	ed.mode = NORMAL;
	if (ed.pattern.len > 0) {
		free(last_pattern);
		last_pattern = xstrdup(ed.pattern.s);
	}
	if (!keep) {
		ed.at = ed.search_entry;
		line_set(ed.search_line, ed.search_point);
	} else {
		if (ed.at != ed.search_entry) {
			int at = ed.at;
			ed.at = ed.search_entry;
			undo_leave();
			ed.at = at;
			undo_enter();
		}
	}
}

/* search_feed returns false for a key that ends the search and does what it
 * always does. */
static bool search_feed(int c)
{
	switch (c) {
	case CTRL('R'):
	case CTRL('S'):
		ed.direction = c == CTRL('R') ? -1 : 1;
		if (ed.pattern.len > 0) {
			search_find(ed.found_at + ed.direction, true);
		} else if (last_pattern != NULL) {
			buffer_add(&ed.pattern, last_pattern, strlen(last_pattern));
			search_find(ed.found_at, false);
		} else {
			ding();
		}
		return true;
	case CTRL('H'):
	case RUBOUT:
		if (ed.pattern.len == 0) {
			ding();
			return true;
		}
		while (((unsigned char) ed.pattern.s[--ed.pattern.len] & 0xc0) == 0x80 && ed.pattern.len > 0) {
		}
		ed.pattern.s[ed.pattern.len] = '\0';
		ed.failed = false;
		if (ed.pattern.len > 0) {
			search_find(ed.found_at, false);
		}
		return true;
	case CTRL('G'):
		search_end(false);
		ding();
		return true;
	case CTRL('J'):
		search_end(true);
		return true;
	case ESC:
		/* An arrow key starts with it, so it goes on. */
		search_end(true);
		return false;
	}
	if (c < 32) {
		search_end(true);
		return false;
	}
	return true;
}

static void search_type(const char *s, int len)
{
	buffer_add(&ed.pattern, s, (size_t) len);
	search_find(ed.found_at, false);
}

/* Completion */

char **rl_completion_matches(const char *text, rl_compentry_func_t *entry)
{
	char **list = xrealloc(NULL, 2 * sizeof(*list));
	size_t count = 0, cap = 2;
	char *match;
	for (int state = 0; (match = entry(text, state)) != NULL; state = 1) {
		if (count + 3 > cap) {
			cap *= 2;
			list = xrealloc(list, cap * sizeof(*list));
		}
		list[++count] = match;
		list[count + 1] = NULL;
	}
	if (count == 0) {
		free(list);
		return NULL;
	}
	if (count == 1) {
		list[0] = list[1];
		list[1] = NULL;
		return list;
	}
	/* The first is what all have in common. */
	size_t common = strlen(list[1]);
	for (size_t i = 2; i <= count; i++) {
		size_t k = 0;
		while (k < common && list[i][k] == list[1][k]) {
			k++;
		}
		common = k;
	}
	while (common > 0 && ((unsigned char) list[1][common] & 0xc0) == 0x80) {
		common--;
	}
	list[0] = xstrndup(list[1], common);
	return list;
}

char *rl_filename_completion_function(const char *text, int state)
{
	static DIR *dir;
	static struct buffer prefix; /* the directory as typed, with the slash */
	static char *name;
	if (state == 0) {
		const char *slash = strrchr(text, '/');
		prefix.len = 0;
		buffer_add(&prefix, text, slash ? (size_t) (slash - text) + 1 : 0);
		free(name);
		name = xstrdup(slash ? slash + 1 : text);
		if (dir != NULL) {
			closedir(dir);
		}
		dir = opendir(prefix.len ? prefix.s : ".");
	}
	struct dirent *e;
	while (dir != NULL && (e = readdir(dir)) != NULL) {
		if (strncmp(e->d_name, name, strlen(name)) != 0 ||
			(name[0] == '\0' && (strcmp(e->d_name, ".") == 0 || strcmp(e->d_name, "..") == 0))) {
			continue;
		}
		struct buffer path = {0};
		buffer_add(&path, prefix.s, prefix.len);
		buffer_add(&path, e->d_name, strlen(e->d_name));
		return path.s;
	}
	if (dir != NULL) {
		closedir(dir);
		dir = NULL;
	}
	return NULL;
}

static void matches_free(char **matches)
{
	for (char **m = matches; m != NULL && *m != NULL; m++) {
		free(*m);
	}
	free(matches);
}

static int match_order(const void *a, const void *b)
{
	int order = strcoll(*(char *const *) a, *(char *const *) b);
	return order ? order : strcmp(*(char *const *) a, *(char *const *) b);
}

/* match_show returns the part of a match that the list shows. */
static const char *match_show(const char *match)
{
	const char *slash = ed.match_files ? strrchr(match, '/') : NULL;
	return slash != NULL ? slash + 1 : match;
}

/* match_put writes a match, if asked to, and returns its width. */
static int match_put(const char *match, bool write)
{
	int width = 0;
	for (size_t left = strlen(match), len; left > 0; match += len, left -= len) {
		wchar_t c;
		len = (size_t) char_at(match, left, &c);
		int w = c == (wchar_t) -1 ? -1 : wcwidth(c);
		if (w < 0) {
			for (size_t i = 0; i < len; i++) {
				unsigned char byte = (unsigned char) match[i];
				char text[8];
				int n = byte < 32 || byte == RUBOUT ? snprintf(text, sizeof(text), "^%c", byte ^ 64) :
					snprintf(text, sizeof(text), "\\%03o", byte);
				width += n;
				if (write) {
					out(text, (size_t) n);
				}
			}
			continue;
		}
		width += w;
		if (write) {
			out(match, len);
		}
	}
	return width;
}

/* screen_leave moves below the line, to write something there. */
static void screen_leave(void)
{
	if (screen.late || !screen.valid || ed.has_count) {
		ed.has_count = false;
		redraw();
	}
	if (term.ansi && screen.bottom < screen.shown.row + 1) {
		screen.valid = true;
		draw_window(&screen.shown, screen.shown.row + 1 - term.rows);
	}
	if (term.ansi) {
		move_to(screen.shown.row, screen.shown.col);
	}
	outs("\n");
	screen.valid = false;
}

static void list_end(void)
{
	matches_free(ed.matches);
	ed.matches = NULL;
	ed.mode = NORMAL;
	ed.drawn = false; /* All of the prompt comes back. */
	screen.valid = false;
}

/* list_rows writes rows of the list until the terminal is full. */
static void list_rows(void)
{
	int limit = term.cols / ed.match_width;
	if (limit > 1 && limit * ed.match_width == term.cols) {
		limit--;
	}
	if (limit < 1) {
		limit = 1;
	}
	int rows = (ed.match_count + limit - 1) / limit;
	while (ed.match_row < rows) {
		if (ed.rows_left == 0) {
			outs("--More--");
			ed.mode = MORE;
			return;
		}
		for (int k = 0; k < limit; k++) {
			int i = ed.match_row + k * rows;
			if (i >= ed.match_count) {
				break;
			}
			int width = match_put(match_show(ed.matches[i + 1]), true);
			for (; k + 1 < limit && width < ed.match_width; width++) {
				outs(" ");
			}
		}
		outs("\n");
		ed.match_row++;
		ed.rows_left--;
	}
	list_end();
}

static void list_start(void)
{
	ed.match_row = 0;
	ed.rows_left = term.rows - 1;
	list_rows();
}

/* list_matches takes over matches. */
static void list_matches(char **matches, int count)
{
	matches_free(ed.matches);
	ed.matches = matches;
	ed.match_count = count;
	ed.match_width = 0;
	for (int i = 1; i <= count; i++) {
		int width = match_put(match_show(matches[i]), false);
		ed.match_width = width > ed.match_width ? width : ed.match_width;
	}
	ed.match_width += 2;
	screen_leave();
	if (count >= 100) {
		outf("Display all %d possibilities? (y or n)", count);
		ed.mode = ASK;
		return;
	}
	list_start();
}

/* directory_slash returns whether a completed name gets a slash. A link to a
 * directory only does if it was complete before. */
static bool directory_slash(const char *path, bool changed)
{
	struct stat st;
	return changed ? lstat(path, &st) == 0 && S_ISDIR(st.st_mode) : stat(path, &st) == 0 && S_ISDIR(st.st_mode);
}

/* directory_link returns whether path is a link to a directory. */
static bool directory_link(const char *path)
{
	struct stat st;
	return lstat(path, &st) == 0 && S_ISLNK(st.st_mode) && stat(path, &st) == 0 && S_ISDIR(st.st_mode);
}

/* complete_line completes the word before the cursor. how is TAB, '?' to
 * list the matches, or '*' to insert all of them. */
static void complete_line(char how)
{
	static const char breaks[] = " \t\n\"\\'`@$><=;|&{(";
	int end = rl_point, start = end;
	while (start > 0 && strchr(breaks, rl_line_buffer[start - 1]) == NULL) {
		start--;
	}
	if (start > 0 && rl_special_prefixes != NULL && strchr(rl_special_prefixes, rl_line_buffer[start - 1]) != NULL) {
		start--;
	}
	bool again = how == '\t' && ed.last == COMPLETE;
	char *text = xstrndup(rl_line_buffer + start, (size_t) (end - start));

	rl_attempted_completion_over = 0;
	rl_completion_append_character = ' ';
	rl_completion_suppress_append = 0;
	ed.match_files = false;
	char **matches = NULL;
	if (rl_attempted_completion_function != NULL) {
		matches = rl_attempted_completion_function(text, start, end);
	}
	if (matches == NULL && (rl_attempted_completion_function == NULL || !rl_attempted_completion_over)) {
		ed.match_files = true;
		matches = rl_completion_matches(text, rl_filename_completion_function);
	}
	/* PHP code has run, and may have changed the line. */
	sane();
	end = end > rl_end ? rl_end : end;
	start = start > end ? end : start;
	rl_point = end;
	if (matches == NULL || matches[0] == NULL) {
		free(matches);
		free(text);
		ding();
		return;
	}

	/* Sort the matches, and drop those that are there twice. */
	int count = 0;
	while (matches[count + 1] != NULL) {
		count++;
	}
	if (count > 0) {
		qsort(matches + 1, (size_t) count, sizeof(*matches), match_order);
		int kept = 1;
		for (int i = 2; i <= count; i++) {
			if (strcmp(matches[i], matches[kept]) == 0) {
				free(matches[i]);
			} else {
				matches[++kept] = matches[i];
			}
		}
		matches[kept + 1] = NULL;
		count = kept;
		if (count == 1) {
			free(matches[0]);
			matches[0] = matches[1];
			matches[1] = NULL;
			count = 0;
		}
	}

	if (how == '?') {
		if (count == 0) {
			matches = xrealloc(matches, 3 * sizeof(*matches));
			matches[1] = xstrdup(matches[0]);
			matches[2] = NULL;
			count = 1;
		}
		list_matches(matches, count);
		free(text);
		return;
	}
	if (how == '*') {
		struct buffer all = {0};
		for (int i = count ? 1 : 0; i <= count; i++) {
			buffer_add(&all, matches[i], strlen(matches[i]));
			buffer_add(&all, " ", 1);
		}
		undo_save();
		cut(start, end);
		rl_point = start;
		insert(all.s, (int) all.len);
		free(all.s);
		matches_free(matches);
		free(text);
		return;
	}

	bool changed = matches[0][0] != '\0' && strcmp(matches[0], text) != 0;
	char append[2] = {0};
	if (count == 0 && matches[0][0] != '\0') {
		if (ed.match_files && directory_slash(matches[0], changed)) {
			append[0] = '/';
		} else if (ed.match_files && directory_link(matches[0])) {
			/* The next tab adds the slash. */
		} else if (rl_point == rl_end && !rl_completion_suppress_append) {
			append[0] = (char) rl_completion_append_character;
		}
	}
	if (changed || append[0] != '\0') {
		undo_save();
	}
	if (changed) {
		cut(start, end);
		rl_point = start;
		insert(matches[0], (int) strlen(matches[0]));
	}
	if (append[0] != '\0') {
		insert(append, 1);
	}
	free(text);
	if (count > 0) {
		if (again && !changed) {
			list_matches(matches, count);
			return;
		}
		ding();
	}
	ed.now = changed ? OTHER : COMPLETE;
	matches_free(matches);
}

/* Drawing the editor */

/* prompt_tail returns the last line of the prompt. The others are written
 * once, and are not part of the frame. */
static const char *prompt_tail(void)
{
	const char *prompt = rl_prompt ? rl_prompt : "";
	const char *newline = strrchr(prompt, '\n');
	return newline != NULL ? newline + 1 : prompt;
}

static void prompt_head(void)
{
	size_t len = (size_t) (prompt_tail() - (rl_prompt ? rl_prompt : ""));
	for (size_t i = 0; rl_prompt != NULL && len > 0 && i < strlen(rl_prompt) && i < len; i++) {
		if (rl_prompt[i] != '\001' && rl_prompt[i] != '\002') {
			out(rl_prompt + i, 1);
		}
	}
}

static void redraw(void)
{
	static struct buffer special;
	const char *prompt = prompt_tail();
	if (ed.mode == ASK || ed.mode == MORE) {
		return;
	}
	if (ed.mode == SEARCH) {
		special.len = 0;
		const char *parts[] = {ed.failed ? "(failed " : "(", ed.direction < 0 ? "reverse-" : "", "i-search)`", ed.pattern.s, "': "};
		for (size_t i = 0; i < sizeof(parts) / sizeof(parts[0]); i++) {
			buffer_add(&special, parts[i], strlen(parts[i]));
		}
		prompt = special.s;
	} else if (ed.has_count) {
		char number[32];
		snprintf(number, sizeof(number), "(arg: %s%d) ", ed.negative ? "-" : "", ed.count < 0 ? 1 : ed.count);
		special.len = 0;
		buffer_add(&special, number, strlen(number));
		prompt = special.s;
	}

	/* A terminal that was resized has moved its rows already. Go to the first
	 * one, by the new width, and draw all. */
	bool resized = (term.tty && term_measure()) || screen.resized;
	screen.resized = false;
	if (resized && screen.valid && term.ansi) {
		frame_build(&screen.next, prompt, rl_line_buffer, rl_end, rl_point);
		int up = screen.next.cursor_row;
		up = up >= term.rows ? term.rows - 1 : up;
		outs("\r");
		if (up > 0) {
			outf("\033[%dA", up);
		}
		outs("\033[J");
		screen.valid = false;
	}
	if (!ed.drawn) {
		prompt_head();
		ed.drawn = true;
	}
	screen.next.margin = screen.valid ? screen.shown.margin : 0;
	frame_build(&screen.next, prompt, rl_line_buffer, rl_end, rl_point);
	if (term.ansi) {
		draw_ansi(&screen.next);
	} else {
		draw_dumb(&screen.next);
	}
	struct frame swap = screen.shown;
	screen.shown = screen.next;
	screen.next = swap;
	screen.valid = true;
	screen.late = false;
}

/* redraw_typed draws a character typed at the end of the line, without
 * looking at the rest. It returns false where that is not enough.
 *
 * If the input is no terminal, a line that would wrap or scroll is drawn once
 * all the input that is there has been read. See redraw_waiting. It would
 * take long otherwise, and GNU readline's output is the same. */
static bool redraw_typed(const char *s, int len)
{
	struct frame *f = &screen.shown;
	int cols = term.ansi ? term.cols : term.cols - 1;
	if (!term.tty && ed.mode == NORMAL && rl_point == rl_end && !ed.has_count) {
		if (screen.late || !term.ansi || f->row > 0 || f->col + 4 > cols) {
			screen.late = true;
			return true;
		}
	}
	if (!screen.valid || !term.ansi || ed.has_count || rl_point != rl_end || len != 1 || s[0] < ' ' || s[0] == RUBOUT || f->cursor_row != f->row ||
		f->cursor_col != f->col || f->col + 1 >= cols || screen.row != f->row || screen.col != f->col || screen.bottom != f->row + 1) {
		return false;
	}
	/* What is on the terminal has to be the line without the character. */
	if (term.tty && term_measure()) {
		screen.resized = true;
		return false;
	}
	frame_cell(f, 1, s, 1);
	f->cursor_col = f->col;
	screen.col++;
	out(s, 1);
	return true;
}

/* redraw_waiting draws what redraw_typed has left, if no input is waiting. */
static void redraw_waiting(void)
{
	struct pollfd fd = {.fd = 0, .events = POLLIN};
	if (screen.late && poll(&fd, 1, 0) == 0) {
		redraw();
		flush();
	}
}

int rl_on_new_line(void)
{
	screen.valid = false;
	ed.drawn = false;
	return 0;
}

void rl_redisplay(void)
{
	if (!ed.active) {
		/* Nothing is read, so there may be no terminal yet. */
		term_measure();
		const char *name = getenv("TERM");
		term.ansi = name != NULL && name[0] != '\0' && strcmp(name, "dumb") != 0;
	}
	sane();
	redraw();
	flush();
}

static void clear_screen(bool scrollback)
{
	if (term.ansi) {
		outs(scrollback ? "\033[H\033[2J\033[3J" : "\033[H\033[2J");
	} else {
		outs("\n");
	}
	screen.valid = false;
	ed.drawn = false;
}

/* Keys */

static int count_value(void)
{
	int count = !ed.has_count || ed.count < 0 ? 1 : ed.count;
	return ed.has_count && ed.negative ? -count : count;
}

static void digit(int c)
{
	if (c == '-') {
		if (ed.has_count) {
			ed.negative = !ed.negative;
		} else {
			ed.negative = true;
			ed.count = -1;
		}
	} else {
		if (!ed.has_count) {
			ed.negative = false;
			ed.count = -1;
		}
		int n = ed.count < 0 ? 0 : ed.count;
		ed.count = n > 9999 ? 99999 : n * 10 + c - '0';
	}
	ed.has_count = ed.counting = true;
}

static void seek_char(const char *s, int len, int count)
{
	int direction = count < 0 ? -ed.seek_direction : ed.seek_direction, at = rl_point;
	for (count = abs(count); count > 0; count--) {
		do {
			int next = direction > 0 ? next_char(rl_line_buffer, rl_end, at) : previous_char(rl_line_buffer, rl_end, at);
			if (next == at || next == rl_end) {
				ding();
				return;
			}
			at = next;
		} while (at + len > rl_end || memcmp(rl_line_buffer + at, s, (size_t) len) != 0);
	}
	rl_point = at;
}

static void accept_line(void)
{
	rl_done = 1;
}

/* signal_key does what the terminal does for Ctrl-C elsewhere. A handler of
 * the script runs once PHP goes on, and the line stays. */
static void signal_key(int sig)
{
	outs(sig == SIGINT ? "^C" : "^\\");
	term_stop();
	raise(sig);
	term_raw();
	if (term.raw && term.ansi) {
		outs("\033[?2004h");
	}
	outs("\n");
	screen.valid = false;
	ed.drawn = false;
}

static void control_key(int c)
{
	int n = count_value();
	switch (c) {
	case 0: rl_mark = rl_point; break;
	case CTRL('A'): rl_point = 0; break;
	case CTRL('B'): go(moved(-n, false), true); break;
	case CTRL('D'):
		if (rl_end == 0 && !ed.has_count) {
			ed.eof = true;
			rl_done = 1;
		} else {
			delete_chars(n);
		}
		break;
	case CTRL('E'): rl_point = rl_end; break;
	case CTRL('F'): go(moved(n, false), true); break;
	case CTRL('G'): ding(); break;
	case CTRL('H'):
	case RUBOUT: rub_out(n); break;
	case CTRL('I'): complete_line('\t'); break;
	case CTRL('J'):
	case CTRL('M'): accept_line(); break;
	case CTRL('K'): kill_to(n < 0 ? 0 : rl_end); break;
	case CTRL('L'):
		clear_screen(false);
		break;
	case CTRL('N'): entry_go(ed.at + n); break;
	case CTRL('O'):
		next_entry = ed.at < history_length ? ed.at + 1 : -1;
		accept_line();
		break;
	case CTRL('P'): entry_go(ed.at - n); break;
	case CTRL('R'): search_start(-1); break;
	case CTRL('S'): search_start(1); break;
	case CTRL('T'): transpose_chars(); break;
	case CTRL('U'): kill_to(n < 0 ? rl_end : 0); break;
	case CTRL('Q'):
	case CTRL('V'): ed.mode = QUOTED; break;
	case CTRL('W'): {
		int to = rl_point;
		for (; n > 0 && to > 0; n--) {
			while (to > 0 && strchr(" \t", rl_line_buffer[to - 1]) != NULL) {
				to--;
			}
			while (to > 0 && strchr(" \t", rl_line_buffer[to - 1]) == NULL) {
				to--;
			}
		}
		if (rl_point == 0) {
			ding();
		} else {
			kill_to(to);
		}
		break;
	}
	case CTRL('X'): ed.mode = CONTROL_X; break;
	case CTRL('Y'): yank(); break;
	case ESC: ed.mode = META; break;
	case CTRL(']'):
		ed.mode = SEEK;
		ed.seek_direction = 1;
		break;
	case CTRL('_'):
		for (; n > 0; n--) {
			undo_back();
		}
		break;
	default: ding(); break;
	}
}

static void delete_spaces(void)
{
	int from = rl_point, to = rl_point;
	while (from > 0 && strchr(" \t", rl_line_buffer[from - 1]) != NULL) {
		from--;
	}
	while (to < rl_end && strchr(" \t", rl_line_buffer[to]) != NULL) {
		to++;
	}
	if (from < to) {
		undo_save();
		cut(from, to);
	}
}

static void meta_key(int c)
{
	int n = count_value();
	switch (c) {
	case '[':
	case 'O':
		ed.mode = SEQUENCE;
		ed.sequence[0] = (char) c;
		ed.sequence_len = 1;
		break;
	case 'b': case 'B': rl_point = moved(-n, true); break;
	case 'f': case 'F': rl_point = moved(n, true); break;
	case 'd': case 'D': kill_to(moved(n, true)); break;
	case CTRL('H'):
	case RUBOUT: kill_to(moved(-n, true)); break;
	case 'c': case 'C': change_case(n, 'c'); break;
	case 'l': case 'L': change_case(n, 'l'); break;
	case 'u': case 'U': change_case(n, 'u'); break;
	case 't': case 'T': transpose_words(); break;
	case 'y': case 'Y': yank_pop(); break;
	case 'r': case 'R':
	case CTRL('R'): line_revert(); break;
	case '<': entry_go(0); break;
	case '>': entry_go(history_length); break;
	case '.':
	case '_': yank_argument(); break;
	case '\\': delete_spaces(); break;
	case ' ': rl_mark = rl_point; break;
	case '?':
	case '=': complete_line('?'); break;
	case '*': complete_line('*'); break;
	case ESC: complete_line('\t'); break;
	case '#':
		undo_save();
		rl_point = 0;
		insert("#", 1);
		accept_line();
		break;
	case CTRL(']'):
		ed.mode = SEEK;
		ed.seek_direction = -1;
		break;
	case CTRL('L'): clear_screen(true); break;
	default:
		if ((c >= '0' && c <= '9') || c == '-') {
			digit(c);
		} else {
			ding();
		}
	}
}

static void control_x_key(int c)
{
	switch (c) {
	case CTRL('U'): undo_back(); break;
	case CTRL('X'): {
		int mark = rl_mark;
		rl_mark = rl_point;
		rl_point = mark;
		break;
	}
	case RUBOUT: kill_to(0); break;
	default: ding(); break;
	}
}

/* sequence_key handles the keys that send ESC [ or ESC O. Unknown ones do
 * nothing. */
static void sequence_key(void)
{
	char last = ed.sequence[ed.sequence_len - 1];
	const char *numbers = ed.sequence + 1;
	int number = atoi(numbers), n = count_value();
	const char *semicolon = strchr(numbers, ';');
	bool modified = semicolon != NULL && atoi(semicolon + 1) > 2; /* Alt or Ctrl */
	switch (last) {
	case 'A': entry_go(ed.at - n); break;
	case 'B': entry_go(ed.at + n); break;
	case 'C': go(moved(n, modified), !modified); break;
	case 'D': go(moved(-n, modified), !modified); break;
	case 'F': rl_point = rl_end; break;
	case 'H': rl_point = 0; break;
	case '~':
		switch (number) {
		case 1:
		case 7: rl_point = 0; break;
		case 2: ed.overwrite = !ed.overwrite; break;
		case 3:
			if (modified) {
				kill_to(moved(n, true));
			} else {
				delete_chars(n);
			}
			break;
		case 4:
		case 8: rl_point = rl_end; break;
		case 5: prefix_search(-1); break;
		case 6: prefix_search(1); break;
		case 200:
			ed.mode = PASTE;
			ed.paste.len = 0;
			buffer_add(&ed.paste, "", 0);
			break;
		}
		break;
	}
}

static void paste_end(size_t len)
{
	ed.mode = NORMAL;
	for (size_t i = 0; i < len; i++) {
		if (ed.paste.s[i] == '\r') {
			ed.paste.s[i] = '\n'; /* what terminals send for it */
		}
	}
	/* A NUL would end the line. */
	len = strnlen(ed.paste.s, len);
	if (len > 0 && len < INT_MAX / 4) {
		undo_save();
		insert(ed.paste.s, (int) len);
	}
	ed.paste.len = 0;
}

static void paste_feed(int c)
{
	static const char end[] = "\033[201~";
	char byte = (char) c;
	buffer_add(&ed.paste, &byte, 1);
	size_t size = sizeof(end) - 1;
	if (c == '~' && ed.paste.len >= size && memcmp(ed.paste.s + ed.paste.len - size, end, size) == 0) {
		paste_end(ed.paste.len - size);
	}
}

/* typed handles a whole character that is no command by itself. */
static void typed(const char *s, int len)
{
	int n = count_value();
	switch (ed.mode) {
	case SEARCH: search_type(s, len); break;
	case SEEK:
		ed.mode = NORMAL;
		seek_char(s, len, n);
		break;
	default:
		if (s[0] == '\0') {
			ding(); /* the line cannot hold it */
		} else {
			type(s, len, n, ed.overwrite && ed.mode != QUOTED);
		}
		ed.mode = NORMAL;
	}
}

static void ask_feed(int c)
{
	if (c == 'y' || c == 'Y' || c == ' ') {
		outs("\n");
		ed.mode = NORMAL;
		list_start();
	} else if (c == 'n' || c == 'N' || c == RUBOUT || c == CTRL('G')) {
		outs("\n");
		list_end();
	} else {
		ding();
	}
}

static void more_feed(int c)
{
	bool stop = c == 'q' || c == 'Q' || c == 'n' || c == 'N' || c == RUBOUT || c == CTRL('G');
	bool line = c == CTRL('J') || c == CTRL('M');
	if (!stop && !line && c != ' ' && c != 'y' && c != 'Y') {
		ding();
		return;
	}
	outs(term.ansi ? "\r\033[K" : "\r        \r");
	ed.mode = NORMAL;
	if (stop) {
		list_end();
		return;
	}
	ed.rows_left = line ? 1 : term.rows - 1;
	list_rows();
}

/* feed_key takes one byte. It returns true if it was a plain character. */
static bool feed_key(int c)
{
	char byte = (char) c;
	enum mode mode = ed.mode;

	/* The bytes of a character come one by one. */
	bool text = mode == NORMAL || mode == QUOTED || mode == SEARCH || mode == SEEK;
	if (ed.partial_len > 0 || (text && c >= 0x80)) {
		wchar_t point;
		ed.partial[ed.partial_len++] = byte;
		int len = utf8_len(ed.partial, (size_t) ed.partial_len, &point);
		if (len < 0) {
			return true;
		}
		int size = ed.partial_len;
		ed.partial_len = 0;
		if (len > 0) {
			typed(ed.partial, len);
			return true;
		}
		/* Not UTF-8. The last byte may be a key, if others came before. */
		char stray[4];
		memcpy(stray, ed.partial, sizeof(stray));
		for (int i = 0; i < (size > 1 ? size - 1 : 1); i++) {
			typed(&stray[i], 1);
		}
		return size > 1 ? feed_key(c) : true;
	}

	if (term.raw && (c == CTRL('C') || c == CTRL('\\')) && mode != QUOTED && mode != PASTE) {
		signal_key(c == CTRL('C') ? SIGINT : SIGQUIT);
		return false;
	}
	switch (mode) {
	case PASTE: paste_feed(c); return false;
	case ASK: ask_feed(c); return false;
	case MORE: more_feed(c); return false;
	case QUOTED: typed(&byte, 1); return true;
	case SEEK: typed(&byte, 1); return false;
	case CONTROL_X:
		ed.mode = NORMAL;
		control_x_key(c);
		return false;
	case META:
		ed.mode = NORMAL;
		meta_key(c);
		return false;
	case SEQUENCE:
		if (ed.sequence_len < sizeof(ed.sequence) - 1) {
			ed.sequence[ed.sequence_len++] = byte;
			ed.sequence[ed.sequence_len] = '\0';
		}
		if (c >= '@' && c <= '~') {
			ed.mode = NORMAL;
			sequence_key();
		} else if (c < ' ') {
			ed.mode = NORMAL;
		}
		return false;
	case SEARCH:
		if (!search_feed(c)) {
			break;
		}
		if (c >= ' ' && c != RUBOUT) {
			typed(&byte, 1);
		}
		return false;
	case NORMAL: break;
	}
	if (c < ' ' || c == RUBOUT) {
		control_key(c);
		return false;
	}
	if (ed.has_count && ((c >= '0' && c <= '9') || (c == '-' && ed.count < 0))) {
		digit(c);
		return false;
	}
	typed(&byte, 1);
	return true;
}

/* feed takes one byte, and draws what comes of it. */
static void feed(int c)
{
	sane();
	/* A command changes what was typed before it. */
	bool plain = (c >= ' ' && c != RUBOUT) && ed.mode == NORMAL;
	if (screen.late && !plain) {
		redraw();
	}
	bool counted = ed.has_count;
	ed.now = OTHER;
	ed.counting = false;
	bool was_plain = feed_key(c);
	sane();
	bool inside = ed.mode == META || ed.mode == SEQUENCE || ed.mode == CONTROL_X || ed.mode == QUOTED || ed.mode == SEEK ||
		ed.mode == ASK || ed.mode == MORE || ed.mode == PASTE || ed.partial_len > 0;
	if (!inside) {
		ed.last = ed.now;
	}
	/* A number lasts for one command. Another digit goes on with it. */
	if (!inside && !ed.counting) {
		ed.has_count = false;
	}

	if (ed.mode == PASTE || ed.partial_len > 0) {
		return;
	}
	char byte = (char) c;
	if (!was_plain || counted || !redraw_typed(&byte, c >= 0x80 ? 0 : 1)) {
		redraw();
	}
	flush();
}

static void edit_start(const char *prompt)
{
	/* A callback of a script may have ended the last one with a fatal error,
	 * and left anything behind. */
	matches_free(ed.matches);
	free(ed.draft);
	undo_forget_all();
	edits_forget();
	ed.matches = NULL;
	ed.draft = NULL;
	ed.active = true;
	ed.eof = ed.drawn = ed.has_count = ed.overwrite = false;
	ed.mode = NORMAL;
	ed.last = ed.now = OTHER;
	ed.partial_len = 0;
	char *copy = prompt ? xstrdup(prompt) : NULL;
	free(rl_prompt);
	rl_prompt = copy;
	rl_done = 0;
	rl_mark = 0;
	ed.at = history_length;
	line_set("", 0);
	if (next_entry >= 0 && next_entry < history_length) {
		entry_leave();
		entry_enter(next_entry, -1);
	}
	next_entry = -1;
	screen.valid = screen.late = screen.resized = false;
	term_start();
	redraw();
	flush();
}

/* edit_end returns the line, or NULL at the end of the input. */
static char *edit_end(void)
{
	sane();
	ed.active = false;
	if (ed.mode == PASTE) {
		paste_end(ed.paste.len);
	} else if (ed.mode == SEARCH) {
		search_end(true);
	}
	ed.mode = NORMAL;
	ed.has_count = false;
	char *line = NULL;
	if (ed.eof && rl_end == 0) {
		bool tty = term.raw;
		term_stop();
		if (tty) {
			outs("\n");
			flush();
		}
	} else {
		line = xstrndup(rl_line_buffer, (size_t) rl_end);
		if (screen.late || !screen.valid || (term.ansi && screen.bottom < screen.shown.row + 1)) {
			int point = rl_point;
			rl_point = rl_end;
			redraw();
			rl_point = point;
		}
		const struct frame *f = &screen.shown;
		if (term.ansi) {
			move_to(f->row, f->col);
		}
		bool wrapped = term.ansi && f->col == 0 && f->row > 0 && f->cells[f->count - 1].width > 0;
		if (rl_end == 0 && rl_erase_empty_line && term.ansi) {
			outs("\r\033[K");
		} else if (!wrapped) {
			outs("\n"); /* A full row has ended already. */
		}
		term_stop();
		if (ed.at < history_length) {
			const char *before = edit_before(entries[ed.at]);
			if (before != NULL) {
				char *copy = xstrdup(before);
				free(entries[ed.at]->line);
				entries[ed.at]->line = copy;
			}
		}
	}
	edits_forget();
	undo_forget_all();
	return line;
}

/* read_byte returns -1 at the end of the input. */
static int read_byte(void)
{
	if (rl_pending_input != 0) {
		int c = rl_pending_input;
		rl_pending_input = 0;
		return c & 0xff;
	}
	for (;;) {
		unsigned char c;
		ssize_t n = read(0, &c, 1);
		if (n == 1) {
			return c;
		}
		if (n < 0 && errno == EINTR) {
#ifdef __wasi__
			/* Take the signals of the host. One without a handler ends PHP. */
			sigset_t none;
			sigemptyset(&none);
			sigprocmask(SIG_BLOCK, &none, NULL);
#endif
			continue;
		}
		if (n < 0 && errno == EAGAIN) {
			struct pollfd fd = {.fd = 0, .events = POLLIN};
			if (poll(&fd, 1, -1) >= 0 || errno == EINTR) {
				continue;
			}
		}
		return -1;
	}
}

/* edit_step reads one byte, and returns whether the line is complete. */
static bool edit_step(void)
{
	redraw_waiting();
	int c = read_byte();
	if (c < 0) {
		ed.eof = true;
		if (ed.mode == ASK || ed.mode == MORE) {
			list_end();
		}
		return true;
	}
	feed(c);
	return rl_done != 0;
}

char *readline(const char *prompt)
{
	edit_start(prompt);
	while (!edit_step()) {
	}
	return edit_end();
}

void rl_callback_handler_install(const char *prompt, rl_vcpfunc_t *handler)
{
	char *copy = prompt ? xstrdup(prompt) : NULL;
	free(callback_prompt);
	callback_prompt = copy;
	callback = handler;
	edit_start(callback_prompt);
}

void rl_callback_read_char(void)
{
	if (callback == NULL) {
		return;
	}
	if (!ed.active) {
		edit_start(callback_prompt); /* readline() was called in between */
	}
	if (!edit_step()) {
		return;
	}
	rl_vcpfunc_t *handler = callback;
	handler(edit_end());
	/* The handler may have removed itself, or installed another. */
	if (callback != NULL && !ed.active) {
		edit_start(callback_prompt);
	}
}

void rl_callback_handler_remove(void)
{
	callback = NULL;
	free(callback_prompt);
	callback_prompt = NULL;
	if (ed.active) {
		ed.active = false;
		term_stop();
	}
}
