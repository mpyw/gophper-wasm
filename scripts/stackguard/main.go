// Command stackguard makes unbounded recursion in a wasm module end as a
// trap.
//
// wasm2go turns a wasm call into a Go call, so recursion grows the Go stack,
// and a Go stack over its limit ends the whole process. clang's shadow stack
// (global 0) is far smaller, and running out of it is a trap. That bounds
// every recursion through a function that takes a shadow stack frame. PHP
// frees nested arrays through functions that take none.
//
// This finds every cycle of calls, and gives one function of each a check for
// the end of the stack, and a frame if it has none.
//
// A fiber's stack is a block amid the heap, which nothing guards. The check
// is against a global that it adds, the end of the stack in use. The host sets
// it when it switches stacks. It is 0 for the main stack.
//
// Usage: stackguard IN.wasm OUT.wasm
package main

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"fmt"
	"os"
	"slices"
)

// frameSize is what a guarded function takes from the 8 MiB shadow stack:
// 262144 levels at most.
const frameSize = 32

// reserve is what a check leaves of the stack for the calls up to the next
// one, and for the host's functions that call back.
const reserve = 64 << 10

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: stackguard IN.wasm OUT.wasm")
		os.Exit(2)
	}
	in, err := os.ReadFile(os.Args[1])
	if err == nil {
		var out []byte
		if out, err = guard(in); err == nil {
			err = os.WriteFile(os.Args[2], out, 0o644)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "stackguard:", err)
		os.Exit(1)
	}
}

type funcType struct{ params, results []byte }

// function is one function of the code section.
type function struct {
	typ    uint32
	locals []byte // the local declarations, as encoded
	code   []byte // the instructions, with the final end
	instrs []instr
	framed bool
	calls  []uint32 // function indices
	tables []uint32 // types of its call_indirects
}

// instr is one instruction of a function's code.
type instr struct {
	op         byte
	start, end int
	arg        uint32 // of call, call_indirect, global.set and br
	depth      int    // the number of blocks around it
}

type module struct {
	types    []funcType
	imported []uint32 // types of the imported functions
	funcs    []*function
	inTable  map[uint32]bool
	globals  uint32
}

func guard(wasm []byte) (out []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("malformed or unsupported module: %v", r)
		}
	}()
	if !bytes.HasPrefix(wasm, []byte("\x00asm\x01\x00\x00\x00")) {
		return nil, fmt.Errorf("not a wasm module")
	}
	m := &module{inTable: map[uint32]bool{}}
	for r := (&reader{b: wasm, i: 8}); r.i < len(wasm); {
		id := r.byte()
		body := r.bytes(int(r.u32()))
		m.section(id, &reader{b: body})
	}
	guarded := m.breakCycles()
	fmt.Printf("stackguard: guarded %d of %d functions\n", len(guarded), len(m.funcs))

	out = append(out, wasm[:8]...)
	for r := (&reader{b: wasm, i: 8}); r.i < len(wasm); {
		id := r.byte()
		body := r.bytes(int(r.u32()))
		switch id {
		case 6:
			r := &reader{b: body}
			r.u32()
			// A mutable i32 that starts as 0.
			body = slices.Concat(binary.AppendUvarint(nil, uint64(m.globals+1)), body[r.i:], []byte{0x7f, 1, 0x41, 0, 0x0b})
		case 10:
			body = m.encodeCode(guarded)
		}
		out = append(out, id)
		out = binary.AppendUvarint(out, uint64(len(body)))
		out = append(out, body...)
	}
	return out, nil
}

func (m *module) section(id byte, r *reader) {
	switch id {
	case 1:
		for range r.u32() {
			if form := r.byte(); form != 0x60 {
				panic(fmt.Sprintf("type form %#x", form))
			}
			m.types = append(m.types, funcType{r.bytes(int(r.u32())), r.bytes(int(r.u32()))})
		}
	case 2:
		for range r.u32() {
			r.bytes(int(r.u32()))
			r.bytes(int(r.u32()))
			if kind := r.byte(); kind != 0 {
				panic(fmt.Sprintf("import of kind %d", kind))
			}
			m.imported = append(m.imported, r.u32())
		}
	case 3:
		for range r.u32() {
			m.funcs = append(m.funcs, &function{typ: r.u32()})
		}
	case 6:
		m.globals = r.u32()
	case 9:
		for range r.u32() {
			if flags := r.u32(); flags != 0 {
				panic(fmt.Sprintf("element segment with flags %d", flags))
			}
			for r.instr().op != 0x0b {
			}
			for range r.u32() {
				m.inTable[r.u32()] = true
			}
		}
	case 10:
		for i := range r.u32() {
			m.funcs[i].parse(r.bytes(int(r.u32())))
		}
	}
}

