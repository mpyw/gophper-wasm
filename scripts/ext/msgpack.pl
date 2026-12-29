# GOPHPER: msgpack keeps PHP's integers in C's long, which has 32 bits here. perl -p runs it.
s/\bmsgpack_pack_long\(/msgpack_pack_long_long(/g;
s/(?<![-\w.>] )(?<![-\w.>])\blong (deps|stack|php_only|offset)\b/zend_long $1/g;
s/\(long\) ?(Z_LVAL_P)/(zend_long) $1/g;
# A string of PHP's since 8.6.
s/PG\(unserialize_callback_func\)\[0\]/ZSTR_VAL(PG(unserialize_callback_func))[0]/;
s/ZVAL_STRING\(&user_func, PG\(unserialize_callback_func\)\)/ZVAL_STR_COPY(&user_func, PG(unserialize_callback_func))/;
s/<= 1L<<52/<= UINT64_C(1) << 52/;
# zend_object must be the last member: PHP allocates what follows it for
# properties, or not at all. force_f32 came after it, so clearing it wrote into
# the next allocation.
$_ = "" if /^    zend_bool force_f32;$/;
$_ .= "    zend_bool force_f32;\n" if /^    zend_bool assoc;$/ && $ARGV =~ /msgpack_class\.c$/ && !$force_f32++;
