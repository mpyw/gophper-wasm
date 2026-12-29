# GOPHPER: Xdebug is made to load as a shared Zend extension, which starts its
# module. Built in, the module starts first, and registers the Zend extension.
# perl -p runs it.
if (/^PHP_MINIT_FUNCTION\(xdebug\)$/) {
	print <<'C';
static zend_extension xdebug_extension_entry;

static void xdebug_start_built_in(void)
{
	xdebug_library_zend_startup();
	xdebug_debugger_zend_startup();
	zend_xdebug_initialised = 1;
	zend_register_extension(&xdebug_extension_entry, NULL);
}

C
}
s/^(\s*)(ZEND_INIT_MODULE_GLOBALS\(xdebug,.*)$/$1xdebug_start_built_in();\n$1$2/;
if (/^ZEND_DLEXPORT int xdebug_zend_startup/ .. /^\}/) {
	s/^\s*xdebug_(library|debugger)_zend_startup\(\);\n//;
	s/^\s*zend_xdebug_initialised = 1;\n//;
	s/return zend_startup_module\(&xdebug_module_entry\);/return SUCCESS;/;
}
s/^ZEND_EXT_API zend_extension_version_info .*\n//;
s/^ZEND_DLEXPORT zend_extension zend_extension_entry = \{$/static zend_extension xdebug_extension_entry = {/;
# It is off until xdebug.mode or XDEBUG_MODE says otherwise. Elsewhere,
# installing it says that this is wanted.
s/("xdebug\.mode",\s*)"develop"/$1"off"/;
# PHP's integers are 64 bits wide, and C's long is not.
s/%ld/%lld/g if /->handle|connection_attempts/;
s/%sresource%s\(%s%ld%s\)/%sresource%s(%s%lld%s)/;
s/"%lu", Z_LVAL_P\(code\)/ZEND_LONG_FMT, Z_LVAL_P(code)/;
s/"public \$%d = "/"public \$" ZEND_LONG_FMT " = "/;
s/"%lu", xdebug_get_nanotime\(\)/"%llu", xdebug_get_nanotime()/;
s/"%lu\.%06d"/"%llu.%06llu"/;
s/^\tunsigned long index_key;/\tzend_ulong index_key;/;
s/\blong index_key\b/zend_long index_key/, s/\[%ld\]/[%lld]/ if $ARGV =~ /superglobals\.c$/;
s/\(\(unsigned long\)\(\(\(nanotime\) \+ 5\) \/ 10\)\)/((uint64_t)(((nanotime) + 5) \/ 10))/;
s/"summary: %lu %zd/"summary: %llu %zd/;
s/^# define XDEBUG_INT_FMT .*/# define XDEBUG_INT_FMT ZEND_LONG_FMT/;
s/%s%s%s\(%s%d%s\)/%s%s%s(%s%lld%s)/ if $ARGV =~ /var_export_text\.c$/;
