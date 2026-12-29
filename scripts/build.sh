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
  $CC $CFLAGS -D_GNU_SOURCE -I"$COMPAT/include" -I"$DEPS/include" -include "$COMPAT/gophper_compat.h" \
    -c "$COMPAT/$src.c" -o "$BUILD/compat/$src.o"
done

# 2. configure (only once unless --reconfigure).
cd "$PHP_SRC"
if [[ ! -f Makefile || "${1:-}" == "--reconfigure" ]]; then
  rm -f config.cache
  # The extensions from PECL build as some of php-src's own. A file NAME.pl
  # changes the sources of one, and
  # NAME-config.pl its config.m4.
  rm -rf ext/redis
  cp -R "$BUILD/deps-src/phpredis-$PHPREDIS_VERSION" ext/redis
  for name in redis "${PECL[@]%% *}"; do
    if [[ $name != redis ]]; then
      rm -rf "ext/$name"
      cp -R "$BUILD/pecl/$name" "ext/$name"
    fi
    find "ext/$name" -name '*.c' | while read -r src; do
      { echo "#include \"$ROOT/scripts/ext/php86.h\""; cat "$src"; } > "$src.new"
      mv "$src.new" "$src"
    done
    if [[ -f "$ROOT/scripts/ext/$name.pl" ]]; then
      find "ext/$name" -name '*.[ch]' -exec perl -pi "$ROOT/scripts/ext/$name.pl" {} +
    fi
    if [[ -f "$ROOT/scripts/ext/$name-config.pl" ]]; then
      perl -pi "$ROOT/scripts/ext/$name-config.pl" "ext/$name/config.m4"
    fi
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
  # libmemcached, as well.
  export ac_cv_have_memcached_exist=yes ac_cv_have_memcached_set_encoding_key=yes
  # SQLite needs compat/ for its locks.
  export ac_cv_lib_sqlite3_sqlite3_expanded_sql=yes ac_cv_lib_sqlite3_sqlite3_column_table_name=yes
  export ac_cv_lib_pq_PQencryptPasswordConn=yes ac_cv_lib_pq_PQresultMemorySize=yes \
    ac_cv_lib_pq_PQclosePrepared=yes ac_cv_lib_pq_PQclosePortal=yes ac_cv_lib_pq_PQsetChunkedRowsMode=yes \
    ac_cv_lib_pq_PQchangePassword=yes ac_cv_lib_pq_PQsocketPoll=yes
  # compat/gophper_proc.c starts processes on the host. fork itself still
  # fails, but configure enables proc_open only when it finds fork. PHP then
  # uses posix_spawn, since posix_spawn_file_actions_addchdir is there.
  export ac_cv_func_fork=yes ac_cv_func_posix_spawn_file_actions_addchdir=yes
  # compat/gophper_sys.c locks files on the host.
  export ac_cv_func_flock=yes ac_cv_func_openpty=yes ac_cv_header_pty_h=yes
  # compat/gophper_signal.c: sigaction and the rest, for pcntl.
  export ac_cv_func_sigaction=yes ac_cv_func_waitpid=yes ac_cv_func_sigprocmask=yes \
    ac_cv_func_sigwaitinfo=yes ac_cv_func_sigtimedwait=yes ac_cv_func_alarm=yes \
    ac_cv_func_wait3=yes ac_cv_func_wait4=yes ac_cv_func_waitid=yes ac_cv_func_WIFCONTINUED=yes
  # configure does not see compat/include, where these are.
  export ac_cv_have_decl_WCONTINUED=yes ac_cv_have_decl_WEXITED=yes ac_cv_have_decl_WSTOPPED=yes \
    ac_cv_have_decl_WNOWAIT=yes ac_cv_have_decl_P_ALL=yes
  # More of compat/: users, groups, sessions, limits and the rest.
  export ac_cv_func_getgroups=yes ac_cv_func_getlogin=yes ac_cv_func_initgroups=yes ac_cv_func_lchown=yes \
    ac_cv_func_socketpair=yes ac_cv_func_getpgid=yes ac_cv_func_getsid=yes ac_cv_func_setsid=yes \
    ac_cv_func_ctermid=yes ac_cv_func_nice=yes ac_cv_func_getloadavg=yes ac_cv_func_seteuid=yes \
    ac_cv_func_setegid=yes ac_cv_func_getrlimit=yes ac_cv_func_setrlimit=yes ac_cv_func_mkfifo=yes \
    ac_cv_func_mknod=yes ac_cv_func_mkstemp=yes ac_cv_func_setproctitle=yes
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
  # compat/gophper_net.c, and its headers.
  export ac_cv_func_hstrerror=yes ac_cv_func_if_nametoindex=yes ac_cv_func_if_indextoname=yes \
    ac_cv_func_sockatmark=yes ac_cv_func_accept4=yes ac_cv_type_struct_ucred=yes \
    ac_cv_member_struct_sockaddr_storage_ss_family=yes ac_cv_header_net_if_h=yes \
    ac_cv_header_linux_filter_h=yes ac_cv_header_linux_sock_diag_h=yes \
    ac_cv_header_linux_udp_h=yes php_cv_func_getifaddrs=yes
  # Headers in compat/include, which configure does not see either.
  export ac_cv_lib_intl_bindtextdomain=no ac_cv_lib_c_bindtextdomain=yes ac_cv_lib_c_ngettext=yes \
    ac_cv_lib_c_dngettext=yes ac_cv_lib_c_dcngettext=yes ac_cv_lib_c_bind_textdomain_codeset=yes
  export ac_cv_lib_ncurses_tgetent=no ac_cv_lib_termcap_tgetent=no ac_cv_lib_readline_readline=yes \
    ac_cv_lib_readline_rl_callback_read_char=yes ac_cv_lib_readline_rl_on_new_line=yes \
    ac_cv_lib_readline_rl_completion_matches=yes
  export ac_cv_header_gmp_h=yes ac_cv_func___gmpz_rootrem=yes ac_cv_func___gmpz_powm_sec=yes \
    ac_cv_func___gmpz_prevprime=yes
  export ac_cv_header_sys_ipc_h=yes ac_cv_header_sys_msg_h=yes ac_cv_func_ftok=yes
  export ac_cv_header_sys_wait_h=yes ac_cv_header_pwd_h=yes ac_cv_header_grp_h=yes ac_cv_header_syslog_h=yes \
    ac_cv_header_sys_resource_h=yes
  # Where configure looks for readline. The library is in compat/.
  mkdir -p "$BUILD/readline/lib"
  ln -sfn "$COMPAT/include" "$BUILD/readline/include"
  "$AR" rcs "$BUILD/readline/lib/libreadline.a"
  # Extensions built in. --disable-all turns off everything else.
  EXTENSIONS=(
    # Bundled, no external library.
    --enable-bcmath --enable-calendar --enable-ctype --enable-exif
    --enable-fileinfo --enable-filter --enable-pdo --enable-phar
    --enable-shmop --enable-sysvshm --enable-sysvsem --enable-sysvmsg
    --enable-sockets --enable-pcntl --enable-posix --enable-session --enable-tokenizer
    --enable-mbstring --enable-ftp --with-ftp-ssl --enable-soap
    # Its own file formats. The other libraries map their files, or are under
    # the GPL.
    --enable-dba --with-cdb --enable-inifile --enable-flatfile
    # compat/gophper_gmp.c, over LibTomMath. GMP itself is under the LGPL.
    --with-gmp
    # compat/gophper_gettext.c and gophper_readline.c. GNU's are under the
    # LGPL and the GPL.
    --with-gettext="$COMPAT" --with-readline="$BUILD/readline"
    # wasi-libc's iconv (from musl).
    --with-iconv
    # MySQL.
    --enable-mysqlnd --with-mysqli --with-pdo-mysql
    # Built by scripts/deps.sh into .build/deps.
    --with-zlib --with-openssl --with-sqlite3 --with-pdo-sqlite --with-pdo-pgsql --with-pgsql --with-curl --with-ldap
    --with-libxml --enable-dom --enable-xml --enable-simplexml --enable-xmlreader --enable-xmlwriter
    --with-sodium --with-zip --enable-gd --with-jpeg --with-webp --with-avif --with-freetype
    --enable-intl --with-bz2="$DEPS" --with-xsl --with-tidy="$DEPS" --with-password-argon2
    # phpredis, with sessions and every serializer.
    --enable-redis --enable-redis-session --enable-redis-igbinary --enable-redis-msgpack
    --enable-redis-zstd --with-libzstd="$DEPS"
    # From PECL. Nothing else runs in the instance, so a spin lock never waits.
    --enable-apcu --enable-apcu-spinlocks --enable-ast --enable-ds --enable-igbinary --with-msgpack
    --enable-pcov --with-yaml="$DEPS" --enable-xdebug
    --enable-memcached --with-zlib-dir="$DEPS" --disable-memcached-sasl --enable-memcached-json
    --enable-memcached-igbinary --enable-memcached-msgpack
  )
  # configure finds the libraries through pkg-config, and only ours.
  export PKG_CONFIG_LIBDIR="$DEPS/lib/pkgconfig" PKG_CONFIG_PATH=""
  # Every library is static, and names only with this what it needs itself.
  mkdir -p "$BUILD/bin"
  printf '#!/bin/sh\nexec "%s" --static "$@"\n' "$(command -v pkg-config)" > "$BUILD/bin/pkg-config"
  chmod +x "$BUILD/bin/pkg-config"
  export PKG_CONFIG="$BUILD/bin/pkg-config"
  export EXTENSION_DIR=/usr/local/lib/php/extensions
  export ICU_CFLAGS="-I$DEPS/include" ICU_LIBS="-L$DEPS/lib -licui18n -licuuc -licudata"
  export GMP_CFLAGS="-I$COMPAT/include" GMP_LIBS="-L$DEPS/lib -ltommath"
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
ZEND_SOURCES=(gophper_zend gophper_ext gophper_ext_call gophper_ext_value gophper_ext_object gophper_ext_iter gophper_ext_serve gophper_iconv gophper_fork)
COMPAT_CFLAGS="-D_GNU_SOURCE -I$COMPAT/include -include $COMPAT/gophper_compat.h"
for src in "${ZEND_SOURCES[@]}"; do
  $CC $CFLAGS $COMPAT_CFLAGS -I"$PHP_SRC" -I"$PHP_SRC/main" -I"$PHP_SRC/Zend" -I"$PHP_SRC/TSRM" -I"$DEPS/include" \
    -c "$COMPAT/$src.c" -o "$BUILD/compat/$src.o"
done
# The linker only warns when it takes a function for another of that name.
EXPORTS="-Wl,--fatal-warnings -Wl,--export=gophper_vm_interrupt -Wl,--export=gophper_timed_out -Wl,--export=gophper_hard_timeout"
# compat/gophper_net.c takes these over for socket fds, compat/gophper_fd.c
# for dup aliases and file paths, and compat/gophper_proc.c for pipes.
COMPAT_OBJS=""
for src in "${COMPAT_SOURCES[@]}" "${ZEND_SOURCES[@]}"; do
  COMPAT_OBJS="$COMPAT_OBJS $BUILD/compat/$src.o"
done
WRAPS=""
for fn in "${COMPAT_WRAPS[@]}" iconv_open iconv iconv_close; do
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
# ext/ast reads the scanner's and the parser's headers, but its Makefile does
# not say so: a parallel make may compile it before they are there.
make "$PWD/Zend/zend_language_scanner_defs.h" "$PWD/Zend/zend_language_parser.h"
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
(cd "$ROOT" && CGO_ENABLED=0 GOWORK=off go run ./scripts/icuzip "$DEPS"/share/icu/icudt*.dat icu/icu.zip)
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