func (f *function) parse(body []byte) {
	r := &reader{b: body}
	for range r.u32() {
		r.u32()
		r.byte()
	}
	f.locals, f.code = body[:r.i], body[r.i:]
	r = &reader{b: f.code}
	depth, entry := 0, true
	for r.i < len(f.code) {
		in := r.instr()
		in.depth = depth
		switch in.op {
		case 0x02, 0x03, 0x04, 0x06:
			depth++
		case 0x0b, 0x18:
			depth--
		case 0x10:
			f.calls = append(f.calls, in.arg)
		case 0x11:
			f.tables = append(f.tables, in.arg)
		case 0x24:
			// clang takes the frame first thing. One taken later, by a
			// function inlined here, may be on another path.
			f.framed = f.framed || entry && in.arg == 0
		}
		// Everything that can leave the straight line from the entry.
		switch in.op {
		case 0x03, 0x04, 0x06, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f, 0x10, 0x11:
			entry = false
		}
		f.instrs = append(f.instrs, in)
	}
}

// breakCycles returns the functions to guard: without them, no cycle of calls
// is left.
//
// The graph has a node for each function, and after them one for each type.
// A call_indirect is an edge to its type, which has one to every function of
// that type in the table.
func (m *module) breakCycles() map[int]bool {
	base := uint32(len(m.imported))
	types := len(m.funcs)
	edges := make([][]int, types+len(m.types))
	for i, f := range m.funcs {
		for _, c := range f.calls {
			if c >= base {
				edges[i] = append(edges[i], int(c-base))
			}
		}
		for _, t := range f.tables {
			edges[i] = append(edges[i], types+int(t))
		}
		slices.Sort(edges[i])
		edges[i] = slices.Compact(edges[i])
		if m.inTable[base+uint32(i)] {
			edges[types+int(f.typ)] = append(edges[types+int(f.typ)], i)
		}
	}
	all := make([]int, len(edges))
	for i := range all {
		all[i] = i
	}
	guarded := map[int]bool{}
	for work := components(edges, all); len(work) > 0; {
		c := work[len(work)-1]
		work = work[:len(work)-1]
		v := busiest(edges, c, types)
		guarded[v] = true
		work = append(work, components(edges, slices.DeleteFunc(c, func(w int) bool { return w == v }))...)
	}
	return guarded
}

// busiest returns the function of the component c that the most pairs of a
// caller and a callee go through. Nodes from types on are types.
func busiest(edges [][]int, c []int, types int) int {
	in, out := map[int]int{}, map[int]int{}
	for _, v := range c {
		in[v] = 0
	}
	each := func(visit func(v, w int)) {
		for _, v := range c {
			for _, w := range edges[v] {
				if _, ok := in[w]; ok {
					visit(v, w)
				}
			}
		}
	}
	each(func(v, w int) { in[w]++; out[v]++ })
	score := map[int]int{}
	callers, callees := map[int]int{}, map[int]int{}
	each(func(v, w int) {
		callers[w] += cond(v >= types, in[v], 1)
		callees[v] += cond(w >= types, out[w], 1)
	})
	for _, v := range c {
		if v < types {
			score[v] = callers[v] * callees[v]
		}
	}
	return slices.MaxFunc(c, func(a, b int) int {
		return cmp.Or(cmp.Compare(score[a], score[b]), cmp.Compare(b, a))
	})
}

func cond(ok bool, a, b int) int {
	if ok {
		return a
	}
	return b
}

// components returns the strongly connected components among nodes that hold
// a cycle. It is Tarjan's algorithm, with a stack of its own.
func components(edges [][]int, nodes []int) [][]int {
	const unseen = -1
	index, low := make(map[int]int, len(nodes)), make(map[int]int, len(nodes))
	for _, v := range nodes {
		index[v] = unseen
	}
	onStack := map[int]bool{}
	var stack []int
	var found [][]int
	next := 0
	type visit struct{ v, edge int }
	for _, root := range nodes {
		if index[root] != unseen {
			continue
		}
		visits := []visit{{root, 0}}
		for len(visits) > 0 {
			top := &visits[len(visits)-1]
			v := top.v
			if index[v] == unseen {
				index[v], low[v] = next, next
				next++
				stack = append(stack, v)
				onStack[v] = true
			}
			if top.edge < len(edges[v]) {
				w := edges[v][top.edge]
				top.edge++
				if at, ok := index[w]; !ok {
					continue
				} else if at == unseen {
					visits = append(visits, visit{w, 0})
				} else if onStack[w] {
					low[v] = min(low[v], at)
				}
				continue
			}
			visits = visits[:len(visits)-1]
			if len(visits) > 0 {
				p := visits[len(visits)-1].v
				low[p] = min(low[p], low[v])
			}
			if low[v] != index[v] {
				continue
			}
			at := len(stack) - 1
			for stack[at] != v {
				at--
			}
			c := slices.Clone(stack[at:])
			stack = stack[:at]
			for _, w := range c {
				onStack[w] = false
			}
			if len(c) > 1 || slices.Contains(edges[v], v) {
				found = append(found, c)
			}
		}
	}
	return found
}

