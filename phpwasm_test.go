package phpwasm_test

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	phpwasm "github.com/mpyw/gophper-wasm"
	"github.com/mpyw/gophper-wasm/php"
	"github.com/mpyw/gophper-wasm/php/base"
)

// host has the host functions that every script needs. A call to another
// one panics: that is enough for code that touches no socket or process.
type host struct {
	base.GophperImports
	setTimeout func(seconds int32)
	yield      func(m *base.Module)
	ext        *extension
}

func (host) Sig_take(*base.Module) int64          { return 0 }
func (host) Sig_watch(*base.Module, int64, int64) {}
func (host) Fn_request(*base.Module, int32)       {}
func (host) Umask(*base.Module) int32             { return 0o22 }
func (host) Create_mode(*base.Module, int32)      {}

// The rest answers with an error, as a host without them does.
func (host) Process_id(*base.Module, int32, int32, int32) int32       { return -52 }
func (host) Host_name(*base.Module, int32, int32) int32               { return -52 }
func (host) Host_uname(*base.Module, int32, int32) int32              { return -52 }
func (host) Stdio_stat(*base.Module, int32, int32) int32              { return 52 }
func (host) Tty_mode(*base.Module, int32, int32) int32                { return 52 }
func (host) Path_stat(*base.Module, int32, int32, int32, int32) int32 { return 52 }

func (h host) Yield(m *base.Module) {
	if h.yield != nil {
		h.yield(m)
	}
}

func (h host) Set_timeout(_ *base.Module, seconds int32) {
	if h.setTimeout != nil {
		h.setTimeout(seconds)
	}
}

