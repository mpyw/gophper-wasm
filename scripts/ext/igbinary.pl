# GOPHPER: what PHP 8.6 changed under igbinary. perl -p runs it.
s{ext/standard/php_smart_string\.h}{Zend/zend_smart_string.h};
# A string of PHP's since 8.6.
s/user_func_name = PG\(unserialize_callback_func\)/user_func_name = PG(unserialize_callback_func) ? ZSTR_VAL(PG(unserialize_callback_func)) : NULL/;
s/was called for", PG\(unserialize_callback_func\)\)/was called for", user_func_name)/;
