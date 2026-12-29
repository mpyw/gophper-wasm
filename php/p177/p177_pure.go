//go:build !arm64 && !amd64

package p177

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p176"
	"math"
	"unsafe"
)

func Fn249(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn244(m, h-32, g)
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
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto d
	}
c:
	return
h:
	j = 0
	Fn11878(m, j, 8492106, j)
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
	Fn164(m, L, b, e)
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
func Fn269(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn9553(m, d, b+12, 1)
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
	Fn9538(m, h, 9212670, 0)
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
	Fn9530(m, k, l, n, n, j)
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
	Fn265(m, l1, c*60, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	f = 1
	Fn9529(m, f, f)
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
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = Fn9987(m, x, 9231871, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn270(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn9553(m, d, b+12, 1)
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
	Fn9538(m, h, 9212670, 0)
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
	Fn9530(m, k, l, n, n, j)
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
	Fn265(m, l1, c*3600, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	f = 1
	Fn9529(m, f, f)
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
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = Fn9987(m, x, 9231871, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn344(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, f, c, g, h, i, a, u, j, v, w, d, k, x, y, l int64
	var n, o, p, q, r, z, s, t, A int64
	e = 86400
	f = base.I64_div_s(l0, e)
	c = (l0-f*e)>>63 + f
	g = c + 719468
	if c < -719468 {
		h = c + 573372
	} else {
		h = g
	}
	i = base.I64_div_s(h, int64(146097))
	a = i*-146097 + g
	u = base.I64_div_u_s(a, int64(36524))
	j = 1460
	v = base.I64_div_u_s(a, j)
	w = base.I64_div_u_s(a, int64(146096))
	d = u + a - (v + w)
	k = base.I64_div_u_s(d, int64(365))
	*(*int64)(unsafe.Add(b, uint32(l1))) = k + i*400
	x = base.I64_div_u_s(d, j)
	y = base.I64_div_u_s(d, int64(36500))
	l = a - x + y + k*-365
	n = 5
	o = 2
	p = l*n + o
	q = 153
	r = base.I64_div_u_s(p, q)
	z = base.I64_div_u_s(r*q+o, n)
	*(*int64)(unsafe.Add(b, uint32(l3))) = l - z + 1
	if uint64(p) < 1530 {
		s = 3
	} else {
		s = -9
	}
	t = s + r
	*(*int64)(unsafe.Add(b, uint32(l2))) = t
	A = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = A + base.I64_extend_i32_u(base.B2i32(t < 3))
	return
}
func Fn353(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var d, h, b, i, j, k, e, c, l, f, o, g, p, n, q, r int32
	var s int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((h-58)&255) <= 245 {
		goto b
	}
	e = d
c:
	c = 1
d:
	l = c + e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	f = c + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 9 < uint32((o-48)&255) {
		goto e
	}
	if uint32(c) < uint32(l1) {
		c = f
		goto d
	}
e:
	g = Fn9498(m, 1, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	n = f - 1
	if n != 0 {
		goto f
	}
g:
	s = Fn28005(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return s
b:
	b = d + 1
	i = h
h:
	if i&255 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = b + 1
	if uint32((j-58)&255) < 246 {
		b = k
		i = j
		goto h
	}
	e = k - 1
	goto c
i:
	return -9999999
a:
	return 0
f:
	base.MemoryCopy(m, g, e, n)
	goto g
}
func Fn357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, d, i int32
	var c, j, k, l, n, o, p, q int64
	b = Fn327(m, l0)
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
	Fn343(m, b, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		Fn346(m, b)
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
func Fn363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn28030(m, l0, 9211289)
	a = m.M
	if p != 0 {
		goto e
	}
	b = Fn12574(m, l0)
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
	d = Fn12571(m, l0, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn12563(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	h = Fn404(m, d, 8990974, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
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
	j = Fn404(m, l0, 8990974, i)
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
	k = Fn12673(m, 177, 176, e, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		c = k
		goto c
	}
	B = Fn9235(m, e, 3)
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
	Fn8929(m, g, 2, 8541935, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		l = 0
		goto h
	}
a:
	return 0
f:
	Fn12563(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn894(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11874(m, i, 9229755, c)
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
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(256-e) < uint32(d) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = d + e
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
	l = Fn9490(m, d)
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
func Fn971(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, f, D, k, i, l, E, g, F int32
	var h, G, e, j, c, n, H, o, p, q, r, s, I, d, J int32
	var t, K, L, u, v, N int64
	_ = D
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 67
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 68
	z = Fn9565(m, y, 9289260, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == -1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if B == 1 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if k < 0 {
		goto f
	}
	u = base.I64_extend_i32_u(k)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	i = b + 16
	v = *(*int64)(unsafe.Add(a, uint32(b+72)))
	if 18310926899920143615 <= uint64(v-67908586878892801) {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[4])) = 61
	g = 0
j:
	if g == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = F + 1900
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = G + 1
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = 0
	if h == c {
		d = c
		goto a
	}
	if uint32(h-2147478848) < 2147483734 {
		d = c
		goto a
	}
	if uint32(e-13) < 4294967284 {
		d = c
		goto a
	}
	if uint32(j-32) < 4294967265 {
		d = c
		goto a
	}
	if h != -4714 {
		goto d
	}
	if uint32(e) < 11 {
		d = c
		goto a
	}
	if e != 11 {
		goto d
	}
	if uint32(j) < 25 {
		d = c
		goto a
	}
d:
	if h < 0 {
		goto l
	}
	n = 4800
m:
	H = base.B2i32(uint32(e) < 3)
	o = n + h - H
	p = 100
	q = base.I32_div_u_s(o, p)
	r = 2
	if uint32(e) < 3 {
		goto n
	}
	s = 65533
o:
	I = base.I32_div_u_s(((s+e)*153+2)&65535, int32(5))
	d = j + int32(uint32((o-q*p)*1461)>>(uint(r)%32)) + int32(uint32(q*146097)>>(uint(r)%32)) + I - 32045
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
b:
	m.G0 = b + 80
	return
c:
	return
f:
	Fn9538(m, 1, 9212670, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	goto b
e:
	C = m.G0
	f = C - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	t = 1000000000
	D = Fn27780(m, 0, t, f+8)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	L = base.I64_div_u_s(K, t)
	m.G0 = f + 16
	u = L
	goto g
h:
	l = 0
	Fn27852(m, b+48, b+52, l, b+56)
	a = m.M
	N = int64(*(*int32)(unsafe.Add(a, uint32(i)+36)))
	E = Fn27849(m, v+N, i)
	a = m.M
	if l <= E {
		g = i
		goto j
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	n = 4801
	goto m
n:
	s = 9
	goto o
}
func Fn1115(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11882(m, 8670809, 0)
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
	Fn1206(m, 11, 1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = -1
		goto d
	}
b:
	return 0
h:
	g = 25643204
	goto i
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if j != 0 {
		goto l
	}
e:
	z = Fn12689(m, c+16)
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
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[x].(func(*base.Module, int32))(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn1136(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9547(m, c, g)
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
	Fn9530(m, j, k, 0, l, i)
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
	r = Fn12486(m, C, n+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	Fn1511(m, r, l1, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
d:
	f = 1
	Fn9529(m, f, f)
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
	Fn11878(m, 0, 9036108, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	Fn1206(m, 11, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, q, r, s, i, f, t, u, j, v, g, k, l, n, d int32
	var e, c, w, x, o, y, p int32
	_ = t
	h = 0
	b = Fn12530(m, l1, l2, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	p = h
c:
	return p
a:
	return 0
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s != 1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if i == 0 {
		goto e
	}
	f = i
f:
	t = Fn1354(m, l0, b, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		f = j
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = v
g:
	k = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if k != 0 {
		g = k
		goto g
	}
	l = g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if n == 0 {
		goto i
	}
	d = l
	e = n
j:
	c = Fn12530(m, e, l2, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	x = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o != 0 {
		d = c
		e = o
		goto j
	}
	return b
d:
	return b
e:
	l = 0
	goto h
i:
	return b
k:
	Fn12477(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = 0
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	goto m
}
func Fn1592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, b, k, l, f, n, o, p, q, r, e, g, c, d, s int32
	var i, t, u, v, w int32
	h = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	f = Fn12550(m, l, 8514011, h)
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
	p = Fn403(m, f, b+15)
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
	g = 9357320
f:
	c = Fn28022(m, g)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[v].(func(*base.Module, int32))(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn1845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn11880(m, 8725836, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn11805(m, l0)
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
	c = Fn9474(m)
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
	Fn10039(m, k, O, P, b+32, w, l0, x, x)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn11805(m, l0)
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
	z = Fn9632(m, l2, d, 2, d, b+12, d)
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
	s = 8676233
n:
	u = s
	goto k
h:
	C = *(*int32)(unsafe.Add(a, _consts[6]))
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
func Fn1902(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, d, p, q, r int32
	var s, t, u int32
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	g = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	h = Fn9565(m, f, 8719976, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k-8)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = Fn1898(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(d-101) <= 4294967193 {
		goto d
	}
	Fn2061(m, l, c, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.T0[t].(func(*base.Module, int32))(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9538(m, 3, 9210722, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1958(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, i, j, k, l, n, o, b, d, p, q, f int32
	var e int64
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	i = Fn9565(m, 1, 9069318, c)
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
	p = Fn1985(m, n, b, float32(1), float32(127))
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
func Fn2037(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn2089(m, g, 2)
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
	i = Fn9507(m, r, h, e, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if i != 0 {
		goto d
	}
	f = Fn9502(m, e)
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
	Fn9443(m, j)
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
func Fn2114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, v, i, a, e, f, c, g, w, x, j, y, k, z, l, A int32
	var n, o, p, q, r, s, h, t, u int32
	d = 0
	v = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[8])))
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
func Fn2154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2152(m, l0)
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
	Fn2152(m, l0)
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
func Fn2204(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[9]))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	U = bt ^ bu
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(U)
	V = e + 1
	r = 255
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(U&r)+uint32(_consts[9]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = bv ^ bw
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	X = e + 2
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(W&r)+uint32(_consts[9]))))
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
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB^ac&ag)+uint32(_consts[9]))))
	ah = bA ^ bC
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(ah)
	ai = ad + 49
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32((bE^ah)&ag)+uint32(_consts[9]))))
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
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[9]))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aE = ce ^ cf
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aE)
	aF = i + 1
	w = 255
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aE&w)+uint32(_consts[9]))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	aG = cg ^ ch
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aG)
	aH = i + 2
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aG&w)+uint32(_consts[9]))))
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
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm^aM&aQ)+uint32(_consts[9]))))
	aR = cl ^ cn
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aR)
	aS = aN + 49
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aP+1))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32((cp^aR)&aQ)+uint32(_consts[9]))))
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
func Fn2432(m *base.Module, l0 int32, l1 int32) {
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
	Fn2376(m, 0)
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
	Fn2376(m, f-16)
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
	Fn9528(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	g = 0
	Fn11878(m, g, 8586326, g)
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
func Fn2497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, k, b, l, n, o, p, e, q, r, s, f, g, t, c, h int32
	var u, v, w, i, x, y, z, j, A, B, C int32
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2376(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if o == 8 {
		goto c
	}
	e = 0
d:
	q = Fn9566(m, n, e, 9069318, b)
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
	Fn2376(m, g)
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
	Fn2562(m, j, l1, 1)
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
	Fn11878(m, h, 8598238, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	Fn2382(m, g, 7, 8817858)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, l, n, o, e, p, q, r, c, f, s, g, h int32
	var t, u, i, v, w, x int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2376(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if n == 8 {
		goto c
	}
	e = 0
d:
	p = Fn9566(m, l, e, 9069318, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	f = c - 16
	Fn2376(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if g == 0 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+143)))
	i = c - 12
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[12])) = v
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < w {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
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
	Fn11878(m, h, 8622578, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	Fn2384(m, f, 8924711)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2638(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, b, n, o, p, q, f, r, s, t, u, g, v, w, h int32
	var x, c, i, y, j, z, A, d, k int32
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2376(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if p == 8 {
		goto d
	}
	f = 0
e:
	r = Fn9566(m, o, f, 8719932, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 24 <= uint32(t) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn2376(m, h-16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if c == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 23 < uint32(j) {
		d = 0
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if z&8 != 0 {
		d = 1
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+j)+100)))
	d = base.B2i32(A != 0)
c:
	if d != 0 {
		goto h
	}
	k = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
b:
	m.G0 = b + 32
	return
a:
	return
d:
	f = l0 + 16
	goto e
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if u == 8 {
		goto j
	}
	g = 2
k:
	Fn9538(m, g, 8890048, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
j:
	g = 1
	goto k
g:
	i = 0
	Fn11878(m, i, 8622578, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	k = 3
	goto i
}
func Fn2640(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, b, l, n, o, p, f, q, r, s, t, g, u, v, h int32
	var w, c, i, x, d, j, y, z, A int32
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2376(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if o == 8 {
		goto d
	}
	f = 0
e:
	q = Fn9566(m, n, f, 8719932, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(s-8) <= 4294967288 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn2376(m, h-16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if c == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 6 < uint32(d-1) {
		goto c
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c)+141)))
	if d == int32(uint32(j)>>3)&15 {
		goto c
	}
	y = j&65415 | d<<3
	*(*uint16)(unsafe.Add(a, uint32(c)+141)) = uint16(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	A = z & 253
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(A)
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
d:
	f = l0 + 16
	goto e
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto h
	}
	g = 2
i:
	Fn9538(m, g, 8723105, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	g = 1
	goto i
g:
	i = 0
	Fn11878(m, i, 8622578, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, n, b, o, p, q, r, g, s, t, u, v, h, w, x, i int32
	var y, c, j, z, d, k, l, e, A, B, C int32
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn2376(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if q == 8 {
		goto c
	}
	g = 0
d:
	s = Fn9566(m, p, g, 8719932, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(u-8) <= 4294967288 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn2376(m, i-16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if c == 0 {
		goto f
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	k = 7
	if uint32(k) <= uint32(d) {
		goto g
	}
	l = d
h:
	if d != 0 {
		goto i
	}
	e = 1
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+143)))
	if e != A {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	g = l0 + 16
	goto d
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == 8 {
		goto m
	}
	h = 2
n:
	Fn9538(m, h, 9167744, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
m:
	h = 1
	goto n
f:
	j = 0
	Fn11878(m, j, 8622578, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	l = k
	goto h
i:
	e = l
	goto j
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+143)) = uint8(e)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	C = B & 253
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(C)
	goto l
}
func Fn2728(m *base.Module, l0 int32, l1 int32) {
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
	Fn9529(m, 0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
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
	Fn2376(m, f)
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
	Fn2376(m, g-40)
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
	Fn2729(m, b, l0, l1)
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
	Fn9528(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	h = 0
	Fn11878(m, h, 8586591, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2846(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, s, b, t, g, u, h, v, e, w, x, i, y, z, j, k int32
	var l, n, A, o, B, p, q, C, r, D, E, c, d, F int32
	f = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	Fn2376(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != g {
		goto d
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	i = 1
	y = Fn9553(m, e, b+12, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	j = e
	k = i
	l = 9
f:
	n = 0
	Fn9530(m, l, k, n, n, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2376(m, o-16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o-8)))
	if p == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 6 <= uint32(base.I32_rotl(r, int32(4))-1) {
		goto h
	}
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = Fn25105(m, p, c+12)
	a = m.M
	if d != 0 {
		goto i
	}
j:
	m.G0 = c + 16
	goto b
d:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	k = f
	l = g
	goto f
e:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	goto c
g:
	q = 0
	Fn11878(m, q, 8605265, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	Fn9538(m, 1, 9103391, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F | 16
	goto j
}
func Fn2870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, s, b, t, u, f, v, d, w, x, g, y, z, e, A, B int32
	var h, i, C, j, k, l, n, o, p, q, D, r, E, F, G int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	Fn2376(m, c)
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
	y = Fn9553(m, d, b+12, g)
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
	Fn9530(m, q, p, 0, n, o)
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
	F = Fn25781(m, E, r+16)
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
	Fn9529(m, f, f)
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
	i = Fn9547(m, e, h)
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
func Fn3053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, b, B, C, D, E, g, f, o, e, p, q, F, G, r int32
	var l, s, H, h, t, i, u, I, v, J, w, K, c, L, N, O int32
	var j, n, k, P, Q, R, S, x, y, T, U, z, V int32
	_, _ = D, N
	A = m.G0
	d = A - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if B == 27 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		goto a
	}
	if l2 == g {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)+24))
	o = 511
	e = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	p = 261632
	q = 133955584
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		l = f&o + e&o | (f&p + e&p | (f&q + e&q | e&-134217728))
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == 1 {
		l = e | f
		goto b
	}
	if uint32(e) < uint32(f) {
		goto g
	}
	r = e
h:
	l = r
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	h = l2
k:
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t != 0 {
		h = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if i != 0 {
		goto l
	}
	w = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	if g != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = 20860240
	N = Fn3012(m, L, 9257928, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if n != 0 {
		goto o
	}
p:
	if j != 0 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == P {
		goto s
	}
t:
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if c == R {
		goto u
	}
v:
	Fn3034(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = x - 52
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(y) <= uint32(T) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(U) <= uint32(y) {
		goto d
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(x-z))) = uint8(z)
d:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(V)
n:
	m.G0 = d + 32
	return 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 20860240
	D = Fn3012(m, C, 8652658, d+16)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto f
	}
c:
	return 0
g:
	r = f
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = s
	goto j
l:
	u = *(*int32)(unsafe.Add(a, uint32(i)+24))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I == 7 {
		goto w
	}
	v = u*36 + 20860192
x:
	J = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = J
	goto m
w:
	v = u*36 + 20859488
	goto x
o:
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = j
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = n
	goto r
s:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	goto v
}
func Fn3064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, n, i, o, j, k, b, p, q, g, e, h, r, l int32
	var s, t, u, v, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(f)+24))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		goto b
	}
	k = d&133955584 + 262144 | d&-133955585
c:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
d:
	b = Fn3033(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	l = g
g:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = Fn3116(m, l1, b+8, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn3072(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return v
b:
	if d&133955584 != 0 {
		goto d
	}
	i = 262144
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 1 {
		goto h
	}
	j = d | i
i:
	k = j
	goto c
h:
	j = i
	goto i
a:
	return 0
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if h != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = b
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = r
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = b
	goto k
}
func Fn3074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, j, k, l, n, o, p, f, q, r, s, t, u, c int32
	var v, w, x, d, e, y, z, A, B, b, C int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if j != 2106 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+51)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3115(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn3114(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = d - 52
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(y) {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d-44)))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = A
b:
	C = m.G0
	m.G0 = C + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = k
	b = l0 + 48
	goto b
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = f
	b = 0
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = x
	b = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(d-48))) = 2142
	b = c
	goto b
}
func Fn3142(m *base.Module, l0 int32, l1 int32) {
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
	Fn3129(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn3127(m, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto m
	}
a:
	return
j:
	Fn3129(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn3127(m, c)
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
func Fn3512(m *base.Module, l0 int32, l1 int32) {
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
	Fn3472(m, l0, l1, 1)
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
	Q = *(*int32)(unsafe.Add(a, uint32(f<<5+25479472+e<<2)))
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
	I = Fn2957(m, g)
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
	Fn3472(m, l0, l1, 22)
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
func Fn3795(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, c, j, f, k, l, n, d, o, p, q, r, s, t, u int32
	var v, w, x, y, z, e, g, A, B, C, b, D int32
	_ = k
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c != 0 {
		goto e
	}
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if n != 0 {
		goto g
	}
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == e {
		b = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = m.T0[g].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = B
b:
	D = m.G0
	m.G0 = D + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if uint32(c-65377) <= 62 {
		goto h
	}
	f = c
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2767
	k = Fn3794(m, f, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2768
	goto f
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	f = j | 12288
	goto i
a:
	return 0
g:
	d = -1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 27, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		b = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 40, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 0 {
		b = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, 66, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		b = d
		goto b
	}
	goto c
	goto c
}
func Fn3870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn3883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, e, b, l, i, f, j, n, g, c, d, o, k, p, q, r int32
	var s int32
	h = l3 - (l0 + l1)
	if uint32(l2) < uint32(h) {
		goto a
	}
	e = h
b:
	if 2 <= uint32(e) {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	return l
e:
	i = b + e&-2
	if uint32(l3) < uint32(i) {
		goto f
	}
	f = i
g:
	j = f - 2
	n = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if n&252 == 216 {
		goto h
	}
	g = f
i:
	c = g - b
	if 2 <= uint32(c) {
		goto j
	}
	if g == b {
		goto k
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[15])))
	return s
a:
	e = l2
	goto b
c:
	b = l0 + l1&-2
	if 1 < l3-b {
		goto e
	}
	goto d
f:
	f = l3
	goto g
h:
	g = j
	goto i
j:
	d = Fn9493(m, c, 1, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto m
	}
n:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(k+c))) = uint8(p)
	return d
l:
	return 0
m:
	base.MemoryCopy(m, k, b, c)
	goto n
k:
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	return q
}
func Fn3885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, e, b, l, h, f, n, i, j, c, d, o, k, p, q, r int32
	var s int32
	g = l3 - (l0 + l1)
	if uint32(l2) < uint32(g) {
		goto a
	}
	e = g
b:
	if 2 <= uint32(e) {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	return l
e:
	h = b + e&-2
	if uint32(l3) < uint32(h) {
		goto f
	}
	f = h
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f-1))))
	if n&252 == 216 {
		goto h
	}
	i = 0
i:
	j = f + i
	c = j - b
	if 2 <= uint32(c) {
		goto j
	}
	if j == b {
		goto k
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[15])))
	return s
a:
	e = l2
	goto b
c:
	b = l0 + l1&-2
	if 1 < l3-b {
		goto e
	}
	goto d
f:
	f = l3
	goto g
h:
	i = -2
	goto i
j:
	d = Fn9493(m, c, 1, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto m
	}
n:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(k+c))) = uint8(p)
	return d
l:
	return 0
m:
	base.MemoryCopy(m, k, b, c)
	goto n
k:
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	return q
}
func Fn4081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11878(m, 0, 8916315, c)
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
	Fn11878(m, h, 8479556, h)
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
	Fn11878(m, 0, 8895217, c+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = j
	goto a
}
func Fn4300(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, e, t, f, u, d, v, g, h, w, x, i, j, k, l int32
	var y, z, c, A, n, o, p, q, r int32
	s = m.G0
	b = s - 16
	m.G0 = b
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != e {
		goto d
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	h = 1
	w = Fn9553(m, d, b+12, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	i = h
	j = d
	k = 9
g:
	l = 0
	Fn9530(m, k, i, l, l, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if c < 0 {
		goto h
	}
	n = 2147483647
	if uint32(n) <= uint32(c) {
		goto i
	}
	o = c
j:
	p = m.Gophper.Alarm(m, o)
	a = m.M
	q = 0
	if q < p {
		goto k
	}
	r = q
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = z
	goto c
d:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		i = 0
		j = 0
		k = e
		goto g
	}
a:
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = g
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	Fn9538(m, 1, 8432941, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	o = n
	goto j
k:
	r = p
	goto l
}
func Fn4572(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, l, n, i, f, e, o, g, j, b, d, p, k, q int32
	c = Fn28022(m, l0)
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
	d = Fn9490(m, b&-8+24)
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
func Fn4573(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, n, x, c, y, d, b, z, h, e, A, o, B, i, j, p int32
	var q, r, f, s, g, t, C, k, u, v, D, E, l, F, G, H int32
	var I, J int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[16]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, G+16, 0, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return
	}
a:
	return
h:
	I = Fn27112(m, u)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if A&1 != 0 {
		goto i
	}
	r = e
j:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto j
	}
	g = s
b:
	t = g
k:
	if t == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	k = C
c:
	u = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if u != 0 {
		goto h
	}
	v = 0
	Fn11878(m, v, 8916859, v)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
l:
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	l = E
	goto f
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = B
	j = o - 1
n:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto n
	}
	g = q
	goto b
m:
	t = 0
	goto k
g:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
}
func Fn4619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, y, c, z, d, b, A, h, e, B, o, C, i, j, p int32
	var q, r, f, s, g, t, D, k, u, v, w, E, F, l, G, H int32
	var I, J int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn9530(m, 3, 1, H+16, 0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
h:
	Fn27143(m, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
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
		goto i
	}
	r = e
j:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto j
	}
	g = s
b:
	t = g
k:
	if t == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = D
c:
	u = k - 12
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		goto h
	}
	w = 0
	Fn11878(m, w, 8916769, w)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
l:
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	l = F
	goto f
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = C
	j = o - 1
n:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto n
	}
	g = q
	goto b
m:
	t = 0
	goto k
g:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
}
func Fn4637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, o, y, c, z, d, b, A, h, e, B, p, C, i, j, q int32
	var r, s, f, t, g, u, D, k, l, v, E, F, n, G, H, I int32
	var J, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[17]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	n = b
f:
	if n == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, H+16, 0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
d:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
h:
	if l == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+156))
	w = J
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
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
	s = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == b)
	if f == b {
		g = t
		goto b
	}
	if f != 0 {
		s = f
		goto l
	}
	g = t
b:
	u = g
m:
	if u == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = D
c:
	l = *(*int32)(unsafe.Add(a, uint32(k-12)))
	if l != 0 {
		goto h
	}
	v = 0
	Fn11878(m, v, 8916769, v)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
n:
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	n = F
	goto f
k:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = C
	j = p - 1
p:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	g = r
	goto b
o:
	u = 0
	goto m
g:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
i:
	w = 0
	goto j
}
func Fn4644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, f, n, c, d, b, o, p, q, e, r, s, t, u, v int32
	var w, g, x, y, h, z, i, j int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 6 {
		goto c
	}
	f = Fn11650(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		j = -1
		goto d
	}
	c = f
	d = f
e:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != 0 {
		goto f
	}
g:
	p = Fn27174(m, l0, c+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
h:
	if d == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	if g != 1 {
		goto i
	}
	i = 0
j:
	j = i
d:
	return j
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l
	d = 0
	goto e
a:
	return 0
k:
	e = Fn9493(m, b, 1, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
m:
	s = 10
	*(*uint16)(unsafe.Add(a, uint32(b+e))) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = Fn27174(m, l0, e, t+1)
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
	g = u
	goto h
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+b)+15)))
	if o != 10 {
		goto k
	}
	goto g