func (m *module) encodeCode(guarded map[int]bool) []byte {
	out := binary.AppendUvarint(nil, uint64(len(m.funcs)))
	for i, f := range m.funcs {
		code := f.code
		if guarded[i] {
			code = f.guardedCode(m.types[f.typ], m.globals)
		}
		out = binary.AppendUvarint(out, uint64(len(f.locals)+len(code)))
		out = append(out, f.locals...)
		out = append(out, code...)
	}
	return out
}

// guardedCode puts the check first. A function without a frame it wraps in a
// block too: a frame is taken before it, and given back after it. Every return
// becomes a branch to the block's end.
func (f *function) guardedCode(t funcType, end uint32) []byte {
	check := []byte{0x23, 0, 0x23} // global 0 - end < reserve
	check = binary.AppendUvarint(check, uint64(end))
	check = append(check, 0x6b, 0x41, reserve&0x7f|0x80, reserve>>7&0x7f|0x80, reserve>>14, // in LEB128
		0x48,
		0x04, 0x40, 0x00, 0x0b) // if unreachable end
	if f.framed {
		return append(check, f.code...)
	}
	if len(t.results) > 1 {
		panic("a function with several results")
	}
	out := append(check,
		0x23, 0, 0x41, frameSize, 0x6b, 0x24, 0, // global 0 -= frameSize
		0x02)
	if len(t.results) == 1 {
		out = append(out, t.results[0])
	} else {
		out = append(out, 0x40)
	}
	for _, in := range f.instrs {
		if in.op == 0x0f {
			out = append(out, 0x0c)
			out = binary.AppendUvarint(out, uint64(in.depth))
			continue
		}
		if in.op == 0x12 || in.op == 0x13 {
			panic("a tail call")
		}
		out = append(out, f.code[in.start:in.end]...)
	}
	return append(out, 0x23, 0, 0x41, frameSize, 0x6a, 0x24, 0, 0x0b)
}

// reader decodes a part of a module. It panics past the end.
type reader struct {
	b []byte
	i int
}

func (r *reader) byte() byte {
	r.i++
	return r.b[r.i-1]
}

func (r *reader) bytes(n int) []byte {
	r.i += n
	return r.b[r.i-n : r.i]
}

func (r *reader) u32() uint32 {
	v, n := binary.Uvarint(r.b[r.i:])
	if n <= 0 {
		panic("a bad integer")
	}
	r.i += n
	return uint32(v)
}

// skipInt skips a LEB128 integer of any width and sign.
func (r *reader) skipInt() {
	for r.byte()&0x80 != 0 {
	}
}

// instr reads one instruction, and panics on one that clang does not emit
// for the features this build enables.
func (r *reader) instr() instr {
	in := instr{start: r.i}
	in.op = r.byte()
	switch op := in.op; {
	case op == 0x02 || op == 0x03 || op == 0x04 || op == 0x06: // block, loop, if, try
		r.skipInt()
	case op == 0x0c || op == 0x0d || op == 0x10 || op == 0x23 || op == 0x24: // br, br_if, call, global.get, global.set
		in.arg = r.u32()
	case op == 0x07 || op == 0x08 || op == 0x09 || op == 0x18: // catch, throw, rethrow, delegate
		r.u32()
	case op >= 0x20 && op <= 0x22: // locals
		r.u32()
	case op == 0x0e: // br_table
		for range r.u32() + 1 {
			r.u32()
		}
	case op == 0x11: // call_indirect
		in.arg = r.u32()
		r.u32()
	case op == 0x1c: // select with types
		r.bytes(int(r.u32()))
	case op >= 0x28 && op <= 0x3e: // loads and stores
		r.u32()
		r.skipInt()
	case op == 0x3f || op == 0x40: // memory.size, memory.grow
		r.byte()
	case op == 0x41 || op == 0x42: // integer constants
		r.skipInt()
	case op == 0x43:
		r.bytes(4)
	case op == 0x44:
		r.bytes(8)
	case op == 0xfc:
		switch sub := r.u32(); {
		case sub <= 7: // saturating truncation
		case sub == 8 || sub == 10: // memory.init, memory.copy
			r.u32()
			r.u32()
		case sub == 9 || sub == 11: // data.drop, memory.fill
			r.u32()
		default:
			panic(fmt.Sprintf("instruction 0xfc %d", sub))
		}
	case op <= 0x01 || op == 0x05 || op == 0x0b || op == 0x0f || op == 0x19 || op == 0x1a || op == 0x1b: // no operands
	case op >= 0x45 && op <= 0xc4: // arithmetic
	default:
		panic(fmt.Sprintf("instruction %#x", op))
	}
	in.end = r.i
	return in
}
