# GOPHPER: the numbers of memcached in PHP's integer type, where it goes
# through C's long. perl -p runs it.
s/"%ld", \(long\)num_key/ZEND_LONG_FMT, num_key/;
s/RETURN_LONG\(\(long\)value\)/RETURN_LONG((zend_long)value)/;
s/\bstrtol\(/ZEND_STRTOL(/g;
s/\(uint64_t\) LONG_MAX/(uint64_t) ZEND_LONG_MAX/;
# PHP 8.6 passes session.save_path as a zend_string.
s/(?<![.\w])save_path\b(?=[,)])/ZSTR_VAL(save_path)/ if $ARGV =~ /_session\.c$/;