l:
	base.MemoryCopy(m, e, c+16, b)
	goto m
i:
	i = -1
	goto j
}
func Fn4653(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, o, y, c, z, d, b, A, h, e, B, p, C, i, j, q int32
	var r, s, f, t, g, u, D, k, l, v, E, F, n, G, H, I int32
	var J, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[16]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	n = b
f:
	if n == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, H+16, 0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
d:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
h:
	if l == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+256))
	w = J
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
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
	s = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == b)
	if f == b {
		g = t
		goto b
	}
	if f != 0 {
		s = f
		goto l
	}
	g = t
b:
	u = g
m:
	if u == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = D
c:
	l = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if l != 0 {
		goto h
	}
	v = 0
	Fn11878(m, v, 8916859, v)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
n:
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	n = F
	goto f
k:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = C
	j = p - 1
p:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	g = r
	goto b
o:
	u = 0
	goto m
g:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
i:
	w = 1
	goto j
}
func Fn4654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, p, z, d, A, e, b, B, j, f, C, q, D, k, l, r int32
	var s, t, g, u, h, v, E, n, c, w, F, G, o, H, I, J int32
	var x, K, L, N, i int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto e
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[16]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto f
	}
	o = b
g:
	if o == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9530(m, 3, 1, I+16, 0, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
e:
	p = 1
	Fn9529(m, p, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
i:
	x = 4
	if c == 0 {
		i = x
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if K != 0 {
		i = x
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if L != 0 {
		i = 1
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+264))
	i = N
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		n = j
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if f == b {
		n = j
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto j
	}
	t = f
k:
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == b)
	if g == b {
		h = u
		goto c
	}
	if g != 0 {
		t = g
		goto k
	}
	h = u
c:
	v = h
l:
	if v == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	n = E
d:
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c != 0 {
		goto i
	}
	w = 0
	Fn11878(m, w, 8916859, w)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
m:
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	o = G
	goto g
j:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = D
	l = q - 1
o:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = base.B2i32(r == b)
	if r == b {
		h = s
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto o
	}
	h = s
	goto c
n:
	v = 0
	goto l
h:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
}
func Fn4666(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, q, z, c, A, d, b, B, i, e, C, r, D, j, k, s int32
	var t, u, f, v, g, w, E, l, h, x, F, G, n, H, I, J int32
	var o, K, L, p int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[16]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto f
	}
	n = b
g:
	if n == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, I+16, 0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
e:
	q = 1
	Fn9529(m, q, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
i:
	o = 0
	if h == o {
		p = o
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+256))
	if K != 0 {
		p = o
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+568))
	p = L
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		l = i
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		l = i
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto j
	}
	u = e
k:
	f = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(f == b)
	if f == b {
		g = v
		goto b
	}
	if f != 0 {
		u = f
		goto k
	}
	g = v
b:
	w = g
l:
	if w == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	l = E
d:
	h = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if h != 0 {
		goto i
	}
	x = 0
	Fn11878(m, x, 8916859, x)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
m:
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	n = G
	goto g
j:
	r = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if r == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = D
	k = r - 1
o:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = base.B2i32(s == b)
	if s == b {
		g = t
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto o
	}
	g = t
	goto b
n:
	w = 0
	goto l
h:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
}
func Fn4668(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, y, c, z, d, b, A, h, e, B, o, C, i, j, p int32
	var q, r, f, s, g, t, D, k, u, v, E, F, l, G, H, I int32
	var J, K, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn9530(m, 3, 1, H+16, 0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
h:
	J = Fn27161(m, u)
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
	Fn11878(m, v, 8916859, v)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
n:
	F = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn9530(m, 9, 1, 0, 18, d)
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
func Fn4762(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, n, o, e, c, p, f, q, r, g, s, t int32
	var h, u, v, w, x, y, z, i, A, B, C, D, E int32
	_, _, _, _ = q, u, y, B
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	e = d - o
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto e
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if s != 1 {
		goto c
	}
	if g&128 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	h = 0
	u = Fn10008(m, t, h, 8402222, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[18]))
	f = 0
	q = Fn10008(m, p, f, 8490653, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
c:
	w = g & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = Fn4823(m, x, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	B = Fn10008(m, A, 0, 8580673, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, b, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, e, c, f, g, A, B, C, h int32
	_ = n
	i = m.G0
	d = i - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = Fn9253(m, j, k+l, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = Fn9245(m, p, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != l2 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+104))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = y - z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f < e {
		goto c
	}
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	C = B | 2
	*(*uint16)(unsafe.Add(a, uint32(c)+106)) = uint16(C)
	h = l2
e:
	m.G0 = d + 16
	return h
a:
	return 0
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	Fn9221(m, l0, 0, 2, 1, 4, 9284958, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = -1
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	g = e
	goto d
}
func Fn5352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	i = Fn9565(m, h, 8702515, a)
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
	l = Fn28022(m, l2)
	b = m.M
	Fn5445(m, a+24, d, l2, l)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+44))
	p = *(*int32)(unsafe.Add(b, uint32(a)+40))
	Fn5485(m, a+24, o, p, l1, l5)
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
	Fn5481(m, a+24, e)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l6))) = -559038242
	goto g
}
func Fn5356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = Fn9565(m, i, 8702515, c+-32)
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
	o = Fn5476(m, l1, l4, l2, 9013301, 8713334, c+-48)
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
	l = Fn5476(m, l1, l4, l2, 9063339, 8726696, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
	goto e
}
func Fn5357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = Fn9565(m, i, 8702515, c+-32)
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
	o = Fn5476(m, l1, l4, l2, 9013308, 8713334, c+-48)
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
	l = Fn5476(m, l1, l4, l2, 9063344, 8726696, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
	goto e
}
func Fn5437(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, k, l, c, d, n, f, o int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	i = Fn9565(m, h, 9053415, b)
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
	d = Fn9490(m, c&-8+24)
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
func Fn5460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, c, j, k, l, n, o, p, q, r, s int32
	var d int32
	var t int64
	_ = r
	e = m.G0
	b = e - 32
	m.G0 = b
	f = Fn5461(m, l1, b+28)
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
	j = Fn11264(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn5462(m, l1, b+8, c, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn5511(m, b+8, l4)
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
	r = Fn11309(m, q, b+8)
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
	Fn9593(m, l2, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23161624
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto g
}
func Fn5502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = Fn5463(m, l2, b+28)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5464(m, l2, e, q, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9443(m, e)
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
	w = Fn11309(m, v, b+8)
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
	d = Fn5463(m, l2, b+8)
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
	Fn9593(m, l3, c)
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
	Fn9443(m, d)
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
func Fn5524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	t = Fn5468(m, b, l1, l2, l3, b)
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
	v = Fn5458(m, b, l1, l2, l3, b)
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
	f = Fn5461(m, l2, b+28)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 0 {
		goto e
	}
	j = Fn11261(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = 0
	x = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	l = Fn5514(m, l2, x, d, b+8)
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
	r = Fn11309(m, q, b+8)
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
	Fn9593(m, l3, 0)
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
func Fn5542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, l, n, c, o, p, d, q, e, r, s int32
	var f, t, u, v, w, x int32
	var y int64
	_ = w
	g = m.G0
	b = g - 32
	m.G0 = b
	h = Fn5456(m, l1, b+28, b+4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j != 42 {
		goto b
	}
	k = Fn11261(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+8, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != -1 {
		f = c
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if p == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	e = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11804(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
e:
	f = -1
d:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+120)))
	if t == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = Fn11309(m, v, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = b + 32
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	goto e
a:
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto g
}
func Fn5633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, i, j, k, l, n, o, p, d, q, e, r, s, t int32
	var f, u, g, v, w int32
	_ = n
	h = m.G0
	b = h - 48
	m.G0 = b
	c = Fn9464(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	l = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = Fn10036(m, l0, b+32, b+16, 1, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if p == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	e = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if t == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
a:
	return
}
func Fn5848(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9565(m, h, 8389974, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5842(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5476(m, d, d, b+12, 9104314, 9357320, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5914(m, c, e, p, n, 43)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5937(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, y)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	t = Fn9987(m, s, 8852319, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5849(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9565(m, h, 8389974, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5842(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5476(m, d, d, b+12, 9104312, 9357320, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5914(m, c, e, p, n, 43)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5937(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, y)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	t = Fn9987(m, s, 8852319, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9565(m, h, 8389974, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5842(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5476(m, d, d, b+12, 9102776, 9357320, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5914(m, c, e, p, n, 58)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5951(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, y)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	t = Fn9987(m, s, 8852319, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5854(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9565(m, h, 8389974, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5842(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5476(m, d, d, b+12, 9100738, 9357320, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5914(m, c, e, p, n, 43)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5937(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, y)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	t = Fn9987(m, s, 8852319, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5855(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9565(m, h, 8389974, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5842(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5476(m, d, d, b+12, 9104303, 9357320, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5914(m, c, e, p, n, 58)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5951(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, y)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	t = Fn9987(m, s, 8852319, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5874(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9565(m, h, 8389974, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5842(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5476(m, d, d, b+12, 9113194, 9357320, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5914(m, c, e, p, n, 42)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5958(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, y)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	t = Fn9987(m, s, 8852319, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5875(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9565(m, h, 8389974, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5842(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5476(m, d, d, b+12, 9111120, 9357320, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5914(m, c, e, p, n, 42)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5958(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, y)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	t = Fn9987(m, s, 8852319, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5876(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, e, l, d, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = t
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	i = Fn9565(m, h, 8389974, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	c = g - 83312
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn5842(m, c, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	d = 0
	n = Fn5476(m, d, d, b+12, 9011261, 9357320, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn5914(m, c, e, p, n, 36)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto e
	}
	Fn5934(m, l0, l1, c, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, y)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	t = Fn9987(m, s, 8852319, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, h, c, i, j, k, l, n, o, p, f, q, d, r, s, g int32
	var t, u, v, w, b, x, y, z int32
	_ = y
	e = l1
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[25]))) = uint16(e)
	h = *(*int32)(unsafe.Add(a, uint32(l0+e<<2+16)))
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26]))) = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i)+120)))
	if j != 1 {
		goto c
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if k == 1 {
		goto c
	}
	l = Fn5915(m, c, 9352080, 15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+120)) = uint16(p)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+164))
	*(*int32)(unsafe.Add(a, uint32(f)+164)) = q + 15
c:
	d = -1
	r = Fn5916(m, l0, l2, l3, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		b = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+164))
	*(*int32)(unsafe.Add(a, uint32(g)+164)) = t + l3
	u = Fn5917(m, l0, l0+83024)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		b = d
		goto b
	}
	if l4 != -1 {
		goto f
	}
d:
	b = 0
b:
	return b
e:
	x = *(*int32)(unsafe.Add(a, _consts[24]))
	y = Fn9987(m, x, 8454929, 0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return -1
	}
a:
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	if l4 != w {
		b = d
		goto b
	}
	goto d
	goto d
}
func Fn5933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, h, b, i, j, k, l, n, o, c, d, p, e, q, r int32
	var s, t, u int32
	f = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[27])))
	if f == 36 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j)+120)))
	if k != 1 {
		goto d
	}
	Fn9593(m, l2+81952, 0)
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
	s = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[28])))
	Fn9598(m, l2+81952, b, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[26])))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[28])))
	b = Fn5457(m, g, h)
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
	c = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[28])))
	d = Fn9490(m, c&-8+24)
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
	Fn9443(m, b)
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
func Fn6040(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
c:
	e = *(*int32)(unsafe.Add(a, _consts[29]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	if n == o {
		goto f
	}
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b = Fn28022(m, h)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
func Fn6055(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, e, f, o, p, g, q, r, b, s, h, t, u, v int32
	var d, i, c, w, x, j int32
	_ = u
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if e == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if b == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s&268435456 != 0 {
		goto e
	}
	h = 25551368
f:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = Fn9574(m, l1, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-16))) = b
	*(*int32)(unsafe.Add(a, uint32(d-12))) = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	j = 262
h:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = j
a:
	return
c:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
b:
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	if o == p {
		goto a
	}
	goto j
e:
	h = 25551364
	goto f
g:
	j = 6
	goto h
}
func Fn6180(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, b, e, l, n, f, o, p, q, r, s, d, g, t int32
	var u, c, v, w, x, h, y int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if b == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if p == 0 {
		goto e
	}
	q = Fn11261(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	s = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if s == 0 {
		goto b
	}
	d = 0
	g = 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+288))
	u = *(*int32)(unsafe.Add(a, uint32(t+d)))
	c = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 == 0 {
		goto g
	}
h:
	Fn9596(m, l1, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = g + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if uint32(h) < uint32(y) {
		d = d + 4
		g = h
		goto f
	}
b:
	return
c:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[29]))
	if e != 0 {
		goto i
	}
j:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[30]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	goto h
}
func Fn6182(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn11261(m)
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
	Fn9596(m, l1, c)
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
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[29]))
	if e != 0 {
		goto i
	}
j:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[30]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	goto h
}
func Fn6189(m *base.Module, l0 int32, l1 int32) {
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
	b = Fn28022(m, h)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
	Fn9528(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[29]))
	if e != 0 {
		goto h
	}
i:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	return
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, _consts[30]))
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
func Fn6276(m *base.Module, l0 int32, l1 int32) {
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
	Fn11809(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	return
c:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
b:
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[29]))
	if e != 0 {
		goto j
	}
k:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	return
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	if n == o {
		goto a
	}
	goto k
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = Fn10035(m, b, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[29]))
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
func Fn6297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Z = Fn28009(m, e+16, l1+16, C)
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
	F = *(*int32)(unsafe.Add(a, _consts[31]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[30]))
	af = Fn10008(m, ae, 0, 9032775, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
	R = 25638056
r:
	m.G0 = c + 16
	return R
b:
	ah = Fn11562(m, l0, l1, l2, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	R = ah
	goto r
i:
	U = Fn11774(m, l1)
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
func Fn6305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, n, o, f, p, q, r int32
	var s, t, u int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	i = Fn9565(m, h, 8720096, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[32]))
	if k != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[33]))
	if d == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if o == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, 25551652, q, b+8)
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
	Fn11878(m, c, 8776714, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	e = 0
	Fn11878(m, e, 8604912, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	f = 0
	Fn8929(m, f, 2, 8685738, f)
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
func Fn6373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, d, c, h, e, i, j, k, l, n, o, p, f, q, r, b int32
	g = m.G0
	d = 16
	c = g - d
	m.G0 = c
	if l5 != d {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if h&1 == 0 {
		goto c
	}
	e = 0
	Fn11878(m, e, 8689981, e)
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
	j = *(*int32)(unsafe.Add(a, _consts[32]))
	if j == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if l&1 == 0 {
		goto d
	}
	Fn6320(m, 8462171)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = -1
		goto a
	}
b:
	return 0
f:
	Fn6322(m, 2, 8776889)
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
	p = Fn28022(m, l1+16)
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
	Fn8929(m, 0, 2, 8540894, c)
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
func Fn6399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, d, i, c, j, e, k, l, n, o, p, q, r int32
	var s, t int32
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if g&64 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	d = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	i = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if i == 1 {
		goto e
	}
	e = 1
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(e)
	k = Fn10036(m, 0, 25551784, b, e, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
b:
	p = 0
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(p)
g:
	Fn11805(m, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn6395(m, b)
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
	m.G0 = b + 32
	return r
c:
	d = 6
	goto d
e:
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[37])) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8929(m, c, 2, 8603448, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto g
	}
a:
	return 0
f:
	Fn11805(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
}
func Fn6407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, f, d, g, c, h, i, j, k, l, n, o, p, q, r, e int32
	var s int32
	var t int64
	_ = k
	b = Fn9490(m, l2&-8+24)
	a = m.M
	f = m.ExcPending
	if f != 0 {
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
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+d))) = uint8(g)
	c = Fn11297(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch i - 1 {
	case 0:
		goto f
	default:
	case 6:
		goto g
	}
	n = Fn11266(m, c, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = n
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	e = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	return
a:
	return
d:
	base.MemoryCopy(m, d, l1, l2)
	goto e
f:
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = Fn11309(m, j, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, d, c, o, p int32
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
	if k != 1248 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9468(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn6481(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn9541(m, l, 1, 8749236, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6727(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn6726(m, d-4168)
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
c:
	f = d - 4104
	b = Fn28022(m, f)
	a = m.M
	c = Fn9490(m, b&-8+24)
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
func Fn6765(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn28022(m, e)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	Fn9528(m)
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
	l = Fn11854(m, 0, 8559877, b)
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
func Fn6882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, d, f, k, g, l, h, n, o, p, q, r, s, t, u int32
	var v, e, w, x, i, y, z, A, c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, _consts[39]))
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
	Fn10039(m, g, l0, d, b, 1, l1, h, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn11668(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11805(m, b)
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
	t = Fn6868(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[29]))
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
	y = Fn11668(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto b
}
func Fn7063(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, f, o, d, e, g, p, h, q, r, s, t, i, j int32
	var u, v, w, c, x, y, k, z int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = b - 88
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		goto e
	}
f:
	k = -1
g:
	z = m.G0
	m.G0 = z + 32
	return k
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(b-84)))
	if d < 0 {
		goto a
	}
	e = d * 40
	g = d + 1
h:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(p+e)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+64))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto i
	}
	k = 0
	goto g
a:
	j = *(*int32)(unsafe.Add(a, uint32(b-60)))
	if j == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b-68))))
	if u != 1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = *(*int32)(unsafe.Add(a, uint32(b-36)))
	c = 0
	Fn10039(m, j, v, w, c, c, c, c, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b-68))) = uint8(y)
	goto f
b:
	return 0
