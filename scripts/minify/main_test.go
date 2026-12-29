package main

import (
	"strings"
	"testing"
)

func TestSource(t *testing.T) {
	in := `//go:build !amd64

// A comment.
package p

//go:linkname Fn2 example.com/p.Fn2
func Fn2(a int32) int32

func Fn1(a, b int32) (c int32) {
	if a == -1 { // why
		return a - -b
	}
	c = a &^ b
	return Fn2(c) + 'a'
}
`
	want := `//go:build !amd64

package p
//go:linkname Fn2 example.com/p.Fn2
func Fn2(a int32)int32
func Fn1(a,b int32)(c int32){if a== -1{return a- -b
}
c=a&^b
return Fn2(c)+'a'
}
`
	got, err := source([]byte(in))
	if err != nil || string(got) != want {
		t.Errorf("%v\n%s", err, got)
	}
}

func TestShorten(t *testing.T) {
	helpers := map[string]bool{}
	in := `*(*int32)(unsafe.Add(a, uint32(*(*uint8)(unsafe.Add(a, uint32(b))))+4)) = *(*float64)(unsafe.Add(a, _consts[3]))`
	want := `*_i32(a, uint32(*_u8(a, uint32(b)))+4) = *(*float64)(unsafe.Add(a, _consts[3]))`
	got, err := shorten([]byte(in), helpers)
	if err != nil || string(got) != want || !helpers["int32"] || !helpers["uint8"] || len(helpers) != 2 {
		t.Errorf("%v, %v\n%s", err, helpers, got)
	}
}

func TestAssembly(t *testing.T) {
	many := strings.Repeat("MOVD	R1, R2\n", 9)
	in := "#include \"textflag.h\"\n#define A x\n\nTEXT ·Fn1(SB), $8-8\nMOVD m+0(FP), R0\nMOVD	R0, R1;MOVD	R1, R2;MOVD.P	8(R1), R2;MOVD	R1, R2;a0:;JMP	a0\n" + many + "RET\n"
	want := "#include \"textflag.h\"\n#define A x\n\n#define B MOVD\nTEXT ·Fn1(SB),$8-8\nB m+0(FP),R0\nB	R0,R1;B	R1,R2;B.P	8(R1),R2;B	R1,R2;a0:JMP	a0\n" + strings.Repeat("B	R1,R2\n", 9) + "RET\n"
	got, err := assembly([]byte(in))
	if err != nil || string(got) != want {
		t.Errorf("%v\n%s", err, got)
	}
}

// TestAssemblyOperands names registers and the stack, and keeps apart what
// would read as something else.
func TestAssemblyOperands(t *testing.T) {
	line := "MOVQ	AX, 16(SP);MOVQ	$-1, AX;MOVQ	(AX), BX;LEAQ	-8(AX)(BX*4), AX;MOVQ	·c(SB), AX;MOVQ	l0+8(FP), AX\n"
	got, err := assembly([]byte("#include \"textflag.h\"\n\nTEXT ·AX(SB), $8-8\n" + strings.Repeat(line, 12) + "AX:RET\nDATA ·c+0(SB)/8, $1\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := "#include \"textflag.h\"\n\n#define A MOVQ\n#define B AX\n#define a (SP)\n#define C LEAQ\n#define D BX\nTEXT ·AX(SB),$8-8\n" +
		strings.Repeat("A	B,16a;A$-1,B;A(B),D;C-8(B)(D*4),B;A	·c(SB),B;A	l0+8(FP),B\n", 12) + "AX:RET\nDATA ·c+0(SB)/8,$1\n"
	if string(got) != want {
		t.Errorf("%s\nwant\n%s", got, want)
	}
}
