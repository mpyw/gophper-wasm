/* GOPHPER: the part of GNU readline's history that ext/readline uses. See
 * readline.h. */
#ifndef _HISTORY_H_
#define _HISTORY_H_

#ifdef __cplusplus
extern "C" {
#endif

typedef void *histdata_t;

typedef struct _hist_entry {
	char *line;
	char *timestamp;
	histdata_t data;
} HIST_ENTRY;

extern int history_base;
extern int history_length;

void using_history(void);
void add_history(const char *line);
void clear_history(void);
/* A list that ends with NULL. It is valid until the history changes. */
HIST_ENTRY **history_list(void);

/* These return 0 or an errno. The default file is ~/.history. */
int read_history(const char *file);
int write_history(const char *file);
int append_history(int count, const char *file);

#ifdef __cplusplus
}
#endif

#endif