i:
	i = g - 1
	if 0 < i {
		e = e - 40
		g = i
		goto h
	}
	goto a
	goto a
}
func Fn7100(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, c, t, K, L, N, O, d, P, u, Q, f, v, R, S, T int32
	var w, U, x, V, y, z, g, W, X, A, j, k, Y, Z, b, B int32
	var aa, ab, l, n, ac, C, o, D, h, i, ad, E, ae, af, F, p int32
	var G, q, r, s, ag, ah, H, ai, e, I int32
	_ = aa
	J = m.G0
	c = J - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 20
	N = Fn9565(m, K, 9069318, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != -1 {
		goto i
	}
j:
	m.G0 = c + 32
	return
b:
	return
i:
	d = t + -64
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if Q == 0 {
		goto k
	}
	Y = Fn7071(m, c+24, d, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == -1 {
		goto l
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+28))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		goto m
	}
	l = B
n:
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(n+(ac|l)<<2)))
	if C == -1 {
		goto o
	}
	o = C + n
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if D == b {
		q = o
		goto e
	}
	h = o
	i = D
p:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ad != l {
		goto c
	}
	if i == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != ae {
		goto c
	}
	af = Fn28009(m, i+16, b+16, E)
	a = m.M
	if af == 0 {
		q = h
		goto e
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F == -1 {
		goto q
	}
	p = F + n
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if G != b {
		h = p
		i = G
		goto p
	}
	q = p
e:
	r = q
f:
	s = base.B2i32(r != 0)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ag&64 != 0 {
		e = s
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	H = ah - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		e = s
		goto a
	}
	Fn9443(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = s
a:
	if e != 0 {
		goto r
	}
	I = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto j
k:
	f = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if R&4 != 0 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x+(V|f)<<2)))
	if y == -1 {
		j = v
		goto d
	}
	z = y
u:
	g = z + x
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if W != f {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if X != 0 {
		goto g
	}
	k = g
h:
	e = base.B2i32(k != 0)
	goto a
d:
	k = j
	goto h
t:
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(f) < uint32(S) {
		goto v
	}
w:
	k = 0
	goto h
v:
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = T + f<<4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if U != 0 {
		j = w
		goto d
	}
	goto w
x:
	j = v
	goto d
g:
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if A != -1 {
		z = A
		goto u
	}
	goto x
l:
	e = 1
	goto a
m:
	aa = Fn11774(m, b)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = ab
	goto n
o:
	r = 0
	goto f
q:
	r = 0
	goto f
r:
	I = 3
	goto s
}
func Fn7153(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = Fn11687(m, d, c)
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
	x = Fn11685(m, b+16, b)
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
func Fn7290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, i, j, k, l, n, o, d, p, q, r int32
	var s, t, u, v, w, x, y int32
	_ = p
	b = *(*int32)(unsafe.Add(a, _consts[41]))
	if b != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[42]))
	if c != 0 {
		goto d
	}
e:
	Fn11320(m, 25554796)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11320(m, 25554932)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9261(m, 8629974)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9261(m, 8625734)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9261(m, 8625881)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn7358(m, 25559104, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[43]))
	if d != 0 {
		goto f
	}
g:
	p = Fn755(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9148(m, 9188279)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9148(m, 8603003)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9148(m, 8596379)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9148(m, 9227750)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9148(m, 8923055)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn9148(m, 8721589)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11320(m, 25564048)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn11320(m, 25563512)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	Fn11320(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		f = *(*int32)(unsafe.Add(a, _consts[41]))
		Fn28045(m, f)
		a = m.M
		goto c
	}
a:
	return 0
d:
	Fn11320(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn28045(m, h)
	a = m.M
	goto e
f:
	Fn28045(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	goto g
}
func Fn7323(m *base.Module, l0 int32) {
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
	Fn9443(m, p)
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
	Fn11215(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	Fn9628(m, b)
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
	Fn11215(m, d)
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
	Fn9443(m, b)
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
	Fn11805(m, l+e)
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
	Fn11600(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
g:
	Fn11600(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7517(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn9547(m, b, n)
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
	Fn9530(m, h, i, 0, k, j)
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
	c = Fn7514(m, f+16, x, q, g, 1)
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
	Fn9529(m, l, -1)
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
	A = Fn8990(m, c+16, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto j
}
func Fn7538(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn9101(m, q, b+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
i:
	m.G0 = b + 16
	return
d:
	Fn9530(m, s, u, 0, r, t)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto i
e:
	i = 1
	j = 0
	Fn9529(m, j, i)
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
	o = Fn9547(m, f, 1)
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
func Fn7654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, e, n, o, b, f, g, p, q, h, r, s, t, d int32
	var u, v, i, j, w int32
	var x int64
	k = 25639280
	l = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[45])) = l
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
	h = *(*int32)(unsafe.Add(a, _consts[45]))
	r = *(*int32)(unsafe.Add(a, _consts[46]))
	if h == r {
		goto d
	}
	d = h
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = v + 16
b:
	i = f - 1
	if i != 0 {
		b = b + (n<<1&8 ^ 24)
		f = i
		goto c
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	w = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (w - j) >> 4
	return 0
d:
	Fn11225(m, k)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[45]))
		d = t
		goto e
	}
	return 0
}
func Fn7720(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn9554(m, l1, c+12, 1)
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
	b = Fn9490(m, d&8+24)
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f&15)+uint32(_consts[47]))))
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
	Fn9535(m, 1, 0, l1)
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
func Fn7750(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn11258(m, l1, 8439335, 4)
	a = m.M
	if d == 0 {
		e = i
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 4 {
		goto c
	}
	t = Fn11642(m, d, 0)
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
func Fn8027(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, i, f, j, b, r, c, s, t, d, e, g, k, l, n, h int32
	var o, p, u int32
	var v int64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if q == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f != 0 {
		goto b
	}
c:
	b = Fn9482(m, 4088)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	d = b
	e = 0
g:
	g = d + 8
	k = e
h:
	l = 4
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g+k<<(uint(l)%32))+8)) = n
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	o = h + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(g+h<<(uint(l)%32))+12)) = n
	if h < e {
		k = o
		goto h
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	p = g + e<<4
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(p))) = v
a:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j < 255 {
		d = f
		e = j
		goto g
	}
	goto c
d:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	goto f
}
func Fn8173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, e, j, k, l, b, n, f, o, d, p, q, r, g, s, c int32
	var t, u, v, w, x, y, z, A, B, C, D, h int32
	_, _, _ = u, x, C
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn11648(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn8295(m, l0, f, f+o)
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
	Fn9443(m, b)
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
	z = *(*int32)(unsafe.Add(a, _consts[49]))
	if z != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[50]))
	C = Fn9987(m, B, 8448208, 0)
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
	j = Fn8295(m, l0, e, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = j
		goto c
	}
a:
	return 0
f:
	w = *(*int32)(unsafe.Add(a, _consts[48]))
	x = Fn9987(m, w, 8923153, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, _consts[48]))
	u = Fn9987(m, t, 8439076, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
h:
	Fn9518(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, t, d, k, l, u, g, v, w, x, y, z, e, b, j, A int32
	var B, C, n, o, p, f, h, D, q, E, F, G, H, r, I, J int32
	var K, s, c int32
	_ = u
	i = 23096680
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
	u = 23096680
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[51]))
	if v == 0 {
		e = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[52]))
	if w == 0 {
		e = g
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[53]))
	if x == 0 {
		e = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	if y == 0 {
		e = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[55]))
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
	F = *(*int32)(unsafe.Add(a, _consts[55]))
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
	J = Fn8233(m, l0 - -64, d+8, i)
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
	r = Fn8263(m, l0, i)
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
func Fn8296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, t, d, k, l, u, g, v, w, x, y, z, e, b, j, A int32
	var B, C, n, o, p, f, h, D, q, E, F, G, H, r, I, J int32
	var K, s, c int32
	_ = u
	i = 23096680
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
	u = 23096680
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[51]))
	if v == 0 {
		e = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[52]))
	if w == 0 {
		e = g
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[53]))
	if x == 0 {
		e = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	if y == 0 {
		e = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[55]))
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
	F = *(*int32)(unsafe.Add(a, _consts[55]))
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
	J = Fn8233(m, l0+56, d+8, i)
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
	r = Fn8263(m, l0, i)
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
func Fn8356(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, g, h, p, i, b, e, d, q, j, r, s, c, t, k int32
	var l, f, u, v, w, x, y, z, A, B, C int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, r, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	C = m.G0
	m.G0 = C + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t == 47 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, A, c, b-c+1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p)+36))
	b = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(b) <= uint32(e) {
		c = b
		goto c
	}
	d = b
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q == 60 {
		c = d
		goto c
	}
	j = d - 1
	if uint32(e) < uint32(j) {
		d = j
		goto g
	}
	c = e
	goto c
a:
	return
f:
	k = b - c
	l = k + 1
	f = Fn9500(m, c, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 62
	*(*uint8)(unsafe.Add(a, uint32(f+k))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[x].(func(*base.Module, int32, int32, int32))(m, w, f, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = 25634988
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto l
	}
	p = D
m:
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	W = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Z = Fn28009(m, h+16, l1+16, G)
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
	aa = Fn11592(m, l0, l1, l2, l3)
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
	ad = Fn8409(m, l0-16, u, b)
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
	Fn11805(m, b)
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
	if K != 25634988 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if C == 0 {
		goto h
	}
	u = C
	goto d
t:
	L = 25634988
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto u
	}
	j = v
v:
	k = *(*int32)(unsafe.Add(a, _consts[56]))
	P = *(*int32)(unsafe.Add(a, _consts[57]))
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
	S = Fn28009(m, e+16, l1+16, y)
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
	*(*int32)(unsafe.Add(a, uint32(l3))) = 25634988
	u = B
	goto d
u:
	N = Fn11774(m, l1)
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
	U = Fn11774(m, l1)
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
	af = Fn11668(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = af
	goto b
}
func Fn8462(m *base.Module, l0 int32) int32 {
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
	Fn9443(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	Fn9443(m, l0)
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
	n = Fn27593(m, f)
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
	Fn27612(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn27734(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	Fn8929(m, 0, 2, 8570013, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto k
g:
	Fn28045(m, b)
	a = m.M
	goto b
}
func Fn8564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, i, j, e, q, r, s, t, c, u, d, f, g, k, l int32
	var n, o, p int32
	var v, w int64
	b = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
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
	s = Fn9491(m, j, e)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if u != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[60]))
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
	q = Fn9497(m, j, e)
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
func Fn8616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if i != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[60]))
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
func Fn8677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, c, f, d, p, g, e, q, h, r int32
	var s, t, u, v, w, x, y int32
	var z, A int64
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+696))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, b+692)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[61])))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if f != 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[60]))
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == p {
		goto c
	}
	g = d + c<<3
	z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = z + 1
c:
	if f == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if e == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == q {
		goto a
	}
	h = e + c<<3
	A = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = A + 1
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+856))
	s = *(*int32)(unsafe.Add(a, uint32(r)+180))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = m.G0
	m.G0 = y + 32
	return t
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn8752(m *base.Module, l0 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, _consts[62]))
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
func Fn8848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	f = Fn9240(m, r, e, b)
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
	l = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if l != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[60]))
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
func Fn8903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto c
	}
	Fn11412(m, 23123088, l1, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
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
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(f)
	g = *(*int32)(unsafe.Add(a, _consts[64]))
	m.T0[g].(func(*base.Module, int32))(m, 25492312)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[i].(func(*base.Module, int32))(m, 25492056)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[k].(func(*base.Module, int32))(m, 25492596)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8833(m, 25635300, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn11260(m, 25635320, 4, 0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[67])) = p
	Fn8724(m, 25492400)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn8724(m, 25492360)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn8724(m, 25491780)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn8724(m, 25491824)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn8724(m, 25491868)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn8724(m, 25491912)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn11260(m, 25635368, 3, 0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9071(m *base.Module, l0 int32) int32 {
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
	b = *(*int32)(unsafe.Add(a, _consts[68]))
	if b == 0 {
		goto b
	}
	c = 71
	d = Fn28014(m, b, c)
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
	r = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, 1, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
i:
	z = Fn11293(m, 25638224, l0, 25635688)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[71]))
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if t == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[71]))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	k = u - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[71]))
	Fn11804(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = Fn11261(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = 775
	*(*int32)(unsafe.Add(a, _consts[71])) = x
	goto i
e:
	e = d
	goto f
g:
	f = 103
	g = Fn28014(m, b, f)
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
func Fn9073(m *base.Module, l0 int32) int32 {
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
	b = *(*int32)(unsafe.Add(a, _consts[68]))
	if b == 0 {
		goto b
	}
	c = 67
	d = Fn28014(m, b, c)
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
	r = *(*int32)(unsafe.Add(a, _consts[72]))
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, 2, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
i:
	z = Fn11293(m, 25638224, l0, 25635704)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[75]))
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if t == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[75]))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	k = u - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn11804(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = Fn11261(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = 775
	*(*int32)(unsafe.Add(a, _consts[75])) = x
	goto i
e:
	e = d
	goto f
g:
	f = 99
	g = Fn28014(m, b, f)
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
func Fn9262(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if j == 0 {
		goto e
	}
	n = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	x = Fn11291(m, n, l0, b)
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
	k = Fn9467(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = k
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	l = 0
	Fn11260(m, k, s, l, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn11328(m, u, 25636976, 0)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = *(*int32)(unsafe.Add(a, _consts[76]))
		n = w
		goto f
	}
a:
	return 0
g:
	o = 0
	goto h
}
func Fn9320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var I, J, K, u, c, v, g, L, w, N, O, k, l, P, Q, av int32
	var R, S, T, U, x, d, y, h, V, z, W, X, n, o, Y, Z int32
	var aw, aa, ab, ac, ad, A, e, B, i, ae, C, af, ag, p, q, ah int32
	var ai, ax, aj, ak, al, am, an, D, f, E, j, ao, F, ap, aq, r int32
	var s, ar, as, ay, at, t, az, aA, aB, aC, b, aD, au, aE, aF, G int32
	var H, aG int64
	I = 8630524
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
		t = 23128328
		goto b
	}
	S = 8630429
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
		t = 23128364
		goto b
	}
	ab = 8417082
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
		t = 23128400
		goto b
	}
	ak = 0
	al = 8767216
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
	t = 23128436
b:
	if l4 != 0 {
		goto B
	}
	aB = Fn9465(m)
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
	aG = int64(*(*int32)(unsafe.Add(a, _consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	au = Fn9233(m, t, b, l4, 9227529)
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
	Fn9443(m, b)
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
	az = Fn9441(m, 32)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		b = az
		goto C
	}
f:
	return 0
D:
	Fn28045(m, b)
	a = m.M
	goto E
}
func Fn9422(m *base.Module, l0 int32, l1 int32) {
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
	Fn9421(m, l0, l1)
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
	Fn11178(m, b)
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
	Fn11627(m, l0, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn9544(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		e = 8477100
		goto a
	}
	if c&1 != 0 {
		e = 8876096
		goto a
	}
	if c&268435456 != 0 {
		goto e
	}
	h = 8514011
f:
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn11872(m, l0, 9241939, b+16)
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
		d = 8477100
		goto c
	}
	if c&1 != 0 {
		d = 8876096
		goto c
	}
	if c&268435456 != 0 {
		goto h
	}
	g = 8514011
i:
	d = g
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11872(m, l0, 9034892, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto g
h:
	g = 8691348
	goto i
b:
	return
e:
	h = 8691348
	goto f
}
func Fn9583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, e, A, o, B, p, g, C, h, d, q, i, r, j, s int32
	var k, t, u, v, l, D, w, n, x, y, f, E, c, F, G, H int32
	var I, J int32
	_, _ = G, I
	z = m.G0
	b = z - 32
	m.G0 = b
	e = Fn9490(m, l4&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if l4 != 0 {
		goto d
	}
e:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+o))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < g {
		goto b
	}
	if g <= 47 {
		goto f
	}
g:
	h = b + 28
	d = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = base.B2i32(q == 45)
	r = l1 + i
	j = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(j == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		c = d
		goto a
	}
	s = l2 - i
	if 10 < s {
		c = d
		goto a
	}
	if base.B2i32(s == 10)&base.B2i32(51 <= j) != 0 {
		c = d
		goto a
	}
	k = j - 48
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	if q == 45 {
		goto h
	}
	t = 1
i:
	if l2 != t {
		goto j
	}
	f = k
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E == 45 {
		goto l
	}
	if f < 0 {
		c = d
		goto a
	}
m:
	c = 1
a:
	if c == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = Fn11310(m, p, F, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
n:
	m.G0 = b + 32
	return
c:
	return
d:
	base.MemoryCopy(m, o, l3, l4)
	goto e
b:
	I = Fn11300(m, p, l1, l2, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	goto n
f:
	if g != 45 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((C-58)&255) < 246 {
		goto b
	}
	goto g
h:
	t = 2
	goto i
j:
	u = i ^ -1 + l2
	v = k
	l = r + 1
o:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	w = (D - 48) & 255
	if 9 < uint32(w) {
		c = d
		goto a
	}
	n = v*10 + w
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	x = 1
	y = u - x
	if y != 0 {
		u = y
		v = n
		l = l + x
		goto o
	}
	f = n
	goto k
l:
	if f-1 < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0 - f
	goto m
}
func Fn9656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, c, i, j, k, d, b, l, e, f, n, o, p, q, r, s int32
	var g, t int32
	_, _ = i, p
	h = m.G0
	c = h - 16
	m.G0 = c
	i = 25638380
	j = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	k = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, _consts[79])) = l0
	if k&64 != 0 {
		goto c
	}
	d = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	b = Fn9490(m, l3&-8+24)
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
	Fn9443(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[79])) = j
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
func Fn9674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var j, d, g, e, h, i, f, c, k, b, l, n int32
	j = l0
	d = *(*int32)(unsafe.Add(a, _consts[80]))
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
	c = Fn9490(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[80])) = c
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
	n = *(*int32)(unsafe.Add(a, _consts[81]))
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
func Fn9681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, g, e, h, i, f, c, p, b, q, r, j, k, l, n int32
	var s int32
	o = l0
	d = *(*int32)(unsafe.Add(a, _consts[80]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 32 <= uint32(g-e) {
		goto a
	}
	h = 48
	i = g - d
	if uint32(i) <= uint32(h) {
		goto b
	}
	f = i
c:
	c = Fn9490(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[80])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + f
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 48
	b = c + 16
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(q)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(o)
	if l1 != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	return b
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 32
	b = e
	goto e
b:
	f = h
	goto c
d:
	return 0
f:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if r&65534 == 64 {
		goto g
	}
	j = 4
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	l = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(k) < uint32(l) {
		goto i
	}
	n = l
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	return b
g:
	j = 20
	goto h
i:
	n = k
	goto j
}
func Fn9708(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = Fn11745(m, l0, d, 0)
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
	Fn9694(m, l0, l1, 0, l2)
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
	y = Fn11745(m, l0, h, 0)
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
	Fn9705(m, l0, l1, l2)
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
func Fn9722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, s, b, h, i, t, d, e, j, k, u, l, n, o, p, v int32
	var q, f, w, r, c, x, y, z, A, B int32
	g = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto d
	}
	if h == 0 {
		c = 1
		goto a
	}
	d = l0 + 48
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if e == 6 {
		goto e
	}
	j = 1
	if e == j {
		c = e
		goto a
	}
	k = Fn9547(m, d, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if k != 0 {
		f = k
		goto c
	}
	l = 9
	n = d
	o = j
	p = 5
f:
	Fn9530(m, l, o, 0, p, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
g:
	m.G0 = b + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	x = *(*int32)(unsafe.Add(a, _consts[82]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, _consts[31]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+112))
	Fn9650(m, x, y, A, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if w&64 != 0 {
		goto h
	}
	r = 262
i:
	c = r
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 0 {
		c = 1
		goto a
	}
	f = q
	goto c
d:
	i = 1
	Fn9529(m, 0, i)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		l = i
		n = g
		o = g
		p = 0
		goto f
	}
b:
	return
h:
	r = 6
	goto i
}
func Fn9748(m *base.Module, l0 int32, l1 int32) {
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
	Fn11878(m, e, 8434305, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
d:
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+27)))
	if o&2 == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = u
		goto a
	}
	b = Fn10026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	Fn11878(m, 0, 8403329, c)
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
	Fn9443(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
e:
	Fn28045(m, b)
	a = m.M
	goto a
}
func Fn9827(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, d, l, n, o, c, e, p, f, q, b, r, g int32
	var s, t, u, v int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	Fn11604(m, l0)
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
	Fn11215(m, b)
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
	Fn9443(m, c)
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
	Fn11621(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
i:
	Fn11626(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto j
h:
	Fn28045(m, c)
	a = m.M
	goto b
g:
	Fn11600(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9828(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn11590(m, l0, l1)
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
func Fn9885(m *base.Module, l0 int32) {
	a := m.M
	var h, w, x, y, z, b, A, i, j, k, f, l, B, C, D, c int32
	var g, n, E, o, F, G, H, e, p, q, I, r, J, s, d, K int32
	var t, L, u, N, O, P, Q, v, R, S, T int32
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if h != 64 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if x != 6 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	b = Fn9884(m, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, _consts[31]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+260))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if i == f {
		goto f
	}
	c = i
	g = j
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)+264))
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if E == c {
		goto h
	}
	e = c
	p = g
i:
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if I != e {
		goto j
	}
	r = 16
	J = Fn11678(m, b+r, e, q+r, e)
	a = m.M
	if J != 0 {
		goto k
	}
	s = 3
l:
	d = s
b:
	if d == 3 {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if K == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	u = L - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11804(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = d << 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(Q)
	if P&64 != 0 {
		goto n
	}
	v = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	return
m:
	Fn11874(m, 64, 8505761, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11874(m, 64, 8826403, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn11874(m, 64, 8666630, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if h == 71 {
		goto p
	}
	Fn11874(m, 64, 8666729, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	l = 16
	B = Fn11678(m, b+l, f, k+l, f)
	a = m.M
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, _consts[31]))
		D = *(*int32)(unsafe.Add(a, uint32(b)+12))
		c = D
		g = C
		goto g
	}
	d = 1
	goto b
h:
	o = 16
	F = Fn11678(m, b+o, c, n+o, c)
	a = m.M
	if F != 0 {
		G = *(*int32)(unsafe.Add(a, _consts[31]))
		H = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = H
		p = G
		goto i
	}
	d = 2
	goto b
j:
	d = 0
	goto b
k:
	s = 0
	goto l
n:
	v = 6
	goto o
}
func Fn9997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, h, B, C, l, c, b, D, n, E, i, j, o, p, q, d int32
	var r, e, s, t, F, G, u, v, H, I, f, J, w, x, y, K int32
	var k, z, L, g, N int32
	var O int64
	A = m.G0
	h = A - 16
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b = *(*int32)(unsafe.Add(a, _consts[83]))
	if c != b {
		goto d
	}
	u = b
	v = l
e:
	H = *(*int32)(unsafe.Add(a, _consts[31]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+108))
	f = Fn9659(m, u, v, I, 0, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w&65280 == 0 {
		g = f
		goto b
	}
	if w&255 == 10 {
		goto g
	}
	k = f
h:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
	g = k
b:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
i:
	m.G0 = h + 16
	return
c:
	Fn9528(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto i
	}
f:
	return
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto j
	}
	q = c
k:
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(d == b)
	if d == b {
		e = r
		goto a
	}
	if d != 0 {
		q = d
		goto k
	}
	e = r
a:
	s = e
l:
	if s&1 != 0 {
		goto m
	}
	t = 25640016
n:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = F
	v = G
	goto e
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if n == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+288))
	i = E
	j = n - 1
p:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		e = p
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	e = p
	goto a
o:
	s = 0
	goto l
m:
	t = 25639892
	goto n
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = x + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if K == 0 {
		g = y
		goto b
	}
	k = y
	goto h
}
func Fn9998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, h, B, C, l, c, b, D, n, E, i, j, o, p, q, d int32
	var r, e, s, t, F, G, u, v, H, I, f, J, w, x, y, K int32
	var k, z, L, g, N int32
	var O int64
	A = m.G0
	h = A - 16
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b = *(*int32)(unsafe.Add(a, _consts[83]))
	if c != b {
		goto d
	}
	u = b
	v = l
e:
	H = *(*int32)(unsafe.Add(a, _consts[31]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+124))
	f = Fn9659(m, u, v, I, 0, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w&65280 == 0 {
		g = f
		goto b
	}
	if w&255 == 10 {
		goto g
	}
	k = f
h:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
	g = k
b:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
i:
	m.G0 = h + 16
	return
c:
	Fn9528(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto i
	}
f:
	return
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto j
	}
	q = c
k:
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(d == b)
	if d == b {
		e = r
		goto a
	}
	if d != 0 {
		q = d
		goto k
	}
	e = r
a:
	s = e
l:
	if s&1 != 0 {
		goto m
	}
	t = 25640016
n:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = F
	v = G
	goto e
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if n == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+288))
	i = E
	j = n - 1
p:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		e = p
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	e = p
	goto a
o:
	s = 0
	goto l
m:
	t = 25639892
	goto n
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = x + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if K == 0 {
		g = y
		goto b
	}
	k = y
	goto h
}
func Fn9999(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, h, B, C, l, c, b, D, n, E, i, j, o, p, q, d int32
	var r, e, s, t, F, G, u, v, H, I, f, J, w, x, y, K int32
	var k, z, L, g, N int32
	var O int64
	A = m.G0
	h = A - 16
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b = *(*int32)(unsafe.Add(a, _consts[83]))
	if c != b {
		goto d
	}
	u = b
	v = l
e:
	H = *(*int32)(unsafe.Add(a, _consts[31]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+116))
	f = Fn9659(m, u, v, I, 0, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w&65280 == 0 {
		g = f
		goto b
	}
	if w&255 == 10 {
		goto g
	}
	k = f
h:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
	g = k
b:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
i:
	m.G0 = h + 16
	return
c:
	Fn9528(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto i
	}
f:
	return
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto j
	}
	q = c
k:
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(d == b)
	if d == b {
		e = r
		goto a
	}
	if d != 0 {
		q = d
		goto k
	}
	e = r
a:
	s = e
l:
	if s&1 != 0 {
		goto m
	}
	t = 25640016
n:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = F
	v = G
	goto e
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if n == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+288))
	i = E
	j = n - 1
p:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		e = p
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	e = p
	goto a
o:
	s = 0
	goto l
m:
	t = 25639892
	goto n
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = x + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if K == 0 {
		g = y
		goto b
	}
	k = y
	goto h
}
func Fn10004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, h, B, C, l, c, b, D, n, E, i, j, o, p, q, d int32
	var r, e, s, t, F, G, u, v, H, I, f, J, w, x, y, K int32
	var k, z, L, g, N int32
	var O int64
	A = m.G0
	h = A - 16
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b = *(*int32)(unsafe.Add(a, _consts[83]))
	if c != b {
		goto d
	}
	u = b
	v = l
e:
	H = *(*int32)(unsafe.Add(a, _consts[31]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+104))
	f = Fn9659(m, u, v, I, 1, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w&65280 == 0 {
		g = f
		goto b
	}
	if w&255 == 10 {
		goto g
	}
	k = f
h:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
	g = k
b:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
i:
	m.G0 = h + 16
	return
c:
	Fn9528(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto i
	}
f:
	return
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto j
	}
	q = c
k:
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(d == b)
	if d == b {
		e = r
		goto a
	}
	if d != 0 {
		q = d
		goto k
	}
	e = r
a:
	s = e
l:
	if s&1 != 0 {
		goto m
	}
	t = 25640016
n:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = F
	v = G
	goto e
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if n == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+288))
	i = E
	j = n - 1
p:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		e = p
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	e = p
	goto a
o:
	s = 0
	goto l
m:
	t = 25639892
	goto n
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = x + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if K == 0 {
		g = y
		goto b
	}
	k = y
	goto h
}
func Fn10006(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = 8514493
a:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if d&268435456 != 0 {
		goto j
	}
	h = 8940833
k:
	Fn11874(m, 1, h, b)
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
	e = 8477682
	goto a
h:
	e = 8876335
	goto a
i:
	e = 8693426
	goto a
j:
	h = 9037566
	goto k
l:
	return 0
}
func Fn10058(m *base.Module, l0 int32) {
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
	E = Fn28009(m, g+16, d+16, v)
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
	I = Fn11292(m, i, H, b)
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
func Fn10071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, g, h, c, d, s, t, e, u, v, i, j, k, f, l int32
	var n, o, w, x, y, z, p, q, A int32
	r = m.G0
	b = r - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[79]))
	if g == 0 {
		goto b
	}
	f = g
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l&4096 == 0 {
		goto d
	}
	o = 9231391
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if f == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = 9294284
	q = z + 16
g:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	*(*int32)(unsafe.Add(a, uint32(b+16))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn11878(m, 0, 8559452, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	m.G0 = b + 32
	return
b:
	h = *(*int32)(unsafe.Add(a, _consts[5]))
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
	n = 9231404
p:
	o = n
	goto e
o:
	n = 8401865
	goto p
f:
	p = 8817037
	q = 9357320
	goto g
h:
	return
}
func Fn10259(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn10258(m, l0, l1, c, b)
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
	q = Fn10258(m, l0, l1, c, b)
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
func Fn10265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, c, f, g, k, l, n, h, o, p, q, r, s int32
	var t, u, v, w, d, e float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + j
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n <= l {
		goto c
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = 3
	return l1 + 28
a:
	r = Fn10258(m, l0, l1, c, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	return r
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 2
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
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	d = v
	e = w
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(k)
	e = t
	goto b
i:
	if h != 4 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	d = u
	e = base.F64_convert_i32_s(o)
	goto b
g:
	return 0
}
func Fn10270(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn10269(m, l0, l1, c, b)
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
func Fn10273(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn10269(m, l0, l1, c, b)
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
func Fn10276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, c, f, g, k, l, n, h, o, p, q, r, s int32
	var t, u, v, w, d, e float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + j
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n < l {
		goto c
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = 3
	return l1 + 28
a:
	r = Fn10269(m, l0, l1, c, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	return r
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 2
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
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(b)))
	d = v
	e = w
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(k)
	e = t
	goto b
i:
	if h != 4 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	d = u
	e = base.F64_convert_i32_s(o)
	goto b
g:
	return 0
}
func Fn10287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, b, l, n, f, o, p, q, r, h, s, e, t, d int32
	var u, i, v, w, x, g, y, z int32
	var A, B int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if l == 0 {
		g = b
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n == 10 {
		goto d
	}
	e = b
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = A
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&-1008 != 0 {
		goto a
	}
	Fn11215(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
b:
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(g))) = B
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o != 0 {
		goto g
	}
	h = f + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if s == 0 {
		g = h
		goto b
	}
	e = h
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn10108(m, b, c, 2, int32(uint32(q)>>31))
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
c:
	return 0
f:
	Fn11804(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn10295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, b, f, i, j, k, l, n, o, p, q, r, s, t, e int32
	var u, v, w, g, x, y, z, d int32
	h = m.G0
	c = h - 16
	m.G0 = c
	b = l1
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if f != 4 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	e = i
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u&4 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(v) <= uint32(e) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = w + e<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if x != 0 {
		d = g
		goto a
	}
c:
	y = Fn11312(m, l0, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = y
a:
	m.G0 = c + 16
	return d
g:
	o = Fn10098(m, l0, b, c+8, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	switch o - 4 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	d = 0
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	b = n + 8
	goto d
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = Fn11297(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
	goto a
e:
	switch f - 6 {
	case 0:
		goto k
	default:
		goto g
	case 4:
		goto j
	}
b:
	return 0
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = t
	goto f
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = Fn11297(m, l0, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = r
	goto a
}
func Fn10399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, r, f, g, h, s, t, i, u, c, v, w, j, x int32
	var y, d, z, k, A, l, B, C, D, e, E, n, F, o, G, H int32
	var I int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q == 12 {
		goto d
	}
	f = b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + g
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if s != 0 {
		goto f
	}
	Fn10105(m, g, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 25638056
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 12 {
		goto h
	}
	j = c
i:
	Fn10397(m, f, i, j, l1, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if z == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if E == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	o = F - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	return I + 56
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	f = r
	goto e
f:
	i = h
	goto g
a:
	return 0
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	j = w
	goto i
}
func Fn10570(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn11650(m, c)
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
	Fn9443(m, b)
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
	Fn11804(m, A)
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
func Fn10890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, d, j, f, k, l, c, n, o, e, p, g int32
	var q int64
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch i {
	case 0:
		goto b
	default:
	case 10:
		goto c
	}
	c = Fn9465(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	e = c
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	return l1 + 28
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	e = l
	goto a
b:
	d = Fn9465(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
		e = d
		goto a
	}
d:
	return 0
}
func Fn10891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, b, e, j, c, k, l, n, o, f, p, d, q, r int32
	var s, t, u, v, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+128))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(h+i<<2)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	n = Fn11291(m, l, k, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn9851(m, v, b, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	return x + 28
a:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if f != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
b:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if s == 1 {
		goto h
	}
c:
	m.G0 = c + 16
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11615(m, b, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, s, c, t, u, f, v, w, e, x, y, j, k, z, l int32
	var n, A, B, C, o, b, D, E, g, h, F, i, G, p, H, q int32
	var I, J, K int32
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 8 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j == 10 {
		goto f
	}
	l = c
	n = j
g:
	switch n&255 - 2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8, 9, 13, 15:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 14:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	default:
		o = 8710982
	}
w:
	b = o
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11880(m, 8679792, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + E
	h = 0
c:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if G == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	q = H - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	return K + 28
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	e = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		g = f
		h = 6
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	g = f
	h = 262
	goto c
u:
	o = 8705109
	goto w
i:
	b = 8780740
	goto a
h:
	b = 8800673
	goto a
p:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b = 8493992
	goto a
t:
	b = 8896023
	goto a
s:
	b = 8891287
	goto a
m:
	b = 8414685
	goto a
r:
	b = 8839066
	goto a
q:
	b = 8839331
	goto a
o:
	b = 8869551
	goto a
l:
	b = 8758555
	goto a
k:
	b = 8494133
	goto a
j:
	b = 8459864
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b = C + 16
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	n = z
	goto g
b:
	return 0
}
func Fn11447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, j, k, e, l, n, o, b, p, q, r, f, s, t, u int32
	var c, v, w, g, x, h int32
	var y, z int64
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if i == 0 {
		goto a
	}
	d = 25639280
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[45])) = j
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
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	x = *(*int32)(unsafe.Add(a, _consts[45]))
	h = (x - g) >> 4
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 48
	h = 1
	goto f
b:
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	l = *(*int32)(unsafe.Add(a, _consts[46]))
	if e == l {
		goto g
	}
	b = e
h:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	q = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = q + 16
	goto c
g:
	Fn11225(m, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[45]))
		b = o
		goto h
	}
i:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, _consts[45]))
	s = *(*int32)(unsafe.Add(a, _consts[46]))
	if f == s {
		goto j
	}
	c = f
k:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	w = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = w + 16
	goto e
j:
	Fn11225(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[45]))
	c = u
	goto k
}
func Fn11461(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[86]))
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
	Fn11872(m, 8192, 9228436, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[29]))
	if y == 0 {
		d = g
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Fn10010(m, 8837084, b)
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
func Fn11525(m *base.Module, l0 int32) {
	a := m.M
	var f, g, q, h, i, j, k, c, l, r, s, t, u, b, d, n int32
	var e, o, v, p, w int32
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(g)
	q = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	h = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, _consts[90]))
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
	t = Fn9490(m, l)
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
	r = Fn9441(m, l)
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
func Fn11623(m *base.Module, l0 int32, l1 int32) {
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
	Fn9443(m, b)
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
	Fn9443(m, d)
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
	Fn11623(m, c+8, l1)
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
	Fn28045(m, d)
	a = m.M
	goto a
d:
	Fn28045(m, b)
	a = m.M
	goto a
}
func Fn11908(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[91]))
	if g != 0 {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, _consts[92]))
	c = l1
	d = l0
h:
	i = *(*int32)(unsafe.Add(a, _consts[93]))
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
	e = Fn27978(m, d, 1, k, b)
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
	*(*int32)(unsafe.Add(a, _consts[94])) = 255
	Fn8950(m)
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
	A = Fn27949(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if A == 0 {
		f = l
		goto c
	}
	Fn27950(m, b)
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
func Fn12179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	k = Fn28015(m, i, j)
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
func Fn12191(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 8778
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	j = i
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 8779
	goto f
g:
	return 0
h:
	k = -3
	goto i
}
func Fn12200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[95]))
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
	l = *(*int32)(unsafe.Add(a, _consts[95]))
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
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
d:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn12252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var d, i, s, j, e, a, f, t, k, u, g, h, l, n, o, p int32
	var q, r, c int32
	d = -1
	if l4 == 0 {
		c = d
		goto a
	}
	if l2 == 0 {
		c = d
		goto a
	}
	if l1 == 0 {
		c = d
		goto a
	}
	if l3 == 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < i {
		goto c
	}
	l = l3
	n = l1
d:
	o = n - l1
	p = l
	q = o
	r = o
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = q
	*(*int32)(unsafe.Add(b, uint32(l4))) = p - l3
	c = r
a:
	return c
b:
	p = e
	q = a - l1
	r = -3
	goto e
c:
	s = *(*int32)(unsafe.Add(b, uint32(l2)))
	j = l1 + s
	e = l3
	a = l1
f:
	f = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if 0 <= f {
		goto g
	}
	if j-a < 2 {
		goto b
	}
	t = f & 191
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(t)
	k = 192
	u = int32(uint32(f&k)>>6) | k
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(u)
	g = a + 2
h:
	h = e + 1
	if uint32(h) < uint32(l3+i) {
		e = h
		a = g
		goto f
	}
	l = h
	n = g
	goto d
