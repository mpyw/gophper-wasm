# GOPHPER: phpredis with PHP's integer type in place of C's long. perl -p runs it.
s/\blong long\b/\x01/g;
s/\bunsigned long\b/zend_ulong/g;
s/(?<![-\w.>])long\b(?!\s*\()/zend_long/g;
s/\x01/long long/g;
s/\bLONG_(MAX|MIN)\b/ZEND_LONG_$1/g;
s/\bstrtol\(/ZEND_STRTOL(/g;
s/\batol\(/ZEND_ATOL(/g;
s/%([0-9]*)l([dux])/%$1ll$2/g;
# This one is read as an int.
s/("BRPOPLPUSH", "SSd", src, dst, )\(zend_long\)/$1(int)/;
