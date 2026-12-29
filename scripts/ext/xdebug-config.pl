# GOPHPER: php-config is for an extension built alone, and pkg.m4 and
# clocks.m4 are named from this folder. perl -p runs it.
s/PHP_XDEBUG_FOUND_VERSION=`.*`/PHP_XDEBUG_FOUND_VERSION=\$PHP_VERSION/;
s/PHP_XDEBUG_MAJOR_VERSION=`.*`/PHP_XDEBUG_MAJOR_VERSION=\$PHP_MAJOR_VERSION.\$PHP_MINOR_VERSION/;
s/PHP_XDEBUG_FOUND_VERNUM=`.*`/PHP_XDEBUG_FOUND_VERNUM=\$PHP_VERSION_ID/;
s/^m4_include\(\[m4\/pkg\.m4\]\)$//;
s/^m4_include\(\[m4\/clocks\.m4\]\)$/m4_include([ext\/xdebug\/m4\/clocks.m4])/;
# Its make targets replace php-src's own, such as install.
s/^  PHP_ADD_MAKEFILE_FRAGMENT$//;
# main/internal_functions.c includes php_xdebug.h, which its headers include.
s/^(  PHP_ADD_INCLUDE\(\$ext_srcdir)\/src\)$/$1)\n$1\/src)/;
