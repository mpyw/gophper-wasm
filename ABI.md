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
| `sig_watch` | `(handled, ignored i64)` | Nothing. The signals that must stay pending until the guest takes them, and the ignored ones. The first are those with a handler and the blocked ones. |
| `sig_die` | `(sig i32)` | Nothing. The default action of `sig` ends the guest, which calls `proc_exit` next. |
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
| `sock_open` | `(fd, family, type, protocol i32)` | errno |
| `sock_close` | `(fd i32)` | errno |
| `sock_connect` | `(fd i32, addr, addr_len u32, nonblock i32)` | errno. `EINPROGRESS` when non-blocking. |
| `sock_bind` | `(fd i32, addr, addr_len u32)` | errno |
| `sock_listen` | `(fd, backlog i32)` | errno |
| `sock_accept` | `(fd, new_fd, nonblock i32)` | errno |
| `sock_recv` | `(fd i32, buf u32, len, flags i32, from, from_cap, from_len u32)` | count |
| `sock_send` | `(fd i32, buf u32, len, flags i32, to, to_len u32)` | count |
| `sock_shutdown` | `(fd, how i32)` | errno. `how`: 1 read, 2 write, 3 both. |
| `sock_name` | `(fd, peer i32, out, out_cap, out_len u32)` | errno |
| `sock_getopt` | `(fd, level, opt i32, value u32, cap i32, len u32)` | errno. Writes the value and its length. |
| `sock_setopt` | `(fd, level, opt i32, value u32, len i32)` | errno |
| `sock_poll` | `(fds, events, revents u32, n, timeout_ms i32)` | count. Three arrays of `n` i32. |
| `sock_available` | `(fd i32)` | count of bytes ready |
| `sock_pair` | `(a, b, type, protocol i32)` | errno. Makes `a` and `b` a connected pair of Unix sockets, as `socketpair(2)` does. Needs a Unix host. |
| `sock_sendmsg` | `(fd i32, buf u32, len, flags i32, to, to_len, ctl, ctl_len u32)` | count |
| `sock_recvmsg` | `(fd i32, buf u32, len, flags i32, from, from_cap, from_len, ctl, ctl_cap, ctl_len, out_flags u32)` | count |
| `sock_adopt` | `(handle, fd i32)` | Gives a received descriptor the number `fd`. A negative `fd` closes it. Returns `family<<8 \| type` for a socket, 0 for anything else, or `-errno`. |
| `sock_atmark` | `(fd i32)` | 1 at the out-of-band mark, 0, or `-errno` |
| `net_interfaces` | `(out, out_cap u32)` | The length needed, or `-errno`. 0 without network. Each interface is a line with tabs between index, Linux `IFF_*` flags, MTU, name, hardware address and addresses. An address is `address/prefix`, with spaces between. |

Addresses are text: `1.2.3.4:80`, `[::1]:80`, or a Unix socket path.
A relative path follows its directory and a NUL byte: `/srv/app`, NUL, `run.sock`. `sock_name` then returns `run.sock`.
`from_len` and `out_len` point to a u32 the host writes.

| Constant | Values |
| --- | --- |
| `family` | 1 Unix, 2 IPv4, 10 IPv6 |
| `type` | 1 stream, 2 datagram, 3 raw, 4 RDM, 5 seqpacket |
| `flags` | `MSG_*`, such as 1 `MSG_OOB`, 2 `MSG_PEEK`, 0x20 `MSG_TRUNC`, 0x40 `MSG_DONTWAIT`, 0x100 `MSG_WAITALL` |
| poll bits | 1 in, 2 out, 4 hang-up, 8 error, 16 urgent, 32 in `events` for a file of WASI's |
| `level` | 1 socket, 0 IP, 6 TCP, 17 UDP, 41 IPv6, 136 UDP-Lite |
| `opt` | The option's number. One that the host lacks is `ENOPROTOOPT`. |

These numbers are Linux's on every host.

