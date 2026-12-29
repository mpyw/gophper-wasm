#!/usr/bin/env bash
# Write the php-src working tree changes back to patches/, one file per patched source.
# Every change must carry a "GOPHPER:" marker comment.
set -euo pipefail

. "$(dirname "$0")/env.sh"
cd "$PHP_SRC"

patch_name() {
  case "$1" in
    configure.ac) echo 0001-configure-wasi ;;
    Zend/zend_fibers.c) echo 0002-zend-fibers-through-go-host ;;
    Zend/zend_alloc.c) echo 0003-zend-alloc-aligned-alloc-on-wasi ;;
    Zend/zend_execute_API.c) echo 0004-zend-timeout-through-go-host ;;
    ext/random/csprng.c) echo 0005-random-from-wasi-random-get ;;
    ext/standard/config.m4) echo 0007-standard-functions-on-wasi ;;
    Zend/zend.c) echo 0008-zend-signals-through-go-host ;;
    main/php.h) echo 0046-os-family-of-the-host ;;
    main/php_main.h) echo 0047-os-of-the-host ;;
    main/main.stub.php) echo 0048-os-not-in-the-file-cache ;;
    main/main_arginfo.h) echo 0049-os-not-in-the-file-cache-arginfo ;;
    main/main.c) echo 0010-extensions-from-go-host ;;
    ext/opcache/zend_shared_alloc.c) echo 0011-opcache-lock-file-on-wasi ;;
    ext/openssl/xp_ssl.c) echo 0012-openssl-listen-failure ;;
    main/streams/xp_socket.c) echo 0013-listen-error-text ;;
    Zend/zend_execute.c) echo 0014-yield-to-the-go-scheduler ;;
    Zend/zend_call_stack.c) echo 0015-stack-limit-on-wasi ;;
    ext/standard/dl.c) echo 0016-extension-lines-for-built-in-extensions ;;
    Zend/zend_long.h) echo 0017-64-bit-integers ;;
    ext/date/lib/timelib.h) echo 0018-64-bit-integers-in-dates ;;
    ext/filter/logical_filters.c) echo 0019-64-bit-integers-in-filters ;;
    ext/curl/interface.c) echo 0020-curl-size-delivered ;;
    Zend/zend_fibers.h) echo 0032-fiber-stacks-on-wasi ;;
    ext/standard/string.c) echo 0021-lengths-in-strings ;;
    ext/mbstring/mbstring.c) echo 0022-lengths-in-mbstring ;;
    ext/iconv/iconv.c) echo 0023-lengths-in-iconv ;;
    ext/standard/file.c) echo 0024-lengths-in-files ;;
    ext/standard/streamsfuncs.c) echo 0025-lengths-in-streams ;;
    main/streams/memory.c) echo 0026-lengths-in-memory-streams ;;
    ext/standard/math.c) echo 0027-lengths-in-number-format ;;
    ext/random/random.c) echo 0028-lengths-in-random-bytes ;;
    ext/random/randomizer.c) echo 0029-lengths-in-randomizer ;;
    ext/sqlite3/sqlite3.c) echo 0043-lengths-in-sqlite3-blobs ;;
    ext/pdo_sqlite/pdo_sqlite.c) echo 0044-lengths-in-pdo-sqlite-blobs ;;
    ext/posix/posix.c) echo 0045-lengths-in-posix-messages ;;
    ext/spl/spl_directory.c) echo 0030-lengths-in-spl-files ;;
    ext/shmop/shmop.c) echo 0033-shmop-through-go-host ;;
    ext/sysvshm/php_sysvshm.h) echo 0034-sysvshm-copy-of-the-segment ;;
    ext/sysvshm/sysvshm.c) echo 0035-sysvshm-through-go-host ;;
    ext/sysvsem/sysvsem.c) echo 0036-sysvsem-timeouts ;;
    ext/sysvmsg/sysvmsg.c) echo 0037-sysvmsg-64-bit-types ;;
    ext/gmp/php_gmp_int.h) echo 0040-64-bit-integers-for-gmp ;;
    ext/gmp/gmp.c) echo 0041-64-bit-limits-in-gmp ;;
    ext/sockets/sockets.c) echo 0042-shutdown-numbers-in-sockets ;;
    ext/pcntl/pcntl.c) echo 0038-fork ;;
    Zend/zend_fibers.c) echo 0039-fiber-error-reporting-and-stack-limit ;;
    ext/spl/spl_fixedarray.c) echo 0031-lengths-in-spl-fixed-arrays ;;
    Zend/zend_builtin_functions.c) echo 0050-lengths-in-strncmp ;;
    ext/bcmath/bcmath.c) echo 0051-64-bit-exponents-in-bcmath ;;
    ext/bcmath/libbcmath/src/bcmath.h) echo 0052-64-bit-exponents-in-libbcmath-header ;;
    ext/bcmath/libbcmath/src/num2long.c) echo 0053-64-bit-exponents-in-libbcmath ;;
    ext/bcmath/libbcmath/src/raise.c) echo 0054-64-bit-exponents-in-bcpow ;;
    ext/bcmath/libbcmath/src/round.c) echo 0055-precision-in-bcround ;;
    ext/bz2/bz2.c) echo 0056-lengths-in-bzread ;;
    ext/calendar/julian.c) echo 0057-64-bit-days-in-the-julian-calendar ;;
    ext/date/php_date.c) echo 0058-swatch-beats-after-2038 ;;
    ext/hash/hash.c) echo 0059-lengths-in-pbkdf2 ;;
    ext/intl/dateformat/dateformat_parse.cpp) echo 0060-intl-dates-after-2038 ;;
    ext/openssl/openssl.c) echo 0061-certificates-after-2038 ;;
    ext/pcre/php_pcre.c) echo 0062-limits-and-offsets-in-pcre ;;
    ext/pgsql/pgsql.c) echo 0063-lengths-in-large-objects ;;
    ext/phar/func_interceptors.c) echo 0064-lengths-in-phar-files ;;
    ext/standard/metaphone.c) echo 0065-lengths-in-metaphone ;;
    ext/standard/microtime.c) echo 0066-microtime-after-2038 ;;
    ext/standard/password.c) echo 0067-argon2-costs ;;
    ext/standard/versioning.c) echo 0068-64-bit-numbers-in-versions ;;
    ext/zip/php_zip.c) echo 0069-lengths-in-zip-entries ;;
    main/php_ini.c) echo 0070-zend-extension-lines-for-built-in-extensions ;;
    main/php_streams.h) echo 0071-large-files-in-ftruncate-header ;;
    main/streams/plain_wrapper.c) echo 0072-large-files-in-ftruncate-plain ;;
    main/streams/streams.c) echo 0073-large-files-in-ftruncate ;;
    main/streams/userspace.c) echo 0074-large-files-in-ftruncate-userspace ;;
    ext/gd/gd.c) echo 0075-limits-in-imageresolution ;;
    main/network.c) echo 0076-keepalive-of-accepted-sockets ;;
    ext/pcntl/pcntl_arginfo.h) echo 0078-sig-err-in-pcntl ;;
  esac
}

for file in $(git diff --name-only); do
  name="$(patch_name "$file")"
  if [[ -z "$name" ]]; then
    echo "no patch name for $file; add it to scripts/export-patches.sh" >&2
    exit 1
  fi
  # --text: php-src has arginfo headers down as binary.
  if ! git diff --text -- "$file" | grep -q 'GOPHPER:'; then
    echo "$file: change has no GOPHPER: marker" >&2
    exit 1
  fi
  git diff --text -- "$file" > "$ROOT/patches/$name.patch"
  echo "wrote patches/$name.patch"
done
