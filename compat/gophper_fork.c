/* GOPHPER: pcntl_fork().
 *
 * The host can copy PHP's memory into a new instance, but not the stack: the
 * calls in progress are Go's. PHP keeps most of what a script is doing in its
 * own memory though, as execute_data. So the child starts with an empty stack
 * and goes on from there: it returns from pcntl_fork(), runs the rest of the
 * script, and ends the request.
 *
 * That works while C has nothing left to do between the script and
 * pcntl_fork(). A callback has C code waiting for it, such as array_map()
 * with half of its array. For those that only pass on what the callback
 * returns, the child does it for them here. In any other, pcntl_fork() fails. */
#include "php.h"
#include "php_main.h"
#include "SAPI.h"
#include "zend_exceptions.h"
#include "zend_fibers.h"
#include "zend_generators.h"

#include <errno.h>

void gophper_fiber_revive(zend_fiber *fiber); /* Zend/zend_fibers.c */

/* The PID of the child, or -errno. The host copies the instance meanwhile, and
 * the copy starts in gophper_fork_child. See ABI.md. */
__attribute__((import_module("gophper"), import_name("proc_fork"))) int32_t host_proc_fork(void);

/* passes_on tells whether an internal function does nothing after its
 * callback but return the result. */
static bool passes_on(const zend_function *f)
{
	static const char *const names[] = {
		"call_user_func", "call_user_func_array",
		"ReflectionMethod::invoke", "ReflectionMethod::invokeArgs",
		"ReflectionFunction::invoke", "ReflectionFunction::invokeArgs",
	};
	if (f->type != ZEND_INTERNAL_FUNCTION || !f->common.function_name) {
		return false;
	}
	const char *name = ZSTR_VAL(f->common.function_name);
	const zend_string *class = f->common.scope ? f->common.scope->name : NULL;
	for (size_t i = 0; i < sizeof(names) / sizeof(*names); i++) {
		const char *method = strstr(names[i], "::");
		if (!method ? !class && strcmp(name, names[i]) == 0
				: class && zend_string_equals_cstr(class, names[i], method - names[i]) && strcmp(name, method + 2) == 0) {
			return true;
		}
	}
	return false;
}

/* SUSPENDED_FIBERS runs the block after it for each fiber that waits. */
#define SUSPENDED_FIBERS(fiber) \
	for (uint32_t i_ = 1; i_ < EG(objects_store).top; i_++) \
		if (IS_OBJ_VALID(EG(objects_store).object_buckets[i_]) \
				&& EG(objects_store).object_buckets[i_]->ce == zend_ce_fiber \
				&& (fiber = (zend_fiber *) EG(objects_store).object_buckets[i_])->context.status == ZEND_FIBER_STATUS_SUSPENDED)

/* frames_obstacle returns what keeps a child from going on, or NULL. It looks
 * at the calls from ex down to the one that bottom called. bottom is NULL for
 * the script itself. */
static zend_string *frames_obstacle(const zend_execute_data *ex, const zend_execute_data *bottom)
{
	for (; ex != bottom; ex = ex->prev_execute_data) {
		if (ZEND_CALL_INFO(ex) & ZEND_CALL_GENERATOR) {
			return zend_strpprintf(0, "inside a generator");
		}
		if (!(ZEND_CALL_INFO(ex) & ZEND_CALL_TOP)) {
			continue; /* The VM called it, and has no C stack for that. */
		}
		const zend_execute_data *caller = ex->prev_execute_data;
		if (caller == bottom) {
			if (bottom ? ZEND_USER_CODE(ex->func->type) : (ZEND_CALL_INFO(ex) & ZEND_CALL_CODE) != 0) {
				return NULL; /* The script itself, or the fiber's function. */
			}
			return zend_strpprintf(0, bottom ? "inside a built-in function" : "inside a function that PHP calls at the end");
		}
		if (!caller->func || !passes_on(caller->func)) {
			if (!caller->func || ZEND_USER_CODE(caller->func->type)) {
				return zend_strpprintf(0, "inside a function that PHP calls by itself");
			}
			const zend_class_entry *scope = caller->func->common.scope;
			return zend_strpprintf(0, "inside a callback of %s%s%s()", scope ? ZSTR_VAL(scope->name) : "",
				scope ? "::" : "", ZSTR_VAL(caller->func->common.function_name));
		}
	}
	return NULL;
}

/* gophper_fork_obstacle returns what keeps a child from going on, or NULL. */
static zend_string *gophper_fork_obstacle(void)
{
	if (strcmp(sapi_module.name, "cli") != 0) {
		return zend_strpprintf(0, "in the %s SAPI", sapi_module.name);
	}
	if (zend_execute_ex != execute_ex) {
		/* Each function of the script then has C code waiting for it. */
		return zend_strpprintf(0, "with an extension that replaces the VM, such as pcov or Xdebug while it is on");
	}
	if (EG(active_fiber)) {
		return zend_strpprintf(0, "inside a fiber");
	}
	zend_string *obstacle = frames_obstacle(EG(current_execute_data), NULL);
	if (obstacle) {
		return obstacle;
	}
	zend_fiber *fiber;
	SUSPENDED_FIBERS(fiber) {
		const zend_function *f = fiber->execute_data->func;
		if (f->type != ZEND_INTERNAL_FUNCTION || f->common.scope != zend_ce_fiber) {
			/* An extension suspended it, and has something left to do. */
			return zend_strpprintf(0, "while an extension has a fiber suspended");
		}
		obstacle = frames_obstacle(fiber->execute_data, fiber->stack_bottom);
		if (obstacle) {
			zend_string *all = zend_strpprintf(0, "while a fiber is suspended %s", ZSTR_VAL(obstacle));
			zend_string_release(obstacle);
			return all;
		}
	}
	return NULL;
}

