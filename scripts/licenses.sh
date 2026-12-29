#!/usr/bin/env bash
# Collect the licenses of everything in the binaries into licenses/.
# Run it after scripts/deps.sh, when a version in env.sh changes.
set -euo pipefail

. "$(dirname "$0")/env.sh"
SRC="$BUILD/deps-src"
OUT="$ROOT/licenses"
rm -rf "$OUT"
mkdir -p "$OUT"

copy() { # name file
  cp "$2" "$OUT/$1.txt"
}
fetch() { # name url
  curl -fsSL --retry 5 --retry-all-errors -o "$OUT/$1.txt" "$2"
}

copy php "$PHP_SRC/LICENSE"
# libmbfl and libbcmath, which PHP's mbstring and bcmath contain.
copy lgpl-2.1 "$PHP_SRC/ext/mbstring/libmbfl/LICENSE"
copy zlib "$SRC/zlib-$ZLIB_VERSION/LICENSE"
copy libxml2 "$SRC/libxml2-$LIBXML2_VERSION/Copyright"
copy openssl "$SRC/openssl-$OPENSSL_VERSION/LICENSE.txt"
copy postgresql "$SRC/postgresql-$POSTGRES_VERSION/COPYRIGHT"
copy curl "$SRC/curl-$CURL_VERSION/COPYING"
copy libsodium "$SRC/libsodium-$SODIUM_VERSION/LICENSE"
copy libzip "$SRC/libzip-$LIBZIP_VERSION/LICENSE"
copy libpng "$SRC/libpng-$LIBPNG_VERSION/LICENSE"
copy libjpeg-turbo "$SRC/libjpeg-turbo-$LIBJPEG_TURBO_VERSION/LICENSE.md"
copy icu "$SRC/icu-$ICU_VERSION/icu/LICENSE"
copy bzip2 "$SRC/bzip2-$BZIP2_VERSION/LICENSE"
copy phpredis "$SRC/phpredis-$PHPREDIS_VERSION/LICENSE"
copy nghttp2 "$SRC/nghttp2-$NGHTTP2_VERSION/COPYING"
copy brotli "$SRC/brotli-$BROTLI_VERSION/LICENSE"
copy zstd "$SRC/zstd-$ZSTD_VERSION/LICENSE"
copy xz "$SRC/xz-$XZ_VERSION/COPYING.0BSD"
copy argon2 "$SRC/phc-winner-argon2-$ARGON2_VERSION/LICENSE"
cat "$SRC/libwebp-$LIBWEBP_VERSION/COPYING" "$SRC/libwebp-$LIBWEBP_VERSION/PATENTS" > "$OUT/libwebp.txt"
cp "$SRC/freetype-$FREETYPE_VERSION/docs/FTL.TXT" "$OUT/freetype.txt"
cat "$SRC/libaom-$LIBAOM_VERSION/LICENSE" "$SRC/libaom-$LIBAOM_VERSION/PATENTS" > "$OUT/libaom.txt"
copy libavif "$SRC/libavif-$LIBAVIF_VERSION/LICENSE"
copy oniguruma "$SRC/onig-$ONIGURUMA_VERSION/COPYING"
copy libxslt "$SRC/libxslt-$LIBXSLT_VERSION/Copyright"
copy tidy "$SRC/tidy-html5-$TIDY_VERSION/README/LICENSE.txt"
copy libssh2 "$SRC/libssh2-$LIBSSH2_VERSION/COPYING"
copy libtommath "$SRC/libtommath-$LIBTOMMATH_VERSION/LICENSE"
copy libyaml "$SRC/libyaml-$LIBYAML_VERSION/License"
copy openldap "$SRC/openldap-$OPENLDAP_VERSION/LICENSE"
copy libmemcached "$SRC/libmemcached-$LIBMEMCACHED_VERSION/LICENSE"
# The extensions from PECL.
for ext in apcu ast ds igbinary memcached msgpack pcov xdebug yaml; do
  for name in LICENSE COPYING; do
    if [[ -f "$PHP_SRC/ext/$ext/$name" ]]; then copy "$ext" "$PHP_SRC/ext/$ext/$name"; fi
  done
done
copy fastlz "$PHP_SRC/ext/memcached/fastlz/LICENSE"
# What else PHP has with a license of its own.
copy lexbor "$PHP_SRC/ext/lexbor/LICENSE"
copy uriparser "$PHP_SRC/ext/uri/uriparser/COPYING.BSD-3-Clause"
copy timelib "$PHP_SRC/ext/date/lib/LICENSE.rst"
copy libmagic "$PHP_SRC/ext/fileinfo/libmagic/LICENSE"
copy libavifinfo "$PHP_SRC/ext/standard/libavifinfo/LICENSE"
# SQLite is in the public domain, and says so in each source file.
printf '%s\n' "SQLite is in the public domain. See https://sqlite.org/copyright.html" > "$OUT/sqlite.txt"

# Not in any source tarball here.
fetch libgd "https://raw.githubusercontent.com/libgd/libgd/master/COPYING"
fetch wasi-libc "https://raw.githubusercontent.com/WebAssembly/wasi-libc/main/LICENSE"
fetch wasi-libc-mit "https://raw.githubusercontent.com/WebAssembly/wasi-libc/main/LICENSE-MIT"
fetch llvm "https://raw.githubusercontent.com/llvm/llvm-project/main/libcxx/LICENSE.TXT"
# Its runtime is in php/base.
fetch wasm2go "https://raw.githubusercontent.com/goccy/wasm2go/$WASM2GO_VERSION/LICENSE"
# gd_path_arc.c, from cairo.
fetch mpl-1.1 "https://www.mozilla.org/media/MPL/1.1/index.txt"
fetch mpl-2.0 "https://www.mozilla.org/media/MPL/2.0/index.txt"

ls "$OUT"
