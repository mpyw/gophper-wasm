# Source this to get the wasi-sdk cross toolchain environment.
# Versions are pinned here.
PHP_TAG="php-8.6.0"
WASI_SDK_VERSION="34.0"
# clang runs wasm-opt from PATH after linking, so its version shapes the output.
BINARYEN_VERSION="133"
# Libraries built by scripts/deps.sh.
ZLIB_VERSION="1.3.2"
LIBXML2_VERSION="2.15.4"
OPENSSL_VERSION="4.0.3"
SQLITE_VERSION="3530400" # 3.53.4, as sqlite.org numbers its downloads
SQLITE_YEAR="2026"
POSTGRES_VERSION="18.6" # only libpq is built
SODIUM_VERSION="1.0.22"
LIBZIP_VERSION="1.11.4"
CURL_VERSION="8.22.0"
LIBPNG_VERSION="1.6.58"
LIBJPEG_TURBO_VERSION="3.2.0"
ICU_VERSION="78.3"
BZIP2_VERSION="1.0.8"
PHPREDIS_VERSION="6.3.0"
NGHTTP2_VERSION="1.72.0"
BROTLI_VERSION="1.2.1"
ZSTD_VERSION="1.6.0"
XZ_VERSION="5.8.5"
ARGON2_VERSION="20190702"
LIBWEBP_VERSION="1.6.0"
FREETYPE_VERSION="2.15.0"
LIBAOM_VERSION="3.15.3"
LIBAVIF_VERSION="1.4.2"
ONIGURUMA_VERSION="6.9.10"
LIBXSLT_VERSION="1.1.45"
TIDY_VERSION="5.8.0"
LIBSSH2_VERSION="1.11.1"
LIBTOMMATH_VERSION="1.3.0"
LIBYAML_VERSION="0.2.4"
OPENLDAP_VERSION="2.7.2" # only libldap and liblber are built
LIBMEMCACHED_VERSION="1.1.4"
# Extensions from PECL, built in like PHP's own: name, repository and tag,
# or a commit where no release builds with this PHP.
PECL=(
  "apcu krakjoe/apcu v5.2.0"
  "ast nikic/php-ast v1.1.4"
  "ds php-ds/ext-ds v2.0.0"
  "igbinary igbinary/igbinary 3.2.16"
  "memcached php-memcached-dev/php-memcached v3.4.0"
  "msgpack msgpack/msgpack-php v3.0.1"
  "pcov krakjoe/pcov 3795c08561d69ca7f55f693492de59a65a6a182d"
  "xdebug xdebug/xdebug 61a5212380bbd6f4f173ac4b869ba43fc8f5168f"
  "yaml php/pecl-file_formats-yaml 2.3.0"
)
# Translates the binary to Go, on the Go version it supports. See
# scripts/translate.sh.
WASM2GO_VERSION="v0.9.1"
WASM2GO_TOOLCHAIN="go1.26.8"

# The compat/ sources, and the calls they take over with --wrap.
COMPAT_SOURCES=(gophper_compat gophper_net gophper_dl gophper_fd gophper_proc gophper_sys gophper_dns gophper_signal gophper_fiber gophper_ipc gophper_gmp gophper_locale gophper_gettext gophper_readline gophper_sqlite)
COMPAT_WRAPS=(read write readv writev recv send close poll select fcntl ioctl accept accept4 shutdown
  fstat lseek __wasilibc_tell ftruncate fsync fdatasync futimens isatty fstatvfs fdopendir dup dup2 dup3
  open pipe pipe2 uname gethostname stat lstat access chmod fchmod raise signal mmap mkdir inet_ntop
  setlocale localeconv nl_langinfo __nl_langinfo_l strcoll sysconf getrusage chdir __wasilibc_find_relpath_alloc
  utime strptime pathconf statvfs)

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# Work directories, all ignored by Git.
PHP_SRC="$ROOT/php-src"
BUILD="$ROOT/.build"
# Where scripts/deps.sh installs the libraries.
DEPS="$BUILD/deps"
case "$(uname -m)" in
  arm64 | aarch64) WASI_SDK_ARCH=arm64 ;;
  *) WASI_SDK_ARCH=x86_64 ;;
esac
case "$(uname -s)" in
  Darwin) WASI_SDK_OS=macos ;;
  *) WASI_SDK_OS=linux ;;
esac
export WASI_SDK="$ROOT/.tools/wasi-sdk-$WASI_SDK_VERSION-$WASI_SDK_ARCH-$WASI_SDK_OS"
BINARYEN="$ROOT/.tools/binaryen-version_$BINARYEN_VERSION"
export PATH="$BINARYEN/bin:$PATH"
NPROC="$(getconf _NPROCESSORS_ONLN)"
# configure's --build. The binaries do not depend on it.
case "$(uname -s)" in
  Darwin) BUILD_TRIPLE="$(uname -m)-apple-darwin" ;;
  *) BUILD_TRIPLE="$(uname -m)-pc-linux-gnu" ;;
esac

# php-src needs bison >= 3.0; macOS ships 2.3.
if command -v brew >/dev/null && [[ -d "$(brew --prefix bison 2>/dev/null)/bin" ]]; then
  export PATH="$(brew --prefix bison)/bin:$PATH"
fi

SYSROOT="$WASI_SDK/share/wasi-sysroot"
export CC="$WASI_SDK/bin/clang --target=wasm32-wasip1 --sysroot=$SYSROOT"
export CXX="$WASI_SDK/bin/clang++ --target=wasm32-wasip1 --sysroot=$SYSROOT"
export AR="$WASI_SDK/bin/llvm-ar" RANLIB="$WASI_SDK/bin/llvm-ranlib" NM="$WASI_SDK/bin/llvm-nm"

WASI_EMU="-D_WASI_EMULATED_SIGNAL -D_WASI_EMULATED_PROCESS_CLOCKS -D_WASI_EMULATED_MMAN -D_WASI_EMULATED_GETPID"
# setjmp/longjmp through exception handling, in the legacy encoding: wasm2go
# reads only that one.
SJLJ="-mllvm -wasm-enable-sjlj -mllvm -wasm-use-legacy-eh=true"
# Source paths in the binaries (__FILE__, debug info) start at the repository,
# so they do not depend on where it is checked out.
PREFIX_MAP="-ffile-prefix-map=$ROOT=."
export CFLAGS="-O2 $WASI_EMU $SJLJ $PREFIX_MAP"
export CXXFLAGS="$CFLAGS"
export LDFLAGS="-lwasi-emulated-signal -lwasi-emulated-process-clocks -lwasi-emulated-mman -lwasi-emulated-getpid -lsetjmp -Wl,--max-memory=4294967296 -Wl,-z,stack-size=8388608"
