<div align="center">

<img src=".github/assets/icon.png" width="200" alt="A Go gopher and a purple elephant in mechanical sunglasses, leaping out of a hexagon">

# gophper-wasm

PHP as Go code: php-src, compiled to WebAssembly and translated to Go.

[![Build](https://github.com/mpyw/gophper-wasm/actions/workflows/build.yml/badge.svg)](https://github.com/mpyw/gophper-wasm/actions/workflows/build.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/mpyw/gophper-wasm.svg)](https://pkg.go.dev/github.com/mpyw/gophper-wasm)

</div>

[gophper](https://github.com/mpyw/gophper) runs this code.
That is how gophper runs PHP from Go with no cgo.

> [!NOTE]
> **Despite the name, this module holds Go code, not Wasm.** [wasm2go](https://github.com/goccy/wasm2go) translated it.
>
> | Version | What it holds |
> | --- | --- |
> | v0.3.0 and later | Go code. It needs no Wasm runtime. |
> | Up to v0.2.5 | Wasm files, for a runtime such as wazero |

> [!WARNING]
> This is an experiment. The ABI and the Go API will change, and PHP may be a release candidate.

> [!TIP]
> **To run PHP, use gophper, not this module.**
> This module only holds the interpreter.
> You need it directly only to write your own host, or to rebuild PHP.

> [!CAUTION]
> **main and the other branches do not hold the Go code.** Only release tags, such as `v0.0.0`, carry it.
> Depend on a tag: `go get github.com/mpyw/gophper-wasm@latest`, or a version such as `@v0.0.0`.
> `@main` or a commit hash gets the sources alone, and the package does not build.
> To work from a branch, build it first. See [Rebuild it](#rebuild-it).

## In one table

| Question | Answer |
| --- | --- |
| What is inside? | The `php` CLI and `php-cgi`, as one Go package with assembly for amd64 and arm64. Built from php-src with a few small patches. |
| Do I need a C compiler to use it? | No. Each release tag carries the generated code. `go get` is enough. |
| Does it run on its own? | No. It needs host functions, the interface `base.GophperImports`. [ABI.md](ABI.md) lists them. |
| Which PHP version? | See [Versions inside](#versions-inside), or the constant `PHPVersion`. |
| Which extensions? | See [What is built in](#what-is-built-in). PDO with MySQL, PostgreSQL and SQLite is included. |

## Use it from Go

```sh
go get github.com/mpyw/gophper-wasm
```

```go
import "github.com/mpyw/gophper-wasm/php"

m := php.NewWithWASI(wasi, host) // a fresh PHP
defer php.ReleaseMemory(m)
php.Start(m) // runs it, and panics with *base.WasiExitError at exit()
```

| Name | Kind | What it is |
| --- | --- | --- |
| `php` | package | PHP. wasm2go generates it. |
| `php/base` | package | Its memory, WASI, and the interfaces a host implements |
| `FlagsOf(m)` | function | The addresses of the interrupt flags |
| `SSL` | `fs.FS` | `openssl.cnf` and Mozilla's CA bundle. A host mounts it at `/etc/gophper/ssl`. |
| `ICU` | `fs.FS` | ICU's data, for intl. A host mounts it at `/etc/gophper/icu`. |
| `PHPVersion` | constant | The php-src release it was built from |
| `Digest` | constant | Identifies the build |
| `ABIVersion` | constant | The version of the contract with the host |

> [!IMPORTANT]
> A host must compare `ABIVersion` with the version it implements.
> If they differ, it must refuse to run PHP.
> gophper does this.

## What is built in

The CLI and php-cgi have the same extensions. No other can be loaded.

| Area | Extensions |
| --- | --- |
| Core | Core, date, hash, json, pcre, random, Reflection, SPL, standard, Zend OPcache |
| Text | ctype, gettext, iconv, mbstring, readline, tokenizer |
| Data | bcmath, calendar, dba, ds, exif, fileinfo, bz2, filter, gmp, igbinary, lexbor, msgpack, uri, yaml, zip, zlib |
| XML and HTML | dom, libxml, SimpleXML, soap, tidy, xml, xmlreader, xmlwriter, xsl |
| Crypto | openssl, sodium |
| Database | PDO, pdo_mysql, pdo_pgsql, pdo_sqlite, mysqli, mysqlnd, pgsql, redis, sqlite3 |
| Network | curl, ftp, ldap, memcached, sockets |
| Images and languages | gd (AVIF, BMP, GIF, JPEG, PNG, WebP and TrueType fonts), intl |
| Processes | pcntl, posix, shmop, sysvmsg, sysvsem, sysvshm |
| Other | apcu, ast, pcov and Xdebug (both off by default), Phar, session |

These C libraries are linked in:

| Library | Built without |
| --- | --- |
| zlib | |
| libxml2 | Threads, modules, HTTP, ICU |
| SQLite | On the BSDs, WAL. Loadable extensions. |
| OpenSSL | Assembly, threads, QUIC, dynamic loading |
| libpq | Threads, GSSAPI, LDAP, zlib, ICU |
| libcurl | HTTP/3, IDN, LDAP, Kerberos, the public suffix list |
| ICU | |
| libzip | |
| libpng, libjpeg-turbo, libaom, libwebp | Assembly |
| libaom, libwebp | Threads |
| FreeType | HarfBuzz, bzip2 |
| libsodium | Assembly, threads |
| bzip2 | |
| libldap | SASL, threads |
| libmemcached | SASL |
| phpredis | igbinary, msgpack, compression. It is patched for PHP 8.6, and for 64-bit integers. |

> [!NOTE]
> gmp does not use GMP, which is under the LGPL. It uses LibTomMath, through `compat/gophper_gmp.c`.
> readline and gettext do not use GNU's libraries either. `compat/` has its own.

### Versions inside

Every version is pinned in `scripts/env.sh`. This table follows it.

| Component | Version | In |
| --- | --- | --- |
| PHP (php-src) | 8.6.0 | PHP |
| zlib | 1.3.2 | PHP |
| libxml2 | 2.15.4 | PHP |
| SQLite | 3.53.4 | PHP |
| OpenSSL | 4.0.3 | PHP |
| libpq | PostgreSQL 18.6 | PHP |
| libcurl | 8.22.0 | PHP |
| libsodium | 1.0.22 | sodium |
| libzip | 1.11.4 | zip |
| libpng | 1.6.58 | gd |
| libjpeg-turbo | 3.2.0 | gd |
| ICU | 78.3 | intl |
| bzip2 | 1.0.8 | bz2, zip |
| nghttp2 | 1.72.0 | curl |
| libssh2 | 1.11.1 | curl |
| Brotli | 1.2.1 | curl |
| Zstandard | 1.6.0 | curl, zip |
| XZ Utils | 5.8.5 | zip |
| Argon2 | 20190702 | `password_hash()` |
| libwebp | 1.6.0 | gd |
| FreeType | 2.15.0 | gd |
| libaom | 3.15.3 | gd |
| libavif | 1.4.2 | gd |
| Oniguruma | 6.9.10 | mbstring |
| libxslt | 1.1.45 | xsl |
| HTML Tidy | 5.8.0 | tidy |
| LibTomMath | 1.3.0 | gmp |
| LibYAML | 0.2.4 | yaml |
| phpredis | 6.3.0 | redis |
| APCu | 5.2.0 | apcu |
| php-ast | 1.1.4 | ast |
| ext-ds | 2.0.0 | ds |
| igbinary | 3.2.16 | igbinary |
| msgpack-php | 3.0.1 | msgpack |
| PCOV | Commit 3795c08 | pcov |
| pecl-yaml | 2.3.0 | yaml |
| OpenLDAP | 2.7.2 | ldap |
| libmemcached-awesome | 1.1.4 | memcached |
| php-memcached | 3.4.0 | memcached |
| Xdebug | Commit 61a5212, for PHP 8.6 | xdebug |
| Mozilla's CA certificates | 2026-10-20 | `ssl/cert.pem` |
| wasi-sdk | 34.0 | The toolchain |
| binaryen | 133 | The toolchain |
| wasm2go | 0.9.1 | The toolchain, and `php/base` |

## How it differs from native PHP

| Area | Behavior |
| --- | --- |
| `PHP_OS`, `php_uname()` | The host's. On Windows, `WASI`. |
| Fibers | Work. The host switches the stacks, since wasm code cannot. |
| Processes | `proc_open()`, `exec()`, `popen()` and the rest work. The host starts the child with Go's `os/exec`. |
| Users, groups, permissions and locks | The host's. `posix_getuid()`, `fileperms()`, `chmod()` and `flock()` ask the host. |
| Signals | The host passes them in. `pcntl_signal()` handlers, `pcntl_alarm()` and masks work. `max_execution_time` uses the host's timer. |
| Sockets and DNS | Work. The host does them, through Go's `net` package. |
| `random_bytes()` | Reads WASI's `random_get`, not `/dev/urandom` |
| php.ini | Read from `/etc/gophper`. The host provides that directory. |
| `extension=` lines | One for a built-in extension does nothing. Any other warns. |
| Deep recursion | `Maximum call stack size` at 8 MB of stack. Freeing data nested over about 100,000 levels deep traps, where native PHP crashes. |

## Releases

The module's version is not PHP's version. Read `PHPVersion` for that.

| Change | Version bump |
| --- | --- |
| `ABIVersion` changes | Minor, while below v1 |
| Anything else, such as a new php-src release | Patch |

To release, run the `build` workflow on main by hand, with the version, such as `v0.0.0`.
It builds and tests from scratch.
Then it commits the sources and the generated code as an orphan commit, and pushes only its tag.

| Ref | Holds |
| --- | --- |
| `main` and other branches | The sources |
| A tag, such as `v0.0.0` | The sources and the generated code, in a commit of its own. Its message names the source commit. |

> [!NOTE]
> A release commit has no parent, and no branch contains it.
> A clone of main with `git clone --single-branch --no-tags` downloads no generated code.

## Rebuild it

CI builds PHP from scratch on every push, and tests it on Linux and Windows.
Build locally to try a change before you push it.
The build runs on macOS and Linux.

### Steps

```sh
brew install bison re2c autoconf pkgconf   # macOS
sudo apt install bison re2c autoconf pkgconf   # Debian, Ubuntu
scripts/fetch.sh             # 1. download wasi-sdk, binaryen and php-src, apply patches/
scripts/deps.sh              # 2. build the C libraries
scripts/build.sh             # 3. build PHP, write version.go and icu/
scripts/translate.sh         # 4. translate it to Go, write php/
```

The outputs, `php-src/`, `.build/` and `.tools/` are ignored by Git.
Branches hold only the sources, so the Go package builds only after these steps.

| Script | What it does | Writes |
| --- | --- | --- |
| `scripts/env.sh` | Pins every version. The other scripts read it. | Nothing |
| `scripts/fetch.sh` | Downloads wasi-sdk and binaryen, and clones php-src. `--force` clones again. | `.tools/`, `php-src/` |
| `scripts/deps.sh [lib...]` | Builds the libraries. A library already built is skipped. | `.build/deps/` |
| `scripts/build.sh` | Configures and builds PHP. `--reconfigure` runs configure again. | `.build/php.wasm`, `icu/`, `version.go` |
| `scripts/translate.sh` | Guards the recursion (`scripts/stackguard`) and runs wasm2go. It takes 7 minutes and 9 GB of memory. | `php/` |
| `scripts/export-patches.sh` | Saves your changes in `php-src/` | `patches/` |
| `scripts/licenses.sh` | Collects the licenses of every component, after `scripts/deps.sh` | `licenses/` |

### Changing php-src

1. Edit the files in `php-src/`.
2. Put a comment with `GOPHPER:` next to each change.
3. Run `scripts/export-patches.sh`.

> [!WARNING]
> `scripts/export-patches.sh` refuses a change without a `GOPHPER:` marker.
> The marker lets you find every change with `grep GOPHPER:`.

## How the build works

php-src is built with [wasi-sdk](https://github.com/WebAssembly/wasi-sdk).
`setjmp` and `longjmp` use WebAssembly exception handling, in the legacy encoding.
[wasm2go](https://github.com/goccy/wasm2go) then translates the module to Go and assembly.
Two directories hold every difference from php-src.

### patches/

| Patch | What it changes |
| --- | --- |
| `0001-configure-wasi.patch` | configure leaves the switching of fibers to `compat/` |
| `0002-zend-fibers-through-go-host.patch` | A fiber's stack is a plain block, and the host hears when it ends |
| `0003-zend-alloc-aligned-alloc-on-wasi.patch` | Zend's allocator uses `aligned_alloc()`. WASI's emulated `mmap` cannot align or partially unmap. |
| `0004-zend-timeout-through-go-host.patch` | The execution timer goes to the host. WASI has no signals. |
| `0005-random-from-wasi-random-get.patch` | `random_bytes()` uses WASI's `random_get` |
| `0007-standard-functions-on-wasi.patch` | configure enables `fnmatch()` and the DNS functions, which wasi-libc or compat/ have |
| `0008-zend-signals-through-go-host.patch` | Zend's interrupt check takes the signals the host marked pending |
| `0010-extensions-from-go-host.patch` | Registers the PHP extensions the host writes in Go, after the built-in ones start |
| `0011-opcache-lock-file-on-wasi.patch` | opcache's lock file takes no record locks. WASI has none, and the shared memory never leaves the instance. |
| `0012-openssl-listen-failure.patch` | Fixes `ssl://` and `tls://` servers, which took a failed `listen()` for success |
| `0013-listen-error-text.patch` | A failed `listen()` says why. The host binds a TCP socket only when it listens. An accepted socket blocks, as on Linux. |
| `0014-yield-to-the-go-scheduler.patch` | The interrupt check calls the host's `yield` every 65536 times. Go cannot preempt the translated code. |
| `0015-stack-limit-on-wasi.patch` | PHP's stack limit knows WASI's stack, so endless recursion is an `Error` |
| `0016-extension-lines-for-built-in-extensions.patch` | A line such as `extension=intl` does nothing, as intl is built in |
| `0017-64-bit-integers.patch` | PHP's `int` has 64 bits, as on any other server. WebAssembly has 64-bit registers, but C's `long` has 32 bits. |
| `0018-64-bit-integers-in-dates.patch` | The same in the date library |
| `0019-64-bit-integers-in-filters.patch` | `FILTER_VALIDATE_INT` reads 64 bits |
| `0020-curl-size-delivered.patch` | Fixes `CURLINFO_SIZE_DELIVERED`, which wrote 8 bytes into a C `long` |
| `0021-lengths-in-strings.patch` | String functions take a length or an offset above 4 GB, which C's 32-bit `size_t` cannot hold. `substr($s, 0, 2**32 + 1)` is the whole string, not one byte. |
| `0022-lengths-in-mbstring.patch` | The same in mbstring |
| `0023-lengths-in-iconv.patch` | The same in iconv |
| `0024-lengths-in-files.patch` | The same in `fread()`, `fgets()` and `file_get_contents()` |
| `0025-lengths-in-streams.patch` | The same in the `stream_*` functions |
| `0026-lengths-in-memory-streams.patch` | The same for seeking in `php://memory` |
| `0027-lengths-in-number-format.patch` | The same for the decimals of `number_format()` |
| `0028-lengths-in-random-bytes.patch` | The same in `random_bytes()` |
| `0029-lengths-in-randomizer.patch` | The same in `Random\Randomizer` |
| `0030-lengths-in-spl-files.patch` | The same in `SplFileObject` |
| `0031-lengths-in-spl-fixed-arrays.patch` | The same for the size of an `SplFixedArray` |
| `0032-fiber-stacks-on-wasi.patch` | A fiber's stack is 512 KB, without a guard page |
| `0033-shmop-through-go-host.patch` | shmop reads and writes a segment in the host |
| `0034-sysvshm-copy-of-the-segment.patch` | A sysvshm segment has the layout of a 64-bit PHP |
| `0035-sysvshm-through-go-host.patch` | sysvshm works on a copy of the segment, and writes its changes back to the host |
| `0036-sysvsem-timeouts.patch` | A script that waits for a semaphore still ends at its timeout |
| `0037-sysvmsg-64-bit-types.patch` | Message types and sizes have 64 bits |
| `0038-fork.patch` | `pcntl_fork()` calls `compat/gophper_fork.c`. A signal handler waits for `pcntl_signal_dispatch()` unless `pcntl_async_signals()` is on. |
| `0040-64-bit-integers-for-gmp.patch` | gmp passes PHP's 64-bit integers to `compat/include/gmp.h` |
| `0041-64-bit-limits-in-gmp.patch` | The same for the limits it checks |
| `0042-shutdown-numbers-in-sockets.patch` | `socket_shutdown()` takes 0, 1 and 2, as PHP documents. wasi-libc has other numbers. |
| `0043-lengths-in-sqlite3-blobs.patch` | Seeking in a blob of sqlite3 takes 64-bit offsets |
| `0044-lengths-in-pdo-sqlite-blobs.patch` | The same in pdo_sqlite |
| `0045-lengths-in-posix-messages.patch` | posix prints the right limits for a process ID in its errors |
| `0046-os-family-of-the-host.patch` | `PHP_OS_FAMILY` is the host's |
| `0047-os-of-the-host.patch` | `PHP_OS` is the host's |
| `0048-os-not-in-the-file-cache.patch` | opcache's file cache does not keep `PHP_OS` and `PHP_OS_FAMILY`. Another host may read the file. |
| `0049-os-not-in-the-file-cache-arginfo.patch` | The same in the generated file |
| `0050-lengths-in-strncmp.patch` | `strncmp()` and `strncasecmp()` take a length above 4 GB |
| `0051-64-bit-exponents-in-bcmath.patch` | bcmath's exponents have 64 bits |
| `0052-64-bit-exponents-in-libbcmath-header.patch` | The same in the header of its library |
| `0053-64-bit-exponents-in-libbcmath.patch` | The same in its library |
| `0054-64-bit-exponents-in-bcpow.patch` | The same in `bcpow()` |
| `0055-precision-in-bcround.patch` | `bcround()` takes a precision above 4 GB |
| `0056-lengths-in-bzread.patch` | `bzread()` takes a length above 4 GB |
| `0057-64-bit-days-in-the-julian-calendar.patch` | Days in the Julian calendar have 64 bits |
| `0058-swatch-beats-after-2038.patch` | `date('B')` works after 2038 |
| `0059-lengths-in-pbkdf2.patch` | `hash_pbkdf2()` refuses a length above 4 GB |
| `0060-intl-dates-after-2038.patch` | intl parses dates after 2038 |
| `0061-certificates-after-2038.patch` | openssl makes certificates that end after 2038, and takes 64-bit lengths |
| `0062-limits-and-offsets-in-pcre.patch` | `preg_*` functions take 64-bit limits and offsets |
| `0063-lengths-in-large-objects.patch` | `pg_lo_read()` takes a length above 4 GB |
| `0064-lengths-in-phar-files.patch` | `Phar::addFile()` and others take a length above 4 GB |
| `0065-lengths-in-metaphone.patch` | `metaphone()` takes a length above 4 GB |
| `0066-microtime-after-2038.patch` | `microtime()` works after 2038 |
| `0067-argon2-costs.patch` | Argon2's costs may be above 4 GB. They fail with PHP's own error. |
| `0068-64-bit-numbers-in-versions.patch` | `version_compare()` compares 64-bit numbers |
| `0069-lengths-in-zip-entries.patch` | `ZipArchive` takes a length above 4 GB |
| `0070-zend-extension-lines-for-built-in-extensions.patch` | A line such as `zend_extension=xdebug` does nothing, as Xdebug is built in |
| `0071-large-files-in-ftruncate-header.patch` | `ftruncate()` takes a size above 4 GB |
| `0072-large-files-in-ftruncate-plain.patch` | The same for plain files |
| `0073-large-files-in-ftruncate.patch` | The same in the stream layer |
| `0074-large-files-in-ftruncate-userspace.patch` | The same for stream wrappers written in PHP |
| `0075-limits-in-imageresolution.patch` | `imageresolution()` checks its limits as a 64-bit PHP does |
| `0076-keepalive-of-accepted-sockets.patch` | An accepted socket keeps the keepalive time of its server on every host |
| `0078-sig-err-in-pcntl.patch` | `SIG_ERR` is -1 |

### scripts/ext/

The extensions from PECL and phpredis are built like PHP's own.
`NAME.pl` changes the sources of one, and `NAME-config.pl` its `config.m4`.

### scripts/stackguard

A WebAssembly call becomes a Go call, and a Go stack over 1 GB ends the whole process.
Most functions of PHP also use the module's own 8 MB stack, which runs out first and ends the run alone.
`stackguard` makes the recursive ones that use none of it take some.

### compat/

C code for what wasi-libc lacks. It is linked into PHP.

| File | What it provides |
| --- | --- |
| `gophper_compat.c`, `include/` | Small POSIX pieces: `mkstemp`, `tmpfile`, `syslog` to stderr, named pipes, `umask`, file modes, process IDs. `tzset` does nothing, since PHP has its own time zones. |
| `include/sys/socket.h` | Declares `socket()` and the rest, which wasi-libc hides, so that a library's configure finds them |
| `gophper_net.c` | Sockets, `socketpair` and DNS through the host. It takes over `read`, `poll` and the rest for socket and pipe fds. |
| `gophper_fd.c` | `dup`, `dup2` and `F_DUPFD`. WASI cannot duplicate an fd, so a duplicate is an alias. It also remembers the path of each open file, for child processes. |
| `gophper_dns.c`, `include/resolv.h` | `res_search` through the host, and `dn_expand`, for `dns_get_record()` |
| `gophper_sys.c`, `include/sys/resource.h` | Users and groups, file permissions and owners, `flock`, free disk space, file times, the host name, the load averages, and resource limits, through the host |
| `gophper_iconv.c`, `gophper_iconv_tables.h` | `iconv()` as glibc has it: `//IGNORE`, `//TRANSLIT`, more encodings, and an error for a character the target lacks |
| `gophper_fiber.c` | Switches fibers through the host |
| `gophper_fork.c` | `pcntl_fork()`. The host copies the memory, and the child goes on from PHP's own stack. |
| `gophper_ipc.c`, `include/sys/{ipc,shm,sem,msg}.h` | System V shared memory, semaphores and message queues, through the host |
| `gophper_sqlite.c` | Record locks, and the shared memory of SQLite's WAL mode |
| `gophper_locale.c` | Locales for `setlocale()`, from ICU's data |
| `gophper_gettext.c`, `include/libintl.h` | `gettext()`, as glibc has it |
| `gophper_readline.c`, `include/readline/` | A line editor with GNU readline's interface |
| `gophper_gmp.c`, `include/gmp.h` | The functions of GMP that PHP calls, on LibTomMath |
| `gophper_signal.c`, `include/signal.h` | Signal handlers, masks, `sigwaitinfo` and `alarm`. The header gives `SIG_IGN` its usual value, 1. The host delivers signals by interrupting the VM. |
| `gophper_proc.c`, `include/spawn.h` | `posix_spawn`, `waitpid`, `wait4`, `waitid`, `kill`, `pipe` and `popen`, through the host |
| `gophper_dl.c` | `dlopen` and friends, which always fail |
| `gophper_main.c` | `main()`, which starts the CLI or php-cgi |
| `gophper_ext*.c` | PHP extensions written in Go, on the host |
| `gophper_zend.c` | Exports the addresses of the interrupt flags. The host writes them on a timeout. |

## License

This repository's own code (`compat/`, `scripts/` and the Go files) is under the [MIT License](LICENSE).
PHP and its libraries are other software, under their own licenses.
Their texts are in [licenses/](licenses), and in Go as `phpwasm.Licenses`.

The mascot shows a Go gopher riding an elephant in the style of PHP's ElePHPant.
The Go gopher was designed by Renée French, under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
The ElePHPant was designed by Vincent Pontier.

| Component | In | License | Text |
| --- | --- | --- | --- |
| PHP | PHP | BSD 3-Clause | `php.txt` |
| libmbfl, in PHP | mbstring | LGPL 2.1 | `lgpl-2.1.txt` |
| libbcmath, in PHP | bcmath | LGPL 2.1 | `lgpl-2.1.txt` |
| zlib | PHP | zlib | `zlib.txt` |
| libxml2 | PHP | MIT | `libxml2.txt` |
| SQLite | PHP | Public domain | `sqlite.txt` |
| OpenSSL | PHP | Apache 2.0 | `openssl.txt` |
| libpq (PostgreSQL) | PHP | PostgreSQL | `postgresql.txt` |
| libcurl | PHP | curl (MIT-style) | `curl.txt` |
| wasi-libc | PHP | MIT, Apache 2.0 | `wasi-libc.txt`, `wasi-libc-mit.txt` |
| libc++, libc++abi, libunwind | PHP | Apache 2.0 with LLVM exceptions | `llvm.txt` |
| Mozilla's CA certificates | `ssl/cert.pem` | MPL 2.0 | `mpl-2.0.txt` |
| wasm2go's runtime | `php/base` | MIT | `wasm2go.txt` |
| libsodium | sodium | ISC | `libsodium.txt` |
| libzip | zip | BSD 3-Clause | `libzip.txt` |
| libgd | gd | gd (BSD-style) | `libgd.txt` |
| Arcs from cairo, in libgd | gd | MPL 1.1 | `mpl-1.1.txt` |
| libpng | gd | libpng | `libpng.txt` |
| libjpeg-turbo | gd | IJG, BSD 3-Clause, zlib | `libjpeg-turbo.txt` |
| ICU | intl and its data | Unicode | `icu.txt` |
| bzip2 | bz2 | bzip2 (BSD-style) | `bzip2.txt` |
| phpredis | redis | PHP License 3.01 | `phpredis.txt` |
| APCu | apcu | PHP License 3.01 | `apcu.txt` |
| php-ast | ast | BSD 3-Clause | `ast.txt` |
| ext-ds | ds | MIT | `ds.txt` |
| igbinary | igbinary | BSD 3-Clause | `igbinary.txt` |
| msgpack-php | msgpack | BSD 3-Clause | `msgpack.txt` |
| PCOV | pcov | PHP License 3.01 | `pcov.txt` |
| pecl-yaml | yaml | MIT | `yaml.txt` |
| LibYAML | yaml | MIT | `libyaml.txt` |
| OpenLDAP (libldap, liblber) | ldap | OpenLDAP Public License | `openldap.txt` |
| libmemcached-awesome | memcached | BSD 3-Clause | `libmemcached.txt` |
| php-memcached | memcached | PHP License 3.01 | `memcached.txt` |
| FastLZ, in php-memcached | memcached | MIT | `fastlz.txt` |
| Xdebug | xdebug | Xdebug License 1.03 | `xdebug.txt` |
| LibTomMath | gmp | Unlicense | `libtommath.txt` |
| nghttp2, libssh2 | curl | MIT, BSD 3-Clause | `nghttp2.txt`, `libssh2.txt` |
| Brotli, Zstandard | curl, zip, redis | MIT, BSD 3-Clause | `brotli.txt`, `zstd.txt` |
| XZ Utils (liblzma) | zip | 0BSD | `xz.txt` |
| Argon2 | `password_hash()` | CC0 or Apache 2.0 | `argon2.txt` |
| libwebp | gd | BSD 3-Clause | `libwebp.txt` |
| libavif, libaom | gd | BSD 2-Clause | `libavif.txt`, `libaom.txt` |
| FreeType | gd | FreeType License | `freetype.txt` |
| Oniguruma | mbstring | BSD 2-Clause | `oniguruma.txt` |
| libxslt | xsl | MIT | `libxslt.txt` |
| HTML Tidy | tidy | W3C (MIT-style) | `tidy.txt` |
| Lexbor, in PHP | dom, uri | Apache 2.0 | `lexbor.txt` |
| uriparser, in PHP | uri | BSD 3-Clause | `uriparser.txt` |
| timelib, in PHP | date | MIT | `timelib.txt` |
| libmagic, in PHP | fileinfo | BSD 2-Clause | `libmagic.txt` |
| libavifinfo, in PHP | `getimagesize()` | BSD 2-Clause | `libavifinfo.txt` |

gd is based in part on the work of the Independent JPEG Group.
This product includes Xdebug software, freely available from <https://xdebug.org/>.
Portions of this software are copyright © The FreeType Project (<https://freetype.org>). All rights reserved.

> [!IMPORTANT]
> PHP's own mbstring and bcmath contain two libraries under the LGPL 2.1.
> Every PHP has them. Anyone who gets a program with gophper must be able to change them and build the program again.
> Their source is in PHP's release, which `scripts/build.sh` builds. The changes to it are in `patches/`.