g:
	if uint32(j) <= uint32(a) {
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(f)
	g = a + 1
	goto h
}
func Fn12271(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, c, k, l, d, n, o, e, p, q, f, r, s, g int32
	var t, u, v int32
	var b int64
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto m
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
b:
	v = m.G0
	m.G0 = v + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	return
g:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[n].(func(*base.Module, int32))(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto h
i:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[p].(func(*base.Module, int32))(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto j
k:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[r].(func(*base.Module, int32))(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto l
m:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	m.T0[t].(func(*base.Module, int32))(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, n, o, f, p, q, g, c, h, r, i, j, k, s, t int32
	var u, l, v, e int32
	d = 0
	if l1 < d {
		e = d
		goto b
	}
	b = Fn12423(m)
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
	k = Fn12415(m, b, l0, l1, 2)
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
	Fn12422(m, b)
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
	Fn12222(m, g, 0)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
h:
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = 8834
	goto j
f:
	t = Fn12383(m, b, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = t
	goto g
}
func Fn12387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn12380(m, l0)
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
	j = Fn12415(m, l0, l1, l2, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	r = Fn12383(m, l0, j)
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
	Fn12222(m, f, 0)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
g:
	goto e
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = 8834
	goto i
f:
	return 0
}
func Fn12439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, Q, g, R, c, S, T, U, V, W, X, d, e, b, Y, Z int32
	var p, q, r, s, aa, t, u, v, ab, l, ac, w, x, y, ad, z int32
	var A, B, ae, i, h, C, D, E, F, af, G, H, I, ag, j, k int32
	var ah, ai, J, K, L, aj, N, O, P, ak, n, f int32
	o = 0
	Q = m.G0
	g = Q - 16
	m.G0 = g
	if l0 == o {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if R == 0 {
		goto r
	}
s:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y != 1 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if Z == 2 {
		goto t
	}
	if b == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if x == 0 {
		goto i
	}
	y = Fn12297(m, x, l1)
	a = m.M
	if y != 0 {
		i = y
		goto j
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ad == 1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if A == 0 {
		goto c
	}
	B = Fn12297(m, A, l1)
	a = m.M
	if B != 0 {
		i = B
		goto j
	}
c:
	ae = Fn12234(m, l1)
	a = m.M
	i = ae
j:
	if i != 0 {
		f = i
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = C
	if h == C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if D == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+48))
	if E == 0 {
		goto k
	}
	F = Fn12297(m, E, l1)
	a = m.M
	if F != 0 {
		j = F
		goto l
	}
k:
	af = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if af == 1 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if G == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+48))
	if H == 0 {
		goto d
	}
	I = Fn12297(m, H, l1)
	a = m.M
	if I != 0 {
		j = I
		goto l
	}
d:
	ag = Fn12234(m, l1)
	a = m.M
	j = ag
l:
	if j != 0 {
		goto u
	}
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = 1
	f = j
b:
	m.G0 = g + 16
	return f
q:
	f = o
	goto b
r:
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch S - 97 {
	case 0:
		goto w
	default:
		d = c
	case 6:
		goto x
	case 11:
		goto y
	case 16:
		goto z
	}
a:
	e = d
e:
	if e != 0 {
		f = e
		goto b
	}
	goto s
z:
	X = Fn12692(m, l1, 8454078)
	a = m.M
	if X == 0 {
		d = c
		goto a
	}
	d = 25498320
	goto a
w:
	V = Fn12692(m, l1, 8628297)
	a = m.M
	if V != 0 {
		goto A
	}
	W = Fn12692(m, l1, 8523330)
	a = m.M
	if W == 0 {
		d = c
		goto a
	}
	e = 25498240
	goto e
x:
	U = Fn12692(m, l1, 8479061)
	a = m.M
	if U == 0 {
		d = c
		goto a
	}
	e = 25498080
	goto e
y:
	T = Fn12692(m, l1, 8473308)
	a = m.M
	if T == 0 {
		d = c
		goto a
	}
	e = 25498000
	goto e
A:
	e = 25498160
	goto e
h:
	if b == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if J == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if K == 0 {
		goto m
	}
	L = Fn12297(m, K, l1)
	a = m.M
	if L != 0 {
		n = L
		goto n
	}
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aj == 1 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if N == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+48))
	if O == 0 {
		goto f
	}
	P = Fn12297(m, O, l1)
	a = m.M
	if P != 0 {
		n = P
		goto n
	}
f:
	ak = Fn12234(m, l1)
	a = m.M
	n = ak
n:
	f = n
	goto b
t:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if b == p {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if q == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if r == 0 {
		goto o
	}
	s = Fn12297(m, r, l1)
	a = m.M
	if s != 0 {
		l = s
		goto p
	}
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aa == 1 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if u == 0 {
		goto g
	}
	v = Fn12297(m, u, l1)
	a = m.M
	if v != 0 {
		l = v
		goto p
	}
g:
	ab = Fn12234(m, l1)
	a = m.M
	l = ab
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = 1
	f = l
	goto b
u:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	Fn12393(m, l0, 1, 103, 3, l1, k, k, k, 9306323, g)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto v
	}
	return 0
}
func Fn12567(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = Fn12569(m, l0, e)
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
	E = Fn12569(m, l0, c)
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
	F = *(*int32)(unsafe.Add(a, _consts[1]))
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
	L = Fn12571(m, f, A)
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
	J = Fn12688(m, f, A)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto i
	}
	k = J
	goto t
}
func Fn12663(m *base.Module, l0 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[1]))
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
	r = Fn12664(m, l0)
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
	Fn12202(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto m
n:
	Fn12251(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto o
p:
	Fn12202(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto q
}
func Fn12829(m *base.Module, l0 int32) int32 {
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
	n = Fn12225(m, u, l, -1)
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
	Fn12269(m, e, e, e, 1, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = Fn12225(m, q, 9213899, -1)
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
	Fn12269(m, d, d, d, 1, d)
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
	Fn12391(m, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
h:
	Fn12391(m, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn13021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn13013(m, l0, l1, 3069, 2, l, f, f, 9342586, c)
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
	w = Fn13016(m, l0, d, l3, l4)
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
func Fn13117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, _consts[95]))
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
	o = Fn13035(m, n+48, 10, b)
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
	Fn12269(m, r, s, t, 16, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn12269(m, h, i, j, 16, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
d:
	return b
}
func Fn13134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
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
	l = Fn13005(m, b+8, l3, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = Fn12703(m, o, 9299655)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	q = Fn13005(m, b+12, l4, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = Fn12703(m, d, q)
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
	h = Fn12703(m, g, 9299296)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = Fn12703(m, h, l5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = Fn12703(m, i, 9344683)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn12997(m, l0, 2, l1, l2, 0, j, l6, l7, l8, l9)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, _consts[1]))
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
	t = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn13240(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13457(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = Fn13683(m, l2)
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
	s = Fn13664(m, r, h)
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
func Fn13491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, k, l, n, o, p, q, r, s, g, t, c, d, u int32
	var h, v, w, x, y, z, A, B, C, D, E, F, i, G, j int32
	b = 23314704
	e = 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	k = Fn16136(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn15679(m, l0, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
e:
	if l1 == 0 {
		j = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	return b
b:
	return j
f:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+992))
	if t != 0 {
		goto g
	}
h:
	j = 0
	goto b
i:
	g = e + 1
	if g != 9 {
		b = b + 8
		e = g
		goto c
	}
	goto f
a:
	return 0
d:
	p = Fn16137(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn15679(m, l0, p)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto i
	}
	goto e
g:
	c = 0
	d = 9
j:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+220))
	h = u + c
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = Fn16136(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn15679(m, l0, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto k
	}
l:
	if l1 != 0 {
		goto m
	}
n:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+220))
	return F + c
o:
	i = 8
	G = *(*int32)(unsafe.Add(a, uint32(l2)+992))
	if uint32(d-i) < uint32(G) {
		c = c + i
		d = d + 1
		goto j
	}
	goto h
k:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = Fn16137(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn15679(m, l0, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto o
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto n
}
func Fn13597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, i, e, j, k, f, l, n, b, o, p, q, g, r, s int32
	var t, u, v, w, x, y, h, z, A, B int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	c = Fn15180(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	if base.B2i32(e <= c)&base.B2i32(uint32(c) <= uint32(l2)) == e {
		goto c
	}
	b = Fn15082(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	t = Fn15097(m, b, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
b:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8988676, 6367, 8740817)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 80, 786691, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15083(m, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return 0
	}
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8988676, 6355, 8740817)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 80, 786691, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15083(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8988676, 6361, 8740817)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn13998(m, l0, 80, 786691, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15083(m, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	Fn15083(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 1
e:
	v = Fn15092(m, b, l1, 0)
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
func Fn13624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, o, p, q, g, h, d, r, s, t, u, b, e, v, w int32
	var x, i, y, z, j, A, B, k, C, l, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto c
	}
	n = Fn13645(m, f, l1)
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
	Fn15908(m, A, 8985327, 464)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = Fn15919(m, l1, 8985327, 465)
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
	s = Fn13646(m, 0, d, l1)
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
func Fn13907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn13848(m, l0, l1)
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
	k = Fn15949(m, l1, 45, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	n = Fn15938(m, l1, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = Fn15938(m, l1, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = Fn15949(m, l1, 1, 1)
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
	w = Fn15939(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = Fn15939(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
b:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8976935, 778, 8551823)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 80, 786691, d, d)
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
	u = Fn15949(m, l1, 0, 1)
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
func Fn13919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1760, 8484970)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 0
	Fn13998(m, l0, 40, 110, d, d)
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
	u = Fn13717(m, l0)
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
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1765, 8484970)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 110
	f = 0
	Fn13998(m, l0, e, e, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = 0
	goto b
f:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1769, 8484970)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	Fn13998(m, l0, 50, 110, g, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn14047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, b, o, c, d, e, f, g, p, q, h, r, s int32
	var t, i, u, v, w int32
	j = Fn13769(m, l0+2708)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8988631, 713, 8792699)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 50, 122, h, h)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
b:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8988631, 707, 8792699)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 10, 182, b, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
e:
	if 2 <= uint32(e) {
		goto f
	}
	if e == 1 {
		goto g
	}
h:
	v = Fn13752(m, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return base.B2i32(v != 0)
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	f = 1
	g = c - f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + f
	if g == 0 {
		goto e
	}
	goto d
f:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8988631, 723, 8792699)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 47, 122, i, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+2612)) = 0
	goto h
}
func Fn14232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, d, p, h, q, c, r, f, i, j, s, t, u, k, v int32
	var w, l, x, g, y, z, n, b int32
	e = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch o - 1 {
	case 0, 5:
		goto c
	default:
		b = e
	}
a:
	return b
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if d == 0 {
		b = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&1 == 0 {
		b = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = h + q
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = h + r
	switch l1 + 1 {
	case 0:
	case 1:
		goto d
	case 2:
		goto e
	default:
		b = -1
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	g = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		b = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn16110(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	b = n
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	l = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	return l
d:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	j = Fn16108(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j != 0 {
		b = i
		goto a
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn15027(m, 8982255, 91, 8723767)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	k = 0
	Fn15028(m, 13, 524303, k, k)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return -1
	}
b:
	return 0
}
func Fn14297(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, p, q, g, h, d, i, j, b, r, s, k, e, t, u, l int32
	var n, o, v, w, x, y, f, z int32
	_ = v
	c = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < c {
		goto d
	}
	if l0 == 0 {
		f = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g - h
	if g <= h {
		goto e
	}
f:
	f = 1
b:
	z = m.G0
	m.G0 = z + 32
	return f
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		goto g
	}
	if d == 0 {
		goto h
	}
i:
	j = 1
	b = 0
	r = m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, j, b, b, b, b, j, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = r
j:
	if l <= 0 {
		f = c
		goto b
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if o == 0 {
		goto c
	}
	v = m.T0[o].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	Fn15879(m, 12, l0, l0+72)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15908(m, l0, 8988591, 147)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
h:
	k = 1
	e = 0
	t = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, k, e, e, e, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = t
	goto j
g:
	if d != 0 {
		goto i
	}
	goto k
a:
	return 0
}
func Fn14540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	y = Fn16144(m, x)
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
	Fn15910(m, t, u, 8990177, 250)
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
	Fn15910(m, q, r, 8990177, 247)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 1
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn15665(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn17095(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn15712(m, o)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return 1
	}
a:
	return 0
}
func Fn14657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, f, j, g, n, o, v, p, w, q, x, d, r, y, s int32
	var k, z, h, l, A, e, B, C, D, E, i, F, G, H, t, I int32
	var J, K, L, c int32
	u = m.G0
	b = u - 80
	m.G0 = b
	if l1 != 0 {
		c = 1
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	g = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		c = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		c = g
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = Fn16144(m, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if p == 0 {
		c = g
		goto b
	}
	if j <= 0 {
		goto e
	}
	e = j
f:
	B = Fn15682(m, f, b, 80)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 2 {
		i = e
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if D^1162104405|(E^70) != 0 {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	t = e
g:
	I = Fn16134(m, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn14240(m, v, I, -1, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
b:
	m.G0 = b + 80
	return c
a:
	return 0
c:
	F = Fn16156(m, b, p, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		c = g
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	t = H
	goto g
e:
	q = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if r != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s == 0 {
		h = q
		goto d
	}
	k = 0
	Fn15481(m, k, k, k, d+12, s)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = z
d:
	m.G0 = d + 16
	if h == 0 {
		i = j
		goto c
	}
	l = Fn16145(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l <= 0 {
		i = l
		goto c
	}
	e = l
	goto f
h:
	y = *(*int32)(unsafe.Add(a, uint32(r)+12))
	h = y
	goto d
}
func Fn14836(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8974425, 558, 8724375)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 16, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	b = Fn14857(m, c)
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
	s = Fn14879(m, q, b, r, e, e, l1)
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
	w = Fn14870(m, u, b, v, l1)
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
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8974425, f, 8724375)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 16, g, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14854(m, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return 0
	}
a:
	return 0
d:
	Fn14854(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
f:
	Fn14854(m, b)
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
func Fn15008(m *base.Module, l0 int32) {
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
	Fn15908(m, l, 8745591, 109)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	g = b + 576
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn15908(m, o, 8745591, 111)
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
	Fn15908(m, l0, 8979401, 207)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(b+256)))
	Fn15908(m, j, 8745591, 42)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto f
	}
a:
	return
}
func Fn15158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = Fn16307(m, q, g<<8+o, B, l1, d+12)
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
	i = Fn15854(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	j = 58
	k = Fn28014(m, e, j)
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
	n = Fn15859(m, i, e, l)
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
	x = Fn28022(m, e)
	a = m.M
	l = x
	goto l
e:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = Fn15829(m, z, 0)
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
func Fn15169(m *base.Module, l0 int32) int32 {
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
	f = Fn16134(m, b)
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
	Fn14113(m, f)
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
func Fn15194(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8988370, 79, 8635380)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15028(m, 59, 101, 9138591, 0)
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
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8988370, 87, 8635380)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 59, 786693, h, h)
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
	t = Fn15195(m, b+8)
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
func Fn15443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn15993(m, l2, e, i, c+12)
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
	Fn15915(m, n, f, 8987148, 79)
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
	t = Fn15442(m, l0)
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
	p = Fn15993(m, l1, c+4, 57, c+8)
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
func Fn15600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, I, o, J, p, q, b, K, g, L, N, r, O, s, e, d int32
	var h, t, u, v, P, w, x, y, z, A, i, B, C, D, E, Q int32
	var F, j, k, G, c, R, l, S, T, H, U, V, W, f int32
	n = Fn15591(m, l0, l1)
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
	V = Fn15590(m, l0, l1, l2)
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
		G = 23447360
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
		q = 23447360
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
	q = 23447724
	goto i
U:
	b = 23447696
	goto b
T:
	b = 23447668
	goto b
S:
	b = 23447640
	goto b
R:
	b = 23447612
	goto b
Q:
	b = 23447584
	goto b
P:
	b = 23447556
	goto b
O:
	b = 23447528
	goto b
N:
	b = 23447500
	goto b
L:
	b = 23447472
	goto b
K:
	b = 23447444
	goto b
J:
	b = 23447416
	goto b
I:
	b = 23447388
	goto b
W:
	g = 0
	goto X
Y:
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	Fn15027(m, 8986034, 1039, 9183546)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	r = 0
	Fn15028(m, 6, 222, r, r)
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
	G = 23447724
	goto h
D:
	c = 23447696
	goto a
C:
	c = 23447668
	goto a
B:
	c = 23447640
	goto a
A:
	c = 23447612
	goto a
z:
	c = 23447584
	goto a
y:
	c = 23447556
	goto a
x:
	c = 23447528
	goto a
w:
	c = 23447500
	goto a
u:
	c = 23447472
	goto a
t:
	c = 23447444
	goto a
s:
	c = 23447416
	goto a
r:
	c = 23447388
	goto a
F:
	l = 0
	goto G
H:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	Fn15027(m, 8986034, 1050, 9183546)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	H = 0
	Fn15028(m, 6, 222, H, H)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	return 0
}
func Fn15666(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn15521(m, l0, 2)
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
	t = Fn15658(m, l0, l1, f)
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
	r = Fn15521(m, l1, 2)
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
func Fn15786(m *base.Module, l0 int32) {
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
	Fn15124(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, d, 8986725, 867)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn15910(m, f, g, 8986725, 868)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn15908(m, i, 8986725, 869)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn15910(m, k, l, 8986725, 870)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn15910(m, o, p, 8986725, 871)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn15910(m, r, s, 8986725, 872)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn15910(m, u, v, 8986725, 873)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn15910(m, x, y, 8986725, 874)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn15665(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn15908(m, C, 8986725, 876)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15908(m, l0, 8986725, 878)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto c
	}
a:
	return
}
func Fn15815(m *base.Module, l0 int32, l1 int32) int32 {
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
	al = Fn15948(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		c = b
		goto a
	}
	an = Fn15949(m, l0, 2, 1)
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
	av = Fn15949(m, l0, base.I64_extend_i32_u(d), 1)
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
	ax = Fn15934(m, l0, d, f+12)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		c = b
		goto a
	}
	az = Fn15939(m, l0)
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
	ap = Fn15949(m, l0, 130, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap == 0 {
		c = b
		goto a
	}
	ar = Fn15949(m, l0, base.I64_extend_i32_u(d), 2)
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
	at = Fn15949(m, l0, 129, 1)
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
	aB = Fn14419(m, l1, ad, d, 0, 1)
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
func Fn15836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, k, l, c, n, d, o, p, q, e, r, s, t, f, u, v int32
	var w, g, h, x, i, j int32
	b = 0
	if l4 == b {
		goto c
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	if l2 == d {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if o != 0 {
		goto b
	}
	i = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
	j = 1
e:
	return j
c:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8984545, 65, 8651603)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 15, 786690, c, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
b:
	if l4 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 1 {
		goto g
	}
	g = 0
h:
	h = g
i:
	if h == 0 {
		j = b
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = base.B2i32(x == 0)
	goto d
f:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8986368, 2065, 8476484)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 15, 786690, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	goto i
g:
	f = int32(uint32(l1) >> 3)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if uint32(f) < uint32(u) {
		goto j
	}
k:
	g = 1
	goto h
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+f))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = int32(uint32(w)>>(uint(l1&7)%32)) & 1
	goto k
}
func Fn15984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8978721, 156, 8608522)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 15, 126, h, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8978721, 185, 8922802)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 15, 125, c, c)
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
func Fn15988(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1088, 9076076)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 15, 786690, d, d)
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
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1100, 9076076)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 15, 129, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
g:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1105, 9076076)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 15, 524291, f, f)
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
	u = Fn14421(m, b, s, t)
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
	n = Fn14417(m, b, k, l, 1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
	goto c
}
func Fn16236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	q = Fn16235(m, l0, l2, l3, o, p, b+12, b+4, 0, l5, l6)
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
	h = Fn14179(m, 0, b+8, g, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15911(m, d, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
c:
	Fn15908(m, d, 8979876, 173)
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
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8979876, 153, 8420218)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 35, 786690, f, f)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		e = c
		goto b
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8979876, 172, 8420218)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 35, 101, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn15713(m, h, l3, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	p = Fn15052(m, c)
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
	f = Fn15054(m, c, b+12, b+8, l4, s, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 0 < f {
		goto i
	}
	Fn15712(m, c)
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
	Fn15908(m, C, 8977770, 214)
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
	Fn15712(m, c)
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
	Fn15910(m, v, w, 8977770, 207)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	Fn15712(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 1
	goto b
}
func Fn16380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn16360(m, l0, c+12, 4, 0)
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
	r = Fn16360(m, l0, c+12, 4, 0)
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
func Fn16593(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn14309(m, l0, b, r)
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
	y = Fn14309(m, l0, b, e)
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
func Fn16802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn16882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, p, q, f, r, g, c, s, h, b, d, t, u, v, w, i int32
	var j, k, x, y, l, z, n, o, A, B, C int32
	if l1 != 0 {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		b = g
		goto b
	}
	c = Fn16511(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	if c != 0 {
		b = c
		goto b
	}
	h = 0
	i = h
	j = h
	k = 95
i:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8976496, k, 8581068)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 11, 524303, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = i
	o = j
j:
	Fn17033(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto k
	}
c:
	return 0
d:
	e = l0
	goto e
f:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8976496, 89, 8581068)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 11, 786690, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
b:
	d = Fn14235(m, 23566160, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	u = Fn16524(m, b, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto n
	}
o:
	return b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10702
	goto h
l:
	n = 0
	o = b
	goto j
m:
	i = d
	j = b
	k = 105
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto o
k:
	Fn16515(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, h, c, b, i, j, d, k, l, n, o, p, g, q, r int32
	var s int32
	e = 0
	if l0|l1 == e {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	f = Fn16151(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	return 0
c:
	return 0
b:
	b = Fn15906(m, 16, 8989107, 52)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	d = Fn16511(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
j:
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if l0 == 0 {
		goto l
	}
m:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
l:
	return b
d:
	c = e
	goto b
a:
	return 0
e:
	Fn14113(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10722
	goto g
h:
	Fn15908(m, b, 8989107, 59)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14113(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8989107, 61, 8425255)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 34, 524303, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 16
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto m
}
func Fn17503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, d, e, k, f, h, i, l, r, n, g, o, p, s, t int32
	var u, v, j, w, x, y, z, b int32
	c = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	if l0 == c {
		b = c
		goto b
	}
	e = 1
	if l1 == 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		b = e
		goto b
	}
	f = l1
	h = k
	i = c
	l = c
c:
	r = Fn28015(m, 8773932, h)
	a = m.M
	if r != 0 {
		goto d
	}
	if i != 0 {
		goto e
	}
	n = f
	g = f
f:
	o = f + 20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		f = o
		h = p
		i = n
		l = g
		goto c
	}
	if g == 0 {
		b = e
		goto b
	}
	s = Fn15979(m, g, l0+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = e
		goto b
	}
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8982742, 161, 8529721)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 103, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = j
b:
	m.G0 = d + 16
	return b
e:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8967092, 106, 8611966)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	Fn15028(m, 57, 252, 8909657, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = 0
	goto b
d:
	n = i
	g = l
	goto f
a:
	return 0
}
func Fn17577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
					Fn17570(m, b, l0+128, l0+256, l0+384)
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
					Fn17570(m, c, l0+128, l0+256, l0+384)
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
func Fn17579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			Fn17576(m, b+15, b+14, c, c, l0+128, l0+256, l0+384, l0+32, int32(uint32(q)>>(uint(c)%32))&c)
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
func Fn17624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, h, i, j, d, k, l, n, e, o, p, q, r, s, f, t int32
	var u, v, w, x, y, z, g, b, A int32
	c = 0
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < c {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	d = j&-2 | l6
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	if l3 != 0 {
		goto d
	}
e:
	if l1 != 0 {
		goto f
	}
g:
	y = Fn17620(m, l0, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
h:
	b = g
b:
	A = m.G0
	m.G0 = A + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 15-k != l4 {
		goto i
	}
	if l4 != 0 {
		goto j
	}
k:
	p = d | 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	goto e
i:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8982025, 236, 8474356)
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
		b = 0
		goto b
	}
a:
	return 0
j:
	base.MemoryCopy(m, l0+24, l3, l4)
	goto k
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != l2 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		g = c
		goto h
	}
	goto g
l:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8982025, 244, 8474356)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 105, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn17643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, d, e, k, f, h, i, l, r, n, g, o, p, s, t int32
	var u, v, w, j, x, y, z, A, b int32
	c = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	if l0 == c {
		b = c
		goto b
	}
	e = 1
	if l1 == 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		b = e
		goto b
	}
	f = l1
	h = k
	i = c
	l = c
c:
	r = Fn28015(m, 8774738, h)
	a = m.M
	if r != 0 {
		goto d
	}
	if i != 0 {
		goto e
	}
	n = f
	g = f
f:
	o = f + 20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		f = o
		h = p
		i = n
		l = g
		goto c
	}
	if g == 0 {
		b = e
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	t = Fn15981(m, g, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		b = e
		goto b
	}
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8975947, 192, 8530468)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 104, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = j
b:
	m.G0 = d + 16
	return b
e:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8965523, 38, 8614038)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	Fn15028(m, 57, 252, 8909657, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = 0
	goto b
d:
	n = i
	g = l
	goto f
a:
	return 0
}
func Fn17654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, d, e, k, f, h, i, l, r, n, g, o, p, s, t int32
	var u, v, w, j, x, y, z, A, b int32
	c = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	if l0 == c {
		b = c
		goto b
	}
	e = 1
	if l1 == 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		b = e
		goto b
	}
	f = l1
	h = k
	i = c
	l = c
c:
	r = Fn28015(m, 8774738, h)
	a = m.M
	if r != 0 {
		goto d
	}
	if i != 0 {
		goto e
	}
	n = f
	g = f
f:
	o = f + 20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		f = o
		h = p
		i = n
		l = g
		goto c
	}
	if g == 0 {
		b = e
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
	t = Fn15981(m, g, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		b = e
		goto b
	}
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8975947, 193, 8530643)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 104, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = j
b:
	m.G0 = d + 16
	return b
e:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8965523, 38, 8614038)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	Fn15028(m, 57, 252, 8909657, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = 0
	goto b
d:
	n = i
	g = l
	goto f
a:
	return 0
}
func Fn17729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, q, c, d, g, e, r, h, s, f, i, t, j, k int32
	var u, l, v, n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	p = Fn15934(m, l1, 192, b+12)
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
func Fn17733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, l, b, n, o, p, q, r, s, c, g, i, t, u, f, v int32
	var w, h, j, k, x, y, d, z int32
	e = 0
	l = m.G0
	b = l - 144
	m.G0 = b
	n = Fn15085(m, l0, l1, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		d = e
		goto b
	}
	p = Fn15090(m, l0, l3, 66)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		d = e
		goto b
	}
	r = Fn15095(m, l0, b, 136)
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
	x = Fn15095(m, l0, b, 136)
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
	Fn15911(m, b, 136)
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
func Fn17771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn17769(m, l0, b, 1)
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
	Fn17769(m, l0, b, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	Fn15911(m, b, 64)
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
func Fn17827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn17961(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, h, c, i, j, k, l, n, o, d, e, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	b = Fn15906(m, 32, 8974894, 30)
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
	e = Fn15553(m, d)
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
	Fn15910(m, q, r, 8974894, 101)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15910(m, t, u, 8974894, 102)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15910(m, w, x, 8974894, 103)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15554(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15908(m, b, 8974894, 105)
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
func Fn18624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var g, a, h, i, j, k, l, n, o, p, q, r, s, t, c, u int32
	var v, d, w, e, x, y, z, A, B, C, f int32
	g = m.G0
	a = g - 2096
	m.G0 = a
	h = Fn15941(m, a+4, a+32, 2048)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	j = Fn15949(m, a+4, base.I64_extend_i32_u(l10), 2)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = Fn15938(m, a+4, 1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn15951(m, a+4, l3, l4)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = Fn15951(m, a+4, l5, l6)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = Fn15939(m, a+4)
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
	u = Fn15952(m, a+4, l7, c, 1)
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
	x = Fn15947(m, a+4)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto g
	}
b:
	Fn15955(m, a+4)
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
	B = Fn18611(m, l0, l1, l2, a+32, A, l9, l10)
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
func Fn18645(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, e, f, c, g, u int32
	var v, h, w, i, x, y, z, A, B, C, D, E, F int32
	var d int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15906(m, 28, 8985842, 68)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	return 0
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn17145(m, l, n, b+12, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = Fn17145(m, q, r, b+20, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	e = 4
	f = b + e
	c = l0 + e
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	i = 1
g:
	if i != 0 {
		return b
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn17135(m, b+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15910(m, z, A, 8985842, 90)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15910(m, C, D, 8985842, 91)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn15908(m, b, 8985842, 80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
e:
	u = Fn15129(m, g)
	a = m.M
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(c)+4))
		h = v
		goto f
	}
	i = 0
	goto g
}
func Fn18682(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, e, f, c, g, u int32
	var v, h, w, i, x, y, z, A, B, C, D, E, F int32
	var d int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15906(m, 28, 8985598, 71)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	return 0
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn17145(m, l, n, b+12, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = Fn17145(m, q, r, b+20, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	e = 4
	f = b + e
	c = l0 + e
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	i = 1
g:
	if i != 0 {
		return b
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn17138(m, b+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15910(m, z, A, 8985598, 113)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15910(m, C, D, 8985598, 114)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn15908(m, b, 8985598, 103)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
e:
	u = Fn15087(m, g)
	a = m.M
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(c)+4))
		h = v
		goto f
	}
	i = 0
	goto g
}
func Fn18716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, f, g, p, q, r, h, s, i, j, t, u, e, v, d int32
	var w, x, y, z, k, A, B, l, C, D, n, b int32
	o = m.G0
	c = o - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto c
	}
	g = l0 + 8
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = Fn17141(m, g, f, p, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = 1
	j = int32(uint32(s)>>(uint(i)%32)) & i
f:
	if j == 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8985518, 614, 8529558)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 183, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = e
b:
	m.G0 = c + 16
	return b
c:
	d = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Fn16005(m, w, l0+16, l0+20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	k = 24
	A = Fn16006(m, z, l1+k, l0+k, l0+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		b = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l != 0 {
		goto g
	}
h:
	b = 1
	goto b
a:
	return 0
d:
	b = 0
	goto b
e:
	j = 0
	goto f
g:
	C = Fn15979(m, l, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		b = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n
	goto h
}
func Fn18823(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn28015(m, 8407724, g)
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
	u = Fn15236(m, l0, s, t)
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
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn15027(m, 8966023, 353, 8615014)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	Fn15028(m, 57, 252, 8909657, d)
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
func Fn18888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, f, p, q, r, s, d, t, e, u, v int32
	var w, x, y, z, c, A, g, h, B, C, D, E, F, G, i, H int32
	var I int32
	if l0 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn14850(m, j, 0)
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
	u = Fn15931(m, e, 8914743)
	a = m.M
	if u == 0 {
		goto m
	}
	w = Fn15931(m, e, 8915227)
	a = m.M
	if w == 0 {
		goto n
	}
	y = Fn15931(m, e, 8891173)
	a = m.M
	if y != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, _consts[96]))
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
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8977466, 1255, 8624698)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 177, i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	Fn14824(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto h
i:
	n = Fn18867(m, l0)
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
	p = Fn15931(m, f, 8476394)
	a = m.M
	if p == 0 {
		goto r
	}
	r = Fn15931(m, f, 8775802)
	a = m.M
	if r != 0 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, _consts[97]))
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
	q = *(*int32)(unsafe.Add(a, _consts[98]))
	d = q
	goto d
s:
	d = -1
	goto d
l:
	c = 4
	goto c
m:
	v = *(*int32)(unsafe.Add(a, _consts[99]))
	c = v
	goto c
n:
	x = *(*int32)(unsafe.Add(a, _consts[100]))
	c = x
	goto c
o:
	c = -1
	goto c
p:
	h = Fn14840(m, b, g)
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
	D = Fn14827(m, b)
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
func Fn19445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, c, k, d, e, i, f, s, t, b, j, l, n, o, p int32
	var q, u, v, w, x, y, g int32
	h = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	if l0 == h {
		goto e
	}
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto b
	}
	d = l1
	e = k
	i = h
	f = h
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s != 97 {
		b = i
		j = f
		goto d
	}
	t = Fn28015(m, 8894238, e+1)
	a = m.M
	if t != 0 {
		goto g
	}
	if f != 0 {
		goto h
	}
	b = d
	j = d
d:
	l = d + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = l
		e = n
		i = b
		f = j
		goto f
	}
	if b == 0 {
		goto b
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if p != 0 {
		goto i
	}
	q = o
j:
	u = Fn15996(m, b, q, p)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		g = o
		goto c
	}
b:
	g = 1
c:
	m.G0 = c + 16
	return g
e:
	g = 0
	goto c
h:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8967561, 45, 8614314)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	Fn15028(m, 57, 252, 8909657, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	goto c
g:
	b = i
	j = f
	goto d
i:
	q = l0 + 8
	goto j
a:
	return 0
}
func Fn19681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 8
	f = int32(uint32(e) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(h)
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(uint32(j) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(uint32(p) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(s)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = int32(uint32(u) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(x)
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = int32(uint32(z) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+18)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(l1)+19)) = uint8(B)
	return
}
func Fn19853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, d, e, k, f, h, i, l, r, n, g, o, p, s, t int32
	var u, v, j, w, x, y, z, b int32
	c = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	if l0 == c {
		b = c
		goto b
	}
	e = 1
	if l1 == 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		b = e
		goto b
	}
	f = l1
	h = k
	i = c
	l = c
c:
	r = Fn28015(m, 8809692, h)
	a = m.M
	if r != 0 {
		goto d
	}
	if i != 0 {
		goto e
	}
	n = f
	g = f
f:
	o = f + 20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		f = o
		h = p
		i = n
		l = g
		goto c
	}
	if g == 0 {
		b = e
		goto b
	}
	s = Fn15979(m, g, l0+28)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = e
		goto b
	}
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8975995, 46, 8530267)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 103, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = j
b:
	m.G0 = d + 16
	return b
e:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8965573, 38, 8613163)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	Fn15028(m, 57, 252, 8909657, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = 0
	goto b
d:
	n = i
	g = l
	goto f
a:
	return 0
}
func Fn19945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_, _ = p, r
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto e
	}
	if l1 != 0 {
		goto f
	}
a:
	v = m.G0
	m.G0 = v + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l0 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(d) <= uint32(l1) {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(e) <= uint32(l1) {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(g) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	goto a
c:
	k = *(*int32)(unsafe.Add(a, _consts[101]))
	if k != 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[t].(func(*base.Module, int32))(m, l1)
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
	Fn19923(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	goto a
b:
	return
h:
	l = *(*int32)(unsafe.Add(a, _consts[102]))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = 25704416
	q = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = q - n
	r = 25704452
	s = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = s - 1
	goto i
}
func Fn19997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, c, d, e, j, k, f, l, n, o, g, p, q, r, h int32
	var s, t int32
	_ = s
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	if l1 == 3082 {
		goto c
	}
	if l1&251 != 10 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if d != 0 {
		goto e
	}
	f = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
c:
	if l2 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if o == 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	q = Fn20000(m, l0, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if h == 0 {
		goto b
	}
	s = Fn19988(m, h, q, -1, 1, 14054)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	e = 0
	j = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, c, e, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		f = j
		goto f
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	if l1 == 0 {
		goto i
	}
j:
	Fn19992(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = -1
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if l == 0 {
		goto k
	}
	goto j
h:
	g = Fn19999(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = g
	if g == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn20037(m *base.Module, l0 int32) {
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
	g = Fn20030(m, l0, f, f)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 14060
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
	d = Fn20256(m, l0, 2, -1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	l = Fn20030(m, l0, k, 0)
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
	u = Fn20237(m, l0, 0)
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
	h = 14061
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = h
	goto c
l:
	h = 14060
	goto m
}
func Fn20279(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, e, n, o, c, f, p, q, r, s, t int32
	var u, v, w, x, y int32
	var z, g, h int64
	_, _ = t, v
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	Fn20079(m, l0)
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
	b = Fn19930(m, g+17)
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
	e = Fn20137(m, l0, d, l, b, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[101]))
	if p != 0 {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, _consts[105]))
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
	q = *(*int32)(unsafe.Add(a, _consts[102]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25704416
	u = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = u - r
	v = 25704452
	w = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = w - 1
	goto f
}
func Fn20407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, h, i, j, d, e, k int32
	f = m.G0
	b = f - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn20275(m, g, l1, b+47, b+40)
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
	Fn20324(m, l0, 8430433, b)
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
	Fn20324(m, l0, 9230191, b+16)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
b:
	return
}
func Fn20489(m *base.Module, l0 int32) {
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
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))))
	if d == h {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[107]))))
	if k == l {
		goto b
	}
	c = 0
f:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c+g))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))))
	if e == i {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[107]))))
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
func Fn20522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn20582(m, l0, 14129, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn20582(m, l0, 14129, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = Fn19943(m, h, 52)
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
	q = Fn20487(m, l0, 44, l1, l2)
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
func Fn20550(m *base.Module, l0 int32) {
	a := m.M
	var h, d, f, i, j, k, l, n, g, o, b, e, p, q, r, s int32
	var c, t, u, v, w, x, y int32
	_ = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto e
	}
	b = f
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p <= e {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = s + e*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = 4
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t | 1
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y | 1
b:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+80)))
	if k&8 != 0 {
		goto c
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	n = l | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(n)
c:
	g = Fn20115(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if g == 0 {
		goto b
	}
	b = g
	goto f
d:
	return
g:
	q = Fn20127(m, b, 4, 0, d, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn20651(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, h, e, i, j, k, b, l, f, n, o, p, q, c, r, s int32
	var t, u, v, w int32
	var g int64
	_, _, _ = i, o, v
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if h <= d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = k + d*20
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1)) = g
	l = 85
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(b)+9)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if n <= f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = f + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = q + f*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 86
f:
	Fn20673(m, l0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if t == 0 {
		goto g
	}
b:
	return
c:
	e = 0
	i = Fn20127(m, l0, 85, e, e, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto d
	}
a:
	return
e:
	o = Fn20127(m, l0, 86, l1, 1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	v = Fn20063(m, u, l2, -1, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20678(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, f, k, c, d, t, l, u, v, g, h, i, n, w, x, o int32
	var p, e, q, r, y, z, A, b, s int32
	_ = y
	j = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if j < k {
		goto c
	}
d:
	return
c:
	c = j
	d = k
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = t + c<<4
	u = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if u == 0 {
		b = d
		goto a
	}
	if l1 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	g = v
	h = l1
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i == n {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[107]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[107]))))
	if w != x {
		b = d
		goto a
	}
h:
	o = 1
	g = g + o
	h = h + o
	goto f
a:
	s = c + 1
	if s < b {
		c = s
		d = b
		goto e
	}
	goto d
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if p != 0 {
		goto i
	}
	e = l0
j:
	q = *(*int32)(unsafe.Add(a, uint32(e)+92))
	r = int32(1) << (uint(c) % 32)
	if q&r != 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = int32(int64(q) | int64(r))
	if c != 1 {
		b = d
		goto a
	}
	y = Fn20002(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b = A
	goto a
g:
	if i != 0 {
		goto h
	}
	goto b
i:
	e = p
	goto j
k:
	return
}
func Fn20862(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn20073(m, l0, k)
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
	t = Fn20314(m, s, i, r)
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
func Fn20985(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[110]))))
	Fn20986(m, l0, l1, l2, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	c = Fn19948(m, 8503901, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = Fn19988(m, k, c, -1, e, -1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[101]))
	if o != 0 {
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, _consts[105]))
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[102]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 25704416
	t = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = t - q
	u = 25704452
	v = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = v - 1
	goto e
}
func Fn21028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[107]))))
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
func Fn21437(m *base.Module, l0 int32, l1 int32) {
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
	Fn21519(m, l1, l0, 8400775, 0)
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
	Fn21754(m, b+4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[111]))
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
	Fn21361(m, c, l1)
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
func Fn21488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, l, v, e, n, w, f, o, p, x, g, q, y, h int32
	var r, s, z, i, t, A, j, B, C, d, u int32
	k = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l != 0 {
		v = Fn28022(m, l)
		a = m.M
		e = v
	} else {
		e = k
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if n != 0 {
		w = Fn28022(m, n)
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
			x = Fn28022(m, p)
			a = m.M
			g = x
		} else {
			g = o
		}
		q = *(*int32)(unsafe.Add(a, uint32(b)+44))
		if q != 0 {
			y = Fn28022(m, q)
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
				z = Fn28022(m, s)
				a = m.M
				i = z
			} else {
				i = r
			}
			t = *(*int32)(unsafe.Add(a, uint32(b)+32))
			if t != 0 {
				A = Fn28022(m, t)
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
func Fn21546(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[k].(func(*base.Module, int32))(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2224)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2228))
	o = *(*int32)(unsafe.Add(a, _consts[111]))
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
	Fn22114(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
}
func Fn21637(m *base.Module, l0 int32) {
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
func Fn21668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = 23805148
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8000000
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	o = Fn22169(m, b, 9357320, 0)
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
	r = Fn22170(m, b, e+1)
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
	g = 23805168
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
	t = Fn22169(m, b, d, 1)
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
func Fn21723(m *base.Module, l0 int32, l1 int32) {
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
func Fn21935(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, e, b, p, q, f, r, s, c, t, j, g, k, h, l, u int32
	var v, d, n, w, x, y, z, A, o int32
	i = 0
	if l0 == i {
		goto b
	}
	e = l0
	b = i
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, _consts[112]))
	f = m.T0[q].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[113]))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[u].(func(*base.Module, int32))(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	if b == 0 {
		goto f
	}
	d = b
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[x].(func(*base.Module, int32))(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	z = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[z].(func(*base.Module, int32))(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto g
	}
	o = 0
h:
	return o
b:
	return 0
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	if b == j {
		goto i
	}
	g = b
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if k != 0 {
		g = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	h = b
k:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l != 0 {
		e = l
		b = h
		goto c
	}
	o = h
	goto h
i:
	h = c
	goto k
f:
	return 0
}
func Fn22021(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, i, j, c, d, b int32
	_ = g
	e = *(*int32)(unsafe.Add(a, _consts[114]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, 25704960, 80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = 25704960
	*(*int32)(unsafe.Add(a, _consts[116])) = 9039017
	*(*int32)(unsafe.Add(a, _consts[117])) = 8963316
	*(*int32)(unsafe.Add(a, _consts[118])) = 9196555
	i = *(*int32)(unsafe.Add(a, _consts[114]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j&16 != 0 {
		*(*int32)(unsafe.Add(a, _consts[119])) = 8390068
		c = 3
		d = 1361576460
	} else {
		c = 2
		d = 1359479308
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = d
	b = c << 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 8508474
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = 8851020
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = 9080093
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = 8389878
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = 8831023
	return 25521004
}
func Fn22137(m *base.Module) int32 {
	a := m.M
	var w, x, g, y, z, b, A, c, l, h, d, n, i, j, o, B int32
	var C, D, p, q, r, s, E, k, t, u, F, G, e, H, I, J int32
	var v, K, L, f, N int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto g
	}
	g = 1
	y = *(*int32)(unsafe.Add(a, _consts[114]))
	if y != 23810788 {
		f = g
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[124]))
	if z == 0 {
		f = g
		goto a
	}
	b = Fn21744(m, 9120993)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[124]))
	if b == 0 {
		e = c
		goto c
	}
	if c == 0 {
		e = c
		goto c
	}
	l = c
	h = 25521172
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	k = base.B2i32(E == 0)
e:
	if k == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	e = F
c:
	*(*int32)(unsafe.Add(a, _consts[114])) = e
	H = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[H].(func(*base.Module, int32))(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[114]))
	v = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if v == 0 {
		f = g
		goto a
	}
	K = m.T0[v].(func(*base.Module) int32)(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
a:
	N = m.G0
	m.G0 = N + 32
	return f
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
f:
	G = *(*int32)(unsafe.Add(a, _consts[124]))
	e = G
	goto c
d:
	k = base.B2i32(b|d == 0)
	goto e
i:
	i = b + 1
	j = d
	o = n
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[125]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[125]))))
	if B != D {
		goto m
	}
	p = 1
	q = j + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r != 0 {
		i = i + p
		j = q
		o = r
		goto l
	}
	s = q
	goto j
m:
	k = 0
	goto e
k:
	t = h + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		l = u
		h = t
		goto h
	}
	goto f
	goto f
}
func Fn22139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[114]))
	if x != 23810788 {
		j = k
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[124]))
	if y == 0 {
		j = k
		goto c
	}
	b = Fn21744(m, 9120993)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[124]))
	if b == 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	l = c
	f = 25521172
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
	*(*int32)(unsafe.Add(a, _consts[114])) = e
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[114]))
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
	F = *(*int32)(unsafe.Add(a, _consts[124]))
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[125]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[125]))))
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
func Fn22140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[114]))
	if x != 23810788 {
		j = k
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[124]))
	if y == 0 {
		j = k
		goto c
	}
	b = Fn21744(m, 9120993)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[124]))
	if b == 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	l = c
	f = 25521172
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
	*(*int32)(unsafe.Add(a, _consts[114])) = e
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[114]))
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
	F = *(*int32)(unsafe.Add(a, _consts[124]))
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[125]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[125]))))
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
func Fn22144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[114]))
	if x != 23810788 {
		j = k
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[124]))
	if y == 0 {
		j = k
		goto c
	}
	b = Fn21744(m, 9120993)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[124]))
	if b == 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	l = c
	f = 25521172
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
	*(*int32)(unsafe.Add(a, _consts[114])) = e
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[114]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+80))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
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
	F = *(*int32)(unsafe.Add(a, _consts[124]))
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[125]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[125]))))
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
func Fn22145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[114]))
	if x != 23810788 {
		j = k
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[124]))
	if y == 0 {
		j = k
		goto c
	}
	b = Fn21744(m, 9120993)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[124]))
	if b == 0 {
		e = c
		goto b
	}
	if c == 0 {
		e = c
		goto b
	}
	l = c
	f = 25521172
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
	*(*int32)(unsafe.Add(a, _consts[114])) = e
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[114]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+84))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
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
	F = *(*int32)(unsafe.Add(a, _consts[124]))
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[125]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[125]))))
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
func Fn22302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	Fn22223(m, l0, l2, l3, d&b, j, g&b, h&b, i&b)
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
func Fn22365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
					t = *(*int32)(unsafe.Add(a, uint32(d+s&i<<(uint(c)%32))+uint32(_consts[126])))
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b-c))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u&i<<(uint(c)%32))+uint32(_consts[127])))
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
func Fn22366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
					t = *(*int32)(unsafe.Add(a, uint32(d+s&i<<(uint(c)%32))+uint32(_consts[126])))
					u = int32(*(*uint16)(unsafe.Add(a, uint32(b-c))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u&i<<(uint(c)%32))+uint32(_consts[127])))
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
func Fn22705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, f, q, r, s, t, u, v, g, w, x, d, h, i, j, y int32
	var k, l, e, z, A, n, c, B, C, D, E, F, o, p, G int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+28))
	g = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, r, s, t, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d = x
	h = g
c:
	i = 2
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = y - d
	l = l6 - j
	if uint32(k) < uint32(l) {
		goto d
	}
	e = l
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = z - A
	if uint32(e) < uint32(n) {
		goto f
	}
	c = n
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.T0[C].(func(*base.Module, int32, int32, int32, int32))(m, l0, h+d<<(uint(i)%32), l4+j<<(uint(i)%32), c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = E + c
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = F + c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(p) <= uint32(o) {
		goto h
	}
i:
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = f
	h = q
	goto c
a:
	return
d:
	e = k
	goto e
f:
	c = e
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + p
	goto i
}
func Fn22709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, f, q, r, s, t, u, v, g, w, x, d, h, i, j, y int32
	var k, l, e, z, A, n, c, B, C, D, E, F, o, p, G int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+28))
	g = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, r, s, t, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d = x
	h = g
