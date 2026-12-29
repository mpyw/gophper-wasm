/* GOPHPER: switches the stacks of PHP's fibers, in place of boost.context.
 *
 * A wasm function's locals are not in the memory, so no code here could
 * switch them. The host runs each context on a goroutine of its own, and lets
 * one go on at a time. A handle is the host's number for a context, plus 1.
 */
#include <stddef.h>
#include <stdint.h>

#define GOPHPER_IMPORT(name) __attribute__((import_module("gophper"), import_name(name)))

/* fiber_new makes a context whose stack ends at end and starts at top. Its
 * first switch calls entry. fiber_switch returns once something switches
 * back. fiber_free ends a context that will not run again. See ABI.md. */
GOPHPER_IMPORT("fiber_new") int32_t host_fiber_new(void (*entry)(void), void *end, void *top);
GOPHPER_IMPORT("fiber_switch") void host_fiber_switch(int32_t to);
GOPHPER_IMPORT("fiber_free") void host_fiber_free(int32_t fiber);

/* As in Zend/zend_fibers.c. */
typedef struct {
	void *handle;
	struct _zend_fiber_transfer *transfer;
} boost_context_data;

static void *gophper_fiber_current = (void *) 1; /* the main stack's */
/* What the switch under way brings along. */
static boost_context_data gophper_fiber_data;
/* Every context has the same function, zend_fiber_trampoline(). */
static void (*gophper_fiber_function)(boost_context_data);

static void gophper_fiber_entry(void)
{
	gophper_fiber_function(gophper_fiber_data);
	__builtin_trap(); /* It never returns. */
}

void *make_fcontext(void *top, size_t size, void (*fn)(boost_context_data))
{
	gophper_fiber_function = fn;
	return (void *) (intptr_t) (host_fiber_new(gophper_fiber_entry, (char *) top - size, top) + 1);
}

boost_context_data jump_fcontext(void *to, struct _zend_fiber_transfer *transfer)
{
	gophper_fiber_data = (boost_context_data) {gophper_fiber_current, transfer};
	gophper_fiber_current = to;
	host_fiber_switch((int32_t) (intptr_t) to - 1);
	return gophper_fiber_data;
}

void gophper_fiber_free(void *context)
{
	host_fiber_free((int32_t) (intptr_t) context - 1);
}