// run returns what PHP prints, with stderr, and how it ended.
func run(t *testing.T, h host, env []string, args ...string) (out string, err error) {
	t.Helper()
	root := t.TempDir()
	icu := filepath.Join(root, "etc", "gophper", "icu")
	if err := os.MkdirAll(filepath.Dir(icu), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(icu, phpwasm.ICU); err != nil {
		t.Fatal(err)
	}
	files, err := base.HostFS(root)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	w := base.NewWASI(base.WASIConfig{
		Args: append([]string{"php"}, args...), Env: env,
		Stdin: strings.NewReader(""), Stdout: &b, Stderr: &b, FS: files,
	})
	m := php.NewWithWASI(w, h)
	defer func() {
		if r := recover(); r != nil {
			// exit() panics with an error, and a trap with a string.
			var ok bool
			if err, ok = r.(error); !ok {
				err = fmt.Errorf("%v", r)
			}
			if exit := (*base.WasiExitError)(nil); errors.As(err, &exit) && exit.Code == 0 {
				err = nil
			}
		}
		out = b.String()
		php.ReleaseMemory(m)
		if err := errors.Join(w.CloseAll(), files.Close()); err != nil {
			t.Error(err)
		}
	}()
	php.Start(m)
	return "", nil
}

func TestCLI(t *testing.T) {
	out, err := run(t, host{}, nil, "-r", `echo PHP_VERSION, "\n", PHP_SAPI, "\n", implode(",", get_loaded_extensions());`)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	lines := strings.Split(out, "\n")
	if len(lines) != 3 || lines[0] != phpwasm.PHPVersion || lines[1] != "cli" {
		t.Fatalf("unexpected output:\n%s", out)
	}
	loaded := strings.Split(lines[2], ",")
	for _, want := range []string{
		"openssl", "pdo_mysql", "pdo_pgsql", "pdo_sqlite", "dom", "mbstring", "zlib", "pcntl", "posix", "curl", "pgsql",
		"bz2", "gd", "intl", "redis", "sodium", "zip",
	} {
		if !slices.Contains(loaded, want) {
			t.Errorf("%s is not loaded", want)
		}
	}
}

func TestCGI(t *testing.T) {
	out, err := run(t, host{}, []string{"GOPHPER_SAPI=php-cgi"}, "-d", "opcache.enable=0", "-v")
	if err != nil || !strings.Contains(out, "(cgi-fcgi)") {
		t.Errorf("%v\n%s", err, out)
	}
	out, err = run(t, host{}, nil, "-r", `var_dump(getenv("GOPHPER_SAPI"));`)
	if err != nil || out != "bool(false)\n" {
		t.Errorf("%v\n%s", err, out)
	}
}

func TestIntl(t *testing.T) {
	out, err := run(t, host{}, nil, "-r", `echo (new NumberFormatter("ja_JP", NumberFormatter::SPELLOUT))->format(2026);`)
	if err != nil || out != "二千二十六" {
		t.Errorf("%v\n%s", err, out)
	}
}

// TestExtensionLine checks that php.ini may still name an extension that
// used to be a file, and hears of one that does not exist.
func TestExtensionLine(t *testing.T) {
	for line, quiet := range map[string]bool{"intl": true, "zip.so": true, "nothing": false} {
		out, err := run(t, host{}, nil, "-d", "extension="+line, "-r", "echo 1;")
		if err != nil {
			t.Fatal(err)
		}
		if quiet && out != "1" || !quiet && !strings.Contains(out, "Unable to load dynamic library") {
			t.Errorf("extension=%s: %s", line, out)
		}
	}
}

// TestFlags times a script out, as a host does.
func TestFlags(t *testing.T) {
	var seconds int32
	var hard uint32
	h := host{
		setTimeout: func(n int32) { seconds = n },
		// The endless loop calls this. PHP clears the flags as it arms the
		// timer, so set_timeout would be too early.
		yield: func(m *base.Module) {
			if seconds != 7 {
				return
			}
			f, u32 := phpwasm.FlagsOf(m), binary.LittleEndian.Uint32
			hard = u32(m.Memory[u32(m.Memory[f.HardTimeout:]):])
			m.Memory[u32(m.Memory[f.TimedOut:])] = 1
			m.Memory[u32(m.Memory[f.VMInterrupt:])] = 1
		},
	}
	out, err := run(t, h, nil, "-d", "hard_timeout=3", "-r", `set_time_limit(7); for (;;) {}`)
	if exit := (*base.WasiExitError)(nil); !errors.As(err, &exit) || exit.Code != 255 {
		t.Errorf("ended with %v", err)
	}
	if !strings.Contains(out, "Maximum execution time of 7 seconds exceeded") {
		t.Error(out)
	}
	if hard != 3 {
		t.Errorf("hard_timeout is %d", hard)
	}
}

// extension is an extension of the host, by the messages of ABI.md.
type extension struct {
	defs     []byte
	problems []string
	// calls are what PHP sent, and next is what it gets for them.
	calls, next []string
	message     string
}

func (h host) Ext_defs(m *base.Module, out, n int32) int32 {
	if h.ext == nil {
		return 0
	}
	if int(n) >= len(h.ext.defs) {
		copy(m.Memory[uint32(out):], h.ext.defs)
	}
	return int32(len(h.ext.defs))
}

func (h host) Ext_problem(m *base.Module, p, n int32) {
	h.ext.problems = append(h.ext.problems, string(m.Memory[uint32(p):uint32(p)+uint32(n)]))
}

func (h host) Fn_call(m *base.Module, id, depth, p, n int32) int32 {
	return h.reply(m, fmt.Sprintf("call %d %d ", id, depth), p, n)
}

func (h host) Fn_resume(m *base.Module, depth, p, n int32) int32 {
	return h.reply(m, fmt.Sprintf("resume %d ", depth), p, n)
}

func (h host) reply(m *base.Module, what string, p, n int32) int32 {
	h.ext.calls = append(h.ext.calls, what+string(m.Memory[uint32(p):uint32(p)+uint32(n)]))
	h.ext.message, h.ext.next = h.ext.next[0], h.ext.next[1:]
	if h.ext.message[0] == 'q' {
		return -1 - int32(len(h.ext.message))
	}
	return int32(len(h.ext.message))
}

func (h host) Fn_take(m *base.Module, p, n int32) int32 {
	return int32(copy(m.Memory[uint32(p):uint32(p)+uint32(n)], h.ext.message))
}

// encode writes a uint32 for an int, and a string with its length and NUL. A
// []byte goes as it is.
func encode(parts ...any) string {
	var b []byte
	for _, p := range parts {
		switch p := p.(type) {
		case int:
			b = binary.LittleEndian.AppendUint32(b, uint32(p))
		case string:
			b = append(append(binary.LittleEndian.AppendUint32(b, uint32(len(p))), p...), 0)
		case []byte:
			b = append(b, p...)
		}
	}
	return string(b)
}

// extensionDefs declares go_twice(int $n, string $s = "x"): int as function 5.
var extensionDefs = encode(
	"hash", 1, "here.go:1", "demo", "1.2", 0, // constants
	1, "here.go:2", "go_twice", 5, 0, "int", "", "", 1, 2,
	"n", "int", 0, "", "s", "string", 16, `"x"`,
	0, 0, // classes and closures
)

func TestExtension(t *testing.T) {
	ext := &extension{defs: []byte(extensionDefs), next: []string{
		encode([]byte("q"), 0, []byte("f"), []byte("s"), "strlen", "", 1, []byte("s"), "abcd"),
		encode([]byte("r"), 0, 0, []byte("i"), 8, 0),
	}}
	out, err := run(t, host{ext: ext}, nil, "-r", `echo go_twice(4), phpversion("demo"), new ReflectionFunction("go_twice");`)
	if err != nil || !strings.HasPrefix(out, "81.2Function [ <internal:demo> function go_twice ]") ||
		!strings.Contains(out, "<required> int $n ]") || !strings.Contains(out, "<optional> string $s = \"x\" ]") || !strings.Contains(out, "- Return [ int ]") {
		t.Errorf("%v, %s", err, out)
	}
	want := []string{
		"call 5 " + ext.calls[0][7:9] + encode(2, []byte("i"), 4, 0, []byte("s"), "x"),
		"resume " + ext.calls[1][7:9] + "R" + encode([]byte("i"), 4, 0),
	}
	if !slices.Equal(ext.calls, want) {
		t.Errorf("PHP sent %q, not %q", ext.calls, want)
	}
}

// Definitions that end early are a problem PHP reports, wherever they end.
func TestExtensionDefinitions(t *testing.T) {
	for n := 1; n < len(extensionDefs); n += 3 {
		ext := &extension{defs: []byte(extensionDefs[:n])}
		out, err := run(t, host{ext: ext}, nil, "-r", "echo 1;")
		if exit := (*base.WasiExitError)(nil); !errors.As(err, &exit) || out != "" || !slices.Equal(ext.problems, []string{"gophper: the extension definitions cannot be read"}) {
			t.Errorf("%d bytes: %v, %q, %q", n, err, out, ext.problems)
		}
	}
}

// TestRecursion checks that no depth of recursion ends this process.
func TestRecursion(t *testing.T) {
	for name, tt := range map[string]struct{ code, want, ini string }{
		// PHP counts its own stack.
		"callbacks":            {code: `function f() { array_map("f", [1]); } f();`, want: "Maximum call stack size"},
		"methods":              {code: `class C { function __toString() { return "$this"; } } echo new C;`, want: "Maximum call stack size"},
		"a limit past the end": {code: `function f() { array_map("f", [1]); } f();`, want: "Maximum call stack size", ini: "zend.max_allowed_stack_size=64M"},
		"json":                 {code: `$a = []; for ($i = 0; $i < 1e6; $i++) $a = [$a]; echo json_encode($a, 0, PHP_INT_MAX) === false ? json_last_error_msg() : "?";`, want: ""},
		// Nothing in PHP counts these: scripts/stackguard does.
		"freeing arrays":  {code: `$a = null; for ($i = 0; $i < 5e6; $i++) $a = [$a]; echo "built"; $a = null;`, want: "built"},
		"freeing objects": {code: `$a = null; for ($i = 0; $i < 5e6; $i++) { $o = new stdClass; $o->a = $a; $a = $o; } unset($o); echo "built"; $a = null;`, want: "built"},
	} {
		t.Run(name, func(t *testing.T) {
			out, err := run(t, host{}, nil, "-d", "memory_limit=-1", "-d", cmp.Or(tt.ini, "display_errors=1"), "-r", tt.code)
			if !strings.Contains(out, tt.want) {
				t.Errorf("output: %.300s", out)
			}
			t.Logf("ended with %v", err)
		})
	}
}
