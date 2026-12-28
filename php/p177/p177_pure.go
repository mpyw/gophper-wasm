//go:build !arm64 && !amd64

package p177

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p176"
	"unsafe"
)

func Fn190(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, f, c, g, p, q, r, s int32
	var t, u, v, d, w int32
	var x int64
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9561(m, i, e, 8719011, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto e
	}
f:
	m.G0 = b + 32
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	c = f - 8
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto g
	}
	x = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	Fn342(m, g, x)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn338(m, s, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = 0
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Fn146(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, p, b, g, q, h, r, c, s, t, i, u, v, j, k, l int32
	var n, w, x, d, y, e, o, z, A, B, C, D, E int32
	var F int64
	f = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	g = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != g {
		goto d
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 4 {
		goto e
	}
	i = 1
	u = Fn9548(m, c, b+12, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	j = c
	k = 9
	l = i
f:
	n = 0
	Fn9525(m, k, l, n, n, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn83(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = d - 8
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto h
	}
	F = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	Fn342(m, o, F)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn338(m, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto g
d:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = f
		k = g
		l = f
		goto f
	}
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn146(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, r, s, t, h, u, v, g, w, x, y, j, z, k, A int32
	var l, n, e, B, C, b, o, D, f, E, F, G, H, I, J, K int32
	var c, d, L, N, p, O int32
	var P, Q, R, S, T, U, V, W int64
	i = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < i {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)+56))
	g = m.T0[v].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = Fn239(m, h-32, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if k != 0 {
		goto i
	}
d:
	O = m.G0
	m.G0 = O + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto d
	}
c:
	return
h:
	j = 0
	Fn11869(m, j, 8491948, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto d
i:
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = i
	n = k
	e = A
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B&4 != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = C
	o = e + 24
l:
	if b == 0 {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch D {
	case 0, 10:
		goto e
	default:
	}
	f = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch E - 3 {
	case 0:
		goto m
	default:
		c = f
	case 2:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 8:
		goto q
	case 13:
		goto r
	case 15:
		goto s
	}
a:
	d = c
b:
	if d != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn159(m, L, b, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
e:
	p = n - 1
	if p != 0 {
		l = b
		n = p
		e = o
		goto j
	}
	goto d
k:
	b = l
	o = e + 16
	goto l
r:
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	W = *(*int64)(unsafe.Add(a, uint32(b+24)))
	c = base.B2i32(V^6874010861743337065|(W^7310575178854198885) == 0)
	goto a
s:
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	T = *(*int64)(unsafe.Add(a, uint32(b+24)))
	U = int64(*(*uint16)(unsafe.Add(a, uint32(b+32))))
	d = base.B2i32(S^6874010861743337065|(T^7017839073089909875)|(U^25972) == 0)
	goto b
q:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	R = *(*int64)(unsafe.Add(a, uint32(b+19)))
	if Q^7954890152741135730|(R^8315161612809040501) != 0 {
		c = f
		goto a
	}
	d = 1
	goto b
p:
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if P != 7809653462537629289 {
		c = f
		goto a
	}
	d = 1
	goto b
m:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+18))))
	if J^28261|(K^100) != 0 {
		c = f
		goto a
	}
	d = 1
	goto b
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b+19)))
	if H^1920103779|(I^1953391986) != 0 {
		c = f
		goto a
	}
	d = 1
	goto b
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if F^1918989427|(G^116) != 0 {
		c = f
		goto a
	}
	d = 1
	goto b
}
func Fn264(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, e, p, f, q, d, r, g, s, t, u, c, h, v, i int32
	var j, k, l, n, w, x, y, z, A int32
	_ = y
	o = m.G0
	b = o - 16
	m.G0 = b
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != e {
		goto c
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 4 {
		goto d
	}
	s = Fn9548(m, d, b+12, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		i = 9
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = u
f:
	if 0 <= c {
		goto g
	}
	h = 1
	Fn9533(m, h, 9211118, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = h
e:
	j = d
	k = i
	l = 1
h:
	n = 0
	Fn9525(m, k, l, n, n, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	if 71582789 <= uint32(c) {
		goto i
	}
	Fn260(m, l1, c*60, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		j = 0
		k = e
		l = 0
		goto h
	}
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = g
	goto f
i:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = Fn9980(m, x, 9230319, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, e, p, f, q, d, r, g, s, t, u, c, h, v, i int32
	var j, k, l, n, w, x, y, z, A int32
	_ = y
	o = m.G0
	b = o - 16
	m.G0 = b
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != e {
		goto c
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 4 {
		goto d
	}
	s = Fn9548(m, d, b+12, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		i = 9
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = u
f:
	if 0 <= c {
		goto g
	}
	h = 1
	Fn9533(m, h, 9211118, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = h
e:
	j = d
	k = i
	l = 1
h:
	n = 0
	Fn9525(m, k, l, n, n, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	if 1193047 <= uint32(c) {
		goto i
	}
	Fn260(m, l1, c*3600, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		j = 0
		k = e
		l = 0
		goto h
	}
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = g
	goto f
i:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = Fn9980(m, x, 9230319, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn308(m *base.Module, l0 int32) {
	a := m.M
	var b, k, c, l, d, n, e, o, f, p, g, q, h, r, i, s int32
	var j, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if f != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if g != 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if h != 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if i != 0 {
		goto q
	}
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if j != 0 {
		goto s
	}
b:
	Fn9438(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
c:
	Fn9438(m, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto d
	}
a:
	return
e:
	Fn9438(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto f
g:
	Fn9438(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto h
i:
	Fn9438(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto j
k:
	Fn9438(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto l
m:
	Fn9438(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto n
o:
	Fn9438(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto p
q:
	Fn9438(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto r
s:
	Fn312(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, d, i int32
	var c, j, k, l, n, o, p, q int64
	b = Fn322(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if f == 0 {
		goto b
	}
c:
	base.MemoryCopy(m, b+72, l1, int32(104))
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 1
	Fn338(m, b, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		Fn341(m, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
		return b
	}
a:
	return 0
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	base.MemoryFill(m, b+72, int32(0), int32(104))
	if h != 0 {
		goto f
	}
	c = 1
g:
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c * j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k * c
	l = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l * c
	n = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n * c
	o = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o * c
	p = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p * c
	q = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q * c
	goto d
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if g == 0 {
		goto e
	}
	goto c
f:
	c = -1
	goto g
}
func Fn358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, f, p, g, q, b, r, s, t, d, u, v, h, w, x int32
	var y, i, j, z, e, k, A, B, C, c, l, D int32
	_ = B
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	f = 0
	if l0 == f {
		c = f
		goto c
	}
	p = Fn27963(m, l0, 9209737)
	a = m.M
	if p != 0 {
		goto e
	}
	b = Fn12507(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s == 0 {
		goto f
	}
	d = Fn12504(m, l0, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn12496(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	h = Fn399(m, d, 8989422, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[x].(func(*base.Module, int32))(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h != 0 {
		e = h
		goto g
	}
b:
	i = 0
	j = Fn399(m, l0, 8989422, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j == 0 {
		c = i
		goto c
	}
	e = j
g:
	k = Fn12606(m, 177, 176, e, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		c = k
		goto c
	}
	B = Fn9230(m, e, 3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = 0
c:
	l = c
h:
	D = m.G0
	m.G0 = D + 32
	return l
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = 0
	Fn8924(m, g, 2, 8541739, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		l = 0
		goto h
	}
a:
	return 0
f:
	Fn12496(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn472(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l, e, n, o, p, q, f, r int32
	_ = p
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	i = Fn9560(m, h, 9286823, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		goto c
	}
	if 0 <= c {
		goto c
	}
	Fn9533(m, 2, 8750114, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = Fn526(m, l, 0, d, c, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = Fn9569(m, l1, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(f-4))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(f-8))) = e
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, p, q, r, s, f, g, t, h, i, u, b, j, v, d int32
	var w, x, k, y, c, l, n, z int32
	e = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = Fn15421(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l2 == 0 {
		c = e
		goto b
	}
	if p != 6 {
		goto c
	}
	switch l2 - 1 {
	case 0:
		c = e
		goto b
	default:
		l = 8811840
	case 5:
		goto d
	}
e:
	n = 0
	Fn8924(m, n, 2, l, n)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return -1
	}
a:
	return 0
b:
	return c
c:
	l = 8496777
	goto e
d:
	r = Fn16395(m, l0, 6)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 0 < r {
		c = e
		goto b
	}
	f = -1
	g = Fn14949(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g == 0 {
		c = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if h == 0 {
		goto f
	}
	b = h
g:
	j = g
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = base.I32_rem_s(v+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == d {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+d<<2))) = j
	k = Fn14949(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		j = k
		goto h
	}
	c = f
	goto b
f:
	i = Fn9514(m, 1, 72)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = i
	b = i
	goto g
i:
	x = base.I32_rem_s(base.I32_extend8_s(d+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	goto j
}
func Fn578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, i, j, B, e, k, C, D, E, f, F, l, n, o, p int32
	var q, G, H, r, I, J, K, g, L, N, s, b, h, t, u, v int32
	var w, O, P, x, Q, R, S, c, T, U, V, W, d, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	i = l1 + 128
	j = Fn13396(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k == e {
		f = e
		goto d
	}
	C = Fn16461(m, k)
	a = m.M
	if C <= j {
		f = e
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	E = Fn16462(m, D, j)
	a = m.M
	f = E
d:
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	l = Fn15808(m, f+24, F)
	a = m.M
	if z != 18 {
		b = l0
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if n == 0 {
		b = l0
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if o == 0 {
		b = l0
		goto a
	}
	p = 8702339
	q = 8921424
	G = *(*int32)(unsafe.Add(a, uint32(o)+8))
	H = Fn27955(m, p)
	a = m.M
	r = Fn11250(m, G, p, H)
	a = m.M
	if r == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = Fn27955(m, q)
	a = m.M
	K = Fn11250(m, I, q, J)
	a = m.M
	g = K
f:
	if g == 0 {
		b = l0
		goto a
	}
	L = Fn11659(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 0 {
		goto g
	}
	s = l0
h:
	b = s
a:
	h = 9
	t = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if t == 0 {
		d = h
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if u == 0 {
		d = h
		goto b
	}
	v = 8702339
	w = 8733908
	O = *(*int32)(unsafe.Add(a, uint32(u)+8))
	P = Fn27955(m, v)
	a = m.M
	x = Fn11250(m, O, v, P)
	a = m.M
	if x == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	R = Fn27955(m, w)
	a = m.M
	S = Fn11250(m, Q, w, R)
	a = m.M
	c = S
j:
	if c == 0 {
		d = h
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if T == 4 {
		goto k
	}
	V = Fn11633(m, c, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	d = V
b:
	if uint32(d) < uint32(A) {
		goto l
	}
	y = b
m:
	return y
c:
	return 0
e:
	g = 0
	goto f
g:
	s = 1
	goto h
i:
	c = 0
	goto j
k:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	d = U
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = 22
	y = 0
	goto m
}
func Fn889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, f, d, g, e, l, n, b, h, i, o int32
	var j int64
	k = m.G0
	c = k - 16
	m.G0 = c
	f = l0 + 27
	j = base.I64_extend_i32_u(f) + base.I64_extend_i32_u(l1)
	if uint64(j) < 4294967296 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	i = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Fn11865(m, i, 9228203, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = base.I32_wrap_i64(j) & -8
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(256-e) < uint32(d) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = d + e
	b = g + e
	h = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	m.G0 = c + 16
	return b
a:
	l = Fn9485(m, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		h = 1
		goto d
	}
c:
	return 0
}
func Fn989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, b, c, n, o, d, p, q, r int32
	var s int32
	_, _ = g, k
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto d
	}
	g = 25702544
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = 1
	if h != 0 {
		goto b
	}
e:
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	if b == 0 {
		goto a
	}
	c = b - 1
	*(*int32)(unsafe.Add(a, _consts[9])) = c
	if c != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if n != 0 {
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, _consts[8])) = 0
	Fn11406(m, l1, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	s = m.G0
	m.G0 = s + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	if i != 0 {
		goto c
	}
h:
	k = 25702544
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[8])) = 1
	if l != 0 {
		goto b
	}
	goto e
c:
	Fn27701(m)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 0 {
		goto c
	}
	goto h
f:
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	d = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if d != 0 {
		goto i
	}
j:
	q = 0
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(q)
	goto a
i:
	m.T0[d].(func(*base.Module))(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto j
	}
g:
	return 0
}
func Fn1110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, d, f, n, b, o, p, g, c, h, q, r, s, i, t int32
	var u, v, w, j, x, y, z, A, e, B int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto f
	}
	d = 0
	if l0 == d {
		b = d
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		b = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	b = n
c:
	if b == 0 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 1 {
		goto h
	}
	g = l1
i:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if q != 2 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 3 {
		goto j
	}
k:
	Fn11873(m, 8670028, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = -1
d:
	B = m.G0
	m.G0 = B + 32
	return e
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn1201(m, 11, 1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = -1
		goto d
	}
b:
	return 0
h:
	g = 25641172
	goto i
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if j != 0 {
		goto l
	}
e:
	z = Fn12622(m, c+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	e = 0
	goto d
j:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	i = c + 18
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s^11825|(t^48) == 0 {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u^11825|(v^49) == 0 {
		goto a
	}
	goto k
l:
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[x].(func(*base.Module, int32))(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn1131(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, s, b, e, t, f, u, c, v, w, g, h, x, i, j, k int32
	var l, y, n, o, p, q, z, A, B, C, r, D, E, F int32
	d = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != e {
		goto d
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto e
	}
	g = 1
	h = Fn9542(m, c, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		n = h
		goto c
	}
	i = c
	j = 9
	k = g
	l = 4
f:
	Fn9525(m, j, k, 0, l, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = o - 16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Fn12419(m, C, n+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	Fn1506(m, r, l1, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
d:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		i = d
		j = e
		k = d
		l = 0
		goto f
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	n = w
	goto c
g:
	z = *(*int32)(unsafe.Add(a, uint32(o)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn11869(m, 0, 9034556, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	Fn1201(m, 11, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bf, n, j, bg, b, f, y, J, o, bh, K, L, bi, N, O, bj int32
	var P, bk, bl, bm, v, Q, r, w, R, S, z, bn, A, T, U, bo int32
	var V, bp, bq, br, W, X, bs, bt, Y, Z, aa, ab, ac, ad, ae, af int32
	var B, C, s, p, ag, bu, d, e, g, h, q, i, ah, bv, ai, aj int32
	var ak, bw, bx, by, al, am, an, ao, ap, aq, D, ar, as, at, au, bz int32
	var bA, bB, av, aw, E, ax, ay, az, aA, bC, bD, bE, aB, aC, aD, aE int32
	var aF, F, aG, aH, aI, aJ, bF, bG, bH, aK, aL, G, aM, aN, aO, aP int32
	var bI, bJ, bK, aQ, aR, aS, aT, aU, bL, bM, bN, aV, aW, t, u, k int32
	var aX, x, l, aY, aZ, a0, a1, a2, bO, a3, bP, bQ, bR, bS, a4, a5 int32
	var a6, H, bT, a7, a8, I, c, a9, bU, bV, bW, ba, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, bb, bc, bd, be int32
	bf = m.G0
	n = bf - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l1
	j = l1 + l2
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = bg
n:
	f = n + 12
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	J = 1
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if bh == J {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if v != 0 {
		goto q
	}
	W = y
	X = y
r:
	ab = v
	ac = W
	ad = o
	ae = X
	af = 0
s:
	B = af
	C = ab
	s = ac
	p = ad
	ag = ae
f:
	if B == 0 {
		goto t
	}
	x = C
	l = p
u:
	if uint32(j) <= uint32(l) {
		goto v
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if -64 <= aZ {
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a4 = aZ&63 | bS<<6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	a5 = 1
	a6 = l + a5
	H = x - a5
	if H != 0 {
		x = H
		l = a6
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bT+s<<2))) = a4
	a7 = H
	a8 = a6
x:
	B = 0
	C = a7
	p = a8
	goto f
g:
	m.G0 = n + 16
	return be
y:
	be = -1
	goto g
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a9
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = bW
z:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, ba, n+8, a9+bV<<2)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, b1, b2, b4)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto h
	}
	if b6 != 0 {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = 0
	if bZ == 15 {
		ba = bb
		goto z
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = bc
	if c == 15 {
		b = bd
		goto n
	}
	be = bc
	goto g
d:
	c = I
	goto a
o:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L == K {
		I = J
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bi) < uint32(N+O) {
		goto A
	}
	P = N << 2
	if P != 0 {
		goto B
	}
C:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl + bm
	goto p
A:
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bj)
	c = 15
	goto a
B:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bk+O<<2, L, P)
	goto C
i:
	ab = Z
	ac = r
	ad = aa
	ae = w
	af = 1
	goto s
D:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z&63 | bt<<6
	Y = 1
	Z = v - Y
	aa = o + Y
	goto i
q:
	if uint32(j) <= uint32(o) {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(w) <= uint32(r) {
		I = 15
		goto d
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if S == R {
		Z = v
		aa = o
		goto i
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(S) <= uint32(z) {
		goto F
	}
G:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(A)
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if T == A {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(w) < uint32(U+r) {
		goto I
	}
	V = U << 2
	if V != 0 {
		goto J
	}
K:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	br = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq + br
	W = r
	X = w
	goto r
E:
	Q = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	I = Q
	goto d
F:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if uint32(z) <= uint32(bn) {
		goto D
	}
	goto G
H:
	c = 1
	goto a
I:
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	c = 15
	goto a
J:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bp+r<<2, T, V)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	c = 15
	goto a
e:
	goto L
t:
	if uint32(p) < uint32(j) {
		goto M
	}
	aX = p
N:
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	c = 0
	goto a
M:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = bu
	e = p
O:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(g) <= uint32(d) {
		goto e
	}
	h = e + 1
	q = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	i = q & 255
	if 0 <= q {
		goto P
	}
	if uint32(q) <= 4294967263 {
		goto Q
	}
	if uint32(q) <= 4294967279 {
		goto R
	}
	if uint32(q) <= 4294967284 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aS == 0 {
		goto T
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(aT+d) {
		goto e
	}
	aU = aT << 2
	if aU != 0 {
		goto U
	}
V:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = bM + bN
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	k = aV
b:
	if j != h {
		d = k
		e = h
		goto O
	}
	aX = j
	goto N
P:
	ah = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bv+d<<2))) = i
	k = ah
	goto b
c:
	B = 1
	C = t
	s = d
	p = u
	ag = g
	goto f
Q:
	if !(uint32(q) <= 4294967233) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = i & 31
		am = 1
		t = am
		u = e + am
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ai == 0 {
		goto W
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(aj+d) {
		goto e
	}
	ak = aj << 2
	if ak != 0 {
		goto X
	}
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = bx + by
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	k = al
	goto b
W:
	c = 1
	goto a
X:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bw+d<<2, ai, ak)
	goto Y
j:
	t = aW
	u = e + 1
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i & 15
	if j == h {
		goto Z
	}
	switch i - 224 {
	case 0:
		goto aa
	default:
		aW = 2
		goto j
	case 13:
		goto ab
	}
Z:
	switch i - 224 {
	case 0:
		an = 160
		ao = 191
		goto k
	default:
	case 13:
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 1
	ap = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	c = ap
	goto a
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(an)
	goto ad
ac:
	an = 128
	ao = 159
	goto k
ab:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -96 <= aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw&31 | 832
	t = 1
	u = e + 2
	goto c
aa:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if !(uint32((aq - -64)&255) <= 223) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq & 63
		t = 1
		u = e + 2
		goto c
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(D)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ar == D {
		goto af
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(as+d) {
		goto ag
	}
	au = as << 2
	if au != 0 {
		goto ah
	}
ai:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = bA + bB
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	k = av
	goto b
af:
	c = 1
	goto a
ag:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(f))) = e + at
	c = 15
	goto a
ah:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bz+d<<2, ar, au)
	goto ai
ae:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(E)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ax == E {
		goto aj
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(ay+d) {
		goto ak
	}
	aA = ay << 2
	if aA != 0 {
		goto al
	}
am:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = bD + bE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	k = aB
	goto b
aj:
	c = 1
	goto a
ak:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(f))) = e + az
	c = 15
	goto a
al:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bC+d<<2, ax, aA)
	goto am
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i & 7
	if j == h {
		goto an
	}
	switch i - 240 {
	case 0:
		goto ao
	default:
		aW = 3
		goto j
	case 4:
		goto ap
	}
an:
	switch i - 240 {
	case 0:
		aC = 144
		aD = 191
		goto l
	default:
	case 4:
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 1
	aE = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	c = aE
	goto a
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aC)
	goto ar
aq:
	aC = 128
	aD = 143
	goto l
m:
	aR = 2
	t = aR
	u = e + aR
	goto c
ap:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -112 <= aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL&15 | 256
	goto m
ao:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if !(uint32((aF - -64)&255) <= 207) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF & 63
		goto m
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(F)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aG == F {
		goto at
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(aH+d) {
		goto au
	}
	aJ = aH << 2
	if aJ != 0 {
		goto av
	}
aw:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aK = bG + bH
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	k = aK
	goto b
at:
	c = 1
	goto a
au:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(f))) = e + aI
	c = 15
	goto a
av:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bF+d<<2, aG, aJ)
	goto aw
as:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(G)
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aM == G {
		goto ax
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(aN+d) {
		goto ay
	}
	aP = aN << 2
	if aP != 0 {
		goto az
	}
aA:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aQ = bJ + bK
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	k = aQ
	goto b
ax:
	c = 1
	goto a
ay:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(f))) = e + aO
	c = 15
	goto a
az:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bI+d<<2, aM, aP)
	goto aA
T:
	c = 1
	goto a
U:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bL+d<<2, aS, aU)
	goto V
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	aY = 14
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	c = aY
	goto a
w:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a1 == a0 {
		goto aB
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ag) < uint32(a2+s) {
		goto aC
	}
	a3 = a2 << 2
	if a3 != 0 {
		goto aD
	}
aE:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bQ + bR
	a7 = x
	a8 = l
	goto x
aB:
	c = 1
	goto a
aC:
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	c = 15
	goto a
aD:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, bP+s<<2, a1, a3)
	goto aE
h:
	return 0
}
func Fn1428(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, d, e, f, t, g, h, i, j, k, l, n, u, o, p int32
	var q, v, w, x, y, c, r, z int32
	s = m.G0
	b = s - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(d) {
		goto d
	}
	if d == 0 {
		goto a
	}
	h = 7
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == h {
		goto a
	}
	if i == 1 {
		goto a
	}
	j = 9
	k = l0 + 48
	l = h
	n = 1
e:
	Fn9525(m, j, n, 0, l, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = o - 16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	c = y
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r != 0 {
		c = r
		goto g
	}
	Fn1506(m, c, l1, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
d:
	e = 1
	f = 0
	Fn9524(m, f, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		g = 0
		j = e
		k = f
		l = g
		n = g
		goto e
	}
b:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(o)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11869(m, 0, 9034556, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn1587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, b, k, l, f, n, o, p, q, r, e, g, c, d, s int32
	var i, t, u, v, w int32
	h = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	f = Fn12483(m, l, 8513853, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		goto b
	}
	p = Fn398(m, f, b+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
d:
	if e != 0 {
		goto e
	}
	g = 9355702
f:
	c = Fn27955(m, g)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if u == 1 {
		goto i
	}
c:
	m.G0 = b + 16
	return 0
b:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(r)
	e = h
	goto d
a:
	return 0
e:
	g = e
	goto f
g:
	base.MemoryCopy(m, i, g, c)
	goto h
i:
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[v].(func(*base.Module, int32))(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1676(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, i, c, j, k, l, n int32
	d = m.G0
	b = d - 80
	m.G0 = b
	Fn7596(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8447643
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8928772
	Fn7598(m, 2, b - -64)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9208229
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8670967
	Fn7598(m, 2, b+48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9063039
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8544639
	Fn7598(m, 2, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn11250(m, 25635220, 8754126, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8754093
	if i != 0 {
		goto b
	}
	c = 8928102
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	Fn7598(m, 2, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8643055
	*(*int32)(unsafe.Add(a, uint32(b))) = 8509387
	Fn7598(m, 2, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9028(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
b:
	c = 8928772
	goto c
}
func Fn1754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var h, c, a, f, k, l, n, g, o, p, i, q, r, s, d, j int32
	var e, t int32
	if l3 == 0 {
		e = l1
		goto a
	}
	h = l1 + 512
	c = l2
	a = l1
c:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if f == 0 {
		e = a
		goto a
	}
	if 95 <= uint32((f-32)&255) {
		goto d
	}
b:
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(f)
	d = a + 1
e:
	if uint32(h-1) <= uint32(d) {
		e = d
		goto a
	}
	j = c + 1
	if uint32(j) < uint32(l2+l3) {
		c = j
		a = d
		goto c
	}
	e = d
a:
	t = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(t)
	return l1
f:
	if uint32(h-4) <= uint32(a) {
		e = a
		goto a
	}
	l = 92
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = 48
	o = int32(uint32(n)>>6) | g
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	i = 7
	q = int32(uint32(p)>>3)&i | g
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	s = r&i | g
	*(*uint8)(unsafe.Add(b, uint32(a)+3)) = uint8(s)
	d = a + 4
	goto e
d:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if k&256 == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn1840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, d, z, A, e, f, g, n, o, B, C, D, p, E, h int32
	var q, r, s, t, F, i, u, G, H, v, I, c, J, K, j, L int32
	var N, k, w, O, P, x, Q, R, S, T, l int32
	var U int64
	y = m.G0
	b = y - 48
	m.G0 = b
	if l2 != 0 {
		goto f
	}
g:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	if f == e {
		i = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n == 1 {
		t = g
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if B&252 == 204 {
		goto h
	}
	h = g
	q = n
i:
	switch q - 1 {
	case 0:
		t = h
		goto c
	case 1:
		goto j
	default:
		i = e
	}
b:
	u = i
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11871(m, 8724915, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn11796(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	m.G0 = b + 48
	return 0
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	if I&4 == 0 {
		k = v
		goto e
	}
	c = Fn9469(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, c, K, int32(156))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if L&64 != 0 {
		k = c
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	k = c
e:
	w = 1
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = 0
	Fn10032(m, k, O, P, b+32, w, l0, x, x)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn11796(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if S == 0 {
		l = w
		goto d
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = T
	goto d
f:
	d = 0
	z = Fn9626(m, l2, d, 2, d, b+12, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto l
	}
	goto g
a:
	return 0
c:
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	i = F + 16
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r != 0 {
		goto m
	}
	s = 8675452
n:
	u = s
	goto k
h:
	C = *(*int32)(unsafe.Add(a, _consts[13]))
	D = *(*int32)(unsafe.Add(a, uint32(o)+16))
	p = *(*int32)(unsafe.Add(a, uint32(C+D<<2)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	h = p
	q = E
	goto i
m:
	s = r + 16
	goto n
}
func Fn1953(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, i, j, k, l, n, o, b, d, p, q, f int32
	var e int64
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	i = Fn9560(m, 1, 9067766, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto b
	}
c:
	m.G0 = c + 16
	return
a:
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l-8)))
	o = m.G0
	b = o - 48
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	d = -1082130432
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1082130432
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	p = Fn1980(m, n, b, float32(1), float32(127))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = b + 48
	if p == 1 {
		goto d
	}
	f = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
d:
	f = 3
	goto e
}
func Fn2032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, n, g, o, p, q, r, h, s, e, i, t, f, u, j int32
	var k, v, w, d, l int32
	c = 0
	if l1 < c {
		d = c
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l1 <= g {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == 0 {
		d = c
		goto a
	}
	p = Fn2084(m, g, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	h = 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = s << (uint(h) % 32)
	i = Fn9502(m, r, h, e, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if i != 0 {
		goto d
	}
	f = Fn9497(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if f == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 0 {
		goto f
	}
g:
	Fn9438(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = f
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w < l1 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = 1
a:
	return d
e:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	return l
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	goto c
f:
	base.MemoryCopy(m, f, j, k)
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	goto i
}
func Fn2058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, g, k, d, l, n, o, c, h, p, q, i, r, e, f int32
	var s, t int32
	j = m.G0
	b = j - 240
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto d
	}
	d = 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 < 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if d|base.B2i32(s < l1) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	Fn2103(m, 9312686, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 240
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(g)+164))
	d = base.B2i32(k != 0)
	goto e
a:
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if h != 0 {
		goto g
	}
	if d != 0 {
		e = 0
		f = c
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	Fn2103(m, 9312342, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(i)+108))
	e = r
	f = i
c:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = e + 1
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if d|base.B2i32(p < 3) == 0 {
		goto h
	}
	e = h
	f = c
	goto c
}
func Fn2069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, f, g, h, i, b, c, d, j, e, k float64
	l = *(*float64)(unsafe.Add(a, uint32(l2)+32))
	n = *(*float64)(unsafe.Add(a, uint32(l2)+40))
	f = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	g = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	d = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	e = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	k = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = base.F64_add(base.F64_mul(d, j), base.F64_mul(e, k))
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = base.F64_add(base.F64_mul(b, j), base.F64_mul(c, k))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(base.F64_mul(h, d), base.F64_mul(i, e))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_mul(h, b), base.F64_mul(i, c))
	*(*float64)(unsafe.Add(a, uint32(l0)+40)) = base.F64_add(n, base.F64_add(base.F64_mul(d, f), base.F64_mul(e, g)))
	*(*float64)(unsafe.Add(a, uint32(l0)+32)) = base.F64_add(l, base.F64_add(base.F64_mul(b, f), base.F64_mul(c, g)))
	return 1
}
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, v, i, a, e, f, c, g, w, x, j, y, k, z, l, A int32
	var n, o, p, q, r, s, h, t, u int32
	d = 0
	v = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[15])))
	if v == d {
		i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		if 0 < i {
			a = l0 + 6200
			e = 1
			f = -1
			c = d
			g = d
			for {
				w = *(*int32)(unsafe.Add(b, uint32(a-3112)))
				if w == 0 {
					x = *(*int32)(unsafe.Add(b, uint32(a-5160)))
					j = x - l2
					y = *(*int32)(unsafe.Add(b, uint32(a-6184)))
					k = y - l1
					z = *(*int32)(unsafe.Add(b, uint32(a-4136)))
					l = z - l3
					A = *(*int32)(unsafe.Add(b, uint32(a)))
					n = A - l4
					o = j*j + k*k + l*l + n*n
					p = e | base.B2i32(o < c)
					if p != 0 {
						q = o
					} else {
						q = c
					}
					if p != 0 {
						r = g
					} else {
						r = f
					}
					s = 0
					h = r
					t = q
				} else {
					s = e
					h = f
					t = c
				}
				u = g + 1
				if i != u {
					a = a + 4
					e = s
					f = h
					c = t
					g = u
					continue
				}
				break
				break
			}
			return h
		}
		return -1
	}
	return l2<<8 + l1<<16 + l3 + l4<<24
}
func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, j, k, l, n, o, e, p, q, r, s, t, b, u, v int32
	var w, f, d, g, x, y, z, h int32
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	if l2 < i {
		b = c
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
		if j < l2 {
			b = c
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
			if l1 < k {
				b = c
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
				if l < l1 {
					b = c
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
					if n != 0 {
						o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
						e = 2
						p = *(*int32)(unsafe.Add(a, uint32(o+l2<<(uint(e)%32))))
						q = *(*int32)(unsafe.Add(a, uint32(p+l1<<(uint(e)%32))))
						b = q
					} else {
						r = *(*int32)(unsafe.Add(a, uint32(l0)))
						s = *(*int32)(unsafe.Add(a, uint32(r+l2<<2)))
						t = int32(*(*uint8)(unsafe.Add(a, uint32(s+l1))))
						b = t
					}
				}
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	if u != 0 {
		h = b
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
		if b != v {
			w = *(*int32)(unsafe.Add(a, uint32(l0+b<<2)+uint32(_consts[22])))
			f = w << 24
		} else {
			f = 2130706432
		}
		d = l0 + b<<2
		g = 16
		x = *(*int32)(unsafe.Add(a, uint32(d+g)))
		y = *(*int32)(unsafe.Add(a, uint32(d+1040)))
		z = *(*int32)(unsafe.Add(a, uint32(d+2064)))
		h = f + x<<(uint(g)%32) + y<<8 + z
	}
	return h
}
func Fn2131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var c, l, d, e, r, n, f, g, o, h, i, s, p, j, a, k int32
	var q int32
	if l1 != l3 {
		goto b
	}
	if l2 == l4 {
		Fn2115(m, l0, l1, l2, l5)
		b = m.M
		return
	}
b:
	if l2 < l4 {
		goto c
	}
	c = l4
d:
	l = 0
	if l < c {
		goto e
	}
	d = l
f:
	if l4 < l2 {
		goto g
	}
	e = l4
h:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	n = r - 1
	if e < n {
		goto i
	}
	f = n
j:
	if f < d {
		goto a
	}
	if l1 < l3 {
		goto k
	}
	g = l3
l:
	o = 0
	if o < g {
		goto m
	}
	h = o
n:
	if l3 < l1 {
		goto o
	}
	i = l3
p:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = s - 1
	if i < p {
		goto q
	}
	j = p
r:
	if j < h {
		goto a
	}
	a = d
s:
	k = h
t:
	Fn2115(m, l0, k, a, l5)
	b = m.M
	q = k + 1
	if j+1 != q {
		k = q
		goto t
	}
	if a < f {
		a = a + 1
		goto s
	}
a:
	return
c:
	c = l2
	goto d
e:
	d = c
	goto f
g:
	e = l2
	goto h
i:
	f = e
	goto j
k:
	g = l1
	goto l
m:
	h = g
	goto n
o:
	i = l1
	goto p
q:
	j = i
	goto r
}
func Fn2149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cn, co, d, e, o, A, g, p, aF, cp, f, aG, h, q, aH, cq int32
	var r, B, C, aI, aJ, D, aK, aL, aM, E, aN, aO, F, s, aP, aQ int32
	var aR, aS, G, H, I, J, aT, aU, cr, aV, aW, aX, t, cs, K, aY int32
	var aZ, a0, L, a1, a2, a3, N, a4, a5, a6, O, a7, a8, a9, ba, bb int32
	var P, Q, R, S, bc, ct, bd, T, be, c, cu, b, bf, i, u, bg int32
	var cv, v, U, V, bh, bi, W, bj, bk, bl, X, bm, bn, Y, w, bo int32
	var bp, bq, br, Z, aa, ab, ac, bs, bt, cw, bu, bv, bw, x, cx, ad int32
	var bx, by, bz, ae, bA, bB, bC, af, bD, bE, bF, ag, bG, bH, bI, bJ int32
	var bK, ah, ai, aj, ak, bL, cy, bM, bN, j, k, cz, al, bO, bP, bQ int32
	var am, bR, bS, bT, an, bU, bV, bW, ao, bX, bY, bZ, b0, b1, ap, aq int32
	var ar, as, b2, cA, b3, y, l, at, b4, n, au, b5, cB, av, b6, b7 int32
	var b8, aw, b9, ca, cb, ax, cc, cd, ay, az, ce, cf, cg, ch, aA, aB int32
	var aC, aD, ci, cC, cj, cD, ck, cl, cm, aE, z int32
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if cn != 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
f:
	return 0
d:
	return 1
e:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	d = int32(uint32(co) >> 3)
	e = l1
	o = 0
g:
	A = l2 - o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if g != 0 {
		goto b
	}
	if uint32(A) < uint32(d) {
		goto b
	}
	p = e
	aF = 0 - o
h:
	cp = m.G0
	f = cp - 16
	m.G0 = f
	aG = int32(uint32(d) >> 3)
	if 0 <= aG-1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	aW = d & -8
	aX = d & 7
	if aX != 0 {
		goto k
	}
l:
	t = l0 + aW
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = 1
	aZ = 572662306
	a0 = 3
	L = (int32(uint32(K)>>(uint(aY)%32))^K)&aZ*a0 ^ K
	a1 = 2
	a2 = 202116108
	a3 = 5
	N = (int32(uint32(L)>>(uint(a1)%32))^L)&a2*a3 ^ L
	a4 = 4
	a5 = 15728880
	a6 = 17
	O = (int32(uint32(N)>>(uint(a4)%32))^N)&a5*a6 ^ N
	a7 = 8
	a8 = 65280
	a9 = 257
	ba = (int32(uint32(O)>>(uint(a7)%32))^O)&a8*a9 ^ O
	bb = 16
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = (int32(uint32(P)>>(uint(aY)%32))^P)&aZ*a0 ^ P
	R = (int32(uint32(Q)>>(uint(a1)%32))^Q)&a2*a3 ^ Q
	S = (int32(uint32(R)>>(uint(a4)%32))^R)&a5*a6 ^ R
	bc = (int32(uint32(S)>>(uint(a7)%32))^S)&a8*a9 ^ S
	*(*int32)(unsafe.Add(a, uint32(t))) = cs ^ (ba<<(uint(bb)%32) | bc&65535)
	ct = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ct ^ (ba&-65536 | int32(uint32(bc)>>(uint(bb)%32)))
	m.G0 = f + 16
	Fn2147(m, l0)
	a = m.M
	bd = p + d
	T = aF - d
	if uint32(d) <= uint32(l2+T) {
		p = bd
		aF = T
		goto h
	}
	aE = bd
	z = 0 - T
c:
	if uint32(z) < uint32(l2) {
		e = aE
		o = z
		goto g
	}
	goto f
b:
	be = d - g
	if uint32(A) < uint32(be) {
		goto m
	}
	c = be
n:
	cu = m.G0
	b = cu - 16
	m.G0 = b
	if g == 0 {
		goto o
	}
	if c == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	bM = g & 7
	bN = 8 - bM
	if uint32(bN) < uint32(c) {
		goto p
	}
	j = c
q:
	if j != 0 {
		goto r
	}
s:
	k = l0 + g&-8
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bO = 1
	bP = 572662306
	bQ = 3
	am = (int32(uint32(al)>>(uint(bO)%32))^al)&bP*bQ ^ al
	bR = 2
	bS = 202116108
	bT = 5
	an = (int32(uint32(am)>>(uint(bR)%32))^am)&bS*bT ^ am
	bU = 4
	bV = 15728880
	bW = 17
	ao = (int32(uint32(an)>>(uint(bU)%32))^an)&bV*bW ^ an
	bX = 8
	bY = 65280
	bZ = 257
	b0 = (int32(uint32(ao)>>(uint(bX)%32))^ao)&bY*bZ ^ ao
	b1 = 16
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aq = (int32(uint32(ap)>>(uint(bO)%32))^ap)&bP*bQ ^ ap
	ar = (int32(uint32(aq)>>(uint(bR)%32))^aq)&bS*bT ^ aq
	as = (int32(uint32(ar)>>(uint(bU)%32))^ar)&bV*bW ^ ar
	b2 = (int32(uint32(as)>>(uint(bX)%32))^as)&bY*bZ ^ as
	*(*int32)(unsafe.Add(a, uint32(k))) = cz ^ (b0<<(uint(b1)%32) | b2&65535)
	cA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cA ^ (b0&-65536 | int32(uint32(b2)>>(uint(b1)%32)))
	b3 = c - j
	if b3 == 0 {
		goto a
	}
	y = b3
	l = k + 12
	at = e + j
t:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	b4 = 8
	if uint32(b4) <= uint32(y) {
		goto u
	}
	n = y
v:
	if n != 0 {
		goto w
	}
x:
	au = 4
	b5 = l - au
	cB = *(*int32)(unsafe.Add(a, uint32(b5)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = 1
	b7 = 572662306
	b8 = 3
	aw = (int32(uint32(av)>>(uint(b6)%32))^av)&b7*b8 ^ av
	b9 = 2
	ca = 202116108
	cb = 5
	ax = (int32(uint32(aw)>>(uint(b9)%32))^aw)&ca*cb ^ aw
	cc = 15728880
	cd = 17
	ay = (int32(uint32(ax)>>(uint(au)%32))^ax)&cc*cd ^ ax
	az = 8
	ce = 65280
	cf = 257
	cg = (int32(uint32(ay)>>(uint(az)%32))^ay)&ce*cf ^ ay
	ch = 16
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = (int32(uint32(aA)>>(uint(b6)%32))^aA)&b7*b8 ^ aA
	aC = (int32(uint32(aB)>>(uint(b9)%32))^aB)&ca*cb ^ aB
	aD = (int32(uint32(aC)>>(uint(au)%32))^aC)&cc*cd ^ aC
	ci = (int32(uint32(aD)>>(uint(az)%32))^aD)&ce*cf ^ aD
	*(*int32)(unsafe.Add(a, uint32(b5))) = cB ^ (cg<<(uint(ch)%32) | ci&65535)
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cC ^ (cg&-65536 | int32(uint32(ci)>>(uint(ch)%32)))
	cj = y - n
	if cj != 0 {
		y = cj
		l = l + az
		at = n + at
		goto t
	}
a:
	m.G0 = b + 16
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	ck = cD + c
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = ck
	cl = e + c
	cm = o + c
	if d != ck {
		aE = cl
		z = cm
		goto c
	}
	Fn2147(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = 0
	aE = cl
	z = cm
	goto c
i:
	h = l0
	q = p
	aH = aG
y:
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 4
	B = *(*int32)(unsafe.Add(a, uint32(q+r)))
	C = 1
	aI = 572662306
	aJ = 3
	D = (int32(uint32(B)>>(uint(C)%32))^B)&aI*aJ ^ B
	aK = 2
	aL = 202116108
	aM = 5
	E = (int32(uint32(D)>>(uint(aK)%32))^D)&aL*aM ^ D
	aN = 15728880
	aO = 17
	F = (int32(uint32(E)>>(uint(r)%32))^E)&aN*aO ^ E
	s = 8
	aP = 65280
	aQ = 257
	aR = (int32(uint32(F)>>(uint(s)%32))^F)&aP*aQ ^ F
	aS = 16
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = (int32(uint32(G)>>(uint(C)%32))^G)&aI*aJ ^ G
	I = (int32(uint32(H)>>(uint(aK)%32))^H)&aL*aM ^ H
	J = (int32(uint32(I)>>(uint(r)%32))^I)&aN*aO ^ I
	aT = (int32(uint32(J)>>(uint(s)%32))^J)&aP*aQ ^ J
	*(*int32)(unsafe.Add(a, uint32(h))) = cq ^ (aR<<(uint(aS)%32) | aT&65535)
	aU = h + r
	cr = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cr ^ (aR&-65536 | int32(uint32(aT)>>(uint(aS)%32)))
	aV = aH - C
	if aV != 0 {
		h = h + s
		q = q + s
		aH = aV
		goto y
	}
	goto j
k:
	base.MemoryCopy(m, f+8, p+aW, aX)
	goto l
m:
	c = A
	goto n
o:
	bf = int32(uint32(c) >> 3)
	if 0 <= bf-1 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	bv = c & -8
	bw = c & 7
	if bw != 0 {
		goto B
	}
C:
	x = l0 + bv
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bx = 1
	by = 572662306
	bz = 3
	ae = (int32(uint32(ad)>>(uint(bx)%32))^ad)&by*bz ^ ad
	bA = 2
	bB = 202116108
	bC = 5
	af = (int32(uint32(ae)>>(uint(bA)%32))^ae)&bB*bC ^ ae
	bD = 4
	bE = 15728880
	bF = 17
	ag = (int32(uint32(af)>>(uint(bD)%32))^af)&bE*bF ^ af
	bG = 8
	bH = 65280
	bI = 257
	bJ = (int32(uint32(ag)>>(uint(bG)%32))^ag)&bH*bI ^ ag
	bK = 16
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = (int32(uint32(ah)>>(uint(bx)%32))^ah)&by*bz ^ ah
	aj = (int32(uint32(ai)>>(uint(bA)%32))^ai)&bB*bC ^ ai
	ak = (int32(uint32(aj)>>(uint(bD)%32))^aj)&bE*bF ^ aj
	bL = (int32(uint32(ak)>>(uint(bG)%32))^ak)&bH*bI ^ ak
	*(*int32)(unsafe.Add(a, uint32(x))) = cx ^ (bJ<<(uint(bK)%32) | bL&65535)
	cy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cy ^ (bJ&-65536 | int32(uint32(bL)>>(uint(bK)%32)))
	goto a
z:
	i = l0
	u = e
	bg = bf
D:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	v = 4
	U = *(*int32)(unsafe.Add(a, uint32(u+v)))
	V = 1
	bh = 572662306
	bi = 3
	W = (int32(uint32(U)>>(uint(V)%32))^U)&bh*bi ^ U
	bj = 2
	bk = 202116108
	bl = 5
	X = (int32(uint32(W)>>(uint(bj)%32))^W)&bk*bl ^ W
	bm = 15728880
	bn = 17
	Y = (int32(uint32(X)>>(uint(v)%32))^X)&bm*bn ^ X
	w = 8
	bo = 65280
	bp = 257
	bq = (int32(uint32(Y)>>(uint(w)%32))^Y)&bo*bp ^ Y
	br = 16
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	aa = (int32(uint32(Z)>>(uint(V)%32))^Z)&bh*bi ^ Z
	ab = (int32(uint32(aa)>>(uint(bj)%32))^aa)&bk*bl ^ aa
	ac = (int32(uint32(ab)>>(uint(v)%32))^ab)&bm*bn ^ ab
	bs = (int32(uint32(ac)>>(uint(w)%32))^ac)&bo*bp ^ ac
	*(*int32)(unsafe.Add(a, uint32(i))) = cv ^ (bq<<(uint(br)%32) | bs&65535)
	bt = i + v
	cw = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cw ^ (bq&-65536 | int32(uint32(bs)>>(uint(br)%32)))
	bu = bg - V
	if bu != 0 {
		i = i + w
		u = u + w
		bg = bu
		goto D
	}
	goto A
B:
	base.MemoryCopy(m, b+8, e+bv, bw)
	goto C
p:
	j = bN
	goto q
r:
	base.MemoryCopy(m, b+8|bM, e, j)
	goto s
u:
	n = b4
	goto v
w:
	base.MemoryCopy(m, b+8, at, n)
	goto x
}
func Fn2199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, l, n, g, b, A, c, o, d, B, p, C, q, D, r int32
	var h, i, s, t, j, u, v, E, w, x, y, z, k int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == e {
		k = f
		goto a
	}
	l = l2 & 3
	if 4 <= uint32(l2) {
		goto b
	}
	s = f
	t = e
c:
	j = l1 + t
	u = s
	v = l
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	w = (u + E) * 1025
	x = int32(uint32(w)>>6) ^ w
	y = 1
	z = v - y
	if z != 0 {
		j = j + y
		u = x
		v = z
		goto d
	}
	k = x
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
b:
	n = f
	g = e
e:
	b = l1 + g
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = 1025
	o = (n + A) * c
	d = 6
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	p = (int32(uint32(o)>>(uint(d)%32)) ^ o + B) * c
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	q = (int32(uint32(p)>>(uint(d)%32)) ^ p + C) * c
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	r = (int32(uint32(q)>>(uint(d)%32)) ^ q + D) * c
	h = int32(uint32(r)>>(uint(d)%32)) ^ r
	i = g + 4
	if l2&-4 != i {
		n = h
		g = i
		goto e
	}
	if l == 0 {
		k = h
		goto a
	}
	s = h
	t = i
	goto c
}
func Fn2206(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, y, aW, z, A, B, aX, aY, C, aZ, a0, D, a1, a2, E int32
	var a3, a4, F, a5, a6, G, a7, a8, H, a9, ba, I, bb, bc, J, bd int32
	var be, K, bf, bg, L, bh, bi, N, bj, bk, O, bl, bm, P, bn, bo int32
	var Q, bp, bq, R, br, bs, S, n, o, p, T, q, e, bt, bu, U int32
	var V, r, bv, bw, W, X, bx, by, Y, Z, aa, ab, bz, f, ac, ad int32
	var ae, bA, af, bB, ag, bC, ah, ai, bD, bE, bF, aj, ak, bG, bH, g int32
	var h, b, al, am, bI, bJ, an, bK, bL, ao, bM, bN, ap, bO, bP, aq int32
	var bQ, bR, ar, bS, bT, as, bU, bV, at, bW, bX, au, bY, bZ, av, b0 int32
	var b1, aw, b2, b3, ax, b4, b5, ay, b6, b7, az, b8, b9, aA, ca, cb int32
	var aB, cc, cd, aC, s, t, u, aD, v, i, ce, cf, aE, aF, w, cg int32
	var ch, aG, aH, ci, cj, aI, aJ, aK, aL, ck, j, aM, aN, aO, cl, aP int32
	var cm, aQ, cn, aR, aS, co, cp, cq, aT, aU, aV, k, l, x int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if d != 0 {
		goto b
	}
	g = l1
c:
	h = l1 + l2
	if uint32(g+16) <= uint32(h) {
		goto d
	}
	k = g
e:
	if uint32(h) <= uint32(k) {
		goto f
	}
	l = h - k
	if l == 0 {
		x = l
		goto a
	}
	base.MemoryCopy(m, l0 - -64, k, l)
	x = l
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(x)
f:
	return
b:
	c = l0 - -64
	y = c + d
	if uint32(l2+d) <= 15 {
		goto g
	}
	z = 16 - d
	if z != 0 {
		goto h
	}
i:
	A = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(B)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aY = B ^ aX
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(aY)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(C)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	a0 = C ^ aZ
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(a0)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(D)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	a2 = D ^ a1
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(a2)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(E)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	a4 = E ^ a3
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(a4)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(F)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	a6 = F ^ a5
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(a6)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(G)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	a8 = G ^ a7
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(a8)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(H)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	ba = H ^ a9
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(ba)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(I)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	bc = I ^ bb
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(bc)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(J)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	be = J ^ bd
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(be)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(K)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	bg = K ^ bf
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(bg)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(L)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	bi = L ^ bh
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(bi)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(N)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	bk = N ^ bj
	*(*uint8)(unsafe.Add(a, uint32(l0)+43)) = uint8(bk)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(O)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	bm = O ^ bl
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(bm)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(P)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	bo = P ^ bn
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(bo)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(Q)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	bq = Q ^ bp
	*(*uint8)(unsafe.Add(a, uint32(l0)+46)) = uint8(bq)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(R)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	bs = R ^ br
	*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(bs)
	n = A
	p = A
	S = n
	o = p
j:
	T = S & 255
	q = 0
k:
	e = l0 + q
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[23]))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	U = bt ^ bu
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(U)
	V = e + 1
	r = 255
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(U&r)+uint32(_consts[23]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = bv ^ bw
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	X = e + 2
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(W&r)+uint32(_consts[23]))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Y = bx ^ by
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(Y)
	Z = Y & r
	aa = q + 3
	if aa != 48 {
		T = Z
		q = aa
		goto k
	}
	ab = o + 1
	if ab != 18 {
		n = Z + o
		p = ab
		S = n
		o = p
		goto j
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+63)))
	f = 0
	ac = bz
l:
	ad = l0 + f
	ae = ad + 48
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = c + f
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ag = 255
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB^ac&ag)+uint32(_consts[23]))))
	ah = bA ^ bC
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(ah)
	ai = ad + 49
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32((bE^ah)&ag)+uint32(_consts[23]))))
	aj = bD ^ bF
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aj)
	ak = f + 2
	if ak != 16 {
		f = ak
		ac = aj
		goto l
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(bH)
	g = l1 - bG + 16
	goto c
g:
	if l2 != 0 {
		goto m
	}
n:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	x = aW + l2
	goto a
m:
	base.MemoryCopy(m, y, l1, l2)
	goto n
h:
	base.MemoryCopy(m, y, l1, z)
	goto i
d:
	b = g
o:
	al = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(am)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bJ = am ^ bI
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bJ)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(an)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	bL = an ^ bK
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bL)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ao)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	bN = ao ^ bM
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(bN)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ap)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	bP = ap ^ bO
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(bP)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aq)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	bR = aq ^ bQ
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(bR)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ar)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	bT = ar ^ bS
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(bT)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(as)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	bV = as ^ bU
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(bV)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(at)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	bX = at ^ bW
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(bX)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(au)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bZ = au ^ bY
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bZ)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(av)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	b1 = av ^ b0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(b1)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aw)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	b3 = aw ^ b2
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(b3)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ax)
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	b5 = ax ^ b4
	*(*uint8)(unsafe.Add(a, uint32(l0)+43)) = uint8(b5)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ay)
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	b7 = ay ^ b6
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(b7)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(az)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	b9 = az ^ b8
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(b9)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(aA)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	cb = aA ^ ca
	*(*uint8)(unsafe.Add(a, uint32(l0)+46)) = uint8(cb)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(aB)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	cd = aB ^ cc
	*(*uint8)(unsafe.Add(a, uint32(l0)+47)) = uint8(cd)
	s = al
	u = al
	aC = s
	t = u
p:
	aD = aC & 255
	v = 0
q:
	i = l0 + v
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[23]))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aE = ce ^ cf
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aE)
	aF = i + 1
	w = 255
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aE&w)+uint32(_consts[23]))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aG = cg ^ ch
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aG)
	aH = i + 2
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aG&w)+uint32(_consts[23]))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = ci ^ cj
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aI)
	aJ = aI & w
	aK = v + 3
	if aK != 48 {
		aD = aJ
		v = aK
		goto q
	}
	aL = t + 1
	if aL != 18 {
		s = aJ + t
		u = aL
		aC = s
		t = u
		goto p
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+63)))
	j = 0
	aM = ck
r:
	aN = l0 + j
	aO = aN + 48
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aP = b + j
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aQ = 255
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm^aM&aQ)+uint32(_consts[23]))))
	aR = cl ^ cn
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aR)
	aS = aN + 49
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aP+1))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32((cp^aR)&aQ)+uint32(_consts[23]))))
	aT = co ^ cq
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	aU = j + 2
	if aU != 16 {
		j = aU
		aM = aT
		goto r
	}
	aV = b + 16
	if uint32(b+32) <= uint32(h) {
		b = aV
		goto o
	}
	k = aV
	goto e
}
func Fn2387(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o int32
	c = m.G0
	b = c - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn7596(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8446744
	Fn7598(m, 2, b - -64)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9187272
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8669843
	Fn7598(m, 2, b+48)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9187272
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8669826
	Fn7598(m, 2, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn24718(m, b+76)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9210286
	*(*int32)(unsafe.Add(a, uint32(b))) = 8669536
	Fn7598(m, 2, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9028(m, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8669807
	Fn7598(m, 2, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, p, q, f, r, d, g, s, t, u, b, v, w, h int32
	var i, j, x, e, k, y, c, z, A int32
	var B int64
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto d
	}
	Fn2371(m, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2371(m, f-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if d == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+64))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if w == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h&65280 == 0 {
		c = b
		goto c
	}
	if h&255 == 10 {
		goto g
	}
	e = b
h:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	c = e
c:
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l1))) = B
b:
	A = m.G0
	m.G0 = A + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	Fn9523(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	g = 0
	Fn11869(m, g, 8585756, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if x == 0 {
		c = j
		goto c
	}
	e = j
	goto h
}
func Fn2492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, k, b, l, n, o, p, e, q, r, s, f, g, t, c, h int32
	var u, v, w, i, x, y, z, j, A, B, C int32
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2371(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if o == 8 {
		goto c
	}
	e = 0
d:
	q = Fn9561(m, n, e, 9067766, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	g = f - 32
	Fn2371(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-24)))
	if c == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+88))
	i = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+48))
	j = m.T0[z].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	Fn2557(m, j, l1, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	e = l0 + 16
	goto d
e:
	h = 0
	Fn11869(m, h, 8597651, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	Fn2377(m, g, 7, 8816937)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2627(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, k, b, l, n, o, p, d, q, r, s, e, f, t, g, h int32
	var u, i, v, w, j, x, y, z int32
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2371(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if o == 8 {
		goto c
	}
	d = 0
d:
	q = Fn9561(m, n, d, 9067766, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	f = e - 16
	Fn2371(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+136))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+48))
	j = m.T0[w].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	Fn2557(m, j, l1, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	d = l0 + 16
	goto d
e:
	h = 0
	Fn11869(m, h, 8621991, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	Fn2377(m, f, 7, 8817622)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, e, k, f, l, n, o, g, p, d, h, q, r, s, t int32
	var u, v, w, c, x int32
	var i int64
	j = m.G0
	b = j - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e) <= 1 {
		goto c
	}
	Fn9524(m, 0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if e != 0 {
		goto d
	}
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	Fn2371(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2371(m, g-40)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-32)))
	if d == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(r+52)))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto b
h:
	i = 4294967368
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn2724(m, b, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k != 1 {
		goto h
	}
	goto e
a:
	return
f:
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	h = 0
	Fn11869(m, h, 8586021, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, e, n, f, o, p, c, q, r, g, h, i, s, j, k int32
	var t, d, u, v, w, x, y int32
	l = m.G0
	b = l - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2371(m, e-16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e-8))) = l1
	f = b + 28
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+52))
	c = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
c:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if i&17 != 0 {
		goto d
	}
	if i&2 != 0 {
		k = c + 6
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = s
f:
	k = j
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = Fn2365(m, k, t, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
h:
	m.G0 = b + 32
	return
a:
	return
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if g < 0 {
		goto i
	}
	h = g >> 5
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	goto c
i:
	h = r
	goto j
d:
	j = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	v = *(*int32)(unsafe.Add(a, _consts[26]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9645(m, v, w, 8893217, 2, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y - 1
	goto h
}
func Fn2865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, s, b, t, u, f, v, d, w, x, g, y, z, e, A, B int32
	var h, i, C, j, k, l, n, o, p, q, D, r, E, F, G int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	Fn2371(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 2 {
		goto d
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	g = 1
	y = Fn9548(m, d, b+12, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	j = d
	k = g
	l = 0
f:
	n = l
	o = j
	p = k
	q = 9
g:
	Fn9525(m, q, p, 0, n, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
a:
	return
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = Fn25714(m, E, r+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto h
d:
	f = 2
	Fn9524(m, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = 0
	o = c
	p = c
	q = 1
	goto g
b:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 6 {
		goto i
	}
	h = 2
	i = Fn9542(m, e, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		r = i
		goto c
	}
	j = e
	k = h
	l = 4
	goto f
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	r = B
	goto c
}
func Fn2918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, c, e, j, k, b, l, z, d, A, B, C, n, o, p, q int32
	var r, f, D, s, t int32
	var E, g, u, h, v, w, x, i int64
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	E = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = E
	g = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) <= uint32(c) {
		i = g
		goto a
	}
	j = e - c
	k = j & 3
	if uint32(c-e) <= 4294967292 {
		goto b
	}
	q = c
	v = g
c:
	r = k
	f = q
	w = v
d:
	D = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	x = w + base.I64_extend_i32_u(base.B2i32(-65 < D))
	s = 1
	t = r - s
	if t != 0 {
		r = t
		f = f + s
		w = x
		goto d
	}
	i = x
a:
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = i
	return
b:
	b = c
	u = g
	l = j & -4
e:
	z = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	d = -65
	A = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	B = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	C = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = base.I64_extend_i32_u(base.B2i32(d < z)) + (base.I64_extend_i32_u(base.B2i32(d < A)) + (base.I64_extend_i32_u(base.B2i32(d < B)) + (u + base.I64_extend_i32_u(base.B2i32(d < C)))))
	n = 4
	o = b + n
	p = l - n
	if p != 0 {
		b = o
		u = h
		l = p
		goto e
	}
	if k == 0 {
		i = h
		goto a
	}
	q = o
	v = h
	goto c
}
func Fn2931(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, f, l, e, n, o, c, d, p, g, q, h int32
	var i, j int64
	k = m.G0
	b = k - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(f) <= 11 {
		goto c
	}
	e = 8589576
d:
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+16))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	n = Fn11845(m, 0, 8429257, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	h = n
e:
	m.G0 = b + 32
	return h
c:
	l = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[27])))
	e = l
	goto d
a:
	c = Fn27955(m, e)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto f
	}
g:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(q)
	h = d
	goto e
b:
	return 0
f:
	base.MemoryCopy(m, g, e, c)
	goto g
}
func Fn3137(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, i, b, j, k, l, c, n, o, p, q, d, r, e int32
	var s, t, u int32
	_, _, _ = k, o, s
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch i - 5 {
	case 0:
		goto e
	default:
	case 13:
		goto f
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l1
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(h)+80))
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if e != 0 {
		goto i
	}
c:
	u = m.G0
	m.G0 = u + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	goto b
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l1
	goto b
l:
	Fn3124(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn3122(m, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto m
	}
a:
	return
j:
	Fn3124(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn3122(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	goto h
i:
	s = m.T0[e].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, j, k, l, n, o, p, q, d, e, r, b, f, g, h int32
	var s, t int32
	c = Fn3491(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c
	if c != 0 {
		goto d
	}
	n = Fn3470(m, l0, l1, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e - 1
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if r&2 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch b - 18 {
	case 0, 5, 14, 22, 37:
		goto a
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36:
		goto c
	default:
	}
	f = b - 100
	if int32(1)<<(uint(f)%32)&16810081 != 0 {
		goto g
	}
	g = 0
h:
	if g != 0 {
		goto a
	}
	h = b - 168
	if 28 < uint32(h) {
		goto c
	}
	if int32(1)<<(uint(h)%32)&272629761 != 0 {
		goto a
	}
c:
	Fn3467(m, l0, l1, 11)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(t)
	return 1
b:
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j == 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = 3
	return 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+144)) = 3
	return 1
g:
	g = base.B2i32(uint32(f) <= 24)
	goto h
}
func Fn3507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, d, F, b, q, r, e, f, s, t, u, v, g, G, w, h int32
	var H, I, x, y, z, A, B, J, K, C, L, N, D, c, i, O int32
	var j, k, P, l, n, Q, o, E, R int32
	_ = I
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if d == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	b = F + d<<2 - 4
	q = d
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if f != s {
		goto c
	}
	if e != 2 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u == 0 {
		goto a
	}
	v = u
	g = t
h:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(G+v<<2-4)))
	h = *(*int32)(unsafe.Add(a, uint32(w)+4))
	switch h - 113 {
	case 0, 29, 30, 32, 41, 42, 43, 44:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 31, 33, 34, 35, 36, 37, 38, 39, 40:
		goto a
	default:
	}
	switch h - 44 {
	case 0, 9:
		goto d
	default:
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto i
	}
	C = 0
j:
	if C != z {
		goto k
	}
	D = z
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto m
	}
e:
	return
b:
	return
n:
	Fn3467(m, l0, l1, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto o
	}
	goto b
c:
	n = 2
	if 197 < uint32(f) {
		o = n
		goto f
	}
	if 7 < uint32(e) {
		o = n
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f<<5+25477440+e<<2)))
	o = base.B2i32(Q&n != 0)
f:
	if o&1 == 0 {
		goto p
	}
	goto n
d:
	if s == h {
		goto q
	}
r:
	I = Fn2952(m, g)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 0 {
		v = y
		g = x
		goto h
	}
	goto a
q:
	H = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if H == 2 {
		goto a
	}
	goto r
i:
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	K = *(*int32)(unsafe.Add(a, uint32(J+B<<2-4)))
	C = K
	goto j
k:
	Fn3467(m, l0, l1, 22)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(b)))
		D = N
		goto l
	}
o:
	return
m:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	j = O + i<<2 - 4
	k = i
s:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if D != P {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k - 1
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	goto e
t:
	l = k - 1
	if l != 0 {
		j = j - 4
		k = l
		goto s
	}
	goto u
p:
	E = q - 1
	if E == 0 {
		goto b
	}
	b = b - 4
	q = E
	goto g
}
func Fn3660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, g, o, c, p, h, q, r, d, i, e, s, t, u, v int32
	var w, j, x, k, l, f int32
	n = m.G0
	b = n - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if g&3 != 0 {
		goto c
	}
	c = Fn9488(m, g, 4, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		f = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = r
	i = h
	e = c
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if s != 0 {
		goto e
	}
	k = e
f:
	l = i - 1
	if l != 0 {
		d = d + (q<<1&8 ^ 24)
		i = l
		e = k
		goto d
	}
	f = c
b:
	m.G0 = b + 16
	return f
c:
	Fn9533(m, 2, 8505126, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		f = 0
		goto b
	}
a:
	return 0
e:
	t = Fn11630(m, d, b+15)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if v != 1 {
		*(*int32)(unsafe.Add(a, uint32(e))) = t
		k = e + 4
		goto f
	}
	Fn9438(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn9533(m, 2, 8459553, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = j
	goto b
}
func Fn3678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aJ, b, p, aK, q, aL, c, aM, d, U, V, r, f, s, h, W int32
	var t, X, Y, k, l, Z, aa, aN, aO, e, ab, ac, u, g, v, i int32
	var ad, w, ae, af, n, o, ag, ah, aP, ai, aQ, aR, aj, aS, aT, ak int32
	var aU, aV, al, aW, aX, am, aY, aZ, a0, a1, an, ao, ap, aq, a2, a3 int32
	var x, y, z, A, a4, a5, ar, B, C, D, as, E, F, a6, a7, at int32
	var au, G, H, av, a8, a9, aw, ba, bb, ax, bc, bd, ay, be, bf, az int32
	var bg, bh, bi, bj, aA, aB, aC, aD, bk, bl, I, J, K, L, bm, bn int32
	var aE, N, O, P, aF, Q, R, bo, bp, aG, aH, S, T, j, aI int32
	if l1 != 0 {
		goto q
	}
r:
	p = *(*int32)(unsafe.Add(a, _consts[28]))
	if p != 0 {
		goto s
	}
t:
	q = *(*int32)(unsafe.Add(a, _consts[29]))
	if q != 0 {
		goto u
	}
v:
	c = 9164328
h:
	aM = 0
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(aM)
	d = Fn27955(m, c)
	a = m.M
	if d != 4 {
		goto i
	}
	U = 8512440
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V == 0 {
		goto w
	}
	r = c + 1
	f = U
	s = 3
	h = V
x:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != W {
		k = f
		l = h
		goto d
	}
	if W == 0 {
		k = f
		l = h
		goto d
	}
	if s == 0 {
		k = f
		l = h
		goto d
	}
	t = 1
	X = f + t
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Y != 0 {
		r = r + t
		f = X
		s = s - t
		h = Y
		goto x
	}
	k = X
	l = 0
d:
	Z = k
	aa = l
y:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aa-aN != 0 {
		goto i
	}
	j = 22736532
e:
	*(*int32)(unsafe.Add(a, _consts[31])) = j
	*(*int32)(unsafe.Add(a, _consts[32])) = j
	aI = 0
z:
	return aI
i:
	av = d - 2
	if 21 < uint32(av) {
		goto a
	}
	switch av {
	case 0:
		az = d
		goto A
	case 1, 2:
		ay = d
		goto B
	case 3:
		ax = d
		goto C
	case 4:
		aw = d
		goto D
	default:
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[33]))))
	aw = d + a9
D:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[33]))))
	ax = aw + bb
C:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[33]))))
	ay = ax + bd
B:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[33]))))
	az = ay + bf
A:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c+d-1))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[33]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[33]))))
	aA = bh + (az + bj)
	if 108 < uint32(aA) {
		goto a
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(aA)+uint32(_consts[34]))))
	if aB < 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[35])))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bk = Fn27955(m, aD)
	a = m.M
	if bk != d {
		goto a
	}
	bl = Fn27956(m, aD, c, d)
	a = m.M
	if bl == 0 {
		S = aC
		goto j
	}
a:
	I = *(*int32)(unsafe.Add(a, _consts[35]))
	if I != 0 {
		goto E
	}
F:
	S = 0
j:
	T = S
G:
	if T == 0 {
		aI = 0
		goto z
	}
	j = T
	goto e
H:
	aO = 1
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(aO)
	e = l1 + 16
	if b != 4 {
		goto k
	}
	ab = 8512440
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ac == 0 {
		goto I
	}
	u = l1 + 17
	g = ab
	v = 3
	i = ac
J:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i != ad {
		n = g
		o = i
		goto f
	}
	if ad == 0 {
		n = g
		o = i
		goto f
	}
	if v == 0 {
		n = g
		o = i
		goto f
	}
	w = 1
	ae = g + w
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if af != 0 {
		u = u + w
		g = ae
		v = v - w
		i = af
		goto J
	}
	n = ae
	o = 0
f:
	ag = n
	ah = o
K:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ah-aP != 0 {
		goto k
	}
	j = 22736532
	goto e
q:
	Fn8924(m, 8754080, 8192, 8909066, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto L
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto H
	}
	goto r
L:
	return 0
s:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aK != 0 {
		c = p
		goto h
	}
	goto t
u:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aL != 0 {
		c = q
		goto h
	}
	goto v
w:
	Z = U
	aa = 0
	goto y
k:
	ai = b - 2
	if 21 < uint32(ai) {
		goto b
	}
	switch ai {
	case 0:
		am = b
		goto M
	case 1, 2:
		al = b
		goto N
	case 3:
		ak = b
		goto O
	case 4:
		aj = b
		goto P
	default:
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[33]))))
	aj = b + aR
P:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[33]))))
	ak = aj + aT
O:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[33]))))
	al = ak + aV
N:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[33]))))
	am = al + aX
M:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e+b-1))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[33]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[33]))))
	an = aZ + (am + a1)
	if 108 < uint32(an) {
		goto b
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(an)+uint32(_consts[34]))))
	if ao < 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[35])))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a2 = Fn27955(m, aq)
	a = m.M
	if a2 != b {
		goto b
	}
	a3 = Fn27956(m, aq, e, b)
	a = m.M
	if a3 == 0 {
		G = ap
		goto l
	}
b:
	x = *(*int32)(unsafe.Add(a, _consts[35]))
	if x != 0 {
		goto Q
	}
R:
	G = 0
l:
	H = G
S:
	if H != 0 {
		j = H
		goto e
	}
	return -1
I:
	ag = ab
	ah = 0
	goto K
Q:
	y = x
	z = 25486388
T:
	A = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if A == 0 {
		goto m
	}
	a4 = Fn27955(m, A)
	a = m.M
	if a4 != b {
		goto m
	}
	a5 = Fn27956(m, A, e, b)
	a = m.M
	if a5 == 0 {
		G = y
		goto l
	}
m:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar != 0 {
		y = ar
		z = z + 4
		goto T
	}
	B = 25486384
	C = x
U:
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if as == 0 {
		goto g
	}
	E = as
	F = D + 4
V:
	a6 = Fn27955(m, E)
	a = m.M
	if a6 != b {
		goto n
	}
	a7 = Fn27956(m, e, E, b)
	a = m.M
	if a7 != 0 {
		goto n
	}
	H = C
	goto S
g:
	au = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if au != 0 {
		B = B + 4
		C = au
		goto U
	}
	goto R
n:
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	if at != 0 {
		E = at
		F = F + 4
		goto V
	}
	goto g
E:
	J = I
	K = 25486388
W:
	L = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if L == 0 {
		goto o
	}
	bm = Fn27955(m, L)
	a = m.M
	if bm != d {
		goto o
	}
	bn = Fn27956(m, L, c, d)
	a = m.M
	if bn == 0 {
		S = J
		goto j
	}
o:
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if aE != 0 {
		J = aE
		K = K + 4
		goto W
	}
	N = 25486384
	O = I
X:
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	if aF == 0 {
		goto c
	}
	Q = aF
	R = P + 4
Y:
	bo = Fn27955(m, Q)
	a = m.M
	if bo != d {
		goto p
	}
	bp = Fn27956(m, c, Q, d)
	a = m.M
	if bp != 0 {
		goto p
	}
	T = O
	goto G
c:
	aH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aH != 0 {
		N = N + 4
		O = aH
		goto X
	}
	goto F
p:
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if aG != 0 {
		Q = aG
		R = R + 4
		goto Y
	}
	goto c
	goto c
}
func Fn3865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var o, p, d, k, q, l, r, g, n, t, u, e, s, h, c, a int32
	var i, f, j int32
	o = 0
	p = base.B2i32(l3 != o)
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = k & -2
	l = d + q
	if q == o {
		goto c
	}
	if l3 == 0 {
		c = d
		a = l2
		i = p
		goto a
	}
	r = l2 + l3<<2
	g = d
	n = l2
d:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g+1))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	*(*int32)(unsafe.Add(b, uint32(n))) = t | u<<8
	e = n + 4
	s = base.B2i32(uint32(e) < uint32(r))
	h = g + 2
	if uint32(l) <= uint32(h) {
		c = h
		a = e
		i = s
		goto a
	}
	if uint32(e) < uint32(r) {
		g = h
		n = e
		goto d
	}
	c = h
	a = e
	i = s
a:
	if c != l {
		f = c
		j = a
		goto b
	}
	if k&1 == 0 {
		f = c
		j = a
		goto b
	}
	if i == 0 {
		f = c
		j = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	f = l + 1
	j = a + 4
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	*(*int32)(unsafe.Add(b, uint32(l1))) = d + k - f
	return (j - l2) >> 2
c:
	c = d
	a = l2
	i = p
	goto a
}
func Fn3871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var o, p, c, f, q, j, r, k, l, v, s, d, t, g, e, a int32
	var h, u, i, n int32
	o = 0
	p = base.B2i32(l3 != o)
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = f & -4
	j = c + q
	if q == o {
		goto c
	}
	if l3 == 0 {
		e = c
		a = l2
		h = p
		goto a
	}
	r = l2 + l3<<2
	k = c
	l = l2
d:
	v = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(l))) = v
	s = 4
	d = l + s
	t = base.B2i32(uint32(d) < uint32(r))
	g = k + s
	if uint32(j) <= uint32(g) {
		e = g
		a = d
		h = t
		goto a
	}
	if uint32(d) < uint32(r) {
		k = g
		l = d
		goto d
	}
	e = g
	a = d
	h = t
a:
	if e != j {
		i = e
		n = a
		goto b
	}
	u = 0
	if h&base.B2i32(f&3 != u) == u {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	i = c + f
	n = a + 4
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	*(*int32)(unsafe.Add(b, uint32(l1))) = c + f - i
	return (n - l2) >> 2
c:
	e = c
	a = l2
	h = p
	goto a
e:
	i = j
	n = a
	goto b
}
func Fn4000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, n, c, d, o, p, q, r, s int32
	var t, u, v, f, w, x, y, z int32
	_ = y
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if i == 8 {
		goto c
	}
	e = 0
d:
	k = Fn9561(m, h, e, 9067766, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(r) <= 1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+32))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11869(m, 0, 8914978, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, d, e, f, n, o, p, q, g, h, r, i, j, s, t int32
	var u, k, v, w, x, y, b int32
	l = m.G0
	c = l - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	f = -1
	if l2 != 0 {
		b = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	Fn11869(m, 0, 8914978, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	b = f
a:
	m.G0 = c + 32
	return b
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(q) <= 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+856))
	w = *(*int32)(unsafe.Add(a, uint32(v)+132))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	b = 0
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	g = -1
	if l2 != 0 {
		b = g
		goto a
	}
	h = 0
	Fn11869(m, h, 8479398, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = g
	goto a
g:
	j = -1
	if l2 != 0 {
		b = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	Fn11869(m, 0, 8893983, c+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = j
	goto a
}
func Fn4073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, d, e, f, n, o, p, q, g, h, r, i, j, s, t int32
	var u, k, v, w, x, y, b int32
	l = m.G0
	c = l - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	f = -1
	if l2 != 0 {
		b = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	Fn11869(m, 0, 8914978, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	b = f
a:
	m.G0 = c + 32
	return b
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(q) <= 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+856))
	w = *(*int32)(unsafe.Add(a, uint32(v)+88))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	b = 0
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	g = -1
	if l2 != 0 {
		b = g
		goto a
	}
	h = 0
	Fn11869(m, h, 8479398, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = g
	goto a
g:
	j = -1
	if l2 != 0 {
		b = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	Fn11869(m, 0, 8893983, c+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = j
	goto a
}
func Fn4075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, d, e, f, n, o, p, q, g, h, r, i, j, s, t int32
	var u, k, v, w, x, y, b int32
	l = m.G0
	c = l - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	f = -1
	if l2 != 0 {
		b = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	Fn11869(m, 0, 8914978, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	b = f
a:
	m.G0 = c + 32
	return b
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(q) <= 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+856))
	w = *(*int32)(unsafe.Add(a, uint32(v)+104))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	b = 0
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	g = -1
	if l2 != 0 {
		b = g
		goto a
	}
	h = 0
	Fn11869(m, h, 8479398, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = g
	goto a
g:
	j = -1
	if l2 != 0 {
		b = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	Fn11869(m, 0, 8893983, c+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = j
	goto a
}
func Fn4076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, d, e, f, n, o, p, q, g, h, r, i, j, s, t int32
	var u, k, v, w, x, b int32
	var y int64
	l = m.G0
	c = l - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	f = -1
	if l2 != 0 {
		b = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	Fn11869(m, 0, 8914978, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	b = f
a:
	m.G0 = c + 32
	return b
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(q) <= 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+856))
	w = *(*int32)(unsafe.Add(a, uint32(v)+80))
	y = m.T0[w].(func(*base.Module, int32) int64)(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(y)
	b = 0
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	g = -1
	if l2 != 0 {
		b = g
		goto a
	}
	h = 0
	Fn11869(m, h, 8479398, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = g
	goto a
g:
	j = -1
	if l2 != 0 {
		b = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	Fn11869(m, 0, 8893983, c+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = j
	goto a
}
func Fn4077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, d, e, f, n, o, p, q, g, h, r, i, j, s, t int32
	var u, k, v, w, x, y, b int32
	l = m.G0
	c = l - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	f = -1
	if l2 != 0 {
		b = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	Fn11869(m, 0, 8914978, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	b = f
a:
	m.G0 = c + 32
	return b
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(q) <= 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+856))
	w = *(*int32)(unsafe.Add(a, uint32(v)+128))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	b = 0
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	g = -1
	if l2 != 0 {
		b = g
		goto a
	}
	h = 0
	Fn11869(m, h, 8479398, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = g
	goto a
g:
	j = -1
	if l2 != 0 {
		b = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	Fn11869(m, 0, 8893983, c+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = j
	goto a
}
func Fn4171(m *base.Module, l0 int32) {
	a := m.M
	var n, o, p, q, r, d, b, A, B, e, c, f, g, C, h, i int32
	var j, s, t, u, k, v, l, w, D, x, y, z int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	q = p + n<<4
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = p
	b = r
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if A == 145 {
		goto e
	}
	y = d
f:
	z = b + 28
	if uint32(z) < uint32(r+o*28) {
		d = y
		b = z
		goto d
	}
a:
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, uint32(B)+16))
	c = d
g:
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if f == e {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == C {
		goto h
	}
i:
	w = c + 16
	if uint32(w) < uint32(q) {
		c = w
		goto g
	}
	goto a
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = D
	x = c + 16
	if uint32(q) <= uint32(x) {
		goto a
	}
	y = x
	goto f
b:
	goto j
h:
	h = 0
	if g == h {
		l = h
		goto c
	}
	i = f + 16
	j = e + 16
	s = g
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t == u {
		goto l
	}
	l = t - u
c:
	if l == 0 {
		goto b
	}
	goto i
l:
	k = 1
	v = s - k
	if v != 0 {
		i = i + k
		j = j + k
		s = v
		goto k
	}
	l = h
	goto c
}
func Fn4200(m *base.Module, l0 int32) {
	a := m.M
	var t, u, f, v, g, h, w, x, y, z, A, c, i, B, d, j int32
	var k, l, C, n, o, D, p, E, e, q, F, G, H, r, I, b int32
	var J, K, s, L int32
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t != 2 {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y&128 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[37]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+264)))
	if A != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[38]))
	if c == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i <= 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	d = B
	j = i
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(l0) < uint32(l) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(l+C) <= uint32(l0) {
		goto e
	}
	o = 1
h:
	if o == 0 {
		goto c
	}
	Fn4231(m, l0, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return
a:
	return
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if u&2 == 0 {
		goto a
	}
	f = Fn11325(m, 25543944, base.I32_rotl(l0, int32(29)))
	a = m.M
	if f == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	g = v
j:
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[37]))
	w = *(*int32)(unsafe.Add(a, uint32(h)+288))
	*(*int32)(unsafe.Add(a, uint32(h)+288)) = w + 96
	Fn4231(m, l0, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return
i:
	g = 0
	goto j
b:
	return
c:
	p = Fn11325(m, 25543944, base.I32_rotl(l0, int32(29)))
	a = m.M
	if p == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	e = E
l:
	if e == 0 {
		goto m
	}
	r = Fn11325(m, 25543944, base.I32_rotl(e+8, int32(29)))
	a = m.M
	if r == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	b = I
o:
	if b == 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if J&64 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	s = K - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
d:
	o = 0
	goto h
e:
	n = j - 1
	if n != 0 {
		d = d + 4
		j = n
		goto g
	}
	goto d
k:
	e = 0
	goto l
m:
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	F = *(*int32)(unsafe.Add(a, uint32(q)+288))
	*(*int32)(unsafe.Add(a, uint32(q)+288)) = F + 160
	Fn4204(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn4231(m, l0, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	return
n:
	b = 0
	goto o
}
func Fn4385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, h, i, c, j, k, l, n, o, e, p, q, r int32
	var s, t, u int32
	d = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	h = Fn9560(m, g, 9226044, b+16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if j == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c-74))))
	if o&2 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	t = Fn4384(m, c-88, q, 1, r, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
a:
	m.G0 = b + 48
	return
b:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
d:
	e = 0
	Fn11869(m, e, 8761151, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4567(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, l, n, i, f, e, o, g, j, b, d, p, k, q int32
	c = Fn27955(m, l0)
	a = m.M
	if 3 <= uint32(c) {
		goto c
	}
	i = 2
	if c != i {
		b = c
		goto a
	}
	f = i
b:
	e = f
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+(l0-1)))))
	switch o - 10 {
	case 0, 3:
		goto e
	default:
	}
	b = e
a:
	d = Fn9485(m, b&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if b != 0 {
		goto g
	}
h:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(q)
	return d
c:
	h = l0 + c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h-2))))
	switch l - 10 {
	case 0, 3:
	default:
		f = c
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h-1))))
	f = c - base.B2i32(n == 46)
	goto b
e:
	g = 1
	j = e - g
	if uint32(g) < uint32(j) {
		e = j
		goto d
	}
	b = g
	goto a
f:
	return 0
g:
	base.MemoryCopy(m, k, l0, b)
	goto h
}
func Fn4663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, y, c, z, d, b, A, h, e, B, o, C, i, j, p int32
	var q, r, f, s, g, t, D, k, u, v, E, F, l, G, H, I int32
	var J, K, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[39]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, H+16, 0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
h:
	J = Fn27094(m, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto i
	}
	w = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		k = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto k
	}
	r = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto l
	}
	g = s
b:
	t = g
m:
	if t == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = D
c:
	u = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if u != 0 {
		goto h
	}
	v = 0
	Fn11869(m, v, 8915501, v)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
n:
	F = *(*int32)(unsafe.Add(a, _consts[39]))
	l = F
	goto f
k:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = C
	j = o - 1
p:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	g = q
	goto b
o:
	t = 0
	goto m
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
i:
	w = 3
	goto j
}
func Fn4813(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, i, j, k, l, d, e, f, n, o, p, q, g, r int32
	var s, t, u, v int32
	_ = p
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+229)))
	if h&1 != 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	c = b - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	if b <= 0 {
		goto h
	}
	if c != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[41])) = 0
	d = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if f == d {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+170)))
	if n&240 != 0 {
		goto i
	}
e:
	p = Fn9230(m, f, 3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if base.B2i32(e == g)|r&15728640 != 0 {
		goto f
	}
a:
	return
g:
	return
c:
	Fn4811(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
h:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn11308(m, 25545332, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto c
	}
	goto a
b:
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = Fn11308(m, 25545332, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto a
	}
	goto c
d:
	if e != 0 {
		goto a
	}
	goto f
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn5347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var c, g, a, h, i, j, k, d, l, n, o, p, q, e, r, s int32
	var t, f int32
	c = 0
	g = m.G0
	a = g - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 40
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	i = Fn9560(m, h, 8701594, a)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto b
	}
	f = -1
c:
	m.G0 = a + 48
	return f
a:
	return 0
b:
	k = *(*int32)(unsafe.Add(b, uint32(a)+20))
	if k <= 0 {
		goto d
	}
	d = 2
e:
	l = Fn27955(m, l2)
	b = m.M
	Fn5440(m, a+24, d, l2, l)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+44))
	p = *(*int32)(unsafe.Add(b, uint32(a)+40))
	Fn5480(m, a+24, o, p, l1, l5)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+20))
	if 0 < e {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(b, uint32(a)+24))
	*(*int32)(unsafe.Add(b, uint32(l3))) = s
	t = *(*int32)(unsafe.Add(b, uint32(a)+28))
	*(*int32)(unsafe.Add(b, uint32(l4))) = t
	f = 0
	goto c
d:
	d = 1
	goto e
f:
	Fn5476(m, a+24, e)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l6))) = -559038242
	goto g
}
func Fn5351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, i, j, k, d, e, f, l, n, o, p, g, h int32
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -12
	j = Fn9560(m, i, 8701594, c+-32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto b
	}
	h = -1
c:
	m.G0 = b - -64
	return h
a:
	return 0
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if f == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	o = Fn5471(m, l1, l4, l2, 9011749, 8712413, c+-48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	h = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	l = Fn5471(m, l1, l4, l2, 9061787, 8725775, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
	goto e
}
func Fn5352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b, i, j, k, d, e, f, l, n, o, p, g, h int32
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -12
	j = Fn9560(m, i, 8701594, c+-32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto b
	}
	h = -1
c:
	m.G0 = b - -64
	return h
a:
	return 0
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if f == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	o = Fn5471(m, l1, l4, l2, 9011756, 8712413, c+-48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	h = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	l = Fn5471(m, l1, l4, l2, 9061792, 8725775, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
	goto e
}
func Fn5432(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, c, d, n, f, o int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	i = Fn9560(m, h, 9051863, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e + 16
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = Fn9485(m, c&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(o)
e:
	m.G0 = b + 16
	return
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
c:
	base.MemoryCopy(m, f, l, c)
	goto d
}
func Fn5455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, c, j, k, l, n, o, p, q, r, s int32
	var d int32
	var t int64
	_ = r
	e = m.G0
	b = e - 32
	m.G0 = b
	f = Fn5456(m, l1, b+28)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c <= 0 {
		goto d
	}
	j = Fn11256(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn5457(m, l1, b+8, c, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn5506(m, b+8, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+120)))
	if o == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = Fn11301(m, q, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	d = 0
b:
	m.G0 = b + 32
	return d
a:
	return 0
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+120)))
	if h == 0 {
		goto h
	}
	Fn9588(m, l2, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23159960
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto g
}
func Fn5497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, b, d, j, k, l, c, n, h, o, e, p, q, r, s, f int32
	var t, u, v, w, x, g int32
	var y int64
	_ = w
	i = m.G0
	b = i - 32
	m.G0 = b
	if l4 == 0 {
		goto c
	}
	e = Fn5458(m, l2, b+28)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5459(m, l2, e, q, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if t == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = Fn11301(m, v, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = f
b:
	m.G0 = b + 32
	return g
c:
	d = Fn5458(m, l2, b+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	c = 0
h:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if n == 0 {
		goto i
	}
	Fn9588(m, l3, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
j:
	g = c - 1
	goto b
a:
	return 0
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Fn9438(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = base.B2i32(k == 43)
	goto h
i:
	if c != 0 {
		goto k
	}
	h = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto j
k:
	h = 3
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	f = -1
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = y
	g = f
	goto b
}
func Fn5519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, j, k, d, l, n, o, p, q, r, s int32
	var t, u, v, w, c int32
	var x, y int64
	_, _ = l, r
	e = m.G0
	b = e - 32
	m.G0 = b
	if l4 != -559038242 {
		goto c
	}
	t = Fn5463(m, b, l1, l2, l3, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
b:
	m.G0 = b + 32
	return c
d:
	v = Fn5453(m, b, l1, l2, l3, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
	goto b
c:
	if l4 != 0 {
		goto d
	}
	f = Fn5456(m, l2, b+28)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 0 {
		goto e
	}
	j = Fn11253(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = 0
	x = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	l = Fn5509(m, l2, x, d, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if o == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = Fn11301(m, q, b+8)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = d
		goto b
	}
a:
	return 0
e:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if h == 0 {
		goto g
	}
	Fn9588(m, l3, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = -1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	c = -1
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = y
	c = d
	goto b
}
func Fn5521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, d, p, e, q, r, s int32
	var t, u, v, w, x, y, c int32
	var z int64
	_ = x
	f = m.G0
	b = f - 32
	m.G0 = b
	g = Fn11253(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	i = Fn5456(m, l2, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 0 <= i {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = p - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if s == 0 {
		goto f
	}
	Fn9588(m, l3, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = -1
c:
	m.G0 = b + 32
	return c
a:
	return 0
g:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if u == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = Fn11301(m, w, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
i:
	c = 0
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = Fn5520(m, l2, k, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 <= l {
		goto g
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if o == 0 {
		goto b
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	c = -1
	goto c
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = z
	goto i
}
func Fn5541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, d, e, j, g, k, b, c, l, h, n, o, p, f int32
	i = m.G0
	d = i - 16
	m.G0 = d
	e = Fn5458(m, l2, d+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if e == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g&65535 == 0 {
		goto d
	}
	Fn9593(m, l3, e, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	Fn9438(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = d + 16
	return f
a:
	return 0
c:
	if g&65535 == 0 {
		goto f
	}
	Fn9588(m, l3, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = -1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	f = -1
	goto b
d:
	c = Fn9485(m, b&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(n)
	goto e
g:
	base.MemoryCopy(m, h, e, b)
	goto h
}
func Fn5589(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l, e, n, o, f, p, q, r int32
	var s int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	c = 16
	*(*int32)(unsafe.Add(a, uint32(b+c))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	if i == 8 {
		goto d
	}
	d = 0
e:
	k = Fn9561(m, h, d, 9000452, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 8 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = b + 48
	return
d:
	d = l0 + c
	goto e
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5590(m, l0, l1, f, p, q, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(o-8)))
	if f != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn5829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, d, f, o, p, c, g, q, e, r, s, t int32
	var h, u, v, w, x, y, z, A, B, i int32
	_ = A
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = Fn11253(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	d = *(*int32)(unsafe.Add(a, uint32(k-17760)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = p
	g = f
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if q != 0 {
		goto e
	}
c:
	i = g - 1
	if i != 0 {
		c = c + (o<<1&8 ^ 24)
		g = i
		goto d
	}
b:
	m.G0 = b + 16
	return
a:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto b
	}
	r = Fn11253(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn9593(m, b, h+16, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn9586(m, b, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = Fn11300(m, z, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, h, b, i, j, k, l, n, o, c, d, p, e, q, r int32
	var s, t, u int32
	f = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[44])))
	if f == 36 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j)+120)))
	if k != 1 {
		goto d
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n)+120)))
	if o != 1 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[46])))
	Fn9593(m, l2+81952, b, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[45])))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[46])))
	b = Fn5452(m, g, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	goto c
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[46])))
	d = Fn9485(m, c&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(q)
	Fn9438(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
g:
	base.MemoryCopy(m, e, b, c)
	goto h
}
func Fn6035(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, d, e, n, o, f, p, q, g, h, b, c, r, i int32
	var s int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if d == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q != 1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
f:
	return
b:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[47]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	if n == o {
		goto f
	}
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b = Fn27955(m, h)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = c + 16
	if b != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b+i))) = uint8(s)
	return
i:
	base.MemoryCopy(m, i, h, b)
	goto j
}
func Fn6101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, e, f, o, p, g, q, b, r, h, s, t, u, d int32
	var i, c, v, w, j int32
	_ = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if e == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r&268435456 != 0 {
		goto d
	}
	h = 25549336
e:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = Fn9569(m, l1, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-16))) = b
	*(*int32)(unsafe.Add(a, uint32(d-12))) = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	j = 262
g:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = j
h:
	return
b:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[47]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	if o == p {
		goto h
	}
	goto j
d:
	h = 25549332
	goto e
f:
	j = 6
	goto g
}
func Fn6117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, e, f, o, p, g, q, b, r, h, s, t, u, d int32
	var i, c, v, w, j int32
	_ = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if e == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+24))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r&268435456 != 0 {
		goto d
	}
	h = 25549336
e:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = Fn9569(m, l1, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-16))) = b
	*(*int32)(unsafe.Add(a, uint32(d-12))) = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	j = 262
g:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = j
h:
	return
b:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[47]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	if o == p {
		goto h
	}
	goto j
d:
	h = 25549332
	goto e
f:
	j = 6
	goto g
}
func Fn6170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, C, b, j, D, E, k, F, l, G, n, H, o, f, I, p int32
	var c, J, q, K, g, h, r, s, t, d, u, e, v, L, w, N int32
	var x, O, y, z, A, B, P int32
	i = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if b == i {
		goto f
	}
	l = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != l {
		goto g
	}
	f = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 8 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if b != c {
		goto h
	}
	w = p
i:
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if N < 0 {
		goto j
	}
	x = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	return
d:
	return
f:
	j = *(*int32)(unsafe.Add(a, _consts[47]))
	if j != 0 {
		goto l
	}
m:
	k = 0
	Fn11869(m, k, 8491073, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
l:
	D = *(*int32)(unsafe.Add(a, uint32(j)+16))
	E = *(*int32)(unsafe.Add(a, _consts[48]))
	if D == E {
		goto d
	}
	goto m
a:
	return
e:
	Fn9525(m, z, B, y, 0, A)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
g:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	y = o
	z = l
	A = i
	B = o
	goto e
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = O + 16
	z = 3
	A = f
	B = 1
	goto e
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto n
	}
	t = c
o:
	d = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(d == b)
	if d == b {
		e = u
		goto b
	}
	if d != 0 {
		t = d
		goto o
	}
	e = u
b:
	v = e
p:
	if v == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	w = L
	goto i
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if q == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+288))
	g = K
	h = q - 1
r:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = base.B2i32(r == b)
	if r == b {
		e = s
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h - 1
		goto r
	}
	e = s
	goto b
q:
	v = 0
	goto p
j:
	x = 3
	goto k
}
func Fn6177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, b, e, l, n, f, o, p, q, r, s, d, g, t int32
	var c, u, v, w, h, x int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if b == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if p == 0 {
		goto e
	}
	q = Fn11253(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	s = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if s == 0 {
		goto b
	}
	d = 0
	g = 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+292))
	c = *(*int32)(unsafe.Add(a, uint32(t+d)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 == 0 {
		goto g
	}
h:
	Fn9591(m, l1, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = g + 1
	x = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if uint32(h) < uint32(x) {
		d = d + 8
		g = h
		goto f
	}
b:
	return
c:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[47]))
	if e != 0 {
		goto i
	}
j:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[48]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	goto h
}
func Fn6184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, d, e, n, o, f, p, q, g, h, b, c, r, i int32
	var s int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if d == 0 {
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q != 1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+324))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b = Fn27955(m, h)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = c + 16
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b+i))) = uint8(s)
	return
d:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
b:
	return
c:
	return
e:
	e = *(*int32)(unsafe.Add(a, _consts[47]))
	if e != 0 {
		goto h
	}
i:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	return
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	if n == o {
		goto c
	}
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	base.MemoryCopy(m, i, h, b)
	goto g
}
func Fn6271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, b, e, n, o, f, p, q, r, s, t, u, d, c int32
	var v, g, h, i, w, x int32
	_ = s
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if b == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q == 11 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+48))
	v = *(*int32)(unsafe.Add(a, uint32(d)+52))
	g = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if g&65280 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h&15 != 8 {
		goto g
	}
	i = 0
h:
	if i == 0 {
		goto i
	}
	Fn11800(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	return
c:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
b:
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[47]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	return
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	if n == o {
		goto a
	}
	goto k
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = Fn10028(m, b, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[47]))
	if u != 0 {
		goto a
	}
	goto f
g:
	i = h & 128
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	return
}
func Fn6292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, c, T, y, z, U, V, f, g, W, A, h, B, d, e, X int32
	var C, Y, Z, D, i, E, j, k, F, l, b, aa, G, n, o, p int32
	var H, I, J, q, K, r, s, ab, L, t, u, v, N, O, P, w int32
	var Q, x, ac, ad, ae, af, ag, ah, ai, R int32
	_, _ = U, af
	S = m.G0
	c = S - 16
	m.G0 = c
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = T + 88
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto i
	}
	f = z
j:
	g = *(*int32)(unsafe.Add(a, uint32(y)+16))
	W = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(g+(W|f)<<2)))
	if A == -1 {
		goto k
	}
	h = A + g
	B = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if B == l1 {
		j = h
		goto d
	}
	d = h
	e = B
l:
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X != f {
		goto a
	}
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != Y {
		goto a
	}
	Z = Fn27942(m, e+16, l1+16, C)
	a = m.M
	if Z == 0 {
		j = d
		goto d
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == -1 {
		goto m
	}
	i = D + g
	E = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if E != l1 {
		d = i
		e = E
		goto l
	}
	j = i
d:
	k = j
e:
	if k == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[49]))
	l = *(*int32)(unsafe.Add(a, uint32(F)+196))
	if l1 == l {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if b == aa {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if l1 == s {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if b != ab {
		goto b
	}
	L = 16
	t = 0
	if b == t {
		x = t
		goto f
	}
	u = l1 + L
	v = s + L
	N = b
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if O == P {
		goto q
	}
	x = O - P
f:
	if x != 0 {
		goto b
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	ae = *(*int32)(unsafe.Add(a, _consts[48]))
	af = Fn10001(m, ae, 0, 9031223, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
	R = 25636024
r:
	m.G0 = c + 16
	return R
b:
	ah = Fn11554(m, l0, l1, l2, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	R = ah
	goto r
i:
	U = Fn11765(m, l1)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = V
	goto j
k:
	k = 0
	goto e
m:
	k = 0
	goto e
n:
	G = 16
	n = 0
	if b == n {
		r = n
		goto h
	}
	o = l1 + G
	p = l + G
	H = b
s:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if I == J {
		goto t
	}
	r = I - J
h:
	if r == 0 {
		goto c
	}
	goto o
t:
	q = 1
	K = H - q
	if K != 0 {
		o = o + q
		p = p + q
		H = K
		goto s
	}
	r = n
	goto h
q:
	w = 1
	Q = N - w
	if Q != 0 {
		u = u + w
		v = v + w
		N = Q
		goto p
	}
	x = t
	goto f
g:
	return 0
}
func Fn6300(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, n, o, f, p, q, r int32
	var s, t, u int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	i = Fn9560(m, h, 8719175, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[50]))
	if k != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[51]))
	if d == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if o == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, 25549620, q, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
b:
	m.G0 = b + 16
	return
a:
	return
c:
	c = 0
	Fn11869(m, c, 8775793, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	e = 0
	Fn11869(m, e, 8604325, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	f = 0
	Fn8924(m, f, 2, 8684957, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, d, c, h, e, i, j, k, l, n, o, p, f, q, r, b int32
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	if l5 != d {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if h&1 == 0 {
		goto c
	}
	e = 0
	Fn11869(m, e, 8689123, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	b = -1
a:
	m.G0 = c + 16
	return b
c:
	j = *(*int32)(unsafe.Add(a, _consts[50]))
	if j == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if l&1 == 0 {
		goto d
	}
	Fn6315(m, 8462013)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = -1
		goto a
	}
b:
	return 0
f:
	Fn6317(m, 2, 8775968)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = -1
	goto a
d:
	if l1 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = Fn27955(m, l1+16)
	a = m.M
	if o == p {
		goto e
	}
	f = -1
	if l5 == 8 {
		b = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	Fn8924(m, 0, 2, 8540698, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = f
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = l1
	b = 0
	goto a
}
func Fn6424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, e, p, f, q, r, g, h, s, t, d, i, j, k, b int32
	var c, u, v, l, w int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e-32))))
	if p == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e-40)))
	g = *(*int32)(unsafe.Add(a, uint32(r-72)))
	if g == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if d == 0 {
		goto e
	}
	i = Fn27955(m, d)
	a = m.M
	j = 0
	if j < i {
		goto f
	}
	k = j
g:
	b = k
h:
	c = Fn9499(m, b, 1, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	l = c + 16
	if b != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l))) = uint8(w)
	return
b:
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
a:
	return
c:
	f = 0
	Fn11869(m, f, 8921620, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
d:
	h = 0
	Fn11869(m, h, 8921620, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
e:
	b = 0
	goto h
f:
	k = i
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	return
j:
	base.MemoryCopy(m, l, d, b)
	goto k
}
func Fn6477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, D, i, n, o, p, E, c, q, F, G int32
	var H, I, j, J, f, r, K, d, s, t, e, L, g, N, O, P int32
	var k, u, l, v, Q, R, w, x, S, h, T int32
	_ = G
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	A = Fn9560(m, z, 8389964, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if n == 10 {
		goto f
	}
	c = i
	q = n
g:
	if q&255 != 6 {
		goto h
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if I == 0 {
		h = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J != 1 {
		h = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if f == 0 {
		h = c
		goto b
	}
	r = 16
	K = m.G0
	d = K - r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j + r
	if f == 0 {
		goto c
	}
	s = f & 3
	t = 0
	if 4 <= uint32(f) {
		goto i
	}
	u = t
j:
	l = u
	v = s
k:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+l))) = uint8(R)
	w = 1
	x = v - w
	if x != 0 {
		l = l + w
		v = x
		goto k
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = S
b:
	Fn11635(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
a:
	return
e:
	C = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn6476(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = o + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	c = p
	q = E
	goto g
h:
	F = *(*int32)(unsafe.Add(a, _consts[56]))
	G = Fn9980(m, F, 8916714, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
i:
	e = t
l:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(L+e))) = uint8(g)
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(N+e+1))) = uint8(g)
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(O+e+2))) = uint8(g)
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(P+e+3))) = uint8(g)
	k = e + 4
	if f&-4 != k {
		e = k
		goto l
	}
	if s == 0 {
		goto c
	}
	u = k
	goto j
}
func Fn6599(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, d, c, o, p int32
	var q, r, s, t int64
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9560(m, f, 8580241, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 1248 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9463(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
b:
	m.G0 = b + 16
	return
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn6476(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn9536(m, l, 1, 8748315, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, d, j, f, b, c, k, g, l, n, o, e, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(d-4144)))
	if j&3840 == 256 {
		goto c
	}
	n = Fn6721(m, d-4168)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto d
	}
e:
	return
b:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
c:
	f = d - 4104
	b = Fn27955(m, f)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(l)
	return
f:
	base.MemoryCopy(m, g, f, b)
	goto g
d:
	e = *(*int32)(unsafe.Add(a, uint32(d-4152)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if p&64 == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6760(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, f, e, g, l, n, c, d, o, h, p int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = f - 4104
	g = *(*int32)(unsafe.Add(a, uint32(f-4124)))
	if g != 0 {
		goto d
	}
	c = Fn27955(m, e)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(p)
b:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	l = Fn11845(m, 0, 8559681, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto b
e:
	base.MemoryCopy(m, h, e, c)
	goto f
}
func Fn6809(m *base.Module, l0 int32) {
	a := m.M
	var b, j, c, e, k, f, l, g, n, o, p, d, h, q, i, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 1
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g != 0 {
		goto f
	}
g:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(p)
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != 0 {
		goto i
	}
j:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto k
	}
	Fn9438(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto e
k:
	Fn27978(m, c)
	a = m.M
	goto a
b:
	return
f:
	n = Fn9263(m, g, b - -64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto h
	}
	goto g
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	i = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	if h&128 != 0 {
		goto l
	}
	Fn9438(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto j
l:
	Fn27978(m, d)
	a = m.M
	goto c
}
func Fn6877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, d, f, k, g, l, h, n, o, p, q, r, s, t, u int32
	var v, e, w, x, i, y, z, A, c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, _consts[57]))
	if d == f {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+248))
	g = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if f == l {
		goto c
	}
	h = 0
	Fn10032(m, g, l0, d, b, 1, l1, h, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn11659(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = o
b:
	m.G0 = b + 16
	return c
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == 4 {
		goto e
	}
	t = Fn6863(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	if v == 0 {
		e = t
		goto d
	}
	c = 0
	goto b
a:
	return 0
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if uint32(w) <= uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	i = x + e<<4
	if l2 != 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	c = base.B2i32(A != 1)
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = s
	goto d
f:
	c = 0
	goto b
g:
	y = Fn11659(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto b
}
func Fn6948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, q, e, f, g, r, s, h, t, u, b, v, i, j int32
	var k, w, d, l, x, c, y, z int32
	var A int64
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-88)))
	if f == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(e-84)))
	h = *(*int32)(unsafe.Add(a, uint32(f+s*40)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+64))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b = m.T0[u].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if b != 0 {
		goto g
	}
a:
	z = m.G0
	m.G0 = z + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9523(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto a
	}
b:
	return
f:
	g = 0
	Fn11869(m, g, 8922423, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i&65280 == 0 {
		c = b
		goto c
	}
	if i&255 == 10 {
		goto h
	}
	d = b
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	c = d
c:
	A = *(*int64)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l1))) = A
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = j + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if w == 0 {
		c = k
		goto c
	}
	d = k
	goto i
}
func Fn7130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, s, f, g, t, h, i, d, u, v, j, k, w, l, n, o int32
	var e, x, y, p, q, r, b int32
	c = Fn11676(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if f == 10 {
		goto d
	}
	h = l1
	i = f
e:
	if i&255 == 8 {
		goto f
	}
	if c != 0 {
		b = c
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = base.B2i32(uint32(r) < uint32(q)) - base.B2i32(uint32(q) < uint32(r))
a:
	return b
c:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	h = g + 8
	i = t
	goto e
f:
	switch c {
	case 0:
		goto b
	case 1:
	default:
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+19)))
	if v&16 == 0 {
		b = 1
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j == 10 {
		goto g
	}
	l = j
	n = l0
h:
	o = -1
	if l&255 != 8 {
		b = o
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+19)))
	if y&16 == 0 {
		b = o
		goto a
	}
	if e == d {
		goto b
	}
	if uint32(e) < uint32(d) {
		goto i
	}
	p = 1
j:
	return p
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = w
	n = k + 8
	goto h
i:
	p = -1
	goto j
}
func Fn7148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, c, d, f, r, g, s, t, u, h, v, i, w, j, k int32
	var x, y, e, l, n, o, p int32
	q = m.G0
	b = q - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto d
	}
	if c == 0 {
		goto e
	}
	s = Fn11678(m, d, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
b:
	m.G0 = b + 32
	l = 0 - e
	if l != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = base.B2i32(uint32(o) < uint32(n)) - base.B2i32(uint32(n) < uint32(o))
g:
	return p
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	x = Fn11676(m, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&64 != 0 {
		goto h
	}
	i = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = w
	k = 4
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto k
	}
	h = 262
l:
	j = c
	k = h
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r < f {
		goto m
	}
	g = -1
n:
	e = g
	goto b
m:
	g = 1
	goto n
a:
	return 0
k:
	h = 6
	goto l
h:
	i = 6
	goto i
f:
	p = l
	goto g
}
func Fn7308(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, d, k, e, l, f, c, g, n, h, o, p int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, _consts[58]))
	if b == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto f
	}
	Fn9438(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	f = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = f
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	if c == f {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	h = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	if g&128 != 0 {
		goto g
	}
	Fn9438(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
d:
	Fn11796(m, 25636296)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	return
e:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
b:
	return
f:
	Fn27978(m, b)
	a = m.M
	goto a
g:
	Fn27978(m, c)
	a = m.M
	goto c
}
func Fn7318(m *base.Module, l0 int32) {
	a := m.M
	var b, k, e, f, l, n, g, o, p, q, c, r, h, s, t, u int32
	var v, d, w, i, x, y, z, A int32
	var j int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9438(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&-1008 != 0 {
		goto c
	}
	Fn11207(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	Fn9622(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y&-1008 != 0 {
		goto b
	}
	Fn11207(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn9438(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
d:
	e = 0
	f = 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11796(m, l+e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(g) < uint32(o) {
		e = e + 16
		f = g
		goto h
	}
	goto e
a:
	return
f:
	Fn11591(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
g:
	Fn11591(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, e, C, D, q, d, h, f, E, i, j, c, r, k, s, l int32
	var t, n, u, v, w, o, F, x, p, y, z, g, G, b, H, I int32
	var J, K, L, N, A, O int32
	_, _ = I, K
	B = m.G0
	e = B - 16
	m.G0 = e
	if l3 == 2 {
		goto e
	}
	if l1 == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if N != 0 {
		goto f
	}
	A = l4
g:
	Fn7348(m, l0, l1, l2, l3, A)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
c:
	m.G0 = e + 16
	return
e:
	C = Fn11253(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = 775
	*(*int32)(unsafe.Add(a, _consts[63])) = C
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < h {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h <= 47 {
		goto h
	}
i:
	i = d + 16
	j = e + 12
	c = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = base.B2i32(r == 45)
	s = i + k
	l = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(l == 48)&base.B2i32(2 <= uint32(f)) != 0 {
		b = c
		goto a
	}
	t = f - k
	if 10 < t {
		b = c
		goto a
	}
	if base.B2i32(t == 10)&base.B2i32(51 <= l) != 0 {
		b = c
		goto a
	}
	n = l - 48
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	if r == 45 {
		goto j
	}
	u = 1
k:
	if f != u {
		goto l
	}
	g = n
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if G == 45 {
		goto n
	}
	if g < 0 {
		b = c
		goto a
	}
o:
	b = 1
a:
	if b == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = Fn11302(m, q, H, 25552296)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		goto c
	}
d:
	return
b:
	K = Fn11285(m, q, d, 25552296)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	goto c
h:
	if h != 45 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((E-58)&255) < 246 {
		goto b
	}
	goto i
j:
	u = 2
	goto k
l:
	v = k ^ -1 + f
	w = n
	o = s + 1
p:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = (F - 48) & 255
	if 9 < uint32(x) {
		b = c
		goto a
	}
	p = w*10 + x
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	y = 1
	z = v - y
	if z != 0 {
		v = z
		w = p
		o = o + y
		goto p
	}
	g = p
	goto m
n:
	if g-1 < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0 - g
	goto o
f:
	A = 25552296
	goto g
}
func Fn7512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, l, r, b, s, t, n, o, u, f, g, v, p, h, i int32
	var j, k, w, x, q, c, y, z, A, B, C int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == d {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 6 {
		goto e
	}
	n = 1
	o = Fn9542(m, b, n)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto b
	}
	h = 9
	i = n
	j = b
	k = 4
c:
	Fn9525(m, h, i, 0, k, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto g
	}
	q = 0
h:
	c = Fn7509(m, f+16, x, q, g, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
j:
	return
d:
	l = 1
	Fn9524(m, l, -1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		h = l
		i = d
		j = d
		k = 0
		goto c
	}
a:
	return
b:
	g = e - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if v&8 == 0 {
		goto f
	}
	if g != 0 {
		goto k
	}
	p = 1
l:
	h = 10
	i = p
	j = b
	k = 0
	goto c
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	f = t
	goto b
k:
	p = e
	goto l
g:
	q = l0 - -64
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = Fn8985(m, c+16, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto j
}
func Fn7533(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, v, b, h, i, j, w, k, f, l, n, o, x, p, g, y int32
	var d, e, q, z, A, r, s, t, u, B int32
	_ = z
	c = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto e
	}
	k = 0
	if h == k {
		d = c
		e = k
		goto a
	}
	f = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l != 6 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != 0 {
		g = p
		goto c
	}
	d = c
	e = 0
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d != 0 {
		goto g
	}
	q = 4
h:
	z = Fn9096(m, q, b+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
i:
	m.G0 = b + 16
	return
d:
	Fn9525(m, s, u, 0, r, t)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto i
e:
	i = 1
	j = 0
	Fn9524(m, j, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		r = 0
		s = i
		t = j
		u = c
		goto d
	}
b:
	return
c:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = g + 16
	e = y
	goto a
f:
	n = 1
	if l == n {
		d = c
		e = 0
		goto a
	}
	o = Fn9542(m, f, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if o != 0 {
		g = o
		goto c
	}
	r = 5
	s = 9
	t = f
	u = n
	goto d
g:
	q = 2
	goto h
}
func Fn7649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, e, n, o, b, f, g, p, q, h, r, s, t, d int32
	var u, v, i, j, w int32
	var x int64
	k = 25637248
	l = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[65])) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b = o
	f = e
c:
	g = b + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if q == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[65]))
	r = *(*int32)(unsafe.Add(a, _consts[66]))
	if h == r {
		goto d
	}
	d = h
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	v = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = v + 16
b:
	i = f - 1
	if i != 0 {
		b = b + (n<<1&8 ^ 24)
		f = i
		goto c
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	w = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (w - j) >> 4
	return 0
d:
	Fn11217(m, k)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[65]))
		d = t
		goto e
	}
	return 0
}
func Fn7715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, h, n, o, p, q, e, d, b, r, i, f, g, s int32
	var j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l == 4 {
		goto b
	}
	n = Fn9549(m, l1, c+12, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = q
d:
	if e != 0 {
		goto e
	}
	d = 1
f:
	b = Fn9485(m, d&8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*uint8)(unsafe.Add(a, uint32(d+b+16))) = uint8(i)
	f = e
	g = d + 15
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f&15)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(g+b))) = uint8(s)
	j = int32(uint32(f) >> 4)
	if j != 0 {
		f = j
		g = g - 1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
h:
	m.G0 = c + 16
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	e = h
	goto d
a:
	return
c:
	Fn9530(m, 1, 0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
e:
	d = int32(uint32(35-base.I32_clz(e)) >> 2)
	goto f
}
func Fn7728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cB, cJ, c4, cC, cK, cL, ap, c5, c6, c7, c8, b, cM, f, h, aq int32
	var cD, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, b9, i, j, ca, k, cb, l, n, o, p, q int32
	var r, s, t, u, v, aL, w, x, cc, y, cd, z, ce, A, B, C int32
	var D, E, F, G, H, I, J, K, aM, cf, cN, aN, aO, cg, aP, aQ int32
	var ch, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, d, ci int32
	var a4, cj, a5, ck, a6, cl, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var cm, cE, cO, cP, cQ, cR, cS, cT, cF, bh, c9, da, db, dc, c, cU int32
	var g, L, bi, cG, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, cn, N, O, co, P, cp, Q, R int32
	var S, T, U, V, W, X, Y, Z, bD, aa, ab, cq, ac, cr, ad, cs int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, bE, ct, cV, bF, bG int32
	var cu, bH, bI, cv, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, e, cw, bW, cx, bX, cy, bY, cz, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, cA, cH, cW, cX, cY, cZ, c0, c1, c2, c3, cI int32
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	cJ = (cB + l2) & 536870911
	*(*int32)(unsafe.Add(a, uint32(l0))) = cJ
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c4 + base.B2i32(uint32(cJ) < uint32(cB)) + int32(uint32(l2)>>29)
	cC = cB & 63
	if cC != 0 {
		goto b
	}
	cF = l1
	bh = l2
c:
	if uint32(bh) < 64 {
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = cF
	cU = bh & -64
	g = db
	L = da
	bi = c9
	cG = dc
e:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bj
	bk = 4
	bl = *(*int32)(unsafe.Add(a, uint32(c+bk)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bm
	bn = 12
	bo = *(*int32)(unsafe.Add(a, uint32(c+bn)))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bo
	bp = 16
	bq = *(*int32)(unsafe.Add(a, uint32(c+bp)))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bq
	br = 20
	bs = *(*int32)(unsafe.Add(a, uint32(c+br)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c+48)))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c+56)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c+60)))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bC
	cn = 7
	N = base.I32_rotl(bj+(cG+(g&(L^bi)^bi))-680876936, cn) + g
	O = base.I32_rotl(bi+bl+(N&(g^L)^L)-389564586, bn) + N
	co = 17
	P = base.I32_rotl(L+bm+(O&(N^g)^g)+606105819, co) + O
	cp = 22
	Q = base.I32_rotl(g+bo+(P&(N^O)^N)-1044525330, cp) + P
	R = base.I32_rotl(N+bq+(Q&(O^P)^O)-176418897, cn) + Q
	S = base.I32_rotl(O+bs+(R&(Q^P)^P)+1200080426, bn) + R
	T = base.I32_rotl(bt+P+(S&(Q^R)^Q)-1473231341, co) + S
	U = base.I32_rotl(Q+bu+(T&(R^S)^R)-45705983, cp) + T
	V = base.I32_rotl(R+bv+(U&(S^T)^S)+1770035416, cn) + U
	W = base.I32_rotl(S+bw+(V&(U^T)^T)-1958414417, bn) + V
	X = base.I32_rotl(bx+T+(W&(U^V)^U)-42063, co) + W
	Y = base.I32_rotl(U+by+(X&(V^W)^V)-1990404162, cp) + X
	Z = base.I32_rotl(V+bz+(Y&(W^X)^W)+1804603682, cn) + Y
	bD = base.I32_rotl(W+bA+(Z&(Y^X)^X)-40341101, bn) + Z
	aa = base.I32_rotl(bB+X+(bD&(Y^Z)^Y)-1502002290, co) + bD
	ab = base.I32_rotl(Y+bC+(aa&(Z^bD)^Z)+1236535329, cp) + aa
	cq = 5
	ac = base.I32_rotl(Z+bl+((ab^aa)&bD^aa)-165796510, cq) + ab
	cr = 9
	ad = base.I32_rotl(bD+bt+((ac^ab)&aa^ab)-1069501632, cr) + ac
	cs = 14
	ae = base.I32_rotl(by+aa+((ad^ac)&ab^ac)+643717713, cs) + ad
	af = base.I32_rotl(ab+bj+((ad^ae)&ac^ad)-373897302, br) + ae
	ag = base.I32_rotl(ac+bs+((af^ae)&ad^ae)-701558691, cq) + af
	ah = base.I32_rotl(ad+bx+((ag^af)&ae^af)+38016083, cr) + ag
	ai = base.I32_rotl(bC+ae+((ah^ag)&af^ag)-660478335, cs) + ah
	aj = base.I32_rotl(af+bq+((ah^ai)&ag^ah)-405537848, br) + ai
	ak = base.I32_rotl(ag+bw+((aj^ai)&ah^ai)+568446438, cq) + aj
	al = base.I32_rotl(ah+bB+((ak^aj)&ai^aj)-1019803690, cr) + ak
	am = base.I32_rotl(bo+ai+((al^ak)&aj^ak)-187363961, cs) + al
	an = base.I32_rotl(aj+bv+((al^am)&ak^al)+1163531501, br) + am
	ao = base.I32_rotl(ak+bA+((an^am)&al^am)-1444681467, cq) + an
	bE = base.I32_rotl(al+bm+((ao^an)&am^an)-51403784, cr) + ao
	ct = base.I32_rotl(bu+am+((bE^ao)&an^ao)+1735328473, cs) + bE
	cV = bE ^ ct
	bF = base.I32_rotl(an+bz+(ao&cV^bE)-1926607734, br) + ct
	bG = base.I32_rotl(ao+bs+(cV^bF)-378558, bk) + bF
	cu = 11
	bH = base.I32_rotl(bE+bv+(bF^ct^bG)-2022574463, cu) + bG
	bI = base.I32_rotl(by+ct+(bG^bF^bH)+1839030562, bp) + bH
	cv = 23
	bJ = base.I32_rotl(bF+bB+(bG^bH^bI)-35309556, cv) + bI
	bK = base.I32_rotl(bG+bl+(bJ^(bH^bI))-1530992060, bk) + bJ
	bL = base.I32_rotl(bH+bq+(bJ^bI^bK)+1272893353, cu) + bK
	bM = base.I32_rotl(bu+bI+(bK^bJ^bL)-155497632, bp) + bL
	bN = base.I32_rotl(bJ+bx+(bK^bL^bM)-1094730640, cv) + bM
	bO = base.I32_rotl(bK+bA+(bN^(bL^bM))+681279174, bk) + bN
	bP = base.I32_rotl(bL+bj+(bN^bM^bO)-358537222, cu) + bO
	bQ = base.I32_rotl(bo+bM+(bO^bN^bP)-722521979, bp) + bP
	bR = base.I32_rotl(bN+bt+(bO^bP^bQ)+76029189, cv) + bQ
	bS = base.I32_rotl(bO+bw+(bR^(bP^bQ))-640364487, bk) + bR
	bT = base.I32_rotl(bP+bz+(bR^bQ^bS)-421815835, cu) + bS
	bU = base.I32_rotl(bC+bQ+(bS^bR^bT)+530742520, bp) + bT
	bV = base.I32_rotl(bR+bm+(bS^bT^bU)-995338651, cv) + bU
	e = -1
	cw = 6
	bW = base.I32_rotl(bS+bj+(bV|(bT^e)^bU)-198630844, cw) + bV
	cx = 10
	bX = base.I32_rotl(bT+bu+(bW|(bU^e)^bV)+1126891415, cx) + bW
	cy = 15
	bY = base.I32_rotl(bB+bU+(bX|(bV^e)^bW)-1416354905, cy) + bX
	cz = 21
	bZ = base.I32_rotl(bV+bs+(bY|(bW^e)^bX)-57434055, cz) + bY
	b0 = base.I32_rotl(bW+bz+(bZ|(bX^e)^bY)+1700485571, cw) + bZ
	b1 = base.I32_rotl(bX+bo+(b0|(bY^e)^bZ)-1894986606, cx) + b0
	b2 = base.I32_rotl(bx+bY+(b1|(bZ^e)^b0)-1051523, cy) + b1
	b3 = base.I32_rotl(bZ+bl+(b2|(b0^e)^b1)-2054922799, cz) + b2
	b4 = base.I32_rotl(b0+bv+(b3|(b1^e)^b2)+1873313359, cw) + b3
	b5 = base.I32_rotl(b1+bC+(b4|(b2^e)^b3)-30611744, cx) + b4
	b6 = base.I32_rotl(bt+b2+(b5|(b3^e)^b4)-1560198380, cy) + b5
	b7 = base.I32_rotl(b3+bA+(b6|(b4^e)^b5)+1309151649, cz) + b6
	b8 = base.I32_rotl(b4+bq+(b7|(b5^e)^b6)-145523070, cw) + b7
	cA = base.I32_rotl(b5+by+(b8|(b6^e)^b7)-1120210379, cx) + b8
	cH = base.I32_rotl(bm+b6+(cA|(b7^e)^b8)+718787259, cy) + cA
	cW = g + cH + base.I32_rotl(b7+bw+(cH|(b8^e)^cA)-343485551, cz)
	cX = cH + L
	cY = cA + bi
	cZ = b8 + cG
	c0 = -64
	c1 = c - c0
	c2 = cU + c0
	if c2 != 0 {
		c = c1
		cU = c2
		g = cW
		L = cX
		bi = cY
		cG = cZ
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cZ
	c3 = c1
	cI = bh & 63
f:
	if cI == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+24, c3, cI)
a:
	return
b:
	cK = l0 + 24
	cL = cK + cC
	ap = 64 - cC
	if uint32(l2) < uint32(ap) {
		goto g
	}
	if ap != 0 {
		goto h
	}
i:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = cK
	cM = 64
	f = c7
	h = c6
	aq = c5
	cD = c8
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ar
	as = 4
	at = *(*int32)(unsafe.Add(a, uint32(b+as)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = at
	au = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = au
	av = 12
	aw = *(*int32)(unsafe.Add(a, uint32(b+av)))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aw
	ax = 16
	ay = *(*int32)(unsafe.Add(a, uint32(b+ax)))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ay
	az = 20
	aA = *(*int32)(unsafe.Add(a, uint32(b+az)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b+56)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b+60)))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = aK
	b9 = 7
	i = base.I32_rotl(ar+(cD+(f&(h^aq)^aq))-680876936, b9) + f
	j = base.I32_rotl(aq+at+(i&(f^h)^h)-389564586, av) + i
	ca = 17
	k = base.I32_rotl(h+au+(j&(i^f)^f)+606105819, ca) + j
	cb = 22
	l = base.I32_rotl(f+aw+(k&(i^j)^i)-1044525330, cb) + k
	n = base.I32_rotl(i+ay+(l&(j^k)^j)-176418897, b9) + l
	o = base.I32_rotl(j+aA+(n&(l^k)^k)+1200080426, av) + n
	p = base.I32_rotl(aB+k+(o&(l^n)^l)-1473231341, ca) + o
	q = base.I32_rotl(l+aC+(p&(n^o)^n)-45705983, cb) + p
	r = base.I32_rotl(n+aD+(q&(o^p)^o)+1770035416, b9) + q
	s = base.I32_rotl(o+aE+(r&(q^p)^p)-1958414417, av) + r
	t = base.I32_rotl(aF+p+(s&(q^r)^q)-42063, ca) + s
	u = base.I32_rotl(q+aG+(t&(r^s)^r)-1990404162, cb) + t
	v = base.I32_rotl(r+aH+(u&(s^t)^s)+1804603682, b9) + u
	aL = base.I32_rotl(s+aI+(v&(u^t)^t)-40341101, av) + v
	w = base.I32_rotl(aJ+t+(aL&(u^v)^u)-1502002290, ca) + aL
	x = base.I32_rotl(u+aK+(w&(v^aL)^v)+1236535329, cb) + w
	cc = 5
	y = base.I32_rotl(v+at+((x^w)&aL^w)-165796510, cc) + x
	cd = 9
	z = base.I32_rotl(aL+aB+((y^x)&w^x)-1069501632, cd) + y
	ce = 14
	A = base.I32_rotl(aG+w+((z^y)&x^y)+643717713, ce) + z
	B = base.I32_rotl(x+ar+((z^A)&y^z)-373897302, az) + A
	C = base.I32_rotl(y+aA+((B^A)&z^A)-701558691, cc) + B
	D = base.I32_rotl(z+aF+((C^B)&A^B)+38016083, cd) + C
	E = base.I32_rotl(aK+A+((D^C)&B^C)-660478335, ce) + D
	F = base.I32_rotl(B+ay+((D^E)&C^D)-405537848, az) + E
	G = base.I32_rotl(C+aE+((F^E)&D^E)+568446438, cc) + F
	H = base.I32_rotl(D+aJ+((G^F)&E^F)-1019803690, cd) + G
	I = base.I32_rotl(aw+E+((H^G)&F^G)-187363961, ce) + H
	J = base.I32_rotl(F+aD+((H^I)&G^H)+1163531501, az) + I
	K = base.I32_rotl(G+aI+((J^I)&H^I)-1444681467, cc) + J
	aM = base.I32_rotl(H+au+((K^J)&I^J)-51403784, cd) + K
	cf = base.I32_rotl(aC+I+((aM^K)&J^K)+1735328473, ce) + aM
	cN = aM ^ cf
	aN = base.I32_rotl(J+aH+(K&cN^aM)-1926607734, az) + cf
	aO = base.I32_rotl(K+aA+(cN^aN)-378558, as) + aN
	cg = 11
	aP = base.I32_rotl(aM+aD+(aN^cf^aO)-2022574463, cg) + aO
	aQ = base.I32_rotl(aG+cf+(aO^aN^aP)+1839030562, ax) + aP
	ch = 23
	aR = base.I32_rotl(aN+aJ+(aO^aP^aQ)-35309556, ch) + aQ
	aS = base.I32_rotl(aO+at+(aR^(aP^aQ))-1530992060, as) + aR
	aT = base.I32_rotl(aP+ay+(aR^aQ^aS)+1272893353, cg) + aS
	aU = base.I32_rotl(aC+aQ+(aS^aR^aT)-155497632, ax) + aT
	aV = base.I32_rotl(aR+aF+(aS^aT^aU)-1094730640, ch) + aU
	aW = base.I32_rotl(aS+aI+(aV^(aT^aU))+681279174, as) + aV
	aX = base.I32_rotl(aT+ar+(aV^aU^aW)-358537222, cg) + aW
	aY = base.I32_rotl(aw+aU+(aW^aV^aX)-722521979, ax) + aX
	aZ = base.I32_rotl(aV+aB+(aW^aX^aY)+76029189, ch) + aY
	a0 = base.I32_rotl(aW+aE+(aZ^(aX^aY))-640364487, as) + aZ
	a1 = base.I32_rotl(aX+aH+(aZ^aY^a0)-421815835, cg) + a0
	a2 = base.I32_rotl(aK+aY+(a0^aZ^a1)+530742520, ax) + a1
	a3 = base.I32_rotl(aZ+au+(a0^a1^a2)-995338651, ch) + a2
	d = -1
	ci = 6
	a4 = base.I32_rotl(a0+ar+(a3|(a1^d)^a2)-198630844, ci) + a3
	cj = 10
	a5 = base.I32_rotl(a1+aC+(a4|(a2^d)^a3)+1126891415, cj) + a4
	ck = 15
	a6 = base.I32_rotl(aJ+a2+(a5|(a3^d)^a4)-1416354905, ck) + a5
	cl = 21
	a7 = base.I32_rotl(a3+aA+(a6|(a4^d)^a5)-57434055, cl) + a6
	a8 = base.I32_rotl(a4+aH+(a7|(a5^d)^a6)+1700485571, ci) + a7
	a9 = base.I32_rotl(a5+aw+(a8|(a6^d)^a7)-1894986606, cj) + a8
	ba = base.I32_rotl(aF+a6+(a9|(a7^d)^a8)-1051523, ck) + a9
	bb = base.I32_rotl(a7+at+(ba|(a8^d)^a9)-2054922799, cl) + ba
	bc = base.I32_rotl(a8+aD+(bb|(a9^d)^ba)+1873313359, ci) + bb
	bd = base.I32_rotl(a9+aK+(bc|(ba^d)^bb)-30611744, cj) + bc
	be = base.I32_rotl(aB+ba+(bd|(bb^d)^bc)-1560198380, ck) + bd
	bf = base.I32_rotl(bb+aI+(be|(bc^d)^bd)+1309151649, cl) + be
	bg = base.I32_rotl(bc+ay+(bf|(bd^d)^be)-145523070, ci) + bf
	cm = base.I32_rotl(bd+aG+(bg|(be^d)^bf)-1120210379, cj) + bg
	cE = base.I32_rotl(au+be+(cm|(bf^d)^bg)+718787259, ck) + cm
	cO = f + cE + base.I32_rotl(bf+aE+(cE|(bg^d)^cm)-343485551, cl)
	cP = cE + h
	cQ = cm + aq
	cR = bg + cD
	cS = -64
	cT = cM + cS
	if cT != 0 {
		b = b - cS
		cM = cT
		f = cO
		h = cP
		aq = cQ
		cD = cR
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cR
	cF = l1 + ap
	bh = l2 - ap
	goto c
g:
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, cL, l1, l2)
	return
h:
	base.MemoryCopy(m, cL, l1, ap)
	goto i
d:
	c3 = cF
	cI = bh
	goto f
}
func Fn7745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, f, p, g, q, h, i, d, r, s, t int32
	var u, e, b int32
	c = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 60 {
		b = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if k != 36 {
		b = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if l != 50 {
		b = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if n != 121 {
		b = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if o != 36 {
		b = c
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if 9 < uint32((f-48)&255) {
		b = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	g = p - 48
	if 9 < uint32(g&255) {
		b = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if q != 36 {
		b = c
		goto a
	}
	h = g&255 + (f*10+32)&254
	if 27 < uint32(h-4) {
		b = c
		goto a
	}
	i = 12
	if l1 == 0 {
		e = i
		goto b
	}
	d = Fn11250(m, l1, 8439227, 4)
	a = m.M
	if d == 0 {
		e = i
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 4 {
		goto c
	}
	t = Fn11633(m, d, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	e = t
b:
	b = base.B2i32(h != e)
a:
	return b
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	e = s
	goto b
d:
	return 0
}
func Fn8168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, e, j, k, l, b, n, f, o, d, p, q, r, g, s, c int32
	var t, u, v, w, x, y, z, A, B, C, D, h int32
	_, _, _ = u, x, C
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn11639(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn8290(m, l0, f, f+o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		c = d
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		c = d
		goto c
	}
	Fn9438(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = d
c:
	switch c {
	case 0:
		h = c
		goto e
	case 1:
		goto f
	default:
	case 13:
		goto g
	}
	z = *(*int32)(unsafe.Add(a, _consts[69]))
	if z != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[70]))
	C = Fn9980(m, B, 8448050, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	h = -1
e:
	return h
d:
	e = 0
	j = Fn8290(m, l0, e, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
a:
	return 0
f:
	w = *(*int32)(unsafe.Add(a, _consts[68]))
	x = Fn9980(m, w, 8921754, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, _consts[68]))
	u = Fn9980(m, t, 8438968, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
h:
	Fn9513(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, t, d, k, l, u, g, v, w, x, y, z, e, b, j, A int32
	var B, C, n, o, p, f, h, D, q, E, F, G, H, r, I, J int32
	var K, s, c int32
	_ = u
	i = 23095016
	t = m.G0
	d = t - 16
	m.G0 = d
	k = 2
	if l0 == 0 {
		c = k
		goto a
	}
	l = 0
	if base.B2i32(l1 == l) == base.B2i32(l2 != l) {
		c = k
		goto a
	}
	u = 23095016
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[71]))
	if v == 0 {
		e = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[72]))
	if w == 0 {
		e = g
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[73]))
	if x == 0 {
		e = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[74]))
	if y == 0 {
		e = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[75]))
	e = base.B2i32(z != 0)
b:
	if e != 1 {
		goto i
	}
	if l1 == 0 {
		goto f
	}
	if l1 == 0 {
		goto j
	}
	if l2 == 0 {
		goto k
	}
	if uint32(l2) <= uint32(l1) {
		f = 1
		goto c
	}
	b = l1
l:
	j = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch A - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		n = b
		goto g
	default:
		f = j
	case 4:
		goto m
	}
c:
	h = f
d:
	if h != 0 {
		goto f
	}
	c = 1
a:
	m.G0 = d + 16
	return c
i:
	c = 10
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D != 1 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == E {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[F].(func(*base.Module, int32, int32))(m, i, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	if l1 == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if H == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	J = Fn8228(m, l0 - -64, d+8, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	if J != 0 {
		goto q
	}
	s = 3
r:
	c = s
	goto a
j:
	h = 0
	goto d
k:
	h = 0
	goto d
s:
	f = o
	goto c
g:
	o = 1
	p = n + o
	if uint32(p) < uint32(l2) {
		b = p
		goto l
	}
	goto s
m:
	if l2-b < 3 {
		goto t
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch B - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto u
	default:
		f = j
		goto c
	}
t:
	h = 0
	goto d
u:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch C - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		n = b + 2
		goto g
	default:
		f = j
		goto c
	}
e:
	return 0
n:
	c = 0
	goto a
o:
	r = Fn8258(m, l0, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	if r != 0 {
		c = r
		goto a
	}
	goto p
q:
	s = 0
	goto r
}
func Fn8291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, t, d, k, l, u, g, v, w, x, y, z, e, b, j, A int32
	var B, C, n, o, p, f, h, D, q, E, F, G, H, r, I, J int32
	var K, s, c int32
	_ = u
	i = 23095016
	t = m.G0
	d = t - 16
	m.G0 = d
	k = 2
	if l0 == 0 {
		c = k
		goto a
	}
	l = 0
	if base.B2i32(l1 == l) == base.B2i32(l2 != l) {
		c = k
		goto a
	}
	u = 23095016
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[71]))
	if v == 0 {
		e = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[72]))
	if w == 0 {
		e = g
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[73]))
	if x == 0 {
		e = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[74]))
	if y == 0 {
		e = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[75]))
	e = base.B2i32(z != 0)
b:
	if e != 1 {
		goto i
	}
	if l1 == 0 {
		goto f
	}
	if l1 == 0 {
		goto j
	}
	if l2 == 0 {
		goto k
	}
	if uint32(l2) <= uint32(l1) {
		f = 1
		goto c
	}
	b = l1
l:
	j = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch A - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		n = b
		goto g
	default:
		f = j
	case 4:
		goto m
	}
c:
	h = f
d:
	if h != 0 {
		goto f
	}
	c = 1
a:
	m.G0 = d + 16
	return c
i:
	c = 10
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D != 1 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q == E {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[F].(func(*base.Module, int32, int32))(m, i, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	if l1 == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if H == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	J = Fn8228(m, l0+56, d+8, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	if J != 0 {
		goto q
	}
	s = 3
r:
	c = s
	goto a
j:
	h = 0
	goto d
k:
	h = 0
	goto d
s:
	f = o
	goto c
g:
	o = 1
	p = n + o
	if uint32(p) < uint32(l2) {
		b = p
		goto l
	}
	goto s
m:
	if l2-b < 3 {
		goto t
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch B - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto u
	default:
		f = j
		goto c
	}
t:
	h = 0
	goto d
u:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch C - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		n = b + 2
		goto g
	default:
		f = j
		goto c
	}
e:
	return 0
n:
	c = 0
	goto a
o:
	r = Fn8258(m, l0, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	if r != 0 {
		c = r
		goto a
	}
	goto p
q:
	s = 0
	goto r
}
func Fn8361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, b, K, L, v, N, O, j, k, P, w, l, x, d, e, Q int32
	var y, R, S, z, n, A, o, f, B, C, T, D, U, V, p, q int32
	var W, E, r, F, g, h, X, G, Y, Z, H, s, I, t, i, aa int32
	var ab, ac, u, ad, ae, af, ag, ah, ai, aj, c int32
	_, _, _, _ = L, N, T, U
	J = m.G0
	b = J - 16
	m.G0 = b
	if l3 != 0 {
		goto k
	}
	T = 25632956
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto l
	}
	p = D
m:
	q = *(*int32)(unsafe.Add(a, _consts[76]))
	W = *(*int32)(unsafe.Add(a, _consts[77]))
	E = *(*int32)(unsafe.Add(a, uint32(q+(W|p)<<2)))
	if E == -1 {
		goto n
	}
	r = E + q
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if F == l1 {
		t = r
		goto f
	}
	g = r
	h = F
o:
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if X != p {
		goto c
	}
	if h == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if G != Y {
		goto c
	}
	Z = Fn27942(m, h+16, l1+16, G)
	a = m.M
	if Z == 0 {
		t = g
		goto f
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto p
	}
	s = H + q
	I = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if I != l1 {
		g = s
		h = I
		goto o
	}
	t = s
f:
	i = t
g:
	if i != 0 {
		goto q
	}
h:
	aa = Fn11584(m, l0, l1, l2, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
b:
	m.G0 = b + 16
	return c
d:
	if l2 == 2 {
		c = 1
		goto b
	}
	ad = Fn8404(m, l0-16, u, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto r
	}
	if l2 == 1 {
		goto s
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	Fn11796(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = base.B2i32(ai != 1)
	goto b
q:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	u = ac
	goto d
k:
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K != 25632956 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if C == 0 {
		goto h
	}
	u = C
	goto d
t:
	L = 25632956
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto u
	}
	j = v
v:
	k = *(*int32)(unsafe.Add(a, _consts[76]))
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	w = *(*int32)(unsafe.Add(a, uint32(k+(P|j)<<2)))
	if w == -1 {
		goto w
	}
	l = w + k
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x == l1 {
		o = l
		goto i
	}
	d = l
	e = x
x:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Q != j {
		goto e
	}
	if e == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if y != R {
		goto e
	}
	S = Fn27942(m, e+16, l1+16, y)
	a = m.M
	if S == 0 {
		o = d
		goto i
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == -1 {
		goto y
	}
	n = z + k
	A = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if A != l1 {
		d = n
		e = A
		goto x
	}
	o = n
i:
	f = o
j:
	if f == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l3))) = 25632956
	u = B
	goto d
u:
	N = Fn11765(m, l1)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = O
	goto v
w:
	f = 0
	goto j
y:
	f = 0
	goto j
l:
	U = Fn11765(m, l1)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = V
	goto m
n:
	i = 0
	goto g
p:
	i = 0
	goto g
a:
	return 0
r:
	c = 0
	goto b
s:
	af = Fn11659(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = af
	goto b
}
func Fn8457(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, c, k, e, f, l, n, o, p, q, r, s, t, u, v int32
	var b, g, w, h, x, y, z, i int32
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if e == d {
		goto c
	}
	i = d
d:
	m.G0 = c + 16
	return i & 1
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto e
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	h = w - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	if g&128 != 0 {
		goto g
	}
	Fn9438(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	Fn9438(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = y
	goto d
e:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(l)
	n = Fn27526(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
a:
	return 0
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if p == 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn27545(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn27667(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	Fn8924(m, 0, 2, 8569677, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto k
g:
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn8529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, c, d, n, o, e, p, q, r, s int32
	var t, u, f int32
	var v int64
	g = m.G0
	b = g - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	i = Fn9560(m, h, 8580241, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-32)))
	if c != 0 {
		goto d
	}
e:
	Fn11873(m, 8490889, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if o == 1 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = Fn27663(m, d, q, 0, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto h
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = Fn27530(m, d, v)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto i
	}
	f = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto b
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto f
	}
	goto e
g:
	e = 0
	Fn11869(m, e, 8915667, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	f = 2
	goto j
}
func Fn8530(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, c, e, p, q, f, r, s int32
	var t, u, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	j = Fn9560(m, i, 8533136, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(o-32)))
	if c != 0 {
		goto e
	}
f:
	Fn11873(m, 8490889, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9538(m, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if q == 1 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = Fn27571(m, e, base.I64_extend_i32_u(d), s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto i
	}
	g = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto g
	}
	goto f
h:
	f = 0
	Fn11869(m, f, 8915667, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
i:
	g = 2
	goto j
}
func Fn8559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, i, j, e, q, r, s, t, c, u, d, f, g, k, l int32
	var n, o, p int32
	var v, w int64
	b = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if b != 0 {
		goto b
	}
	h = 0
c:
	if l0 != 0 {
		goto d
	}
	i = 0
e:
	j = l0 + i
	if b != 0 {
		goto f
	}
	e = l1
g:
	if l2 != 0 {
		goto h
	}
	s = Fn9486(m, j, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	c = s
j:
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	u = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if u != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[80]))
	if d == 0 {
		goto a
	}
	if l2 != 0 {
		goto k
	}
	f = 70
l:
	if l2 != 0 {
		goto m
	}
	g = 69
n:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != k {
		goto o
	}
p:
	if k == f {
		goto a
	}
	n = d + f<<3
	w = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = w + base.I64_extend_i32_u(l1)
a:
	if b != 0 {
		goto q
	}
	o = 0
r:
	if c != 0 {
		goto s
	}
	p = 0
t:
	return c + p
b:
	h = -8
	goto c
d:
	i = h
	goto e
f:
	e = l1 + 8
	goto g
h:
	q = Fn9492(m, j, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto j
	}
i:
	return 0
k:
	f = 78
	goto l
m:
	g = 77
	goto n
o:
	l = d + g<<3
	v = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = v + 1
	goto p
q:
	o = 8
	goto r
s:
	p = o
	goto t
}
func Fn8606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, n, c, o, p, q, r, s, t int32
	var u, v, w, d, e, x int32
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if l3 != 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	n = Fn27955(m, l1)
	a = m.M
	c = n
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	d = 0
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l1 != e {
		goto h
	}
c:
	m.G0 = b + 48
	return d
d:
	if l2 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	i = Fn11843(m, b+44, 0, l1, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	g = Fn11843(m, b+44, 0, l1, b+32)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto b
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	k = Fn11843(m, b+44, 0, l1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	u = *(*int32)(unsafe.Add(a, uint32(t)+28))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto g
h:
	Fn9438(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, f, g, n, o, p, q, r, s, t, u, c, v, h, i int32
	var d, w, e, x, b, y int32
	var j, z, A, B int64
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	f = 1
	g = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p != 0 {
		b = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if t != 0 {
		b = f
		goto a
	}
	c = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+700))
	if v != 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	j = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if j == 0 {
		b = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if i != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[80]))
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w == 43 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(d)+352))
	*(*int64)(unsafe.Add(a, uint32(d)+352)) = z + j
b:
	if i == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if e == 0 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x == 43 {
		b = c
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(e)+352))
	B = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+352)) = A + B
	b = c
a:
	y = m.G0
	m.G0 = y + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn8747(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, g, o, p, h, q, f, r, s, t int32
	var u, v, w, x, y, z, i, A, B, e int32
	_ = v
	j = m.G0
	b = j - 544
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	e = 1
b:
	m.G0 = b + 544
	return e
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	h = m.T0[p].(func(*base.Module, int32, int32) int32)(m, d, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h == 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+40))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	e = h
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto e
	}
	goto d
f:
	e = 1
	goto b
a:
	return 0
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		e = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+112))
	m.T0[r].(func(*base.Module, int32))(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+856))
	u = *(*int32)(unsafe.Add(a, uint32(t)+168))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+692))
	y = *(*int32)(unsafe.Add(a, _consts[81]))
	m.T0[y].(func(*base.Module, int32))(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(704))
	e = g
	goto b
}
func Fn8785(m *base.Module, l0 int32) {
	a := m.M
	var f, o, p, b, g, h, c, i, j, q, k, r, s, t, d, l int32
	var u, n, v, w, x, e, y, z, A, B, C, D int32
	_ = z
	f = 0
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < f {
		goto c
	}
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != 0 {
		goto f
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn11516(m, B+524)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = m.G0
	m.G0 = D + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h != 0 {
		goto h
	}
	n = g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+140))
	m.T0[w].(func(*base.Module, int32, int32))(m, l0, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto e
h:
	c = 0
	i = h
	j = f
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = q + c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if r == 1 {
		goto k
	}
	d = i
l:
	l = j + 1
	if uint32(l) < uint32(d) {
		c = c + 24
		i = d
		j = l
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	n = u
	goto i
k:
	Fn11796(m, k)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+20))
		d = t
		goto l
	}
a:
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)+108))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto g
}
func Fn8841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, c, k, l, e, n, o, f, p, q, r, s, d int32
	var g, t, u, v, w, x, y, z int32
	_, _, _ = n, t, w
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+80))
	c = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if e != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if p^980444020|(q^12079) == 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = z | 256
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(e)
	n = Fn9238(m, c, 4, 0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = 4
	t = Fn12014(m, s, 6, d, b, g)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	w = Fn12014(m, v, 2147483647, 9, b, g)
	a = m.M
	goto g
}
func Fn8843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, n, o, p, q, r, s, i, b, e, f, t, j, k, c, g int32
	var l, d, u, v, w int32
	var x, y int64
	h = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < h {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+80))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	i = 0
	if l2 == i {
		c = i
		g = h
		goto d
	}
	b = l2
	e = l1
f:
	f = Fn9235(m, r, e, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if f <= 0 {
		c = b
		g = 1
		goto d
	}
	j = b - f
	if j != 0 {
		b = j
		e = e + f
		goto f
	}
	k = 0
	c = k
	g = k
d:
	l = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if l != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[80]))
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 1 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x + base.I64_extend_i32_u(l2-c)
a:
	if l3 == 0 {
		goto b
	}
	if l == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v == 1 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = y + base.I64_extend_i32_u(l2-c)
b:
	w = m.G0
	m.G0 = w + 32
	return g
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn8898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto c
	}
	Fn11404(m, 23121424, l1, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if e == 0 {
		goto d
	}
b:
	x = m.G0
	m.G0 = x + 32
	return 0
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	f = 1
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(f)
	g = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[g].(func(*base.Module, int32))(m, 25490280)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[i].(func(*base.Module, int32))(m, 25490024)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[k].(func(*base.Module, int32))(m, 25490564)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8828(m, 25633268, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn11252(m, 25633288, 4, 0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[86])) = p
	Fn8719(m, 25490368)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn8719(m, 25490328)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn8719(m, 25489748)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn8719(m, 25489792)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn8719(m, 25489836)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn8719(m, 25489880)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn11252(m, 25633336, 3, 0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9066(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, c, d, p, e, f, g, q, h, i, r, s, t, j int32
	var u, k, v, w, x, y, z, A, l, B, C int32
	_ = z
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[87]))
	if b == 0 {
		goto b
	}
	c = 71
	d = Fn27947(m, b, c)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p == c {
		goto e
	}
	e = 0
f:
	if e == 0 {
		goto g
	}
h:
	i = 0
	r = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, 1, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
i:
	z = Fn11285(m, 25636192, l0, 25633656)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[90]))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	C = m.G0
	m.G0 = C + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if t == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[90]))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	k = u - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn11795(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = Fn11253(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 775
	*(*int32)(unsafe.Add(a, _consts[90])) = x
	goto i
e:
	e = d
	goto f
g:
	f = 103
	g = Fn27947(m, b, f)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q == f {
		goto j
	}
	h = 0
k:
	if h == 0 {
		goto b
	}
	goto h
j:
	h = g
	goto k
a:
	return 0
}
func Fn9068(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, c, d, p, e, f, g, q, h, i, r, s, t, j int32
	var u, k, v, w, x, y, z, A, l, B, C int32
	_ = z
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[87]))
	if b == 0 {
		goto b
	}
	c = 67
	d = Fn27947(m, b, c)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p == c {
		goto e
	}
	e = 0
f:
	if e == 0 {
		goto g
	}
h:
	i = 0
	r = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, 2, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
i:
	z = Fn11285(m, 25636192, l0, 25633672)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[94]))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	C = m.G0
	m.G0 = C + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if t == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[94]))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	k = u - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn11795(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = Fn11253(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = 775
	*(*int32)(unsafe.Add(a, _consts[94])) = x
	goto i
e:
	e = d
	goto f
g:
	f = 99
	g = Fn27947(m, b, f)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q == f {
		goto j
	}
	h = 0
k:
	if h == 0 {
		goto b
	}
	goto h
j:
	h = g
	goto k
a:
	return 0
}
func Fn9171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, k, f, g, l, n, h, o, c, p, i, q, j, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, e, F, G int32
	_, _, _ = t, w, C
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 23125868 {
		e = d
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l2+f) < uint32(l) {
		e = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = Fn9183(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	t = Fn9240(m, c, h+16, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = Fn9229(m, v, 3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	z = y | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = A | 128
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = Fn9248(m, B, f, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	e = E
b:
	F = Fn9240(m, e, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
c:
	return -1
a:
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if i != 0 {
		goto e
	}
	j = 0
f:
	Fn9215(m, 0, j, 8, 2, 1, 17, 9215285, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = q
	goto f
}
func Fn9214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, c, d, j, e, k, b, l, n, o, f, p, q, g, h, r int32
	i = l5
	c = *(*int32)(unsafe.Add(a, _consts[95]))
	if c == 0 {
		goto c
	}
	b = Fn9460(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	if l1 != 0 {
		goto d
	}
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l3 != 0 {
		goto f
	}
	g = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
b:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d&64 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = j - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	if e != 0 {
		goto b
	}
	if d&128 != 0 {
		goto j
	}
	Fn9438(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
j:
	Fn27978(m, l2)
	a = m.M
	return
a:
	return
d:
	n = Fn9494(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = n
	goto e
f:
	p = Fn9494(m, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b
	goto i
}
func Fn9257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, e, c, f, d, g, h, i, j, k, r, s, l, t, u int32
	var v, w, n, x, y, o, p int32
	q = m.G0
	b = q - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, _consts[96]))
	if j == 0 {
		goto e
	}
	n = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	x = Fn11283(m, n, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto g
	}
	o = -1
h:
	p = o
i:
	m.G0 = b + 16
	return p
b:
	p = -1
	goto i
c:
	c = l0 + 16
	f = e
j:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(uint32(d-48) < 10)|base.B2i32(uint32(d|32-97) < 26) == 0 {
		goto k
	}
l:
	h = 1
	i = f - h
	if i != 0 {
		c = c + h
		f = i
		goto j
	}
	goto d
k:
	g = d - 43
	if 3 < uint32(g) {
		goto b
	}
	if g == 1 {
		goto b
	}
	goto l
e:
	k = Fn9462(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = k
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	l = 0
	Fn11252(m, k, s, l, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[96]))
	Fn11320(m, u, 25634944, 0)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, _consts[96]))
		n = w
		goto f
	}
a:
	return 0
g:
	o = 0
	goto h
}
func Fn9315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var I, J, K, u, c, v, g, L, w, N, O, k, l, P, Q, av int32
	var R, S, T, U, x, d, y, h, V, z, W, X, n, o, Y, Z int32
	var aw, aa, ab, ac, ad, A, e, B, i, ae, C, af, ag, p, q, ah int32
	var ai, ax, aj, ak, al, am, an, D, f, E, j, ao, F, ap, aq, r int32
	var s, ar, as, ay, at, t, az, aA, aB, aC, b, aD, au, aE, aF, G int32
	var H, aG int64
	I = 8629937
	if l1 == 0 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J == 0 {
		goto i
	}
	K = 1
	u = l0 + K
	c = I
	v = l1 - K
	g = J
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g != L {
		k = c
		l = g
		goto a
	}
	if L == 0 {
		k = c
		l = g
		goto a
	}
	if v == 0 {
		k = c
		l = g
		goto a
	}
	w = 1
	N = c + w
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O != 0 {
		u = u + w
		c = N
		v = v - w
		g = O
		goto j
	}
	k = N
	l = 0
a:
	P = k
	Q = l
k:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	R = Q - av
l:
	if R == 0 {
		t = 23126664
		goto b
	}
	S = 8629842
	if l1 == 0 {
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if T == 0 {
		goto n
	}
	U = 1
	x = l0 + U
	d = S
	y = l1 - U
	h = T
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != V {
		n = d
		o = h
		goto c
	}
	if V == 0 {
		n = d
		o = h
		goto c
	}
	if y == 0 {
		n = d
		o = h
		goto c
	}
	z = 1
	W = d + z
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if X != 0 {
		x = x + z
		d = W
		y = y - z
		h = X
		goto o
	}
	n = W
	o = 0
c:
	Y = n
	Z = o
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aa = Z - aw
q:
	if aa == 0 {
		t = 23126700
		goto b
	}
	ab = 8417021
	if l1 == 0 {
		goto r
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ac == 0 {
		goto s
	}
	ad = 1
	A = l0 + ad
	e = ab
	B = l1 - ad
	i = ac
t:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i != ae {
		p = e
		q = i
		goto d
	}
	if ae == 0 {
		p = e
		q = i
		goto d
	}
	if B == 0 {
		p = e
		q = i
		goto d
	}
	C = 1
	af = e + C
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ag != 0 {
		A = A + C
		e = af
		B = B - C
		i = ag
		goto t
	}
	p = af
	q = 0
d:
	ah = p
	ai = q
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aj = ai - ax
v:
	if aj == 0 {
		t = 23126736
		goto b
	}
	ak = 0
	al = 8766295
	if l1 == ak {
		goto w
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if am == 0 {
		goto x
	}
	an = 1
	D = l0 + an
	f = al
	E = l1 - an
	j = am
y:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if j != ao {
		r = f
		s = j
		goto e
	}
	if ao == 0 {
		r = f
		s = j
		goto e
	}
	if E == 0 {
		r = f
		s = j
		goto e
	}
	F = 1
	ap = f + F
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aq != 0 {
		D = D + F
		f = ap
		E = E - F
		j = aq
		goto y
	}
	r = ap
	s = 0
e:
	ar = r
	as = s
z:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	at = as - ay
A:
	if at != 0 {
		G = ak
		goto g
	}
	t = 23126772
b:
	if l4 != 0 {
		goto B
	}
	aB = Fn9460(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	b = aB
C:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aD)
	aG = int64(*(*int32)(unsafe.Add(a, _consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	au = Fn9228(m, t, b, l4, 9225977)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto f
	}
	if au != 0 {
		G = au
		goto g
	}
	if l4 != 0 {
		goto D
	}
	Fn9438(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto f
	}
E:
	G = 0
g:
	return G
h:
	R = 0
	goto l
i:
	P = I
	Q = 0
	goto k
m:
	aa = 0
	goto q
n:
	Y = S
	Z = 0
	goto p
r:
	aj = 0
	goto v
s:
	ah = ab
	ai = 0
	goto u
w:
	at = 0
	goto A
x:
	ar = al
	as = 0
	goto z
B:
	az = Fn9436(m, 32)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		b = az
		goto C
	}
f:
	return 0
D:
	Fn27978(m, b)
	a = m.M
	goto E
}
func Fn9316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, u, v, G, H, n, o, I, w, p, x, i, j, J, y, K int32
	var L, z, q, A, r, k, l, B, N, s, O, C, D, P, E, F int32
	var b, t, f, Q, R, S, T, U, V, W, X, g, Y, Z, aa, ab int32
	var ac, c, h, ad, d int32
	var ae int64
	_ = G
	e = 0
	u = *(*int32)(unsafe.Add(a, _consts[99]))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == e {
		goto i
	}
	n = v
j:
	o = *(*int32)(unsafe.Add(a, uint32(u)+16))
	I = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(o+(I|n)<<2)))
	if w == -1 {
		goto k
	}
	p = w + o
	x = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if x == l0 {
		r = p
		goto d
	}
	i = p
	j = x
l:
	J = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if J != n {
		goto c
	}
	if j == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != K {
		goto c
	}
	L = Fn27942(m, j+16, l0+16, y)
	a = m.M
	if L == 0 {
		r = i
		goto d
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z == -1 {
		goto m
	}
	q = z + o
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if A != l0 {
		i = q
		j = A
		goto l
	}
	r = q
d:
	k = r
e:
	if k != 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F&-2 != 4 {
		d = e
		goto b
	}
	b = l0 + 16
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if F == 4 {
		goto o
	}
	g = 0
	if t|32 != 102 {
		c = g
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Y|32 != 97 {
		c = g
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Z|32 != 108 {
		c = g
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aa|32 != 115 {
		c = g
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ab|32 != 101 {
		c = g
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[100]))
	c = ac
a:
	h = c
f:
	if h == 0 {
		d = e
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l1))) = ae
	d = 1
b:
	return d
i:
	G = Fn11765(m, l0)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = H
	goto j
k:
	k = 0
	goto e
m:
	k = 0
	goto e
n:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	B = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if B&5 != 1 {
		d = e
		goto b
	}
	if B&2 != 0 {
		goto p
	}
q:
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	D = 1
	if l2 == 0 {
		d = D
		goto b
	}
	if C&65280 == 0 {
		d = D
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = P + E
	return E
p:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if N&16 != 0 {
		d = e
		goto b
	}
	goto q
o:
	f = 0
	switch t - 78 {
	case 0, 32:
		goto r
	default:
		c = f
		goto a
	case 6, 38:
	}
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if U|32 != 114 {
		c = f
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if V|32 != 117 {
		c = f
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if W|32 != 101 {
		c = f
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[102]))
	h = X
	goto f
r:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Q|32 != 117 {
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if R|32 != 108 {
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if S|32 == 108 {
		T = *(*int32)(unsafe.Add(a, _consts[103]))
		h = T
		goto f
	}
h:
	if t != 84 {
		c = f
		goto a
	}
	goto g
	goto g
}
func Fn9417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, d, e, c, y, f, g, z, A, B, h, C, D, i, E int32
	var F, j, G, H, k, l, n, b, I, o, p, J, K, L, q, N int32
	var O, r, s, t, P, Q, R, S, T, U, V, W, u, v, X, Y int32
	var Z, aa int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if d != 0 {
		goto f
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G & -33554433
	Fn9416(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if k != 0 {
		goto h
	}
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X | 33554432
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if Y != 0 {
		goto j
	}
c:
	aa = m.G0
	m.G0 = aa + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = e
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+25))))
	if y == 1 {
		goto l
	}
m:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+26))))
	if B == 1 {
		goto n
	}
o:
	i = c + 27
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	F = E & 15
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(F)
	j = c + 28
	if uint32(j) < uint32(e+d*28) {
		c = j
		goto k
	}
	goto g
l:
	f = 4
	g = c + f
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(g))) = (z - A) >> (uint(f) % 32)
	goto m
n:
	h = c + 8
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(h))) = (C - D) >> 4
	goto o
b:
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = l + k*28
	b = l
p:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+25))))
	if I == 1 {
		goto q
	}
r:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+26))))
	if L == 1 {
		goto s
	}
t:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	switch r - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		goto u
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto a
	default:
	}
	s = r - 180
	if 16 < uint32(s) {
		goto a
	}
	if int32(1)<<(uint(s)%32)&82433 == 0 {
		goto a
	}
u:
	t = b + 27
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if P&2 == 0 {
		goto a
	}
	if uint32(n) <= uint32(b+28) {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b+52))))
	switch Q - 43 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
a:
	Fn11170(m, b)
	a = m.M
	v = b + 28
	if uint32(v) < uint32(n) {
		b = v
		goto p
	}
	goto i
q:
	o = 4
	p = b + o
	J = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J + K<<(uint(o)%32)
	goto r
s:
	q = b + 8
	N = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N + O<<4
	goto t
d:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	goto a
w:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+53))))
	if U != 2 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+32)))
	W = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if V != W {
		goto a
	}
	u = 34
	goto d
v:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b+53))))
	if R != 2 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+32)))
	T = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if S != T {
		goto a
	}
	u = 18
	goto d
j:
	Fn11618(m, l0, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn9482(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, h, i, j, k, c, l, d, n, o, p int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[104]))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0&-2097152)))
	if b == j {
		goto e
	}
	Fn9435(m, 8903246)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G0
	m.G0 = p + 32
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+212))
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
f:
	Fn9435(m, 9238065)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k - 48
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l0 == c {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l ^ (l0 + 44 ^ (int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(d)%32)) ^ base.I32_rotr(c, d)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	goto b
}
func Fn9539(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, c, f, j, g, d, k, h, e, l int32
	var n int64
	i = m.G0
	b = i - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	f = c & 2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if j == 1 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	if f != 0 {
		e = 8476942
		goto a
	}
	if c&1 != 0 {
		e = 8874930
		goto a
	}
	if c&268435456 != 0 {
		goto e
	}
	h = 8513853
f:
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn11863(m, l0, 9240387, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
g:
	m.G0 = b + 32
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	if f != 0 {
		d = 8476942
		goto c
	}
	if c&1 != 0 {
		d = 8874930
		goto c
	}
	if c&268435456 != 0 {
		goto h
	}
	g = 8513853
i:
	d = g
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11863(m, l0, 9033340, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto g
h:
	g = 8690490
	goto i
b:
	return
e:
	h = 8690490
	goto f
}
func Fn9650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, c, i, j, k, d, b, l, e, f, n, o, p, q, r, s int32
	var g, t int32
	_, _ = i, p
	h = m.G0
	c = h - 16
	m.G0 = c
	i = 25636348
	j = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	k = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, _consts[105])) = l0
	if k&64 != 0 {
		goto c
	}
	d = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	b = Fn9485(m, l3&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	e = b + 16
	if l3 != 0 {
		goto e
	}
f:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e+l3))) = uint8(f)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, b, c, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[105])) = j
	m.G0 = c + 16
	return
c:
	d = 6
	goto d
a:
	return
e:
	base.MemoryCopy(m, e, l2, l3)
	goto f
}
func Fn9668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var j, d, g, e, h, i, f, c, k, b, l, n int32
	j = l0
	d = *(*int32)(unsafe.Add(a, _consts[106]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 48 <= uint32(g-e) {
		goto a
	}
	h = 64
	i = g - d
	if uint32(i) <= uint32(h) {
		goto b
	}
	f = i
c:
	c = Fn9485(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[106])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + f
	*(*int32)(unsafe.Add(a, uint32(c))) = c - -64
	b = c + 16
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	return b
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 48
	b = e
	goto e
b:
	f = h
	goto c
d:
	return 0
}
func Fn9702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, n, b, o, c, p, d, q, r, s, e, k, t, u, v, f int32
	var w, g, x, h, y, z, A, i, l, B, C int32
	_, _ = q, y
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(j != 256)&base.B2i32(j != 64) == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(p) {
		e = c
		k = b
		goto d
	}
	d = c
e:
	q = Fn11736(m, l0, d, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = d
	k = s
d:
	t = 40
	*(*uint8)(unsafe.Add(a, uint32(e+k+15))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	Fn9688(m, l0, l1, 0, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = w + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(x) {
		i = g
		l = f
		goto g
	}
	h = g
h:
	y = Fn11736(m, l0, h, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = h
	l = A
g:
	B = 41
	*(*uint8)(unsafe.Add(a, uint32(i+l+15))) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	return
b:
	Fn9699(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
c:
	d = 1
	goto e
f:
	h = 1
	goto h
}
func Fn9742(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, d, k, e, l, n, o, b, p, q, r, f, s int32
	var g, t, u int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if k&1 == 0 {
		goto c
	}
	e = 0
	Fn11869(m, e, 8434197, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
d:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+27)))
	if o&2 == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = u
		goto a
	}
	b = Fn10019(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	Fn11869(m, 0, 8403319, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&64 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto e
	}
	Fn9438(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
e:
	Fn27978(m, b)
	a = m.M
	goto a
}
func Fn9821(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, d, l, n, o, c, e, p, f, q, b, r, g int32
	var s, t, u, v int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	Fn11595(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	switch k - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if b == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t&-1008 != 0 {
		goto c
	}
	Fn11207(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = m.G0
	m.G0 = v + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto h
	}
	Fn9438(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	d = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	if l&128 == 0 {
		goto i
	}
j:
	Fn11612(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
i:
	Fn11617(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto j
h:
	Fn27978(m, c)
	a = m.M
	goto b
g:
	Fn11591(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, d, v, w, e, x, y, z, A, c, B, C, D, E, F int32
	var G, H, I, J, K, f, g, h, L, o, i, j, k, p, q, r int32
	var l, s, n, b int32
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t != 8 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u != 8 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+96))
	if w == y {
		goto d
	}
b:
	z = Fn11582(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	return z
d:
	c = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+54)))
	if B&128 == 0 {
		b = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	if C&128 == 0 {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+204))
	E = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if D != E {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+208))
	G = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if F != G {
		b = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if H != I {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+60))
	K = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if J != K {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+56))
	g = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if f != g {
		goto f
	}
g:
	b = 0
a:
	return b
e:
	return 0
f:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != L {
		b = c
		goto a
	}
	o = 16
	i = 0
	if h == i {
		n = i
		goto c
	}
	j = f + o
	k = g + o
	p = h
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if q == r {
		goto i
	}
	n = q - r
c:
	if n != 0 {
		b = c
		goto a
	}
	goto g
i:
	l = 1
	s = p - l
	if s != 0 {
		j = j + l
		k = k + l
		p = s
		goto h
	}
	n = i
	goto c
}
func Fn9999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, f, g, c, j, k, l, d, e, n, o, h, p int32
	var q, r int64
	i = m.G0
	b = i - 16
	m.G0 = b
	f = l1
d:
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g != 0 {
		f = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch j - 5 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d&2 != 0 {
		goto g
	}
	if d&1 != 0 {
		goto h
	}
	if d&268435456 != 0 {
		goto i
	}
	e = 8514335
a:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if d&268435456 != 0 {
		goto j
	}
	h = 8939348
k:
	Fn11865(m, 1, h, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 16
	return 0
f:
	q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if q^8028075836850796613|(r^110) == 0 {
		goto c
	}
	goto b
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if k^1869771333|(l^114) != 0 {
		goto b
	}
	goto c
g:
	e = 8477524
	goto a
h:
	e = 8875169
	goto a
i:
	e = 8692568
	goto a
j:
	h = 9036014
	goto k
l:
	return 0
}
func Fn10051(m *base.Module, l0 int32) {
	a := m.M
	var p, q, i, A, b, e, r, d, j, s, B, t, k, u, f, g int32
	var C, v, D, E, w, l, x, n, c, o, F, G, H, I, J, h int32
	var y, z int32
	var K, L int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+60))
	if q != 0 {
		goto e
	}
f:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	A = *(*int32)(unsafe.Add(a, uint32(p)+80))
	b = l0 + 48
	e = A
	r = q << 2
g:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j+(s|B)<<2)))
	if t == -1 {
		goto h
	}
	k = t + j
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == d {
		n = k
		goto b
	}
	f = k
	g = u
i:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if C != s {
		goto a
	}
	if g == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != D {
		goto a
	}
	E = Fn27942(m, g+16, d+16, v)
	a = m.M
	if E == 0 {
		n = f
		goto b
	}
a:
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w == -1 {
		goto j
	}
	l = w + j
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x != d {
		f = l
		g = x
		goto i
	}
	n = l
b:
	c = n
c:
	if c != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = Fn11284(m, i, H, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto l
	}
	h = I
d:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	y = 4
	z = r - y
	if z != 0 {
		b = b + 16
		e = e + y
		r = z
		goto g
	}
	goto f
h:
	c = 0
	goto c
j:
	c = 0
	goto c
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 12 {
		L = *(*int64)(unsafe.Add(a, uint32(c)+4))
		*(*int64)(unsafe.Add(a, uint32(b+4))) = L
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		h = c
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(o)))
	G = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	h = c
	goto d
l:
	return
}
func Fn10064(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, g, h, c, d, s, t, e, u, v, i, j, k, f, l int32
	var n, o, w, x, y, z, p, q, A int32
	r = m.G0
	b = r - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[105]))
	if g == 0 {
		goto b
	}
	f = g
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l&4096 == 0 {
		goto d
	}
	o = 9229839
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if f == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = 9292666
	q = z + 16
g:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(b+16))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn11869(m, 0, 8559256, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	m.G0 = b + 32
	return
b:
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	if h == 0 {
		goto a
	}
	c = h
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if s == 8 {
		goto j
	}
	if d != 0 {
		j = d
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if i != 0 {
		c = i
		goto i
	}
a:
	j = 0
k:
	k = j
n:
	f = k
	goto c
j:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = t
	goto n
l:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if u != 1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != 0 {
		goto a
	}
	goto m
d:
	if l&128 != 0 {
		goto o
	}
	n = 9229852
p:
	o = n
	goto e
o:
	n = 8401855
	goto p
f:
	p = 8816116
	q = 9355702
	goto g
h:
	return
}
func Fn10251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, f, g, j, k, l, h, n, o, p, q, r int32
	var s, t, u, v, d, e float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + i
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= k {
		goto c
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	return l1 + 28
a:
	q = Fn10250(m, l0, l1, c, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	return q
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 2
	return l1 + 28
b:
	if base.F64_gt(e, d) != 0 {
		goto f
	}
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 5 {
		goto i
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(b)))
	d = u
	e = v
	goto b
d:
	if f == 5 {
		goto h
	}
	goto a
e:
	if g != 5 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(j)
	e = s
	goto b
i:
	if h != 4 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	d = t
	e = base.F64_convert_i32_s(n)
	goto b
g:
	return 0
}
func Fn10254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, c, f, g, j, k, l, h, n, o, p, q, r int32
	var s, t, u, v, d, e float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= k {
		goto c
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	return l1 + 28
a:
	q = Fn10250(m, l0, l1, c, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	return q
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 2
	return l1 + 28
b:
	if base.F64_gt(e, d) != 0 {
		goto f
	}
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 5 {
		goto i
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(b)))
	d = u
	e = v
	goto b
d:
	if f == 5 {
		goto h
	}
	goto a
e:
	if g != 5 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(j)
	e = s
	goto b
i:
	if h != 4 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	d = t
	e = base.F64_convert_i32_s(n)
	goto b
g:
	return 0
}
func Fn10262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, f, g, j, k, l, h, n, o, p, q, r int32
	var s, t, u, v, d, e float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + i
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l < k {
		goto c
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	return l1 + 28
a:
	q = Fn10261(m, l0, l1, c, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	return q
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 2
	return l1 + 28
b:
	if base.F64_ge(e, d) != 0 {
		goto f
	}
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 5 {
		goto i
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(b)))
	d = u
	e = v
	goto b
d:
	if f == 5 {
		goto h
	}
	goto a
e:
	if g != 5 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(j)
	e = s
	goto b
i:
	if h != 4 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	d = t
	e = base.F64_convert_i32_s(n)
	goto b
g:
	return 0
}
func Fn10265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, c, f, g, j, k, l, h, n, o, p, q, r int32
	var s, t, u, v, d, e float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l < k {
		goto c
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	return l1 + 28
a:
	q = Fn10261(m, l0, l1, c, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	return q
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 2
	return l1 + 28
b:
	if base.F64_ge(e, d) != 0 {
		goto f
	}
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 5 {
		goto i
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(b)))
	d = u
	e = v
	goto b
d:
	if f == 5 {
		goto h
	}
	goto a
e:
	if g != 5 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(j)
	e = s
	goto b
i:
	if h != 4 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	d = t
	e = base.F64_convert_i32_s(n)
	goto b
g:
	return 0
}
func Fn10562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, c, o, p, d, q, b, f, g, r, s, t, u, v int32
	var h, w, x, e, y, i, z, j, A, B, C, D int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 6 {
		goto e
	}
	d = Fn11641(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	b = d
	f = d
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, g, f, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if u&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if y == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = m.G0
	m.G0 = D + 32
	return C + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	b = 0
	f = p
	goto f
a:
	return 0
}
func Fn10608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, g, o, p, q, h, r, d, s, i, t, b, u int32
	var e, f, v, j, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 12 {
		goto d
	}
	g = c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10605(m, g, l0+o, 8, l1, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if r == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u != 12 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if j&65280 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
c:
	Fn11795(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y + 28
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = n
	goto e
a:
	return 0
}
func Fn10629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, g, o, p, q, h, r, d, s, i, t, b, u int32
	var e, f, v, j, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 12 {
		goto d
	}
	g = c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10626(m, g, l0+o, 8, l1, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if r == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u != 12 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if j&65280 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
c:
	Fn11795(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y + 28
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = n
	goto e
a:
	return 0
}
func Fn10709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, g, o, p, q, h, r, d, s, i, t, b, u int32
	var e, f, v, j, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 12 {
		goto d
	}
	g = c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10707(m, g, l0+o, 8, l1, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if r == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u != 12 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if j&65280 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
c:
	Fn11795(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y + 28
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = n
	goto e
a:
	return 0
}
func Fn11396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, b, j, k, c, l, d, e, n, o, f, p, g int32
	_ = l
	h = l1
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, _consts[108])) = b + 8
	if 3 <= uint32(l2) {
		goto b
	}
	k = Fn27955(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[110])) = l2
	*(*int64)(unsafe.Add(a, _consts[111])) = 4294967296
	c = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = c
	l = 25640184
	*(*int32)(unsafe.Add(a, _consts[113])) = c
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = 4
	*(*int32)(unsafe.Add(a, _consts[116])) = l0
	d = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = d
	*(*int32)(unsafe.Add(a, _consts[118])) = l0 + k
	*(*int32)(unsafe.Add(a, _consts[119])) = l0
	e = d
c:
	if e != -1 {
		goto d
	}
	g = -1
e:
	m.G0 = b + 16
	return g
b:
	Fn11863(m, 2, 8852952, 0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = -1
		goto c
	}
a:
	return 0
d:
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(h)
	n = Fn11389(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto f
	}
	f = 0
g:
	Fn11397(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = f
	goto e
f:
	f = -1
	goto g
}
func Fn11439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, j, k, e, l, n, o, b, p, q, r, f, s, t, u int32
	var c, v, w, g, x, h int32
	var y, z int64
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if i == 0 {
		goto a
	}
	d = 25637248
	j = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[65])) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if k != 0 {
		goto b
	}
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if r != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	x = *(*int32)(unsafe.Add(a, _consts[65]))
	h = (x - g) >> 4
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 48
	h = 1
	goto f
b:
	e = *(*int32)(unsafe.Add(a, _consts[65]))
	l = *(*int32)(unsafe.Add(a, _consts[66]))
	if e == l {
		goto g
	}
	b = e
h:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	q = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = q + 16
	goto c
g:
	Fn11217(m, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[65]))
		b = o
		goto h
	}
i:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, _consts[65]))
	s = *(*int32)(unsafe.Add(a, _consts[66]))
	if f == s {
		goto j
	}
	c = f
k:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	w = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = w + 16
	goto e
j:
	Fn11217(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[65]))
	c = u
	goto k
}
func Fn11453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, n, o, h, i, p, e, f, j, q, k, r, s, g int32
	var t, u, v, w, x, y, z, A, d int32
	l = m.G0
	b = l - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if n == 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[120]))
	i = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if i == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+288))
	e = p
	f = i - 1
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	q = base.B2i32(j == h)
	if j == h {
		goto h
	}
	if f != 0 {
		e = e + 4
		f = f - 1
		goto g
	}
h:
	k = q
i:
	if k == 0 {
		d = -1
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	if r == 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if s == 0 {
		goto l
	}
m:
	g = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if t&64 != 0 {
		d = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if u != 0 {
		goto n
	}
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn11863(m, 8192, 9226884, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[47]))
	if y == 0 {
		d = g
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Fn10003(m, 8835954, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return d
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if o == 0 {
		goto b
	}
	goto e
f:
	k = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = 8505
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = 8506
	goto m
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	if v != 0 {
		d = g
		goto a
	}
	goto o
c:
	return 0
}
func Fn11512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, b, h, e, i, d, j, k, l, n, o, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	b = Fn9436(m, l1&-8+24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 644245094401
	e = b + 16
	if l1 != 0 {
		goto c
	}
d:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+e))) = uint8(i)
	d = Fn27977(m, 20)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = 657129996289
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	j = Fn11285(m, 25636484, b, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	Fn27978(m, b)
	a = m.M
b:
	m.G0 = c + 16
	return l
a:
	return 0
c:
	base.MemoryCopy(m, e, l0, l1)
	goto d
}
func Fn11517(m *base.Module, l0 int32) {
	a := m.M
	var f, g, q, h, i, j, k, c, l, r, s, t, u, b, d, n int32
	var e, o, v, p, w int32
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(g)
	q = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	h = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[124]))
	if i == f {
		goto a
	}
	j = h
	k = g
	c = i
b:
	l = j + 11
	if k&255 != 0 {
		goto c
	}
	t = Fn9485(m, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	b = t
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d != 0 {
		goto f
	}
	n = l0
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v + 1
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
		j = e
		k = w
		c = p
		goto b
	}
a:
	return
c:
	r = Fn9436(m, l)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = r
		goto e
	}
d:
	return
f:
	n = d
	goto g
h:
	o = 8
	base.MemoryCopy(m, b+o, c+o, e)
	goto i
}
func Fn11614(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, e, d, g, h, f, n, i, o, b, j, p, k, q int32
	var r int64
	l = m.G0
	c = l - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&4194304 != 0 {
		goto c
	}
	if e&16777216 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&64 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	k = p - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	if j&128 != 0 {
		goto d
	}
	Fn9438(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto e
	}
f:
	if e&1048576 != 0 {
		goto a
	}
	if l1 != 0 {
		goto g
	}
	Fn9438(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
e:
	h = d + 4
	f = h
h:
	r = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	Fn11614(m, c+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	i = f + 8
	if uint32(i) < uint32(h+g<<3) {
		f = i
		goto h
	}
	goto f
b:
	return
g:
	Fn27978(m, d)
	a = m.M
	goto a
d:
	Fn27978(m, b)
	a = m.M
	goto a
}
func Fn11682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, u, c, v, w, x, y, d, e, f, z, n, g, h, i, o int32
	var p, q, j, r, k, s, t, A, B, C, D, b int32
	var E, F float64
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != u {
		b = 0
		goto a
	}
	c = 1
	switch l - c {
	case 0, 1, 2:
		b = c
		goto a
	case 3:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	default:
	}
	b = 0
a:
	return b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(C == D)
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == t {
		b = c
		goto a
	}
	A = Fn11340(m, s, t, 8577, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto i
	}
	return base.B2i32(A == 0)
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == e {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != z {
		b = 0
		goto a
	}
	n = 16
	g = 0
	if f == g {
		k = g
		goto b
	}
	h = d + n
	i = e + n
	o = f
j:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p == q {
		goto k
	}
	k = p - q
b:
	return base.B2i32(k == 0)
d:
	E = *(*float64)(unsafe.Add(a, uint32(l0)))
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	return base.F64_eq(E, F)
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(x == y)
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(v == w)
k:
	j = 1
	r = o - j
	if r != 0 {
		h = h + j
		i = i + j
		o = r
		goto j
	}
	k = g
	goto b
i:
	return 0
}
func Fn11835(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, s, t, b, u, k, v, l, w, x, n, y, o, c, z, A int32
	var B, C, d, g, D, h, E, p, F, i, j, q, r int32
	var e int64
	f = *(*int32)(unsafe.Add(a, _consts[125]))
	s = *(*int32)(unsafe.Add(a, uint32(f)+24))
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = Fn9485(m, (s-int32(uint32(t^-1)>>30)&1)<<4+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	k = b + 48
	Fn11593(m, k, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	Fn11252(m, b, l, 1104, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11320(m, b, l0-48, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n != 0 {
		goto d
	}
e:
	return k
a:
	return 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = n * 24
	c = y
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if z != 0 {
		goto g
	}
h:
	q = 24
	r = o - q
	if r != 0 {
		o = r
		c = c + q
		goto f
	}
	goto e
g:
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Fn11809(m, A<<3, b|1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if C == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 10 {
		goto i
	}
	if g != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if p&65280 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	i = F
	j = h
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = i + 1
b:
	goto h
i:
	i = g
	j = d
	goto c
j:
	i = g
	j = d
	goto c
}
func Fn11870(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, e, n, o, J, p, q, K, L, N, r, b, O, P, f, g int32
	var Q, s, h, i, j, t, u, v, k, w, l, x, R, y, z, S int32
	var A, B, T, U, V, C, c, W, D, E, X, F, G, Y, Z, aa int32
	var H, d, ab int32
	I = m.G0
	e = I - 48
	m.G0 = e
	switch l2 - 3 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D == 10 {
		goto j
	}
	F = l1
	G = D
k:
	switch G&255 - 2 {
	case 0, 1, 16:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8, 9, 13, 15:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 14:
		goto w
	case 17:
		goto x
	default:
		H = 8710061
	}
y:
	d = H
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	Fn11871(m, 9033848, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
e:
	m.G0 = e + 48
	return
i:
	P = *(*int32)(unsafe.Add(a, _consts[49]))
	f = *(*int32)(unsafe.Add(a, uint32(P)+120))
	if f != l0 {
		goto z
	}
A:
	x = 0
	Fn11869(m, x, 8508018, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	goto e
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n == 10 {
		goto B
	}
	p = l1
	q = n
C:
	switch q&255 - 2 {
	case 0, 1, 16:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8, 9, 13, 15:
		goto K
	case 10:
		goto L
	case 11:
		goto M
	case 12:
		goto N
	case 14:
		goto O
	case 17:
		goto P
	default:
		r = 8710061
	}
Q:
	b = r
b:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	Fn11871(m, 8391326, e+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	goto e
D:
	r = 8704188
	goto Q
K:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b = 8493834
	goto b
O:
	b = 8894789
	goto b
N:
	b = 8890053
	goto b
H:
	b = 8414624
	goto b
M:
	b = 8837936
	goto b
L:
	b = 8838188
	goto b
J:
	b = 8868385
	goto b
G:
	b = 8757634
	goto b
F:
	b = 8493975
	goto b
E:
	b = 8459706
	goto b
I:
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b = N + 16
	goto b
B:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = J
	goto C
d:
	return
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 10 {
		goto R
	}
	A = l1
	B = y
S:
	switch B&255 - 2 {
	case 0, 1, 16:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8, 9, 13, 15:
		goto aa
	case 10:
		goto ab
	case 11:
		goto ac
	case 12:
		goto ad
	case 14:
		goto ae
	case 17:
		goto af
	default:
		C = 8710061
	}
ag:
	c = C
c:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	Fn11871(m, 9033810, e+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	goto e
z:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != Q {
		goto f
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto g
	}
	i = l0 + s
	j = f + s
	t = g
ah:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto ai
	}
	l = u - v
g:
	if l != 0 {
		goto f
	}
	goto A
ai:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto ah
	}
	l = h
	goto g
T:
	C = 8704188
	goto ag
aa:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	c = 8493834
	goto c
ae:
	c = 8894789
	goto c
ad:
	c = 8890053
	goto c
X:
	c = 8414624
	goto c
ac:
	c = 8837936
	goto c
ab:
	c = 8838188
	goto c
Z:
	c = 8868385
	goto c
W:
	c = 8757634
	goto c
V:
	c = 8493975
	goto c
U:
	c = 8459706
	goto c
Y:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c = V + 16
	goto c
R:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	B = S
	goto S
l:
	H = 8704188
	goto y
s:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d = 8493834
	goto a
w:
	d = 8894789
	goto a
v:
	d = 8890053
	goto a
p:
	d = 8414624
	goto a
u:
	d = 8837936
	goto a
t:
	d = 8838188
	goto a
r:
	d = 8868385
	goto a
o:
	d = 8757634
	goto a
n:
	d = 8493975
	goto a
m:
	d = 8459706
	goto a
q:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d = aa + 16
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	F = E + 8
	G = X
	goto k
}
func Fn11899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, h, u, b, c, d, i, v, w, j, k, e, x, y int32
	var z, A, l, f, B, n, o, p, q, r, C int32
	_ = v
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[126]))
	if g != 0 {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, _consts[127]))
	c = l1
	d = l0
h:
	i = *(*int32)(unsafe.Add(a, _consts[128]))
	if i != 0 {
		goto i
	}
j:
	j = 16384
	if uint32(j) <= uint32(c) {
		goto k
	}
	k = c
l:
	e = Fn27911(m, d, 1, k, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	if 0 <= e {
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, _consts[129])) = 255
	Fn8945(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = d
o:
	q = p - l0
p:
	r = q
q:
	C = m.G0
	m.G0 = C + 32
	return r
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = 0
	goto q
f:
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h != -1 {
		q = h
		goto p
	}
	goto g
a:
	return 0
i:
	v = m.T0[i].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto j
b:
	n = d + e
	o = c - e
	if o != 0 {
		c = o
		d = n
		goto h
	}
	p = n
	goto o
k:
	k = j
	goto l
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y < 0 {
		goto r
	}
	A = Fn27882(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if A == 0 {
		f = l
		goto c
	}
	Fn27883(m, b)
	a = m.M
	f = l
c:
	if int32(uint32(f)>>5)&1 != 0 {
		goto n
	}
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	f = z
	goto c
}
func Fn12112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, g, h, i, j, k, l, n, o, c, d, p, e, f, q, r int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l5 == 0 {
		goto d
	}
	if l0 == b {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = Fn27948(m, i, j)
	a = m.M
	if k != 0 {
		goto a
	}
b:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != n {
		goto a
	}
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(o)
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto e
	}
	if c == l2 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = r + 1
c:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(s)
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == h {
		goto b
	}
	goto a
e:
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	if l4 != d {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if p == 1 {
		goto c
	}
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e == 2 {
		goto g
	}
	f = e
h:
	if f != 1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if q == 1 {
		goto c
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	f = l4
	goto h
}
func Fn12124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, n, g, h, i, j, o, p, b, q, c, e, k, r int32
	var d int64
	f = l1
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto b
	}
	g = -2
	if l0 == 0 {
		e = g
		goto a
	}
	if 1 < uint32(f) {
		e = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto c
	}
	j = h
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o == 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, p, 64116, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 10
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+3148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	e = c
a:
	k = e
i:
	r = m.G0
	m.G0 = r + 32
	return k
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = 8755
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	j = i
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 8756
	goto f
g:
	return 0
h:
	k = -3
	goto i
}
func Fn12133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, b, h, i, j, k, l, e, n, o, p, q, r, s, f int32
	var d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	if l1 == -1 {
		d = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		d = c
		goto b
	}
	if l2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	l = *(*int32)(unsafe.Add(a, _consts[130]))
	e = m.T0[l].(func(*base.Module, int32) int32)(m, l1+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(q+l1))) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = s
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	d = b
b:
	return d
a:
	return 0
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1))))
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4
		f = l0
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
d:
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[o].(func(*base.Module, int32))(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
e:
	base.MemoryCopy(m, e, l0, l1)
	goto f
}
func Fn12176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, b, d, g, h, i, j, k, l, n, o, p, e, q, c int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l4 != 0 {
		goto c
	}
b:
	d = -1
	if l2 == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = d
a:
	m.G0 = b + 16
	return c
c:
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = Fn27811(m, i, b+4, b+12, b, b+8)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = k - l
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n - o
	if j != -1 {
		c = 0
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[131]))
	e = p - 1
	if 27 < uint32(e) {
		c = -1
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[132])))
	c = q
	goto a
}
func Fn12318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, n, o, f, p, q, g, c, h, r, i, j, k, s, t int32
	var u, l, v, e int32
	d = 0
	if l1 < d {
		e = d
		goto b
	}
	b = Fn12356(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		e = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if o != 0 {
		goto d
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2 & c
	h = int32(uint32(l2) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h & c
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = int32(uint32(l2)>>7) & c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = int32(uint32(l2)>>4) & c
	r = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = r&8087648 | l2&133921791
	i = 8
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h&6 | int32(uint32(l2)>>24)&i
	j = l2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = int32(uint32(j)>>12) & c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = int32(uint32(j)>>(uint(i)%32)) & c
e:
	k = Fn12348(m, b, l0, l1, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	l = 0
g:
	Fn12355(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = l
b:
	return e
a:
	return 0
d:
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 1
	f = l2 & 256
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = base.B2i32(int32(uint32(f)>>8) == 0)
	p = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = p&6889572 | l2&74000869
	if f != 0 {
		goto i
	}
j:
	if l2&524288 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if g == 0 {
		goto c
	}
	Fn12155(m, g, 0)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
h:
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = 8811
	goto j
f:
	t = Fn12316(m, b, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = t
	goto g
}
func Fn12320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, l, e, n, o, f, b, g, p, h, i, j, q, r, s int32
	var d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	if l2 < 0 {
		d = c
		goto b
	}
	Fn12313(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l != 0 {
		goto d
	}
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = l3 & b
	g = int32(uint32(l3) >> (uint(b) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g & b
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = int32(uint32(l3)>>7) & b
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = int32(uint32(l3)>>4) & b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = p&8087648 | l3&133921791
	h = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = g&6 | int32(uint32(l3)>>24)&h
	i = l3 ^ -1
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = int32(uint32(i)>>12) & b
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = int32(uint32(i)>>(uint(h)%32)) & b
e:
	j = Fn12348(m, l0, l1, l2, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	r = Fn12316(m, l0, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
b:
	return d
a:
	return 0
d:
	if l0 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	e = l3 & 256
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(e)>>8) == 0)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = n&6889572 | l3&74000869
	if e != 0 {
		goto h
	}
i:
	if l3&524288 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if f == 0 {
		goto c
	}
	Fn12155(m, f, 0)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
g:
	goto e
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = 8811
	goto i
f:
	return 0
}
func Fn12435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, b, k, d, e, l, n, o, p, q, r, f, g, s int32
	var c int64
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[j].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	f = 0
f:
	g = f
g:
	s = m.G0
	m.G0 = s + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23247712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	if l1 == d {
		goto b
	}
	e = Fn12621(m, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e != 0 {
		goto b
	}
	Fn12410(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	goto g
b:
	o = *(*int32)(unsafe.Add(a, _consts[133]))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[134]))
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[134]))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	f = b
	goto f
}
func Fn12500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, n, d, C, o, p, e, g, D, h, q, r, s, t, u int32
	var v, c, i, E, j, w, x, y, z, F, G, H, f, A, I, J int32
	var K, L, N, k, l int32
	B = m.G0
	b = B - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C == 47 {
		goto k
	}
	if l0 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z != 0 {
		goto l
	}
	f = n
m:
	if f != d {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	l = 0
f:
	m.G0 = b + 16
	return l
k:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + o
	p = b + 12
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	D = Fn12502(m, l0, e)
	a = m.M
	if D != 0 {
		goto a
	}
	h = g - 33
	if 31 < uint32(h) {
		goto b
	}
	if int32(1)<<(uint(h)%32)&-1778380823 != 0 {
		goto a
	}
	if h != 4 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((q-48)&255) < 10 {
		goto g
	}
	switch q&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto g
	default:
	}
b:
	y = 0
o:
	if y == 0 {
		goto j
	}
	l = o
	goto f
a:
	s = 0
	if g == s {
		goto b
	}
	t = e
	u = g
p:
	if u == 37 {
		goto q
	}
	v = 1
r:
	c = t + v
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = Fn12502(m, l0, c)
	a = m.M
	if E != 0 {
		goto c
	}
	j = i - 33
	if 31 < uint32(j) {
		goto d
	}
	if int32(1)<<(uint(j)%32)&-1778380823 != 0 {
		goto c
	}
	if j != 4 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((w-48)&255) < 10 {
		goto h
	}
	switch w&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto h
	default:
	}
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	y = 0
	goto o
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32((r-48)&255) < 10 {
		goto a
	}
	switch r&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a
	default:
		goto b
	}
q:
	v = 3
	goto r
c:
	if s != i {
		t = c
		u = i
		goto p
	}
	goto d
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((x-48)&255) < 10 {
		goto c
	}
	switch x&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto c
	default:
		goto d
	}
l:
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[F].(func(*base.Module, int32))(m, z)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = H
		goto m
	}
i:
	return 0
n:
	A = d - f
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if I&2 != 0 {
		goto s
	}
	L = Fn12504(m, f, A)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto i
	}
	k = L
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	if k != 0 {
		goto e
	}
	l = -1
	goto f
s:
	J = Fn12621(m, f, A)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto i
	}
	k = J
	goto t
}
func Fn12596(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, q, r, s, f, t, b, u, c, d, e, g, h, v, i int32
	var j, w, k, x, l, y, z, A, n, B int32
	_ = r
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto d
	}
	if l0 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = m.T0[f].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = 1
	if uint32(c-d) < 2 {
		e = d
		goto c
	}
	if uint32(c-115) < 2 {
		e = d
		goto c
	}
	e = base.B2i32(uint32(c-1500) < 100)
c:
	if e != 0 {
		goto b
	}
	if b < 0 {
		goto h
	}
	g = b
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = v
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto l
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto p
	}
q:
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = i
r:
	B = m.G0
	m.G0 = B + 32
	return n
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = -1
	goto r
f:
	r = Fn12597(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto g
	}
a:
	return 0
h:
	g = 1500
	goto i
j:
	i = 0 - h
	goto k
l:
	Fn12135(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto m
n:
	Fn12184(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto o
p:
	Fn12135(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto q
}
func Fn12657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, c, k, d, l, n, e, o, p, f, q, r, g int32
	var s, t, u, v int32
	h = m.G0
	b = h - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[135]))
	if j == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto f
	}
	Fn12658(m, 9301524, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto k
	}
d:
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn12658(m, 9308914, b+16)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn12658(m, 9308914, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[o].(func(*base.Module, int32))(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
i:
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[q].(func(*base.Module, int32))(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto j
k:
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[s].(func(*base.Module, int32))(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12701(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, f, k, l, c, g, d, e, h, n, i, b, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	_, _, _, _, _, _ = q, t, w, y, A, E
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l2 != 0 {
		goto f
	}
g:
	f = 3
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 18 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = 8708488
	if c == g {
		goto i
	}
	if c == 0 {
		goto j
	}
	d = c
	e = g
k:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != n {
		goto l
	}
	i = 1
	if h != 0 {
		d = d + i
		e = e + i
		goto k
	}
	b = 1
c:
	if b != 0 {
		goto b
	}
	if l2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if o != 2 {
		goto d
	}
	Fn12702(m, l2, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != 0 {
		goto n
	}
	y = Fn12586(m, l0, 5, 8527451)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	A = Fn12586(m, l0, 2, 9284093)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn12585(m, l0, C, -1, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn12586(m, l0, 1, 9286291)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j != 0 {
		f = 1
		goto h
	}
	goto g
i:
	b = 1
	goto c
j:
	b = 0
	goto c
l:
	b = 0
	goto c
d:
	q = Fn12586(m, l0, 1, 9298503)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto m
	}
a:
	return
n:
	t = Fn12586(m, l0, 6, 9157050)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = Fn12618(m, l0, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12762(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, f, p, q, i, r, j, s, d, t, k, l, u, n int32
	var v, o, w, e, x, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if h != 0 {
		goto d
	}
	f = g
e:
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch p - 1 {
	case 0, 1:
		goto f
	default:
		b = c
	case 17:
		goto g
	}
a:
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	b = 0
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if k == 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l == 0 {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = Fn12158(m, u, l, -1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if n != 0 {
		b = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != 0 {
		goto h
	}
	e = 0
	Fn12202(m, e, e, e, 1, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = Fn12158(m, q, 9212347, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if i != 0 {
		b = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto i
	}
	d = 0
	Fn12202(m, d, d, d, 1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
d:
	f = h
	goto e
b:
	return 0
i:
	Fn12324(m, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
h:
	Fn12324(m, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, k, b, d, f, l, n, o, p, q, r, g, s, t, h, u int32
	var i, v, w, x, j, c int32
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	d = -1
	if l1 == e {
		c = d
		goto a
	}
	if l2 == 0 {
		c = d
		goto a
	}
	if l5 == 0 {
		c = d
		goto a
	}
	f = Fn13095(m, l1, 9001877)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f == 0 {
		c = d
		goto a
	}
	if l4 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
d:
	q = Fn13098(m, f, l5, b+8, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = Fn13108(m, g, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l4 != i {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn13094(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if h == -2 {
		goto h
	}
	j = base.B2i32(h == 0)
i:
	c = j
a:
	m.G0 = b + 16
	return c
b:
	return 0
c:
	n = Fn13098(m, f, l2, b+12, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto d
	}
	c = d
	goto a
e:
	if g == l4 {
		c = d
		goto a
	}
	Fn13094(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = d
	goto a
f:
	Fn13094(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto g
h:
	j = -1
	goto i
}
func Fn12954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, c, k, s, l, f, t, n, d, u, g, h, i, o, v, p int32
	var e, q, j, w, x, b int32
	r = m.G0
	c = r - 16
	m.G0 = c
	if l3 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s != 1 {
		goto f
	}
	if l2 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if n == 0 {
		goto c
	}
	d = n
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if u == 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if q != 0 {
		d = q
		goto g
	}
c:
	j = 0
	if l4 == j {
		b = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	b = j
a:
	m.G0 = c + 16
	return b
e:
	k = -1
	if l4 == 0 {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	b = k
	goto a
f:
	if l4 != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	Fn12946(m, l0, l1, 3069, 2, l, f, f, 9340968, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	b = -1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto k
d:
	return 0
l:
	w = Fn12949(m, l0, d, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	b = w
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == l2 {
		goto m
	}
	if g == 0 {
		goto n
	}
	if l2 == 0 {
		goto o
	}
	h = g
	i = l2
p:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if o != v {
		goto q
	}
	p = 1
	if o != 0 {
		h = h + p
		i = i + p
		goto p
	}
	e = 1
b:
	if e != 0 {
		goto l
	}
	goto i
m:
	e = 1
	goto b
n:
	e = 0
	goto b
o:
	e = 0
	goto b
q:
	e = 0
	goto b
}
func Fn13050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w int32
	var c int64
	d = 0
	if l0 == d {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[130]))
	b = m.T0[e].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = Fn12968(m, n+48, 10, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= o {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, r, s, t, 16, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	return d
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, h, i, j, 16, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
d:
	return b
}
func Fn13067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var c, k, b, l, n, o, d, p, q, r, e, s, f, t, u, v int32
	var g, h, w, i, x, j, y, z, A, B, C int32
	_ = l
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	l = Fn12938(m, b+8, l3, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = Fn12636(m, o, 9298037)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	q = Fn12938(m, b+12, l4, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = Fn12636(m, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto b
	}
	g = e
c:
	h = Fn12636(m, g, 9297678)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = Fn12636(m, h, l5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn12636(m, i, 9343065)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn12930(m, l0, 2, l1, l2, 0, j, l6, l7, l8, l9)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[B].(func(*base.Module, int32))(m, A)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[t].(func(*base.Module, int32))(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = v
	goto c
}
func Fn13173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, y, o, z, p, h, q, f, A, g, B, r, s, C, i, j int32
	var k, l, t, D, u, d, E, e, v, n, w, F, x, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y != 18 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p <= 0 {
		c = b
		goto a
	}
	h = b
	q = b
	f = p
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(A+h)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if B != 18 {
		e = f
		goto c
	}
	r = 1
	if l1 == g {
		c = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		e = f
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C != s {
		e = f
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if i == j {
		goto f
	}
	if i == 0 {
		goto g
	}
	if j == 0 {
		goto h
	}
	k = i
	l = j
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if t != D {
		goto j
	}
	u = 1
	if t != 0 {
		k = k + u
		l = l + u
		goto i
	}
	d = 1
b:
	if d != 0 {
		c = r
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = E
c:
	v = q + 1
	if v < e {
		h = h + 4
		q = v
		f = e
		goto e
	}
	return 0
a:
	return c
k:
	n = z
	w = o
l:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if l1 != F {
		goto m
	}
	c = 1
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o <= 0 {
		c = b
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	goto k
f:
	d = 1
	goto b
g:
	d = 0
	goto b
h:
	d = 0
	goto b
j:
	d = 0
	goto b
m:
	x = w - 1
	if x != 0 {
		n = n + 4
		w = x
		goto l
	}
	c = b
	goto a
}
func Fn13332(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, l, n, d, o, p, f, q, r, g, s, t, u, h int32
	var v, i, j, w, x, y, c int32
	_ = q
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	if l0 == e {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 0
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+316)))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(n)
	d = Fn13694(m, l0, 21, b+14, 2, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if d <= 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = 0
	q = Fn14237(m, p, 11, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+944))
	if g != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1960))
	if h == 0 {
		goto f
	}
	j = h
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+317)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+316)))
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, l0, 16392, w|x<<8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = d
a:
	m.G0 = b + 16
	return c
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 1
	c = d
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+948))
	m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 1, s, 21, l0+316, 2, l0, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(v)+176))
	if i == 0 {
		c = d
		goto a
	}
	j = i
	goto g
}
func Fn13390(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, i, f, j, k, l, g, n, o, p, b, q, h, r int32
	var s, t, u, v, w, x, y int32
	_, _ = s, x
	c = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(d)+116))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if i&8 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f < 772 {
		goto b
	}
	if f != 65536 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if uint32(j-1) < 4 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if k != 1 {
		goto g
	}
c:
	switch l2 - 109 {
	case 0, 7:
		g = l2
		goto h
	default:
	}
	l = Fn13616(m, l2)
	a = m.M
	g = l
h:
	b = g
i:
	if b < 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
d:
	if c != 2 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if h == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	s = Fn13597(m, r, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
e:
	*(*uint8)(unsafe.Add(a, uint32(l0)+317)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+316)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0+2708)+52))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+80))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
a:
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)+32))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = o
		goto i
	}
f:
	return
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if q&1 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, i, e, j, k, f, l, n, b, o, p, q, g, r, s int32
	var t, u, v, w, x, y, h, z, A, B int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	c = Fn15113(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	if base.B2i32(e <= c)&base.B2i32(uint32(c) <= uint32(l2)) == e {
		goto c
	}
	b = Fn15015(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	t = Fn15030(m, b, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
b:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8987124, 6367, 8739896)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 80, 786691, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15016(m, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return 0
	}
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8987124, 6355, 8739896)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 80, 786691, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15016(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8987124, 6361, 8739896)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn13931(m, l0, 80, 786691, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15016(m, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	Fn15016(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 1
e:
	v = Fn15025(m, b, l1, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < v {
		goto f
	}
	goto b
	goto b
}
func Fn13557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, o, p, q, g, h, d, r, s, t, u, b, e, v, w int32
	var x, i, y, z, j, A, B, k, C, l, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto c
	}
	n = Fn13578(m, f, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+216))
	g = n
	h = q
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto e
	}
	b = g
	e = h
f:
	if b <= 0 {
		c = b
		goto a
	}
	if e == 0 {
		c = b
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if v&64 == 0 {
		c = b
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	i = base.I32_div_s(w-x, int32(20))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(y) <= uint32(i) {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = z + i<<2
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn15841(m, A, 8983775, 464)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = Fn15852(m, l1, 8983775, 465)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto h
	}
	l = 0
i:
	c = l
a:
	return base.B2i32(0 < c)
c:
	g = 1
	h = 0
	goto d
b:
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 0 {
		goto j
	}
	s = Fn13579(m, 0, d, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+1784))
	b = s
	e = u
	goto f
j:
	c = 0
	goto a
g:
	c = 0
	goto a
h:
	l = b
	goto i
}
func Fn13840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b int64
	var g, h, i, c, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, d, C, e, f int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	if l2 != 128 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if g != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if i != 0 {
		goto c
	}
	c = Fn13781(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if uint32(c) < 2 {
		f = c
		goto d
	}
c:
	k = Fn15882(m, l1, 45, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	n = Fn15871(m, l1, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = Fn15871(m, l1, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = Fn15882(m, l1, 1, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = base.B2i32(b&1024 == 0)
	if t == 0 {
		goto e
	}
f:
	w = Fn15872(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = Fn15872(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
b:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8975409, 778, 8551627)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 80, 786691, d, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
d:
	return f
a:
	return 0
g:
	if b&1024 == 0 {
		goto h
	}
	e = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+2224)) = e
	f = 1
	goto d
e:
	u = Fn15882(m, l1, 0, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	goto f
h:
	e = 2
	goto i
}
func Fn13852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, j, c, k, l, n, o, p, q, r, s, d, t, u, v, w int32
	var x, e, f, y, z, A, B, g, C, h, b, D int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+2192))
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2196))
	p = m.T0[c].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, l, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1760, 8484812)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 40, 110, d, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
b:
	D = m.G0
	m.G0 = D + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = Fn13650(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z != 0 {
		goto f
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2132)) = h
	b = h
	goto b
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1765, 8484812)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 110
	f = 0
	Fn13931(m, l0, e, e, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = 0
	goto b
f:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1769, 8484812)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	Fn13931(m, l0, 50, 110, g, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn14358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, e, c, s, b, j, k, l, t, u, f, g, n, o, p int32
	var q, r, d int32
	if l1 != 0 {
		goto c
	}
	h = 0
d:
	if h == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto f
	}
	c = 1
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != s {
		d = c
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j < b {
		d = c
		goto a
	}
	if e != 0 {
		goto h
	}
	k = -1
i:
	if b < j {
		goto b
	}
	if b <= 0 {
		goto j
	}
	l = b<<2 - 4
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = l + t
	g = u + l
	n = b + 1
k:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(p) < uint32(o) {
		d = c
		goto a
	}
	if uint32(o) < uint32(p) {
		goto b
	}
	q = 4
	r = n - 1
	if 2 <= r {
		f = f - q
		g = g - q
		n = r
		goto k
	}
	return 0
c:
	h = l0
	goto d
e:
	if l0 != 0 {
		goto l
	}
	i = base.B2i32(l1 != 0)
m:
	return i
l:
	i = -1
	goto m
f:
	c = -1
	goto g
a:
	return d
h:
	k = 1
	goto i
b:
	d = k
	goto a
j:
	return 0
}
func Fn14473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, d, j, k, l, n, o, p, e, q, r, s, f, t, u int32
	var v, c, g, w, x, y, z, h, A int32
	switch l0 - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	case 4:
		goto e
	}
b:
	return 1
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if g != 4 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = Fn16077(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 1500 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	return 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch i {
	case 0:
		goto f
	default:
		goto b
	case 2:
		goto g
	case 3:
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn15843(m, t, u, 8988625, 250)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 1
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn15843(m, q, r, 8988625, 247)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 1
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn15598(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn17028(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn15645(m, o)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return 1
	}
a:
	return 0
}
func Fn14635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, t, u, v, w, b, e, x, y, l, f, n, z, A, B int32
	var C, o, i, D, p, j, q, r, g, E, k, s, F, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	switch l1 + 1 {
	case 0:
		goto e
	default:
		b = l1
	case 4:
		goto f
	}
b:
	e = -588
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	if x == b {
		goto h
	}
i:
	r = e + 12
	if r != 0 {
		e = r
		goto g
	}
	d = c
a:
	return d
c:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F | s
	d = 1
	goto a
e:
	w = Fn27955(m, l0)
	a = m.M
	b = w
	goto b
f:
	h = 3
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t != 68 {
		b = h
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if u != 73 {
		b = h
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if v != 82 {
		b = h
		goto b
	}
	s = 10502
	goto c
j:
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	if g == 0 {
		d = c
		goto a
	}
	if g&65536 != 0 {
		d = c
		goto a
	}
	if uint32(g) <= 30 {
		goto k
	}
	k = 0
l:
	if k == 0 {
		d = c
		goto a
	}
	s = k
	goto c
h:
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	l = 0
	if b == l {
		goto m
	}
	f = l
n:
	n = y + f
	z = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	A = Fn15801(m, z)
	a = m.M
	B = int32(*(*int8)(unsafe.Add(a, uint32(l0+f))))
	C = Fn15801(m, B)
	a = m.M
	o = A - C
	if o != 0 {
		j = o
		goto d
	}
	i = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if D == i {
		j = i
		goto d
	}
	p = f + 1
	if uint32(p) < uint32(b) {
		f = p
		goto n
	}
	j = i
d:
	q = j
o:
	if q == 0 {
		goto j
	}
	goto i
m:
	q = 0
	goto o
k:
	E = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[139])))
	k = E
	goto l
}
func Fn14769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, j, k, l, d, n, b, o, p, q, r, e, s, t, u int32
	var v, w, x, f, g, y, z, h, A, B, C int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		goto c
	}
b:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8972899, 558, 8723454)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 16, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	b = Fn14790(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = 0
	s = Fn14812(m, q, b, r, e, e, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = Fn14803(m, u, b, v, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	f = 571
	g = 123
g:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8972899, f, 8723454)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 16, g, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14787(m, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return 0
	}
a:
	return 0
d:
	Fn14787(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
f:
	Fn14787(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 1
e:
	f = 567
	g = 524304
	goto g
}
func Fn14941(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, i, j, k, c, f, l, n, g, o, p, h, q int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	d = -64
d:
	b = l0 + d
	e = b + 384
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i&1 != 0 {
		goto e
	}
f:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b+256))) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(b+320))) = c
	*(*int32)(unsafe.Add(a, uint32(b+128))) = c
	*(*int32)(unsafe.Add(a, uint32(b+512))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+192))) = c
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = c
	f = b + 448
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn15841(m, l, 8744670, 109)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	g = b + 576
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn15841(m, o, 8744670, 111)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	h = d + 4
	if h != 0 {
		d = h
		goto d
	}
	Fn15841(m, l0, 8977875, 207)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(b+256)))
	Fn15841(m, j, 8744670, 42)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto f
	}
a:
	return
}
func Fn15091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, s, d, h, t, u, i, v, e, j, k, w, f, x, l, n int32
	var y, g, o, z, p, A, q, B, C, D, E, r, c int32
	b = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == b {
		goto c
	}
	g = h
d:
	if 8388607 < uint32(g) {
		c = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(o-256) < 4294967041 {
		c = b
		goto a
	}
	if l0 == 0 {
		goto e
	}
	q = l0
f:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	C = Fn16240(m, q, g<<8+o, B, l1, d+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C != 0 {
		goto g
	}
	r = 0
h:
	c = r
a:
	m.G0 = d + 16
	return c
c:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if t == 0 {
		c = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = Fn15787(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	j = 58
	k = Fn27947(m, e, j)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if w == j {
		goto i
	}
	f = 0
j:
	if f == 0 {
		goto k
	}
	l = f - e
l:
	if i == 0 {
		c = b
		goto a
	}
	n = Fn15792(m, i, e, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if n == 0 {
		c = b
		goto a
	}
	g = n
	goto d
b:
	return 0
i:
	f = k
	goto j
k:
	x = Fn27955(m, e)
	a = m.M
	l = x
	goto l
e:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = Fn15762(m, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if p == 0 {
		c = b
		goto a
	}
	q = p
	goto f
g:
	r = E
	goto h
}
func Fn15102(m *base.Module, l0 int32) int32 {
	d := m.M
	var g, a, e, b, f, j, k, h, l, i, c int32
	g = 0
	if l0 == g {
		b = g
		goto a
	}
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a <= 649 {
		goto j
	}
	switch a - 650 {
	case 0, 3:
		goto c
	case 1, 4:
		goto d
	case 2, 5:
		goto e
	case 6, 7:
		goto f
	case 8, 9:
		goto g
	default:
		b = a
	}
a:
	f = Fn16067(m, b)
	d = m.M
	j = m.ExcPending
	if j != 0 {
		goto h
	}
	if f == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(d, uint32(f)+16))
	h = k
l:
	Fn14046(m, f)
	d = m.M
	l = m.ExcPending
	if l != 0 {
		goto h
	}
	if h != 0 {
		goto m
	}
	i = 0
n:
	c = i
b:
	return c
g:
	return 61
o:
	if a == 166 {
		c = e
		goto b
	}
	b = a
	goto a
f:
	return 30
e:
	return 429
d:
	return 425
c:
	return 421
i:
	return 5
j:
	e = 37
	if a <= 96 {
		goto p
	}
	switch a - 421 {
	case 0:
		goto c
	case 1, 2, 3, 5, 6, 7:
		b = a
		goto a
	case 4:
		goto d
	case 8:
		goto e
	default:
	}
	switch a - 97 {
	case 0:
		goto i
	case 1:
		c = e
		goto b
	default:
		goto o
	}
p:
	switch a - 30 {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6:
		b = a
		goto a
	case 7:
		c = e
		goto b
	default:
	}
	if a == 5 {
		goto i
	}
	if a != 61 {
		b = a
		goto a
	}
	goto g
h:
	return 0
k:
	h = 0
	goto l
m:
	i = b
	goto n
}
func Fn15104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, n, b, d, o, h, f, i, p, j, q, r, s, k, g, l int32
	var t, u, v, w, x, y, c int32
	e = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	if l0 == e {
		c = e
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		c = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if o == 0 {
		c = e
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == h {
		c = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if i != 0 {
		goto c
	}
	if f != 1 {
		goto d
	}
	g = 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if l2 != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+60))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, l1, b+12, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = x
a:
	m.G0 = b + 16
	return c
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if f != 1 {
		goto g
	}
	j = 0
h:
	q = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, p, l1, b+12, j+l3, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != 0 {
		goto i
	}
	k = -1
j:
	c = k
	goto a
g:
	j = f
	goto h
b:
	return 0
i:
	k = s
	goto j
d:
	g = f
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+56))
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l, l1, b+12, l3+g, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = u
	goto a
}
func Fn15127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, b, d, j, e, k, l, n, o, p, q, r, h, s, t int32
	var u, f int32
	var g int64
	c = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l0 == c {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto b
	}
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	e = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e != 0 {
		goto g
	}
b:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8986818, 79, 8634744)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14961(m, 59, 101, 9137039, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = c
c:
	m.G0 = b + 48
	return f
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != 0 {
		goto h
	}
d:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8986818, 87, 8634744)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 59, 786693, h, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = c
	goto c
e:
	e = -1
	goto f
a:
	return 0
i:
	t = Fn15128(m, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = base.B2i32(0 < t)
	goto c
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		goto i
	}
	goto d
	goto d
}
func Fn15213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, c, n, o, p, d, e, q, f, g, r, s int32
	var h, t, u, v int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if i != 25508248 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b = Fn15175(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	if l1&4 != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	if l1&3 != 0 {
		goto b
	}
c:
	h = 88
	t = Fn15810(m, 6, b+h, l0+h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	return b
d:
	return 0
a:
	return 0
b:
	Fn15176(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
f:
	c = 8
	n = Fn15699(m, b+c, l0+c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	if l1&2 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d == 0 {
		goto e
	}
	e = Fn14343(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	if e == 0 {
		goto b
	}
e:
	if l1&1 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if f == 0 {
		goto c
	}
	g = Fn14343(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	if g == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn15376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, c, e, i, j, k, f, l, n, o, p, q, r, s, t int32
	var u, g, v, w, d int32
	b = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	if l0 == b {
		d = b
		goto a
	}
	if l1|l2 == 0 {
		d = b
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	e = l0 + 68
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = Fn15926(m, l2, e, i, c+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		d = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if f == l {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn15848(m, n, f, 8985596, 79)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	d = b
a:
	m.G0 = c + 16
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 9
	if l1 != 0 {
		goto d
	}
	t = Fn15375(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		d = b
		goto a
	}
e:
	g = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	w = v | g
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(w)
	d = g
	goto a
b:
	return 0
d:
	p = Fn15926(m, l1, c+4, 57, c+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		d = b
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r == s {
		goto e
	}
	d = b
	goto a
}
func Fn15533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, I, o, J, p, q, b, K, g, L, N, r, O, s, e, d int32
	var h, t, u, v, P, w, x, y, z, A, i, B, C, D, E, Q int32
	var F, j, k, G, c, R, l, S, T, H, U, V, W, f int32
	n = Fn15524(m, l0, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if n <= 0 {
		f = n
		goto d
	}
	o = 0
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if J != 2 {
		f = o
		goto d
	}
	switch l0 - 1 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	}
e:
	V = Fn15523(m, l0, l1, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	f = V
d:
	return f
c:
	return 0
k:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if s == 0 {
		f = o
		goto d
	}
	e = s
f:
	d = e + 1
	h = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	t = h & 255
	if t == 32 {
		e = d
		goto f
	}
	if 4294967290 < uint32(h-14) {
		e = d
		goto f
	}
	u = 1
	switch t - 43 {
	case 0:
		v = u
		goto g
	default:
	case 2:
		goto l
	}
	w = d - 1
	x = h
	y = u
m:
	z = 0
	A = x - 48
	if uint32(A) <= 9 {
		goto n
	}
	j = z
o:
	if y != 0 {
		goto p
	}
	k = j
q:
	switch k - 1126 {
	case 0:
		G = 23445328
		goto h
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto v
	case 86:
		goto w
	case 87:
		goto x
	case 88:
		goto y
	case 89:
		goto z
	case 90:
		goto A
	case 91:
		goto B
	default:
	}
	switch k - 1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
v:
	c = 0
a:
	if c == 0 {
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	l = R
G:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l
	if l == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	goto e
j:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	switch p - 1126 {
	case 0:
		q = 23445328
		goto i
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto M
	case 86:
		goto N
	case 87:
		goto O
	case 88:
		goto P
	case 89:
		goto Q
	case 90:
		goto R
	case 91:
		goto S
	default:
	}
	switch p - 1 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
	}
M:
	b = 0
b:
	if b == 0 {
		goto W
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	g = K
X:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = g
	if g == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	goto e
i:
	b = q
	goto b
V:
	q = 23445692
	goto i
U:
	b = 23445664
	goto b
T:
	b = 23445636
	goto b
S:
	b = 23445608
	goto b
R:
	b = 23445580
	goto b
Q:
	b = 23445552
	goto b
P:
	b = 23445524
	goto b
O:
	b = 23445496
	goto b
N:
	b = 23445468
	goto b
L:
	b = 23445440
	goto b
K:
	b = 23445412
	goto b
J:
	b = 23445384
	goto b
I:
	b = 23445356
	goto b
W:
	g = 0
	goto X
Y:
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	Fn14960(m, 8984482, 1039, 9181994)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	r = 0
	Fn14961(m, 6, 222, r, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	return 0
g:
	P = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	w = d
	x = P
	y = v
	goto m
l:
	v = 0
	goto g
n:
	i = w + 1
	B = A
	C = z
Z:
	D = 10
	E = C*D - B
	Q = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	F = Q - 48
	if uint32(F) < uint32(D) {
		i = i + 1
		B = F
		C = E
		goto Z
	}
	j = E
	goto o
p:
	k = 0 - j
	goto q
h:
	c = G
	goto a
E:
	G = 23445692
	goto h
D:
	c = 23445664
	goto a
C:
	c = 23445636
	goto a
B:
	c = 23445608
	goto a
A:
	c = 23445580
	goto a
z:
	c = 23445552
	goto a
y:
	c = 23445524
	goto a
x:
	c = 23445496
	goto a
w:
	c = 23445468
	goto a
u:
	c = 23445440
	goto a
t:
	c = 23445412
	goto a
s:
	c = 23445384
	goto a
r:
	c = 23445356
	goto a
F:
	l = 0
	goto G
H:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	Fn14960(m, 8984482, 1050, 9181994)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	H = 0
	Fn14961(m, 6, 222, H, H)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	return 0
}
func Fn15599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, l, n, o, p, q, r, s, f, t, u, v, w, e, g int32
	var h, x, y, i, j, z, A, b, c, B int32
	d = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < d {
		goto d
	}
	if l0 == l1 {
		goto e
	}
	if l0 == 0 {
		b = d
		goto a
	}
	if l1 == 0 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if n == 0 {
		goto f
	}
g:
	p = Fn15454(m, l0, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		goto h
	}
i:
	f = 7
j:
	t = Fn15591(m, l0, l1, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = t
c:
	B = m.G0
	m.G0 = B + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = 1
	goto c
a:
	c = b
	goto c
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v != w {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		b = -2
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if g != 0 {
		goto m
	}
	i = e
n:
	j = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if j == 0 {
		b = -2
		goto a
	}
	z = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	b = z
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if o == 0 {
		goto k
	}
	goto g
b:
	return 0
h:
	r = Fn15454(m, l1, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		f = 6
		goto j
	}
	goto i
l:
	c = -1
	goto c
m:
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if h <= 0 {
		b = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = y
	goto n
}
func Fn15719(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15057(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, d, 8985173, 867)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn15843(m, f, g, 8985173, 868)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn15841(m, i, 8985173, 869)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn15843(m, k, l, 8985173, 870)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn15843(m, o, p, 8985173, 871)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn15843(m, r, s, 8985173, 872)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn15843(m, u, v, 8985173, 873)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn15843(m, x, y, 8985173, 874)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn15598(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn15841(m, C, 8985173, 876)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15841(m, l0, 8985173, 878)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto c
	}
a:
	return
}
func Fn15748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, af, f, ag, h, i, j, ah, D, ai, k, g, E, F, G, l int32
	var H, I, n, o, J, K, p, q, L, r, s, N, t, u, O, P int32
	var Q, R, S, T, U, V, aj, v, W, X, w, Y, x, y, Z, z int32
	var A, aa, B, C, ab, ac, e, ak, al, am, an, ao, d, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, ad, aB, ae, c int32
	b = 0
	af = m.G0
	f = af - 16
	m.G0 = f
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ag != b {
		c = b
		goto a
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = i - 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ah&4 != 0 {
		goto d
	}
	if i == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(aj+j<<2)))
	W = 0
	X = 16
	w = int32(uint32(v) >> (uint(X) % 32))
	if w != 0 {
		goto f
	}
	Y = W
g:
	if w != 0 {
		goto h
	}
	x = v
i:
	y = int32(uint32(x) >> 8)
	if y != 0 {
		goto j
	}
	Z = 0
k:
	if y != 0 {
		goto l
	}
	z = x
m:
	A = int32(uint32(z) >> 4)
	if A != 0 {
		goto n
	}
	aa = 0
o:
	if A != 0 {
		goto p
	}
	B = z
q:
	C = int32(uint32(B) >> 2)
	if C != 0 {
		goto r
	}
	ab = 0
s:
	if C != 0 {
		goto t
	}
	ac = B
u:
	e = j<<5 | base.B2i32(v != W) | Y | Z | aa | ab + base.B2i32(1 < uint32(ac))
c:
	ak = base.I32_div_s(e, int32(8))
	al = Fn15881(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		c = b
		goto a
	}
	an = Fn15882(m, l0, 2, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		c = b
		goto a
	}
	d = ak + 1
	if 65535 < uint32(d) {
		c = b
		goto a
	}
	if 2040 <= e {
		goto v
	}
	if 1016 <= e {
		goto w
	}
x:
	av = Fn15882(m, l0, base.I64_extend_i32_u(d), 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == 0 {
		c = b
		goto a
	}
y:
	ax = Fn15867(m, l0, d, f+12)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		c = b
		goto a
	}
	az = Fn15872(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		c = b
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ad != 0 {
		goto z
	}
A:
	c = 1
a:
	m.G0 = f + 16
	return c
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < D {
		goto B
	}
	U = h
C:
	if i != 0 {
		goto D
	}
	V = 0
E:
	e = V
	goto c
B:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = ai
	g = j
	E = h
	F = D
	G = h
F:
	if g != 0 {
		goto G
	}
	l = -1
H:
	H = 0
	I = 16
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	o = int32(uint32(n) >> (uint(I) % 32))
	if o != 0 {
		goto I
	}
	J = H
J:
	K = 0
	if o != 0 {
		goto K
	}
	p = n
L:
	q = int32(uint32(p) >> 8)
	if q != 0 {
		goto M
	}
	L = K
N:
	if q != 0 {
		goto O
	}
	r = p
P:
	s = int32(uint32(r) >> 4)
	if s != 0 {
		goto Q
	}
	N = 0
R:
	if s != 0 {
		goto S
	}
	t = r
T:
	u = int32(uint32(t) >> 2)
	if u != 0 {
		goto U
	}
	O = 0
V:
	if u != 0 {
		goto W
	}
	P = t
X:
	if g != 0 {
		goto Y
	}
	Q = J | base.B2i32(n != K) | L | N | O + base.B2i32(1 < uint32(P))
Z:
	R = (l^-1)&32 + E + Q
	S = 1
	T = F - S
	if T != 0 {
		k = k + 4
		g = g - S
		E = R
		F = T
		G = l
		goto F
	}
	U = R
	goto C
G:
	l = G
	goto H
I:
	J = I
	goto J
K:
	p = o
	goto L
M:
	L = 8
	goto N
O:
	r = q
	goto P
Q:
	N = 4
	goto R
S:
	t = s
	goto T
U:
	O = 2
	goto V
W:
	P = u
	goto X
Y:
	Q = H
	goto Z
D:
	V = U
	goto E
e:
	e = 0
	goto c
f:
	Y = X
	goto g
h:
	x = w
	goto i
j:
	Z = 8
	goto k
l:
	z = y
	goto m
n:
	aa = 4
	goto o
p:
	B = A
	goto q
r:
	ab = 2
	goto s
t:
	ac = C
	goto u
b:
	return 0
v:
	ap = Fn15882(m, l0, 130, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap == 0 {
		c = b
		goto a
	}
	ar = Fn15882(m, l0, base.I64_extend_i32_u(d), 2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		goto y
	}
	c = b
	goto a
w:
	at = Fn15882(m, l0, 129, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at == 0 {
		c = b
		goto a
	}
	goto x
z:
	if d < 0 {
		goto aa
	}
	aB = Fn14352(m, l1, ad, d, 0, 1)
	a = m.M
	ae = aB
ab:
	if ae != d {
		c = b
		goto a
	}
	goto A
aa:
	ae = -1
	goto ab
}
func Fn15758(m *base.Module, l0 int32) {
	a := m.M
	var c, k, l, n, o, p, e, q, f, b, r, g, h, s, d, t int32
	var u, v, w, i, j, x, y, z, A, B, C, D int32
	c = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < c {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	n = Fn16044(m, 25696244, 10066)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		b = c
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[140]))
	if p == 0 {
		b = c
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	if uint32(e) <= 255 {
		goto e
	}
	f = 0
f:
	b = f
c:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if r&1 != 0 {
		goto g
	}
	g = b
h:
	if b != 0 {
		goto i
	}
	h = g
j:
	if l0 == h {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if s != 0 {
		goto k
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if i != 0 {
		goto m
	}
n:
	Fn15836(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15756(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15804(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16043(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Fn15841(m, l0, 8974848, 545)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = m.G0
	m.G0 = D + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[142])))
	f = q
	goto f
g:
	g = 25696076
	goto h
i:
	h = b
	goto j
k:
	d = Fn15762(m, l0, 18)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto o
	}
p:
	goto l
o:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.T0[v].(func(*base.Module, int32))(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto p
m:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	goto n
}
func Fn15898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, d, h, b, i, e, j, k, l, n, o int32
	c = 0
	if l0 == c {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
b:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8985780, 369, 8754283)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 15, 786690, d, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
c:
	b = Fn15839(m, 40, 8985780, 55)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	e = int32(uint32(l3+7) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn16457(m, k, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	return 1
a:
	return 0
d:
	return 0
e:
	Fn15841(m, b, 8985780, 68)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn15904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, y, b, g, c, z, h, A, B, C, d, D, E, F, o, p int32
	var i, e, G, j, H, I, J, f, q, r, l, s, K, t, u, n int32
	var L, N, v, w, x int32
	k = 0
	if l3 == k {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = y
i:
	if l0 != 0 {
		goto j
	}
	if 0 < b {
		goto k
	}
	return 1
h:
	b = -1
	goto i
e:
	return x
k:
	i = l2
	e = k
l:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G == 0 {
		goto m
	}
	j = 0
	if l3 == j {
		f = j
		goto a
	}
	if e < 0 {
		f = j
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if H <= e {
		f = j
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I+e<<2)))
	f = J
a:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if l1 == 0 {
		goto b
	}
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		goto b
	}
	l = l1
	s = r
n:
	K = Fn27948(m, q, s)
	a = m.M
	if K == 0 {
		goto o
	}
	t = l + 20
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		l = t
		s = u
		goto n
	}
b:
	n = 0
p:
	if n == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	L = Fn15922(m, n, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	if L != 0 {
		goto c
	}
	return 0
q:
	g = l2
	c = k
r:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z == 0 {
		goto s
	}
	h = 0
	if l3 == h {
		d = h
		goto d
	}
	if c < 0 {
		d = h
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if A <= c {
		d = h
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+c<<2)))
	d = C
d:
	if d == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = Fn15894(m, l0, D, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	if E != 0 {
		goto g
	}
	return 0
j:
	if 0 < b {
		goto q
	}
	return 1
t:
	x = o
	goto e
s:
	return 1
g:
	o = 1
	p = c + o
	if b != p {
		g = g + 4
		c = p
		goto r
	}
	goto t
f:
	return 0
u:
	x = v
	goto e
m:
	return 1
c:
	v = 1
	w = e + v
	if b != w {
		i = i + 4
		e = w
		goto l
	}
	goto u
o:
	n = l
	goto p
}
func Fn15917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, c, l, d, e, b, n, f, g, o, p, h, q int32
	i = int32(*(*int8)(unsafe.Add(a, uint32(l2+l3-1))))
	if i < 0 {
		goto d
	}
	if uint32(l3) < uint32(l1) {
		goto e
	}
	if l1 == l3 {
		goto b
	}
	e = l3 - l1
	b = l1 + l2
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if n == 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8977195, 156, 8607935)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 15, 126, h, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8977195, 185, 8921403)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 15, 125, c, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
c:
	return 1
e:
	d = l1 - l3
	if d != 0 {
		goto h
	}
i:
	if l3 == 0 {
		goto c
	}
	base.MemoryCopy(m, l0, l2, l3)
	return 1
h:
	base.MemoryFill(m, l0+l3, int32(0), d)
	goto i
b:
	if l1 == 0 {
		goto c
	}
	base.MemoryCopy(m, l0, l2, l1)
	goto c
g:
	f = 1
	g = e - f
	if g != 0 {
		e = g
		b = b + f
		goto f
	}
	goto b
	goto b
}
func Fn15921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, d, i, j, k, l, n, o, p, q, e, r, s, t int32
	var u, v, c, w, x, f, y int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto d
	}
b:
	Fn14959(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1088, 9074524)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 15, 786690, d, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch j - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1100, 9074524)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 15, 129, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
g:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977195, 1105, 9074524)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 15, 524291, f, f)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 0
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 1
c:
	if c != 0 {
		goto h
	}
	goto g
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = Fn14354(m, b, s, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto c
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = Fn14350(m, b, k, l, 1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
	goto c
}
func Fn15960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, d, l, n, o, p, h, q, f, r, s, t, u, b int32
	var v, i, w, x, y, z, A, B, C, D, E, e, g, F int32
	_ = C
	c = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < c {
		goto f
	}
	d = Fn15762(m, l1, 18)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		g = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o == 1) == 0 {
		g = c
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	f = Fn15977(m, l1, h, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 0 {
		goto g
	}
	b = Fn15979(m, l1, h, 10116)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		e = c
		goto b
	}
	i = 0
	w = Fn15985(m, b, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
d:
	Fn15975(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = c
b:
	g = e
c:
	F = m.G0
	m.G0 = F + 32
	return g
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	e = 1
	goto b
g:
	Fn15975(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn15985(m, f, 0, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		e = c
		goto b
	}
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	z = y | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(z)
	A = Fn15983(m, b, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto e
	}
	C = Fn15984(m, b, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn16045(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, f, g, k, l, n, o, h, i, e, d, j int32
	a = -2048
	c = 3
	f = 0
b:
	g = f << 3
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))))
	if k == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))))
	if l == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))))
	if n == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))))
	if o == 0 {
		goto f
	}
	h = 4
	i = a + 32
	if i != 0 {
		a = i
		c = c + h
		f = f + h
		goto b
	}
	return 0
a:
	j = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+4)) = uint8(j)
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	return j
f:
	e = c
	d = a + 25699256
	goto a
e:
	e = c - 1
	d = g + 25697200
	goto a
d:
	e = c - 2
	d = g + 25697192
	goto a
c:
	e = c - 3
	d = g + 25697184
	goto a
}
func Fn16169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, j, b, k, l, f, n, o, p, q, r, d, g, h, s, t int32
	var u, v, i, w, x, e int32
	c = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if l4 == c {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	q = Fn16168(m, l0, l2, l3, o, p, b+12, b+4, 0, l5, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		e = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = Fn14112(m, 0, b+8, g, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15844(m, d, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
c:
	Fn15841(m, d, 8978350, 173)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = h
b:
	m.G0 = b + 16
	return e
d:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8978350, 153, 8420157)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 35, 786690, f, f)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = c
		goto b
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8978350, 172, 8420157)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 35, 101, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, k, b, e, l, h, n, i, c, o, p, q, r, j, s, t int32
	var f, u, v, w, x, y, z, A, B, C, D, d int32
	g = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if e == g {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	h = l
d:
	if e == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = n
f:
	c = Fn15646(m, h, l3, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	p = Fn14985(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	f = Fn14987(m, c, b+12, b+8, l4, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 0 < f {
		goto i
	}
	Fn15645(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, C, 8976244, 214)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = b + 16
	return d
c:
	h = 0
	goto d
e:
	i = 0
	goto f
a:
	return 0
g:
	d = -1
	goto b
h:
	Fn15645(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = -1
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn15843(m, v, w, 8976244, 207)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	Fn15645(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 1
	goto b
}
func Fn16284(m *base.Module) {
	a := m.M
	var i, j, c, k, b, l, n, o, d, p, q, r, s, t, u, e int32
	var v, f, w, x, g, y, h, z, A, B, C int32
	_, _, _ = s, w, A
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto f
	}
	c = Fn16285(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if c != 25508392 {
		goto g
	}
	e = Fn16285(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	w = m.T0[f].(func(*base.Module, int32, int32) int32)(m, 23543600, 8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	C = m.G0
	m.G0 = C + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto d
a:
	return
g:
	b = Fn16303(m, 256, 1, 32, 12288)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	n = Fn19229(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = m.T0[d].(func(*base.Module, int32, int32, float64) int32)(m, p, q, base.F64_mul(base.F64_convert_i32_u(r), float64(0.125)))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	Fn16304(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
c:
	g = Fn15762(m, 0, 5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = Fn16286(m, 0, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	A = Fn16278(m, h, 23543600, 8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, o, c, p, q, d, g, f, h, r, s, i, j, a int32
	var k, t, l, u, n int64
	e = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	switch l1 {
	case 0:
		goto c
	case 1:
		a = e
		goto a
	default:
	}
	p = Fn16293(m, l0, c+12, 4, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p <= 0 {
		goto d
	}
	k = base.I64_extend_i32_u(l1)
	t = int64(*(*uint32)(unsafe.Add(b, uint32(c)+12)))
	l = k * t
	d = base.I32_wrap_i64(int64(uint64(l) >> 32))
	g = base.I32_wrap_i64(l)
	if uint32(g) <= uint32(0-l1) {
		a = d
		goto a
	}
	f = g
	h = 10
e:
	r = Fn16293(m, l0, c+12, 4, 0)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r <= 0 {
		goto f
	}
	u = int64(*(*uint32)(unsafe.Add(b, uint32(c)+12)))
	n = u * k
	i = f + base.I32_wrap_i64(int64(uint64(n)>>32))
	if uint32(i) < uint32(f) {
		goto g
	}
	if i != -1 {
		a = d
		goto a
	}
	j = h - 1
	if j != 0 {
		f = base.I32_wrap_i64(n)
		h = j
		goto e
	}
	a = d
a:
	m.G0 = c + 16
	return a
c:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	a = e
	goto a
b:
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	a = e
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 1
	a = 0
	goto a
g:
	a = d + 1
	goto a
}
func Fn16526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, t, b, h, l, u, d, i, n, c, o, p, q, j, r, v int32
	var w, x, k, e, s, y, z, f int32
	g = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	if l1 == g {
		goto b
	}
	h = 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l <= 0 {
		f = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = g
	i = g
	n = l
e:
	c = int32(*(*int8)(unsafe.Add(a, uint32(i+u))))
	if c == 127 {
		j = 46
		goto c
	}
	if 31 < c {
		j = c
		goto c
	}
	o = 10
	if c == o {
		goto f
	}
	p = 46
g:
	if c == 13 {
		goto h
	}
	q = p
i:
	j = q
c:
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(j)
	r = d + 1
	if d < 79 {
		goto j
	}
	v = Fn14242(m, l0, b, r)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if v <= 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = x
	e = 0
k:
	s = i + 1
	if s < k {
		d = e
		i = s
		n = k
		goto e
	}
	if e <= 0 {
		f = h
		goto a
	}
	y = Fn14242(m, l0, b, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if 0 < y {
		f = h
		goto a
	}
b:
	f = 0
a:
	m.G0 = b + 80
	return f
f:
	p = o
	goto g
h:
	q = 13
	goto i
j:
	k = n
	e = r
	goto k
d:
	return 0
}
func Fn16735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, j, g, k, d, h, e, i, l, f, n, o, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l1)+132))
	if a&4 == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+140)))
	if j&17 == 0 {
		return 0
	}
d:
	if l2 != 0 {
		goto e
	}
	if a&8 == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+144)))
	if l&64 != 0 {
		goto b
	}
	return 0
a:
	return b
e:
	g = a & 2
	if g == 0 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if k&4 == 0 {
		return 0
	}
f:
	d = 1
	if a&d != 0 {
		goto g
	}
	h = 8256
	if a&h == h {
		b = d
		goto a
	}
	if g != 0 {
		b = d
		goto a
	}
	e = 0
	if a&8 == e {
		b = e
		goto a
	}
	i = *(*int32)(unsafe.Add(c, uint32(l1)+144))
	if i&7 == 0 {
		b = e
		goto a
	}
	return int32(uint32(i)>>2) & 1
g:
	return int32(uint32(a)>>4) & 1
b:
	if a&2 != 0 {
		goto h
	}
c:
	b = 1
	goto a
h:
	f = 0
	n = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if n&168 == f {
		b = f
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+136)))
	if o&32 == 0 {
		b = f
		goto a
	}
	goto c
	goto c
}
func Fn16838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var h, c, d, i, j, e, k, l, f, n, g, o, a int32
	h = m.G0
	c = h - 96
	m.G0 = c
	d = 57
	if l0 == 0 {
		a = d
		goto a
	}
	i = Fn15612(m, l0, 9127648)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		a = d
		goto a
	}
	e = 58
	k = Fn15616(m, l0, c+16, 80, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		a = e
		goto a
	}
	f = Fn16078(m, c+16)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 415 {
		goto e
	}
	if l1 == 794 {
		goto c
	}
	if l1 == -1 {
		goto c
	}
	a = 59
a:
	m.G0 = c + 96
	return a
b:
	return 0
d:
	a = 0
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = g & -65537
	goto d
e:
	if f != 715 {
		a = e
		goto a
	}
	if l1 == 795 {
		goto g
	}
	if l1 != -1 {
		a = 59
		goto a
	}
g:
	g = *(*int32)(unsafe.Add(b, uint32(l2)))
	if g&131072 != 0 {
		goto f
	}
	a = 60
	goto a
c:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+2)))
	if o&1 != 0 {
		goto d
	}
	a = 60
	goto a
}
func Fn17067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, v, d, h, w, i, x, l, n, y, o, e, c, z, A, B int32
	var C, D, E, p, f, g, j, F, k, G, q, r, H, s, I, J int32
	var K, L, N, O, P, Q, b, t, R int32
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto c
	}
	d = l1
	h = 9063343
d:
	w = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	i = Fn15801(m, w)
	a = m.M
	x = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	l = Fn15801(m, x)
	a = m.M
	if i != l {
		o = l
		goto e
	}
	n = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y != 0 {
		d = d + n
		h = h + n
		goto d
	}
	o = i
e:
	if i-o == 0 {
		goto f
	}
	f = 0
	g = l1
	j = 9097774
g:
	F = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	k = Fn15801(m, F)
	a = m.M
	G = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	q = Fn15801(m, G)
	a = m.M
	if k != q {
		s = q
		goto h
	}
	r = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H != 0 {
		g = g + r
		j = j + r
		goto g
	}
	s = k
h:
	if k-s != 0 {
		b = f
		goto a
	}
	I = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 23591056, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		b = f
		goto a
	}
	K = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 23591256, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		b = f
		goto a
	}
	N = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 23591456, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		b = f
		goto a
	}
	P = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, 23591656, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	b = base.B2i32(P != 0)
a:
	t = b
i:
	R = m.G0
	m.G0 = R + 32
	return t
c:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = 0
	c = e
j:
	z = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, c+23583808, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		b = e
		goto a
	}
	B = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, c+23584028, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		b = e
		goto a
	}
	D = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, c+23584248, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		b = e
		goto a
	}
	p = c + 660
	if p != 5940 {
		c = p
		goto j
	}
	t = 1
	goto i
b:
	return 0
}
func Fn17100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, c, i, d, g, h, j, r, k, e, l, n, o, s, t int32
	var p, u, v, w, x, y, f int32
	b = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == b {
		f = b
		goto c
	}
	if l1 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto a
	}
	d = l1
	g = i
	h = b
	j = b
d:
	r = Fn27948(m, 8445505, g)
	a = m.M
	if r != 0 {
		goto e
	}
	if h != 0 {
		goto f
	}
	k = d
	e = d
g:
	l = d + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = l
		g = n
		h = k
		j = e
		goto d
	}
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o != 0 {
		goto h
	}
	p = 9355702
i:
	u = Fn15927(m, e, p)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto a
	}
	f = 0
c:
	m.G0 = c + 16
	return f
f:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn14960(m, 8967038, 38, 8613953)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	f = 0
	goto c
a:
	f = 1
	goto c
e:
	k = h
	e = j
	goto g
h:
	s = Fn15109(m, o)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		p = s
		goto i
	}
b:
	return 0
}
func Fn17510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, f, aB, d, n, o, p, G, aC, q, b, aD, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, r, s, U, g, t, V, W, X int32
	var Y, u, v, w, aE, aF, aG, h, Z, aa, i, ab, ac, ad, ae, af int32
	var j, e, ag, aH, x, c, aI, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, y, z, au, k, A, av, aw, ax, ay, B, C, D int32
	var aJ, aK, aL, l, E, az, F, aM int32
	aA = m.G0
	f = aA - 16
	m.G0 = f
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aB
	if 1073741824 <= uint32(l3) {
		d = l0 + 32
		n = l1
		o = l2
		p = l3
		for {
			G = f + 12
			aC = m.G0
			q = 16
			b = aC - q
			m.G0 = b
			aD = *(*int32)(unsafe.Add(a, uint32(G)))
			H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(H)
			I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
			*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(I)
			J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(J)
			K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(K)
			L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
			*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(L)
			N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
			*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(N)
			O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
			*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(O)
			P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(P)
			Q = 8
			R = 24
			S = K | J<<(uint(Q)%32) | I<<(uint(q)%32) | H<<(uint(R)%32)
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
			T = P | O<<(uint(Q)%32) | N<<(uint(q)%32) | L<<(uint(R)%32)
			*(*int32)(unsafe.Add(a, uint32(b))) = T
			r = o
			s = n
			U = 1073741824
			g = aD & 7
			t = 0
			V = S
			W = T
			for {
				if g == 0 {
					Fn17503(m, b, l0+128, l0+256, l0+384)
					a = m.M
					X = *(*int32)(unsafe.Add(a, uint32(b)+4))
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
					Y = *(*int32)(unsafe.Add(a, uint32(b)))
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
					u = t + 1
					v = X
					w = Y
				} else {
					u = t
					v = V
					w = W
				}
				aE = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+g))))
				aF = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
				aG = aE ^ aF
				*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aG)
				h = 1
				Z = (g + h) & 7
				aa = U - h
				if aa != 0 {
					r = r + h
					s = s + h
					U = aa
					g = Z
					t = u
					V = v
					W = w
					continue
				}
				break
				break
			}
			if u == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
				*(*int32)(unsafe.Add(a, uint32(d))) = w
			}
			*(*int32)(unsafe.Add(a, uint32(G))) = Z
			m.G0 = b + 16
			i = 1073741824
			ab = n + i
			ac = o + i
			ad = p - i
			if p < i {
				n = ab
				o = ac
				p = ad
				continue
			}
			break
			break
		}
		ae = ab
		af = ac
		j = ad
	} else {
		ae = l1
		af = l2
		j = l3
	}
	if j != 0 {
		e = l0 + 32
		ag = f + 12
		aH = m.G0
		x = 16
		c = aH - x
		m.G0 = c
		aI = *(*int32)(unsafe.Add(a, uint32(ag)))
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
		*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ah)
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
		*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ai)
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
		*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(aj)
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ak)
		al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
		*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(al)
		am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
		*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(am)
		an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
		*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(an)
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ao)
		ap = 8
		aq = 24
		ar = ak | aj<<(uint(ap)%32) | ai<<(uint(x)%32) | ah<<(uint(aq)%32)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar
		as = ao | an<<(uint(ap)%32) | am<<(uint(x)%32) | al<<(uint(aq)%32)
		*(*int32)(unsafe.Add(a, uint32(c))) = as
		at = aI & 7
		if j == 0 {
			F = at
		} else {
			y = af
			z = ae
			au = j
			k = at
			A = 0
			av = ar
			aw = as
			for {
				if k == 0 {
					Fn17503(m, c, l0+128, l0+256, l0+384)
					a = m.M
					ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
					ay = *(*int32)(unsafe.Add(a, uint32(c)))
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = ay
					B = A + 1
					C = ax
					D = ay
				} else {
					B = A
					C = av
					D = aw
				}
				aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+8+k))))
				aK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
				aL = aJ ^ aK
				*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aL)
				l = 1
				E = (k + l) & 7
				az = au - l
				if az != 0 {
					y = y + l
					z = z + l
					au = az
					k = E
					A = B
					av = C
					aw = D
					continue
				}
				break
				break
			}
			if B == 0 {
				F = E
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
				*(*int32)(unsafe.Add(a, uint32(e))) = D
				F = E
			}
		}
		*(*int32)(unsafe.Add(a, uint32(ag))) = F
		m.G0 = c + 16
	} else {
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aM
	m.G0 = f + 16
	return 1
}
func Fn17512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, l, b, n, f, d, h, o, g, i, p, c, q, j, r, s int32
	var t, k int32
	e = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(e)
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+80)))
	if n < e {
		f = l3
	} else {
		f = l3 << 3
	}
	if f != 0 {
		d = e
		for {
			h = int32(uint32(d) >> 3)
			o = int32(*(*uint8)(unsafe.Add(a, uint32(l2+h))))
			g = d & 7
			i = 128
			p = o << (uint(g) % 32) & i
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(p)
			c = 1
			q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			Fn17509(m, b+15, b+14, c, c, l0+128, l0+256, l0+384, l0+32, int32(uint32(q)>>(uint(c)%32))&c)
			a = m.M
			j = l1 + h
			r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
			t = r&(int32(-129)>>(uint(g)%32)) | int32(uint32(s&i)>>(uint(g)%32))
			*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(t)
			k = d + c
			if f != k {
				d = k
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = b + 16
	return 1
}
func Fn17615(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, j, c, k, l, n, d, o, e, p, q, r, s, g, h int32
	var t, i, u, v, w, x, y int32
	f = 0
	b = Fn15838(m, 556, 8973925, 234)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	i = f
e:
	return i
b:
	Fn15841(m, 0, 8973925, 225)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15012(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15016(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15843(m, b, 556, 8973925, 228)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 0
	}
a:
	return 0
d:
	base.MemoryCopy(m, b, l0, int32(556))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto f
	}
	d = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto j
	}
c:
	i = b
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k == 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = n
	goto g
k:
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l + 1
	goto l
h:
	e = Fn15015(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = Fn15030(m, e, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	goto i
j:
	h = Fn15852(m, g, 8973925, 254)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if h == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn17662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, q, c, d, g, e, r, h, s, f, i, t, j, k int32
	var u, l, v, n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	p = Fn15867(m, l1, 192, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if p == 0 {
		n = 0
	} else {
		c = 0
		for {
			d = 1
			g = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + d
			e = l0 + c
			r = *(*int32)(unsafe.Add(a, uint32(e+12)))
			h = *(*int32)(unsafe.Add(a, uint32(e+8)))
			s = *(*int32)(unsafe.Add(a, uint32(e)))
			f = 4
			i = *(*int32)(unsafe.Add(a, uint32(e+f)))
			t = s | i<<6
			*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(t)
			j = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + d
			k = 2
			u = h<<(uint(f)%32) | int32(uint32(i)>>(uint(k)%32))
			*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(u)
			l = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + d
			v = r<<(uint(k)%32) | int32(uint32(h)>>(uint(f)%32))
			*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(v)
			if uint32(c) < 1008 {
				c = c + 16
				continue
			}
			break
			break
		}
		n = d
	}
	m.G0 = b + 16
	return n
}
func Fn17666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, l, b, n, o, p, q, r, s, c, g, i, t, u, f, v int32
	var w, h, j, k, x, y, d, z int32
	e = 0
	l = m.G0
	b = l - 144
	m.G0 = b
	n = Fn15018(m, l0, l1, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		d = e
		goto b
	}
	p = Fn15023(m, l0, l3, 66)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		d = e
		goto b
	}
	r = Fn15028(m, l0, b, 136)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 1 {
		d = e
		goto b
	}
	c = 0
	g = e
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	t = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, i&15, l4+c<<2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	f = c
e:
	v = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, int32(uint32(i)>>4), l4+f<<2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	h = f
g:
	j = g + 1
	if j != 136 {
		c = h
		g = j
		goto c
	}
	k = 0
	x = Fn15028(m, l0, b, 136)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		c = h
		g = k
		goto c
	}
	d = k
b:
	Fn15844(m, b, 136)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 144
		return d
	}
a:
	return 0
d:
	if !(254 < c) {
		f = c + 1
		goto e
	}
	d = 1
	goto b
f:
	if !(254 < f) {
		h = f + 1
		goto g
	}
	d = 1
	goto b
}
func Fn17674(m *base.Module, l0 int32) {
	a := m.M
	var c, d, g, h, i, j, k, l, n, o, e, p, q, r, f, s int32
	var b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if c != 0 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn15841(m, j, 8744640, 53)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = 0
	Fn15844(m, l0+112, 32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Fn15841(m, n, 8972953, 167)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if f != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn15848(m, c, g<<10+h<<11, 8744640, 60)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+184)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+168)) = b
		goto d
	}
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+48))
	Fn15848(m, e, q, 8972953, 170)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
g:
	Fn15848(m, f, 32, 8972953, 173)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17691(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, k, c, l, n, f, g, o, d, p, q, r, s, h, i int32
	var t, j, u, v, w, x, y int32
	e = 0
	b = Fn15838(m, 360, 8973738, 92)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	j = e
e:
	return j
b:
	Fn15841(m, 0, 8973738, 83)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15012(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15016(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15843(m, b, 360, 8973738, 86)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return 0
	}
a:
	return 0
d:
	base.MemoryCopy(m, b, l0, int32(360))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto f
	}
	g = e
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto j
	}
c:
	j = b
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = f
	goto g
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n + 1
	goto l
h:
	d = Fn15015(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = Fn15030(m, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	goto i
j:
	i = Fn15852(m, h, 8973738, 112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if i == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn17704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, i, d, f, e, g, j, k, l, n, o, p, h int32
	var q int64
	if 20 <= uint32(l3) {
		goto a
	}
	h = 0
b:
	return h
a:
	b = l0 + 28
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	i = 128
	*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(i)
	d = c + 1
	if uint32(d) < 57 {
		goto c
	}
	f = 63 - c
	if f != 0 {
		goto d
	}
e:
	Fn17702(m, l0, b, 1)
	a = m.M
	e = 0
f:
	g = 56 - e
	if g != 0 {
		goto g
	}
h:
	q = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = q
	Fn17702(m, l0, b, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	Fn15844(m, b, 64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = 20
	h = 1
	goto b
c:
	e = d
	goto f
d:
	base.MemoryFill(m, b+d, int32(0), f)
	goto e
g:
	base.MemoryFill(m, e+b, int32(0), g)
	goto h
i:
	return 0
}
func Fn17760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	var e, f, g, h, i, j, k, l, n, o int64
	if l1 == 0 {
		goto d
	}
	if l2 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 224 <= uint32(b) {
		goto b
	}
	return 0
c:
	return 1
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 224
	goto c
d:
	if l2 != 0 {
		goto a
	}
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 3564091342038583379
	c = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = o
	base.MemoryCopy(m, l1+96, l0+80, int32(128))
	if l2 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn17894(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, h, c, i, j, k, l, n, o, d, e, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	b = Fn15839(m, 32, 8973368, 30)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	return 0
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if g != 0 {
		goto d
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if d == 0 {
		goto g
	}
	e = Fn15486(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		return b
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15843(m, q, r, 8973368, 101)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15843(m, t, u, 8973368, 102)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15843(m, w, x, 8973368, 103)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15487(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15841(m, b, 8973368, 105)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	c = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, b, l0+c<<1, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto h
	}
	goto e
f:
	return b
g:
	return b
}
func Fn18557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var g, a, h, i, j, k, l, n, o, p, q, r, s, t, c, u int32
	var v, d, w, e, x, y, z, A, B, C, f int32
	g = m.G0
	a = g - 2096
	m.G0 = a
	h = Fn15874(m, a+4, a+32, 2048)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	j = Fn15882(m, a+4, base.I64_extend_i32_u(l10), 2)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = Fn15871(m, a+4, 1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn15884(m, a+4, l3, l4)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = Fn15884(m, a+4, l5, l6)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = Fn15872(m, a+4)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	if l7 != 0 {
		goto c
	}
	c = 0
d:
	u = Fn15885(m, a+4, l7, c, 1)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	d = a + 2092
	if d == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(a+4)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = w
	e = 1
f:
	if e == 0 {
		goto b
	}
	x = Fn15880(m, a+4)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto g
	}
b:
	Fn15888(m, a+4)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
h:
	m.G0 = a + 2096
	return f
g:
	A = *(*int32)(unsafe.Add(b, uint32(a)+2092))
	B = Fn18544(m, l0, l1, l2, a+32, A, l9, l10)
	b = m.M
	C = m.ExcPending
	if C == 0 {
		f = B
		goto h
	}
a:
	return 0
c:
	c = l8
	goto d
e:
	e = 0
	goto f
}
func Fn18756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, p, d, i, e, j, g, h, q, b, k, l, n, o, r, s int32
	var t, u, v, w, x, y, c int32
	f = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	if l0 == f {
		goto d
	}
	if l1 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto c
	}
	e = l1
	j = f
	g = i
	h = f
e:
	q = Fn27948(m, 8407714, g)
	a = m.M
	if q != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	b = e
	k = e
h:
	l = e + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		e = l
		j = b
		g = n
		h = k
		goto e
	}
	if b == 0 {
		goto c
	}
	o = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 5 {
		c = o
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = Fn15169(m, l0, s, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		c = o
		goto a
	}
c:
	c = 1
a:
	m.G0 = d + 16
	return c
d:
	c = 0
	goto a
g:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn14960(m, 8964497, 353, 8614427)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	Fn14961(m, 57, 252, 8908320, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = 0
	goto a
f:
	b = j
	k = h
	goto h
b:
	return 0
}
func Fn18821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, f, p, q, r, s, d, t, e, u, v int32
	var w, x, y, z, c, A, g, h, B, C, D, E, F, G, i, H int32
	var I int32
	if l0 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn14783(m, j, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	return 0
f:
	return 0
a:
	return 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto e
	}
	if e == 0 {
		goto l
	}
	u = Fn15864(m, e, 8913406)
	a = m.M
	if u == 0 {
		goto m
	}
	w = Fn15864(m, e, 8913890)
	a = m.M
	if w == 0 {
		goto n
	}
	y = Fn15864(m, e, 8889939)
	a = m.M
	if y != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, _consts[148]))
	c = z
c:
	if c < 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = c
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g != 0 {
		goto p
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8975940, 1255, 8624111)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 177, i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	Fn14757(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto h
i:
	n = Fn18800(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	goto b
j:
	if f == 0 {
		goto q
	}
	p = Fn15864(m, f, 8476236)
	a = m.M
	if p == 0 {
		goto r
	}
	r = Fn15864(m, f, 8774881)
	a = m.M
	if r != 0 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, _consts[149]))
	d = s
d:
	if d < 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = d
	goto k
q:
	d = 1
	goto d
r:
	q = *(*int32)(unsafe.Add(a, _consts[150]))
	d = q
	goto d
s:
	d = -1
	goto d
l:
	c = 4
	goto c
m:
	v = *(*int32)(unsafe.Add(a, _consts[151]))
	c = v
	goto c
n:
	x = *(*int32)(unsafe.Add(a, _consts[152]))
	c = x
	goto c
o:
	c = -1
	goto c
p:
	h = Fn14773(m, b, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if C&3 != 0 {
		goto t
	}
	if h <= 0 {
		goto b
	}
	return b
t:
	if h <= 0 {
		goto b
	}
	D = Fn14760(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	return b
}
func Fn19404(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, o, f, p, g, c, q, h, d, r, s, i, j, k, t int32
	var l, n, u, v, w, x, y, z int32
	e = 0
	b = Fn15839(m, 16, 8983216, 212)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	l = e
f:
	return l
b:
	Fn15841(m, n, 8983216, 198)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15487(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn18870(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15841(m, b, 8983216, 201)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return 0
	}
a:
	return 0
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == f {
		h = e
		goto c
	}
	c = Fn15852(m, g, 8983216, 221)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c != 0 {
		h = c
		goto c
	}
	n = 0
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto g
	}
	i = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto i
	}
d:
	l = b
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = s
	goto h
i:
	k = Fn15488(m, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if k == 0 {
		n = h
		goto b
	}
	goto d
	goto d
}
func Fn19849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, q, d, e, f, h, r, s, t, i, c, j, k, l, n int32
	var o, g, u, v, w, x, y int32
	p = m.G0
	b = p - 16
	m.G0 = b
	if 1073741824 <= uint32(l3) {
		goto b
	}
	n = l1
	o = l2
	g = l3
c:
	if g != 0 {
		goto d
	}
e:
	m.G0 = b + 16
	return 1
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	d = l1
	e = l2
	f = l3
	h = q
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn19761(m, e, d, 1073741824, r, l0+32, b+8, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = i
	c = 1073741824
	j = d + c
	k = e + c
	l = f - c
	if f < c {
		d = j
		e = k
		f = l
		h = i
		goto f
	}
	n = j
	o = k
	g = l
	goto c
a:
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn19761(m, o, n, g, v, l0+32, b+12, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = y
	goto e
}
func Fn19970(m *base.Module, l0 int32) {
	a := m.M
	var c, i, d, j, k, l, n, e, o, p, q, f, g, r, s, t int32
	var u, v, b, w, h int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if c == 6 {
		goto d
	}
	if uint32(c) < 2 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if i != 0 {
		goto e
	}
	o = base.B2i32(c == 2)
	if o == 0 {
		goto f
	}
g:
	f = 0
	g = Fn19963(m, l0, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 2 {
		b = g
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if s != 0 {
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 14037
	t = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 4
	return
d:
	return
c:
	return
b:
	switch b&255 - 10 {
	case 0, 3:
		goto h
	default:
		goto c
	}
e:
	d = Fn20189(m, l0, 2, -1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	l = Fn19963(m, l0, k, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	e = l
j:
	b = e
	goto b
a:
	return
i:
	e = d
	goto j
k:
	u = Fn20170(m, l0, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = u
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		goto k
	}
	goto g
h:
	w = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	if b != 0 {
		goto l
	}
	h = 14038
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = h
	goto c
l:
	h = 14037
	goto m
}
func Fn19997(m *base.Module, l0 int32) {
	a := m.M
	var d, k, l, n, o, e, b, p, q, r, s, f, t, g, u, h int32
	var i, c, v, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if k&144 != 0 {
		goto b
	}
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(o)
	e = d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	b = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if q != 0 {
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < s {
		goto d
	}
e:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(f)
	t = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = t + 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if g == f {
		goto a
	}
	Fn19917(m, g, 8397341, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 7
	i = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if i == 0 {
		goto a
	}
	c = i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v + 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if j != 0 {
		c = j
		goto g
	}
a:
	return
b:
	Fn19922(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = n
		goto c
	}
f:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto e
}
func Fn20212(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, e, n, o, c, f, p, q, r, s, t int32
	var u, v, w, x, y int32
	var z, g, h int64
	_, _ = t, v
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	Fn20012(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	g = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+44)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = g
	b = Fn19863(m, g+17)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	d = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = Fn20070(m, l0, d, l, b, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[153]))
	if p != 0 {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, _consts[154]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return e
	}
a:
	return 0
b:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = z
	return 0
c:
	return 7
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = b + o
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(f)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	return f
e:
	q = *(*int32)(unsafe.Add(a, _consts[155]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25702016
	u = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = u - r
	v = 25702052
	w = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = w - 1
	goto f
}
func Fn20340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, h, i, j, d, e, k int32
	f = m.G0
	b = f - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn20208(m, g, l1, b+47, b+40)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	switch c {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 6:
		goto a
	case 7:
		goto e
	default:
	}
	if c != 3082 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn20257(m, l0, 8430325, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	m.G0 = b + 48
	return
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if base.B2i32(l2 == d)&base.B2i32(e == l3) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn20257(m, l0, 9228639, b+16)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
b:
	return
}
func Fn20422(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, d, h, k, l, c, e, i, n, o, j, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f&67110912 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = 0
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))))
	if d == h {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[159]))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[159]))))
	if k == l {
		goto b
	}
	c = 0
f:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))))
	if e == i {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[159]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[159]))))
	if n != o {
		goto a
	}
h:
	c = c + 1
	goto f
a:
	return
i:
	p = 171
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j | f
	goto a
c:
	goto i
b:
	b = b + 1
	goto d
e:
	if d != 0 {
		goto b
	}
	j = 268435456
	goto c
g:
	if e != 0 {
		goto h
	}
	j = 536870912
	goto c
}
func Fn20455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, b, n, o, p, q, r, d int32
	var c int64
	_, _ = i, k
	if l1 != 0 {
		goto c
	}
	d = l2
d:
	return d
c:
	if l2 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if (e|f)&536870923 != 536870912 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 1 < uint32(g) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn20515(m, l0, 14106, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn20515(m, l0, 14106, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = Fn19876(m, h, 52)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	o = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(o)
	p = 156
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 545261568
	return b
e:
	return l1
b:
	q = Fn20420(m, l0, 44, l1, l2)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = q
		goto d
	}
a:
	return 0
f:
	return 0
}
func Fn20506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, k, d, e, l, n int32
	var c int64
	_ = l
	f = m.G0
	b = f - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	if l1 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
		h = *(*int32)(unsafe.Add(a, uint32(l1)+60))
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = *(*int32)(unsafe.Add(a, uint32(i)+16))
		k = *(*int32)(unsafe.Add(a, uint32(j)+28))
		if h == k {
			d = l2
		} else {
			d = l2 | 262144
		}
		e = d
	} else {
		e = l2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e | 65536
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b
	l = Fn20489(m, b+60, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn20795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, l, n, g, o, p, q, h, r, b, c, d, i, s, t, u int32
	var e, j, v, k, w int32
	var x, y int64
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int64(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if int64(1)<<(uint(x)%64)&-6148914691236517206 != 0 {
		goto a
	}
	if 2 <= l1 {
		goto c
	}
	k = f
d:
	Fn20006(m, l0, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n != 0 {
		goto e
	}
	g = 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+104))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 4
	r = *(*int32)(unsafe.Add(a, uint32(p+q*20-h)))
	b = 0
	c = l2 + h
	d = 1
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	y = int64(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if int64(1)<<(uint(y)%64)&-6148914691236517206 != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2+b<<2)))
	t = Fn20247(m, s, i, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t^g < 0 {
		goto h
	}
	e = d
i:
	j = d + 1
	if l1 != j {
		b = e
		c = c + 4
		d = j
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2+e<<2)))
	k = v
	goto d
e:
	g = -1
	goto f
b:
	return
h:
	e = b
	goto i
}
func Fn20840(m *base.Module, l0 int32) {
	a := m.M
	var d, i, j, k, l, b, n, o, p, q, r, c, s, e, t, f int32
	var u, v, w, x, g, h, y int32
	_ = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	if 0 <= i {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = l
d:
	if b != 0 {
		goto e
	}
f:
	return
c:
	j = Fn20016(m, l0, 0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto d
	}
a:
	return
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	switch n - 7 {
	case 0:
		goto g
	default:
	case 11:
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < s {
		goto i
	}
	if c != 0 {
		goto b
	}
	f = 0
	g = f
	h = f
j:
	Fn19995(m, l0, h, g, 1, -1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	Fn19997(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn19921(m, o, 8765921, -1, 1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(u+c))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = w
	h = x
	goto j
i:
	if c != 0 {
		goto b
	}
	e = 1
	Fn19995(m, l0, 9355702, e, e, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
}
func Fn20918(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, d, i, c, j, e, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_, _, _ = l, s, u
	f = m.G0
	b = f - 16
	m.G0 = b
	if l1 <= 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = int32(uint32(h)>>2) & 3
	if l1&1 == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[162]))))
	Fn20919(m, l0, l1, l2, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	c = Fn19881(m, 8503743, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = Fn19921(m, k, c, -1, e, -1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[153]))
	if o != 0 {
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, _consts[154]))
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 25702016
	t = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = t - q
	u = 25702052
	v = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = v - 1
	goto e
}
func Fn20961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, h, d, e, f, i, p, q, j, k, l, b, r, s, n int32
	var t, o int32
	var u int64
	if l1 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto a
	}
	b = l
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = s
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l3))) = u
	return 0
a:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return 1
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		goto a
	}
	c = g
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto b
	}
	d = h
	e = l1
h:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f == i {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[159]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[159]))))
	if p != q {
		goto b
	}
j:
	j = 1
	d = d + j
	e = e + j
	goto h
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if k != 0 {
		c = k
		goto g
	}
	goto a
i:
	if f != 0 {
		goto j
	}
	b = c
	goto d
e:
	n = b
	goto f
}
func Fn20981(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, f, i, l, p, s, v, y, B, E, H, K, R, T
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = Fn19911(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = Fn19911(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = Fn19911(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = Fn19911(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = Fn19911(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = Fn19911(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = Fn19911(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	y = Fn19911(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = Fn19911(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	E = Fn19911(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	H = Fn19911(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = Fn19911(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[153]))
	if N != 0 {
		goto d
	}
e:
	V = *(*int32)(unsafe.Add(a, _consts[154]))
	m.T0[V].(func(*base.Module, int32))(m, l0)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto c
	}
a:
	return
d:
	O = *(*int32)(unsafe.Add(a, _consts[155]))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 25702016
	S = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, _consts[156])) = S - P
	T = 25702052
	U = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, _consts[157])) = U - 1
	goto e
}
func Fn21370(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, e, n, o, p, q, f, c, g, h, r, s, t int32
	var d, i, u, v, w, x int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if l&8 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if e != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p <= 0 {
		goto a
	}
	Fn21452(m, l1, l0, 8400765, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	if b != 0 {
		goto f
	}
g:
	x = m.G0
	m.G0 = x + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n <= 0 {
		goto a
	}
	goto e
b:
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if f != 0 {
		goto h
	}
i:
	Fn21687(m, b+4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[163]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto g
h:
	c = b + 36
	g = 0
	h = f
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 0 {
		goto k
	}
	d = h
l:
	i = g + 1
	if uint32(i) < uint32(d) {
		c = c + 28
		g = i
		h = d
		goto j
	}
	goto i
k:
	Fn21294(m, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = t
	goto l
}
func Fn21421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, l, v, e, n, w, f, o, p, x, g, q, y, h int32
	var r, s, z, i, t, A, j, B, C, d, u int32
	k = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l != 0 {
		v = Fn27955(m, l)
		a = m.M
		e = v
	} else {
		e = k
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if n != 0 {
		w = Fn27955(m, n)
		a = m.M
		f = w
	} else {
		f = k
	}
	if f != e {
		d = base.B2i32(uint32(e) < uint32(f))
	} else {
		o = 0
		p = *(*int32)(unsafe.Add(a, uint32(c)+44))
		if p != 0 {
			x = Fn27955(m, p)
			a = m.M
			g = x
		} else {
			g = o
		}
		q = *(*int32)(unsafe.Add(a, uint32(b)+44))
		if q != 0 {
			y = Fn27955(m, q)
			a = m.M
			h = y
		} else {
			h = o
		}
		if h != g {
			d = base.B2i32(uint32(g) < uint32(h))
		} else {
			r = 0
			s = *(*int32)(unsafe.Add(a, uint32(c)+32))
			if s != 0 {
				z = Fn27955(m, s)
				a = m.M
				i = z
			} else {
				i = r
			}
			t = *(*int32)(unsafe.Add(a, uint32(b)+32))
			if t != 0 {
				A = Fn27955(m, t)
				a = m.M
				j = A
			} else {
				j = r
			}
			if j != i {
				d = base.B2i32(uint32(i) < uint32(j))
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(b)+56))
				C = *(*int32)(unsafe.Add(a, uint32(c)+56))
				d = base.B2i32(uint32(C) < uint32(B))
			}
		}
	}
	if d != 0 {
		u = 1
	} else {
		u = -1
	}
	return u
}
func Fn21479(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, h, i, j, k, l, n, o, p, d, q, r, s int32
	var b, e int64
	c = 0
	base.MemoryFill(m, l0+1320, c, int32(104))
	*(*int32)(unsafe.Add(a, uint32(l0)+2252)) = c
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2244)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2200)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+2208)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2216)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2260)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2268)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+2276)) = c
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	g = f & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	i = h & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2224))
	k = *(*int32)(unsafe.Add(a, _consts[163]))
	m.T0[k].(func(*base.Module, int32))(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2224)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2228))
	o = *(*int32)(unsafe.Add(a, _consts[163]))
	m.T0[o].(func(*base.Module, int32))(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	base.MemoryFill(m, l0+2088, d, int32(98))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2228)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2236)) = e
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	r = q & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(r)
	Fn22047(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
}
func Fn21483(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, e, j, k, l, n, c, b, f, o, p, q, r, s, t int32
	var d, g, u, v, w, x, y, z, A int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = e + l<<2
e:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	f = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, o, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = b
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t - 1
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, _consts[163]))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = m.G0
	m.G0 = A + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[w].(func(*base.Module, int32))(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, f, u, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn21570(m *base.Module, l0 int32) {
	a := m.M
	var i, b, c, j, e, f, d, k, l, g, n, o int32
	var h int64
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto c
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == b {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto f
	}
g:
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k - 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		goto a
	}
	m.T0[g].(func(*base.Module, int32, int32))(m, 0, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto i
	}
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto d
	}
c:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	goto b
i:
	return
}
func Fn21594(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, c, j, f, d, k, l, n, o, g, p, q, r int32
	var e int64
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	r = m.G0
	m.G0 = r + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, _consts[163]))
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = e
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j & -5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	goto f
g:
	d = f
i:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	Fn21571(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[163]))
	m.T0[n].(func(*base.Module, int32))(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		d = g
		goto i
	}
	goto h
a:
	return
}
func Fn21601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, g, n, c, o, p, d, h, i, e, f, q, j, r, s int32
	var t, u, k, v int32
	l = m.G0
	b = l - 16
	m.G0 = b
	if l2 != 0 {
		goto e
	}
f:
	c = 23803116
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8000000
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	o = Fn22102(m, b, 9355702, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	d = l1
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto b
	}
	e = i
	f = c + 4
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != q {
		goto i
	}
	r = Fn22103(m, b, e+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = r
j:
	if k == 0 {
		d = d + 1
		goto g
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	m.G0 = b + 16
	return v
e:
	g = 23803136
	if l0 == 0 {
		c = g
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if n&4 == 0 {
		c = g
		goto c
	}
	goto f
a:
	return 0
b:
	t = Fn22102(m, b, d, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = t
	goto j
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		e = j
		f = f + 4
		goto h
	}
	goto b
	goto b
}
func Fn21656(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, v, U, V, W, E, X, ak, al, Y, F, Z, aa, am, ab, i int32
	var an, j, ao, G, e, H, k, ap, aq, w, ar, l, as, at, x, au int32
	var b, av, aw, ax, ay, I, J, az, K, L, aA, aB, t, f, N, O int32
	var n, aC, aD, y, aE, o, aF, aG, z, aH, p, aI, aJ, aK, aL, P int32
	var aM, A, aN, aO, aP, aQ, ac, ad, aR, ae, aS, u, d, aT, aU, aV int32
	var Q, g, R, q, aW, aX, B, aY, r, aZ, a0, C, a1, c, a2, a3 int32
	var a4, a5, S, af, a6, a7, D int32
	var h, ag, a8, a9, ba, bb, ah, bc, bd, s, ai, be, bf, aj int64
	if 11 < uint32(l1) {
		goto a
	}
	T = l0 + 1868
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if 11 < uint32(v) {
		goto k
	}
	U = l0 + 1856
	if l1 != v {
		goto o
	}
	X = T
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1+U))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ak)
k:
	if l0 != 0 {
		goto q
	}
	Y = 0
r:
	if Y&1 == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F == 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if base.B2i32(uint32(Z) <= 11)&base.B2i32(Z == v) == 0 {
		goto s
	}
t:
	if l0 != 0 {
		goto u
	}
	ac = 0
v:
	if ac&1 != 0 {
		goto a
	}
	ad = F + 208
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	s = *(*int64)(unsafe.Add(a, uint32(l0+aR<<3)+1760))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	aS = m.G0
	u = aS - 32
	d = l0 + 1728
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	aV = aU | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(aV)
	if ae != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	D = d
c:
	*(*int32)(unsafe.Add(a, uint32(ad))) = D
a:
	return
o:
	V = v
x:
	W = V + U
	E = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if 12 <= uint32(E) {
		goto k
	}
	if l1 != E {
		V = E
		goto x
	}
	X = W
	goto p
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1756)))
	Y = al
	goto r
s:
	aa = F + 208
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1756)))
	if am&1 != 0 {
		goto y
	}
z:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if 11 < uint32(aP) {
		goto a
	}
	goto t
y:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	i = l0 + 1728
	an = m.G0
	j = an - 32
	m.G0 = j
	if ab == 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if ao&1 == 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	G = j
	e = ab
	H = j
l:
	ag = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if h < ag {
		goto A
	}
	if h <= ag {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l == 0 {
		goto d
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if h <= a9 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	at = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if at == 0 {
		b = l
		goto e
	}
	x = l
C:
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = x
	au = *(*int32)(unsafe.Add(a, uint32(x+4)))
	G = x
	e = au
	goto l
b:
	m.G0 = j + 32
	goto z
e:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	ba = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if ba != h {
		goto b
	}
	if b != i {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K != 0 {
		goto E
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L == 0 {
		goto F
	}
	if L != 0 {
		goto G
	}
	P = 0
H:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aM
	A = P
f:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	aO = aN & 254
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(aa))) = A
	goto b
I:
	b = e
	goto e
d:
	goto I
A:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto d
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if a8 <= h {
		goto J
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if aq == 0 {
		b = k
		goto e
	}
	w = k
K:
	*(*int32)(unsafe.Add(a, uint32(H))) = w
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	e = ar
	H = w
	goto l
J:
	w = e
	goto K
B:
	x = e
	goto C
D:
	I = b
L:
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J == 0 {
		goto b
	}
	if J != i {
		I = J
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	A = b
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bb = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(K))) = bb
	A = K
	goto f
F:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = aA
	goto f
G:
	aB = m.G0
	t = aB - 32
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	f = L
	N = t
	O = t
m:
	ah = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if h < ah {
		goto M
	}
	if h <= ah {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o == 0 {
		goto g
	}
	bd = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if h <= bd {
		goto N
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aG == 0 {
		p = o
		goto h
	}
	z = o
O:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = z
	aH = *(*int32)(unsafe.Add(a, uint32(z+4)))
	f = aH
	N = z
	goto m
h:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(O))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aL
	P = p
	goto H
P:
	p = f
	goto h
g:
	goto P
M:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto g
	}
	bc = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if bc <= h {
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if aD == 0 {
		p = n
		goto h
	}
	y = n
R:
	*(*int32)(unsafe.Add(a, uint32(O))) = y
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	f = aE
	O = y
	goto m
Q:
	y = f
	goto R
N:
	z = f
	goto O
u:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1756)))
	ac = aQ
	goto v
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(R))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a5
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if aj == s {
		goto S
	}
	if s < aj {
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	D = d
	goto c
j:
	c = g
	goto i
w:
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	Q = u
	g = ae
	R = u
n:
	ai = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if s < ai {
		goto U
	}
	if s <= ai {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r == 0 {
		goto j
	}
	bf = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if s <= bf {
		goto V
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a0 == 0 {
		c = r
		goto i
	}
	C = r
W:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = C
	a1 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	Q = C
	g = a1
	goto n
U:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 0 {
		goto j
	}
	be = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if be <= s {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if aX == 0 {
		c = q
		goto i
	}
	B = q
Y:
	*(*int32)(unsafe.Add(a, uint32(R))) = B
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	g = aY
	R = B
	goto n
X:
	B = g
	goto Y
V:
	C = g
	goto W
S:
	S = c
Z:
	af = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if af != 0 {
		S = af
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = d
	D = c
	goto c
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	D = d
	goto c
}
func Fn22007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, p, b, q, r, j, s, t, k, l, u, f, d, n, v, g int32
	var e, w, o, h, x, y, c, z int32
	i = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l5))) = i
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+36))
	j = Fn21684(m, l0, r, l2, l3, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if j != 0 {
		c = j
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = 0
	l = Fn22008(m, l0, l1, t, l4, k, 0, k, b+8, l5)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if l != 81 {
		c = l
		goto a
	}
	f = 6
	d = *(*int32)(unsafe.Add(a, uint32(l0)+1704))
	if d == 0 {
		c = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if n == v {
		goto c
	}
	g = d
d:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		c = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if w != n {
		g = e
		goto d
	}
	o = g
	h = e
e:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	Fn22001(m, l0, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = f
a:
	Fn21687(m, b+12)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 16
		return c
	}
b:
	return 0
c:
	o = l0 + 1704
	h = d
	goto e
}
func Fn22072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, w, k, x, y, b, z, c, l, f, d, n, g, h, o, A int32
	var B, C, p, q, r, s, D, i, t, u, E, F, e, G, H, I int32
	var J, K, L, j, N int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto g
	}
	k = 2
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if x != 23808756 {
		j = k
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[164]))
	if y == 0 {
		j = k
		goto c
	}
	b = Fn21677(m, 9119441)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[164]))
	if b == 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	l = c
	f = 25519140
h:
	d = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if n != 0 {
		goto i
	}
	s = d
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	i = base.B2i32(D == 0)
e:
	if i == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	e = E
b:
	*(*int32)(unsafe.Add(a, _consts[11])) = e
	G = *(*int32)(unsafe.Add(a, _consts[163]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = K
c:
	N = m.G0
	m.G0 = N + 32
	return j
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	F = *(*int32)(unsafe.Add(a, _consts[164]))
	e = F
	goto b
d:
	i = base.B2i32(b|d == 0)
	goto e
i:
	g = b + 1
	h = d
	o = n
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[165]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[165]))))
	if A != C {
		goto m
	}
	p = 1
	q = h + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r != 0 {
		g = g + p
		h = q
		o = r
		goto l
	}
	s = q
	goto j
m:
	i = 0
	goto e
k:
	t = f + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		l = u
		f = t
		goto h
	}
	goto f
	goto f
}
func Fn22073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, w, k, x, y, b, z, c, l, f, d, n, g, h, o, A int32
	var B, C, p, q, r, s, D, i, t, u, E, F, e, G, H, I int32
	var J, K, L, j, N int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto g
	}
	k = 2
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if x != 23808756 {
		j = k
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[164]))
	if y == 0 {
		j = k
		goto c
	}
	b = Fn21677(m, 9119441)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[164]))
	if b == 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	l = c
	f = 25519140
h:
	d = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if n != 0 {
		goto i
	}
	s = d
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	i = base.B2i32(D == 0)
e:
	if i == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	e = E
b:
	*(*int32)(unsafe.Add(a, _consts[11])) = e
	G = *(*int32)(unsafe.Add(a, _consts[163]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+44))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = K
c:
	N = m.G0
	m.G0 = N + 32
	return j
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	F = *(*int32)(unsafe.Add(a, _consts[164]))
	e = F
	goto b
d:
	i = base.B2i32(b|d == 0)
	goto e
i:
	g = b + 1
	h = d
	o = n
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[165]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[165]))))
	if A != C {
		goto m
	}
	p = 1
	q = h + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r != 0 {
		g = g + p
		h = q
		o = r
		goto l
	}
	s = q
	goto j
m:
	i = 0
	goto e
k:
	t = f + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		l = u
		f = t
		goto h
	}
	goto f
	goto f
}
func Fn22074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, v, w, x, y, b, z, c, l, g, d, n, h, i, o, A int32
	var B, C, p, q, r, s, D, j, t, u, E, F, e, G, H, I int32
	var J, K, L, k, N int32
	f = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < f {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if x != 23808756 {
		k = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[164]))
	if y == 0 {
		k = f
		goto c
	}
	b = Fn21677(m, 9119441)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[164]))
	if b == 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	l = c
	g = 25519140
h:
	d = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if n != 0 {
		goto i
	}
	s = d
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	j = base.B2i32(D == 0)
e:
	if j == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	e = E
b:
	*(*int32)(unsafe.Add(a, _consts[11])) = e
	G = *(*int32)(unsafe.Add(a, _consts[163]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+48))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = K
c:
	N = m.G0
	m.G0 = N + 32
	return k
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	F = *(*int32)(unsafe.Add(a, _consts[164]))
	e = F
	goto b
d:
	j = base.B2i32(b|d == 0)
	goto e
i:
	h = b + 1
	i = d
	o = n
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[165]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[165]))))
	if A != C {
		goto m
	}
	p = 1
	q = i + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		h = h + p
		i = q
		o = r
		goto l
	}
	s = q
	goto j
m:
	j = 0
	goto e
k:
	t = g + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		l = u
		g = t
		goto h
	}
	goto f
	goto f
}
func Fn22075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, v, w, x, y, b, z, c, l, g, d, n, h, i, o, A int32
	var B, C, p, q, r, s, D, j, t, u, E, F, e, G, H, I int32
	var J, K, L, k, N int32
	f = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < f {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if x != 23808756 {
		k = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[164]))
	if y == 0 {
		k = f
		goto c
	}
	b = Fn21677(m, 9119441)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[164]))
	if b == 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	l = c
	g = 25519140
h:
	d = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if n != 0 {
		goto i
	}
	s = d
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	j = base.B2i32(D == 0)
e:
	if j == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	e = E
b:
	*(*int32)(unsafe.Add(a, _consts[11])) = e
	G = *(*int32)(unsafe.Add(a, _consts[163]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+52))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = K
c:
	N = m.G0
	m.G0 = N + 32
	return k
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	F = *(*int32)(unsafe.Add(a, _consts[164]))
	e = F
	goto b
d:
	j = base.B2i32(b|d == 0)
	goto e
i:
	h = b + 1
	i = d
	o = n
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[165]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[165]))))
	if A != C {
		goto m
	}
	p = 1
	q = i + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		h = h + p
		i = q
		o = r
		goto l
	}
	s = q
	goto j
m:
	j = 0
	goto e
k:
	t = g + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		l = u
		g = t
		goto h
	}
	goto f
	goto f
}
func Fn22235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var d, c, g, h, i, b, j, q, k, l, e, n, o, f, p int32
	d = l4
	c = l5
	g = l6
	h = l7
	i = l8
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(l1)+26)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	b = 255
	j = c & b
	Fn22156(m, l0, l2, l3, d&b, j, g&b, h&b, i&b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if j == 3 {
		goto c
	}
	k = c & 2
	l = k | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(l)
	if c&4 == 0 {
		n = l
		goto d
	}
	e = k + 2
e:
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(e)
	n = e
d:
	o = n * d
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(o)
	f = o & 255
	if 8 <= uint32(f) {
		goto f
	}
	p = int32(uint32(l2*f+7) >> 3)
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p
a:
	return
b:
	return
c:
	e = 1
	goto e
f:
	p = int32(uint32(f)>>3) * l2
	goto g
}
func Fn22292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, p, e, f, g, q, r, h, k, b, s, i, c, t int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			p = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				k = j
				b = r
				for {
					s = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
					i = 4095
					c = 2
					t = *(*int32)(unsafe.Add(a, uint32(d+s&i<<(uint(c)%32))+uint32(_consts[166])))
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u&i<<(uint(c)%32))+uint32(_consts[167])))
					w = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w&i<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(y)
					l = k - 1
					if l != 0 {
						h = h + c
						k = l
						b = b + 6
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, p, e, f, g, q, r, h, k, b, s, i, c, t int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			p = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				k = j
				b = r
				for {
					s = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
					i = 4095
					c = 2
					t = *(*int32)(unsafe.Add(a, uint32(d+s&i<<(uint(c)%32))+uint32(_consts[166])))
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u&i<<(uint(c)%32))+uint32(_consts[167])))
					w = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w&i<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(y)
					l = k - 1
					if l != 0 {
						h = h + c
						k = l
						b = b + 8
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, p, e, f, g, q, r, h, k, b, s, i, c, t int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			p = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				k = j
				b = r
				for {
					s = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
					i = 4095
					c = 2
					t = *(*int32)(unsafe.Add(a, uint32(d+s&i<<(uint(c)%32))+uint32(_consts[166])))
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u&i<<(uint(c)%32))+uint32(_consts[167])))
					w = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w&i<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(y)
					l = k - 1
					if l != 0 {
						h = h + c
						k = l
						b = b + 6
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, p, e, f, g, q, r, h, k, b, s, i, c, t int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			p = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				k = j
				b = r
				for {
					s = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
					i = 4095
					c = 2
					t = *(*int32)(unsafe.Add(a, uint32(d+s&i<<(uint(c)%32))+uint32(_consts[166])))
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u&i<<(uint(c)%32))+uint32(_consts[167])))
					w = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w&i<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(y)
					l = k - 1
					if l != 0 {
						h = h + c
						k = l
						b = b + 8
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, p, e, f, g, q, r, h, k, b, s, i, c, t int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			p = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				q = *(*int32)(unsafe.Add(a, uint32(e)))
				r = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				h = r
				k = j
				b = q + 6
				for {
					s = int32(*(*uint16)(unsafe.Add(a, uint32(b-4))))
					i = 4095
					c = 2
					t = *(*int32)(unsafe.Add(a, uint32(d+s&i<<(uint(c)%32))+uint32(_consts[166])))
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b-c))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u&i<<(uint(c)%32))+uint32(_consts[167])))
					w = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w&i<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(y)
					l = k - 1
					if l != 0 {
						h = h + c
						k = l
						b = b + 8
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, p, e, f, g, q, r, h, k, b, s, i, c, t int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			p = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				q = *(*int32)(unsafe.Add(a, uint32(e)))
				r = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				h = r
				k = j
				b = q + 6
				for {
					s = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
					i = 4095
					c = 2
					t = *(*int32)(unsafe.Add(a, uint32(d+s&i<<(uint(c)%32))+uint32(_consts[166])))
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b-c))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u&i<<(uint(c)%32))+uint32(_consts[167])))
					w = int32(*(*uint16)(unsafe.Add(a, uint32(b-4))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w&i<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(y)
					l = k - 1
					if l != 0 {
						h = h + c
						k = l
						b = b + 8
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22353(m *base.Module, l0 int32) {
	a := m.M
	var i, j, k, l, c, d, n, o, e, p, q, r, s, t, u, b int32
	var f, v, g, w, x, y, h, z, A int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if l != 0 {
		goto c
	}
	c = 15009
d:
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	o = base.I32_rem_u_s(d, n)
	if o != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < u {
		goto g
	}
a:
	A = m.G0
	m.G0 = A + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = 15008
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 129
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto f
	}
	return
g:
	b = 52
	f = 0
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	g = v + b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	y = base.I32_div_u_s(w, x)
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g-40))) = 15010
	h = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h < z {
		b = b + 4
		f = h
		goto h
	}
	goto a
	goto a
}
func Fn22364(m *base.Module, l0 int32) {
	a := m.M
	var i, j, k, l, c, d, n, o, e, p, q, r, s, t, u, b int32
	var f, v, g, w, x, y, h, z, A int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if l != 0 {
		goto c
	}
	c = 15020
d:
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	o = base.I32_rem_u_s(d, n)
	if o != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < u {
		goto g
	}
a:
	A = m.G0
	m.G0 = A + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = 15019
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 127
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto f
	}
	return
g:
	b = 52
	f = 0
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	g = v + b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	y = base.I32_div_u_s(w, x)
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g-40))) = 15021
	h = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h < z {
		b = b + 4
		f = h
		goto h
	}
	goto a
	goto a
}
func Fn22375(m *base.Module, l0 int32) {
	a := m.M
	var i, j, k, l, c, d, n, o, e, p, q, r, s, t, u, b int32
	var f, v, g, w, x, y, h, z, A int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if l != 0 {
		goto c
	}
	c = 15031
d:
	*(*int32)(unsafe.Add(a, uint32(k)+92)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	o = base.I32_rem_u_s(d, n)
	if o != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < u {
		goto g
	}
a:
	A = m.G0
	m.G0 = A + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = 15030
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 127
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto f
	}
	return
g:
	b = 52
	f = 0
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	g = v + b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	y = base.I32_div_u_s(w, x)
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g-40))) = 15032
	h = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h < z {
		b = b + 4
		f = h
		goto h
	}
	goto a
	goto a
}
func Fn22866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, s, b, t, d, j, k, l, e, f, u, n, o, g, p, v int32
	var q, h, r, c int32
	i = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < t {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+107)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0)+118)))
	if j != 0 {
		goto c
	}
d:
	if d <= 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = 0
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	n = f - int32(uint32(u)>>3)&15
	o = e + n
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	if base.B2i32(n < f)^base.B2i32(o < e) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = f
a:
	m.G0 = b + 16
	return c
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = 7
	h = base.I32_rem_s(v, q)
	if h < 0 {
		goto e
	}
	r = h
f:
	c = r
	goto a
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	p = g + -1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = p
	if 1^base.B2i32(p < g) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = 0
	goto a
c:
	k = 0
	if k < d {
		goto h
	}
	l = k
i:
	if l < j {
		goto g
	}
	goto d
h:
	l = d
	goto i
e:
	r = h + q
	goto f
}
func Fn23218(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, b, e, o, p, f, g, h, i, q, r, s, d, t, j int32
	var k, u, v, l, w, x int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < n {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if b != 0 {
		goto b
	}
	if c <= 0 {
		goto b
	}
	e = c - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = e
	h = e
	i = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = i
	d = h
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j != 0 {
		goto e
	}
	k = l0 + 4
f:
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(d<<1+k))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if j != 0 {
		goto g
	}
	l = l0 + 84
h:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l+d))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = x - 1
a:
	return
i:
	q = Fn23213(m, l0, b, 1, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < s {
		goto a
	}
	d = q
	goto d
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p != 0 {
		goto k
	}
	f = 40
l:
	g = c + b
	if f-g <= 0 {
		goto i
	}
	h = g
	i = b + 1
	goto c
k:
	f = o
	goto l
j:
	return
e:
	k = t
	goto f
g:
	l = v
	goto h
}
func Fn23491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, F, o, p, h, q, e, G, j, k, H, l, r, b, s, t int32
	var u, d, c, v, w, I, x, y, z, i, g, A, B, J, C, D int32
	var E, n int32
	f = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if o < f {
		goto e
	}
	p = o >> 5
f:
	if p <= 0 {
		n = f
		goto b
	}
	h = f
	q = f
	e = f
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if j < 0 {
		goto h
	}
	k = j >> 5
i:
	if uint32(k) <= uint32(e) {
		d = 65535
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j&2 != 0 {
		goto j
	}
	l = H
k:
	r = l + e<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if b&63488 != 55296 {
		d = b
		goto a
	}
	if b&1024 == 0 {
		goto l
	}
	if e <= 0 {
		d = b
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(r-2))))
	if u&64512 != 55296 {
		d = b
		goto a
	}
	d = b + u<<10 - 56613888
a:
	c = d
m:
	switch q - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	v = 39
	i = base.B2i32(c == v)
	g = h + base.B2i32(c != v)
c:
	if uint32(c) < 65536 {
		goto q
	}
	A = 2
r:
	B = A + e
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if C < 0 {
		goto s
	}
	D = C >> 5
t:
	if B < D {
		h = g
		q = i
		e = B
		goto g
	}
	E = 1
	if uint32(E) < uint32(i-E) {
		n = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	n = g
b:
	return n
e:
	p = F
	goto f
h:
	k = G
	goto i
j:
	l = l0 + 6
	goto k
l:
	s = e + 1
	if s == k {
		d = b
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l+s<<1))))
	if t&64512 != 56320 {
		d = b
		goto a
	}
	c = b<<10 + t - 56613888
	goto m
d:
	i = z
	g = h + 1
	goto c
p:
	if c == 39 {
		goto u
	}
	y = 3
v:
	z = y
	goto d
o:
	I = base.B2i32(c != 39)
	if c != 39 {
		goto w
	}
	x = 3
x:
	i = x
	g = h + I
	goto c
n:
	if c != 39 {
		goto y
	}
	w = 0
z:
	z = w
	goto d
y:
	w = 2
	goto z
w:
	x = 2
	goto x
u:
	y = 2
	goto v
q:
	A = 1
	goto r
s:
	D = J
	goto t
}
func Fn23884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, p, e, f, g, h, d, q, i, r, j, k, s, t int32
	var u, v, w, x, y, l, c, z int32
	n = m.G0
	b = n - 16
	m.G0 = b
	if uint32(l2) < 5 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch o {
	case 0:
		g = 9355702
		goto c
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = Fn26784(m, 0, h, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 23915264
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < r {
		c = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	k = Fn23885(m, d, l1, j, l3, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < t {
		c = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u <= 0 {
		goto i
	}
	v = Fn27948(m, 8641395, l1)
	a = m.M
	if v == 0 {
		c = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	w = Fn23885(m, d, 8641395, j, l3, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < y {
		goto j
	}
	l = w
k:
	c = l
b:
	if d != 0 {
		goto l
	}
e:
	m.G0 = b + 16
	return c
c:
	h = g
	goto d
g:
	g = l0 + 19
	goto c
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if e != 0 {
		goto m
	}
	f = 9355702
n:
	h = f
	goto d
m:
	f = e
	goto n
a:
	return 0
i:
	c = k
	goto b
j:
	l = 23915264
	goto k
l:
	Fn26767(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn23965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, t, c, u, v, b, w, g, x, d, j, k, y, l, z, n int32
	var A, o, h, B, i, p, C, q, D, E, r, F, e, G, H, s int32
	_ = G
	f = 0
	t = m.G0
	c = t - 80
	m.G0 = c
	if l0 == f {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = v
	b = c + 12
	w = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	g = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if g == 0 {
		goto c
	}
	d = Fn26892(m, g)
	a = m.M
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if d <= 1023 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	k = j | -32
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if l&1 != 0 {
		goto g
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if n&1 != 0 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = base.I32_extend16_s(l)
	if o < 0 {
		goto h
	}
	h = o >> 5
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = base.I32_extend16_s(n)
	if i < 0 {
		goto j
	}
	p = i >> 5
k:
	if h != p {
		e = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i&2 != 0 {
		goto l
	}
	q = C
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if E&2 != 0 {
		goto n
	}
	r = D
o:
	F = Fn27942(m, r, q, h<<1)
	a = m.M
	e = base.B2i32(base.B2i32(F == 0) != 0)
a:
	G = Fn26647(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto p
	}
	s = e
q:
	m.G0 = c + 80
	return s & 1
b:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	s = u
	goto q
c:
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(x)
	goto f
d:
	k = j&31 | d<<5
	goto e
g:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	e = z
	goto a
h:
	h = A
	goto i
j:
	p = B
	goto k
l:
	q = l1 + 6
	goto m
n:
	r = c + 18
	goto o
p:
	return 0
}
func Fn24000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, u, j, v, w, x, y, z, A, f, B, k, l, C, D, E int32
	var F, n, c, b, G, g, o, H, p, h, I, J, d, q, e, K int32
	var L, N, r, O, P, Q, R, S, T, s, i, U int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto f
	}
	j = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+28))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto g
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(z) < 32 {
		n = j
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	f = Fn24681(m, l1, l0+4, A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if k < 0 {
		goto h
	}
	l = k >> 5
i:
	if f != l {
		n = f
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C + f
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+32))
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
d:
	U = m.G0
	m.G0 = U + 32
	return i
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	s = j
j:
	i = s
	goto d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if g < 0 {
		goto k
	}
	o = g >> 5
l:
	if uint32(o) <= uint32(c) {
		d = 65535
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g&2 != 0 {
		goto m
	}
	p = H
n:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+p))))
	if h&64512 != 55296 {
		d = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I <= c+1 {
		d = h
		goto b
	}
	J = Fn26664(m, b, c)
	a = m.M
	e = J
o:
	if e == -1 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	L = Fn26551(m, K, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto e
	}
	if uint32(e) < 65536 {
		goto p
	}
	r = 2
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = O + r
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	m.T0[Q].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = 0
	goto d
h:
	l = B
	goto i
e:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = base.B2i32(S-T == n)
	goto j
b:
	if d&63488 == 55296 {
		goto r
	}
	q = d
s:
	e = q
	goto o
k:
	o = G
	goto l
m:
	p = b + 6
	goto n
r:
	q = -1
	goto s
p:
	r = 1
	goto q
}
func Fn24089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	a := m.M
	var g, h, i, j, k, v, c int64
	var w, b, x, f, l, y, n, z, d, o, A, e, p, q, r, B int32
	var C, s, D, t, E, F, G, H, u int32
	g = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < x {
		c = g
		goto a
	}
	if 12 <= uint32(l2) {
		goto b
	}
	e = l1
c:
	h = base.I64_extend_i32_s(e) - 1
	p = e << 3
	q = p + 21
	r = 33
	if 0 <= q {
		goto d
	}
	C = base.I32_div_s(p+22, r)
	s = C - 1
e:
	i = h*365 + base.I64_extend_i32_s(s)
	D = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if D != 0 {
		goto f
	}
	t = 0
g:
	if t < e {
		goto h
	}
	j = i
i:
	k = j + 1948319
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		c = k
		goto a
	}
	v = int64(*(*int16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[170]))))
	c = k + v
a:
	m.G0 = b + 16
	return c
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = g
	goto a
b:
	f = 12
	l = b + 8
	if 0 <= l2 {
		goto k
	}
	n = 1
	z = base.I32_div_s(l2+n, f)
	d = z - n
l:
	if l != 0 {
		goto m
	}
n:
	o = l1 + d
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	if base.B2i32(d < 0)^base.B2i32(o < l1) != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = A
	goto c
k:
	y = base.I32_div_s(l2, f)
	d = y
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l))) = l2 - f*d
	goto n
d:
	B = base.I32_div_s(q, r)
	s = B
	goto e
f:
	t = 1502
	goto g
h:
	E = Fn24085(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto o
	}
	G = Fn26551(m, E, base.I32_wrap_i64(h))
	a = m.M
	H = m.ExcPending
	if H == 0 {
		j = i - base.I64_extend_i32_u(base.B2i32(G != 0))
		goto i
	}
o:
	return 0
}
func Fn24177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, d, k, l, n, e, o, p, c, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(l1) <= 55295 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		i = int32(*(*uint16)(unsafe.Add(a, uint32(h+int32(uint32(l1)>>4)&268435454))))
		c = l1&31 + i<<2
	} else {
		if uint32(l1) <= 65535 {
			j = *(*int32)(unsafe.Add(a, uint32(b)))
			if uint32(l1) < 56320 {
				d = 640
			} else {
				d = 0
			}
			k = int32(*(*uint16)(unsafe.Add(a, uint32(j+d+int32(uint32(l1)>>4)&268435454))))
			c = l1&31 + k<<2
		} else {
			if 1114111 < uint32(l1) {
				c = 128
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(b)+32))
				if l <= l1 {
					n = *(*int32)(unsafe.Add(a, uint32(b)+36))
					c = n
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(b)))
					o = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>10)&4194302)+uint32(_consts[171]))))
					p = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>4)&126+o<<1))))
					c = l1&31 + p<<2
				}
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(g+c<<2)))
	return q
}
func Fn24418(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, e, q, r, s, t, u, f, v, c, j, k, w, g, x int32
	var l, h, d, i, y, n, o, z, A, B, C, D int32
	_, _ = z, C
	p = m.G0
	b = p - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if e != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if g != 0 {
		goto d
	}
e:
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
b:
	m.G0 = b + 16
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	u = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	f = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if f == 0 {
		goto f
	}
	c = Fn26892(m, f)
	a = m.M
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if c <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	k = j | -32
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	goto b
a:
	return
f:
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(v)
	goto i
g:
	k = j&31 | c<<5
	goto h
j:
	C = Fn26641(m, l0, h+4, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l != 0 {
		goto k
	}
l:
	z = Fn26647(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
k:
	h = l
	d = l2
	i = g + 4
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+121)))
	if y != 0 {
		goto n
	}
	n = d
o:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if o != 0 {
		h = o
		d = n
		i = i + 4
		goto m
	}
	goto l
n:
	if d == 0 {
		goto j
	}
	n = d - 1
	goto o
}
func Fn24539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, q, a, h, f, r, d, i, s, g, j, k, l, n, t, u int32
	var o, v, p, e int32
	c = 0
	q = m.G0
	a = q - 32
	m.G0 = a
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	f = base.I32_extend16_s(h)
	if h&17 != 0 {
		d = c
		goto b
	}
	if f&2 != 0 {
		d = l1 + 6
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	d = r
b:
	if l3 < 0 {
		e = c
		goto a
	}
	i = 0
	s = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if f < i {
		goto c
	}
	g = f >> 5
d:
	if base.B2i32(d == i)&base.B2i32(g != 0) != 0 {
		e = c
		goto a
	}
	if l3 != 0 {
		goto e
	}
	j = 1
f:
	if j == 0 {
		e = c
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+31)) = uint8(k)
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	if l2 != 0 {
		goto g
	}
	l = k
h:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l
	if l2 != 0 {
		goto i
	}
	n = a + 31
j:
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = n
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23935064
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 0
	Fn24537(m, l0, d, g, a+8, a+4)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(a)+20))
	o = 0
	v = *(*int32)(unsafe.Add(b, uint32(a)+4))
	if v <= o {
		goto l
	}
	p = o
m:
	e = p
a:
	m.G0 = a + 32
	return e
c:
	g = s
	goto d
e:
	j = l2
	goto f
g:
	l = l3
	goto h
i:
	n = l2
	goto j
k:
	return 0
l:
	p = u
	goto m
}
func Fn24560(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u int32
	var v, d int64
	c = Fn25405(m, 136)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	return c
a:
	return 0
b:
	b = Fn24055(m, c, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23935296
	if l0 != b {
		goto d
	}
e:
	goto c
d:
	Fn24695(m, b, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(h)
	v = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+69)))
	*(*uint16)(unsafe.Add(a, uint32(b)+69)) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	*(*uint8)(unsafe.Add(a, uint32(b)+86)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	goto e
}
func Fn24583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, c, d, e, f, l, n, g, o, p, h, q, b, r, i, s int32
	var t, u, v, j, w, x, y, z, A, B, C, D, E, F int32
	_, _, _, _ = x, z, C, E
	k = m.G0
	c = k - 144
	m.G0 = c
	d = l0 + l1<<6
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if e&1 != 0 {
		goto c
	}
	f = e & 30
d:
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(f)
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l <= 0 {
		goto e
	}
f:
	m.G0 = c + 144
	return
c:
	f = 2
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = Fn26638(m, c+80, n, -1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	h = Fn26376(m, p, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
b:
	E = Fn26647(m, g)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto f
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23936664
	b = c + 16
	r = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		goto h
	}
	t = 136
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	j = Fn26376(m, v, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	Fn26629(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26647(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(s)
	goto i
j:
	x = Fn26654(m, d, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26647(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, n, b, o, i, p, q, r, d, s, c, t, j, u, f, k int32
	var l, v, w, x, y, z, A, g, e, B, C, D, E, F, G, H int32
	var I int32
	_, _ = y, H
	h = 0
	n = m.G0
	b = n - 144
	m.G0 = b
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24307284
	i = Fn12103(m, l4, 23915624, 23892336, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l3 != 0 {
		g = l4
		e = h
		goto b
	}
	if i == 0 {
		g = l4
		e = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d = m.T0[r].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23937844
	c = b + 16
	t = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if j == 0 {
		goto d
	}
	f = Fn26892(m, j)
	a = m.M
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if f <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	l = k | -32
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 1
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+184))
	m.T0[w].(func(*base.Module, int32, int32))(m, d, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26647(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	g = d
	e = d
b:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+80))
	m.T0[C].(func(*base.Module, int32, int32, int32, int32))(m, g, l0, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.T0[F].(func(*base.Module, int32))(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = Fn26647(m, b+80)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = b + 144
		return
	}
a:
	return
d:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(u)
	goto g
e:
	l = k&31 | f<<5
	goto f
}
func Fn24710(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, c, l, n, o, b, p, q, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[172]))
	if f == 2 {
		goto c
	}
	g = Fn26496(m, 25704876)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	Fn24711(m, 0, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[173])) = j
	Fn26497(m, 25704876)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[174]))
	o = *(*int32)(unsafe.Add(a, _consts[175]))
	b = Fn25405(m, 124)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
b:
	return 0
c:
	c = *(*int32)(unsafe.Add(a, _consts[173]))
	if c <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return 0
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328000
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 23938576
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	return b
}
func Fn24726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, b, t, j, u, k, c, e, v, w, x, y, l, z, f int32
	var g, h, i, n, o, p, q, A, r int32
	d = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s <= d {
		goto d
	}
	r = d
e:
	return r
d:
	b = Fn25405(m, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23938716
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k < j {
		goto g
	}
	c = k >> 5
h:
	e = Fn25405(m, c<<1+2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto i
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if l&17 != 0 {
		f = d
		goto b
	}
	if l&2 != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = z
b:
	if c <= 0 {
		goto c
	}
	g = e
	h = f
	i = c
k:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(n)
	if n == 0 {
		goto c
	}
	o = 2
	p = 1
	if uint32(p) < uint32(i) {
		g = g + o
		h = h + o
		i = i - p
		goto k
	}
c:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*uint16)(unsafe.Add(a, uint32(A+c<<1))) = uint16(q)
	r = b
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	return 0
g:
	c = u
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
j:
	f = l0 + 6
	goto b
}
func Fn25119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, c, q, e, i, r, s, t, f, j, u, k, l, v, w, x int32
	var g, y, z, A, B, b, C, D, E, n, h, F, G, H, d, I int32
	var J, K, L, o int32
	_, _, _ = A, D, K
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if i&1 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = base.I32_extend16_s(i)
	if f < 0 {
		goto f
	}
	j = f >> 5
g:
	if j == 0 {
		goto b
	}
	u = f & 30
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(u)
b:
	if e <= 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 0
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if v <= l {
		g = l
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w+0)))
	g = x
h:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == 1 {
		goto c
	}
	b = 1
i:
	C = 10
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(C)
	D = Fn26628(m, l1, c+14, 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 0
	if b < h {
		d = h
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if F <= b {
		d = h
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G+b<<2)))
	d = H
d:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = b + 1
	if e != o {
		b = o
		goto i
	}
c:
	m.G0 = c + 16
	return l1
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if r&1 != 0 {
		goto j
	}
k:
	goto b
j:
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(s)
	goto k
f:
	j = t
	goto g
a:
	return 0
}
func Fn25214(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, g, b, x, c, h, y, z, i, d, j, A, k, l int32
	var B, n, o, C, p, q, e, D, E, F, r, f, G, H, I, s int32
	var J, K, L, N, O, P, t, Q, R, S, T, U, V, W int32
	_ = T
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto d
	}
	if l0 != 0 {
		goto e
	}
f:
	W = m.G0
	m.G0 = W + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch w - 3 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if t != 0 {
		goto j
	}
c:
	T = Fn26647(m, l0+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn24872(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.T0[O].(func(*base.Module, int32))(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto b
	}
	J = Fn25121(m, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn24872(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32))(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if g == 0 {
		goto b
	}
	b = g
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x == 0 {
		goto k
	}
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c < h {
		goto m
	}
	e = c
n:
	if e != 0 {
		goto o
	}
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if r != 0 {
		b = r
		goto l
	}
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(0+y)))
	i = h - 1
	if i != 0 {
		goto q
	}
	q = i
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	e = z
	goto n
q:
	d = c
	j = c
s:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = A + d
	l = 4
	B = *(*int32)(unsafe.Add(a, uint32(k+l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	n = 1
	o = j + n
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = C - n
	if o < p {
		d = d + l
		j = o
		goto s
	}
	q = p
	goto r
o:
	D = Fn25121(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn24872(m, D)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto p
	}
a:
	return
j:
	Q = Fn26540(m, t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn24872(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, n, c, e, o, i, f, j, k, p, q, r, s, t, d int32
	var u, v, w, l, x, g int32
	_ = v
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == n {
		goto e
	}
f:
	d = Fn25405(m, 64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(x+l<<2))) = d
	g = d
c:
	return g
e:
	if b == 8 {
		goto h
	}
	c = b << 1
i:
	if c <= 0 {
		g = h
		goto c
	}
	e = Fn25405(m, c<<2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto c
	}
	if b <= 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < i {
		goto j
	}
	f = i
k:
	if f < c {
		goto l
	}
	j = c
m:
	k = j << 2
	if k == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, e, p, k)
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if q != 0 {
		goto n
	}
o:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto f
h:
	c = 32
	goto i
a:
	return 0
j:
	f = b
	goto k
l:
	j = f
	goto m
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25407(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto o
g:
	v = Fn26640(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, p, w, x, y, z, A, c, q, B, C, D, E, F, G, H int32
	var I, d, e, f, g, h, J, i, j, k, r, s, t, l, u, n int32
	var o, b int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 4
	w = *(*int32)(unsafe.Add(a, uint32(v-p)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y-p)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if x != A {
		goto a
	}
	c = 1
	if l0 == l1 {
		b = c
		goto b
	}
	q = 112
	B = Fn26924(m, l0+q, l1+q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	if B == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if D != E {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	if F != G {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+288)))
	if H != I {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if d == e {
		b = c
		goto b
	}
	if d == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == g {
		o = 1
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h != J {
		o = 0
		goto c
	}
	i = 0
	if h == i {
		n = i
		goto d
	}
	j = f
	k = g
	r = h
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto g
	}
	n = s - t
d:
	o = base.B2i32(n == 0)
c:
	if o != 0 {
		b = c
		goto b
	}
a:
	b = 0
b:
	return b
e:
	return 0
g:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto f
	}
	n = i
	goto d
}
func Fn25799(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, n, c, b, i, o, d, p, q, r, s, e, j, f, k, g int32
	var t, u, v, l int32
	h = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	i = c + 12
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if o <= h {
		goto a
	}
b:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	if u == 0 {
		goto c
	}
	l = -1
d:
	m.G0 = c + 16
	return l
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == p {
		goto e
	}
	e = (d - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	j = *(*int32)(unsafe.Add(a, uint32(b+e<<2+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	f = e
	k = j
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*uint8)(unsafe.Add(a, uint32(g)+288)) = uint8(base.B2i32(f == d))
	*(*int32)(unsafe.Add(a, uint32(g)+232)) = k
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b+f<<1+536))))
	*(*int32)(unsafe.Add(a, uint32(g)+236)) = t
	goto b
e:
	Fn25822(m, b, i)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(b)+16))
		s = *(*int32)(unsafe.Add(a, uint32(b)+20))
		f = s
		k = r
		goto f
	}
	return 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	l = v
	goto d
}
func Fn25802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, e, I, J, K, L, l, N, O, n, c, b, f, d, u, v int32
	var g, w, x, h, i, y, z, A, B, C, o, P, j, p, D, E int32
	var q, Q, r, R, S, T, k, U, s, t, V, W, X, Y, Z, aa int32
	var ab, ac, F int32
	var G, ad int64
	_, _, _ = K, P, ab
	H = m.G0
	e = H - 16
	m.G0 = e
	if l1 < 0 {
		goto g
	}
	l = l0 + 112
	G = base.I64_extend_i32_u(l1)
	Fn26919(m, l, G)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ad = Fn26918(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	c = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	b = base.I32_wrap_i64(ad)
	f = c + 24
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = f + d<<2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if b < v {
		r = n
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = f + g<<2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x < b {
		r = n
		goto b
	}
	if b == v {
		goto h
	}
	if b != x {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	q = w
c:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	r = 1
b:
	if r == 0 {
		goto j
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	U = 0
	s = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+232)) = t
	*(*uint8)(unsafe.Add(a, uint32(s)+288)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(k)+20))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(k+V<<1+536))))
	*(*int32)(unsafe.Add(a, uint32(s)+236)) = W
	if l1 <= b {
		goto e
	}
	if l1 != t {
		goto e
	}
	X = Fn26922(m, l, G)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto f
	}
e:
	if l1 == t {
		F = 1
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	F = 0
k:
	m.G0 = e + 16
	return F
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+40))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto f
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	q = u
	goto c
i:
	if d != g {
		goto m
	}
	D = d
n:
	E = (D - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	q = f + E<<2
	goto c
m:
	h = d
	i = g
o:
	if i < h {
		goto p
	}
	y = 0
q:
	z = 2
	A = base.I32_div_s(h+i+y, z)
	B = 127
	C = A & B
	o = *(*int32)(unsafe.Add(a, uint32(f+C<<(uint(z)%32))))
	P = base.B2i32(b < o)
	if b < o {
		goto r
	}
	j = (A + 1) & B
s:
	if b < o {
		goto t
	}
	p = i
u:
	if j != p {
		h = j
		i = p
		goto o
	}
	D = j
	goto n
p:
	y = 128
	goto q
r:
	j = h
	goto s
t:
	p = C
	goto u
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	S = Fn25819(m, R, b, e+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto l
	}
	goto d
	goto d
}
func Fn25900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ab, b, x, d, y, g, z, k, l, A, B, C, ac, c, D int32
	var E, F, G, n, ad, o, p, h, H, I, J, e, ae, q, i, r int32
	var K, L, f, j, s, af, ag, N, ah, O, P, ai, Q, t, u, R int32
	var S, aj, T, ak, al, am, v, U, V, an, W, ao, X, ap, Y, Z int32
	var aq, ar, as, at int32
	var aa, au int64
	_, _ = aq, as
	w = 0
	ab = m.G0
	b = ab - 224
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if x != -1 {
		goto d
	}
e:
	m.G0 = b + 224
	return l1
d:
	d = b + 80
	y = 64
	g = x
	z = 0
	k = d
f:
	l = 10
	A = base.I32_div_u_s(g, l)
	B = g - A*l
	if B < l {
		goto g
	}
	C = 55
h:
	ac = C + B
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ac)
	c = z + 1
	D = k + 2
	if uint32(g) < 10 {
		goto i
	}
	if c < y {
		g = A
		z = c
		k = D
		goto f
	}
i:
	if 0 <= c {
		e = c
		goto b
	}
	E = 0 - c
	if E&7 != 0 {
		goto j
	}
	p = c
k:
	if uint32(E-1) < 7 {
		e = 0
		goto b
	}
	h = d + p<<1
	H = p
l:
	aa = 13511005043687472
	*(*int64)(unsafe.Add(a, uint32(h))) = aa
	I = 8
	*(*int64)(unsafe.Add(a, uint32(h+I))) = aa
	J = H + I
	if J != 0 {
		h = h + 16
		H = J
		goto l
	}
	e = 0
b:
	if e < y {
		goto m
	}
n:
	if uint32(e) < 2 {
		goto c
	}
	q = d + e<<1
	i = 0
	if i <= c {
		goto o
	}
	r = i
p:
	K = 1
	L = int32(uint32(r) >> (uint(K) % 32))
	if L != K {
		goto q
	}
	u = i
r:
	R = 1
	S = q + (u^-1)<<(uint(R)%32)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	T = d + u<<(uint(R)%32)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(ak)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(aj)
c:
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24307284
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if am != 0 {
		goto s
	}
	W = w
t:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 80
	au = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn26687(m, b+16, b+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	X = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if Y < X {
		goto u
	}
	Z = Y >> 5
v:
	aq = Fn26686(m, l1, b+16, X, Z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn26647(m, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
g:
	C = 48
	goto h
j:
	F = 0
	G = F
	n = D
w:
	ad = 48
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ad)
	o = G - 1
	if F-(c-1^-1)&7 != o {
		G = o
		n = n + 2
		goto w
	}
	p = c - o
	goto k
m:
	ae = 0
	*(*uint16)(unsafe.Add(a, uint32(d+e<<1))) = uint16(ae)
	goto n
o:
	r = c
	goto p
q:
	f = d
	j = q - 2
	s = i
x:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ag)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(af)
	N = q + (s^2147483646)<<1
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	O = 2
	P = f + O
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(ai)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(ah)
	Q = 4
	t = s + O
	if L&2147483646 != t {
		f = f + Q
		j = j - Q
		s = t
		goto x
	}
	if r&2 == 0 {
		goto c
	}
	u = t
	goto r
s:
	v = b + 80 | 2
	U = w
y:
	V = U + 1
	an = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if an != 0 {
		v = v + 2
		U = V
		goto y
	}
	W = V
	goto t
a:
	return 0
u:
	Z = ap
	goto v
}
func Fn26139(m *base.Module, l0 int32) {
	a := m.M
	var b, c, n, d, o, e, p, f, q, g, r, h, s, i, t, j int32
	var u, k, v, l, w, x, y, z, A, B int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h != 0 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i != 0 {
		goto p
	}
q:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j != 0 {
		goto r
	}
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto t
	}
u:
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l != 0 {
		goto v
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn26128(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25407(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
b:
	return
d:
	Fn26157(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
a:
	return
f:
	Fn26157(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto g
h:
	Fn26157(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
j:
	Fn26157(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto k
l:
	Fn26157(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto m
n:
	Fn26157(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto o
p:
	Fn26157(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto q
r:
	Fn26157(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto s
t:
	Fn26157(m, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto u
v:
	Fn26157(m, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, g, e, h int32
	var i, j, k, l, n, o, p, q, f int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= 1 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	if g == 1 {
		goto c
	}
	f = 73751958669950983
d:
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = f
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(e)
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
e:
	return
a:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+65)) = c
	i = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c)
	if l1 == d {
		goto e
	}
	goto b
c:
	f = 433760635709555203
	goto d
}
func Fn26317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, q, r, b, s, g, t, h, i, d, j, k, u, e, l int32
	var n, v, o, w, p int32
	f = l1 << 12
	c = l2<<6 | l3 | f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q <= c {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		return r - 2
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if s != 0 {
		g = 128
	} else {
		g = 2040
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b+f>>14<<1+g))))
	h = int32(*(*int16)(unsafe.Add(a, uint32(b+int32(uint32(c)>>8)&62+t<<1))))
	i = h & 65535
	d = int32(uint32(c) >> 4)
	j = d & 31
	if 0 <= h {
		k = 1
		u = int32(*(*uint16)(unsafe.Add(a, uint32(b+j<<(uint(k)%32)+i<<(uint(k)%32)))))
		p = u
	} else {
		e = 1
		l = 2
		n = b + i&32767<<(uint(e)%32) + d&24<<(uint(e)%32) + int32(uint32(j)>>(uint(l)%32))&6
		v = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
		o = d & 7 << (uint(e) % 32)
		w = int32(*(*uint16)(unsafe.Add(a, uint32(n+o)+2)))
		p = v<<(uint(o+l)%32)&196608 | w
	}
	return p + l3&15
}
func Fn26369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, h, b, i, d, c, e int32
	var j, f, k float32
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g <= 0 {
		goto b
	}
c:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	h = 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+48)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 127
	b = Fn25405(m, 1524)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 0 < d {
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	j = *(*float32)(unsafe.Add(a, uint32(l0)+44))
	f = base.F32_convert_i32_s(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = base.I32_trunc_sat_f32_s(base.F32_mul(j, f))
	k = *(*float32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(k, f))
	goto c
d:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	return
f:
	c = b
g:
	*(*int64)(unsafe.Add(a, uint32(c))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	e = c + 12
	if uint32(e) < uint32(b+d*12) {
		c = e
		goto g
	}
	goto a
	goto a
}
func Fn26386(m *base.Module, l0 int32) {
	a := m.M
	var e, p, f, g, c, q, b, d, r, h, s, i, j, k, t, l int32
	var u, n, o int32
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == e {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f <= 0 {
		goto a
	}
	g = f
	c = e
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = q + c*12
	d = c
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r < 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s - 1
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if k == 0 {
		goto b
	}
	m.T0[j].(func(*base.Module, int32))(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto d
	}
	if i == 0 {
		goto d
	}
	m.T0[l].(func(*base.Module, int32))(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483648
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	n = d + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n < o {
		g = o
		c = n
		goto e
	}
a:
	return
g:
	h = d + 1
	if h < g {
		b = b + 12
		d = h
		goto f
	}
	goto a
c:
	return
}
func Fn26456(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, n, c, e, o, i, f, j, k, p, q, r, s, t, d int32
	var u, l, v, g int32
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == n {
		goto d
	}
e:
	d = Fn25405(m, 4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(v+l<<2))) = d
	g = d
b:
	return g
d:
	if b == 8 {
		goto h
	}
	c = b << 1
i:
	if c <= 0 {
		g = h
		goto b
	}
	e = Fn25405(m, c<<2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	if b <= 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < i {
		goto j
	}
	f = i
k:
	if f < c {
		goto l
	}
	j = c
m:
	k = j << 2
	if k == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, e, p, k)
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if q != 0 {
		goto n
	}
o:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto e
h:
	c = 32
	goto i
a:
	return 0
j:
	f = b
	goto k
l:
	j = f
	goto m
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25407(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto g
}
func Fn26458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, n, c, e, o, i, f, j, k, p, q, r, s, t, d int32
	var u, l, v, g int32
	var w int64
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == n {
		goto d
	}
e:
	d = Fn25405(m, 8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(v+l<<2))) = d
	g = d
b:
	return g
d:
	if b == 8 {
		goto h
	}
	c = b << 1
i:
	if c <= 0 {
		g = h
		goto b
	}
	e = Fn25405(m, c<<2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	if b <= 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < i {
		goto j
	}
	f = i
k:
	if f < c {
		goto l
	}
	j = c
m:
	k = j << 2
	if k == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, e, p, k)
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if q != 0 {
		goto n
	}
o:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto e
h:
	c = 32
	goto i
a:
	return 0
j:
	f = b
	goto k
l:
	j = f
	goto m
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25407(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto o
f:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = w
	goto g
}
func Fn26475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, b, n, o, p, q, r, d, s, t, u, v, w, x, i int32
	var f, j, y, z, c, A, B, C, k, D, E, F, G, H, I, J int32
	var g int32
	var h int64
	_, _, _, _, _, _ = q, t, y, B, G, I
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < l {
		g = e
		goto b
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = -1
	b = Fn27895(m, l1, 8990680)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		g = e
		goto b
	}
	o = Fn27909(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn27908(m, b, 0, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = Fn27909(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn27908(m, b, o, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v < 0 {
		goto d
	}
	x = Fn27882(m, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == 0 {
		f = i
		goto c
	}
	Fn27883(m, b)
	a = m.M
	f = i
c:
	j = 0
	if base.B2i32(int32(uint32(f)>>5)&1 == j)&base.B2i32(21 <= d) == j {
		goto e
	}
	c = Fn25405(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	k = 1
	D = Fn27905(m, c, k, d, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != d {
		goto g
	}
	I = Fn27885(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	g = k
b:
	return g
a:
	return 0
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	f = w
	goto c
e:
	y = Fn27885(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
f:
	B = Fn27885(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return 0
g:
	Fn25407(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn27885(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
}
func Fn26607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, b, n, o, p, g, e, q, c, h, r, i, s, t, u int32
	var j, k int32
	var f int64
	d = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307000
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23988876
	Fn26608(m, l0, l1, b+4, d, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
		e = base.I32_extend16_s(g)
		if g&17 != 0 {
			c = 0
		} else {
			if e&2 != 0 {
				c = l1 + 6
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
				c = q
			}
		}
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		if e < 0 {
			i = r
		} else {
			i = e >> 5
		}
		s = Fn25707(m, c+h<<1, i-h)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b))) = (s - c) >> 1
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		j = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
		if j < 0 {
			k = u
		} else {
			k = j >> 5
		}
		if t == k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		}
	}
	m.G0 = b + 16
	return l0
}
func Fn26636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, i, j, k, e, f, l, n, b, d, g int32
	h = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == 0 {
		goto d
	}
	if l3 < -1 {
		goto a
	}
	if base.B2i32(l1 == 0)&base.B2i32(l3 == -1) != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if l3 == -1 {
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c+l3<<1))))
	if j != 0 {
		goto a
	}
	b = l3
	d = 8
c:
	if b <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	g = d | -32
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + base.B2i32(l1 != 0)
	return l0
d:
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
	return l0
b:
	if l3 != -1 {
		b = l3
		d = 8
		goto c
	}
	e = 0
g:
	f = e + 2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c+e))))
	if l != 0 {
		e = f
		goto g
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	b = (f - 2) >> 1
	d = n
	goto c
a:
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	return l0
e:
	g = d&31 | b<<5
	goto f
}
func Fn26637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, k, l, f, b, g, n, h, i, d, c, j int32
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	if l1 == e {
		goto c
	}
	if l3 < l2 {
		goto a
	}
	if l2 < -1 {
		goto a
	}
	if 0 <= l3 {
		goto d
	}
a:
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	return l0
c:
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	return l0
d:
	if l2 == -1 {
		goto e
	}
	c = l2
f:
	if c <= 1023 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	j = 65504
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	return l0
e:
	if l3 == 0 {
		d = l1
		goto b
	}
	f = l3 << 1
	b = l1
	g = f
i:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if n == 0 {
		d = b
		goto b
	}
	h = 2
	i = g - h
	if i != 0 {
		b = b + h
		g = i
		goto i
	}
	d = l1 + f
b:
	c = (d - l1) >> 1
	goto f
g:
	j = c << 5
	goto h
}
func Fn26680(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, j, q, c, b, r, k, l, n, d, s, t, g, o, u int32
	var v, w, x, p, f, y, e int32
	h = 0
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if i&17 != 0 {
		e = h
		goto a
	}
	j = l0 + 6
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = base.I32_extend16_s(i)
	if c < 0 {
		goto d
	}
	b = c >> 5
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = c & 2
	if k != 0 {
		goto f
	}
	l = r
g:
	if b < l {
		goto h
	}
	if b == 2147483647 {
		e = h
		goto a
	}
b:
	g = 0
	o = 1
	u = Fn26635(m, l0, b+o, -1, o, g, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	if u == 0 {
		e = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if x&2 != 0 {
		goto j
	}
	p = w
k:
	f = p
c:
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(f+b<<1))) = uint16(y)
	e = f
a:
	return e
d:
	b = q
	goto e
f:
	l = 29
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto l
	}
	d = n
m:
	if c&8 != 0 {
		goto n
	}
	if c&4 == 0 {
		f = d
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(n-4)))
	if t != 1 {
		goto b
	}
	f = d
	goto c
l:
	d = j
	goto m
n:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d+b<<1))))
	if s != 0 {
		goto b
	}
	e = d
	goto a
i:
	return 0
j:
	p = j
	goto k
}
func Fn26723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, w, c, f, x, y, b, z, A, B, C, D, d, E, j, F int32
	var k, l, g, n, o, G, h, p, q, H, r, I, s, J, e, K int32
	var t, u, L, N, v int32
	i = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	f = Fn25625(m, c+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return 0
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y <= 0 {
		if l1&-1024 != 55296 {
			b = *(*int32)(unsafe.Add(a, uint32(f)+32))
			z = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if uint32(l1) <= 65535 {
				A = *(*int32)(unsafe.Add(a, uint32(b)))
				B = int32(*(*uint16)(unsafe.Add(a, uint32(A+int32(uint32(l1)>>5)&134217726))))
				e = B + l1&63
			} else {
				if uint32(l1) <= 1114111 {
					C = *(*int32)(unsafe.Add(a, uint32(b)+16))
					if C <= l1 {
						D = *(*int32)(unsafe.Add(a, uint32(b)+12))
						e = D - 2
					} else {
						d = *(*int32)(unsafe.Add(a, uint32(b)))
						E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
						if E != 0 {
							j = 128
						} else {
							j = 2040
						}
						F = int32(*(*uint16)(unsafe.Add(a, uint32(d+l1>>14<<1+j))))
						k = int32(*(*int16)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>8)&62+F<<1))))
						l = k & 65535
						g = int32(uint32(l1) >> 4)
						n = g & 31
						if 0 <= k {
							o = 1
							G = int32(*(*uint16)(unsafe.Add(a, uint32(d+n<<(uint(o)%32)+l<<(uint(o)%32)))))
							s = G
						} else {
							h = 1
							p = 2
							q = d + l&32767<<(uint(h)%32) + g&24<<(uint(h)%32) + int32(uint32(n)>>(uint(p)%32))&6
							H = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
							r = g & 7 << (uint(h) % 32)
							I = int32(*(*uint16)(unsafe.Add(a, uint32(q+r)+2)))
							s = H<<(uint(r+p)%32)&196608 | I
						}
						e = s + l1&15
					}
				} else {
					J = *(*int32)(unsafe.Add(a, uint32(b)+12))
					e = J - 1
				}
			}
			K = int32(*(*uint16)(unsafe.Add(a, uint32(z+e<<1))))
			t = K
		} else {
			t = 1
		}
		u = t & 65535
		L = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
		N = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
		v = base.B2i32(uint32(L) <= uint32(u)) & base.B2i32(uint32(u) < uint32(N))
	} else {
		v = i
	}
	m.G0 = c + 16
	return v
}
func Fn26807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, c, k, b, l, e, n, o, p, f, g, q, r, s, t int32
	var u, v, w, h, x, i int32
	var y, z, A int64
	_ = r
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j <= d {
		goto b
	}
	i = d
c:
	return i
b:
	c = Fn25405(m, 224)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn25405(m, 28)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	y = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, _consts[183]))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	f = 0
	base.MemoryFill(m, c, f, int32(224))
	g = Fn26783(m, f, l0, 8418409, 2, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn26792(m, g, 8548905, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= 0 {
		goto g
	}
	Fn26767(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn25407(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn25407(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = d
h:
	Fn26767(m, g)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		i = h
		goto c
	}
a:
	return 0
d:
	e = c
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Fn25407(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn25407(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	h = b
	goto h
}
func Fn26809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, d, b, q, r, s, t, u, i, g, n, o, k, p, v, w int32
	var c, h, x, y, z, A, B, l, C, e, f, D, E, F, G, H int32
	var I, J, K, L int32
	_ = r
	j = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(j)
	if l1 != 0 {
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if G != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Fn26438(m, d+-60, l0, d+-4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn25392(m, l3, d+-60)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if J == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25407(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
e:
	r = Fn26792(m, l1, 8462984, l2, d+-4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 0 < t {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = u + 20
	g = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	n = d + -60
	o = 0
	if g&-268435456 == 1610612736 {
		goto g
	}
	if 268435455 < uint32(g) {
		e = o
		f = o
		goto b
	}
	if g != 0 {
		goto h
	}
	l = 24325648
i:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	e = l + 4
	f = C
b:
	if n != 0 {
		goto j
	}
k:
	if e == 0 {
		goto l
	}
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25404(m, l3, e, D, d+-4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 0 < F {
		goto d
	}
	goto f
a:
	return
g:
	k = g & 268435455
	p = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if k < p {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = w + (k-p)<<1
o:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if h&64512 != 56320 {
		goto p
	}
	if uint32(h) <= 57326 {
		goto q
	}
	if uint32(h) <= 57342 {
		goto r
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	e = c + 6
	f = z | A<<16
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(i)+24))
	c = v + k<<1
	goto o
p:
	x = Fn26892(m, c)
	a = m.M
	e = c
	f = x
	goto b
q:
	e = c + 2
	f = h & 1023
	goto b
r:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	e = c + 4
	f = y | h<<16 + 537985024
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	l = B + g<<2
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 17
	goto m
}
func Fn26901(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, h, d, i, j, k, l, u, n, f, o, e, g, p, v, w int32
	var q, r, s, t, b int32
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	if l1 < -1 {
		b = a
		goto a
	}
	if l1 < 0 {
		goto c
	}
	if l1 == 0 {
		b = a
		goto a
	}
	e = l0
	g = l1
	p = a
d:
	if g == 1 {
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(c, uint32(e))))
	if v&-1024 != 55296 {
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(c, uint32(e)+2)))
	if w&64512 != 56320 {
		goto b
	}
	q = 4
	r = -2
e:
	s = p + 1
	t = g + r
	if t != 0 {
		e = e + q
		g = t
		p = s
		goto d
	}
	b = s
a:
	return b
c:
	h = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if h == 0 {
		b = a
		goto a
	}
	d = l0
	i = h
	j = a
f:
	k = d + 2
	l = j + 1
	if i&64512 != 55296 {
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(c, uint32(d)+2)))
	if u&64512 == 56320 {
		goto h
	}
	n = k
i:
	f = n
j:
	o = int32(*(*uint16)(unsafe.Add(c, uint32(f))))
	if o != 0 {
		d = f
		i = o
		j = l
		goto f
	}
	b = l
	goto a
g:
	f = k
	goto j
h:
	n = d + 4
	goto i
b:
	q = 2
	r = -1
	goto e
}
func Fn27028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, e, b, h, c, i, d, l, j, n, f int32
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < k {
		f = g
		goto a
	}
	if l1 < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= e {
		f = 1
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b <= 0 {
		goto b
	}
	if l1 <= b {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	return 0
a:
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 0
b:
	if 1073741824 <= e {
		goto d
	}
	h = e << 1
	if l1 < h {
		goto e
	}
	c = l1
f:
	if c < b {
		goto g
	}
	i = b
h:
	if 0 < b {
		goto i
	}
	d = c
j:
	if 536870912 <= d {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = Fn25406(m, l, d<<2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto l
	}
	if j == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	f = 1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 0
e:
	c = h
	goto f
g:
	i = c
	goto h
i:
	d = i
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 0
l:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return 0
}
func Fn27035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, e, b, h, c, i, d, l, j, n, f int32
	g = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < k {
		f = g
		goto a
	}
	if l1 < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= e {
		f = 1
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b <= 0 {
		goto b
	}
	if l1 <= b {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	return 0
a:
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 0
b:
	if 1073741824 <= e {
		goto d
	}
	h = e << 1
	if l1 < h {
		goto e
	}
	c = l1
f:
	if c < b {
		goto g
	}
	i = b
h:
	if 0 < b {
		goto i
	}
	d = c
j:
	if 268435456 <= d {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = Fn25406(m, l, d<<3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto l
	}
	if j == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	f = 1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 0
e:
	c = h
	goto f
g:
	i = c
	goto h
i:
	d = i
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return 0
l:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return 0
}
func Fn27063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, t, u, i, g, c, j, d, k, v, l, n, w, o, x int32
	var y, h, e, p, z, q, r, A, f int32
	s = m.G0
	b = s - 16
	m.G0 = b
	t = Fn27948(m, l1, 8702300)
	a = m.M
	if t == 0 {
		goto e
	}
	g = l1
	c = l2
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn27166(m, l3, 9278244, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = b + 16
	return f
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if u == 49 {
		goto i
	}
	i = 8609707
j:
	g = 8851362
	c = i
	goto f
i:
	i = 8806273
	goto j
k:
	if l4 != 0 {
		goto l
	}
	y = Fn27955(m, c)
	a = m.M
	h = y + 1
	e = Fn27977(m, h)
	a = m.M
	if e == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, e, c, h)
c:
	if e != 0 {
		q = e
		goto d
	}
	p = 0
	Fn27166(m, l3, 8397341, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = p
	goto b
g:
	d = l0
	k = j
m:
	v = Fn27948(m, k, g)
	a = m.M
	if v == 0 {
		goto k
	}
	l = d + 28
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = l
		k = n
		goto m
	}
	goto h
a:
	return 0
d:
	r = d + 12
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn27978(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	f = d
	goto b
l:
	o = Fn27064(m, c, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if o != 0 {
		q = o
		goto d
	}
	f = 0
	goto b
}
func Fn27099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, s, t, e, f, u, v, w, g, x, y, d, z, A, B int32
	var C, h, D, E, F, i, j, G, H, I, k, J, K, l, L, N int32
	var n, o, O, P, Q, p, R, S, T, q, U, V, b int32
	c = -1
	if l0 == 0 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	switch r - 4 {
	case 0, 2:
		goto d
	default:
	}
	Fn27161(m, l0, 8510573, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return -1
a:
	return b
d:
	if l1 != 0 {
		goto e
	}
	F = 99
	i = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	j = i + 5
	G = Fn27147(m, j, l0)
	a = m.M
	if G != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(H+I))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = i + 1
	k = 0
g:
	if k < 0 {
		b = c
		goto a
	}
	J = Fn27157(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J < 0 {
		b = c
		goto a
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if l == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L == 0 {
		goto c
	}
	N = 83
	n = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	o = n + 5
	O = Fn27147(m, o, l0)
	a = m.M
	if O != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(P+Q))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = n + 1
	p = 0
j:
	if p < 0 {
		b = c
		goto a
	}
	R = Fn27157(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R < 0 {
		b = c
		goto a
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if T == 6 {
		goto k
	}
	q = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = q
	U = Fn27162(m, l0)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		b = U>>31 | 1
		goto a
	}
b:
	return 0
e:
	t = 102
	e = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	f = e + 5
	u = Fn27147(m, f, l0)
	a = m.M
	if u != 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(v+w))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = e + 1
	g = 0
n:
	if g < 0 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	y = Fn27955(m, l1)
	a = m.M
	d = y + 1
	z = Fn27147(m, x+d, l0)
	a = m.M
	if z != 0 {
		goto o
	}
	if d != 0 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = C + d
	h = 0
r:
	if h < 0 {
		b = c
		goto a
	}
	D = Fn27157(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if 0 <= D {
		goto h
	}
	b = c
	goto a
m:
	g = -1
	goto n
o:
	h = -1
	goto r
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, A+B, l1, d)
	goto q
f:
	k = -1
	goto g
i:
	p = -1
	goto j
k:
	q = 5
	goto l
}
func Fn27147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, p, i, q, g, j, c, r, k, d, l, f, s, t int32
	var u, v, n, w, x, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+656))
	if uint32(e) < uint32(l0) {
		goto c
	}
	o = 0
d:
	return o
c:
	h = e
e:
	b = h << 1
	if 0 < b {
		goto f
	}
g:
	if uint32(b) < uint32(l0) {
		g = e
		goto a
	}
	if b <= 0 {
		g = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	i = Fn27980(m, p, b)
	a = m.M
	if i == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+656)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+652)) = i
	return 0
f:
	if uint32(b) < uint32(l0) {
		h = b
		goto e
	}
	goto g
a:
	j = g
i:
	c = j - -8192
	if 0 < c {
		goto j
	}
k:
	if uint32(c) < uint32(l0) {
		goto b
	}
	if c <= 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	k = Fn27980(m, r, c)
	a = m.M
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+656)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+652)) = k
	return 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+656))
	g = q
	goto a
j:
	if uint32(c) < uint32(l0) {
		j = c
		goto i
	}
	goto k
b:
	d = l1 + 724
	l = 9314235
	f = Fn27955(m, l)
	a = m.M
	s = Fn27190(m, d, f)
	a = m.M
	if s != 0 {
		goto l
	}
m:
	o = -1
	goto d
l:
	if f != 0 {
		goto n
	}
o:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = v + f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(w+n))) = uint8(x)
	goto m
n:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, t+u, l, f)
	goto o
}
func Fn27198(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, p, b, ad, ae, c, af, z, J, K, A, L, q, N, O, B int32
	var P, r, Q, C, D, R, s, S, T, e, d, f, k, ag, t, u int32
	var E, F, U, G, V, W, H, l, n, o, g, h, i, v, w, X int32
	var Y, I, Z, aa, ab, x, y, ah, ai, aj, ak, al, am, an, ao, j int32
	_, _, _, _, _ = ad, ai, aj, al, an
	ac = m.G0
	p = ac - 16
	m.G0 = p
	b = Fn27977(m, 128)
	a = m.M
	if b == 0 {
		goto h
	}
	if l0 == 0 {
		goto i
	}
	c = Fn14954(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if c != 0 {
		goto j
	}
	if l0&-8388608 == 167772160 {
		goto k
	}
	if 0 <= l0 {
		goto g
	}
	al = Fn27317(m, l0&2147483647, b, 128)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	j = b
a:
	m.G0 = p + 16
	return j
h:
	j = 25521744
	goto a
i:
	ad = Fn27314(m, b, 128, 8902654, 0)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		j = b
		goto a
	}
c:
	return 0
j:
	z = 127
	if (b^c)&3 != 0 {
		goto l
	}
	if c&3 == 0 {
		goto m
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(J)
	if J == 0 {
		goto n
	}
	K = 1
	A = b + K
	L = 126
	q = c + K
	if q&3 == 0 {
		e = A
		d = q
		f = L
		k = 1
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(N)
	if N == 0 {
		g = A
		h = q
		i = L
		goto b
	}
	O = 2
	B = b + O
	P = 125
	r = c + O
	if r&3 == 0 {
		e = B
		d = r
		f = P
		k = 1
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Q)
	if Q == 0 {
		g = B
		h = r
		i = P
		goto b
	}
	C = 3
	D = b + C
	R = 124
	s = c + C
	if s&C == 0 {
		e = D
		d = s
		f = R
		k = 1
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(S)
	if S == 0 {
		g = D
		h = s
		i = R
		goto b
	}
	T = 4
	e = b + T
	d = c + T
	f = 123
	k = 1
d:
	if k == 0 {
		x = e
		y = d
		goto e
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ag == 0 {
		l = e
		n = d
		o = f
		goto f
	}
	if uint32(f) < 4 {
		l = e
		n = d
		o = f
		goto f
	}
	t = e
	u = d
	E = f
o:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	U = -2139062144
	if (16843008-F|F)&U != U {
		g = t
		h = u
		i = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	G = 4
	V = t + G
	W = u + G
	H = E - G
	if 3 < uint32(H) {
		t = V
		u = W
		E = H
		goto o
	}
	l = V
	n = W
	o = H
f:
	if o == 0 {
		x = l
		y = n
		goto e
	}
	g = l
	h = n
	i = o
b:
	v = g
	w = h
	X = i
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(Y)
	if Y == 0 {
		x = v
		y = w
		goto e
	}
	I = 1
	Z = v + I
	aa = w + I
	ab = X - I
	if ab != 0 {
		v = Z
		w = aa
		X = ab
		goto p
	}
	x = Z
	y = aa
e:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ah)
	ai = Fn27955(m, y)
	a = m.M
	j = b
	goto a
l:
	l = b
	n = c
	o = z
	goto f
m:
	e = b
	d = c
	f = z
	k = 1
	goto d
n:
	g = b
	h = c
	i = z
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = l0
	an = Fn27314(m, b, 128, 8429349, p)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	j = b
	goto a
k:
	if l0&8388607 != 1120 {
		goto g
	}
	aj = Fn27314(m, b, 128, 8704410, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	j = b
	goto a
}
func Fn27316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var n, a, e, f, o, g, h, c, p, i, j, q, k, r, s, l int32
	var d int32
	n = m.G0
	a = n - 1072
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	if l0 == 0 {
		goto c
	}
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(a)+1068)) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(a)+1064)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+1060)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+1056)) = a + 1040
	f = a + 16
	*(*int32)(unsafe.Add(b, uint32(a)+1052)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+1048)) = f
	Fn27309(m, a+1048, l1, l2)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1068)))
	if g == 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(b, uint32(a)+1064))
	if g != 0 {
		goto f
	}
	i = p
g:
	d = i
b:
	m.G0 = a + 1072
	return d
c:
	*(*int32)(unsafe.Add(b, _consts[131])) = 28
	d = -1
	goto b
a:
	return 0
h:
	j = h - c
	q = *(*int32)(unsafe.Add(b, uint32(a)+1060))
	k = Fn27911(m, c, 1, j, q)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(a)+1064))
	if j != k {
		goto i
	}
	l = k + s
j:
	d = l
	goto b
d:
	h = *(*int32)(unsafe.Add(b, uint32(a)+1048))
	c = *(*int32)(unsafe.Add(b, uint32(a)+1052))
	if h != c {
		goto h
	}
	goto e
f:
	i = -1
	goto g
i:
	l = -1
	goto j
}
func Fn27438(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, b, o, p, q, n, r, s, t int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, u, e, v, f, w, c, x int64
	var g, aX, y, z, A, B, h, C, aY, D, E, aZ, F, G, H, I int64
	var J, K, L, N, a0, a1, O, P, Q, R, a2, S, T, a3, a4, U int64
	var V, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, W, i, X, j int64
	var Y, d, Z, k, bw, aa, ab, ac, ad, l, ae, bx, af, ag, by, ah int64
	var ai, aj, ak, al, am, an, ao, bz, bA, ap, aq, ar, as, bB, at, au int64
	var bC, bD, av, aw, bE, bF int64
	ax = m.G0
	b = ax - 896
	m.G0 = b
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(l1+31))))
	az = int64(*(*uint8)(unsafe.Add(a, uint32(l1+30))))
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(l1+29))))
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(l1+9))))
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(l1+11))))
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(l1+10))))
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(l1+28))))
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(l1+27))))
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(l1+26))))
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(l1+25))))
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(l1+24))))
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(l1+23))))
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(l1+21))))
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(l1+22))))
	u = int64(*(*uint32)(unsafe.Add(a, uint32(l1+16))))
	e = 16777216
	v = u + e
	f = 25
	w = aU<<15 | aV<<7 | aW<<23 + int64(uint64(v)>>(uint(f)%64))
	c = 33554432
	x = w + c
	g = 4227858432
	aX = w - x&g
	*(*uint32)(unsafe.Add(a, uint32(b+872))) = uint32(aX)
	y = 13
	z = 5
	A = 21
	B = aR<<(uint(y)%64) | aS<<(uint(z)%64) | aQ<<(uint(A)%64)
	h = 26
	C = B + e
	aY = B + int64(uint64(x)>>(uint(h)%64)) - C&1040187392
	*(*uint32)(unsafe.Add(a, uint32(b+876))) = uint32(aY)
	D = aO<<12 | aP<<4 | aN<<20 + int64(uint64(C)>>(uint(f)%64))
	E = D + c
	aZ = D - E&g
	*(*uint32)(unsafe.Add(a, uint32(b+880))) = uint32(aZ)
	F = 10
	G = 2
	H = 18
	I = 19
	J = aI<<11 | aJ<<3 | aH<<(uint(I)%64)
	K = J + e
	L = aL<<(uint(F)%64) | aM<<(uint(G)%64) | aK<<(uint(H)%64) + int64(uint64(K)>>(uint(f)%64))
	N = L + c
	a0 = u - v&4261412864 + int64(uint64(N)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+868))) = uint32(a0)
	a1 = L - N&g
	*(*uint32)(unsafe.Add(a, uint32(b+864))) = uint32(a1)
	O = aC<<14 | aD<<6 | aB<<22
	P = O + e
	Q = aF<<(uint(y)%64) | aG<<(uint(z)%64) | aE<<(uint(A)%64) + int64(uint64(P)>>(uint(f)%64))
	R = Q + c
	a2 = Q - R&g
	*(*uint32)(unsafe.Add(a, uint32(b+856))) = uint32(a2)
	S = ay<<(uint(H)%64)&33292288 | (az<<(uint(F)%64) | aA<<(uint(G)%64))
	T = S + e
	a3 = S + int64(uint64(E)>>(uint(h)%64)) - T&c
	*(*uint32)(unsafe.Add(a, uint32(b+884))) = uint32(a3)
	a4 = int64(uint64(R)>>(uint(h)%64)) + J - K&234881024
	*(*uint32)(unsafe.Add(a, uint32(b+860))) = uint32(a4)
	U = aT + int64(uint64(T)>>(uint(f)%64))*I
	V = U + c
	a5 = O - P&2113929216 + int64(uint64(V)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+852))) = uint32(a5)
	a6 = U - V&g
	*(*uint32)(unsafe.Add(a, uint32(b+848))) = uint32(a6)
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+63))))
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+62))))
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+61))))
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(l1+38))))
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(l1+37))))
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(l1+36))))
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(l1+41))))
	be = int64(*(*uint8)(unsafe.Add(a, uint32(l1+40))))
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(l1+39))))
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(l1+44))))
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(l1+43))))
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(l1+42))))
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(l1+47))))
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(l1+46))))
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(l1+45))))
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(l1+60))))
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(l1+59))))
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(l1+58))))
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(l1+57))))
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(l1+56))))
	br = int64(*(*uint8)(unsafe.Add(a, uint32(l1+55))))
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(l1+32))))
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(l1+53))))
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(l1+52))))
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(l1+54))))
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l1+48))))
	i = 16777216
	X = W + i
	j = 25
	Y = bt<<15 | bu<<7 | bv<<23 + int64(uint64(X)>>(uint(j)%64))
	d = 33554432
	Z = Y + d
	k = 4227858432
	bw = Y - Z&k
	*(*uint32)(unsafe.Add(a, uint32(b+824))) = uint32(bw)
	aa = 13
	ab = 5
	ac = 21
	ad = bq<<(uint(aa)%64) | br<<(uint(ab)%64) | bp<<(uint(ac)%64)
	l = 26
	ae = ad + i
	bx = ad + int64(uint64(Z)>>(uint(l)%64)) - ae&1040187392
	*(*uint32)(unsafe.Add(a, uint32(b+828))) = uint32(bx)
	af = bn<<12 | bo<<4 | bm<<20 + int64(uint64(ae)>>(uint(j)%64))
	ag = af + d
	by = af - ag&k
	*(*uint32)(unsafe.Add(a, uint32(b+832))) = uint32(by)
	ah = 10
	ai = 2
	aj = 18
	ak = 19
	al = bh<<11 | bi<<3 | bg<<(uint(ak)%64)
	am = al + i
	an = bk<<(uint(ah)%64) | bl<<(uint(ai)%64) | bj<<(uint(aj)%64) + int64(uint64(am)>>(uint(j)%64))
	ao = an + d
	bz = W - X&4261412864 + int64(uint64(ao)>>(uint(l)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+820))) = uint32(bz)
	bA = an - ao&k
	*(*uint32)(unsafe.Add(a, uint32(b+816))) = uint32(bA)
	ap = bb<<14 | bc<<6 | ba<<22
	aq = ap + i
	ar = be<<(uint(aa)%64) | bf<<(uint(ab)%64) | bd<<(uint(ac)%64) + int64(uint64(aq)>>(uint(j)%64))
	as = ar + d
	bB = ar - as&k
	*(*uint32)(unsafe.Add(a, uint32(b+808))) = uint32(bB)
	at = a7<<(uint(aj)%64)&33292288 | (a8<<(uint(ah)%64) | a9<<(uint(ai)%64))
	au = at + i
	bC = at + int64(uint64(ag)>>(uint(l)%64)) - au&d
	*(*uint32)(unsafe.Add(a, uint32(b+836))) = uint32(bC)
	bD = int64(uint64(as)>>(uint(l)%64)) + al - am&234881024
	*(*uint32)(unsafe.Add(a, uint32(b+812))) = uint32(bD)
	av = bs + int64(uint64(au)>>(uint(j)%64))*ak
	aw = av + d
	bE = ap - aq&2113929216 + int64(uint64(aw)>>(uint(l)%64))
	*(*uint32)(unsafe.Add(a, uint32(b+804))) = uint32(bE)
	bF = av - aw&k
	*(*uint32)(unsafe.Add(a, uint32(b+800))) = uint32(bF)
	o = b + 320
	Fn27439(m, o, b+848)
	a = m.M
	p = b + 160
	Fn27439(m, p, b+800)
	a = m.M
	q = b + 640
	Fn27421(m, q, p)
	a = m.M
	n = b + 480
	Fn27417(m, n, o, q)
	a = m.M
	r = b + 600
	Fn27416(m, b, n, r)
	a = m.M
	s = b + 520
	t = b + 560
	Fn27416(m, b+40, s, t)
	a = m.M
	Fn27416(m, b+80, t, r)
	a = m.M
	Fn27416(m, b+120, n, s)
	a = m.M
	Fn27437(m, l0, b)
	a = m.M
	m.G0 = b + 896
	return
}
func Fn27484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, b, d, l, n, g, o, p, h, q, r, s, i, t, u int32
	var v, e, f, w, x, y, z, A, B, C, j int32
	c = 0
	k = m.G0
	b = k - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(c)
	if l2 == c {
		goto a
	}
	if l2 != 1 {
		goto b
	}
	f = c
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+f))))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+f))))
	B = w | (y ^ A)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(B)
a:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	j = 1
	return int32(uint32(C-j)>>31) - j
b:
	d = c
d:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = n + d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = p + d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = l | (o ^ q)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	i = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	v = s | (t ^ u)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(v)
	e = d + 2
	if l2&-2 != e {
		d = e
		goto d
	}
	if l2&1 == 0 {
		goto a
	}
	f = e
	goto c
}
func Fn27486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, h, i, j, f, b, A, k, l, B, c, n, o, C, p, q int32
	var D, r, s, g, t, u, d, v, w, E, x, y, z int32
	e = 0
	if l1 == e {
		goto a
	}
	h = l1 & 3
	i = 1
	if 4 <= uint32(l1) {
		goto b
	}
	t = i
	u = e
c:
	d = l0 + u
	v = t
	w = h
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	x = v + E
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	y = 1
	z = w - y
	if z != 0 {
		d = d + y
		v = int32(uint32(x) >> 8)
		w = z
		goto d
	}
a:
	return
b:
	j = i
	f = e
e:
	b = l0 + f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = j + A
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	l = b + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	c = 8
	n = B + int32(uint32(k)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(n)
	o = b + 2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = C + int32(uint32(n)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(p)
	q = b + 3
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = D + int32(uint32(p)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(r)
	s = int32(uint32(r) >> (uint(c) % 32))
	g = f + 4
	if l1&-4 != g {
		j = s
		f = g
		goto e
	}
	if h == 0 {
		goto a
	}
	t = s
	u = g
	goto c
}
func Fn27536(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, l, n, o, p, f, c, g, q, r, s, d, t, u int32
	var v, w, e, h, x, i int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if j == 1 {
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if o != 1 {
		goto e
	}
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p&8 == 0 {
		goto g
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if r != 1 {
		goto j
	}
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if s&4 == 0 {
		goto k
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if v != 1 {
		goto n
	}
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w&128 == 0 {
		goto o
	}
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e != 0 {
		goto p
	}
	i = 0
q:
	Fn27978(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
o:
	return
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k&2 == 0 {
		goto f
	}
	goto b
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27978(m, l)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27978(m, n)
	a = m.M
	Fn27978(m, b)
	a = m.M
	goto d
h:
	c = f
r:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn27978(m, q)
	a = m.M
	Fn27978(m, c)
	a = m.M
	if g != 0 {
		c = g
		goto r
	}
	goto i
l:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn27978(m, t)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27978(m, u)
	a = m.M
	Fn27978(m, d)
	a = m.M
	goto m
p:
	h = Fn27955(m, e)
	a = m.M
	if h != 0 {
		goto s
	}
t:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = x
	goto q
s:
	base.MemoryFill(m, e, int32(0), h)
	goto t
}
func Fn27560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, b, f, n, w, c, x, d, y, o, z, g, h, i, p int32
	var q, r, j, s, k, t, A, B, u, v int32
	if l0 != 0 {
		goto d
	}
	v = l1
e:
	return v
d:
	e = l0
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		e = l
		goto f
	}
	if l1 != 0 {
		goto g
	}
h:
	v = l0
	goto e
g:
	b = l1
	f = e
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	c = l0
j:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if x != w {
		goto a
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if d != y {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = 0
	if d == g {
		k = g
		goto c
	}
	h = z
	i = o
	p = d
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q == r {
		goto l
	}
	k = q - r
c:
	if k == 0 {
		goto b
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		c = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	u = b
m:
	if n != 0 {
		b = n
		f = u
		goto i
	}
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A | B&768
	Fn27978(m, o)
	a = m.M
	Fn27978(m, b)
	a = m.M
	u = f
	goto m
l:
	j = 1
	s = p - j
	if s != 0 {
		h = h + j
		i = i + j
		p = s
		goto k
	}
	k = g
	goto c
}
func Fn27591(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var K, bm, L, bn, v, ag, ah, bo, bp, ai, N, aj, bq, ak, f, p int32
	var i, B, br, bs, O, al, am, an, bt, P, bu, Q, ao, ap, bv, bw int32
	var R, aq, ar, as, bx, by, at, q, t, u, S, au, av, r, aw, ax int32
	var ay, az, aA, bz, C, w, e, bA, x, bB, y, bC, z, A, bD, aB int32
	var bE, D, bF, bG, bH, bI, aC, bJ, E, bK, bL, bM, bN, aD, bO, F int32
	var bP, bQ, bR, bS, aE, bT, G, bU, bV, bW, bX, aF, aG, aH, s, aI int32
	var aJ, aK, aL, aM, bY, bZ, b0, b1, b2, aN, b, c, d, b3, aO, b4 int32
	var aP, b5, aQ, b6, aR, b7, aS, b8, aT, b9, aU, ca, aV, cb, aW, cc int32
	var aX, cd, aY, ce, aZ, cf, a0, cg, a1, ch, a2, ci, a3, cj, a4, ck int32
	var a5, cl, a6, cm, T, H, U, g, a7, V, cn, k, j, co, h, a8 int32
	var cp, cq, a9, cr, cs, ba, ct, cu, bb, cv, cw, bc, cx, cy, bd, cz int32
	var cA, be, bf, cB, cC, bg, bh, W, l, n, I, cD, cE, X, cF, bi int32
	var cG, Y, cH, cI, Z, cJ, cK, aa, cL, cM, ab, cN, cO, ac, cP, cQ int32
	var o, ad, cR int32
	var cS, ae, J, bj, bk, af, bl int64
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 <= l2 {
		goto h
	}
i:
	L = K + 12
	if L != 0 {
		goto j
	}
k:
	ae = -1
l:
	if ae < 0 {
		goto m
	}
	if l2 != ae {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if aj == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bq
	J = 0
o:
	f = l1 + base.I32_wrap_i64(J)
	bj = 4294967295
	bk = l2 - J
	if uint64(bj) <= uint64(bk) {
		goto p
	}
	af = bk
q:
	p = base.I32_wrap_i64(af)
	i = 0
	if f == i {
		goto r
	}
	B = ak ^ -1
	if 23 <= uint32(p) {
		goto s
	}
	T = f
	H = p
	U = B
t:
	if 8 <= uint32(H) {
		goto u
	}
	l = T
	n = H
	I = U
v:
	if n == 0 {
		o = I
		goto a
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	cE = *(*int32)(unsafe.Add(a, uint32((cD^I)&255<<2)+uint32(_consts[184])))
	X = cE ^ int32(uint32(I)>>8)
	if n == 1 {
		o = X
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	bi = 2
	cG = *(*int32)(unsafe.Add(a, uint32((cF^X)&255<<(uint(bi)%32))+uint32(_consts[184])))
	Y = cG ^ int32(uint32(X)>>8)
	if n == bi {
		o = Y
		goto a
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cI = *(*int32)(unsafe.Add(a, uint32((cH^Y)&255<<2)+uint32(_consts[184])))
	Z = cI ^ int32(uint32(Y)>>8)
	if n == 3 {
		o = Z
		goto a
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	cK = *(*int32)(unsafe.Add(a, uint32((cJ^Z)&255<<2)+uint32(_consts[184])))
	aa = cK ^ int32(uint32(Z)>>8)
	if n == 4 {
		o = aa
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	cM = *(*int32)(unsafe.Add(a, uint32((cL^aa)&255<<2)+uint32(_consts[184])))
	ab = cM ^ int32(uint32(aa)>>8)
	if n == 5 {
		o = ab
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	cO = *(*int32)(unsafe.Add(a, uint32((cN^ab)&255<<2)+uint32(_consts[184])))
	ac = cO ^ int32(uint32(ab)>>8)
	if n == 6 {
		o = ac
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	cQ = *(*int32)(unsafe.Add(a, uint32((cP^ac)&255<<2)+uint32(_consts[184])))
	o = cQ ^ int32(uint32(ac)>>8)
a:
	ad = o ^ -1
w:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(cR))) = ad
	bl = J + af
	if uint64(bl) < uint64(l2) {
		ak = ad
		J = bl
		goto o
	}
c:
	return 0
x:
	cS = Fn27609(m, K, l1, l2, 11)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto y
	}
	ae = cS
	goto l
h:
	bm = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if bm == 1 {
		goto x
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = 18
	goto k
y:
	return 0
m:
	v = l0 + 8
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag == 0 {
		goto z
	}
	ah = Fn27625(m, ag)
	a = m.M
	if v == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = bp
A:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ai
d:
	return -1
z:
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 18
	ai = 0
	goto A
n:
	N = l0 + 8
	if N != 0 {
		goto B
	}
C:
	return -1
B:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 27
	*(*int32)(unsafe.Add(a, uint32(N))) = 6
	goto C
p:
	af = bj
	goto q
r:
	ad = 0
	goto w
s:
	if f&3 == 0 {
		q = f
		t = p
		u = B
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bs = *(*int32)(unsafe.Add(a, uint32((br^B)&255<<2)+uint32(_consts[184])))
	O = bs ^ int32(uint32(B)>>8)
	al = 1
	am = f + al
	an = p - al
	if an == 0 {
		goto e
	}
	if am&3 == 0 {
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	P = 2
	bu = *(*int32)(unsafe.Add(a, uint32((bt^O)&255<<(uint(P)%32))+uint32(_consts[184])))
	Q = bu ^ int32(uint32(O)>>8)
	ao = f + P
	ap = p - P
	if ap == 0 {
		goto f
	}
	if ao&3 == 0 {
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bw = *(*int32)(unsafe.Add(a, uint32((bv^Q)&255<<2)+uint32(_consts[184])))
	R = bw ^ int32(uint32(Q)>>8)
	aq = 3
	ar = f + aq
	as = p - aq
	if as == 0 {
		goto g
	}
	if ar&3 == 0 {
		goto g
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	by = *(*int32)(unsafe.Add(a, uint32((bx^R)&255<<2)+uint32(_consts[184])))
	at = 4
	q = f + at
	t = p - at
	u = by ^ int32(uint32(R)>>8)
b:
	S = base.I32_div_u_s(t, int32(20))
	au = S - 1
	if au == 0 {
		goto D
	}
	av = u
	r = q
	aw = i
	ax = i
	ay = i
	az = i
	aA = au
E:
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	C = bz ^ av
	w = 22
	e = 1020
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[185])))
	x = 14
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(x)%32))&e)+uint32(_consts[186])))
	y = 6
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(y)%32))&e)+uint32(_consts[187])))
	z = 255
	A = 2
	bD = *(*int32)(unsafe.Add(a, uint32(C&z<<(uint(A)%32))+uint32(_consts[188])))
	aB = bA ^ (bB ^ (bC ^ bD))
	bE = *(*int32)(unsafe.Add(a, uint32(r+16)))
	D = bE ^ az
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[185])))
	bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(x)%32))&e)+uint32(_consts[186])))
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(y)%32))&e)+uint32(_consts[187])))
	bI = *(*int32)(unsafe.Add(a, uint32(D&z<<(uint(A)%32))+uint32(_consts[188])))
	aC = bF ^ (bG ^ (bH ^ bI))
	bJ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	E = bJ ^ ay
	bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[185])))
	bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(x)%32))&e)+uint32(_consts[186])))
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(y)%32))&e)+uint32(_consts[187])))
	bN = *(*int32)(unsafe.Add(a, uint32(E&z<<(uint(A)%32))+uint32(_consts[188])))
	aD = bK ^ (bL ^ (bM ^ bN))
	bO = *(*int32)(unsafe.Add(a, uint32(r+8)))
	F = bO ^ aw
	bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(w)%32))&e)+uint32(_consts[185])))
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(x)%32))&e)+uint32(_consts[186])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(y)%32))&e)+uint32(_consts[187])))
	bS = *(*int32)(unsafe.Add(a, uint32(F&z<<(uint(A)%32))+uint32(_consts[188])))
	aE = bP ^ (bQ ^ (bR ^ bS))
	bT = *(*int32)(unsafe.Add(a, uint32(r+4)))
	G = bT ^ ax
	bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(w)%32))&e)+uint32(_consts[185])))
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(x)%32))&e)+uint32(_consts[186])))
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(y)%32))&e)+uint32(_consts[187])))
	bX = *(*int32)(unsafe.Add(a, uint32(G&z<<(uint(A)%32))+uint32(_consts[188])))
	aF = bU ^ (bV ^ (bW ^ bX))
	aG = aA - 1
	if aG != 0 {
		av = aB
		r = r + 20
		aw = aE
		ax = aF
		ay = aD
		az = aC
		aA = aG
		goto E
	}
	aH = 20
	s = q + S*aH - aH
	aI = aB
	aJ = aE
	aK = aF
	aL = aD
	aM = aC
F:
	bY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	aN = b2 ^ aI
	b = 8
	c = 255
	d = 2
	b3 = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[184])))
	aO = int32(uint32(aN)>>(uint(b)%32)) ^ b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[184])))
	aP = int32(uint32(aO)>>(uint(b)%32)) ^ b4
	b5 = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[184])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[184])))
	aR = b1 ^ (b6 ^ aK) ^ int32(uint32(aQ)>>(uint(b)%32))
	b7 = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[184])))
	aS = int32(uint32(aR)>>(uint(b)%32)) ^ b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[184])))
	aT = int32(uint32(aS)>>(uint(b)%32)) ^ b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aT&c<<(uint(d)%32))+uint32(_consts[184])))
	aU = int32(uint32(aT)>>(uint(b)%32)) ^ b9
	ca = *(*int32)(unsafe.Add(a, uint32(aU&c<<(uint(d)%32))+uint32(_consts[184])))
	aV = b0 ^ (ca ^ aJ) ^ int32(uint32(aU)>>(uint(b)%32))
	cb = *(*int32)(unsafe.Add(a, uint32(aV&c<<(uint(d)%32))+uint32(_consts[184])))
	aW = int32(uint32(aV)>>(uint(b)%32)) ^ cb
	cc = *(*int32)(unsafe.Add(a, uint32(aW&c<<(uint(d)%32))+uint32(_consts[184])))
	aX = int32(uint32(aW)>>(uint(b)%32)) ^ cc
	cd = *(*int32)(unsafe.Add(a, uint32(aX&c<<(uint(d)%32))+uint32(_consts[184])))
	aY = int32(uint32(aX)>>(uint(b)%32)) ^ cd
	ce = *(*int32)(unsafe.Add(a, uint32(aY&c<<(uint(d)%32))+uint32(_consts[184])))
	aZ = bZ ^ (ce ^ aL) ^ int32(uint32(aY)>>(uint(b)%32))
	cf = *(*int32)(unsafe.Add(a, uint32(aZ&c<<(uint(d)%32))+uint32(_consts[184])))
	a0 = int32(uint32(aZ)>>(uint(b)%32)) ^ cf
	cg = *(*int32)(unsafe.Add(a, uint32(a0&c<<(uint(d)%32))+uint32(_consts[184])))
	a1 = int32(uint32(a0)>>(uint(b)%32)) ^ cg
	ch = *(*int32)(unsafe.Add(a, uint32(a1&c<<(uint(d)%32))+uint32(_consts[184])))
	a2 = int32(uint32(a1)>>(uint(b)%32)) ^ ch
	ci = *(*int32)(unsafe.Add(a, uint32(a2&c<<(uint(d)%32))+uint32(_consts[184])))
	a3 = bY ^ (ci ^ aM) ^ int32(uint32(a2)>>(uint(b)%32))
	cj = *(*int32)(unsafe.Add(a, uint32(a3&c<<(uint(d)%32))+uint32(_consts[184])))
	a4 = int32(uint32(a3)>>(uint(b)%32)) ^ cj
	ck = *(*int32)(unsafe.Add(a, uint32(a4&c<<(uint(d)%32))+uint32(_consts[184])))
	a5 = int32(uint32(a4)>>(uint(b)%32)) ^ ck
	cl = *(*int32)(unsafe.Add(a, uint32(a5&c<<(uint(d)%32))+uint32(_consts[184])))
	a6 = int32(uint32(a5)>>(uint(b)%32)) ^ cl
	cm = *(*int32)(unsafe.Add(a, uint32(a6&c<<(uint(d)%32))+uint32(_consts[184])))
	T = s + 20
	H = t + S*-20
	U = int32(uint32(a6)>>(uint(b)%32)) ^ cm
	goto t
e:
	q = am
	t = an
	u = O
	goto b
f:
	q = ao
	t = ap
	u = Q
	goto b
g:
	q = ar
	t = as
	u = R
	goto b
D:
	s = q
	aI = u
	aJ = i
	aK = i
	aL = i
	aM = i
	goto F
u:
	g = T
	a7 = H
	V = U
G:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	k = 255
	j = 2
	co = *(*int32)(unsafe.Add(a, uint32((cn^V)&k<<(uint(j)%32))+uint32(_consts[184])))
	h = 8
	a8 = co ^ int32(uint32(V)>>(uint(h)%32))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	cq = *(*int32)(unsafe.Add(a, uint32((cp^a8)&k<<(uint(j)%32))+uint32(_consts[184])))
	a9 = int32(uint32(a8)>>(uint(h)%32)) ^ cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(g+j))))
	cs = *(*int32)(unsafe.Add(a, uint32((cr^a9)&k<<(uint(j)%32))+uint32(_consts[184])))
	ba = int32(uint32(a9)>>(uint(h)%32)) ^ cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	cu = *(*int32)(unsafe.Add(a, uint32((ct^ba)&k<<(uint(j)%32))+uint32(_consts[184])))
	bb = int32(uint32(ba)>>(uint(h)%32)) ^ cu
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	cw = *(*int32)(unsafe.Add(a, uint32((cv^bb)&k<<(uint(j)%32))+uint32(_consts[184])))
	bc = int32(uint32(bb)>>(uint(h)%32)) ^ cw
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	cy = *(*int32)(unsafe.Add(a, uint32((cx^bc)&k<<(uint(j)%32))+uint32(_consts[184])))
	bd = int32(uint32(bc)>>(uint(h)%32)) ^ cy
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	cA = *(*int32)(unsafe.Add(a, uint32((cz^bd)&k<<(uint(j)%32))+uint32(_consts[184])))
	be = int32(uint32(bd)>>(uint(h)%32)) ^ cA
	bf = 7
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(g+bf))))
	cC = *(*int32)(unsafe.Add(a, uint32((cB^be)&k<<(uint(j)%32))+uint32(_consts[184])))
	bg = int32(uint32(be)>>(uint(h)%32)) ^ cC
	bh = g + h
	W = a7 - h
	if uint32(bf) < uint32(W) {
		g = bh
		a7 = W
		V = bg
		goto G
	}
	l = bh
	n = W
	I = bg
	goto v
}
func Fn27631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, h, o, p, c, q, r, s, i, d, j, t, u, k, l int32
	var v, e, w, f, g int32
	var x, y int64
	n = m.G0
	b = n - 144
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if q < 0 {
		goto d
	}
	s = Fn27882(m, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if s == 0 {
		d = i
		goto a
	}
	Fn27883(m, c)
	a = m.M
	d = i
a:
	if d < 0 {
		goto e
	}
	j = d
f:
	t = Fn12035(m, j, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	k = t
h:
	if k < 0 {
		goto i
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(e)
	w = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 9
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(base.B2i32(f&61440 == 32768))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = int32(uint32(f)>>7)&e | f<<16 ^ e
	g = e
b:
	m.G0 = b + 144
	return g
c:
	o = Fn12064(m, h, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		k = o
		goto h
	}
g:
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d = r
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[131])) = 8
	j = -1
	goto f
i:
	l = *(*int32)(unsafe.Add(a, _consts[131]))
	if l == 44 {
		goto j
	}
	if l0 != 0 {
		goto k
	}
l:
	g = 0
	goto b
j:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(v)
	g = 1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	goto l
}
func Fn27646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var v, b, c, d, e, f, g, h, w, i, j, x, y, k, l, n int32
	var z, o, A, B, p, q, C, D, r, s int32
	var t, u int64
	v = m.G0
	b = v - 16
	m.G0 = b
	if l3 != 0 {
		c = l2
		t = l3
		d = l1
		for {
			e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			if l1 != 0 {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				g = e ^ int32(uint32((f&65533^3)*(f|2))>>8)
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(g)
				h = g
			} else {
				h = e
			}
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
			w = *(*int32)(unsafe.Add(a, uint32(l0)))
			i = b + 15
			if i == 0 {
				k = 0
			} else {
				j = w ^ -1 ^ -1
				x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
				y = *(*int32)(unsafe.Add(a, uint32((x^j)&255<<2)+uint32(_consts[184])))
				k = y ^ int32(uint32(j)>>8) ^ -1
			}
			l = -1
			n = k ^ l
			*(*int32)(unsafe.Add(a, uint32(l0))) = n
			z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			o = (z+n&255)*134775813 + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
			A = int32(uint32(o) >> 24)
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(A)
			B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			p = b + 15
			if p == 0 {
				r = 0
			} else {
				q = B ^ l ^ -1
				C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
				D = *(*int32)(unsafe.Add(a, uint32((C^q)&255<<2)+uint32(_consts[184])))
				r = D ^ int32(uint32(q)>>8) ^ -1
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r ^ -1
			s = 1
			u = t - 1
			if u != 0 {
				c = c + s
				t = u
				d = d + s
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = b + 16
	return
}
func Fn27830(m *base.Module, l0 float64) float64 {
	k := m.M
	var A, i, j, B int32
	var l, b, n, o, p, h, a, q, c, r, s, t, e, u, v, d float64
	var w, x, y, f, z, g float64
	A = m.G0
	i = A - 16
	m.G0 = i
	j = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(j) <= 1072243195 {
		if uint32(j) < 1044816030 {
			g = float64(1)
		} else {
			l = float64(1)
			b = base.F64_mul(l0, l0)
			n = base.F64_mul(b, float64(0.5))
			o = base.F64_sub(l, n)
			p = base.F64_mul(b, b)
			g = base.F64_add(o, base.F64_add(base.F64_sub(base.F64_sub(l, o), n), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(p, p), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, float64(0)))))
		}
	} else {
		if 2146435072 <= uint32(j) {
			g = base.F64_sub(l0, l0)
		} else {
			B = Fn27828(m, l0, i)
			k = m.M
			h = *(*float64)(unsafe.Add(k, uint32(i)+8))
			a = *(*float64)(unsafe.Add(k, uint32(i)))
			switch B&3 - 1 {
			case 0:
				e = base.F64_mul(a, a)
				u = base.F64_mul(a, e)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(u, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(u, float64(0.16666666666666632)))))
			case 1:
				v = float64(1)
				d = base.F64_mul(a, a)
				w = base.F64_mul(d, float64(0.5))
				x = base.F64_sub(v, w)
				y = base.F64_mul(d, d)
				g = base.F64_neg(base.F64_add(x, base.F64_add(base.F64_sub(base.F64_sub(v, x), w), base.F64_sub(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(y, y), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			case 2:
				f = base.F64_mul(a, a)
				z = base.F64_mul(a, f)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(z, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(z, float64(0.16666666666666632))))
			default:
				q = float64(1)
				c = base.F64_mul(a, a)
				r = base.F64_mul(c, float64(0.5))
				s = base.F64_sub(q, r)
				t = base.F64_mul(c, c)
				g = base.F64_add(s, base.F64_add(base.F64_sub(base.F64_sub(q, s), r), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(t, t), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			}
		}
	}
	m.G0 = i + 16
	return g
}
func Fn27852(m *base.Module, l0 float64) float64 {
	k := m.M
	var w, i, j, x int32
	var d, h, a, e, l, n, b, o, p, q, f, r, s, c, t, u float64
	var v, g float64
	w = m.G0
	i = w - 16
	m.G0 = i
	j = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(j) <= 1072243195 {
		if uint32(j) < 1045430272 {
			g = l0
		} else {
			d = base.F64_mul(l0, l0)
			g = base.F64_add(base.F64_mul(base.F64_mul(l0, d), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(base.F64_mul(d, base.F64_mul(d, d)), base.F64_add(base.F64_mul(d, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), l0)
		}
	} else {
		if 2146435072 <= uint32(j) {
			g = base.F64_sub(l0, l0)
		} else {
			x = Fn27828(m, l0, i)
			k = m.M
			h = *(*float64)(unsafe.Add(k, uint32(i)+8))
			a = *(*float64)(unsafe.Add(k, uint32(i)))
			switch x&3 - 1 {
			case 0:
				n = float64(1)
				b = base.F64_mul(a, a)
				o = base.F64_mul(b, float64(0.5))
				p = base.F64_sub(n, o)
				q = base.F64_mul(b, b)
				g = base.F64_add(p, base.F64_add(base.F64_sub(base.F64_sub(n, p), o), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(q, q), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			case 1:
				f = base.F64_mul(a, a)
				r = base.F64_mul(a, f)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(r, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(r, float64(0.16666666666666632)))))
			case 2:
				s = float64(1)
				c = base.F64_mul(a, a)
				t = base.F64_mul(c, float64(0.5))
				u = base.F64_sub(s, t)
				v = base.F64_mul(c, c)
				g = base.F64_neg(base.F64_add(u, base.F64_add(base.F64_sub(base.F64_sub(s, u), t), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(v, v), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			default:
				e = base.F64_mul(a, a)
				l = base.F64_mul(a, e)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(l, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(l, float64(0.16666666666666632))))
			}
		}
	}
	m.G0 = i + 16
	return g
}
func Fn27910(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, j, k, g, p, l, q, n, d, r, s, t, u, c, v, o int32
	var h, w, x, y, z, e, b, f, A int32
	_ = s
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = j - 1 | j
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k&8 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = g + p
	l = 0
e:
	if l != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = q
f:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(n-d) < uint32(l1) {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if u < 0 {
		e = l0
		b = l1
		f = d
		goto a
	}
	if l1 == 0 {
		e = l0
		b = l1
		f = d
		goto a
	}
	c = 0
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+(l0+l1)-1))))
	if v == 10 {
		goto i
	}
	o = c - 1
	if l1+o != 0 {
		c = o
		goto h
	}
	e = l0
	b = l1
	f = d
a:
	if b != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = A + b
b:
	return
c:
	n = i
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k | 32
	l = -1
	goto e
g:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, l1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
l:
	return
i:
	h = l1 + c
	w = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto l
	}
	if uint32(x) < uint32(h) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	e = l0 + h
	b = 0 - c
	f = z
	goto a
j:
	base.MemoryCopy(m, f, e, b)
	goto k
}
func Fn27955(m *base.Module, l0 int32) int32 {
	b := m.M
	var u, d, v, e, w, j, f, x, g, a, k, l, n, o, h, p int32
	var q, r, i, s, t, y, c int32
	if l0&3 == 0 {
		a = l0
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u == 0 {
		goto c
	}
	d = l0 + 1
	if d&3 == 0 {
		a = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if v == 0 {
		c = d
		goto b
	}
	e = l0 + 2
	if e&3 == 0 {
		a = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if w == 0 {
		c = e
		goto b
	}
	j = 3
	f = l0 + j
	if f&j == 0 {
		a = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if x == 0 {
		c = f
		goto b
	}
	g = l0 + 4
	if g&3 != 0 {
		c = g
		goto b
	}
	a = g
a:
	k = a - 5
	l = a - 4
d:
	n = 4
	o = k + n
	h = l + n
	p = *(*int32)(unsafe.Add(b, uint32(h)))
	q = -2139062144
	if (16843008-p|p)&q == q {
		k = o
		l = h
		goto d
	}
	r = o
	i = h
e:
	s = 1
	t = r + s
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if y != 0 {
		r = t
		i = i + s
		goto e
	}
	c = t
b:
	return c - l0
c:
	return 0
}
