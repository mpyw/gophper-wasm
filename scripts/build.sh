#!/usr/bin/env bash
# Build php-src (already fetched and patched) into .build/php.wasm, and write
# version.go and icu/. scripts/translate.sh turns the binary into Go.
# Usage: scripts/build.sh [--reconfigure]
set -euo pipefail

. "$(dirname "$0")/env.sh"
COMPAT="$ROOT/compat"

# 1. POSIX stubs that wasi-libc lacks.
mkdir -p "$BUILD/compat"
for src in "${COMPAT_SOURCES[@]}"; do
  $CC $CFLAGS -D_GNU_SOURCE -I"$COMPAT/include" -include "$COMPAT/gophper_compat.h" \
    -c "$COMPAT/$src.c" -o "$BUILD/compat/$src.o"
done

# 2. configure (only once unless --reconfigure).
cd "$PHP_SRC"
if [[ ! -f Makefile || "${1:-}" == "--reconfigure" ]]; then
  rm -f config.cache
  # phpredis builds as one of php-src's own extensions.
  rm -rf ext/redis
  cp -R "$BUILD/deps-src/phpredis-$PHPREDIS_VERSION" ext/redis
  for src in ext/redis/*.c; do
    { echo '#include "../../../scripts/ext/phpredis.h"'; cat "$src"; } > "$src.new"
    mv "$src.new" "$src"
  done
  ./buildconf --force
  # These link only against compat/, which configure does not see. Telling
  # configure they exist enables PHP's getaddrinfo and service lookups.
  export php_cv_func_getaddrinfo=yes ac_cv_func_gai_strerror=yes \
    ac_cv_func_getprotobyname=yes ac_cv_func_getprotobynumber=yes \
    ac_cv_func_getservbyname=yes ac_cv_func_getservbyport=yes
  # libpq links against compat/ (signal masks) too. It is PostgreSQL 18.
  # libcurl, too, needs compat/ for its sockets.
  export ac_cv_lib_curl_curl_easy_perform=yes
  export ac_cv_lib_pq_PQencryptPasswordConn=yes ac_cv_lib_pq_PQresultMemorySize=yes \
    ac_cv_lib_pq_PQclosePrepared=yes ac_cv_lib_pq_PQclosePortal=yes ac_cv_lib_pq_PQsetChunkedRowsMode=yes \
    ac_cv_lib_pq_PQchangePassword=yes ac_cv_lib_pq_PQsocketPoll=yes
  # compat/gophper_proc.c starts processes on the host. fork itself still
  # fails, but configure enables proc_open only when it finds fork. PHP then
  # uses posix_spawn, since posix_spawn_file_actions_addchdir is there.
  export ac_cv_func_fork=yes ac_cv_func_posix_spawn_file_actions_addchdir=yes
  # compat/gophper_sys.c locks files on the host.
  export ac_cv_func_flock=yes
  # compat/gophper_signal.c: sigaction and the rest, for pcntl.
  export ac_cv_func_sigaction=yes ac_cv_func_waitpid=yes ac_cv_func_sigprocmask=yes \
    ac_cv_func_sigwaitinfo=yes ac_cv_func_sigtimedwait=yes ac_cv_func_alarm=yes
  # More of compat/: users, groups, sessions, limits and the rest.
  export ac_cv_func_getgroups=yes ac_cv_func_getlogin=yes ac_cv_func_initgroups=yes ac_cv_func_lchown=yes \
    ac_cv_func_socketpair=yes ac_cv_func_getpgid=yes ac_cv_func_getsid=yes ac_cv_func_setsid=yes \
    ac_cv_func_ctermid=yes ac_cv_func_nice=yes ac_cv_func_getloadavg=yes ac_cv_func_seteuid=yes \
    ac_cv_func_setegid=yes ac_cv_func_getrlimit=yes ac_cv_func_setrlimit=yes ac_cv_func_mkfifo=yes \
    ac_cv_func_mknod=yes
  # wasi-libc has getrusage, but configure's test fails: wasm-opt cannot
  # parse a test program that calls it with the wrong prototype.
  export ac_cv_func_getrusage=yes
  # opcache's shared memory: an anonymous mmap, which compat/ makes private.
  export php_cv_shm_mmap_anon=yes
  # compat/gophper_dns.c: res_search through the host, for dns_get_record().
  # patches/0007 defines the functions, which PHP_CHECK_FUNC checks anew.
  export ac_cv_header_resolv_h=yes
  # The test program must run, so configure takes no when cross-compiling.
  # The stack grows down here too. See patches/0015.
  export php_cv_have_stack_limit=yes
  # Headers in compat/include, which configure does not see either.
  export ac_cv_header_sys_wait_h=yes ac_cv_header_pwd_h=yes ac_cv_header_grp_h=yes ac_cv_header_syslog_h=yes \
    ac_cv_header_sys_resource_h=yes
  # Extensions built in. --disable-all turns off everything else.
  EXTENSIONS=(
    # Bundled, no external library.
    --enable-bcmath --enable-calendar --enable-ctype --enable-exif
    --enable-fileinfo --enable-filter --enable-pdo --enable-phar
    --enable-pcntl --enable-posix --enable-session --enable-tokenizer
    # mb_ereg* needs oniguruma, which is not built.
    --enable-mbstring --disable-mbregex
    # wasi-libc's iconv (from musl).
    --with-iconv
    # MySQL.
    --enable-mysqlnd --with-mysqli --with-pdo-mysql
    # Built by scripts/deps.sh into .build/deps.
    --with-zlib --with-openssl --with-sqlite3 --with-pdo-sqlite --with-pdo-pgsql --with-pgsql --with-curl
    --with-libxml --enable-dom --enable-xml --enable-simplexml --enable-xmlreader --enable-xmlwriter
    --with-sodium --with-zip --enable-gd --with-jpeg --enable-intl --with-bz2="$DEPS"
    # phpredis, with sessions and the JSON serializer.
    --enable-redis --enable-redis-session --disable-redis-igbinary
  )
  # configure finds the libraries through pkg-config, and only ours.
  export PKG_CONFIG_LIBDIR="$DEPS/lib/pkgconfig" PKG_CONFIG_PATH=""
  export EXTENSION_DIR=/usr/local/lib/php/extensions
  export ICU_CFLAGS="-I$DEPS/include" ICU_LIBS="-L$DEPS/lib -licui18n -licuuc -licudata"
  # intl is C++. Nothing in it or in ICU throws.
  export CXXFLAGS="$CXXFLAGS -fno-exceptions -DU_NO_DEFAULT_INCLUDE_UTF_HEADERS=1"
  PHP_UNAME="WASI wasm32" ./configure -C --host=wasm32-wasi --build="$BUILD_TRIPLE" \
    --disable-all "${EXTENSIONS[@]}" --enable-cli --enable-cgi --disable-phpdbg --disable-fpm \
    --disable-fiber-asm --disable-zend-signals --without-pcre-jit \
    --disable-shared --enable-static --without-valgrind --disable-gcc-global-regs \
    --with-config-file-path=/etc/gophper
  # ICU's headers need C++17, and intl's flags come after EXTRA_CXXFLAGS.
  sed -i.bak 's/-std=c++11/-std=gnu++17/g' Makefile
fi

# 3. make. The compat header is force-included only here, not during configure.
# Force-included headers are missing from the .dep files, so rebuild everything
# whenever one of them changes. The sources of compat/ are built each time.
STAMP="$BUILD/compat.stamp"
HASH="$(find "$COMPAT/include" "$COMPAT/gophper_compat.h" -type f -print0 | sort -z | xargs -0 shasum | shasum | cut -d' ' -f1)"
if [[ "$(cat "$STAMP" 2>/dev/null)" != "$HASH" ]]; then
  make clean >/dev/null
fi
# These need the configured php-src headers, so they are built here.
ZEND_SOURCES=(gophper_zend gophper_ext gophper_ext_call gophper_ext_value gophper_ext_object gophper_ext_iter gophper_ext_serve)
COMPAT_CFLAGS="-D_GNU_SOURCE -I$COMPAT/include -include $COMPAT/gophper_compat.h"
for src in "${ZEND_SOURCES[@]}"; do
  $CC $CFLAGS $COMPAT_CFLAGS -I"$PHP_SRC" -I"$PHP_SRC/main" -I"$PHP_SRC/Zend" -I"$PHP_SRC/TSRM" \
    -c "$COMPAT/$src.c" -o "$BUILD/compat/$src.o"
done
EXPORTS="-Wl,--export=gophper_vm_interrupt -Wl,--export=gophper_timed_out -Wl,--export=gophper_hard_timeout"
# compat/gophper_net.c takes these over for socket fds, compat/gophper_fd.c
# for dup aliases and file paths, and compat/gophper_proc.c for pipes.
COMPAT_OBJS=""
for src in "${COMPAT_SOURCES[@]}" "${ZEND_SOURCES[@]}"; do
  COMPAT_OBJS="$COMPAT_OBJS $BUILD/compat/$src.o"
done
WRAPS=""
for fn in "${COMPAT_WRAPS[@]}"; do
  WRAPS="$WRAPS -Wl,--wrap=$fn"
done

# Both SAPIs in one binary (compat/gophper_main.c). The CGI one gives way
# where both define a name.
$CC $CFLAGS -c "$COMPAT/gophper_main.c" -o "$BUILD/compat/gophper_main.o"
rm -f sapi/cgi/cgi_main.{lo,o} sapi/cli/php_cli_main.{lo,o}
FASTCGI_OBJS="$(sed -n 's/^PHP_FASTCGI_OBJS = //p' Makefile)"
make $FASTCGI_OBJS EXTRA_CFLAGS="$COMPAT_CFLAGS"
make sapi/cgi/cgi_main.lo EXTRA_CFLAGS="$COMPAT_CFLAGS -Dmain=gophper_cgi_main \
  -Dzif_apache_request_headers=gophper_cgi_request_headers -Dzif_apache_response_headers=gophper_cgi_response_headers"
make sapi/cli/php_cli_main.lo EXTRA_CFLAGS="$COMPAT_CFLAGS -Dmain=gophper_cli_main"
SAPI_OBJS="$BUILD/compat/gophper_main.o ${FASTCGI_OBJS//.lo/.o} sapi/cgi/cgi_main.o"

# Appended to configure's EXTRA_LIBS, which holds the libraries it found.
CONFIGURED_LIBS="$(sed -n 's/^EXTRA_LIBS = //p' Makefile)"
# On Linux, libtool makes this export every function. wasm2go would keep them
# all, and it refuses two names that differ in an underscore only.
sed -i.bak 's/ -export-dynamic / /' Makefile
# Link flags are not in make's dependencies, so always link again. It is quick.
rm -f sapi/cli/php
make -j"$NPROC" cli \
  EXTRA_CFLAGS="$COMPAT_CFLAGS" EXTRA_CXXFLAGS="$COMPAT_CFLAGS -std=gnu++17" \
  EXTRA_LIBS="$SAPI_OBJS $CONFIGURED_LIBS $COMPAT_OBJS $EXPORTS $WRAPS"

echo "$HASH" > "$STAMP"

# 4. What scripts/translate.sh and phpwasm.go read.
cp sapi/cli/php "$BUILD/php.wasm"
"$WASI_SDK/bin/llvm-strip" -o "$BUILD/php.stripped.wasm" "$BUILD/php.wasm"
rm -rf "$ROOT/icu"
mkdir "$ROOT/icu"
cp "$DEPS"/share/icu/icudt*.dat "$ROOT/icu/"
sum() { shasum -a 256 "$1" | cut -c1-16; }
cat > "$ROOT/version.go" <<GO
// Code generated by scripts/build.sh. DO NOT EDIT.

package phpwasm

// PHPVersion is the php-src release that php/ is built from.
const PHPVersion = "${PHP_TAG#php-}"

// Digest identifies the build. Two builds of the same PHP release differ in
// it.
const Digest = "$(sum "$BUILD/php.stripped.wasm")"
GO
ls -lh "$BUILD"/*.wasm "$ROOT/icu"
