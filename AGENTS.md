# gophper-wasm

PHP for gophper, compiled to wasm32-wasip1 and translated to Go by wasm2go. See README.md for the layout and ABI.md for the host contract.

## Rules

- Do not commit `php-src/`. Change it there, then run `scripts/export-patches.sh`.
- Every php-src change carries a `GOPHPER:` marker comment. The export script refuses changes without one.
- Prefer `compat/` over patching php-src. A missing POSIX symbol belongs in `compat/`.
- `php/`, `icu/` and `version.go` are build outputs, ignored on branches. Only a release tag carries them, so the Go package builds only after `scripts/` ran.
- Release only through the `build` workflow. Never tag by hand, and never move, delete or reuse a pushed tag. The module proxy and the checksum database keep every version forever.
- Commit to main as usual. Never force-push it: each release names the main commit it was built from.
- Any change to ABI.md bumps `ABIVersion`, and gophper's `engineABIVersion` must follow.

## Skills

Read the matching one in `.agents/skills/` before you start. Each lists the designs already rejected in its area, and why.

| Skill | When |
| --- | --- |
| `release` | Releasing a version |
| `php-upgrade` | Moving to a new php-src release |
| `dependency-upgrade` | Updating a library, the toolchain or the CA bundle |
| `php-src-patch` | Changing php-src, or a patch that stopped applying |
| `compat-layer` | A POSIX function WASI lacks, `--wrap`, configure cache variables |
| `c-libraries` | Adding a library or an extension, or changing how one is built |
| `abi-change` | A host function, an exported global, or a shared constant |

## Before you finish

```sh
scripts/build.sh && scripts/translate.sh && go vet . ./scripts/... && go test ./...
```

Then run gophper's tests against this checkout, through a `go.work` that uses both.

## Rejected designs

| Idea | Why not |
| --- | --- |
| Transpile php-src to Go with ccgo (modernc style) | ccgo is C only. ICU (`intl`) is C++, so `intl` would be impossible. |
| wazero | It compiled PHP on each machine, 12 s the first time, and took 0.18 s to start even from its cache. `testdata/bench.php` took twice as long. |
| Extensions as files, loaded at run time | wasm2go translates whole modules. A user's own extension would need the translator and 7 minutes. |
| GMP, GNU readline, GNU gettext | They are under the LGPL or the GPL, and this code goes into every program that imports gophper. `compat/` has replacements, written from the manuals and not from the sources. libmbfl and libbcmath, inside PHP, are under the LGPL too. But each such library is one more that users must be able to change. |
| Newer Go for wasm2go | It reads the listings of the Go compiler, and refuses versions it does not know. The code it writes builds with newer ones. |
| No `scripts/stackguard` | Freeing an array nested 5 million levels deep ended the whole Go process, which no `recover` stops. A script can lift `memory_limit` and do that. |
| `php/base` on Windows as wasm2go writes it | Its memory there is on the Go heap with no guard, so an out-of-bounds access corrupts the process. `scripts/translate/` adds a guarded one. |

## Known caveats

- `patches/0012` fixes a bug in php-src's `ext/openssl/xp_ssl.c`, new in PHP 8.6 and unfixed upstream on 2026-10-10: a failed `listen()` on a `tcp://` server looked successful. Drop the patch once php-src fixes it.
- `sigsetjmp`/`siglongjmp` are macros for `setjmp`/`longjmp` in `compat/gophper_compat.h`. LLVM's sjlj lowering only knows the plain names.
