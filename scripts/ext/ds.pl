# GOPHPER: zend_parse_parameter() went away in PHP 8.6. perl -p runs it.
s/zend_parse_parameter\(ZEND_PARSE_PARAMS_QUIET, 1, offset, "l", &index\) == FAILURE/!zend_parse_arg_long(offset, &index, NULL, false, 1)/;
# The index is a PHP integer, which has 64 bits here, unlike C's int.
s/"Index out of range: %d"/"Index out of range: " ZEND_LONG_FMT/;
s/"Index out of range: %d, expected 0 <= x <= %d"/"Index out of range: " ZEND_LONG_FMT ", expected 0 <= x <= " ZEND_LONG_FMT/;
s/^    index, \\$/    (zend_long) (index), \\/;
s/^    max - 1\)$/    (zend_long) (max) - 1)/;
