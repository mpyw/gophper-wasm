//go:build !arm64 && !amd64

package p175

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p174"
	"unsafe"
)

func Fn163(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, e, f, c, j, k, b, g, l, n, o, p, q, h int32
	var r, s, t int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto c
	}
d:
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = 0
	f = d
	c = i
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j&4 != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = k
	g = c + 24
g:
	if b == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch l {
	case 0, 10:
		goto a
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch n - 4 {
	case 0:
		goto h
	default:
	case 4:
		goto i
	case 9:
		goto j
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn164(m, p, b, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto k
	}
a:
	h = f - 1
	if h != 0 {
		e = b
		f = h
		c = g
		goto e
	}
	goto d
f:
	b = e
	g = c + 16
	goto g
j:
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	t = *(*int64)(unsafe.Add(a, uint32(b+21)))
	if s^7308901816747256180|(t^7309475735945965167) == 0 {
		goto a
	}
	goto b
i:
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if r != 7308901816747256180 {
		goto b
	}
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 1702125924 {
		goto b
	}
	goto a
k:
	return
}
func Fn205(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, p, f, q, g, h, r, i, j, k, l, s, n, t, u, v int32
	var w, b, c, x, y, z, d, A, B, C, D, o, E int32
	_ = u
	e = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != e {
		goto c
	}
	h = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 7 {
		goto d
	}
	i = 6
	j = h
	k = 9
	l = 1
e:
	Fn9530(m, k, l, 0, i, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Fn9574(m, l1, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn11258(m, n, 8809347, 13)
	a = m.M
	if b == 0 {
		goto a
	}
	c = Fn11258(m, n, 8817630, 8)
	a = m.M
	if c == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if x != 4 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(y-4) < 4294967293 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z != 6 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = Fn28022(m, d+16)
	a = m.M
	if A != B {
		goto a
	}
	C = Fn203(m, w-24, d, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto f
	}
a:
	o = 0
	Fn11878(m, o, 8491725, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
f:
	return
c:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = 0
		i = g
		j = 0
		k = e
		l = g
		goto e
	}
b:
	return
}
func Fn247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, v, j, w, x, k, l, n, o, y, z, g, A, B, p int32
	var C, q, D, r, s, e, E, F, b, t, G, f, H, I, J, K int32
	var L, N, O, c, d, P, Q, u int32
	var R, S, T, U, V, W, X, Y int64
	h = 0
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 7 {
		goto f
	}
	k = 9
	l = 6
	n = 1
	o = l0 + 48
g:
	Fn9530(m, k, n, 0, l, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	A = Fn244(m, z-32, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if A == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if q != 0 {
		goto i
	}
j:
	return
e:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		k = i
		l = h
		n = h
		o = 0
		goto g
	}
c:
	return
h:
	p = 0
	Fn11878(m, p, 8492106, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	return
i:
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = h
	s = q
	e = D
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if E&4 != 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = F
	t = e + 24
m:
	if b == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch G {
	case 0, 10:
		goto d
	default:
	}
	f = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch H - 3 {
	case 0:
		goto n
	default:
		c = f
	case 2:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 8:
		goto r
	case 13:
		goto s
	case 15:
		goto t
	}
a:
	d = c
b:
	if d != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn164(m, P, b, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
d:
	u = s - 1
	if u != 0 {
		r = b
		s = u
		e = t
		goto k
	}
	goto j
l:
	b = r
	t = e + 16
	goto m
s:
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int64)(unsafe.Add(a, uint32(b+24)))
	c = base.B2i32(X^6874010861743337065|(Y^7310575178854198885) == 0)
	goto a
t:
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	V = *(*int64)(unsafe.Add(a, uint32(b+24)))
	W = int64(*(*uint16)(unsafe.Add(a, uint32(b+32))))
	d = base.B2i32(U^6874010861743337065|(V^7017839073089909875)|(W^25972) == 0)
	goto b
r:
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	T = *(*int64)(unsafe.Add(a, uint32(b+19)))
	if S^7954890152741135730|(T^8315161612809040501) != 0 {
		c = f
		goto a
	}
	d = 1
	goto b
q:
	R = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if R != 7809653462537629289 {
		c = f
		goto a
	}
	d = 1
	goto b
n:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+18))))
	if N^28261|(O^100) != 0 {
		c = f
		goto a
	}
	d = 1
	goto b
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b+19)))
	if K^1920103779|(L^1953391986) != 0 {
		c = f
		goto a
	}
	d = 1
	goto b
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if I^1918989427|(J^116) != 0 {
		c = f
		goto a
	}
	d = 1
	goto b
}
func Fn362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, s, t, f, u, b, v, i, j, k, w, l, n, g, o int32
	var h, x, y, p, z, c, q, A, B, C, d, D int32
	_ = B
	e = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < e {
		goto e
	}
	if l0 == 0 {
		d = e
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if t&1 != 0 {
		d = e
		goto b
	}
	f = Fn404(m, l0, 8992232, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		d = e
		goto b
	}
	if l1 != 0 {
		c = l1
		goto c
	}
	b = Fn412(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	i = 0
	j = b + 16
	if j == i {
		g = i
		goto d
	}
	k = Fn27996(m, j, 23245216, 157, 8, 8783)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		g = -1
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 23 {
		goto g
	}
	n = l
h:
	g = n
d:
	o = 0
	if o < g {
		goto i
	}
	h = o
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if x&64 != 0 {
		c = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	p = y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		c = h
		goto c
	}
	Fn9443(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = h
c:
	q = Fn12679(m, 175, 176, f, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto b
	}
	B = Fn9235(m, f, 3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
b:
	D = m.G0
	m.G0 = D + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	c = 0
	goto c
g:
	n = 2
	goto h
i:
	h = g
	goto j
}
func Fn772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, n, o, d, p, q, e, f, r, g, h, c int32
	var s, t, u, v int32
	i = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(i)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	l = Fn9565(m, k, 8990894, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if o != 0 {
		goto c
	}
	d = 8
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if e == 0 {
		goto e
	}
	g = e
f:
	h = 0
	c = Fn817(m, h, q, p, d, h, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	v = u | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(v)
b:
	m.G0 = b + 48
	return
a:
	return
c:
	d = 9
	goto d
e:
	f = Fn9271(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = f
	g = f
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, d, c, t, j, e, f, g, k, l, n, h, o, i, p, q int32
	var u, v, r, w, b, x, y, z, A, B, C, D int32
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	d = *(*int32)(unsafe.Add(a, uint32(s)+92))
	if d != l1 {
		goto d
	}
e:
	p = l0 - 16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto f
	}
	b = q
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if x&64 != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 262
	return l4
a:
	if c != 5 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if z^1818321779|(A^101) != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = B
	return l4
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != t {
		goto a
	}
	j = 16
	e = 0
	if c == e {
		i = e
		goto c
	}
	f = l1 + j
	g = d + j
	k = c
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l == n {
		goto j
	}
	i = l - n
c:
	if i != 0 {
		goto a
	}
	goto e
j:
	h = 1
	o = k - h
	if o != 0 {
		f = f + h
		g = g + h
		k = o
		goto i
	}
	i = e
	goto c
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	v = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	r = Fn901(m, u, v)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(p))) = r
		b = r
		goto g
	}
k:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 6
	return l4
b:
	C = Fn11558(m, l0, l1, l2, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto k
	}
	return C
}
func Fn891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, d, w, b, x, y, j, z, A, k, B, C, D, f, l, E int32
	var n, o, F, g, G, H, I, c, p, J, K, L, q, N, h, i int32
	var r, s, t, e, u int32
	v = m.G0
	d = v - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn893(m, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B == l1^1 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = C + D
	l = k
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if E != 0 {
		goto i
	}
	n = 1
	o = l - n
	if o != 0 {
		f = f + n
		l = o
		goto h
	}
	c = b
b:
	p = 1
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	if c == J {
		e = p
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = K + L
	if q == 0 {
		e = p
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = N
	i = q - 1
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = base.B2i32(r == 0)
	if r != 0 {
		e = s
		goto c
	}
	t = 1
	if i != 0 {
		h = h + t
		i = i - t
		goto j
	}
	e = s
c:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != 0 {
		goto k
	}
l:
	m.G0 = d + 16
	return u
a:
	return 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, z, A, j)
	goto e
f:
	c = b
	goto b
g:
	c = b
	goto b
i:
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	g = Fn889(m, b, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	Fn895(m, d+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	c = g
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	goto l
}
func Fn893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, f, d, g, e, o, p, b, h, i, j, k, q int32
	var l int64
	n = m.G0
	c = n - 16
	m.G0 = c
	f = l0 + 27
	l = base.I64_extend_i32_u(f) + base.I64_extend_i32_u(l1)
	if uint64(l) < 4294967296 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	Fn11874(m, k, 9229755, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = base.I32_wrap_i64(l) & -8
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	if g == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if uint32(256-e) < uint32(d) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = e + d
	b = e + g
	h = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	i = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = l0 + l1
	if j != 0 {
		goto e
	}
f:
	m.G0 = c + 16
	return b
a:
	o = Fn9490(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = o
		h = 1
		goto d
	}
c:
	return 0
e:
	base.MemoryFill(m, i, int32(0), j)
	goto f
}
func Fn1017(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64) int32 {
	a := m.M
	var d, i, b, j, e, k, c, l, n, o, p, q, r, s, t, f int32
	var g, u, h int32
	d = 0
	i = m.G0
	b = i - 96
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j == d {
		goto b
	}
	e = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = k + e
	c = 4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = base.I32_trunc_sat_f64_s(l4)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = base.I32_trunc_sat_f64_s(l3)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = base.I32_trunc_sat_f64_s(l2)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = base.I32_trunc_sat_f64_s(l1)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 504
	Fn1041(m, l0, l0+60, b, 5, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n != 0 {
		goto c
	}
	g = e
d:
	Fn11805(m, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = g
e:
	m.G0 = b + 96
	return h
b:
	h = d
	goto e
a:
	return 0
c:
	Fn986(m, l0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p == 4 {
		goto f
	}
	r = Fn11642(m, b, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = r
g:
	g = base.B2i32(f != 0)
	goto d
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	f = q
	goto g
}
func Fn1030(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, Q, d, y, R, z, S, e, b, T, i, f, U, A, V, j int32
	var k, B, C, D, g, E, h, F, W, l, X, n, o, p, G, H int32
	var Y, Z, aa, I, ab, q, J, K, L, N, ac, r, O, ad, ae, s int32
	var P, af, t, u, v, w, x, ag int32
	c = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	y = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != y {
		goto h
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[8]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 8 {
		goto i
	}
	s = b
j:
	P = 1
	if s == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = 3
	u = e
	v = P
	w = af + 16
	x = 0
b:
	Fn9530(m, t, v, w, x, u)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
d:
	m.G0 = d + 16
	return
h:
	z = 1
	Fn9529(m, z, z)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		t = y
		u = c
		v = c
		w = c
		x = 0
		goto b
	}
c:
	return
i:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		l = i
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f == b {
		l = i
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if U&1 != 0 {
		goto l
	}
	D = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(g == b)
	if g == b {
		h = E
		goto a
	}
	if g != 0 {
		D = g
		goto m
	}
	h = E
a:
	F = h
n:
	if F == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	l = W
e:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l-48))))
	if X != 1 {
		goto d
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	if o == n {
		r = n
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if G == 1 {
		N = p
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(H)+24)))
	if Y&252 == 204 {
		goto p
	}
	q = p
	J = G
q:
	switch J - 1 {
	case 0:
		N = q
		goto g
	case 1:
		goto r
	default:
		r = n
	}
f:
	O = r
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	Fn11878(m, 0, 8726083, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	goto d
o:
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	s = ae
	goto j
l:
	A = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if A == 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = V
	k = A - 1
u:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = base.B2i32(B == b)
	if B == b {
		h = C
		goto a
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto u
	}
	h = C
	goto a
t:
	F = 0
	goto n
g:
	ac = *(*int32)(unsafe.Add(a, uint32(N)+8))
	r = ac + 16
	goto f
r:
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if K != 0 {
		goto v
	}
	L = 8676233
w:
	O = L
	goto s
p:
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = *(*int32)(unsafe.Add(a, uint32(H)+16))
	I = *(*int32)(unsafe.Add(a, uint32(Z+aa<<2)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	q = I
	J = ab
	goto q
v:
	L = K + 16
	goto w
k:
	t = 9
	u = e
	v = P
	w = c
	x = 18
	goto b
}
func Fn1158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, j, b, k, l, n, o, d, p, q, r, s, t, u, h, c int32
	var g, i, v, e, w, x, y, z, A, B int32
	_ = w
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	l = Fn9565(m, k, 8509642, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = Fn12483(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = h - 16
	g = 0
	if c == g {
		e = g
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		e = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	e = v
c:
	if e == 0 {
		goto d
	}
	w = Fn398(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn400(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(h-12))) = 0
	Fn399(m, c, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn397(m, c, d, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
e:
	Fn1206(m, 11, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = Fn12689(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = t
	goto g
}
func Fn1204(m *base.Module, l0 int32) {
	a := m.M
	var n, b, o, p, f, g, d, h, i, q, c, j, r, s, e, t int32
	var k, u, v, l, w, x, y int32
	var z int64
	n = m.G0
	b = n - 16
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if o != 1 {
		goto d
	}
e:
	m.G0 = b + 16
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = 1
	g = p + f
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = g
	z = *(*int64)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = z
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if h == 0 {
		goto a
	}
	i = l0 + 72
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = *(*int32)(unsafe.Add(a, uint32(q-16)))
	j = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if j == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if r != 2 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	l = s
f:
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.T0[w].(func(*base.Module, int32, int32, int32))(m, c, g, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
a:
	Fn11805(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if base.B2i32(e != 9908032)&base.B2i32(e != 9908104) != 0 {
		l = e
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	k = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if k == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn1511(m, k, i, u)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto a
	}
c:
	return
}
func Fn1209(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, r, b, s, t, u, g, c, d, v, i, j, h, k, w, e int32
	var l, x, n, y, z, A, o, B, C, p, q, D, E, F, G, H int32
	_ = G
	f = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	t = Fn9565(m, s, 8626364, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g == 0 {
		goto d
	}
	c = 1
	d = Fn12324(m, g, -1, c)
	a = m.M
	if d == 0 {
		e = c
		goto c
	}
	if g == d {
		e = c
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if v == 58 {
		goto e
	}
	k = d
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	e = base.B2i32(w&255 != 0)
c:
	l = e
g:
	if l != 0 {
		goto h
	}
	n = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A != 0 {
		goto i
	}
	o = n
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C != 0 {
		goto k
	}
	p = 0
l:
	q = Fn12479(m, n, y, o, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	G = Fn1545(m, l1, F, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	l = -1
	goto g
e:
	i = 1
	j = d + i
	h = Fn12324(m, j, -1, i)
	a = m.M
	if h == 0 {
		e = c
		goto c
	}
	if j == h {
		e = c
		goto c
	}
	k = h
	goto f
h:
	Fn1206(m, 14, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	o = z
	goto j
k:
	p = B
	goto l
m:
	Fn1206(m, 11, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, ab, j, ac, g, D, p, b, c, s, E, t, F, u, ad, G int32
	var ae, af, ag, k, f, l, h, v, w, ah, ai, H, I, J, K, x int32
	var y, aj, ak, L, N, O, P, Q, R, d, e, z, n, S, al, T int32
	var U, A, V, W, i, X, Y, q, am, Z, an, ao, ap, aq, ar, as int32
	var at, au, av, aa, B, o, aw, ax, ay, az, r int32
	C = 0
	ab = m.G0
	j = ab - 16
	m.G0 = j
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l1
	if l2 == C {
		goto d
	}
	g = l1 + l2
	D = l1
	p = l1
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = j + 12
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	l = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	h = l & 255
	if 0 <= l {
		X = h
		goto k
	}
	if uint32(l) <= 4294967263 {
		goto l
	}
	if uint32(l) <= 4294967279 {
		goto m
	}
	if 4294967284 < uint32(l) {
		goto e
	}
	x = h & 7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if g == f {
		goto n
	}
	switch h - 240 {
	case 0:
		goto o
	default:
		d = f
		e = 3
	case 4:
		goto p
	}
a:
	if uint32(d) < uint32(g) {
		goto q
	}
	V = d
	W = e
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	i = W
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	X = 3145727
k:
	q = X
h:
	if uint32(q) <= 1114111 {
		goto s
	}
	Z = -1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, an, p, D-p)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	if ap != 0 {
		r = Z
		goto g
	}
	if q == 3145727 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, as, 8388673, 3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	if au != 0 {
		r = Z
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = aa
	o = aa
u:
	if B != g {
		D = B
		p = o
		goto i
	}
	if g == o {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, aw, o, g-o)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto f
	}
	if ay == 0 {
		goto d
	}
	r = -1
g:
	m.G0 = j + 16
	return r
d:
	r = 0
	goto g
e:
	q = 2097151
	goto h
b:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(Y)
	goto e
j:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if F == E {
		d = t
		e = s
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32(u) < uint32(F) {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if uint32(ad) < uint32(u) {
		goto b
	}
	G = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t + G
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u&63 | af<<6
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	d = ag
	e = s - G
	goto a
l:
	if uint32(l) < 4294967234 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h & 31
	d = f
	e = 1
	goto a
m:
	v = h & 15
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if g == f {
		goto v
	}
	switch h - 224 {
	case 0:
		goto w
	default:
		d = f
		e = 2
		goto a
	case 13:
		goto x
	}
v:
	w = 2
	switch h - 224 {
	case 0:
		goto y
	default:
		i = w
		goto c
	case 13:
	}
	ai = 40832
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(ai)
	i = w
	goto c
y:
	ah = 49056
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(ah)
	i = w
	goto c
x:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if -97 < J {
		goto b
	}
	K = k + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J&31 | v<<6
	d = K
	e = 1
	goto a
w:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((H - -64)&255) < 224 {
		goto b
	}
	I = k + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H&63 | v<<6
	d = I
	e = 1
	goto a
n:
	y = 3
	switch h - 240 {
	case 0:
		goto z
	default:
		i = y
		goto c
	case 4:
	}
	ak = 36736
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(ak)
	i = y
	goto c
z:
	aj = 49040
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(aj)
	i = y
	goto c
p:
	P = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if -113 < P {
		goto b
	}
	Q = 2
	R = k + Q
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P&15 | x<<6
	d = R
	e = Q
	goto a
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((L - -64)&255) < 208 {
		goto b
	}
	N = 2
	O = k + N
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L&63 | x<<6
	d = O
	e = N
	goto a
q:
	z = e - 1
	n = d
A:
	S = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if -64 <= S {
		goto B
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = S&63 | al<<6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	if z == 0 {
		goto C
	}
	U = 1
	A = n + U
	if A != g {
		z = z - U
		n = A
		goto A
	}
	V = A
	W = d + e - g
	goto r
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	q = T
	goto h
s:
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = am
	o = p
	goto u
f:
	return 0
t:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(ar)+36)) = 14
	goto d
}
func Fn1352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, h, d, i, c, j, e, k, l, n, o, p, f, q, r, s int32
	var g, t int32
	b = Fn9490(m, l2&-8+24)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = b + 16
	if l2 != 0 {
		goto d
	}
e:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+d))) = uint8(i)
	c = Fn9490(m, l4&-8+24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if l4 != 0 {
		goto f
	}
g:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+e))) = uint8(k)
	l = Fn1348(m, l0, b, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	return l
a:
	return 0
d:
	base.MemoryCopy(m, d, l1, l2)
	goto e
f:
	base.MemoryCopy(m, e, l3, l4)
	goto g
}
func Fn1421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, S, i, t, T, u, U, k, v, w, x, y, V, z, l, W int32
	var A, e, B, C, X, Y, Z, aa, j, c, ab, f, D, ac, ad, ae int32
	var af, E, d, F, ag, ah, ai, aj, ak, al, G, H, am, I, n, o int32
	var an, p, ao, J, b, g, q, r, K, ap, L, h, N, O, P, Q int32
	var R, aq int32
	s = 0
	S = m.G0
	i = S - 16
	m.G0 = i
	t = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != t {
		goto k
	}
	k = l0 + 48
	v = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w != 6 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z == 0 {
		e = v
		goto e
	}
	l = z
m:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W != 0 {
		goto n
	}
	A = 0
o:
	e = A
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B-16)))
	if C == 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	j = 0
	c = aa
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch ab - 1 {
	case 0:
		goto q
	default:
	case 8, 12:
		goto r
	case 10, 13:
		b = j
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p == 0 {
		b = j
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ao == 1 {
		c = p
		goto f
	}
	b = j
a:
	g = b
g:
	if e == g {
		goto s
	}
	if e == 0 {
		goto t
	}
	if g == 0 {
		goto u
	}
	q = e
	r = g
v:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if K != ap {
		goto w
	}
	L = 1
	if K != 0 {
		q = q + L
		r = r + L
		goto v
	}
	h = 1
b:
	if h != 0 {
		goto x
	}
	N = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
h:
	m.G0 = i + 16
	return
i:
	Fn9530(m, P, R, 0, O, Q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	goto h
k:
	u = 1
	Fn9529(m, u, u)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		O = 0
		P = t
		Q = s
		R = s
		goto i
	}
d:
	return
l:
	x = 1
	if w == x {
		e = v
		goto e
	}
	y = Fn9547(m, k, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	if y != 0 {
		l = y
		goto m
	}
	O = 5
	P = 9
	Q = k
	R = x
	goto i
n:
	A = l + 16
	goto o
p:
	X = *(*int32)(unsafe.Add(a, uint32(B)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	Fn11878(m, 0, 9036108, i)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	goto h
r:
	J = Fn12533(m, c)
	a = m.M
	if J != 0 {
		c = J
		goto f
	}
	b = j
	goto a
q:
	f = c
z:
	D = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if D == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ad = Fn12692(m, ac, 0)
	a = m.M
	if ad == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+36))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	g = af
	goto g
A:
	b = n
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if E != 0 {
		goto B
	}
C:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if o == n {
		b = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if an == 1 {
		f = o
		goto z
	}
	goto A
B:
	d = E
D:
	F = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if F == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	ah = Fn1356(m, F, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aj != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = Fn12692(m, ak, 8527647)
	a = m.M
	if al == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if G != 0 {
		goto E
	}
F:
	g = 0
	goto g
c:
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if I != 0 {
		d = I
		goto D
	}
	goto C
E:
	H = *(*int32)(unsafe.Add(a, uint32(G)+40))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if am != 0 {
		b = H
		goto a
	}
	goto F
s:
	h = 1
	goto b
t:
	h = 0
	goto b
u:
	h = 0
	goto b
w:
	h = 0
	goto b
x:
	N = 3
	goto y
}
func Fn1553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, u, c, v, l, b, e, f, n, o, w, g, i, j, k, p int32
	var x, q, d, r, y, h, s, z, A, B, C int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto f
	}
	c = l1
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn1553(m, l0, s, z, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
d:
	if c != l2 {
		goto j
	}
	C = m.G0
	m.G0 = C + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b = l
	e = 0
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		goto l
	}
	o = Fn12547(m, l3, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if o == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if i == g {
		goto n
	}
	if i == 0 {
		goto o
	}
	if g == 0 {
		goto p
	}
	j = i
	k = g
q:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if p != x {
		goto r
	}
	q = 1
	if p != 0 {
		j = j + q
		k = k + q
		goto q
	}
	d = 1
a:
	if d != 0 {
		goto e
	}
	h = b
c:
	if f != 0 {
		b = f
		e = h
		goto k
	}
	goto i
l:
	h = b
	goto c
b:
	return
m:
	h = b
	goto c
e:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if e == r {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
t:
	Fn370(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = e
	goto c
n:
	d = 1
	goto a
o:
	d = 0
	goto a
p:
	d = 0
	goto a
r:
	d = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	goto t
j:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c = B
	goto g
}
func Fn1611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, d, l, n, o, c, p, q, r, s, t int32
	var e, u, f, v, w, x, y, z, A int32
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9165880
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	i = Fn9565(m, h, 8625889, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = Fn12247(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	Fn9538(m, 2, 8762901, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn12251(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = Fn12483(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	Fn1206(m, 11, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = Fn12689(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = r
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	e = Fn1545(m, l1, t, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 9928960
	v = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(v)
	w = Fn1571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	goto b
}
func Fn1625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, u, e, k, l, i, v, n, o, c, d, f, w, p, q, b int32
	var x, r, s, y, z, A, t, j, g int32
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 != 0 {
		goto e
	}
	e = 9357320
f:
	k = Fn11258(m, u, e, l4)
	a = m.M
	if k == 0 {
		g = h
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	i = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if i == 0 {
		g = h
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = v + i<<4
	o = i
	c = h
g:
	d = n - 16
	f = 1 - o
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if w == 0 {
		goto i
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	x = Fn28022(m, b)
	a = m.M
	r = Fn11258(m, l1, b, x)
	a = m.M
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == e {
		goto b
	}
	y = Fn28015(m, s, e)
	a = m.M
	if y != 0 {
		j = c
		goto c
	}
b:
	if l2 == b {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if A != 0 {
		goto d
	}
	return b
a:
	return g
e:
	e = l3
	goto f
l:
	g = j
	goto a
i:
	p = 1
	q = f + p
	if q != p {
		d = d - 16
		f = q
		goto h
	}
	g = c
	goto a
c:
	if f != 0 {
		n = d
		o = 0 - f
		c = j
		goto g
	}
	goto l
j:
	return b
d:
	if c != 0 {
		goto m
	}
	t = b
n:
	j = t
	goto c
k:
	z = Fn28015(m, l2, b)
	a = m.M
	if z != 0 {
		goto d
	}
	return b
m:
	t = c
	goto n
}
func Fn1635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, w, c, d, x, e, f, j, k, l, y, n, o, z, g, h int32
	var p, A, B, C, D, E, q, F, b, r, G, s, t, H, u, I int32
	var J, K, v, L, N, O, P int32
	_ = I
	if l2 == 0 {
		goto c
	}
	c = l2 - 1
	d = Fn1636(m, l1, c, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	if l1 == e {
		g = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f <= 0 {
		g = e
		goto b
	}
	j = 1
	k = f - j
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f != j {
		goto d
	}
	n = e
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = n
	o = l + k<<2
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	g = z
b:
	h = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if h == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = Fn28022(m, h)
	a = m.M
	D = Fn1637(m, l0, B, l1, d, c, h, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = base.B2i32(D == 0)
g:
	Fn13232(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
i:
	if q != 0 {
		goto j
	}
k:
	N = Fn13252(m, 9357320)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn13234(m, l1, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
j:
	return
c:
	i = 0
	Fn11878(m, i, 8463405, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto k
	}
a:
	return
d:
	y = *(*int32)(unsafe.Add(a, uint32(l+f<<2-8)))
	n = y
	goto e
f:
	p = 0
	Fn11880(m, 8758072, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = p
	goto g
h:
	if c != 0 {
		goto l
	}
m:
	Fn9443(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto i
l:
	b = d
	r = c
n:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if uint32((G-7)&255) <= 1 {
		goto o
	}
	Fn11805(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
p:
	v = r - 1
	if v != 0 {
		b = b + 16
		r = v
		goto n
	}
	goto m
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto q
	}
	u = s
r:
	I = Fn11309(m, u, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
q:
	t = Fn11261(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	u = t
	goto r
}
func Fn1761(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	_ = p
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+14)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+15)))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = o
	*(*int32)(unsafe.Add(a, uint32(b+36))) = n
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	*(*int32)(unsafe.Add(a, uint32(b+20))) = i
	*(*int32)(unsafe.Add(a, uint32(b+16))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	p = Fn9116(m, l0, l1, 9013976, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return
	}
	m.G0 = b + 48
	return
}
func Fn1855(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b != 0 {
		goto b
	}
	d = Fn11261(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Fn9582(m, l1, 8671771, 10, 9239195)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn9579(m, l1, 8447500, 16, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn9579(m, l1, 8447572, 16, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn9579(m, l1, 8447481, 18, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn9579(m, l1, 8447788, 12, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9579(m, l1, 8447776, 11, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9579(m, l1, 8447664, 12, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9579(m, l1, 8447677, 11, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9579(m, l1, 8447689, 11, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9579(m, l1, 8447651, 12, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9579(m, l1, 8447665, 11, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9579(m, l1, 8447814, 12, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9579(m, l1, 8447589, 16, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9579(m, l1, 8447330, 32, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	Fn9528(m)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		return
	}
a:
	return
}
func Fn1990(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, r, s, h, t, u, v, w, x, y, i, z, j, c, d, k int32
	var l, e, f, A, B, C, D, E, F, G, H, I, n, o, J, g int32
	var p, q, K, L int32
	b = Fn2041(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	return
a:
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if s != 0 {
		goto e
	}
	h = 65535
f:
	Fn2049(m, h, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn2049(m, u, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn2049(m, w, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn1989(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < i {
		goto g
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
e:
	h = 65534
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = i
	c = 0
	d = z
i:
	if 0 < d {
		goto j
	}
	g = j
	p = d
k:
	q = c + 1
	if q < g {
		j = g
		c = q
		d = p
		goto i
	}
	goto h
j:
	k = 0
	l = c << 2
	e = k
	f = k
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if A != 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F+l)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+f))))
	Fn2048(m, H, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	n = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < o {
		e = e + 4
		f = n
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = J
	p = o
	goto k
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	C = *(*int32)(unsafe.Add(a, uint32(B+l)))
	D = *(*int32)(unsafe.Add(a, uint32(C+e)))
	Fn2050(m, D, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2012(m *base.Module, l0 float64, l1 float64) float64 {
	var d, e, f, a, g, h, b, i, j, c, k, l float64
	if base.F64_gt(l0, float64(2)) != 0 {
		l = float64(0)
	} else {
		d = float64(0)
		if base.F64_le(l0, d) != 0 {
			e = d
		} else {
			e = base.F64_mul(base.F64_mul(l0, base.F64_mul(l0, l0)), float64(6))
		}
		f = float64(0)
		a = base.F64_add(l0, float64(2))
		if base.F64_le(a, f) != 0 {
			g = f
		} else {
			g = base.F64_mul(a, base.F64_mul(a, a))
		}
		h = float64(0)
		b = base.F64_add(l0, float64(1))
		if base.F64_le(b, h) != 0 {
			i = h
		} else {
			i = base.F64_mul(base.F64_mul(b, base.F64_mul(b, b)), float64(4))
		}
		j = float64(0)
		c = base.F64_add(l0, float64(-1))
		if base.F64_le(c, j) != 0 {
			k = j
		} else {
			k = base.F64_mul(base.F64_mul(c, base.F64_mul(c, c)), float64(4))
		}
		l = base.F64_mul(base.F64_sub(base.F64_add(e, base.F64_sub(g, i)), k), float64(0.1666666716337204))
	}
	return l
}
func Fn2040(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, g, h, o, p, q, r, s, i, b, d, t, c, u, j int32
	var k, v, e, w, x, f, y int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = n + l2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g <= h {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto a
	}
	q = Fn2089(m, h, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	b = g << (uint(i) % 32)
	d = Fn9507(m, s, i, b, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if d != 0 {
		goto e
	}
	c = Fn9502(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if c == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto g
	}
h:
	Fn9443(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	e = c
c:
	if l2 != 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = x + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f <= y {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = o
	goto c
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	e = d
	goto c
g:
	base.MemoryCopy(m, c, j, k)
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, e+w, l1, l2)
	goto j
}
func Fn2093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, i, b, j, l, n, o, p, q, r, s int32
	var t, u, k int32
	switch l1 - 15 {
	case 0, 1:
		goto a
	default:
		k = 0
	case 9:
		goto b
	case 17:
		goto c
	}
d:
	return k
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	k = r | ((s^-1)&254<<23 | t<<16 | u<<8)
	goto d
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	return o | (p<<8 | q<<16)
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e = 31
	f = base.I32_div_u_s(int32(uint32(c)>>2)&e*255, e)
	if l2 != 0 {
		goto e
	}
	i = f << 16
f:
	b = 31
	j = 255
	l = base.I32_div_u_s(int32(uint32(d|c<<8)>>5)&b*j, b)
	n = base.I32_div_u_s(d&b*j, b)
	return i + l<<8 + n
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	g = 0
	if g <= base.I32_extend8_s(c) {
		goto g
	}
	h = g
h:
	i = f<<16 + h
	goto f
g:
	h = 2130706432
	goto h
}
func Fn2181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, p, q, e, h, i, r, c, b, j, s, t, d, u, v, k int32
	var l, n, f, o, w int32
	g = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < g {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	c = int32(uint32(e)>>(uint(h)%32)) & 127
	b = 128 - c
	if uint32(b) <= uint32(l2) {
		goto c
	}
	n = c
	f = g
d:
	o = l2 - f
	if o != 0 {
		goto e
	}
f:
	w = m.G0
	m.G0 = w + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = l0 + 40
	if b != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	m.T0[s].(func(*base.Module, int32, int32))(m, l0, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if uint32(c^255) < uint32(l2) {
		goto i
	}
	l = b
j:
	n = 0
	f = l
	goto d
g:
	base.MemoryCopy(m, j+c, l1, b)
	goto h
a:
	return
i:
	d = b
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	m.T0[u].(func(*base.Module, int32, int32))(m, l0, l1+d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = d + 128
	if uint32(d+255) < uint32(l2) {
		d = k
		goto k
	}
	l = k
	goto j
e:
	base.MemoryCopy(m, l0+n+40, l1+f, o)
	goto f
}
func Fn2335(m *base.Module, l0 int32) {
	a := m.M
	var k, b, f, l, c, d, g, n, o, p, q, e, h, i, j, r int32
	var s, t, u, v int32
	k = m.G0
	b = k - 2096
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	c = b + 48
	d = l + 20
	g = f * 24
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d-12))))
	if n != 0 {
		goto d
	}
	e = c
e:
	h = 24
	i = g - h
	if i != 0 {
		c = e
		d = d + h
		g = i
		goto c
	}
	j = e
f:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(r)
	Fn7601(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8446997
	Fn7603(m, 2, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8546187
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	Fn7603(m, 2, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.G0 = b + 2096
	return
b:
	j = b + 48
	goto f
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 16
	p = Fn9114(m, c, b+2096-c, 9292837, b+32)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = p + c
		goto e
	}
a:
	return
}
func Fn2453(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, p, q, r, b, s, t, g, h, u, i, v, w, d, e int32
	var j, x, y, z, k, A, f, B, l, C, n, D int32
	var E int64
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+252))
	b = m.T0[r].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11608(m, b, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 20
	E = *(*int64)(unsafe.Add(a, uint32(l0-g)))
	*(*int64)(unsafe.Add(a, uint32(b-g))) = E
	h = 12
	u = *(*int32)(unsafe.Add(a, uint32(l0-h)))
	*(*int32)(unsafe.Add(a, uint32(b-h))) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if i != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if d != 0 {
		goto f
	}
	n = 0
	Fn11878(m, n, 8598193, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return b
a:
	return 0
d:
	v = Fn9499(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b-8))) = v
	goto e
f:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	j = c + 12
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if e < x {
		f = e
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	k = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 7
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b-24))) = f
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B <= 0 {
		goto b
	}
	l = 0
	Fn11878(m, l, 8598159, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, o, p, q, b, h, i, r, s, t, u, v, w, x, y int32
	var j, e, z, k, A, c, B, C, D, E, F, G, H, I, l, f int32
	var J, g int32
	n = m.G0
	d = n - 32
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	if p == o {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if q <= 0 {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(d)+28))
	h = 0
	i = base.B2i32(b <= h)
	if i == h {
		goto h
	}
i:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	A = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if A <= k {
		goto j
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if c <= 0 {
		g = i
		goto c
	}
	if uint32(c) <= 31 {
		goto l
	}
	if uint32(c+128) <= 8 {
		goto m
	}
	if uint32(c-65536) <= 34 {
		goto n
	}
	if uint32(c-65792) <= 32 {
		goto o
	}
	if uint32(c-66048) <= 13 {
		goto p
	}
	if uint32(c-66304) <= 21 {
		goto q
	}
	if uint32(c-66560) <= 8 {
		goto r
	}
	if c&-2 == 66816 {
		goto s
	}
	l = 9007263
t:
	f = l
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn2456(m, l0, c, 8577432, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	g = 0
c:
	m.G0 = d + 32
	return g
e:
	g = 1
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1835
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l0
	goto g
h:
	if uint32(b) <= 31 {
		goto u
	}
	if uint32(b+128) <= 8 {
		goto v
	}
	if uint32(b-65536) <= 34 {
		goto w
	}
	if uint32(b-65792) <= 32 {
		goto x
	}
	if uint32(b-66048) <= 13 {
		goto y
	}
	if uint32(b-66304) <= 21 {
		goto z
	}
	if uint32(b-66560) <= 8 {
		goto A
	}
	if b&-2 == 66816 {
		goto B
	}
	j = 9007263
C:
	e = j
b:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	Fn2456(m, l0, b, 8577432, d+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	goto i
u:
	r = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[20])))
	e = r
	goto b
v:
	s = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[21])))
	e = s
	goto b
w:
	t = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[22])))
	e = t
	goto b
x:
	u = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[23])))
	e = u
	goto b
y:
	v = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[24])))
	e = v
	goto b
z:
	w = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[25])))
	e = w
	goto b
A:
	x = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
	e = x
	goto b
B:
	y = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[27])))
	j = y
	goto C
d:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1836
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l0
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[20])))
	f = B
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[21])))
	f = C
	goto a
n:
	D = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[22])))
	f = D
	goto a
o:
	E = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[23])))
	f = E
	goto a
p:
	F = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[24])))
	f = F
	goto a
q:
	G = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[25])))
	f = G
	goto a
r:
	H = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[26])))
	f = H
	goto a
s:
	I = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[27])))
	l = I
	goto t
}
func Fn2501(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, b, l, n, o, p, f, q, r, s, g, h, t, c, i int32
	var u, v, w, d, x, y, z, j, A, B, C int32
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Fn2376(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if o == 8 {
		goto c
	}
	f = 0
d:
	q = Fn9566(m, n, f, 9069318, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	h = g - 32
	Fn2376(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g-24)))
	if c == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+64))
	d = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	Fn2597(m, l1, j)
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
	f = l0 + 16
	goto d
e:
	i = 0
	Fn11878(m, i, 8598238, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
g:
	Fn2382(m, h, 7, 8622334)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2647(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, k, l, n, e, o, p, q, r, f, s, t, g int32
	var u, c, h, v, w, x, y int32
	d = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn2376(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if l == 8 {
		goto c
	}
	e = 0
d:
	o = Fn9566(m, k, e, 8719932, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 3 <= uint32(q) {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn2376(m, g-16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if c == 0 {
		goto f
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+141)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = w&65528 | x&7
	*(*uint16)(unsafe.Add(a, uint32(c)+141)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	e = l0 + 16
	goto d
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if r == 8 {
		goto g
	}
	f = 2
h:
	Fn9538(m, f, 9122249, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	f = 1
	goto h
f:
	h = 0
	Fn11878(m, h, 8622578, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2660(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, b, p, q, r, s, f, t, u, v, g, w, h, i, x int32
	var c, j, y, k, l, z, A, d, n int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2376(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if r == 8 {
		goto d
	}
	f = 0
e:
	t = Fn9566(m, q, f, 8719932, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn2376(m, g-16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if h == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = *(*int32)(unsafe.Add(a, uint32(h)+244))
	y = base.B2i32(c < j)
	k = c & 3
	l = y & base.B2i32(k == 0)
	if c < j {
		d = l
		goto b
	}
	if k != 0 {
		d = l
		goto b
	}
	z = base.I32_rem_s(c, int32(100))
	if z != 0 {
		d = 1
		goto b
	}
	A = base.I32_rem_s(c, int32(400))
	d = base.B2i32(A == 0)
b:
	if d != 0 {
		goto g
	}
	n = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
c:
	m.G0 = b + 32
	return
a:
	return
d:
	f = l0 + 16
	goto e
f:
	i = 0
	Fn11878(m, i, 8622578, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
g:
	n = 3
	goto h
}
func Fn2771(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, p, q, c, r, s, d, f, t, u, v, g, w, h int32
	var e, x, i, j, y, z, k, A, l, B int32
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+252))
	c = m.T0[q].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn11608(m, c, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if d != 0 {
		goto d
	}
	l = 0
	Fn11878(m, l, 8585521, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = b + 12
	if f != 0 {
		goto e
	}
f:
	e = 0
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < x {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c-8))) = e
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < t {
		e = 0
		goto c
	}
	if d != 0 {
		goto h
	}
	h = 1
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	goto f
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		e = g
		goto c
	}
	h = 7
	goto i
g:
	if e != 0 {
		goto j
	}
k:
	k = 0
	Fn11878(m, k, 8585490, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
j:
	i = c - 8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto l
	}
m:
	Fn2376(m, c-16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto k
l:
	Fn23998(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto m
}
func Fn2858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, r, c, s, f, t, g, u, e, v, h, i, w, x, j, k int32
	var l, n, y, z, b, o, A, B, C, p, q int32
	d = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	Fn2376(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != f {
		goto d
	}
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	i = 1
	w = Fn9553(m, e, c+12, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	j = e
	k = 9
	l = i
g:
	n = 0
	Fn9530(m, k, l, n, n, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	return
a:
	return
c:
	if b <= 4095 {
		goto i
	}
	if 4122 < uint32(b) {
		goto b
	}
	o = b * 20
	A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, o+24228560, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = B
j:
	q = p
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto h
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = z
	goto c
d:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = d
	k = f
	l = d
	goto g
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	b = h
	goto c
b:
	q = -1
	goto k
i:
	if uint32(b) < 76 {
		p = 1
		goto j
	}
	goto b
	goto b
}
func Fn2882(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if r&31 == f {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = c + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2883(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, c, i, j, k, a, l, e, n, o, p, d, q, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = Fn2852(m, l0, c+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[33]))))
	d = a&31 + p<<2
a:
	q = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[33]))))
	if q&31 == 3 {
		goto f
	}
	f = 2
g:
	g = f
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = g
	m.G0 = c + 16
	return
b:
	return
c:
	g = 1
	goto h
d:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + l<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
i:
	e = 640
	goto j
f:
	f = 3
	goto g
}
func Fn2885(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(62))>>(uint(r)%32))&f != 0 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = c + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2886(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(574))>>(uint(r)%32))&f != 0 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = c + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2888(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(821559296))>>(uint(r)%32))&f != 0 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = c + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2889(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(-389122))>>(uint(r)%32))&f != 0 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = c + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2895(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(122880))>>(uint(r)%32))&f != 0 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = c + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2897(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(-491522))>>(uint(r)%32))&f != 0 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = c + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2898(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(4030))>>(uint(r)%32))&f != 0 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = c + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2903(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2376(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2852(m, l0, c+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto c
	}
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(a) <= 55295 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[32]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[33]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[33]))))
	if int32(base.Ui32(int32(37748798))>>(uint(r)%32))&f != 0 {
		goto f
	}
	g = 2
g:
	h = g
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.G0 = c + 16
	return
b:
	return
c:
	h = 1
	goto h
d:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[33]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[33]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, i, c, j, k, b, l, e, n, o, p, q, r, f, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if h&1 != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[34]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b = Fn9502(m, (j-int32(uint32(k^-1)>>30)&1)<<4+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	if b != 0 {
		goto e
	}
	f = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	if b != 0 {
		g = 0
		goto g
	}
h:
	g = -1
g:
	return g
b:
	d = Fn11262(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return 0
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = 34359738369
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	n = *(*int32)(unsafe.Add(a, uint32(c)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	Fn11599(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if p&64 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23223184
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b+r<<4+40))) = 0
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	f = 776
	goto f
}
func Fn3002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, i, j, u, f, v, k, l, n, w, c, o, b, g, p, x int32
	var h, y, z, q, r, s, A, t, B, C, d int32
	e = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == e {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto d
	}
	c = j
	o = i
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(-2-b) < uint32(g) {
		goto g
	}
	p = b + g + 1
	x = *(*int32)(unsafe.Add(a, uint32(c-4)))
	if uint32(x) < uint32(p) {
		goto h
	}
	q = c
	r = g
i:
	s = q + r
	if b != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = A + b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(B+t))) = uint8(C)
	d = s
a:
	return d
c:
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = Fn2986(m, l2, u+1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f == k {
		d = e
		goto a
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == l {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = n
	o = w
	goto e
b:
	return 0
f:
	return c
g:
	return 0
h:
	h = Fn2988(m, l2, c, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if h == 0 {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = h
	r = z
	goto i
j:
	base.MemoryCopy(m, s, o, b)
	goto k
}
func Fn3048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, i, f, j, c, k, l, n, o, p, q, r, b, s, t int32
	var u, v, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	switch h - 10 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	t = Fn3015(m, l0, 2134, 2135, l2, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto g
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	g = 1
h:
	d = g
d:
	return d
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch f - 43 {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto a
	case 19:
		b = 2
		goto c
	default:
	}
	switch f - 124 {
	case 0:
		goto j
	default:
		goto a
	case 2:
		goto k
	}
e:
	Fn3072(m, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
		d = 1
		goto d
	}
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	Fn3072(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn3118(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if p != 12 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 124 {
		goto a
	}
	Fn3072(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = 5
	goto c
k:
	b = 4
	goto c
i:
	b = 3
	goto c
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+52))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = n
	d = 1
	goto d
g:
	g = 1
	goto h
}
func Fn3139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = Fn2987(m, d, 124)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if b != 0 {
		s = *(*int64)(unsafe.Add(a, uint32(l0)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
		t = *(*int64)(unsafe.Add(a, uint32(l0)+100))
		*(*int64)(unsafe.Add(a, uint32(b)+100)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = 20863720
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = 2176
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2175
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = 2174
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = 9
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
		f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
		g = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
		h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
		i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
		j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
		*(*uint8)(unsafe.Add(a, uint32(b)+122)) = uint8(j)
		k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
		l = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		n = 257
		*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(n)
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
		o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
		p = *(*int32)(unsafe.Add(a, uint32(l1)+60))
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
		q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
		r = *(*int32)(unsafe.Add(a, uint32(l1)+56))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	} else {
	}
	return b
}
func Fn3364(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, c, j, k, l, d, e, n, f, o, p, q, r, g int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N int32
	_, _, _, _, _, _ = j, w, z, C, F, K
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if c != 0 {
		goto d
	}
	d = b
e:
	e = d - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e
	if e != 0 {
		goto b
	}
	if l0 != 0 {
		goto f
	}
b:
	N = m.G0
	m.G0 = N + 32
	return 0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = Fn3364(m, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
		l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
		d = l
		goto e
	}
a:
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if n == 0 {
		goto g
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	I = Fn2950(m, H, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = I
	K = Fn3537(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if f&1 != 0 {
		goto i
	}
	g = f
j:
	if g&2 != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = Fn2985(m, v, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = Fn2967(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = Fn2967(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = Fn3537(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = Fn2977(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	r = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	g = r
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = Fn2977(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	goto l
}
func Fn3489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, b, k, v, l, n, w, o, f, p, c, x, q, r, y int32
	var s, z, A, B, C, d, g, D, h, i, t, E, F, u int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j != 0 {
		goto f
	}
	q = e
	r = 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(y+r<<2-4)))
	z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if z == 145 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn3498(m, B, l1, 22)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto j
	}
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	h = D + g<<2 - 4
	i = g
l:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if E != 145 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if F != 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i - 1
c:
	return
f:
	b = e
	k = j
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(v+k<<2-4)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch n - 113 {
	case 0, 29, 30, 41, 42, 43, 44:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 31, 33, 34, 35, 36, 37, 38, 39, 40:
		c = b
		goto b
	case 32:
		goto n
	default:
	}
	switch n - 44 {
	case 0, 9:
		goto a
	default:
		c = b
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = c
	r = x
	goto g
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o - 1
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p != 0 {
		b = f
		k = p
		goto m
	}
	c = f
	goto b
n:
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if w == 2 {
		c = b
		goto b
	}
	goto a
h:
	A = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if A == 2 {
		goto k
	}
	goto i
j:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto c
d:
	u = i - 1
	if u != 0 {
		h = h - 4
		i = u
		goto l
	}
	goto e
	goto e
}
func Fn3593(m *base.Module) {
	a := m.M
	var ad, g, ae, k, af, l, ag, d, ah, ai, H, aj, n, ak, o, al int32
	var p, am, b, c, I, J, q, e, r, f, K, s, L, N, h, i int32
	var O, P, an, Q, ao, ap, R, aq, ar, S, as, at, T, au, av, U int32
	var aw, ax, ay, az, V, W, X, Y, aA, aB, t, u, v, w, aC, aD int32
	var Z, x, y, z, aa, A, B, aE, aF, ab, ac, C, D, E, aG, F int32
	var aH, G, aI, j, aJ, aK, aL int32
	_ = aK
	ad = m.G0
	g = ad - 16
	m.G0 = g
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if ae == 0 {
		goto n
	}
o:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if ak != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[37]))
	if o != 0 {
		goto p
	}
q:
	p = *(*int32)(unsafe.Add(a, _consts[38]))
	if p != 0 {
		goto r
	}
s:
	b = 9165880
e:
	c = Fn28022(m, b)
	a = m.M
	if c != 4 {
		goto f
	}
	I = 8512598
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if J == 0 {
		goto t
	}
	q = b + 1
	e = I
	r = 3
	f = J
u:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if f != K {
		h = e
		i = f
		goto b
	}
	if K == 0 {
		h = e
		i = f
		goto b
	}
	if r == 0 {
		h = e
		i = f
		goto b
	}
	s = 1
	L = e + s
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if N != 0 {
		q = q + s
		e = L
		r = r - s
		f = N
		goto u
	}
	h = L
	i = 0
b:
	O = h
	P = i
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if P-an != 0 {
		goto f
	}
	E = 22738196
w:
	*(*int32)(unsafe.Add(a, _consts[39])) = E
	*(*int32)(unsafe.Add(a, _consts[40])) = E
d:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if aG == 0 {
		goto x
	}
y:
	m.G0 = g + 16
	return
n:
	k = *(*int32)(unsafe.Add(a, _consts[42]))
	if k != 0 {
		goto z
	}
A:
	l = *(*int32)(unsafe.Add(a, _consts[38]))
	if l != 0 {
		goto B
	}
C:
	d = 9165880
g:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ah != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	Fn8929(m, 8755001, 2, 8752458, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto h
	}
	n = 22731904
F:
	*(*int32)(unsafe.Add(a, _consts[43])) = n
	*(*int32)(unsafe.Add(a, _consts[44])) = n
	goto o
z:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if af != 0 {
		d = k
		goto g
	}
	goto A
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ag != 0 {
		d = l
		goto g
	}
	goto C
D:
	ai = Fn28022(m, d)
	a = m.M
	H = Fn3940(m, d, ai)
	a = m.M
	if H != 0 {
		n = H
		goto F
	}
	goto E
h:
	return
f:
	Q = c - 2
	if 21 < uint32(Q) {
		goto a
	}
	switch Q {
	case 0:
		U = c
		goto G
	case 1, 2:
		T = c
		goto H
	case 3:
		S = c
		goto I
	case 4:
		R = c
		goto J
	default:
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[45]))))
	R = c + ap
J:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[45]))))
	S = R + ar
I:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[45]))))
	T = S + at
H:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[45]))))
	U = T + av
G:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+c-1))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[45]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[45]))))
	V = ax + (U + az)
	if 108 < uint32(V) {
		goto a
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(V)+uint32(_consts[46]))))
	if W < 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[47])))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aA = Fn28022(m, Y)
	a = m.M
	if aA != c {
		goto a
	}
	aB = Fn28023(m, Y, b, c)
	a = m.M
	if aB == 0 {
		C = X
		goto i
	}
a:
	t = *(*int32)(unsafe.Add(a, _consts[47]))
	if t != 0 {
		goto K
	}
L:
	C = 0
i:
	D = C
M:
	if D == 0 {
		goto d
	}
	E = D
	goto w
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if al != 0 {
		b = o
		goto e
	}
	goto q
r:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if am != 0 {
		b = p
		goto e
	}
	goto s
t:
	O = I
	P = 0
	goto v
K:
	u = t
	v = 25488420
N:
	w = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if w == 0 {
		goto j
	}
	aC = Fn28022(m, w)
	a = m.M
	if aC != c {
		goto j
	}
	aD = Fn28023(m, w, b, c)
	a = m.M
	if aD == 0 {
		C = u
		goto i
	}
j:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if Z != 0 {
		u = Z
		v = v + 4
		goto N
	}
	x = 25488416
	y = t
O:
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if aa == 0 {
		goto c
	}
	A = aa
	B = z + 4
P:
	aE = Fn28022(m, A)
	a = m.M
	if aE != c {
		goto k
	}
	aF = Fn28023(m, b, A, c)
	a = m.M
	if aF != 0 {
		goto k
	}
	D = y
	goto M
c:
	ac = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ac != 0 {
		x = x + 4
		y = ac
		goto O
	}
	goto L
k:
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if ab != 0 {
		A = ab
		B = B + 4
		goto P
	}
	goto c
x:
	F = *(*int32)(unsafe.Add(a, _consts[48]))
	if F != 0 {
		goto Q
	}
R:
	G = *(*int32)(unsafe.Add(a, _consts[38]))
	if G != 0 {
		goto S
	}
l:
	j = 9165880
m:
	aJ = Fn28022(m, j)
	a = m.M
	aK = Fn3607(m, j, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto h
	}
	goto y
Q:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aH != 0 {
		j = F
		goto m
	}
	goto R
S:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aI != 0 {
		j = G
		goto m
	}
	goto l
	goto l
}
func Fn3604(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = j
	d = m.G0
	b = d - 352
	m.G0 = b
	Fn7601(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8447463
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8930257
	Fn7603(m, 2, b+80)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8714047
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8819391
	Fn7603(m, 2, b - -64)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8662218
	h = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if h != 0 {
		goto b
	}
	c = 8929587
c:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	Fn7603(m, 2, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 8589934595
	j = Fn9116(m, b+96, 256, 8953839, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8670240
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 96
	Fn7603(m, 2, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn7601(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 9226097
	Fn7602(m, 1, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn7604(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9033(m, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 352
		return
	}
a:
	return
b:
	c = 8930257
	goto c
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, c, n, h, o, p, e, q, f, r, b, i, s, d, t, j int32
	var k, u, g int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	Fn8929(m, 8755001, 8192, 8912860, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = h
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o == 0 {
		goto b
	}
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(p)
	d = l1 + 16
h:
	t = Fn28022(m, d)
	a = m.M
	j = Fn3940(m, d, t)
	a = m.M
	if j != 0 {
		g = j
		goto i
	}
	k = d
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	Fn8929(m, 8755001, 2, 8752458, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 22731904
i:
	*(*int32)(unsafe.Add(a, _consts[43])) = g
	*(*int32)(unsafe.Add(a, _consts[44])) = g
	m.G0 = c + 16
	return 0
b:
	e = *(*int32)(unsafe.Add(a, _consts[42]))
	if e != 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, _consts[38]))
	if f != 0 {
		goto m
	}
c:
	b = 9165880
d:
	i = 0
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(i)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s == i {
		k = b
		goto j
	}
	d = b
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = 0
	goto b
a:
	return 0
f:
	h = l1 + 16
	goto g
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if q != 0 {
		b = e
		goto d
	}
	goto l
m:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if r != 0 {
		b = f
		goto d
	}
	goto c
	goto c
}
func Fn3875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var p, q, c, f, r, j, s, k, l, n, t, u, d, v, g, e int32
	var a, h, w, i, o int32
	p = 0
	q = base.B2i32(l3 != p)
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = f & -4
	j = c + r
	if r == p {
		goto c
	}
	if l3 == 0 {
		e = c
		a = l2
		h = q
		goto a
	}
	s = l2 + l3<<2
	k = c
	l = l2
d:
	n = *(*int32)(unsafe.Add(b, uint32(k)))
	t = 8
	*(*int32)(unsafe.Add(b, uint32(l))) = int32(uint32((n^base.I32_rotr(n, int32(16)))&-16711936)>>(uint(t)%32)) ^ base.I32_rotr(n, t)
	u = 4
	d = l + u
	v = base.B2i32(uint32(d) < uint32(s))
	g = k + u
	if uint32(j) <= uint32(g) {
		e = g
		a = d
		h = v
		goto a
	}
	if uint32(d) < uint32(s) {
		k = g
		l = d
		goto d
	}
	e = g
	a = d
	h = v
a:
	if e != j {
		i = e
		o = a
		goto b
	}
	w = 0
	if h&base.B2i32(f&3 != w) == w {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	i = c + f
	o = a + 4
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	*(*int32)(unsafe.Add(b, uint32(l1))) = c + f - i
	return (o - l2) >> 2
c:
	e = c
	a = l2
	h = q
	goto a
e:
	i = j
	o = a
	goto b
}
func Fn3965(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, c, d, p, q, r, s, t int32
	var u, v, f, w, g, x, y, z int32
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9566(m, i, e, 9069318, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(s) <= 1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+80))
	g = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	Fn9576(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn3966(m, l1, g)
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
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11878(m, 0, 8916315, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3974(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, c, d, p, q, r, s, t int32
	var u, v, f, w, x, y, z, A, g, B, C int32
	_ = x
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9566(m, i, e, 9069318, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(s) <= 1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+108))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, f, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	g = A - 8
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn9443(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
b:
	m.G0 = b + 48
	return
c:
	e = l0 + 16
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11878(m, 0, 8916315, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, o, p, c, q, r, s int32
	var t, u, d, v, w, x, y, z, A, B int32
	_, _ = f, o
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	f = Fn11851(m, b+24, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if h&2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[52]))
	o = Fn9574(m, b+32, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c != 0 {
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(a, _consts[52]))
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l0 != 0 {
		goto e
	}
	d = 9211274
f:
	Fn9657(m, t, u, 8789245, 8, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9443(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[52]))
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9655(m, y, z, 8867211, 4, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn10011(m, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	m.G0 = b + 48
	return
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	Fn8929(m, 0, 2, 8578131, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9443(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
c:
	q = *(*int32)(unsafe.Add(a, _consts[52]))
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9657(m, q, r, 8849590, 7, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	d = l0
	goto f
}
func Fn4196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, r, g, c, h, i, j, d, k, l, e, s, n, o, b, p int32
	var t, u, v, w, x, f, y int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g&4194304 != 0 {
		goto f
	}
	if g&16777216 == 0 {
		goto a
	}
	o = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == o {
		f = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[53]))
	t = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if uint32(b) < uint32(t) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+132))
	if uint32(u) <= uint32(b) {
		goto c
	}
	v = Fn4181(m, b, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	f = v
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
a:
	y = m.G0
	m.G0 = y + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto g
	}
	d = 0
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 0 {
		goto a
	}
	l = d + 4
	e = l
i:
	Fn4196(m, e, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	n = e + 8
	if uint32(n) < uint32(l+k<<3) {
		e = n
		goto i
	}
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	i = c - h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if c != h {
		goto j
	}
	j = 0
k:
	d = j
	goto h
j:
	j = i + l3
	goto k
d:
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	f = b - x
	goto b
}
func Fn4340(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, j, k, d, b, l, n, o, p, e, f, q, r, s, t int32
	var u, g, v, w, h, x, y, z, A, B, C, D int32
	_ = v
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d-8)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if f != 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if t&16 != 0 {
		h = e
		goto c
	}
h:
	u = *(*int32)(unsafe.Add(a, _consts[54]))
	g = 0
	v = Fn10008(m, u, g, 8655869, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 16
	Fn11878(m, 0, 8895041, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)+20))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto i
	}
	C = Fn28015(m, b+32, 9211274)
	a = m.M
	if C != 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	q = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	h = s
	goto c
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	B = A & 239
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	Fn4332(m, b, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, j, k, d, b, l, n, o, p, e, f, q, r, s, t int32
	var u, g, v, w, h, x, y, z, A, B, C, D int32
	_ = v
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d-8)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if f != 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if t&16 != 0 {
		h = e
		goto c
	}
h:
	u = *(*int32)(unsafe.Add(a, _consts[54]))
	g = 0
	v = Fn10008(m, u, g, 8655869, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 16
	Fn11878(m, 0, 8895041, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)+24))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto i
	}
	C = Fn28015(m, b+32, 9211274)
	a = m.M
	if C != 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	q = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	h = s
	goto c
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	B = A & 239
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	Fn4332(m, b, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, f, n, g, h, o, p, i, q, b, r, s, j, t, u int32
	var k, d, v, w, x, y, z, e int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l2 != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = g - 24
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 0 {
		goto e
	}
	b = Fn9498(m, 1, 96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn11466(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 22756496
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	k = g - 88
	d = 0
	v = Fn4371(m, k, b+80, d, d, d, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		e = b
		goto b
	}
	x = Fn28015(m, g-80, 9211274)
	a = m.M
	if x != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	e = b
b:
	m.G0 = c + 16
	return e
d:
	f = 0
	Fn11878(m, f, 8871591, f)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = f
		goto b
	}
a:
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 16
	i = 0
	Fn11878(m, i, 8895041, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = i
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn4332(m, y, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, n, o, p, q, c, b, r, d, f, s, j, t, u, v, w int32
	var k, g, x, y, z, h, A, B, l, C, e int32
	i = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 6 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b = Fn9490(m, (c+2)&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = b + 16
	f = c + 1
	if f != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c == 0 {
		g = i
		goto c
	}
	j = c + d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if t == 10 {
		g = c
		goto c
	}
	u = 10
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(u)
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	g = k
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = Fn27174(m, x, d, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = base.B2i32(y == 1)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 != 0 {
		e = h
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		e = h
		goto b
	}
	Fn9443(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = h
b:
	return e
d:
	o = Fn11649(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		e = i
		goto b
	}
	goto e
a:
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, d, s+16, f)
	goto g
}
func Fn4786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, s, f, g, h, t, i, j, k, l, u, v, n, o int32
	var w, x, p, y, q, z, A, b, B, C, r, D, E int32
	_, _ = z, D
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(c) {
		goto d
	}
	g = 0
	if c == g {
		n = g
		goto b
	}
	h = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 7 {
		goto e
	}
	i = 9
	j = 1
	k = h
	l = 6
f:
	Fn9530(m, i, j, 0, l, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(o)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	p = *(*int32)(unsafe.Add(a, uint32(o-x)))
	if p == 0 {
		goto g
	}
	b = p + 200
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = base.B2i32(C != 0)
i:
	if r != 0 {
		goto j
	}
c:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	n = v
	goto b
d:
	d = 1
	e = 0
	Fn9529(m, e, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = 0
		i = d
		j = e
		k = f
		l = f
		goto f
	}
a:
	return
g:
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	q = 0
	z = Fn10008(m, y, q, 8490653, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
h:
	r = 1
	goto i
j:
	D = Fn4825(m, b, l1, n, 8996488)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, s, f, g, h, t, i, j, k, l, u, v, n, o int32
	var w, x, p, y, q, z, A, b, B, C, r, D, E int32
	_, _ = z, D
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(c) {
		goto d
	}
	g = 0
	if c == g {
		n = g
		goto b
	}
	h = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 7 {
		goto e
	}
	i = 9
	j = 1
	k = h
	l = 6
f:
	Fn9530(m, i, j, 0, l, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(o)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	p = *(*int32)(unsafe.Add(a, uint32(o-x)))
	if p == 0 {
		goto g
	}
	b = p + 24
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = base.B2i32(C != 0)
i:
	if r != 0 {
		goto j
	}
c:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	n = v
	goto b
d:
	d = 1
	e = 0
	Fn9529(m, e, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = 0
		i = d
		j = e
		k = f
		l = f
		goto f
	}
a:
	return
g:
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	q = 0
	z = Fn10008(m, y, q, 8491104, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
h:
	r = 1
	goto i
j:
	D = Fn4825(m, b, l1, n, 8996506)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, d, o, p, q, r, g, h, s, t, e, i, u, v, j, k int32
	var w, x, b, y, z, l, A, B, f, C, D, E, c int32
	n = m.G0
	d = n - 16
	m.G0 = d
	o = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if l1 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 4 {
		goto f
	}
	e = g
g:
	if e == 3 {
		goto h
	}
	j = e
i:
	if j != 2 {
		goto c
	}
	k = 2
	w = Fn11678(m, l1+16, k, 8673838, k)
	a = m.M
	if w != 0 {
		goto c
	}
	b = 1
a:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(b)
	if l5 == 1 {
		goto j
	}
	if r == 13 {
		goto k
	}
	l = p
l:
	if (l^-1|b)&1 == 0 {
		c = -1
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if B != 13 {
		goto d
	}
m:
	f = 0
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(b)
	C = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if C != 1 {
		c = f
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if D&8 != 0 {
		c = f
		goto b
	}
	Fn11326(m, 25547364, 3679, d+15)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto n
	}
	c = f
b:
	m.G0 = d + 16
	return c
e:
	b = 0
	goto a
f:
	h = 4
	s = Fn11678(m, l1+16, h, 8780740, h)
	a = m.M
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = t
		goto g
	}
	b = 1
	goto a
c:
	x = Fn27994(m, l1+16)
	a = m.M
	b = base.B2i32(x != 0)
	goto a
h:
	i = 3
	u = Fn11678(m, l1+16, i, 8537989, i)
	a = m.M
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		j = v
		goto i
	}
	b = 1
	goto a
d:
	*(*uint8)(unsafe.Add(a, _consts[61])) = uint8(b)
	c = 0
	goto b
o:
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(b)
	goto d
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z != 13 {
		goto o
	}
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(b)
	goto m
k:
	l = o
	goto l
n:
	return 0
}
func Fn4903(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, r, b, s, f, t, c, u, v, g, w, x, d, y, h, i int32
	var z, A, j, k, l, n, o, p, B, C, q, D, E, F, G int32
	e = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 2 {
		goto d
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto e
	}
	g = 1
	w = Fn9553(m, c, b+12, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		j = c
		k = g
		goto f
	}
g:
	d = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == 4 {
		goto h
	}
	i = 2
	z = Fn9553(m, d, b+8, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
	j = d
	k = i
f:
	l = j
	n = k
	o = 9
j:
	p = 0
	Fn9530(m, o, n, p, p, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = Fn12056(m, D, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = C
	goto c
d:
	f = 2
	Fn9529(m, f, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		l = e
		n = e
		o = 1
		goto j
	}
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	goto g
h:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	q = h
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	G = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[63])) = G
	goto b
}
func Fn4916(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, f, q, g, r, d, s, h, i, t, u, j, k, l, n int32
	var v, w, c, x, o, e, y int32
	p = m.G0
	b = p - 16
	m.G0 = b
	f = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != f {
		goto d
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 4 {
		goto e
	}
	i = 1
	t = Fn9553(m, d, b+12, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = d
	l = 9
g:
	n = 0
	Fn9530(m, l, j, n, n, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if c < 0 {
		goto h
	}
	if c != 42 {
		goto i
	}
	o = 0
j:
	if o == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = 71
	e = -1
l:
	if e < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = w
	goto c
d:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = 0
		k = 0
		l = f
		goto g
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = h
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = 9223372032559808512
	Fn9538(m, 1, 8959199, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	o = c
	goto j
k:
	e = 42
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	y = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[63])) = y
	goto b
}
func Fn5247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, b, i, j, k, d, l, n, e, o, p, f, q, r, s int32
	var g int32
	_ = r
	h = m.G0
	c = 16
	b = h - c
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if j == 8 {
		goto c
	}
	d = 0
d:
	l = Fn9566(m, i, d, 9069318, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o == 8 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, _consts[65]))
	r = Fn9987(m, q, 8413250, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 16
	return
c:
	d = l0 + c
	goto d
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
h:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f)+120)))
	if g&2 != 0 {
		goto i
	}
	if g&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if f != 0 {
		goto h
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
}
func Fn5541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, b, i, e, c, l, n, o, f, p, q, g, r, s, t int32
	var u, v, w, x, y, z, A, j, d int32
	h = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	if h < l2 {
		goto d
	}
e:
	d = 0
b:
	m.G0 = b + 32
	return d
d:
	i = h
f:
	e = -1
	c = Fn5463(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	n = Fn5456(m, l0, b+28, b+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch p - 36 {
	case 0:
		goto h
	default:
	case 6:
		goto i
	}
g:
	Fn9443(m, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = e
		goto b
	}
a:
	return 0
c:
	Fn9443(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = i + 2
	if j < l2 {
		i = j
		goto f
	}
	goto e
i:
	v = Fn11261(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	Fn5462(m, l0, b+8, f, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9584(m, l1, c, y, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
h:
	g = Fn5457(m, l0, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		d = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9583(m, l1, c, s, g, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5569(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var k, b, l, c, f, n, g, o, d, p, e, q, h, r, i, j int32
	k = m.G0
	b = k - 48
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l != 6 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	if 2147483648 <= uint64(l1) {
		goto d
	}
	i = base.I32_wrap_i64(l1)
	j = 4
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 48
	return
c:
	Fn28045(m, c)
	a = m.M
	goto a
b:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b))) = l1
	d = Fn9116(m, b+16, 21, 8429447, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = Fn9490(m, d&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto f
	}
g:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(r)
	i = e
	j = 262
	goto e
f:
	base.MemoryCopy(m, h, b+16, d)
	goto g
}
func Fn5596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, e, b, n, o, p, f, q, r, g, s, t, c, u, v, w int32
	var h, d, i, x, j, y, z, k, A int32
	l = m.G0
	e = 16
	b = l - e
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if o == 8 {
		goto d
	}
	f = 0
e:
	q = Fn9566(m, n, f, 9069318, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if s != 8 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if c == 0 {
		goto b
	}
	u = Fn11261(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w <= 0 {
		goto c
	}
	h = 0
	d = h
	i = h
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(x+d)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn9598(m, l1, j+16, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = i + 1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < A {
		d = d + 4
		i = k
		goto f
	}
c:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
d:
	f = l0 + e
	goto e
a:
	return
}
func Fn5912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.M
	var c, h int64
	var a, i, j, k, e, l, n, f, g, o, p, q, r, s, d int32
	c = l3
	a = Fn9498(m, 1, 40)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	switch l1 - 36 {
	case 0:
		goto d
	default:
	case 6:
		goto e
	case 7:
		goto f
	case 9:
		d = a
		goto b
	case 22:
		goto g
	}
	Fn5910(m, a, 1)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	d = 0
b:
	return d
a:
	return 0
e:
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	if c <= 0 {
		d = a
		goto b
	}
	f = base.I32_wrap_i64(c)
	g = Fn9498(m, f, 4)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = g
	p = Fn5913(m, l0, f, g, base.B2i32(l2 != 0))
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 <= p {
		d = a
		goto b
	}
	Fn5910(m, a, 1)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
d:
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	e = Fn5457(m, l0, base.I32_wrap_i64(c))
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = e
	h = *(*int64)(unsafe.Add(b, uint32(a)+8))
	if h == -1 {
		d = a
		goto b
	}
	if e != 0 {
		d = a
		goto b
	}
	Fn5910(m, a, 1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
f:
	if l2 == 0 {
		d = a
		goto b
	}
	j = Fn9500(m, l2, base.I32_wrap_i64(c))
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = j
	return a
g:
	*(*uint32)(unsafe.Add(b, uint32(a)+4)) = uint32(c)
	return a
}
func Fn5947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, e, i, j, k, l, n, o, p, c, q, d, r, f, s int32
	var t, u, v, w int32
	var g, x, y int64
	_ = v
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[67])))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+158)))
	*(*uint8)(unsafe.Add(a, uint32(e)+158)) = uint8(j)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	k = int32(*(*int8)(unsafe.Add(a, uint32(l2)+uint32(_consts[68]))))
	x = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[69])))
	l = Fn5506(m, b, e, k, x, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		goto c
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o)+120)))
	if p != 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[70])))
	v = Fn11308(m, u, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	goto d
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 10 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 != 0 {
		goto g
	}
h:
	Fn11805(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	goto h
}
func Fn5966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, d, j, k, l, n, o, p, q, r, c, s, e int32
	var t, f, u, v, w, x, y int32
	var z int64
	_ = x
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[67])))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[69])))
	d = Fn5457(m, h, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	Fn5497(m, d, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q)+120)))
	if r != 1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[70])))
	x = Fn11308(m, w, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k)+120)))
	if l != 1 {
		goto e
	}
	Fn9593(m, l2+81952, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s != 10 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if f&65280 != 0 {
		goto g
	}
h:
	Fn11805(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	z = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	goto h
}
func Fn6121(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, d, b, e, n, o, f, p, q, g, r, s, t, u, v int32
	var w, c, x, h, i, j, y, z int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if b == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if q == 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s == 11 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if h&65280 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&15 != 8 {
		goto h
	}
	j = 0
i:
	if j == 0 {
		goto j
	}
	Fn11809(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	return
c:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[71]))
	if e != 0 {
		goto k
	}
l:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
k:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, _consts[72]))
	if n == o {
		goto b
	}
	goto l
e:
	g = 0
	Fn11878(m, g, 8656979, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = Fn9569(m, b, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	goto g
h:
	j = i & 128
	goto i
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	return
}
func Fn6377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, d, c, j, e, k, l, n, o, p, f, q, g, r, s, t int32
	var h, b int32
	i = m.G0
	d = 16
	c = i - d
	m.G0 = c
	if l5 != d {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if j&1 == 0 {
		goto c
	}
	e = 0
	Fn11878(m, e, 8689981, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = -1
a:
	m.G0 = c + 16
	return b
c:
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	if l == 2 {
		goto e
	}
	if l5 == 8 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if o&1 == 0 {
		goto d
	}
	Fn6320(m, 8462171)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = -1
		goto a
	}
b:
	return 0
e:
	Fn6322(m, 2, 8776889)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = -1
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = Fn28022(m, l1+16)
	a = m.M
	if f != q {
		goto f
	}
	if f != 0 {
		goto g
	}
h:
	if l1 != 0 {
		goto i
	}
	h = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = h
	b = 0
	goto a
f:
	g = -1
	if l5 == 8 {
		b = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	Fn8929(m, 0, 2, 8540894, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = g
	goto a
g:
	Fn8929(m, 8660018, 8192, 8912330, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto h
i:
	h = l1 + 16
	goto j
}
func Fn6402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, j, d, k, c, l, e, n, o, p, q, r, s int32
	var t, u, v, f int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if h != 0 {
		goto c
	}
	f = 0
d:
	m.G0 = b + 32
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if i&64 != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	d = 262
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	k = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if k == 1 {
		goto g
	}
	e = 1
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(e)
	n = Fn10036(m, 0, 25551832, b, e, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
b:
	r = 0
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(r)
i:
	Fn11805(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn6395(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = t
	goto d
e:
	d = 6
	goto f
g:
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8929(m, c, 2, 8603448, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto i
	}
a:
	return 0
h:
	Fn11805(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
}
func Fn6437(m *base.Module, l0 int32) {
	a := m.M
	var i, j, b, d, k, e, l, c, f, n, g, o, p, q, r, h int32
	var s int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if i != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto h
	}
i:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p != 0 {
		goto j
	}
k:
	Fn402(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto l
	}
m:
	return
d:
	Fn11805(m, l0+32)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		goto e
	}
a:
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	e = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	if d&128 != 0 {
		goto n
	}
	Fn9443(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto g
n:
	Fn28045(m, b)
	a = m.M
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	if f&128 != 0 {
		goto o
	}
	Fn9443(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto i
o:
	Fn28045(m, c)
	a = m.M
	goto c
j:
	Fn11805(m, l0+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto k
l:
	Fn13254(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto m
}
func Fn6481(m *base.Module, l0 int32) {
	a := m.M
	var O, k, e, b, P, v, Q, l, n, w, x, y, f, z, g, A int32
	var B, R, C, S, T, o, U, V, p, D, W, X, h, E, Y, F int32
	var Z, c, G, aa, ab, q, r, ac, H, s, I, i, j, ad, J, ae int32
	var af, K, t, L, u, d, ag, N int32
	_ = aa
	O = m.G0
	k = O - 16
	m.G0 = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, _consts[78]))
	if e != b {
		goto h
	}
	C = b
i:
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+124))
	o = Fn9659(m, C, l0, T, 0, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	if o == 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if V != 7 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)+16))
	h = X
	E = D
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if Y != 7 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	c = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == 0 {
		goto k
	}
	q = G
l:
	r = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(r+(ac|q)<<2)))
	if H == -1 {
		goto m
	}
	s = H + r
	I = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if I == c {
		u = s
		goto f
	}
	i = s
	j = I
n:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ad != q {
		goto b
	}
	if j == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != ae {
		goto b
	}
	af = Fn28009(m, j+16, c+16, J)
	a = m.M
	if af == 0 {
		u = i
		goto f
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if K == -1 {
		goto o
	}
	t = K + r
	L = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if L != c {
		i = t
		j = L
		goto n
	}
	u = t
f:
	d = u
g:
	if d == 0 {
		goto e
	}
	Fn11805(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(d))) = 23161624
e:
	N = E - 1
	if N != 0 {
		h = h + (W<<1&8 ^ 24)
		E = N
		goto j
	}
a:
	m.G0 = k + 16
	return
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if P&1 != 0 {
		goto p
	}
	y = e
q:
	f = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(f == b)
	if f == b {
		g = z
		goto c
	}
	if f != 0 {
		y = f
		goto q
	}
	g = z
c:
	A = g
r:
	if A&1 != 0 {
		goto s
	}
	B = 25640016
t:
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	C = R
	goto i
p:
	v = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if v == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+288))
	l = Q
	n = v - 1
v:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = base.B2i32(w == b)
	if w == b {
		g = x
		goto c
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto v
	}
	g = x
	goto c
u:
	A = 0
	goto r
s:
	B = 25639892
	goto t
d:
	return
k:
	aa = Fn11774(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = ab
	goto l
m:
	d = 0
	goto g
o:
	d = 0
	goto g
}
func Fn6496(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, d, p int32
	var q, r, s, t int64
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9565(m, f, 8580701, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 64 {
		goto d
	}
	c = Fn9468(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int64)(unsafe.Add(a, uint32(d)+24))
	r = *(*int64)(unsafe.Add(a, uint32(d)+16))
	s = *(*int64)(unsafe.Add(a, uint32(d)+8))
	t = *(*int64)(unsafe.Add(a, uint32(d)))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
b:
	m.G0 = b + 16
	return
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn6481(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn9541(m, l, 1, 8749086, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, d, p int32
	var q, r, s, t int64
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9565(m, f, 8580701, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 64 {
		goto d
	}
	c = Fn9468(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int64)(unsafe.Add(a, uint32(d)+56))
	r = *(*int64)(unsafe.Add(a, uint32(d)+48))
	s = *(*int64)(unsafe.Add(a, uint32(d)+40))
	t = *(*int64)(unsafe.Add(a, uint32(d)+32))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
b:
	m.G0 = b + 16
	return
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn6481(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn9541(m, l, 1, 8749086, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, d, p int32
	var q, r, s, t int64
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9565(m, f, 8580701, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 96 {
		goto d
	}
	c = Fn9468(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int64)(unsafe.Add(a, uint32(d)+88))
	r = *(*int64)(unsafe.Add(a, uint32(d)+80))
	s = *(*int64)(unsafe.Add(a, uint32(d)+72))
	t = *(*int64)(unsafe.Add(a, uint32(d)+64))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
b:
	m.G0 = b + 16
	return
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn6481(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn9541(m, l, 1, 8749185, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6535(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, e, o, p, q, d, c, r, f, s int32
	var t, u, v, w, g int32
	_ = p
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9565(m, i, 8580701, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 2147483635 <= uint32(e) {
		goto d
	}
	d = e << 1
	c = Fn9490(m, d&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn27542(m, f, d|1, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w&64 != 0 {
		goto e
	}
	g = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	m.G0 = b + 16
	return
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn6481(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	o = *(*int32)(unsafe.Add(a, _consts[79]))
	p = Fn9987(m, o, 8424513, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	g = 6
	goto f
}
func Fn6544(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, d, p int32
	var q, r, s, t int64
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9565(m, f, 8580701, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 64 {
		goto d
	}
	c = Fn9468(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int64)(unsafe.Add(a, uint32(d)+24))
	r = *(*int64)(unsafe.Add(a, uint32(d)+16))
	s = *(*int64)(unsafe.Add(a, uint32(d)+8))
	t = *(*int64)(unsafe.Add(a, uint32(d)))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
b:
	m.G0 = b + 16
	return
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn6481(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn9541(m, l, 1, 8749136, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6545(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, d, p int32
	var q, r, s, t int64
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9565(m, f, 8580701, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 64 {
		goto d
	}
	c = Fn9468(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int64)(unsafe.Add(a, uint32(d)+56))
	r = *(*int64)(unsafe.Add(a, uint32(d)+48))
	s = *(*int64)(unsafe.Add(a, uint32(d)+40))
	t = *(*int64)(unsafe.Add(a, uint32(d)+32))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
b:
	m.G0 = b + 16
	return
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn6481(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn9541(m, l, 1, 8749136, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, c, q, r int32
	var s, t int32
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	f = Fn9565(m, e, 8514543, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j != 32 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n != 32 {
		goto e
	}
	c = Fn9468(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn27499(m, c+16, r, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(t)
b:
	m.G0 = b + 32
	return
a:
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn6481(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn9541(m, k, 1, 8749546, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn9541(m, o, 2, 8749546, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6609(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, c, s, g, t, u, v int32
	var e, d, w, f, x, y, z, h, A, B, C, D, E int32
	_ = C
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	k = Fn9565(m, j, 8580701, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 64 {
		goto d
	}
	c = Fn9482(m, 3608)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 15393162788864
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = Fn27444(m, c+2416, g, t)
	a = m.M
	if u != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3600)) = uint8(E)
b:
	m.G0 = b + 16
	return
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn6481(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn9541(m, q, 1, 8750145, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	v = m.G0
	e = v - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	d = 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(w+d))) = uint8(f)
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(x+d+1))) = uint8(f)
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(y+d+2))) = uint8(f)
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(z+d+3))) = uint8(f)
	h = d + 4
	if 3584 != h {
		d = h
		goto f
	}
	Fn9443(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[79]))
	C = Fn9987(m, B, 8591181, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6676(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, z, A, B, k, C, D, d, E, F, G, l, H, h int32
	var I, J, K, n, L, e, c, N, o, O, i, j, p, q, r, f int32
	var s, g, t, u, P, v, Q, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 1073741824 <= uint32(z) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		d = k
		goto c
	}
	C = Fn11542(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
c:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b-29))))
	if E&1 != 0 {
		goto f
	}
	l = b - 56
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h = Fn11264(m, H+1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn11328(m, h, d, 1894)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b-47))))
	if K != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = *(*int32)(unsafe.Add(a, _consts[80]))
	if e != c {
		goto i
	}
	v = c
j:
	Fn6891(m, v, 8849829, 7, h, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = h
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	return
d:
	Fn9528(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return
	}
a:
	return
e:
	A = Fn11503(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto c
f:
	F = Fn11286(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	w = F
	goto k
g:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	goto h
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if N&1 != 0 {
		goto l
	}
	r = e
m:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == c)
	if f == c {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto m
	}
	g = s
b:
	t = g
n:
	if t&1 != 0 {
		goto o
	}
	u = 25552516
p:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	v = P
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = O
	j = o - 1
r:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == c)
	if p == c {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto r
	}
	g = q
	goto b
q:
	t = 0
	goto n
o:
	u = 25552512
	goto p
}
func Fn7088(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, r, z, A, B, C, s, D, e, f, g, c, E, t, F int32
	var j, k, G, u, H, l, n, I, v, i, w, d, o, h, J, p int32
	var x, K, q, L, N int32
	var O int64
	y = m.G0
	b = y - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	A = Fn9565(m, z, 8389974, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[81]))
	if C != 0 {
		goto e
	}
	e = r + -64
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = *(*int32)(unsafe.Add(a, uint32(r-16)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = E & 4
	if t != 0 {
		goto f
	}
	if uint32(g) <= uint32(c) {
		d = f
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = c
	n = H + c*24 + 8
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if I != 0 {
		i = l
		goto d
	}
	v = l + 1
	if g != v {
		l = v
		n = n + 24
		goto g
	}
	d = f
a:
	o = d
h:
	if o == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int64)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = *(*int32)(unsafe.Add(a, uint32(p)+8))
	K = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	if x&65280 != 0 {
		goto j
	}
k:
	Fn11805(m, b+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	return
b:
	return
e:
	s = 0
	Fn11878(m, s, 8905601, s)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto c
d:
	if uint32(g) <= uint32(i) {
		d = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if t != 0 {
		goto l
	}
	d = w + i*24
	goto a
f:
	if uint32(g) <= uint32(c) {
		d = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = c
	k = F + c<<4 + 8
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if G != 0 {
		i = j
		goto d
	}
	u = j + 1
	if g != u {
		j = u
		k = k + 16
		goto m
	}
	d = f
	goto a
l:
	o = w + i<<4
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
j:
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
	goto k
}
func Fn7125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, j, r, k, s, l, n, o, p, t, u, b, v, c, w, q int32
	var x, y, z, A, B, d, C, D, E, f, g, h, i, F int32
	e = 0
	j = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != j {
		goto d
	}
	l = l0 + 48
	n = 1
	o = 6
	p = 9
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 10 {
		goto e
	}
	b = l
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v != 7 {
		f = b
		g = p
		h = n
		i = o
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= uint32(w) {
		goto g
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	d = B
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(C) <= 1 {
		goto j
	}
	Fn11347(m, d, l2, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
b:
	Fn9530(m, g, h, 0, i, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
d:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = e
		g = j
		h = e
		i = e
		goto b
	}
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	b = u + 8
	goto f
g:
	q = Fn11286(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		d = q
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z - 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if A != 7 {
		f = b
		g = p
		h = n
		i = o
		goto b
	}
	goto h
j:
	Fn11346(m, d, 309, l2, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7214(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, e, o, f, g, p, h, i, j, k, q, b, c, r, s int32
	var t, u, l, v, w, x int32
	d = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != d {
		goto d
	}
	g = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 7 {
		goto e
	}
	h = 1
	i = g
	j = 9
	k = 6
f:
	Fn9530(m, j, h, 0, k, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return
e:
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c == 0 {
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r&4 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s != c {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t != c {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if l&65280 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 1
	return
d:
	e = 1
	Fn9529(m, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		f = 0
		h = f
		i = 0
		j = d
		k = f
		goto f
	}
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	return
c:
	return
a:
	w = Fn11329(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto c
}
func Fn7262(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, h, i, j, q, k, l, n, r, c, s, t, o, u, v int32
	var d, e, f, g, w, x, y, z, A, B int32
	var C int64
	_ = A
	p = m.G0
	b = p - 32
	m.G0 = b
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto d
	}
	l = l0 + 48
	n = 9
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r != 7 {
		d = h
		e = l
		f = n
		g = 6
		goto c
	}
	if i == 1 {
		goto b
	}
	c = l0 - -64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s == 4 {
		goto e
	}
	o = 2
	u = Fn9553(m, c, b+28, o)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	d = o
	e = c
	f = n
	g = 0
c:
	Fn9530(m, f, d, 0, g, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = b + 32
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 22790000
	x = Fn4977(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = Fn7261(m, b+8, l, z, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
d:
	j = 1
	Fn9529(m, j, 2)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		k = 0
		d = k
		e = 0
		f = j
		g = k
		goto c
	}
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	goto b
}
func Fn7304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, d, j, J, k, K, h, L, l, n, N, O, o, p, q, r int32
	var P, Q, f, R, S, e, T, U, b, V, s, W, X, Y, t, u int32
	var v int32
	var c, w, x, y, z, i, A, B, C, D, E, F, G, H, g int64
	I = m.G0
	d = I - 16
	m.G0 = d
	j = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != j {
		goto e
	}
	h = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 4 {
		goto f
	}
	n = 1
	N = Fn9553(m, h, d+12, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto g
	}
	o = n
	p = h
	q = 9
h:
	r = 0
	Fn9530(m, q, o, r, r, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
d:
	if f < 0 {
		goto i
	}
	S = m.G0
	e = S - 16
	m.G0 = e
	c = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(f)
	T = 0
	U = m.G0
	b = U - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(T)
	V = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 999999999 < uint32(s) {
		u = 28
		goto j
	}
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	if w < 0 {
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn27773(m, b, w, b+20)
	a = m.M
	x = -1
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = 0
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	i = y - z&1
	if W|base.B2i32(i^z != y) != 0 {
		g = x
		goto b
	}
	if i < 0 {
		g = x
		goto b
	}
	A = -1
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	C = B + base.I64_extend_i32_u(s)
	D = 0
	E = base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(B))) + i
	F = D - E&1
	if F < D {
		goto k
	}
	G = C
l:
	if F^E != 0 {
		goto m
	}
	H = G
n:
	g = H
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	X = Fn27786(m, b - -64, b+24, 1, b+60)
	a = m.M
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (X|Y)&65535 != 0 {
		goto o
	}
	t = 0
p:
	u = t
j:
	m.G0 = b + 112
	m.G0 = e + 16
	if u != 0 {
		goto q
	}
	v = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto c
g:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = Q
	goto d
e:
	k = 1
	Fn9529(m, k, k)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		o = 0
		p = 0
		q = j
		goto h
	}
a:
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	f = l
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	Fn9538(m, 1, 8432941, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
k:
	G = A
	goto l
m:
	H = A
	goto n
o:
	t = 58
	goto p
q:
	v = f
	goto r
}
func Fn7320(m *base.Module) {
	a := m.M
	var g, r, b, h, i, j, s, t, u, d, k, l, c, v, w, x int32
	var y, z, A, B, n, o, e, p, q, C, f, D int32
	var E int64
	_ = t
	g = 0
	r = m.G0
	b = r - 192
	m.G0 = b
	h = -1
	i = g
	j = g
c:
	if h != 1 {
		goto d
	}
	l = i
	c = j
e:
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = c
	z = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn9487(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[83])) = c
	*(*int32)(unsafe.Add(a, _consts[84])) = 0
h:
	m.G0 = b + 192
	return
d:
	s = *(*int32)(unsafe.Add(a, _consts[84]))
	if s == 0 {
		goto h
	}
	t = 25638312
	u = *(*int32)(unsafe.Add(a, _consts[83]))
	d = b + 16
	*(*int32)(unsafe.Add(a, _consts[83])) = d
	k = b + 12
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(d))) = k
		l = 0
		c = u
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = int32(m.ExcTag)
	E = int64(m.ExcVals[0])
	m.ExcPending = 0
	if B == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return
f:
	v = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn11320(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[84]))
	Fn9487(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
i:
	n = int32(E)
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	p = b + 12
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q == 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C == p {
		goto k
	}
	f = 0
l:
	if f == 0 {
		goto m
	}
	h = f
	i = o
	j = c
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = q
	goto l
m:
	Fn12165(m, e, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, p, b, h, i, q, d, j, k, r, s, t, c, u, e, v int32
	var w, l, n, o, f, x int32
	_ = u
	g = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto d
	}
	if h == 0 {
		c = 1
		goto a
	}
	d = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j != 4 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	c = 0
a:
	u = 25494704
	e = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = 63
	v = *(*int32)(unsafe.Add(a, _consts[86]))
	if v == -1 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		goto h
	}
	l = w
i:
	*(*int32)(unsafe.Add(a, _consts[85])) = l & 511
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
j:
	m.G0 = b + 16
	return
b:
	Fn9530(m, n, f, 0, f, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	goto j
d:
	i = 1
	Fn9529(m, 0, i)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		n = i
		o = 0
		f = g
		goto b
	}
c:
	return
k:
	s = Fn9553(m, d, b+12, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		n = 9
		o = d
		f = k
		goto b
	}
	c = 0
	goto a
e:
	k = 1
	if j != k {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = 1
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[86])) = e
	goto g
h:
	l = e
	goto i
}
func Fn7651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, j, e, k, l, n, b, o, p, q, r, f, g, s, t int32
	var u, c, v, h, w int32
	d = 25639280
	i = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[88])) = i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0-31))))
	if j != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	if f != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	w = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (w - h) >> 4
	return 0
a:
	e = *(*int32)(unsafe.Add(a, _consts[88]))
	k = *(*int32)(unsafe.Add(a, _consts[89]))
	if e == k {
		goto e
	}
	b = e
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0-36)))
	p = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	q = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	r = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = r + 16
	goto b
e:
	Fn11225(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[88]))
		b = n
		goto f
	}
g:
	return 0
c:
	g = *(*int32)(unsafe.Add(a, _consts[88]))
	s = *(*int32)(unsafe.Add(a, _consts[89]))
	if g == s {
		goto h
	}
	c = g
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 8
	v = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = v + 16
	goto d
h:
	Fn11225(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[88]))
	c = u
	goto i
}
func Fn7768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, i, j, r, k, l, c, s, d, t, u, n, v, w, e int32
	var f, g, h, x, y, z, o, A, B, C, D, E, p int32
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto e
	}
	l = l0 + 48
	c = 9
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s != c {
		goto f
	}
	if i == 1 {
		goto b
	}
	d = l0 - -64
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t == 4 {
		goto g
	}
	n = 2
	v = Fn9553(m, d, b+12, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	e = n
	f = d
	g = c
	h = 0
c:
	Fn9530(m, g, e, 0, h, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
b:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, _consts[90]))
	o = Fn11510(m, y, 8511909, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = Fn12056(m, B, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto h
	}
	p = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	goto d
e:
	j = 1
	Fn9529(m, j, 2)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		k = 0
		e = k
		f = 0
		g = j
		h = k
		goto c
	}
a:
	return
f:
	e = 1
	f = l
	g = c
	h = 14
	goto c
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	goto b
h:
	p = 2
	goto i
}
func Fn7935(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, c, x, d, y, z, l, n, A, o, b, B, C, p, q int32
	var D, r, e, E, s, t, u, F, G, H, v, w, f, g, h, i int32
	var I int32
	j = 0
	k = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) <= uint32(k) {
		goto e
	}
	d = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto f
	}
	l = 1
	n = Fn9547(m, d, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n == 0 {
		v = d
		w = l
		goto c
	}
	o = n
g:
	b = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 6 {
		goto h
	}
	p = 2
	q = Fn9547(m, b, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q == 0 {
		v = b
		w = p
		goto c
	}
	r = q
i:
	e = c - 2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if E&8 != 0 {
		goto j
	}
	t = 16
	if e != 0 {
		goto k
	}
	u = 0
l:
	F = Fn7774(m, o+t, r+t, e, u, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -3 {
		goto m
	}
d:
	return
b:
	Fn9530(m, f, h, 0, i, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
e:
	Fn9529(m, 2, -1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = k
		g = j
		h = j
		i = 0
		goto b
	}
a:
	return
c:
	f = 9
	g = v
	h = w
	i = 4
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = z
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	r = C
	goto i
j:
	if e != 0 {
		goto n
	}
	s = 2
o:
	f = 10
	g = b
	h = s
	i = 0
	goto b
n:
	s = c
	goto o
k:
	u = l0 + 80
	goto l
m:
	Fn9522(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, s, b, t, f, u, c, v, w, g, x, y, d, z, A, h int32
	var i, B, j, k, l, n, o, p, q, C, r, D, E, F int32
	e = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto e
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto f
	}
	g = 1
	x = Fn9553(m, c, b+12, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	j = c
	k = g
	l = 0
g:
	n = l
	o = j
	p = k
	q = 9
h:
	Fn9530(m, q, p, 0, n, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	return
c:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if D == 0 {
		goto j
	}
d:
	Fn9053(m, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto i
e:
	f = 2
	Fn9529(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 0
		o = e
		p = e
		q = 1
		goto h
	}
a:
	return
b:
	d = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z == 6 {
		goto k
	}
	h = 2
	i = Fn9547(m, d, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i != 0 {
		r = i
		goto c
	}
	j = d
	k = h
	l = 4
	goto g
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	r = A
	goto c
j:
	E = 1
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(E)
	goto d
	goto d
}
func Fn8075(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, v, b, g, h, w, d, x, y, i, j, z, k, e, A, l int32
	var n, B, C, o, p, q, r, s, t, u, D, E, f, F int32
	c = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-3) <= 4294967293 {
		goto d
	}
	d = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	i = 1
	j = Fn9547(m, d, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j != 0 {
		k = j
		goto c
	}
	o = d
	p = i
	q = 4
f:
	r = 9
	s = q
	t = o
	u = p
g:
	Fn9530(m, r, u, 0, s, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
b:
	Fn8067(m, l1, k, f, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = E
	goto b
d:
	h = 1
	Fn9529(m, h, 2)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		r = h
		s = 0
		t = c
		u = c
		goto g
	}
a:
	return
c:
	if g == 1 {
		f = 0
		goto b
	}
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto j
	}
	n = 2
	B = Fn9553(m, e, b+12, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto i
	}
	o = e
	p = n
	q = 0
	goto f
e:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	k = y
	goto c
j:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = l
	goto b
}
func Fn8147(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, t, f, u, b, g, h, i, v, j, k, l, n, w, o int32
	var p, x, y, q, r, z, A, c, B, s, C int32
	d = 0
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != e {
		goto e
	}
	b = l0 + 48
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 6 {
		goto f
	}
	h = 1
	if g == h {
		goto b
	}
	i = Fn9547(m, b, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		q = i
		goto c
	}
	j = 9
	k = b
	l = h
	n = 5
g:
	Fn9530(m, j, l, 0, n, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if s&65280 != 0 {
		goto h
	}
i:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Fn9656(m, z, r, 8823718, 8, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn9652(m, x, p, 8823718, 8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o != 0 {
		q = o
		goto c
	}
	goto b
e:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = e
		k = d
		l = d
		n = 0
		goto g
	}
a:
	return
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
	goto i
}
func Fn8148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, t, f, u, b, g, h, i, v, j, k, l, n, w, o int32
	var p, x, y, q, r, z, A, c, B, s, C int32
	d = 0
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != e {
		goto e
	}
	b = l0 + 48
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 6 {
		goto f
	}
	h = 1
	if g == h {
		goto b
	}
	i = Fn9547(m, b, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		q = i
		goto c
	}
	j = 9
	k = b
	l = h
	n = 5
g:
	Fn9530(m, j, l, 0, n, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if s&65280 != 0 {
		goto h
	}
i:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Fn9656(m, z, r, 8878296, 8, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn9652(m, x, p, 8878296, 8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o != 0 {
		q = o
		goto c
	}
	goto b
e:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = e
		k = d
		l = d
		n = 0
		goto g
	}
a:
	return
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
	goto i
}
func Fn8152(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, t, f, u, b, g, h, i, v, j, k, l, n, w, o int32
	var p, x, y, q, r, z, A, c, B, s, C int32
	d = 0
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != e {
		goto e
	}
	b = l0 + 48
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 6 {
		goto f
	}
	h = 1
	if g == h {
		goto b
	}
	i = Fn9547(m, b, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		q = i
		goto c
	}
	j = 9
	k = b
	l = h
	n = 5
g:
	Fn9530(m, j, l, 0, n, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if s&65280 != 0 {
		goto h
	}
i:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Fn9656(m, z, r, 8399437, 5, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn9652(m, x, p, 8399437, 5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o != 0 {
		q = o
		goto c
	}
	goto b
e:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = e
		k = d
		l = d
		n = 0
		goto g
	}
a:
	return
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
	goto i
}
func Fn8153(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, t, f, u, b, g, h, i, v, j, k, l, n, w, o int32
	var p, x, y, q, r, z, A, c, B, s, C int32
	d = 0
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != e {
		goto e
	}
	b = l0 + 48
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 6 {
		goto f
	}
	h = 1
	if g == h {
		goto b
	}
	i = Fn9547(m, b, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		q = i
		goto c
	}
	j = 9
	k = b
	l = h
	n = 5
g:
	Fn9530(m, j, l, 0, n, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if s&65280 != 0 {
		goto h
	}
i:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Fn9656(m, z, r, 8466634, 8, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn9652(m, x, p, 8466634, 8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o != 0 {
		q = o
		goto c
	}
	goto b
e:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = e
		k = d
		l = d
		n = 0
		goto g
	}
a:
	return
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
	goto i
}
func Fn8157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, j, k, l, n, o, c, p, q, d, e int32
	var b, f int64
	_, _ = l, p
	g = Fn2983(m, 25634232, 8192)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = 0
	*(*int64)(unsafe.Add(a, _consts[93])) = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = 25634232
	i = Fn3542(m, 25634528)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	base.MemoryCopy(m, int32(25634272), int32(21950256), int32(256))
	k = 255
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(k)
	d = 0
c:
	if d == -1 {
		goto d
	}
	e = 0
e:
	return e
b:
	l = Fn3544(m, 25634528, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, _consts[96])) = b
	*(*int64)(unsafe.Add(a, _consts[97])) = b
	*(*int64)(unsafe.Add(a, _consts[98])) = b
	*(*int64)(unsafe.Add(a, _consts[99])) = b
	*(*int64)(unsafe.Add(a, _consts[100])) = b
	Fn3560(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, _consts[93])) = f
	*(*int64)(unsafe.Add(a, _consts[101])) = f
	c = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = c
	p = Fn2985(m, 25634232, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int64)(unsafe.Add(a, _consts[102])) = 0
		*(*int32)(unsafe.Add(a, _consts[103])) = 0
		d = -1
		goto c
	}
a:
	return 0
d:
	e = -1
	goto e
}
func Fn8297(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var b, i, d, e, c, j, f, g, a int32
	b = 0
	if l0 == b {
		a = b
		goto a
	}
	if uint32(l1) <= uint32(l0) {
		a = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(h, uint32(l0))))
	switch i - 65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto c
	default:
		a = b
	}
a:
	return a
c:
	d = 1
	e = l0 + d
	if uint32(l1) <= uint32(e) {
		a = d
		goto a
	}
	c = e
d:
	j = int32(*(*uint8)(unsafe.Add(h, uint32(c))))
	switch j - 43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto e
	default:
		a = 0
		goto a
	}
b:
	a = f
	goto a
e:
	f = 1
	g = c + f
	if g != l1 {
		c = g
		goto d
	}
	goto b
	goto b
}
func Fn8300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, x, d, l, n, y, g, z, A, B, C, D, e, o, E, F int32
	var G, j, p, c, k, H, I, J, q, r, s, f, h, K, t, L int32
	var N, O, P, u, Q, v, R, S, w, b int32
	_ = y
	i = 23096680
	x = m.G0
	d = x - 16
	m.G0 = d
	l = 2
	if l0 == 0 {
		b = l
		goto a
	}
	n = 0
	if base.B2i32(l1 == n) == base.B2i32(l2 != n) {
		b = l
		goto a
	}
	y = 23096680
	g = 0
	z = *(*int32)(unsafe.Add(a, _consts[104]))
	if z == 0 {
		e = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[105]))
	if A == 0 {
		e = g
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[106]))
	if B == 0 {
		e = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[107]))
	if C == 0 {
		e = g
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[108]))
	e = base.B2i32(D != 0)
b:
	if e != 1 {
		goto j
	}
	if l1 == 0 {
		goto f
	}
	if l0 == 0 {
		goto k
	}
	o = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E != 0 {
		j = o
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F != 0 {
		j = o
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = base.B2i32(G != 0)
g:
	p = j
l:
	if p == 0 {
		goto m
	}
	if l1 == 0 {
		goto n
	}
	if l2 == 0 {
		goto o
	}
	if uint32(l2) <= uint32(l1) {
		f = 1
		goto c
	}
	c = l1
p:
	k = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch H - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		q = c
		goto h
	default:
		f = k
	case 4:
		goto q
	}
c:
	h = f
d:
	if h != 0 {
		goto f
	}
	b = 1
a:
	m.G0 = d + 16
	return b
j:
	b = 10
	goto a
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if K != 1 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == L {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[N].(func(*base.Module, int32, int32))(m, i, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	if l1 == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if P == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	v = 8
	R = Fn8233(m, l0+v, d+v, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	if R != 0 {
		goto u
	}
	w = 3
v:
	b = w
	goto a
k:
	p = 0
	goto l
m:
	b = 12
	goto a
n:
	h = 0
	goto d
o:
	h = 0
	goto d
w:
	f = r
	goto c
h:
	r = 1
	s = q + r
	if uint32(s) < uint32(l2) {
		c = s
		goto p
	}
	goto w
q:
	if l2-c < 3 {
		goto x
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch I - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto y
	default:
		f = k
		goto c
	}
x:
	h = 0
	goto d
y:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch J - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		q = c + 2
		goto h
	default:
		f = k
		goto c
	}
e:
	return 0
r:
	b = 0
	goto a
s:
	u = Fn8263(m, l0, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	if u != 0 {
		b = u
		goto a
	}
	goto t
u:
	w = 0
	goto v
}
func Fn8314(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, g, w, c, x, y, z, A, B, C, d, h, n, D, E, F int32
	var o, G, p, H, q, r, i, I, J, s, l, b, t, u, K, e int32
	var v, f, L, N, O, P, Q, j int32
	k = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if w != 7 {
		j = k
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(x) < 2 {
		goto c
	}
	y = Fn11286(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B - 1
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	d = *(*int32)(unsafe.Add(a, uint32(C)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	n = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if D&4 != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p+(H|h)<<2)))
	if q == -1 {
		l = n
		goto b
	}
	r = q
i:
	i = r + p
	I = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if I != h {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if J != 0 {
		goto e
	}
	b = i
f:
	if b == 0 {
		j = k
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 10 {
		goto j
	}
	e = b
	v = t
k:
	if v&255 != 7 {
		j = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(L) < 2 {
		goto g
	}
	N = Fn11286(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if P&64 != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q - 1
g:
	j = e
a:
	return j
d:
	return 0
b:
	b = l
	goto f
h:
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(h) < uint32(E) {
		goto l
	}
m:
	b = 0
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = F + h<<4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if G != 0 {
		l = o
		goto b
	}
	goto m
n:
	l = n
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if s != -1 {
		r = s
		goto i
	}
	goto n
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	e = u + 8
	v = K
	goto k
}
func Fn8414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, e, r, s, t, u, c, f, v, g, h, i int32
	var w, x, j, y, k, d, l int32
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if p == 8 {
		goto d
	}
	e = 0
e:
	r = Fn9566(m, o, e, 8556841, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	c = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if c == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = -1
	if c == 0 {
		d = h
		goto c
	}
	if g == 0 {
		d = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i != 0 {
		goto g
	}
h:
	j = Fn12689(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	if j != 0 {
		goto i
	}
	k = -1
j:
	d = k
c:
	if d == -1 {
		goto k
	}
	l = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = b + 32
	return
d:
	e = l0 + 16
	goto e
a:
	return
f:
	f = 0
	Fn11878(m, f, 8490611, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[w].(func(*base.Module, int32))(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
i:
	k = 0
	goto j
k:
	l = 2
	goto l
}
func Fn8661(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, r, s, c, t, u, v, j, k, b, d, e, f, l, n, o int32
	var w, g, p, q, h, x, y int32
	i = 0
	if l0 == i {
		goto d
	}
	r = Fn28022(m, l0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[111]))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, r+6)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = 42
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(u)
	v = 12064
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v)
	j = c + 3
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k != 0 {
		goto e
	}
	h = j
f:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(x)
	y = 12074
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(y)
	return c
d:
	return 0
b:
	return 0
e:
	b = k
	d = j
	e = l0 + 1
	f = i
g:
	if uint32((b-48)&255) < 10 {
		goto a
	}
	if uint32((b&-33-65)&255) < 26 {
		goto a
	}
	l = b - 32
	if int32(1)<<(uint(l)%32)&536879105 != 0 {
		goto h
	}
	n = 0
i:
	if n != 0 {
		goto a
	}
	if b == 95 {
		goto a
	}
	if f == 0 {
		goto j
	}
c:
	g = d
	p = 1
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if q != 0 {
		b = q
		d = g
		e = e + 1
		f = p
		goto g
	}
	h = g
	goto f
a:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	g = d + 1
	p = f
	goto k
h:
	n = base.B2i32(uint32(l) <= 29)
	goto i
j:
	o = 0
	Fn8929(m, o, 2, 8518607, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, g, l, n, o, p, q, r, e, s, c, t, u, v, w int32
	var x, h, y, i, z, A, B, C, f, D, E, j, F, G, H, I int32
	var J, K, L, d int32
	k = m.G0
	b = k - 16
	m.G0 = b
	g = 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+112))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+13, 3, l3, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 1 {
		d = g
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+13)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	e = q | r<<16
	if e != 0 {
		goto c
	}
	j = Fn8791(m, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = j
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+112))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, H, l2, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = base.B2i32(K == 1)
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	s = *(*int32)(unsafe.Add(a, _consts[111]))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, c, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		goto d
	}
	f = g
e:
	if c == 0 {
		d = f
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = f
	goto b
d:
	h = Fn8791(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = h
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+44))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, e, c, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B
	goto e
}
func Fn8897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, f, c, n, o, p, g, q, r, s, d, t, h, u, i int32
	var v, w, x, j, y, k, z, e int32
	l = m.G0
	b = l - 16
	m.G0 = b
	f = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = Fn8877(m, l1, c, n, o, p, l0+692, g, q, 14)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch d {
	case 0:
		j = 2120
		goto c
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d - 1
	t = *(*int32)(unsafe.Add(a, _consts[111]))
	h = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i != 0 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(v+w))) = uint8(x)
	e = 0
b:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn8929(m, 0, 2, 9230117, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	Fn8929(m, k, 2, 8907823, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = f
	goto b
d:
	j = 2123
	goto c
e:
	base.MemoryCopy(m, h, g+1, i)
	goto f
}
func Fn8900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, f, n, o, g, p, h, e, q, r, i, c, j, s, t int32
	var b, u, d, v, w, x, y, z, A int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	f = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = h + 5
	if 32769 <= uint32(e) {
		goto e
	}
	i = f - (h+20)&-16
	m.G0 = i
	c = i
f:
	j = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if s == j {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if b == 0 {
		d = b
		goto a
	}
	if b == 0 {
		d = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	base.MemoryCopy(m, c+4, u, b)
	d = b
a:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+52))
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, g, o, c, d, n, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 32769 <= uint32(e) {
		goto h
	}
c:
	m.G0 = f
	A = m.G0
	m.G0 = A + 32
	return x
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = Fn9490(m, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto f
	}
b:
	return 0
g:
	t = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(t)
	d = j
	goto a
h:
	Fn9443(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8984(m *base.Module) {
	a := m.M
	var k, l, n, o, p, q, g, r, s, c, d, t, u, e, v, w int32
	var x, h, y, z, f, A, b, i, B, j, C int32
	_, _, _, _ = n, q, t, x
	k = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if k&16 != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, _consts[114]))
	if b != 0 {
		goto f
	}
g:
	return
d:
	Fn8985(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[115])) = 0
	n = 25635920
	o = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, _consts[116])) = o ^ 1048576
	p = *(*int32)(unsafe.Add(a, _consts[117]))
	if p == 0 {
		goto c
	}
	q = 25635888
	g = *(*int32)(unsafe.Add(a, _consts[118]))
	if g <= 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[117]))
	s = *(*int32)(unsafe.Add(a, _consts[119]))
	c = r + s*(g-1)
i:
	if c == 0 {
		goto c
	}
	d = c
j:
	t = 25635888
	u = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = u - 1
	*(*int32)(unsafe.Add(a, _consts[115])) = 0
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto k
	}
l:
	x = 25635888
	h = *(*int32)(unsafe.Add(a, _consts[118]))
	if h <= 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, _consts[117]))
	z = *(*int32)(unsafe.Add(a, _consts[119]))
	f = y + z*(h-1)
n:
	if f != 0 {
		d = f
		goto j
	}
c:
	Fn11759(m, 25635888)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto e
	}
a:
	return
h:
	c = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	Fn8986(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto l
m:
	f = 0
	goto n
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	j = B - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto o
	}
	Fn9443(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[114])) = 0
	goto g
o:
	Fn28045(m, b)
	a = m.M
	goto b
}
func Fn9012(m *base.Module) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, _consts[114]))
	if a != 0 {
		b = a + 16
	} else {
		b = 0
	}
	return b
}
func Fn9013(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, b, l, n, o, f, g, d, h, i, p, q, r, s, c int32
	var t, u, v, w, x, j int32
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 112
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	n = Fn9565(m, l, 8709998, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto c
	}
d:
	m.G0 = b + 32
	return
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f < 0 {
		goto e
	}
	d = f
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		goto g
	}
	r = Fn9002(m, 23126928, 22, 7147, d, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
h:
	t = Fn9003(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto i
	}
	j = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto d
e:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	d = g
	goto f
g:
	p = Fn9005(m, i, d, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
	goto h
i:
	if c != 0 {
		goto k
	}
b:
	Fn8929(m, 8704738, 8, 8610140, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 2
	goto j
k:
	Fn8986(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, k, i, l, j, f, n, c, o, g, d, p, q, r, b, s int32
	var t, u, v, w, e int32
	if l2&64 != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	i = Fn11333(m, k, l1)
	a = m.M
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	j = l
f:
	if j != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	n = m.G0
	c = n - 16
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if o == 1 {
		goto h
	}
	q = Fn9498(m, 1, 20)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
i:
	if b == 0 {
		goto c
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	t = Fn11304(m, f, l1, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		e = b
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if v == 1 {
		goto k
	}
	Fn9443(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	e = 0
j:
	m.G0 = c + 16
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 11
	return -1
e:
	j = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	return -1
h:
	g = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(20)))
	d = Fn28044(m, g)
	a = m.M
	if d == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	if p&3 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryFill(m, d, int32(0), g)
b:
	b = d
	goto i
a:
	return 0
k:
	Fn28045(m, b)
	a = m.M
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return -1
}
func Fn9231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, b, g, o, c, h, p, q, d, i, r, e, s, t, j int32
	var u, v, w, x, k, l int32
	n = Fn28022(m, l0)
	a = m.M
	f = Fn11258(m, 25638516, l0, n)
	a = m.M
	if f == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, _consts[120]))
	if g != o {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	return 0
a:
	return 2
b:
	return 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	h = *(*int32)(unsafe.Add(a, _consts[121]))
	if h != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
	v = Fn11508(m, c, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = x
	l = v
h:
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = l
	goto d
e:
	p = *(*int32)(unsafe.Add(a, _consts[122]))
	q = *(*int32)(unsafe.Add(a, _consts[123]))
	d = q
	i = h
i:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if r == 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if s == c {
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
		k = c
		l = e
		goto h
	}
j:
	j = i - 1
	if j != 0 {
		d = d + (p<<1&8 ^ 24)
		i = j
		goto i
	}
	goto f
g:
	return 0
}
func Fn9233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, ac, ad, ae, b, H, af, ag, ah, ai, aj, ak, I, al, am, an int32
	var i, y, J, z, K, o, L, A, N, p, O, P, B, Q, q, R int32
	var d, c, e, j, ao, r, s, C, D, S, E, T, U, F, k, l int32
	var n, f, g, h, t, u, V, W, G, X, Y, Z, v, w, ap, aq int32
	var x int32
	var aa int64
	_ = aq
	if l2 != 0 {
		goto g
	}
	ad = Fn9474(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	b = ad
h:
	H = 0
	base.MemoryFill(m, b+8, H, int32(136))
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(base.B2i32(l2 != H))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	af = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if ag == 1 {
		goto i
	}
j:
	if l2 == 0 {
		goto f
	}
	ah = Fn28022(m, l2)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[120]))
	aj = Fn11520(m, l2, ah, b, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if aj != 0 {
		goto f
	}
	Fn28045(m, b)
	a = m.M
	return 0
g:
	ab = Fn9441(m, 144)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		b = ab
		goto h
	}
c:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 4
	goto j
f:
	if l2 != 0 {
		goto k
	}
	I = 25493508
l:
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	am = Fn11508(m, b, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	i = b + 66
	y = 15
	if (i^l3)&3 != 0 {
		goto m
	}
	if l3&3 == 0 {
		goto n
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(J)
	if J == 0 {
		goto o
	}
	z = b + 67
	K = 14
	o = l3 + 1
	if o&3 == 0 {
		d = z
		c = o
		e = K
		j = 1
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(L)
	if L == 0 {
		f = z
		g = o
		h = K
		goto a
	}
	A = b + 68
	N = 13
	p = l3 + 2
	if p&3 == 0 {
		d = A
		c = p
		e = N
		j = 1
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(O)
	if O == 0 {
		f = A
		g = p
		h = N
		goto a
	}
	P = 3
	B = b + 69
	Q = 12
	q = l3 + P
	if q&P == 0 {
		d = B
		c = q
		e = Q
		j = 1
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(R)
	if R == 0 {
		f = B
		g = q
		h = Q
		goto a
	}
	d = b + 70
	c = l3 + 4
	e = 11
	j = 1
b:
	if j == 0 {
		v = d
		w = c
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ao == 0 {
		k = d
		l = c
		n = e
		goto e
	}
	if uint32(e) < 4 {
		k = d
		l = c
		n = e
		goto e
	}
	r = d
	s = c
	C = e
p:
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	S = -2139062144
	if (16843008-D|D)&S != S {
		f = r
		g = s
		h = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	E = 4
	T = r + E
	U = s + E
	F = C - E
	if 3 < uint32(F) {
		r = T
		s = U
		C = F
		goto p
	}
	k = T
	l = U
	n = F
e:
	if n == 0 {
		v = k
		w = l
		goto d
	}
	f = k
	g = l
	h = n
a:
	t = f
	u = g
	V = h
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(W)
	if W == 0 {
		v = t
		w = u
		goto d
	}
	G = 1
	X = t + G
	Y = u + G
	Z = V - G
	if Z != 0 {
		t = X
		u = Y
		V = Z
		goto q
	}
	v = X
	w = Y
d:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ap)
	aq = Fn28022(m, w)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	return b
k:
	I = 25493512
	goto l
m:
	k = i
	l = l3
	n = y
	goto e
n:
	d = i
	c = l3
	e = y
	j = 1
	goto b
o:
	f = i
	g = l3
	h = y
	goto a
}
func Fn9345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, e, t, u, H, I, J, v, d, i, f, K, j, k, c, w int32
	var l, x, n, y, o, z, A, B, p, L, C, q, D, E, g, N int32
	var b, O, P, Q, R, S, r, s, T, F, U, h int32
	G = m.G0
	e = G - 16
	m.G0 = e
	t = -1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 2 <= uint32(u-1) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 508
	H = Fn11261(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if J != 6 {
		h = t
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < i {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i <= 47 {
		goto g
	}
h:
	j = d + 16
	k = e + 12
	c = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = base.B2i32(w == 45)
	x = j + l
	n = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(n == 48)&base.B2i32(2 <= uint32(f)) != 0 {
		b = c
		goto a
	}
	y = f - l
	if 10 < y {
		b = c
		goto a
	}
	if base.B2i32(y == 10)&base.B2i32(51 <= n) != 0 {
		b = c
		goto a
	}
	o = n - 48
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	if w == 45 {
		goto i
	}
	z = 1
j:
	if f != z {
		goto k
	}
	g = o
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N == 45 {
		goto m
	}
	if g < 0 {
		b = c
		goto a
	}
n:
	b = 1
a:
	if b == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = Fn11310(m, v, O, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	r = P
o:
	s = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if T == s {
		h = s
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
	h = s
d:
	m.G0 = e + 16
	return h
e:
	if u == 252 {
		goto f
	}
	h = t
	goto d
c:
	return 0
b:
	R = Fn11293(m, v, d, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	r = R
	goto o
g:
	if i != 45 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((K-58)&255) < 246 {
		goto b
	}
	goto h
i:
	z = 2
	goto j
k:
	A = l ^ -1 + f
	B = o
	p = x + 1
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	C = (L - 48) & 255
	if 9 < uint32(C) {
		b = c
		goto a
	}
	q = B*10 + C
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	D = 1
	E = A - D
	if E != 0 {
		A = E
		B = q
		p = p + D
		goto p
	}
	g = q
	goto l
m:
	if g-1 < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0 - g
	goto n
}
func Fn9414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, aa, ab, l, n, ac, C, o, D, g, h, ad, E, ae, af int32
	var F, p, G, q, i, ag, H, I, ah, ai, r, s, aj, J, t, K int32
	var j, k, ak, L, al, am, N, u, O, v, e, an, P, d, ao, ap int32
	var aq, ar, as, at, au, Q, f, R, S, av, c, T, U, V, w, x int32
	var W, aw, X, ax, Y, y, Z, z, ay, b int32
	_, _ = aa, ah
	if l0 == 0 {
		goto k
	}
	A = l0 + 204
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto l
	}
	l = B
m:
	n = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(n+(ac|l)<<2)))
	if C == -1 {
		goto n
	}
	o = C + n
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if D == l2 {
		q = o
		goto f
	}
	g = o
	h = D
o:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ad != l {
		goto b
	}
	if h == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if E != ae {
		goto b
	}
	af = Fn28009(m, h+16, l2+16, E)
	a = m.M
	if af == 0 {
		q = g
		goto f
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == -1 {
		goto p
	}
	p = F + n
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if G != l2 {
		g = p
		h = G
		goto o
	}
	q = p
f:
	i = q
g:
	if i != 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(i)))
		return ag
	}
k:
	H = *(*int32)(unsafe.Add(a, _consts[126]))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto q
	}
	r = I
r:
	s = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(s+(aj|r)<<2)))
	if J == -1 {
		goto s
	}
	t = J + s
	K = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if K == l2 {
		v = t
		goto h
	}
	j = t
	k = K
t:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ak != r {
		goto c
	}
	if k == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if L != al {
		goto c
	}
	am = Fn28009(m, k+16, l2+16, L)
	a = m.M
	if am == 0 {
		v = j
		goto h
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N == -1 {
		goto u
	}
	u = N + s
	O = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if O != l2 {
		j = u
		k = O
		goto t
	}
	v = u
h:
	e = v
i:
	if e == 0 {
		goto d
	}
	if l1 != 0 {
		goto v
	}
	P = 0
w:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ao&4 != 0 {
		goto x
	}
y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if au != 2 {
		b = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+320))
	if Q == 0 {
		goto d
	}
	if Q == P {
		b = d
		goto a
	}
d:
	f = 0
	if l1 == f {
		b = f
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if R == 0 {
		b = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	av = *(*int32)(unsafe.Add(a, uint32(S)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if av != c {
		b = f
		goto a
	}
	T = 16
	U = S + T
	V = l2 + T
	if U == V {
		goto z
	}
	if c == 0 {
		goto e
	}
	w = U
	x = V
	W = c
A:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[127]))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[127]))))
	if X == Y {
		goto B
	}
	z = X - Y
j:
	if z != 0 {
		b = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = ay
a:
	return b
l:
	aa = Fn11774(m, l2)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = ab
	goto m
n:
	i = 0
	goto g
p:
	i = 0
	goto g
q:
	ah = Fn11774(m, l2)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = ai
	goto r
s:
	e = 0
	goto i
u:
	e = 0
	goto i
v:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	P = an
	goto w
x:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if ap&16 != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, _consts[129]))
	ar = *(*int32)(unsafe.Add(a, _consts[130]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = base.I32_div_s(e-as, int32(24))
	if uint32(at) < uint32(aq) {
		b = d
		goto a
	}
	goto y
z:
	z = 0
	goto j
e:
	z = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto j
B:
	y = 1
	Z = W - y
	if Z != 0 {
		w = w + y
		x = x + y
		W = Z
		goto A
	}
	goto e
	goto e
}
func Fn9516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, n, d, e, j, o, p, q, k, r, c, s, f, g, l int32
	var h, t, u, v int32
	b = *(*int32)(unsafe.Add(a, _consts[131]))
	i = Fn9459(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l0 != 0 {
		goto c
	}
d:
	return i
a:
	return 0
e:
	Fn9440(m, 8904480)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9440(m, 8904480)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	e = l0 - d
	j = e & 2097151
	if j == 0 {
		goto g
	}
	k = e & -2097152
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r != b {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(k|int32(uint32(j)>>10)&2044)+432))
	if c < 0 {
		goto h
	}
	if uint32(c) <= 1073741823 {
		goto e
	}
	f = c << 12 & 4190208
	g = d
b:
	l = f - g<<1
	if uint32(l) < uint32(l1) {
		goto i
	}
	h = l1
j:
	if h != 0 {
		goto k
	}
l:
	Fn9517(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
g:
	o = Fn9460(m, b, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	f = o
	g = q
	goto b
h:
	s = *(*int32)(unsafe.Add(a, uint32(c&31<<2)+uint32(_consts[132])))
	f = s
	g = d
	goto b
i:
	h = l
	goto j
k:
	base.MemoryCopy(m, i, l0, h)
	goto l
}
func Fn9566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, b, T, U, V, W, X, h, c, Y, d, Z, v, aa, i, j int32
	var w, x, y, e, z, f, A, ab, ac, ad, k, l, n, B, C, ae int32
	var af, ag, D, ah, o, E, F, G, H, ai, p, I, aj, q, r, s int32
	var J, K, ak, al, am, L, an, t, N, O, P, Q, ao, u, R, ap int32
	var g, aq, ar int32
	S = m.G0
	b = S - 32
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if V == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if W == 8 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	g = l2
a:
	aq = Fn9562(m, l0, g, b+28, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	m.G0 = b + 32
	return aq
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3 + 4
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3 + 8
	*(*int32)(unsafe.Add(a, uint32(X))) = l1
	h = l2 + 1
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if c == 0 {
		g = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if d == c {
		g = h
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Z&1 != 0 {
		goto j
	}
	y = d
k:
	e = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(e == c)
	if e == c {
		f = z
		goto b
	}
	if e != 0 {
		y = e
		goto k
	}
	f = z
b:
	A = f
l:
	if A != 0 {
		g = h
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if l == k {
		p = k
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B == 1 {
		H = n
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C)+24)))
	if ae&252 == 204 {
		goto m
	}
	o = n
	E = B
n:
	switch E - 1 {
	case 0:
		H = o
		goto f
	case 1:
		goto o
	default:
		p = k
	}
e:
	I = p
p:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	if r == q {
		u = q
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if J == 1 {
		Q = s
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K)+24)))
	if ak&252 == 204 {
		goto q
	}
	t = s
	N = J
r:
	switch N - 1 {
	case 0:
		Q = t
		goto h
	case 1:
		goto s
	default:
		u = q
	}
g:
	R = u
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	Fn11874(m, 16, 9253843, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if v == 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+288))
	i = aa
	j = v - 1
v:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = base.B2i32(w == c)
	if w == c {
		f = x
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto v
	}
	f = x
	goto b
u:
	A = 0
	goto l
f:
	ai = *(*int32)(unsafe.Add(a, uint32(H)+8))
	p = ai + 16
	goto e
o:
	F = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if F != 0 {
		goto w
	}
	G = 8676233
x:
	I = G
	goto p
m:
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = *(*int32)(unsafe.Add(a, uint32(C)+16))
	D = *(*int32)(unsafe.Add(a, uint32(af+ag<<2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	o = D
	E = ah
	goto n
w:
	G = F + 16
	goto x
h:
	ao = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	u = ao + 16
	goto g
s:
	O = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if O != 0 {
		goto y
	}
	P = 8676233
z:
	R = P
	goto t
q:
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	am = *(*int32)(unsafe.Add(a, uint32(K)+16))
	L = *(*int32)(unsafe.Add(a, uint32(al+am<<2)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	t = L
	N = an
	goto r
y:
	P = O + 16
	goto z
d:
	return 0
}
func Fn9684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, h, d, n, i, o, p, j, c, r, q, f, s, e int32
	var g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) < 4 {
		goto b
	}
	if 1 < uint32(base.I32_popcnt(b)) {
		goto c
	}
	k = b<<2 + 12
	l = b << 3
	h = l + 16
	d = *(*int32)(unsafe.Add(a, _consts[133]))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(h) <= uint32(n-i) {
		goto d
	}
	o = l + 32
	p = n - d
	if uint32(p) < uint32(o) {
		goto e
	}
	j = p
f:
	c = Fn9490(m, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[133])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j + c
	q = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = q + h
	f = q
h:
	if k != 0 {
		goto i
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e = f
	g = s
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g + 1
	*(*int32)(unsafe.Add(a, uint32(e+g<<2)+12)) = l1
	return e
b:
	e = l0
	g = b
	goto a
c:
	e = l0
	g = b
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = i + h
	f = i
	goto h
e:
	j = o
	goto f
g:
	return 0
i:
	base.MemoryCopy(m, f, l0, k)
	goto j
}
func Fn9973(m *base.Module, l0 int32) {
	a := m.M
	var f, c, b, h, i, j, k, l, e, g, d, n, o, p, q int32
	var r, s int64
	_, _ = k, p
	f = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h | 8192
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+196))
	r = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	k = Fn9635(m, l0, j, c+-16, 129, f, c+-48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if e != 0 {
		goto c
	}
d:
	m.G0 = b - -64
	return
b:
	return
c:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	switch e - 13 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	case 5:
		d = 12
		goto a
	}
	d = int32(1) << (uint(e) % 32)
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+92))
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	p = Fn9635(m, l0, o, c+-32, 129, 0, c+-56)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto d
f:
	d = 1022
	goto a
e:
	d = 2097152
	goto a
}
func Fn10127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, n, o, c, p, q, b, r, d, e, s, t int32
	var u, v, w, f, g, x int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto f
	}
	j = 0
	*(*uint8)(unsafe.Add(a, _consts[135])) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if k != 1 {
		goto g
	}
	Fn10038(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G0
	m.G0 = x + 32
	return g
d:
	g = f
	goto c
a:
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	f = w | 1
	goto d
e:
	if d == 147 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(t+u)+8)) = 0
	goto a
h:
	if int32(1)<<(uint(e)%32)&262147 != 0 {
		goto a
	}
	goto e
g:
	l = *(*int32)(unsafe.Add(a, _consts[137]))
	if l != 0 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, _consts[138]))
	if c == 0 {
		f = l1
		goto d
	}
	m.T0[c].(func(*base.Module, int32))(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[71]))
	if q == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[139]))
	if b == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if r&6 == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	e = d - 54
	if uint32(e) <= 18 {
		goto h
	}
	goto e
i:
	Fn9518(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = o
		goto c
	}
b:
	return 0
}
func Fn10322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, d, q, r, g, s, c, h, e, i, j, t, k, l, u, v int32
	var w, n, b, f, x, y, z, o, A, B, C int32
	p = m.G0
	d = p - 16
	m.G0 = d
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 6 {
		goto g
	}
	g = Fn11655(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = g
	h = g
h:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i == 10 {
		goto i
	}
	k = l0
	l = i
j:
	switch l&255 - 2 {
	case 0:
		goto k
	case 1:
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
	case 16:
		goto x
	case 17:
		goto y
	default:
		n = 8710982
	}
z:
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if e <= 131 {
		goto A
	}
	if uint32(e-132) < 4 {
		f = 8566573
		goto d
	}
e:
	f = 8566625
d:
	Fn11878(m, 0, f, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if B != 0 {
		goto B
	}
C:
	m.G0 = d + 16
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 0
	h = r
	goto h
b:
	return
x:
	n = 8705109
	goto z
l:
	b = 8780740
	goto a
k:
	b = 8800673
	goto a
s:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b = 8493992
	goto a
w:
	b = 8896023
	goto a
v:
	b = 8891287
	goto a
p:
	b = 8414685
	goto a
u:
	b = 8839066
	goto a
t:
	b = 8839331
	goto a
r:
	b = 8869551
	goto a
o:
	b = 8758555
	goto a
n:
	b = 8494133
	goto a
m:
	b = 8459864
	goto a
q:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = w + 16
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = t
	goto j
A:
	switch e - 85 {
	case 0, 3:
		goto f
	case 1, 2:
		goto e
	default:
	}
	if e == 32 {
		goto f
	}
	if e != 94 {
		goto e
	}
f:
	f = 8566534
	goto d
B:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+C)+8)) = 1
	goto C
}
func Fn10817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, e, n, o, p, q, b, r, s, t, c, f, u, v, i, j int32
	var w, g, k, x, d, y, h int32
	var z int64
	l = m.G0
	e = l - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn10124(m, l0+4, o, e+12, p+q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + t
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto e
	}
	if f&65280 == 0 {
		d = c
		goto b
	}
	if f&255 == 10 {
		goto f
	}
	g = c
g:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	d = g
b:
	z = *(*int64)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	h = l1 + 28
c:
	m.G0 = e + 16
	return h
a:
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = s
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = v + 28
	goto c
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if w == 0 {
		d = j
		goto b
	}
	g = j
	goto g
}
func Fn10944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, c, d, o, e, p, q, f, g, r, s int32
	var t, h int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if i&2 != 0 {
		goto c
	}
	Fn11805(m, b+56)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn11805(m, b+72)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	if e&65280 != 0 {
		goto d
	}
	f = e
e:
	if f&255 != 4 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g <= r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
b:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
c:
	j = Fn10932(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	f = q
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + t
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	goto g
}
func Fn10961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, d, h, i, j, k, c, l, n, o, e, p, q, r, f int32
	var s, t, u, v int32
	var w int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if g&2 != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 7 {
		goto d
	}
	f = 0
	Fn11878(m, f, 8548551, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t&6 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = 0
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	return v
c:
	d = 0
	Fn11878(m, d, 8587496, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i&6 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+j)+8)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k
a:
	return 0
d:
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if o != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	return 1
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 1
	goto h
}
func Fn11044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, c, n, o, d, p, q, e, r, f, s, t, u int32
	var v, w, x, g, h, y, z, A, i int32
	_ = w
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if b&1 != 0 {
		goto b
	}
	c = b
c:
	if c == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = n + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p == 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = l0 + q
	Fn11805(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	u = *(*int32)(unsafe.Add(a, _consts[71]))
	if u != 0 {
		goto f
	}
	w = 25493620
	x = *(*int32)(unsafe.Add(a, _consts[141]))
	g = x - 1
	*(*int32)(unsafe.Add(a, _consts[141])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto g
	}
h:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if y == 1 {
		goto i
	}
	i = h
j:
	return i
b:
	k = *(*int32)(unsafe.Add(a, _consts[140]))
	l = *(*int32)(unsafe.Add(a, uint32(k+b)))
	c = l
	goto c
d:
	return l1 + 28
e:
	return l1 + 28
a:
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	return v
g:
	*(*int32)(unsafe.Add(a, _consts[141])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
i:
	z = Fn10127(m, l0, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = z
	goto j
}
func Fn11321(m *base.Module, l0 int32) {
	a := m.M
	var f, d, e, g, h, t, i, j, c, u, k, l, n, o, b, v int32
	var p, w, q, x, r, y, s int32
	f = *(*int32)(unsafe.Add(a, _consts[142]))
	if f == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[143]))
		e = 12
		g = f * e
		h = g - e
		t = base.I32_div_u_s(h, e)
		i = (t + 1) & 3
		if i != 0 {
			j = i * 12
			c = d
			for {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				if l0 == u {
					*(*int32)(unsafe.Add(a, uint32(c))) = -1
				} else {
				}
				k = 12
				l = c + k
				n = j - k
				if n != 0 {
					j = n
					c = l
					continue
				}
				break
				break
			}
			o = l
		} else {
			o = d
		}
		if uint32(h) < 36 {
		} else {
			b = o
			for {
				v = *(*int32)(unsafe.Add(a, uint32(b)))
				if l0 == v {
					*(*int32)(unsafe.Add(a, uint32(b))) = -1
				} else {
				}
				p = b + 12
				w = *(*int32)(unsafe.Add(a, uint32(p)))
				if l0 == w {
					*(*int32)(unsafe.Add(a, uint32(p))) = -1
				} else {
				}
				q = b + 24
				x = *(*int32)(unsafe.Add(a, uint32(q)))
				if l0 == x {
					*(*int32)(unsafe.Add(a, uint32(q))) = -1
				} else {
				}
				r = b + 36
				y = *(*int32)(unsafe.Add(a, uint32(r)))
				if l0 == y {
					*(*int32)(unsafe.Add(a, uint32(r))) = -1
				} else {
				}
				s = b + 48
				if s != d+g {
					b = s
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn11458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, f, n, o, p, d, g, h, i, e, c, q, r, s int32
	var t, u, j, v, w, x int32
	k = m.G0
	b = k - 32
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if l&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[144]))
	o = *(*int32)(unsafe.Add(a, _consts[145]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	d = p
	g = f
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == o {
		goto a
	}
	if h == n {
		goto a
	}
	i = g - 1
	if i != 0 {
		d = d + 4
		g = i
		goto d
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto e
	}
	if e&1 != 0 {
		goto f
	}
	if e&268435456 != 0 {
		goto g
	}
	c = 8514493
b:
	q = *(*int32)(unsafe.Add(a, _consts[144]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s = *(*int32)(unsafe.Add(a, _consts[146]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = 16
	v = *(*int32)(unsafe.Add(a, _consts[145]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b+j))) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	Fn11874(m, j, 9035023, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return 0
e:
	c = 8477682
	goto b
f:
	c = 8876335
	goto b
g:
	c = 8693426
	goto b
h:
	return 0
}
func Fn11599(m *base.Module, l0 int32) {
	a := m.M
	var b, k, f, l, c, n, o, g, h, p, i, q, d, r, e, j int32
	_ = q
	b = *(*int32)(unsafe.Add(a, _consts[147]))
	if b == -1 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	if k&2 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[150]))
	l = *(*int32)(unsafe.Add(a, uint32(f+b<<2)))
	*(*int32)(unsafe.Add(a, _consts[147])) = l >> 1
	e = b
	j = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j+e<<2))) = l0
	return
a:
	c = *(*int32)(unsafe.Add(a, _consts[148]))
	n = *(*int32)(unsafe.Add(a, _consts[149]))
	if c != n {
		*(*int32)(unsafe.Add(a, _consts[148])) = c + 1
		r = *(*int32)(unsafe.Add(a, _consts[150]))
		e = c
		j = r
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[150]))
	g = *(*int32)(unsafe.Add(a, _consts[149]))
	h = Fn9491(m, o, g<<3)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		i = 1
		*(*int32)(unsafe.Add(a, _consts[149])) = g << (uint(i) % 32)
		*(*int32)(unsafe.Add(a, _consts[150])) = h
		q = 25638680
		d = *(*int32)(unsafe.Add(a, _consts[148]))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
		*(*int32)(unsafe.Add(a, _consts[148])) = d + i
		*(*int32)(unsafe.Add(a, uint32(h+d<<2))) = l0
		return
	}
	return
}
func Fn11958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, c, b, i, e, j, d, k, f, l, n, o, p, q, g int32
	_ = n
	h = m.G0
	c = h - 16
	m.G0 = c
	b = Fn9441(m, l1&-8+24)
	a = m.M
	i = m.ExcPending
	if i != 0 {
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
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+e))) = uint8(j)
	d = Fn9441(m, l3&-8+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	f = d + 16
	if l3 != 0 {
		goto e
	}
f:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+f))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	n = Fn11291(m, 25665520, b, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	Fn28045(m, b)
	a = m.M
b:
	m.G0 = c + 16
	return
a:
	return
c:
	base.MemoryCopy(m, e, l0, l1)
	goto d
e:
	base.MemoryCopy(m, f, l2, l3)
	goto f
}
func Fn12099(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aF, aG, c, s, t, aH, u, v, w, x, y, aI, aJ, d, z, A int32
	var aK, B, C, D, E, F, aL, aM, e, aN, aO, G, aP, aQ, f, aR int32
	var aS, H, aT, aU, g, I, J, aV, K, L, N, O, P, aW, aX, h int32
	var Q, R, aY, S, T, U, V, W, aZ, a0, i, X, Y, a1, Z, aa int32
	var ab, ac, ad, a2, a3, j, a4, a5, ae, af, a6, a7, k, a8, a9, ag int32
	var ba, l, bb, bc, bd, n, ah, be, b, bf, bg, o, ai, aj, bh, ak int32
	var al, am, an, ao, bi, bj, p, ap, aq, bk, ar, as, at, au, av, bl int32
	var bm, q, bn, bo, aw, bp, bq, r, ax, ay, br, az, aA, aB, aC, aD int32
	var aE, bs int32
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aG-c) < 4 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = c + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(aH-t) {
		v = s
		w = 0
		goto i
	}
a:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(u)
	v = 0
	w = u
i:
	if w == 0 {
		goto j
	}
	y = 9357320
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aI != 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aJ-d) < 4 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(aK-A) {
		C = z
		D = 0
		goto l
	}
b:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(B)
	C = 0
	D = B
l:
	if D == 0 {
		goto m
	}
	F = 9357320
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aL == 0 {
		goto o
	}
p:
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aN)
	G = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = G
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aP == 0 {
		goto r
	}
s:
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aR)
	H = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = H
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aT != 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aU-g) < 4 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = g + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(I) < uint32(aV-J) {
		L = I
		N = 0
		goto u
	}
c:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(K)
	L = 0
	N = K
u:
	if N == 0 {
		goto v
	}
	P = 9357320
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aW != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aX-h) < 4 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = h + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Q) < uint32(aY-R) {
		T = Q
		U = 0
		goto x
	}
d:
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	T = 0
	U = S
x:
	if U == 0 {
		goto y
	}
	W = 9357320
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = W
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aZ != 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(a0-i) < 4 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(X) < uint32(a1-Y) {
		aa = X
		ab = 0
		goto A
	}
e:
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Z)
	aa = 0
	ab = Z
A:
	if ab == 0 {
		goto B
	}
	ad = 9357320
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ad
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a2 == 0 {
		goto D
	}
E:
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a4)
	ae = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = ae
	af = 0
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a6 == af {
		goto G
	}
H:
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a8)
	ag = 0
I:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ba != 0 {
		goto J
	}
	l = ag
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l
	bb = Fn9519(m, l+1, 16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bb
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bd != 0 {
		goto M
	}
N:
	return
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + v + 1
	y = x
	goto k
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E + C + 1
	F = E
	goto n
O:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 4
	G = aO
	goto q
o:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 3 < uint32(aM-e) {
		goto O
	}
	goto p
P:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 4
	H = aS
	goto t
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 3 < uint32(aQ-f) {
		goto P
	}
	goto s
v:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + L + 1
	P = O
	goto w
y:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = V + T + 1
	W = V
	goto z
B:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac + aa + 1
	ad = ac
	goto C
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 4
	ae = a5
	goto F
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 3 < uint32(a3-j) {
		goto Q
	}
	goto E
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 4
	ag = a9
	goto I
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 3 < uint32(a7-k) {
		goto R
	}
	goto H
J:
	l = af
	goto K
L:
	return
M:
	n = 8
	ah = 0
S:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b = be + n
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bf != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(bg-o) < 4 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = o + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ai) < uint32(bh-aj) {
		al = ai
		am = 0
		goto T
	}
f:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ak)
	al = 0
	am = ak
T:
	if am == 0 {
		goto U
	}
	ao = 9357320
V:
	*(*int32)(unsafe.Add(a, uint32(b-8))) = ao
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bi != 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(bj-p) < 4 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = p + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ap) < uint32(bk-aq) {
		as = ap
		at = 0
		goto W
	}
g:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ar)
	as = 0
	at = ar
W:
	if at == 0 {
		goto X
	}
	av = 9357320
Y:
	*(*int32)(unsafe.Add(a, uint32(b-4))) = av
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bl == 0 {
		goto Z
	}
aa:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bn)
	aw = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aw
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bp != 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(bq-r) < 4 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = r + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ax) < uint32(br-ay) {
		aA = ax
		aB = 0
		goto ac
	}
h:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(az)
	aA = 0
	aB = az
ac:
	if aB == 0 {
		goto ad
	}
	aD = 9357320
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = ah + 1
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(aE) < uint32(bs) {
		n = n + 16
		ah = aE
		goto S
	}
	goto N
U:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = an + al + 1
	ao = an
	goto V
X:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = au + as + 1
	av = au
	goto Y
af:
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 4
	aw = bo
	goto ab
Z:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 3 < uint32(bm-q) {
		goto af
	}
	goto aa
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC + aA + 1
	aD = aC
	goto ae
}
func Fn12316(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, c, d, f, e, k, o, p, q, r, s, t, l, g int32
	var n, h, u, v, w int32
	_, _ = r, v
	i = 0
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = i
	d = j
	f = j
e:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if e == 32 {
		goto a
	}
	if 2 <= uint32((e-9)&255) {
		goto f
	}
	if e != 10 {
		goto a
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + k
g:
	l = c + 1
	if l < c {
		goto h
	}
	g = l
i:
	n = 1
	h = d + n
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u != 0 {
		c = g
		d = h
		f = f + n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	v = Fn12398(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	i = g
	goto d
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 1
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if c < 5 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 249 < q-f {
		goto b
	}
	r = Fn12398(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
b:
	return c
f:
	if e != 13 {
		goto j
	}
	goto a
c:
	return 0
h:
	g = 2147483647
	goto i
}
func Fn12403(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, i, f, g, h, c, j, k, l, n, e int32
	_ = i
	a = l1
	b = 0
	if l0 == b {
		e = b
		goto a
	}
	if a < 0 {
		e = b
		goto a
	}
	if 128 <= uint32(a) {
		goto c
	}
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(a)
	e = 1
a:
	return e
c:
	i = base.B2i32(uint32(a) < 2048)
	if uint32(a) < 2048 {
		goto d
	}
	if uint32(a) < 65536 {
		goto e
	}
	if 1114111 < uint32(a) {
		e = b
		goto a
	}
	f = 1
	g = 240
	h = 18
	c = 12
b:
	j = g | int32(uint32(a)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(j)
	k = int32(uint32(a)>>(uint(c)%32))&63 | 128
	*(*uint8)(unsafe.Add(d, uint32(l0)+1)) = uint8(k)
	if uint32(a) < 2048 {
		goto f
	}
	l = int32(uint32(a)>>(uint(c-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(d, uint32(l0)+2)) = uint8(l)
	if f == 0 {
		goto g
	}
	n = int32(uint32(a)>>(uint(c-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(d, uint32(l0)+3)) = uint8(n)
	return l0 + 4 - l0
d:
	f = b
	g = 192
	h = 6
	c = 0
	goto b
e:
	f = b
	g = 224
	h = 12
	c = 6
	goto b
f:
	return l0 + 2 - l0
g:
	return l0 + 3 - l0
}
func Fn12516(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, i, b, j, k, l, n, o, p, q, d, e int32
	if l0 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch f - 14 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 4:
		goto c
	}
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto h
	}
i:
	if d != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
c:
	return
e:
	Fn12507(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto l
	}
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if l0 == g {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if h != l0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto n
l:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 2 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l0 == n {
		goto p
	}
q:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p != l0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto g
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if k != l0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	goto b
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = d
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	goto k
}
func Fn12563(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, d, p, q, e, r, s, f, t, u, g int32
	var v, w, h, x, y, i, z, A, j, B, C, D, E int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto q
	}
r:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto s
	}
t:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto u
	}
b:
	D = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
e:
	k = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	return
g:
	n = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[n].(func(*base.Module, int32))(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto h
i:
	p = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[p].(func(*base.Module, int32))(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto j
k:
	r = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[r].(func(*base.Module, int32))(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto l
m:
	t = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[t].(func(*base.Module, int32))(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto n
o:
	v = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[v].(func(*base.Module, int32))(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto p
q:
	x = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[x].(func(*base.Module, int32))(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto r
s:
	z = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[z].(func(*base.Module, int32))(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto t
u:
	B = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[B].(func(*base.Module, int32))(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, s, b, t, d, e, f, S, T, u, U, v, g, w, x, y int32
	var h, i, j, V, W, z, X, A, k, B, C, D, l, n, o, Y int32
	var Z, E, aa, F, p, G, H, q, I, ab, c, J, K, L, ac, N int32
	var O, ad, P, r, ae, af, Q int32
	R = m.G0
	s = 16
	b = R - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	t = 9213817
	if l0 == t {
		goto b
	}
	if l0 == 0 {
		goto h
	}
	d = l0
	e = t
	f = 16
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[152]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[152]))))
	v = T - U
	if v != 0 {
		w = v
		goto j
	}
	if f == 0 {
		goto b
	}
	g = 1
	if u != 0 {
		d = d + g
		e = e + g
		f = f - g
		goto i
	}
b:
	w = 0
j:
	x = w
k:
	if x == 0 {
		q = s
		goto c
	}
	y = 9216723
	if l0 == y {
		goto d
	}
	if l0 == 0 {
		goto l
	}
	h = l0
	i = y
	j = 7
m:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[152]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[152]))))
	A = W - X
	if A != 0 {
		B = A
		goto n
	}
	if j == 0 {
		goto d
	}
	k = 1
	if z != 0 {
		h = h + k
		i = i + k
		j = j - k
		goto m
	}
d:
	B = 0
n:
	C = B
o:
	if C == 0 {
		q = 7
		goto c
	}
	D = 9214212
	if l0 == D {
		goto e
	}
	if l0 == 0 {
		goto p
	}
	l = l0
	n = D
	o = 5
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[152]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[152]))))
	F = Z - aa
	if F != 0 {
		G = F
		goto r
	}
	if o == 0 {
		goto e
	}
	p = 1
	if E != 0 {
		l = l + p
		n = n + p
		o = o - p
		goto q
	}
e:
	G = 0
r:
	H = G
s:
	if H != 0 {
		c = 0
		goto f
	}
	q = 5
c:
	I = Fn12571(m, q+l0, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if I != 0 {
		c = I
		goto f
	}
	Q = 2
t:
	m.G0 = b + 16
	return Q
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 438
	if c != 0 {
		goto u
	}
	J = l0
v:
	if l1 != 0 {
		goto w
	}
	K = 67108864
x:
	L = Fn12042(m, J, K, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if L < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	r = 0
g:
	ae = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[ae].(func(*base.Module, int32))(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Q = r
	goto t
h:
	x = -1
	goto k
l:
	C = -1
	goto o
p:
	H = -1
	goto s
a:
	return 0
u:
	J = c
	goto v
w:
	K = 268472320
	goto x
y:
	N = *(*int32)(unsafe.Add(a, _consts[62]))
	switch N - 28 {
	case 0, 16:
		r = 1524
		goto g
	default:
	}
	O = N - 2
	if uint32(O) <= 73 {
		goto z
	}
	P = 1500
A:
	r = P
	goto g
z:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[153]))))
	P = ad
	goto A
}
func Fn12693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, j, r, h, s, k, d, i, l, t, n, o, u, e int32
	var p, v, q, b int32
	c = 0
	if l0 == c {
		goto b
	}
	if l1 == 0 {
		b = c
		goto a
	}
	if l2 == 0 {
		b = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = s
	d = l2
	i = l0 + 1
c:
	l = k & 255
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l != t {
		b = c
		goto a
	}
	if l != 0 {
		goto d
	}
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if u != 58 {
		b = c
		goto a
	}
	e = 0
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+d+2))))
	if p != v {
		goto g
	}
	q = 1
	if p != 0 {
		e = e + q
		goto f
	}
	b = q
a:
	return b
b:
	if l1 == l2 {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	f = l1
	g = l2
k:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j == r {
		goto l
	}
	return 0
h:
	return 1
i:
	return 0
j:
	return 0
l:
	h = 1
	if j != 0 {
		f = f + h
		g = g + h
		goto k
	}
	b = h
	goto a
d:
	n = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if o != 0 {
		k = o
		d = d + n
		i = i + n
		goto c
	}
	goto e
g:
	return 0
}
func Fn12727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, b, p, d, q, c, r, s, e, i, j, t, u, f, g, v int32
	var w, k, x, y, l, h, z, A, n int32
	o = *(*int32)(unsafe.Add(a, _consts[154]))
	b = m.T0[o].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	switch l0 - 5 {
	case 0, 3:
		goto d
	default:
	}
e:
	e = 0
	if l1 == e {
		f = e
		g = e
		goto b
	}
	i = e
	j = l1
f:
	t = Fn12689(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = i
	g = t
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if f != 0 {
		goto g
	}
h:
	k = 0
	if l2 != 0 {
		goto i
	}
	l = k
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	if l3 != 0 {
		goto k
	}
	h = l2
l:
	if h != 0 {
		goto m
	}
	n = k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	return b
a:
	return 0
c:
	d = 0
	Fn12269(m, d, d, d, 20, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return b
d:
	c = Fn12726(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if s == 0 {
		f = c
		g = 0
		goto b
	}
	i = c
	j = c
	goto f
g:
	v = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[v].(func(*base.Module, int32))(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	x = Fn12689(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = x
	goto j
k:
	h = l3
	goto l
m:
	z = Fn12689(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
	goto n
}
func Fn12752(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, d, b, e, t, i, u, j, k, v, f, l, w, n, x, o int32
	var p, y, g, q, z, h, r, A, c int32
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if s&8 != 0 {
		goto d
	}
	d = 50000
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch t - 34 {
	case 0:
		goto f
	default:
		c = 0
	case 5:
		goto g
	}
a:
	return c
d:
	d = 10000000
	goto e
b:
	A = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = A + 1
	c = r
	goto a
g:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + n
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + n
	o = 0
	p = Fn12749(m, l0, 23285580, o, o, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if z != 39 {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q + 1
	h = g
	r = p
	goto b
f:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + i
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + i
	j = 0
	k = Fn12749(m, l0, 23285572, j, j, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w != 34 {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l + 1
	h = f
	r = k
	goto b
c:
	return 0
}
func Fn12872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, j, b, k, f, l, h, i, n, o, g, p, q, r, s, t int32
	var d int32
	var c int64
	e = 0
	if l0 == e {
		d = e
		goto b
	}
	if l1 == 0 {
		d = e
		goto b
	}
	if l3 == 0 {
		d = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[154]))
	b = m.T0[j].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	i = Fn12689(m, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		goto d
	}
	q = Fn12873(m, l0, l1, l2, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	if l2 != 0 {
		d = l2
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = t
b:
	return d
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	Fn12269(m, f, f, f, 14, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
d:
	Fn12859(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	g = 0
	Fn12269(m, g, g, g, 14, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
e:
	Fn12859(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn12933(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, b, p, g, q, h, r, s, t, c, i, u, d, v, j int32
	var k, w, l, x, y, z, A, n, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if f != 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 10
	o = *(*int32)(unsafe.Add(a, _consts[154]))
	b = m.T0[o].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = b
	if b != 0 {
		c = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto c
	}
	h = 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, g, h, s, 19, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if u <= i {
		goto e
	}
	n = c
	e = i
f:
	*(*int32)(unsafe.Add(a, uint32(n+e<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l1
	return
a:
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = q
	goto d
e:
	d = Fn12687(m, c, 4, l0+92, 10)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = d
		A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		n = d
		e = A
		goto f
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == j {
		goto g
	}
	l = j
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, k, l, y, 19, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = w
	goto h
}
func Fn12972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, c, i, j, b, k, l, d, n, o, e, p, q, r, f, s int32
	var t, g, u int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if l3 == 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r != 4 {
		goto e
	}
	g = Fn12944(m, l3, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+112)) = g
a:
	m.G0 = c + 16
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[155]))
	j = *(*int32)(unsafe.Add(a, _consts[156]))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	k = Fn12280(m, b, i, j, b, b, 19, 1, 2, b, l1, b, b, b, 9304595, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if 0 <= k {
		goto a
	}
	d = 0
	Fn12269(m, d, d, d, 19, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 35 {
		goto a
	}
	e = 0
	Fn12936(m, l3, e, 1, 9321896, l1, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 37
	goto a
e:
	f = 0
	Fn12936(m, l3, f, 1, 9305723, l1, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 37
	goto a
}
func Fn13032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, j, a, k, l, g, h, n, d, c, o, e, p, i, q, r int32
	_ = k
	f = 0
	j = m.G0
	a = j - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = f
	k = Fn13005(m, a+44, f, l2)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l4 != 0 {
		goto d
	}
	if l3 != 0 {
		goto e
	}
	d = l2
f:
	c = *(*int32)(unsafe.Add(b, uint32(a)+44))
	if l5 != 0 {
		goto g
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	Fn13013(m, l0, d, l1, 2, c, e, e, 9343286, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, uint32(a)+44))
	if i != 0 {
		goto h
	}
c:
	m.G0 = a + 48
	return
a:
	return
d:
	g = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l4
	if l3 != 0 {
		goto i
	}
	h = l2
j:
	Fn13013(m, l0, h, l1, 2, g, l4, 0, 9341285, a+32)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
i:
	h = l3
	goto j
e:
	d = l3
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c
	Fn13013(m, l0, d, l1, 2, c, l5, 0, 9341130, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(b, _consts[110]))
	m.T0[q].(func(*base.Module, int32))(m, i)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, o, c, p, e, q, b, d, k, r, l, g, s, t, h, u int32
	var v, i, n, f, w int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto c
	}
	b = j
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k < d {
		goto e
	}
	if 0 < d {
		goto f
	}
	g = l1
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, _consts[157]))
	h = m.T0[t].(func(*base.Module, int32, int32) int32)(m, s, g<<2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = v
	n = h
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 1
	*(*int32)(unsafe.Add(a, uint32(n+i<<2))) = l2
	return 0
c:
	o = *(*int32)(unsafe.Add(a, _consts[154]))
	c = m.T0[o].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	b = c
	goto d
a:
	return 0
i:
	e = 0
	Fn12269(m, e, e, e, 16, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return -1
b:
	f = 0
	Fn12269(m, f, f, f, 16, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return -1
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	i = k
	n = r
	goto h
f:
	if 536870911 < uint32(d) {
		goto b
	}
	l = 1
	g = int32(uint32(d+l)>>(uint(l)%32)) + d
	goto g
}
func Fn13037(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 1 {
	case 0, 3:
		a = 8650675
		goto a
	case 1:
		goto b
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 13:
		goto h
	case 14:
		goto i
	case 15:
		goto j
	case 16:
		goto k
	case 17:
		goto l
	case 21:
		goto m
	case 22:
		goto n
	case 23:
		goto o
	case 24:
		goto p
	case 25:
		goto q
	default:
	}
	switch l0 - 2000 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
c:
	a = 8463366
a:
	return a
s:
	return 8651692
r:
	return 8872065
b:
	return 9228615
o:
	return 8458368
n:
	return 8458344
m:
	return 8458395
p:
	return 8836371
g:
	return 9237283
f:
	return 9239795
e:
	return 9239772
l:
	return 8661463
j:
	return 8650280
k:
	return 8650257
i:
	return 8661484
q:
	return 8797997
h:
	return 8661443
d:
	return 8650389
}
func Fn13149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, o, p, q, b, r, s, t, u, e, f, c, g, h, i, j int32
	var v, w, x, y, z, k, A, B, C, l, D, E, d, F, G, H int32
	var I, J int32
	n = Fn12689(m, 9299108)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn12703(m, n, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = Fn12703(m, p, 9344683)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = 2
	f = t + u<<(uint(e)%32)
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if i == g {
		goto e
	}
	w = Fn12689(m, 8389274)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn12703(m, w, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = Fn12703(m, y, 8389020)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		l = k
		goto b
	}
	B = Fn12703(m, k, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
f:
	Fn12997(m, l0, e, 1877, g, h, b, d, l3, l4, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[G].(func(*base.Module, int32))(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	if b != 0 {
		goto g
	}
d:
	return
a:
	return
b:
	D = Fn12703(m, l, 9247502)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
	goto f
e:
	if c == 0 {
		goto h
	}
	j = 0
	Fn12997(m, l0, 2, 1877, j, h, b, c, l3, l4, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
h:
	l = 0
	goto b
g:
	I = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[I].(func(*base.Module, int32))(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, g, d, l, n, o, p, h, q, r, e, s, t, u, v int32
	var f, w, i, x, j, y, z, A, B, C, b int32
	c = -1
	if l0 == 0 {
		b = c
		goto b
	}
	if l1 == 0 {
		b = c
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k == 0 {
		b = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g != 0 {
		h = g
		goto c
	}
	d = Fn12285(m, 10)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d
	if d != 0 {
		h = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn12269(m, n, 0, o, 12, l0+136)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return -1
b:
	return b
c:
	if l2 == 0 {
		goto d
	}
	e = Fn12689(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	f = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = Fn12290(m, w, l1, f, f, e, 8833, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 1 {
		goto f
	}
	j = 0
g:
	if 0 <= j {
		b = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn12269(m, y, 0, z, 12, l0+136)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[B].(func(*base.Module, int32))(m, e)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = -1
		goto b
	}
a:
	return 0
d:
	q = Fn12305(m, h, l1, 8833)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn12269(m, t, 0, u, 12, l0+136)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return -1
f:
	j = i
	goto g
}
func Fn13271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, p, q, e, r, c, j, d, s, k, l, n, f, o int32
	var g int32
	h = 0
	if l0 == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if l1 == 0 {
		goto e
	}
	if b == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch p - 2 {
	case 0, 16:
		g = h
		goto a
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 18 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		c = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch r - 14 {
	case 0:
		goto h
	default:
		g = e
	case 3:
		c = l1
		goto b
	}
a:
	return g
c:
	return 0
d:
	return 0
e:
	return b
f:
	return 0
g:
	return 0
b:
	if b == c {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != 0 {
		goto j
	}
	l = c
k:
	n = l
l:
	f = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if f == 0 {
		goto m
	}
	if b == f {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o == 0 {
		n = f
		goto l
	}
	g = o
	goto a
h:
	c = e
	goto b
i:
	return 0
o:
	g = d
	goto a
j:
	d = j
p:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch s - 14 {
	case 0, 3:
		goto q
	default:
		goto o
	}
r:
	l = d
	goto k
q:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		d = k
		goto p
	}
	goto r
m:
	return 0
n:
	return 0
}
func Fn13483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, b, f, l, n, o, g, p, q, r, h, s, t, u, i int32
	var d, v, w, x, y, z, A, B, C, D, j, E, F, G, e, H int32
	var I, J, K int32
	_, _ = C, H
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	f = Fn14296(m, 23331332)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	q = Fn14304(m, f, 108, 3, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q <= 0 {
		e = c
		goto b
	}
	h = 0
	s = Fn16218(m, f, b+12, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
e:
	Fn15013(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 1
b:
	H = Fn14297(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn17095(m, J)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 16
		return e
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8976676, 867, 8724739)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 20, 524320, g, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = c
	goto b
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if i == 0 {
		e = c
		goto b
	}
	d = Fn17055(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	w = Fn15805(m, l2, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	z = Fn16524(m, l0, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	C = Fn15803(m, l2, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	j = 0
	E = Fn16218(m, f, b+12, j, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	goto e
f:
	Fn17054(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
g:
	Fn17054(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn13726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, k, l, c, d, s, t, g, h, i, n, o, j, p, q int32
	var u, r, v, w, x, e int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == b {
		e = b
		goto a
	}
	if f&1 != 0 {
		e = b
		goto a
	}
	k = 128
	l = int32(uint32(f) >> 1)
	if uint32(k) <= uint32(l) {
		goto c
	}
	c = l
d:
	d = Fn15810(m, c, 2, 8989007, 3692)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d == 0 {
		e = b
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = d
	h = t
	i = b
e:
	if uint32(h) < 2 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	j = 2
	p = h - j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + j
	q = 8
	u = o<<(uint(q)%32) | int32(uint32(o)>>(uint(q)%32))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(u)
	r = i + 1
	if c != r {
		g = g + j
		h = p
		i = r
		goto e
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn15908(m, w, 8989007, 3702)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	e = 1
a:
	return e
c:
	c = k
	goto d
b:
	return 0
f:
	if c == i {
		goto g
	}
	Fn15908(m, d, 8989007, 3698)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	return 0
}
func Fn13764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, i, c, j, k, l, n, o, p, q, f, r, g, s, t, u int32
	var v, b, d, w, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn15908(m, s, 8989911, 584)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2800))
	*(*int32)(unsafe.Add(a, uint32(l0)+2800)) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = l2
	d = v
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = d - b
	if b == d {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = w + b
g:
	h = 1
h:
	return h
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto g
e:
	if l2 == 0 {
		goto i
	}
	c = l2
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	l = *(*int32)(unsafe.Add(a, uint32(k)+36))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, e, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn13765(m, l0, 0, n, 8989911, 574)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		h = 0
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c != f {
		b = c
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2800))
	*(*int32)(unsafe.Add(a, uint32(l0)+2800)) = r + 1
	goto d
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = i
	goto j
a:
	return 0
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l2 != g {
		b = l2
		d = g
		goto c
	}
	goto b
	goto b
}
func Fn13800(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, r, g, b, s, h, t, c, u, v, d, e, i, j, k int32
	var l, f, n, w, x, y, z, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	if p == 0 {
		goto d
	}
	o = 1
e:
	return o
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2500))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r != 0 {
		goto f
	}
	g = 5
g:
	b = q + g
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if s&2 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	if h == 0 {
		d = b + 1351
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	c = 0
	u = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, t, 15, c, c, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	d = b + 1351
c:
	e = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+996))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2680))
	if uint32(j) <= uint32(e) {
		goto h
	}
	k = j
i:
	l = d * k
	if uint32(l) < uint32(i) {
		goto j
	}
	f = l
k:
	n = Fn15905(m, f, 8980751, 261)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1000)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+992)) = n
	o = e
	goto e
f:
	g = 13
	goto g
b:
	d = b + 327
	goto c
a:
	return 0
h:
	k = e
	goto i
j:
	f = i
	goto k
l:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8980751, 267, 8609601)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn13798(m, l0, -1, 524303)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
}
func Fn13838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32, l23 int32, l24 int32, l25 int32, l26 int32, l27 int32, l28 int32, l29 int32, l30 int32, l31 int32) int32 {
	a := m.M
	var d, i, b, e, j, f, k, l, n, g, o, h, p, q, c int32
	d = Fn13809(m, l0, l1, l2, l3, l4, l5, l15, l16, l18, l21, l22, l23, l26, l27, l28, l29, l31)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 1 {
		c = d
		goto b
	}
	switch l2 - 769 {
	case 0, 1, 2:
		goto d
	case 3:
		goto e
	default:
	}
	if l2 != 65536 {
		goto f
	}
	b = 23326760
c:
	e = *(*int32)(unsafe.Add(a, uint32(l31)))
	*(*int32)(unsafe.Add(a, uint32(e)+2684)) = b
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	f = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, l5, l9, l10, l11, l12, l13, l14, l15, l16, l17, l18, l19)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 1 {
		c = 1
		goto b
	}
	h = f
g:
	p = *(*int32)(unsafe.Add(a, uint32(l31)))
	Fn13810(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l31))) = 0
	c = h
b:
	return c
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8980751, 1381, 8596099)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 20, 786691, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = -2
	goto g
d:
	b = 23326444
	goto c
e:
	b = 23326588
	goto c
}
func Fn13901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, e, b, j, k, l, f, n, c, d, o, p, q, r, s, t int32
	var u, v, w, x, h, y, i int32
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+924)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2212))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+2208))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if j == g {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if k != 0 {
		return 2
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	switch l {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if b != 0 {
		c = b
		d = e
		goto b
	}
	return 2
b:
	o = Fn15949(m, l1, 16, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	q = Fn15938(m, l1, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	s = Fn15952(m, l1, c, d, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	u = Fn15939(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto g
	}
c:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8976935, 599, 8643208)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 80, 786691, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2296))
	if b == 0 {
		goto h
	}
	if f == 0 {
		c = b
		d = e
		goto b
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2300))
	c = f
	d = n
	goto b
f:
	if b != 0 {
		c = b
		d = e
		goto b
	}
	return 2
h:
	if f != 0 {
		goto i
	}
	return 2
g:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+924)) = i
	return i
a:
	return 0
}
func Fn14055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, j, b, e, k, l, n, f, o, p, q, r, s, t, u, g int32
	var v, h, w, x, i, y, z, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	e = Fn17094(m, l2, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	p = Fn15936(m, l1, e, b+12, 3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto e
	}
f:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8988631, 991, 8485227)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	Fn13998(m, l0, 80, 786691, g, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = d
c:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8988631, 985, 8485227)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 80, 524295, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = d
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(h)+116))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+40)))
	if x&8 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i < 772 {
		goto b
	}
	if i == 65536 {
		goto b
	}
	y = Fn13852(m, l0, l1, 4096, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	c = 0
	goto c
e:
	r = Fn17094(m, l2, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == e {
		goto g
	}
	goto f
b:
	c = 1
	goto c
	goto b
}
func Fn14571(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, i, w, j, x, k, y, b, g, l, n, o, d, p, q int32
	var z, r, s, t, h, u, v, A, e int32
	c = l0
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f == 0 {
		goto a
	}
	if f == 34 {
		goto d
	}
	j = base.I32_extend8_s(f)
	if uint32(j) <= 127 {
		goto e
	}
	k = 0
f:
	if k != 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y == 0 {
		goto a
	}
	b = c
h:
	g = Fn28022(m, b)
	a = m.M
	if g <= 0 {
		e = 0
		goto b
	}
	l = b + g
	n = l - 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if o != 34 {
		goto i
	}
	u = l
	v = n
j:
	if u-2 == b {
		e = 0
		goto b
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(A)
k:
	e = b
b:
	return e
a:
	return 0
d:
	i = c + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if w != 0 {
		b = i
		goto h
	}
	goto a
e:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[158]))))
	k = base.B2i32(8&x != 0)
	goto f
g:
	c = c + 1
	goto c
i:
	d = b + g - 2
	p = o
l:
	q = base.I32_extend8_s(p)
	if uint32(q) <= 127 {
		goto m
	}
	r = 0
n:
	if r == 0 {
		goto k
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(s)
	if uint32(d) < uint32(b) {
		e = s
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = d - 1
	if t != 34 {
		d = h
		p = t
		goto l
	}
	u = h + 2
	v = h + 1
	goto j
m:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[158]))))
	r = base.B2i32(8&z != 0)
	goto n
}
func Fn14624(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, c, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, e, x, y, z, d, A, f int32
	b = l0 + 4
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn16144(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c <= 204 {
		goto d
	}
	if c == 205 {
		goto e
	}
	if c == 786 {
		goto f
	}
	if c != 1059 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	return j + 8
c:
	return f
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x == 4 {
		goto g
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8988330, 301, 8460309)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 46, 152, d, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = d
	goto c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	return w + 4
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	return u + 4
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	return s + 8
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	return q + 4
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	return o + 8
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	return l + 4
a:
	return 0
d:
	switch c - 21 {
	case 0:
		f = b
		goto c
	case 1:
		goto k
	case 2:
		goto j
	default:
		goto b
	case 4:
		goto i
	case 5:
		goto h
	}
g:
	return e + 4
}
func Fn14728(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, j, f, k, l, n, c, g, o, p, q, r, h, s int32
	var t, u, v, w, x, y, z, A, B, i, C int32
	if l0 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d - e
	if d <= e {
		goto f
	}
b:
	return
e:
	return
g:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8988570, 64, 8851407)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 37, 107, i, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if j&4 != 0 {
		c = b
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		c = b
		goto c
	}
	k = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = n
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if g == 0 {
		goto d
	}
	o = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8988570, 70, 8851407)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 37, 102, h, h)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16515(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15908(m, v, 8988570, 75)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15908(m, x, 8988570, 76)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15908(m, l0, 8988570, 78)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, f, g, h, i, j, k, l, n, o, p, q, r, b, s, t int32
	var u, e, v, w, x, y, z, A, B, C, D, c, E int32
	d = 0
	if 1 < uint32(l3) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(i == 0) == 0 {
		goto f
	}
b:
	j = Fn14889(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return j
f:
	if l2 == 0 {
		goto c
	}
	if l3 != 0 {
		goto c
	}
	l = Fn14888(m, l0, l1, l2, 0, l6)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
c:
	if l2 != 0 {
		goto d
	}
	if l3 != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	q = Fn14888(m, l0, l1, o, p, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
d:
	b = Fn14857(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	w = Fn14888(m, l0, b, l2, 0, l6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = d
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l5)))
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	A = Fn14888(m, l0, l1, y, z, l6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = d
		goto e
	}
	C = Fn14876(m, l0, l1, b, l1, l6)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = base.B2i32(C != 0)
e:
	Fn14854(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return c
g:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8982648, 902, 8702744)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 16, 524304, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
}
func Fn14848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, q, r, i, s, j, e, t, d, u, k, l, n int32
	var v, w, o, x, p, y, z, c int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == b {
		c = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		c = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if h == 0 {
		goto d
	}
	j = 0
	e = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		c = b
		goto b
	}
	d = Fn15905(m, e, 8974425, 997)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		c = b
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if n == 0 {
		goto e
	}
	p = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
c:
	Fn15908(m, d, 8974425, 1001)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
b:
	return c
d:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8974425, 922, 8488167)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 16, 786689, i, i)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	c = p
	goto b
e:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8974425, 922, 8488167)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 16, 786689, o, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, n, o, p, q, e, r, s, f, g, t int32
	var u, h, v, w, c, x int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto c
	}
	b = Fn15906(m, 56, 8983686, 74)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	c = 0
b:
	x = m.G0
	m.G0 = x + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	if l1 != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	n = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = Fn15876(m, 8, b, b+36)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto i
	}
	r = m.T0[e].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto j
	}
	f = 786693
	g = 104
k:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8983686, g, 8459253)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 16, f, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
l:
	Fn14824(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	d = Fn15919(m, l1, 8983686, 86)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	if d == 0 {
		goto l
	}
	goto g
h:
	f = 524303
	g = 98
	goto k
i:
	c = b
	goto b
j:
	c = b
	goto b
}
func Fn14876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, l, n, e, o, p, c, f, g, q, h, i, r, j, s int32
	var t, u, v, k, w, x, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != p {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != s {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b == t {
		goto c
	}
a:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	Fn15027(m, 8988868, 975, 8937713)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	k = 0
	Fn15028(m, 16, 101, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn15027(m, 8988868, 970, 8937713)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 0
	Fn15028(m, 16, 786689, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
b:
	return 0
c:
	x = m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	return x
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != f {
		goto f
	}
	g = 0
g:
	if g != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != q {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if c != h {
		goto h
	}
	i = 0
i:
	if i != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b != r {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if j == 0 {
		goto c
	}
	if j != c {
		goto a
	}
	goto c
f:
	g = f
	goto g
h:
	i = h
	goto i
}
func Fn14969(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, c, n, d, o, p, e, q, f, r, s, t, g int32
	var u, v, w, h, x int32
	var y, z, A, i int64
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto b
	}
	b = Fn15906(m, 32, 8988405, 334)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	h = 0
e:
	x = m.G0
	m.G0 = x + 32
	return h
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	i = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	c = base.I32_wrap_i64(i)
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n + 1
	d = Fn14982(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+108))
	e = p
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8988405, 347, 8625407)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 60, 786691, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14980(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15908(m, b, 8988405, 355)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
f:
	e = 0
	goto g
h:
	h = b
	goto e
}
func Fn14999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, z, f, g, A, b, h, R, i, S, B, C, T, D, j int32
	var k, l, E, F, c, n, U, o, V, G, H, W, I, p, q, r int32
	var J, K, d, s, X, t, Y, L, N, Z, O, u, v, w, P, Q int32
	var aa, e int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x != y {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 0 {
		goto c
	}
	A = 0
d:
	if A == 0 {
		goto e
	}
	b = f
	h = g
f:
	R = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	i = Fn15868(m, R)
	a = m.M
	S = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	B = Fn15868(m, S)
	a = m.M
	if i != B {
		D = B
		goto g
	}
	C = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if T != 0 {
		b = b + C
		h = h + C
		goto f
	}
	D = i
g:
	j = i - D
h:
	if j != 0 {
		e = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l != 0 {
		goto i
	}
	E = 0
j:
	if E == 0 {
		goto k
	}
	c = k
	n = l
l:
	U = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	o = Fn15868(m, U)
	a = m.M
	V = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	G = Fn15868(m, V)
	a = m.M
	if o != G {
		I = G
		goto m
	}
	H = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W != 0 {
		c = c + H
		n = n + H
		goto l
	}
	I = o
m:
	p = o - I
n:
	if p != 0 {
		e = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r != 0 {
		goto o
	}
	J = 0
p:
	if J == 0 {
		goto q
	}
	d = q
	s = r
r:
	X = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	t = Fn15868(m, X)
	a = m.M
	Y = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	L = Fn15868(m, Y)
	a = m.M
	if t != L {
		O = L
		goto s
	}
	N = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z != 0 {
		d = d + N
		s = s + N
		goto r
	}
	O = t
s:
	u = t - O
t:
	if u != 0 {
		e = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w != 0 {
		goto u
	}
	P = 0
v:
	if P == 0 {
		goto w
	}
	aa = Fn28015(m, v, w)
	a = m.M
	e = aa
a:
	return e
b:
	if x < y {
		goto x
	}
	z = 1
y:
	return z
x:
	z = -1
	goto y
c:
	A = f
	goto d
e:
	if f == 0 {
		j = base.B2i32(g != 0)
		goto h
	}
	return -1
i:
	E = k
	goto j
k:
	F = 0
	if k == F {
		p = base.B2i32(l != F)
		goto n
	}
	return -1
o:
	J = q
	goto p
q:
	K = 0
	if q == K {
		u = base.B2i32(r != K)
		goto t
	}
	return -1
u:
	P = v
	goto v
w:
	if v != 0 {
		goto z
	}
	Q = base.B2i32(w != 0)
A:
	return Q
z:
	Q = -1
	goto A
}
func Fn15013(m *base.Module) {
	a := m.M
	var c, n, d, b, g, o, h, p, e, i, f, j, q, r, k, s int32
	var t, l int32
	c = Fn15014(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	return
a:
	return
b:
	d = -64
d:
	b = d + c
	g = b + 384
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if o&1 != 0 {
		goto e
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b+256))) = e
	*(*int32)(unsafe.Add(a, uint32(b+320))) = e
	i = e
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
g:
	*(*int32)(unsafe.Add(a, uint32(b+512))) = -1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b+192))) = f
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = f
	*(*int32)(unsafe.Add(a, uint32(b+128))) = f
	j = b + 448
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn15908(m, q, 8745591, 109)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	k = b + 576
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn15908(m, s, 8745591, 111)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	l = d + 4
	if l != 0 {
		d = l
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = 0
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if h == 0 {
		goto g
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(p)
	i = 1
	goto f
}
func Fn15109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, n, f, o, p, q, c, d, r, g, s, t, u int32
	var h, v, e int32
	var i, w, x int64
	j = m.G0
	b = j - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	if l0 != 0 {
		goto e
	}
f:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8982530, 26, 8534090)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 147, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	e = -2
c:
	m.G0 = b + 80
	return e
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q == 408 {
		goto d
	}
	e = -1
	goto c
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if k&8 != 0 {
		goto g
	}
	goto f
a:
	return 0
d:
	if l1 <= 0 {
		goto b
	}
	c = b + 32
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = 8686298
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	w = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = x
	g = Fn15721(m, l0, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != -2 {
		e = g
		goto c
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8982530, 171, 8686234)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 147, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, e, h, f, p, i, q, r, s, j, d, t, u, v, w int32
	var x, k, y, b, c, z, A, g, B, l, C int32
	_ = r
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	e = 111
	h = 1268
	if l1 == 0 {
		b = h
		c = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == 0 {
		b = h
		c = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if p == 0 {
		goto e
	}
	i = 190
	q = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if q == 0 {
		goto f
	}
	r = Fn15123(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.MemoryCopy(m, l0, l1, int32(152))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if d == j {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = u + 1
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	k = m.T0[x].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = k
	if k != 0 {
		l = 1
		goto g
	}
	b = 1294
	c = i
b:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8987827, b, 8400651)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, c, g, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = g
g:
	C = m.G0
	m.G0 = C + 32
	return l
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = 1273
	c = e
	goto b
f:
	b = 1278
	c = i
	goto b
a:
	return 0
}
func Fn15186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, e, h, x, i, y, n, o, z, p, q, A, f, j, B int32
	var k, C, r, s, D, t, u, l, v, E, w, c, F, G, H, I int32
	var J, K, L, N, O int32
	var d int64
	_ = K
	g = m.G0
	b = g + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	e = l2
	h = 9134332
d:
	x = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	i = Fn15868(m, x)
	a = m.M
	y = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	n = Fn15868(m, y)
	a = m.M
	if i != n {
		p = n
		goto e
	}
	o = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if z != 0 {
		e = e + o
		h = h + o
		goto d
	}
	p = i
e:
	if i-p == 0 {
		goto f
	}
	f = l2
	j = 9129200
g:
	B = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	k = Fn15868(m, B)
	a = m.M
	C = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	r = Fn15868(m, C)
	a = m.M
	if k != r {
		t = r
		goto h
	}
	s = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if D != 0 {
		f = f + s
		j = j + s
		goto g
	}
	t = k
h:
	if k-t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u + 4
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 0
	if l == v {
		w = v
		goto i
	}
	E = Fn28022(m, l)
	a = m.M
	w = E
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 8624902
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	c = Fn15710(m, l0, l2, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	G = Fn15701(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto b
	}
	I = Fn15718(m, c, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	K = Fn15702(m, c, g+-4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	Fn15712(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.G0 = b - -64
	return O
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q + 4
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g + -12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8507953
	goto c
a:
	return 0
}
func Fn15220(m *base.Module, l0 int32) {
	a := m.M
	var w, H, c, d, e, f, x, g, I, J, y, n, ar, h, K, L int32
	var N, as, at, z, A, O, P, Q, R, S, o, p, i, T, U, B int32
	var q, au, j, V, W, X, av, aw, C, D, Y, Z, aa, ab, ac, r int32
	var s, k, ad, ae, E, t, ax, l, af, ag, ah, ay, az, F, G, ai int32
	var aj, ak, al, am, u, v, an, b, aA, aB, ao, aC, ap, aD, aq, aE int32
	w = 0
	if l0 == w {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == H {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = w
	x = w
m:
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	if g != 0 {
		goto n
	}
	I = 0
o:
	if I == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != 0 {
		goto q
	}
	n = 1
r:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y != ar {
		o = n
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K < h {
		o = n
		goto b
	}
	if y != 0 {
		goto s
	}
	L = -1
t:
	if h < K {
		goto i
	}
	if h <= 0 {
		goto u
	}
	N = h<<2 - 4
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	z = N + as
	A = at + N
	O = h + 1
v:
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(Q) < uint32(P) {
		o = n
		goto b
	}
	if uint32(P) < uint32(Q) {
		goto i
	}
	R = 4
	S = O - 1
	if 2 <= S {
		z = z - R
		A = A - R
		O = S
		goto v
	}
	p = 0
e:
	if p != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	if i != 0 {
		goto w
	}
	T = 0
x:
	if T == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != 0 {
		goto z
	}
	q = 1
A:
	au = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B != au {
		r = q
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if V < j {
		r = q
		goto c
	}
	if B != 0 {
		goto B
	}
	W = -1
C:
	if j < V {
		goto j
	}
	if j <= 0 {
		goto D
	}
	X = j<<2 - 4
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	C = X + av
	D = aw + X
	Y = j + 1
E:
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aa) < uint32(Z) {
		r = q
		goto c
	}
	if uint32(Z) < uint32(aa) {
		goto j
	}
	ab = 4
	ac = Y - 1
	if 2 <= ac {
		C = C - ab
		D = D - ab
		Y = ac
		goto E
	}
	s = 0
g:
	if s != 0 {
		goto f
	}
	if e == 0 {
		goto F
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	if k != 0 {
		goto G
	}
	ad = 0
H:
	if ad == 0 {
		goto I
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E != 0 {
		goto J
	}
	t = 1
K:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if E != ax {
		u = t
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if af < l {
		u = t
		goto d
	}
	if E != 0 {
		goto L
	}
	ag = -1
M:
	if l < af {
		goto k
	}
	if l <= 0 {
		goto N
	}
	ah = l<<2 - 4
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	F = ah + ay
	G = az + ah
	ai = l + 1
O:
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(ak) < uint32(aj) {
		u = t
		goto d
	}
	if uint32(aj) < uint32(ak) {
		goto k
	}
	al = 4
	am = ai - 1
	if 2 <= am {
		F = F - al
		G = G - al
		ai = am
		goto O
	}
	v = 0
h:
	if v != 0 {
		goto f
	}
	b = x*28 + 23447360
l:
	if b == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aA == 0 {
		goto P
	}
Q:
	if b == 0 {
		goto R
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = aC
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
	if b == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = aD
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aq
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aE + 1
a:
	return
F:
	b = f + 23447360
	goto l
V:
	b = 0
	goto l
f:
	an = f + 28
	if an != 392 {
		f = an
		x = x + 1
		goto m
	}
	goto V
n:
	I = c
	goto o
p:
	if c != 0 {
		goto W
	}
	J = base.B2i32(g != 0)
X:
	p = J
	goto e
W:
	J = -1
	goto X
q:
	n = -1
	goto r
b:
	p = o
	goto e
s:
	L = 1
	goto t
i:
	o = L
	goto b
u:
	p = 0
	goto e
w:
	T = d
	goto x
y:
	if d != 0 {
		goto Y
	}
	U = base.B2i32(i != 0)
Z:
	s = U
	goto g
Y:
	U = -1
	goto Z
z:
	q = -1
	goto A
c:
	s = r
	goto g
B:
	W = 1
	goto C
j:
	r = W
	goto c
D:
	s = 0
	goto g
G:
	ad = e
	goto H
I:
	if e != 0 {
		goto aa
	}
	ae = base.B2i32(k != 0)
ab:
	v = ae
	goto h
aa:
	ae = -1
	goto ab
J:
	t = -1
	goto K
d:
	v = u
	goto h
L:
	ag = 1
	goto M
k:
	u = ag
	goto d
N:
	v = 0
	goto h
P:
	if b == 0 {
		goto ac
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ao = aB
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao
	goto Q
ac:
	ao = 0
	goto ad
R:
	ap = 0
	goto S
T:
	aq = 0
	goto U
}
func Fn15313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, w, b, q, x, e, y, z, c, r, A, f, i, j, k, s int32
	var t, u, l, v, n, B, C, D, E, g, d, h, F, G, H, I int32
	var J, K, o int32
	p = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = Fn15906(m, 8, 8981149, 36)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	e = -1
	if q == 0 {
		o = e
		goto c
	}
	y = Fn15311(m, b+12, b+8, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y == 0 {
		goto e
	}
	r = Fn14806(m, c, b+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l3 != r {
		goto f
	}
	i = 0
	if l3 == i {
		n = i
		goto d
	}
	j = l2
	k = f
	s = l3
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t == u {
		goto h
	}
	n = t - u
d:
	if n != 0 {
		g = l3
		d = e
		h = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)+92))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = l3
	d = D
	h = f
b:
	Fn15910(m, h, g, 8981149, 214)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		o = d
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn14404(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn14404(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15908(m, c, 8981149, 47)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = d
c:
	m.G0 = b + 16
	return o
a:
	return 0
e:
	g = -1
	d = e
	h = p
	goto b
f:
	g = r
	d = e
	h = f
	goto b
h:
	l = 1
	v = s - l
	if v != 0 {
		j = j + l
		k = k + l
		s = v
		goto g
	}
	n = i
	goto d
}
func Fn15341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, q, b, r, i, s, j, d, k, l, e, t, u, v, w, x int32
	var f, n, y, z, g, o, p, A, B, C, D, E, F, c int32
	h = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != 0 {
		goto d
	}
	d = h
e:
	switch l3 {
	case 0:
		f = h
		goto c
	default:
	case 2:
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	f = x
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	n = 0
	y = Fn14335(m, l0, 9345177, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= 0 {
		c = n
		goto b
	}
	g = n
	o = f
	p = 0
g:
	A = Fn15259(m, l0, 9158318, p, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = g
		goto b
	}
	C = Fn15259(m, l0, 9298952, o, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		c = g
		goto b
	}
	E = Fn15769(m, l0, l1+8, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = base.B2i32(E != 0)
b:
	m.G0 = b + 32
	return c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto h
	}
	s = Fn14403(m, i)
	a = m.M
	j = s
i:
	d = j
	goto e
h:
	j = -1
	goto i
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if l == 0 {
		f = k
		goto c
	}
	e = 0
	t = Fn14316(m, l0, l2, 128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8411311
	v = Fn14335(m, l0, 9345199, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < v {
		g = e
		o = k
		p = l
		goto g
	}
	c = e
	goto b
a:
	return 0
}
func Fn15462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, n, i, f, j, o, k, p, c, d, l, b, g int32
	e = 0
	if l1 == e {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		g = e
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = 32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	switch c - 1034 {
	case 0:
		d = k
		goto a
	case 1:
		goto g
	default:
	}
	if c == 1087 {
		d = k
		goto a
	}
	d = 57
a:
	if uint32(o) < uint32(d) {
		g = e
		goto d
	}
	l = 32
	switch c - 1034 {
	case 0:
		b = l
		goto b
	case 1:
		goto h
	default:
	}
	if c == 1087 {
		b = l
		goto b
	}
	b = 57
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b == 0 {
		goto c
	}
	base.MemoryCopy(m, l1, j+9, b)
c:
	g = 1
d:
	return g
f:
	h = 32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	switch i - 1034 {
	case 0:
		f = h
		goto e
	case 1:
		goto i
	default:
	}
	if i == 1087 {
		f = h
		goto e
	}
	f = 57
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 56
	goto c
g:
	d = 56
	goto a
h:
	b = 56
	goto b
}
func Fn15787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, l, b, c, n, d, g, o, h, e, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, i, E, F, G, j int32
	var k, H, I int64
	f = 0
	l = m.G0
	b = l - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	c = Fn15710(m, l0, 9129200, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = b + 32
	g = 0
	if l2 == g {
		h = g
		goto c
	}
	o = Fn28022(m, l2)
	a = m.M
	h = o
c:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8624902
	e = b + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = I
	if c == 0 {
		goto b
	}
	q = Fn15699(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q <= 0 {
		goto b
	}
	s = Fn15718(m, c, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= 0 {
		goto b
	}
	u = Fn15704(m, c, b+28)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = Fn15685(m, w, l3, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 1 {
		goto d
	}
b:
	Fn15712(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15665(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8986725, 122, 8407514)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 15, 786691, i, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = f
e:
	m.G0 = b + 80
	return j
a:
	return 0
d:
	Fn15712(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = G
	goto e
}
func Fn15840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, e, q, f, r, s, t, b, u, v, c, d, w, g, h int32
	var x, i, y, j, z, k, l, n int32
	if l4 == 0 {
		goto b
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	if l2 != 0 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 1 {
		goto e
	}
	l = 0
f:
	n = base.B2i32(l != 0)
g:
	return n
b:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8984545, 92, 8651567)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 15, 786690, e, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if r == 0 {
		n = f
		goto g
	}
	goto d
e:
	b = int32(uint32(l1) >> 3)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(u) <= uint32(b) {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = x + b
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = 1
	z = int32(int64(y) | int64(j<<(uint(l1&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(z)
	k = j
j:
	l = k
	goto f
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c = b + 1
	d = Fn15907(m, v, c, 8986368, 2042)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		k = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	h = c - g
	if h != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	goto i
k:
	base.MemoryFill(m, d+g, int32(0), h)
	goto l
}
func Fn16037(m *base.Module, l0 int32) {
	a := m.M
	var i, j, k, l, b, n, c, o, p, q, r, s, t, d, g, u int32
	var e, v, w, x, y, f, z, h, A, B, C, D int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	j = i | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15908(m, k, 8986368, 295)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto d
	}
e:
	Fn16527(m, b, 10147)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto f
	}
g:
	Fn16527(m, c, 10149)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn16110(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn16110(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15908(m, B, 8986368, 305)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15908(m, l0, 8986368, 306)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto c
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10146
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10148
	goto g
h:
	d = 12
	g = 0
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = u + d
	v = *(*int32)(unsafe.Add(a, uint32(e-12)))
	Fn15908(m, v, 8986368, 282)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e-8)))
	Fn15908(m, x, 8986368, 283)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto k
	}
l:
	Fn16527(m, f, 10145)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h) < uint32(A) {
		d = d + 20
		g = h
		goto j
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 10144
	goto l
}
func Fn16091(m *base.Module, l0 int32) {
	a := m.M
	var t, b, u, c, f, k, v, l, w, d, g, n, x, o, y, e int32
	var h, p, z, q, A, r, i, j, B int32
	var C, D, E, F, G, H, s, I, J int64
	t = m.G0
	b = t - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u != 0 {
		c = b + 12
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = 0
		if f == k {
			l = k
		} else {
			v = Fn28022(m, f)
			a = m.M
			l = v
		}
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
		*(*int32)(unsafe.Add(a, uint32(c))) = 8801092
		w = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
		C = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
		D = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
		d = b + 12
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		n = 0
		if g == n {
			o = n
		} else {
			x = Fn28022(m, g)
			a = m.M
			o = x
		}
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
		*(*int32)(unsafe.Add(a, uint32(d))) = 8809565
		y = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = y
		E = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+44)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = F
		e = b + 12
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = 0
		if h == p {
			q = p
		} else {
			z = Fn28022(m, h)
			a = m.M
			q = z
		}
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = 8963685
		A = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = A
		G = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+64)) = G
		H = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = H
		r = 3
	} else {
		r = 0
	}
	i = b + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(i))) = s
	j = l0 + r*20
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = B
	I = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = J
	m.G0 = b + 32
	return
}
func Fn16095(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, c, q, b, j, k, g, l, i, r, n, o, s, d int32
	var f, h, e int64
	p = m.G0
	c = p - 128
	m.G0 = c
	if l0 != 0 {
		goto b
	}
c:
	m.G0 = c + 128
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	f = 0
	b = 0
d:
	j = b << 2
	k = j + (c - -64)
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if 16 <= g {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+j)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g + 1
	if l == 0 {
		e = f
		d = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l+g<<2)))
	if i == 0 {
		e = f
		d = b
		goto a
	}
	h = base.I64_extend_i32_s(g) | f&-16
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < r-1 {
		goto f
	}
	if l1 == 0 {
		e = h
		d = b
		goto a
	}
	m.T0[l1].(func(*base.Module, int64, int32, int32))(m, h, i, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	e = h
	d = b
a:
	if 0 <= d {
		f = e
		b = d
		goto d
	}
	goto c
e:
	e = int64(uint64(f) >> 4)
	d = b - 1
	goto a
f:
	n = b + 1
	o = n << 2
	*(*int32)(unsafe.Add(a, uint32(c+o))) = i
	*(*int32)(unsafe.Add(a, uint32(c - -64 + o))) = 0
	e = h << 4
	d = n
	goto a
g:
	return
}
func Fn16151(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, o, d, p, q, c, r, e, s, t, f, u, g int32
	var h, v, i, j, w, x int32
	if l0 != 0 {
		goto c
	}
d:
	return 0
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if k&1 == 0 {
		goto e
	}
	b = Fn14114(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q | 13
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < c {
		goto g
	}
	f = c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto k
	}
	j = Fn15919(m, i, 8988690, 46)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j == 0 {
		goto b
	}
	return b
e:
	return l0
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8988690, 29, 8625478)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 8, 524301, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
b:
	Fn14113(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = Fn15922(m, r, c, 8988690, 37)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = t
	goto h
i:
	h = Fn15919(m, g, 8988690, 43)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	if h == 0 {
		goto b
	}
	goto j
k:
	return b
}
func Fn16376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, c, j, d, k, l, e, n, o, p, q, f, r int32
	var s, t, u, v, w, x int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g-b) < uint32(l2) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
f:
	return 1
c:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8982718, 301, 8937629)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 36, 106, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8982718, 306, 8937629)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 36, 786691, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(o) <= uint32(b) {
		goto b
	}
	if b+d != l1 {
		goto b
	}
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8982718, 320, 8937629)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 36, 786691, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
b:
	s = Fn16375(m, l0, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + l2
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	goto f
g:
	return 0
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+v, l1, l2)
	goto i
}
func Fn16399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, k, d, e, l, n, o, p, f, g, q, r, h, s, t int32
	var u, i, v, w, x, c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	if l1 != 3 {
		c = -2
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 672
	c = 1
b:
	m.G0 = b + 16
	return c
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	l = Fn16429(m, d, b+8, b+4, b, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto d
	}
e:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8983749, 431, 8703664)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 4, 786691, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = e
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	c = 2
	goto b
a:
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o < 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 1 {
		goto f
	}
	f = 139
	g = 604
h:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8983749, g, 8700356)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 4, f, h, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
g:
	f = 150
	g = 596
	goto h
}
func Fn16667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, p, e, q, f, b, r, c, g, s, t, u, d, k, v, i int32
	var l, w, x, y, z, A, B, C, n, D, E, o, F, G, j int32
	_ = B
	h = 0
	p = m.G0
	e = p - 16
	m.G0 = e
	if l2 == h {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = q
e:
	b = Fn16512(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	if b != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8976351, 105, 9116064)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 34, 524303, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn16515(m, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = h
c:
	m.G0 = e + 16
	return j
d:
	f = -1
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10514
	goto g
h:
	if 0 < f {
		goto i
	}
j:
	j = b
	goto c
i:
	c = h
k:
	g = 0
	if l2 == g {
		d = g
		goto b
	}
	if c < 0 {
		d = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s <= c {
		d = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t+c<<2)))
	d = u
b:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k == 0 {
		goto l
	}
	i = k
m:
	l = Fn16138(m, i, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l == 0 {
		goto n
	}
	B = Fn16524(m, b, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = c + 1
	if f != n {
		c = n
		goto k
	}
	goto j
l:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = v
	goto m
n:
	Fn16527(m, b, 10515)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8976351, 118, 9116064)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	Fn15028(m, 34, 110, 8580673, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	goto c
}
func Fn16701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, b, h, i, t, j, u, v, f, w, x, y, g, d, k int32
	var z, A, B, l, n, C, o, D, E, F, G, p, q, H, r, I int32
	var J, c int32
	e = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	if l1 == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != 0 {
		goto d
	}
	r = 1
	I = Fn14309(m, l0, 9213763, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 1 {
		c = r
		goto a
	}
c:
	c = -1
a:
	m.G0 = b + 16
	return c
d:
	if h <= 0 {
		c = e
		goto a
	}
	i = b + 14
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[163]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>4))+uint32(_consts[163]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(v)
	f = 2
	w = Fn14309(m, l0, b+14, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 2 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y < 2 {
		c = f
		goto a
	}
	g = f
	d = 1
e:
	k = 35
	z = base.I32_div_u_s(d, k)
	if d == z*k {
		goto f
	}
	l = g
g:
	n = b + 14
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(C+d))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[163]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>4))+uint32(_consts[163]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(E)
	F = Fn14309(m, l0, b+14, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 2 {
		goto c
	}
	p = l + 2
	q = d + 1
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < H {
		g = p
		d = q
		goto e
	}
	c = p
	goto a
b:
	return 0
f:
	A = Fn14309(m, l0, 9328160, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 2 {
		goto c
	}
	l = g + 2
	goto g
}
func Fn16807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, f, l, d, n, g, o, e, h, p, i, q, r, j, s, k int32
	var c int32
	_ = n
	a = *(*int32)(unsafe.Add(b, uint32(l1)+132))
	f = a & 2
	if l2 != 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	if a&4 != 0 {
		goto b
	}
	return 0
a:
	return c
d:
	if f == 0 {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+136)))
	if l&4 == 0 {
		return 0
	}
f:
	if a&1 != 0 {
		goto g
	}
	d = 8256
	n = base.B2i32(a&d == d)
	if a&d == d {
		goto h
	}
	g = 4
i:
	if a&d == d {
		c = g
		goto a
	}
	if f != 0 {
		c = g
		goto a
	}
	if a&8 == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+144)))
	if o&7 == 0 {
		goto c
	}
	return 5
g:
	return int32(uint32(a)>>4) & 1
h:
	g = 3
	goto i
c:
	return 0
b:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+140))
	if p != 64 {
		goto j
	}
	i = Fn16913(m, l1, 126, -1)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto k
	}
	if 0 <= i {
		goto l
	}
m:
	c = 1
	goto a
e:
	e = 0
	if a&4 == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+136))
	if h == 0 {
		c = e
		goto a
	}
	if h&-193 != 0 {
		c = e
		goto a
	}
	goto b
j:
	return 0
k:
	return 0
l:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	j = Fn16950(m, r, i)
	b = m.M
	if j == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(b, uint32(j)+4))
	k = base.B2i32(0 < s)
o:
	if k == 0 {
		c = 0
		goto a
	}
	goto m
n:
	k = 0
	goto o
}
func Fn16866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var g, o, p, a, A, B, q, d, c, e, r, s, t, u, v, h int32
	var i, j, k, w, x, y, l, z, n, f int32
	g = 0
	if l1 != l3 {
		f = g
		goto a
	}
	if l1 == 0 {
		goto b
	}
	o = l0 + l1
	p = l1 + l2
	a = -1
e:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a+o))))
	if A == 64 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a+p))))
	if B == 64 {
		goto c
	}
	q = a - 1
	if l1+q != -1 {
		a = q
		goto e
	}
b:
	h = l1
f:
	i = 0
	if h == i {
		n = i
		goto d
	}
	j = l0
	k = l2
	w = h
g:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if x == y {
		goto h
	}
	n = x - y
d:
	f = base.B2i32(n == 0)
a:
	return f
i:
	if a != 0 {
		goto j
	}
k:
	v = l1 + a
	if v != 0 {
		h = v
		goto f
	}
	goto b
c:
	goto i
j:
	d = a
l:
	c = int32(*(*uint8)(unsafe.Add(b, uint32(d+o))))
	if c == 0 {
		f = g
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d+p))))
	if e != c {
		goto m
	}
n:
	u = d + 1
	if u != 0 {
		d = u
		goto l
	}
	goto k
m:
	if uint32((e-65)&255) < 26 {
		goto o
	}
	r = e
p:
	s = 255
	if uint32((c-65)&s) < 26 {
		goto q
	}
	t = c
r:
	if r&s != t {
		f = g
		goto a
	}
	goto n
o:
	r = e | 32
	goto p
q:
	t = c | 32
	goto r
h:
	l = 1
	z = w - l
	if z != 0 {
		j = j + l
		k = k + l
		w = z
		goto g
	}
	n = i
	goto d
}
func Fn16872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, x, S, y, T, j, b, U, h, z, A, V, W, k, B int32
	var q, X, Y, C, d, D, Z, aa, l, r, ab, ac, E, i, F, ad int32
	var ae, n, G, s, af, H, ag, I, J, o, ah, ai, p, K, t, aj int32
	var c, ak, u, L, N, al, O, am, v, P, w, Q, R, an, ao, e int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if g == 16 {
		e = f
		goto b
	}
	if l1 == 0 {
		goto g
	}
	if 5 <= l1 {
		goto h
	}
	u = l0
	L = l1
	N = 0
i:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	O = (al - 48) & 255
	if uint32(O) <= 54 {
		goto j
	}
	v = -1
k:
	if v < 0 {
		e = f
		goto b
	}
	P = 1
	w = base.I32_extend8_s(v) | N<<4
	Q = L - P
	if Q != 0 {
		u = u + P
		L = Q
		N = w
		goto i
	}
	R = 8
	an = w<<(uint(R)%32) | int32(uint32(w&65280)>>(uint(R)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2+g))) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ao + 2
l:
	e = 1
b:
	return e
g:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if x == -1 {
		goto m
	}
	if x != g {
		e = f
		goto b
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = S + y
	return y
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = g
	goto n
h:
	if 12 < g {
		e = f
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1))))
	if T != 0 {
		e = f
		goto b
	}
	j = l2 + g
	b = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = l0
	z = b
	A = U
o:
	V = Fn15866(m, base.I32_extend8_s(A))
	a = m.M
	if V == 0 {
		c = b
		goto a
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	k = W + z*10 - 48
	if 255 < uint32(k) {
		c = b
		goto a
	}
	B = h + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if q == 0 {
		goto c
	}
	if q == 46 {
		goto c
	}
	if k != 0 {
		h = B
		z = k
		A = q
		goto o
	}
	c = b
a:
	if c == 0 {
		e = f
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ak + 4
	goto l
p:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(k)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if X != 46 {
		c = b
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	C = 0
	d = h + 4
	D = Y
q:
	Z = Fn15866(m, base.I32_extend8_s(D))
	a = m.M
	if Z == 0 {
		c = b
		goto a
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(d-2))))
	l = aa + C*10 - 48
	if 255 < uint32(l) {
		c = b
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	if r == 0 {
		goto d
	}
	if r == 46 {
		goto d
	}
	if l != 0 {
		C = l
		d = d + 1
		D = r
		goto q
	}
	c = b
	goto a
c:
	goto p
r:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(l)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	if ab != 46 {
		c = b
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	E = 0
	i = d
	F = ac
s:
	ad = Fn15866(m, base.I32_extend8_s(F))
	a = m.M
	if ad == 0 {
		c = b
		goto a
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	n = ae + E*10 - 48
	if 255 < uint32(n) {
		c = b
		goto a
	}
	G = i + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if s == 0 {
		goto e
	}
	if s == 46 {
		goto e
	}
	if n != 0 {
		E = n
		i = G
		F = s
		goto s
	}
	c = b
	goto a
d:
	goto r
t:
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(n)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if af != 46 {
		c = b
		goto a
	}
	H = i + 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = 0
	J = ag
	o = H
u:
	ah = Fn15866(m, base.I32_extend8_s(J))
	a = m.M
	if ah == 0 {
		c = b
		goto a
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = ai + I*10 - 48
	if 255 < uint32(p) {
		c = b
		goto a
	}
	K = o + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if t == 0 {
		goto f
	}
	if t == 46 {
		goto f
	}
	if p != 0 {
		I = p
		J = t
		o = K
		goto u
	}
	c = b
	goto a
e:
	goto t
v:
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(p)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	c = base.B2i32(aj == 0)
	goto a
f:
	goto v
j:
	am = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[164])))
	v = am
	goto k
}
func Fn16883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, v, d, k, w, x, l, y, b, n, z, e, o, p, c, f int32
	var A, B, C, g, q, i, D, r, E, F, G, s, t, u, H, I int32
	var J, K, L, N, O, P, Q, R, j int32
	h = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	if l1 != 0 {
		goto e
	}
	k = h
f:
	if k == 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	e = z
i:
	if e <= 0 {
		goto b
	}
	o = 0
	if o < e {
		goto j
	}
	p = o
k:
	c = h
l:
	f = 0
	if b == f {
		g = f
		goto c
	}
	if c < 0 {
		g = f
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= c {
		g = f
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+c<<2)))
	g = C
c:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	r = i - D
	if r != 0 {
		goto m
	}
	if i == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)+16))
	F = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = Fn28009(m, E, F, i)
	a = m.M
	s = G
o:
	t = s
p:
	if t != 0 {
		goto q
	}
	if c == -1 {
		goto b
	}
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8976496, 126, 8581090)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = Fn16144(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn16136(m, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	Fn15028(m, 11, 140, 8560547, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 0
d:
	m.G0 = d + 16
	return j
e:
	k = l0
	goto f
g:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8976496, 122, 8581090)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 11, 786690, l, l)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		j = h
		goto d
	}
a:
	return 0
b:
	Q = Fn16882(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = Q
	goto d
h:
	e = -1
	goto i
j:
	p = e
	goto k
m:
	s = r
	goto o
n:
	t = 0
	goto p
q:
	u = c + 1
	if u != p {
		c = u
		goto l
	}
	goto b
	goto b
}
func Fn16886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, u, d, v, w, l, x, b, i, y, z, e, n, o, c, f int32
	var A, B, C, g, p, j, D, q, E, F, G, r, s, t, H, I int32
	var J, K, L, N, O, k int32
	h = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	if l0 == h {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	i = Fn16134(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		goto f
	}
g:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8976496, 198, 9122094)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn16136(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	Fn15028(m, 11, 140, 8560547, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
d:
	m.G0 = d + 16
	return k
e:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8976496, 194, 9122094)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 11, 786690, l, l)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = h
		goto d
	}
a:
	return 0
b:
	N = Fn16885(m, l0, l1, l2, l3, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = N
	goto d
f:
	if b == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	e = z
i:
	if e <= 0 {
		goto b
	}
	n = 0
	if n < e {
		goto j
	}
	o = n
k:
	c = h
l:
	f = 0
	if b == f {
		g = f
		goto c
	}
	if c < 0 {
		g = f
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= c {
		g = f
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+c<<2)))
	g = C
c:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	j = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = j - D
	if q != 0 {
		goto m
	}
	if j == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	F = *(*int32)(unsafe.Add(a, uint32(i)+16))
	G = Fn28009(m, E, F, j)
	a = m.M
	r = G
o:
	s = r
p:
	if s != 0 {
		goto q
	}
	if c == -1 {
		goto b
	}
	goto g
h:
	e = -1
	goto i
j:
	o = e
	goto k
m:
	r = q
	goto o
n:
	s = 0
	goto p
q:
	t = c + 1
	if t != o {
		c = t
		goto l
	}
	goto b
	goto b
}
func Fn16897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, t, k, b, d, u, v, w, e, x, y, l, z, n, o, A int32
	var p, q, f, B, C, r, s, D, h, i, E, F, j, G, g int32
	c = 0
	if l0 == c {
		goto h
	}
	if l1 == 0 {
		g = c
		goto b
	}
	if l2&4 == 0 {
		goto c
	}
	if l0 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = t
j:
	if k <= 0 {
		goto c
	}
	b = c
k:
	d = 0
	if l0 == d {
		e = d
		goto d
	}
	if b < 0 {
		e = d
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= b {
		e = d
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v+b<<2)))
	e = w
d:
	x = Fn16895(m, e, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto l
	}
	return 1
b:
	return g
e:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8980178, i, 8449509)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 11, h, j, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = j
	goto b
h:
	h = 786690
	i = 193
	goto e
c:
	if l2&8 == 0 {
		goto f
	}
	o = Fn16972(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	return base.B2i32(0 < o)
i:
	k = -1
	goto j
a:
	return 0
l:
	l = b + 1
	if l0 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = z
n:
	if l < n {
		b = l
		goto k
	}
	goto c
m:
	n = -1
	goto n
f:
	p = l2 & 1
	if p != 0 {
		goto o
	}
g:
	f = 1
	B = Fn16519(m, l0, l1, int32(uint32(l2)>>(uint(f)%32))&f-f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		g = f
		goto b
	}
	r = 524303
	s = 226
	if p == 0 {
		h = r
		i = s
		goto e
	}
	Fn17095(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = r
	i = s
	goto e
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = q + 1
	if base.B2i32(0 < q) == 0 {
		g = c
		goto b
	}
	goto g
	goto g
}
func Fn17289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, g, h, i, j, k, l, n, e, o, p, q, r, s, t, f int32
	var u, v, w, x, y, z, A, c, d, B int32
	b = 0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < b {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+788)) = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	j = i&253 | l6<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(j)
	if l3 != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
h:
	z = Fn17300(m, l0, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
b:
	d = c
c:
	B = m.G0
	m.G0 = B + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if k != l4 {
		goto i
	}
j:
	p = Fn17617(m, l0, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		c = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 1
	goto f
i:
	if !(uint32(l4-16) <= 4294967280) {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l4
		goto j
	}
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8989056, 120, 8474833)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 109, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = 0
		goto c
	}
a:
	return 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if r != l2 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = b
		goto b
	}
	goto h
k:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8989056, 131, 8474833)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 105, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	goto c
}
func Fn17371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, v, w, x, y, z, A, B, C, D, j, E, F, b, k, c int32
	var d, l, n, G, o, H, p, I, J, f, g, h, q, K, L, r int32
	var s, N, O, t, P, Q, R, S, T, U, V, u, e, W int32
	i = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < i {
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	y = x&253 | l6<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(y)
	if l3 != 0 {
		goto g
	}
h:
	if l1 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if B != l2 {
		goto i
	}
	if l6 == 0 {
		goto j
	}
k:
	b = int32(uint32(l2) >> 1)
	k = l1 + b
	c = 0
	if b == c {
		goto l
	}
	if b != 1 {
		goto m
	}
	h = c
	q = c
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k+h))))
	r = q | (K ^ L)
o:
	s = r
p:
	if s != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8978159, 60, 8610203)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 57, 149, t, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = 0
b:
	W = m.G0
	m.G0 = W + 32
	return e
f:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = u
	goto b
g:
	z = Fn17617(m, l0, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		u = i
		goto e
	}
	goto h
a:
	return 0
c:
	U = Fn17378(m, l0, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = U
	goto e
i:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8978159, 91, 8474081)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 105, j, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 0
	goto b
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto c
	}
	e = 0
	goto b
j:
	F = *(*int32)(unsafe.Add(a, _consts[165]))
	if F != 0 {
		goto d
	}
	goto k
l:
	s = 0
	goto p
m:
	d = c
	l = c
q:
	n = l1 + d
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = k + d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n+p))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	f = l | (G ^ H) | (I ^ J)
	g = d + 2
	if b&-2 != g {
		d = g
		l = f
		goto q
	}
	if b&1 == 0 {
		r = f
		goto o
	}
	h = g
	q = f
	goto n
}
func Fn17963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, c, e, o, b, p, q, r, g, s, h, t, u, v, w, x int32
	var y, i, f, z, j, A, B, k, l, d int32
	n = m.G0
	c = n - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+144))
	b = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if l3 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+148))
	g = *(*int32)(unsafe.Add(a, uint32(r)+28))
	s = *(*int32)(unsafe.Add(a, uint32(e)+152))
	h = *(*int32)(unsafe.Add(a, uint32(s)+20))
	t = Fn15934(m, l6, b, c+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	m.T0[g].(func(*base.Module, int32, int32))(m, l5, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, l1, b, w, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	i = 1
	if l3 == i {
		d = i
		goto c
	}
	f = l2 + 1
e:
	m.T0[g].(func(*base.Module, int32, int32))(m, l5, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, j, b, j, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	k = 1
	l = f + k
	if uint32(l) < uint32(l2+l3) {
		f = l
		goto e
	}
	d = k
c:
	m.G0 = c + 16
	return d
d:
	p = Fn15951(m, l6, l1, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = p
		goto c
	}
a:
	return 0
b:
	d = 0
	goto c
}
func Fn18457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, b, e, n, f, o, p, c, h, q, i, r, j, s, t, u int32
	var v, k, w, x, y, z, A, B, C, g, D, d int32
	l = m.G0
	b = l - 1040
	m.G0 = b
	e = Fn18458(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l5)))
	if h == c {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if r == 0 {
		g = c
		goto c
	}
	j = 16
	s = Fn16021(m, b+j, 1024, b+12, 0, 1, l5+j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = Fn16244(m, -1, x, b+16, y, 0, e, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15911(m, b+16, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = z
c:
	Fn14170(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = g
b:
	m.G0 = b + 1040
	return d
a:
	return 0
d:
	f = 0
	switch l3 - 6 {
	case 0:
		goto h
	default:
		d = f
		goto b
	case 10:
	}
	Fn14151(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = f
	goto b
h:
	Fn14113(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = f
	goto b
e:
	i = 0
	goto f
g:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8974017, 129, 9162156)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 159, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = c
	goto c
}
func Fn18591(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, i, j, k, l, n, b, o, p, c, q, r, d, s int32
	var t, e, u, v int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn15079(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn15565(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn15908(m, l, 8990050, 1134)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto i
	}
b:
	base.MemoryFill(m, l0, int32(0), int32(104))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 19
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 34359738371
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = f
	return
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15910(m, b, o, 8990050, 1137)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, c, q, 8990050, 1140)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, d, s, 8990050, 1143)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15910(m, e, u, 8990050, 1146)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, n, J, h, K, o, L, N, b, t, u, v, O, P, i, e int32
	var f, w, x, y, p, j, Q, g, z, A, B, R, S, q, r, C int32
	var D, E, F, G, k, l, c, d, H, T, I int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = Fn14379(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if h != 0 {
		goto h
	}
	I = 0
i:
	return I
b:
	return 0
h:
	if l2&4 == 0 {
		b = 1
		goto d
	}
	o = 0
	if s == o {
		b = o
		goto d
	}
	if n == 0 {
		b = o
		goto d
	}
	L = Fn14869(m, s, n, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	b = base.B2i32(L == 0)
d:
	if l2&3 != 0 {
		goto j
	}
	H = b
k:
	Fn14383(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	I = H
	goto i
j:
	if l2&2 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto e
	}
	if t == 0 {
		goto e
	}
	v = 1
	if b == 0 {
		goto l
	}
	O = Fn14870(m, n, u, t, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = base.B2i32(O == 0)
	d = v
a:
	H = c & d
	goto k
e:
	i = 0
	if l2&1 == i {
		c = b
		d = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		c = b
		d = i
		goto a
	}
	if e == 0 {
		c = b
		d = i
		goto a
	}
	w = 1
	if b == 0 {
		goto m
	}
	if e != 0 {
		goto n
	}
	x = 0
o:
	if x == 0 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p != 0 {
		goto q
	}
	j = 1
r:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p != Q {
		k = j
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z < g {
		k = j
		goto c
	}
	if p != 0 {
		goto s
	}
	A = -1
t:
	if g < z {
		goto g
	}
	if g <= 0 {
		goto u
	}
	B = g<<2 - 4
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	q = B + R
	r = S + B
	C = g + 1
v:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(E) < uint32(D) {
		k = j
		goto c
	}
	if uint32(D) < uint32(E) {
		goto g
	}
	F = 4
	G = C - 1
	if 2 <= G {
		q = q - F
		r = r - F
		C = G
		goto v
	}
	l = 0
f:
	c = base.B2i32(l == 0)
	d = w
	goto a
l:
	c = 0
	d = v
	goto a
m:
	c = 0
	d = w
	goto a
n:
	x = f
	goto o
p:
	if f != 0 {
		goto w
	}
	y = base.B2i32(e != 0)
x:
	l = y
	goto f
w:
	y = -1
	goto x
q:
	j = -1
	goto r
c:
	l = k
	goto f
s:
	A = 1
	goto t
g:
	k = A
	goto c
u:
	l = 0
	goto f
}
func Fn18877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, q, b, r, h, i, s, t, u, v, d, j, w, x, k, y int32
	var z, c, l, A, B, f, n, o, C, D, e, E, p int32
	g = 0
	if l1&135 == g {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = Fn14379(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	p = g
g:
	return p
e:
	return 1
a:
	return 0
f:
	if l1&4 == 0 {
		d = 1
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i&8192 != 0 {
		goto h
	}
	u = Fn14732(m, h, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = base.B2i32(u != 0)
d:
	if l1&2 == 0 {
		c = d
		goto b
	}
	if l2 == 1 {
		goto i
	}
	k = 0
	if d == k {
		c = k
		goto b
	}
	y = Fn14834(m, l0, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = base.B2i32(y != 0)
b:
	if l1&1 != 0 {
		goto j
	}
	f = c
k:
	n = 3
	if l1&n != n {
		e = f
		goto c
	}
	o = 0
	if f == o {
		e = o
		goto c
	}
	C = Fn14836(m, l0, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = base.B2i32(C != 0)
c:
	Fn14383(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = e
	goto g
h:
	s = Fn14731(m, h, int32(uint32(i)>>14)&1, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = base.B2i32(0 < s)
	goto d
i:
	j = 0
	if d == j {
		c = j
		goto b
	}
	w = Fn14833(m, l0, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = base.B2i32(w != 0)
	goto b
j:
	l = 0
	if c == l {
		e = l
		goto c
	}
	A = Fn14835(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = base.B2i32(A != 0)
	goto k
}
func Fn19169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, j, b, k, d, l, n, o, h, p, q, r, i, s, t, u int32
	var e, v, w, x, f, y, z, A, c int32
	g = 0
	j = m.G0
	b = j - 544
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = Fn15177(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if uint32(l2-513) <= 4294966786 {
		goto d
	}
	if d <= 0 {
		goto e
	}
	t = Fn17672(m, b+16, b+12, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = Fn17673(m, e, 672, l0+20, b+16, v, e, e, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	f = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = Fn17673(m, l0+32, 672, f, b+16, y, f, f, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		c = 1
		goto b
	}
c:
	c = 0
b:
	m.G0 = b + 544
	return c
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8975547, 266, 8405526)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 105, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = g
	goto b
e:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8975547, 289, 8405526)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 166, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = g
	goto b
}
func Fn19767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, f, aE, dp, d, c, aF, s, aG, e, t, g, aH, aI, aJ int32
	var aK, u, aL, aM, v, dq, aN, dr, aO, aP, w, aQ, aR, x, aS, aT int32
	var aU, y, aV, aW, z, aX, aY, A, aZ, a0, h, a1, a2, a3, B, a4 int32
	var a5, C, ds, a6, dt, a7, a8, D, a9, ba, E, bb, bc, bd, F, be int32
	var bf, G, bg, bh, H, bi, bj, i, bk, bl, bm, I, bn, bo, J, du int32
	var bp, dv, bq, br, K, bs, bt, L, bu, bv, bw, N, bx, by, O, bz int32
	var bA, P, bB, bC, j, bD, bE, bF, Q, bG, bH, R, dw, bI, dx, bJ int32
	var bK, S, bL, bM, T, bN, bO, bP, U, bQ, bR, V, bS, bT, W, bU int32
	var bV, k, bW, bX, bY, X, bZ, b0, Y, dy, b1, dz, b2, b3, Z, b4 int32
	var b5, aa, b6, b7, b8, ab, b9, ca, ac, cb, cc, ad, cd, ce, l, cf int32
	var cg, ch, ae, ci, cj, af, dA, ck, dB, cl, cm, ag, cn, co, ah, cp int32
	var cq, cr, ai, cs, ct, aj, cu, cv, ak, cw, cx, n, cy, cz, cA, al int32
	var cB, cC, am, dC, cD, dD, cE, cF, an, cG, cH, ao, cI, cJ, cK, ap int32
	var cL, cM, aq, cN, cO, ar, cP, cQ, o, cR, cS, cT, as, cU, cV, at int32
	var dE, cW, dF, cX, cY, au, cZ, c0, av, c1, c2, c3, aw, c4, c5, ax int32
	var c6, c7, ay, c8, c9, p, da, db, dc, az, dd, de, df, dG, dH, dg int32
	var dh, aA, di, dj, dk, dl, dm, aB, aC, dn, q, aD, do int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(r) <= uint32(l3) {
		b = l0 + 128
		f = 0
		for {
			aE = f + l1
			dp = m.G0
			d = 16
			c = dp - d
			m.G0 = c
			aF = f + l2
			s = *(*int32)(unsafe.Add(a, uint32(aF)))
			aG = -16711936
			e = 8
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((s^base.I32_rotr(s, d))&aG)>>(uint(e)%32)) ^ base.I32_rotr(s, e)
			t = *(*int32)(unsafe.Add(a, uint32(aF)+4))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((t^base.I32_rotr(t, d))&aG)>>(uint(e)%32)) ^ base.I32_rotr(t, e)
			g = c + e
			aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
			aI = *(*int32)(unsafe.Add(a, uint32(b)))
			aJ = *(*int32)(unsafe.Add(a, uint32(g)))
			aK = int32(uint32(aJ) >> (uint(d) % 32))
			u = aI * aK
			if u != 0 {
				aL = 16
				aM = u&65535 - int32(uint32(u)>>(uint(aL)%32))
				v = aM - int32(uint32(aM)>>(uint(aL)%32))
			} else {
				v = 1 - (aK + aI)
			}
			dq = *(*int32)(unsafe.Add(a, uint32(b)+8))
			aN = dq + int32(uint32(aH)>>(uint(d)%32))
			dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
			aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
			aP = aH & 65535
			w = aO * aP
			if w != 0 {
				aQ = 16
				aR = w&65535 - int32(uint32(w)>>(uint(aQ)%32))
				x = aR - int32(uint32(aR)>>(uint(aQ)%32))
			} else {
				x = 1 - (aO + aP)
			}
			aS = dr + aJ
			aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
			aU = (v ^ aN) & 65535
			y = aT * aU
			if y != 0 {
				aV = 16
				aW = y&65535 - int32(uint32(y)>>(uint(aV)%32))
				z = aW - int32(uint32(aW)>>(uint(aV)%32))
			} else {
				z = 1 - (aT + aU)
			}
			aX = (x ^ aS + z) & 65535
			aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
			A = aX * aY
			if A != 0 {
				aZ = 16
				a0 = A&65535 - int32(uint32(A)>>(uint(aZ)%32))
				h = a0 - int32(uint32(a0)>>(uint(aZ)%32))
			} else {
				h = 1 - (aX + aY)
			}
			a1 = h + z
			a2 = (h ^ v) & 65535
			a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
			B = a2 * a3
			if B != 0 {
				a4 = 16
				a5 = B&65535 - int32(uint32(B)>>(uint(a4)%32))
				C = a5 - int32(uint32(a5)>>(uint(a4)%32))
			} else {
				C = 1 - (a2 + a3)
			}
			ds = *(*int32)(unsafe.Add(a, uint32(b)+32))
			a6 = ds + (a1 ^ aS)
			dt = *(*int32)(unsafe.Add(a, uint32(b)+28))
			a7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
			a8 = (a1 ^ x) & 65535
			D = a7 * a8
			if D != 0 {
				a9 = 16
				ba = D&65535 - int32(uint32(D)>>(uint(a9)%32))
				E = ba - int32(uint32(ba)>>(uint(a9)%32))
			} else {
				E = 1 - (a7 + a8)
			}
			bb = h ^ aN + dt
			bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
			bd = (C ^ a6) & 65535
			F = bc * bd
			if F != 0 {
				be = 16
				bf = F&65535 - int32(uint32(F)>>(uint(be)%32))
				G = bf - int32(uint32(bf)>>(uint(be)%32))
			} else {
				G = 1 - (bc + bd)
			}
			bg = (E ^ bb + G) & 65535
			bh = *(*int32)(unsafe.Add(a, uint32(b)+44))
			H = bg * bh
			if H != 0 {
				bi = 16
				bj = H&65535 - int32(uint32(H)>>(uint(bi)%32))
				i = bj - int32(uint32(bj)>>(uint(bi)%32))
			} else {
				i = 1 - (bg + bh)
			}
			bk = i + G
			bl = (i ^ C) & 65535
			bm = *(*int32)(unsafe.Add(a, uint32(b)+48))
			I = bl * bm
			if I != 0 {
				bn = 16
				bo = I&65535 - int32(uint32(I)>>(uint(bn)%32))
				J = bo - int32(uint32(bo)>>(uint(bn)%32))
			} else {
				J = 1 - (bl + bm)
			}
			du = *(*int32)(unsafe.Add(a, uint32(b)+56))
			bp = du + (bk ^ bb)
			dv = *(*int32)(unsafe.Add(a, uint32(b)+52))
			bq = *(*int32)(unsafe.Add(a, uint32(b)+60))
			br = (bk ^ E) & 65535
			K = bq * br
			if K != 0 {
				bs = 16
				bt = K&65535 - int32(uint32(K)>>(uint(bs)%32))
				L = bt - int32(uint32(bt)>>(uint(bs)%32))
			} else {
				L = 1 - (bq + br)
			}
			bu = i ^ a6 + dv
			bv = *(*int32)(unsafe.Add(a, uint32(b)+64))
			bw = (J ^ bp) & 65535
			N = bv * bw
			if N != 0 {
				bx = 16
				by = N&65535 - int32(uint32(N)>>(uint(bx)%32))
				O = by - int32(uint32(by)>>(uint(bx)%32))
			} else {
				O = 1 - (bv + bw)
			}
			bz = (L ^ bu + O) & 65535
			bA = *(*int32)(unsafe.Add(a, uint32(b)+68))
			P = bz * bA
			if P != 0 {
				bB = 16
				bC = P&65535 - int32(uint32(P)>>(uint(bB)%32))
				j = bC - int32(uint32(bC)>>(uint(bB)%32))
			} else {
				j = 1 - (bz + bA)
			}
			bD = j + O
			bE = (j ^ J) & 65535
			bF = *(*int32)(unsafe.Add(a, uint32(b)+72))
			Q = bE * bF
			if Q != 0 {
				bG = 16
				bH = Q&65535 - int32(uint32(Q)>>(uint(bG)%32))
				R = bH - int32(uint32(bH)>>(uint(bG)%32))
			} else {
				R = 1 - (bE + bF)
			}
			dw = *(*int32)(unsafe.Add(a, uint32(b)+80))
			bI = dw + (bD ^ bu)
			dx = *(*int32)(unsafe.Add(a, uint32(b)+76))
			bJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
			bK = (bD ^ L) & 65535
			S = bJ * bK
			if S != 0 {
				bL = 16
				bM = S&65535 - int32(uint32(S)>>(uint(bL)%32))
				T = bM - int32(uint32(bM)>>(uint(bL)%32))
			} else {
				T = 1 - (bJ + bK)
			}
			bN = j ^ bp + dx
			bO = *(*int32)(unsafe.Add(a, uint32(b)+88))
			bP = (R ^ bI) & 65535
			U = bO * bP
			if U != 0 {
				bQ = 16
				bR = U&65535 - int32(uint32(U)>>(uint(bQ)%32))
				V = bR - int32(uint32(bR)>>(uint(bQ)%32))
			} else {
				V = 1 - (bO + bP)
			}
			bS = (T ^ bN + V) & 65535
			bT = *(*int32)(unsafe.Add(a, uint32(b)+92))
			W = bS * bT
			if W != 0 {
				bU = 16
				bV = W&65535 - int32(uint32(W)>>(uint(bU)%32))
				k = bV - int32(uint32(bV)>>(uint(bU)%32))
			} else {
				k = 1 - (bS + bT)
			}
			bW = k + V
			bX = (k ^ R) & 65535
			bY = *(*int32)(unsafe.Add(a, uint32(b)+96))
			X = bX * bY
			if X != 0 {
				bZ = 16
				b0 = X&65535 - int32(uint32(X)>>(uint(bZ)%32))
				Y = b0 - int32(uint32(b0)>>(uint(bZ)%32))
			} else {
				Y = 1 - (bX + bY)
			}
			dy = *(*int32)(unsafe.Add(a, uint32(b)+104))
			b1 = dy + (bW ^ bN)
			dz = *(*int32)(unsafe.Add(a, uint32(b)+100))
			b2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
			b3 = (bW ^ T) & 65535
			Z = b2 * b3
			if Z != 0 {
				b4 = 16
				b5 = Z&65535 - int32(uint32(Z)>>(uint(b4)%32))
				aa = b5 - int32(uint32(b5)>>(uint(b4)%32))
			} else {
				aa = 1 - (b2 + b3)
			}
			b6 = k ^ bI + dz
			b7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
			b8 = (Y ^ b1) & 65535
			ab = b7 * b8
			if ab != 0 {
				b9 = 16
				ca = ab&65535 - int32(uint32(ab)>>(uint(b9)%32))
				ac = ca - int32(uint32(ca)>>(uint(b9)%32))
			} else {
				ac = 1 - (b7 + b8)
			}
			cb = (aa ^ b6 + ac) & 65535
			cc = *(*int32)(unsafe.Add(a, uint32(b)+116))
			ad = cb * cc
			if ad != 0 {
				cd = 16
				ce = ad&65535 - int32(uint32(ad)>>(uint(cd)%32))
				l = ce - int32(uint32(ce)>>(uint(cd)%32))
			} else {
				l = 1 - (cb + cc)
			}
			cf = l + ac
			cg = (l ^ Y) & 65535
			ch = *(*int32)(unsafe.Add(a, uint32(b)+120))
			ae = cg * ch
			if ae != 0 {
				ci = 16
				cj = ae&65535 - int32(uint32(ae)>>(uint(ci)%32))
				af = cj - int32(uint32(cj)>>(uint(ci)%32))
			} else {
				af = 1 - (cg + ch)
			}
			dA = *(*int32)(unsafe.Add(a, uint32(b)+128))
			ck = dA + (cf ^ b6)
			dB = *(*int32)(unsafe.Add(a, uint32(b)+124))
			cl = *(*int32)(unsafe.Add(a, uint32(b)+132))
			cm = (cf ^ aa) & 65535
			ag = cl * cm
			if ag != 0 {
				cn = 16
				co = ag&65535 - int32(uint32(ag)>>(uint(cn)%32))
				ah = co - int32(uint32(co)>>(uint(cn)%32))
			} else {
				ah = 1 - (cl + cm)
			}
			cp = l ^ b1 + dB
			cq = *(*int32)(unsafe.Add(a, uint32(b)+136))
			cr = (af ^ ck) & 65535
			ai = cq * cr
			if ai != 0 {
				cs = 16
				ct = ai&65535 - int32(uint32(ai)>>(uint(cs)%32))
				aj = ct - int32(uint32(ct)>>(uint(cs)%32))
			} else {
				aj = 1 - (cq + cr)
			}
			cu = (ah ^ cp + aj) & 65535
			cv = *(*int32)(unsafe.Add(a, uint32(b)+140))
			ak = cu * cv
			if ak != 0 {
				cw = 16
				cx = ak&65535 - int32(uint32(ak)>>(uint(cw)%32))
				n = cx - int32(uint32(cx)>>(uint(cw)%32))
			} else {
				n = 1 - (cu + cv)
			}
			cy = n + aj
			cz = (n ^ af) & 65535
			cA = *(*int32)(unsafe.Add(a, uint32(b)+144))
			al = cz * cA
			if al != 0 {
				cB = 16
				cC = al&65535 - int32(uint32(al)>>(uint(cB)%32))
				am = cC - int32(uint32(cC)>>(uint(cB)%32))
			} else {
				am = 1 - (cz + cA)
			}
			dC = *(*int32)(unsafe.Add(a, uint32(b)+152))
			cD = dC + (cy ^ cp)
			dD = *(*int32)(unsafe.Add(a, uint32(b)+148))
			cE = *(*int32)(unsafe.Add(a, uint32(b)+156))
			cF = (cy ^ ah) & 65535
			an = cE * cF
			if an != 0 {
				cG = 16
				cH = an&65535 - int32(uint32(an)>>(uint(cG)%32))
				ao = cH - int32(uint32(cH)>>(uint(cG)%32))
			} else {
				ao = 1 - (cE + cF)
			}
			cI = n ^ ck + dD
			cJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
			cK = (am ^ cD) & 65535
			ap = cJ * cK
			if ap != 0 {
				cL = 16
				cM = ap&65535 - int32(uint32(ap)>>(uint(cL)%32))
				aq = cM - int32(uint32(cM)>>(uint(cL)%32))
			} else {
				aq = 1 - (cJ + cK)
			}
			cN = (ao ^ cI + aq) & 65535
			cO = *(*int32)(unsafe.Add(a, uint32(b)+164))
			ar = cN * cO
			if ar != 0 {
				cP = 16
				cQ = ar&65535 - int32(uint32(ar)>>(uint(cP)%32))
				o = cQ - int32(uint32(cQ)>>(uint(cP)%32))
			} else {
				o = 1 - (cN + cO)
			}
			cR = o + aq
			cS = (o ^ am) & 65535
			cT = *(*int32)(unsafe.Add(a, uint32(b)+168))
			as = cS * cT
			if as != 0 {
				cU = 16
				cV = as&65535 - int32(uint32(as)>>(uint(cU)%32))
				at = cV - int32(uint32(cV)>>(uint(cU)%32))
			} else {
				at = 1 - (cS + cT)
			}
			dE = *(*int32)(unsafe.Add(a, uint32(b)+176))
			cW = dE + (cR ^ cI)
			dF = *(*int32)(unsafe.Add(a, uint32(b)+172))
			cX = *(*int32)(unsafe.Add(a, uint32(b)+180))
			cY = (cR ^ ao) & 65535
			au = cX * cY
			if au != 0 {
				cZ = 16
				c0 = au&65535 - int32(uint32(au)>>(uint(cZ)%32))
				av = c0 - int32(uint32(c0)>>(uint(cZ)%32))
			} else {
				av = 1 - (cX + cY)
			}
			c1 = o ^ cD + dF
			c2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
			c3 = (at ^ cW) & 65535
			aw = c2 * c3
			if aw != 0 {
				c4 = 16
				c5 = aw&65535 - int32(uint32(aw)>>(uint(c4)%32))
				ax = c5 - int32(uint32(c5)>>(uint(c4)%32))
			} else {
				ax = 1 - (c2 + c3)
			}
			c6 = (av ^ c1 + ax) & 65535
			c7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
			ay = c6 * c7
			if ay != 0 {
				c8 = 16
				c9 = ay&65535 - int32(uint32(ay)>>(uint(c8)%32))
				p = c9 - int32(uint32(c9)>>(uint(c8)%32))
			} else {
				p = 1 - (c6 + c7)
			}
			da = p + ax
			db = (p ^ at) & 65535
			dc = *(*int32)(unsafe.Add(a, uint32(b)+192))
			az = db * dc
			if az != 0 {
				dd = 16
				de = az&65535 - int32(uint32(az)>>(uint(dd)%32))
				df = de - int32(uint32(de)>>(uint(dd)%32))
			} else {
				df = 1 - (db + dc)
			}
			dG = *(*int32)(unsafe.Add(a, uint32(b)+200))
			dH = *(*int32)(unsafe.Add(a, uint32(b)+196))
			dg = *(*int32)(unsafe.Add(a, uint32(b)+204))
			dh = (da ^ av) & 65535
			aA = dg * dh
			if aA != 0 {
				di = 16
				dj = aA&65535 - int32(uint32(aA)>>(uint(di)%32))
				dk = dj - int32(uint32(dj)>>(uint(di)%32))
			} else {
				dk = 1 - (dh + dg)
			}
			dl = 65535
			dm = 16
			*(*int32)(unsafe.Add(a, uint32(g)+4)) = dk&dl | (dG+(p^cW))<<(uint(dm)%32)
			*(*int32)(unsafe.Add(a, uint32(g))) = (dH+(da^c1))&dl | df<<(uint(dm)%32)
			aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
			aC = 16
			dn = -16711936
			q = 8
			*(*int32)(unsafe.Add(a, uint32(aE))) = int32(uint32((aB^base.I32_rotr(aB, aC))&dn)>>(uint(q)%32)) ^ base.I32_rotr(aB, q)
			aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
			*(*int32)(unsafe.Add(a, uint32(aE)+4)) = int32(uint32((aD^base.I32_rotr(aD, aC))&dn)>>(uint(q)%32)) ^ base.I32_rotr(aD, q)
			m.G0 = c + aC
			do = f + r
			if uint32(do) <= uint32(l3-r) {
				f = do
				continue
			}
			break
			break
		}
	} else {
	}
	return 1
}
func Fn20043(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, d, x int32
	_, _ = r, t
	c = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	if c != 0 {
		goto d
	}
e:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(l0)+504)) = 0
	return
d:
	b = c
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(f) <= uint32(b) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(g) <= uint32(b) {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(i) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	if d != 0 {
		b = d
		goto f
	}
	goto e
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if k != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, _consts[166]))
	if n != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto a
h:
	Fn19923(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto a
	}
c:
	return
i:
	o = *(*int32)(unsafe.Add(a, _consts[168]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = 25704416
	s = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = s - p
	t = 25704452
	u = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = u - 1
	goto j
}
func Fn20045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_, _ = t, v
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	c = d - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(b) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(i) <= uint32(b) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(k) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
	return
b:
	return
a:
	return
c:
	p = *(*int32)(unsafe.Add(a, _consts[166]))
	if p != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if n == 0 {
		goto c
	}
	Fn19923(m, l0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	return
f:
	q = *(*int32)(unsafe.Add(a, _consts[168]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25704416
	u = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = u - r
	v = 25704452
	w = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = w - 1
	goto g
}
func Fn20108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, c, d, j, k, l, e, n, o, p, f, g, q, r, s int32
	var t, u, h, v, w, x, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if i != 1 {
		goto a
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if c&512 != 0 {
		goto e
	}
	if c&24578 != 2 {
		goto a
	}
	if c&4096 != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q <= g {
		goto a
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(g+b))) = uint8(r)
b:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	t = s | 512
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = u
g:
	v = Fn20188(m, h, l1)
	a = m.M
	return v
d:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	return 0
a:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto h
	}
	x = Fn20307(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	return x
e:
	h = b
	goto g
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 14052 {
		goto i
	}
	f = d
j:
	if f == 14053 {
		goto b
	}
	goto a
i:
	j = *(*int32)(unsafe.Add(a, _consts[168]))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e+1) <= uint32(k) {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = p
	goto j
c:
	return 0
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(n+e))) = uint8(o)
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	return 0
}
func Fn20222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var b, i, f, o, p, j, q, k, r, s, d int32
	var c, l, t, g, n, h, u, e int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if i&4 != 0 {
		goto c
	}
	c = l3 + base.I64_extend_i32_s(l2)
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	if l < c {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	d = 0
a:
	return d
c:
	return 778
d:
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if t < c {
		goto h
	}
	e = l
i:
	if l3 <= e {
		goto b
	}
	k = base.I32_wrap_i64(l3 - e)
	if k == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryFill(m, r+base.I32_wrap_i64(e), int32(0), k)
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	goto e
h:
	f = 13
	if i&2 == 0 {
		d = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < o {
		d = f
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if g < c {
		d = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = c << 1
	if n < g {
		goto j
	}
	h = g
k:
	j = Fn19932(m, p, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto l
	}
	if j == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)))
	e = u
	goto i
j:
	h = n
	goto k
l:
	return 0
m:
	return 3082
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, s+base.I32_wrap_i64(l3), l1, l2)
	goto g
}
func Fn20320(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, b, i, j, k, l, n, o, p, q, e, d, r int32
	var s, t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if f&144 == 0 {
		goto d
	}
e:
	Fn20049(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
f:
	b = Fn19943(m, c, 32)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(j) <= uint32(b) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(k) <= uint32(b) {
		e = 128
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(l) {
		goto b
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+310)))
	e = n
c:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 14098
	s = 4112
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	t = int32(uint32(e+1048544) >> 4)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(t)
	return d
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == 0 {
		goto f
	}
	goto e
a:
	return 0
g:
	return 7
b:
	o = *(*int32)(unsafe.Add(a, _consts[168]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
	goto c
}
func Fn20383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, c, h, o, d, i, p, b, q, r, s, t, u, v, j int32
	var w, k, x, e, f, y, z, A, B, C, l int32
	_ = B
	g = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	h = Fn19971(m, l0, l2, -1, 128, g, c+12, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	l = h
g:
	m.G0 = c + 16
	return l
a:
	return 0
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = Fn19972(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i != 100 {
		e = i
		goto c
	}
h:
	b = Fn19994(m, d, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch r - 67 {
	case 0:
		goto i
	default:
	case 6:
		goto j
	}
b:
	k = Fn19972(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k == 100 {
		goto h
	}
	e = k
c:
	if e != 101 {
		goto k
	}
	f = 0
l:
	if f != 0 {
		goto m
	}
d:
	B = Fn19978(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = f
	goto g
e:
	j = Fn20383(m, l0, l1, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto c
	}
	goto b
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if u != 78 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if v != 83 {
		goto b
	}
	goto e
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if s != 82 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if t == 69 {
		goto e
	}
	goto b
k:
	f = e
	goto l
m:
	y = Fn19995(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn20374(m, l1, l0, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20436(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, c, y int32
	_, _ = s, u
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto e
	}
	Fn20437(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(g) <= uint32(l0) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(h) <= uint32(l0) {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l0) < uint32(j) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0
	c = 0
b:
	y = m.G0
	m.G0 = y + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	o = *(*int32)(unsafe.Add(a, _consts[166]))
	if o != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if l == 0 {
		goto c
	}
	Fn19923(m, b, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l0
	c = 0
	goto b
g:
	p = *(*int32)(unsafe.Add(a, _consts[168]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 25704416
	t = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = t - q
	u = 25704452
	v = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = v - 1
	goto h
}
func Fn20453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, E, n, h, o, i, p, F, j, b, c, q, G, H, e int32
	var r, s, I, J, K, L, N, O, t, u, v, P, Q, R, S, d int32
	var k, f, T, w, x, y, z, U, A, V, W, X, Y, B, Z, C int32
	var aa, ab, ac, ad, D int32
	_, _ = W, ab
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = Fn20440(m, l0, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if n != 0 {
		goto f
	}
	if l <= 0 {
		goto f
	}
	h = l - 1
h:
	o = 1
	i = h + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h+g+o))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[171]))))
	if F != 0 {
		h = i
		goto h
	}
	if p == 0 {
		goto i
	}
	j = i + g
	b = 0
b:
	c = j + b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch q - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto j
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto a
	case 38:
		goto k
	default:
	}
	switch q - 194 {
	case 0:
		goto l
	default:
	case 31:
		goto m
	case 32:
		goto n
	case 33:
		goto o
	case 45:
		goto p
	}
a:
	z = b + i
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z+g))))
	if U != 0 {
		goto q
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(Y)
	B = 0
	if B < z {
		D = B
		goto r
	}
f:
	if l1 == 0 {
		goto d
	}
	if n != 0 {
		goto s
	}
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = Fn19988(m, aa, 9070346, -1, C, -1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
d:
	Fn20442(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	D = 1
r:
	return D
c:
	return 0
i:
	return 0
t:
	d = b + 2
u:
	k = j + d
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if f != 226 {
		goto v
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if T != 128 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if w&254 == 168 {
		goto w
	}
e:
	d = d + 1
	goto u
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if S != 160 {
		goto a
	}
	b = b + 2
	goto b
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if Q != 154 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if R != 128 {
		goto a
	}
	b = b + 3
	goto b
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	switch O - 128 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		goto a
	}
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if L != 128 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if N != 128 {
		goto a
	}
	b = b + 3
	goto b
p:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if J != 187 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if K != 191 {
		goto a
	}
	b = b + 3
	goto b
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	switch G - 42 {
	case 0:
		goto z
	default:
		goto a
	case 5:
		goto t
	}
j:
	b = b + 1
	goto b
z:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if H == 0 {
		goto a
	}
	e = b + 4
A:
	r = j + e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r-1))))
	if s != 47 {
		goto B
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r-2))))
	if I == 42 {
		b = e
		goto b
	}
C:
	e = e + 1
	goto A
B:
	if s == 0 {
		goto a
	}
	goto C
y:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if P != 159 {
		goto a
	}
	b = b + 3
	goto b
x:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if 0 <= base.I32_extend8_s(t) {
		goto a
	}
	u = t & 255
	if 139 <= uint32(u) {
		goto D
	}
E:
	b = b + 3
	goto b
D:
	v = u - 168
	if 7 < uint32(v) {
		goto a
	}
	if int32(1)<<(uint(v)%32)&131 == 0 {
		goto a
	}
	goto E
g:
	b = x + base.B2i32(y != 0)
	goto b
w:
	x = d + 2
	y = w
	goto g
v:
	if 13 < uint32(f) {
		goto e
	}
	if int32(1)<<(uint(f)%32)&9217 == 0 {
		goto e
	}
	x = d
	y = f
	goto g
q:
	if l1 == 0 {
		goto d
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = Fn19988(m, V, 9070346, -1, A, -1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto d
s:
	Fn20064(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn20623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, f, b, g, l, h, n, c, o, p, q, r, i, s, t, d int32
	var u, v, j, w, x, y, z, A, B, e, C int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto a
	}
	f = 1
	if uint32(f) < uint32(l1-f) {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if l != 0 {
		goto b
	}
	h = l3 * 20
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = h + n
	o = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn20131(m, g, o, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	r = 189
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(r)
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = t + h
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+20))))
	if u != 190 {
		goto b
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(d+21))))
	j = d + 36
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn20131(m, i, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	y = 189
	*(*uint16)(unsafe.Add(a, uint32(d+20))) = uint16(y)
b:
	if l1 != 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if A == 0 {
		goto d
	}
	e = 25704920
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	C = 77
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
a:
	return
c:
	return
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = B + l3*20
	goto e
}
func Fn20626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	_, _ = p, r
	b = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if l0 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(d) <= uint32(b) {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(e) <= uint32(b) {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(g) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+13)))
	w = v & 65531
	*(*uint16)(unsafe.Add(a, uint32(l1)+13)) = uint16(w)
	return c
c:
	k = *(*int32)(unsafe.Add(a, _consts[166]))
	if k != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, _consts[167]))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if i == 0 {
		goto c
	}
	Fn19923(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto a
b:
	return 0
f:
	l = *(*int32)(unsafe.Add(a, _consts[168]))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = 25704416
	q = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[169])) = q - n
	r = 25704452
	s = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = s - 1
	goto g
}
func Fn20752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, c, l, n, o, f, p, q, d, r, g, s, t, u, v int32
	var h, w, x, i, j, e int32
	k = m.G0
	b = k - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+181)))
	if l != 0 {
		e = 0
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+368))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = *(*int32)(unsafe.Add(a, uint32(o+l3<<4)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	q = *(*int32)(unsafe.Add(a, uint32(c)+364))
	d = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, n, 20, l1, l2, f, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 1 {
		goto d
	}
	if d&-3 == 0 {
		e = d
		goto b
	}
	Fn19984(m, l0, 8652067, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = d
	j = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	e = i
b:
	m.G0 = b + 48
	return e
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	g = Fn19948(m, 8562526, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l3 == 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	u = Fn19948(m, 8389947, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = u
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn19984(m, l0, 8905517, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 1
	j = 23
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t < 3 {
		h = g
		goto g
	}
	goto c
	goto c
}
func Fn20829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, n, d, b, o, p, q, r, s, t, f, u, v, w, x, y int32
	var z, A, B, C, D, g, h, c int32
	var i, E, j, k, l int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		c = l0
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	d = l0
	b = e
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if o != n {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if p != q {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if r&64 == 0 {
		goto d
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+46)))
	if s != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	f = 513
	if t&f != f {
		goto d
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	if i&E == i {
		c = d
		goto b
	}
d:
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	k = *(*int64)(unsafe.Add(a, uint32(b)))
	l = j & k
	if l != k {
		goto c
	}
	u = int32(*(*int16)(unsafe.Add(a, uint32(b)+18)))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l1)+18)))
	if v < u {
		goto c
	}
	w = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if x < w {
		goto c
	}
	y = int32(*(*int16)(unsafe.Add(a, uint32(b)+22)))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if z < y {
		goto c
	}
	return 0
b:
	return c
f:
	c = g
	goto b
a:
	g = b + 56
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h != 0 {
		d = g
		b = h
		goto e
	}
	goto f
c:
	if j != l {
		goto a
	}
	A = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l1)+20)))
	if A < B {
		goto a
	}
	C = int32(*(*int16)(unsafe.Add(a, uint32(b)+22)))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if D <= C {
		c = d
		goto b
	}
	goto a
	goto a
}
func Fn21040(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, j, k, g, l, n, o, d, h, p, q, r, s, f, t int32
	var e, u, v, w, x int32
	var y, z, i int64
	_ = q
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(c))%64)&281474976776193 == 0 {
		goto c
	}
	if c&2 == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if j != 1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = k
b:
	if 1 < d {
		goto e
	}
c:
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Fn19988(m, p, 9256116, -1, h, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn20050(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	Fn20064(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
d:
	if c&16 != 0 {
		goto g
	}
	if c&1 != 0 {
		goto c
	}
	n = Fn20054(m, b, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c&1024 == 0 {
		d = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = l + g
	goto b
a:
	return
f:
	y = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	i = y | z<<8
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if u&144 == 0 {
		w = 4
		*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(w)
		*(*int64)(unsafe.Add(a, uint32(e))) = i
		return
	}
	Fn19987(m, e, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
}
func Fn21123(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var c, f, l, y int64
	var z, A, n, R, B, S, T, U, o, V, W, C, D, b, E, X int32
	var Y, Z, g, h, p, i, aa, q, r, ab, ac, F, G, e, s, j int32
	var H, ad, I, J, ae, af, ag, K, k, L, N, t, u, O, ah, v int32
	var P, w, d, ai, aj, ak, al, am, an, ao, ap, Q, x, aq int32
	c = l2
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = z + 9
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(A) <= uint32(n) {
		goto d
	}
	if n != 0 {
		goto e
	}
	B = 64
f:
	f = base.I64_extend_i32_s(B)
g:
	if uint64(f) < uint64(base.I64_extend_i32_u(A)) {
		f = f << 1
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = Fn19928(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	o = Fn19932(m, S, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(f)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = o
	D = W
h:
	b = C + D
	if uint64(c) <= 127 {
		goto i
	}
	if uint64(c) <= 16383 {
		goto j
	}
	if uint64(c) <= 72057594037927935 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(c)
	w = base.I32_wrap_i64(c)
	d = 128
	ai = int32(uint32(w)>>8) | d
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(ai)
	aj = int32(uint32(w)>>15) | d
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aj)
	ak = int32(uint32(w)>>22) | d
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ak)
	al = base.I32_wrap_i64(int64(uint64(c)>>29)) | d
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(al)
	am = base.I32_wrap_i64(int64(uint64(c)>>36)) | d
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(am)
	an = base.I32_wrap_i64(int64(uint64(c)>>43)) | d
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(an)
	ao = base.I32_wrap_i64(int64(uint64(c)>>50)) | d
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ao)
	ap = base.I32_wrap_i64(int64(uint64(c)>>57)) | d
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ap)
	Q = 9
l:
	x = Q
c:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x + aq
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	return
d:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = R
	D = z
	goto h
e:
	B = n
	goto f
a:
	return
i:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c)
	x = 1
	goto c
j:
	E = base.I32_wrap_i64(c)
	X = E & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(X)
	Y = int32(uint32(E)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	x = 2
	goto c
k:
	Z = m.G0
	g = Z - 16
	l = c
	h = 1
	p = g + 3
	i = 0
m:
	aa = base.I32_wrap_i64(l) | 128
	*(*uint8)(unsafe.Add(a, uint32(i+(g+6)))) = uint8(aa)
	q = 1
	r = i + q
	y = int64(uint64(l) >> 7)
	if y != 0 {
		l = y
		h = h + q
		p = p + q
		i = r
		goto m
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	ac = ab & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(ac)
	F = h & 3
	G = 0
	if 4 <= uint32(h) {
		goto n
	}
	L = i
	N = G
o:
	t = b + N
	u = g + 6 + L
	O = F
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ah)
	v = 1
	P = O - v
	if P != 0 {
		t = t + v
		u = u - v
		O = P
		goto p
	}
q:
	Q = r
	goto l
n:
	e = p
	s = G
r:
	j = b + s
	H = 3
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e+H))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ad)
	I = 1
	J = 2
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e+J))))
	*(*uint8)(unsafe.Add(a, uint32(j+I))) = uint8(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+I))))
	*(*uint8)(unsafe.Add(a, uint32(j+J))) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(j+H))) = uint8(ag)
	K = 4
	k = s + K
	if h&-4 != k {
		e = e - K
		s = k
		goto r
	}
	if F == 0 {
		goto q
	}
	L = k ^ -1 + r
	N = k
	goto o
}
func Fn21392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, g, i, e, j, f, v, k, w, l, n, h, b, o, p, q int32
	var x, r, y, z, A, B, d, s, c, t int32
	var C int64
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = 0
	i = 1
e:
	e = 0
	j = l1 + 192 + g<<2
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == e {
		c = e
		goto a
	}
	if u != 0 {
		h = f
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if v&1 == 0 {
		h = f
		goto c
	}
	k = l1 + g<<4 + 224
	C = *(*int64)(unsafe.Add(a, uint32(k)))
	if C <= 0 {
		goto f
	}
	l = 1
g:
	if l == 0 {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if n == 0 {
		c = e
		goto a
	}
	h = n
c:
	b = h
h:
	o = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if p&2 != 0 {
		d = o
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&1 != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if x&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if y&1 == 0 {
		d = o
		goto d
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(q)+24))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto i
	}
	d = A
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = d
		goto a
	}
	if d == 0 {
		b = s
		goto h
	}
	c = d
a:
	t = 0
	if i&base.B2i32(c == t) != 0 {
		g = 1
		i = t
		goto e
	}
	return c
f:
	w = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = base.B2i32(0 < w)
	goto g
i:
	return 0
}
func Fn21506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, g, h, f, i, j, k, l, d, n, o, p, e, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if g != 5 {
		goto d
	}
e:
	Fn21754(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn21972(m, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn21972(m, b+20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn21615(m, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
c:
	return
d:
	if l1 == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if h&8 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if f != 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k <= 0 {
		goto b
	}
	Fn21519(m, l1, l0, 9268718, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 5
	d = b + 4
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	e = b + 20
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+2244)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	u = *(*int32)(unsafe.Add(a, _consts[172]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = 0
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i <= 0 {
		goto b
	}
	goto g
a:
	return
h:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(p)
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(s)
	goto k
}
func Fn21675(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var i, d, j, e, k, l int64
	var p, b, f, g, q, n, h, r, s, o, t, c int32
	i = 0
	p = m.G0
	b = p - 4128
	m.G0 = b
	if l2 <= i {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = i
d:
	j = l2 - d
	if j <= 4096 {
		goto e
	}
	g = 4096
f:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
g:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = uint8(n)
	h = Fn21662(m, q, b+16, g, b+4127, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h == -2 {
		goto g
	}
	e = d + base.I64_extend_i32_u(h)
	if uint32(g) <= uint32(h-1) {
		goto h
	}
	if e < l2 {
		d = e
		goto d
	}
	o = 0
	k = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if k <= 0 {
		c = o
		goto a
	}
	l = k - l2
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = l
	if 0 < l {
		c = o
		goto a
	}
	Fn21514(m, l0, 8936787, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = 18
a:
	m.G0 = b + 4128
	return c
c:
	c = 0
	goto a
e:
	g = base.I32_wrap_i64(j)
	goto f
b:
	return 0
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	Fn21514(m, l0, 8438595, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 26
	goto a
}
func Fn21855(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var Q, b, g, R, c, o, d, s, S, h, i, t, e, p, u, T int32
	var v, f, j, w, U, x, k, y, V, z, W, X, A, B, l, C int32
	var D, E, F, q, G, H, I, J, n int32
	var r, K, L, N, O, P int64
	Q = m.G0
	b = Q - 32
	m.G0 = b
	if l0&l1 == -1 {
		goto g
	}
	if l0 == -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 513
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	i = 1
i:
	if l1 != -1 {
		goto j
	}
	e = i
k:
	if b == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	p = b
	u = e
l:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if T == -1 {
		goto m
	}
	N = 2147483647
	if uint64(N) <= uint64(l2) {
		goto n
	}
	O = l2
o:
	if 0 < l2 {
		goto p
	}
	P = l2 >> 63
q:
	f = Fn12032(m, b, e, base.I32_wrap_i64(P))
	a = m.M
	if f <= 0 {
		goto r
	}
	j = b
	w = e
s:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if U == -1 {
		goto d
	}
	x = j + 6
	k = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if k&12288 == 0 {
		goto d
	}
	if k&4096 != 0 {
		goto t
	}
	y = int32(uint32(k)>>13) & 1
u:
	V = k | y
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(V)
d:
	z = w - 1
	if z != 0 {
		j = j + 8
		w = z
		goto s
	}
	l = f
e:
	if l <= 0 {
		n = l
		goto b
	}
	if l0 == -1 {
		goto v
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	E = base.B2i32(D&12289 != 0)
	if D&16896 != 0 {
		goto w
	}
	F = E
x:
	q = F
	G = 1
y:
	if l1 == -1 {
		n = q
		goto b
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b+G<<3)+6)))
	I = q | H&2
	if H&29184 != 0 {
		goto z
	}
	J = I
A:
	n = J
b:
	m.G0 = b + 32
	return n
g:
	g = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	if l2 == 0 {
		h = g
		goto c
	}
	if l2 < 0 {
		goto B
	}
	if c == 0 {
		o = g
		goto f
	}
	if l2 < 0 {
		o = g
		goto f
	}
	if l2 != 0 {
		goto C
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(c))) = L
D:
	o = c
f:
	d = 0
	s = Fn12034(m, d, d, d, d, o)
	a = m.M
	if s == d {
		h = g
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[62]))
	h = 0 - (base.B2i32(s != -1) | base.B2i32(S != 27))
c:
	m.G0 = c + 16
	n = h
	goto b
B:
	*(*int32)(unsafe.Add(a, _consts[62])) = 28
	h = -1
	goto c
C:
	r = 1000
	K = base.I64_div_u_s(l2, r)
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = (l2 - K*r) * r
	goto D
h:
	i = 0
	goto i
j:
	t = b + i<<3
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 514
	*(*int32)(unsafe.Add(a, uint32(t))) = l1
	e = i + 1
	goto k
r:
	X = *(*int32)(unsafe.Add(a, _consts[62]))
	if X != 27 {
		goto E
	}
	A = 0
F:
	if f == -1 {
		goto G
	}
	B = f
H:
	l = B
	goto e
a:
	W = Fn22204(m, l2)
	a = m.M
	l = W
	goto e
m:
	v = u - 1
	if v != 0 {
		p = p + 8
		u = v
		goto l
	}
	goto a
n:
	O = N
	goto o
p:
	P = O
	goto q
t:
	y = 3
	goto u
E:
	A = f
	goto F
G:
	B = A
	goto H
v:
	C = 0
	q = C
	G = C
	goto y
w:
	F = E | 4
	goto x
z:
	J = I | 4
	goto A
}
func Fn21968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, j, r, k, s, t, u, d, l, e, v, w, g, x int32
	var y, n, z, A, B, C, D, E, o, h, i int32
	var F, G, p, H, I, J, q int64
	f = 0
	b = l0 + 1112
	c = l0 + 1056
	Fn22200(m, c)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if j&1 != l1 {
		goto f
	}
c:
	if l1 != 0 {
		i = f
		goto d
	}
	s = Fn21905(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		i = f
		goto d
	}
	u = m.G0
	d = u - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if l == 0 {
		h = f
		goto e
	}
	e = l
g:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+28))
	g = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if y&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if n != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[174]))
	if B <= 0 {
		goto a
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	Fn21523(m, l0, 8960628, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
a:
	if g != 0 {
		h = g
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o != 0 {
		e = o
		goto g
	}
	h = 0
e:
	m.G0 = d + 16
	i = h
d:
	if l1 == 0 {
		goto j
	}
k:
	return i
f:
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	r = j&254 | l1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(r)
	if l1 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1000000
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	k = l0 + 1168
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(k))) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = J
	goto c
b:
	return 0
h:
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if z <= 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[174]))
	if 0 < A {
		goto i
	}
	goto a
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1544)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1552)) = q
	goto k
}
func Fn21969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, i, v, j, w, x, y, f, z, A, B, C, k, g int32
	var l, n, d, D, o, E, F, p, q, e, G, r, H, I, s int32
	var J, K, t, L, N, O, u int64
	h = 0
	b = l0 + 1216
	c = l0 + 1056
	Fn22200(m, c)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if i&1 != l1 {
		goto e
	}
c:
	if l1 != 0 {
		g = h
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if w&1 == 0 {
		g = h
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	y = x & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+204)) = uint8(y)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if f == 0 {
		k = 23
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = B
f:
	g = k
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if n != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l)+196))
	if q != 0 {
		goto i
	}
b:
	if l1 == 0 {
		goto j
	}
k:
	return g
e:
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	v = i&254 | l1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(v)
	if l1 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1000000
	t = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	L = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	j = l0 + 1272
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(j))) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = O
	goto c
a:
	return 0
g:
	d = n
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(D)+40))
	if o != 14583 {
		goto m
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p != 0 {
		d = p
		goto l
	}
	goto h
m:
	E = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, l0, 6, l1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	goto n
i:
	e = q
o:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(G)+40))
	if r != 14583 {
		goto p
	}
q:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s != 0 {
		e = s
		goto o
	}
	goto b
p:
	H = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l0, 6, l1, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	goto q
j:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1544)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1552)) = u
	goto k
}
func Fn22027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, x, c, j, y, o, p, z, A, d, k, q, r, s, l, f int32
	var B, t, e, C, D, E, g, F, G, u, v, w, h, H, i int32
	var n, I int64
	b = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l5))) = b
	j = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if j == b {
		d = b
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if y != 0 {
		d = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if uint32(o) < uint32(p) {
		d = b
		goto a
	}
	if uint32(p) < uint32(o) {
		d = 1
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = base.B2i32(uint32(A) <= uint32(z))
a:
	if d != 0 {
		i = 81
		goto b
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	k = -1
	if 0 <= n {
		goto e
	}
	s = 0
f:
	l = s
g:
	if uint32(l) < uint32(l3) {
		goto h
	}
	f = l3
i:
	if f == 0 {
		h = b
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = B
	e = b
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(t+(l0+20)))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2+e))))
	E = C ^ D
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(E)
	g = Fn21344(m, l4, c+11, 1, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if g != 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = 1
	v = (G + u) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	w = e + u
	if f != w {
		t = v
		e = w
		goto j
	}
	h = f
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I - base.I64_extend_i32_u(h)
	Fn22034(m, l0, l1, 8919818)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	i = 0
b:
	m.G0 = c + 16
	return i
e:
	if 4294967295 < uint64(n) {
		goto l
	}
	q = base.I32_wrap_i64(n)
	if uint32(q) < uint32(k) {
		goto m
	}
	r = k
n:
	s = r
	goto f
l:
	l = k
	goto g
m:
	r = q
	goto n
h:
	f = l
	goto i
d:
	return 0
k:
	if e == 0 {
		i = g
		goto b
	}
	if g == 81 {
		h = e
		goto c
	}
	i = g
	goto b
}
func Fn22034(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, c, k, l, n, d, e, o, f, g, p int32
	var q, h int64
	i = m.G0
	b = i - 32
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if j&8 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if c != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[175]))
	if n <= 0 {
		goto a
	}
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	e = d & 15
	if uint32(e) <= 10 {
		goto d
	}
	f = 9139163
e:
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = h
	*(*int64)(unsafe.Add(a, uint32(b+16))) = h - q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	if 0 <= base.I32_extend8_s(d) {
		goto f
	}
	g = 9357320
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	Fn21528(m, l1, 9007365, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto h
	}
a:
	m.G0 = b + 32
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k <= 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[175]))
	if 0 < l {
		goto c
	}
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[176])))
	f = o
	goto e
f:
	g = 9074722
	goto g
h:
	return
}
func Fn22046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, p, c, q, b, d, r, g, s, t, u, h, v, w, i, x int32
	var j, y, z, e, A, k, B, C, l, n, o int32
	f = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if q&1 == f {
		goto e
	}
	o = f
f:
	m.G0 = c + 16
	return o
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	if d&1 != 0 {
		goto a
	}
	if l1 == 0 {
		e = d
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if r&8 == 0 {
		e = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if g != 0 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u <= 0 {
		e = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if uint32(i) <= 7 {
		goto i
	}
	j = 9139163
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	Fn21519(m, l1, l0, 8560172, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	e = z
b:
	A = e | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(A)
	k = Fn22045(m, l0, l1, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if k == 0 {
		goto k
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == -1 {
		goto a
	}
	Fn21974(m, l+48, n)
	a = m.M
a:
	o = 0
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s <= 0 {
		e = d
		goto b
	}
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[177])))
	j = x
	goto j
c:
	return 0
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == 0 {
		goto a
	}
	goto d
	goto d
}
func Fn22274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, c, k, l, n, f, g, o, d, p, h, z, A, q, e int32
	var B, i, r, C, s, D, E, t, F, j, G, u, H, v, w int32
	var x int64
	y = m.G0
	b = y + -64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if c != 0 {
		goto d
	}
e:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+244)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = x
	q = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	e = 12
	B = base.B2i32(q&e != e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+448)) = uint8(B)
	if q&e != e {
		goto f
	}
	i = 15
g:
	r = l0 + 232
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if C&2 == 0 {
		goto h
	}
	t = Fn13355(m, r, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if t != 0 {
		j = t
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = l1
	w = 0
j:
	m.G0 = b - -64
	return w
d:
	k = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(k)%32)) ^ base.I32_rotr(c, k)
	l = 4
	if b == 0 {
		goto k
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[178])))
	if n == 0 {
		h = l
		goto c
	}
	f = 8700813
	g = l
	o = n
l:
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(o)
	d = g + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if p == 0 {
		h = d
		goto c
	}
	if uint32(d) < 63 {
		f = f + 1
		g = d
		o = p
		goto l
	}
	h = d
c:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(z)
k:
	Fn22239(m, l0, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
		goto e
	}
a:
	return 0
f:
	i = 0
	goto g
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if G == 0 {
		goto m
	}
n:
	w = j
	goto j
h:
	s = Fn13356(m, r, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if s != 0 {
		j = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = E | 2
	goto i
m:
	u = j + 7
	if uint32(u) <= 9 {
		goto o
	}
	v = 8866910
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = v
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[179])))
	v = H
	goto p
}
func Fn22532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, r, c, d, e, f, g, s, t, u, v, w, x, y, h, i int32
	var j, k, o, z, l, A, B, C, D, E, F, b, p, q int32
	if l4 <= 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if n == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			c = *(*int32)(unsafe.Add(a, uint32(r)+36))
			d = l2
			e = l3
			f = l4
			for {
				g = d << 2
				s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				t = *(*int32)(unsafe.Add(a, uint32(g+s)))
				u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u+g)))
				w = *(*int32)(unsafe.Add(a, uint32(l1)))
				x = *(*int32)(unsafe.Add(a, uint32(w+g)))
				y = *(*int32)(unsafe.Add(a, uint32(e)))
				h = v
				i = t
				j = x
				k = y
				o = n
				for {
					z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
					l = 2
					A = *(*int32)(unsafe.Add(a, uint32(c+z<<(uint(l)%32))+2048))
					B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
					C = *(*int32)(unsafe.Add(a, uint32(c+B<<(uint(l)%32))+1024))
					D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					E = *(*int32)(unsafe.Add(a, uint32(c+D<<(uint(l)%32))))
					F = int32(uint32(A+(C+E)) >> 16)
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(F)
					b = 1
					p = o - b
					if p != 0 {
						h = h + b
						i = i + b
						j = j + b
						k = k + b
						o = p
						continue
					}
					break
					break
				}
				q = 1
				if 2 <= f {
					d = d + q
					e = e + 4
					f = f - q
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, z, e, f, A, B, k, g, l, n, o, p, q, h, r, s int32
	var b, c, d, i, C, D, t, u, v, E, F, w, j, x int32
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = (y + z) & 65535
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	f = l5 - 1
	if f == 0 {
	} else {
		if f&1 != 0 {
			A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			B = *(*int32)(unsafe.Add(a, uint32(l3)+4))
			k = (A + int32(uint32(B+e)>>1)) & 65535
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = k
			g = 4
			l = k
			n = l5 - 2
			o = l2 + g
			p = l3 + g
			q = l4 + g
		} else {
			l = e
			n = f
			o = l2
			p = l3
			q = l4
		}
		if l5 == 2 {
		} else {
			h = 8
			r = l
			s = n
			b = o + h
			c = p + h
			d = q + h
			for {
				i = 4
				C = *(*int32)(unsafe.Add(a, uint32(b-i)))
				D = *(*int32)(unsafe.Add(a, uint32(c-i)))
				t = 1
				u = 65535
				v = (C + int32(uint32(D+r)>>(uint(t)%32))) & u
				*(*int32)(unsafe.Add(a, uint32(d-i))) = v
				E = *(*int32)(unsafe.Add(a, uint32(b)))
				F = *(*int32)(unsafe.Add(a, uint32(c)))
				w = (E + int32(uint32(F+v)>>(uint(t)%32))) & u
				*(*int32)(unsafe.Add(a, uint32(d))) = w
				j = 8
				x = s - 2
				if x != 0 {
					r = w
					s = x
					b = b + j
					c = c + j
					d = d + j
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, c, q, d, r, s, t, e, u, f, g, h, i, v, j int32
	var w, x, y, k, z, A, B, l, C, D, b, n, E int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto d
	}
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c < q {
		b = c
		goto a
	}
	if 24 <= uint32(l1) {
		goto e
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if d&1 == 0 {
		goto f
	}
	j = d
g:
	if j&2 == 0 {
		goto h
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4))
	b = D
a:
	n = b
i:
	E = m.G0
	m.G0 = E + 32
	return n
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	n = 0
	goto i
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+124))
	m.T0[s].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	e = 0
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e < u {
		b = e
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if f&20 == 4 {
		goto j
	}
	g = -12
k:
	h = g&f | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(h)
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < v {
		b = i
		goto a
	}
	j = h
	goto g
c:
	return 0
j:
	g = -10
	goto k
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+128))
	m.T0[x].(func(*base.Module, int32, int32))(m, l0, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	k = 0
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k < z {
		b = k
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	B = A | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(B)
	l = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < C {
		b = l
		goto a
	}
	goto b
	goto b
}
func Fn22995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, S, T, U, V, v, W, X, w, h, i, x, y, c, f, j int32
	var k, d, z, A, l, B, n, o, p, C, q, r, D, E, F, G int32
	var s, H, e, t, I, J, K, L, N, Y, Z, aa, b, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, O, an, P, ao, ap, u, aq int32
	var ar, as, Q, R, at int32
	g = 0
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < g {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U <= 0 {
		goto e
	}
	Q = g
f:
	R = Q
g:
	at = m.G0
	m.G0 = at + 32
	return R
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = 23886656
	v = *(*int32)(unsafe.Add(a, _consts[180]))
	if v == -1 {
		goto h
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	X = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	w = v
	h = 23886660
	i = 0
i:
	x = V + i*384
	y = 0
	c = w
	f = 24
	j = h
	k = y
	d = y
j:
	z = base.B2i32(31 < c) << 2
	A = *(*int32)(unsafe.Add(a, uint32(z+(x+k<<5))))
	if A == -1 {
		goto k
	}
	l = 0
	B = A
	n = z + j
l:
	o = int32(*(*int8)(unsafe.Add(a, uint32(B+(l0+100)))))
	if o == 0 {
		e = f
		t = d
		goto b
	}
	if o < l {
		goto m
	}
	p = o
n:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C != -1 {
		l = p
		B = C
		n = n + 4
		goto l
	}
	q = p
o:
	if q <= d {
		e = f
		t = d
		goto b
	}
	if c < 32 {
		goto p
	}
	r = c & 31
	D = base.B2i32(r != 5) | base.B2i32(base.I32_extend8_s(W) < base.I32_extend8_s(X))
	if D != 0 {
		goto q
	}
	E = f
r:
	if D != 0 {
		goto s
	}
	F = 5
t:
	G = F
	s = E
u:
	if G == s {
		goto v
	}
	H = d
w:
	e = s
	t = H
b:
	I = k + 1
	J = *(*int32)(unsafe.Add(a, uint32(x+I<<5)))
	if J != -1 {
		c = J
		f = e
		j = j + 32
		k = I
		d = t
		goto j
	}
	K = i + 1
	L = *(*int32)(unsafe.Add(a, uint32(K*384)+uint32(_consts[180])))
	if L != -1 {
		goto x
	}
y:
	N = e
z:
	if N == 2 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	b = m.T0[aa].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn22892(m, b, 2, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn22892(m, b, 22, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn22892(m, b, 5, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+36))
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32))(m, b, 2, af, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aj {
		u = g
		goto c
	}
	ak = Fn22890(m, b, 22, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ak
	O = Fn22890(m, b, 2, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	P = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P < ao {
		u = P
		goto c
	}
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	u = O
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.T0[ar].(func(*base.Module, int32))(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Q = u
	goto f
h:
	N = 24
	goto z
k:
	q = 0
	goto o
m:
	p = l
	goto n
p:
	G = c
	s = c
	goto u
q:
	E = r
	goto r
s:
	F = r
	goto t
v:
	H = q
	goto w
x:
	if e == 24 {
		w = L
		h = h + 384
		i = K
		goto i
	}
	goto y
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = Y
	goto g
a:
	return 0
}
func Fn23204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, d, e, p, i, f, b, j, q, r, g, k, s, l, t int32
	var n, h int32
	c = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if d < c {
		goto b
	}
	e = d >> 5
c:
	if 0 < e {
		goto d
	}
e:
	h = 1
a:
	return h
b:
	e = o
	goto c
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d&2 != 0 {
		goto f
	}
	i = p
g:
	f = i
	b = l0 + 20
	j = e
h:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch q - 32 {
	case 0, 2, 7, 12, 13, 26, 60:
		goto i
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b-8)))
	g = int32(*(*int16)(unsafe.Add(a, uint32(b-12))))
	if g < 0 {
		goto j
	}
	k = g >> 5
k:
	if k == 0 {
		h = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&2 != 0 {
		goto l
	}
	l = s
m:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if t != 46 {
		h = c
		goto a
	}
i:
	n = j - 1
	if n != 0 {
		f = f + 2
		b = b - -64
		j = n
		goto h
	}
	goto e
f:
	i = l1 + 6
	goto g
j:
	k = r
	goto k
l:
	l = b - 10
	goto m
}
func Fn23288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, u, i, v, j, k, l, w, n, o, x, p, y, q, d, e int32
	var r, f, g, z, A, B, C, b, s, t, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if c != u {
		goto a
	}
	if c <= 0 {
		h = 1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j != 0 {
		goto c
	}
	k = l1 + 4
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if n != 0 {
		goto e
	}
	o = l0 + 4
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if j != 0 {
		goto g
	}
	p = l1 + 84
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if n != 0 {
		goto i
	}
	q = l0 + 84
j:
	d = q + l
	e = p + i
	r = c
	f = i<<1 + k
	g = l<<1 + o
k:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if z != A {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if B != C {
		goto a
	}
	b = 1
	s = 2
	t = r - b
	if t != 0 {
		d = d + b
		e = e + b
		r = t
		f = f + s
		g = g + s
		goto k
	}
	h = b
b:
	return h
a:
	h = 0
	goto b
c:
	k = v
	goto d
e:
	o = w
	goto f
g:
	p = x
	goto h
i:
	q = y
	goto j
}
func Fn23358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, l, c, n, o, p, g, q, b, d, h, r, s, t, u int32
	var v, w, x int32
	var i, e, f int64
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l <= 0 {
		goto f
	}
c:
	x = m.G0
	m.G0 = x + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if base.B2i32(l1 != 23)&base.B2i32(l1 != 2) == 0 {
		goto g
	}
	Fn22905(m, l0, l1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
g:
	c = Fn22890(m, l0, 2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn22890(m, l0, 1, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 12
	e = base.I64_rem_s(base.I64_extend_i32_s(o)*i+17, int64(19))
	if e < 0 {
		goto h
	}
	f = i
i:
	if e < f {
		goto j
	}
	g = 13
k:
	q = base.I32_rem_s(l2, g)
	b = c + q
	if f <= e {
		d = b
		goto d
	}
	if l2 <= 0 {
		goto b
	}
	if 4 < c {
		goto b
	}
	if b < 5 {
		goto b
	}
	d = b + 1
d:
	h = 13
	r = base.I32_rem_s(d+h, h)
	Fn22892(m, l0, 2, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+204))
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto c
	}
a:
	return
h:
	f = -7
	goto i
j:
	g = 12
	goto k
b:
	d = b - base.B2i32(l2 < 0)&base.B2i32(b < 6)&base.B2i32(5 < c)
	goto d
}
func Fn23622(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var j, k, l, n, o, p, e, q int64
	var r, s, v, w, f, g, t, c, u, x, b, h, i, y, d, z int32
	j = 0
	r = 17
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = v + w
	g = s + f - 1
	if r <= g {
		t = r
	} else {
		t = g
	}
	if l1 != 0 {
		c = t
	} else {
		c = g
	}
	if 0 <= c {
		u = 2
		k = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
		b = c - f
		l = j
		h = c<<(uint(u)%32) - f<<(uint(u)%32)
		n = base.I64_extend_i32_u(c) + 1
		for {
			if x&1 != 0 {
				i = 0
				if b < i {
					d = i
				} else {
					if s <= b {
						d = i
					} else {
						y = int32(*(*uint8)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(k)))))
						d = y
					}
				}
			} else {
				if 15 < uint32(b) {
					d = 0
				} else {
					d = base.I32_wrap_i64(int64(uint64(k)>>(uint(base.I64_extend_i32_u(h))%64))) & 15
				}
			}
			o = base.I64_extend8_s(base.I64_extend_i32_u(d)) + l*10
			p = n - 1
			if 0 < p {
				b = b - 1
				l = o
				h = h - 4
				n = p
				continue
			}
			break
			break
		}
		e = o
	} else {
		e = j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if z&1 != 0 {
		q = 0 - e
	} else {
		q = e
	}
	return q
}
func Fn23647(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, o, d, e, B, C, D, p, f, g, E, F, G, q, r, s int32
	var j, t, u, H, v, w, k, I, x, l, h, J, K, L, y, n int32
	var i, N, O, P, Q, b, R, c, S, T, U, V, W, X, Y, Z int32
	var z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aa
	o = 16
	d = l0 + o
	e = l1 + o
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = 23905156
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	p = 28
	f = l0 + p
	g = l1 + p
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f))) = 23905156
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	q = 40
	base.MemoryCopy(m, l0+q, l1+q, int32(69))
	r = 112
	s = l0 + r
	j = l1 + r
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 1
	if uint32(t-u) <= uint32(u) {
		goto b
	}
c:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = ac
	v = 136
	w = l0 + v
	k = l1 + v
	ad = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(w))) = ad
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	x = 148
	l = l0 + x
	h = l1 + x
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	K = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	y = 160
	n = l0 + y
	i = l1 + y
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	O = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = Q
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0+184))) = 23952332
	z = 188
	b = l0 + z
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	c = l1 + z
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch S {
	case 0:
		goto a
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	goto c
f:
	return
a:
	goto f
d:
	ag = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	goto a
e:
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(c)+9))
	*(*int32)(unsafe.Add(a, uint32(b)+9)) = W
	af = *(*int64)(unsafe.Add(a, uint32(c)+1))
	*(*int64)(unsafe.Add(a, uint32(b)+1)) = af
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+17)))
	*(*uint16)(unsafe.Add(a, uint32(b)+17)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+13))
	*(*int32)(unsafe.Add(a, uint32(b)+13)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+19))
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = Z
	goto a
}
func Fn23652(m *base.Module, l0 int32) {
	a := m.M
	var e, f, d, g, h, i, b, c, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _, _, _, _, _, _, _ = n, p, r, t, v, y, E, G
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if d != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if b != 0 {
		goto f
	}
g:
	y = Fn25590(m, l0+184)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn23928(m, l0+160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn23928(m, l0+148)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn23811(m, l0+136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn23921(m, l0+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn23502(m, l0+28)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn23502(m, l0+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = m.G0
	m.G0 = I + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = Fn23650(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn24939(m, g)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto e
	}
a:
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+2388))
	if c != 0 {
		goto h
	}
b:
	n = Fn23117(m, b+268)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23912400
	p = Fn26714(m, b+200)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn26714(m, b+136)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn26714(m, b+72)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26714(m, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn24939(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, e, f, g, h, c, t, i, u int32
	var v, d, j, w, x, y, z, A, B, C, D int32
	var k int64
	_ = C
	l = m.G0
	b = l - 176
	m.G0 = b
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn23669(m, b+24, b+8, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn23670(m, b+112, b+24, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn23662(m, b+112, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn23498(m, l0, b+112)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn24939(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if 0 < e {
		goto c
	}
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if w != 0 {
		goto e
	}
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if z != 0 {
		goto g
	}
b:
	C = Fn23438(m, b+36)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 176
		return
	}
a:
	return
c:
	f = 0
	g = e
	h = f
	c = f
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	i = *(*int32)(unsafe.Add(a, uint32(t+c)))
	if i != 0 {
		goto i
	}
	d = g
j:
	j = h + 1
	if j < d {
		g = d
		h = j
		c = c + 4
		goto h
	}
	goto d
i:
	Fn24939(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d = v
	goto j
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn25474(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn25474(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23689(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, o, d, e, p, i, f, j, k, q, r, s, t, u, b int32
	var v, l, n, w, g int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == o {
		goto d
	}
e:
	b = Fn25472(m, 56)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(w+n<<2))) = b
	g = b
b:
	return g
d:
	if c == 8 {
		goto h
	}
	d = c << 1
i:
	if d <= 0 {
		g = h
		goto b
	}
	e = Fn25472(m, d<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		g = h
		goto b
	}
	if c <= 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < i {
		goto j
	}
	f = i
k:
	if f < d {
		goto l
	}
	j = d
m:
	k = j << 2
	if k == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, e, q, k)
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if r != 0 {
		goto n
	}
o:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto e
h:
	d = 32
	goto i
a:
	return 0
j:
	f = c
	goto k
l:
	j = f
	goto m
n:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25474(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
f:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 9
	goto g
}
func Fn23746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, e, f, r, s, t, c, u, v, g, h, i, d, w, j int32
	var x, y, k, l, n, z, o, A, B, C, D, E, F, G, H, I int32
	var p int64
	_, _, _, _, _ = s, x, B, E, H
	q = m.G0
	b = q - 32
	m.G0 = b
	e = 4
	f = Fn23033(m, b+e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn23033(m, l0+e, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = b + 24
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch u {
	case 0:
		i = 9357320
		goto b
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto g
	}
	w = Fn28022(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
h:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l0 + 33
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(j)
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	x = Fn25464(m, l0+24, base.I32_wrap_i64(p), base.I32_wrap_i64(int64(uint64(p)>>32)), l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+148)) = uint16(k)
	l = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = l
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l
	n = l0 + 80
	Fn26696(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = l0 + 144
	Fn26696(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn23502(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2424)))
	if D != 0 {
		goto i
	}
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+2425)))
	if G != 0 {
		goto k
	}
d:
	m.G0 = b + 32
	return l0
b:
	d = i
	goto c
e:
	i = l2 + 19
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	g = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if g != 0 {
		goto l
	}
	h = 9357320
m:
	d = h
	goto c
l:
	h = g
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto h
i:
	E = Fn26720(m, n, l3+516)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto j
k:
	H = Fn26720(m, o, l3+580)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn23881(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, f, K, r, s, L, k, l, N, n, t, b, u, v, w, d int32
	var x, j, O, P, g, h, Q, y, z, R, o, p, S, q, A, c int32
	var B, C, D, e, E, F, T, U, G, H, I, J, V, W int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if r < 0 {
		goto d
	}
	s = r >> 5
e:
	if i == s {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if k < 0 {
		goto f
	}
	l = k >> 5
g:
	if uint32(l) <= uint32(i) {
		d = 65535
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if k&2 != 0 {
		goto h
	}
	n = N
i:
	t = n + i<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if b&63488 != 55296 {
		d = b
		goto a
	}
	if b&1024 == 0 {
		goto j
	}
	if i <= 0 {
		d = b
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(t-2))))
	if w&64512 != 55296 {
		d = b
		goto a
	}
	d = b + w<<10 - 56613888
a:
	x = d
k:
	if x != 42 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+48)))
	if O == 1 {
		goto l
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if y < 0 {
		goto m
	}
	z = y >> 5
n:
	if g != z {
		goto o
	}
	G = g
	H = 2
	I = j
p:
	J = G + H
	*(*int32)(unsafe.Add(a, uint32(I)+152)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = J
	Fn23883(m, l0, l2)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(V)+156)) = W
c:
	return
d:
	s = K
	goto e
f:
	l = L
	goto g
h:
	n = f + 6
	goto i
j:
	u = i + 1
	if u == l {
		d = b
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(n+u<<1))))
	if v&64512 != 56320 {
		d = b
		goto a
	}
	x = b<<10 + v - 56613888
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65798
	return
m:
	z = Q
	goto n
o:
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if o < 0 {
		goto q
	}
	p = o >> 5
r:
	if uint32(p) <= uint32(g) {
		e = 65535
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if o&2 != 0 {
		goto s
	}
	q = S
t:
	A = q + g<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if c&63488 != 55296 {
		e = c
		goto b
	}
	if c&1024 == 0 {
		goto u
	}
	if g <= 0 {
		e = c
		goto b
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(A-2))))
	if D&64512 != 55296 {
		e = c
		goto b
	}
	e = c + D<<10 - 56613888
b:
	E = e
v:
	if uint32(E) < 65536 {
		goto w
	}
	F = 2
x:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	G = T
	H = F
	I = U
	goto p
q:
	p = R
	goto r
s:
	q = h + 6
	goto t
u:
	B = g + 1
	if B == p {
		e = c
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(q+B<<1))))
	if C&64512 != 56320 {
		e = c
		goto b
	}
	E = c<<10 + C - 56613888
	goto v
w:
	F = 1
	goto x
}
func Fn23934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, f, o, p, q, r, s, t, u, v, w, x, g, y, h int32
	var i, j, k, c, z, d, A, B, C, D, e, l, E, F, G int32
	var H float64
	_ = w
	n = m.G0
	b = n - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32))(m, f, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < r {
		goto b
	}
	Fn23638(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = Fn23620(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn25048(m, b, t, H, l2+96, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn23494(m, l2+336, l0+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g <= 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < h {
		goto e
	}
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25474(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	Fn23929(m, b, l1, l2, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
e:
	i = 0
	j = h
	k = i
	c = i
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(z+c)))
	if d != 0 {
		goto h
	}
	e = j
i:
	l = k + 1
	if l < e {
		j = e
		k = l
		c = c + 4
		goto g
	}
	goto f
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	e = D
	goto i
}
func Fn23935(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, h, c, i, j, u, k, v, w, x, y, d, l, z int32
	var A, B, n, o, e, p, q, C, f, D, E, F, G, g, r, H int32
	var I, J, K int32
	b = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < b {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23916952
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < h {
		goto d
	}
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if z != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < n {
		goto h
	}
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if H != 0 {
		goto j
	}
b:
	K = m.G0
	m.G0 = K + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = b
	i = h
	j = b
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(u+c)))
	if k != 0 {
		goto l
	}
	d = i
m:
	l = j + 1
	if l < d {
		c = c + 4
		i = d
		j = l
		goto k
	}
	goto e
l:
	v = Fn23936(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn24939(m, v)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		d = y
		goto m
	}
a:
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn25474(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
h:
	o = 0
	e = o
	p = o
	q = n
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(C+e)))
	if f != 0 {
		goto o
	}
	g = q
p:
	r = p + 1
	if r < g {
		e = e + 4
		p = r
		q = g
		goto n
	}
	goto i
o:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32))(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = G
	goto p
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25474(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23937(m *base.Module, l0 int32) {
	a := m.M
	var b, s, t, h, c, i, j, u, k, v, w, x, y, d, l, z int32
	var A, B, n, o, e, p, q, C, f, D, E, F, G, g, r, H int32
	var I, J, K, L int32
	b = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < b {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23916952
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < h {
		goto d
	}
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if z != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < n {
		goto h
	}
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if H != 0 {
		goto j
	}
b:
	Fn24939(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = m.G0
	m.G0 = L + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = b
	i = h
	j = b
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(u+c)))
	if k != 0 {
		goto l
	}
	d = i
m:
	l = j + 1
	if l < d {
		c = c + 4
		i = d
		j = l
		goto k
	}
	goto e
l:
	v = Fn23936(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn24939(m, v)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		d = y
		goto m
	}
a:
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn25474(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
h:
	o = 0
	e = o
	p = o
	q = n
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(C+e)))
	if f != 0 {
		goto o
	}
	g = q
p:
	r = p + 1
	if r < g {
		e = e + 4
		p = r
		q = g
		goto n
	}
	goto i
o:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32))(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = G
	goto p
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25474(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, e, j, f, k, l, n, d, o, p, q, r, s, h, t int32
	var g, u, v, w, x, y, z, c, A, B int32
	_ = A
	i = m.G0
	b = i - 128
	m.G0 = b
	e = Fn23241(m, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+80))
	m.T0[l].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, e, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f == o {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+144))
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, l0, b+24, b+20)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < s {
		c = d
		goto b
	}
	h = Fn25472(m, 112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	g = Fn23027(m, h, e, b+16, b+20)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = d
b:
	A = Fn23248(m, e)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 128
		return c
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	c = d
	goto b
d:
	c = g
	goto b
}
func Fn24659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, f, g, c, n, d, o, x, h, e, p, y, q, i, z, j int32
	var r, s, A, t, B, C, u, D, v, k, w, b int32
	l = 1
	if l0 == l1 {
		b = l
		goto a
	}
	if l2 <= 0 {
		b = l
		goto a
	}
	f = l2 << 6
	g = l0
	c = l1
	n = l2 + 1
b:
	d = g + f
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d-60))))
	if o&1 != 0 {
		goto c
	}
	h = 0
	e = c + f
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e-60))))
	if p&1 != 0 {
		b = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d-56)))
	q = base.I32_extend16_s(o)
	if q < 0 {
		goto d
	}
	i = q >> 5
e:
	z = *(*int32)(unsafe.Add(a, uint32(e-56)))
	j = base.I32_extend16_s(p)
	if j < 0 {
		goto f
	}
	r = j >> 5
g:
	if i != r {
		b = h
		goto a
	}
	s = d + -64
	A = *(*int32)(unsafe.Add(a, uint32(e-48)))
	if j&2 != 0 {
		goto h
	}
	t = A
i:
	B = *(*int32)(unsafe.Add(a, uint32(s)+16))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if C&2 != 0 {
		goto j
	}
	u = B
k:
	D = Fn28009(m, u, t, i<<1)
	a = m.M
	if base.B2i32(D == 0) == 0 {
		b = h
		goto a
	}
l:
	v = -64
	k = 1
	w = n - k
	if k < w {
		g = g + v
		c = c + v
		n = w
		goto b
	}
	b = k
a:
	return b
c:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+f-60))))
	if x&1 != 0 {
		goto l
	}
	return 0
d:
	i = y
	goto e
f:
	r = z
	goto g
h:
	t = e - 58
	goto i
j:
	u = d + -58
	goto k
}
func Fn24785(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, A, B, C, D, l, d, E, j, F, G, H, n, o int32
	var c, e, I, p, q, r, s, f, g, t, h, J, u, i, K, v int32
	var k, w, L, N, O, x int32
	y = m.G0
	b = y - 128
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[181]))
	if A == 2 {
		goto c
	}
	B = Fn26563(m, 25707300)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	Fn24990(m, 20, 16947)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	d = b + 12
	base.MemoryFill(m, d, l, int32(112))
	Fn26873(m, d, 9182195, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = Fn26861(m, d, 8671219, b+124, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G <= 0 {
		goto f
	}
g:
	Fn26834(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[182])) = N
	Fn26564(m, 25707300)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return 25707184
c:
	x = *(*int32)(unsafe.Add(a, _consts[182]))
	if x <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	goto b
a:
	return 0
f:
	H = 25707184
	n = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if 16 <= n {
		goto h
	}
	c = n
i:
	if c <= 0 {
		goto d
	}
	if c&1 != 0 {
		goto j
	}
	q = j
	r = H
	s = c
k:
	if c == 1 {
		goto d
	}
	f = q
	g = r
	t = s + 2
l:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(h) <= 127 {
		goto m
	}
n:
	u = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(u)
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	if uint32(i) <= 127 {
		goto p
	}
e:
	v = 0
q:
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(v)
	k = 2
	w = t - k
	if k < w {
		f = f + 4
		g = g + k
		t = w
		goto l
	}
d:
	goto g
h:
	o = 15
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	c = o
	goto i
j:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(e) <= 127 {
		goto r
	}
s:
	p = 0
t:
	*(*uint8)(unsafe.Add(a, _consts[183])) = uint8(p)
	q = j + 2
	r = 25707185
	s = c - 1
	goto k
r:
	I = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[184])))
	if int32(uint32(I)>>(uint(e)%32))&1 != 0 {
		p = e
		goto t
	}
	goto s
m:
	J = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[184])))
	if int32(uint32(J)>>(uint(h)%32))&1 != 0 {
		u = h
		goto o
	}
	goto n
p:
	K = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[184])))
	if int32(uint32(K)>>(uint(i)%32))&1 != 0 {
		v = i
		goto q
	}
	goto e
	goto e
}
func Fn24837(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, c, k, l, n, d, o, p, q, r, s, t, u, v, w int32
	var x, y, b, g, z, h, e, f, A, B, C, D, E, F, G, H int32
	_, _, _, _ = x, B, D, F
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23941384
	c = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d != 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn26438(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn26438(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	Fn24939(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn24882(m, l0+200)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = l0 + 192
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto j
	}
b:
	B = Fn26020(m, l0+120)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn26020(m, l0+52)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn25590(m, l0+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = m.G0
	m.G0 = H + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
a:
	return 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.T0[p].(func(*base.Module, int32))(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
h:
	Fn26438(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto i
j:
	e = h
k:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn24939(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		e = f
		goto k
	}
	goto b
	goto b
}
func Fn24875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, d, l, n, e, o, f, p, g, q, c, r, s int32
	var t, u, v, w, x, y, h, z int32
	_, _ = l, w
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < i {
		goto b
	}
	b = Fn25472(m, 76)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	return
d:
	Fn27072(m, h, b, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	return
c:
	w = Fn26714(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn24939(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	g = Fn25472(m, 24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	c = Fn27066(m, g, 16993, 0, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s <= 0 {
		h = c
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
		goto c
	}
a:
	return
e:
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	d = b + 4
	l = Fn26708(m, d, l3, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(e)
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e < o {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto f
	}
	h = f
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto c
}
func Fn24915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, b, k, e, l, f, n, o, g, p, h, q, r, s, t, i int32
	var u, v, w, c, x, d, y, z, A int32
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = 23941940
	Fn26561(m, 25707564)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = Fn24916(m, l0, b, l1, l2, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f < n {
		c = f
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	Fn24917(m, l0, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = Fn24916(m, l0, b, l1, l2, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h < q {
		c = h
		goto b
	}
	if g != 0 {
		c = g
		goto b
	}
	Fn24918(m, l0, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn24917(m, l0, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(t)
	i = 0
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i < u {
		c = i
		goto b
	}
	v = Fn24916(m, l0, b, l1, l2, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
b:
	x = *(*int32)(unsafe.Add(a, _consts[185]))
	Fn27846(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 23941940
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto d
	}
c:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[z].(func(*base.Module, int32))(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, X, r, s, t, u, v, Y, w, c, k, Z, x, d, l int32
	var y, aa, ab, ac, z, A, B, C, D, ad, E, e, n, ae, F, f int32
	var G, H, I, J, K, af, L, g, o, ag, N, h, p, O, ah, ai int32
	var aj, P, Q, R, S, T, ak, U, i, q, al, V, j int32
	W = m.G0
	b = W - 16
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < X {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = b + 12
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = t + 1
	v = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if v <= u {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	w = 12
	c = Y + t*w + w
	k = u
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= Z {
		goto i
	}
	x = k + 1
	if x < v {
		c = c + 12
		k = x
		goto h
	}
	d = 0
b:
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = b + 12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = I + 1
	K = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if K <= J {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	L = 12
	g = af + I*L + L
	o = J
m:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= ag {
		goto n
	}
	N = o + 1
	if N < K {
		g = g + 12
		o = N
		goto m
	}
	h = 0
c:
	if h == 0 {
		goto a
	}
	p = h
o:
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if O != 23942036 {
		goto p
	}
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Q = b + 12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = R + 1
	T = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if T <= S {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	U = 12
	i = ak + R*U + U
	q = S
s:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= al {
		goto t
	}
	V = q + 1
	if V < T {
		i = i + 12
		q = V
		goto s
	}
	j = 0
d:
	if j != 0 {
		p = j
		goto o
	}
a:
	m.G0 = b + 16
	return
g:
	d = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	d = c
	goto b
j:
	l = d
u:
	y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if y != 23942036 {
		goto v
	}
w:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	A = b + 12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = B + 1
	D = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if D <= C {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	E = 12
	e = ad + B*E + E
	n = C
y:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= ae {
		goto z
	}
	F = n + 1
	if F < D {
		e = e + 12
		n = F
		goto y
	}
	f = 0
e:
	if f != 0 {
		l = f
		goto u
	}
	goto k
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn24919(m, y, aa, 0, l0+56, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ac {
		goto a
	}
	goto w
f:
	return
x:
	f = 0
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	f = e
	goto e
l:
	h = 0
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(H))) = o
	h = g
	goto c
p:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Fn24919(m, O, 0, ah, l0+56, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aj {
		goto a
	}
	goto q
r:
	j = 0
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	j = i
	goto d
}
func Fn25032(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, g, o, c, p, q, r, h, s, t, u, d, v, e int32
	var i, w, j, f, b, x int32
	_ = t
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if n <= 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if e < 0 {
		goto d
	}
	i = e >> 5
e:
	if uint32(i) <= uint32(d) {
		b = 65535
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if e&2 != 0 {
		goto f
	}
	j = w
g:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+j))))
	if f&64512 != 56320 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = d + 1
	b = f
a:
	x = m.G0
	m.G0 = x + 32
	return b & 65535
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	o = *(*int32)(unsafe.Add(a, uint32(g)+44))
	c = m.T0[o].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto h
	}
	if c&-1024 == 56320 {
		goto i
	}
	if c < 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	s = *(*int32)(unsafe.Add(a, uint32(h)+48))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = c
		goto a
	}
h:
	return 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if q != 2 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = r + 1
	b = c
	goto a
d:
	i = v
	goto e
f:
	j = l0 + 406
	goto g
}
func Fn25328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, e, j, c, k, f, l, n, o, p, q, d, r, g, h int32
	var s, t, u, v, w, x, y, z, A, B int32
	_, _, _, _ = s, u, x, z
	i = m.G0
	b = i - 144
	m.G0 = b
	e = Fn25472(m, 220)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
d:
	m.G0 = b + 144
	return e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 23948604
	c = b + 80
	k = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	f = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if f == 0 {
		goto e
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if n != 0 {
		goto f
	}
	p = 72
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
b:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	d = Fn25360(m, e, l0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+144)) = uint16(g)
	h = 24309316
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = 23948492
	s = Fn26720(m, d+76, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26720(m, d+140, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = 0
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+212)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(d)+204)) = 17179869200
	x = Fn26714(m, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26714(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	goto d
e:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	goto b
f:
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
}
func Fn25329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, k, c, l, f, n, o, p, q, r, d, s, g, h int32
	var t, u, v, w, i, x, y, z, A, B int32
	_, _, _, _ = t, v, x, z
	j = m.G0
	b = j - 144
	m.G0 = b
	e = Fn25472(m, 220)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
d:
	m.G0 = b + 144
	return e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 23948610
	c = b + 80
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	f = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if f == 0 {
		goto e
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	if o != 0 {
		goto f
	}
	q = 72
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
b:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	d = Fn25360(m, e, l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+144)) = uint16(g)
	h = 24309316
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = 23948492
	t = Fn26720(m, d+76, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26720(m, d+140, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = i
	*(*uint8)(unsafe.Add(a, uint32(d)+212)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+204)) = 17179869200
	x = Fn26714(m, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26714(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	goto d
e:
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	goto b
f:
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
}
func Fn25362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, i, e, k, f, l, n, o, p, b, d, g, q, r, s int32
	var t, h, u, v, w, x int32
	_ = n
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23949696
	i = 4
	e = Fn26707(m, l0+i, l1+i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(f)
	n = Fn26695(m, e, c+14, f, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if b < 0 {
		goto d
	}
	d = b >> 5
e:
	g = d - 1
	if g != 0 {
		goto c
	}
	if b&1 == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&1 != 0 {
		goto f
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if h != 0 {
		goto g
	}
h:
	m.G0 = c + 16
	return l0
b:
	return 0
c:
	if d == 0 {
		goto a
	}
	if d <= 1024 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	t = b | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(t)
	goto a
d:
	d = p
	goto e
f:
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(r)
	goto a
i:
	s = b&31 | g<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(s)
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w
	goto h
}
func Fn25555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, n, b, o, p, q, g, r, s, t, u, d, i, h, j, k int32
	var l, v, w, e, x, y, z, f int32
	var A int64
	c = 0
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c < o {
		f = c
		goto a
	}
	if 0 <= l3 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	f = c
a:
	m.G0 = b + 80
	return f
d:
	if l0 == 0 {
		goto h
	}
	g = l0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	r = Fn28022(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	A = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn26499(m, b+20, b, b+76)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < t {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = Fn25554(m, 8673510, l1, 23951884, 0, l, l, l2, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = v
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if x == 0 {
		f = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn25474(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	f = e
	goto a
f:
	if l2 != 0 {
		goto d
	}
	if l3 == 0 {
		goto d
	}
	goto g
h:
	p = Fn25585(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto i
	}
b:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = c
	goto e
k:
	d = 0
	if l4 == d {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < i {
		goto c
	}
	if d < l3 {
		goto l
	}
	if l3 == d {
		goto m
	}
	j = 15
n:
	k = j
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
c:
	e = d
	goto e
l:
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+h))) = uint16(h)
	if i == -124 {
		k = h
		goto o
	}
	goto c
m:
	j = -124
	goto n
}
func Fn25556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, n, b, o, p, q, g, r, s, t, u, d, i, h, j, k int32
	var l, v, w, e, x, y, z, f int32
	var A int64
	c = 0
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c < o {
		f = c
		goto a
	}
	if 0 <= l3 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	f = c
a:
	m.G0 = b + 80
	return f
d:
	if l0 == 0 {
		goto h
	}
	g = l0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	r = Fn28022(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	A = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn26500(m, b+20, b, b+76)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < t {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = Fn25554(m, 8765516, l1, 23951894, 0, l, l, l2, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	e = v
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if x == 0 {
		f = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn25474(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	f = e
	goto a
f:
	if l2 != 0 {
		goto d
	}
	if l3 == 0 {
		goto d
	}
	goto g
h:
	p = Fn25585(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto i
	}
b:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = c
	goto e
k:
	d = 0
	if l4 == d {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < i {
		goto c
	}
	if d < l3 {
		goto l
	}
	if l3 == d {
		goto m
	}
	j = 15
n:
	k = j
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
c:
	e = d
	goto e
l:
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+h))) = uint16(h)
	if i == -124 {
		k = h
		goto o
	}
	goto c
m:
	j = -124
	goto n
}
func Fn25587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, r, f, s, g, c, t, h, d, u, i, e, v int32
	var j, k, l, n, o, p, q int64
	b = Fn25472(m, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return
	}
	if b == 0 {
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		return
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	g = l0 + 1
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = int64(uint64(k) >> 32)
	c = base.I32_wrap_i64(l)
	if l == j {
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, g, base.I32_wrap_i64(k), c)
		}
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(t)
	h = l0 + 13
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	o = int64(uint64(n) >> 32)
	d = base.I32_wrap_i64(o)
	if o == 0 {
	} else {
		if d == 0 {
		} else {
			base.MemoryCopy(m, h, base.I32_wrap_i64(n), d)
		}
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(u)
	i = l0 + 19
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	q = int64(uint64(p) >> 32)
	e = base.I32_wrap_i64(q)
	if q == 0 {
	} else {
		if e == 0 {
		} else {
			base.MemoryCopy(m, i, base.I32_wrap_i64(p), e)
		}
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(i+e))) = uint8(v)
	return
}
func Fn25703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, w, x, y, z, A, e, B, l, C, n, o, h, p, q int32
	var D, i, r, s, E, t, F, u, G, f, j, g, k, H, I, J int32
	var v, K, L, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1&-1024 == 55296 {
		g = 1
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+32))
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l1) <= 65535 {
		goto d
	}
	if uint32(l1) <= 1114111 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = G - 1
b:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(w+f<<1))))
	if uint32(j) < 64512 {
		g = j
		goto c
	}
	c = int32(uint32(j) >> 1)
a:
	return c & 255
c:
	k = 0
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	if uint32(g) < uint32(H) {
		c = k
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(I) <= uint32(g) {
		c = k
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+36))
	v = J + g&65534
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if K&128 == 0 {
		c = k
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v-2))))
	c = L
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x+int32(uint32(l1)>>5)&134217726))))
	f = y + l1&63
	goto b
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z <= l1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	if B != 0 {
		goto g
	}
	l = 2040
h:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(e+l1>>14<<1+l))))
	n = int32(*(*int16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>8)&62+C<<1))))
	o = n & 65535
	h = int32(uint32(l1) >> 4)
	p = h & 31
	if 0 <= n {
		goto i
	}
	i = 1
	r = 2
	s = e + o&32767<<(uint(i)%32) + h&24<<(uint(i)%32) + int32(uint32(p)>>(uint(r)%32))&6
	E = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	t = h & 7 << (uint(i) % 32)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s+t)+2)))
	u = E<<(uint(t+r)%32)&196608 | F
j:
	f = u + l1&15
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = A - 2
	goto b
g:
	l = 128
	goto h
i:
	q = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e+p<<(uint(q)%32)+o<<(uint(q)%32)))))
	u = D
	goto j
}
func Fn25722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, g, b, w, x, y, z, A, e, B, j, C, k, l, h, n int32
	var o, D, i, p, q, E, r, F, s, G, f, H, c, t, I, u int32
	var J, K, d int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1&-1024 != 55296 {
		b = *(*int32)(unsafe.Add(a, uint32(g)+32))
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(l1) <= 65535 {
			x = *(*int32)(unsafe.Add(a, uint32(b)))
			y = int32(*(*uint16)(unsafe.Add(a, uint32(x+int32(uint32(l1)>>5)&134217726))))
			f = y + l1&63
		} else {
			if uint32(l1) <= 1114111 {
				z = *(*int32)(unsafe.Add(a, uint32(b)+16))
				if z <= l1 {
					A = *(*int32)(unsafe.Add(a, uint32(b)+12))
					f = A - 2
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(b)))
					B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
					if B != 0 {
						j = 128
					} else {
						j = 2040
					}
					C = int32(*(*uint16)(unsafe.Add(a, uint32(e+l1>>14<<1+j))))
					k = int32(*(*int16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>8)&62+C<<1))))
					l = k & 65535
					h = int32(uint32(l1) >> 4)
					n = h & 31
					if 0 <= k {
						o = 1
						D = int32(*(*uint16)(unsafe.Add(a, uint32(e+n<<(uint(o)%32)+l<<(uint(o)%32)))))
						s = D
					} else {
						i = 1
						p = 2
						q = e + l&32767<<(uint(i)%32) + h&24<<(uint(i)%32) + int32(uint32(n)>>(uint(p)%32))&6
						E = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
						r = h & 7 << (uint(i) % 32)
						F = int32(*(*uint16)(unsafe.Add(a, uint32(q+r)+2)))
						s = E<<(uint(r+p)%32)&196608 | F
					}
					f = s + l1&15
				}
			} else {
				G = *(*int32)(unsafe.Add(a, uint32(b)+12))
				f = G - 1
			}
		}
		H = int32(*(*uint16)(unsafe.Add(a, uint32(w+f<<1))))
		c = H
	} else {
		c = 1
	}
	t = 0
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if uint32(I) <= uint32(c&65535) {
		d = t
	} else {
		if c&1 == 0 {
			d = t
		} else {
			u = 1
			if v == 0 {
				d = u
			} else {
				if c&65535 == 1 {
					d = u
				} else {
					J = *(*int32)(unsafe.Add(a, uint32(g)+36))
					K = int32(*(*uint16)(unsafe.Add(a, uint32(J+c&65534))))
					d = base.B2i32(uint32(K) < 512)
				}
			}
		}
	}
	return d
}
func Fn25781(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, b, c, d, g, h, i, j, a int32
	f = 0
	b = -1
	if l0 < f {
		a = b
		goto a
	}
	if uint32(l0) < 76 {
		c = f
		d = 3
		goto b
	}
	if uint32(l0) < 4096 {
		a = b
		goto a
	}
	if uint32(l0) < 4123 {
		goto c
	}
	if uint32(l0) < 8192 {
		a = b
		goto a
	}
	if l0 == 8192 {
		goto d
	}
	if uint32(l0) < 12288 {
		a = b
		goto a
	}
	if l0 == 12288 {
		goto e
	}
	if uint32(l0) < 16384 {
		a = b
		goto a
	}
	if uint32(l0) < 16398 {
		goto f
	}
	if l0&2147483646 != 28672 {
		a = b
		goto a
	}
	c = -28672
	d = 251
b:
	g = *(*int32)(unsafe.Add(e, uint32((l0+c)<<3+d<<2)+uint32(_consts[186])))
	if g == 0 {
		a = b
		goto a
	}
	h = *(*int32)(unsafe.Add(e, uint32(g<<2)+uint32(_consts[187])))
	i = Fn25779(m, h, l1)
	e = m.M
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	a = i
a:
	return a
c:
	c = -4096
	d = 157
	goto b
d:
	c = -8192
	d = 213
	goto b
e:
	c = -12288
	d = 217
	goto b
f:
	c = -16384
	d = 221
	goto b
g:
	return 0
}
func Fn25921(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, s, t, u, v, w, j, x, d, y, b, e, z, A, B int32
	var f, C, D, E, F, k, G, H, l, n, I, c, g, h, J, K int32
	var L, i, N, O, P, o, p, Q, R int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto e
	}
	if l1 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch s - 3 {
	case 0, 3:
		goto a
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn25921(m, l0, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn25921(m, l0, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 8 {
		goto f
	}
	l = j
g:
	if l&-2 != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if I == 0 {
		goto a
	}
	c = 0
	g = n
h:
	h = 0
	if c < h {
		i = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if J <= c {
		i = h
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K+c<<2)))
	i = L
c:
	N = *(*int32)(unsafe.Add(a, uint32(i)+116))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	Fn25922(m, l0, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	o = c + 1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(o) < uint32(Q) {
		c = o
		g = p
		goto h
	}
a:
	R = m.G0
	m.G0 = R + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(x)+112))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == 0 {
		goto a
	}
	b = 0
i:
	e = 0
	if b < e {
		f = e
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z <= b {
		f = e
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A+b<<2)))
	f = B
d:
	C = *(*int32)(unsafe.Add(a, uint32(f)+116))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+108))
	Fn25922(m, l0, C, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	k = b + 1
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(k) < uint32(G) {
		b = k
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = H
	goto g
}
func Fn26026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, c, h, p, q, r, d, s, e, i, f, b, j, k, t, u int32
	var v, l, n, g int32
	_, _ = p, t
	o = m.G0
	c = o - 16
	m.G0 = c
	if l4 <= 0 {
		goto a
	}
	h = l4 << 2
	if h == 0 {
		goto a
	}
	base.MemoryFill(m, l3, int32(255), h)
a:
	if l2 == 0 {
		goto d
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	d = Fn26698(m, l0, l2+(r^-1), 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if l2 < 2 {
		goto c
	}
	e = 1
e:
	i = 1
	f = e + i
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1+e<<(uint(i)%32)))))
	if 257 <= uint32(b) {
		goto f
	}
	if b < l4 {
		goto g
	}
h:
	g = f
i:
	if g < l2 {
		e = g
		goto e
	}
c:
	m.G0 = c + 16
	return
d:
	p = Fn26698(m, l0, -1, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto c
	}
b:
	return
f:
	j = l1 + f<<1
	k = b - 256
	t = Fn26695(m, d, j, 0, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	g = k + f
	goto i
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if l < 0 {
		goto j
	}
	n = l >> 5
k:
	*(*int32)(unsafe.Add(a, uint32(l3+b<<2))) = n
	goto h
j:
	n = v
	goto k
}
func Fn26113(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, g, h, i, b, j, c int32
	d = 1
	if base.B2i32(uint32(l0-97) < 4294967270)&base.B2i32(uint32(l0-65) <= 37) != 0 {
		c = d
	} else {
		if base.B2i32(uint32(l0-65345) < 4294967270)&base.B2i32(uint32(l0-65313) <= 37) != 0 {
			c = d
		} else {
			if uint32(l0) <= 55295 {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[33]))))
				b = l0&31 + f<<2
			} else {
				if uint32(l0) <= 65535 {
					if uint32(l0) < 56320 {
						e = 640
					} else {
						e = 0
					}
					g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[33]))))
					b = l0&31 + g<<2
				} else {
					if 1114111 < uint32(l0) {
						b = 4756
					} else {
						h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[32]))))
						i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+h<<1)+uint32(_consts[33]))))
						b = l0&31 + i<<2
					}
				}
			}
			j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[33]))))
			c = base.B2i32(j&31 == 9)
		}
	}
	return c
}
func Fn26147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, h, b, v, i, c, j, k, w, d, e, l, n, x, o, f int32
	var p, q, r, y, s, g, t int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if h&2 != 0 {
		b = l0 + 14
	} else {
		b = u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = base.I32_extend16_s(h)
	if i < 0 {
		c = v
	} else {
		c = i >> 5
	}
	j = l2 + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	w = *(*int32)(unsafe.Add(a, uint32(k+l1<<3)))
	d = l1
	e = l3
	l = w
	for {
		n = j + l
		if uint32(n) < uint32(c) {
			x = int32(*(*uint16)(unsafe.Add(a, uint32(b+n<<1))))
			o = x
		} else {
			o = 65535
		}
		f = k + 8 + d<<3
		p = d
		for {
			q = *(*int32)(unsafe.Add(a, uint32(f)))
			r = q + j
			if uint32(r) < uint32(c) {
				y = int32(*(*uint16)(unsafe.Add(a, uint32(b+r<<1))))
				s = y
			} else {
				s = 65535
			}
			g = p + 1
			if o&65535 == s&65535 {
				f = f + 8
				p = g
				continue
			}
			break
			break
		}
		t = 1
		if t < e {
			d = g
			e = e - t
			l = q
			continue
		}
		break
		break
	}
	return g
}
func Fn26207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, h, i, e, j, k, l, f, n, g, o, p, q, r int32
	var s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= 1 {
		goto c
	}
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+58)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+54)) = g
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	if o != 107 {
		goto a
	}
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+63)))
	if p == 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r != 1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+52)) = 1
a:
	return
c:
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	if l1 != 1 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	if k != 107 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = 0
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(n)
	return
f:
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+58)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+54)) = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	if h != 107 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = 0
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(j)
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1126769691
	q = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(q)
	goto e
}
func Fn26341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, e, j, k, l, c, d, n, b, o, p, q, r, f, g int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, j, e, 160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = e
	d = 2304
d:
	n = *(*int32)(unsafe.Add(a, uint32(c*12)+uint32(_consts[188])))
	b = 0
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))))
	if n&o|base.B2i32(c == 6)&base.B2i32(b == 49) != 0 {
		goto f
	}
b:
	f = b + 1
	if f != 128 {
		b = f
		goto e
	}
	g = c + 1
	if g != 9 {
		c = g
		d = d + 128
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[t].(func(*base.Module, int32, int32))(m, s, 2404)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[w].(func(*base.Module, int32, int32))(m, v, 2405)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[z].(func(*base.Module, int32, int32))(m, y, 8204)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[C].(func(*base.Module, int32, int32))(m, B, 8205)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = m.G0
	m.G0 = E + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[q].(func(*base.Module, int32, int32))(m, p, b+d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, u, d, h, l, v, e, i, j, k, n, f, w, o, g, x int32
	var p, q, r, s, t, a int32
	c = 0
	if l0 == c {
		a = c
		goto a
	}
	if l1 < -1 {
		a = c
		goto a
	}
	if l2 == 0 {
		a = c
		goto a
	}
	if l3 < -1 {
		a = c
		goto a
	}
	if l1 < 0 {
		goto c
	}
	d = l1
d:
	if l3 < 0 {
		goto e
	}
	e = l3
f:
	if d < e {
		goto g
	}
	i = e
h:
	if 0 < i {
		goto i
	}
j:
	a = d - e
a:
	return a
c:
	u = Fn28022(m, l0)
	b = m.M
	d = u
	goto d
e:
	h = 0
k:
	l = h + 2
	v = int32(*(*uint16)(unsafe.Add(b, uint32(l2+h))))
	if v != 0 {
		h = l
		goto k
	}
	e = (l - 2) >> 1
	goto f
g:
	i = d
	goto h
i:
	j = l0
	k = l2
	n = i + 1
l:
	f = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	if 0 <= f {
		goto m
	}
n:
	o = -1
o:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(k))))
	if uint32(g) <= 127 {
		goto p
	}
b:
	p = -2
q:
	q = o - p
	if q != 0 {
		a = q
		goto a
	}
	r = 1
	s = 2
	t = n - r
	if s <= t {
		j = j + r
		k = k + s
		n = t
		goto l
	}
	goto j
m:
	w = *(*int32)(unsafe.Add(b, uint32(int32(uint32(f)>>3)&536870908)+uint32(_consts[184])))
	if int32(uint32(w)>>(uint(f)%32))&1 != 0 {
		o = f
		goto o
	}
	goto n
p:
	x = *(*int32)(unsafe.Add(b, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[184])))
	if int32(uint32(x)>>(uint(g)%32))&1 != 0 {
		p = g
		goto q
	}
	goto b
	goto b
}
func Fn26481(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, g, A, B, C, h, D, o, p, i, q, d, e, j, k, b int32
	var r, s, t, E, u, l, c, v, F, G, w, x, H, y, n, f int32
	z = m.G0
	g = z - 16
	m.G0 = g
	if l2 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < A {
		goto b
	}
	if l0 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 == B<<1|base.B2i32(C != 0) {
		goto b
	}
	if l1&-7 != 1 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
b:
	m.G0 = g + 16
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	if 4 <= uint32(l1) {
		goto i
	}
	o = h
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	if l1&1 == 0 {
		goto k
	}
	p = h - 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(i+p))))
	if q < 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	goto b
f:
	h = int32(uint32(l1) >> 1)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h <= D {
		goto h
	}
	goto g
i:
	o = -1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	goto b
l:
	d = g + 12
	e = q & 255
	if e&192 != 128 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j <= 0 {
		goto a
	}
	k = j - 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(i+k))))
	if uint32((b+62)&255) <= 50 {
		goto o
	}
	if k <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(b) {
		goto a
	}
	u = e & 63
	l = j - 2
	c = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	if uint32((c+32)&255) <= 20 {
		goto p
	}
	if l <= 0 {
		goto a
	}
	if -65 < base.I32_extend8_s(c) {
		goto a
	}
	w = j - 3
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+w))))
	if 4 < uint32((x+16)&255) {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[190]))))
	y = x & 7
	if int32(uint32(H)>>(uint(y)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	n = c<<12&258048 | y<<18 | (b<<6&4032 | u)
d:
	f = n
c:
	if 65535 < f {
		goto n
	}
	goto m
q:
	n = 65533
	goto d
a:
	goto q
o:
	if uint32(b) <= 223 {
		goto r
	}
	if uint32(b) <= 239 {
		goto s
	}
	s = b & 7
	t = int32(uint32(e)>>4)&11 + 24330649
t:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if int32(uint32(E)>>(uint(s)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	f = 65533
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	f = e&63 | b<<6 - 12288
	goto c
s:
	r = 5
	s = int32(uint32(e)>>(uint(r)%32)) & r
	t = b&15 + 9211293
	goto t
p:
	if uint32(c) <= 239 {
		goto u
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4))+uint32(_consts[190]))))
	if int32(uint32(G)>>(uint(c&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	f = 65533
	goto c
u:
	v = c & 15
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[191]))))
	if int32(uint32(F)>>(uint(int32(uint32(b)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	n = b<<6&4032 | v<<12 | u
	goto d
}
func Fn26643(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, g, h, d, c, i, l, n, o, p, e, q, f, j, r int32
	var s, t, u, v int32
	_, _, _ = o, s, u
	k = m.G0
	b = k - 16
	m.G0 = b
	if l2 != 0 {
		goto f
	}
	g = 0
	if l1 < 32 {
		goto g
	}
	if uint32(l1) < 127 {
		d = g
		goto b
	}
	if uint32(l1) < 160 {
		goto h
	}
	if uint32(l1) < 55296 {
		d = g
		goto b
	}
	h = 65534
	if l1&h == h {
		goto i
	}
	if uint32(l1) < 57344 {
		goto j
	}
	if uint32(l1-64976) < 32 {
		d = 1
		goto b
	}
	d = base.B2i32(1114111 < uint32(l1))
b:
	c = d
a:
	i = c
k:
	if i != 0 {
		goto l
	}
	switch l1 - 36 {
	case 0, 2, 9, 22, 55, 56, 57, 58, 87, 89:
		goto m
	default:
	}
	e = 0
	if l1 < e {
		f = e
		goto d
	}
	if uint32(l1) <= 255 {
		goto n
	}
	if 27 < uint32(l1-8206) {
		f = e
		goto d
	}
	f = base.B2i32(uint32(l1-8232) < 4294967272)
d:
	j = f
o:
	if j == 0 {
		goto e
	}
	r = 92
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(r)
	s = Fn26695(m, l0, b+14, 0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
e:
	u = Fn26725(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
p:
	m.G0 = b + 16
	return
f:
	i = base.B2i32(uint32(l1-127) < 4294967201)
	goto k
g:
	c = 1
	goto a
h:
	c = 1
	goto a
i:
	c = 1
	goto a
j:
	c = 1
	goto a
l:
	Fn27029(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto p
	}
c:
	return
m:
	n = 92
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(n)
	o = Fn26695(m, l0, b+12, 0, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	goto e
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[192]))))
	j = int32(uint32(q)>>2) & 1
	goto o
}
func Fn26679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, e, b, g, n, h, o, i, p, f, q, j, r, k, d int32
	c = l1 + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if e < 0 {
		goto d
	}
	b = e >> 5
e:
	if b <= c {
		goto c
	}
	if uint32(b) <= uint32(l1) {
		goto c
	}
	g = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&2 != 0 {
		goto f
	}
	h = n
g:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<(uint(g)%32)+h))))
	if o == 91 {
		d = g
		goto a
	}
c:
	if b < l1+5 {
		goto b
	}
	if uint32(b) <= uint32(l1) {
		goto b
	}
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&2 != 0 {
		goto h
	}
	f = p
i:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f+l1<<1))))
	switch q - 91 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		d = i
	}
a:
	return d
d:
	b = l
	goto e
f:
	h = l0 + 6
	goto g
k:
	if uint32(b) <= uint32(c) {
		d = i
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<1))))
	d = base.B2i32(k&65503 == 80) | base.B2i32(k == 78)
	goto a
b:
	return 0
j:
	if uint32(b) <= uint32(c) {
		goto b
	}
	j = 1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f+c<<(uint(j)%32)))))
	if r == 58 {
		d = j
		goto a
	}
	goto b
h:
	f = l0 + 6
	goto i
}
func Fn26743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, x, j, h, y, k, c, l, n, i, o, p, z, d, q, r int32
	var s, e, A, t, f, B, u, v, b, w int32
	g = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if j&2 != 0 {
		goto b
	}
	h = x
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = base.I32_extend16_s(j)
	if k < 0 {
		goto d
	}
	c = k >> 5
e:
	if l2 < c {
		goto f
	}
	l = c
g:
	n = 0
	if n <= l2 {
		goto h
	}
	i = n
i:
	o = h + i<<1
	p = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(g)
	q = c - i
	if l3 < q {
		goto j
	}
	r = q
k:
	s = 0
	if s <= l3 {
		goto l
	}
	e = s
m:
	if e <= 0 {
		b = p
		goto a
	}
	if g&63488 == 55296 {
		goto n
	}
	t = e << 1
	f = o
o:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if g == B {
		goto p
	}
	u = 2
	v = t - u
	if v != 0 {
		t = v
		f = f + u
		goto o
	}
	b = p
a:
	m.G0 = d + 16
	if b != 0 {
		goto q
	}
	w = -1
r:
	return w
b:
	h = l0 + 6
	goto c
d:
	c = y
	goto e
f:
	l = l2
	goto g
h:
	i = l
	goto i
j:
	r = l3
	goto k
l:
	e = r
	goto m
n:
	A = Fn26957(m, o, e, d+14, 1)
	a = m.M
	b = A
	goto a
p:
	b = f
	goto a
q:
	w = (b - h) >> 1
	goto r
}
func Fn26748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, l, c, d, e, n, o, p, q, f, g, h, r, s, t, u int32
	var i, j, k, v, w, x int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if b&16 == 0 {
		goto e
	}
f:
	return
e:
	if l1 == 0 {
		goto g
	}
	if l2 < 0 {
		goto h
	}
	if b&4 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = u - 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j - k
	if j != k {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, v-4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	x = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	goto f
g:
	if b&4 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = l - 4
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d - e
	if d != e {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, n-4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(p)
	return
a:
	return
h:
	if b&4 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = q - 4
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g - h
	if g != h {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, r-4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(t)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	return
}
func Fn26844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, B, ae, b, c, af, o, C, q, D, ag, ah, e, k, ai, aj int32
	var ak, al, am, r, an, h, i, ao, d, g, l, E, F, s, G, t int32
	var H, u, ap, I, aq, ar, J, K, L, N, v, as, at, O, P, w int32
	var Q, au, R, S, T, U, V, x, av, W, X, aw, f, y, ax, ay int32
	var az, aA, p, n, z, aB, Y, aC, aD, aE, Z, aF, A, aa, aG, ab int32
	var j, ac, aH, aI, aJ, aK, aL int32
	if l3 == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ad {
		goto e
	}
	if l0 == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == ae-1 {
		goto i
	}
	b = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch int32(uint32(c) >> 28) {
	case 0, 6:
		goto j
	case 1, 7, 14:
		goto k
	case 2, 4, 5:
		goto l
	case 3:
		goto m
	case 8, 9:
		goto n
	default:
	}
e:
	return 0
g:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	goto e
m:
	aK = Fn26845(m, l0, c, b, l1, l3)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	return aK
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = aA + 20
	n = -1
	if b < 0 {
		j = n
		goto b
	}
	z = c & 268435455
	switch int32(uint32(c)>>28) - 8 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		j = n
	}
b:
	ac = j
q:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aI = Fn26845(m, l0, ac, aH, l1, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	return aI
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = ao + 20
	g = -1
	if b < 0 {
		f = g
		goto a
	}
	l = c & 268435455
	switch int32(uint32(c)>>28) - 2 {
	case 0:
		goto r
	default:
		f = g
	case 2:
		goto s
	case 3:
		goto t
	}
a:
	y = f
f:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ay = Fn26845(m, l0, y, ax, l1, l3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	return ay
j:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = af + 20
	C = 0
	if c&-268435456 == 1610612736 {
		goto u
	}
	if 268435455 < uint32(c) {
		h = C
		i = C
		goto c
	}
	if c != 0 {
		goto v
	}
	r = 24327680
w:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	h = r + 4
	i = an
c:
	if l1 != 0 {
		goto x
	}
y:
	return h
u:
	q = c & 268435455
	D = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if q < D {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+8))
	e = ah + (q-D)<<1
A:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if k&64512 != 56320 {
		goto B
	}
	if uint32(k) <= 57326 {
		goto C
	}
	if uint32(k) <= 57342 {
		goto D
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	h = e + 6
	i = ak | al<<16
	goto c
z:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+24))
	e = ag + q<<1
	goto A
B:
	ai = Fn26959(m, e)
	a = m.M
	h = e
	i = ai
	goto c
C:
	h = e + 2
	i = k & 1023
	goto c
D:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	h = e + 4
	i = aj | k<<16 + 537985024
	goto c
v:
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r = am + c<<2
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto y
s:
	if l == 0 {
		f = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = S + l<<2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U <= b {
		f = g
		goto a
	}
	V = T + 4
	if l2 != 0 {
		goto E
	}
F:
	X = 2
	aw = *(*int32)(unsafe.Add(a, uint32(V+U<<(uint(X)%32)+b<<(uint(X)%32))))
	f = aw
	goto a
t:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = ar + l<<1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if uint32(K) <= uint32(b) {
		f = g
		goto a
	}
	L = J + 2
	if l2 != 0 {
		goto G
	}
H:
	P = 1
	w = int32(*(*uint16)(unsafe.Add(a, uint32(L+b<<(uint(P)%32)+K<<(uint(P)%32)))))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if Q <= w {
		goto I
	}
	R = w
J:
	y = R | 1610612736
	goto f
r:
	if l == 0 {
		f = g
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = E + l<<2
	s = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if uint32(s) <= uint32(b) {
		f = g
		goto a
	}
	G = F + 2
	t = 1
	if l2 != 0 {
		goto K
	}
L:
	aq = *(*int32)(unsafe.Add(a, uint32(G+s<<(uint(t)%32)+(s^-1)&t<<(uint(t)%32)+b<<2)))
	y = aq
	goto f
K:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(G+b<<1))))
	if u < H {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = ap + u - H
N:
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	goto L
M:
	I = u + E
	goto N
G:
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(L+b<<1))))
	if v < N {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = at + v - N
P:
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	goto H
O:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = as + v
	goto P
I:
	au = *(*int32)(unsafe.Add(a, uint32(d)+28))
	R = au + (w - Q)
	goto J
E:
	x = *(*int32)(unsafe.Add(a, uint32(V+b<<2)))
	if 0 <= x {
		goto Q
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = av + x&2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	goto F
Q:
	W = x + S
	goto R
d:
	return 0
p:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Z = aE + z<<1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if uint32(aF) <= uint32(b) {
		j = n
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(Z+b<<1)+2)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if aa <= A {
		goto S
	}
	ab = A
T:
	j = ab | 1610612736
	goto b
o:
	if z == 0 {
		j = n
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Y = aB + z<<2
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aC <= b {
		j = n
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Y+b<<2)+4))
	ac = aD
	goto q
S:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ab = aG + (A - aa)
	goto T
}
func Fn26852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, y, d, r, z, A, n, B, C, k, g, s, t, o, u, D int32
	var E, b, h, F, G, H, I, J, p, K, e, f, c, L, N, l int32
	var v, O, P, Q, w, i, j, x int32
	_ = z
	q = 0
	y = m.G0
	d = y - 128
	m.G0 = d
	r = d + 16
	base.MemoryFill(m, r, q, int32(112))
	z = Fn26853(m, l0, l1, r, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	n = 0
	if l3 == n {
		c = n
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < B {
		c = n
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = C + 20
	g = *(*int32)(unsafe.Add(a, uint32(d)+104))
	s = d + 12
	t = 0
	if g&-268435456 == 1610612736 {
		goto e
	}
	if 268435455 < uint32(g) {
		e = t
		f = t
		goto a
	}
	if g != 0 {
		goto f
	}
	p = 24327680
g:
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	e = p + 4
	f = K
a:
	if s != 0 {
		goto h
	}
i:
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	c = 0
c:
	Fn26834(m, d+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if N <= 0 {
		goto j
	}
	x = q
k:
	m.G0 = d + 128
	return x
d:
	return 0
e:
	o = g & 268435455
	u = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if o < u {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b = E + (o-u)<<1
m:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if h&64512 != 56320 {
		goto n
	}
	if uint32(h) <= 57326 {
		goto o
	}
	if uint32(h) <= 57342 {
		goto p
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	e = b + 6
	f = H | I<<16
	goto a
l:
	D = *(*int32)(unsafe.Add(a, uint32(k)+24))
	b = D + o<<1
	goto m
n:
	F = Fn26959(m, b)
	a = m.M
	e = b
	f = F
	goto a
o:
	e = b + 2
	f = h & 1023
	goto a
p:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	e = b + 4
	f = G | h<<16 + 537985024
	goto a
f:
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	p = J + g<<2
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	goto i
j:
	l = 3
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != l {
		goto q
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if O != 8709 {
		i = c
		j = l
		goto b
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if P != 8709 {
		i = c
		j = l
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if Q != 8709 {
		i = c
		j = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	w = 0
	i = w
	j = w
b:
	if l2 != 0 {
		goto r
	}
s:
	x = i
	goto k
q:
	i = c
	j = v
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	goto s
}
func Fn26906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, r, k, b, l, g, s, t, d, u, h, v, w, c, e, n int32
	var i, o, x, p, y, z, q, j int32
	f = 0
	if l1 < f {
		j = f
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if r <= l1 {
			j = f
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)))
			if k != 0 {
				b = *(*int32)(unsafe.Add(a, uint32(l3)+4))
				l = *(*int32)(unsafe.Add(a, uint32(b)+20))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(k+l1<<1))))
				if g < l {
					s = *(*int32)(unsafe.Add(a, uint32(b)+4))
					c = b
					e = s + g
				} else {
					t = *(*int32)(unsafe.Add(a, uint32(b)+12))
					c = b
					e = t + g - l
				}
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
				u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				h = *(*int32)(unsafe.Add(a, uint32(u+l1<<2)))
				if 0 <= h {
					v = *(*int32)(unsafe.Add(a, uint32(d)+4))
					c = d
					e = v + h
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(d)+12))
					c = d
					e = w + h&2147483647
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l2))) = e
			n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if n != 0 {
				i = int32(*(*uint16)(unsafe.Add(a, uint32(n+l1<<1))))
				o = *(*int32)(unsafe.Add(a, uint32(c)+32))
				if o <= i {
					x = *(*int32)(unsafe.Add(a, uint32(c)+28))
					p = x + (i - o)
				} else {
					p = i
				}
				q = p | 1610612736
			} else {
				y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				z = *(*int32)(unsafe.Add(a, uint32(y+l1<<2)))
				q = z
			}
			*(*int32)(unsafe.Add(a, uint32(l3)+12)) = q
			j = 1
		}
	}
	return j
}
func Fn27061(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	if uint32(l0) <= 31 {
		c = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[20])))
		return c
	}
	if uint32(l0+128) <= 8 {
		d = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[21])))
		return d
	}
	if uint32(l0-65536) <= 34 {
		e = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[22])))
		return e
	}
	if uint32(l0-65792) <= 32 {
		f = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[23])))
		return f
	}
	if uint32(l0-66048) <= 13 {
		g = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[24])))
		return g
	}
	if uint32(l0-66304) <= 21 {
		h = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[25])))
		return h
	}
	if uint32(l0-66560) <= 8 {
		i = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[26])))
		return i
	}
	if l0&-2 == 66816 {
		j = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[27])))
		b = j
	} else {
		b = 9007263
	}
	return b
}
func Fn27082(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, j, b, k, d, u, v, f, w, x, l, y, z, n, A int32
	var B, o, g, p, q, h, i, r, C, D, s, t int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= e {
		goto a
	}
	j = c & 3
	if 4 <= uint32(c) {
		goto b
	}
	p = l1
	q = e
c:
	h = p
	i = q << 2
	r = j
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C+i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	s = 4
	t = r - 1
	if t != 0 {
		h = h + s
		i = i + s
		r = t
		goto d
	}
a:
	return
b:
	b = 0
	k = e
e:
	d = l1 + b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u+b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	f = 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w+b+f)))
	*(*int32)(unsafe.Add(a, uint32(d+f))) = x
	l = 8
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y+b+l)))
	*(*int32)(unsafe.Add(a, uint32(d+l))) = z
	n = 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A+b+n)))
	*(*int32)(unsafe.Add(a, uint32(d+n))) = B
	o = b + 16
	g = k + f
	if c&2147483644 != g {
		b = o
		k = g
		goto e
	}
	if j == 0 {
		goto a
	}
	p = l1 + o
	q = g
	goto c
}
func Fn27249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, c, n, f, g, o, p, d, b, j, q, r, s, t, u, v int32
	var h, k, e, w, x, i, y, z, A int32
	_, _, _, _, _ = o, r, u, w, y
	l = m.G0
	c = l - 16
	m.G0 = c
	if l4 != 0 {
		i = 9270171
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = l2 + n
	g = 0
	o = Fn27383(m, l0, 9273728, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 < l1 {
		goto c
	}
	e = g
d:
	if l1 <= e {
		i = 9273729
		goto b
	}
	w = Fn27978(m, e+f, 1, l1-e, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 9273729
b:
	y = Fn27383(m, l0, i, 0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l3)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = A + l1
		m.G0 = c + 16
		return
	}
a:
	return
c:
	d = g
	b = 0
e:
	j = b + f
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 95 <= uint32((q-32)&255) {
		goto f
	}
	h = d
g:
	k = b + 1
	if l1 != k {
		d = h
		b = k
		goto e
	}
	e = h
	goto d
f:
	r = Fn27978(m, d+f, 1, b-d, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	u = Fn27383(m, l0, 8421588, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = b + 1
	goto g
}
func Fn27257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, g, h, i, j, k, l, b, u, n, f, o, p, q, r int32
	var s, t, c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g^2147483647) <= uint32(l1) {
		goto b
	}
	j = 1
	k = l1 + g + j
	if uint32(k) <= uint32(e) {
		c = j
		goto a
	}
	l = e
c:
	b = l << 1
	if uint32(b) < uint32(k) {
		l = b
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 2147483647
	if uint32(n) <= uint32(b) {
		goto d
	}
	f = b
e:
	o = Fn28047(m, u, f)
	a = m.M
	if o != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 24332176 {
		goto g
	}
h:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24332176
	r = q
i:
	s = r
	t = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	c = t
a:
	return c
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 24332176 {
		goto k
	}
l:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24332176
	r = i
	goto i
k:
	Fn28045(m, h)
	a = m.M
	goto l
d:
	f = n
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	s = f
	t = 1
	goto j
g:
	Fn28045(m, p)
	a = m.M
	goto h
}
func Fn27312(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, i, j, c, g, h, k, f, d, a int32
	b = 0
	switch l1 - 1 {
	case 0:
		goto f
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto g
	default:
		a = b
	}
a:
	return a
b:
	a = base.B2i32(uint32(d&255) < 245)
	goto a
e:
	if base.I32_extend8_s(f) < -62 {
		a = b
		goto a
	}
	d = f
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	f = k
	goto e
c:
	c = int32(*(*int8)(unsafe.Add(e, uint32(l0)+1)))
	g = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	switch g - 224 {
	case 0:
		goto h
	default:
	case 13:
		goto i
	case 16:
		goto j
	case 20:
		goto k
	}
	if c <= -65 {
		f = g
		goto e
	}
	a = b
	goto a
d:
	j = int32(*(*int8)(unsafe.Add(e, uint32(l0)+2)))
	if -65 < j {
		a = b
		goto a
	}
	goto c
g:
	i = int32(*(*int8)(unsafe.Add(e, uint32(l0)+3)))
	if -65 < i {
		a = b
		goto a
	}
	goto d
k:
	if -113 < c {
		a = b
		goto a
	}
	d = 244
	goto b
j:
	if uint32((c - -64)&255) < 208 {
		a = b
		goto a
	}
	d = 240
	goto b
i:
	if -97 < c {
		a = b
		goto a
	}
	d = 237
	goto b
h:
	h = 224
	if uint32(h) <= uint32((c - -64)&255) {
		d = h
		goto b
	}
	a = b
	goto a
}
func Fn27436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, k, c, b, u, d, v, w, l, n, x, y, z, o, p, A int32
	var B, C, q, r, D, E, F, g, h, e, i, s, G, H, I, j int32
	var t int32
	f = 0
	if l3 == f {
		goto a
	}
	k = l3 & 3
	if 4 <= uint32(l3) {
		goto b
	}
	h = f
c:
	e = l0 + (l2 + h)
	i = l1 + h
	s = k
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	I = G ^ H
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(I)
	j = 1
	t = s - j
	if t != 0 {
		e = e + j
		i = i + j
		s = t
		goto d
	}
a:
	return
b:
	c = f
e:
	b = c + (l0 + l2)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = l1 + c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	w = u ^ v
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	l = 1
	n = b + l
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	z = x ^ y
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(z)
	o = 2
	p = b + o
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d+o))))
	C = A ^ B
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(C)
	q = 3
	r = b + q
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+q))))
	F = D ^ E
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(F)
	g = c + 4
	if l3&-4 != g {
		c = g
		goto e
	}
	if k == 0 {
		goto a
	}
	h = g
	goto c
}
func Fn27441(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, j, k, l, n, o, y, c, p, z, A, d, f, q int32
	var B, C, D, g, r, E, F, s, e, h, t, G, H, I, i, u int32
	var v, J int32
	w = m.G0
	b = w - 16
	m.G0 = b
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+236))))
	if x != 0 {
		Fn27435(m, l0)
		a = m.M
	} else {
		j = l0 + 224
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		l = l0 + 228
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		if k == n {
			Fn27435(m, l0)
			a = m.M
			o = 0
			*(*int32)(unsafe.Add(a, uint32(j))) = o
			y = *(*int32)(unsafe.Add(a, uint32(l)))
			c = o
			p = y
		} else {
			c = k
			p = n
		}
		if p-1 == c {
			z = 134
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(z)
			s = c
		} else {
			A = 6
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(A)
			d = l0 + (c + 0)
			f = b + 15
			q = 1
			for {
				B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
				C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				D = B ^ C
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(D)
				g = 1
				r = q - g
				if r != 0 {
					d = d + g
					f = f + g
					q = r
					continue
				}
				break
				break
			}
			E = 128
			*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(E)
			F = *(*int32)(unsafe.Add(a, uint32(l0+228)))
			s = F - 1
		}
		e = l0 + (s + 0)
		h = b + 15
		t = 1
		for {
			G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
			I = G ^ H
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(I)
			i = 1
			u = t - i
			if u != 0 {
				e = e + i
				h = h + i
				t = u
				continue
			}
			break
			break
		}
		Fn27435(m, l0)
		a = m.M
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+232)))
	if v != 0 {
		base.MemoryCopy(m, l1, l0+0, v)
	} else {
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+236))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0+224))) = 0
	m.G0 = b + 16
	return
}
func Fn27476(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, d, f, i, j, k, e, c, q, r, s, t, u, l, g int32
	var n, o, p int64
	h = m.G0
	b = h + -64
	m.G0 = b
	d = Fn28022(m, l0)
	a = m.M
	if base.B2i32(uint32(d) < 128)&base.B2i32(uint64(l1) <= 4294967295) == 0 {
		goto d
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = n
	i = 1
	if d == f {
		e = f
		goto b
	}
	o = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(i)
	j = base.I32_wrap_i64(o)
	if uint32(d|i) < 65536 {
		e = j
		goto b
	}
	if base.I32_wrap_i64(int64(uint64(o)>>32)) != 0 {
		goto e
	}
	k = j
f:
	e = k
b:
	c = Fn28044(m, e)
	a = m.M
	if c == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if q&3 == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), e)
a:
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = p
	r = Fn27470(m, h+-60, l0, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	if r != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	l = base.B2i32(t != base.I32_wrap_i64(l1)) | base.B2i32(u != int32(uint32(l2)>>10))
j:
	Fn28045(m, c)
	a = m.M
	g = l
c:
	m.G0 = b - -64
	return g
d:
	*(*int32)(unsafe.Add(a, _consts[62])) = 28
	g = -1
	goto c
e:
	k = -1
	goto f
g:
	g = -1
	goto c
h:
	return 0
i:
	*(*int32)(unsafe.Add(a, _consts[62])) = 28
	l = -1
	goto j
}
func Fn27656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, r, h, i, c, s, j, t, u, k, l, n, d, v, w, o int32
	var p int32
	var e, f, g, x, q int64
	if l2|l3 != 0 {
		goto e
	}
	p = 0
f:
	return p
e:
	b = Fn28044(m, l2+l3)
	a = m.M
	if b == 0 {
		goto g
	}
	e = base.I64_extend_i32_u(l2)
	if l0 != 0 {
		goto h
	}
	q = Fn27718(m, l1, b, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	if q < 0 {
		goto j
	}
	if uint64(q) < uint64(e) {
		goto k
	}
	if l3 == 0 {
		goto a
	}
l:
	l = l2 + b
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(n)
	if l2 == n {
		goto a
	}
	d = b
m:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if v == 0 {
		goto n
	}
o:
	o = d + 1
	if uint32(o) < uint32(l) {
		d = o
		goto m
	}
a:
	p = b
	goto f
g:
	if l4 != 0 {
		goto p
	}
q:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 14
	goto q
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r != 1 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	g = f + e
	if uint64(g) < uint64(f) {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(g) <= uint64(x) {
		goto r
	}
b:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	c = h
c:
	if c == 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
u:
	if l3 != 0 {
		goto l
	}
	goto a
r:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
		c = i + base.I32_wrap_i64(f)
		goto c
	}
	c = 0
	goto c
s:
	if l4 != 0 {
		goto v
	}
w:
	Fn28045(m, b)
	a = m.M
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 14
	goto w
t:
	base.MemoryCopy(m, b, c, l2)
	goto u
i:
	return 0
j:
	if l1 == 0 {
		goto x
	}
	j = Fn27692(m, l1)
	a = m.M
	if l4 == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = u
y:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = k
d:
	Fn28045(m, b)
	a = m.M
	return 0
x:
	if l4 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 18
	k = 0
	goto y
k:
	if l4 != 0 {
		goto z
	}
A:
	Fn28045(m, b)
	a = m.M
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 17
	goto A
n:
	w = 32
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(w)
	goto o
}