| Value of an option | Layout |
| --- | --- |
| Most | i32 |
| `SO_LINGER` | Two i32 |
| Timeouts | Two i64: seconds, microseconds |
| `MCAST_*` | u32 interface, then the group's 4 or 16 bytes, then the source if any |
| `SO_ATTACH_REUSEPORT_CBPF` | An array of `sock_filter`, 8 bytes each |

`sock_poll` returns `-ENOTSUP` when the host cannot wait for one of the files. The guest then waits through WASI, which no signal ends.

An IPv6 address may have a numeric zone: `[fe80::1%2]:80`.
An abstract Unix name starts with a NUL byte. An unnamed one is empty.

Control messages have a header of three i32: length, level and type. Each is padded to 4 bytes.
A descriptor in `SCM_RIGHTS` is two i32:

| Direction | First | Second |
| --- | --- | --- |
| Sent | The fd | For a plain file, a duplicate that the guest keeps. Otherwise -1. |
| Received | A handle for `sock_adopt`, or -1 | That duplicate, or -1 |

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
| `pty_open` | `(master_fd, slave_fd i32)` | errno. Like `pipe_open`, but the two ends of a pseudo-terminal. `ENOTSUP` where the host has none. |
| `proc_spawn` | `(path, path_len u32, search i32, argv, argv_len, envp, envp_len, cwd, cwd_len, fds u32, nfds i32, ignored i64, pid u32)` | errno. Writes the child's pid, an i32, to `pid`. `ignored` is a bit set of the signals that the child ignores: bit n is signal n. |
| `proc_wait` | `(pid, flags i32, status, usage u32)` | The pid, `0` with flag 1 and still running, or `-errno`. Writes a wait status, an i32, to `status`, and three i64 to `usage`: user time and system time in µs, and the peak memory in KiB. |
| `proc_kill` | `(pid, sig i32)` | errno. `pid` is as for `kill(2)`. It reaches the instance's own children, and the instances of its [family](#fork). The guest raises its own signal itself. |
| `proc_fork` | `()` | The PID of the copy or `-errno`. See [Fork](#fork). |

`search` nonzero looks `path` up in the `PATH` of `envp`, as `posix_spawnp` does.
`argv` and `envp` are strings, each ending with a NUL.
A wait status and the signal numbers follow Linux, as wasi-libc's `<sys/wait.h>` does.
`flags` of `proc_wait` is a sum: 1 does not wait, and 2 leaves the child for a later call.
The usage is 0 for a forked instance, and the peak memory is 0 where the host does not tell it.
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
| 3 | The file open as the guest's fd `value`, with the same position. If the host has no such file, the one at `path`, which it opens again. |

### Fork

`proc_fork` copies the instance: its memory, its globals, and all that the host keeps for it.
The copy starts in the export `gophper_fork_child`, which returns the exit code.
The stack has no copy. The guest forks only where PHP needs none of it.
The copy has no fiber but the main one. The guest makes new ones, with `fiber_new`, for those that were suspended.
`-ENOTSUP` means that a fiber is suspended.

An instance and its copies are a family. The copy has a PID that no process of the host has.
`proc_wait` returns it, and `SIGCHLD` tells of its end.

| `what` | Meaning |
| --- | --- |
| 0 | The process ID. The first instance has the host process's. |
| 1 | The parent's process ID, or 1 once it has ended |
| 2 | The process group of `pid` |
| 3 | The session of `pid` |
| 4 | `setpgid(pid, group)` |
| 5 | `setsid()` |

### System V IPC

The guest side is `compat/gophper_ipc.c`.
The host keeps the objects. Flags, commands and limits are Linux's.
When an instance ends, the host undoes its `SEM_UNDO` operations and detaches its segments.

| Function | Signature | Returns |
| --- | --- | --- |
| `shm_get` | `(key i32, size i64, flags i32)` | An id or `-errno` |
| `shm_attach` | `(id, flags i32, size u32)` | A handle or `-errno`. Writes the size as an i64. |
| `shm_detach` | `(handle i32)` | errno |
| `shm_read` | `(handle i32, offset i64, buf, len u32)` | errno. Copies a part of the segment to `buf`. |
| `shm_write` | `(handle i32, offset i64, buf, len u32)` | errno. Copies `buf` to the segment. |
| `shm_lock` | `(handle, on i32)` | errno. While it is on, no other instance reads or writes the segment. An instance locks one segment at a time. |
| `sem_get` | `(key, nsems, flags i32)` | An id or `-errno` |
| `sem_op` | `(id i32, ops, n u32)` | errno. `ops` are `struct sembuf`, 6 bytes each. |
| `sem_ctl` | `(id, num, cmd, arg i32)` | A value or `-errno`. `arg` is a value, or the address of a u16 array for `GETALL` and `SETALL`. |
| `msg_get` | `(key, flags i32)` | An id or `-errno` |
| `msg_send` | `(id i32, msg, len u32, flags i32)` | errno. `msg` is the type as an i64, then `len` bytes. |
| `msg_receive` | `(id i32, msg, cap u32, type i64, flags i32)` | The length or `-errno`. Writes `msg` in the same form. |
| `ipc_stat` | `(kind, id i32, out u32)` | errno. Writes the fields below, each an i64. |
| `ipc_set` | `(kind, id, uid, gid, mode i32, qbytes i64)` | errno. `qbytes` is for queues only. |
| `ipc_remove` | `(kind, id i32)` | errno |

| `kind` | Fields after key, uid, gid, cuid, cgid, mode |
| --- | --- |
| 1, segment | size, atime, dtime, ctime, cpid, lpid, nattch |
| 2, semaphores | otime, ctime, nsems |
| 3, queue | stime, rtime, ctime, cbytes, qnum, qbytes, lspid, lrpid |

A blocking `sem_op`, `msg_send` or `msg_receive` returns `EINTR` when an interrupt arrives, and `EIO` once the run is over.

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
| `file_range_lock` | `(fd i32, path, path_len u32, type i32, start, len i64)` | errno. `fcntl(F_SETLK)` on the host file of `fd`, without waiting. `EAGAIN` if another lock is in the way. |
| `file_range_test` | `(fd i32, path, path_len u32, type i32, start, len i64, out u32)` | errno. `fcntl(F_GETLK)`. Writes the type, start, length and process of a lock in the way, each an i64. The type is 2 if there is none. |
| `file_range_close` | `(fd i32)` | 0. `fd` was closed, so the instance loses its record locks on that file. |
| `host_name` | `(out u32, cap i32)` | The length of the host name, or `-errno` |
| `host_uname` | `(out u32, cap i32)` | The length, or `-errno`. Writes the system's name, release, version and machine as `uname(2)` has them, each ending with a NUL. `-ENOSYS` on Windows, where PHP says it is on `WASI`. |
| `create_mode` | `(mode i32)` | Nothing. The permissions of the file or directory that the next `path_open` or `path_create_directory` creates, or -1 for the default. |
| `umask` | `()` | The umask of the host process |
| `fiber_new` | `(entry, end, top i32)` | A number for a new stack. Its first switch calls `entry`, a function in the table, with the stack pointer at `top`. The stack ends at `end`. |
| `fiber_switch` | `(fiber i32)` | Goes on with that stack, and returns once another switches back. 0 is the main one. The host saves the stack pointer, global 0. It sets the last global to the end of the stack in use. |
| `fiber_free` | `(fiber i32)` | Ends a stack that will not run again |
| `process_id` | `(what, pid, group i32)` | An ID or `-errno`. `pid` is 0 for the instance itself. See [Fork](#fork). |
| `host_usage` | `(children i32, out u32)` | errno. `getrusage(2)` of the host process, or of its children. Writes the fields as 16 i64, with the two times in microseconds. Windows has the times of the process only. |
| `load_average` | `(out u32)` | 0 or `-errno`. Writes the load averages of 1, 5 and 15 minutes as three f64. |
| `stdio_stat` | `(fd i32, out u32)` | errno. `fstat(2)` on standard stream 0, 1 or 2. Writes `st_mode`, the uid, the gid, and 1 if it can be read, each a u32. `EBADF` if it is no file of the host. |
| `stdio_seek` | `(fd i32, offset i64, whence i32, out u32)` | errno. `lseek(2)` on such a stream. Writes the new offset, an i64. |
| `path_stat` | `(path, path_len u32, follow i32, out u32)` | errno. Writes `st_mode`, the uid, the gid and the block size, each a u32, and the number of 512-byte blocks, a u64. |
| `path_access` | `(path, path_len u32, mode i32)` | errno. `access(2)` on the host file. |
| `path_chmod` | `(path, path_len u32, mode i32)` | errno |
| `path_chown` | `(path, path_len u32, uid, gid, follow i32)` | errno. `-1` keeps the uid or the gid. |
| `path_mkfifo` | `(path, path_len u32, mode i32)` | errno. `ENOSYS` on Windows. |
| `path_times` | `(path, path_len u32, atime, mtime i64)` | errno. `utime(2)`, in seconds since 1970, which may be negative. |
| `path_space` | `(path, path_len u32, out u32)` | errno. `statvfs(2)`. Writes the block size, and the number of blocks, of free ones, and of those a user may take, each a u64. |

`kind` is 1 for a user by uid, 2 by name, 3 for a group by gid, and 4 by name.
An entry is fields, each ending with a NUL.

| Entry | Fields |
| --- | --- |
| User | Name, password, uid, gid, gecos, home directory, shell |
| Group | Name, password, gid, the members joined by commas |

`op` is `LOCK_SH` 1 or `LOCK_EX` 2, with `LOCK_NB` 4, or `LOCK_UN` 8.
A blocking `file_lock` returns `EINTR` when an interrupt arrives, and `EIO` once the run is over.

The guest side of the `file_range_` functions is `compat/gophper_sqlite.c`.
`type` is 0 to read, 1 to write and 2 to unlock. A `len` of 0 means up to any end of the file.
Record locks belong to the instance, whichever `fd` took them, and exclude other instances and other processes.
A fork's child inherits none.
`ENOENT` means that no host file is behind `fd`. The guest then takes the lock as granted.

### Terminal

The guest side is `compat/gophper_readline.c`, the line editor of readline and `php -a`.

| Function | Signature | Returns |
| --- | --- | --- |
| `tty_mode` | `(fd, raw i32)` | errno. `raw` 1 turns raw mode on, 0 restores the mode from before. `ENOTTY` if `fd` is no terminal. |
| `tty_size` | `(fd i32, out u32)` | errno. Writes the columns and the rows, each an i32. |

In raw mode, Ctrl-C arrives as a byte. The guest raises the signal itself.
The host restores the terminal when the run ends.

### PHP extensions written in Go

The guest side is `compat/gophper_ext*.c`. `patches/0010` registers the extensions after the built-in ones start.

| Function | Signature | Returns |
| --- | --- | --- |
| `ext_defs` | `(out u32, cap i32)` | The length of the definitions, or `0` for none. More than `cap` asks for a retry with that room. |
| `ext_problem` | `(msg u32, len i32)` | Nothing. A mistake in the definitions that only PHP can see. PHP exits after the last one. |
| `fn_request` | `(phase i32)` | Nothing. `1`: a request starts. `0`: PHP has let go of every value of the request. |
| `fn_call` | `(id, call i32, args u32, len i32)` | The length of the next message. For a request of Go, `-1` minus the length. |
| `fn_resume` | `(call i32, reply u32, len i32)` | As `fn_call`. It answers the request. |
| `fn_take` | `(out u32, cap i32)` | The number of bytes copied. It copies the message, once. |
| `obj_release` | `(handle i64)` | Nothing. No PHP object stands for this Go value any more. |
| `fn_collect` | `()` | The length of a list for `fn_take`: the values that Go gives back now. |

The host never calls the guest. A Go function that needs PHP makes `fn_call` return with a request instead.
The guest serves it and calls `fn_resume`, until a message is not a request.
`call` is a number the guest gives each call. Fibers can end calls in any order.

#### Values

A value is a tag byte and its data. Numbers are little-endian.
A string is a u32 length, the bytes, and a NUL.

| Tag | Value | Data |
| --- | --- | --- |
| `N` | null | None |
| `F`, `T` | false, true | None |
| `i` | int | An i64 |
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