/* gophper_fork returns the PID of the child, or -1 with errno set. It does
 * not return in the child. */
pid_t gophper_fork(void)
{
	zend_string *obstacle = gophper_fork_obstacle();
	if (obstacle) {
		php_error_docref(NULL, E_WARNING, "Cannot fork %s", ZSTR_VAL(obstacle));
		zend_string_release(obstacle);
		errno = ENOTSUP;
		return -1;
	}
	fflush(NULL); /* Or both would write what is in the buffers. */
	int32_t pid = host_proc_fork();
	if (pid < 0) {
		errno = -pid;
		return -1;
	}
	return pid;
}

/* return_from ends the call of an internal function, as the VM or
 * zend_call_function() does. It takes over ret, and returns the frame of the
 * script to go on with. */
static zend_execute_data *return_from(zend_execute_data *call, zval *ret)
{
	while (ZEND_CALL_INFO(call) & ZEND_CALL_TOP) {
		zend_execute_data *caller = call->prev_execute_data;
		zend_vm_stack_free_args(call);
		if (ZEND_CALL_INFO(call) & ZEND_CALL_HAS_EXTRA_NAMED_PARAMS) {
			zend_free_extra_named_params(call->extra_named_params);
		}
		zend_vm_stack_free_call_frame(call);
		call = EG(current_execute_data) = caller;
	}
	zend_execute_data *ex = EG(current_execute_data) = call->prev_execute_data;
	const zend_op *opline = ex->opline;
	bool failed = EG(exception) != NULL;
	if (failed) {
		zval_ptr_dtor(ret);
		ZVAL_UNDEF(ret);
	}
	if (opline->result_type != IS_UNUSED) {
		ZVAL_COPY_VALUE(ZEND_CALL_VAR(ex, opline->result.var), ret);
	} else {
		zval_ptr_dtor(ret);
	}
	zend_vm_stack_free_args(call);
	if (ZEND_CALL_INFO(call) & ZEND_CALL_HAS_EXTRA_NAMED_PARAMS) {
		zend_free_extra_named_params(call->extra_named_params);
	}
	if (ZEND_CALL_INFO(call) & ZEND_CALL_RELEASE_THIS) {
		OBJ_RELEASE(Z_OBJ(call->This));
	}
	zend_vm_stack_free_call_frame(call);
	if (EG(exception)) {
		zend_rethrow_exception(ex);
	} else {
		ex->opline = opline + 1;
	}
	return ex;
}

/* go_on returns ret from the current call, of an internal function, and runs
 * the callers up to the one that bottom called. */
static void go_on(zval ret, const zend_execute_data *bottom)
{
	zend_execute_data *call = EG(current_execute_data);
	while (call != bottom) {
		zend_execute_data *ex = return_from(call, &ret);
		/* The VM runs up to the frame that C called. */
		zend_execute_data *top = ex;
		while (!(ZEND_CALL_INFO(top) & ZEND_CALL_TOP)) {
			top = top->prev_execute_data;
		}
		/* In the stack of the parent's C code, which was copied too. */
		zval *result = top->return_value;
		call = top->prev_execute_data;
		zend_execute_ex(ex);
		if (call) {
			ZVAL_UNDEF(&ret);
			if (result) {
				ZVAL_COPY_VALUE(&ret, result);
			}
			if (Z_ISREF(ret)) {
				zend_unwrap_reference(&ret);
			}
			if (Z_ISUNDEF(ret) && !EG(exception)) {
				ZVAL_NULL(&ret);
			}
			zend_vm_stack_free_call_frame(top);
		}
	}
}

/* gophper_fiber_go_on is the rest of a fiber that was suspended at the fork,
 * from Fiber::suspend() on. */
void gophper_fiber_go_on(zend_fiber *fiber, zend_fiber_transfer *transfer)
{
	zval ret;
	ZVAL_NULL(&ret);
	if (transfer->flags & ZEND_FIBER_TRANSFER_FLAG_ERROR) {
		zend_throw_exception_internal(Z_OBJ(transfer->value));
	} else {
		ZVAL_COPY_VALUE(&ret, &transfer->value);
	}
	ZVAL_NULL(&transfer->value);
	transfer->flags = 0;
	go_on(ret, fiber->stack_bottom);
	if (EG(exception)) {
		zval_ptr_dtor(&fiber->result);
		ZVAL_UNDEF(&fiber->result);
	}
}

static void run_the_rest(void)
{
	zval zero;
	ZVAL_LONG(&zero, 0);
	go_on(zero, NULL);
	if (ZEND_HAS_OOM()) {
		zend_handle_delayed_oom();
	}
	if (EG(exception)) {
		if (Z_TYPE(EG(user_exception_handler)) != IS_UNDEF) {
			zend_user_exception_handler();
		}
		if (EG(exception)) {
			zend_exception_error(EG(exception), E_ERROR);
		}
	}
}

/* gophper_fork_child is the main() of a child. */
__attribute__((export_name("gophper_fork_child"))) int gophper_fork_child(void)
{
	zend_first_try {
		php_child_init();
		zend_fiber *fiber;
		SUSPENDED_FIBERS(fiber) {
			gophper_fiber_revive(fiber);
		}
		run_the_rest();
	} zend_end_try();
	php_request_shutdown(NULL);
	fflush(NULL);
	return EG(exit_status);
}