c:
	i = 2
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = y - d
	l = l6 - j
	if uint32(k) < uint32(l) {
		goto d
	}
	e = l
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = z - A
	if uint32(e) < uint32(n) {
		goto f
	}
	c = n
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m.T0[C].(func(*base.Module, int32, int32, int32, int32))(m, l0, h+d<<(uint(i)%32), l4+j<<(uint(i)%32), c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = E + c
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = F + c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(p) <= uint32(o) {
		goto h
	}
i:
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = f
	h = q
	goto c
a:
	return
d:
	e = k
	goto e
f:
	c = e
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + p
	goto i
}
func Fn22810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, v, w, c, i, x, y, b, d, j, z, k, l, e, A int32
	var n, B, o, C, p, q, r, D, s, f, E, t, u int32
	g = 0
	if l3 <= g {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if h == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+460))
			w = *(*int32)(unsafe.Add(a, uint32(v)+28))
			c = g
			for {
				i = c << 2
				x = *(*int32)(unsafe.Add(a, uint32(l2+i)))
				y = *(*int32)(unsafe.Add(a, uint32(l1+i)))
				b = y
				d = x
				j = h
				for {
					z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					k = 3
					l = int32(uint32(z) >> (uint(k) % 32))
					e = 2
					A = *(*int32)(unsafe.Add(a, uint32(w+l<<(uint(e)%32))))
					n = 1
					B = int32(*(*uint8)(unsafe.Add(a, uint32(b+n))))
					o = int32(uint32(B) >> (uint(e) % 32))
					C = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
					p = int32(uint32(C) >> (uint(k) % 32))
					q = A + o<<6 + p<<(uint(n)%32)
					r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
					if r != 0 {
						s = r
					} else {
						Fn22815(m, l0, l, o, p)
						a = m.M
						D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
						s = D
					}
					f = 1
					E = s - f
					*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
					t = j - f
					if t != 0 {
						b = b + 3
						d = d + f
						j = t
						continue
					}
					break
					break
				}
				u = c + 1
				if u != l3 {
					c = u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, c, g, w, x, b, d, h, y, i, j, k, z int32
	var l, A, n, o, p, B, q, r, C, s, t int32
	e = 0
	if l3 <= e {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if f == 0 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l0)+460))
			v = *(*int32)(unsafe.Add(a, uint32(u)+28))
			c = e
			for {
				g = c << 2
				w = *(*int32)(unsafe.Add(a, uint32(l2+g)))
				x = *(*int32)(unsafe.Add(a, uint32(l1+g)))
				b = x
				d = w
				h = f
				for {
					y = int32(*(*int16)(unsafe.Add(a, uint32(b))))
					i = 7
					j = y >> (uint(i) % 32)
					k = 2
					z = *(*int32)(unsafe.Add(a, uint32(v+j<<(uint(k)%32))))
					l = int32(*(*int16)(unsafe.Add(a, uint32(b+k))))
					A = int32(*(*int16)(unsafe.Add(a, uint32(b+4))))
					n = A >> (uint(i) % 32)
					o = z + l&-64 + n<<1
					p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
					if p != 0 {
						q = p
					} else {
						Fn22822(m, l0, j, l>>6, n)
						a = m.M
						B = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
						q = B
					}
					r = 1
					C = q - r
					*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(C)
					s = h - r
					if s != 0 {
						b = b + 6
						d = d + 2
						h = s
						continue
					}
					break
					break
				}
				t = c + 1
				if t != l3 {
					c = t
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22908(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var e, i, f, j, b, k, l, n, o, p, q, r, s, g, c, t int32
	var u, v, w, x, y, z, A, d int32
	var h int64
	var B float64
	_, _ = x, z
	e = 0
	i = m.G0
	f = i - 32
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < j {
		d = e
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if b == 0 {
		goto d
	}
	k = Fn12170(m, b, 23940660, 23921916, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	n = Fn12170(m, b, 23940660, 23937440, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	p = Fn12170(m, b, 23940660, 23935552, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	r = Fn12170(m, b, 23940660, 23949936, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
c:
	g = 1
	c = f + 8
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 23943252
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+60))
	v = m.T0[u].(func(*base.Module, int32, float64, int32, int32) int32)(m, b, l1, g, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l2))) = B
	z = Fn24982(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = g
b:
	m.G0 = f + 32
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	d = e
	goto b
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	x = Fn24982(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn22933(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn23056(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	a := m.M
	var v, d, e, l, w, x, y, c, z, f, A, n, o, B, C, h int32
	var D, E, F, G, H, I, J, K, L, N, b, O, g, P, p, q int32
	var Q, R, i, S, T, U, V, W, X, Y, Z, aa, ab int32
	var r, s, j, t, u, k float64
	_, _, _ = I, K, X
	v = m.G0
	d = v - 272
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(l-4)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	y = *(*int32)(unsafe.Add(a, _consts[128]))
	if x == y {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b = m.T0[N].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	g = d + 268
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P <= 0 {
		goto i
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if U <= 0 {
		goto j
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.T0[aa].(func(*base.Module, int32))(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = d + 272
	return
h:
	c = Fn23320(m, d+8, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = d + 268
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A <= 0 {
		goto k
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if F <= 0 {
		goto l
	}
m:
	K = Fn22872(m, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto d
	}
a:
	return
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto c
k:
	r = float64(1.838821689216e+17)
	if base.F64_gt(l1, r) != 0 {
		goto o
	}
	s = float64(-1.84303902528e+17)
	if base.F64_lt(l1, s) != 0 {
		goto p
	}
	B = Fn25785(m, l1)
	a = m.M
	if B != 0 {
		goto n
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	j = l1
	h = C
f:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = j
	D = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(D)
	base.MemoryFill(m, c+4, int32(0), int32(120))
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(E)
	goto c
o:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if n&16 != 0 {
		j = r
		h = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto c
p:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if o&16 != 0 {
		j = s
		h = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto c
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+32))
	I = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto b
i:
	t = float64(1.838821689216e+17)
	if base.F64_gt(l1, t) != 0 {
		goto r
	}
	u = float64(-1.84303902528e+17)
	if base.F64_lt(l1, u) != 0 {
		goto s
	}
	Q = Fn25785(m, l1)
	a = m.M
	if Q != 0 {
		goto q
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	k = l1
	i = R
g:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = k
	S = i&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(S)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(T)
	goto b
r:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if p&16 != 0 {
		k = t
		i = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto b
s:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if q&16 != 0 {
		k = u
		i = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto b
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+32))
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, l2, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn23450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, c, t, u, v, h, w, x, i, y, z, f, A, j, k int32
	var B, l, n, C, D, g, o, p, E, F, G, d, q, r, H, b int32
	e = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < t {
		b = e
		goto a
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0+101))))
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if v < u {
		goto d
	}
	h = 19
e:
	if h != 19 {
		goto c
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0+100))))
	x = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if x < w {
		goto f
	}
	i = 19
g:
	if i != 19 {
		goto c
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if y <= 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b = z
a:
	m.G0 = c + 16
	return b
c:
	f = *(*int32)(unsafe.Add(a, _consts[129]))
	A = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	if A <= 0 {
		goto i
	}
	j = l0 + 4
j:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B <= 0 {
		goto k
	}
l:
	p = 2147483647
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < E {
		b = e
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if 0 < F {
		goto n
	}
	d = 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	q = p - 1
	r = d + q
	*(*int32)(unsafe.Add(a, uint32(c+12))) = r
	if base.B2i32(q < 0)^base.B2i32(r < d) != 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = H
	goto a
d:
	h = 1
	goto e
f:
	i = 0
	goto g
h:
	b = 1970
	goto a
i:
	j = 25705608
	goto j
k:
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if k < l {
		goto b
	}
	n = k - l
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C <= n {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(D+n<<2)))
	if g == 0 {
		goto b
	}
	if g == -2147483391 {
		goto q
	}
	o = g >> 16
r:
	p = o
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto l
q:
	o = -1
	goto r
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = G
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b = 0
	goto a
}
func Fn23558(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn23837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, d, e, l, f, n, c, o, g, p, h, q, i, r, s int32
	var j, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	_, _, _, _, _, _, _ = r, t, v, x, C, E, G
	k = m.G0
	b = k - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	d = 44
	e = Fn23033(m, b+d, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = Fn25595(m, b+8, l1+1928)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn23746(m, b - -64, e, f, l1, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = c + 4
	Fn23036(m, l0+d, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = c + 24
	Fn25459(m, l0 - -64, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = c + 80
	r = Fn26722(m, l0+120, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = c + 144
	t = Fn26722(m, l0+184, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26714(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26714(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if z != 0 {
		goto c
	}
b:
	C = Fn23502(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn25590(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn23502(m, e)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+248)) = l4
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
		m.G0 = b + 272
		return
	}
a:
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn25474(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		g = 9357320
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
	d = Fn26851(m, 0, h, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 23917296
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < r {
		c = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	k = Fn23952(m, d, l1, j, l3, b+12)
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
	v = Fn28015(m, 8642100, l1)
	a = m.M
	if v == 0 {
		c = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	w = Fn23952(m, d, 8642100, j, l3, b+12)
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
	f = 9357320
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
	l = 23917296
	goto k
l:
	Fn26834(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn24032(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	g = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if g == 0 {
		goto c
	}
	d = Fn26959(m, g)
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
	F = Fn28009(m, r, q, h<<1)
	a = m.M
	e = base.B2i32(base.B2i32(F == 0) != 0)
a:
	G = Fn26714(m, b)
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
func Fn24067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn24748(m, l1, l0+4, A)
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
	J = Fn26731(m, b, c)
	a = m.M
	e = J
o:
	if e == -1 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	L = Fn26618(m, K, e)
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
func Fn24156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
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
	v = int64(*(*int16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[132]))))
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
	E = Fn24152(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto o
	}
	G = Fn26618(m, E, base.I32_wrap_i64(h))
	a = m.M
	H = m.ExcPending
	if H == 0 {
		j = i - base.I64_extend_i32_u(base.B2i32(G != 0))
		goto i
	}
o:
	return 0
}
func Fn24244(m *base.Module, l0 int32, l1 int32) int32 {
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
					o = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>10)&4194302)+uint32(_consts[133]))))
					p = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(l1)>>4)&126+o<<1))))
					c = l1&31 + p<<2
				}
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(g+c<<2)))
	return q
}
func Fn24485(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	f = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if f == 0 {
		goto f
	}
	c = Fn26959(m, f)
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
	C = Fn26708(m, l0, h+4, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l != 0 {
		goto k
	}
l:
	z = Fn26714(m, l0)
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
func Fn24606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 23937096
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 0
	Fn24604(m, l0, d, g, a+8, a+4)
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
func Fn24627(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u int32
	var v, d int64
	c = Fn25472(m, 136)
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
	b = Fn24122(m, c, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23937328
	if l0 != b {
		goto d
	}
e:
	goto c
d:
	Fn24762(m, b, l0)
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
func Fn24705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 24309316
	i = Fn12170(m, l4, 23917656, 23894368, h)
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23939876
	c = b + 16
	t = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if j == 0 {
		goto d
	}
	f = Fn26959(m, j)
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
	y = Fn26714(m, c)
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
	H = Fn26714(m, b+80)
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
func Fn24793(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn25472(m, 16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23940748
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k < j {
		goto g
	}
	c = k >> 5
h:
	e = Fn25472(m, c<<1+2)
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
func Fn25054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, c, u, v, w, x, d, y, z, f, A, i int32
	var B, C, D, g, j, k, l, n, E, o, h, F, p, e, G int32
	var H, I int64
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w == 30 {
		goto c
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 32
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	d = b + 8
	y = *(*int32)(unsafe.Add(a, _consts[134]))
	z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	f = *(*int32)(unsafe.Add(a, uint32(y+z<<2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto d
	}
	A = Fn28022(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
e:
	I = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	h = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < F {
		goto i
	}
	if h == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if p != 0 {
		goto k
	}
	e = 9357320
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e == 0 {
		goto m
	}
	G = Fn28022(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
n:
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = D
	j = i
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		goto p
	}
	n = 9357320
q:
	E = Fn28025(m, n, C, B)
	a = m.M
	if E == 0 {
		h = k
		goto h
	}
	o = j - 1
	if o != 0 {
		g = g + 4
		j = o
		goto o
	}
	goto g
p:
	n = l
	goto q
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto b
k:
	e = p
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto n
}
func Fn25186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = Fn26695(m, l1, c+14, 0, 1)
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
func Fn25281(m *base.Module, l0 int32) {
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
	T = Fn26714(m, l0+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn24939(m, l0)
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
	J = Fn25188(m, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn24939(m, J)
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
	D = Fn25188(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn24939(m, D)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto p
	}
a:
	return
j:
	Q = Fn26607(m, t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn24939(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, f, o, p, q, g, h, r, s, i, t, j, u, v, w int32
	var e, x, y, k, z, A, d, B, b int32
	var l int64
	n = m.G0
	c = n - 16
	m.G0 = c
	f = -1
	if l1 == f {
		b = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	i = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, q, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = i
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < v {
		b = -1
		goto a
	}
	l = Fn26984(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if l == base.I64_extend_i32_s(l1) {
		goto f
	}
	e = l1
g:
	x = Fn25497(m, l0, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+52))
	d = m.T0[A].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if d == -1 {
		b = d
		goto a
	}
	if l != base.I64_extend_i32_s(d) {
		e = d
		goto g
	}
	b = d
a:
	m.G0 = c + 16
	return b
c:
	b = l1
	goto a
b:
	return 0
d:
	Fn26994(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto e
f:
	b = l1
	goto a
}
func Fn25501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, g, n, o, d, p, q, r, s, h, i, t, u, v, w int32
	var j, x, y, e, z, A, k, B, C, f, D, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+64))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if uint32(d+1) < 2 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, i, s, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = v
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < y {
		c = -1
		goto b
	}
	e = d
g:
	z = Fn25497(m, l0, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+48))
	f = m.T0[C].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if uint32(f-1) < 4294967294 {
		e = f
		goto g
	}
	c = f
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	c = d
	goto b
e:
	c = d
	goto b
f:
	Fn26994(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25502(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, g, n, o, d, p, q, r, s, h, i, t, u, v, w int32
	var j, x, y, e, z, A, k, B, C, f, D, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+48))
	d = m.T0[o].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if uint32(d+1) < 2 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, i, s, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = v
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < y {
		c = -1
		goto b
	}
	e = d
g:
	z = Fn25497(m, l0, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+48))
	f = m.T0[C].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if uint32(f-1) < 4294967294 {
		e = f
		goto g
	}
	c = f
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	c = d
	goto b
e:
	c = d
	goto b
f:
	Fn26994(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25652(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn25472(m, 64)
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
	e = Fn25472(m, c<<2)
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
	Fn25474(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto o
g:
	v = Fn26707(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25866(m *base.Module, l0 int32) int32 {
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
	Fn25889(m, b, i)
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
func Fn25944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, q, c, r, s, t, u, d, v, h, w, i, x, j, f, y int32
	var g, k, l, z, n, A, B, o, C, D, E, F, G, H, e, I int32
	var J, p int32
	_ = I
	b = 0
	q = m.G0
	c = q + -64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r <= b {
		goto c
	}
	p = b
d:
	m.G0 = c - -64
	return p
c:
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if h&1 != 0 {
		goto e
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if i&1 != 0 {
		e = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = base.I32_extend16_s(h)
	if j < 0 {
		goto f
	}
	f = j >> 5
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = base.I32_extend16_s(i)
	if g < 0 {
		goto h
	}
	k = g >> 5
i:
	if f != k {
		e = b
		goto a
	}
	l = l0 + 8
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if g&2 != 0 {
		goto j
	}
	n = z
k:
	A = *(*int32)(unsafe.Add(a, uint32(l)+16))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if B&2 != 0 {
		goto l
	}
	o = A
m:
	C = Fn28009(m, o, n, f<<1)
	a = m.M
	if base.B2i32(C == 0) == 0 {
		e = b
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+56))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l2, D)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	e = G
a:
	I = Fn26714(m, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		p = e
		goto d
	}
b:
	return 0
e:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if w&1 != 0 {
		goto n
	}
	e = b
	goto a
f:
	f = x
	goto g
h:
	k = y
	goto i
j:
	n = d + 6
	goto k
l:
	o = l0 + 14
	goto m
}
func Fn25967(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24309316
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
	Fn26754(m, b+16, b+8)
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
	aq = Fn26753(m, l1, b+16, X, Z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn26714(m, b+16)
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
func Fn25986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, o, b, p, q, r, g, h, i, j, e, s, t, u, v, c int32
	var w, x, y, z, A, B, C, D, k, E, F, G, H, I, J, l int32
	var K, L, N, f, O, P, n int32
	_, _, _ = G, I, O
	d = 0
	o = m.G0
	b = o - 128
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p <= d {
		goto f
	}
	n = d
g:
	m.G0 = b + 128
	return n
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch q {
	case 0:
		i = 9357320
		goto c
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = Fn26714(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = f
	goto g
d:
	e = Fn26705(m, b - -64, j, -1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if t&1 != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+92))
	c = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, l2, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		f = d
		goto b
	}
	if l3 == 0 {
		goto k
	}
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+28))
	k = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, b, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		goto l
	}
e:
	I = Fn26714(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = k
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.T0[L].(func(*base.Module, int32))(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = l
	goto b
c:
	j = i
	goto d
h:
	i = l1 + 19
	goto c
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if g != 0 {
		goto n
	}
	h = 9357320
o:
	j = h
	goto d
n:
	h = g
	goto o
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	f = d
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+28))
	z = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, 0, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = z
	goto m
l:
	Fn25940(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn25655(m, b, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn26115(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, e, g, h, i, b, j, c int32
	d = 1
	if uint32(l0) <= 55295 {
		f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[135]))))
		b = l0&31 + f<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				e = 640
			} else {
				e = 0
			}
			g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+e)+uint32(_consts[135]))))
			b = l0&31 + g<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4756
			} else {
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[136]))))
				i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+h<<1)+uint32(_consts[135]))))
				b = l0&31 + i<<2
			}
		}
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[135]))))
	if d<<(uint(j)%32)&28672 != 0 {
		c = d
	} else {
		if 159 < l0 {
			c = 0
		} else {
			c = base.B2i32(l0&-4 == 28) | base.B2i32(l0 == 133) | base.B2i32(uint32(l0-9) < 5)
		}
	}
	return c
}
func Fn26124(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, h, b, i, j, d, k, l int32
	if l1 != 0 {
		if uint32(l0) <= 55295 {
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[137]))))
			b = l0&31 + e<<2
		} else {
			if uint32(l0) <= 65535 {
				if uint32(l0) < 56320 {
					c = 640
				} else {
					c = 0
				}
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[137]))))
				b = l0&31 + f<<2
			} else {
				if 1114111 < uint32(l0) {
					b = 6052
				} else {
					g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[138]))))
					h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[137]))))
					b = l0&31 + h<<2
				}
			}
		}
		i = 0
		*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(i)
		j = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[137]))))
		d = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[139])))
		k = int32(uint32(d) >> 26)
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(k)
		l = int32(uint32(d)>>24) & 3
		*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(l)
	} else {
	}
	return
}
func Fn26185(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, i, b, g, n, o, j, c, e, k, l, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d <= f {
		goto c
	}
	i = 1
	b = f + i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(g+f<<(uint(i)%32)))))
	if n&64512 != 55296 {
		c = b
		goto b
	}
	if b == d {
		c = b
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(g+b<<1))))
	if o&64512 != 56320 {
		c = b
		goto b
	}
	j = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	c = j
b:
	if d <= c {
		goto c
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(g+c<<1))))
	if e&64512 != 55296 {
		h = e
		goto a
	}
	k = c + 1
	if k == d {
		h = e
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g+k<<1))))
	if l&64512 != 56320 {
		h = e
		goto a
	}
	return e<<10 + l - 56613888
