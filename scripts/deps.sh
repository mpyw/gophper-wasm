#!/usr/bin/env bash
# Build the C libraries that php.wasm links statically, into .build/deps.
# Usage: scripts/deps.sh [library...]   (default: all; a built library is skipped)
set -euo pipefail

. "$(dirname "$0")/env.sh"
COMPAT="$ROOT/compat"
SRC="$BUILD/deps-src"
mkdir -p "$DEPS/lib/pkgconfig" "$DEPS/include" "$SRC"

# The libraries see the compat declarations too (sockets, users, ...).
DEP_CFLAGS="$CFLAGS -D_GNU_SOURCE -I$COMPAT/include -include $COMPAT/gophper_compat.h"

# A library is built again when the compat headers change: they can change
# types, such as sigset_t, that the library and PHP must agree on.
HEADERS_HASH="$( (cat "$COMPAT/gophper_compat.h"; find "$COMPAT/include" -type f -print0 | sort -z | xargs -0 cat) | shasum | cut -c1-12)"

# fetch unpacks a fresh copy, so that no object from an older build stays.
fetch() { # url dir
  local url="$1" dir="$2"
  rm -rf "${SRC:?}/$dir"
  echo "fetching $url"
  curl -fsSL --retry 5 --retry-all-errors "$url" | tar xz -C "$SRC" 2>/dev/null || curl -fsSL --retry 5 --retry-all-errors "$url" | tar xJ -C "$SRC"
  cd "$SRC/$dir"
}

done_stamp() { [[ -f "$DEPS/.$1-$2-$HEADERS_HASH" ]]; }
mark_done() { rm -f "$DEPS/.$1-"*; touch "$DEPS/.$1-$2-$HEADERS_HASH"; }

build_zlib() {
  done_stamp zlib "$ZLIB_VERSION" && return
  fetch "https://github.com/madler/zlib/releases/download/v$ZLIB_VERSION/zlib-$ZLIB_VERSION.tar.gz" "zlib-$ZLIB_VERSION"
  CFLAGS="$DEP_CFLAGS" ./configure --static --prefix="$DEPS"
  # configure picks macOS libtool on a Mac, which cannot read wasm objects.
  make -j"$NPROC" libz.a AR="$AR" ARFLAGS=rcs
  make install AR="$AR" ARFLAGS=rcs
  mark_done zlib "$ZLIB_VERSION"
}

# Autotools projects: cross compile for wasm32-wasi, static only.
autotools() {
  CFLAGS="$DEP_CFLAGS" PKG_CONFIG_LIBDIR="$DEPS/lib/pkgconfig" PKG_CONFIG_PATH="" \
    ./configure --host=wasm32-wasi --build="$BUILD_TRIPLE" --prefix="$DEPS" \
    --enable-static --disable-shared "$@"
  make -j"$NPROC"
  make install
}

build_libxml2() {
  done_stamp libxml2 "$LIBXML2_VERSION" && return
  local minor="${LIBXML2_VERSION%.*}"
  fetch "https://download.gnome.org/sources/libxml2/$minor/libxml2-$LIBXML2_VERSION.tar.xz" "libxml2-$LIBXML2_VERSION"
  # No threads or modules in wasm; zlib for compressed documents.
  autotools --without-python --without-threads --without-modules --without-lzma \
    --without-http --without-ftp --without-icu --with-zlib="$DEPS" --with-iconv
  mark_done libxml2 "$LIBXML2_VERSION"
}

