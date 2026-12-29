# GOPHPER: php-config is for an extension built alone, and PHP_VERSION is
# php-src's own variable. perl -p runs it.
s/PHP_VERSION=\$\(\$PHP_CONFIG --vernum\)/PCOV_PHP_VERSION=\$PHP_VERSION_ID/;
s/\$PHP_VERSION -/\$PCOV_PHP_VERSION -/;
