# ABI

The contract between this PHP and its Go host, [gophper](https://github.com/mpyw/gophper).
`phpwasm.ABIVersion` numbers it.

> [!IMPORTANT]
> Change `ABIVersion` whenever anything on this page changes.
> Then update the host to match. It refuses a PHP with another `ABIVersion`.

## Host functions

A host implements them as `base.GophperImports`, with each name capitalized. A u32 is an int32 there.
A function that returns an errno returns `0` on success and a WASI errno otherwise.
A function that returns a count returns `-errno` on failure.

### Timer

| Function | Signature | Meaning |
| --- | --- | --- |
| `set_timeout` | `(seconds i32)` | Arm the execution timer. `0` cancels it. Called by `patches/0004`. |
| `yield` | `()` | Nothing. Called by `patches/0014` every 65536 loop iterations and calls. The host lets its scheduler run. |

When the timer fires, the host does what `zend_timeout_handler()` does.
It sets the bytes behind `gophper_timed_out` and `gophper_vm_interrupt`.
If `gophper_hard_timeout` is nonzero, it arms the timer again for that many seconds.

> [!IMPORTANT]
> The host needs `yield`, to run other goroutines.
> Go never preempts the translated code, which is assembly. Without a call into Go, a loop would hold off Go's stop-the-world GC, and the timer with it.

### Signals

The guest side is `compat/gophper_signal.c`. It keeps the handlers, the blocked mask and the pending set.
Signals are numbered as on Linux. A signal set is an i64 with bit `n` for signal `n`.

| Function | Signature | Returns |
| --- | --- | --- |
| `sig_watch` | `(handled, ignored i64)` | Nothing. The signals with a handler, and the ignored ones. |
| `sig_take` | `()` | The signals the host marked pending, as an i64. They are no longer pending. |
| `sig_wait` | `(mask i64, timeout_ms i32)` | `1` once a signal in `mask` is pending, `0` on timeout, or `-errno` |
| `alarm` | `(seconds i32)` | The seconds the previous alarm had left. `0` cancels it. |

To deliver a signal, the host marks it pending and sets `gophper_vm_interrupt`'s byte.
`patches/0008` makes the guest call `sig_take` at the next interrupt check, and run the handler or the default action.
A default action that ends the process exits with `128` plus the signal number.
`timeout_ms` below `0` waits forever. A blocking `sig_wait` returns `EINTR` on an interrupt and `EIO` once the run is over.

### Sockets

The guest side is `compat/gophper_net.c`. `fd` is the guest fd the socket owns.

| Function | Signature | Returns |
| --- | --- | --- |
| `sock_open` | `(fd, kind i32)` | errno |
| `sock_close` | `(fd i32)` | errno |
| `sock_connect` | `(fd i32, addr, addr_len u32, nonblock i32)` | errno. `EINPROGRESS` when non-blocking. |
| `sock_bind` | `(fd i32, addr, addr_len u32)` | errno |
| `sock_listen` | `(fd, backlog i32)` | errno |
| `sock_accept` | `(fd, new_fd, nonblock i32)` | errno |
| `sock_recv` | `(fd i32, buf u32, len, flags i32, from, from_cap, from_len u32)` | count |
| `sock_send` | `(fd i32, buf u32, len, flags i32, to, to_len u32)` | count |
| `sock_shutdown` | `(fd, how i32)` | errno. `how`: 1 read, 2 write, 3 both. |
| `sock_name` | `(fd, peer i32, out, out_cap, out_len u32)` | errno |
| `sock_getopt` | `(fd, opt i32, value u32)` | errno |
| `sock_setopt` | `(fd, opt, value i32)` | errno |
| `sock_poll` | `(fds, events, revents u32, n, timeout_ms i32)` | count. Three arrays of `n` i32. |
| `sock_available` | `(fd i32)` | count of bytes ready |
| `sock_pair` | `(a, b i32)` | errno. Makes `a` and `b` a connected pair of Unix stream sockets, as `socketpair(2)` does. Needs a Unix host. |

Addresses are text: `1.2.3.4:80`, `[::1]:80`, or a Unix socket path.
`from_len` and `out_len` point to a u32 the host writes.

| Constant | Values |
| --- | --- |
| `kind` | 1 TCP, 2 UDP, 3 Unix stream, 4 Unix datagram |
| `flags` | 1 peek, 2 do not wait |
| poll bits | 1 in, 2 out, 4 hang-up, 8 error |
| `opt` | 1 `SO_ERROR`, 2 `SO_TYPE`, 3 `TCP_NODELAY`, 4 `SO_KEEPALIVE`, 5 `SO_REUSEADDR`, 6 `SO_BROADCAST`, 7 `SO_RCVBUF`, 8 `SO_SNDBUF` |

A blocking call returns `EINTR` when an interrupt arrives. It returns `EIO` once the run is over.

### DNS

| Function | Signature | Returns |
| --- | --- | --- |
| `dns_lookup` | `(name, name_len u32, family i32, out, out_cap u32)` | Length of the addresses, one per line. More than `out_cap` asks for a retry with that room. `-1` for an unknown name, `-2` otherwise. |
| `dns_reverse` | `(addr, addr_len, out, out_cap u32)` | Length of the name, or `-1` |

`family` is 4, 6, or 0 for both.

| Function | Signature | Returns |
| --- | --- | --- |
| `dns_query` | `(name, name_len u32, class, type i32, out u32, cap i32)` | The length of the raw answer, cut to `cap`, or `-h_errno` |

`dns_query` is `res_search(3)`: one query to the host's name servers, with recursion desired.
`h_errno` is 1 for an unknown name, 2 to try again, 3 for other errors, and 4 for an answer with no records.

### Pipes and processes

The guest side is `compat/gophper_proc.c`. It implements `pipe`, `posix_spawn`, `waitpid` and `kill`, and `popen` on top of them.

| Function | Signature | Returns |
| --- | --- | --- |
| `pipe_open` | `(read_fd, write_fd i32)` | errno. Both fds then work like stream sockets, with the `sock_*` functions. |
| `proc_spawn` | `(path, path_len u32, search i32, argv, argv_len, envp, envp_len, cwd, cwd_len, fds u32, nfds i32, pid u32)` | errno. Writes the child's pid, an i32, to `pid`. |
| `proc_wait` | `(pid, nohang i32, status u32)` | The pid, `0` when `nohang` and still running, or `-errno`. Writes a wait status, an i32, to `status`. |
| `proc_kill` | `(pid, sig i32)` | errno. Only the instance's own children can be signaled. |

`search` nonzero looks `path` up in the `PATH` of `envp`, as `posix_spawnp` does.
`argv` and `envp` are strings, each ending with a NUL.
A wait status and the signal numbers follow Linux, as wasi-libc's `<sys/wait.h>` does.
A blocking `proc_wait` returns `EINTR` when an interrupt arrives, and `EIO` once the run is over.

`fds` is an array of `nfds` structs, 24 bytes each. Each one is a fd of the child:

| Offset | Field | Meaning |
| --- | --- | --- |
| 0 | `child` i32 | The fd number in the child |
| 4 | `kind` i32 | What the fd is. See the next table. |
| 8 | `value` i32 | See `kind` |
| 12 | `flags` i32 | For a file: 1 read, 2 write, 4 append, 8 create, 16 truncate, 32 exclusive |
| 16 | `path` u32 | For a file: its absolute path |
| 20 | `path_len` u32 | The length of `path` |

| `kind` | The child gets |
| --- | --- |
| 1 | The guest's pipe or socket whose fd is `value` |
| 2 | The instance's stdin, stdout or stderr, for `value` 0, 1 or 2 |
| 3 | The file at `path`, which the host opens again |

### Users, file metadata, locks and the host name

The guest side is `compat/gophper_sys.c`.
Paths are absolute paths inside PHP. The host maps them to its own files.
A path function returns `ENOENT` for a path with no host file behind it, and the guest then keeps what WASI reports.

| Function | Signature | Returns |
| --- | --- | --- |
| `user_ids` | `(ids u32, cap i32)` | The number of groups. Writes the uid, the gid, then up to `cap` group ids, each an i32. |
| `user_get` | `(kind, id i32, name, name_len, out u32, cap i32)` | The length of the entry, `-ENOENT`, or more than `cap` to ask for more room |
| `file_lock` | `(fd i32, path, path_len u32, op i32)` | errno. `flock(2)` on the host file at `path`, for the guest's `fd`. |
| `file_unlock` | `(fd i32)` | errno. Drops the lock of `fd`, which is being closed. |
| `host_name` | `(out u32, cap i32)` | The length of the host name, or `-errno` |
| `path_stat` | `(path, path_len u32, follow i32, out u32)` | errno. Writes the permission bits, the uid and the gid, each a u32. |
| `path_access` | `(path, path_len u32, mode i32)` | errno. `access(2)` on the host file. |
| `path_chmod` | `(path, path_len u32, mode i32)` | errno |
| `path_chown` | `(path, path_len u32, uid, gid, follow i32)` | errno. `-1` keeps the uid or the gid. |

`kind` is 1 for a user by uid, 2 by name, 3 for a group by gid, and 4 by name.
An entry is fields, each ending with a NUL.

| Entry | Fields |
| --- | --- |
| User | Name, password, uid, gid, gecos, home directory, shell |
| Group | Name, password, gid, the members joined by commas |

`op` is `LOCK_SH` 1 or `LOCK_EX` 2, with `LOCK_NB` 4, or `LOCK_UN` 8.
A blocking `file_lock` returns `EINTR` when an interrupt arrives, and `EIO` once the run is over.

### PHP extensions written in Go

The guest side is `compat/gophper_ext*.c`. `patches/0010` registers the extensions after the built-in ones start.

| Function | Signature | Returns |
| --- | --- | --- |
| `ext_defs` | `(out u32, cap i32)` | The length of the definitions, or `0` for none. More than `cap` asks for a retry with that room. |
| `ext_problem` | `(msg u32, len i32)` | Nothing. A mistake in the definitions that only PHP can see. PHP exits after the last one. |
| `fn_request` | `(phase i32)` | Nothing. `1`: a request starts. `0`: PHP has let go of every value of the request. |
| `fn_call` | `(id, depth i32, args u32, len i32)` | The length of the next message. For a request of Go, `-1` minus the length. |
| `fn_resume` | `(depth i32, reply u32, len i32)` | As `fn_call`. It answers the request. |
| `fn_take` | `(out u32, cap i32)` | The number of bytes copied. It copies the message, once. |
| `obj_release` | `(handle i64)` | Nothing. No PHP object stands for this Go value any more. |
| `fn_collect` | `()` | The length of a list for `fn_take`: the values that Go gives back now. |

The host never calls the guest. A Go function that needs PHP makes `fn_call` return with a request instead.
The guest serves it and calls `fn_resume`, until a message is not a request.
`depth` counts the calls in progress. A call that starts while the guest serves one is deeper by 1.

#### Values

A value is a tag byte and its data. Numbers are little-endian.
A string is a u32 length, the bytes, and a NUL.

| Tag | Value | Data |
| --- | --- | --- |
| `N` | null | None |
| `F`, `T` | false, true | None |
| `i` | int | An i64. PHP keeps the low 32 bits. |
| `d` | float | An f64 |
| `s` | string | A string |
| `a` | array | A u32 count, then a key (`i` or `s`) and a value for each entry. At most 512 deep. |
| `e` | An enum case of an extension | The u32 index of the class, then the name of the case |
| `p` | A PHP value that Go holds | See below |
| `g` | An object that stands for a Go value | See below |
| `t` | A date, to PHP only | An i64 of seconds, a u32 of microseconds, then a zone |
| `c` | A Go function, to PHP only | Its u64 number, then the u32 index of its closure definition |
| `I` | A Go iterator, to PHP only | Its u64 number |
| `S` | A Go stream, to PHP only | Its u64 number, then u32 flags: 1 readable, 2 writable, 4 seekable |

| Tag | To the host | To PHP |
| --- | --- | --- |
| `p` | A u64 number, a kind, the name of the class, and the traits. The kind is `o` for an object, `d` for a date, or `r` for a stream. A date has its seconds, microseconds and zone after that. | The number |
| `g` | The u64 number of the Go value, the u64 number that PHP holds the object under or `0`, the name of the class, and the traits | The number of the Go value, then the u32 index of its class |

The traits are a byte: 1 for an object that PHP can call, and 2 for a `Traversable`.
A zone is its name. An empty name comes before an i32 offset from UTC in seconds.

PHP keeps a value it sent with a number, and counts how often it did.
Every message to PHP starts with the numbers that Go gives back, each with a count.
Go learns of them from its garbage collector, which does not see PHP's memory.
So the guest calls `fn_collect` when PHP's memory has doubled, or is halfway to `memory_limit`.
The host runs its garbage collector then. The list has a u32 count, then a u64 number and a u32 count for each value.

#### Messages

A message to PHP is a kind byte, a u32 count of numbers given back, a u64 and a u32 for each, and a body:

| Kind | Body |
| --- | --- |
| `q` | A request: an operation and its operands |
| `r` | A result: a u32 count of references with a u32 parameter index and a value each, then the value |
| `x` | An exception to throw: its class, its message, and the previous exception or null |
| `y` | As `x`, with a `g` value in place of the class |
| `X` | An exception of PHP to throw again |

| Operation | Operands | Result |
| --- | --- | --- |
| `f` | A callable, the type its result must have or `""`, a u32 count, the arguments | What it returns |
| `N` | A class, a u32 count, the arguments | The new object |
| `m` | An object, a method, a u32 count, the arguments | What it returns |
| `G`, `P` | An object and a property. `P` has a value too. | The property for `G` |
| `i` | A `Traversable` | A number for `n` and `x` |
| `n` | That number | `[key, value]`, or null at the end |
| `x` | That number | null. Go is done with it. |
| `r` | A stream and a u32 size | A string, null at the end, or false on failure |
| `w` | A stream and a string | The number of bytes |
| `k` | A stream, an i64 offset and a u32 `whence` | The position, a float, or `-1.0` |
| `l` | A stream | null. It closes the stream. |

The reply to a request is one of these:

| Reply | Then |
| --- | --- |
| `R` | The result |
| `X` | An exception: its class, its message, the object as `p`, and its `g` value or null |
| `E` | Nothing. PHP is ending, so every later request gets `E` too. |

#### Calls

`args` is the values that the function's flags put first, then a u32 count and the arguments.

| `id` | Arguments | Result |
| --- | --- | --- |
| 0 and up | As the definition with this number says | As it says |
| `-1` clone | A u64 number | The number of the copy |
| `-2` next of an iterator | A u64 number | `[key, value]`, or null at the end |
| `-3` read of a stream | A u64 number and a u32 size | A string, or null at the end |
| `-4` write | A u64 number and a string | The number of bytes |
| `-5` seek | A u64 number, an i64 offset and a u32 `whence` | The position, a float, or null on failure |
| `-6` close | A u64 number | null |

The result of a constructor is the number of the Go value.
For an exception class it is an array of the number and the message.

#### Definitions

`compat/gophper_ext.c` reads them in this order. Every list is a u32 count and its items, and most items start with their place in Go.

| Part | Contents |
| --- | --- |
| Hash | A string. opcache adds it to its system id, as compiled scripts rely on the types. |
| Extensions | Name, version, constants, functions |
| Classes | The u32 index of the extension comes first. Then the kind (`c`, `i` or `e`), and the type of the cases (`i` or `s`). Then place, name, flags, parent, doc comment, interfaces, constants, cases, methods, properties |
| Closures | A function for each signature of a Go function that PHP can get |
| A function | Name, number, flags, return type, doc comment, deprecation, how many arguments it needs, parameters |
| A parameter | Name, type, flags, default. It has no place. |
| A constant or case | Name, type, and its value as a string of encoded data |
| A property | Name, type, doc comment, the number of hooks as a byte, the getter, and the setter if there are two |

`compat/gophper_ext.h` names the flags.

## Exports

### Interrupt flags

| Global | Holds the address of |
| --- | --- |
| `gophper_vm_interrupt` | A pointer to `EG(vm_interrupt)`, one byte |
| `gophper_timed_out` | A pointer to `EG(timed_out)`, one byte |
| `gophper_hard_timeout` | A pointer to `EG(hard_timeout)`, an i32 |

`phpwasm.FlagsOf` returns the three addresses. PHP sets the pointers before it arms the first timer.

## Environment and files

| What | Meaning |
| --- | --- |
| `GOPHPER_CWD` | The working directory to start in. Unset before `main()`. |
| `GOPHPER_SAPI` | `php-cgi` for the CGI SAPI. Any other value, or none, is the CLI. Unset before PHP starts. |
| `/.gophper/socket` | An empty file the host mounts. Opening it reserves a socket fd. |
| `/etc/gophper/php.ini` | The default php.ini (`--with-config-file-path`). |
| `/etc/gophper/ssl` | OPENSSLDIR: `openssl.cnf` and the CA bundle `cert.pem`. The host mounts `phpwasm.SSL` there, read-only. |
| `/etc/gophper/icu` | ICU's data. The host mounts `phpwasm.ICU` there, read-only. |

## Errno

Errors use WASI numbering (`__errno_values.h` in wasi-libc), such as `EAGAIN` 6, `EINTR` 27 and `ECONNREFUSED` 14.
