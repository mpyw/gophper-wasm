---
name: c-libraries
description: Add a C library or an extension to gophper-wasm, or change how one is built. Use before editing scripts/deps.sh, the extensions in scripts/build.sh, licenses/, or ICU, OpenSSL, curl, libpq and the other libraries' flags.
---

# C libraries and extensions

| Kind | Built by |
| --- | --- |
| A library, such as OpenSSL | `scripts/deps.sh` |
| An extension, such as curl | A `--with-` or `--enable-` flag in `scripts/build.sh` |
| A PECL extension, such as redis | Fetched by `scripts/deps.sh`, and copied into `php-src/ext/` by `scripts/build.sh` |

> [!IMPORTANT]
> All of it is linked into every program that imports gophper.
> Take only permissive licenses, and look at the size: a Go module may be 500 MB at most, and this one is over 400.

## Add a library

1. Pin its version in `scripts/env.sh`.
2. Write `build_NAME` in `scripts/deps.sh`, as the others are: `done_stamp` first, `fetch`, a static cross build with `DEP_CFLAGS`, then `mark_done`. Add NAME to the default list at the bottom.
3. Build it with `-DNDEBUG`, and C++ with `-fno-exceptions`.
4. Check it does not use thread-local storage: `llvm-objdump -d -r lib.a | grep __tls_base` prints nothing.
5. Add its license to `scripts/licenses.sh`, run it, and add a row to README's license table.
6. Add its version to README's "Versions inside" table. No other place in either README names a version.

## Rejected designs

| Idea | Why not |
| --- | --- |
| ICU's data linked in | Static data is part of every instance's memory, 33 MB each, even when no script uses intl. The archive file is read only when needed. |
| Passing ICU's `-D` settings through `CPPFLAGS` | The quotes of `U_ICU_DATA_DEFAULT_DIR` did not survive configure and make, and ICU found no data. A force-included header carries them. |
| ICU reading its data with mmap | It asks for `MAP_SHARED`, which wasi's emulated mmap lacks. `U_HAVE_MMAP=0` reads the file instead. |
| phpredis without its session handler | `session.save_handler=redis` in php.ini is common outside frameworks. `scripts/ext/phpredis-session.patch` follows PHP 8.6's `zend_string` save path, and `scripts/ext/phpredis.h` maps the other removed APIs. |
| ICU's full data | 33 MB. `scripts/icu-filter.json` keeps English and Japanese, 13 MB. ICU's host build makes the data from its sources. |
| Committing the binaries without `licenses/` | Whoever distributes them must pass on the licenses. Run `scripts/licenses.sh` after a version in `env.sh` changes, and update README's table. |
| Running a library's configure with compat force-included | configure declares each function it checks, such as `char connect();`, which conflicts. `scripts/deps.sh` links its tests against compat objects (`compat_link`) and force-includes the header only in `make`. |
| `_GNU_SOURCE` for OpenSSL | OpenSSL then expects the GNU `strerror_r`, and wasi-libc (musl) has the POSIX one. `scripts/deps.sh` drops it for OpenSSL only. |
| OpenSSL with QUIC | PHP does not use QUIC, and `ssl/rio` would need `socketpair` from the host. |
| zlib's own `make` on a Mac | Its configure picks macOS `libtool`, which writes an empty archive from wasm objects. `scripts/deps.sh` passes `llvm-ar`. |
| Overriding configure's `EXTRA_LIBS` in `make` | It drops `-lxml2 -lssl` and the rest. `scripts/build.sh` appends to it. |
| No `openssl.cnf` | `openssl_pkey_new()` fails without one. `ssl/` ships it and the CA bundle, mounted at OPENSSLDIR. |
| libpq with configure's `PTHREAD_CFLAGS` (`-pthread`) | It enables wasm atomics, so libpq reads `errno` as thread-local, through `__tls_base`. wasi-libc's `errno` is a plain global. `PQconnectdb` crashed on its first `errno = 0`, with an out-of-bounds access. `scripts/deps.sh` empties `PTHREAD_CFLAGS`. Check a new library with `llvm-objdump -d -r lib.a \| grep __tls_base`. |
