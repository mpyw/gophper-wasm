/* GOPHPER: the part of GNU readline's interface that ext/readline uses, as
 * its manual describes it. GNU readline is under the GPL. gophper_readline.c
 * implements this. */
#ifndef _READLINE_H_
#define _READLINE_H_

#ifdef __cplusplus
extern "C" {
#endif

typedef char *rl_compentry_func_t(const char *text, int state);
typedef char **rl_completion_func_t(const char *text, int start, int end);
typedef void rl_vcpfunc_t(char *line);

extern const char *rl_library_version;
extern const char *rl_readline_name;
extern const char *rl_terminal_name;

/* The line that is edited. */
extern char *rl_line_buffer;
extern int rl_point, rl_end, rl_mark;
extern int rl_done;
extern int rl_pending_input;
extern int rl_erase_empty_line;
extern char *rl_prompt;

extern rl_completion_func_t *rl_attempted_completion_function;
extern int rl_attempted_completion_over;
extern int rl_completion_append_character;
extern int rl_completion_suppress_append;
extern const char *rl_special_prefixes;

char *readline(const char *prompt);

void rl_callback_handler_install(const char *prompt, rl_vcpfunc_t *handler);
void rl_callback_read_char(void);
void rl_callback_handler_remove(void);

int rl_on_new_line(void);
void rl_redisplay(void);
int rl_extend_line_buffer(int len);

char **rl_completion_matches(const char *text, rl_compentry_func_t *entry);
char *rl_filename_completion_function(const char *text, int state);

#ifdef __cplusplus
}
#endif

#endif
