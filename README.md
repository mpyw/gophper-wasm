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
| Text | ctype, iconv, mbstring (no `mb_ereg*`), tokenizer |
| Data | bcmath, calendar, exif, fileinfo, bz2, filter, lexbor, uri, zip, zlib |
| XML | dom, libxml, SimpleXML, xml, xmlreader, xmlwriter |
| Crypto | openssl, sodium |
| Database | PDO, pdo_mysql, pdo_pgsql, pdo_sqlite, mysqli, mysqlnd, pgsql, redis, sqlite3 |
| Network | curl |
| Images and languages | gd (PNG and JPEG), intl |
| Other | pcntl (no `fork`), Phar, posix, session |

These C libraries are linked in:

| Library | Built without |
| --- | --- |
| zlib | |
| libxml2 | Threads, modules, HTTP, ICU |
| SQLite | WAL. Locking uses dot files, SQLite's own WASI mode. |
| OpenSSL | Assembly, threads, QUIC, dynamic loading |
| libpq | Threads, GSSAPI, LDAP, zlib, ICU |
| libcurl | HTTP/2, IDN, LDAP, SSH, and protocols other than HTTP, FTP, file and WebSocket |
| ICU | Languages other than English and Japanese: `scripts/icu-filter.json` |
| libzip | bzip2, LZMA and Zstandard compression |
| libpng, libjpeg-turbo | Assembly |
| libsodium | Assembly, threads |
| bzip2 | |
| phpredis | igbinary, msgpack, compression. It is patched for PHP 8.6. |

> [!NOTE]
> There is no gmp. bcmath has big numbers too.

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
| bzip2 | 1.0.8 | bz2 |
| phpredis | 6.3.0 | redis |
| Mozilla's CA certificates | 2026-10-20 | `ssl/cert.pem` |
| wasi-sdk | 34.0 | The toolchain |
| binaryen | 133 | The toolchain |
| wasm2go | 0.9.1 | The toolchain, and `php/base` |

## How it differs from native PHP

| Area | Behavior |
| --- | --- |
| `PHP_OS` | `WASI` |
| Fibers | `Fiber::start()` throws. WASI cannot switch stacks. |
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
| `0001-configure-wasi.patch` | configure builds without fibers, and reports `PHP_OS` as `WASI` |
| `0002-zend-fibers-unsupported-on-wasi.patch` | `Fiber::start()` throws instead of switching stacks |
| `0003-zend-alloc-aligned-alloc-on-wasi.patch` | Zend's allocator uses `aligned_alloc()`. WASI's emulated `mmap` cannot align or partially unmap. |
| `0004-zend-timeout-through-go-host.patch` | The execution timer goes to the host. WASI has no signals. |
| `0005-random-from-wasi-random-get.patch` | `random_bytes()` uses WASI's `random_get` |
| `0006-getrusage-fields-on-wasi.patch` | `getrusage()` reports only the CPU times, as WASI's `struct rusage` has no more |
| `0007-standard-functions-on-wasi.patch` | configure enables `fnmatch()` and the DNS functions, which wasi-libc or compat/ have |
| `0008-zend-signals-through-go-host.patch` | Zend's interrupt check takes the signals the host marked pending |
| `0010-extensions-from-go-host.patch` | Registers the PHP extensions the host writes in Go, after the built-in ones start |
| `0011-opcache-lock-file-on-wasi.patch` | opcache's lock file takes no record locks. WASI has none, and the shared memory never leaves the instance. |
| `0012-openssl-listen-failure.patch` | Fixes `ssl://` and `tls://` servers, which took a failed `listen()` for success |
| `0013-listen-error-text.patch` | A failed `listen()` says why. The host binds a TCP socket only when it listens. |
| `0014-yield-to-the-go-scheduler.patch` | The interrupt check calls the host's `yield` every 65536 times. Go cannot preempt the translated code. |
| `0015-stack-limit-on-wasi.patch` | PHP's stack limit knows WASI's stack, so endless recursion is an `Error` |
| `0016-extension-lines-for-built-in-extensions.patch` | A line such as `extension=intl` does nothing, as intl is built in |

### scripts/stackguard

A WebAssembly call becomes a Go call, and a Go stack over 1 GB ends the whole process.
Most functions of PHP also use the module's own 8 MB stack, which runs out first and ends the run alone.
`stackguard` makes the recursive ones that use none of it take some.

### compat/

C code for what wasi-libc lacks. It is linked into PHP.

| File | What it provides |
| --- | --- |
| `gophper_compat.c`, `include/` | Small POSIX pieces: `mkstemp`, `tmpfile`, `syslog` to stderr, uid 0. `fork` fails. `tzset` does nothing, since PHP has its own time zones. |
| `include/sys/socket.h` | Declares `socket()` and the rest, which wasi-libc hides, so that a library's configure finds them |
| `gophper_net.c` | Sockets, `socketpair` and DNS through the host. It takes over `read`, `poll` and the rest for socket and pipe fds. |
| `gophper_fd.c` | `dup`, `dup2` and `F_DUPFD`. WASI cannot duplicate an fd, so a duplicate is an alias. It also remembers the path of each open file, for child processes. |
| `gophper_dns.c`, `include/resolv.h` | `res_search` through the host, and `dn_expand`, for `dns_get_record()` |
| `gophper_sys.c`, `include/sys/resource.h` | Users and groups, file permissions and owners, `flock`, the host name, and resource limits, through the host |
| `gophper_signal.c` | Signal handlers, masks, `sigwaitinfo` and `alarm`. The host delivers signals by interrupting the VM. |
| `gophper_proc.c`, `include/spawn.h` | `posix_spawn`, `waitpid`, `kill`, `pipe` and `popen`, through the host |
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
| libpng | gd | libpng | `libpng.txt` |
| libjpeg-turbo | gd | IJG, BSD 3-Clause, zlib | `libjpeg-turbo.txt` |
| ICU | intl and its data | Unicode | `icu.txt` |
| bzip2 | bz2 | bzip2 (BSD-style) | `bzip2.txt` |
| phpredis | redis | PHP License 3.01 | `phpredis.txt` |

gd is based in part on the work of the Independent JPEG Group.

> [!IMPORTANT]
> PHP's own mbstring and bcmath contain two libraries under the LGPL 2.1.
> Every PHP has them. Anyone who gets a program with gophper must be able to change them and build the program again.
> Their source is in PHP's release, which `scripts/build.sh` builds. The changes to it are in `patches/`.