build_sqlite() {
  # The header changes what is built, so it is a part of the version.
  local stamp
  stamp="$SQLITE_VERSION-$(shasum "$COMPAT/gophper_sqlite.h" | cut -c1-12)"
  done_stamp sqlite "$stamp" && return
  fetch "https://www.sqlite.org/$SQLITE_YEAR/sqlite-autoconf-$SQLITE_VERSION.tar.gz" "sqlite-autoconf-$SQLITE_VERSION"
  # The amalgamation needs no configure.
  # compat/gophper_sqlite.c shares memory at SQLite's barriers. SQLite has
  # none in a build without threads, and reads the first copy of the header
  # before its own.
  perl -0pi -e '
    $n = s/  UNUSED_PARAMETER\(fd\);\n  sqlite3MemoryBarrier\(\);         \/\* compiler-defined memory barrier \*\/\n/  gophper_shm_barrier(((unixFile*)fd)->pShm->pShmNode->hShm);\n/g;
    $m = s/  aHdr = walIndexHdr\(pWal\);\n  memcpy\(&h1, /  walShmBarrier(pWal);\n$&/g;
    die "sqlite3.c: barriers not found\n" unless $n == 1 && $m == 1;' sqlite3.c
  # Its normal VFS, with POSIX locks and WAL: see compat/gophper_sqlite.h. It
  # hides that this is WASI, which would have set the first two. Mapping the
  # database itself is left out: here that would be a copy.
  $CC $DEP_CFLAGS -include "$COMPAT/gophper_sqlite.h" \
    -DSQLITE_THREADSAFE=0 -DSQLITE_OMIT_LOAD_EXTENSION -DSQLITE_MAX_MMAP_SIZE=0 \
    -DHAVE_FDATASYNC=1 -DHAVE_PREAD=1 -DHAVE_PWRITE=1 \
    -DHAVE_GMTIME_R=1 -DHAVE_LOCALTIME_R=1 -DHAVE_ISNAN=1 -DHAVE_STRCHRNUL=1 \
    -DSQLITE_ENABLE_FTS5 -DSQLITE_ENABLE_RTREE -DSQLITE_ENABLE_COLUMN_METADATA \
    -DSQLITE_ENABLE_MATH_FUNCTIONS -DSQLITE_ENABLE_DBSTAT_VTAB -c sqlite3.c -o sqlite3.o
  "$AR" rcs "$DEPS/lib/libsqlite3.a" sqlite3.o
  cp sqlite3.h sqlite3ext.h "$DEPS/include/"
  local version
  version="$(sed -nE 's/^#define SQLITE_VERSION +"([^"]+)".*/\1/p' sqlite3.h)"
  cat > "$DEPS/lib/pkgconfig/sqlite3.pc" <<PC
prefix=$DEPS
libdir=\${prefix}/lib
includedir=\${prefix}/include

Name: SQLite
Description: SQL database engine
Version: $version
Libs: -L\${libdir} -lsqlite3
Cflags: -I\${includedir}
PC
  mark_done sqlite "$stamp"
}

build_openssl() {
  done_stamp openssl "$OPENSSL_VERSION" && return
  fetch "https://github.com/openssl/openssl/releases/download/openssl-$OPENSSL_VERSION/openssl-$OPENSSL_VERSION.tar.gz" "openssl-$OPENSSL_VERSION"
  # No WASI target in OpenSSL: a generic 32-bit platform with no assembly,
  # threads or dynamic loading. Sockets come from compat/ through the host.
  # The CA bundle path inside PHP is /etc/gophper/ssl.
  # Without _GNU_SOURCE: OpenSSL then expects the GNU strerror_r, and
  # wasi-libc (musl) has the POSIX one.
  # It takes MSG_WAITFORONE, which PHP has a constant for, as a sign of
  # sendmmsg() and recvmmsg().
  CC="$CC" AR="$AR" RANLIB="$RANLIB" CFLAGS="${DEP_CFLAGS/-D_GNU_SOURCE /} -DNO_RECVMMSG" ./Configure linux-generic32 \
    no-asm no-threads no-shared no-dso no-tests no-docs no-ui-console no-afalgeng no-async \
    no-secure-memory no-apps no-quic -static --prefix="$DEPS" --libdir=lib --openssldir=/etc/gophper/ssl
  make -j"$NPROC" build_libs
  make install_dev
  mark_done openssl "$OPENSSL_VERSION"
}

build_libpq() {
  done_stamp libpq "$POSTGRES_VERSION" && return
  fetch "https://ftp.postgresql.org/pub/source/v$POSTGRES_VERSION/postgresql-$POSTGRES_VERSION.tar.gz" "postgresql-$POSTGRES_VERSION"
  # Only the client library, with TLS from our OpenSSL.
  CFLAGS="$DEP_CFLAGS" LDFLAGS="-L$DEPS/lib" CPPFLAGS="-I$DEPS/include" \
    PKG_CONFIG_LIBDIR="$DEPS/lib/pkgconfig" PKG_CONFIG_PATH="" \
    ./configure --host=wasm32-wasi --build="$BUILD_TRIPLE" --prefix="$DEPS" \
    --with-template=linux --without-readline --without-icu --without-zlib --without-gssapi --without-ldap --with-ssl=openssl
  # Without -pthread: it enables wasm atomics, so libpq would read errno as
  # thread-local. wasi-libc's errno is a plain global, so the first
  # errno = 0 writes out of bounds.
  local nothread=(PTHREAD_CFLAGS= PTHREAD_LIBS=)
  make -C src/include
  make -C src/common -j"$NPROC" "${nothread[@]}"
  make -C src/port -j"$NPROC" "${nothread[@]}"
  make -C src/interfaces/libpq -j"$NPROC" "${nothread[@]}" all-static-lib
  make -C src/interfaces/libpq install-lib-static install-lib-pc
  # The client headers only. src/include's install would add the server's.
  cp src/interfaces/libpq/libpq-fe.h src/interfaces/libpq/libpq-events.h \
    src/include/postgres_ext.h "$DEPS/include/"
  mkdir -p "$DEPS/include/libpq"
  cp src/include/libpq/libpq-fs.h "$DEPS/include/libpq/"
  # libpq.a needs these two from the same build, and OpenSSL. Its own list
  # has two that a server is built with.
  cp src/common/libpgcommon_shlib.a src/port/libpgport_shlib.a "$DEPS/lib/"
  sed -E '/^Libs.private:/d; s|^Libs: (.*)$|Libs: \1 -lpgcommon_shlib -lpgport_shlib -lssl -lcrypto|' "$DEPS/lib/pkgconfig/libpq.pc" > "$DEPS/lib/pkgconfig/libpq.pc.new"
  mv "$DEPS/lib/pkgconfig/libpq.pc.new" "$DEPS/lib/pkgconfig/libpq.pc"
  mark_done libpq "$POSTGRES_VERSION"
}

build_libsodium() {
  done_stamp libsodium "$SODIUM_VERSION" && return
  fetch "https://download.libsodium.org/libsodium/releases/libsodium-$SODIUM_VERSION.tar.gz" "libsodium-$SODIUM_VERSION"
  # As libsodium's dist-build/wasm32-wasi.sh: no stack protector, no threads.
  CFLAGS="$DEP_CFLAGS -DNDEBUG" ./configure --host=wasm32-wasi --build="$BUILD_TRIPLE" --prefix="$DEPS" \
    --enable-static --disable-shared --disable-ssp --without-pthreads --disable-asm
  make -j"$NPROC"
  make install
  mark_done libsodium "$SODIUM_VERSION"
}

build_libzip() {
  done_stamp libzip "$LIBZIP_VERSION" && return
  fetch "https://libzip.org/download/libzip-$LIBZIP_VERSION.tar.xz" "libzip-$LIBZIP_VERSION"
  cmake -S . -B build -DCMAKE_TOOLCHAIN_FILE="$WASI_SDK/share/cmake/wasi-sdk-p1.cmake" -DWASI_SDK_PREFIX="$WASI_SDK" \
    -DCMAKE_C_FLAGS="$DEP_CFLAGS -DNDEBUG" -DCMAKE_INSTALL_PREFIX="$DEPS" -DCMAKE_PREFIX_PATH="$DEPS" \
    -DBUILD_SHARED_LIBS=OFF -DBUILD_TOOLS=OFF -DBUILD_REGRESS=OFF -DBUILD_OSSFUZZ=OFF -DBUILD_EXAMPLES=OFF -DBUILD_DOC=OFF \
    -DENABLE_BZIP2=ON -DENABLE_LZMA=ON -DENABLE_ZSTD=ON -DCMAKE_FIND_ROOT_PATH="$DEPS" -DENABLE_OPENSSL=ON \
    -DENABLE_GNUTLS=OFF -DENABLE_MBEDTLS=OFF -DENABLE_COMMONCRYPTO=OFF -DENABLE_WINDOWS_CRYPTO=OFF >/dev/null
  cmake --build build -j"$NPROC"
  cmake --install build
  mark_done libzip "$LIBZIP_VERSION"
}

# compat_link prints linker arguments that link configure's test programs
# against compat/, as php.wasm will be: sockets, DNS and the rest are found.
compat_link() {
  local dir="$BUILD/compat-configure"
  mkdir -p "$dir"
  for src in "${COMPAT_SOURCES[@]}"; do
    # A command substitution runs this, where set -e does not hold.
    $CC $DEP_CFLAGS -I"$DEPS/include" -c "$COMPAT/$src.c" -o "$dir/$src.o" || return 1
  done
  # gophper_signal.c refers to Zend, which a test program does not have.
  echo 'void (*zend_interrupt_function)(void *);' > "$dir/zend_stub.c"
  $CC $CFLAGS -c "$dir/zend_stub.c" -o "$dir/zend_stub.o" || return 1
  local args=("$dir"/*.o)
  for fn in "${COMPAT_WRAPS[@]}"; do
    args+=("-Wl,--wrap=$fn")
  done
  echo "${args[*]}"
}

# libcurl, built into php.wasm with ext/curl. Sockets and DNS come from compat/.
build_curl() {
  done_stamp curl "$CURL_VERSION-2" && return
  local link
  link="$(compat_link)"
  fetch "https://curl.se/download/curl-$CURL_VERSION.tar.xz" "curl-$CURL_VERSION"
  # Without the forced compat header: configure declares each function it
  # checks itself, and the header's declarations would conflict.
  CFLAGS="$CFLAGS -D_GNU_SOURCE -I$COMPAT/include -DNDEBUG" LIBS="$link" CPPFLAGS="-I$DEPS/include -I$COMPAT/include" LDFLAGS="${LDFLAGS/-lwasi-emulated-getpid /} -L$DEPS/lib" \
    PKG_CONFIG_LIBDIR="$DEPS/lib/pkgconfig" PKG_CONFIG_PATH="" \
    ./configure --host=wasm32-wasi --build="$BUILD_TRIPLE" --prefix="$DEPS" --enable-static --disable-shared \
    --with-openssl="$DEPS" --with-zlib="$DEPS" --with-ca-bundle=/etc/gophper/ssl/cert.pem \
    --disable-threaded-resolver --disable-ldap --disable-ldaps --disable-manual \
    --disable-docs --disable-kerberos-auth --without-libpsl --with-brotli="$DEPS" --with-zstd="$DEPS" \
    --with-nghttp2="$DEPS" --without-libidn2 --with-libssh2="$DEPS" --enable-ipv6
  # compat/ has all of these. curl would build without them, and then has no
  # IPv6 lookups or local addresses.
  local have
  for have in GETADDRINFO FREEADDRINFO GETSOCKNAME GETPEERNAME SOCKETPAIR IF_NAMETOINDEX GETIFADDRS NET_IF_H; do
    grep -q "^#define HAVE_$have 1$" lib/curl_config.h || { echo "curl: configure missed HAVE_$have" >&2; return 1; }
  done
  # compat/ was in LIBS for configure only, and libtool refuses plain
  # objects in a library. A static library links nothing anyway.
  find . -name Makefile -exec sed -i.bak -e "s|$BUILD/compat-configure/[^ ]*||g" {} +
  make -C lib -j"$NPROC" CFLAGS="$DEP_CFLAGS -DNDEBUG"
  make -C lib install
  make -C include install
  make install-pkgconfigDATA
  mark_done curl "$CURL_VERSION-2"
}

# For gd.
build_libpng() {
  done_stamp libpng "$LIBPNG_VERSION" && return
  fetch "https://download.sourceforge.net/libpng/libpng-$LIBPNG_VERSION.tar.xz" "libpng-$LIBPNG_VERSION"
  CFLAGS="$DEP_CFLAGS -DNDEBUG" CPPFLAGS="-I$DEPS/include" LDFLAGS="$LDFLAGS -L$DEPS/lib" \
    ./configure --host=wasm32-wasi --build="$BUILD_TRIPLE" --prefix="$DEPS" --enable-static --disable-shared \
    --disable-tools --disable-tests --disable-hardware-optimizations
  make -j"$NPROC" libpng16.la
  make install-libLTLIBRARIES install-pkgincludeHEADERS install-nodist_pkgincludeHEADERS install-header-links \
    install-pkgconfigDATA install-libpng-pc
  mark_done libpng "$LIBPNG_VERSION"
}

build_libjpeg() {
  done_stamp libjpeg "$LIBJPEG_TURBO_VERSION" && return
  fetch "https://github.com/libjpeg-turbo/libjpeg-turbo/releases/download/$LIBJPEG_TURBO_VERSION/libjpeg-turbo-$LIBJPEG_TURBO_VERSION.tar.gz" "libjpeg-turbo-$LIBJPEG_TURBO_VERSION"
  cmake -S . -B build -DCMAKE_TOOLCHAIN_FILE="$WASI_SDK/share/cmake/wasi-sdk-p1.cmake" -DWASI_SDK_PREFIX="$WASI_SDK" \
    -DCMAKE_C_FLAGS="$DEP_CFLAGS -DNDEBUG" -DCMAKE_INSTALL_PREFIX="$DEPS" -DCMAKE_INSTALL_LIBDIR=lib \
    -DENABLE_SHARED=OFF -DENABLE_STATIC=ON -DWITH_SIMD=OFF -DWITH_TURBOJPEG=OFF -DWITH_TOOLS=OFF -DWITH_TESTS=OFF >/dev/null
  cmake --build build -j"$NPROC"
  cmake --install build
  mark_done libjpeg "$LIBJPEG_TURBO_VERSION"
}

# ICU for intl. Cross-compiling ICU needs a native build of its tools, which
# also builds the data, from ICU's data sources, filtered by
# scripts/icu-filter.json. The data is an archive, whose files package
# icudata shows at /etc/gophper/icu: a static copy would fill every
# instance's memory with it.
build_icu() {
  local stamp
  stamp="$ICU_VERSION-$(shasum "$ROOT/scripts/icu-filter.json" | cut -c1-8)"
  done_stamp icu "$stamp" && return
  local src="$SRC/icu-$ICU_VERSION"
  local url="https://github.com/unicode-org/icu/releases/download/release-$ICU_VERSION"
  rm -rf "$src"
  mkdir -p "$src"
  echo "fetching ICU $ICU_VERSION"
  curl -fsSL --retry 5 --retry-all-errors "$url/icu4c-$ICU_VERSION-sources.tgz" | tar xz -C "$src"
  curl -fsSL --retry 5 --retry-all-errors -o "$src/data.zip" "$url/icu4c-$ICU_VERSION-data.zip"
  rm -rf "$src/icu/source/data"
  unzip -q "$src/data.zip" -d "$src/icu/source"
  local opts=(--disable-tests --disable-samples --disable-extras --disable-layoutex --disable-shared --enable-static
    --with-data-packaging=archive)

  mkdir -p "$src/host"
  (cd "$src/host" && env -u CC -u CXX -u CFLAGS -u CXXFLAGS -u LDFLAGS -u AR -u RANLIB -u NM \
    ICU_DATA_FILTER_FILE="$ROOT/scripts/icu-filter.json" "$src/icu/source/configure" "${opts[@]}" >/dev/null &&
    make -j"$NPROC" >/dev/null)

  mkdir -p "$src/wasm/lib" "$src/wasm/bin"
  cd "$src/wasm"
  # The data file is read with stdio: WASI's
  # emulated mmap has no MAP_SHARED. WASI has no tzname or popen either, and
  # intl's own code reads date.timezone. A header carries the settings, as
  # quotes do not survive configure and make.
  cat > "$src/gophper-icu.h" <<'H'
#define U_ICU_DATA_DEFAULT_DIR "/etc/gophper/icu"
#define U_HAVE_MMAP 0
#define U_HAVE_POPEN 0
#define U_HAVE_TZNAME 0
#define U_HAVE_TIMEZONE 0
#define U_HAVE_TZSET 0
H
  local icu_flags="-DNDEBUG -D_GNU_SOURCE -I$COMPAT/include -include $src/gophper-icu.h"
  CFLAGS="$CFLAGS $icu_flags" CXXFLAGS="$CXXFLAGS -fno-exceptions $icu_flags" \
  LDFLAGS="$LDFLAGS -fno-exceptions" icu_cv_host_frag=mh-linux \
    "$src/icu/source/configure" --host=wasm32-wasi --build="$BUILD_TRIPLE" --with-cross-build="$src/host" \
    "${opts[@]}" --disable-tools --disable-dyload >/dev/null
  for dir in common stubdata i18n; do
    make -C "$dir" -j"$NPROC"
  done
  mkdir -p "$DEPS/include/unicode" "$DEPS/share/icu"
  cp "$src"/icu/source/common/unicode/*.h "$src"/icu/source/i18n/unicode/*.h "$DEPS/include/unicode/"
  cp lib/libicuuc.a lib/libicui18n.a stubdata/libicudata.a "$DEPS/lib/"
  rm -f "$DEPS"/share/icu/*
  cp "$src/host/data/out/icudt${ICU_VERSION%%.*}l.dat" "$DEPS/share/icu/"
  mark_done icu "$stamp"
}

# libbz2: its Makefile builds tools too, so the library's sources are
# compiled here.
build_bzip2() {
  done_stamp bzip2 "$BZIP2_VERSION" && return
  fetch "https://sourceware.org/pub/bzip2/bzip2-$BZIP2_VERSION.tar.gz" "bzip2-$BZIP2_VERSION"
  local objs=()
  for src in blocksort huffman crctable randtable compress decompress bzlib; do
    $CC $DEP_CFLAGS -DNDEBUG -c "$src.c" -o "$src.o"
    objs+=("$src.o")
  done
  rm -f libbz2.a
  "$AR" rcs libbz2.a "${objs[@]}"
  cp libbz2.a "$DEPS/lib/"
  cp bzlib.h "$DEPS/include/"
  mark_done bzip2 "$BZIP2_VERSION"
}

# phpredis, from PECL's GitHub. scripts/build.sh copies it into php-src.
# scripts/ext/phpredis-session.patch follows PHP 8.6's session handler API.
build_phpredis() {
  local patch="$ROOT/scripts/ext/phpredis-session.patch" stamp
  stamp="$PHPREDIS_VERSION-$(shasum "$patch" | cut -c1-8)"
  done_stamp phpredis "$stamp" && return
  fetch "https://github.com/phpredis/phpredis/archive/refs/tags/$PHPREDIS_VERSION.tar.gz" "phpredis-$PHPREDIS_VERSION"
  patch -p1 < "$patch"
  mark_done phpredis "$stamp"
}

# cmake_install builds a CMake project for wasm, static only.
cmake_install() {
  cmake -S . -B wasm-build -DCMAKE_TOOLCHAIN_FILE="$WASI_SDK/share/cmake/wasi-sdk-p1.cmake" -DWASI_SDK_PREFIX="$WASI_SDK" \
    -DCMAKE_C_FLAGS="$DEP_CFLAGS -DNDEBUG" -DCMAKE_CXX_FLAGS="$DEP_CFLAGS -DNDEBUG -fno-exceptions" -DCMAKE_BUILD_TYPE=None \
    -DCMAKE_INSTALL_PREFIX="$DEPS" -DCMAKE_INSTALL_LIBDIR=lib -DCMAKE_PREFIX_PATH="$DEPS" -DCMAKE_FIND_ROOT_PATH="$DEPS" \
    -DBUILD_SHARED_LIBS=OFF "$@" >/dev/null
  cmake --build wasm-build -j"$NPROC"
  cmake --install wasm-build
}

# HTTP/2, for curl.
build_nghttp2() {
  done_stamp nghttp2 "$NGHTTP2_VERSION" && return
  fetch "https://github.com/nghttp2/nghttp2/releases/download/v$NGHTTP2_VERSION/nghttp2-$NGHTTP2_VERSION.tar.xz" "nghttp2-$NGHTTP2_VERSION"
  autotools --enable-lib-only
  mark_done nghttp2 "$NGHTTP2_VERSION"
}

# Content encodings, for curl.
build_brotli() {
  done_stamp brotli "$BROTLI_VERSION" && return
  fetch "https://github.com/google/brotli/archive/refs/tags/v$BROTLI_VERSION.tar.gz" "brotli-$BROTLI_VERSION"
  cmake_install -DBROTLI_DISABLE_TESTS=ON -DBROTLI_BUILD_TOOLS=OFF
  mark_done brotli "$BROTLI_VERSION"
}

# For curl and zip.
build_zstd() {
  done_stamp zstd "$ZSTD_VERSION" && return
  fetch "https://github.com/facebook/zstd/releases/download/v$ZSTD_VERSION/zstd-$ZSTD_VERSION.tar.gz" "zstd-$ZSTD_VERSION"
  cd build/cmake
  cmake_install -DZSTD_BUILD_PROGRAMS=OFF -DZSTD_BUILD_SHARED=OFF -DZSTD_BUILD_TESTS=OFF -DZSTD_MULTITHREAD_SUPPORT=OFF -DZSTD_LEGACY_SUPPORT=OFF
  mark_done zstd "$ZSTD_VERSION"
}

# For zip.
build_xz() {
  done_stamp xz "$XZ_VERSION" && return
  fetch "https://github.com/tukaani-project/xz/releases/download/v$XZ_VERSION/xz-$XZ_VERSION.tar.xz" "xz-$XZ_VERSION"
  autotools --disable-threads --disable-xz --disable-xzdec --disable-lzmadec --disable-lzmainfo --disable-scripts --disable-doc --disable-nls
  mark_done xz "$XZ_VERSION"
}

# For password_hash(). Without threads: it computes the lanes in turn.
build_argon2() {
  done_stamp argon2 "$ARGON2_VERSION" && return
  fetch "https://github.com/P-H-C/phc-winner-argon2/archive/refs/tags/$ARGON2_VERSION.tar.gz" "phc-winner-argon2-$ARGON2_VERSION"
  local objs=()
  # libsodium has an Argon2 and a BLAKE2b of its own with the same names, and
  # with other parameters.
  {
    echo '#ifndef GOPHPER_ARGON2_NAMES'
    echo '#define GOPHPER_ARGON2_NAMES'
    grep -ohE '\b(argon2(i|d|id)?_[a-z0-9_]+|blake2b(_[a-z_]+)?) *\(' include/argon2.h src/blake2/blake2.h | tr -d ' (' | sort -u | sed 's/.*/#define & phc_&/'
    echo '#endif'
  } > names.h
  cat names.h include/argon2.h > argon2.h.new
  mv argon2.h.new include/argon2.h
  for src in argon2 core blake2/blake2b thread encoding ref; do
    $CC $DEP_CFLAGS -DNDEBUG -DARGON2_NO_THREADS -include names.h -Iinclude -Isrc -c "src/$src.c" -o "$(basename "$src").o"
    objs+=("$(basename "$src").o")
  done
  rm -f "$DEPS/lib/libargon2.a"
  "$AR" rcs "$DEPS/lib/libargon2.a" "${objs[@]}"
  cp include/argon2.h "$DEPS/include/"
  cat > "$DEPS/lib/pkgconfig/libargon2.pc" <<PC
prefix=$DEPS

Name: libargon2
Description: Argon2
Version: $ARGON2_VERSION
Libs: -L\${prefix}/lib -largon2
Cflags: -I\${prefix}/include
PC
  mark_done argon2 "$ARGON2_VERSION"
}

# For gd.
build_libwebp() {
  done_stamp libwebp "$LIBWEBP_VERSION" && return
  fetch "https://storage.googleapis.com/downloads.webmproject.org/releases/webp/libwebp-$LIBWEBP_VERSION.tar.gz" "libwebp-$LIBWEBP_VERSION"
  autotools --disable-threading --disable-png --disable-jpeg --disable-tiff --disable-gif --disable-gl --disable-sdl --disable-wic \
    --disable-sse2 --disable-sse4.1 --disable-avx2 --disable-neon --enable-libwebpmux --enable-libwebpdemux
  mark_done libwebp "$LIBWEBP_VERSION"
}

build_freetype() {
  done_stamp freetype "$FREETYPE_VERSION" && return
  fetch "https://download.savannah.gnu.org/releases/freetype/freetype-$FREETYPE_VERSION.tar.xz" "freetype-$FREETYPE_VERSION"
  # It builds a tool for this machine first.
  CC_BUILD=cc autotools --with-zlib=yes --with-png=yes --with-bzip2=no --with-harfbuzz=no --with-brotli=yes
  mark_done freetype "$FREETYPE_VERSION"
}

build_libaom() {
  done_stamp libaom "$LIBAOM_VERSION" && return
  fetch "https://storage.googleapis.com/aom-releases/libaom-$LIBAOM_VERSION.tar.gz" "libaom-$LIBAOM_VERSION"
  # The largest library by far, for images that few read. So it is built for
  # its size, and without what only speeds it up.
  DEP_CFLAGS="$DEP_CFLAGS -Oz" cmake_install -DAOM_TARGET_CPU=generic -DCONFIG_MULTITHREAD=0 -DCONFIG_RUNTIME_CPU_DETECT=0 -DENABLE_DOCS=0 -DENABLE_EXAMPLES=0 \
    -DENABLE_TESTS=0 -DENABLE_TOOLS=0 -DCONFIG_WEBM_IO=0 -DCONFIG_AV1_HIGHBITDEPTH=1 -DCONFIG_REALTIME_ONLY=0 -DCONFIG_OS_SUPPORT=0
  mark_done libaom "$LIBAOM_VERSION"
}

build_libavif() {
  done_stamp libavif "$LIBAVIF_VERSION" && return
  fetch "https://github.com/AOMediaCodec/libavif/archive/refs/tags/v$LIBAVIF_VERSION.tar.gz" "libavif-$LIBAVIF_VERSION"
  cmake_install -DAVIF_CODEC_AOM=SYSTEM -DAVIF_LIBYUV=OFF -DAVIF_LIBSHARPYUV=OFF -DAVIF_BUILD_APPS=OFF -DAVIF_BUILD_TESTS=OFF
  mark_done libavif "$LIBAVIF_VERSION"
}

# For mb_ereg().
build_oniguruma() {
  done_stamp oniguruma "$ONIGURUMA_VERSION" && return
  fetch "https://github.com/kkos/oniguruma/releases/download/v$ONIGURUMA_VERSION/onig-$ONIGURUMA_VERSION.tar.gz" "onig-$ONIGURUMA_VERSION"
  autotools
  mark_done oniguruma "$ONIGURUMA_VERSION"
}

# For xsl.
build_libxslt() {
  done_stamp libxslt "$LIBXSLT_VERSION" && return
  fetch "https://download.gnome.org/sources/libxslt/${LIBXSLT_VERSION%.*}/libxslt-$LIBXSLT_VERSION.tar.xz" "libxslt-$LIBXSLT_VERSION"
  # Its configure finds no vsnprintf(), as wasm checks the type of a call.
  export ac_cv_func_vsnprintf=yes ac_cv_func_vfprintf=yes ac_cv_func_vsprintf=yes ac_cv_func_printf=yes \
    ac_cv_func_sprintf=yes ac_cv_func_fprintf=yes ac_cv_func_snprintf=yes ac_cv_func_sscanf=yes
  autotools --without-python --without-crypto --without-plugins --with-libxml-prefix="$DEPS" --without-debugger
  mark_done libxslt "$LIBXSLT_VERSION"
}

build_tidy() {
  done_stamp tidy "$TIDY_VERSION" && return
  fetch "https://github.com/htacg/tidy-html5/archive/refs/tags/$TIDY_VERSION.tar.gz" "tidy-html5-$TIDY_VERSION"
  # WASI has utime() in the place that POSIX gives it.
  sed -i.bak 's|<sys/utime.h>|<utime.h>|' include/tidyplatform.h
  cmake_install -DBUILD_SHARED_LIB=OFF -DSUPPORT_CONSOLE_APP=OFF -DCMAKE_POLICY_VERSION_MINIMUM=3.5
  mark_done tidy "$TIDY_VERSION"
}

# SFTP and SCP, for curl.
build_libssh2() {
  done_stamp libssh2 "$LIBSSH2_VERSION" && return
  fetch "https://github.com/libssh2/libssh2/releases/download/libssh2-$LIBSSH2_VERSION/libssh2-$LIBSSH2_VERSION.tar.gz" "libssh2-$LIBSSH2_VERSION"
  cmake_install -DCRYPTO_BACKEND=OpenSSL -DBUILD_EXAMPLES=OFF -DBUILD_TESTING=OFF -DENABLE_ZLIB_COMPRESSION=ON
  mark_done libssh2 "$LIBSSH2_VERSION"
}

# The numbers of gmp. compat/gmp.h is GMP's interface on top of it, as GMP
# itself is under the LGPL.
build_libtommath() {
  done_stamp libtommath "$LIBTOMMATH_VERSION" && return
  fetch "https://github.com/libtom/libtommath/releases/download/v$LIBTOMMATH_VERSION/ltm-$LIBTOMMATH_VERSION.tar.xz" "libtommath-$LIBTOMMATH_VERSION"
  # compat/gophper_gmp.c is GMP's interface over it, and allocates.
  local flags=(-DNDEBUG -DMP_FIXED_CUTOFFS -DMP_NO_ZERO_ON_FREE -DMP_USE_MEMSET -DMP_MALLOC=gophper_gmp_malloc
    -DMP_REALLOC=gophper_gmp_realloc -DMP_CALLOC=gophper_gmp_calloc -DMP_FREE=gophper_gmp_free)
  local objs=()
  for src in *mp_*.c; do
    $CC $DEP_CFLAGS "${flags[@]}" -I. -c "$src" -o "${src%.c}.o" &
    objs+=("${src%.c}.o")
  done
  wait
  rm -f "$DEPS/lib/libtommath.a"
  "$AR" rcs "$DEPS/lib/libtommath.a" "${objs[@]}"
  cp tommath.h "$DEPS/include/"
  mark_done libtommath "$LIBTOMMATH_VERSION"
}

# For the yaml extension.
build_libyaml() {
  done_stamp libyaml "$LIBYAML_VERSION" && return
  fetch "https://github.com/yaml/libyaml/archive/refs/tags/$LIBYAML_VERSION.tar.gz" "libyaml-$LIBYAML_VERSION"
  cmake_install -DBUILD_TESTING=OFF -DCMAKE_POLICY_VERSION_MINIMUM=3.5
  mark_done libyaml "$LIBYAML_VERSION"
}

# For the ldap extension.
build_openldap() {
  done_stamp openldap "$OPENLDAP_VERSION" && return
  fetch "https://www.openldap.org/software/download/OpenLDAP/openldap-release/openldap-$OPENLDAP_VERSION.tgz" "openldap-$OPENLDAP_VERSION"
  # Its configure runs a test program for select(), and checks for functions
  # that are in compat/.
  export ac_cv_func_memcmp_working=yes ac_cv_func_select=yes ac_cv_func_poll=yes ac_cv_func_socket=yes ac_cv_func_getaddrinfo=yes ac_cv_func_getnameinfo=yes \
    ac_cv_func_gai_strerror=yes ac_cv_func_inet_ntop=yes \
    ac_cv_func_vsnprintf=yes ac_cv_func_snprintf=yes ac_cv_func_vprintf=yes ac_cv_func_hstrerror=yes ac_cv_func_getpwuid=yes
  CFLAGS="$DEP_CFLAGS -DNDEBUG" CPPFLAGS="-I$DEPS/include" LDFLAGS="$LDFLAGS -L$DEPS/lib" PKG_CONFIG_LIBDIR="$DEPS/lib/pkgconfig" PKG_CONFIG_PATH="" \
    ./configure --host=wasm32-wasi --build="$BUILD_TRIPLE" --prefix="$DEPS" --enable-static --disable-shared \
    --with-yielding-select=yes --without-threads --without-cyrus-sasl --with-tls=openssl --disable-slapd --disable-syslog --enable-ipv6
  make -C include
  make -C libraries/liblber -j"$NPROC" liblber.la
  make -C libraries/libldap -j"$NPROC" libldap.la
  # Not make install, which wants the tools as well.
  cp include/{lber,lber_types,ldap,ldap_cdefs,ldap_features,ldap_schema,ldap_utf8,ldif}.h "$DEPS/include/"
  cp libraries/liblber/.libs/liblber.a libraries/libldap/.libs/libldap.a "$DEPS/lib/"
  cp libraries/liblber/lber.pc libraries/libldap/ldap.pc "$DEPS/lib/pkgconfig/"
  mark_done openldap "$OPENLDAP_VERSION"
}

# For the memcached extension.
build_libmemcached() {
  done_stamp libmemcached "$LIBMEMCACHED_VERSION" && return
  fetch "https://github.com/awesomized/libmemcached/archive/refs/tags/$LIBMEMCACHED_VERSION.tar.gz" "libmemcached-$LIBMEMCACHED_VERSION"
  # The command line tools do not link without compat/.
  sed -i.bak '/add_subdirectory(bin)/d' src/CMakeLists.txt
  cmake_install -DBUILD_TESTING=OFF -DBUILD_DOCS=OFF -DENABLE_SASL=OFF -DENABLE_MEMASLAP=OFF -DENABLE_HASH_HSIEH=ON
  # What a static library needs is missing there.
  sed -i.bak 's/-lmemcached -lmemcachedutil/-lmemcachedutil -lmemcached -lhashkit/' "$DEPS/lib/pkgconfig/libmemcached.pc"
  mark_done libmemcached "$LIBMEMCACHED_VERSION"
}

# The sources of the extensions in PECL. scripts/build.sh puts them in php-src.
build_pecl() {
  local name repo tag
  for entry in "${PECL[@]}"; do
    read -r name repo tag <<< "$entry"
    done_stamp "pecl_$name" "$tag" && continue
    fetch "https://github.com/$repo/archive/$tag.tar.gz" "${repo#*/}-${tag#v}"
    rm -rf "$BUILD/pecl/$name"
    mkdir -p "$BUILD/pecl"
    cp -R . "$BUILD/pecl/$name"
    mark_done "pecl_$name" "$tag"
  done
}

# curl comes after libtommath and icu: compat_link needs their headers.
libs=("$@")
[[ ${#libs[@]} -gt 0 ]] || libs=(zlib bzip2 zstd xz brotli libxml2 libxslt sqlite openssl libpq libsodium libzip nghttp2 libssh2 libtommath icu curl
  libpng libjpeg libwebp freetype libaom libavif oniguruma tidy argon2 libyaml openldap libmemcached phpredis pecl)
for lib in "${libs[@]}"; do
  ( "build_$lib" )
done
ls -lh "$DEPS/lib"/*.a
