// Command minify makes the code that wasm2go wrote smaller, without changing
// what it compiles to.
//
// A Go module may hold 500 MiB of files, uncompressed, and every byte of wasm
// becomes about 20 bytes of source: assembly for two CPUs, and Go for the
// others. Nobody reads that code. So this takes out the space and comments
// that the compiler does not need, and gives what repeats most a short name.
//
// Usage: minify DIR
package main

import (
	"bytes"
	"cmp"
	"fmt"
	"go/scanner"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: minify DIR")
		os.Exit(2)
	}
	before, after, err := minifyDir(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "minify:", err)
		os.Exit(1)
	}
	fmt.Printf("minify: %d MiB of code are now %d MiB\n", before>>20, after>>20)
}

func minifyDir(dir string) (before, after int, err error) {
	var files []string
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		// Package base is the runtime, which people do read.
		if err == nil && d.IsDir() && d.Name() == "base" {
			return filepath.SkipDir
		}
		if ext := filepath.Ext(path); err == nil && (ext == ".go" || ext == ".s") {
			files = append(files, path)
		}
		return err
	})
	if err != nil {
		return 0, 0, err
	}
	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		free = make(chan struct{}, runtime.NumCPU())
		errs []error
	)
	for _, path := range files {
		free <- struct{}{}
		wg.Go(func() {
			defer func() { <-free }()
			in, err := os.ReadFile(path)
			var out []byte
			if err == nil {
				if filepath.Ext(path) == ".s" {
					out, err = assembly(in)
				} else {
					out, err = source(in)
				}
			}
			if err == nil {
				err = os.WriteFile(path, out, 0o644)
			}
			mu.Lock()
			defer mu.Unlock()
			before += len(in)
			after += len(out)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", path, err))
			}
		})
	}
	wg.Wait()
	if len(errs) > 0 {
		return 0, 0, errs[0]
	}
	return before, after, nil
}

// access is how the code reads and writes the wasm memory.
var access = regexp.MustCompile(`\(\*((?:u?int(?:8|16|32|64)|float(?:32|64)))\)\(unsafe\.Add\(a, `)

// source minifies a Go file.
func source(in []byte) ([]byte, error) {
	// (*int32)(unsafe.Add(a, x)) becomes i32_(a, x), a function that the
	// compiler inlines. Only the fallback for other CPUs has many.
	helpers := map[string]bool{}
	if bytes.Count(in, []byte("unsafe.Add(a, ")) > 20 {
		var err error
		if in, err = shorten(in, helpers); err != nil {
			return nil, err
		}
	}
	var out bytes.Buffer
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(in))
	var s scanner.Scanner
	var fail error
	s.Init(file, in, func(pos token.Position, msg string) { fail = fmt.Errorf("%v: %s", pos, msg) }, scanner.ScanComments)
	end := 0      // of the previous token in the input
	var last byte // written
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		start := file.Offset(pos)
		switch {
		case tok == token.COMMENT:
			if strings.HasPrefix(lit, "//go:") {
				if last != 0 && last != '\n' {
					out.WriteByte('\n')
				}
				out.WriteString(lit)
				out.WriteByte('\n')
				if strings.HasPrefix(lit, "//go:build") {
					out.WriteByte('\n')
				}
				last = '\n'
			} else if strings.Contains(lit, "DO NOT EDIT") {
				out.WriteString(lit + "\n\n")
				last = '\n'
			}
			end = start + len(lit)
			continue
		case tok == token.SEMICOLON && lit == "\n":
			if last != '\n' {
				out.WriteByte('\n')
				last = '\n'
			}
			continue
		}
		text := lit
		if text == "" || tok.IsOperator() {
			text = tok.String()
		}
		if last != 0 && start > end && needSpace(last, text[0]) {
			out.WriteByte(' ')
		}
		out.WriteString(text)
		last, end = text[len(text)-1], start+len(text)
	}
	if fail != nil {
		return nil, fail
	}
	for _, t := range slices.Sorted(maps.Keys(helpers)) {
		fmt.Fprintf(&out, "func %s(a unsafe.Pointer,x uint32)*%s{return(*%s)(unsafe.Add(a,x))}\n", helperName(t), t, t)
	}
	return out.Bytes(), nil
}

func helperName(t string) string { return "_" + t[:1] + strings.TrimLeft(t, "uintfloa") }

// shorten names the memory accesses, and notes which types it met.
func shorten(in []byte, helpers map[string]bool) ([]byte, error) {
	var out []byte
	for {
		m := access.FindSubmatchIndex(in)
		if m == nil {
			return append(out, in...), nil
		}
		t := string(in[m[2]:m[3]])
		// The two parentheses that close it: of Add, and of the conversion.
		depth, i := 1, m[1]
		for ; i < len(in) && depth > 0; i++ {
			switch in[i] {
			case '(':
				depth++
			case ')':
				depth--
			}
		}
		if i >= len(in) || in[i] != ')' {
			return nil, fmt.Errorf("an unknown form of memory access: %s", in[m[0]:min(m[0]+80, len(in))])
		}
		if bytes.HasPrefix(in[m[1]:], []byte("_consts[")) {
			// A uintptr, which the helper does not take.
			out, in = append(out, in[:m[1]]...), in[m[1]:]
			continue
		}
		helpers[t] = true
		out = append(out, in[:m[0]]...)
		out = append(out, helperName(t)+"(a, "...)
		// What is inside may have more.
		rest := slices.Concat(in[m[1]:i], in[i+1:])
		in = rest
	}
}