a:
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	h = 65535
	goto a
}
func Fn26206(m *base.Module, l0 int32) {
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
	Fn26195(m, x)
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
	Fn25474(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
b:
	return
d:
	Fn26224(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
a:
	return
f:
	Fn26224(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto g
h:
	Fn26224(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
j:
	Fn26224(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto k
l:
	Fn26224(m, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto m
n:
	Fn26224(m, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto o
p:
	Fn26224(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto q
r:
	Fn26224(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto s
t:
	Fn26224(m, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto u
v:
	Fn26224(m, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26372(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, g, e, h int32
	var i, j, k, l, n, o, p, q, f int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 <= 1 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, _consts[143]))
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
	i = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int64)(unsafe.Add(a, _consts[143]))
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
func Fn26384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn26397(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, w, c, l, x, d, y, z, n, A, f, g, h, o, p int32
	var q, i, r, j, k, B, C, D, e, s, E, F, G, H, I, t int32
	var J, K, L, N, O, u int32
	_ = H
	v = m.G0
	b = v - 80
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if w != 0 {
		goto e
	}
	u = 0
f:
	m.G0 = b + 80
	return u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	c = b + 68
	l = 9131653
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	x = Fn28022(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d != y {
		goto g
	}
	if d != 0 {
		goto h
	}
i:
	k = 3
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k < B {
		goto j
	}
k:
	e = b + 60
	s = 9205710
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	E = Fn28022(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = Fn25464(m, l0, F, G, b+76)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	u = 1
	goto f
c:
	Fn26505(m, b+4, t, b+76)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn25459(m, l0, b+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if L == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25474(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = z
	goto c
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	f = 0
	if d == f {
		j = f
		goto d
	}
	g = n
	h = A
	o = d
l:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == q {
		goto m
	}
	j = p - q
d:
	if j != 0 {
		t = n
		goto c
	}
	goto i
m:
	i = 1
	r = o - i
	if r != 0 {
		g = g + i
		h = h + i
		o = r
		goto l
	}
	j = f
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(C+k))) = uint8(D)
	goto k
a:
	return 0
}
func Fn26428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, I, d, q, l, J, r, h, i, K, L, N, O, P, e, Q int32
	var s, t, n, f, u, o, p, v, R, w, x, y, z, A, B, C int32
	var b, c, D, S, E, T, F, U, G, V, j, W, X, Y, Z, H int32
	var k, aa int32
	g = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	k = g
a:
	if l1 != 0 {
		goto e
	}
f:
	m.G0 = d + 16
	return k
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	k = g
	goto a
d:
	l = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if l == 0 {
		k = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = r << 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto h
	}
	O = Fn25472(m, h+14)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	e = O
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 10
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = e
	t = Q
j:
	n = s + 4
	f = t + 1
	if f <= 0 {
		goto c
	}
	u = f & 7
	if u == 0 {
		goto k
	}
	o = l
	p = n
	v = u
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(R)
	w = p + 2
	x = 1
	y = o + x
	z = v - x
	if z != 0 {
		o = y
		p = w
		v = z
		goto l
	}
	A = y
	B = w
	C = f & -8
m:
	if uint32(f) < 8 {
		goto c
	}
	b = A
	c = B
	D = C + 8
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(S)
	E = 2
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	*(*uint16)(unsafe.Add(a, uint32(c+E))) = uint16(T)
	F = 4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+E))))
	*(*uint16)(unsafe.Add(a, uint32(c+F))) = uint16(U)
	G = 6
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint16)(unsafe.Add(a, uint32(c+G))) = uint16(V)
	j = 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b+F))))
	*(*uint16)(unsafe.Add(a, uint32(c+j))) = uint16(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(Z)
	H = D - j
	if j < H {
		b = b + j
		c = c + 16
		D = H
		goto n
	}
c:
	k = n
	goto a
b:
	return 0
h:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if h+2 <= K {
		s = i
		t = r
		goto j
	}
	L = Fn25473(m, i, h+14)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	e = L
	goto i
k:
	A = l
	B = n
	C = f
	goto m
e:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	goto f
}
func Fn26525(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn25472(m, 8)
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
	e = Fn25472(m, c<<2)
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
	Fn25474(m, r)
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
func Fn26542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn27962(m, l1, 8992232)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		g = e
		goto b
	}
	o = Fn27976(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn27975(m, b, 0, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = Fn27976(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn27975(m, b, o, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v < 0 {
		goto d
	}
	x = Fn27949(m, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == 0 {
		f = i
		goto c
	}
	Fn27950(m, b)
	a = m.M
	f = i
c:
	j = 0
	if base.B2i32(int32(uint32(f)>>5)&1 == j)&base.B2i32(21 <= d) == j {
		goto e
	}
	c = Fn25472(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	k = 1
	D = Fn27972(m, c, k, d, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != d {
		goto g
	}
	I = Fn27952(m, b)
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
	y = Fn27952(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
f:
	B = Fn27952(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return 0
g:
	Fn25474(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn27952(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
}
func Fn26680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, p, q, r, s, j, g, c, t, k, u, v, l, b, h, d int32
	var w, x, n, y, z, e, f, o, A, B, C, D int32
	_, _, _ = q, y, A
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i < p {
		goto b
	}
	q = Fn26631(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	j = base.I32_div_s(s, int32(2))
	if j <= 0 {
		goto c
	}
	g = -1
	c = i
e:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = *(*int32)(unsafe.Add(a, uint32(t+c<<3)))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = *(*int32)(unsafe.Add(a, uint32(u+c<<3+4)))
	l = v - 1
	if k <= l {
		goto f
	}
	f = g
g:
	o = c + 1
	if o != j {
		g = f
		c = o
		goto e
	}
	if f < 0 {
		goto c
	}
	A = Fn26597(m, l0, f, 1114111)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if C&1 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < D {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
b:
	return
a:
	return
f:
	b = g
	h = k - 1
h:
	d = h + 1
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto i
	}
	if b < 0 {
		e = b
		goto d
	}
	y = Fn26597(m, l0, b, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = -1
d:
	if d != l {
		b = e
		h = d
		goto h
	}
	f = e
	goto g
i:
	if b < 0 {
		goto j
	}
	n = b
k:
	e = n
	goto d
j:
	n = d
	goto k
}
func Fn26704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, k, l, f, b, g, n, h, i, d, c, j int32
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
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
func Fn26747(m *base.Module, l0 int32) int32 {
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
	u = Fn26702(m, l0, b+o, -1, o, g, g)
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
func Fn26790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, w, c, f, x, y, b, z, A, B, C, D, d, E, j, F int32
	var k, l, g, n, o, G, h, p, q, H, r, I, s, J, e, K int32
	var t, u, L, N, v int32
	i = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	f = Fn25692(m, c+12)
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
func Fn26874(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn25472(m, 224)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn25472(m, 28)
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
	p = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	y = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	f = 0
	base.MemoryFill(m, c, f, int32(224))
	g = Fn26850(m, f, l0, 8418470, 2, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn26859(m, g, 8549101, c, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= 0 {
		goto g
	}
	Fn26834(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn25474(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn25474(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = d
h:
	Fn26834(m, g)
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
	Fn25474(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn25474(m, c)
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
func Fn27073(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, d, n, f, g, h, c, o, e, p, q, i, j, k, r int32
	var s, t int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l <= 0 {
		goto a
	}
b:
	return
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b <= -2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < d {
		goto d
	}
	if 1073741824 <= d {
		goto e
	}
	f = 1
	g = d << (uint(f) % 32)
	h = b + f
	if h < g {
		goto f
	}
	c = h
g:
	if 536870912 <= uint32(c) {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = Fn25473(m, o, c<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto i
	}
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = q
	j = e
k:
	k = 2
	*(*int32)(unsafe.Add(a, uint32(j+i<<(uint(k)%32)))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(r+s<<(uint(k)%32)))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t + 1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = b
	j = n
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
f:
	c = g
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
i:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
}
func Fn27095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn25473(m, l, d<<2)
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
func Fn27102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn25473(m, l, d<<3)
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
func Fn27130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, t, u, i, g, c, j, d, k, v, l, n, w, o, x int32
	var y, h, e, p, z, q, r, A, f int32
	s = m.G0
	b = s - 16
	m.G0 = b
	t = Fn28015(m, l1, 8703221)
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
	Fn27233(m, l3, 9279862, b)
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
	i = 8610294
j:
	g = 8852528
	c = i
	goto f
i:
	i = 8807194
	goto j
k:
	if l4 != 0 {
		goto l
	}
	y = Fn28022(m, c)
	a = m.M
	h = y + 1
	e = Fn28044(m, h)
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
	Fn27233(m, l3, 8397351, p)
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
	v = Fn28015(m, k, g)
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
	Fn28045(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	f = d
	goto b
l:
	o = Fn27131(m, c, l3)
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
func Fn27143(m *base.Module, l0 int32) {
	a := m.M
	var d, k, b, l, c, g, h, e, n, o, p, q, r, s, i, t int32
	var j, u, v, f, w, x int32
	_ = q
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	if l0 == d {
		goto a
	}
	if l0 == 25523552 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if 0 < l {
		goto b
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	Fn28045(m, v)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if f != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn28045(m, x)
	a = m.M
	Fn28045(m, l0)
	a = m.M
a:
	m.G0 = b + 16
	return
b:
	c = d
	g = d
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	e = h + c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if n == 1 {
		goto g
	}
	i = h
h:
	t = *(*int32)(unsafe.Add(a, uint32(i+c+4)))
	Fn28045(m, t)
	a = m.M
	j = g + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j < u {
		c = c + 20
		g = j
		goto f
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, 5, b+12, o)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		i = s
		goto h
	}
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = w
	Fn28045(m, f)
	a = m.M
	goto d
}
func Fn27166(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn27228(m, l0, 8510731, 0)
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
	G = Fn27214(m, j, l0)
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
	J = Fn27224(m, l0)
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
	O = Fn27214(m, o, l0)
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
	R = Fn27224(m, l0)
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
	U = Fn27229(m, l0)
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
	u = Fn27214(m, f, l0)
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
	y = Fn28022(m, l1)
	a = m.M
	d = y + 1
	z = Fn27214(m, x+d, l0)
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
	D = Fn27224(m, l0)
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
func Fn27383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn27376(m, a+1048, l1, l2)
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
	*(*int32)(unsafe.Add(b, _consts[4])) = 28
	d = -1
	goto b
a:
	return 0
h:
	j = h - c
	q = *(*int32)(unsafe.Add(b, uint32(a)+1060))
	k = Fn27978(m, c, 1, j, q)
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
func Fn27553(m *base.Module, l0 int32, l1 int32) {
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
func Fn27603(m *base.Module, l0 int32) {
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
	Fn28045(m, i)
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
	Fn28045(m, l)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn28045(m, n)
	a = m.M
	Fn28045(m, b)
	a = m.M
	goto d
h:
	c = f
r:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn28045(m, q)
	a = m.M
	Fn28045(m, c)
	a = m.M
	if g != 0 {
		c = g
		goto r
	}
	goto i
l:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn28045(m, t)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn28045(m, u)
	a = m.M
	Fn28045(m, d)
	a = m.M
	goto m
p:
	h = Fn28022(m, e)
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
func Fn27631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, F, e, g, h, o, p, c, q, G, i, b, d, H, I, J int32
	var r, K, L, s, t, N, u, O, P, v, w, Q, R, j, x, S int32
	var T, U, V, W, y, f, X, Y, z int32
	var A, B, Z, k, C, aa, l, D, ab, E int64
	n = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	g = e + 12
	A = 4
	if g == 0 {
		goto i
	}
	p = Fn28044(m, 24)
	a = m.M
	if p == 0 {
		i = n
		goto b
	}
	c = p
	q = g
j:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(base.B2i32(g == 0))
	i = c
b:
	b = i
k:
	if b == 0 {
		goto l
	}
	if l1 != 0 {
		goto m
	}
n:
	f = 0
a:
	if b != 0 {
		goto o
	}
p:
	z = f
q:
	m.G0 = e + 16
	return z
i:
	h = Fn28044(m, base.I32_wrap_i64(A))
	a = m.M
	if h == 0 {
		i = n
		goto b
	}
	o = Fn28044(m, 24)
	a = m.M
	if o != 0 {
		c = o
		q = h
		goto j
	}
	Fn28045(m, h)
	a = m.M
	b = 0
	goto k
l:
	z = -1
	goto q
m:
	d = l1
r:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l2&768&H == 0 {
		goto c
	}
	B = 0
	Z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(Z) < uint64(B) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(J)
t:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if K != 1 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(k) {
		goto d
	}
	C = k + 2
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(C) <= uint64(aa) {
		goto u
	}
d:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
e:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if O != 1 {
		goto f
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551613 < uint64(l) {
		goto f
	}
	D = l + 2
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(D) <= uint64(ab) {
		goto v
	}
f:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R == 0 {
		goto w
	}
	x = -1
	S = Fn27658(m, l0, e+12, 4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	if S < 0 {
		f = x
		goto a
	}
	E = int64(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if E == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = Fn27658(m, l0, U, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto h
	}
	if V < 0 {
		f = x
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y != 0 {
		d = y
		goto r
	}
	goto n
s:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(I)
	goto t
u:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	t = s + base.I32_wrap_i64(k)
	N = int32(uint32(r) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(r)
	goto e
v:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	w = v + base.I32_wrap_i64(l)
	Q = int32(uint32(u) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(u)
	goto g
w:
	j = l0 + 8
	if j != 0 {
		goto x
	}
y:
	f = -1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 20
	goto y
h:
	return 0
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if X == 1 {
		goto z
	}
A:
	Fn28045(m, b)
	a = m.M
	goto p
z:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, Y)
	a = m.M
	goto A
}
func Fn27658(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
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
	cE = *(*int32)(unsafe.Add(a, uint32((cD^I)&255<<2)+uint32(_consts[148])))
	X = cE ^ int32(uint32(I)>>8)
	if n == 1 {
		o = X
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	bi = 2
	cG = *(*int32)(unsafe.Add(a, uint32((cF^X)&255<<(uint(bi)%32))+uint32(_consts[148])))
	Y = cG ^ int32(uint32(X)>>8)
	if n == bi {
		o = Y
		goto a
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cI = *(*int32)(unsafe.Add(a, uint32((cH^Y)&255<<2)+uint32(_consts[148])))
	Z = cI ^ int32(uint32(Y)>>8)
	if n == 3 {
		o = Z
		goto a
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	cK = *(*int32)(unsafe.Add(a, uint32((cJ^Z)&255<<2)+uint32(_consts[148])))
	aa = cK ^ int32(uint32(Z)>>8)
	if n == 4 {
		o = aa
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	cM = *(*int32)(unsafe.Add(a, uint32((cL^aa)&255<<2)+uint32(_consts[148])))
	ab = cM ^ int32(uint32(aa)>>8)
	if n == 5 {
		o = ab
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	cO = *(*int32)(unsafe.Add(a, uint32((cN^ab)&255<<2)+uint32(_consts[148])))
	ac = cO ^ int32(uint32(ab)>>8)
	if n == 6 {
		o = ac
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	cQ = *(*int32)(unsafe.Add(a, uint32((cP^ac)&255<<2)+uint32(_consts[148])))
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
	cS = Fn27676(m, K, l1, l2, 11)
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
	ah = Fn27692(m, ag)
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
	bs = *(*int32)(unsafe.Add(a, uint32((br^B)&255<<2)+uint32(_consts[148])))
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
	bu = *(*int32)(unsafe.Add(a, uint32((bt^O)&255<<(uint(P)%32))+uint32(_consts[148])))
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
	bw = *(*int32)(unsafe.Add(a, uint32((bv^Q)&255<<2)+uint32(_consts[148])))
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
	by = *(*int32)(unsafe.Add(a, uint32((bx^R)&255<<2)+uint32(_consts[148])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[149])))
	x = 14
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(x)%32))&e)+uint32(_consts[150])))
	y = 6
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(y)%32))&e)+uint32(_consts[151])))
	z = 255
	A = 2
	bD = *(*int32)(unsafe.Add(a, uint32(C&z<<(uint(A)%32))+uint32(_consts[152])))
	aB = bA ^ (bB ^ (bC ^ bD))
	bE = *(*int32)(unsafe.Add(a, uint32(r+16)))
	D = bE ^ az
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[149])))
	bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(x)%32))&e)+uint32(_consts[150])))
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(y)%32))&e)+uint32(_consts[151])))
	bI = *(*int32)(unsafe.Add(a, uint32(D&z<<(uint(A)%32))+uint32(_consts[152])))
	aC = bF ^ (bG ^ (bH ^ bI))
	bJ = *(*int32)(unsafe.Add(a, uint32(r+12)))
	E = bJ ^ ay
	bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[149])))
	bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(x)%32))&e)+uint32(_consts[150])))
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(y)%32))&e)+uint32(_consts[151])))
	bN = *(*int32)(unsafe.Add(a, uint32(E&z<<(uint(A)%32))+uint32(_consts[152])))
	aD = bK ^ (bL ^ (bM ^ bN))
	bO = *(*int32)(unsafe.Add(a, uint32(r+8)))
	F = bO ^ aw
	bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(w)%32))&e)+uint32(_consts[149])))
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(x)%32))&e)+uint32(_consts[150])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(y)%32))&e)+uint32(_consts[151])))
	bS = *(*int32)(unsafe.Add(a, uint32(F&z<<(uint(A)%32))+uint32(_consts[152])))
	aE = bP ^ (bQ ^ (bR ^ bS))
	bT = *(*int32)(unsafe.Add(a, uint32(r+4)))
	G = bT ^ ax
	bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(w)%32))&e)+uint32(_consts[149])))
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(x)%32))&e)+uint32(_consts[150])))
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(y)%32))&e)+uint32(_consts[151])))
	bX = *(*int32)(unsafe.Add(a, uint32(G&z<<(uint(A)%32))+uint32(_consts[152])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[148])))
	aO = int32(uint32(aN)>>(uint(b)%32)) ^ b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[148])))
	aP = int32(uint32(aO)>>(uint(b)%32)) ^ b4
	b5 = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[148])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[148])))
	aR = b1 ^ (b6 ^ aK) ^ int32(uint32(aQ)>>(uint(b)%32))
	b7 = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[148])))
	aS = int32(uint32(aR)>>(uint(b)%32)) ^ b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[148])))
	aT = int32(uint32(aS)>>(uint(b)%32)) ^ b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aT&c<<(uint(d)%32))+uint32(_consts[148])))
	aU = int32(uint32(aT)>>(uint(b)%32)) ^ b9
	ca = *(*int32)(unsafe.Add(a, uint32(aU&c<<(uint(d)%32))+uint32(_consts[148])))
	aV = b0 ^ (ca ^ aJ) ^ int32(uint32(aU)>>(uint(b)%32))
	cb = *(*int32)(unsafe.Add(a, uint32(aV&c<<(uint(d)%32))+uint32(_consts[148])))
	aW = int32(uint32(aV)>>(uint(b)%32)) ^ cb
	cc = *(*int32)(unsafe.Add(a, uint32(aW&c<<(uint(d)%32))+uint32(_consts[148])))
	aX = int32(uint32(aW)>>(uint(b)%32)) ^ cc
	cd = *(*int32)(unsafe.Add(a, uint32(aX&c<<(uint(d)%32))+uint32(_consts[148])))
	aY = int32(uint32(aX)>>(uint(b)%32)) ^ cd
	ce = *(*int32)(unsafe.Add(a, uint32(aY&c<<(uint(d)%32))+uint32(_consts[148])))
	aZ = bZ ^ (ce ^ aL) ^ int32(uint32(aY)>>(uint(b)%32))
	cf = *(*int32)(unsafe.Add(a, uint32(aZ&c<<(uint(d)%32))+uint32(_consts[148])))
	a0 = int32(uint32(aZ)>>(uint(b)%32)) ^ cf
	cg = *(*int32)(unsafe.Add(a, uint32(a0&c<<(uint(d)%32))+uint32(_consts[148])))
	a1 = int32(uint32(a0)>>(uint(b)%32)) ^ cg
	ch = *(*int32)(unsafe.Add(a, uint32(a1&c<<(uint(d)%32))+uint32(_consts[148])))
	a2 = int32(uint32(a1)>>(uint(b)%32)) ^ ch
	ci = *(*int32)(unsafe.Add(a, uint32(a2&c<<(uint(d)%32))+uint32(_consts[148])))
	a3 = bY ^ (ci ^ aM) ^ int32(uint32(a2)>>(uint(b)%32))
	cj = *(*int32)(unsafe.Add(a, uint32(a3&c<<(uint(d)%32))+uint32(_consts[148])))
	a4 = int32(uint32(a3)>>(uint(b)%32)) ^ cj
	ck = *(*int32)(unsafe.Add(a, uint32(a4&c<<(uint(d)%32))+uint32(_consts[148])))
	a5 = int32(uint32(a4)>>(uint(b)%32)) ^ ck
	cl = *(*int32)(unsafe.Add(a, uint32(a5&c<<(uint(d)%32))+uint32(_consts[148])))
	a6 = int32(uint32(a5)>>(uint(b)%32)) ^ cl
	cm = *(*int32)(unsafe.Add(a, uint32(a6&c<<(uint(d)%32))+uint32(_consts[148])))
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
	co = *(*int32)(unsafe.Add(a, uint32((cn^V)&k<<(uint(j)%32))+uint32(_consts[148])))
	h = 8
	a8 = co ^ int32(uint32(V)>>(uint(h)%32))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	cq = *(*int32)(unsafe.Add(a, uint32((cp^a8)&k<<(uint(j)%32))+uint32(_consts[148])))
	a9 = int32(uint32(a8)>>(uint(h)%32)) ^ cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(g+j))))
	cs = *(*int32)(unsafe.Add(a, uint32((cr^a9)&k<<(uint(j)%32))+uint32(_consts[148])))
	ba = int32(uint32(a9)>>(uint(h)%32)) ^ cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	cu = *(*int32)(unsafe.Add(a, uint32((ct^ba)&k<<(uint(j)%32))+uint32(_consts[148])))
	bb = int32(uint32(ba)>>(uint(h)%32)) ^ cu
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	cw = *(*int32)(unsafe.Add(a, uint32((cv^bb)&k<<(uint(j)%32))+uint32(_consts[148])))
	bc = int32(uint32(bb)>>(uint(h)%32)) ^ cw
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	cy = *(*int32)(unsafe.Add(a, uint32((cx^bc)&k<<(uint(j)%32))+uint32(_consts[148])))
	bd = int32(uint32(bc)>>(uint(h)%32)) ^ cy
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	cA = *(*int32)(unsafe.Add(a, uint32((cz^bd)&k<<(uint(j)%32))+uint32(_consts[148])))
	be = int32(uint32(bd)>>(uint(h)%32)) ^ cA
	bf = 7
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(g+bf))))
	cC = *(*int32)(unsafe.Add(a, uint32((cB^be)&k<<(uint(j)%32))+uint32(_consts[148])))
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
func Fn27713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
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
				y = *(*int32)(unsafe.Add(a, uint32((x^j)&255<<2)+uint32(_consts[148])))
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
				D = *(*int32)(unsafe.Add(a, uint32((C^q)&255<<2)+uint32(_consts[148])))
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
func Fn27905(m *base.Module, l0 float32) float32 {
	a := m.M
	var c int32
	var d, e, f float32
	var k, l, g, h, i, b, n, o float64
	var j, p int64
	c = int32(uint32(base.I32_reinterpret_f32(l0))>>20) & 2047
	if uint32(c) < 1067 {
		goto a
	}
	if base.F32_eq(l0, math.Float32frombits(uint32(0xff800000))) != 0 {
		f = float32(0)
		goto b
	}
	if 2040 <= uint32(c) {
		goto c
	}
	if base.F32_gt(l0, float32(88.72283)) != 0 {
		goto d
	}
	if base.F32_lt(l0, float32(-103.97208)) == 0 {
		goto a
	}
	e = float32(2.524355e-29)
	return base.F32_mul(e, e)
b:
	return f
a:
	k = *(*float64)(unsafe.Add(a, _consts[153]))
	l = *(*float64)(unsafe.Add(a, _consts[154]))
	g = base.F64_mul(l, base.F64_promote_f32(l0))
	h = *(*float64)(unsafe.Add(a, _consts[155]))
	i = base.F64_add(g, h)
	b = base.F64_sub(g, base.F64_sub(i, h))
	n = *(*float64)(unsafe.Add(a, _consts[156]))
	o = *(*float64)(unsafe.Add(a, _consts[157]))
	j = base.I64_reinterpret_f64(i)
	p = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(j)&31<<3)+uint32(_consts[158])))
	f = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(k, b), n), base.F64_mul(b, b)), base.F64_add(base.F64_mul(o, b), float64(1))), base.F64_reinterpret_i64(j<<47+p)))
	goto b
c:
	return base.F32_add(l0, l0)
d:
	d = float32(1.5845633e+29)
	return base.F32_mul(d, d)
}
func Fn27919(m *base.Module, l0 float64) float64 {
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
			x = Fn27895(m, l0, i)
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
func Fn28031(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, d, P, Q, e, i, R, j, k, B, S, C, D, E, l int32
	var n, T, o, F, p, q, G, U, r, b, V, H, W, X, c, s int32
	var Y, Z, t, u, I, aa, J, K, L, v, w, ab, x, N, f, y int32
	var ac, ad, O int32
	var g, h int64
	_, _ = P, W
	z = 0
	if l0 == z {
		goto d
	}
	d = l0
e:
	P = 9356698
	Q = m.G0
	e = Q - 32
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	i = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if i == 0 {
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if R != 0 {
		goto g
	}
	q = 0
h:
	G = q + 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d+q))))
	if U == i {
		q = G
		goto h
	}
	r = G - 1
b:
	b = r + d
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if V == 0 {
		goto i
	}
	W = 9356698
	X = m.G0
	c = X - 32
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if s != 0 {
		goto j
	}
k:
	Z = Fn28014(m, b, base.I32_extend8_s(s))
	a = m.M
	f = Z
a:
	m.G0 = c + 32
	y = f - b + b
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ac != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = 0
	O = b
m:
	return O
d:
	A = *(*int32)(unsafe.Add(a, _consts[161]))
	if A == 0 {
		O = z
		goto m
	}
	d = A
	goto e
f:
	r = 0
	goto b
g:
	j = 9356699
	k = i
n:
	B = e + int32(uint32(k)>>3)&28
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = int32(int64(S) | int64(C<<(uint(k)%32)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D != 0 {
		j = j + C
		k = D
		goto n
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if E == 0 {
		p = d
		goto c
	}
	l = d
	n = E
o:
	T = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(n)>>3)&28)))
	if int32(uint32(T)>>(uint(n)%32))&1 == 0 {
		p = l
		goto c
	}
	o = l + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if F != 0 {
		l = o
		n = F
		goto o
	}
	p = o
c:
	r = p - d
	goto b
i:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[161])) = H
	return H
p:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	t = 9356699
	u = s
q:
	I = c + int32(uint32(u)>>3)&28
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = int32(int64(aa) | int64(J<<(uint(u)%32)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if K != 0 {
		t = t + J
		u = K
		goto q
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if L == 0 {
		f = b
		goto a
	}
	v = b
	w = L
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(w)>>3)&28)))
	if int32(uint32(ab)>>(uint(w)%32))&1 != 0 {
		f = v
		goto a
	}
	x = v + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if N != 0 {
		v = x
		w = N
		goto r
	}
	f = x
	goto a
j:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if Y != 0 {
		goto p
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[161])) = y + 1
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ad)
	return b
}
