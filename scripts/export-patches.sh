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
  esac
}

for file in $(git diff --name-only); do
  name="$(patch_name "$file")"
  if [[ -z "$name" ]]; then
    echo "no patch name for $file; add it to scripts/export-patches.sh" >&2
    exit 1
  fi
  if ! git diff -- "$file" | grep -q 'GOPHPER:'; then
    echo "$file: change has no GOPHPER: marker" >&2
    exit 1
  fi
  git diff -- "$file" > "$ROOT/patches/$name.patch"
  echo "wrote patches/$name.patch"
done