func word(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= 0x80
}

// needSpace tells whether two tokens would be read as another one.
func needSpace(a, b byte) bool {
	if word(a) || word(b) {
		return word(a) && word(b)
	}
	const operator = "+-*/%&|^<>=!:"
	return strings.IndexByte(operator, a) >= 0 && strings.IndexByte(operator, b) >= 0
}

var (
	spaces = regexp.MustCompile(` *([,;]) *`)
	names  = regexp.MustCompile(`[A-Za-z_][A-Za-z_0-9]*`)
	// repeated finds what may get a shorter name: an instruction, a register,
	// and the stack pointer as the base of an address. The first group is what
	// comes before it. A name after a middle dot is a symbol, and one before a
	// plus or a colon that of a parameter or a label.
	repeated = regexp.MustCompile(`(?m)(^|[;:,(\t \[])([A-Z][A-Z0-9_]+)|([0-9])(\(R?SP\))`)
	register = regexp.MustCompile(`^(R[0-9]+|[XF][0-9]+|[ABCD]X|[SD]I|BP|ZR|RSP|SP)$`)
	// gap is what separates an instruction from an operand that no name or
	// number begins.
	gap = regexp.MustCompile(`(?m)((?:^|[;:])[A-Za-z]+)[\t ]+([$(-])`)
)

// shortNames returns names that the assembler reads as nothing else, the
// shortest first. A name must not go on a number before it, as an exponent.
func shortNames(taken map[string]bool) []string {
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZacdfghjklmnqrstuvwyz"
	var out []string
	for _, a := range letters {
		out = append(out, string(a))
	}
	for _, a := range letters {
		for _, b := range letters {
			out = append(out, string(a)+string(b))
		}
	}
	return slices.DeleteFunc(out, func(n string) bool { return taken[n] || register.MatchString(n) })
}

// assembly minifies a file of Go's assembler.
func assembly(in []byte) ([]byte, error) {
	i := bytes.Index(in, []byte("\nTEXT "))
	if i < 0 {
		return in, nil
	}
	head, body := in[:i+1], spaces.ReplaceAll(in[i+1:], []byte("$1"))
	body = bytes.ReplaceAll(body, []byte(":;"), []byte(":"))

	taken := map[string]bool{}
	for _, n := range names.FindAll(in, -1) {
		taken[string(n)] = true
	}
	count := map[string]int{}
	each := func(replace func(name string) string) []byte {
		var out bytes.Buffer
		for line := range bytes.Lines(body) {
			// What these declare is in no macro's reach.
			if bytes.HasPrefix(line, []byte("TEXT ")) || bytes.HasPrefix(line, []byte("GLOBL ")) || bytes.HasPrefix(line, []byte("DATA ")) {
				out.Write(line)
				continue
			}
			end := 0
			for _, m := range repeated.FindAllSubmatchIndex(line, -1) {
				from, to := m[4], m[5]
				if from < 0 {
					from, to = m[8], m[9]
				}
				name := string(line[from:to])
				// An operand in capitals is a register or a constant.
				first := from == 0 || line[from-1] == ';' || line[from-1] == ':'
				if !first && name[0] != '(' && !register.MatchString(name) {
					continue
				}
				if to < len(line) && (word(line[to]) || line[to] == ':' || line[to] == '+') {
					continue
				}
				out.Write(line[end:from])
				out.WriteString(replace(name))
				end = to
			}
			out.Write(line[end:])
		}
		return out.Bytes()
	}
	each(func(name string) string {
		count[name]++
		return name
	})

	used := slices.SortedFunc(maps.Keys(count), func(a, b string) int {
		return cmp.Or(cmp.Compare(count[b]*(len(b)-1), count[a]*(len(a)-1)), cmp.Compare(a, b))
	})
	short := map[string]string{}
	var defines bytes.Buffer
	free := shortNames(taken)
	// The stack pointer comes after a number, which a capital such as E or X
	// could go on.
	safe := func(n string) bool { return len(n) == 1 && n >= "a" }
	stack := slices.IndexFunc(free, safe)
	for _, name := range used {
		if len(free) == 0 {
			break
		}
		at := 0
		if name[0] == '(' {
			if at = stack; at < 0 {
				continue
			}
		}
		define := fmt.Sprintf("#define %s %s\n", free[at], name)
		if count[name]*(len(name)-len(free[at])) <= len(define) {
			continue
		}
		short[name] = free[at]
		free = slices.Delete(free, at, at+1)
		stack = slices.IndexFunc(free, safe)
		defines.WriteString(define)
	}
	body = each(func(name string) string { return cmp.Or(short[name], name) })
	return slices.Concat(head, defines.Bytes(), gap.ReplaceAll(body, []byte("$1$2"))), nil
}
