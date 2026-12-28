//go:build !arm64 && !amd64

package p169

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p168"
	"unsafe"
)

func Fn173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, g, q, r, s, h, d, e, t, u, v int32
	var c, w, x, y, i, z, A, B, C, D, j, E, F, G, f, H int32
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if n == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9561(m, l, g, 9066408, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != -1 {
		goto e
	}
f:
	m.G0 = b + 32
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	d = h - 8
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c-8))))
	if w == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(c-16)))
	z = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if z == 2 {
		goto i
	}
	C = Fn352(m, e, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = C
j:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn320(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn146(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn146(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
i:
	A = Fn353(m, e, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = A
	goto j
}
func Fn183(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, c, i, j, k, e, l, n, o, f, b, p, q, r, s int32
	var t, g, u, v, w, x, y, z int32
	var A int64
	h = m.G0
	d = 16
	c = h - d
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if j == 8 {
		goto c
	}
	e = 0
d:
	l = Fn9561(m, i, e, 9067766, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	b = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if b == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
a:
	m.G0 = c + 16
	return
c:
	e = l0 + d
	goto d
b:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Fn146(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+216))
	switch s - 1 {
	case 0:
		goto g
	case 1:
	case 2:
		goto h
	default:
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + z*3600
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto a
h:
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = Fn310(m, A, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	Fn328(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, l, n, f, g, o, p, q, h, i, c, r, s int32
	var t, u, v, e, w int32
	var x, y, z, A int64
	d = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b+f))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if l == 8 {
		goto c
	}
	g = d
d:
	o = Fn9561(m, k, g, 8709035, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto e
	}
f:
	m.G0 = b + 48
	return
c:
	g = l0 + f
	goto d
a:
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	i = h - 8
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		goto g
	}
	x = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = x
	y = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	z = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	A = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	Fn338(m, c, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn341(m, u)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn146(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn196(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, p, q, e, f, g, r, s, t, h, i, u, v, w int32
	var x, j, k, y, z, A, B, C, D, c, E, F, l, G, H, n int32
	_ = C
	d = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b+e))) = b + 23
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(d)
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if q == 8 {
		goto c
	}
	g = d
d:
	r = Fn9561(m, p, g, 8989364, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	i = h - 8
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	k = j - 8
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if y == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = Fn9569(m, l1, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	l = Fn349(m, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-16))) = l
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	if H == 1 {
		goto g
	}
h:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(c-12))) = n
	*(*uint8)(unsafe.Add(a, uint32(c-8))) = uint8(n)
b:
	m.G0 = b + 32
	return
c:
	g = l0 + e
	goto d
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn146(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Fn146(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = 0
	goto h
}
func Fn267(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, q, r, s, t, b, j, c, e, f, u, k, v, d, w int32
	var x, y, z, g, A, h, B, C, D, E, l int32
	var i, n int64
	_, _ = s, y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = Fn9569(m, l1, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 16
	c = b - j
	e = q - j
	i = *(*int64)(unsafe.Add(a, uint32(e)))
	if 9223372035 < uint64(i) {
		d = 10
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 999999999 < uint32(f) {
		d = 11
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	k = 0
	v = (base.B2i32(f != k) | base.B2i32(i != 0)) & (u ^ 1)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(v)
	d = k
b:
	if d != 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(c)))
	if 2147483648 <= uint64(n) {
		goto e
	}
	g = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(n)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = -4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A & h
	B = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C & h
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D & h
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b-g))))
	if E != 0 {
		goto f
	}
	l = 2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	return
c:
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
a:
	return
d:
	Fn258(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = Fn9980(m, x, 9230319, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
f:
	l = 3
	goto g
}
func Fn295(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, g, s, t, u, d, D, v, w, h, c, E, e, f, x int32
	var i, j, k, l, n, y, F, z, G, A, o, B, p, H, q, C int32
	var I int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = r
	g = r
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch s - 9 {
	case 0, 23, 36, 37, 38:
		goto e
	default:
	}
	if uint32((s&223-65)&255) <= 25 {
		goto f
	}
	w = b
g:
	h = w - g
	c = Fn9493(m, 1, h+1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
i:
	e = 9385480
	f = 8688136
	x = 0
j:
	i = Fn27955(m, c)
	a = m.M
	j = Fn27955(m, f)
	a = m.M
	if c == f {
		goto k
	}
	if uint32(i) < uint32(j) {
		goto l
	}
	k = j
m:
	if k == 0 {
		goto b
	}
	l = c
	n = f
	y = k
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[5]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[5]))))
	if z == A {
		goto o
	}
	p = z - A
c:
	if p == 0 {
		goto p
	}
	q = x
q:
	C = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if C != 0 {
		e = e + 12
		f = C
		x = q
		goto j
	}
	Fn9438(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return q
e:
	t = 1
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	b = u
	g = g + t
	goto d
f:
	d = b + 1
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	v = d + 1
	if uint32((D&223-65)&255) < 26 {
		d = v
		goto r
	}
	w = v - 1
	goto g
a:
	return 0
h:
	base.MemoryCopy(m, c, b, h)
	goto i
k:
	p = 0
	goto c
b:
	p = i - j
	goto c
l:
	k = i
	goto m
o:
	o = 1
	B = y - o
	if B != 0 {
		l = l + o
		n = n + o
		y = B
		goto n
	}
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	q = H
	goto q
}
func Fn515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, q, c, e, r, s, t, u, f, v, w, x, y, g, z, k int32
	var A, b, B, C, l, D, n, E, F, o, G, h, p, i, H, I int32
	var J, K, d int32
	j = 0
	q = m.G0
	c = q - 4096
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) < 8 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0+19)))
	if r^1701603686|(s^791624293) != 0 {
		goto c
	}
	t = Fn442(m, l0+16, e, c, l1, 1, l2, l3, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = j
		goto b
	}
	f = Fn14281(m, c, 8622652)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	x = Fn550(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = f
	i = x
g:
	H = Fn14230(m, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
d:
	if i != 0 {
		d = i
		goto b
	}
i:
	Fn441(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = c + 4096
	return d
c:
	g = Fn14289(m, l0+16, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	k = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	l = Fn17031(m, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l == 0 {
		h = k
		goto e
	}
	n = 0
	E = Fn16139(m, 312, 9105203, g, b+12, n, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != 0 {
		goto j
	}
	Fn17028(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = k
e:
	m.G0 = b + 16
	p = g
	i = h
	goto g
a:
	return 0
f:
	Fn441(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = j
	goto b
j:
	h = o
	goto e
h:
	Fn441(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var J, K, b, g, h, i, p, q, r, s, j, t, u, L, N, O int32
	var v, k, w, x, y, c, P, d, e, Q, z, R, S, f, A, T int32
	var U, V, B, C, l, n, D, E, F, G, o, H, I, W int32
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if J != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 153
	P = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = l0 - P
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	d = 1
	e = y
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+136))
	z = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = R | S<<8
	if 32 <= uint32(f) {
		goto g
	}
	A = z << (uint(f) % 32)
h:
	*(*int32)(unsafe.Add(a, uint32(l5)+136)) = Q | A
	T = *(*int32)(unsafe.Add(a, uint32(l5)+132))
	if uint32(T) < uint32(f) {
		goto i
	}
j:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(U) <= uint32(d+c) {
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+90)))
	B = e + V
	C = B + 2
	if l1 != 0 {
		goto k
	}
l:
	I = 0
m:
	if I != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1+C))))
	if W == 0 {
		d = d + 1
		e = B
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return 1
c:
	K = *(*int32)(unsafe.Add(a, uint32(l5)+36))
	b = K
	g = 0
n:
	if l1 != 0 {
		goto o
	}
p:
	u = 0
q:
	if u != 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b+2))))
	if L != 0 {
		goto b
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	x = N
	y = b
	c = g
r:
	if uint32(c) < uint32(x&65535) {
		goto e
	}
	goto d
b:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+90)))
	v = b + O
	k = g + 1
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(k) < uint32(w) {
		b = v
		g = k
		goto n
	}
	x = w
	y = v
	c = k
	goto r
o:
	h = l0
	i = b + 2
	p = l1
s:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != r {
		goto t
	}
	j = 1
	t = p - j
	if t != 0 {
		h = h + j
		i = i + j
		p = t
		goto s
	}
	goto p
t:
	if uint32(r) < uint32(q) {
		goto u
	}
	s = -1
v:
	u = s
	goto q
u:
	s = 1
	goto v
g:
	A = z
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l5)+132)) = f
	goto j
k:
	l = l0
	n = C
	D = l1
w:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if E != F {
		goto x
	}
	o = 1
	H = D - o
	if H != 0 {
		l = l + o
		n = n + o
		D = H
		goto w
	}
	goto l
x:
	if uint32(F) < uint32(E) {
		goto y
	}
	G = -1
z:
	I = G
	goto m
y:
	G = 1
	goto z
}
func Fn741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, b, i, v, f, w, x, j, y, c, k, l, n, g, h int32
	var o, z, d, A, B, p, C, D, e, q, E, r, F, s, G, H int32
	var I, J, K, L, N, O int32
	_ = N
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = b - 24
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != 0 {
		goto e
	}
f:
	j = 0
	Fn11869(m, j, 8915086, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
d:
	Fn9523(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return
	}
a:
	return
g:
	c = b - 8
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto h
	}
i:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(b-12))) = -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b-16))))
	if G == s {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = Fn19907(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
e:
	f = b - 20
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x != 0 {
		goto g
	}
	goto f
h:
	l = b - 12
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < n {
		goto k
	}
	r = k
l:
	Fn9438(m, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto i
k:
	g = 0
	h = n
	o = 0
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(z+g)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 != 0 {
		e = h
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		e = h
		goto c
	}
	Fn9438(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	e = D
c:
	q = o + 1
	if q < e {
		g = g + 4
		h = e
		o = q
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	r = E
	goto l
j:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11515(m, H+40, I, 368)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, r, b, f, s, g, t, d, u, v, h, i, w, j, k, l int32
	var n, x, e, o, y, p, z, A, B, C, q, D, E, F, G, H int32
	c = 0
	r = m.G0
	b = r - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != f {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	h = 1
	i = Fn9542(m, d, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto b
	}
	j = d
	k = h
	l = 9
	n = 4
f:
	Fn9525(m, l, k, 0, n, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = b + 272
	return
b:
	*(*int32)(unsafe.Add(a, _consts[8])) = b
	o = e + 16
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = 0
	z = Fn905(m, b+268, o, o+y, p, p, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+268))
	q = Fn886(m, C, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = q
	E = Fn896(m, q, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
c:
	Fn890(m, b+268)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn890(m, b+264)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[8])) = 0
	goto g
d:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		j = c
		k = c
		l = f
		n = 0
		goto f
	}
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	e = v
	goto b
h:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1008(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, I, d, J, s, K, h, b, L, N, e, O, t, P, i, j int32
	var u, v, w, f, x, g, y, Q, k, z, l, R, A, B, S, T int32
	var U, C, V, W, X, D, Y, E, F, G, H, n, o, p, q, r int32
	var Z int32
	c = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 3 {
		goto f
	}
	h = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 8 {
		goto g
	}
	k = b
h:
	z = 1
	if k != 0 {
		goto i
	}
	n = 9
	o = h
	p = z
	q = c
	r = 18
d:
	Fn9525(m, n, p, q, r, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	m.G0 = d + 16
	return
f:
	s = 3
	Fn9524(m, s, s)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		n = 1
		o = c
		p = c
		q = c
		r = 0
		goto d
	}
a:
	return
e:
	n = H
	o = E
	p = F
	q = G
	r = 0
	goto d
i:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	E = h
	F = z
	G = Y + 16
	H = 3
	goto e
b:
	l = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto k
	}
	B = 2
	S = Fn9548(m, l, d+12, B)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = U
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = Fn1009(m, V-504, C, l0+80, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto n
	}
	D = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	goto j
g:
	if b == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if e == b {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if O&1 != 0 {
		goto p
	}
	w = e
q:
	f = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(f == b)
	if f == b {
		g = x
		goto c
	}
	if f != 0 {
		w = f
		goto q
	}
	g = x
c:
	y = g
r:
	if y != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	k = Q
	goto h
p:
	t = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if t == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = P
	j = t - 1
t:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	v = base.B2i32(u == b)
	if u == b {
		g = v
		goto c
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto t
	}
	g = v
	goto c
s:
	y = 0
	goto r
k:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	C = A
	goto m
l:
	E = l
	F = B
	G = c
	H = 9
	goto e
n:
	D = 2
	goto o
}
func Fn1049(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, g, t, h, u, f, v, i, j, w, x, k, l, n, o int32
	var y, z, p, q, A, e, c, d, B, r, C int32
	s = m.G0
	b = s - 16
	m.G0 = b
	g = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != g {
		goto d
	}
	f = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	j = 1
	w = Fn9548(m, f, b+12, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	k = j
	l = f
	n = 9
g:
	o = 0
	Fn9525(m, n, k, o, o, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	q = p + 1
	if uint32(q) <= 13 {
		goto h
	}
	e = 8589576
i:
	if e != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = z
	goto c
d:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		k = 0
		l = 0
		n = g
		goto g
	}
a:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	p = i
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[10])))
	e = A
	goto i
j:
	c = Fn27955(m, e)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(C)
	goto b
k:
	base.MemoryCopy(m, r, e, c)
	goto l
}
func Fn1141(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, b, o, p, q, f, e, g, r, s, t, u, h, i, v int32
	var w, x, d, y, z, j, A, B, C, D, k, E, F, l, G int32
	n = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -5
	p = Fn9560(m, o, 8989365, c+-32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = f - 16
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	i = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if i == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch y - 9 {
	case 0, 4:
		goto f
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if j == A {
		l = d
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	k = Fn1536(m, C+8, d, j, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto c
	}
	Fn1201(m, 11, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn11869(m, 0, 9034556, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn11869(m, 0, 9034556, c+-48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	Fn1201(m, 9, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	Fn1506(m, l, l1, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, e, d, s, h, t, j, b, u, v, w, x, f, i, k, y int32
	var c, z, A, l, B, C, n, D, o, E, F, g, G, p, q, H int32
	var I, J, K, L int32
	_ = K
	r = m.G0
	e = r - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if s&8 != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = j - 16
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto f
	}
	if d != 0 {
		goto g
	}
	f = 0
h:
	i = 0
	if b == i {
		c = i
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		c = i
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	c = y
c:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l == 0 {
		goto j
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if C&65535 == 2 {
		goto k
	}
	n = 25533608
l:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	o = D
m:
	E = Fn1492(m, f, d, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	p = G + 1
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
d:
	q = Fn1486(m, g, c, f, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = Fn1488(m, I, q, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
e:
	h = 0
	Fn9525(m, 10, d, h, h, h)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	Fn11869(m, 0, 9034556, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	f = l0 + 48
	goto h
i:
	Fn1491(m, b, f, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
j:
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	o = B
	goto m
k:
	n = 25533656
	goto l
}
func Fn1415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, E, c, o, F, p, G, f, H, I, q, r, J, s, t, u int32
	var v, K, g, w, x, L, N, O, P, d, Q, y, e, R, z, h int32
	var A, B, S, i, j, k, l, C, T, D, b int32
	n = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	o = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != o {
		goto g
	}
	f = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto h
	}
	q = 1
	r = Fn9542(m, f, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r != 0 {
		g = r
		goto e
	}
	s = 9
	t = f
	u = q
	v = 4
i:
	Fn9525(m, s, u, 0, v, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if x == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if P == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch Q - 9 {
	case 0, 4:
		goto k
	default:
		A = d
	}
l:
	B = Fn12479(m, A, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(B)+8))
	j = g + 16
	if i == j {
		goto m
	}
	if i == 0 {
		goto n
	}
	if j == 0 {
		goto o
	}
	k = i
	l = j
p:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C != T {
		goto q
	}
	D = 1
	if C != 0 {
		k = k + D
		l = l + D
		goto p
	}
	b = 1
c:
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
g:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		s = o
		t = n
		u = n
		v = 0
		goto i
	}
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	g = I
	goto e
j:
	L = *(*int32)(unsafe.Add(a, uint32(w)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	Fn11869(m, 0, 9034556, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	if d == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == 0 {
		goto f
	}
	e = y
r:
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if R == 1 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if z != 0 {
		e = z
		goto r
	}
f:
	h = 0
t:
	if h != 0 {
		A = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	h = e
	goto t
m:
	b = 1
	goto c
n:
	b = 0
	goto c
o:
	b = 0
	goto c
q:
	b = 0
	goto c
}
func Fn1674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, j, k, e, q, r, c, l, s, t, h, u, v, w int32
	var f, i, x, y, d, z, A, B, C, n, D, g int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if o == 0 {
		goto c
	}
	b = l1
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch p - 1 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	return b
a:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l)+48))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1127
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn2963(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l)+48))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	D = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	g = d
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = g
	return g
c:
	c = l1
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		goto j
	}
	e = b
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if q != 0 {
		b = e
		goto b
	}
	c = e
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		c = b
		goto a
	}
	b = j
	goto b
j:
	e = k
	goto k
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = v
		w = *(*int32)(unsafe.Add(a, uint32(h)))
		return w
	}
	return 0
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	g = i
	goto i
h:
	return 0
}
func Fn1675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, i, w, j, c, x, k, d, y, l, e, n, o, z, p int32
	var A, q, r, B, s, t, u, C, f, v int32
	var g float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if w != 8 {
		goto c
	}
	k = h
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if d == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y != 1 {
		k = d
		goto d
	}
	f = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1122
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = f
	return v
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = *(*int32)(unsafe.Add(a, uint32(i)+28))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = base.F64_div(base.F64_sub(base.F64_convert_i32_u(l), base.F64_convert_i32_s(z)), base.F64_convert_i32_s(n))
	if base.F64_ge(g, float64(0)) == 0 {
		goto a
	}
	if base.F64_ne(base.F64_sub(g, base.F64_trunc(g)), float64(0)) != 0 {
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+36)))
	if A != 0 {
		goto h
	}
	q = 1123
i:
	t = p
	u = q
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	return C
c:
	j = h
k:
	c = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if c == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x != 1 {
		j = c
		goto k
	}
	f = c
	goto e
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+36)))
	if B != 0 {
		goto l
	}
	s = 1124
m:
	t = r
	u = s
	goto j
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o < 0 {
		goto a
	}
	if o == l {
		goto g
	}
	goto a
h:
	q = 1132
	goto i
l:
	s = 1133
	goto m
}
func Fn1683(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, i, j, z, A, c, k, B, C, D, l, E, n, F, o int32
	var p, d, G, H, q, h, e, I, f, r, J, s, g, t, K, u int32
	var L, N, O, P, v, w, Q, R, S, x int32
	_ = R
	y = m.G0
	b = y - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	if i != 0 {
		goto f
	}
	j = Fn27977(m, 44)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[12])) = j
	Fn11252(m, j, 0, 1135, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	c = A
g:
	k = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B&4 != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n+(F|l0)<<2)))
	if o == -1 {
		h = k
		goto b
	}
	p = o
i:
	d = p + n
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G != l0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if H != 0 {
		goto c
	}
	e = d
d:
	if e != 0 {
		goto j
	}
	f = Fn27977(m, 44)
	a = m.M
	r = 0
	Fn11252(m, f, r, r, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if s != 65533 {
		goto k
	}
l:
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	R = Fn11299(m, Q, l0, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = f
m:
	m.G0 = b + 32
	return x
f:
	c = i
	goto g
a:
	return 0
b:
	e = h
	goto d
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(l0) < uint32(C) {
		goto n
	}
o:
	e = 0
	goto d
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = D + l0<<4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if E != 0 {
		h = l
		goto b
	}
	goto o
p:
	h = k
	goto b
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != -1 {
		p = q
		goto i
	}
	goto p
j:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	x = I
	goto m
k:
	g = l0
	t = s
q:
	K = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	u = Fn11296(m, f, t&65535, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if u != 0 {
		goto r
	}
e:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	Fn11863(m, 16, 8422269, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
s:
	v = g + 8
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if w != 65533 {
		g = v
		t = w
		goto q
	}
	goto l
r:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if N != 0 {
		goto s
	}
	goto e
	goto e
}
func Fn1722(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, f, b, c, k, h, d, g, e, i, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	_, _, _, _, _, _, _, _, _, _ = l, o, q, s, u, w, y, A, C, E
	j = m.G0
	f = j - 16
	m.G0 = f
	b = l1
	c = l2
a:
	switch c + 1 {
	case 0:
		goto d
	case 1:
		goto c
	default:
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = c - 1
	g = k
e:
	e = b + 1
	i = base.I32_extend8_s(g)
	if uint32((g-32)&255) <= 94 {
		goto f
	}
	o = Fn27903(m, 92, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	switch g - 7 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i & 255
	E = Fn27900(m, l0, 8640260, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	b = e
	c = d
	goto a
c:
	m.G0 = f + 16
	return
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h != 0 {
		d = -1
		g = h
		goto e
	}
	goto c
f:
	l = Fn27903(m, i, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = e
		c = d
		goto a
	}
b:
	return
k:
	C = Fn27903(m, 118, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = e
	c = d
	goto a
i:
	A = Fn27903(m, 116, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = e
	c = d
	goto a
m:
	y = Fn27903(m, 114, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = e
	c = d
	goto a
j:
	w = Fn27903(m, 110, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = e
	c = d
	goto a
l:
	u = Fn27903(m, 102, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = e
	c = d
	goto a
h:
	s = Fn27903(m, 98, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = e
	c = d
	goto a
g:
	q = Fn27903(m, 97, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = e
	c = d
	goto a
}
func Fn2089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, z, b, A, l, B, C, D, e, g, n, E, F, G, h, H int32
	var o, I, c, J, K, p, q, i, r, s, t, u, v, f, w, L int32
	var N, O, P, Q, R, S, T, U, x, j, V, y, d int32
	k = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(uint32(A+7) >> 3)
	B = Fn2053(m, b+12, l, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != l {
		goto e
	}
	e = -1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if 11 < uint32(g) {
		d = e
		goto a
	}
	n = int32(1) << (uint(g) % 32)
	if n&514 == 0 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = F - G
	if h < 0 {
		d = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H <= h {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if o == 0 {
		d = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(o+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	d = 1
a:
	m.G0 = b + 16
	return d
b:
	return 0
e:
	Fn2103(m, 9326172, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = -1
	goto a
c:
	d = 1
	goto a
g:
	c = b + 12
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	p = b + 8
	switch J - 15 {
	case 0, 1:
		goto h
	default:
		x = 0
	case 9:
		goto i
	case 17:
		goto j
	}
k:
	j = x
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V == 0 {
		goto c
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(y)
	d = y
	goto a
f:
	if n&1028 != 0 {
		goto g
	}
	if int32(1)<<(uint(g)%32)&2056 == 0 {
		d = e
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E * 65793
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	x = R | ((S^-1)&254<<23 | T<<16 | U<<8)
	goto k
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	j = O | (P<<8 | Q<<16)
	goto d
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	r = 31
	s = base.I32_div_u_s(int32(uint32(i)>>2)&r*255, r)
	if K != 0 {
		goto l
	}
	v = s << 16
m:
	f = 31
	w = 255
	L = base.I32_div_u_s(int32(uint32(q|i<<8)>>5)&f*w, f)
	N = base.I32_div_u_s(q&f*w, f)
	j = v + L<<8 + N
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	t = 0
	if t <= base.I32_extend8_s(i) {
		goto n
	}
	u = t
o:
	v = s<<16 + u
	goto m
n:
	u = 2130706432
	goto o
}
func Fn2144(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.M
	var k, s, a, l, t, b, e, f, g, n, c, h, i, o, j, p int32
	var q, r, u int32
	_ = t
	k = l0 + l2&-8
	s = *(*int32)(unsafe.Add(d, uint32(k)))
	a = l2 & 7
	l = a << 3
	t = base.B2i32(uint32(a) < 4)
	if uint32(a) < 4 {
		b = l1 << (uint(l) % 32)
	} else {
		b = 0
	}
	e = (int32(uint32(b)>>1)^b)&572662306*3 ^ b
	f = (int32(uint32(e)>>2)^e)&202116108*5 ^ e
	g = (int32(uint32(f)>>4)^f)&15728880*17 ^ f
	n = (int32(uint32(g)>>8)^g)&65280*257 ^ g
	if uint32(a) < 4 {
		c = 0
	} else {
		c = l1 << (uint(l-32) % 32)
	}
	h = (int32(uint32(c)>>1)^c)&572662306*3 ^ c
	i = (int32(uint32(h)>>2)^h)&202116108*5 ^ h
	o = 4
	j = (int32(uint32(i)>>(uint(o)%32))^i)&15728880*17 ^ i
	p = (int32(uint32(j)>>8)^j)&65280*257 ^ j
	q = 16
	*(*int32)(unsafe.Add(d, uint32(k))) = s ^ (n&65535 | p<<(uint(q)%32))
	r = l0 + (l2|o)&-4
	u = *(*int32)(unsafe.Add(d, uint32(r)))
	*(*int32)(unsafe.Add(d, uint32(r))) = u ^ (p&-65536 | int32(uint32(n)>>(uint(q)%32)))
	return
}
func Fn2604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, l, n, o, p, g, q, r, s, t, h, u, v, c int32
	var i, w, d, j, x, y, z, e, A, B, C, D, E, F int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn2371(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if o == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9561(m, n, g, 8712297, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 24 <= uint32(s) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	i = c - 16
	Fn2371(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = c - 12
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+28))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, d, y, z, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[14])) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < E {
		goto g
	}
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto h
	}
	h = 2
i:
	Fn9533(m, h, 8888814, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	h = 1
	goto i
f:
	j = 0
	Fn11869(m, j, 8621991, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	Fn2379(m, i, 8926012)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, l, n, o, p, g, q, r, s, t, h, u, v, c int32
	var i, w, d, j, x, y, e, z, A, B, C, D, E, F int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn2371(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if o == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9561(m, n, g, 8719011, b)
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
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	i = c - 16
	Fn2371(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = c - 12
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+96))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, d, y, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[14])) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < E {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
b:
	m.G0 = b + 32
	return
a:
	return
c:
	g = l0 + 16
	goto d
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto h
	}
	h = 2
i:
	Fn9533(m, h, 8722184, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	h = 1
	goto i
f:
	j = 0
	Fn11869(m, j, 8621991, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	Fn2379(m, i, 8923226)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2629(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, l, n, o, p, g, q, r, s, t, h, u, v, c int32
	var i, w, d, j, x, y, e, z, A, B, C, D, E, F int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn2371(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if o == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9561(m, n, g, 8719011, b)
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
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	i = c - 16
	Fn2371(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = c - 12
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+100))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, d, y, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[14])) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < E {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
b:
	m.G0 = b + 32
	return
a:
	return
c:
	g = l0 + 16
	goto d
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto h
	}
	h = 2
i:
	Fn9533(m, h, 8722184, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	h = 1
	goto i
f:
	j = 0
	Fn11869(m, j, 8621991, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	Fn2379(m, i, 8879369)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2849(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, s, b, t, u, f, v, c, g, w, h, x, y, z, e, A int32
	var B, i, C, D, j, k, l, n, o, p, q, E, F, G, H, I int32
	var J, K, L, N, r int32
	d = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	Fn2371(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 2 {
		goto e
	}
	c = l0 + 48
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g != 6 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
b:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto g
	}
	i = 2
	C = Fn9548(m, e, b+8, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	j = e
	k = i
	l = 0
h:
	n = l
	o = j
	p = k
	q = 9
i:
	Fn9525(m, q, p, 0, n, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
a:
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = Fn2850(m, b+12, F, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = Fn26709(m, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto k
	}
	r = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	goto d
e:
	f = 2
	Fn9524(m, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = 0
	o = d
	p = d
	q = 1
	goto i
f:
	if g == 4 {
		goto m
	}
	h = 1
	x = Fn9555(m, c, b+4, b, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	j = c
	k = h
	l = 28
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
k:
	r = 3
	goto l
}
func Fn3052(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, r, s, t, c, g, d, u, k, l, n, h, b, v, w int32
	var i, e, j, x, o, y, z, A, B, C, D, p, E, F int32
	f = Fn3066(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if t == 1 {
		goto d
	}
	p = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = p
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+51)) = uint8(F)
	return p
a:
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+52))
	return s
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(g)+24))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		h = d&261632 + 512 | d&-261633
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 262144 <= uint32(d) {
		goto e
	}
	l = 512
	if k != 1 {
		goto f
	}
	n = d&511 | l
g:
	h = n
b:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = h
h:
	b = Fn3028(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	o = i
k:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = Fn3111(m, f, b+8, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn3067(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return B
e:
	if k != 1 {
		goto h
	}
	h = d&-261633 | 512
	goto b
f:
	n = l
	goto g
i:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if j != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = b
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = x
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = b
	goto m
}
func Fn3158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3473(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, E, r, c, s, d, b, e, F, G, h, i, j, t, u int32
	var v, k, l, n, w, x, y, f, o, z, H, I, J, A, B, K int32
	var L, N, C, O, P, Q, D, g int32
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)+100))
	r = *(*int32)(unsafe.Add(a, uint32(q)+96))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 37 {
		goto e
	}
	s = p
f:
	if 36 < uint32(c) {
		goto g
	}
	d = c*40 + 20860576
h:
	b = p
i:
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if e != F {
		goto d
	}
	if 17 <= uint32(e) {
		goto j
	}
	h = d
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = base.B2i32(j == t)
	if j == 0 {
		f = u
		goto a
	}
	if j != t {
		f = u
		goto a
	}
	v = 1
	k = i + v
	l = h + v
l:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = base.B2i32(n == w)
	if n == 0 {
		f = x
		goto a
	}
	y = 1
	if n == w {
		k = k + y
		l = l + y
		goto l
	}
	f = x
a:
	if f == 0 {
		goto d
	}
	if b != 216 {
		goto m
	}
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
o:
	g = 0
b:
	return g
e:
	s = c
	goto f
g:
	d = s
	goto h
d:
	D = b + 24
	if D != 264 {
		b = D
		goto i
	}
	goto o
j:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	h = G
	goto k
m:
	o = 1
	z = Fn3121(m, r, i, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if z == 0 {
		g = o
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(z)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	B = Fn3123(m, r, J, e+(A^-1))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if B == 0 {
		g = o
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(B)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	C = Fn3528(m, E, N, A)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if C == 0 {
		g = o
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	goto n
c:
	return 0
}
func Fn3494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, j, q, r, s, t, u, v, w, x, y, c, f, e, g int32
	var z, k, l, n, h, i, A, B, C, D, E, o, F, d int32
	var G, H, I, J, K, L int64
	p = m.G0
	b = p - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch j - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto c
	case 3:
		goto g
	case 4:
		goto h
	default:
	}
	if j != 101 {
		goto c
	}
h:
	w = Fn3505(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = w
a:
	m.G0 = b + 48
	return d
c:
	o = 0
	Fn3467(m, l0, l1, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	d = o
	goto a
f:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(f) <= uint32(c) {
		goto i
	}
	e = c
	g = c
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	k = z - 9
	if 23 < uint32(k) {
		goto k
	}
	if int32(1)<<(uint(k)%32)&8388627 == 0 {
		goto l
	}
	l = 1
	n = e + l
	if n != f {
		e = n
		g = g + l
		goto j
	}
	h = f
	i = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + (h - c)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B != C {
		goto c
	}
	D = Fn3505(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = D
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	d = 1
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Fn3476(m, l0, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t == 0 {
		goto n
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+144)) = 3
	d = 1
	goto a
b:
	return 0
m:
	d = 1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto o
i:
	h = c
	i = c
	goto d
k:
	h = g
	i = e
	goto d
l:
	h = g
	i = e
	goto d
}
func Fn4066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, f, g, h, s, t, u, v, i, j, w, k, l, x, y int32
	var z, n, A, B, o, C, d, e, D, p, q, E, b int32
	r = m.G0
	c = r - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	h = -1
	if l2 != 0 {
		b = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn11869(m, 0, 8914978, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = h
a:
	m.G0 = c + 32
	return b
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+72))
	o = m.T0[B].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = Fn27955(m, o)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(E)
	b = p
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	i = -1
	if l2 != 0 {
		b = i
		goto a
	}
	j = 0
	Fn11869(m, j, 8479398, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = i
	goto a
g:
	l = -1
	if l2 != 0 {
		b = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Fn11869(m, 0, 8893983, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = l
	goto a
h:
	base.MemoryCopy(m, q, o, d)
	goto i
}
func Fn4067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, d, w, l, n, x, e, y, z, A, B, o, p, q, f int32
	var g, c, C, D, E, F, r, G, H, I, J, K, L, N, O, P int32
	var s, h, t, i, u, j, k int32
	_ = K
	v = m.G0
	b = v - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto d
	}
e:
	l = -1
	if l2 != 0 {
		k = l
		goto b
	}
	n = 0
	Fn11869(m, n, 8479398, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = l
b:
	m.G0 = b + 32
	return k
f:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
c:
	k = 0
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 < uint32(w) {
		goto f
	}
	goto e
a:
	return 0
g:
	y = Fn11253(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	o = *(*int32)(unsafe.Add(a, uint32(B)+128))
	p = b + 28
	if p != 0 {
		goto h
	}
	q = o + 548
i:
	f = *(*int32)(unsafe.Add(a, uint32(o+524)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	if f != 0 {
		goto j
	}
	g = 0
k:
	if g == 0 {
		goto c
	}
	c = g
l:
	C = Fn11253(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9572(m, b+8, 8633510, 5, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 8
	Fn9577(m, b+r, 8788324, r, c+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9577(m, b+8, 8592375, 5, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = Fn11300(m, J, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+128))
	s = b + 28
	if s != 0 {
		goto m
	}
	h = P + 548
n:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto p
	}
	u = 0
q:
	j = u
r:
	if j != 0 {
		c = j
		goto l
	}
	goto c
h:
	q = p
	goto i
j:
	g = f + 8
	goto k
m:
	h = s
	goto n
o:
	j = 0
	goto r
p:
	u = i + 8
	goto q
}
func Fn4069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, f, g, h, s, t, u, v, i, j, w, k, l, x, y int32
	var z, n, A, B, o, C, d, e, D, p, q, E, b int32
	r = m.G0
	c = r - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	h = -1
	if l2 != 0 {
		b = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn11869(m, 0, 8914978, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = h
a:
	m.G0 = c + 32
	return b
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(v) <= 1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+100))
	o = m.T0[B].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = Fn27955(m, o)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(E)
	b = p
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	i = -1
	if l2 != 0 {
		b = i
		goto a
	}
	j = 0
	Fn11869(m, j, 8479398, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = i
	goto a
g:
	l = -1
	if l2 != 0 {
		b = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Fn11869(m, 0, 8893983, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = l
	goto a
h:
	base.MemoryCopy(m, q, o, d)
	goto i
}
func Fn4072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, f, g, h, s, t, u, v, i, j, w, k, l, x, y int32
	var z, n, A, B, o, C, d, e, D, p, q, E, b int32
	r = m.G0
	c = r - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	h = -1
	if l2 != 0 {
		b = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn11869(m, 0, 8914978, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = h
a:
	m.G0 = c + 32
	return b
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(v) <= 1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+92))
	o = m.T0[B].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = Fn27955(m, o)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(E)
	b = p
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	i = -1
	if l2 != 0 {
		b = i
		goto a
	}
	j = 0
	Fn11869(m, j, 8479398, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = i
	goto a
g:
	l = -1
	if l2 != 0 {
		b = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Fn11869(m, 0, 8893983, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = l
	goto a
h:
	base.MemoryCopy(m, q, o, d)
	goto i
}
func Fn4074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, f, g, h, s, t, u, v, i, j, w, k, l, x, y int32
	var z, n, A, B, o, C, d, e, D, p, q, E, b int32
	r = m.G0
	c = r - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	h = -1
	if l2 != 0 {
		b = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn11869(m, 0, 8914978, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = h
a:
	m.G0 = c + 32
	return b
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(v) <= 1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+76))
	o = m.T0[B].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = Fn27955(m, o)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(E)
	b = p
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	i = -1
	if l2 != 0 {
		b = i
		goto a
	}
	j = 0
	Fn11869(m, j, 8479398, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = i
	goto a
g:
	l = -1
	if l2 != 0 {
		b = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Fn11869(m, 0, 8893983, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = l
	goto a
h:
	base.MemoryCopy(m, q, o, d)
	goto i
}
func Fn4260(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, A, B, d, C, D, n, E, o, F, c, e, G, p, q int32
	var b, H, f, I, g, h, i, r, s, t, j, u, k, v, l, w int32
	var J, x, K int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y == 0 {
		goto e
	}
f:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if B != 1 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[49]))
	C = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if uint32(C) <= uint32(l0) {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto j
	}
	c = d
	e = n
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)+120))
	p = *(*int32)(unsafe.Add(a, uint32(c+G&e)+144))
	if p == 0 {
		goto l
	}
	q = p
m:
	b = c + 120 + q<<3
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H != e {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != I {
		goto a
	}
	g = 0
	if f == g {
		k = g
		goto b
	}
	h = b + 16
	i = l0 + 16
	r = f
n:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s == t {
		goto o
	}
	k = s - t
b:
	if k == 0 {
		l = b
		goto c
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(b-4)))
	if v != 0 {
		q = v
		goto m
	}
	return l0
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Fn11766(m, l0+16, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	goto f
g:
	return l0
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w&64 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = J - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	if x != 0 {
		goto d
	}
	if w&128 != 0 {
		goto p
	}
	Fn9438(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto q
	}
d:
	return l
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if uint32(l0) < uint32(D) {
		l = l0
		goto c
	}
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = Fn11766(m, l0+16, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	F = *(*int32)(unsafe.Add(a, _consts[49]))
	c = F
	e = o
	goto k
l:
	return l0
o:
	j = 1
	u = r - j
	if u != 0 {
		h = h + j
		i = i + j
		r = u
		goto n
	}
	k = g
	goto b
p:
	Fn27978(m, l0)
	a = m.M
	return l
q:
	return 0
}
func Fn4306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, i, C, j, D, f, E, k, l, F, G, n, o, p, q int32
	var H, I, c, r, s, t, J, K, u, L, N, O, v, P, w, Q int32
	var x, y, e, R, S, z, g, d, h, T, A, U int32
	_ = K
	B = m.G0
	b = B - 16
	m.G0 = b
	i = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != i {
		goto g
	}
	f = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 4 {
		goto h
	}
	l = 1
	F = Fn9548(m, f, b+12, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto i
	}
	n = l
	o = f
	p = 9
j:
	q = 0
	Fn9525(m, p, n, q, q, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
d:
	r = 0
	s = int32(*(*uint16)(unsafe.Add(a, _consts[50])))
	if base.B2i32(r < c)&base.B2i32(c < s) == r {
		goto k
	}
	K = 25544080
	u = 0
	L = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if L&4 != 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, _consts[52]))
	Q = *(*int32)(unsafe.Add(a, _consts[53]))
	x = *(*int32)(unsafe.Add(a, uint32(w+(Q|c)<<2)))
	if x == -1 {
		g = u
		goto c
	}
	y = x
m:
	e = y + w
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if R != c {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if S != 0 {
		goto e
	}
	d = e
f:
	if d != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = I
	goto d
g:
	j = 1
	Fn9524(m, j, j)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		n = 0
		o = 0
		p = i
		goto j
	}
b:
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = k
	goto d
k:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s - t
	Fn9533(m, t, 8957879, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
c:
	d = g
	goto f
l:
	N = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(c) < uint32(N) {
		goto o
	}
p:
	d = 0
	goto f
o:
	O = *(*int32)(unsafe.Add(a, _consts[52]))
	v = O + c<<4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if P != 0 {
		g = v
		goto c
	}
	goto p
q:
	g = u
	goto c
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != -1 {
		y = z
		goto m
	}
	goto q
n:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if A&65280 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	goto a
}
func Fn4588(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, t, T, e, U, f, b, V, k, g, W, u, X, l, n, v int32
	var w, x, h, y, i, z, Y, o, c, A, Z, aa, p, ab, ac, ad int32
	var ae, B, af, C, ag, ah, j, d, q, D, E, F, ai, G, H, I int32
	var J, K, r, L, N, O, P, aj, Q, s, R int32
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != 1 {
		goto f
	}
	f = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[55]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 8 {
		goto g
	}
	p = b
h:
	if p == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9525(m, 3, 1, ac+16, 0, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
f:
	t = 1
	Fn9524(m, t, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return
	}
a:
	return
j:
	switch l2 - 2 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if c == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ae
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
		o = k
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if g == b {
		o = k
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if W&1 != 0 {
		goto o
	}
	x = g
p:
	h = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(h == b)
	if h == b {
		i = y
		goto b
	}
	if h != 0 {
		x = h
		goto p
	}
	i = y
b:
	z = i
q:
	if z == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	o = Y
c:
	c = *(*int32)(unsafe.Add(a, uint32(o-12)))
	if c != 0 {
		goto j
	}
	A = 0
	Fn11869(m, A, 8915411, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
r:
	aa = *(*int32)(unsafe.Add(a, _consts[55]))
	p = aa
	goto h
o:
	u = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if u == 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+288))
	l = X
	n = u - 1
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = base.B2i32(v == b)
	if v == b {
		i = w
		goto b
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto t
	}
	i = w
	goto b
s:
	z = 0
	goto q
i:
	Fn9525(m, 9, 1, 0, 18, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return
l:
	ag = Fn27120(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = ag
d:
	d = j + 1
	q = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	D = q & 255
	if D == 32 {
		j = d
		goto d
	}
	if 4294967290 < uint32(q-14) {
		j = d
		goto d
	}
	E = 1
	switch D - 43 {
	case 0:
		F = E
		goto e
	default:
	case 2:
		goto u
	}
	G = d - 1
	H = q
	I = E
v:
	J = 0
	K = H - 48
	if uint32(K) <= 9 {
		goto w
	}
	s = J
x:
	if I != 0 {
		goto y
	}
	R = s
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	return
k:
	if c == 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = af
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
m:
	B = 0
	goto n
A:
	C = 0
	goto B
e:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	G = d
	H = ai
	I = F
	goto v
u:
	F = 0
	goto e
w:
	r = G + 1
	L = K
	N = J
C:
	O = 10
	P = N*O - L
	aj = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	Q = aj - 48
	if uint32(Q) < uint32(O) {
		r = r + 1
		L = Q
		N = P
		goto C
	}
	s = P
	goto x
y:
	R = 0 - s
	goto z
}
func Fn4621(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, c, z, o, A, d, B, e, b, C, j, f, D, p, E, k int32
	var l, q, r, s, g, t, h, u, F, i, v, w, G, H, n, I int32
	var J, K, x, L, N, O, P, Q int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 1 {
		goto e
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[56]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto f
	}
	n = b
g:
	if n == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, J+16, 0, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	return
i:
	x = i - 4
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	N = Fn27137(m, v, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		i = j
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if f == b {
		i = j
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto k
	}
	s = f
l:
	g = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(g == b)
	if g == b {
		h = t
		goto c
	}
	if g != 0 {
		s = g
		goto l
	}
	h = t
c:
	u = h
m:
	if u == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	i = F
d:
	v = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if v != 0 {
		goto i
	}
	w = 0
	Fn11869(m, w, 8915453, w)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
n:
	H = *(*int32)(unsafe.Add(a, _consts[56]))
	n = H
	goto g
k:
	p = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if p == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = E
	l = p - 1
p:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	r = base.B2i32(q == b)
	if q == b {
		h = r
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto p
	}
	h = r
	goto c
o:
	u = 0
	goto m
h:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Fn8924(m, 0, 2, 8954494, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4791(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, e, r, s, c, t, f, u, v, w, x int32
	var g, d, y, h, z, i, A, j, B, k, C, D int32
	_, _ = u, C
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 11
	p = Fn9560(m, o, 9287642, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	c = *(*int32)(unsafe.Add(a, uint32(e-s)))
	if c == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if w == 1 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 4096 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z&4096 != 0 {
		goto f
	}
	i = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
a:
	m.G0 = b + 16
	return
b:
	return
c:
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	f = 0
	u = Fn10001(m, t, f, 8490946, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x&61440 != 0 {
		goto h
	}
	g = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto a
h:
	g = 3
	goto i
j:
	B = *(*int32)(unsafe.Add(a, _consts[57]))
	k = 0
	C = Fn10001(m, B, k, 8930957, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A&8192 != 0 {
		goto l
	}
	j = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto a
e:
	if d == 8192 {
		goto k
	}
	if d != 9021976 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y&61440 != 0 {
		goto n
	}
	h = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
n:
	h = 3
	goto o
f:
	i = 3
	goto g
l:
	j = 3
	goto m
}
func Fn4907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, d, q, g, h, r, i, f, j, s, t, u, k, v int32
	var e, w, b, c, x, l, y int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	p = m.G0
	d = p - 16
	m.G0 = d
	q = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if q == 0 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	t = Fn12055(m, 1, s, 0, 25665372, 25665408, 4096, d+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = t
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto e
	}
	e = 0
f:
	m.G0 = d + 16
	if e == 0 {
		goto g
	}
	b = Fn27955(m, e)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	l = c + 16
	if b != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l))) = uint8(y)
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
	g = 64
	h = m.Gophper.User_ids(m, int32(25665104), g)
	a = m.M
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(r)
	i = 0
	if i < h {
		goto j
	}
	f = i
k:
	if 64 <= f {
		goto l
	}
	j = f
m:
	*(*int32)(unsafe.Add(a, _consts[59])) = j
	goto d
j:
	f = h
	goto k
l:
	j = g
	goto m
e:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	e = v
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	w = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[62])) = w
	return
h:
	base.MemoryCopy(m, l, e, b)
	goto i
}
func Fn4962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, bk, d, bl, bm, bn, ac, bo, ad, bp, ae, af, i, bq, br, ag int32
	var w, e, bs, x, bt, ah, bu, ai, j, y, aj, z, A, ak, al, am int32
	var an, B, ao, ap, aq, bv, C, ar, k, D, as, bw, bx, by, at, bz int32
	var au, bA, av, aw, l, bB, bC, ax, E, f, bD, F, bE, ay, az, bF int32
	var aA, n, G, aB, H, I, aC, aD, aE, aF, J, aG, aH, aI, bG, K int32
	var aJ, o, L, aK, bH, bI, bJ, aL, bK, aM, bL, aN, aO, p, bM, bN int32
	var aP, N, g, bO, O, bP, aQ, aR, bQ, aS, q, P, aT, Q, R, aU int32
	var aV, aW, aX, S, aY, aZ, a0, bR, T, a1, r, U, a2, bS, bT, bU int32
	var a3, bV, a4, bW, a5, a6, s, bX, bY, a7, V, h, bZ, W, b0, a8 int32
	var a9, b1, ba, t, X, bb, Y, Z, bc, bd, be, bf, aa, bg, bh, bi int32
	var b2, ab, bj, u, v, b int32
	var b3, b4, b5, b6 int64
	c = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bk != 4 {
		b = c
		goto a
	}
	d = 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bl&4 != 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+(bp|d)<<2)))
	if ae == -1 {
		w = d
		goto b
	}
	af = ae
t:
	i = af + ad
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bq != d {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if br != 0 {
		goto j
	}
	e = i
k:
	if e == 0 {
		b = c
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bs != 6 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bt != 16 {
		b = c
		goto a
	}
	ah = 1
	bu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ai = int32(uint32(bu) >> (uint(ah) % 32))
	if ai == 0 {
		k = ah
		goto c
	}
	j = x + 17
	y = l0
	aj = ai
u:
	z = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	ak = A & 223
	al = ak - 65 ^ (ak - 71)
	am = 31
	if int32(uint32(al)>>(uint(am)%32))|(A^48-10)>>(uint(am)%32) == z {
		k = z
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = an & 223
	ao = B - 65 ^ (B - 71)
	ap = 31
	if int32(uint32(ao)>>(uint(ap)%32))|(an^48-10)>>(uint(ap)%32) == 0 {
		k = z
		goto c
	}
	aq = 31
	bv = B + ao>>(uint(aq)%32)&217 - 16 | (al>>(uint(aq)%32)&9+A)<<4
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bv)
	C = 1
	ar = aj - C
	if ar != 0 {
		j = j + 2
		y = y + C
		aj = ar
		goto u
	}
	k = C
c:
	if k == 0 {
		b = c
		goto a
	}
	D = 1
	as = 0
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bw&4 != 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(au+(bA|D)<<2)))
	if av == -1 {
		E = as
		goto d
	}
	aw = av
w:
	l = aw + au
	bB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bB != D {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if bC != 0 {
		goto l
	}
	f = l
m:
	if f == 0 {
		b = c
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bD != 6 {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bE != 16 {
		b = c
		goto a
	}
	ay = l0 + 8
	az = 1
	bF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aA = int32(uint32(bF) >> (uint(az) % 32))
	if aA == 0 {
		o = az
		goto e
	}
	n = F + 17
	G = ay
	aB = aA
x:
	H = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n-1))))
	aC = I & 223
	aD = aC - 65 ^ (aC - 71)
	aE = 31
	if int32(uint32(aD)>>(uint(aE)%32))|(I^48-10)>>(uint(aE)%32) == H {
		o = H
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	J = aF & 223
	aG = J - 65 ^ (J - 71)
	aH = 31
	if int32(uint32(aG)>>(uint(aH)%32))|(aF^48-10)>>(uint(aH)%32) == 0 {
		o = H
		goto e
	}
	aI = 31
	bG = J + aG>>(uint(aI)%32)&217 - 16 | (aD>>(uint(aI)%32)&9+I)<<4
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bG)
	K = 1
	aJ = aB - K
	if aJ != 0 {
		n = n + 2
		G = G + K
		aB = aJ
		goto x
	}
	o = K
e:
	if o == 0 {
		b = c
		goto a
	}
	L = 2
	aK = 0
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bH&4 != 0 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+(bL|L)<<2)))
	if aN == -1 {
		N = aK
		goto f
	}
	aO = aN
z:
	p = aO + aM
	bM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bM != L {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if bN != 0 {
		goto n
	}
	g = p
o:
	if g == 0 {
		b = c
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bO != 6 {
		b = c
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if bP != 16 {
		b = c
		goto a
	}
	aQ = l0 + 16
	aR = 1
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aS = int32(uint32(bQ) >> (uint(aR) % 32))
	if aS == 0 {
		r = aR
		goto g
	}
	q = O + 17
	P = aQ
	aT = aS
A:
	Q = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q-1))))
	aU = R & 223
	aV = aU - 65 ^ (aU - 71)
	aW = 31
	if int32(uint32(aV)>>(uint(aW)%32))|(R^48-10)>>(uint(aW)%32) == Q {
		r = Q
		goto g
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	S = aX & 223
	aY = S - 65 ^ (S - 71)
	aZ = 31
	if int32(uint32(aY)>>(uint(aZ)%32))|(aX^48-10)>>(uint(aZ)%32) == 0 {
		r = Q
		goto g
	}
	a0 = 31
	bR = S + aY>>(uint(a0)%32)&217 - 16 | (aV>>(uint(a0)%32)&9+R)<<4
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bR)
	T = 1
	a1 = aT - T
	if a1 != 0 {
		q = q + 2
		P = P + T
		aT = a1
		goto A
	}
	r = T
g:
	if r == 0 {
		b = c
		goto a
	}
	U = 3
	a2 = 0
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bS&4 != 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+(bW|U)<<2)))
	if a5 == -1 {
		V = a2
		goto h
	}
	a6 = a5
C:
	s = a6 + a4
	bX = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bX != U {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bY != 0 {
		goto p
	}
	h = s
q:
	if h == 0 {
		b = c
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bZ != 6 {
		b = c
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if b0 != 16 {
		b = c
		goto a
	}
	a8 = l0 + 24
	a9 = 1
	b1 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ba = int32(uint32(b1) >> (uint(a9) % 32))
	if ba == 0 {
		u = a9
		goto i
	}
	t = W + 17
	X = a8
	bb = ba
D:
	Y = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t-1))))
	bc = Z & 223
	bd = bc - 65 ^ (bc - 71)
	be = 31
	if int32(uint32(bd)>>(uint(be)%32))|(Z^48-10)>>(uint(be)%32) == Y {
		u = Y
		goto i
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aa = bf & 223
	bg = aa - 65 ^ (aa - 71)
	bh = 31
	if int32(uint32(bg)>>(uint(bh)%32))|(bf^48-10)>>(uint(bh)%32) == 0 {
		u = Y
		goto i
	}
	bi = 31
	b2 = aa + bg>>(uint(bi)%32)&217 - 16 | (bd>>(uint(bi)%32)&9+Z)<<4
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(b2)
	ab = 1
	bj = bb - ab
	if bj != 0 {
		t = t + 2
		X = X + ab
		bb = bj
		goto D
	}
	u = ab
i:
	if u == 0 {
		b = c
		goto a
	}
	v = 1
	b3 = *(*int64)(unsafe.Add(a, uint32(l0)))
	if b3 != 0 {
		b = v
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(ay)))
	if b4 != 0 {
		b = v
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if b5 != 0 {
		b = v
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(a8)))
	if b6 != 0 {
		b = v
		goto a
	}
	b = 0
a:
	return b
b:
	e = w
	goto k
s:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(d) < uint32(bm) {
		goto E
	}
F:
	e = 0
	goto k
E:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = bn + 0
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if bo != 0 {
		w = ac
		goto b
	}
	goto F
G:
	w = d
	goto b
j:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ag != -1 {
		af = ag
		goto t
	}
	goto G
d:
	f = E
	goto m
v:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(D) < uint32(bx) {
		goto H
	}
I:
	f = 0
	goto m
H:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = by + 16
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if bz != 0 {
		E = at
		goto d
	}
	goto I
J:
	E = as
	goto d
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ax != -1 {
		aw = ax
		goto w
	}
	goto J
f:
	g = N
	goto o
y:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(L) < uint32(bI) {
		goto K
	}
L:
	g = 0
	goto o
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = bJ + 32
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if bK != 0 {
		N = aL
		goto f
	}
	goto L
M:
	N = aK
	goto f
n:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aP != -1 {
		aO = aP
		goto z
	}
	goto M
h:
	h = V
	goto q
B:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(U) < uint32(bT) {
		goto N
	}
O:
	h = 0
	goto q
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a3 = bU + 48
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if bV != 0 {
		V = a3
		goto h
	}
	goto O
r:
	V = a2
	goto h
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if a7 != -1 {
		a6 = a7
		goto C
	}
	goto r
	goto r
}
func Fn5501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var e, j, k int64
	var E, c, F, G, H, l, I, J, K, n, o, L, p, N, O, f int32
	var d, g, q, r, s, P, t, u, v, w, x, h, y, z, A, B int32
	var Q, C, i, D, R, b int32
	e = l3
	E = m.G0
	c = E - 4112
	m.G0 = c
	if l4 == 0 {
		goto e
	}
	if l2 != 42 {
		goto f
	}
	G = Fn11253(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	l = 0
	if e <= 0 {
		b = l
		goto a
	}
	j = e
g:
	I = Fn5444(m, l1, c+16, 4096, c+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I < 0 {
		goto h
	}
	f = c + 16 | 1
c:
	d = f + 1
	g = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	q = g & 255
	if q == 32 {
		f = d
		goto c
	}
	if 4294967290 < uint32(g-14) {
		f = d
		goto c
	}
	r = 1
	switch q - 43 {
	case 0:
		s = r
		goto d
	default:
	case 2:
		goto i
	}
	t = d - 1
	u = g
	v = r
j:
	w = 0
	x = u - 48
	if uint32(x) <= 9 {
		goto k
	}
	i = w
l:
	if v != 0 {
		goto m
	}
	D = i
n:
	Fn9586(m, l0, D)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	k = j - 1
	if k != 0 {
		j = k
		goto g
	}
	b = l
a:
	m.G0 = c + 4112
	return b
e:
	if l2 == 58 {
		goto o
	}
	if l2 != 36 {
		b = -1
		goto a
	}
o:
	if 0 <= e {
		goto p
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+158)))
	if F == 1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(e)
	b = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = 0
	goto a
f:
	b = -1
	goto a
b:
	return 0
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if K == 0 {
		goto r
	}
	n = -1
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		b = n
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11795(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = n
	goto a
r:
	b = -1
	goto a
d:
	P = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	t = d
	u = P
	v = s
	goto j
i:
	s = 0
	goto d
k:
	h = t + 1
	y = x
	z = w
s:
	A = 10
	B = z*A - y
	Q = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	C = Q - 48
	if uint32(C) < uint32(A) {
		h = h + 1
		y = C
		z = B
		goto s
	}
	i = B
	goto l
m:
	D = 0 - i
	goto n
}
func Fn5520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, b, l, n, o, i, c, p, q, r, e, s, t, u, v int32
	var w, x, y, z, A, j, B, C, D, d, h, E, f int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	if l1 <= g {
		goto e
	}
	l = Fn5456(m, l0, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		d = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 2 {
		d = g
		goto b
	}
	i = l1
g:
	c = Fn5458(m, l0, b+4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		f = -1
		goto c
	}
	q = Fn5456(m, l0, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		h = c
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(0 < e)&(e&1) != 0 {
		h = c
		goto d
	}
	if e < 0 {
		goto h
	}
	u = Fn11253(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn5457(m, l0, b+16, e, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn5506(m, b+16, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9579(m, l2, c, y, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	Fn9438(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = i - 1
	if j == 0 {
		goto e
	}
	B = Fn5456(m, l0, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 0 {
		d = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D == 2 {
		i = j
		goto g
	}
	d = c
b:
	if d != 0 {
		h = d
		goto d
	}
	f = -1
c:
	m.G0 = b + 32
	return f
d:
	Fn9438(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = -1
	goto c
e:
	f = 0
	goto c
a:
	return 0
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9573(m, l2, c, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5955(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, p, q, r, s, t, u, c int32
	var v, w, x, y, z, A, B int32
	var e, C, D, f, g, E int64
	_ = z
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch i - 36 {
	case 0:
		goto e
	default:
	case 6:
		goto f
	case 7:
		goto g
	case 22:
		goto h
	}
	Fn9588(m, l2, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
f:
	if l1 == 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if 0 <= C {
		goto c
	}
	Fn9587(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 0 <= e {
		goto i
	}
	Fn9587(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto j
	}
	Fn9588(m, l2, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9586(m, l2, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9593(m, l2, d, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9593(m, l2, p, base.I32_wrap_i64(e))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
c:
	t = Fn11253(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	D = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if 0 < D {
		goto k
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = Fn11300(m, y, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
k:
	c = 0
	f = 0
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(v+c)))
	Fn5955(m, w, l1, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = f + 1
	E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if g < E {
		c = c + 4
		f = g
		goto l
	}
	goto d
	goto d
}
func Fn5969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, e, q, c, r, d, s, f int32
	var t, u, v, w, x int32
	var g, y int64
	_ = w
	h = m.G0
	b = h - 16
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[63])))
	if g < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[64])))
	n = Fn5531(m, l, b, g, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(p)+120)))
	if n != 0 {
		goto d
	}
	if e&65535 != 1 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[65])))
	w = Fn11300(m, v, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i)+120)))
	if j != 1 {
		goto f
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
b:
	return
d:
	if e&65535 != 1 {
		goto g
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 10 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 != 0 {
		goto i
	}
j:
	Fn11796(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
h:
	y = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	goto j
}
func Fn5970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, e, q, f, r, s, t, u int32
	var v, w, x, c, y, d, z, g, A, B, C, D, E int32
	var F int64
	_ = D
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn11253(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[64])))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[63])))
	n = Fn5526(m, k, b, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+120)))
	if x != 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[65])))
	D = Fn11300(m, C, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t)+120)))
	if u != 1 {
		goto f
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y != 10 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if g&65280 != 0 {
		goto h
	}
i:
	Fn11796(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	goto i
}
func Fn5972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, e, q, f, r, s, t, u int32
	var v, w, x, c, y, d, z, g, A, B, C, D, E int32
	var F int64
	_ = D
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn11253(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[64])))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[63])))
	n = Fn5536(m, k, b, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+120)))
	if x != 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[65])))
	D = Fn11300(m, C, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t)+120)))
	if u != 1 {
		goto f
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y != 10 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if g&65280 != 0 {
		goto h
	}
i:
	Fn11796(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	goto i
}
func Fn5973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, e, q, f, r, s, t, u int32
	var v, w, x, c, y, d, z, g, A, B, C, D, E int32
	var F int64
	_ = D
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn11253(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[64])))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[63])))
	n = Fn5538(m, k, b, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+120)))
	if x != 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[65])))
	D = Fn11300(m, C, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t)+120)))
	if u != 1 {
		goto f
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y != 10 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if g&65280 != 0 {
		goto h
	}
i:
	Fn11796(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	goto i
}
func Fn6054(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, j, k, l, c, g, n, o, p, q, r, s, d, h, e, t int32
	var f, u, v int32
	var i int64
	_, _, _ = k, o, r
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b&4194304 != 0 {
		goto f
	}
	c = b & 262141
	g = b & 262143
	if b&25165824 != 0 {
		goto g
	}
	if c == 12 {
		goto a
	}
	if g == 1022 {
		goto a
	}
	if uint32(base.I32_popcnt(c)) < 2 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[66]))
	o = Fn9569(m, l1, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn9458(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(h-16))) = e
	*(*int32)(unsafe.Add(a, uint32(h-8))) = 5
	if b&16777216 == 0 {
		goto e
	}
	f = base.I32_wrap_i64(i)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if u&64 != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
e:
	return
a:
	q = *(*int32)(unsafe.Add(a, _consts[67]))
	r = Fn9569(m, l1, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = l2 & base.B2i32(g != 1022) & base.B2i32(b&25427967 != 2)
	goto d
f:
	if b&524288 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[68]))
	k = Fn9569(m, l1, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = 0
		goto d
	}
b:
	return
g:
	if b&2097152 != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn6274(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, c, e, f, r, d, s, t, g, u, v, h, i, j int32
	var k, w, x, l, y, n, z, A, B, o, C, D, E int32
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(q-32)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto e
	}
	if f == 0 {
		goto b
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 4 {
		goto f
	}
	g = 1
	u = Fn9548(m, d, b+12, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	h = d
	i = 9
	j = g
g:
	k = 0
	Fn9525(m, i, j, k, k, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	if c == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+72))
	switch x {
	case 0, 3:
		goto d
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+184))
	z = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	A = *(*int32)(unsafe.Add(a, _consts[69]))
	if c != A {
		goto h
	}
i:
	o = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9800(m, l1, o, C, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = l0
	E = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = z
	goto c
e:
	Fn9524(m, 0, 1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		h = 0
		i = e
		j = 0
		goto g
	}
a:
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	goto b
d:
	l = 0
	Fn11869(m, l, 8907573, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, _consts[70])) = B
	goto i
}
func Fn6347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, r, L, N, c, k, s, O, e, P, t, Q, l, n, u int32
	var v, w, f, x, g, y, z, R, S, A, T, U, V, B, d, o int32
	var C, W, h, X, D, Y, p, q, E, F, G, i, H, j, I, J int32
	var Z, aa, ab int32
	K = m.G0
	b = K - 32
	m.G0 = b
	r = l1 + 44
	L = Fn11250(m, r, 8889865, 10)
	a = m.M
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if N != 0 {
		goto f
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + A
	Fn11863(m, 2, 9209937, b+A)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
a:
	U = Fn11250(m, r, 8892092, 10)
	a = m.M
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if V != 0 {
		goto h
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 16
	Fn11863(m, 2, 9210052, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
b:
	m.G0 = b + 32
	return 0
f:
	c = *(*int32)(unsafe.Add(a, _consts[71]))
	k = 0
	s = 0
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	e = *(*int32)(unsafe.Add(a, uint32(O+k)))
	if e == c {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if P&1 != 0 {
		goto k
	}
	w = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(f == c)
	if f == c {
		g = x
		goto c
	}
	if f != 0 {
		w = f
		goto l
	}
	g = x
c:
	y = g
m:
	if y != 0 {
		goto a
	}
	z = s + 1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if uint32(z) < uint32(R) {
		k = k + 4
		s = z
		goto j
	}
	goto g
k:
	t = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if t == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+288))
	l = Q
	n = t - 1
o:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	v = base.B2i32(u == c)
	if u == c {
		g = v
		goto c
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto o
	}
	g = v
	goto c
n:
	y = 0
	goto m
e:
	return 0
h:
	B = 0
	d = *(*int32)(unsafe.Add(a, _consts[72]))
	o = B
	C = B
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	h = *(*int32)(unsafe.Add(a, uint32(W+o)))
	if h == d {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if X&1 != 0 {
		goto q
	}
	G = h
r:
	i = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(i == d)
	if i == d {
		j = H
		goto d
	}
	if i != 0 {
		G = i
		goto r
	}
	j = H
d:
	I = j
s:
	if I != 0 {
		goto b
	}
	J = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if uint32(J) < uint32(Z) {
		o = o + 4
		C = J
		goto p
	}
	goto i
q:
	D = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if D == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+288))
	p = Y
	q = D - 1
u:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	F = base.B2i32(E == d)
	if E == d {
		j = F
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto u
	}
	j = F
	goto d
t:
	I = 0
	goto s
}
func Fn6392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, k, l, e, n, c, o, f, p, q, r, s, t, u, g int32
	var v, d, w, x, h, y, i int32
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
	e = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	n = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if n == 1 {
		goto e
	}
	f = 1
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(f)
	p = Fn10029(m, 0, 25549720, b, f, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
b:
	t = 0
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(t)
g:
	Fn11796(m, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = -1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch v {
	case 0:
		i = g
		goto h
	default:
		h = g
	case 6:
		goto i
	}
j:
	Fn11796(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = h
h:
	m.G0 = b + 32
	return i
c:
	e = 6
	goto d
e:
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8924(m, c, 2, 8602861, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto g
	}
a:
	return 0
f:
	Fn11796(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	h = 0
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	goto l
}
func Fn6607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, c, K, L, N, O, P, Q, R, S, n, u, T, z, f, U int32
	var V, b, v, e, o, W, X, Y, Z, A, w, p, aa, ab, ac, ad int32
	var B, x, q, ae, af, ag, ah, C, y, D, d, ai, j, g, aj, r int32
	var ak, al, am, E, F, an, k, h, ao, s, ap, aq, ar, G, as, at int32
	var au, av, aw, ax, ay, H, az, l, i, aA, t, aB, aC, aD, I int32
	var aE, aF, aG, aH, aI, aJ, aK, aL int64
	_ = at
	J = m.G0
	c = J - 1136
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	L = Fn9560(m, K, 8580241, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == -1 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != 1184 {
		goto e
	}
	n = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = m.G0
	z = 32
	f = T - z
	m.G0 = f
	Fn27474(m, f, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = m.G0
	b = V - 1664
	m.G0 = b
	Fn27383(m, b+128, u)
	a = m.M
	v = 0
f:
	e = -1
	o = b + 128 + v
	W = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if 3328 < uint32(W) {
		d = e
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if 3328 < uint32(X) {
		d = e
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(o+4))))
	if 3328 < uint32(Y) {
		d = e
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(o+6))))
	if 3328 < uint32(Z) {
		d = e
		goto a
	}
	A = v + 8
	if A != 512 {
		v = A
		goto f
	}
	w = 0
g:
	p = b + 128 + w
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(p+512))))
	if 3328 < uint32(aa) {
		d = e
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(p+514))))
	if 3328 < uint32(ab) {
		d = e
		goto a
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(p+516))))
	if 3328 < uint32(ac) {
		d = e
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(p+518))))
	if 3328 < uint32(ad) {
		d = e
		goto a
	}
	B = w + 8
	if B != 512 {
		w = B
		goto g
	}
	x = 0
h:
	q = b + 128 + x
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(q+1024))))
	if 3328 < uint32(ae) {
		d = e
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(q+1026))))
	if 3328 < uint32(af) {
		d = e
		goto a
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(q+1028))))
	if 3328 < uint32(ag) {
		d = e
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(q+1030))))
	if 3328 < uint32(ah) {
		d = e
		goto a
	}
	C = x + 8
	if C != 512 {
		x = C
		goto h
	}
	aE = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	Fn27375(m, b+96, u)
	a = m.M
	y = b - -64
	Fn27376(m, b, y, 64)
	a = m.M
	Fn27384(m, c+48, y, u, b+32)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aL
	D = 64
	Fn27483(m, y, D)
	a = m.M
	Fn27483(m, b, D)
	a = m.M
	d = 0
a:
	m.G0 = b + 1664
	ai = m.G0
	j = ai - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	g = 0
i:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+g))) = uint8(r)
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+g+1))) = uint8(r)
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(al+g+2))) = uint8(r)
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(am+g+3))) = uint8(r)
	E = g + 4
	if 32 != E {
		g = E
		goto i
	}
	m.G0 = f + 32
	if d != 0 {
		goto j
	}
	av = Fn11253(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	Fn9593(m, l1, c+48, 1088)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	Fn9593(m, l1, c+16, 32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	H = 16
	az = m.G0
	l = az - H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c + H
	i = 0
k:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(aA+i))) = uint8(t)
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aB+i+1))) = uint8(t)
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aC+i+2))) = uint8(t)
	aD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aD+i+3))) = uint8(t)
	I = i + 4
	if 32 != I {
		i = I
		goto k
	}
c:
	m.G0 = c + 1136
	return
b:
	return
d:
	O = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn6476(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto c
e:
	R = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn9536(m, R, 1, 8747818, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto c
j:
	F = 16
	an = m.G0
	k = an - F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c + F
	h = 0
l:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+h))) = uint8(s)
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ap+h+1))) = uint8(s)
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(aq+h+2))) = uint8(s)
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ar+h+3))) = uint8(s)
	G = h + 4
	if 32 != G {
		h = G
		goto l
	}
	as = *(*int32)(unsafe.Add(a, _consts[75]))
	at = Fn9980(m, as, 8590594, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u, c, v, g int32
	var w, x, y, z, e, d, A, f, B, C, D, h, E, F, G, H int32
	var I int32
	_ = G
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	k = Fn9560(m, j, 8514385, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p != 1088 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s != 2400 {
		goto e
	}
	c = Fn9463(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = Fn27385(m, g, w, x)
	a = m.M
	if y != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(I)
b:
	m.G0 = b + 32
	return
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn6476(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn9536(m, q, 1, 8747932, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn9536(m, t, 2, 8747549, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	z = m.G0
	e = z - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	d = 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(A+d))) = uint8(f)
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(B+d+1))) = uint8(f)
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(C+d+2))) = uint8(f)
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(D+d+3))) = uint8(f)
	h = d + 4
	if 32 != h {
		d = h
		goto g
	}
	Fn9438(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[75]))
	G = Fn9980(m, F, 8590594, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, o, p, d, g, q, h, r, i, j, s, t, k, e, u int32
	var v, w, x, y, z, f, A, l, B, C, D, E, b int32
	_ = C
	n = m.G0
	c = n - 16
	m.G0 = c
	if l2 != 3 {
		goto c
	}
	o = Fn6877(m, l0, l1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	b = 25636024
b:
	m.G0 = c + 16
	return b
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, _consts[76]))
	if d == g {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+248))
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if g == r {
		goto d
	}
	if l1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	i = c
g:
	j = 0
	Fn10032(m, h, l0, d, l3, 1, i, j, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if t != 0 {
		goto h
	}
	k = 25636024
i:
	b = k
	goto b
a:
	return 0
d:
	if l1 == 0 {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v == 4 {
		goto k
	}
	x = Fn6863(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[74]))
	if z == 0 {
		f = x
		goto e
	}
	b = 0
	goto b
f:
	i = l1
	goto g
h:
	k = l3
	goto i
j:
	e = 0
	Fn11869(m, e, 8414791, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = e
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if uint32(A) <= uint32(f) {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	b = E + f<<4
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = w
	goto e
l:
	l = 0
	B = *(*int32)(unsafe.Add(a, _consts[77]))
	C = Fn9980(m, B, 8844935, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = l
	goto b
}
func Fn7073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, j, k, e, l, n, o, v, d, b, w, f, p, x, y int32
	var z, A, B, C, q, D, E, F, G, H, g, h, r, i, I, s int32
	var t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if j != 0 {
		goto c
	}
d:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	t = s
e:
	m.G0 = c + 16
	return t
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = k
	l = j
	n = k
	o = 0
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v != 0 {
		goto g
	}
	g = l
	h = n
h:
	r = 1
	i = o + r
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) < uint32(g) {
		e = h + i*(I<<(uint(r)%32)&8^24)
		l = g
		n = h
		o = i
		goto f
	}
	goto d
g:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 1
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if p&65280 != 0 {
		goto i
	}
j:
	z = Fn7064(m, l0, b, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn11796(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	q = C - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E&-1008 != 0 {
		goto b
	}
	Fn11207(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	if z == 0 {
		t = -1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = H
	h = G
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	goto j
a:
	return 0
k:
	Fn11591(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, r, s, k, f, t, d, g, u, v, l, e, w, x int32
	var n, y, z, A, c, o, h, p, B, C, q, D int32
	i = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == i {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if s&8 == 0 {
		goto d
	}
	k = 10
e:
	f = 0
	Fn9525(m, k, b, f, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
d:
	d = l0 + 48
	g = i
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if u != 7 {
		goto g
	}
	l = g + 1
	if b != l {
		d = d + 16
		g = l
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if w == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&192 != 0 {
		goto b
	}
	n = 1
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == n {
		c = e
		o = n
		goto h
	}
b:
	z = Fn11278(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	o = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if b != 1 {
		goto i
	}
j:
	if o != 0 {
		goto k
	}
l:
	return
c:
	j = 1
	Fn9524(m, j, -1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		k = j
		goto e
	}
a:
	return
g:
	Fn9530(m, g+1, 6, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
i:
	h = l0 - -64
	p = b - 1
m:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11322(m, c, B, 1894, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = p - 1
	if q != 0 {
		h = h + 16
		p = q
		goto m
	}
	goto j
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	goto l
}
func Fn7322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, u, c, n, v, o, w, f, x, p, q, y, r, g, s, z int32
	var A, i, j, k, l, B, d, C, D, t, E, F, G, b, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad int32
	var e, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	_ = N
	h = 0
	u = m.G0
	c = u - 176
	m.G0 = c
	n = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != n {
		goto e
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x != 6 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		g = r
		goto d
	}
	d = 0
g:
	C = Fn8995(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	b = c + 40
	ae = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ah
	H = 25640724
	ai = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ai
	Fn11745(m, H, 4)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	I = 25640760
	ak = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn11745(m, I, 8)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	al = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = am
	Fn11733(m)
	a = m.M
	an = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	K = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	N = 25635604
	aq = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = 0
	O = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(aq, int64(32))
	P = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	T = Fn11475(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto k
	}
	Fn11346(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn11468(m, c+40)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn8994(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn8992(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn11761(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = c + 176
	return
c:
	Fn9525(m, j, l, 0, k, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		i = h
		j = n
		k = h
		l = h
		goto c
	}
a:
	return
d:
	s = 16
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = Fn27955(m, g+s)
	a = m.M
	if z == A {
		d = g
		goto g
	}
	i = f
	j = 9
	k = s
	l = 1
	goto c
f:
	p = 1
	q = Fn9542(m, f, p)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if q != 0 {
		g = q
		goto d
	}
	i = f
	j = 9
	k = 16
	l = p
	goto c
h:
	t = 0
	Fn11869(m, t, 8604242, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	goto j
k:
	Fn11468(m, c+40)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn8989(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn11761(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Y = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	goto b
}
func Fn7344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, A, W, X, Y, Z, aa, ab, ac, ad, d, j, ae, af, B, g int32
	var ag, ah, k, ai, aj, C, h, D, ak, E, e, F, G, al, H, I int32
	var f, J, K, am, an, ao, l, n, L, ap, N, aq, ar, as, O, at int32
	var P, au, i, o, p, q, av, aw, ax, ay, az, aA, r, s, t, aB int32
	var Q, u, v, w, R, S, T, x, U, y, aC, aD, aE, aF, V, aG int32
	var z, aH, b int32
	c = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == c {
		goto g
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if X != Y {
		b = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Z != aa {
		b = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab != ac {
		b = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if A == ad {
		goto b
	}
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		goto i
	}
	g = d
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k != 0 {
		goto k
	}
	h = 0
l:
	D = 1
	if g != 0 {
		goto m
	}
	e = ag
	F = D
	G = d
n:
	if h != 0 {
		goto o
	}
	I = D
	f = ah
	J = d
p:
	if e == f {
		o = 1
		goto d
	}
	if (J|G)&F&I&1 == 0 {
		i = d
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if K != am {
		i = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if an != ao {
		i = d
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l != n {
		goto q
	}
r:
	if K == 2 {
		goto s
	}
	if g != 0 {
		goto t
	}
	O = e + 56
u:
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if h != 0 {
		goto v
	}
	P = f + 56
w:
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	i = base.B2i32(at == au)
c:
	o = i
d:
	if o != 0 {
		goto b
	}
	b = c
a:
	return b
b:
	V = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aG != V {
		b = V
		goto a
	}
	z = 0
	Fn11869(m, z, 8897810, z)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto x
	}
	b = z
	goto a
y:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if av&4 == 0 {
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if aw&4 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ax != ay {
		b = c
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if az != aA {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	s = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if r == s {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != aB {
		b = c
		goto a
	}
	Q = 16
	u = 0
	if t == u {
		y = u
		goto f
	}
	v = r + Q
	w = s + Q
	R = t
z:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if S == T {
		goto A
	}
	y = S - T
f:
	if y == 0 {
		goto b
	}
	b = c
	goto a
g:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W == 0 {
		goto y
	}
	goto h
i:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+16))
	af = *(*int32)(unsafe.Add(a, _consts[100]))
	if ae == af {
		goto B
	}
	B = 0
C:
	g = B
	goto j
B:
	B = j
	goto C
k:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aj = *(*int32)(unsafe.Add(a, _consts[100]))
	if ai == aj {
		goto D
	}
	C = 0
E:
	h = C
	goto l
D:
	C = k
	goto E
m:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+54)))
	E = int32(uint32(ak) >> 7)
	e = g + 48
	F = E
	G = E
	goto n
o:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+54)))
	H = int32(uint32(al) >> 7)
	I = H
	f = h + 48
	J = H
	goto p
q:
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if L != ap {
		i = d
		goto c
	}
	N = 16
	aq = Fn27942(m, l+N, n+N, L)
	a = m.M
	if aq != 0 {
		i = d
		goto c
	}
	goto r
s:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+68))
	as = *(*int32)(unsafe.Add(a, uint32(f)+68))
	o = base.B2i32(ar == as)
	goto d
t:
	O = g + 212
	goto u
v:
	P = h + 212
	goto w
e:
	if p != q {
		b = c
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aC != aD {
		b = c
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aE != aF {
		b = c
		goto a
	}
	goto b
A:
	x = 1
	U = R - x
	if U != 0 {
		v = v + x
		w = w + x
		R = U
		goto z
	}
	y = u
	goto f
x:
	return 0
}
func Fn7353(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, f, p, q, d, g, r, b, h, s, i, t, u, c, j int32
	var v, k, w, l, x, n, y, z int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto d
	}
e:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(z)
	return
d:
	Fn11312(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto f
	}
	Fn9438(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != 0 {
		goto j
	}
	Fn9438(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto e
a:
	return
f:
	Fn27978(m, f)
	a = m.M
	goto g
h:
	d = 4
	g = 0
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(r+d-4)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto m
	}
	Fn9438(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(u+d)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto n
	}
	Fn9438(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	l = g + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l) < uint32(x) {
		d = d + 8
		g = l
		goto l
	}
	goto i
m:
	Fn27978(m, b)
	a = m.M
	goto b
n:
	Fn27978(m, c)
	a = m.M
	goto c
j:
	Fn27978(m, n)
	a = m.M
	goto k
}
func Fn7379(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, v, b, l, w, n, x, c, y, o, p, z, q, d, r, A int32
	var B, f, g, h, i, C, j, D, s, E, F, G, t, k, H, I int32
	var u, J int32
	_ = I
	e = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	l = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != l {
		goto e
	}
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 6 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != 0 {
		d = q
		goto d
	}
	j = 0
g:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if D == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 4096 <= uint32(F) {
		goto i
	}
	t = 2
	k = Fn7380(m, j+16, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = base.B2i32(k == -1)
	if k == -1 {
		goto j
	}
	u = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	if k == -1 {
		goto b
	}
	J = 1
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(J)
b:
	m.G0 = b + 16
	return
c:
	Fn9525(m, g, i, 0, h, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = e
		g = l
		h = e
		i = e
		goto c
	}
a:
	return
d:
	r = 16
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = Fn27955(m, d+r)
	a = m.M
	if A == B {
		j = d
		goto g
	}
	f = c
	g = 9
	h = r
	i = 1
	goto c
f:
	o = 1
	p = Fn9542(m, c, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto d
	}
	f = c
	g = 9
	h = 16
	i = o
	goto c
h:
	s = 0
	Fn8924(m, s, 2, 8928669, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4096
	Fn8924(m, 0, 2, 8518236, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	u = t
	goto k
}
func Fn7722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, u, b, v, g, w, d, x, y, h, z, A, e, B, i, j int32
	var C, D, k, l, n, o, p, q, E, F, c, G, r, H, I, s int32
	var J, t, K, L, N int32
	_, _ = H, K
	f = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 2 {
		goto e
	}
	d = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto f
	}
	h = 1
	z = Fn9548(m, d, b+12, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		k = d
		l = h
		goto g
	}
h:
	e = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 4 {
		goto i
	}
	j = 2
	C = Fn9548(m, e, b+8, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto j
	}
	k = e
	l = j
g:
	n = k
	o = l
	p = 9
k:
	q = 0
	Fn9525(m, p, o, q, q, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if c == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != -1 {
		goto d
	}
	if s != -2147483648 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	t = 0
	K = Fn10001(m, J, t, 8608018, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = F
	goto c
e:
	g = 2
	Fn9524(m, g, g)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		n = f
		o = f
		p = 1
		goto k
	}
a:
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	goto h
i:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = i
	goto c
l:
	G = *(*int32)(unsafe.Add(a, _consts[104]))
	r = 0
	H = Fn10001(m, G, r, 8632827, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	N = base.I32_div_s(s, c)
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	goto b
}
func Fn7823(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, x, k, y, e, z, A, l, n, B, o, p, q, r, C int32
	var f, c, b, D, s, d, t, g, u, E, h, F, v, G, H, w int32
	i = 0
	j = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != j {
		goto c
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto d
	}
	l = 1
	n = Fn9542(m, e, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n != 0 {
		f = n
		goto b
	}
	o = e
	p = 9
	q = l
	r = 4
e:
	Fn9525(m, p, q, 0, r, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = Fn9488(m, c, 2, 24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = c << 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	if c != 0 {
		goto f
	}
g:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+s))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H&64 != 0 {
		goto h
	}
	w = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	return
c:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		o = i
		p = j
		q = i
		r = 0
		goto e
	}
a:
	return
d:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	f = A
	goto b
f:
	d = b + 17
	t = c
	g = f + 16
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u&15)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	h = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>4))+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(d-h))) = uint8(F)
	v = t - h
	if v != 0 {
		d = d + 2
		t = v
		g = g + h
		goto j
	}
	goto g
h:
	w = 6
	goto i
}
func Fn7901(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, x, g, y, d, z, A, h, i, B, b, e, C, D, j, k int32
	var E, l, n, o, p, q, r, F, f, s, G, t, H, I, u, v int32
	var J, K, w int32
	c = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto c
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto d
	}
	h = 1
	i = Fn9542(m, d, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		l = d
		n = h
		goto e
	}
	b = i
f:
	e = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 6 {
		goto g
	}
	j = 2
	k = Fn9542(m, e, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto b
	}
	l = e
	n = j
e:
	o = 4
	p = l
	q = n
	r = 9
h:
	Fn9525(m, r, q, 0, o, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t == 0 {
		goto j
	}
	u = 16
	v = Fn7902(m, b+u, s, f+u, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	K = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if K&64 != 0 {
		goto k
	}
	w = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	return
c:
	g = 2
	Fn9524(m, g, g)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		o = c
		p = c
		q = c
		r = 1
		goto h
	}
a:
	return
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	b = A
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	f = D
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	G = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
k:
	w = 6
	goto l
}
func Fn8136(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, D, o, E, i, F, G, p, q, H, r, s, t, u, I int32
	var d, v, J, w, e, f, K, g, b, j, L, N, O, x, y, z int32
	var c, h, P, Q, R, A, B, S, T, k, U, C, V int32
	_ = Q
	l = 0
	n = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != n {
		goto g
	}
	i = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto h
	}
	p = 1
	q = Fn9542(m, i, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto e
	}
	r = 9
	s = i
	t = p
	u = 4
i:
	Fn9525(m, r, t, 0, u, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	return
e:
	v = 0
	J = m.G0
	w = 16
	e = J - w
	m.G0 = e
	f = d + w
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = f + K
	if f == v {
		goto j
	}
	if g == 0 {
		goto k
	}
	if uint32(g) <= uint32(f) {
		c = 1
		goto b
	}
	b = f
l:
	j = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch L - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		x = b
		goto f
	default:
		c = j
	case 4:
		goto m
	}
b:
	h = c
d:
	if h == 0 {
		goto n
	}
	A = v
o:
	m.G0 = e + 16
	if A == -1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(B)+16))
	Fn9650(m, S, B, 8738387, 4, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if C&65280 == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	goto c
g:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		r = n
		s = l
		t = l
		u = 0
		goto i
	}
a:
	return
h:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	d = G
	goto e
j:
	h = 0
	goto d
k:
	h = 0
	goto d
p:
	c = y
	goto b
f:
	y = 1
	z = x + y
	if uint32(z) < uint32(g) {
		b = z
		goto l
	}
	goto p
m:
	if g-b < 3 {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch N - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto r
	default:
		c = j
		goto b
	}
q:
	h = 0
	goto d
r:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch O - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		x = b + 2
		goto f
	default:
		c = j
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8738387
	P = *(*int32)(unsafe.Add(a, _consts[106]))
	Q = Fn10001(m, P, 0, 8921822, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	A = -1
	goto o
}
func Fn8448(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, w, d, l, x, n, y, b, z, o, p, A, B, e, q, r int32
	var s, C, f, g, h, i, D, E, t, F, G, j, H, u, I, J int32
	var k, K, L, v, N int32
	c = 0
	w = m.G0
	d = w - 4112
	m.G0 = d
	l = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != l {
		goto d
	}
	b = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 6 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	e = B
f:
	q = 16
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = e + q
	C = Fn27955(m, s)
	a = m.M
	if r == C {
		goto g
	}
	f = 9
	g = 1
	h = b
	i = q
c:
	Fn9525(m, f, g, 0, i, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = d + 4112
	return
g:
	if r == 0 {
		goto h
	}
	t = Fn8447(m, s, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if t == 0 {
		goto i
	}
	j = Fn13123(m, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 0
	K = Fn9570(m, l1, J, k, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto k
	}
	Fn13124(m, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
d:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		f = l
		g = c
		h = c
		i = c
		goto c
	}
a:
	return
e:
	o = 1
	p = Fn9542(m, b, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if p != 0 {
		e = p
		goto f
	}
	f = 9
	g = o
	h = b
	i = 16
	goto c
h:
	Fn9538(m, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	Fn9533(m, 1, 8738199, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	u = 0
	Fn11869(m, u, 8599641, u)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(v-4))) = 0
	*(*int32)(unsafe.Add(a, uint32(v-8))) = j
	goto b
}
func Fn8483(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, e, v, f, g, d, w, c, x int32
	var y, h, z, i, A, B, C, j, k, l int32
	var n int64
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	q = Fn9560(m, p, 8701598, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, _consts[107]))
	e = Fn11502(m, t, 8395290, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f <= 0 {
		goto c
	}
	d = f
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == 0 {
		goto e
	}
	c = Fn9488(m, 1, d, 24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	h = c + 16
	n = Fn27579(m, y, h, base.I64_extend_i32_u(d))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 < n {
		goto f
	}
	Fn9438(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[99]))
	j = C
	k = 6
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	l = k
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = b + 16
	return
a:
	return
c:
	g = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	d = g
	goto d
e:
	l = 2
	goto h
f:
	i = base.I32_wrap_i64(n)
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(h+i))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	j = c
	k = 262
	goto g
}
func Fn8518(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, B, i, c, C, D, r, E, F, G, H, I int32
	var s, j, k, J, t, K, g, h, L, N, u, l, d, n, f, O int32
	var o, P, v, w, p, e int32
	var q int64
	x = m.G0
	b = x - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	z = Fn9560(m, y, 8701618, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(B-32)))
	if i != 0 {
		goto f
	}
g:
	Fn11873(m, 8490889, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	if D == 1 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if F == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = Fn27593(m, c, H, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 <= q {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != 0 {
		goto h
	}
	goto g
i:
	r = 0
	Fn11869(m, r, 8915667, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	Fn9538(m, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = 0
	J = Fn27541(m, c, q, k, k)
	a = m.M
	if J == k {
		p = -1
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t&2 != 0 {
		goto n
	}
	if t&8 != 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g = K + base.I32_wrap_i64(q)<<4
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+68))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	u = L
	l = N
q:
	d = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(s == l)&base.B2i32(j == u) == 0 {
		goto r
	}
	o = 0
	if d == o {
		p = o
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	v = P & -17
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = j
	*(*uint8)(unsafe.Add(a, uint32(d+9))) = uint8(l)
	p = o
d:
	e = p
c:
	if 0 <= e {
		goto m
	}
	goto l
n:
	Fn27552(m, c+8, 25, 0)
	a = m.M
	e = -1
	goto c
o:
	Fn27552(m, c+8, 34, 0)
	a = m.M
	e = -1
	goto c
p:
	u = -2118778880
	l = 3
	goto q
r:
	if d != 0 {
		f = d
		goto e
	}
	n = Fn27535(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	if n != 0 {
		f = n
		goto e
	}
	Fn27552(m, c+8, 14, 0)
	a = m.M
	e = -1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = j
	*(*uint8)(unsafe.Add(a, uint32(f+9))) = uint8(s)
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O | 16
	e = 0
	goto c
s:
	Fn27537(m, d)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	e = w
	goto c
}
func Fn8645(m *base.Module, l0 int32) {
	a := m.M
	var g, h, i, j, k, l, n, o, e, p, q, r, b, s, t, u int32
	var v, c, w, x, y, z, A, d, B, C, D, f, E, F, G, H int32
	var I, J int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	j = *(*int32)(unsafe.Add(a, uint32(i)+148))
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	n = *(*int32)(unsafe.Add(a, uint32(l)+152))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if e != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if f != 0 {
		goto l
	}
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	H = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[H].(func(*base.Module, int32, int32))(m, l0, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = m.G0
	m.G0 = J + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(e)+556))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	m.T0[q].(func(*base.Module, int32))(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if b != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(t)+32))
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, b, s, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto n
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto i
o:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+60))
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, c, w, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto p
j:
	if d != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto k
q:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[C].(func(*base.Module, int32, int32))(m, d, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto r
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	Fn8829(m, f, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8814(m *base.Module, l0 int32) {
	a := m.M
	var c, s, t, u, j, d, e, k, v, f, w, l, x, n, y, z int32
	var A, b, o, B, g, C, D, E, h, F, p, G, q, H, i, I int32
	var J, K, L, r, N, O, P int32
	c = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < c {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if u == 1 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.T0[I].(func(*base.Module, int32))(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn8575(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	P = m.G0
	m.G0 = P + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		goto j
	}
k:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(B)
	goto f
j:
	d = c
	e = j
	k = c
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = v + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if w == 0 {
		b = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	n = x - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		b = e
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = A
c:
	o = k + 1
	if uint32(o) < uint32(b) {
		d = d + 16
		e = b
		k = o
		goto l
	}
	goto k
a:
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+28))
	m.T0[D].(func(*base.Module, int32))(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		goto m
	}
	q = 0
n:
	m.T0[F].(func(*base.Module, int32, int32))(m, h, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto b
m:
	G = *(*int32)(unsafe.Add(a, uint32(p)+780))
	q = G
	goto n
}
func Fn9151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, n, g, o, p, h, q, e, b, r, s, t, u, v, i int32
	var j, w, c, x, y, k, z, d int32
	var A int64
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	if l0 == f {
		d = f
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l != 7 {
		d = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Fn11250(m, n, 8851648, 15)
	a = m.M
	if g == 0 {
		d = f
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o == 6 {
		goto e
	}
	h = Fn11646(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = h
	b = h
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch r - 5 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	case 3:
		goto i
	}
c:
	j = 0
	Fn8924(m, j, 2, 9272885, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = -1
d:
	if e == 0 {
		d = c
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		d = c
		goto a
	}
	Fn9438(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = c
a:
	return d
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b+20))))
	if u^1769108595|(v^29795) != 0 {
		goto c
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	c = i
	goto d
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if s^1702061426|(t^116) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = 0
	goto d
i:
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if A != 7311156825135870576 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	c = 0
	goto d
e:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	e = f
	b = p
	goto f
b:
	return 0
}
func Fn9434(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, r, j, s, k, l, G, t, H, f, u, n, v int32
	var g, o, I, w, h, J, K, L, N, x, p, O, i, P, Q, R int32
	var q, y, S, T, c, z, U, V, d, e, W, A, B, X, Y, C int32
	_ = U
	D = m.G0
	b = D - 1024
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, _consts[109]))
	if E == 0 {
		goto f
	}
g:
	m.G0 = b + 1024
	return
f:
	F = *(*int32)(unsafe.Add(a, _consts[70]))
	if F != 0 {
		goto h
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if P == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, _consts[93]))
	R = *(*int32)(unsafe.Add(a, _consts[111]))
	q = Q
	y = R
j:
	if q != 0 {
		c = q
		z = y
		goto k
	}
i:
	S = *(*int32)(unsafe.Add(a, _consts[112]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+44))
	c = T
	z = 0
k:
	U = Fn27923(m, b, 1024, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	d = Fn27955(m, b)
	a = m.M
	e = Fn9436(m, d&-8+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	A = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, _consts[113])) = e
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d+A))) = uint8(B)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 == B {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[114])) = z
	*(*int32)(unsafe.Add(a, _consts[115])) = c
	C = 1
	*(*int32)(unsafe.Add(a, _consts[109])) = C
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(C)
	goto g
h:
	r = *(*int32)(unsafe.Add(a, _consts[117]))
	if r != 0 {
		f = r
		goto a
	}
	j = 0
	s = *(*int32)(unsafe.Add(a, _consts[70]))
	if s == j {
		f = j
		goto a
	}
	k = s
p:
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		goto q
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if t != 0 {
		k = t
		goto p
	}
	f = j
a:
	u = *(*int32)(unsafe.Add(a, _consts[118]))
	if u != -1 {
		i = u
		goto b
	}
	n = 0
	v = *(*int32)(unsafe.Add(a, _consts[70]))
	if v == n {
		i = n
		goto b
	}
	g = v
s:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o != 0 {
		goto t
	}
u:
	w = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if w != 0 {
		g = w
		goto s
	}
	i = n
b:
	q = f
	y = i
	goto j
v:
	H = *(*int32)(unsafe.Add(a, uint32(l)+104))
	f = H
	goto a
q:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if G != 1 {
		goto v
	}
	goto r
w:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, _consts[74]))
	if K == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if L != 149 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if N != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[119]))
	if x != 0 {
		p = x
		goto e
	}
c:
	p = h
e:
	O = *(*int32)(unsafe.Add(a, uint32(p)+20))
	i = O
	goto b
t:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if I != 1 {
		goto w
	}
	goto u
x:
	J = *(*int32)(unsafe.Add(a, uint32(o)+68))
	p = J
	goto e
d:
	return
l:
	base.MemoryCopy(m, A, b, d)
	goto m
n:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	goto o
}
func Fn9852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, s, f, t, u, e, g, l, b, v, w, x, n, o, p int32
	var h, q, r, i, j, k int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + 16
	if l3 != 0 {
		i = d
		j = c
		goto a
	}
	k = c
b:
	return k
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	k = j
	goto b
g:
	f = l0 + 16
	if 3 <= uint32(d) {
		goto h
	}
i:
	Fn11863(m, 8, 8826333, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l3 != 0 {
		goto d
	}
	return -1
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if s == 0 {
		goto g
	}
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	n = b + g + 1
	o = e - b
	p = Fn27941(m, n, 0, o)
	a = m.M
	if p != 0 {
		goto k
	}
	h = o
l:
	if h+b+2 != d {
		goto m
	}
	q = 0
n:
	r = q + b
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + r + 2
	if l3 == 0 {
		k = c
		goto b
	}
	i = e - r
	j = c
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = x
	j = -1
	goto a
o:
	e = d - 2
	g = l0 + 17
	l = Fn27941(m, g, 0, e)
	a = m.M
	if l != 0 {
		goto p
	}
	b = e
q:
	if uint32(b) < uint32(e) {
		goto r
	}
s:
	Fn11863(m, 8, 8826304, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l3 != 0 {
		goto d
	}
	return -1
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if t != 0 {
		goto o
	}
	goto i
c:
	return 0
p:
	b = l - g
	goto q
r:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+f+1))))
	if v == 0 {
		goto j
	}
	goto s
k:
	h = p - n
	goto l
m:
	q = h + 1
	goto n
}
func Fn9880(m *base.Module, l0 int32) {
	a := m.M
	var d, i, j, e, k, b, f, l, n, g, o, p, c, q, r, s int32
	var t, u, v, w, h, x, y, z, A int32
	_ = q
	d = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < d {
		goto e
	}
	if l0 == 0 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch e - 68 {
	case 0:
		goto f
	case 1, 2:
		goto d
	case 3:
		goto g
	default:
	}
	if e != 132 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto a
	}
	b = l0 + 12
	f = d
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9880(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	g = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) < uint32(o) {
		b = b + 4
		f = g
		goto h
	}
a:
	A = m.G0
	m.G0 = A + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if h == 281 {
		goto a
	}
	if h == 542 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if x != 1 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if y&1 != 0 {
		goto a
	}
	Fn11865(m, 64, 8388734, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9882(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[111])) = t
	Fn9881(m, 0, l0, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[111])) = v
	goto c
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[111])) = p
	c = 0
	q = Fn9877(m, c, l0, c, c, -1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, _consts[111])) = s
		goto c
	}
b:
	return
}
func Fn9895(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, p, A, q, r, c, B, f, d, e, C, g, D, h, i int32
	var j, s, t, u, k, v, l, w, x, y, z, E, F, G, H, I int32
	var J, n int32
	o = 0
	b = *(*int32)(unsafe.Add(a, _consts[122]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == o {
		goto d
	}
	r = p
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 0 < c {
		goto f
	}
g:
	x = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = *(*int32)(unsafe.Add(a, _consts[123]))
	if uint32(y) < uint32(x) {
		goto h
	}
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&64 == 0 {
		goto j
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(J+c<<2))) = l0
	n = c
a:
	return n<<4 + 48
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = Fn11766(m, l0+16, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	r = q
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = B
	d = o
l:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C != r {
		goto b
	}
	if l0 == e {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != D {
		goto b
	}
	h = 0
	if g == h {
		l = h
		goto c
	}
	i = e + 16
	j = l0 + 16
	s = g
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t == u {
		goto o
	}
	l = t - u
c:
	if l == 0 {
		n = d
		goto a
	}
b:
	w = d + 1
	if c != w {
		f = f + 4
		d = w
		goto l
	}
	goto g
m:
	n = d
	goto a
o:
	k = 1
	v = s - k
	if v != 0 {
		i = i + k
		j = j + k
		s = v
		goto n
	}
	l = h
	goto c
h:
	z = y + 16
	*(*int32)(unsafe.Add(a, _consts[123])) = z
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	F = Fn9486(m, E, z<<2)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
		goto i
	}
	return 0
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
	goto k
}
func Fn9947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, i, j, k, l, n, d, o, p, q, r, s int32
	var b int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 == 4 {
		goto d
	}
	d = 0
	if e|32 != 102 {
		b = d
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o|32 != 97 {
		b = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if p|32 != 108 {
		b = d
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if q|32 != 115 {
		b = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r|32 != 101 {
		b = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[124]))
	b = s
a:
	return b
d:
	c = 0
	switch e - 78 {
	case 0, 32:
		goto e
	default:
		b = c
		goto a
	case 6, 38:
	}
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if j|32 != 114 {
		b = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if k|32 != 117 {
		b = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if l|32 != 101 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[125]))
	return n
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if f|32 != 117 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g|32 != 108 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if h|32 == 108 {
		i = *(*int32)(unsafe.Add(a, _consts[126]))
		return i
	}
c:
	if e != 84 {
		b = c
		goto a
	}
	goto b
	goto b
}
func Fn10351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, i, j, q, r, e, k, b, s, f, l, t, u, v, c int32
	var w, x, y, z, d, A, g, B, C, h, n, D, E, F int32
	_ = y
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if q == 0 {
		goto e
	}
	e = j
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + k
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch s {
	case 0:
		goto g
	default:
		c = b
	case 10:
		goto h
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[127])))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, c, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = c
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + C
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = m.G0
	m.G0 = F + 32
	return E + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10097(m, i, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = 25636024
		goto f
	}
a:
	return 0
g:
	Fn10097(m, k, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	c = b
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	l = f + 8
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		c = l
		goto b
	}
	Fn10346(m, f, e, l1, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = l
	goto i
}
func Fn10740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, l, n, o, p, b, q, r, e, s, h, t, i, u, v int32
	var w, x, f, y, z, c, A, B, j, C, D, g int32
	var E, F int64
	k = m.G0
	d = k - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn10116(m, l0+4, n, d+12, o+p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	E = *(*int64)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z == 10 {
		g = l1 + 28
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = Fn9460(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn11863(m, 8, 8870537, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = D + 28
b:
	m.G0 = d + 16
	return g
a:
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if s == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = w
	goto b
}
func Fn10800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, i, p, q, r, s, b, t, u, v, d, e, w, j, k int32
	var x, l, y, z, A, B, f, g, C, n, D, h int32
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = l0 + 4
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn10116(m, i, q, c+12, r+s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if b == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	d = *(*int32)(unsafe.Add(a, uint32(v)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) <= 12 {
		goto e
	}
	j = e - 1
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(k) <= uint32(j) {
		goto f
	}
	l = j
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+l*20)+11)))
	if z&2 == 0 {
		goto a
	}
h:
	A = Fn10801(m, l0, l1, e, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	h = A
c:
	m.G0 = c + 16
	return h
b:
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = u
	goto c
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if n&65280 != 0 {
		goto i
	}
j:
	h = l1 + 28
	goto c
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if int32(uint32(w)>>(uint(e<<1)%32))&64 != 0 {
		goto h
	}
	goto a
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if x&64 == 0 {
		goto a
	}
	l = k
	goto g
i:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
	goto j
}
func Fn10815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, c, b, h, i, e, j, p, k, q, r, s, t, l, u int32
	var d, v, w, f, x, n, y, z int32
	var A int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = g + o
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = h - 1
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(j) <= uint32(i) {
		goto d
	}
	k = i
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+k*20)+11)))
	if r&2 == 0 {
		goto a
	}
	Fn10085(m, e, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if t != 0 {
		goto f
	}
g:
	d = Fn9460(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if n&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	goto c
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if p&64 == 0 {
		goto a
	}
	k = j
	goto e
b:
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u + 1
	goto g
}
func Fn10822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, r, s, t, h, u, v, i, b, d, j, w, x int32
	var y, k, l, z, A, B, n, o, C, p, q, D, E int32
	_, _ = x, A
	c = 1
	e = 2
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if int32(uint32(f)>>(uint(r)%32))&c == 0 {
		b = c
		d = e
		goto a
	}
	if f == 512 {
		goto c
	}
d:
	b = 0
	d = 3
a:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto e
	}
	if b == 0 {
		goto f
	}
	x = 25491588
	y = *(*int32)(unsafe.Add(a, _consts[128]))
	k = y - 1
	*(*int32)(unsafe.Add(a, _consts[128])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto g
	}
h:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if z != 1 {
		p = l
		goto b
	}
	q = l
i:
	D = Fn10119(m, l0, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto j
	}
	return D
c:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = Fn11325(m, 25640828, t)
	a = m.M
	if h == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	i = v
l:
	if i == 0 {
		b = c
		d = e
		goto a
	}
	goto d
k:
	i = 0
	goto l
b:
	return p
m:
	if b != 0 {
		goto n
	}
	A = 25491588
	B = *(*int32)(unsafe.Add(a, _consts[128]))
	n = B - 1
	*(*int32)(unsafe.Add(a, _consts[128])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto o
	}
p:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if C == 1 {
		q = o
		goto i
	}
	p = o
	goto b
e:
	if j == 34 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = d
	return l1 + 28
f:
	return l1 + 56
g:
	*(*int32)(unsafe.Add(a, _consts[128])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[128])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
j:
	return 0
}
func Fn10928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, p, q, r, s, f, t, c, d, u, e int32
	var v, w, g, h, x, y, z, i int32
	var A int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if j&2 != 0 {
		goto c
	}
	Fn11796(m, b+56)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if q&16 != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + s
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	if e&65280 != 0 {
		goto f
	}
	g = e
g:
	if g&255 != 4 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if h <= x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
c:
	k = Fn10924(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
d:
	Fn11863(m, 8, 8870686, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	g = w
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto i
}
func Fn11172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, i, c, Z, aa, w, ab, x, y, z, A, d, B, C, D int32
	var j, k, E, ac, F, ad, G, l, H, n, ae, af, b, I, J, ag int32
	var K, L, N, o, p, O, ah, P, ai, Q, q, R, r, aj, ak, al int32
	var f, e, am, S, an, s, t, T, U, V, g, W, h, X, Y int32
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u != 0 {
		goto j
	}
k:
	return 1
j:
	v = l1 + 4
	i = v
l:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&32 != 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, _consts[112]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+260))
	d = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if y == d {
		goto n
	}
	b = y
	I = z
o:
	J = *(*int32)(unsafe.Add(a, uint32(I)+264))
	ag = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if b != ag {
		goto a
	}
	K = 16
	L = c + K
	N = J + K
	if L == N {
		goto p
	}
	if b == 0 {
		goto c
	}
	o = L
	p = N
	O = b
q:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[129]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[129]))))
	if P == Q {
		goto r
	}
	r = P - Q
d:
	if r != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = aj
e:
	if f != 0 {
		e = f
		goto f
	}
	return 0
f:
	if e == l2 {
		goto g
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if am&1 != 0 {
		goto s
	}
	V = l2
t:
	g = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = base.B2i32(g == e)
	if g == e {
		h = W
		goto b
	}
	if g != 0 {
		V = g
		goto t
	}
	h = W
b:
	X = h
u:
	if X != 0 {
		goto g
	}
	return 0
a:
	ak = Fn10036(m, c, 0, 128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto v
	}
	f = ak
	goto e
m:
	aa = *(*int32)(unsafe.Add(a, _consts[130]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aa) <= uint32(int32(uint32(w-1)>>2)) {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[131]))
	x = *(*int32)(unsafe.Add(a, uint32(ab+w)))
	if x != 0 {
		e = x
		goto f
	}
	goto a
n:
	B = 16
	C = c + B
	D = A + B
	if C == D {
		goto w
	}
	if d == 0 {
		goto h
	}
	j = C
	k = D
	E = d
x:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[129]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[129]))))
	if F == G {
		goto y
	}
	n = F - G
i:
	if n == 0 {
		f = l0
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[112]))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = af
	I = ae
	goto o
w:
	n = 0
	goto i
h:
	n = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto i
y:
	l = 1
	H = E - l
	if H != 0 {
		j = j + l
		k = k + l
		E = H
		goto x
	}
	goto h
p:
	r = 0
	goto d
c:
	r = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto d
r:
	q = 1
	R = O - q
	if R != 0 {
		o = o + q
		p = p + q
		O = R
		goto q
	}
	goto c
v:
	return 0
g:
	Y = i + 8
	if uint32(Y) < uint32(v+u<<3) {
		i = Y
		goto l
	}
	goto k
s:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	if S == 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+288))
	s = an
	t = S - 1
A:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	U = base.B2i32(T == e)
	if T == e {
		h = U
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto A
	}
	h = U
	goto b
z:
	X = 0
	goto u
}
func Fn11246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, s, t, u, v, w, x, i, j, c, k, l, n, f, y, z int32
	var A, d, B, g, o, p, q, C, h, r, D, e, E int32
	var F int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if u != 0 {
		goto a
	}
	Fn11227(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	x = w | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(x)
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if j == 0 {
		goto f
	}
	f = j
g:
	y = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if y != 0 {
		d = f
		goto c
	}
	z = Fn11226(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = z
c:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if B == 0 {
		goto h
	}
	g = d + 72
	o = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if o&65280 == 0 {
		e = g
		goto d
	}
	if o&255 == 10 {
		goto i
	}
	h = g
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
	e = h
d:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	return
b:
	return
e:
	d = b
	goto c
f:
	c = i
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if k != 0 {
		c = k
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	f = c
	goto g
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = p + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if C == 0 {
		e = q
		goto d
	}
	h = q
	goto j
}
func Fn11276(m *base.Module, l0 int32) {
	a := m.M
	var G, H, s, t, u, b, d, v, w, I, e, f, x, J, K, L int32
	var N, y, z, A, c, g, B, C, O, h, i, D, P, Q, R, j int32
	var S, k, l, T, E, n, U, V, o, W, p, q, X, F, r, Y int32
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[132]))
	t = s + l0*12
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if l0 != u {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l0
	Y = m.G0
	m.G0 = Y + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = u
h:
	d = b * 12
	v = s + d
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b
	I = *(*int32)(unsafe.Add(a, _consts[132]))
	e = I + d
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 4294967293 < uint32(f-1) {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if x == 255 {
		goto a
	}
	J = x - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(J)
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b != K {
		goto i
	}
j:
	V = *(*int32)(unsafe.Add(a, _consts[133]))
	if V-1 == b {
		goto k
	}
l:
	if w != l0 {
		b = w
		goto h
	}
	goto g
i:
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, _consts[132]))
	z = y + b*12
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if b != A {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b
	U = m.G0
	m.G0 = U + 32
	goto j
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c = A
p:
	g = c * 12
	B = y + g
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c
	O = *(*int32)(unsafe.Add(a, _consts[132]))
	h = O + g
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 4294967293 < uint32(i-1) {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if D == 255 {
		goto b
	}
	P = D - 1
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(P)
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c != Q {
		goto q
	}
r:
	R = *(*int32)(unsafe.Add(a, _consts[133]))
	if R-1 == c {
		goto s
	}
t:
	if C != b {
		c = C
		goto p
	}
	goto o
q:
	Fn11276(m, c)
	a = m.M
	goto r
s:
	j = 0
	if c == j {
		n = j
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[132]))
	k = c
	l = S + g - 12
u:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T != 0 {
		goto v
	}
	E = k - 1
	if E != 0 {
		k = E
		l = l - 12
		goto u
	}
	n = j
c:
	*(*int32)(unsafe.Add(a, _consts[133])) = n
	goto t
v:
	n = k
	goto c
k:
	o = 0
	if b == o {
		r = o
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[132]))
	p = b
	q = W + d - 12
w:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if X != 0 {
		goto x
	}
	F = p - 1
	if F != 0 {
		p = F
		q = q - 12
		goto w
	}
	r = o
d:
	*(*int32)(unsafe.Add(a, _consts[133])) = r
	goto l
x:
	r = p
	goto d
}
func Fn11288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, d, o, p, q, r, s, t, u, v, w, x, y, e int32
	var f, z, g, h, b, i, A, j, B, C, c int32
	var D int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d&12 != 0 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s) < uint32(t) {
		goto c
	}
	u = Fn11287(m, l0, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		c = -1
		goto b
	}
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if w&64 == 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z + f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = e * 24
	b = g + h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = g + (i|A)<<2
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	c = b
b:
	return c
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11766(m, l1+16, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto e
f:
	if d&8 != 0 {
		goto j
	}
	q = Fn11266(m, l0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		c = -1
		goto b
	}
	goto g
j:
	o = Fn11265(m, l0, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto c
	}
	c = -1
	goto b
a:
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y & -17
	goto i
}
func Fn11454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, w, d, i, f, j, k, g, b, x, c, h, e, l, y int32
	var n, o, z, p, q, A, r, s, B, t int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u == 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[134]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 16 <= uint32(i-f) {
		goto c
	}
	j = 32
	k = i - d
	if uint32(k) <= uint32(j) {
		goto d
	}
	g = k
e:
	b = Fn9485(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[134])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	c = b + 16
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+248)) = c
	h = 0
	e = l1 + 44
	l = Fn11250(m, e, 8485507, 9)
	a = m.M
	if l != 0 {
		goto g
	}
	n = h
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = Fn11250(m, e, 8499607, 12)
	a = m.M
	if o != 0 {
		goto i
	}
	p = h
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	q = Fn11250(m, e, 8479771, 9)
	a = m.M
	if q != 0 {
		goto k
	}
	r = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	s = Fn11250(m, e, 8480008, 11)
	a = m.M
	if s != 0 {
		goto m
	}
	t = h
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	return 0
b:
	v = Fn9436(m, 16)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = v
		goto a
	}
f:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 16
	c = f
	goto a
d:
	g = j
	goto e
g:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = y
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	p = z
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	r = A
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	t = B
	goto n
}
func Fn11505(m *base.Module, l0 int32) {
	a := m.M
	var k, t, d, b, u, v, h, w, f, x, y, z, l, A, n, B int32
	var o, p, g, C, D, q, i, j, E, r, F, c, G, H, I, J int32
	var K, e, L, s, N, O int32
	var P, Q int64
	_ = w
	k = 0
	t = m.G0
	d = t - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u < k {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Q
	w = 25640828
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if x&4 != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[136]))
	B = *(*int32)(unsafe.Add(a, _consts[137]))
	o = *(*int32)(unsafe.Add(a, uint32(n+(B|f)<<2)))
	if o == -1 {
		i = h
		goto b
	}
	p = o
h:
	g = p + n
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != f {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if D != 0 {
		goto d
	}
	j = g
e:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if r == 0 {
		goto c
	}
	m.T0[r].(func(*base.Module, int32))(m, d+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[138]))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(b&-2097152)))
	if c == J {
		goto j
	}
	Fn9435(m, 8903246)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = i
	goto e
g:
	y = *(*int32)(unsafe.Add(a, _consts[139]))
	if uint32(f) < uint32(y) {
		goto k
	}
l:
	j = 0
	goto e
k:
	z = *(*int32)(unsafe.Add(a, _consts[136]))
	l = z + f<<4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if A != 0 {
		i = l
		goto b
	}
	goto l
m:
	i = h
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q != -1 {
		p = q
		goto h
	}
	goto m
a:
	return
f:
	m.G0 = d + 32
	return
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+212))
	m.T0[H].(func(*base.Module, int32))(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
n:
	Fn9435(m, 9238065)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K - 24
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b == e {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L ^ (b + 20 ^ (int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(s)%32)) ^ base.I32_rotr(e, s)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	goto f
}
func Fn11553(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, e, U, C, D, V, W, p, q, X, E, r, F, g, h, Y int32
	var G, Z, aa, H, s, I, t, i, ab, ac, ad, f, c, J, K, u int32
	var v, w, ae, L, x, b, af, j, N, k, O, y, ag, ah, d, z int32
	var ai, aj, A, P, Q, l, R, n, B, S, ak, o, al, am int32
	_ = V
	T = m.G0
	e = T - 16
	m.G0 = e
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if U != 0 {
		goto m
	}
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ac == 0 {
		goto a
	}
	Fn11541(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
a:
	m.G0 = e + 16
	return
o:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c&14 == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[140]))
	if J == 0 {
		goto p
	}
	b = J
q:
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if af == b {
		goto e
	}
	if c&8 != 0 {
		goto r
	}
s:
	if c&4 != 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	A = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if b == 0 {
		goto u
	}
	P = 1
	if A == b {
		B = P
		goto g
	}
	Q = A
v:
	l = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if l != 0 {
		goto w
	}
x:
	if l != 0 {
		B = P
		goto g
	}
	R = b
y:
	n = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if A != n {
		goto z
	}
h:
	B = base.B2i32(n != 0)
g:
	S = B
A:
	if S != 0 {
		o = c
		goto b
	}
B:
	Fn11544(m, f, l0, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	goto a
m:
	C = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto C
	}
	p = D
D:
	q = *(*int32)(unsafe.Add(a, uint32(C)+16))
	X = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(q+(X|p)<<2)))
	if E == -1 {
		goto E
	}
	r = E + q
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if F == l1 {
		t = r
		goto i
	}
	g = r
	h = F
F:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Y != p {
		goto f
	}
	if h == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if G != Z {
		goto f
	}
	aa = Fn27942(m, h+16, l1+16, G)
	a = m.M
	if aa == 0 {
		t = g
		goto i
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto G
	}
	s = H + q
	I = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if I != l1 {
		g = s
		h = I
		goto F
	}
	t = s
i:
	i = t
j:
	if i != 0 {
		goto o
	}
	goto n
C:
	V = Fn11765(m, l1)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = W
	goto D
E:
	i = 0
	goto j
G:
	i = 0
	goto j
d:
	return
b:
	if o&16 == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	Fn11863(m, 8, 8968118, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	goto a
e:
	o = c
	goto b
p:
	K = *(*int32)(unsafe.Add(a, _consts[70]))
	if K != 0 {
		goto H
	}
I:
	x = 0
k:
	b = x
	goto q
H:
	u = K
J:
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v != 0 {
		goto K
	}
L:
	L = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if L != 0 {
		u = L
		goto J
	}
	goto I
K:
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ae != 1 {
		x = w
		goto k
	}
	if w != 0 {
		x = w
		goto k
	}
	goto L
r:
	j = 0
	if b == j {
		d = j
		goto c
	}
	if b == l0 {
		d = j
		goto c
	}
	N = l0
M:
	k = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if k != 0 {
		goto N
	}
O:
	if k == 0 {
		d = j
		goto c
	}
	O = Fn11323(m, b+88, l1)
	a = m.M
	if O == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(O)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ag&4 == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if ah == b {
		d = y
		goto c
	}
l:
	d = 0
c:
	if d != 0 {
		goto P
	}
Q:
	if c&1 != 0 {
		goto e
	}
	goto s
N:
	if b != k {
		N = k
		goto M
	}
	goto O
P:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c&16 != 0 {
		o = z
		goto b
	}
	if z&16 == 0 {
		o = z
		goto b
	}
	goto Q
t:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ai != l0 {
		goto a
	}
	goto B
u:
	S = 0
	goto A
w:
	if b != l {
		Q = l
		goto v
	}
	goto x
z:
	if n != 0 {
		R = n
		goto y
	}
	goto h
	goto h
}
func Fn11571(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, f, q, c, r, g, s, t, u, v, d, w, e, x int32
	var h, y, z, b, i, A, j, B, k, l, C, D int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+68))
	u = *(*int32)(unsafe.Add(a, uint32(g)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	d = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, t, l0+48, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if h&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(z)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	j = A - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto f
	}
	Fn9438(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 25637016 {
		goto g
	}
	Fn9438(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	D = m.G0
	m.G0 = D + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	return
f:
	Fn27978(m, b)
	a = m.M
	goto b
g:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = l
	*(*int32)(unsafe.Add(a, _consts[142])) = l
	goto h
}
func Fn11609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, e, f, h, i, j, c, d, k, l, n, o, p int32
	var b int64
	g = l1
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(e)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	f = Fn9457(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	i = Fn9485(m, l2*28)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, _consts[93]))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if k&64 == c {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = b
	n = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = n << 2
	o = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if o&1 != 0 {
		goto e
	}
b:
	return
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	goto d
e:
	Fn11520(m, 25639772, 8563, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11733(m *base.Module) {
	a := m.M
	var c int32
	var b int64
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[85])) = uint8(c)
	b = 0
	*(*int64)(unsafe.Add(a, _consts[86])) = b
	*(*int64)(unsafe.Add(a, _consts[87])) = b
	return
}
func Fn11812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, F, k, G, l, n, H, o, p, q, r, I, J, g, b, s int32
	var K, L, N, t, O, u, P, v, w, c, Q, R, x, h, d, y int32
	var i, z, S, e, A, T, B, C, D, U, V, W, X, E, Y, f int32
	var Z int32
	_, _ = J, V
	j = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != j {
		goto h
	}
	n = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto i
	}
	o = 18
	p = 9
	q = n
	r = 1
j:
	Fn9525(m, p, r, 0, o, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
i:
	J = 25637200
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	b = int32(uint32(g) >> 3)
	s = 0
	K = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if K&4 != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, _consts[146]))
	P = *(*int32)(unsafe.Add(a, _consts[147]))
	v = *(*int32)(unsafe.Add(a, uint32(u+(P|b)<<2)))
	if v == -1 {
		h = s
		goto b
	}
	w = v
l:
	c = w + u
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Q != b {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if R != 0 {
		goto d
	}
	d = c
e:
	if d == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	i = y & -4
	switch y & 3 {
	case 0:
		f = i
		goto f
	default:
	case 2:
		goto m
	}
c:
	U = *(*int32)(unsafe.Add(a, _consts[148]))
	V = Fn9569(m, l1, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = X - 8
	*(*int32)(unsafe.Add(a, uint32(E))) = g
	Fn11809(m, g, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
h:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		l = 0
		o = l
		p = j
		q = 0
		r = l
		goto j
	}
a:
	return
f:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 8
	return
b:
	d = h
	goto e
k:
	L = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(b) < uint32(L) {
		goto n
	}
o:
	d = 0
	goto e
n:
	N = *(*int32)(unsafe.Add(a, _consts[146]))
	t = N + b<<4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if O != 0 {
		h = t
		goto b
	}
	goto o
p:
	h = s
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != -1 {
		w = x
		goto l
	}
	goto p
m:
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if z == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e = S
	A = z * 24
q:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if T != 0 {
		goto r
	}
g:
	C = 24
	D = A - C
	if D != 0 {
		e = e + C
		A = D
		goto q
	}
	goto c
r:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B&3 == 0 {
		f = B
		goto f
	}
	goto g
	goto g
}
func Fn11906(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, t, f, i, j, u, d, k, a, l, n, v, w, o, c, p int32
	var x, q, e, g, r, s, y, z, A int32
	h = m.G0
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if t == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = 58
	j = Fn27947(m, f, i)
	b = m.M
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if u == i {
		goto c
	}
	d = 0
d:
	if d == 0 {
		goto a
	}
	k = d - f
	if k <= 0 {
		goto a
	}
	a = k
e:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a+(f-1)))))
	if base.B2i32(l != 32)&base.B2i32(l != 9) == 0 {
		goto f
	}
	if 32768 <= uint32(a) {
		goto g
	}
	o = h - (a+16)&-16
	m.G0 = o
	c = o
h:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a != 0 {
		goto i
	}
j:
	x = 0
	*(*uint8)(unsafe.Add(b, uint32(a+c))) = uint8(x)
	q = d + 1
	e = q
	g = q - p
k:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(r != 32)&base.B2i32(r != 9) == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	Fn9578(m, l1, c, a, e, y-g)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if uint32(a) < 32768 {
		goto a
	}
	Fn9438(m, c)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = h
	return
c:
	d = j
	goto d
f:
	n = 1
	if n < a {
		a = a - n
		goto e
	}
	goto a
g:
	v = Fn9485(m, a+1)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		c = v
		goto h
	}
b:
	return
i:
	base.MemoryCopy(m, c, p, a)
	goto j
l:
	s = 1
	e = e + s
	g = g + s
	goto k
}
func Fn11965(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, w, f, j, k, x, d, l, b, n, o, p, g, y, z, q int32
	var c, r, s, A, t, h, e, u, v, B, C, D int32
	i = m.G0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 58
	k = Fn27947(m, f, j)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x == j {
		goto c
	}
	d = 0
d:
	if d == 0 {
		goto a
	}
	l = d - f
	if l == 0 {
		goto a
	}
	b = l + 1
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b+f-2))))
	if base.B2i32(n != 32)&base.B2i32(n != 9) == 0 {
		goto f
	}
	g = b - 1
	if 32769 <= uint32(b) {
		goto g
	}
	q = i - (b+15)&-16
	m.G0 = q
	c = q
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto i
	}
j:
	s = 1
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b+c-s))) = uint8(A)
	t = d + s
	h = t - r
	e = t
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(u != 32)&base.B2i32(u != 9) == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9578(m, l1, c, g, e, B-h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if uint32(b) < 32769 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	m.G0 = i
	return
c:
	d = k
	goto d
f:
	o = 1
	p = b - o
	if p != o {
		b = p
		goto e
	}
	goto a
g:
	y = Fn9485(m, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto h
	}
b:
	return
i:
	base.MemoryCopy(m, c, r, g)
	goto j
l:
	v = 1
	h = h + v
	e = e + v
	goto k
}
func Fn12055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, s, b, t, j, d, k, c, l, n, o, h, e, f, u, p int32
	var q, r, v, w, x, y, z, A, B, g int32
	var C, D int64
	i = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l6))) = i
	if l2 != 0 {
		goto c
	}
	j = i
d:
	d = m.Gophper.User_get(m, l0, l1, l2, j, l4, l5)
	a = m.M
	if uint32(l5) < uint32(d) {
		goto e
	}
	k = d
f:
	if d < 0 {
		goto g
	}
	c = k
h:
	if c < 0 {
		goto i
	}
	o = 29
	if c == 0 {
		g = o
		goto a
	}
	h = b
	e = l4
	f = 0
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	u = Fn27955(m, e)
	a = m.M
	if 5 < uint32(f) {
		goto k
	}
	p = 1
	q = u + e + p
	if uint32(q) < uint32(c+l4) {
		h = h + 4
		e = q
		f = f + p
		goto j
	}
k:
	if uint32(f) < 6 {
		g = o
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	r = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = Fn27939(m, v, r, 10)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = Fn27939(m, y, 0, 10)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l3))) = C
	*(*int32)(unsafe.Add(a, uint32(l6))) = l3
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = B
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = D
	g = r
a:
	m.G0 = b + 32
	return g
c:
	t = Fn27955(m, l2)
	a = m.M
	j = t
	goto d
e:
	k = -68
	goto f
g:
	c = d
	goto h
i:
	l = 0
	if c != -44 {
		goto l
	}
	n = l
m:
	g = n
	goto a
l:
	n = l - c
	goto m
b:
	return 0
}
func Fn12331(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, r, g, c, e, s, t, u, l, v, w, x, y, n, o, p int32
	var a, z, q, h, A, i, B, j, k, C, D, E, d int32
	f = 0
	r = m.G0
	g = r - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == f {
		d = f
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+52)))
	if s&64 != 0 {
		d = f
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+362)))
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = *(*int32)(unsafe.Add(b, uint32(c)+16))
	v = *(*int32)(unsafe.Add(b, uint32(c)+20))
	w = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if w == 0 {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(b, uint32(e)+28))
	if y != 0 {
		goto h
	}
	n = l - u
	if t&8 != 0 {
		goto i
	}
	o = 10000000
j:
	if uint32(o) < uint32(n) {
		goto k
	}
	if 249 < uint32(v-l) {
		d = f
		goto b
	}
	i = Fn12616(m, e, 250)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if j == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n + k
	C = *(*int32)(unsafe.Add(b, uint32(j)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = k + C
d:
	if 0 <= i {
		d = i
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(e)+28))
	Fn12325(m, l0, D)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	d = i
b:
	m.G0 = g + 16
	return d
f:
	x = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if x == 0 {
		d = f
		goto b
	}
	goto g
h:
	d = -1
	goto b
i:
	o = 1000000000
	goto j
k:
	switch int32(113) {
	case 0:
		goto l
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		p = 8782231
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	case 22:
		goto x
	case 23:
		goto y
	case 24:
		goto z
	case 31:
		goto A
	case 32:
		goto B
	case 33:
		goto C
	case 35, 36:
		goto D
	case 37:
		goto E
	case 38:
		goto F
	case 42:
		goto G
	case 43:
		goto H
	case 45:
		goto I
	case 47:
		goto J
	case 48:
		goto K
	case 49:
		goto L
	case 50:
		goto M
	case 51:
		goto N
	case 53:
		goto O
	case 54:
		goto P
	case 55:
		goto Q
	case 56:
		goto R
	case 58:
		goto S
	case 59:
		goto T
	case 60:
		goto U
	case 61:
		goto V
	case 63:
		goto W
	case 66:
		goto X
	case 68:
		goto Y
	case 69:
		goto Z
	case 70:
		goto aa
	case 72:
		goto ab
	case 73:
		goto ac
	case 74:
		goto ad
	case 77:
		goto ae
	case 78:
		goto af
	case 79:
		goto ag
	case 80:
		goto ah
	case 81:
		goto ai
	case 82:
		goto aj
	case 83:
		goto ak
	case 84:
		goto al
	case 85:
		goto am
	case 87:
		goto an
	case 88:
		goto ao
	case 91:
		goto ap
	case 94:
		goto aq
	case 95:
		goto ar
	case 109:
		goto as
	case 113:
		goto at
	case 114:
		goto e
	case 115:
		goto au
	case 116:
		goto av
	case 117:
		goto aw
	default:
	}
	switch int32(-1386) {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	case 4:
		goto aB
	case 5:
		goto aC
	case 6:
		goto aD
	case 7:
		goto aE
	case 8:
		goto aF
	case 9:
		goto aG
	case 10:
		goto aH
	case 11:
		goto aI
	case 12:
		goto aJ
	case 13:
		goto aK
	case 14:
		goto aL
	case 15:
		goto e
	case 16:
		goto aM
	case 17:
		goto aN
	case 18:
		goto aO
	case 19:
		goto aP
	case 20:
		goto aQ
	case 21:
		goto aR
	case 22:
		goto aS
	case 23:
		goto aT
	case 24:
		goto aU
	case 25:
		goto aV
	case 26:
		goto aW
	case 27:
		goto aX
	case 28:
		goto aY
	case 29:
		goto aZ
	case 30:
		goto a0
	case 31:
		goto a1
	case 32:
		goto a2
	case 33:
		goto a3
	case 34:
		goto a4
	case 35:
		goto a5
	case 36:
		goto a6
	case 37:
		goto a7
	case 38:
		goto a8
	case 39:
		goto a9
	case 40:
		goto ba
	case 41:
		goto bb
	case 42:
		goto bc
	case 43:
		goto bd
	case 44:
		goto be
	case 45:
		goto bf
	case 46:
		goto bg
	case 47:
		goto bh
	case 48:
		goto bi
	case 49:
		goto bj
	case 50:
		goto bk
	case 51:
		goto bl
	case 52:
		goto bm
	case 53:
		goto bn
	case 54:
		goto bo
	case 55:
		goto bp
	case 56:
		goto bq
	case 57:
		goto br
	default:
	}
m:
	p = 8847984
p:
	a = p
a:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = 9327884
	*(*int32)(unsafe.Add(b, uint32(g))) = a
	if z != 0 {
		goto bs
	}
	q = 1
bt:
	h = 0
	Fn12326(m, l0, q, 114, 3, 9327884, h, h, h, 9312218, g)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	d = -1
	goto b
br:
	a = 8704451
	goto a
bq:
	a = 8403380
	goto a
bp:
	a = 8796871
	goto a
bo:
	a = 8796945
	goto a
bn:
	a = 8719826
	goto a
bm:
	a = 8913087
	goto a
bl:
	a = 8907313
	goto a
bk:
	a = 8484498
	goto a
bj:
	a = 8590991
	goto a
bi:
	a = 8710124
	goto a
bh:
	a = 8436728
	goto a
bg:
	a = 8591069
	goto a
bf:
	a = 8590796
	goto a
be:
	a = 8589328
	goto a
bd:
	a = 8392755
	goto a
bc:
	a = 8721439
	goto a
bb:
	a = 8437914
	goto a
ba:
	a = 8511675
	goto a
a9:
	a = 8722333
	goto a
a8:
	a = 8698073
	goto a
a7:
	a = 8843456
	goto a
a6:
	a = 8816206
	goto a
a5:
	a = 8897885
	goto a
a4:
	a = 8510638
	goto a
a3:
	a = 8659806
	goto a
a2:
	a = 8902004
	goto a
a1:
	a = 8391051
	goto a
a0:
	a = 8396211
	goto a
aZ:
	a = 8903988
	goto a
aY:
	a = 8872648
	goto a
aX:
	a = 8874390
	goto a
aW:
	a = 8838796
	goto a
aV:
	a = 8588863
	goto a
aU:
	a = 8395825
	goto a
aT:
	a = 8872672
	goto a
aS:
	a = 8698000
	goto a
aR:
	a = 8750773
	goto a
aQ:
	a = 8736022
	goto a
aP:
	a = 8533634
	goto a
aO:
	a = 8547728
	goto a
aN:
	a = 8396337
	goto a
aM:
	a = 8588482
	goto a
aL:
	a = 8711800
	goto a
aK:
	a = 8510551
	goto a
aJ:
	a = 8843851
	goto a
aI:
	a = 8510759
	goto a
aH:
	a = 8501018
	goto a
aG:
	a = 8590169
	goto a
aF:
	a = 8934476
	goto a
aE:
	a = 8543642
	goto a
aD:
	a = 8927668
	goto a
aC:
	a = 8394596
	goto a
aB:
	a = 8848283
	goto a
aA:
	a = 8582861
	goto a
az:
	a = 8838233
	goto a
ay:
	a = 8929579
	goto a
ax:
	a = 8592251
	goto a
s:
	a = 8601802
	goto a
A:
	a = 8762507
	goto a
av:
	a = 8392786
	goto a
au:
	a = 8551947
	goto a
e:
	a = 8464191
	goto a
at:
	a = 8934763
	goto a
ah:
	a = 8762168
	goto a
as:
	a = 8750872
	goto a
ar:
	a = 8669475
	goto a
am:
	a = 8720911
	goto a
al:
	a = 8935852
	goto a
o:
	a = 8464673
	goto a
n:
	a = 8391071
	goto a
ae:
	a = 9265304
	goto a
af:
	a = 8826196
	goto a
B:
	a = 9286225
	goto a
C:
	a = 9271275
	goto a
ad:
	a = 9268582
	goto a
ac:
	a = 8880471
	goto a
U:
	a = 8907543
	goto a
x:
	a = 9268599
	goto a
ai:
	a = 8817123
	goto a
R:
	a = 8907029
	goto a
Q:
	a = 8917191
	goto a
S:
	a = 8915280
	goto a
aq:
	a = 8906663
	goto a
T:
	a = 8481132
	goto a
aw:
	a = 8481272
	goto a
aj:
	a = 8906954
	goto a
ab:
	a = 9268569
	goto a
w:
	a = 8481211
	goto a
P:
	a = 8907108
	goto a
O:
	a = 8907146
	goto a
Y:
	a = 8906991
	goto a
N:
	a = 8907068
	goto a
M:
	a = 8660290
	goto a
X:
	a = 8660250
	goto a
L:
	a = 8660208
	goto a
ap:
	a = 8895295
	goto a
ak:
	a = 8917005
	goto a
K:
	a = 8660751
	goto a
J:
	a = 8806536
	goto a
W:
	a = 8826742
	goto a
I:
	a = 8825374
	goto a
ag:
	a = 9235406
	goto a
aa:
	a = 8753033
	goto a
Z:
	a = 8753184
	goto a
V:
	a = 8460261
	goto a
H:
	a = 8907211
	goto a
G:
	a = 8907181
	goto a
E:
	a = 8538880
	goto a
F:
	a = 8907287
	goto a
an:
	a = 8481169
	goto a
D:
	a = 8907258
	goto a
ao:
	a = 8626288
	goto a
z:
	a = 9268624
	goto a
y:
	a = 8825789
	goto a
v:
	a = 8745530
	goto a
u:
	a = 8745492
	goto a
t:
	a = 8464618
	goto a
l:
	a = 8590594
	goto a
r:
	a = 8783238
	goto a
q:
	a = 8782266
	goto a
bs:
	q = 5
	goto bt
c:
	return 0
}
func Fn12498(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, d, p, q, e, r, s, f, t, u, g int32
	var v, w, h, x, y, i, z, A, j, B, C int32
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto u
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto d
e:
	k = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	return
g:
	n = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[n].(func(*base.Module, int32))(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto h
i:
	p = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[p].(func(*base.Module, int32))(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto j
k:
	r = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[r].(func(*base.Module, int32))(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto l
m:
	t = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[t].(func(*base.Module, int32))(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto n
o:
	v = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[v].(func(*base.Module, int32))(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto p
q:
	x = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[x].(func(*base.Module, int32))(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto r
s:
	z = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[z].(func(*base.Module, int32))(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto t
u:
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[B].(func(*base.Module, int32))(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, u, c, d, v, e, k, w, l, n, f, x, y, h, o, z int32
	var p, q, r, s, g, A, B, i, t, b int32
	_, _ = x, A
	j = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	if l0 == j {
		b = j
		goto a
	}
	d = 1
	if l2 <= 0 {
		b = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v <= 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+36))
	switch w {
	case 0:
		goto c
	case 1:
		goto d
	default:
		b = d
	case 4:
		goto e
	}
a:
	m.G0 = c + 32
	return b
e:
	h = l1
	o = l2
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	p = z - 9
	if int32(1)<<(uint(p)%32)&8388627 != 0 {
		goto g
	}
	q = 0
h:
	if q == 0 {
		goto i
	}
	i = 1
	t = o - i
	if t != 0 {
		h = h + i
		o = t
		goto f
	}
	b = i
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	f = 0
	x = Fn12533(m, l0, l, 528, 2, n, f, f, f, 9303578, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	b = f
	goto a
c:
	b = 0
	goto a
b:
	return 0
g:
	q = base.B2i32(uint32(p) <= 23)
	goto h
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	g = 0
	A = Fn12533(m, l0, r, 504, 2, s, g, g, g, 9322668, c+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = g
	goto a
}
func Fn12636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, n, o, c, d, p, e, q, r, s, t, h, u, v, k, i int32
	var l, w, f, x, y, z, A, j, b, B int32
	g = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < g {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	if l0 != 0 {
		goto f
	}
	d = Fn27955(m, l1)
	a = m.M
	if d < 0 {
		j = g
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[151]))
	e = m.T0[p].(func(*base.Module, int32) int32)(m, d+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e == 0 {
		j = g
		goto c
	}
	if d != 0 {
		goto g
	}
h:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d+e))) = uint8(r)
	b = e
a:
	B = m.G0
	m.G0 = B + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = l0
	goto a
c:
	b = j
	goto a
i:
	if c < 0 {
		goto j
	}
	h = Fn27955(m, l0)
	a = m.M
	if c^2147483647 < h {
		goto k
	}
	k = 0
	if k < h {
		goto l
	}
	i = k
m:
	l = i + c
	w = *(*int32)(unsafe.Add(a, _consts[152]))
	f = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l+1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if f == 0 {
		goto n
	}
	if c != 0 {
		goto o
	}
p:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(A)
	j = f
	goto c
f:
	c = Fn27955(m, l1)
	a = m.M
	if c != 0 {
		goto i
	}
	b = l0
	goto a
b:
	return 0
g:
	base.MemoryCopy(m, e, l1, d)
	goto h
j:
	s = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = 0
	goto a
k:
	u = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = 0
	goto a
l:
	i = h
	goto m
n:
	y = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = 0
	goto a
o:
	base.MemoryCopy(m, f+i, l1, c)
	goto p
}
func Fn12993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, al, am, J, o, p, K, an, L, e, q, N, r, s, O, ao int32
	var P, f, Q, t, u, R, ap, S, g, v, T, w, x, U, aq, V int32
	var h, W, y, z, X, ar, Y, i, A, Z, B, C, aa, as, ab, j int32
	var ac, D, E, ad, at, ae, k, c, af, F, G, ag, au, ah, l, ai int32
	var H, I, aj, av, ak, n, d, aw, ax int32
	b = Fn13073(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto l
	}
	if b == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l4 == 0 {
		goto a
	}
	J = 8712491
	if l3 == J {
		goto n
	}
	if l3 == 0 {
		goto o
	}
	o = l3
	p = J
p:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if K != an {
		goto q
	}
	L = 1
	if K != 0 {
		o = o + L
		p = p + L
		goto p
	}
	e = 1
c:
	if e != 0 {
		goto r
	}
	Q = 8814154
	if l3 == Q {
		goto s
	}
	if l3 == 0 {
		goto t
	}
	t = l3
	u = Q
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if R != ap {
		goto v
	}
	S = 1
	if R != 0 {
		t = t + S
		u = u + S
		goto u
	}
	g = 1
d:
	if g != 0 {
		goto w
	}
	W = 8663406
	if l3 == W {
		goto x
	}
	if l3 == 0 {
		goto y
	}
	y = l3
	z = W
z:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if X != ar {
		goto A
	}
	Y = 1
	if X != 0 {
		y = y + Y
		z = z + Y
		goto z
	}
	i = 1
e:
	if i != 0 {
		goto B
	}
	ac = 8663421
	if l3 == ac {
		goto C
	}
	if l3 == 0 {
		goto D
	}
	D = l3
	E = ac
E:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ad != at {
		goto F
	}
	ae = 1
	if ad != 0 {
		D = D + ae
		E = E + ae
		goto E
	}
	k = 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k != 0 {
		goto G
	}
	ai = 9212347
	if c == ai {
		goto H
	}
	if c == 0 {
		goto I
	}
	H = c
	I = ai
J:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aj != av {
		goto K
	}
	ak = 1
	if aj != 0 {
		H = H + ak
		I = I + ak
		goto J
	}
	n = 1
g:
	if n == 0 {
		goto a
	}
	d = 5
b:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw | 2
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ax != 0 {
		goto L
	}
M:
	return 0
l:
	return 0
m:
	Fn12927(m, l0, 8786031, 9253859)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto l
	}
	return -1
n:
	e = 1
	goto c
o:
	e = 0
	goto c
q:
	e = 0
	goto c
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = 8871364
	if q == N {
		goto N
	}
	if q == 0 {
		goto O
	}
	r = q
	s = N
P:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if O != ao {
		goto Q
	}
	P = 1
	if O != 0 {
		r = r + P
		s = s + P
		goto P
	}
	f = 1
h:
	if f == 0 {
		goto a
	}
	d = 2
	goto b
N:
	f = 1
	goto h
O:
	f = 0
	goto h
Q:
	f = 0
	goto h
s:
	g = 1
	goto d
t:
	g = 0
	goto d
v:
	g = 0
	goto d
w:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = 8871364
	if v == T {
		goto R
	}
	if v == 0 {
		goto S
	}
	w = v
	x = T
T:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if U != aq {
		goto U
	}
	V = 1
	if U != 0 {
		w = w + V
		x = x + V
		goto T
	}
	h = 1
i:
	if h == 0 {
		goto a
	}
	d = 1
	goto b
R:
	h = 1
	goto i
S:
	h = 0
	goto i
U:
	h = 0
	goto i
x:
	i = 1
	goto e
y:
	i = 0
	goto e
A:
	i = 0
	goto e
B:
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = 8871364
	if A == Z {
		goto V
	}
	if A == 0 {
		goto W
	}
	B = A
	C = Z
X:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aa != as {
		goto Y
	}
	ab = 1
	if aa != 0 {
		B = B + ab
		C = C + ab
		goto X
	}
	j = 1
j:
	if j == 0 {
		goto a
	}
	d = 3
	goto b
V:
	j = 1
	goto j
W:
	j = 0
	goto j
Y:
	j = 0
	goto j
C:
	k = 1
	goto f
D:
	k = 0
	goto f
F:
	k = 0
	goto f
G:
	af = 8871364
	if c == af {
		goto Z
	}
	if c == 0 {
		goto aa
	}
	F = c
	G = af
ab:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ag != au {
		goto ac
	}
	ah = 1
	if ag != 0 {
		F = F + ah
		G = G + ah
		goto ab
	}
	l = 1
k:
	if l == 0 {
		goto a
	}
	d = 4
	goto b
Z:
	l = 1
	goto k
aa:
	l = 0
	goto k
ac:
	l = 0
	goto k
H:
	n = 1
	goto g
I:
	n = 0
	goto g
K:
	n = 0
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 17
	goto M
}
func Fn13021(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, f, g, r, s, b, h, i, j, k, l, t, u, v, w int32
	var x, y, e, z, A, n, d, B, C, D, c, E, o, F int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto f
	}
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, r, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h < 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if base.B2i32(i != -1)&base.B2i32(i <= h) != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if k&32 != 0 {
		goto g
	}
h:
	l = 3
	t = Fn12995(m, b, l, l1, l2, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != -1 {
		goto a
	}
	v = Fn12622(m, 9297755)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn12636(m, v, 9250967)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = Fn12636(m, x, 9343065)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	switch A - 1 {
	case 0:
		goto i
	case 1:
		n = 1818
		goto d
	default:
	}
j:
	if e != 0 {
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 2
	E = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if E != 0 {
		goto a
	}
	o = 111
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
a:
	F = m.G0
	m.G0 = F + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = k & -33
	goto h
d:
	d = 0
	Fn12930(m, b, 2, n, d, d, e, 8654732, d, d, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto j
i:
	n = 3069
	goto d
k:
	C = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[C].(func(*base.Module, int32))(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn13022(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, f, g, r, s, b, h, i, j, k, l, t, u, v, w int32
	var x, y, e, z, A, n, d, B, C, D, c, E, o, F int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto f
	}
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, r, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h < 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if base.B2i32(i != -1)&base.B2i32(i <= h) != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if k&32 != 0 {
		goto g
	}
h:
	l = 3
	t = Fn12995(m, b, l, l1, l2, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != -1 {
		goto a
	}
	v = Fn12622(m, 9297755)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn12636(m, v, 9250967)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = Fn12636(m, x, 9343065)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	switch A - 1 {
	case 0:
		goto i
	case 1:
		n = 1818
		goto d
	default:
	}
j:
	if e != 0 {
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 2
	E = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if E != 0 {
		goto a
	}
	o = 111
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
a:
	F = m.G0
	m.G0 = F + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = k & -33
	goto h
d:
	d = 0
	Fn12930(m, b, 2, n, d, d, e, 8654732, d, d, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto j
i:
	n = 3069
	goto d
k:
	C = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[C].(func(*base.Module, int32))(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn13023(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, f, g, q, r, b, h, i, j, k, s, t, u, v, w int32
	var x, e, y, z, l, d, A, B, C, c, D, n, E int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto f
	}
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, q, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h < 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if base.B2i32(i != -1)&base.B2i32(i <= h) != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if k&32 != 0 {
		goto g
	}
h:
	s = Fn12995(m, b, 4, l1, l2, 3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != -1 {
		goto a
	}
	u = Fn12622(m, 9297755)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = Fn12636(m, u, 9250967)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = Fn12636(m, w, 9343065)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	switch z - 1 {
	case 0:
		goto i
	case 1:
		l = 1818
		goto d
	default:
	}
j:
	if e != 0 {
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if D != 0 {
		goto a
	}
	n = 111
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
a:
	E = m.G0
	m.G0 = E + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = k & -33
	goto h
d:
	d = 0
	Fn12930(m, b, 2, l, d, d, e, 8654732, d, d, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto j
i:
	l = 3069
	goto d
k:
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[B].(func(*base.Module, int32))(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn13165(m *base.Module, l0 int32) {
	a := m.M
	var r, b, h, i, e, f, j, s, c, t, k, u, l, v, w, n int32
	var x, y, z, A, B, d, o, C, p, D, E, q, g, F, G, H int32
	var I int32
	if l0 != 0 {
		goto f
	}
g:
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch r - 1 {
	case 0, 8:
		goto h
	default:
	case 3:
		goto i
	}
c:
	H = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
d:
	F = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[F].(func(*base.Module, int32))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == 0 {
		goto c
	}
	g = q
	goto d
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		g = b
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < i {
		goto j
	}
	p = h
k:
	D = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[D].(func(*base.Module, int32))(m, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = b
	goto d
j:
	e = i
	f = 0
	j = 0
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(s+f)))
	if c == 0 {
		d = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 18 {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		d = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if u == 18 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto m
	}
n:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != 0 {
		goto o
	}
e:
	z = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	d = B
b:
	o = j + 1
	if o < d {
		e = d
		f = f + 4
		j = o
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = C
	goto k
m:
	v = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[v].(func(*base.Module, int32))(m, l)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto n
	}
a:
	return
o:
	x = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[x].(func(*base.Module, int32))(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, e, n, o, f, p, q, d int32
	var c, g, h float64
	i = m.G0
	b = i - 48
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	if l1 != 1 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k <= 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 3 {
		d = e
		goto d
	}
	Fn13195(m, l0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 3 {
		d = f
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8813760
	Fn13163(m, l0, 11, 9313814, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8503715
	Fn13163(m, l0, 12, 9313814, b+32)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8591548
	Fn13163(m, l0, 23, 9313814, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
d:
	c = *(*float64)(unsafe.Add(a, uint32(d)+16))
	if base.F64_ge(c, float64(-0.5)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(0.5)) != 0 {
		*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_copysign(float64(0), c)
		goto a
	}
g:
	g = base.F64_floor(c)
	if base.F64_ge(base.F64_sub(c, g), float64(0.5)) != 0 {
		goto h
	}
	h = g
i:
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = h
	goto a
h:
	h = base.F64_add(g, float64(1))
	goto i
}
func Fn13251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, d, r, s, b, t, u, v, w, x, h, y, e, i, z int32
	var f, j, A, k, l, B, C, n, D, E, o, F, G, p, H, I int32
	var J, g int32
	c = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	if l1 == c {
		g = c
		goto b
	}
	Fn12395(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn12204(m, l1+136)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = Fn13188(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		g = c
		goto b
	}
	Fn13249(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 0 {
		e = c
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	e = y
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p != 0 {
		goto h
	}
d:
	I = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[I].(func(*base.Module, int32))(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = e
b:
	m.G0 = d + 16
	return g
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8591548
	Fn13163(m, b, 23, 9313814, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = c
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < z {
		goto i
	}
	o = i
j:
	F = *(*int32)(unsafe.Add(a, _consts[150]))
	m.T0[F].(func(*base.Module, int32))(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
i:
	f = 0
	j = c
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(A+f)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto l
	}
	Fn13165(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
m:
	n = j + 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n < D {
		f = f + 4
		j = n
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = E
	goto j
l:
	Fn13168(m, l, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto m
h:
	Fn13164(m, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, s, t, l, c, u, n, v, w, d, x, y, z, A, B, C int32
	var D, o, b, E, F, G, H, p, I, J, K, L, h, q, e, N int32
	var O, P, Q, R, S, T, f, U, i, V, W, j, X, Y, g, Z int32
	var aa, r, ab int32
	k = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < k {
		goto e
	}
	l = 0
	c = Fn16466(m, l1, l, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		g = k
		goto b
	}
	n = 1
	v = Fn16470(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		j = n
		goto d
	}
	d = n
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+32))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = C
h:
	if o != 0 {
		j = d
		goto d
	}
	b = Fn16469(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
	i = d
j:
	V = Fn16470(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = i
		goto f
	}
	j = i
d:
	Fn14946(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn16471(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = j
k:
	ab = m.G0
	m.G0 = ab + 32
	return r
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn16468(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn16471(m, c)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		r = 0
		goto k
	}
a:
	return 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = y
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	switch F - 1 {
	case 0:
		goto l
	default:
		f = d
	case 4:
		goto m
	}
c:
	Fn16468(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = f
	goto j
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K == 5 {
		goto n
	}
	h = 0
o:
	if h == 0 {
		g = b
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if q == 0 {
		g = b
		goto b
	}
	e = Fn16988(m, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		g = b
		goto b
	}
	O = Fn16455(m, l0, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 0 <= O {
		goto p
	}
	R = Fn16457(m, l0, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = d
		goto c
	}
	Fn16987(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = b
	goto b
l:
	if l2 == 0 {
		f = d
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G == 1 {
		goto q
	}
	p = 0
r:
	I = Fn13418(m, l0, p, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I
	goto c
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = H
	goto r
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = L
	goto o
p:
	Fn16987(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = d
	goto c
}
func Fn13582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var l, w, b, x, h, n, o, f, i, p, y, j, k, q, r, c int32
	var e, s, t, z, A, g, B, C, u, v, d int32
	l = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l0 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 80
	d = -1
a:
	m.G0 = b + 16
	return d
f:
	h = 0
	if l6 != 0 {
		goto g
	}
	n = h
h:
	if n != 0 {
		d = h
		goto a
	}
	o = b + 8
	f = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if i == f {
		j = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if p == 0 {
		j = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = p
	y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	j = 1
c:
	if j == 0 {
		d = h
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == k {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r <= 0 {
		goto b
	}
	c = q
	e = r
i:
	if e == 0 {
		goto j
	}
	if uint32(e) < 6 {
		goto b
	}
	if e&-2 == 6 {
		goto b
	}
	s = 8
	t = e - s
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	g = z | A<<(uint(s)%32)
	if uint32(t) < uint32(g) {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	u = 8
	v = c + u
	if C|B<<(uint(u)%32) != l1 {
		c = v + g
		e = t - g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	d = 1
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto f
	}
	goto e
g:
	n = l2 & 4096
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 80
	d = -1
	goto a
j:
	d = 0
	goto a
}
func Fn13741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, d, t, R, u, v, e, S, T, w, f, x, U, y, z, g int32
	var V, W, X, A, h, B, Y, C, D, i, Z, aa, E, j, F, ab int32
	var G, H, k, ac, ad, I, l, J, ae, K, L, n, af, ag, o, ah int32
	var N, p, O, ai, P, Q, q, aj, ak, b, al, am, r, an, c int32
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		goto e
	}
	d = l1
	t = s
n:
	R = Fn27948(m, 8524245, t)
	a = m.M
	if R == 0 {
		goto o
	}
	u = d + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		d = u
		t = v
		goto n
	}
e:
	e = 0
p:
	if e == 0 {
		goto f
	}
	S = Fn15918(m, e, l0+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto f
	}
	b = 1154
b:
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8979225, b, 8523951)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 20, 316, r, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = r
d:
	return c
f:
	if l1 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto g
	}
	f = l1
	x = w
q:
	U = Fn27948(m, 8854400, x)
	a = m.M
	if U == 0 {
		goto r
	}
	y = f + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		f = y
		x = z
		goto q
	}
g:
	g = 0
s:
	if g == 0 {
		goto h
	}
	V = Fn15912(m, g, l0+56)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto h
	}
	b = 1160
	goto b
o:
	e = d
	goto p
a:
	return 0
h:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if X == 0 {
		goto t
	}
	if l1 == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		goto i
	}
	j = l1
	F = E
u:
	ab = Fn27948(m, 8764109, F)
	a = m.M
	if ab == 0 {
		goto v
	}
	G = j + 20
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		j = G
		F = H
		goto u
	}
i:
	k = 0
w:
	if k == 0 {
		goto j
	}
	ac = Fn15912(m, k, l0+2512)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto j
	}
	b = 1175
	goto b
r:
	g = f
	goto s
c:
	o = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ah != 3 {
		c = o
		goto d
	}
	if l1 == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N == 0 {
		goto k
	}
	p = l1
	O = N
x:
	ai = Fn27948(m, 8948217, O)
	a = m.M
	if ai == 0 {
		goto y
	}
	P = p + 20
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		p = P
		O = Q
		goto x
	}
k:
	q = 0
z:
	if q == 0 {
		c = o
		goto d
	}
	aj = Fn15907(m, q, l0+2464)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		c = o
		goto d
	}
	b = 1196
	goto b
t:
	if l1 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		goto l
	}
	h = l1
	B = A
A:
	Y = Fn27948(m, 8686062, B)
	a = m.M
	if Y == 0 {
		goto B
	}
	C = h + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		h = C
		B = D
		goto A
	}
l:
	i = 0
C:
	if i == 0 {
		goto c
	}
	Z = Fn15912(m, i, l0+996)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto c
	}
	b = 1168
	goto b
B:
	i = h
	goto C
j:
	if l1 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I == 0 {
		goto m
	}
	l = l1
	J = I
D:
	ae = Fn27948(m, 8764098, J)
	a = m.M
	if ae == 0 {
		goto E
	}
	K = l + 20
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L != 0 {
		l = K
		J = L
		goto D
	}
m:
	n = 0
F:
	if n == 0 {
		goto c
	}
	af = Fn15912(m, n, l0+2516)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	b = 1181
	goto b
v:
	k = j
	goto w
E:
	n = l
	goto F
y:
	q = p
	goto z
}
func Fn13920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, s, d, e, b, t, u, f, v, g, h, w, x, i, y, j int32
	var z, c, k, l, A, n, o, p, B, C, D, q, E int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[153])))
	if r == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto d
	}
e:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2426, 8807895)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 50, 110, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
c:
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2282)) = uint16(s)
	return 1
f:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	h = e + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + b
	if b == g {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154])))
	if j == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[153])))
	c = z
	k = j
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = Fn27941(m, h, l, b)
	a = m.M
	if A == 0 {
		goto i
	}
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2283)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2282)) = uint8(l)
	return p
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d-1 == b {
		goto f
	}
	goto e
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2431, 8807895)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 50, 110, i, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	B = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+2283)) = uint8(B)
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2446, 8807895)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	Fn13931(m, l0, 43, 110, q, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
i:
	n = 1
	o = k - n
	if o != 0 {
		c = c + n
		k = o
		goto h
	}
	goto b
	goto b
}
func Fn13962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, o, e, f, g, p, q, h, r, i, s, t, u, v, w int32
	var x, j, y, c, k, z, A, B, C, d, D, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(n+o) <= uint32(b) {
		goto b
	}
c:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8977267, 465, 8466287)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 47, 152, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	s = *(*int32)(unsafe.Add(a, uint32(i)+332))
	if s == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+324))
	if A != b {
		goto f
	}
	l = 1
g:
	return l
b:
	e = 17740
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2028))
	if uint32(f) <= uint32(e) {
		goto h
	}
	g = f
i:
	if uint32(b) <= uint32(g) {
		goto d
	}
	goto c
h:
	g = e
	goto i
a:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	u = Fn14435(m, t, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+600)) = b
		c = *(*int32)(unsafe.Add(a, uint32(l0)+940))
		*(*int32)(unsafe.Add(a, uint32(c)+324)) = b
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		*(*uint8)(unsafe.Add(a, uint32(c)+320)) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(l0)+604)) = k
		z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
		*(*uint16)(unsafe.Add(a, uint32(c)+328)) = uint16(z)
		return 1
	}
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977267, 475, 8466287)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 80, 524295, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
f:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8977267, 489, 8466287)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 47, 152, d, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = d
	goto g
}
func Fn13972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, A, n, o, h, p, e, i, c, j, d, q, k, B, r, C int32
	var s, D, t, u, v, w, x, f, b, g, y, z int32
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	if n == 65536 {
		goto c
	}
	if n != 131071 {
		goto d
	}
	h = 23326528
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
g:
	z = 191
h:
	return z
c:
	h = 23326464
	goto e
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	return 0
f:
	e = h + 12
	i = p
	c = l
	j = 1
	d = l
i:
	q = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if q == 0 {
		goto j
	}
	k = m.T0[q].(func(*base.Module) int32)(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	r = Fn13971(m, l0, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if c != 0 {
		goto k
	}
	s = j
l:
	if s == 0 {
		goto m
	}
	if r != 0 {
		f = i
		b = d
		g = 1
		goto a
	}
	t = i
n:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = u
	w = t
	x = u
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	f = w
	b = x
	g = 0
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 0 {
		e = e + 12
		i = y
		c = f
		j = g
		d = b
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b != 0 {
		z = 0
		goto h
	}
	goto g
j:
	f = 0
	b = d
	g = 1
	goto a
b:
	return 0
k:
	s = 0
	goto l
m:
	if r != 0 {
		f = c
		b = d
		g = 1
		goto a
	}
	if j == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(k)))
		v = D
		w = c
		x = d
		goto o
	}
	t = c
	goto n
}
func Fn14051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var I, d, b, e, J, p, K, q, L, r, N, s, O, t, P, u int32
	var Q, v, w, f, x, y, z, A, B, l, n, C, D, E, F, G int32
	var i, j, g, c, h, k, R, H, S, o int32
	I = m.G0
	d = I - 16
	m.G0 = d
	if l1 != 0 {
		goto f
	}
g:
	o = 1
e:
	m.G0 = d + 16
	return o
f:
	b = l0
	e = l1
h:
	switch l2 - 4097 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	}
	if e <= 0 {
		goto l
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	f = w & 255
	if 0 <= w {
		i = f
		j = 1
		goto c
	}
	if f&224 == 192 {
		goto m
	}
	if f&240 == 224 {
		goto n
	}
	if f&248 != 240 {
		goto o
	}
	if uint32(e) < 4 {
		goto p
	}
	n = -3
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if C&192 != 128 {
		g = n
		goto b
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < D {
		g = n
		goto b
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < E {
		g = n
		goto b
	}
	F = C<<12&258048 | f<<18&1835008
	if uint32(F-1114112) < 4293918720 {
		goto q
	}
	G = 63
	i = E&G | D&G<<6 | F
	j = 4
c:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = i
	g = j
b:
	c = g
a:
	if c < 0 {
		goto r
	}
	h = e - c
	k = b + c
d:
	if l3 != 0 {
		goto s
	}
t:
	if h != 0 {
		b = k
		e = h
		goto h
	}
	goto g
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = N << 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	t = O<<16 | s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	u = P<<8 | t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u | Q
	v = 4
	h = e - v
	k = b + v
	goto d
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = K << 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q | L
	r = 2
	h = e - r
	k = b + r
	goto d
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	p = 1
	h = e - p
	k = b + p
	goto d
l:
	c = 0
	goto a
m:
	if e == 1 {
		goto u
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if x&192 != 128 {
		goto v
	}
	y = f << 6 & 1984
	if uint32(y) < 128 {
		goto w
	}
	i = x&63 | y
	j = 2
	goto c
u:
	c = -1
	goto a
v:
	c = -3
	goto a
w:
	c = -4
	goto a
n:
	if uint32(e) < 3 {
		goto x
	}
	z = -3
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if A&192 != 128 {
		g = z
		goto b
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < B {
		g = z
		goto b
	}
	l = A<<6&4032 | f<<12&61440
	if uint32(l) < 2048 {
		goto y
	}
	if l&63488 != 55296 {
		goto z
	}
	c = -2
	goto a
x:
	c = -1
	goto a
y:
	c = -4
	goto a
z:
	i = l | B&63
	j = 3
	goto c
o:
	c = -2
	goto a
p:
	c = -1
	goto a
q:
	c = -4
	goto a
r:
	o = -1
	goto e
s:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, R, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto A
	}
	if H <= 0 {
		o = H
		goto e
	}
	goto t
A:
	return 0
}
func Fn14228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, g, h, q, r, s, c, i, d, e, t, u, v, w, x int32
	var j, k, y, z, f, l, n, o, A, B, C, D, E int32
	_, _, _, _, _, _ = r, t, w, y, A, D
	p = m.G0
	b = p - 80
	m.G0 = b
	if 0 < l3 {
		goto c
	}
d:
	m.G0 = b + 80
	return
c:
	g = 1
	h = l3 - g
	if l3 == g {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	r = Fn14268(m, l0, 9157946, b - -64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 1
	if h != c {
		goto e
	}
	o = c
f:
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	A = Fn14268(m, l0, 8558177, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2+h))))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = Fn14268(m, l0, 9014780, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto d
	}
a:
	return
e:
	i = l3 - 2
	d = c
	e = l2 + 1
g:
	if d == 0 {
		goto h
	}
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	w = Fn14268(m, l0, 9157946, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = d + 1
	if 16 <= j {
		goto j
	}
	f = j
k:
	l = 1
	n = i - l
	if n != 0 {
		i = n
		d = f
		e = e + l
		goto g
	}
	o = f
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	t = Fn14268(m, l0, 8558177, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
j:
	k = 0
	y = Fn14268(m, l0, 9355080, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = k
	goto k
}
func Fn14342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, d, n, e, o, p, f, q, r, s, t, u, b, c int32
	var g, h, v, i, w, x, y int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < l1 {
		goto d
	}
e:
	return l0
d:
	if 16777216 <= l1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&2 != 0 {
		goto g
	}
	if e&8 != 0 {
		goto h
	}
	t = Fn15744(m, l1, 4, 8987060, 279)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = t
i:
	if b == 0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g <= 0 {
		goto c
	}
	h = g << 2
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, b, c, h)
c:
	if c == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = v << 2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if w&8 != 0 {
		goto k
	}
	Fn15843(m, c, i, 8987060, 207)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto e
f:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8987060, 269, 8716706)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 3, 114, d, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8987060, 273, 8716706)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 3, 105, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
h:
	r = Fn15744(m, l1, 4, 8987060, 277)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = r
	goto i
j:
	return 0
k:
	Fn15848(m, c, i, 8987060, 205)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14545(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, o, e, p, q, r, s, t, u, v, w, x, y int32
	var g, h, i, z, A, B, j, d, C, D, E, F, G, H, I, J int32
	var K, f, L, N, O, P, c int32
	_, _ = D, L
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l != 0 {
		goto f
	}
g:
	e = 1
	p = Fn15612(m, l0, 9092375)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		c = e
		goto b
	}
	r = Fn15612(m, l0, 9013152)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = e
		goto b
	}
	t = Fn15612(m, l0, 9132865)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto h
	}
	v = Fn15612(m, l0, 9127648)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		c = e
		goto b
	}
	x = Fn15612(m, l0, 9132780)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if h == 0 {
		goto c
	}
	i = 8
	z = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, i, 0, b+i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z <= 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = B
b:
	m.G0 = b + 16
	return c
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = P
	goto b
f:
	n = Fn15625(m, l0, 8808676, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	goto g
a:
	return 0
h:
	c = -1
	goto b
i:
	c = 0
	goto b
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn15648(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
k:
	Fn15645(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
j:
	D = Fn14963(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn14979(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 < F {
		f = j
		goto e
	}
	H = Fn15427(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 < H {
		goto l
	}
	J = Fn15442(m, d, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		goto m
	}
	f = 5
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
m:
	L = Fn14964(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
l:
	f = 1
	goto e
}
func Fn14551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, x, h, y, z, i, j, k, l, c, b, A, n, B, d int32
	var C, o, e, D, E, p, F, G, H, q, f, I, r, J, s, g int32
	var K, t, L, N, O, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch v - 1 {
	case 0:
		i = l0
		j = 24
		k = 28
		goto b
	default:
	case 4:
		goto d
	}
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8974657, 1496, 8474047)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 46, 155, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	l = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l+k)))
	b = *(*int32)(unsafe.Add(a, uint32(l+j)))
	if b == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	n = A
f:
	if n != 0 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	u = 0
i:
	return u
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = z
	j = 40
	k = 44
	goto b
a:
	return 0
e:
	n = 0
	goto f
g:
	if b == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	d = B
k:
	if d == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = C & 983047
m:
	return base.B2i32(o == 65538)
j:
	d = 0
	goto k
l:
	o = 0
	goto m
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e <= 0 {
		goto n
	}
	G = Fn15102(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 44 {
		f = 8630098
		goto c
	}
	if uint32(e) < 17 {
		f = 8630190
		goto c
	}
	if uint32(e) < 25 {
		goto o
	}
	q = 8630240
p:
	f = q
c:
	if c == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	r = I
r:
	if c == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = J
t:
	g = Fn15078(m, r, f, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		goto u
	}
	t = 0
	L = Fn15070(m, b, g, t, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15057(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = L
	goto i
n:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8974657, 1511, 8474047)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 46, 118, p, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
o:
	q = 8630298
	goto p
q:
	r = 0
	goto r
s:
	s = 0
	goto t
u:
	return 0
}
func Fn15129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, b, p, q, h, r, e, s, t, u, v, w, i, j, f int32
	var k, l, x, y, z, A, g, B, C, D, E, d, F, G, n int32
	_ = F
	c = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l2 == c {
		goto d
	}
	e = Fn14229(m, 23329356)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	t = Fn15127(m, l0, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = c
		goto b
	}
	v = Fn14237(m, e, 115, 0, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		d = c
		goto b
	}
	if l1 != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
c:
	d = 1
b:
	F = Fn14230(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = d
f:
	m.G0 = b + 16
	return n
d:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8986818, 128, 8995452)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 59, 786690, h, h)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		n = c
		goto f
	}
a:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+12))
		B = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(l1))) = B
		C = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = C
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(j) < uint32(k) {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j - k
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + A
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	base.MemoryCopy(m, i, x, l)
	goto h
}
func Fn15191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, k, b, l, n, o, g, p, q, h, d, f, i, r, s, t int32
	var u, v, j, w, x, y, z, c int32
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	if l2 == e {
		goto c
	}
	l = Fn14249(m, l0, l3, 128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = e
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l2-1 != 0 {
		goto d
	}
	g = 9355702
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = Fn14268(m, l0, 8558181, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		c = e
		goto b
	}
	if l2 == 1 {
		goto c
	}
	h = 1
	d = 0
f:
	f = d + 1
	if f&15 == 0 {
		goto g
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+(l1+h)))))
	if d == l2-2 {
		goto i
	}
	j = 9158226
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = Fn14268(m, l0, 8558181, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < w {
		goto k
	}
	c = 0
b:
	m.G0 = b + 32
	return c
c:
	y = Fn14242(m, l0, 9355080, 1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = base.B2i32(0 < y)
		goto b
	}
a:
	return 0
d:
	g = 9158226
	goto e
g:
	i = 0
	r = Fn14245(m, l0, 9355080)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		c = i
		goto b
	}
	t = Fn14249(m, l0, l3, 128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		c = i
		goto b
	}
	goto h
i:
	j = 9355702
	goto j
k:
	if l2-h == f {
		goto c
	}
	d = f
	goto f
}
func Fn15205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, v, c, w, x, y, z, A, i, j, B, C, D, f, k, l int32
	var n, o, d, g, E, F, G, H, I, J, p, e, K, L, N, O int32
	var P, Q, q, R, S, r, s, t, T, U, h, V, u, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	_ = Y
	b = Fn15175(m, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	c = Fn14112(m, 0, l1, l2, 23381240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	if l0 != 0 {
		goto i
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j|B == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i|C == 0 {
		goto d
	}
	Fn15691(m, b+8, j, A, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
	if b == f {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = f
	g = f
k:
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	F = Fn14358(m, l, E)
	a = m.M
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	H = Fn14358(m, n, G)
	a = m.M
	if H != 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	J = Fn14358(m, o, I)
	a = m.M
	if J != 0 {
		goto c
	}
	e = g*28 + 23445328
e:
	if e == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K == 0 {
		goto m
	}
n:
	N = Fn2073(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	O = Fn15105(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P + 1
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q + 1
d:
	q = b + 8
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15693(m, q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r != 0 {
		goto o
	}
p:
	Fn15841(m, c, 8988708, 131)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj & -61441
		ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak | 4096
		return b
	}
a:
	return 0
g:
	return 0
h:
	Fn15176(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15176(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto j
l:
	e = d + 23445328
	goto e
q:
	e = 0
	goto e
c:
	p = d + 28
	if p != 392 {
		d = p
		g = g + 1
		goto k
	}
	goto q
m:
	L = Fn12803(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	goto n
o:
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if 1 < t {
		goto r
	}
	if t != 1 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	h = U
f:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(u)+8))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = Fn15697(m, q, W, X, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn14084(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	Fn14339(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn15841(m, ag, 8988708, 127)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto p
r:
	h = -1
	goto f
s:
	h = 0
	goto f
}
func Fn15456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, B, b, o, i, c, d, C, j, D, E, F, p, G, q, H int32
	var r, I, s, J, t, u, v, e, f, w, x, y, g, k, l, K int32
	var z, L, n int32
	var N, O, A, P, Q int64
	_ = L
	h = 0
	B = m.G0
	b = B - 320
	m.G0 = b
	o = b + 144
	i = 100
	base.MemoryFill(m, o, h, i)
	base.MemoryFill(m, b+32, h, i)
	c = b + 256
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8445176
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 100
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8445159
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = C
	N = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = O
	j = b + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(j))) = A
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = D
	P = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	E = Fn15470(m, l0, l1, b+256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == 0 {
		n = h
		goto a
	}
	p = b + 276
	if p == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = base.B2i32(G != -1)
e:
	if q != 0 {
		goto f
	}
	r = b + 256
	if r == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+16))
	s = base.B2i32(I != -1)
h:
	if s == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+272))
	t = b + 144
	u = 1
	v = J
j:
	if uint32(v) < 2 {
		goto k
	}
	e = t
l:
	if 2 <= uint32(l3) {
		goto m
	}
	if l3 == 0 {
		z = e
		goto n
	}
	k = l2
	l = e
b:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(K)
	z = l
n:
	L = Fn27955(m, z)
	a = m.M
	n = u
a:
	m.G0 = b + 320
	return n
c:
	return 0
d:
	q = 0
	goto e
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+292))
	t = b + 32
	u = 2
	v = H
	goto j
g:
	s = 0
	goto h
i:
	n = -2
	goto a
k:
	e = 9100117
	goto l
m:
	f = 0
o:
	w = l2 + f
	x = e + f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if y == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(y)
	g = f + 1
	if l3-1 != g {
		f = g
		goto o
	}
	k = l2 + g
	l = e + g
	goto b
p:
	k = w
	l = x
	goto b
}
func Fn15640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, q, i, r, j, e, s, t, u, k, v, b, f, c, d int32
	var w, x, y, z, A, B, C, l, D, E, F, n, g, G, h int32
	if l0 != 0 {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8979688, 314, 8994456)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 150, i, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return -2
h:
	if l1 == 0 {
		h = -1
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 0 {
		b = j
		f = 0
		goto c
	}
	e = Fn15594(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if e != 0 {
		b = e
		f = e
		goto c
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8979688, 325, 8994456)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, 524294, k, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return -1
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o&8 != 0 {
		goto h
	}
	goto g
a:
	return 0
b:
	return h
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn15466(m, c, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	x = Fn15472(m, c, d, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	if b == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	z = Fn15590(m, b, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
e:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8986732, 65, 8405957)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 786691, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	Fn15467(m, c, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
j:
	if n != 0 {
		goto k
	}
	g = 0
	if f == g {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	Fn15598(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = g
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	Fn15447(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = d
	goto j
k:
	return 1
}
func Fn15682(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, q, aK, r, aL, T, U, aM, V, c, s, aN, t, aO, W, X int32
	var aP, Y, d, u, aQ, v, aR, Z, aa, aS, ab, e, w, aT, x, aU int32
	var ac, ad, aV, ae, f, y, aW, z, aX, af, ag, aY, ah, g, A, aZ int32
	var B, a0, ai, aj, a1, ak, h, C, a2, D, a3, al, am, a4, an, i int32
	var E, a5, F, a6, ao, ap, a7, aq, j, G, a8, H, a9, ar, as, ba int32
	var at, k, I, bb, J, bc, au, av, bd, aw, l, K, be, L, bf, ax int32
	var ay, bg, az, n, N, bh, O, bi, aA, aB, bj, aC, o, P, bk, Q int32
	var bl, aD, aE, bm, aF, p, R, bn, S, bo, aG, aH, bp, aI, aJ int32
	b = 9162314
	q = l0
a:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	r = Fn15801(m, aK)
	a = m.M
	aL = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	T = Fn15801(m, aL)
	a = m.M
	if r != T {
		V = T
		goto b
	}
	U = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aM != 0 {
		b = b + U
		q = q + U
		goto a
	}
	V = r
b:
	if r-V == 0 {
		goto c
	}
	c = 9190864
	s = l0
d:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	t = Fn15801(m, aN)
	a = m.M
	aO = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	W = Fn15801(m, aO)
	a = m.M
	if t != W {
		Y = W
		goto e
	}
	X = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aP != 0 {
		c = c + X
		s = s + X
		goto d
	}
	Y = t
e:
	if t-Y == 0 {
		goto f
	}
	d = 9166641
	u = l0
g:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	v = Fn15801(m, aQ)
	a = m.M
	aR = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	Z = Fn15801(m, aR)
	a = m.M
	if v != Z {
		ab = Z
		goto h
	}
	aa = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aS != 0 {
		d = d + aa
		u = u + aa
		goto g
	}
	ab = v
h:
	if v-ab == 0 {
		goto i
	}
	e = 9181039
	w = l0
j:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	x = Fn15801(m, aT)
	a = m.M
	aU = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	ac = Fn15801(m, aU)
	a = m.M
	if x != ac {
		ae = ac
		goto k
	}
	ad = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aV != 0 {
		e = e + ad
		w = w + ad
		goto j
	}
	ae = x
k:
	if x-ae == 0 {
		goto l
	}
	f = 9190640
	y = l0
m:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	z = Fn15801(m, aW)
	a = m.M
	aX = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	af = Fn15801(m, aX)
	a = m.M
	if z != af {
		ah = af
		goto n
	}
	ag = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aY != 0 {
		f = f + ag
		y = y + ag
		goto m
	}
	ah = z
n:
	if z-ah == 0 {
		goto o
	}
	g = 9172288
	A = l0
p:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	B = Fn15801(m, aZ)
	a = m.M
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	ai = Fn15801(m, a0)
	a = m.M
	if B != ai {
		ak = ai
		goto q
	}
	aj = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a1 != 0 {
		g = g + aj
		A = A + aj
		goto p
	}
	ak = B
q:
	if B-ak == 0 {
		goto r
	}
	h = 9162324
	C = l0
s:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	D = Fn15801(m, a2)
	a = m.M
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	al = Fn15801(m, a3)
	a = m.M
	if D != al {
		an = al
		goto t
	}
	am = 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if a4 != 0 {
		h = h + am
		C = C + am
		goto s
	}
	an = D
t:
	if D-an == 0 {
		goto u
	}
	i = 9190874
	E = l0
v:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	F = Fn15801(m, a5)
	a = m.M
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ao = Fn15801(m, a6)
	a = m.M
	if F != ao {
		aq = ao
		goto w
	}
	ap = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a7 != 0 {
		i = i + ap
		E = E + ap
		goto v
	}
	aq = F
w:
	if F-aq == 0 {
		goto x
	}
	j = 9166651
	G = l0
y:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	H = Fn15801(m, a8)
	a = m.M
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ar = Fn15801(m, a9)
	a = m.M
	if H != ar {
		at = ar
		goto z
	}
	as = 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ba != 0 {
		j = j + as
		G = G + as
		goto y
	}
	at = H
z:
	if H-at == 0 {
		goto A
	}
	k = 9181049
	I = l0
B:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	J = Fn15801(m, bb)
	a = m.M
	bc = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	au = Fn15801(m, bc)
	a = m.M
	if J != au {
		aw = au
		goto C
	}
	av = 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bd != 0 {
		k = k + av
		I = I + av
		goto B
	}
	aw = J
C:
	if J-aw == 0 {
		goto D
	}
	l = 9190650
	K = l0
E:
	be = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	L = Fn15801(m, be)
	a = m.M
	bf = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	ax = Fn15801(m, bf)
	a = m.M
	if L != ax {
		az = ax
		goto F
	}
	ay = 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bg != 0 {
		l = l + ay
		K = K + ay
		goto E
	}
	az = L
F:
	if L-az == 0 {
		goto G
	}
	n = 9207578
	N = l0
H:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	O = Fn15801(m, bh)
	a = m.M
	bi = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aA = Fn15801(m, bi)
	a = m.M
	if O != aA {
		aC = aA
		goto I
	}
	aB = 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bj != 0 {
		n = n + aB
		N = N + aB
		goto H
	}
	aC = O
I:
	if O-aC == 0 {
		goto J
	}
	o = 9181356
	P = l0
K:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	Q = Fn15801(m, bk)
	a = m.M
	bl = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aD = Fn15801(m, bl)
	a = m.M
	if Q != aD {
		aF = aD
		goto L
	}
	aE = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bm != 0 {
		o = o + aE
		P = P + aE
		goto K
	}
	aF = Q
L:
	if Q-aF == 0 {
		goto M
	}
	p = 9167592
	R = l0
N:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	S = Fn15801(m, bn)
	a = m.M
	bo = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aG = Fn15801(m, bo)
	a = m.M
	if S != aG {
		aI = aG
		goto O
	}
	aH = 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bp != 0 {
		p = p + aH
		R = R + aH
		goto N
	}
	aI = S
O:
	if S-aI != 0 {
		goto P
	}
	aJ = 23445692
Q:
	return aJ
c:
	return 23445328
f:
	return 23445356
i:
	return 23445384
l:
	return 23445412
o:
	return 23445440
r:
	return 23445468
u:
	return 23445496
x:
	return 23445524
A:
	return 23445552
D:
	return 23445580
G:
	return 23445608
J:
	return 23445636
M:
	return 23445664
P:
	aJ = 0
	goto Q
}
func Fn15728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var e, o, b, f, g, d, c, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, h, C, i, D, E, F, G, j, H, I, k, J int32
	var K, l, L, N, O, P, n int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	f = Fn27955(m, l5)
	a = m.M
	g = Fn27955(m, l8)
	a = m.M
	d = f + (l7 + l10) + g + 7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn15838(m, d, 8981337, 316)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	q = Fn15874(m, b, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = Fn15884(m, b, 23445777, 7)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = Fn15884(m, b, l5, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	w = Fn15884(m, b, l6, l7)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = Fn15884(m, b, l8, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = Fn15884(m, b, l9, l10)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	h = b + 28
	if h == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	i = 1
e:
	if i == 0 {
		goto b
	}
	D = Fn15880(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto f
	}
b:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8981337, 329, 8493037)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 106, j, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = e
g:
	Fn15888(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15844(m, c, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15841(m, c, 8981337, 338)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = l
h:
	m.G0 = b + 32
	return n
a:
	return 0
c:
	n = e
	goto h
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = 0
	J = Fn15727(m, l0, l1, l2, 1, l3, l4, c, I, k, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = J
	goto g
d:
	i = 0
	goto e
}
func Fn15825(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _, _, _, _ = d, h, j, o, q
	Fn15501(m, 23469572)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn15501(m, 23469684)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn16056(m, 9174776, 32769, 9175069)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15501(m, 23469796)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15501(m, 23438188)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn16056(m, 9200980, 32769, 9201853)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn16056(m, 9195543, 32769, 9201811)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15501(m, 23469908)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15501(m, 23470020)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn16056(m, 8884895, 32769, 9207614)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn16056(m, 9207561, 32769, 9207614)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15501(m, 23438300)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15501(m, 23438412)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15501(m, 23438748)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15501(m, 23438860)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15501(m, 23438524)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15501(m, 23438636)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15501(m, 23470132)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15501(m, 23545880)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15501(m, 23470244)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15501(m, 23470356)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15501(m, 23438972)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15501(m, 23439084)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15501(m, 23439196)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15501(m, 23439308)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15501(m, 23439420)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15501(m, 23439532)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = 1
		*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(I)
		return
	}
a:
	return
}
func Fn15913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, n, e, o, p, q, r, s, b, f, d, g, t, h, i int32
	var u, v, j, w, x, y, k, z int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch p - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8977195, 244, 8456851)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 15, 124, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
c:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8977195, 237, 8456851)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 15, 786690, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(b) < uint32(l2) {
		goto f
	}
	if l2 == b {
		goto b
	}
	d = l2 + c
	g = b - l2
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t == 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8977195, 156, 8607935)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 15, 126, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = Fn15917(m, l1, l2, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
f:
	f = l2 - b
	if f != 0 {
		goto i
	}
j:
	if b != 0 {
		goto k
	}
l:
	return 1
i:
	base.MemoryFill(m, l1+b, int32(0), f)
	goto j
k:
	base.MemoryCopy(m, l1, c, b)
	goto l
b:
	if l2 != 0 {
		goto m
	}
n:
	return 1
h:
	h = 1
	i = g - h
	if i != 0 {
		d = d + h
		g = i
		goto g
	}
	goto b
m:
	base.MemoryCopy(m, l1, c, l2)
	goto n
}
func Fn16087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, c, l, r, h, s, t, u, v, w, x, y, n, z, i, o int32
	var d, A, j, e, B, C, D, f, g, k, E, p, F, b int32
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	l = Fn16079(m, c+4, 23537504, 68, 12, 10213)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l != 0 {
		k = l
		goto d
	}
	h = 0
	s = Fn16044(m, 25699284, 10214)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		b = h
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[159]))
	if u == 0 {
		b = h
		goto b
	}
	if l3 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[160]))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 1 {
		goto e
	}
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8983894, 82, 8536763)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 8, 786703, n, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = h
b:
	m.G0 = c + 16
	return b
g:
	b = 0
	goto b
d:
	if l1 != 0 {
		goto h
	}
i:
	p = 1
	if l2 == 0 {
		b = p
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	b = p
	goto b
a:
	return 0
e:
	i = 0
	o = *(*int32)(unsafe.Add(a, _consts[161]))
	if o == i {
		g = i
		goto f
	}
	d = Fn16455(m, o, c+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d < 0 {
		g = i
		goto f
	}
	j = *(*int32)(unsafe.Add(a, _consts[161]))
	e = 0
	if j == e {
		f = e
		goto c
	}
	if d < 0 {
		f = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B <= d {
		f = e
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C+d<<2)))
	f = D
c:
	g = f
f:
	if l3 == 0 {
	}
	if g != 0 {
		k = g
		goto d
	}
	b = 0
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto i
}
func Fn16324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, b, h, l, i, n, o, d, p, e, q, r, s, f, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, j, G, H, I int32
	var J, K, c int32
	g = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if l&61440 != 4096 {
		d = 5
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if i == 0 {
		d = -1
		goto c
	}
	n = Fn14092(m, i, 23544564, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	d = 16
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = Fn16349(m, p, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e <= 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = Fn16067(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = Fn14104(m, l0, y, d, A, B, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8982197, 164, 8854566)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 4, 524301, j, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14084(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15843(m, J, e, 8982197, 166)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 16
	return c
d:
	c = 0
	goto b
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8982197, 157, 8854566)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 4, 524301, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14084(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = f
	goto b
f:
	c = 1
	goto b
}
func Fn16633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, O, s, k, f, g, P, Q, R, c, S, t, u, T, U int32
	var l, n, V, v, e, h, W, X, Y, d, Z, w, x, aa, ab, o int32
	var p, ac, y, q, ad, z, A, B, C, ae, D, r, af, E, F, G int32
	var H, I, J, ag, K, L, ah, N, b int32
	i = 0
	j = 1
	if l1 == i {
		b = j
		goto a
	}
	if l0 == l1 {
		b = j
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = O
h:
	if s <= 0 {
		b = j
		goto a
	}
	k = i
	f = i
i:
	g = 0
	if l1 == g {
		c = g
		goto c
	}
	if f < 0 {
		c = g
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P <= f {
		c = g
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+f<<2)))
	c = R
c:
	if c == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	switch S {
	case 0:
		goto j
	case 1:
		goto k
	default:
		b = 0
	}
a:
	return b
b:
	b = 0
	goto a
g:
	s = -1
	goto h
e:
	if l0 == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = V
m:
	if v <= k {
		goto b
	}
	e = k
n:
	h = 0
	if l0 == h {
		d = h
		goto d
	}
	if e < 0 {
		d = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W <= e {
		d = h
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X+e<<2)))
	d = Y
d:
	if d == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	switch Z {
	case 0:
		goto o
	case 1:
		goto p
	default:
		b = 0
		goto a
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(u)+4))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	l = U
	n = T
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = t
	n = t
	goto e
l:
	v = -1
	goto m
f:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+4))
	y = 256
	q = ac & y
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if q != ad&y {
		goto q
	}
	A = Fn14088(m, o, n)
	a = m.M
	if q != 0 {
		goto r
	}
	B = A
s:
	C = B
t:
	if 0 <= C {
		goto u
	}
	L = e + 1
	if l0 == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = ah
w:
	if L < N {
		e = L
		goto n
	}
	goto b
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	o = aa
	p = ab
	goto f
o:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = w
	p = w
	goto f
q:
	if q != 0 {
		goto x
	}
	z = 1
y:
	C = z
	goto t
x:
	z = -1
	goto y
r:
	B = 0 - A
	goto s
u:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	D = 256
	r = ae & D
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if r != af&D {
		goto z
	}
	F = Fn14088(m, p, l)
	a = m.M
	if r != 0 {
		goto A
	}
	G = F
B:
	H = G
C:
	if 0 < H {
		b = 0
		goto a
	}
	I = 1
	J = f + I
	if l1 == 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = ag
E:
	if K <= J {
		b = I
		goto a
	}
	k = e
	f = J
	goto i
z:
	if r != 0 {
		goto F
	}
	E = 1
G:
	H = E
	goto C
F:
	E = -1
	goto G
A:
	G = 0 - F
	goto B
D:
	K = -1
	goto E
v:
	N = -1
	goto w
}
func Fn16887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, D, o, p, d, q, k, f, E, F, G, g, r, H, s int32
	var t, I, u, l, J, v, w, e, x, n, h, K, L, N, i, y int32
	var O, z, A, P, B, C, Q, R, S, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if c == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto f
	}
	if j == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	o = D
i:
	if o <= 0 {
		goto f
	}
	p = 0
	d = p
j:
	q = 2
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = 0
	if k == f {
		g = f
		goto b
	}
	if d < 0 {
		g = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if E <= d {
		g = f
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F+d<<2)))
	g = G
b:
	r = Fn16077(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if r == l0 {
		b = q
		goto a
	}
	if base.B2i32(l2&16 == p)|base.B2i32(r != 910) == 0 {
		b = q
		goto a
	}
	s = d + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	u = I
l:
	if s < u {
		d = s
		goto j
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		goto e
	}
	if l == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	v = J
n:
	if v <= 0 {
		goto o
	}
	w = 0
	e = w
p:
	x = 1
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 0
	if n == h {
		i = h
		goto d
	}
	if e < 0 {
		i = h
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if K <= e {
		i = h
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L+e<<2)))
	i = N
d:
	y = Fn16077(m, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if y == l0 {
		b = x
		goto a
	}
	if base.B2i32(l2&16 == w)|base.B2i32(y != 910) == 0 {
		b = x
		goto a
	}
	z = e + 1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	B = P
r:
	if z < B {
		e = z
		goto p
	}
	return 2
a:
	return b
e:
	C = 3
	if l2&8 == 0 {
		b = C
		goto a
	}
	Q = Fn16720(m, l1, -1, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 1 {
		b = C
		goto a
	}
	if l2&4 == 0 {
		goto s
	}
g:
	b = 3
	goto a
h:
	o = -1
	goto i
c:
	return 0
k:
	u = -1
	goto l
m:
	v = -1
	goto n
o:
	return 2
q:
	B = -1
	goto r
s:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+133)))
	if S&32 != 0 {
		b = 1
		goto a
	}
	goto g
	goto g
}
func Fn16954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, z, c, q, h, A, B, C, i, D, r, s, j, E, F int32
	var G, k, H, l, I, J, K, n, L, d, e, o, N, O, P, Q int32
	var R, v, S, T, w, U, t, f, p, V, W, X, g, Y, x, y int32
	u = 0
	if l0 != 0 {
		goto h
	}
i:
	return 0
j:
	if d == 0 {
		goto g
	}
	w = c + 1
	if b == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	t = U
l:
	if t <= w {
		goto g
	}
	f = w
m:
	p = 0
	if b == p {
		g = p
		goto c
	}
	if f < 0 {
		g = p
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if V <= f {
		g = p
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W+f<<2)))
	g = X
c:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y + x
	y = f + x
	if t != y {
		f = y
		goto m
	}
g:
	return 1
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	c = z
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	if l2 == -1 {
		goto p
	}
	r = base.B2i32(l2 == 0)
	if c <= c {
		goto q
	}
	l = 0
	if b == l {
		n = l
		goto d
	}
	if c < 0 {
		n = l
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= c {
		n = l
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J+c<<2)))
	n = K
d:
	L = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d = r
	e = L
b:
	o = Fn14168(m, 23564780, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o != 0 {
		goto r
	}
s:
	Fn16983(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto i
n:
	c = -1
	goto o
p:
	if c == 0 {
		d = 1
		e = u
		goto b
	}
	q = c - 1
	h = 0
	if b == h {
		i = h
		goto e
	}
	if q < 0 {
		i = h
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= q {
		i = h
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+q<<2)))
	i = C
e:
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d = 0
	e = D
	goto b
q:
	if c == 0 {
		d = r
		e = u
		goto b
	}
	s = c - 1
	j = 0
	if b == j {
		k = j
		goto f
	}
	if s < 0 {
		k = j
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E <= s {
		k = j
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F+s<<2)))
	k = G
f:
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = r
	e = H + 1
	goto b
a:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	O = Fn16452(m, b, o, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8985054, 233, 8394998)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 11, 524303, v, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto s
k:
	t = -1
	goto l
}
func Fn17508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var a2, d, a3, i, v, w, z, j, g, b, A, B, k, C, D, E int32
	var F, G, l, H, I, n, J, K, L, N, O, P, Q, R, e, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, a4, a5, al, o, am, an, x, y, ao, p, h, c, ap, aq int32
	var q, ar, as, at, au, av, r, aw, ax, s, ay, az, aA, aB, aC, aD int32
	var aE, aF, f, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, a6, aZ, a7, t, a0, a1, u int32
	var a8, a9, ba, bb int64
	a2 = m.G0
	d = a2 - 16
	m.G0 = d
	a3 = *(*int32)(unsafe.Add(a, uint32(l7)))
	i = a3 & 7
	if l8 != 0 {
		if l2 == 0 {
			u = i
		} else {
			v = l0
			w = l1
			z = l2
			j = i
			for {
				if j == 0 {
					a8 = *(*int64)(unsafe.Add(a, uint32(l6)))
					*(*int64)(unsafe.Add(a, uint32(d)+8)) = a8
					g = 8
					b = d + g
					A = *(*int32)(unsafe.Add(a, uint32(b)))
					B = *(*int32)(unsafe.Add(a, uint32(b)+4))
					k = 4
					C = 252645135
					D = (A ^ int32(uint32(B)>>(uint(k)%32))) & C
					E = D<<(uint(k)%32) ^ B
					F = 65535
					G = A ^ D
					l = 16
					H = E&F ^ int32(uint32(G)>>(uint(l)%32))
					I = H ^ E
					n = 2
					J = H<<(uint(l)%32) ^ G
					K = 858993459
					L = (int32(uint32(I)>>(uint(n)%32)) ^ J) & K
					N = L ^ J
					O = L<<(uint(n)%32) ^ I
					P = 16711935
					Q = (int32(uint32(N)>>(uint(g)%32)) ^ O) & P
					R = Q ^ O
					e = 1
					S = Q<<(uint(g)%32) ^ N
					T = 1431655765
					U = (int32(uint32(R)>>(uint(e)%32)) ^ S) & T
					*(*int32)(unsafe.Add(a, uint32(b))) = U ^ S
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = U<<(uint(e)%32) ^ R
					Fn17502(m, b, l3, e)
					a = m.M
					Fn17502(m, b, l4, 0)
					a = m.M
					Fn17502(m, b, l5, e)
					a = m.M
					V = *(*int32)(unsafe.Add(a, uint32(b)))
					W = *(*int32)(unsafe.Add(a, uint32(b)+4))
					X = (V ^ int32(uint32(W)>>(uint(e)%32))) & T
					Y = X ^ V
					Z = X<<(uint(e)%32) ^ W
					aa = (int32(uint32(Y)>>(uint(g)%32)) ^ Z) & P
					ab = aa ^ Z
					ac = aa<<(uint(g)%32) ^ Y
					ad = (int32(uint32(ab)>>(uint(n)%32)) ^ ac) & K
					ae = ad<<(uint(n)%32) ^ ab
					af = ac ^ ad
					ag = ae&F ^ int32(uint32(af)>>(uint(l)%32))
					ah = ag ^ ae
					ai = ag<<(uint(l)%32) ^ af
					aj = (int32(uint32(ah)>>(uint(k)%32)) ^ ai) & C
					*(*int32)(unsafe.Add(a, uint32(b))) = aj ^ ai
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj<<(uint(k)%32) ^ ah
					a9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
					*(*int64)(unsafe.Add(a, uint32(l6))) = a9
				} else {
				}
				ak = l6 + j
				a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
				a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
				al = a4 ^ a5
				*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(al)
				*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(al)
				o = 1
				am = (j + o) & 7
				an = z - o
				if an != 0 {
					v = v + o
					w = w + o
					z = an
					j = am
					continue
				}
				break
				break
			}
			u = am
		}
	} else {
		if l2 == 0 {
			u = i
		} else {
			x = l0
			y = l1
			ao = l2
			p = i
			for {
				if p == 0 {
					ba = *(*int64)(unsafe.Add(a, uint32(l6)))
					*(*int64)(unsafe.Add(a, uint32(d)+8)) = ba
					h = 8
					c = d + h
					ap = *(*int32)(unsafe.Add(a, uint32(c)))
					aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
					q = 4
					ar = 252645135
					as = (ap ^ int32(uint32(aq)>>(uint(q)%32))) & ar
					at = as<<(uint(q)%32) ^ aq
					au = 65535
					av = ap ^ as
					r = 16
					aw = at&au ^ int32(uint32(av)>>(uint(r)%32))
					ax = aw ^ at
					s = 2
					ay = aw<<(uint(r)%32) ^ av
					az = 858993459
					aA = (int32(uint32(ax)>>(uint(s)%32)) ^ ay) & az
					aB = aA ^ ay
					aC = aA<<(uint(s)%32) ^ ax
					aD = 16711935
					aE = (int32(uint32(aB)>>(uint(h)%32)) ^ aC) & aD
					aF = aE ^ aC
					f = 1
					aG = aE<<(uint(h)%32) ^ aB
					aH = 1431655765
					aI = (int32(uint32(aF)>>(uint(f)%32)) ^ aG) & aH
					*(*int32)(unsafe.Add(a, uint32(c))) = aI ^ aG
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI<<(uint(f)%32) ^ aF
					Fn17502(m, c, l3, f)
					a = m.M
					Fn17502(m, c, l4, 0)
					a = m.M
					Fn17502(m, c, l5, f)
					a = m.M
					aJ = *(*int32)(unsafe.Add(a, uint32(c)))
					aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
					aL = (aJ ^ int32(uint32(aK)>>(uint(f)%32))) & aH
					aM = aL ^ aJ
					aN = aL<<(uint(f)%32) ^ aK
					aO = (int32(uint32(aM)>>(uint(h)%32)) ^ aN) & aD
					aP = aO ^ aN
					aQ = aO<<(uint(h)%32) ^ aM
					aR = (int32(uint32(aP)>>(uint(s)%32)) ^ aQ) & az
					aS = aR<<(uint(s)%32) ^ aP
					aT = aQ ^ aR
					aU = aS&au ^ int32(uint32(aT)>>(uint(r)%32))
					aV = aU ^ aS
					aW = aU<<(uint(r)%32) ^ aT
					aX = (int32(uint32(aV)>>(uint(q)%32)) ^ aW) & ar
					*(*int32)(unsafe.Add(a, uint32(c))) = aX ^ aW
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX<<(uint(q)%32) ^ aV
					bb = *(*int64)(unsafe.Add(a, uint32(d)+8))
					*(*int64)(unsafe.Add(a, uint32(l6))) = bb
				} else {
				}
				aY = l6 + p
				a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
				aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
				*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(aZ)
				a7 = aZ ^ a6
				*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(a7)
				t = 1
				a0 = (p + t) & 7
				a1 = ao - t
				if a1 != 0 {
					x = x + t
					y = y + t
					ao = a1
					p = a0
					continue
				}
				break
				break
			}
			u = a0
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = u
	m.G0 = d + 16
	return
}
func Fn18115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, e, f, h, b, q, r, s, i, t, u, j, v, w, c int32
	var x, y, z, k, A, l, B, C, D, n, E, F, g, d, G int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto e
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == e {
		g = e
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if h == 0 {
		goto d
	}
	b = Fn16067(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		g = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if r&1 == 0 {
		goto d
	}
	if b == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = s
g:
	if i == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 6
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
i:
	g = 1
c:
	d = g
b:
	G = m.G0
	m.G0 = G + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = Fn14083(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	l = Fn14733(m, l0, c+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l <= 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	goto i
a:
	return 0
f:
	i = 0
	goto g
h:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8972491, 713, 8531330)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 209, j, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14046(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	goto b
j:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8972491, 672, 8530634)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 524301, k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	goto b
k:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8972491, 678, 8530634)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 524301, n, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14084(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn18699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, o, b, p, i, c, q, r, s, t, u, v, w, x, y, d int32
	var z, j, k, A, e, B, C, D, E, F, l, G, H, f, g, I int32
	var J, n int32
	h = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if p != 0 {
		goto c
	}
	i = 9159098
d:
	c = Fn15723(m, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(l3) < uint32(r) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn15730(m, 9100185, w, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	k = 8
	A = j<<(uint(k)%32) | int32(uint32(j)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(A)
	e = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = Fn15728(m, d, b+16, B, e, e, 23684716, b+14, 2, 8719810, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		f = d
		g = e
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = 0
	G = Fn15729(m, d, l1, E, b+16, F, 23684716, b+14, 2, 8719788, l, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = d
	g = base.B2i32(G != 0)
b:
	Fn15844(m, b+16, 64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15431(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = g
g:
	m.G0 = b + 80
	return n
c:
	i = 9162276
	goto d
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8980018, 342, 8787658)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn14961(m, 57, 230, 8427590, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	g = h
	goto b
f:
	n = h
	goto g
}
func Fn18974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var j, t, b, h, k, u, v, l, n, d, o, p, q, w, g, x int32
	var y, z, e, f, r, A, s, B, C, D, i, E int32
	var c, F, G int64
	j = 0
	t = m.G0
	b = t - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	k = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if k == l4 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = l7
	n = (1 - k) * l6
	d = v
	o = h
	p = l3 + 20
d:
	q = 0
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	g = Fn15643(m, l0, w, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		i = q
		goto b
	}
	y = Fn15639(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= 0 {
		i = q
		goto b
	}
	e = b + 32
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l5 + n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	if d != 0 {
		goto e
	}
f:
	C = Fn15640(m, g, p, 5, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = base.B2i32(0 < C)
b:
	Fn15645(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.G0 = b + 96
	return i
c:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	l = l6
	n = l4 * l7
	d = j
	o = u
	p = l3 + 16
	goto d
a:
	return 0
e:
	f = b + 12
	r = 0
	if d == r {
		s = r
		goto g
	}
	A = Fn27955(m, d)
	a = m.M
	s = A
g:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8624315
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = G
	goto f
}
func Fn19049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, p, i, k, j, f, d, e, q, r, s, l, t, u, v, b int32
	var c, n, o, w, x, y, z, A, g int32
	h = 0
	p = m.G0
	i = p - 16
	m.G0 = i
	if l0 == h {
		g = h
		goto b
	}
	if l1 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto c
	}
	j = l1
	f = k
	d = h
	e = h
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch q - 98 {
	case 0:
		goto h
	default:
		b = d
		c = e
	case 17:
		goto i
	}
d:
	n = j + 20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		j = n
		f = o
		d = b
		e = c
		goto g
	}
	if b == 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
	x = Fn15914(m, b, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	g = 0
b:
	m.G0 = i + 16
	return g
c:
	g = 1
	goto b
f:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8964912, l, 8610451)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	Fn14961(m, 57, 252, 8908320, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	goto b
i:
	s = Fn27948(m, 8774342, f+1)
	a = m.M
	if s != 0 {
		b = d
		c = e
		goto d
	}
	if d == 0 {
		b = j
		c = e
		goto d
	}
	l = 57
	goto f
h:
	r = Fn27948(m, 8773001, f+1)
	a = m.M
	if r != 0 {
		b = d
		c = e
		goto d
	}
	if e == 0 {
		b = d
		c = j
		goto d
	}
	l = 46
	goto f
a:
	return 0
e:
	if c == 0 {
		goto c
	}
	z = Fn15914(m, c, 128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	g = 0
	goto b
}
func Fn19059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, p, i, k, j, f, d, e, q, r, s, l, t, u, v, b int32
	var c, n, o, w, x, y, z, A, g int32
	h = 0
	p = m.G0
	i = p - 16
	m.G0 = i
	if l0 == h {
		g = h
		goto b
	}
	if l1 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto c
	}
	j = l1
	f = k
	d = h
	e = h
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch q - 98 {
	case 0:
		goto h
	default:
		b = d
		c = e
	case 17:
		goto i
	}
d:
	n = j + 20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		j = n
		f = o
		d = b
		e = c
		goto g
	}
	if b == 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	x = Fn15914(m, b, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	g = 0
b:
	m.G0 = i + 16
	return g
c:
	g = 1
	goto b
f:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8964912, l, 8610451)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	Fn14961(m, 57, 252, 8908320, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	goto b
i:
	s = Fn27948(m, 8774342, f+1)
	a = m.M
	if s != 0 {
		b = d
		c = e
		goto d
	}
	if d == 0 {
		b = j
		c = e
		goto d
	}
	l = 57
	goto f
h:
	r = Fn27948(m, 8773001, f+1)
	a = m.M
	if r != 0 {
		b = d
		c = e
		goto d
	}
	if e == 0 {
		b = d
		c = j
		goto d
	}
	l = 46
	goto f
a:
	return 0
e:
	if c == 0 {
		goto c
	}
	z = Fn15914(m, c, 64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	g = 0
	goto b
}
func Fn19778(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a8, d, b, c, a9, ba, t, T, U, V, k, l, W, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, X int32
	var Y, u, Z, v, n, aa, ab, ac, o, w, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, x, ap, p, y, z, A, aq, ar, B, i int32
	var as, bt, bu, bv, C, at, au, g, bw, D, E, av, e, F, bx, by int32
	var bz, aw, ax, ay, bA, az, aA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, aB, aC, G, aD, H, q, aE, aF, aG int32
	var r, I, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, J, aT int32
	var s, K, L, N, aU, aV, O, j, aW, bR, bS, bT, P, aX, aY, h int32
	var bU, Q, R, aZ, f, S, bV, bW, bX, a0, a1, a2, bY, a3, a4, bZ int32
	var b0, a5, b1, b2, a6, a7 int32
	a8 = m.G0
	d = a8 - 144
	m.G0 = d
	b = l0 + 20
	c = l0 + 12
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	t = 0
	T = a9
	U = ba
	for {
		V = l1 + t
		k = *(*int32)(unsafe.Add(a, uint32(V+4)))
		l = *(*int32)(unsafe.Add(a, uint32(V)))
		W = 159
		bb = U&W | 64
		*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bb)
		bc = T&W | 32
		*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(bc)
		*(*int32)(unsafe.Add(a, uint32(d)+128)) = l
		*(*int32)(unsafe.Add(a, uint32(d)+136)) = l
		*(*int32)(unsafe.Add(a, uint32(d)+132)) = k
		*(*int32)(unsafe.Add(a, uint32(d)+140)) = k
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(be)
		bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bg)
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bi)
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bk)
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bm)
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
		bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bo)
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bq)
		br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bs)
		X = *(*int32)(unsafe.Add(a, uint32(c)))
		Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
		u = 4
		Z = (X ^ int32(uint32(Y)>>(uint(u)%32))) & 252645135
		v = Z<<(uint(u)%32) ^ Y
		n = 18
		aa = -859045888
		ab = (v<<(uint(n)%32) ^ v) & aa
		ac = int32(uint32(ab)>>(uint(n)%32)) | ab ^ v
		o = 1
		w = X ^ Z
		ad = (w<<(uint(n)%32) ^ w) & aa
		ae = int32(uint32(ad)>>(uint(n)%32)) | ad ^ w
		af = 1431655765
		ag = (int32(uint32(ac)>>(uint(o)%32)) ^ ae) & af
		ah = ag ^ ae
		ai = 8
		aj = ag<<(uint(o)%32) ^ ac
		ak = (int32(uint32(ah)>>(uint(ai)%32)) ^ aj) & 16711935
		al = ak ^ aj
		am = ak<<(uint(ai)%32) ^ ah
		an = (int32(uint32(al)>>(uint(o)%32)) ^ am) & af
		ao = an ^ am
		x = an<<(uint(o)%32) ^ al
		ap = 16
		p = d
		y = int32(uint32(ao)>>(uint(u)%32))&251658240 | x&65280 | x<<(uint(ap)%32)&16711680 | int32(uint32(x)>>(uint(ap)%32))&255
		z = ao
		A = 0
		for {
			aq = 1
			ar = aq << (uint(A) % 32) & 33027
			if ar != 0 {
				B = aq
			} else {
				B = 2
			}
			i = int32(uint32(y) >> (uint(B) % 32))
			as = 2
			bt = *(*int32)(unsafe.Add(a, uint32((int32(uint32(i)>>7)&3|int32(uint32(i)>>8)&60)<<(uint(as)%32))+uint32(_consts[163])))
			bu = *(*int32)(unsafe.Add(a, uint32(i&63<<(uint(as)%32))+uint32(_consts[164])))
			bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>13)&252)+uint32(_consts[165])))
			if ar != 0 {
				C = 27
			} else {
				C = 26
			}
			at = int32(int64(i) | int64(y<<(uint(C)%32)))
			au = 48
			g = 2
			bw = *(*int32)(unsafe.Add(a, uint32((int32(uint32(i)>>21)&15|int32(uint32(at)>>22)&au)<<(uint(g)%32))+uint32(_consts[166])))
			D = bt | bu | bv | bw
			E = 16
			av = 268435455
			e = int32(uint32(z&av) >> (uint(B) % 32))
			F = 6
			bx = *(*int32)(unsafe.Add(a, uint32((int32(uint32(e)>>(uint(F)%32))&3|int32(uint32(e)>>7)&60)<<(uint(g)%32))+uint32(_consts[167])))
			by = *(*int32)(unsafe.Add(a, uint32(e&63<<(uint(g)%32))+uint32(_consts[168])))
			bz = *(*int32)(unsafe.Add(a, uint32((int32(uint32(e)>>13)&15|int32(uint32(e)>>14)&au)<<(uint(g)%32))+uint32(_consts[169])))
			aw = int32(int64(e) | int64(z<<(uint(C)%32)))
			ax = 20
			ay = 1
			bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(ax)%32))&224|(int32(uint32(e)>>(uint(ax)%32))&ay|int32(uint32(e)>>21)&F)<<(uint(g)%32))+uint32(_consts[170])))
			az = bx | by | bz | bA
			*(*int32)(unsafe.Add(a, uint32(p))) = base.I32_rotl(D<<(uint(E)%32), g) | az&65535<<(uint(g)%32)
			*(*int32)(unsafe.Add(a, uint32(p+4))) = (D&67043328|int32(uint32(az)>>(uint(E)%32)))<<(uint(F)%32) | int32(uint32(D)>>26)
			aA = A + ay
			if aA != E {
				p = p + 8
				y = at & av
				z = aw
				A = aA
				continue
			}
			break
			break
		}
		Fn17501(m, d+136, d, 1)
		a = m.M
		bB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bC)
		bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
		bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bE)
		bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
		bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bG)
		bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
		bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bI)
		bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bK)
		bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
		bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(bM)
		bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
		bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bO)
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
		bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[162]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bQ)
		aB = *(*int32)(unsafe.Add(a, uint32(b)))
		aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
		G = 4
		aD = (aB ^ int32(uint32(aC)>>(uint(G)%32))) & 252645135
		H = aD<<(uint(G)%32) ^ aC
		q = 18
		aE = -859045888
		aF = (H<<(uint(q)%32) ^ H) & aE
		aG = int32(uint32(aF)>>(uint(q)%32)) | aF ^ H
		r = 1
		I = aB ^ aD
		aH = (I<<(uint(q)%32) ^ I) & aE
		aI = int32(uint32(aH)>>(uint(q)%32)) | aH ^ I
		aJ = 1431655765
		aK = (int32(uint32(aG)>>(uint(r)%32)) ^ aI) & aJ
		aL = aK ^ aI
		aM = 8
		aN = aK<<(uint(r)%32) ^ aG
		aO = (int32(uint32(aL)>>(uint(aM)%32)) ^ aN) & 16711935
		aP = aO ^ aN
		aQ = aO<<(uint(aM)%32) ^ aL
		aR = (int32(uint32(aP)>>(uint(r)%32)) ^ aQ) & aJ
		aS = aR ^ aQ
		J = aR<<(uint(r)%32) ^ aP
		aT = 16
		s = d
		K = int32(uint32(aS)>>(uint(G)%32))&251658240 | J&65280 | J<<(uint(aT)%32)&16711680 | int32(uint32(J)>>(uint(aT)%32))&255
		L = aS
		N = 0
		for {
			aU = 1
			aV = aU << (uint(N) % 32) & 33027
			if aV != 0 {
				O = aU
			} else {
				O = 2
			}
			j = int32(uint32(K) >> (uint(O) % 32))
			aW = 2
			bR = *(*int32)(unsafe.Add(a, uint32((int32(uint32(j)>>7)&3|int32(uint32(j)>>8)&60)<<(uint(aW)%32))+uint32(_consts[163])))
			bS = *(*int32)(unsafe.Add(a, uint32(j&63<<(uint(aW)%32))+uint32(_consts[164])))
			bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>13)&252)+uint32(_consts[165])))
			if aV != 0 {
				P = 27
			} else {
				P = 26
			}
			aX = int32(int64(j) | int64(K<<(uint(P)%32)))
			aY = 48
			h = 2
			bU = *(*int32)(unsafe.Add(a, uint32((int32(uint32(j)>>21)&15|int32(uint32(aX)>>22)&aY)<<(uint(h)%32))+uint32(_consts[166])))
			Q = bR | bS | bT | bU
			R = 16
			aZ = 268435455
			f = int32(uint32(L&aZ) >> (uint(O) % 32))
			S = 6
			bV = *(*int32)(unsafe.Add(a, uint32((int32(uint32(f)>>(uint(S)%32))&3|int32(uint32(f)>>7)&60)<<(uint(h)%32))+uint32(_consts[167])))
			bW = *(*int32)(unsafe.Add(a, uint32(f&63<<(uint(h)%32))+uint32(_consts[168])))
			bX = *(*int32)(unsafe.Add(a, uint32((int32(uint32(f)>>13)&15|int32(uint32(f)>>14)&aY)<<(uint(h)%32))+uint32(_consts[169])))
			a0 = int32(int64(f) | int64(L<<(uint(P)%32)))
			a1 = 20
			a2 = 1
			bY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a0)>>(uint(a1)%32))&224|(int32(uint32(f)>>(uint(a1)%32))&a2|int32(uint32(f)>>21)&S)<<(uint(h)%32))+uint32(_consts[170])))
			a3 = bV | bW | bX | bY
			*(*int32)(unsafe.Add(a, uint32(s))) = base.I32_rotl(Q<<(uint(R)%32), h) | a3&65535<<(uint(h)%32)
			*(*int32)(unsafe.Add(a, uint32(s+4))) = (Q&67043328|int32(uint32(a3)>>(uint(R)%32)))<<(uint(S)%32) | int32(uint32(Q)>>26)
			a4 = N + a2
			if a4 != R {
				s = s + 8
				K = aX & aZ
				L = a0
				N = a4
				continue
			}
			break
			break
		}
		Fn17501(m, d+128, d, 1)
		a = m.M
		bZ = *(*int32)(unsafe.Add(a, uint32(d)+140))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k ^ bZ
		b0 = *(*int32)(unsafe.Add(a, uint32(d)+128))
		a5 = l ^ b0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a5
		b1 = *(*int32)(unsafe.Add(a, uint32(d)+132))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k ^ b1
		b2 = *(*int32)(unsafe.Add(a, uint32(d)+136))
		a6 = l ^ b2
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a6
		a7 = t + 8
		if uint32(a7) < uint32(l2) {
			t = a7
			T = a5
			U = a6
			continue
		}
		break
		break
	}
	m.G0 = d + 144
	return
}
func Fn19889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, e, f, i, c, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, g, z, A, B, C, d int32
	_, _, _, _ = n, q, x, B
	h = m.G0
	b = h - 192
	m.G0 = b
	if l2 != 0 {
		goto e
	}
	e = 420
f:
	f = 20480
b:
	i = *(*int32)(unsafe.Add(a, _consts[171]))
	c = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c < 0 {
		goto g
	}
	if 2 < uint32(c) {
		goto h
	}
	if base.B2i32(l1&f != f) == 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, _consts[172]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	Fn19851(m, 28, 8954548, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[171]))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, 8709579, 67108864, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 0 <= u {
		goto b
	}
	d = -1
c:
	m.G0 = b + 192
	return d
e:
	e = l2
	goto f
h:
	if l2 != 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	g = *(*int32)(unsafe.Add(a, _consts[173]))
	z = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z | 1
	B = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 2, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		d = c
		goto c
	}
a:
	return 0
g:
	k = *(*int32)(unsafe.Add(a, _consts[61]))
	if k == 27 {
		goto b
	}
	d = c
	goto c
i:
	l = *(*int32)(unsafe.Add(a, _consts[174]))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, _consts[175]))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn19934(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, b, e, c, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_, _ = t, v
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	z = m.G0
	m.G0 = z + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = d
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(h) <= uint32(b) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(i) <= uint32(b) {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(k) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
a:
	if e != 0 {
		b = e
		goto h
	}
	goto g
c:
	p = *(*int32)(unsafe.Add(a, _consts[176]))
	if p != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if n == 0 {
		goto c
	}
	Fn19856(m, c, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto a
b:
	return
j:
	q = *(*int32)(unsafe.Add(a, _consts[178]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 25702016
	u = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = u - r
	v = 25702052
	w = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = w - 1
	goto k
}
func Fn19982(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, b, c, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	_, _ = u, w
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if f&144 != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	A = m.G0
	m.G0 = A + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn19922(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto g
	}
b:
	return
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(i) <= uint32(b) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(j) <= uint32(b) {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(l) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto i
c:
	if b == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[176]))
	if q != 0 {
		goto k
	}
l:
	y = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if o == 0 {
		goto c
	}
	Fn19856(m, c, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto a
k:
	r = *(*int32)(unsafe.Add(a, _consts[178]))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = 25702016
	v = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = v - s
	w = 25702052
	x = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = x - 1
	goto l
}
func Fn20126(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, j, k, l, b, n, e, o, p, f, q, c, d, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _ = k, v, x
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn19891(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn20127(m, l0, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if n != 0 {
		goto d
	}
	if b == 0 {
		goto b
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f != 0 {
		goto b
	}
	Fn20128(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = c
g:
	if c != 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, _consts[176]))
	if r != 0 {
		goto j
	}
k:
	z = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[z].(func(*base.Module, int32))(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	Fn20129(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = m.G0
	m.G0 = C + 32
	return 0
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = c
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	goto i
j:
	s = *(*int32)(unsafe.Add(a, _consts[178]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 25702016
	w = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = w - t
	x = 25702052
	y = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = y - 1
	goto k
}
func Fn20129(m *base.Module, l0 int32) {
	a := m.M
	var n, b, f, o, p, q, g, d, h, i, j, k, r, s, t, l int32
	var u, e, v, w, x, y, z, A, B, C, D, E int32
	var c int64
	_, _ = z, B
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= f {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 32
	return
b:
	o = *(*int32)(unsafe.Add(a, _consts[172]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	goto c
a:
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, _consts[61]))
	h = *(*int32)(unsafe.Add(a, _consts[182]))
	if h == 0 {
		goto h
	}
	j = h
i:
	if uint32(d) <= 76 {
		goto j
	}
	k = 0
k:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[183]))))
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	t = Fn27816(m, r+24457136, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = t
	if g != 0 {
		goto l
	}
	l = 9355702
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8798107
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 42509
	Fn19851(m, 4106, 8578844, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
h:
	i = 25709480
	*(*int32)(unsafe.Add(a, _consts[182])) = i
	j = i
	goto i
j:
	k = d
	goto k
l:
	l = g
	goto m
d:
	v = *(*int32)(unsafe.Add(a, _consts[176]))
	if v != 0 {
		goto n
	}
o:
	D = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[D].(func(*base.Module, int32))(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
n:
	w = *(*int32)(unsafe.Add(a, _consts[178]))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 25702016
	A = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = A - x
	B = 25702052
	C = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = C - 1
	goto o
}
func Fn20237(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var d, e, f, g, h, b, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, c int32
	var B int64
	_, _ = v, x
	if l1 != 0 {
		goto c
	}
	g = Fn19876(m, l0, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	b = Fn19877(m, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	c = b
e:
	return c
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(d) <= uint32(l1) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(e) <= uint32(l1) {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(f) {
		goto b
	}
	B = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	if uint64(B) < uint64(l2) {
		goto b
	}
	return l1
f:
	if 129 <= uint64(l2) {
		goto b
	}
	return l1
a:
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(l1) {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(k) <= uint32(l1) {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if !(uint32(l1) < uint32(n)) {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		*(*int32)(unsafe.Add(a, uint32(l1))) = o
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
		return 0
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if p != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, _consts[176]))
	if r != 0 {
		goto j
	}
k:
	z = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[z].(func(*base.Module, int32))(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	goto e
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return 0
i:
	Fn19856(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
j:
	s = *(*int32)(unsafe.Add(a, _consts[178]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 25702016
	w = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = w - t
	x = 25702052
	y = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = y - 1
	goto k
}
func Fn20334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, h, n, o, e, f, b, p, q, i, r, s, t, u, v int32
	var w, x, y, z, A, B, j, g, k, C, D, E, F, d int32
	_, _, _ = w, y, D
	l = m.G0
	c = l - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[184]))
	if h != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = Fn19863(m, base.I64_extend_i32_s(f))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	if f != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	i = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, 0, b, 4126, c+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, _consts[176]))
	if s != 0 {
		goto i
	}
j:
	A = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = i
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	d = j
b:
	m.G0 = c + 16
	return d
c:
	n = m.T0[h].(func(*base.Module, int32) int32)(m, 202)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		d = 3338
		goto b
	}
	goto d
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == g {
		d = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+40))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, b, 18, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = F
	goto b
e:
	j = 7
	goto k
f:
	base.MemoryFill(m, b, int32(0), f)
	goto g
i:
	t = *(*int32)(unsafe.Add(a, _consts[178]))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 25702016
	x = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = x - u
	y = 25702052
	z = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = z - 1
	goto j
}
func Fn20362(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, g, h, i, j, k, l, n, b, o, p, q, r, s, t int32
	var u, v, w, x, c, y, z, A, B, C, D, E, F, G, H, e int32
	var I int32
	var J int64
	_, _, _, _ = s, u, C, E
	d = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < d {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = Fn19905(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 100 {
		goto c
	}
	e = d
d:
	I = m.G0
	m.G0 = I + 32
	return e
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = Fn19911(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	e = l
	goto d
e:
	o = *(*int32)(unsafe.Add(a, _consts[176]))
	if o != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
i:
	p = *(*int32)(unsafe.Add(a, _consts[178]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 25702016
	t = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = t - q
	u = 25702052
	v = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = v - 1
	goto j
g:
	y = *(*int32)(unsafe.Add(a, _consts[176]))
	if y != 0 {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
k:
	z = *(*int32)(unsafe.Add(a, _consts[178]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 25702016
	D = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = D - A
	E = 25702052
	F = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = F - 1
	goto l
}
func Fn20477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, b, f, k, l, n, o, c, g, d, i, p, q, r, s, j int32
	var e, t, u, v, w int32
	h = l1
	b = l6
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k <= f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = o + f*20
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(g)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(g)
	d = f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if p != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if d < 0 {
		goto f
	}
	j = d
g:
	e = r + j*20
	if b < 0 {
		goto h
	}
i:
	Fn20051(m, l0, e, l5, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return d
c:
	l = Fn20060(m, l0, h, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto d
	}
b:
	return 0
a:
	return d
e:
	if b == -12 {
		goto a
	}
	Fn20064(m, i, b, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = s - 1
	goto g
j:
	if b == -3 {
		goto k
	}
	if l5 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l5
	if b != -12 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = w + 1
	goto a
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if t == 0 {
		goto j
	}
	goto i
k:
	v = 253
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l5
	return d
}
func Fn20491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, g, c, o, p, q, r, d, h, b, s, i, j, t, u int32
	var v, w, x, y, z, A, k, B, C, e int32
	var l int64
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if o <= g {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l&-69 | 64
	Fn20516(m, l0, l1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if r != 0 {
		e = f
		goto b
	}
	d = l1
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if h != 0 {
		d = h
		goto e
	}
	b = Fn19876(m, c, 80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		e = f
		goto b
	}
	i = b + 4
	j = 0
	base.MemoryFill(m, i, j, int32(76))
	t = 200
	*(*uint16)(unsafe.Add(a, uint32(b)+38)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn20676(m, l0, u, b+34, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn20677(m, l0, b, d, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if y != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = C - 1
	e = b
b:
	return e
d:
	Fn19917(m, l0, 8629724, 0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return 0
	}
a:
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if z == 0 {
		goto g
	}
c:
	Fn19853(m, c, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k != 0 {
		e = 0
		goto b
	}
	goto c
	goto c
}
func Fn20577(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, h, e, i, j, k, f, c, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, g, F int32
	_, _ = x, z
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn20558(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if i != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+104))
	E = *(*int32)(unsafe.Add(a, uint32(d)+108))
	g = D + E*20
	*(*int32)(unsafe.Add(a, uint32(g-4))) = b
	F = 247
	*(*uint8)(unsafe.Add(a, uint32(g-19))) = uint8(F)
b:
	return
a:
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(l) <= uint32(b) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(n) <= uint32(b) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if !(uint32(b) < uint32(p)) {
		q = *(*int32)(unsafe.Add(a, uint32(c)+336))
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
		return
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if r != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[176]))
	if t != 0 {
		goto g
	}
h:
	B = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	return
f:
	Fn19856(m, c, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
g:
	u = *(*int32)(unsafe.Add(a, _consts[178]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25702016
	y = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = y - v
	z = 25702052
	A = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = A - 1
	goto h
}
func Fn20636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, b, j, k, l, n, g, o, p, q, r, s, t, c, u int32
	var v, w, e int32
	var h, d int64
	_, _ = k, p
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14044
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(j)
	if l1 == f {
		e = f
		goto b
	}
	k = Fn20461(m, b+4, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if n != 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 2 <= uint32(g) {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19857(m, r, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn19876(m, t, 52)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	v = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(v)
	w = 122
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	e = c
b:
	m.G0 = b + 32
	return e
a:
	return 0
c:
	e = l1
	goto b
d:
	o = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(o)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14084
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14085
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	p = Fn20461(m, b+4, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(g)
	goto e
f:
	e = 0
	goto b
}
func Fn20644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var F, G, H, q, I, J, K, r, L, d, N, O, i, b, P, g int32
	var Q, s, j, t, k, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, u, ah, l, ai, aj, f, c, ak, h, al, v int32
	var n, w, o, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, x, aC, p, aD, aE, e, y, z, A, B, C, aF, aG int32
	var aH, D, E, aI, aJ int32
	_ = aG
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if F != 0 {
		goto g
	}
	if l8 != 0 {
		goto r
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if J&2 != 0 {
		d = l1
		goto a
	}
	if l2 != 0 {
		goto s
	}
t:
	r = Fn20086(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if r != 0 {
		i = r
		goto h
	}
	d = l2
a:
	N = Fn20086(m, l0, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	i = N
h:
	b = l2
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	g = P
u:
	switch g - 139 {
	case 0:
		goto v
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto e
	case 29:
		goto w
	case 31:
		goto x
	case 33:
		goto y
	case 38:
		goto i
	case 39:
		goto z
	default:
	}
	if g == 36 {
		goto A
	}
e:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if af&1056 != 0 {
		goto B
	}
	if g == 176 {
		goto C
	}
D:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	l = ah
j:
	f = base.I32_extend8_s(l)
k:
	c = l1
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = ak
E:
	switch h - 139 {
	case 0:
		goto F
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto f
	case 29:
		goto G
	case 31:
		goto H
	case 33:
		goto I
	case 38:
		goto l
	case 39:
		goto J
	default:
	}
	if h == 36 {
		goto K
	}
f:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	if aA&1056 != 0 {
		goto L
	}
	if h == 176 {
		goto M
	}
N:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	p = aC
m:
	e = base.I32_extend8_s(p)
n:
	if f < 65 {
		goto o
	}
	if e < 65 {
		goto o
	}
	y = 67
	if 66 < uint32(e) {
		goto O
	}
	z = 65
P:
	if 66 < uint32(f) {
		goto Q
	}
	A = z
R:
	C = A
S:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = Fn20477(m, aF, l3, l5, l6, l4, i, -2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D)+108))
	if E <= 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)+104))
	aJ = (C | l7) & 255
	*(*uint16)(unsafe.Add(a, uint32(aI+E*20-18))) = uint16(aJ)
g:
	return
r:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if G&2 != 0 {
		d = l2
		goto a
	}
	if l1 != 0 {
		goto T
	}
U:
	q = Fn20086(m, l0, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if q == 0 {
		d = l1
		goto a
	}
	i = q
	goto h
T:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if H&2 != 0 {
		d = l1
		goto a
	}
	goto U
b:
	return
s:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if K&2 != 0 {
		d = l2
		goto a
	}
	goto t
A:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = Fn20414(m, ai, 0)
	a = m.M
	f = base.I32_extend8_s(aj)
	goto k
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	b = ae
	goto c
y:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ac != 88 {
		goto e
	}
	goto i
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<4+8)))
	b = ab
	goto c
v:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V+8)))
	b = W
	goto c
p:
	t = 68
	k = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if k < 0 {
		l = t
		goto j
	}
	R = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	if R <= k {
		l = t
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+k*12)+5)))
	f = base.I32_extend8_s(T)
	goto k
x:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		goto e
	}
	j = s
	goto p
w:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = Q
	goto p
B:
	ag = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = ag
	goto c
C:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if u != 176 {
		g = u
		goto u
	}
	goto D
K:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = Fn20414(m, aD, 0)
	a = m.M
	e = base.I32_extend8_s(aE)
	goto n
l:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	c = az
	goto d
I:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ax != 88 {
		goto f
	}
	goto l
J:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as)+20))
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	av = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	aw = *(*int32)(unsafe.Add(a, uint32(au+av<<4+8)))
	c = aw
	goto d
F:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	c = ar
	goto d
q:
	w = 68
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if o < 0 {
		p = w
		goto m
	}
	am = int32(*(*int16)(unsafe.Add(a, uint32(n)+34)))
	if am <= o {
		p = w
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+o*12)+5)))
	e = base.I32_extend8_s(ao)
	goto n
H:
	v = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if v == 0 {
		goto f
	}
	n = v
	goto q
G:
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = al
	goto q
L:
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c = aB
	goto d
M:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if x != 176 {
		h = x
		goto E
	}
	goto N
o:
	if e < 65 {
		goto V
	}
	B = e
W:
	C = B | 64
	goto S
O:
	z = y
	goto P
Q:
	A = y
	goto R
V:
	B = f
	goto W
}
func Fn20700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, i, j, f, d, e, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, g int32
	_, _ = o, v
	h = m.G0
	b = h - 32
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	c = l1
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&j != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f != 44 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn20700(m, l0, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		c = g
		goto d
	}
a:
	m.G0 = b + 32
	return
e:
	if f != 54 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k != 168 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14044
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(n)
	if d != 0 {
		goto f
	}
g:
	Fn20732(m, l0, e, d, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s != 168 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14044
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(u)
	v = Fn20461(m, b+4, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if x == 0 {
		goto a
	}
	Fn20732(m, l0, d, e, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
f:
	o = Fn20461(m, b+4, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if q == 0 {
		goto c
	}
	goto g
b:
	return
}
func Fn20780(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, e, l, n, o, p, q, r, s, t, u, v, f, g, h int32
	var w, x, y, z, A, B, C, c, i, d, D, E, F, G, j, H int32
	var I int32
	_ = F
	k = m.G0
	b = k - 32
	m.G0 = b
	e = int32(*(*int16)(unsafe.Add(a, uint32(l2)+32)))
	if 0 <= e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = Fn20047(m, s, 8889514, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 2579
	g = u
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto e
	}
	c = h
f:
	if l1 == 2 {
		goto g
	}
h:
	F = Fn20477(m, c, 72, f, l1, 0, g, -7)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < j {
		goto i
	}
j:
	m.G0 = b + 32
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o+e*12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	q = Fn20047(m, l, 8562329, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		f = 1555
		g = q
		goto d
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+80)))
	if y&8 != 0 {
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	A = z | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(A)
b:
	B = Fn20048(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if i != 0 {
		goto k
	}
	d = l0
l:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	E = D | 2
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(E)
	goto h
k:
	d = i
	goto l
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+104))
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(H+j*20-18))) = uint16(I)
	goto j
}
func Fn20855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, l, o, p, i, q, r, d, s, j, e, t, u, v, w, x int32
	var y, n, f, z, k, g, A, c, h, B, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l != 168 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if u != v {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if w&3 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if x != y {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+280))
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if l1 == z {
		c = f
		h = n + 280
		goto b
	}
	k = f
d:
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if g == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A != l1 {
		k = g
		goto d
	}
	if b == 0 {
		goto a
	}
	c = g
	h = k + 12
b:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = c
a:
	return 0
c:
	if l != 78 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if o != p {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(i)+124))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != r {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+280))
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 == s {
		c = d
		h = i + 280
		goto b
	}
	j = d
e:
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t != l1 {
		j = e
		goto e
	}
	if b == 0 {
		goto a
	}
	c = e
	h = j + 12
	goto b
}
func Fn20916(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, i, d, q, j, r, s, t, u, v, k, w, x int32
	var y, l, z, e, A, B, C int32
	var f, c, D, g, E, h int64
	n = m.G0
	b = n - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	o = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(o)
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(p)
	if l1 <= 0 {
		h = f
		goto c
	}
	i = l1
	d = l2
	c = f
d:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = q + base.I32_wrap_i64(c)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if r&223 == 91 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(D) <= uint64(c) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c + 1
	t = 44
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(t)
a:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn20917(m, b, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	k = i - 1
	if k != 0 {
		i = k
		d = d + 4
		c = g
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(g) < uint64(E) {
		h = g
		goto c
	}
	Fn20404(m, b, 93)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
f:
	l = 0
	Fn20402(m, b, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 74
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(A)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	C = B | 2048
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(C)
	m.G0 = b + 128
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h + 1
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = 93
	*(*uint8)(unsafe.Add(a, uint32(x+base.I32_wrap_i64(h)))) = uint8(y)
	goto f
e:
	Fn20404(m, b, 44)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
b:
	return
}
func Fn20994(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, f, g, h, c, i, j, d, n, o, p, q, r, s, t int32
	var u, v, w, x, e, k, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _, _, _ = r, t, C, E
	b = Fn21014(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f - g
	if g < f {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < h {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[176]))
	if y != 0 {
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	return I
a:
	return 0
c:
	c = b + 40
	i = h
	j = 0
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto h
	}
	e = i
i:
	k = j + 1
	if k < e {
		c = c + 12
		i = e
		j = k
		goto g
	}
	goto d
h:
	n = *(*int32)(unsafe.Add(a, _consts[176]))
	if n != 0 {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[v].(func(*base.Module, int32))(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = x
	goto i
j:
	o = *(*int32)(unsafe.Add(a, _consts[178]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 25702016
	s = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = s - p
	t = 25702052
	u = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = u - 1
	goto k
e:
	z = *(*int32)(unsafe.Add(a, _consts[178]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 25702016
	D = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = D - A
	E = 25702052
	F = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = F - 1
	goto f
}
func Fn21031(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, d, p, e, q, f, r, s, t, u, v, c, g int32
	var w, x, y, z, A, B, C, D, E, F, h, i, j, k int32
	_, _ = A, C
	l = m.G0
	b = l - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	n = Fn19861(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if i == h {
		goto b
	}
	j = i
	k = h
e:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
b:
	m.G0 = b + 112
	return
a:
	return
d:
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19866(m, b+8, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e+q))) = uint8(f)
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r == f {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if s&4 != 0 {
		goto c
	}
	t = Fn19879(m, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if g != 0 {
		j = g
		k = c
		goto e
	}
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[176]))
	if w != 0 {
		goto g
	}
h:
	E = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = v
	goto f
g:
	x = *(*int32)(unsafe.Add(a, _consts[178]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 25702016
	B = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = B - y
	C = 25702052
	D = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = D - 1
	goto h
}
func Fn21080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, p, q, r, g, s, b, F, G, t, H, I, J, h, u, v int32
	var w, K, L, N, i, x, O, y, P, Q, R, S, j, T, U, V int32
	var W, k, z, X, A, Y, l, Z, n, B, aa, C, ab, ac int32
	var ad, o, c, D, d, e, f int64
	E = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	p = E
	o = ad
e:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	if p <= q {
		f = o
		goto a
	}
	c = o
	r = 1
	g = l1 + 40
	s = 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto g
	}
	if D <= c {
		goto c
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = m.T0[G].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, b, 1, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto i
	}
	if t == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	return t
a:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = f
	return 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R == 0 {
		f = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == S {
		f = e
		goto a
	}
	j = 0
	T = m.G0
	m.G0 = T - 32
	U = m.G0
	if U < j {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch V - 4 {
	case 0, 5:
		goto k
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if W <= 0 {
		goto b
	}
	k = l1 + 40
	z = j
l:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn21097(m, X)
	a = m.M
	A = z + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if A < Y {
		k = k + 4
		z = A
		goto l
	}
b:
	ac = m.G0
	m.G0 = ac + 32
	f = e
	goto a
m:
	w = 0
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < w {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < N {
		goto o
	}
p:
	Q = m.G0
	m.G0 = Q + 32
	e = c
	goto d
q:
	if h == 0 {
		p = v
		o = d
		goto e
	}
	e = d
	goto d
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if I != 0 {
		goto m
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+24))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J != 0 {
		goto r
	}
s:
	if c == d {
		goto t
	}
	h = 0
u:
	u = s + 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if u < v {
		c = d
		r = h
		g = g + 4
		s = u
		goto f
	}
	goto q
g:
	if D < c {
		goto h
	}
	goto c
i:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto s
t:
	h = r
	goto u
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i = l1 + 40
	x = w
v:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn21096(m, O)
	a = m.M
	y = x + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y < P {
		i = i + 4
		x = y
		goto v
	}
	goto p
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Z <= 0 {
		goto b
	}
	n = l + 12
	B = j
w:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 0
	C = B + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if C < ab {
		n = n + 4
		B = C
		goto w
	}
	goto b
	goto b
}
func Fn21089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, c, H, s, t, u, v, I, J, b, d, K, w, e, L int32
	var f, N, i, j, g, O, P, k, l, n, x, y, z, o, A, h int32
	var B, Q, R, C, p, D, E int32
	var F, G int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = 2
	c = q + l1<<(uint(r)%32)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = base.I32_div_s(H, r)
	if s <= l1 {
		goto c
	}
	v = q + l1<<3
	I = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	b = I
	d = J
d:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(K)
	w = l0 + 80
	e = w + d*104
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L != 0 {
		goto e
	}
	E = b
f:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(E)
	return 0
c:
	t = 1
	u = (l1 - s) << (uint(t) % 32)
	b = u | t
	d = u
	goto d
e:
	f = w + b*104
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+76))
	j = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if i < j {
		goto h
	}
	g = j
i:
	if 0 < g {
		goto j
	}
k:
	B = i - j
	if B != 0 {
		p = B
		goto a
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(Q)
	F = *(*int64)(unsafe.Add(a, uint32(e)+88))
	G = *(*int64)(unsafe.Add(a, uint32(f)+88))
	if F == G {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if R == base.B2i32(G < F) {
		goto m
	}
	C = 1
n:
	p = C
a:
	if p < 0 {
		goto o
	}
	D = b
p:
	E = D
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	return 0
h:
	g = i
	goto i
j:
	O = *(*int32)(unsafe.Add(a, uint32(e)+72))
	P = *(*int32)(unsafe.Add(a, uint32(f)+72))
	k = 0
	if g == k {
		h = k
		goto b
	}
	l = O
	n = P
	x = g
q:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y == z {
		goto r
	}
	h = y - z
b:
	if h != 0 {
		p = h
		goto a
	}
	goto k
r:
	o = 1
	A = x - o
	if A != 0 {
		l = l + o
		n = n + o
		x = A
		goto q
	}
	h = k
	goto b
l:
	return b
m:
	C = -1
	goto n
o:
	D = d
	goto p
}
func Fn21180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, f, b, p, g, q, h, r, i, s, t, u, d, v, w, x int32
	var y, z, A, B, C, D, E, j, k, F, l, G, e, H, c int32
	var n int64
	o = m.G0
	f = 16
	b = o - f
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(l3)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, l3+f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+20)) = -1
	h = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if h < r {
		goto d
	}
e:
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	i = h
f:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	d = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, s, i, b+12, b+8, b+4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w != x {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+28))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, z, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = y + D - 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if F < 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if l < k {
		c = d
		goto b
	}
	if j <= l {
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = j
c:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e = G + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = e
	H = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if e < H {
		i = e
		goto f
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = k
	goto h
}
func Fn21197(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var h, z, i, j, a, c, A, k, l, n, o, b, f, p, q, r int32
	var s, t, u, g, v, B, w, x, y, d int32
	h = 0
	z = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	i = z - 97
	if int32(1)<<(uint(i)%32)&1065233 != 0 {
		goto f
	}
	j = h
g:
	if j != 0 {
		o = h
		goto b
	}
	a = 1
	if l1 == a {
		b = a
		f = a
		goto c
	}
	c = a
h:
	A = int32(*(*uint8)(unsafe.Add(e, uint32(l0+c))))
	k = A - 97
	if int32(1)<<(uint(k)%32)&17842449 != 0 {
		goto i
	}
	l = 0
j:
	if l != 0 {
		o = c
		goto b
	}
	n = c + 1
	if l1 != n {
		c = n
		goto h
	}
	b = l1
	f = a
c:
	p = b + 1
	if uint32(l1) <= uint32(p) {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(e, uint32(l0+p))))
	r = q - 97
	if int32(1)<<(uint(r)%32)&1065233 != 0 {
		goto k
	}
	s = 0
l:
	if s == 0 {
		goto m
	}
e:
	t = b + 2
	if t == l1 {
		goto d
	}
	u = 1
	g = l0 + t
	v = l1 - b - 2
n:
	B = int32(*(*uint8)(unsafe.Add(e, uint32(g))))
	w = B - 97
	if 20 < uint32(w) {
		d = u
		goto a
	}
	if int32(1)<<(uint(w)%32)&1065233 == 0 {
		d = u
		goto a
	}
	x = 1
	y = v - x
	if y != 0 {
		g = g + x
		v = y
		goto n
	}
d:
	d = 0
a:
	return d
b:
	b = o
	f = 0
	goto c
f:
	j = base.B2i32(uint32(i) <= 20)
	goto g
i:
	l = base.B2i32(uint32(k) <= 24)
	goto j
k:
	s = base.B2i32(uint32(r) <= 20)
	goto l
m:
	if base.B2i32(f == 0)|base.B2i32(q != 121) != 0 {
		d = 1
		goto a
	}
	goto e
	goto e
}
func Fn21212(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, c, q, e, r, f, s, t, u, v int32
	var w, d, g, h, i, x, y int32
	j = m.G0
	b = j - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 99 < l {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = Fn19861(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 48
	Fn19866(m, b+24, l1, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(f)
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s == f {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	if t&4 != 0 {
		goto b
	}
	u = Fn19879(m, b+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
e:
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto f
	}
	h = 9355702
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = Fn19881(m, 8389930, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i
	if i != 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 7
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y + 1
c:
	m.G0 = b + 128
	return
a:
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = w
	goto e
f:
	h = 9355080
	goto g
}
func Fn21231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, n, e, o, f, g, p, q, r, h, s, c, i, t int32
	var u, v, w, x, y, z, A, B, C, D, d, E int32
	var F, j int64
	_, _ = y, A
	b = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < b {
		goto c
	}
	if l1 == 0 {
		d = b
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = e
	if e != 0 {
		d = b
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = o - 1
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if F == 1 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto f
	}
g:
	q = Fn21248(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = q
h:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, _consts[176]))
	if u != 0 {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[C].(func(*base.Module, int32))(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = h
b:
	E = m.G0
	m.G0 = E + 32
	return d
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = -1
	goto e
f:
	g = Fn21231(m, l0, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g != 0 {
		h = g
		goto h
	}
	goto g
a:
	return 0
i:
	s = base.I32_rem_u_s(base.I32_wrap_i64(j), int32(97))
	c = l0 + s<<2 + 112
m:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 != i {
		c = i + 28
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto j
k:
	v = *(*int32)(unsafe.Add(a, _consts[178]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 25702016
	z = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = z - w
	A = 25702052
	B = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, _consts[180])) = B - 1
	goto l
}
func Fn21334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, h, q, d, i, e, j, r, k, s, t, u, v, w, f int32
	var l, n, o, p, b, x int32
	c = l2
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	h = 1
	if l1 == g {
		b = h
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != 764702 {
		b = h
		goto a
	}
	if 18 < uint32(c) {
		goto e
	}
	d = int32(1) << (uint(c) % 32)
	if d&57860 != 0 {
		goto c
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+84)))
	if i == 0 {
		goto c
	}
	e = l1 + 86
	j = i
f:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if r == 16406 {
		goto b
	}
	k = j - 1
	if k != 0 {
		e = e + 2
		j = k
		goto f
	}
c:
	if d&523789 == 0 {
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+84)))
	if s == 0 {
		goto b
	}
	b = 8
a:
	if l3 != 0 {
		goto g
	}
h:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	return base.B2i32(x != 0)
e:
	b = 10
	goto a
b:
	if d&400891 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	v = Fn22094(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto i
	}
	if v != 0 {
		b = 8
		goto a
	}
d:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+84)))
	if 14 < uint32(f) {
		goto j
	}
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(l1+f<<(uint(l)%32))+86)) = uint16(c)
	n = f + l
	*(*uint16)(unsafe.Add(a, uint32(l1)+84)) = uint16(n)
	o = 0
	if c != 2 {
		goto k
	}
	p = o
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(n)
	b = o
	goto a
i:
	return 0
j:
	b = 8
	goto a
k:
	p = l1
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	goto h
}
func Fn21350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var j, k, c, f, l, b, n, g, o, p, q, d, r, h, i, s int32
	var t, u, v, w, e int32
	var x, y, z, A, B, C, D, E int64
	j = l4
	k = m.G0
	c = k - 16
	m.G0 = c
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	l = *(*int32)(unsafe.Add(a, _consts[185]))
	b = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 1, 240)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	base.MemoryFill(m, b, int32(0), int32(240))
	Fn21688(m, b, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+236)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	x = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l6)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l6)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l6)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l6)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	d = Fn21302(m, c+12, 25518312, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto d
	}
	i = h
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if d == 0 {
		e = f
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[186]))
	m.T0[s].(func(*base.Module, int32))(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn21687(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[186]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = d
b:
	m.G0 = c + 16
	return e
a:
	return 0
c:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	o = *(*int32)(unsafe.Add(a, _consts[186]))
	m.T0[o].(func(*base.Module, int32))(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 27
	goto b
d:
	i = 0
	goto e
}
func Fn21355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, e, c, o, p, d, q, r, f, s, t int32
	var u, v, w, g, x, h, y, z, A, B, C int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if j&1 != 0 {
		goto d
	}
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e != 0 {
		goto e
	}
f:
	if l1 == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if x&8 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if h != 0 {
		goto g
	}
	if l0 == 0 {
		goto a
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A <= 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn21452(m, l1, l0, 8950858, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
a:
	m.G0 = b + 16
	return 0
d:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(k)
	goto a
e:
	c = e
i:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if p&2 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if d == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	f = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, b+15)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	if f == 0 {
		goto j
	}
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	v = u | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+104)) = uint8(v)
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 0 {
		c = g
		goto i
	}
	goto f
c:
	return 0
l:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(w)
	goto b
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if t&1 == 0 {
		goto l
	}
	goto k
g:
	if l0 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 0 < y {
		goto h
	}
	goto a
	goto a
}
func Fn21445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, g, j, q, b, r, s, h, i, d, t, u, v, w, c, x int32
	var y, z, k, A, B, C, l, D, E, F, G, H, I, n, J, K int32
	var L, e, o, f int32
	p = m.G0
	g = p - 16
	m.G0 = g
	j = 2
	if l1 == 0 {
		f = j
		goto b
	}
	if uint32(l2-20) < 4294967286 {
		f = j
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[185]))
	b = m.T0[q].(func(*base.Module, int32, int32) int32)(m, 1, 128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	Fn21688(m, b, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	h = b + 4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 16384
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	i = b + 20
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	d = b + 48
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(t)
	Fn22099(m, b+64, 4096)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	v = u&252 | 3
	*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, _consts[185]))
	c = m.T0[w].(func(*base.Module, int32, int32) int32)(m, 1, 8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = y&254 | l3
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(z)
	k = Fn21302(m, g+12, 25518704, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[186]))
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = k
f:
	Fn21687(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn21905(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn21905(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn21548(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[186]))
	m.T0[H].(func(*base.Module, int32))(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = l
b:
	m.G0 = g + 16
	return f
a:
	return 0
c:
	f = 27
	goto b
e:
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = n
g:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o != 0 {
		e = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	f = 0
	goto b
d:
	l = 27
	goto f
}
func Fn21598(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, g, c, n, ac, o, p, ad, ba, bb, bc, ae, af, ag, ah int32
	var bd, q, r, ai, s, t, aj, be, bf, bg, ak, al, am, an, bh, u int32
	var j, v, ao, w, x, ap, bi, bj, bk, aq, ar, as, at, bl, y, d int32
	var z, au, A, B, av, bm, bn, bo, aw, ax, ay, az, bp, C, D, aA int32
	var E, F, aB, bq, br, bs, aC, aD, aE, aF, bt, G, e, H, aG, I int32
	var J, aH, bu, bv, bw, aI, aJ, aK, aL, bx, K, L, aM, N, O, aN int32
	var by, bz, bA, aO, aP, aQ, aR, bB, P, k, Q, aS, R, S, aT, bC int32
	var bD, bE, aU, aV, aW, aX, bF, T, f, U, aY, V, W, aZ, bG, bH int32
	var bI, a0, a1, a2, a3, bJ, X, Y, a4, Z, aa, a5, bK, bL, bM, a6 int32
	var a7, a8, a9, bN, ab, b, bO, l int32
	h = 0
	if l0 == h {
		l = h
		goto b
	}
	i = Fn27955(m, l0)
	a = m.M
	if uint32(i) < 4 {
		l = h
		goto b
	}
	g = l0 + i
	c = g - 4
	n = 8770267
	if c == 0 {
		goto o
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 0 {
		goto p
	}
	ah = n
q:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	q = base.B2i32(bd == 0)
c:
	if q != 0 {
		b = 23802992
		goto a
	}
	r = 8745452
	if c == 0 {
		goto r
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ai != 0 {
		goto s
	}
	an = r
t:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	u = base.B2i32(bh == 0)
d:
	if u != 0 {
		b = 23803000
		goto a
	}
	if i == 4 {
		goto e
	}
	j = g - 5
	v = 8766192
	if j == 0 {
		goto u
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ao != 0 {
		goto v
	}
	at = v
w:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	y = base.B2i32(bl == 0)
f:
	if y == 0 {
		goto e
	}
	b = 23803008
a:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = bO
b:
	return l
o:
	q = base.B2i32(c|n == 0)
	goto c
p:
	o = c + 1
	p = n
	ad = ac
x:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[187]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[187]))))
	if ba != bc {
		goto y
	}
	ae = 1
	af = p + ae
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ag != 0 {
		o = o + ae
		p = af
		ad = ag
		goto x
	}
	ah = af
	goto q
y:
	q = 0
	goto c
r:
	u = base.B2i32(c|r == 0)
	goto d
s:
	s = c + 1
	t = r
	aj = ai
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[187]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[187]))))
	if be != bg {
		goto A
	}
	ak = 1
	al = t + ak
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if am != 0 {
		s = s + ak
		t = al
		aj = am
		goto z
	}
	an = al
	goto t
A:
	u = 0
	goto d
e:
	d = g - 4
	z = 8745852
	if d == 0 {
		goto B
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if au != 0 {
		goto C
	}
	az = z
D:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	C = base.B2i32(bp == 0)
g:
	if C != 0 {
		b = 23803016
		goto a
	}
	D = 8744766
	if d == 0 {
		goto E
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aA != 0 {
		goto F
	}
	aF = D
G:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	G = base.B2i32(bt == 0)
h:
	if G != 0 {
		b = 23803024
		goto a
	}
	e = g - 4
	H = 8433325
	if e == 0 {
		goto H
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aG != 0 {
		goto I
	}
	aL = H
J:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	K = base.B2i32(bx == 0)
i:
	if K != 0 {
		b = 23803032
		goto a
	}
	L = 8693021
	if e == 0 {
		goto K
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aM != 0 {
		goto L
	}
	aR = L
M:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	P = base.B2i32(bB == 0)
j:
	if P != 0 {
		b = 23803040
		goto a
	}
	if i == 4 {
		goto k
	}
	k = g - 5
	Q = 8708660
	if k == 0 {
		goto N
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aS != 0 {
		goto O
	}
	aX = Q
P:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	T = base.B2i32(bF == 0)
l:
	if T == 0 {
		goto k
	}
	b = 23803048
	goto a
u:
	y = base.B2i32(j|v == 0)
	goto f
v:
	w = j + 1
	x = v
	ap = ao
Q:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[187]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[187]))))
	if bi != bk {
		goto R
	}
	aq = 1
	ar = x + aq
	as = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if as != 0 {
		w = w + aq
		x = ar
		ap = as
		goto Q
	}
	at = ar
	goto w
R:
	y = 0
	goto f
B:
	C = base.B2i32(d|z == 0)
	goto g
C:
	A = d + 1
	B = z
	av = au
S:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[187]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[187]))))
	if bm != bo {
		goto T
	}
	aw = 1
	ax = B + aw
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ay != 0 {
		A = A + aw
		B = ax
		av = ay
		goto S
	}
	az = ax
	goto D
T:
	C = 0
	goto g
E:
	G = base.B2i32(d|D == 0)
	goto h
F:
	E = d + 1
	F = D
	aB = aA
U:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[187]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[187]))))
	if bq != bs {
		goto V
	}
	aC = 1
	aD = F + aC
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aE != 0 {
		E = E + aC
		F = aD
		aB = aE
		goto U
	}
	aF = aD
	goto G
V:
	G = 0
	goto h
H:
	K = base.B2i32(e|H == 0)
	goto i
I:
	I = e + 1
	J = H
	aH = aG
W:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[187]))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[187]))))
	if bu != bw {
		goto X
	}
	aI = 1
	aJ = J + aI
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aK != 0 {
		I = I + aI
		J = aJ
		aH = aK
		goto W
	}
	aL = aJ
	goto J
X:
	K = 0
	goto i
K:
	P = base.B2i32(e|L == 0)
	goto j
L:
	N = e + 1
	O = L
	aN = aM
Y:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[187]))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[187]))))
	if by != bA {
		goto Z
	}
	aO = 1
	aP = O + aO
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aQ != 0 {
		N = N + aO
		O = aP
		aN = aQ
		goto Y
	}
	aR = aP
	goto M
Z:
	P = 0
	goto j
k:
	f = g - 4
	U = 8771155
	if f == 0 {
		goto aa
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aY != 0 {
		goto ab
	}
	a3 = U
ac:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	X = base.B2i32(bJ == 0)
m:
	if X != 0 {
		b = 23803056
		goto a
	}
	Y = 8705153
	if f == 0 {
		goto ad
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a4 != 0 {
		goto ae
	}
	a9 = Y
af:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ab = base.B2i32(bN == 0)
n:
	if ab == 0 {
		l = h
		goto b
	}
	b = 23803064
	goto a
N:
	T = base.B2i32(k|Q == 0)
	goto l
O:
	R = k + 1
	S = Q
	aT = aS
ag:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[187]))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[187]))))
	if bC != bE {
		goto ah
	}
	aU = 1
	aV = S + aU
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aW != 0 {
		R = R + aU
		S = aV
		aT = aW
		goto ag
	}
	aX = aV
	goto P
ah:
	T = 0
	goto l
aa:
	X = base.B2i32(f|U == 0)
	goto m
ab:
	V = f + 1
	W = U
	aZ = aY
ai:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[187]))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[187]))))
	if bG != bI {
		goto aj
	}
	a0 = 1
	a1 = W + a0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if a2 != 0 {
		V = V + a0
		W = a1
		aZ = a2
		goto ai
	}
	a3 = a1
	goto ac
aj:
	X = 0
	goto m
ad:
	ab = base.B2i32(f|Y == 0)
	goto n
ae:
	Z = f + 1
	aa = Y
	a5 = a4
ak:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[187]))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[187]))))
	if bK != bM {
		goto al
	}
	a6 = 1
	a7 = aa + a6
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if a8 != 0 {
		Z = Z + a6
		aa = a7
		a5 = a8
		goto ak
	}
	a9 = a7
	goto af
al:
	ab = 0
	goto n
}
func Fn21715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, k, l, n, f, o, e, p, q, r, s, g, h int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, d int32
	_ = D
	i = m.G0
	b = i - 16
	m.G0 = b
	c = Fn21473(m, l0, 8394642)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	f = Fn21476(m, n, 0, b+12, b+8, 4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = Fn27941(m, e, 0, p)
	a = m.M
	if q != 0 {
		goto f
	}
	g = 0
	h = Fn12033(m, e, 67108864, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, _consts[186]))
	m.T0[w].(func(*base.Module, int32))(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	if h != -1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if z&65536 != 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn21447(m, l0, 8568011, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn21714(m, l0, b, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 37
b:
	m.G0 = b + 16
	return d
a:
	return 0
d:
	d = 2
	goto b
e:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(l)
	d = 0
	goto b
f:
	r = *(*int32)(unsafe.Add(a, _consts[186]))
	m.T0[r].(func(*base.Module, int32))(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 3
	goto b
c:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(F)
	d = g
	goto b
}
func Fn21875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, j, b, k, f, g, l, c, n, h, o, p, q, r, s, t int32
	var u, i, v, w, x, y, z, A, d int32
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if k&1 != 0 {
		d = e
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		d = e
		goto d
	}
	g = Fn21326(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if 14 < uint32(c) {
		goto e
	}
	if int32(1)<<(uint(c)%32)&17480 == 0 {
		goto e
	}
	if l1 == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if n&8 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if h != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn21452(m, l1, l0, 9240896, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = Fn21798(m, l1, l2, g, 2, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
d:
	m.G0 = b + 32
	return d
a:
	return 0
e:
	if l1 == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if u&8 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if i != 0 {
		goto i
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn21452(m, l1, l0, 9242040, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = Fn21798(m, l1, l2, g, 1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto d
g:
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o <= 0 {
		goto b
	}
	goto h
i:
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if v <= 0 {
		goto c
	}
	goto f
	goto f
}
func Fn21933(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	_ = f
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if c == 0 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+442)))
	if e&32 != 0 {
		goto b
	}
	f = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	Fn21295(m, l0, l1, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn21295(m, l0, l1, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn21687(m, l1+180)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn21687(m, l1+168)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn21558(m, l1+184)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn21558(m, l1+172)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn21558(m, l1+28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn21687(m, l1+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	r = *(*int32)(unsafe.Add(a, _consts[186]))
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+432)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+436))
	u = *(*int32)(unsafe.Add(a, _consts[186]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+436)) = 0
	Fn22080(m, l1+272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn22080(m, l1+352)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	z = *(*int32)(unsafe.Add(a, _consts[186]))
	m.T0[z].(func(*base.Module, int32))(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = 0
	Fn21485(m, l1+44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn21687(m, l1+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn21687(m, l1+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn21687(m, l1+20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn21687(m, l1+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[186]))
	m.T0[G].(func(*base.Module, int32))(m, l1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return
	}
a:
	return
}
func Fn22192(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, q, g, c, h, d, r, s, t, e, u, i, j int32
	var v, k, w, x, y, l, n, z, A, B int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 33
	f = 8
	Fn22187(m, l0, b+f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	g = q << 24
	if 0 <= g {
		goto b
	}
	Fn22165(m, l0, 8844989)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	Fn22171(m, l0, 9237289)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22171(m, l0, 9236139)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 8
	d = int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(h)%32)) ^ base.I32_rotr(c, h)
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	e = 0
	u = Fn13275(m, e, e, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	j = 768
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if v&32 != 0 {
		goto e
	}
	k = base.B2i32(i&2048 == 0)
f:
	if k == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	x = Fn13275(m, w, b+12, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = x
g:
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
	if y < 0 {
		goto d
	}
	l = d & -538968097
	if (d&-1061101376^1077952576|(l-1094795585)|(1515870810-l))&-522133280 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 65
	n = 16
	m.G0 = b + n
	return t<<(uint(n)%32) | r | s<<8 | g
e:
	k = base.B2i32(i&j != j)
	goto f
}
func Fn22272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, o, e, f, g, B, p, q, h, i, j, d, C, r, D int32
	var s, E, t, F, u, k, v, w, l, n, x, G, y, z, A int32
	if l4 <= 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = c & 3
	e = l1
	f = l3
	g = l4
b:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(B+f<<2)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	h = 0
	if base.B2i32(uint32(c) < 4) == h {
		goto c
	}
	v = q
	w = h
d:
	l = v
	n = w + p
	x = o
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(G)
	y = 1
	z = x - y
	if z != 0 {
		l = b + l
		n = n + y
		x = z
		goto e
	}
f:
	A = 1
	if 2 <= g {
		e = e + 4
		f = f + A
		g = g - A
		goto b
	}
a:
	return
c:
	i = q
	j = h
g:
	d = j + p
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(C)
	r = b + i
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(D)
	s = b + r
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(E)
	t = b + s
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(F)
	u = b + t
	k = j + 4
	if c&-4 != k {
		i = u
		j = k
		goto g
	}
	if o == 0 {
		goto f
	}
	v = u
	w = k
	goto d
}
func Fn22503(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, n, o, p, q, r, s, t, u, v, w, x, y, h int32
	var z, A, B, C, c, d, e, f, g, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 16384)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 16384)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 16384)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	h = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 16384)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = 0
	d = -188139520
	e = -237801472
	f = 95850496
	g = 46223360
b:
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c+C))) = d >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(c+A))) = f
	*(*int32)(unsafe.Add(a, uint32(c+B))) = e >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(c+h))) = g
	j = c + 4
	if j != 16384 {
		c = j
		d = d + 91881
		e = e + 116130
		f = f - 46802
		g = g - 22554
		goto b
	}
	return
a:
	return
}
func Fn22595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, c, b, t, u, v, w, x, e, f, i, g, y, z, j, k int32
	var l, n, A, o, p, d, B, C, D, q, r, E, F, G, h, H int32
	var I, J, K int32
	s = m.G0
	c = s - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l5)))
	n = l4 + l<<2
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	p = l6 - l
	if uint32(o) < uint32(p) {
		goto b
	}
	d = p
c:
	B = base.B2i32(uint32(d) < 2)
	if B == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = D
e:
	if uint32(d) < 2 {
		goto f
	}
	r = 2
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.T0[F].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, E, c+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
	h = r
i:
	H = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = H + h
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I - h
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto j
	}
k:
	m.G0 = c + 16
	return
a:
	u = *(*int32)(unsafe.Add(a, uint32(l5)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v != 16 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e = x << 1
m:
	f = b + 56
	i = 1
	g = l4 + u<<2 + 0
n:
	if e != 0 {
		goto o
	}
p:
	j = 4
	k = i - 1
	if k != 0 {
		f = f + j
		i = k
		g = g + j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	h = 1
	goto i
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = w
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, y, z, e)
	goto p
b:
	d = o
	goto c
d:
	C = *(*int32)(unsafe.Add(a, uint32(n+4)))
	q = C
	goto e
f:
	r = d
	goto g
h:
	return
j:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = K + 1
	goto k
}
func Fn22613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var u, c, b, v, w, x, y, z, h, i, j, k, e, f, A, B int32
	var l, n, o, p, C, q, r, d, D, E, F, s, t, G, H, I int32
	var g, J, K, L, N int32
	u = m.G0
	c = u - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	p = l4 + o<<2
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = l6 - o
	if uint32(q) < uint32(r) {
		goto b
	}
	d = r
c:
	D = base.B2i32(uint32(d) < 2)
	if D == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = F
e:
	if uint32(d) < 2 {
		goto f
	}
	t = 2
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.T0[H].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, G, c+8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto h
	}
	g = t
i:
	J = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = J + g
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K - g
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto j
	}
k:
	m.G0 = c + 16
	return
a:
	w = *(*int32)(unsafe.Add(a, uint32(l5)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if x != 16 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = z << 1
m:
	i = 1
	j = h << (uint(i) % 32)
	k = i
	e = l4 + w<<2 + 0
	f = b + 56
n:
	if j != 0 {
		goto o
	}
p:
	l = 4
	n = k - 1
	if n != 0 {
		k = n
		e = e + l
		f = f + l
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	g = 1
	goto i
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h = y
	goto m
o:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, A, B, j)
	goto p
b:
	d = q
	goto c
d:
	E = *(*int32)(unsafe.Add(a, uint32(p+4)))
	s = E
	goto e
f:
	t = d
	goto g
h:
	return
j:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
	goto k
}
func Fn23063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, C, D, n, o, f, E, p, q, r, e, c, g int32
	var s, h, t, u, i, j, v, w, x, k, l, F, G, H, I, y int32
	var J, d, K, L int32
	_, _ = C, K
	z = m.G0
	b = z - 48
	m.G0 = b
	if l2 != 0 {
		goto c
	}
	n = l1
d:
	o = b + 42
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	E = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[188]))))
	if E <= 0 {
		d = o
		goto a
	}
	p = 1
	q = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[189]))))
	if q <= p {
		goto e
	}
	r = q
f:
	e = n
	c = o
	g = 0
	s = f
	h = 0
g:
	if base.B2i32(e == 0)&base.B2i32(uint32(r&255) <= uint32(h&255)) != 0 {
		d = c
		goto a
	}
	if g&255 != 3 {
		i = c
		j = g + 1
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s)+uint32(_consts[190]))))
	if t == 0 {
		i = c
		j = 4
		goto b
	}
	u = c - 2
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(t)
	i = u
	j = 1
b:
	v = b + 8
	w = 10
	x = base.I32_div_s(e, w)
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e - x*w
	k = i - 2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[191]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	H = F + G
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = base.I32_extend8_s(h + 1)
	J = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[188]))))
	if y < J {
		e = I
		c = k
		g = j
		s = l
		h = y
		goto g
	}
	d = k
a:
	K = Fn26628(m, l3, d, 0, 13-(d-(b+16))>>1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	m.G0 = b + 48
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A)+uint32(_consts[192]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(B)
	C = Fn26628(m, l3, b+16, 0, 1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		n = 0 - l1
		goto d
	}
h:
	return
e:
	r = p
	goto f
}
func Fn23293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, E, l, n, o, p, d, q, r, s, t, e, c, b, u, F int32
	var G, H, I, v, J, f, g, w, x, K, L, h int32
	var i, y, z, A, j, B, C, D int64
	k = 0
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k < E {
		h = k
		goto a
	}
	if l2 < 0 {
		goto d
	}
	if uint32(l2) < 13 {
		c = l1
		b = l2
		goto b
	}
	q = l1
	r = l2
	j = base.I64_extend_i32_s(l1)*12 + 17
e:
	B = base.I64_rem_s(j, int64(19))
	s = q + 1
	C = 12
	if B < 0 {
		goto f
	}
	D = C
g:
	if B < D {
		goto h
	}
	t = -13
i:
	e = t + r
	if 12 < uint32(e) {
		q = s
		r = e
		j = j + C
		goto e
	}
	c = s
	b = e
b:
	u = 1
	if uint32(b-u) <= uint32(u) {
		goto j
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b*3)+uint32(_consts[193]))))
	h = L
a:
	return h
d:
	l = l1
	n = l2
	i = base.I64_extend_i32_s(l1)*12 + 5
k:
	y = base.I64_rem_s(i, int64(19))
	z = 12
	o = l - 1
	if y < 0 {
		goto l
	}
	A = z
m:
	if y < A {
		goto n
	}
	p = 13
o:
	d = p + n
	if d < 0 {
		l = o
		n = d
		i = i - z
		goto k
	}
	c = o
	b = d
	goto b
l:
	A = -7
	goto m
n:
	p = 12
	goto o
f:
	D = -7
	goto g
h:
	t = -12
	goto i
j:
	F = Fn23294(m, c+1, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = Fn23294(m, c, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	v = 0
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v < J {
		h = v
		goto a
	}
	f = F - H
	if 380 < f {
		goto p
	}
	g = f
q:
	if g == 355 {
		goto r
	}
	w = 1
s:
	if g != 353 {
		goto t
	}
	x = 0
u:
	K = int32(*(*int8)(unsafe.Add(a, uint32(b*3+x)+uint32(_consts[193]))))
	return K
c:
	return 0
p:
	g = f - 30
	goto q
r:
	w = 2
	goto s
t:
	x = w
	goto u
}
func Fn23431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, p, d, g, e, q, r, s, b, t, h, i, u, f int32
	var j, k, v, w, l int32
	var x, y, z int64
	n = m.G0
	c = n - 16
	m.G0 = c
	o = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(o)
	p = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23903124
	d = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if g != 0 {
		goto c
	}
	e = 9355702
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e == 0 {
		goto e
	}
	q = Fn27955(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
f:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	r = Fn23432(m, c, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
h:
	m.G0 = c + 16
	return
c:
	e = g
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto f
a:
	return
g:
	b = Fn25405(m, 64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	goto h
i:
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(u)
	f = l1 + 20
	if f == h {
		goto k
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
	z = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
k:
	j = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = i << 2
	if k == 0 {
		goto b
	}
	base.MemoryCopy(m, j, f, k)
	goto b
}
func Fn23452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, aw, f, ax, D, ay, az, aA, aB, aC, E, g, d, h, aD, aE int32
	var F, aF, G, aG, H, r, aH, s, I, aI, J, aJ, t, aK, u, aL int32
	var K, aM, L, k, N, i, aN, j, aO, O, aP, aQ, P, aR, aS, Q int32
	var aT, aU, R, aV, aW, S, b, e, T, U, V, W, aX, aY, X, Y int32
	var v, aZ, a0, Z, aa, w, a1, x, l, a2, ab, ac, y, z, a3, a4 int32
	var ad, ae, af, ag, ah, ai, aj, a5, ak, n, A, a6, al, B, am, an int32
	var ao, ap, aq, a7, ar, o, C, a8, as, p, at, a9, ba, au, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, av, c int32
	q = 0
	aw = m.G0
	f = aw - 16
	m.G0 = f
	if l0 == l1 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = 4
	ay = *(*int32)(unsafe.Add(a, uint32(ax-D)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA-D)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if base.B2i32(az == aC) == 0 {
		c = q
		goto a
	}
	E = 112
	g = l0 + E
	d = l1 + E
	h = 0
	if g == d {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aD != aE {
		b = h
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if F&1 != 0 {
		goto k
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if G&1 != 0 {
		b = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = base.I32_extend16_s(F)
	if H < 0 {
		goto l
	}
	r = H >> 5
m:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = base.I32_extend16_s(G)
	if s < 0 {
		goto n
	}
	I = s >> 5
o:
	if r != I {
		b = h
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if s&2 != 0 {
		goto p
	}
	J = aI
q:
	aJ = Fn26659(m, l0+120, J, r)
	a = m.M
	if aJ == 0 {
		b = h
		goto b
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(g)+80))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if t != aK {
		b = h
		goto b
	}
	u = 1
	if t <= 0 {
		b = u
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+72))
	K = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+72))
	L = *(*int32)(unsafe.Add(a, uint32(aM)))
	if K == L {
		b = u
		goto b
	}
	k = 0
	N = t
s:
	i = k + K
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	j = k + L
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN != aO {
		goto t
	}
	O = 4
	aP = *(*int32)(unsafe.Add(a, uint32(i+O)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j+O)))
	if aP != aQ {
		goto u
	}
	P = 8
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(i+P))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(j+P))))
	if aR != aS {
		goto v
	}
	Q = 10
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(i+Q))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(j+Q))))
	if aT != aU {
		goto w
	}
	R = 12
	aV = *(*int32)(unsafe.Add(a, uint32(i+R)))
	aW = *(*int32)(unsafe.Add(a, uint32(j+R)))
	if aV != aW {
		goto x
	}
	S = N - 1
	if S != 0 {
		k = k + 16
		N = S
		goto s
	}
	b = u
b:
	e = b
c:
	if e == 0 {
		c = q
		goto a
	}
	T = 76
	U = l0 + T
	V = l1 + T
	W = 9355702
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	switch aX {
	case 0:
		v = W
		goto e
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = f + 16
	return c
d:
	c = 1
	goto a
j:
	e = 1
	goto c
k:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if aF&1 != 0 {
		goto r
	}
	b = h
	goto b
l:
	r = aG
	goto m
n:
	I = aH
	goto o
p:
	J = l1 + 126
	goto q
t:
	e = 0
	goto c
u:
	e = 0
	goto c
v:
	e = 0
	goto c
w:
	e = 0
	goto c
x:
	e = 0
	goto c
B:
	if base.B2i32(a1 == 0) == 0 {
		c = q
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	l = 0
	a2 = base.B2i32(x == l)
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	ac = base.B2i32(a2^base.B2i32(ab == l) == l)
	if x == l {
		c = ac
		goto a
	}
	if ab == 0 {
		c = ac
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(x)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	if z != a4 {
		c = y
		goto a
	}
	ad = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	if z <= 0 {
		goto d
	}
	ae = z
C:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	ag = f + 12
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = ah + 1
	aj = *(*int32)(unsafe.Add(a, uint32(af)+28))
	if aj <= ai {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	ak = 12
	n = a5 + ah*ak + ak
	A = ai
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 <= a6 {
		goto F
	}
	al = A + 1
	if al < aj {
		n = n + 12
		A = al
		goto E
	}
	B = 0
h:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	an = f + 8
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = ao + 1
	aq = *(*int32)(unsafe.Add(a, uint32(am)+28))
	if aq <= ap {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	ar = 12
	o = a7 + ao*ar + ar
	C = ap
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 <= a8 {
		goto I
	}
	as = C + 1
	if as < aq {
		o = o + 12
		C = as
		goto H
	}
	p = 0
i:
	at = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if at != a9 {
		c = y
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	au = Fn26376(m, ba, at)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+244))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+8))
	be = Fn26376(m, bc, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(au)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bi = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, au, be)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto f
	}
	if bi == 0 {
		c = y
		goto a
	}
	av = ae - 1
	if av != 0 {
		ae = av
		goto C
	}
	goto d
g:
	a1 = Fn27948(m, v, w)
	a = m.M
	goto B
J:
	w = l0 + 95
	goto g
e:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	switch aZ {
	case 0:
		w = W
		goto g
	case 1:
		goto J
	case 2:
		goto K
	default:
		goto A
	}
y:
	v = l1 + 95
	goto e
z:
	aY = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if X != 0 {
		goto L
	}
	Y = 9355702
M:
	v = Y
	goto e
L:
	Y = X
	goto M
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if Z != 0 {
		goto N
	}
	aa = 9355702
O:
	w = aa
	goto g
N:
	aa = Z
	goto O
D:
	B = 0
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(ag))) = A
	B = n
	goto h
G:
	p = 0
	goto i
I:
	*(*int32)(unsafe.Add(a, uint32(an))) = C
	p = o
	goto i
f:
	return 0
}
func Fn23525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, j, k, o, l, i, n, g, h, p, d, q, e, r, b int32
	_, _ = o, q
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto g
	}
	c = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	j = 48
	k = l2 + j
	if base.B2i32(uint32(c-j) <= 9)&base.B2i32(uint32(c) < uint32(k)) != 0 {
		goto c
	}
	o = base.B2i32(uint32(l2) < 11)
	if uint32(l2) < 11 {
		goto d
	}
	if c < 97 {
		goto d
	}
	if uint32(c) < uint32(l2+87) {
		goto c
	}
d:
	if uint32(l2) < 11 {
		goto e
	}
	if c < 65 {
		goto e
	}
	if uint32(c) < uint32(l2+55) {
		goto c
	}
e:
	e = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = base.B2i32(e == r)
a:
	return b
g:
	e = f + 1
	goto b
c:
	l = 1
	i = f + l
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i == n {
		b = l
		goto a
	}
	g = 0
	h = f + 2
	if h == n {
		b = g
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if p != l1 {
		b = g
		goto a
	}
	d = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(uint32(d-48) <= 9)&base.B2i32(uint32(d) < uint32(k)) != 0 {
		e = h
		goto b
	}
	q = base.B2i32(uint32(l2) < 11)
	if uint32(l2) < 11 {
		goto f
	}
	if d < 97 {
		goto f
	}
	if uint32(d) < uint32(l2+87) {
		e = h
		goto b
	}
f:
	if uint32(l2) < 11 {
		b = g
		goto a
	}
	if d < 65 {
		b = g
		goto a
	}
	if uint32(l2+55) <= uint32(d) {
		b = g
		goto a
	}
	e = h
	goto b
}
func Fn23602(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, d, e, k, l, n, o, p, q, r, f, s, g, t, h, i int32
	var u, b, c int32
	var v int64
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < j {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[194]))
	if l == 2 {
		goto b
	}
	n = Fn26496(m, 25704036)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	Fn23594(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[195])) = q
	Fn26497(m, 25704036)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = v
	t = *(*int32)(unsafe.Add(a, _consts[196]))
	b = t
g:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l0 + 37
	return
d:
	b = 23909362
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	d = l0 + 4
	e = 9355702
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	k = Fn27955(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	h = l0 + 4
	i = 9355702
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	u = Fn27955(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto d
b:
	f = *(*int32)(unsafe.Add(a, _consts[195]))
	if f <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto c
a:
	return
}
func Fn23888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, f, b, c, n, o, p, q, r, d, s, e, t, u, v, w int32
	var g, h, x, j, k, y, z, A int32
	var l, B int64
	_ = n
	i = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + -47
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_wrap_i64(int64(uint64(l) >> 32))
	n = Fn25397(m, f+-56, base.I32_wrap_i64(l), c, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c <= 34 {
		goto e
	}
	d = Fn25405(m, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = B
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 0 {
		goto g
	}
h:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	g = c
	h = d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g
	Fn23875(m, h, q, l0+60)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if j&1 != 0 {
		goto i
	}
	if j == 0 {
		goto b
	}
	k = 16
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if y != 0 {
		goto k
	}
d:
	m.G0 = b - -64
	return
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 34
	h = r
	goto c
f:
	g = c
	h = e
	goto c
g:
	Fn25407(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto h
i:
	k = 65808
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn23987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, q, b, r, s, t, h, u, i, j, v, w, c, x, y, z int32
	var d, A, B, C, D, E, F, G, H, I, J, K, k, e, L, N int32
	var l, n, f, O, o, P, Q, R, p, S, T, U, V, W int32
	_ = H
	g = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r <= g {
		goto d
	}
e:
	m.G0 = b + 16
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = s & 1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(t)
	if i < h {
		goto f
	}
	j = i >> 5
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + l2
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w <= 0 {
		goto a
	}
	c = g
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x-y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(z+c<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto i
	}
	e = c + 1
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e < L {
		c = e
		goto h
	}
a:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < N {
		goto k
	}
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if T != 0 {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+68)))
	if U&1 != 0 {
		V = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
		W = V ^ 1
		*(*uint8)(unsafe.Add(a, uint32(l3)+16)) = uint8(W)
	}
l:
	goto e
f:
	j = u
	goto g
b:
	return
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, b, l3, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < J {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E == K {
		goto m
	}
	k = 0
n:
	e = k
	goto j
m:
	k = c + 1
	goto n
k:
	l = 0
	n = l
	f = l
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(O+f)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	m.T0[Q].(func(*base.Module, int32, int32))(m, o, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	p = n + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p < S {
		n = p
		f = f + 4
		goto o
	}
	goto c
	goto c
}
func Fn24065(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, d, j, b, k, l, n, o, p, q, r, s, e, t, u int32
	var v, w, f, c, x, y int32
	var z, g int64
	var A float64
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto b
	}
	d = Fn25405(m, 160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
d:
	y = m.G0
	m.G0 = y + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	b = Fn24055(m, d, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 23919800
	if l0 != b {
		goto e
	}
f:
	goto d
e:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	l = *(*int32)(unsafe.Add(a, uint32(l0)+70))
	*(*int32)(unsafe.Add(a, uint32(b)+70)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(p)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+88)))
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if e != 0 {
		goto g
	}
	f = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(c)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(c)
	A = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = A
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+48))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
	goto h
}
func Fn24241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, c, p, q, d, r, s, e, t, u, v, f, w, g, x int32
	var y, h, z, i, A, j, B, C, k, D, l, b, E int32
	_, _, _ = p, r, t
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23927704
	c = 4
	p = Fn26640(m, l0+c, l1+c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 0
	d = 76
	r = Fn26640(m, l0+d, l1+d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 140
	t = Fn26640(m, l0+e, l1+e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+204)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(v)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = f
	if 0 < f {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if w == 0 {
		goto c
	}
	g = Fn25405(m, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	h = Fn24262(m, g, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 0 < i {
		b = i
		goto d
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if A == 0 {
		goto b
	}
	j = Fn25405(m, 212)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	k = Fn24241(m, j, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k
	l = *(*int32)(unsafe.Add(a, uint32(k)+208))
	if l <= 0 {
		goto b
	}
	b = l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = b
b:
	E = m.G0
	m.G0 = E + 32
	return l0
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	b = 7
	goto d
}
func Fn24359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, G, H, c, b, I, f, J, s, K, L, N, O, P, Q, g int32
	var R, t, S, T, U, u, V, W, X, v, Y, Z, h, aa, ab, e int32
	var ac, ad, ae, af, ag, ah, w, l, ai, aj, i, ak, x, n, o, al int32
	var am, an, d, y, z, ao, ap, A, aq, ar, j, B, C, as, at, D int32
	var au, E, k, av, F, aw, p, q int32
	r = 0
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r < G {
		q = r
		goto d
	}
	if l1&256 != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	x = ak + 60
	n = int32(uint32(l1) >> 13)
	o = 0
	if n < o {
		d = o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if al <= n {
		d = o
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+n<<2)))
	d = an
e:
	if d == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	z = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if z != 1 {
		goto j
	}
k:
	A = Fn24360(m, y, d, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = A
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ar == 15 {
		goto l
	}
	E = A
m:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	av = *(*int32)(unsafe.Add(a, uint32(k)+300))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = av
	F = int32(*(*uint16)(unsafe.Add(a, uint32(k)+240)))
	if F&17 != 0 {
		p = 0
		goto g
	}
	if F&2 != 0 {
		p = k + 242
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+252))
	p = aw
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = p
	q = E
d:
	return q
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	c = *(*int32)(unsafe.Add(a, uint32(H)+16))
	b = int32(uint32(l1) >> 13)
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I != 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		goto o
	}
	if 1114112 <= uint32(b) {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	if ac <= b {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	if b&2096128 == 55296 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(b)>>9)&8388604)))
	w = ah + int32(uint32(b)>>5)&63
s:
	l = 2
	ai = *(*int32)(unsafe.Add(a, uint32(e+w<<(uint(l)%32)+2176)))
	aj = *(*int32)(unsafe.Add(a, uint32(ag+ai<<(uint(l)%32)+b&31<<(uint(l)%32))))
	i = aj
a:
	return i
n:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b) <= 55295 {
		goto t
	}
	if uint32(b) <= 65535 {
		goto u
	}
	if 1114112 <= uint32(b) {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if N <= b {
		goto w
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>10)&4194302)+uint32(_consts[197]))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>4)&126+P<<1))))
	g = b&31 + Q<<2
b:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(f+g<<1))))
	i = R
	goto a
t:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>4)&268435454))))
	g = b&31 + J<<2
	goto b
u:
	if uint32(b) < 56320 {
		goto x
	}
	s = 0
y:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(f+s+int32(uint32(b)>>4)&268435454))))
	g = b&31 + K<<2
	goto b
x:
	s = 640
	goto y
v:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = L + 128
	goto b
w:
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g = O
	goto b
o:
	if uint32(b) <= 55295 {
		goto z
	}
	if uint32(b) <= 65535 {
		goto A
	}
	if 1114111 < uint32(b) {
		h = 128
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if W <= b {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(v+int32(uint32(b)>>10)&4194302)+uint32(_consts[197]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(v+int32(uint32(b)>>4)&126+Y<<1))))
	h = b&31 + Z<<2
c:
	aa = *(*int32)(unsafe.Add(a, uint32(t+h<<2)))
	i = aa
	goto a
z:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S+int32(uint32(b)>>4)&268435454))))
	h = b&31 + T<<2
	goto c
A:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b) < 56320 {
		goto C
	}
	u = 0
D:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U+u+int32(uint32(b)>>4)&268435454))))
	h = b&31 + V<<2
	goto c
C:
	u = 640
	goto D
B:
	X = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = X
	goto c
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = ab
	goto a
q:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<2-16)))
	i = af
	goto a
r:
	w = int32(uint32(b)>>5) + 320
	goto s
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	return 0
j:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+80))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+300))
	if ao == ap {
		q = z
		goto d
	}
	goto k
f:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(j)+240)))
	if B&1 != 0 {
		goto E
	}
	C = B & 30
F:
	*(*uint16)(unsafe.Add(a, uint32(j)+240)) = uint16(C)
	as = *(*int32)(unsafe.Add(a, uint32(j)+300))
	*(*int32)(unsafe.Add(a, uint32(j)+300)) = as + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	D = Fn24360(m, at, d, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = D
	E = D
	goto m
E:
	C = 2
	goto F
}
func Fn24395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var h, l, c, b, n, o, p, q, d, r, i, s, t, u, v, w int32
	var x, y, z, A, e int32
	var j, B, f, k, C, g int64
	h = 0
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h < l {
		e = h
		goto a
	}
	c = l0 + 472
	b = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if -1 <= b {
		goto g
	}
h:
	o = Fn27035(m, c, b+1, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto i
	}
	if o == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	d = q
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = d + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	*(*int64)(unsafe.Add(a, uint32(r+d<<3))) = base.I64_extend_i32_s(l2<<8) | (l3 | base.I64_extend_i32_s(l1)<<28)
j:
	i = 0
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i < s {
		e = i
		goto a
	}
	j = 0
	if l1 < 0 {
		f = j
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if t <= l1 {
		f = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	B = *(*int64)(unsafe.Add(a, uint32(u+l1<<3)))
	f = B & -268435201
b:
	if l1 < 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v <= l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w+l1<<3))) = f | base.I64_extend_i32_s(b<<8)
c:
	if l2 != 0 {
		goto l
	}
d:
	e = b
a:
	return e
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if b < n {
		d = b
		goto k
	}
	goto h
i:
	return 0
l:
	k = 0
	if l2 < 0 {
		g = k
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if x <= l2 {
		g = k
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	C = *(*int64)(unsafe.Add(a, uint32(y+l2<<3)))
	g = C & -281474708275201
e:
	if l2 < 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z <= l2 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(A+l2<<3))) = g | base.I64_extend_i32_s(b)<<28
f:
	goto d
	goto d
}
func Fn24570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, b int32
	c = 0
	if l0 == l1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	g = *(*int32)(unsafe.Add(a, uint32(f-d)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i-d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if h != k {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if l != n {
		b = c
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+100)))
	if e != o {
		b = c
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if p != q {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if r != s {
		b = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+68)))
	if t != u {
		b = c
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if v != w {
		b = c
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+70)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+70)))
	if x != y {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if z != A {
		b = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if B != C {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if D != E {
		b = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if F != G {
		b = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+85)))
	if H != I {
		b = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+86)))
	if J != K {
		b = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if L != N {
		b = c
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if O != P {
		b = c
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b = base.B2i32(Q == R)
a:
	return b
b:
	return 1
c:
	return 0
d:
	return 1
}
func Fn24588(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, p, q, r, s, t, b, u, v, w, x, y, z, A, B, C int32
	var g, c, h, i, D, d, j, E, F, G, e, k, H, I, J, l int32
	var K, n, L, o, N, O int32
	_, _, _, _ = s, x, z, B
	f = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23936404
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 16866
	s = Fn26647(m, l0+376)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if b != 0 {
		goto d
	}
e:
	x = Fn26647(m, l0+308)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26647(m, l0+244)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn27000(m, l0+220)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if 0 < g {
		goto f
	}
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if H != 0 {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n != 0 {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 0 {
		goto n
	}
b:
	O = m.G0
	m.G0 = O + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	c = 0
	h = g
	i = f
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	d = *(*int32)(unsafe.Add(a, uint32(D+c)))
	if d != 0 {
		goto p
	}
	e = h
q:
	k = i + 1
	if k < e {
		c = c + 4
		h = e
		i = k
		goto o
	}
	goto g
p:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto r
	}
s:
	Fn24872(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	e = G
	goto q
r:
	Fn26371(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto s
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	Fn25407(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto i
j:
	Fn26371(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
l:
	Fn26371(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
n:
	Fn26371(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, d, B, ab, C, e, D, q, ac, ad, k int32
	var ae, E, r, af, ag, f, l, F, s, G, ah, H, ai, aj, I, J int32
	var K, ak, g, al, am, an, L, N, t, u, v, O, n, P, ao, h int32
	var c, w, ap, Q, i, R, x, aq, ar, o, as, y, at, au, j, p int32
	var S, z, T, av, U, aw, ax, V, A int32
	W = m.G0
	b = W - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+44))
	m.T0[Y].(func(*base.Module, int32, int32, int32))(m, b+4, l2, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aa {
		goto d
	}
	d = b + 4
	B = 0
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab <= B {
		J = B
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = 0
	r = *(*int32)(unsafe.Add(a, uint32(ae+E)))
	if E <= r {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = k
	l = ag + r&2147483647
b:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+0)))
	I = aj
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = I
	J = 1
h:
	if J == 0 {
		goto d
	}
	K = 0
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ak {
		n = -1
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if al != 115 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if am != 101 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if an != 116 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if L == 0 {
		goto a
	}
	N = 0
	t = L
	u = g + 4
n:
	if 9 < uint32((t-48)&255) {
		goto a
	}
	v = N*10 + t&255 - 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O != 0 {
		N = v
		t = O
		u = u + 1
		goto n
	}
	if v != 0 {
		n = v
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	n = -1
e:
	P = *(*int32)(unsafe.Add(a, _consts[201]))
	ao = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if ao < n {
		goto o
	}
p:
	h = b + 4
	c = K + 1
	w = 0
	if c < w {
		A = w
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ap <= c {
		A = w
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q != 0 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = *(*int32)(unsafe.Add(a, uint32(as+c<<2)))
	if 0 <= y {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)+12))
	j = o
	p = au + y&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = p
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if S != 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+c<<2)))
	V = ax
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = V
	A = 1
f:
	if A != 0 {
		K = c
		goto m
	}
d:
	m.G0 = b + 32
	return
g:
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(C+0))))
	if !(q < D) {
		ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = e
		l = ad + q - D
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = e
	l = ac + q
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = k
	l = af + r
	goto b
k:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(F+0))))
	G = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if G <= s {
		goto u
	}
	H = s
v:
	I = H | 1610612736
	goto l
u:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+28))
	H = ah + (s - G)
	goto v
o:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = n
	goto p
q:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(i)+20))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(Q+c<<1))))
	if !(x < R) {
		ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		p = ar + x - R
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	p = aq + x
	goto c
r:
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	j = o
	p = at + y
	goto c
s:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(S+c<<1))))
	T = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if T <= z {
		goto w
	}
	U = z
x:
	V = U | 1610612736
	goto t
w:
	av = *(*int32)(unsafe.Add(a, uint32(j)+28))
	U = av + (z - T)
	goto x
}
func Fn24719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, b, p, q, r, J, h, K, s, e, f, t, L, i, g, j int32
	var u, v, w, c, N, x, O, k, l, y, z, n, A, o, B, C int32
	var D, E, F, d, P, Q, R, S, T, U, G, H, V, W, X, Y int32
	var Z, aa, ab, ac int32
	_, _ = P, ab
	I = m.G0
	b = I - 32
	m.G0 = b
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if p&1 != 0 {
		goto d
	}
	q = p & 30
e:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(q)
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(r)
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r < J {
		goto a
	}
	h = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if s < h {
		goto f
	}
	e = s >> 5
g:
	f = 11
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if t&1 != 0 {
		d = 255
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = base.I32_extend16_s(t)
	if i < 0 {
		goto h
	}
	g = i >> 5
i:
	if h < g {
		goto j
	}
	j = g
k:
	u = g - j
	if e < u {
		goto l
	}
	v = u
m:
	w = 0
	if w <= e {
		goto n
	}
	c = w
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = 23938544
	O = base.B2i32(c < f)
	k = base.B2i32(f < c) - O
	if c < f {
		goto p
	}
	l = f
q:
	if l <= 0 {
		d = k
		goto b
	}
	if i&2 != 0 {
		goto r
	}
	y = N
s:
	z = j<<1 + y
	if z == x {
		d = k
		goto b
	}
	n = z
	A = l + 1
	o = x
t:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if B == C {
		goto u
	}
	d = int32(uint32(B-C)>>15) | 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23938544
	if base.I32_extend8_s(d) == 0 {
		goto v
	}
	Fn25323(m, l0, l1, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	if T <= 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if G&1 != 0 {
		goto x
	}
	H = G & 30
y:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(H)
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < V {
		goto a
	}
	W = Fn24700(m, l0, b+28, b+24, b+20, b+16)
	a = m.M
	if W != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
a:
	m.G0 = b + 32
	return l1
d:
	q = 2
	goto e
f:
	e = K
	goto g
h:
	g = L
	goto i
j:
	j = h
	goto k
l:
	v = e
	goto m
n:
	c = v
	goto o
p:
	l = c
	goto q
r:
	y = l0 + 6
	goto s
u:
	D = 2
	E = 1
	F = A - E
	if E < F {
		n = n + D
		A = F
		o = o + D
		goto t
	}
	d = k
	goto b
v:
	P = Fn26654(m, l1, l0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = 0
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(R)
		goto a
	}
c:
	return 0
w:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(U)
	goto a
x:
	H = 2
	goto y
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = Fn24701(m, X, Y, Z, int32(uint32(aa)>>31), l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn24731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, P, c, q, Q, r, d, R, s, h, S, t, e, i, u, T int32
	var j, v, w, x, k, y, f, U, z, A, g, B, V, W, C, D int32
	var X, l, E, F, G, n, H, Y, I, J, Z, K, aa, ab, L, ac int32
	var ad, o, N, ae, p, O int32
	_, _, _ = V, aa, ac
	b = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	q = 39
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if r < b {
		goto e
	}
	d = r >> 5
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if s&2 != 0 {
		goto g
	}
	h = R
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = base.I32_extend16_s(s)
	if t < 0 {
		goto i
	}
	e = t >> 5
j:
	if b < e {
		goto k
	}
	i = e
l:
	u = 0
	T = m.G0
	j = T - 16
	m.G0 = j
	*(*uint16)(unsafe.Add(a, uint32(j)+14)) = uint16(q)
	v = e - i
	if d < v {
		goto m
	}
	w = v
n:
	x = 0
	if x <= d {
		goto o
	}
	k = x
p:
	if k <= 0 {
		g = u
		goto a
	}
	y = k << 1
	f = h + i<<1
q:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if q == U {
		goto r
	}
	z = 2
	A = y - z
	if A != 0 {
		y = A
		f = f + z
		goto q
	}
	g = u
a:
	m.G0 = j + 16
	if g != 0 {
		goto s
	}
	B = -1
t:
	if B < 0 {
		goto u
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if C&1 != 0 {
		goto v
	}
	D = C & 30
w:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(D)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l < 0 {
		goto x
	}
	E = l >> 5
y:
	if E <= 0 {
		goto b
	}
	F = l
	G = b
	n = b
	H = b
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F&2 != 0 {
		goto A
	}
	I = Y
B:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I+n))))
	if J == 39 {
		goto C
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(J)
	L = 0
	ac = Fn26628(m, l1, c+14, L, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	o = L
d:
	N = H + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if p < 0 {
		goto D
	}
	O = p >> 5
E:
	if N < O {
		F = p
		G = o
		n = n + 2
		H = N
		goto z
	}
b:
	m.G0 = c + 16
	return
e:
	d = Q
	goto f
g:
	h = l0 + 6
	goto h
i:
	e = S
	goto j
k:
	i = b
	goto l
m:
	w = d
	goto n
o:
	k = w
	goto p
r:
	g = f
	goto a
s:
	B = (g - h) >> 1
	goto t
u:
	V = Fn26641(m, l1, l0, 0)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto b
	}
c:
	return
v:
	D = 2
	goto w
x:
	E = X
	goto y
A:
	I = l0 + 6
	goto B
C:
	if G == 0 {
		o = 1
		goto d
	}
	Z = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(Z)
	K = 0
	aa = Fn26628(m, l1, c+12, K, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	o = K
	goto d
D:
	O = ae
	goto E
}
func Fn24740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32) {
	a := m.M
	var r, b, s, t, u, v, k, w, h, x, y, z, e, c, A, i int32
	var B, f, l, n, C, D, E, F, G, H, I, d, J, j, K, g int32
	var o, p, L, N, O, P, Q, R, S, T, q int32
	_, _, _, _ = E, G, O, Q
	r = m.G0
	b = r - 96
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+40))
	k = m.T0[v].(func(*base.Module, int32, float64, int32) int32)(m, l1, l4, b+92)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = Fn25324(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
e:
	Fn26629(m, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
c:
	Fn26629(m, l5)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if k != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	d = b + 28
	J = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	j = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if j == 0 {
		goto h
	}
	g = Fn26892(m, j)
	a = m.M
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if g <= 1023 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	p = o | -32
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g + 1
k:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+48))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, e, d, l2, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn26647(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
l:
	if l6 == 0 {
		goto b
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+4)))
	if uint32(T) < 32 {
		goto b
	}
	if k != 0 {
		goto m
	}
	q = 1
n:
	*(*int32)(unsafe.Add(a, uint32(l6))) = q
	goto b
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if y <= 0 {
		goto f
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = b + 28
	A = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	i = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if i == 0 {
		goto o
	}
	f = Fn26892(m, i)
	a = m.M
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if f <= 1023 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	n = l | -32
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 1
r:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+48))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, e, c, l3, l4, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26647(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	goto l
o:
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(B)
	goto r
p:
	n = l&31 | f<<5
	goto q
h:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(K)
	goto k
i:
	p = o&31 | g<<5
	goto j
m:
	q = 2
	goto n
}
func Fn25300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, o, p, q, r, s, t, d, e, b, f, u, v, w, x, y int32
	var g, h, i, z, A, j, k, c, B, C, D, E, l, F, G, H int32
	var I int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < p {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+32))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e < d {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if b < e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f < b {
		goto b
	}
	if f <= s {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
g:
	I = m.G0
	m.G0 = I + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto g
a:
	return
f:
	if l3 != 0 {
		goto h
	}
	c = b
i:
	if 0 < c {
		goto j
	}
d:
	l = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+48))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1, l2, l, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.T0[v].(func(*base.Module, int32, int32, int32, int32))(m, l1, b, b, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if g < 0 {
		goto k
	}
	h = g >> 5
l:
	i = x + h
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = i
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if j < 0 {
		goto m
	}
	k = j >> 5
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = z + k
	c = i
	goto i
k:
	h = y
	goto l
m:
	k = A
	goto n
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l1, c-1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D&64512 == 55296 {
		goto c
	}
	goto d
	goto d
}
func Fn25375(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, h, q, r, s, i, t, f, u, c, g, j, b, d, v int32
	var w, x, k, e, y, z, l, n, A, B, C, D, E, F, G, H int32
	var I, J int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	m.T0[r].(func(*base.Module, int32, int32))(m, h, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if i == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = f + u
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if g < c {
		goto d
	}
	l = g
	n = i
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, n+(l-c), t, f)
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+48))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+60))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l1, C+E-1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	J = m.G0
	m.G0 = J + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	j = g
f:
	b = j << 1
	if b <= c {
		j = b
		goto f
	}
	d = Fn25405(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if e != 0 {
		goto h
	}
i:
	Fn25407(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = d
	l = b
	n = d
	goto e
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn25407(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	base.MemoryCopy(m, d+(b-e), k+(y-e), e)
	goto i
}
func Fn25629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, b, B, C, n, D, f, E, o, p, F, q, G, r, s, H int32
	var I, J, t, u, K, L, N, v, c, O, g, h, P, w, d, Q int32
	var e, i, R, k, l, x, j, y, S int32
	var z int64
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < B {
		goto f
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if n&17 != 0 {
		goto c
	}
	if l1 == l2 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n&2 != 0 {
		goto g
	}
	f = D
h:
	if f != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	Fn26629(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return l2
f:
	Fn26629(m, l2)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	return 0
i:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if o&1 != 0 {
		goto j
	}
	p = o & 30
k:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(p)
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = z
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(q)
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if r < q {
		goto l
	}
	s = r >> 5
m:
	H = Fn25670(m, b+12, s, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto n
	}
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if v == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = (O - v) >> 1
	if g < -1 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if h&16 == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = h & 2
	if w != 0 {
		goto p
	}
	d = P
q:
	if g == -1 {
		goto r
	}
	if g < d {
		goto s
	}
	x = d
t:
	j = x
u:
	if j <= 1023 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	y = h | -32
w:
	S = y & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(S)
d:
	goto b
g:
	f = l1 + 6
	goto h
j:
	p = 2
	goto k
l:
	s = G
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if t < 0 {
		goto x
	}
	u = t >> 5
y:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+72))
	m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, f, f+u<<1, b+12, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto o
x:
	u = J
	goto y
p:
	d = 29
	goto q
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w != 0 {
		goto z
	}
	e = Q
A:
	if d <= 0 {
		l = e
		goto e
	}
	i = e
B:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if R == 0 {
		l = i
		goto e
	}
	k = i + 2
	if uint32(k) < uint32(e+d<<1) {
		i = k
		goto B
	}
	l = k
e:
	j = (l - e) >> 1
	goto u
z:
	e = c + 6
	goto A
s:
	x = g
	goto t
v:
	y = h&31 | j<<5
	goto w
}
func Fn25676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, d, E, F, G, b, H, r, s, c, g, I, t, e, J, f int32
	var h, K, k, l, u, i, v, L, n, w, N, O, o, p, x, j int32
	var P, y, z, Q, R, A, B, C, S, T, D, U int32
	if l1 != l2 {
		goto d
	}
e:
	return 1
d:
	q = l2 - l1
	d = q >> 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d <= E {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = H - r
	c = s >> 1
	if c < -1 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if g&16 == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = g & 2
	if t != 0 {
		goto g
	}
	e = I
h:
	if c == -1 {
		goto i
	}
	if c < e {
		goto j
	}
	u = e
k:
	i = u
l:
	if i <= 1023 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	v = g | -32
n:
	L = v & 65519
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(L)
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = d + c
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if O&2 != 0 {
		goto o
	}
	o = N << 1
p:
	if o < w {
		goto q
	}
	p = o
r:
	if p <= 256 {
		goto s
	}
	x = p
t:
	j = Fn26651(m, n, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	if j == 0 {
		goto v
	}
	y = j + s
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + (G - r)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)+12))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if R&2 != 0 {
		goto w
	}
	A = Q
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A - c
	B = y
y:
	if d <= 0 {
		goto b
	}
	C = d << 1
	if C == 0 {
		goto b
	}
	base.MemoryCopy(m, B, l1, C)
b:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = T + q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U - d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	goto e
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = F
	goto y
g:
	e = 29
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t != 0 {
		goto z
	}
	f = J
A:
	if e <= 0 {
		l = f
		goto c
	}
	h = f
B:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if K == 0 {
		l = h
		goto c
	}
	k = h + 2
	if uint32(k) < uint32(f+e<<1) {
		h = k
		goto B
	}
	l = k
c:
	i = (l - f) >> 1
	goto l
z:
	f = b + 6
	goto A
j:
	u = c
	goto k
m:
	v = g&31 | i<<5
	goto n
o:
	o = 58
	goto p
q:
	p = w
	goto r
s:
	x = 256
	goto t
u:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return 0
w:
	A = 29
	goto x
}
func Fn25988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, r, c, h, i, B, C, D, E, b, s, j, k, F int32
	var G, H, I, d, e, t, l, f, u, n, J, K, L, N, o, p int32
	var O, P, Q, R, q, v, w, g, x, S int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		goto e
	}
	x = l1
f:
	S = m.G0
	m.G0 = S + 32
	return x
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	r = l0 + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = c - 1
	i = *(*int32)(unsafe.Add(a, uint32(r+h<<2)))
	if i != 0 {
		goto g
	}
	b = l1
h:
	if c < 2 {
		g = b
		goto b
	}
	if h&1 == 0 {
		d = b
		e = h
		goto c
	}
	s = 2
	j = c - s
	k = *(*int32)(unsafe.Add(a, uint32(r+j<<(uint(s)%32))))
	if k == 0 {
		d = b
		e = j
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, k, b-1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
	e = j
c:
	if c == 2 {
		g = d
		goto b
	}
	t = 2
	l = d
	f = e<<(uint(t)%32) + l0 + 12
	u = e + t
i:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n != 0 {
		goto j
	}
	o = l
k:
	p = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if p != 0 {
		goto l
	}
	q = o
m:
	v = 2
	w = u - v
	if v < w {
		l = q
		f = f - 8
		u = w
		goto i
	}
	g = q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	x = g
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, i, l1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		b = D
		goto h
	}
a:
	return 0
j:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, n, l-1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = L
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, p, o-1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = Q
	goto m
}
func Fn26402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int64
	var u, b, c int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	if l1 == 0 {
		goto a
	}
	if l2 < -1 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, _consts[210]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	e = *(*int64)(unsafe.Add(a, _consts[211]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = e
	f = *(*int64)(unsafe.Add(a, _consts[212]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = f
	g = *(*int64)(unsafe.Add(a, _consts[213]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = g
	h = *(*int64)(unsafe.Add(a, _consts[214]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h
	i = *(*int64)(unsafe.Add(a, _consts[215]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i
	j = *(*int64)(unsafe.Add(a, _consts[216]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
	k = *(*int64)(unsafe.Add(a, _consts[217]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if l2 < 0 {
		goto d
	}
	b = l2
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	if 2 <= b {
		goto f
	}
	c = b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	return
a:
	l = *(*int64)(unsafe.Add(a, _consts[202]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = l
	n = *(*int64)(unsafe.Add(a, _consts[203]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = n
	o = *(*int64)(unsafe.Add(a, _consts[204]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = o
	p = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
	q = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
	r = *(*int64)(unsafe.Add(a, _consts[207]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[208]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, _consts[209]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto c
d:
	u = Fn27955(m, l1)
	a = m.M
	b = u
	goto e
f:
	c = -1
	goto g
}
func Fn26739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, a int32
	if l1 < 178 {
		goto b
	}
	b = 1
	if uint32(l1) < 180 {
		a = b
		goto a
	}
	if uint32(l1) < 185 {
		goto b
	}
	if l1 == 185 {
		a = b
		goto a
	}
	if uint32(l1) < 8304 {
		goto b
	}
	if l1 == 8304 {
		a = b
		goto a
	}
	if uint32(l1) < 8308 {
		goto b
	}
	if uint32(l1) < 8319 {
		a = b
		goto a
	}
	if l1 == 8319 {
		goto b
	}
	if uint32(l1) < 8335 {
		a = b
		goto a
	}
	if uint32(l1) < 8706 {
		goto b
	}
	if l1 <= 120596 {
		goto c
	}
	if l1 <= 120686 {
		goto d
	}
	if l1 <= 120744 {
		goto e
	}
	if l1 == 120745 {
		a = b
		goto a
	}
	if l1 == 120771 {
		a = b
		goto a
	}
b:
	a = 0
a:
	return a
c:
	if l1 <= 120512 {
		goto f
	}
	if l1 == 120513 {
		a = b
		goto a
	}
	if l1 == 120539 {
		a = b
		goto a
	}
	if l1 != 120571 {
		goto b
	}
	a = b
	goto a
f:
	c = l1 - 8706
	if 28 < uint32(c) {
		goto b
	}
	if int32(1)<<(uint(c)%32)&268435489 == 0 {
		goto b
	}
	a = b
	goto a
d:
	if l1 == 120597 {
		a = b
		goto a
	}
	if l1 == 120629 {
		a = b
		goto a
	}
	if l1 != 120655 {
		goto b
	}
	a = b
	goto a
e:
	if l1 == 120687 {
		a = b
		goto a
	}
	if l1 != 120713 {
		goto b
	}
	a = b
	goto a
}
func Fn26779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Z, h, aa, ab, i, n, y, ac, l, j, o, ad, z, ae, af int32
	var ag, A, ah, p, B, ai, C, f, D, aj, E, ak, al, am, an, ao int32
	var ap, aq, b, g, e, k, F, G, q, H, r, I, s, ar, J, as int32
	var at, K, L, N, O, t, au, av, P, Q, u, R, aw, S, T, U int32
	var V, W, v, ax, X, Y, ay, d, w, az, aA, aB, aC, aD, aE, c int32
	x = 0
	Z = m.G0
	h = Z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	if l3 == x {
		c = l2
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aa {
		c = l2
		goto a
	}
	if l0 == 0 {
		goto g
	}
	if l1 < 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ab <= l1 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n = int32(uint32(i) >> 28)
	if 14 < uint32(n) {
		c = l2
		goto a
	}
	y = int32(1) << (uint(n) % 32)
	if y&16579 == 0 {
		goto h
	}
	ao = Fn26768(m, l2, l0, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	c = ao
a:
	m.G0 = h + 16
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	c = l2
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	c = l2
	goto a
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = aq + 20
	g = h + 12
	e = -1
	if l1 < 0 {
		d = e
		goto b
	}
	k = i & 268435455
	switch int32(uint32(i)>>28) - 2 {
	case 0:
		goto j
	default:
		d = e
	case 2:
		goto k
	case 3:
		goto l
	}
b:
	w = d
f:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = Fn26781(m, az, w, aA, l1, aB, aC, 0, l2, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	c = aD
	goto a
h:
	if y&52 != 0 {
		goto i
	}
	if int32(1)<<(uint(n)%32)&768 == 0 {
		c = l2
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = ac + 20
	j = -1
	if l1 < 0 {
		f = j
		goto c
	}
	o = i & 268435455
	switch int32(uint32(i)>>28) - 8 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		f = j
	}
c:
	D = f
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = Fn26781(m, aj, D, E, l1, ak, al, E, l2, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	c = am
	goto a
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+8))
	A = ag + o<<1
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if uint32(ah) <= uint32(l1) {
		f = j
		goto c
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(A+l1<<1)+2)))
	B = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if B <= p {
		goto p
	}
	C = p
q:
	f = C | 1610612736
	goto c
m:
	if o == 0 {
		f = j
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = ad + o<<2
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if ae <= l1 {
		f = j
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(z+l1<<2)+4))
	D = af
	goto o
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+28))
	C = ai + (p - B)
	goto q
d:
	return 0
k:
	if k == 0 {
		d = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = T + k<<2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V <= l1 {
		d = e
		goto b
	}
	W = U + 4
	if g != 0 {
		goto r
	}
s:
	Y = 2
	ay = *(*int32)(unsafe.Add(a, uint32(W+V<<(uint(Y)%32)+l1<<(uint(Y)%32))))
	d = ay
	goto b
l:
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = at + k<<1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if uint32(L) <= uint32(l1) {
		d = e
		goto b
	}
	N = K + 2
	if g != 0 {
		goto t
	}
u:
	Q = 1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(N+l1<<(uint(Q)%32)+L<<(uint(Q)%32)))))
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R <= u {
		goto v
	}
	S = u
w:
	w = S | 1610612736
	goto f
j:
	if k == 0 {
		d = e
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = F + k<<2
	q = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if uint32(q) <= uint32(l1) {
		d = e
		goto b
	}
	H = G + 2
	r = 1
	if g != 0 {
		goto x
	}
y:
	as = *(*int32)(unsafe.Add(a, uint32(H+q<<(uint(r)%32)+(q^-1)&r<<(uint(r)%32)+l1<<2)))
	w = as
	goto f
x:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(H+l1<<1))))
	if s < I {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = ar + s - I
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	goto y
z:
	J = s + F
	goto A
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(N+l1<<1))))
	if t < O {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = av + t - O
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	goto u
B:
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = au + t
	goto C
v:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	S = aw + (u - R)
	goto w
r:
	v = *(*int32)(unsafe.Add(a, uint32(W+l1<<2)))
	if 0 <= v {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = ax + v&2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	goto s
D:
	X = v + T
	goto E
}
func Fn26929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, g, c, o, p, h, q, f, r, i, d int32
	var e int64
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if k&1 == 0 {
		goto a
	}
	b = Fn26926(m, l0, 0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n <= 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return l0
a:
	c = Fn26926(m, l0, 0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p <= 0 {
		goto f
	}
g:
	return c
b:
	return 0
d:
	g = 24328468
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24328472
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 24328404
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if h&17 != 0 {
		f = 0
		goto c
	}
	if h&2 != 0 {
		f = l1 + 6
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = q
c:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if i < 0 {
		goto h
	}
	d = i >> 5
i:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_s(d)
	goto g
h:
	d = r
	goto i
}
func Fn27197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, G, c, H, I, b, J, K, L, N, l, n, e, h, i, o int32
	var t, u, v, p, f, w, O, P, x, y, q, r, g, j, k, s int32
	var z, A, B, C, D, Q, E, d int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	c = *(*int32)(unsafe.Add(a, uint32(F+G*20)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	if c != 0 {
		goto e
	}
f:
	Fn27161(m, l0, 8931235, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	return -1
g:
	b = Fn27977(m, l2+1)
	a = m.M
	if b == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
j:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+b))) = uint8(K)
	L = Fn27955(m, b)
	a = m.M
	if L != l2 {
		goto k
	}
	l = b
	n = c
l:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if e == h {
		t = e
		goto c
	}
	if uint32((e-65)&255) < 26 {
		goto m
	}
	i = e
n:
	if uint32((h-65)&255) < 26 {
		goto o
	}
	o = h
p:
	if i == o {
		t = i
		goto c
	}
	v = i - o
q:
	if v == 0 {
		goto r
	}
	p = Fn27955(m, b)
	a = m.M
	f = 0
	w = Fn27955(m, c)
	a = m.M
	if p < 3 {
		d = f
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if O != 42 {
		d = f
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if P != 46 {
		d = f
		goto a
	}
	if w < p {
		d = f
		goto a
	}
	x = 1
	y = w + c - p
	q = b + x
	r = y + x
s:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if g == j {
		z = g
		goto d
	}
	if uint32((g-65)&255) < 26 {
		goto t
	}
	k = g
u:
	if uint32((j-65)&255) < 26 {
		goto v
	}
	s = j
w:
	if k == s {
		z = k
		goto d
	}
	B = k - s
x:
	if B != 0 {
		d = f
		goto a
	}
	C = 46
	D = Fn27947(m, c, C)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if Q == C {
		goto y
	}
	E = 0
z:
	d = base.B2i32(uint32(y) <= uint32(E))
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return d
e:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if H != 0 {
		goto g
	}
	goto f
b:
	return 0
h:
	Fn27161(m, l0, 8397341, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	return -1
i:
	base.MemoryCopy(m, b, l1, l2)
	goto j
k:
	Fn27978(m, b)
	a = m.M
	Fn27161(m, l0, 8710020, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	return -1
A:
	v = 0
	goto q
c:
	u = 1
	if t != 0 {
		l = l + u
		n = n + u
		goto l
	}
	goto A
m:
	i = e | 32
	goto n
o:
	o = h | 32
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return 1
B:
	B = 0
	goto x
d:
	A = 1
	if z != 0 {
		q = q + A
		r = r + A
		goto s
	}
	goto B
t:
	k = g | 32
	goto u
v:
	s = j | 32
	goto w
y:
	E = D
	goto z
}
func Fn27212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, b, e, j, k, h, l, n, o, p, q, r, s, t, u int32
	var v, f, g, w, x, y, c int32
	d = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == d {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		c = d
		goto a
	}
	if e != 1 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o != 0 {
		goto f
	}
	if l2 != 1 {
		goto g
	}
	v = Fn27955(m, l1)
	a = m.M
	f = v + 1
	g = Fn27977(m, f)
	a = m.M
	if g == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, g, l1, f)
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	c = d
a:
	m.G0 = b + 48
	return c
d:
	Fn27192(m, l0+4, 8491407, 0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
		c = 23
		goto a
	}
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Fn27192(m, l0+4, 8753738, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	c = 23
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	Fn27192(m, l0+4, 8908904, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	c = 23
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn27192(m, l0+4, 8757238, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	c = 23
	goto a
h:
	c = 16
	goto a
}
func Fn27261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, c, e, d, f, v, o, w, p, x, y, q, z, r int32
	var A, i, j, k, s, t, u, g, h int32
	l = 0
	if l2 <= l {
		goto c
	}
	b = l0
	c = l1
	e = l2
	d = l
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch f - 142 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if f == 0 {
		g = c
		h = d
		goto a
	}
	if base.I32_extend8_s(f) < 0 {
		goto g
	}
	i = f
	j = -1
	k = b + 1
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	s = d + 1
	t = c + 4
	u = e + j
	if 0 < u {
		b = k
		c = t
		e = u
		d = s
		goto d
	}
	g = t
	h = s
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	return h
c:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	return n
f:
	if uint32(e) < 3 {
		g = c
		h = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	q = y<<8 | 9371648
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	i = q | z
	j = -3
	k = b + 3
	goto b
e:
	if uint32(e) < 4 {
		g = c
		h = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	o = v<<16 | -1912602624
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	p = w<<8 | o
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	i = p | x
	j = -4
	k = b + 4
	goto b
g:
	if e == 1 {
		g = c
		h = d
		goto a
	}
	r = f << 8
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	i = r | A
	j = -2
	k = b + 2
	goto b
}
func Fn27699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, e, d, j, k, f, b int32
	var g, h int64
	i = m.G0
	c = i - 32
	m.G0 = c
	switch l1 - 1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	case 6, 7, 8:
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	return b
f:
	*(*int32)(unsafe.Add(a, _consts[61])) = 58
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = m.Wasi_snapshot_preview1.Fd_fdstat_set_flags(m, l0, j&4095)
	a = m.M
	f = k & 65535
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = f
	goto b
d:
	e = Fn27714(m, l0, c+8)
	a = m.M
	if e != 0 {
		goto h
	}
	g = *(*int64)(unsafe.Add(a, uint32(c)+16))
	h = g & 64
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if g&16386 != 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
	b = d | 134217728
	goto a
c:
	b = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, _consts[61])) = e
	goto b
i:
	if h == 0 {
		b = d | 67108864
		goto a
	}
	b = d | 335544320
	goto a
j:
	b = d | 268435456
	goto a
g:
	b = 0
	goto a
}
func Fn27725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, e, f, g, h, i, p, q, j, r, c int32
	var d, k, l, n int64
	o = m.G0
	b = o - 32
	m.G0 = b
	e = int32(uint32(l2)>>25) & 15
	if uint32(e) <= 10 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[61])) = 28
	c = -1
a:
	m.G0 = b + 32
	return c
b:
	g = Fn27714(m, l0, b+8)
	a = m.M
	if g != 0 {
		goto e
	}
	h = -1
	i = 4095
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	p = Fn27955(m, l1)
	a = m.M
	q = m.Wasi_snapshot_preview1.Path_open(m, l0, int32(uint32(l2^h)>>24)&1, l1, p, int32(uint32(l2)>>12)&i, l&n, n, l2&i, b+4)
	a = m.M
	j = q & 65535
	if j != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = r
	goto a
g:
	if l2&67108864 != 0 {
		goto h
	}
	d = -4211012
i:
	if l2&268435456 != 0 {
		goto j
	}
	k = d
k:
	l = k
	goto b
c:
	f = int32(1) << (uint(e) % 32)
	if f&1284 != 0 {
		goto g
	}
	if f&18 != 0 {
		l = -4211012
		goto b
	}
	goto d
h:
	d = -4194626
	goto i
j:
	k = d | 4194625
	goto k
e:
	*(*int32)(unsafe.Add(a, _consts[61])) = g
	c = -1
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[61])) = j
	c = h
	goto a
}
