//go:build !arm64 && !amd64

package p174

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p173"
	"unsafe"
)

func Fn145(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, y, c, z, d, b, A, i, e, B, o, C, j, k, p int32
	var q, r, f, s, g, t, D, h, u, E, F, G, H, l, I, J int32
	var K, v, L, w, N, O, P, Q, R, S int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if v != 0 {
		goto i
	}
	w = L
j:
	N = Fn9569(m, l1, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto k
	}
l:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		h = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		h = i
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto m
	}
	r = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto n
	}
	g = s
b:
	t = g
o:
	if t == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	h = D
c:
	u = h - 8
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if E != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn146(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
p:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	l = H
	goto f
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = C
	k = o - 1
r:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto r
	}
	g = q
	goto b
q:
	t = 0
	goto o
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
i:
	w = v
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = Fn322(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P-8))) = R
	goto l
}
func Fn147(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, y, c, z, d, b, A, i, e, B, o, C, j, k, p int32
	var q, r, f, s, g, t, D, h, u, E, F, G, H, l, I, J int32
	var K, v, L, w, N, O, P, Q, R, S int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if v != 0 {
		goto i
	}
	w = L
j:
	N = Fn9569(m, l1, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto k
	}
l:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		h = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		h = i
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto m
	}
	r = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto n
	}
	g = s
b:
	t = g
o:
	if t == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	h = D
c:
	u = h - 8
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if E != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn146(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
p:
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	l = H
	goto f
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = C
	k = o - 1
r:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto r
	}
	g = q
	goto b
q:
	t = 0
	goto o
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
i:
	w = v
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = Fn322(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P-8))) = R
	goto l
}
func Fn149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, y, c, z, d, b, A, i, e, B, o, C, j, k, p int32
	var q, r, f, s, g, t, D, h, u, E, F, G, H, l, I, J int32
	var K, v, L, w, N, O, P, Q, R, S int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if v != 0 {
		goto i
	}
	w = L
j:
	N = Fn9569(m, l1, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto k
	}
l:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		h = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		h = i
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto m
	}
	r = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto n
	}
	g = s
b:
	t = g
o:
	if t == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	h = D
c:
	u = h - 8
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if E != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn146(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
p:
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	l = H
	goto f
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = C
	k = o - 1
r:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto r
	}
	g = q
	goto b
q:
	t = 0
	goto o
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
i:
	w = v
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = Fn322(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P-8))) = R
	goto l
}
func Fn150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, y, c, z, d, b, A, i, e, B, o, C, j, k, p int32
	var q, r, f, s, g, t, D, h, u, E, F, G, H, l, I, J int32
	var K, v, L, w, N, O, P, Q, R, S int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if v != 0 {
		goto i
	}
	w = L
j:
	N = Fn9569(m, l1, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto k
	}
l:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		h = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		h = i
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if B&1 != 0 {
		goto m
	}
	r = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto n
	}
	g = s
b:
	t = g
o:
	if t == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	h = D
c:
	u = h - 8
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if E != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn146(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
p:
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	l = H
	goto f
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = C
	k = o - 1
r:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto r
	}
	g = q
	goto b
q:
	t = 0
	goto o
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
i:
	w = v
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = Fn322(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P-8))) = R
	goto l
}
func Fn181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, e, f, b, k, l, d, n, o, g, h, p, q, r, s int32
	var t, u, v, i, w int32
	var x, y, z, A, B int64
	j = m.G0
	c = j - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = e - 8
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(d-20)))
	switch n - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int64)(unsafe.Add(a, uint32(i)+176))
	Fn342(m, i, B)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn146(m, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto h
	}
a:
	return
g:
	u = *(*int32)(unsafe.Add(a, uint32(d-16)))
	Fn344(m, b, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	g = d - 16
	y = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if h != 0 {
		goto i
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = Fn9494(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	A = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(A)
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	goto b
e:
	x = *(*int64)(unsafe.Add(a, uint32(d-16)))
	Fn343(m, b, x)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
i:
	Fn9438(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, f, l, n, o, g, c, p, q, r, s int32
	var d, t int32
	var u, v, w int64
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b+e))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if j == 8 {
		goto c
	}
	f = 0
d:
	l = Fn9561(m, i, f, 8710549, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto e
	}
f:
	m.G0 = b + 48
	return
c:
	f = l0 + e
	goto d
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if c == 0 {
		goto g
	}
	u = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	v = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	w = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	Fn338(m, c, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn146(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, q, b, g, r, h, s, c, t, i, j, u, v, k, l, n int32
	var o, w, x, d, y, z, e, A, B, C, p, D, E int32
	var F int64
	f = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	g = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != g {
		goto d
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 4 {
		goto e
	}
	j = 1
	u = Fn9548(m, c, b+12, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	k = c
	l = 9
	n = j
g:
	o = 0
	Fn9525(m, l, n, o, o, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if 1000000 <= uint32(d) {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if A == 0 {
		goto i
	}
	p = Fn83(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(p-8)))
	F = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = x
	goto c
d:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		k = f
		l = g
		n = f
		goto g
	}
a:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = i
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn9536(m, y, 1, 8682736, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn146(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn200(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, k, l, 0, i, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = Fn9569(m, l1, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn11250(m, n, 8808426, 13)
	a = m.M
	if b == 0 {
		goto a
	}
	c = Fn11250(m, n, 8816709, 8)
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
	B = Fn27955(m, d+16)
	a = m.M
	if A != B {
		goto a
	}
	C = Fn198(m, w-24, d, 0)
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
	Fn11869(m, o, 8491567, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
f:
	return
c:
	f = 1
	Fn9524(m, f, f)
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
func Fn242(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, k, n, 0, l, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	A = Fn239(m, z-32, g)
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
	Fn9524(m, j, j)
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
	Fn11869(m, p, 8491948, p)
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
	Fn159(m, P, b, e)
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
func Fn444(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, n, o, p, q, r, s, t, u, d, v, e, w, f int32
	var b, x, y, z, A, g, B, h, C, i, c, D, E, F int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = Fn11253(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	Fn9577(m, l1, 8830143, 17, 8698404)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9577(m, l1, 8426466, 21, 9111666)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9577(m, l1, 8594061, 16, 8501457)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9577(m, l1, 8426445, 20, 9056999)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9577(m, l1, 8594188, 19, 8787735)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9577(m, l1, 9003630, 25, 8702326)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	d = Fn11250(m, u, 8829996, 14)
	a = m.M
	if d == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(v+20)))
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	if e != 0 {
		goto d
	}
	f = w
e:
	b = f
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if x&64 == 0 {
		goto g
	}
h:
	Fn9576(m, l1, 8829985, 10, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	g = Fn11250(m, A, 8737755, 14)
	a = m.M
	if g == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(B+20)))
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 0 {
		goto j
	}
	i = C
k:
	c = i
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 == 0 {
		goto m
	}
n:
	Fn9576(m, l1, 8737744, 10, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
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
	b = 0
	goto f
d:
	f = e
	goto e
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 1
	goto h
i:
	c = 0
	goto l
j:
	i = h
	goto k
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	goto n
}
func Fn528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, c, d, n, o, p, q, r, s, t, u, g, b, v, h int32
	var w, x, y, z, A, i, B, j, C, D, f, E, k int32
	e = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	d = Fn15648(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	k = e
e:
	m.G0 = c + 16
	return k
a:
	return 0
d:
	o = Fn15427(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= 0 {
		goto c
	}
	q = Fn15428(m, d, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q <= 0 {
		goto c
	}
	if l2 == 0 {
		goto f
	}
	g = l2
g:
	b = Fn9485(m, g&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = b + 16
	w = Fn15429(m, d, h, c+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(C)
	f = b
b:
	Fn15645(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = f
	goto e
c:
	Fn441(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = e
	goto b
f:
	s = Fn15429(m, d, 0, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = u
	goto g
h:
	Fn441(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		f = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	i = A - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		f = e
		goto b
	}
	Fn9438(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = e
	goto b
}
func Fn737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, t, b, h, u, i, v, j, d, w, x, k, y, z, l, n int32
	var o, p, A, B, q, r, C, s, D, e, f, E, F, g, G, H int32
	var I, J, K int32
	c = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto f
	}
	k = 1
	y = Fn9548(m, d, b+12, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	l = 9
	n = d
	o = k
g:
	p = 0
	Fn9525(m, l, o, p, p, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	B = *(*int32)(unsafe.Add(a, uint32(j-24)))
	if B != 0 {
		goto h
	}
i:
	s = 0
	Fn11869(m, s, 8915086, s)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = h
		n = c
		o = c
		goto g
	}
a:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	goto c
j:
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	f = 0
	if e == f {
		g = f
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if E == 0 {
		g = f
		goto d
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	g = F
d:
	if g == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = Fn20023(m, H, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto b
h:
	q = j - 20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if C != 0 {
		goto j
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, d, c, t, j, e, f, g, k, l, n, h, o, i, p, q int32
	var u, v, r, w, b, x, y, z, A, B, C, D int32
	s = *(*int32)(unsafe.Add(a, _consts[7]))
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
	r = Fn896(m, u, v)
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
	C = Fn11550(m, l0, l1, l2, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto k
	}
	return C
}
func Fn937(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, d, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _ = n, r, v, z
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	g = Fn9560(m, f, 8701689, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == -1 {
		goto c
	}
	if 4 <= uint32(c) {
		goto d
	}
	Fn938(m, c, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	d = Fn11253(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Fn11262(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn938(m, 0, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = Fn11302(m, l, 0, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn938(m, 1, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn11302(m, q, 1, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn938(m, 2, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = Fn11302(m, u, 2, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn938(m, 3, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = Fn11302(m, y, 3, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	Fn9533(m, 1, 9121155, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1199(m *base.Module, l0 int32) {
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
	Fn11796(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if base.B2i32(e != 9906416)&base.B2i32(e != 9906488) != 0 {
		l = e
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	k = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if k == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn1506(m, k, i, u)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto a
	}
c:
	return
}
func Fn1241(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, d, e, l, n, o, p, q, f, g, r int32
	var s, t, u, v, w, x, y, z, A int32
	_ = v
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	j = Fn9560(m, i, 9066090, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto c
	}
	e = c
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l < 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p < 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = f - 16
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 0 {
		goto g
	}
	v = Fn9569(m, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn1444(m, g, x-16, 0, y, z, 9906440)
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
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = d
	goto d
e:
	Fn9533(m, 1, 8750366, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
f:
	Fn9533(m, 2, 8750366, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11869(m, 0, 9034556, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1276(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, r, s, i, d, j, t, u, v, e, w, x, k, f, y int32
	var z, l, b, A, B, C, n, g, o, h, p, D int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = i - 16
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = x + 8
	f = Fn11253(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn1275(m, k, f, e, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l == 0 {
		goto b
	}
	b = l
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if A != 1 {
		goto d
	}
	Fn1275(m, k, f, b, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C != 1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 0 {
		b = n
		goto c
	}
d:
	g = b
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if o != 0 {
		b = o
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if h == e {
		goto b
	}
	if h != 0 {
		g = h
		goto g
	}
	p = 0
	Fn11869(m, p, 9223788, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	Fn9523(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	Fn11869(m, 0, 9034556, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, c, n, o, p, q, d, e, r, s, t, u, f, g, v, w int32
	var x, y, z, A, b, B, C, h, D, i, E, F, G, j, H, I int32
	var J, k int32
	_ = x
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 8 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	e = d << 2
	if e != 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = u + d
a:
	f = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	if f != 0 {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 8 {
		goto j
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if j != 0 {
		goto l
	}
b:
	k = 1
m:
	m.G0 = c + 16
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	if q == 0 {
		goto a
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	base.MemoryCopy(m, r+s<<2, t, e)
	goto g
h:
	g = l3 + 4192
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l3+4, c+12, g+f<<2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto i
	}
n:
	return 0
j:
	b = l3 + 4
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(C) < uint32(h+3) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = D + h
	E = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(E)
	F = int32(*(*uint16)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 3
c:
	goto k
l:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	I = Fn1303(m, l0, l1, l2, j, l3+96, H, l4, l5)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto n
	}
	if I == 0 {
		k = 0
		goto m
	}
	goto b
	goto b
}
func Fn1310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, h, d, i, c, j, e, k, l, n, o, p, f, q, r, s int32
	var g, t int32
	b = Fn9485(m, l2&-8+24)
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
	c = Fn9485(m, l4&-8+24)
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
	l = Fn1343(m, l0, b, c)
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
	Fn9438(m, b)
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
	Fn9438(m, c)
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
func Fn1416(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, P, R, 0, O, Q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	goto h
k:
	u = 1
	Fn9524(m, u, u)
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
	y = Fn9542(m, k, 1)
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
	Fn11869(m, 0, 9034556, i)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	goto h
r:
	J = Fn12466(m, c)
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
	ad = Fn12625(m, ac, 0)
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
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = Fn1351(m, F, ag)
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
	al = Fn12625(m, ak, 8527451)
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
func Fn1548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1548(m, l0, s, z, l3)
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
	o = Fn12480(m, l3, n)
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
	Fn365(m, l0, b)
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
func Fn1620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, u, e, k, l, i, v, n, o, c, d, f, w, p, q, b int32
	var x, r, s, y, z, A, t, j, g int32
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 != 0 {
		goto e
	}
	e = 9355702
f:
	k = Fn11250(m, u, e, l4)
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
	x = Fn27955(m, b)
	a = m.M
	r = Fn11250(m, l1, b, x)
	a = m.M
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == e {
		goto b
	}
	y = Fn27948(m, s, e)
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
	z = Fn27948(m, l2, b)
	a = m.M
	if z != 0 {
		goto d
	}
	return b
m:
	t = c
	goto n
}
func Fn1630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, w, c, d, x, e, f, j, k, l, y, n, o, z, g, h int32
	var p, A, B, C, D, E, q, F, b, r, G, s, t, H, u, I int32
	var J, K, v, L, N, O, P int32
	_ = I
	if l2 == 0 {
		goto c
	}
	c = l2 - 1
	d = Fn1631(m, l1, c, l3, l4)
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
	C = Fn27955(m, h)
	a = m.M
	D = Fn1632(m, l0, B, l1, d, c, h, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = base.B2i32(D == 0)
g:
	Fn13165(m, g)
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
	N = Fn13185(m, 9355702)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn13167(m, l1, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
j:
	return
c:
	i = 0
	Fn11869(m, i, 8463247, i)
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
	Fn11871(m, 8757151, p)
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
	Fn9438(m, d)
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
	Fn11796(m, b)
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
	I = Fn11301(m, u, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
q:
	t = Fn11253(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	u = t
	goto r
}
func Fn1817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, o, b, p, q, k, l, e, c, g, f, d, n, h, r int32
	var s int32
	i = 0
	if l1&524 != 0 {
		goto b
	}
c:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b = Fn9485(m, o&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if k != 0 {
		goto e
	}
	h = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(h+b)+16)) = uint8(r)
	Fn11796(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		goto c
	}
d:
	return
e:
	l = 16
	e = 0
	c = i
	g = e
g:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(g+(j+l)))))
	if base.B2i32(l1&8 != e)&base.B2i32(126 < uint32(f)) != 0 {
		d = c
		goto a
	}
	if base.B2i32(l1&4 == e)|base.B2i32(31 < uint32(f)) == 0 {
		d = c
		goto a
	}
	if base.B2i32(l1&512 == e)|base.B2i32(f != 96) == 0 {
		d = c
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c+(b+l)))) = uint8(f)
	d = c + 1
a:
	n = g + 1
	if uint32(n) < uint32(k) {
		c = d
		g = n
		goto g
	}
	h = d
	goto f
}
func Fn1850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b != 0 {
		goto b
	}
	d = Fn11253(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Fn9577(m, l1, 8670990, 10, 9237643)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn9574(m, l1, 8447342, 16, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn9574(m, l1, 8447414, 16, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn9574(m, l1, 8447323, 18, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn9574(m, l1, 8447630, 12, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn9574(m, l1, 8447618, 11, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn9574(m, l1, 8447506, 12, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9574(m, l1, 8447519, 11, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9574(m, l1, 8447531, 11, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn9574(m, l1, 8447493, 12, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9574(m, l1, 8447507, 11, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9574(m, l1, 8447656, 12, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9574(m, l1, 8447431, 16, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9574(m, l1, 8447172, 32, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	Fn9523(m)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		return
	}
a:
	return
}
func Fn2019(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.M
	var C, b, G, p, q, H, I, J, K, c, D, E, d, L, r, s float64
	var N, O, P, Q, e, f, R, t, u, S, T, U, V, g, x, F float64
	var h, W, v, w, X, Y, Z, aa, i, j float64
	var ab, k, y, ac, ad, l, z, ae, af, n, A, ag, ah, o, B, ai int32
	C = float64(0)
	if base.F64_lt(l0, float64(-3)) != 0 {
		j = C
		goto e
	}
	if base.F64_lt(l0, float64(0)) != 0 {
		goto f
	}
	if base.F64_lt(l0, float64(3)) == 0 {
		j = C
		goto e
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto g
	}
	x = float64(1)
h:
	F = base.F64_div(l0, float64(3))
	if base.F64_eq(F, float64(0)) != 0 {
		j = x
		goto e
	}
	h = base.F64_mul(F, float64(3.141592653589793))
	ah = m.G0
	o = ah - 16
	m.G0 = o
	B = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if uint32(B) <= 1072243195 {
		goto i
	}
	if 2146435072 <= uint32(B) {
		goto j
	}
	ai = Fn27828(m, h, o)
	a = m.M
	v = *(*float64)(unsafe.Add(a, uint32(o)+8))
	w = *(*float64)(unsafe.Add(a, uint32(o)))
	switch ai&3 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	X = Fn27829(m, w, v, 1)
	a = m.M
	i = X
a:
	m.G0 = o + 16
	j = base.F64_mul(base.F64_div(i, h), x)
e:
	return j
f:
	b = base.F64_mul(l0, float64(-3.141592653589793))
	ab = m.G0
	k = ab - 16
	m.G0 = k
	y = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(y) <= 1072243195 {
		goto n
	}
	if 2146435072 <= uint32(y) {
		goto o
	}
	ac = Fn27828(m, b, k)
	a = m.M
	p = *(*float64)(unsafe.Add(a, uint32(k)+8))
	q = *(*float64)(unsafe.Add(a, uint32(k)))
	switch ac&3 - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	H = Fn27829(m, q, p, 1)
	a = m.M
	c = H
b:
	m.G0 = k + 16
	D = base.F64_div(c, b)
	E = base.F64_div(l0, float64(-3))
	if base.F64_eq(E, float64(0)) != 0 {
		j = D
		goto e
	}
	d = base.F64_mul(E, float64(3.141592653589793))
	ad = m.G0
	l = ad - 16
	m.G0 = l
	z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(z) <= 1072243195 {
		goto s
	}
	if 2146435072 <= uint32(z) {
		goto t
	}
	ae = Fn27828(m, d, l)
	a = m.M
	r = *(*float64)(unsafe.Add(a, uint32(l)+8))
	s = *(*float64)(unsafe.Add(a, uint32(l)))
	switch ae&3 - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	N = Fn27829(m, s, r, 1)
	a = m.M
	e = N
c:
	m.G0 = l + 16
	return base.F64_mul(D, base.F64_div(e, d))
n:
	if uint32(y) < 1045430272 {
		c = b
		goto b
	}
	G = Fn27829(m, b, float64(0), 0)
	a = m.M
	c = G
	goto b
o:
	c = base.F64_sub(b, b)
	goto b
r:
	K = Fn27827(m, q, p)
	a = m.M
	c = base.F64_neg(K)
	goto b
q:
	J = Fn27829(m, q, p, 1)
	a = m.M
	c = base.F64_neg(J)
	goto b
p:
	I = Fn27827(m, q, p)
	a = m.M
	c = I
	goto b
s:
	if uint32(z) < 1045430272 {
		e = d
		goto c
	}
	L = Fn27829(m, d, float64(0), 0)
	a = m.M
	e = L
	goto c
t:
	e = base.F64_sub(d, d)
	goto c
w:
	Q = Fn27827(m, s, r)
	a = m.M
	e = base.F64_neg(Q)
	goto c
v:
	P = Fn27829(m, s, r, 1)
	a = m.M
	e = base.F64_neg(P)
	goto c
u:
	O = Fn27827(m, s, r)
	a = m.M
	e = O
	goto c
g:
	f = base.F64_mul(l0, float64(3.141592653589793))
	af = m.G0
	n = af - 16
	m.G0 = n
	A = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if uint32(A) <= 1072243195 {
		goto x
	}
	if 2146435072 <= uint32(A) {
		goto y
	}
	ag = Fn27828(m, f, n)
	a = m.M
	t = *(*float64)(unsafe.Add(a, uint32(n)+8))
	u = *(*float64)(unsafe.Add(a, uint32(n)))
	switch ag&3 - 1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	S = Fn27829(m, u, t, 1)
	a = m.M
	g = S
d:
	m.G0 = n + 16
	x = base.F64_div(g, f)
	goto h
x:
	if uint32(A) < 1045430272 {
		g = f
		goto d
	}
	R = Fn27829(m, f, float64(0), 0)
	a = m.M
	g = R
	goto d
y:
	g = base.F64_sub(f, f)
	goto d
B:
	V = Fn27827(m, u, t)
	a = m.M
	g = base.F64_neg(V)
	goto d
A:
	U = Fn27829(m, u, t, 1)
	a = m.M
	g = base.F64_neg(U)
	goto d
z:
	T = Fn27827(m, u, t)
	a = m.M
	g = T
	goto d
i:
	if uint32(B) < 1045430272 {
		i = h
		goto a
	}
	W = Fn27829(m, h, float64(0), 0)
	a = m.M
	i = W
	goto a
j:
	i = base.F64_sub(h, h)
	goto a
m:
	aa = Fn27827(m, w, v)
	a = m.M
	i = base.F64_neg(aa)
	goto a
l:
	Z = Fn27829(m, w, v, 1)
	a = m.M
	i = base.F64_neg(Z)
	goto a
k:
	Y = Fn27827(m, w, v)
	a = m.M
	i = Y
	goto a
}
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, r, c, d, e, f, g, h, i, j, k, l, s, t, u, n int32
	var o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l4 < b {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l1)))
		if r+b <= l4 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			d = c + l3
			if base.B2i32(l3 < 0)^base.B2i32(d < c) != 0 {
				e = d>>31 ^ -2147483648
			} else {
				e = d
			}
			if e <= l3 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				g = f + l2
				if base.B2i32(l2 < 0)^base.B2i32(g < f) != 0 {
					h = g>>31 ^ -2147483648
				} else {
					h = g
				}
				if h <= l2 {
				} else {
					i = l3
					j = 0
					for {
						k = (l4 - b) * (c * f)
						l = l2
						for {
							s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
							t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
							u = int32(*(*uint8)(unsafe.Add(a, uint32(s+j*t+k))))
							if u != 0 {
								Fn2115(m, l0, l, i, l5)
								a = m.M
							} else {
							}
							n = 1
							o = l + n
							if h != o {
								k = k + n
								l = o
								continue
							}
							break
							break
						}
						p = 1
						q = j + p
						if q != e-l3 {
							i = i + p
							j = q
							continue
						}
						break
						break
					}
				}
			}
		}
	}
	return
}
func Fn2176(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, j, g, h, i, k int32
	var c int64
	d = 0
	base.MemoryFill(m, l0, d, int32(88))
	if l1 == d {
		goto a
	}
	b = Fn11250(m, l1, 8933146, 4)
	a = m.M
	if b == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e == 10 {
		goto b
	}
	g = b
	h = e
c:
	if h&255 == 4 {
		goto d
	}
	i = 0
	Fn8924(m, i, 8192, 9211569, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
a:
	base.MemoryFill(m, l0, int32(0), int32(88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6983438078262162902
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 7046029288634856825
	return
d:
	c = int64(*(*int32)(unsafe.Add(a, uint32(g))))
	base.MemoryFill(m, l0, int32(0), int32(88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c - 4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c + 6983438078262162902
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c + 7046029288634856825
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = j
	goto c
e:
	return
}
func Fn2445(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, d, h, t, i, u, g, v, j, k, w, x, l, n, o, p int32
	var y, z, b, A, B, C, D, E, F, G, H, q, c, e, f, I int32
	var r, J int32
	s = m.G0
	d = s - 16
	m.G0 = d
	h = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != h {
		goto d
	}
	g = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	k = 1
	w = Fn9548(m, g, d+12, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto f
	}
	l = k
	n = g
	o = 9
g:
	p = 0
	Fn9525(m, o, l, p, p, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
h:
	m.G0 = d + 16
	return
c:
	if uint32(b) <= 31 {
		goto i
	}
	if uint32(b+128) <= 8 {
		goto j
	}
	if uint32(b-65536) <= 34 {
		goto k
	}
	if uint32(b-65792) <= 32 {
		goto l
	}
	if uint32(b-66048) <= 13 {
		goto m
	}
	if uint32(b-66304) <= 21 {
		goto n
	}
	if uint32(b-66560) <= 8 {
		goto o
	}
	if b&-2 == 66816 {
		goto p
	}
	q = 9005711
q:
	c = q
a:
	e = Fn27955(m, c)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	r = f + 16
	if e != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(J)
	goto h
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = z
	goto c
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = 0
		n = 0
		o = h
		goto g
	}
b:
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	b = j
	goto c
i:
	A = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[11])))
	c = A
	goto a
j:
	B = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[12])))
	c = B
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[13])))
	c = C
	goto a
l:
	D = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[14])))
	c = D
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[15])))
	c = E
	goto a
n:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[16])))
	c = F
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[17])))
	c = G
	goto a
p:
	H = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[18])))
	q = H
	goto q
r:
	base.MemoryCopy(m, r, c, e)
	goto s
}
func Fn2448(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, p, q, r, b, s, t, g, h, u, i, v, w, d, e int32
	var j, x, y, z, k, A, f, B, l, C, n, D int32
	var E int64
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+252))
	b = m.T0[r].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11599(m, b, l0)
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
	Fn11869(m, n, 8597606, n)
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
	v = Fn9494(m, i)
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
	Fn11869(m, l, 8597572, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, r, b, s, j, t, c, u, v, k, w, x, l, y, d, z int32
	var A, n, B, C, o, p, q, e, f, g, h, D, E, F int32
	i = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 4 {
		goto e
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto f
	}
	k = 1
	w = Fn9548(m, c, b+12, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	o = c
	p = k
	q = 9
g:
	e = o
	f = p
	g = q
	h = 0
c:
	Fn9525(m, g, f, 0, h, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2450(m, l1, l0+16, E, l0+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
e:
	j = 4
	Fn9524(m, j, j)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = i
		f = i
		g = 1
		h = 0
		goto c
	}
a:
	return
b:
	l = 9
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y != 7 {
		goto i
	}
	d = l0 + 80
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z == 4 {
		goto j
	}
	n = 3
	B = Fn9548(m, d, b+8, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	o = d
	p = n
	q = l
	goto g
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	goto b
i:
	e = l0 - -64
	f = 2
	g = l
	h = 6
	goto c
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	goto d
}
func Fn2568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, l, z, c, A, d, b, B, i, e, C, n, D, j, k int32
	var o, p, q, f, r, g, s, E, h, t, F, u, G, H, I, J int32
	var K, L, N, v, w, O, P int32
	Fn2371(m, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 8 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		h = i
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		h = i
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto f
	}
	q = e
g:
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(f == b)
	if f == b {
		g = r
		goto b
	}
	if f != 0 {
		q = f
		goto g
	}
	g = r
b:
	s = g
h:
	if s == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	h = E
d:
	t = h - 24
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if F != 0 {
		goto i
	}
	u = 0
	Fn11869(m, u, 8904937, u)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return
	}
a:
	return
e:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
i:
	N = *(*int32)(unsafe.Add(a, uint32(h-20)))
	v = 0
	w = Fn2439(m, N, t, v, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w == 0 {
		goto j
	}
	Fn2557(m, w, l1, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
c:
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	if H == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Fn9525(m, 3, 1, K+16, 0, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if n == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = D
	k = n - 1
m:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	p = base.B2i32(o == b)
	if o == b {
		g = p
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto m
	}
	g = p
	goto b
l:
	s = 0
	goto h
k:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
}
func Fn2584(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, b, n, o, p, e, f, q, r, s, g, h, t, c, i int32
	var u, v, w, j, x, y, z, A, B, k int32
	d = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn2371(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if p == 8 {
		goto c
	}
	f = 0
d:
	q = Fn9561(m, o, f, 9066408, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	h = g - 16
	Fn2371(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if c == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	j = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if j == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+44))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto g
	}
	k = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
b:
	m.G0 = b + 32
	return
a:
	return
c:
	f = l0 + 16
	goto d
e:
	i = 0
	Fn11869(m, i, 8817516, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	Fn2377(m, h, 1, 8905007)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	k = 3
	goto h
}
func Fn2641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, l, n, o, e, p, q, r, s, f, t, u, g int32
	var v, c, h, w, i, x, y int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn2371(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if n == 8 {
		goto c
	}
	e = 0
d:
	p = Fn9561(m, l, e, 8719011, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 2 <= uint32(r) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn2371(m, g-16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if c == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(i) <= 1 {
		goto g
	}
h:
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if s == 8 {
		goto i
	}
	f = 2
j:
	Fn9533(m, f, 9019895, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
i:
	f = 1
	goto j
f:
	h = 0
	Fn11869(m, h, 8621991, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	y = x&31 | i<<5
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(y)
	goto h
}
func Fn2766(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, p, q, c, r, s, d, f, t, u, v, g, w, h int32
	var e, x, i, j, y, z, k, A, l, B int32
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+252))
	c = m.T0[q].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn11599(m, c, l0)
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
	Fn11869(m, l, 8584993, l)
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
	Fn11869(m, k, 8584962, k)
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
	Fn2371(m, c-16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto k
l:
	Fn23931(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto m
}
func Fn2872(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, s, g int32
	var h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2371(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2847(m, l0, c+12)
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
		d = 6052
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[23]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[24]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[24]))))
	s = *(*int32)(unsafe.Add(b, uint32(r<<2)+uint32(_consts[25])))
	if int32(uint32(s)>>8)&f != 0 {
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
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[24]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[24]))))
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
	var i, c, j, k, l, a, n, e, o, p, q, d, f, r, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	Fn2371(m, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = Fn2847(m, l0, c+12)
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
	p = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[26]))))
	q = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+p<<1)+uint32(_consts[27]))))
	d = a&31 + q<<2
a:
	f = 1
	r = int32(*(*uint16)(unsafe.Add(b, uint32(d<<(uint(f)%32))+uint32(_consts[27]))))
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
	n = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[27]))))
	d = a&31 + n<<2
	goto a
e:
	if uint32(a) < 56320 {
		goto i
	}
	e = 0
j:
	o = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+e)+uint32(_consts[27]))))
	d = a&31 + o<<2
	goto a
i:
	e = 640
	goto j
f:
	g = 3
	goto g
}
func Fn2915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, i, c, j, k, b, l, e, n, o, p, q, r, f, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if h&1 != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b = Fn9497(m, (j-int32(uint32(k^-1)>>30)&1)<<4+48)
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
	d = Fn11254(m)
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
	Fn11590(m, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23221520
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
func Fn2997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn2981(m, l2, u+1)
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
	h = Fn2983(m, l2, c, p)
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
func Fn3107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, c, o, e, p, f, q, r, s, g, h, t, u, b, i, v int32
	var j, k, l int32
	var d int64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if n == 2 {
		goto c
	}
	l = 0
d:
	return l
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(c) <= uint32(o) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = p - 4
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q != 24 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e - 1
a:
	Fn3067(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(s) <= uint32(g+52) {
		goto e
	}
	b = g
f:
	i = b + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 2146
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2147
	k = i
g:
	l = k
	goto d
b:
	return 0
e:
	h = Fn3108(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = h
	if h != 0 {
		k = 0
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = u
	goto f
}
func Fn3134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = Fn2982(m, d, 124)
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
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = 20862056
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
func Fn3483(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, h, b, e, i, j, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d != 0 {
		goto b
	}
a:
	g = 0
c:
	return g
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	b = h
	e = d
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch j - 31 {
	case 0, 13, 22, 70, 82, 111, 112, 114, 123, 124, 125, 126, 148, 149, 153, 154, 155, 158:
		g = 1
		goto c
	default:
	}
	f = e - 1
	if f != 0 {
		b = b + 4
		e = f
		goto d
	}
	goto a
	goto a
}
func Fn3484(m *base.Module, l0 int32, l1 int32) {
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
	Fn3493(m, B, l1, 22)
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
func Fn3502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, c, e, f, g, r, s, t, h, i, u, j, b, v, w int32
	var x, y, z, k, l, n, o, A, p, B, C, D int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if q != 84 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d != 0 {
		goto f
	}
g:
	r = Fn3503(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return r
c:
	Fn3467(m, l0, l1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(u+i<<2-4)))
	if j == 0 {
		goto a
	}
	b = j
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 3 {
		goto i
	}
j:
	x = Fn3468(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 2 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l - 1
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(A+o<<2-4)))
	if p != 0 {
		b = p
		goto h
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return C
f:
	c = d
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if 29 < uint32(f) {
		goto e
	}
	if int32(1)<<(uint(f)%32)&536872000 != 0 {
		goto c
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g != 0 {
		c = g
		goto k
	}
	goto g
b:
	return 0
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(w-128) < 5 {
		goto a
	}
	goto j
	goto d
}
func Fn3599(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i, j, k, l, n, o, p, q, r int32
	_ = j
	d = m.G0
	b = d - 352
	m.G0 = b
	Fn7596(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8447305
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8928772
	Fn7598(m, 2, b+80)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8713126
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8818470
	Fn7598(m, 2, b - -64)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8661463
	h = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if h != 0 {
		goto b
	}
	c = 8928102
c:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	Fn7598(m, 2, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 8589934595
	j = Fn9111(m, b+96, 256, 8952313, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8669459
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 96
	Fn7598(m, 2, b+16)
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
	Fn7596(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 9224545
	Fn7597(m, 1, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9028(m, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 352
		return
	}
a:
	return
b:
	c = 8928772
	goto c
}
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, l, g, n, e, f, o, h, i, j, b, c, p, k, q, r int32
	var s, t, u, v int32
	if l2 != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	return l
a:
	g = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	e = n & 7
	if e != 0 {
		goto e
	}
	u = Fn3626(m, g, d, l1, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	return u
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l3 == 22404112 {
		goto a
	}
	if uint32(l1) < uint32(d) {
		goto a
	}
	goto d
e:
	f = e * l1
	if uint32(d) <= uint32(f) {
		goto f
	}
	h = f + g
	i = e * l2
	j = d - f
	if uint32(i) < uint32(j) {
		goto g
	}
	b = j
h:
	if 2 <= uint32(b) {
		goto i
	}
	if b == 0 {
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[30])))
	return t
f:
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	return o
g:
	b = i
	goto h
i:
	c = Fn9488(m, b, 1, 24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto k
	}
l:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(k+b))) = uint8(q)
	return c
b:
	return 0
k:
	base.MemoryCopy(m, k, h, b)
	goto l
j:
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	return r
}
func Fn4029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, o, p, c, q, r, s int32
	var t, u, d, v, w, x, y, z, A, B int32
	_, _ = f, o
	e = m.G0
	b = e - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	f = Fn11842(m, b+24, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if h&2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	o = Fn9569(m, b+32, n)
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
	t = *(*int32)(unsafe.Add(a, _consts[32]))
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l0 != 0 {
		goto e
	}
	d = 9209722
f:
	Fn9651(m, t, u, 8788324, 8, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9438(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[32]))
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9649(m, y, z, 8866045, 4, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn10004(m, b+32)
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
	Fn8924(m, 0, 2, 8577671, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9438(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
c:
	q = *(*int32)(unsafe.Add(a, _consts[32]))
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9651(m, q, r, 8848424, 7, c)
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
func Fn4188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, n, o, f, b, g, p, q, r, c, h, s, t, u, v, w int32
	var i, d, x, j, k, l, y, z int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(e) <= uint32(n) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	f = e - o
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	b = l3 + f
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(g) <= uint32(p) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g - q
	Fn4187(m, b, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(d) <= uint32(x) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	k = d - j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if d != j {
		goto g
	}
	l = 0
h:
	Fn4178(m, l, l1, l2, l3, 3171)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	Fn4191(m, b+28, l1, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	return
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, _consts[33]))
	s = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if uint32(c) < uint32(s) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if uint32(t) <= uint32(c) {
		goto d
	}
	u = Fn4176(m, c, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = u
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	goto f
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	i = c - w
	goto i
g:
	l = l3 + k
	goto h
}
func Fn4314(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, g, w, h, x, e, y, i, j, z, A, k, l, n, o int32
	var B, C, f, p, q, r, s, D, E, t, c, d, F, u, G int32
	v = m.G0
	b = v - 16
	m.G0 = b
	g = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != g {
		goto c
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 4 {
		goto d
	}
	j = 1
	z = Fn9548(m, e, b+12, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	k = j
	l = e
	n = 9
f:
	o = 0
	Fn9525(m, n, k, o, o, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	p = *(*int32)(unsafe.Add(a, _consts[34]))
	if p == 0 {
		goto h
	}
	r = p
i:
	if uint32(f) <= 76 {
		goto j
	}
	s = 0
k:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[35]))))
	E = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t = Fn27816(m, D+24457136, E)
	a = m.M
	c = Fn27955(m, t)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = d + 16
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c+u))) = uint8(G)
	goto g
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = C
	goto b
c:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = 0
		l = 0
		n = g
		goto f
	}
a:
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	f = i
	goto b
h:
	q = 25709480
	*(*int32)(unsafe.Add(a, _consts[34])) = q
	r = q
	goto i
j:
	s = f
	goto k
l:
	base.MemoryCopy(m, u, t, c)
	goto m
}
func Fn4335(m *base.Module, l0 int32, l1 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[36]))
	g = 0
	v = Fn10001(m, u, g, 8655114, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	Fn9523(m)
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
	Fn11869(m, 0, 8893807, c)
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
	C = Fn27948(m, b+32, 9209722)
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
	Fn4327(m, b, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4336(m *base.Module, l0 int32, l1 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[36]))
	g = 0
	v = Fn10001(m, u, g, 8655114, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	Fn9523(m)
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
	Fn11869(m, 0, 8893807, c)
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
	C = Fn27948(m, b+32, 9209722)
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
	Fn4327(m, b, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4353(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, l, c, d, e, n, f, o, p, q, r, g, s, t int32
	var u, v, w, x, y, h, i, z, A, B, C int32
	_ = s
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if b != 0 {
		goto e
	}
f:
	C = m.G0
	m.G0 = C + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if e&1 != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if f != 0 {
		goto i
	}
	if e&16 == 0 {
		goto a
	}
	g = d
j:
	s = m.T0[g].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	v = u & 239
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(v)
a:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if w&1 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 2 < uint32(x) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if i == 0 {
		goto c
	}
	m.T0[i].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
c:
	Fn11595(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	Fn4355(m, b, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 2 < uint32(n) {
		goto a
	}
	goto h
i:
	o = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	g = r
	goto j
b:
	return
}
func Fn4471(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn9485(m, (c+2)&-8+24)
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
	y = Fn27107(m, x, d, g)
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
	Fn9438(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = h
b:
	return e
d:
	o = Fn11640(m, l1)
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
func Fn4781(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, i, j, 0, l, k)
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
	Fn9524(m, e, d)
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
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	q = 0
	z = Fn10001(m, y, q, 8490495, q)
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
	D = Fn4820(m, b, l1, n, 8994936)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4898(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn9548(m, c, b+12, g)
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
	z = Fn9548(m, d, b+8, i)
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
	Fn9525(m, o, n, p, p, l)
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
	E = Fn12047(m, D, q)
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
	Fn9524(m, f, f)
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
	G = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[39])) = G
	goto b
}
func Fn4926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, i, j, k, l, n, o, d, p, q, e, r, s int32
	var f, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto b
	}
	Fn9573(m, l1, 8826753, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto d
	}
	Fn9573(m, l1, 8875700, 6)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9572(m, l1, 8889756, 3, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn9572(m, l1, 8892088, 3, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto f
	}
	Fn9573(m, l1, 8523505, 5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto h
	}
	Fn9573(m, l1, 8594286, 3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto j
	}
	Fn9573(m, l1, 8710707, 5)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
b:
	Fn9577(m, l1, 8826753, 4, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto c
	}
a:
	return
d:
	Fn9577(m, l1, 8875700, 6, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto e
f:
	Fn9577(m, l1, 8523505, 5, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	Fn9577(m, l1, 8594286, 3, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto i
j:
	Fn9577(m, l1, 8710707, 5, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
}
func Fn5242(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if j == 8 {
		goto c
	}
	d = 0
d:
	l = Fn9561(m, i, d, 9067766, b)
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
	q = *(*int32)(unsafe.Add(a, _consts[41]))
	r = Fn9980(m, q, 8413189, 0)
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
func Fn5385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, b int32
	var s, t, u, v, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if e != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g != 0 {
		goto j
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	switch i - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if l == 0 {
		goto c
	}
	Fn5441(m, l1, 9022587, 5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn5476(m, l1, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if q != 1 {
		goto c
	}
	Fn5441(m, l1, 9008545, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if b == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if s == 0 {
		goto d
	}
	if b == 1 {
		goto n
	}
	Fn5441(m, l1, 9019566, 9)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	Fn5481(m, l1, v, l0, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	return
f:
	Fn5441(m, l1, 9118444, 9)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto g
	}
a:
	return
h:
	Fn5441(m, l1, 9019557, 8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto i
j:
	Fn5441(m, l1, 9091117, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto k
m:
	Fn5441(m, l1, 9125883, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
l:
	Fn5441(m, l1, 9125961, 3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
n:
	Fn5441(m, l1, 9106713, 5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5493(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, r, i, s, k, z, e, A, t, B, l, C, D, f, E int32
	var F, c, u, v, G, d, n, H, I, o, J, K, L, N, O, P int32
	var Q, w, j, p, R, g, S, x, T, q, U, V, h int32
	var W float64
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	r = 9298503
	i = b + 12
	if l0 != 0 {
		k = l0
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		k = s
		goto e
	}
	f = 0
b:
	if f != 0 {
		goto f
	}
g:
	m.G0 = b + 16
	return
e:
	z = Fn27962(m, k, r)
	a = m.M
	e = z + k
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if A == 0 {
		goto h
	}
	B = Fn27950(m, e, r)
	a = m.M
	l = B + e
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	f = e
	goto b
h:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	f = t
	goto b
i:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(i))) = l + 1
	f = e
	goto b
f:
	E = Fn11253(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	c = f
j:
	u = 61
	v = Fn27947(m, c, u)
	a = m.M
	G = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if G == u {
		goto k
	}
	d = 0
l:
	if d != 0 {
		goto m
	}
	Fn9592(m, l1, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	w = 9298503
	j = b + 12
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if p != 0 {
		goto n
	}
	h = 0
d:
	if h != 0 {
		c = h
		goto j
	}
	goto g
a:
	return
k:
	d = v
	goto l
m:
	n = d + 1
	H = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if 57 < H {
		goto o
	}
	I = Fn27955(m, n)
	a = m.M
	o = 0
	J = Fn11629(m, n, I, b+8, b, o, o, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	switch J - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
o:
	Fn9577(m, l1, c, d-c, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
q:
	W = *(*float64)(unsafe.Add(a, uint32(b)))
	Fn9575(m, l1, c, d-c, W)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
p:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9572(m, l1, c, d-c, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
n:
	R = Fn27962(m, p, w)
	a = m.M
	g = R + p
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if S == 0 {
		goto r
	}
	T = Fn27950(m, g, w)
	a = m.M
	q = T + g
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if U != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	h = g
	goto d
r:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	h = x
	goto d
s:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
	h = g
	goto d
}
func Fn5536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn5458(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	n = Fn5451(m, l0, b+28, b+4)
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
	Fn9438(m, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = e
		goto b
	}
a:
	return 0
c:
	Fn9438(m, c)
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
	v = Fn11253(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	Fn5457(m, l0, b+8, f, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9579(m, l1, c, y, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
h:
	g = Fn5452(m, l0, f)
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
	Fn9578(m, l1, c, s, g, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5564(m *base.Module, l0 int32, l1 int64) {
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
	Fn9438(m, c)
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
	Fn27978(m, c)
	a = m.M
	goto a
b:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b))) = l1
	d = Fn9111(m, b+16, 21, 8429339, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = Fn9485(m, d&-8+24)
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
func Fn5943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, e, i, j, k, l, n, o, p, c, q, d, r, f, s int32
	var t, u, v, w int32
	var g, x, y int64
	_ = v
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[42])))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+158)))
	*(*uint8)(unsafe.Add(a, uint32(e)+158)) = uint8(j)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[43])))
	if k == 42 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o)+120)))
	if p != 1 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[45])))
	v = Fn11300(m, u, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[44])))
	l = Fn5508(m, b, e, x, base.B2i32(l3 != 0))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 <= l {
		goto e
	}
	goto d
a:
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 10 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 != 0 {
		goto h
	}
i:
	Fn11796(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
h:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	goto i
}
func Fn6013(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, d, o, f, p, q, g, r, s, t, h, b, u, i, v int32
	var w, x, e, j, c, y, z, k int32
	_ = w
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if o == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d-32)))
	h = t + 48
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u&268435456 != 0 {
		goto e
	}
	i = 25549336
f:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = Fn9569(m, l1, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(e-16))) = b
	*(*int32)(unsafe.Add(a, uint32(e-12))) = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = c
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = k
a:
	return
c:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
b:
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[46]))
	if f != 0 {
		goto i
	}
j:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	return
i:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = *(*int32)(unsafe.Add(a, _consts[47]))
	if p == q {
		goto a
	}
	goto j
e:
	i = 25549332
	goto f
g:
	k = 6
	goto h
}
func Fn6027(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, b, g, n, o, h, p, q, r, s, t, d, u, v int32
	var e, w, c, x, i, y, f, z, A int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if b == 0 {
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if q != 2 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto b
	}
	s = Fn11253(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d&1 != 0 {
		goto g
	}
	e = d
h:
	if e != 0 {
		f = e
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = Fn11278(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	f = c
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11320(m, z, f, 1894)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
e:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
d:
	return
f:
	g = *(*int32)(unsafe.Add(a, _consts[46]))
	if g != 0 {
		goto j
	}
k:
	h = 0
	Fn11869(m, h, 8491073, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
j:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[47]))
	if n == o {
		goto d
	}
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto d
g:
	u = *(*int32)(unsafe.Add(a, _consts[48]))
	v = *(*int32)(unsafe.Add(a, uint32(u+d)))
	e = v
	goto h
i:
	y = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(y+i))) = c
	f = c
	goto c
}
func Fn6301(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, d, p, e, f, q, r, g, s, h, t, u int32
	var i, v, c, w, x, y, z, A, B, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[49]))
	if o != 2 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[50]))
	if e == 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if r == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c = m.T0[v].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		goto i
	}
	j = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
d:
	d = 0
	Fn11869(m, d, 8775793, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	f = 0
	Fn11869(m, f, 8604325, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	g = 0
	Fn8924(m, g, 2, 9255389, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = Fn6305(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u&64 != 0 {
		goto k
	}
	i = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto b
k:
	i = 6
	goto l
g:
	x = *(*int32)(unsafe.Add(a, _consts[52]))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 16
	Fn11869(m, 0, 9233954, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
i:
	j = 6
	goto j
}
func Fn6305(m *base.Module) int32 {
	a := m.M
	var h, x, d, y, z, A, e, b, B, k, l, f, c, i, n, j int32
	var g, C, o, p, q, r, D, s, t, u, v, E, w int32
	h = 0
	x = m.G0
	d = x - 256
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	z = Fn4936(m, d, y, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != -1 {
		goto b
	}
	w = h
c:
	m.G0 = d + 256
	return w
a:
	return 0
b:
	e = *(*int32)(unsafe.Add(a, _consts[54]))
	b = Fn9485(m, e&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	k = b + 16
	if e != 0 {
		goto d
	}
	v = k
e:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(E)
	w = b
	goto c
d:
	l = -1
	f = int32(*(*int8)(unsafe.Add(a, _consts[55])))
	c = h
	i = h
	n = e
	j = k
	g = d
f:
	if c < f {
		goto g
	}
	o = c
	p = i
	q = g
h:
	r = p & 65535
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r&int32(int64(l<<(uint(f)%32))^int64(l)))+uint32(_consts[56]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(D)
	s = 1
	t = j + s
	u = n - s
	if u != 0 {
		c = o - f
		i = int32(uint32(r) >> (uint(f) % 32))
		n = u
		j = t
		g = q
		goto f
	}
	v = t
	goto e
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	o = c + 8
	p = int32(int64(i) | int64(C<<(uint(c)%32)))
	q = g + 1
	goto h
}
func Fn6372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if j&1 == 0 {
		goto c
	}
	e = 0
	Fn11869(m, e, 8689123, e)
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
	l = *(*int32)(unsafe.Add(a, _consts[49]))
	if l == 2 {
		goto e
	}
	if l5 == 8 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if o&1 == 0 {
		goto d
	}
	Fn6315(m, 8462013)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = -1
		goto a
	}
b:
	return 0
e:
	Fn6317(m, 2, 8775968)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = -1
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = Fn27955(m, l1+16)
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
	Fn8924(m, 0, 2, 8540698, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = g
	goto a
g:
	Fn8924(m, 8659263, 8192, 8910993, 0)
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
func Fn6406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var S, e, T, U, b, V, q, l, W, r, h, n, X, s, Y, Z int32
	var t, i, u, aa, f, g, v, ab, o, w, x, ac, y, ad, z, A int32
	var B, j, C, k, D, E, F, G, H, I, c, d, J, K, L, N int32
	var O, P, Q, R, p, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au int64
	S = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	T = *(*int32)(unsafe.Add(a, uint32(e)+24))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = Fn9485(m, (T-int32(uint32(U^-1)>>30)&1)<<4+120)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	q = 72
	base.MemoryFill(m, b, int32(0), q)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	l = b + q
	Fn11593(m, l, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = r
	h = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if h == r {
		goto a
	}
	n = b + 104
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if X&2 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if s == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[48]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+s)))
	t = Z
e:
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	u = i + h<<4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aa != 1 {
		goto f
	}
	B = h & 3
	if B != 0 {
		goto g
	}
	H = n
	I = i
h:
	if uint32((h-1)&268435455) < 3 {
		goto a
	}
	c = H
	d = I
i:
	an = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ao
	J = 24
	ap = *(*int64)(unsafe.Add(a, uint32(d+J)))
	*(*int64)(unsafe.Add(a, uint32(c+J))) = ap
	K = 16
	aq = *(*int64)(unsafe.Add(a, uint32(d+K)))
	*(*int64)(unsafe.Add(a, uint32(c+K))) = aq
	L = 40
	ar = *(*int64)(unsafe.Add(a, uint32(d+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = ar
	N = 32
	as = *(*int64)(unsafe.Add(a, uint32(d+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = as
	O = 48
	at = *(*int64)(unsafe.Add(a, uint32(d+O)))
	*(*int64)(unsafe.Add(a, uint32(c+O))) = at
	P = 56
	au = *(*int64)(unsafe.Add(a, uint32(d+P)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = au
	Q = -64
	R = d - Q
	if R != u {
		c = c - Q
		d = R
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	ae = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ae + 1
	if l4 != 0 {
		goto j
	}
k:
	if l5 == 0 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	if ah == 0 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if ai&64 == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
d:
	Fn392(m, b, l1, 0)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(l2))) = l
		return
	}
b:
	return
c:
	t = e + 32
	goto e
f:
	f = n
	g = i
n:
	v = 4
	ab = *(*int32)(unsafe.Add(a, uint32(g+v)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(g+w)))
	*(*int32)(unsafe.Add(a, uint32(f+w))) = x
	*(*int32)(unsafe.Add(a, uint32(f+v))) = ab
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if x&65280 != 0 {
		goto o
	}
p:
	y = 12
	ad = *(*int32)(unsafe.Add(a, uint32(g+y)))
	*(*int32)(unsafe.Add(a, uint32(f+y))) = ad
	z = 16
	A = g + z
	if A != u {
		f = f + z
		g = A
		goto n
	}
	goto a
o:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
	goto p
g:
	j = n
	C = B
	k = i
q:
	al = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = am
	D = 16
	E = j + D
	F = k + D
	G = C - 1
	if G != 0 {
		j = E
		C = G
		k = F
		goto q
	}
	H = E
	I = F
	goto h
j:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if af&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	goto k
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag + 1
	goto s
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aj + 1
	goto m
}
func Fn6491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, d, p int32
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
	if k != 64 {
		goto d
	}
	c = Fn9463(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn6476(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn9536(m, l, 1, 8748165, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, d, p int32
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
	if k != 64 {
		goto d
	}
	c = Fn9463(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn6476(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn9536(m, l, 1, 8748165, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6503(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, d, p int32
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
	if k != 96 {
		goto d
	}
	c = Fn9463(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn6476(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn9536(m, l, 1, 8748264, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6507(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	var t int64
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	e = Fn9560(m, d, 8509548, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == -1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i != 64 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l != 32 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s = Fn27446(m, p, q, t, r)
	a = m.M
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 48
	return
a:
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn6476(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
d:
	j = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn9536(m, j, 1, 8746279, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
e:
	n = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn9536(m, n, 3, 8747713, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6539(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, d, p int32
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
	if k != 64 {
		goto d
	}
	c = Fn9463(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn6476(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn9536(m, l, 1, 8748215, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6540(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, d, p int32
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
	if k != 64 {
		goto d
	}
	c = Fn9463(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn6476(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn9536(m, l, 1, 8748215, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6565(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn9560(m, e, 8514385, b)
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
	c = Fn9463(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn27432(m, c+16, r, s)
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
	h = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn6476(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn9536(m, k, 1, 8748625, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, _consts[59]))
	Fn9536(m, o, 2, 8748625, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, k, l, n, o, g, d, p, q, r, s, h, e, t, u int32
	var v, w, j, i, x, f int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 67108864
	if l0 == b {
		f = b
		goto b
	}
	c = Fn11250(m, l0, 8439112, 11)
	a = m.M
	if c != 0 {
		goto e
	}
f:
	d = Fn11250(m, l0, 8439222, 9)
	a = m.M
	if d == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p == 4 {
		goto g
	}
	r = Fn11633(m, d, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if h != 0 {
		goto c
	}
	i = 8845552
d:
	Fn11873(m, i, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = -1
b:
	return f
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 4 {
		goto i
	}
	n = Fn11633(m, c, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = n
j:
	if 2097144 < uint32(g-8) {
		i = 8844265
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g << 10
	goto f
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	g = l
	goto j
a:
	return 0
c:
	e = Fn11250(m, l0, 8554156, 7)
	a = m.M
	if e == 0 {
		f = b
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if t == 4 {
		goto k
	}
	v = Fn11633(m, e, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
l:
	if j == 1 {
		f = b
		goto b
	}
	i = 8657347
	goto d
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	h = q
	goto h
k:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	j = u
	goto l
}
func Fn6676(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, F, G, H, I, b, s, t, J, K, u, L, v, e, f int32
	var c, N, w, O, k, l, P, x, Q, n, o, R, y, i, z, d int32
	var g, S, A, T, h, B, C, D, U, p, E, V, j, W int32
	var X int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = q - 56
	F = Fn6635(m, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(F)))
	s = q - 36
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == -1 {
		goto g
	}
	u = t
h:
	L = *(*int32)(unsafe.Add(a, _consts[60]))
	v = 4
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(L+u*12+v)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = N & v
	if w != 0 {
		goto i
	}
	if uint32(f) <= uint32(c) {
		d = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = c
	o = Q + c*24 + 8
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if R != 0 {
		i = n
		goto c
	}
	y = n + 1
	if f != y {
		n = y
		o = o + 24
		goto j
	}
	d = e
a:
	g = d
k:
	if g == 0 {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if S != 12 {
		h = g
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if T != 0 {
		h = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
b:
	return
f:
	Fn9523(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	return
g:
	Fn6646(m, b, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	u = K
	goto h
c:
	if uint32(f) <= uint32(i) {
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if w != 0 {
		goto m
	}
	d = z + i*24
	goto a
i:
	if uint32(f) <= uint32(c) {
		d = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = c
	l = O + c<<4 + 8
n:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if P != 0 {
		i = k
		goto c
	}
	x = k + 1
	if f != x {
		k = x
		l = l + 16
		goto n
	}
	d = e
	goto a
m:
	g = z + i<<4
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
d:
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B&65280 == 0 {
		j = h
		goto e
	}
	if B&255 == 10 {
		goto o
	}
	p = h
p:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
	j = p
e:
	X = *(*int64)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l1))) = X
	return
o:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = C + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C)+17)))
	if U == 0 {
		j = D
		goto e
	}
	p = D
	goto p
}
func Fn6946(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, n, o, b, f, p, d, e, g, q, h, r, s, t, u int32
	var i, j, v, w, x, c, y, z, A int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = b - 88
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	A = m.G0
	m.G0 = A + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
c:
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(b-84)))
	if d < 0 {
		goto a
	}
	e = d * 40
	g = d + 1
i:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(q+e)))
	r = *(*int32)(unsafe.Add(a, uint32(h)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if t != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
a:
	j = *(*int32)(unsafe.Add(a, uint32(b-60)))
	if j == 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b-68))))
	if v != 1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b-36)))
	c = 0
	Fn10032(m, j, w, x, c, c, c, c, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
d:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b-68))) = uint8(z)
	goto h
j:
	i = g - 1
	if 0 < i {
		e = e - 40
		g = i
		goto i
	}
	goto a
	goto a
}
func Fn7035(m *base.Module, l0 int32) {
	a := m.M
	var c, l, n, o, p, e, q, r, s, t, u, v, f, w, x, b int32
	var y, d, z, g, A, h, B, i, j, C, D, E, F, k int32
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q = *(*int32)(unsafe.Add(a, uint32(e)+64))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.T0[r].(func(*base.Module, int32))(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn7034(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
b:
	return
g:
	Fn6971(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(f)+64))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b = m.T0[x].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if g&65280 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(h)+64))
	i = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if i != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = F
	k = 4
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	goto f
a:
	return
h:
	j = l0 + 48
	m.T0[i].(func(*base.Module, int32, int32))(m, h, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[46]))
	if D == 0 {
		goto b
	}
	Fn11796(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	goto i
}
func Fn7066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, g, s, t, h, e, u, v, i, w, x, j, y, z, f int32
	var k, l, A, n, o, B, C, D, p, c, E, F, G, q, H, d int32
	_, _ = s, w
	r = m.G0
	b = r - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if g != 0 {
		goto d
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	d = q
b:
	m.G0 = b + 48
	return d
d:
	s = 25551620
	t = *(*int32)(unsafe.Add(a, _consts[61]))
	h = 1
	*(*int32)(unsafe.Add(a, _consts[61])) = t + h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	u = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	Fn10032(m, g, l1 - -64, u, b+16, h, b+32, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	i = -1
	w = 25551620
	x = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = x - 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if j != 6 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	d = 0
	goto b
c:
	return 0
e:
	if j == 0 {
		d = i
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f = b + 16
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if k == 10 {
		goto f
	}
	n = f
	o = k
g:
	switch o&255 - 2 {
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
		p = 8710061
	}
w:
	c = p
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Fn11871(m, 8920103, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	Fn11796(m, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	d = i
	goto b
u:
	p = 8704188
	goto w
i:
	c = 8779819
	goto a
h:
	c = 8799752
	goto a
p:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	c = 8493834
	goto a
t:
	c = 8894789
	goto a
s:
	c = 8890053
	goto a
m:
	c = 8414624
	goto a
r:
	c = 8837936
	goto a
q:
	c = 8838188
	goto a
o:
	c = 8868385
	goto a
l:
	c = 8757634
	goto a
k:
	c = 8493975
	goto a
j:
	c = 8459706
	goto a
n:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = D + 16
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = A
	goto g
}
func Fn7209(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, j, h, 0, k, i)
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
	Fn9524(m, e, e)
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	return
c:
	return
a:
	w = Fn11321(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto c
}
func Fn7324(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, s, b, f, t, g, u, d, v, w, h, i, x, j, k, l int32
	var n, y, o, z, A, p, B, c, q, C, r, D int32
	e = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	f = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != f {
		goto d
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto e
	}
	h = 1
	i = Fn9542(m, d, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		o = i
		goto c
	}
	j = d
	k = 9
	l = h
	n = 4
f:
	Fn9525(m, k, l, 0, n, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	z = Fn11417(m, o, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn11863(m, 2, 9036597, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	r = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto b
	}
	if q&128 != 0 {
		goto g
	}
	Fn9438(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto f
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	o = w
	goto c
g:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn7425(m *base.Module, l0 int32, l1 int32) {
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
	u = 25492672
	e = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = 63
	v = *(*int32)(unsafe.Add(a, _consts[63]))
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
	*(*int32)(unsafe.Add(a, _consts[62])) = l & 511
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
j:
	m.G0 = b + 16
	return
b:
	Fn9525(m, n, f, 0, f, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	goto j
d:
	i = 1
	Fn9524(m, 0, i)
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
	s = Fn9548(m, d, b+12, 1)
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
	*(*int32)(unsafe.Add(a, _consts[63])) = e
	goto g
h:
	l = e
	goto i
}
func Fn7615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, t, f, b, u, v, g, h, w, i, j, k, l, x, c int32
	var y, z, n, o, p, q, A, r, B, C, s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(d) {
		goto d
	}
	if d == 0 {
		goto e
	}
	b = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 6 {
		goto f
	}
	g = 1
	h = Fn9542(m, b, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	i = 9
	j = b
	k = g
	l = 4
g:
	Fn9525(m, i, k, 0, l, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = o - 97
	if int32(1)<<(uint(p)%32)&2502657 != 0 {
		goto h
	}
	q = 0
i:
	if q == 0 {
		goto j
	}
	r = Fn7600(m, base.I32_extend8_s(o))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	C = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if C&64 != 0 {
		goto k
	}
	s = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	return
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == 1 {
		goto m
	}
	Fn9533(m, 1, 8601750, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
d:
	e = 1
	Fn9524(m, 0, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = 0
		i = e
		j = f
		k = 0
		l = f
		goto g
	}
a:
	return
e:
	n = 9004428
	goto c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	c = v
	goto b
m:
	n = c + 16
	goto c
h:
	q = base.B2i32(uint32(p) <= 21)
	goto i
j:
	Fn9533(m, 1, 9272641, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
k:
	s = 6
	goto l
}
func Fn7646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, j, e, k, l, n, b, o, p, q, r, f, g, s, t int32
	var u, c, v, h, w int32
	d = 25637248
	i = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[65])) = i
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
	h = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	w = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (w - h) >> 4
	return 0
a:
	e = *(*int32)(unsafe.Add(a, _consts[65]))
	k = *(*int32)(unsafe.Add(a, _consts[66]))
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
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = r + 16
	goto b
e:
	Fn11217(m, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[65]))
		b = n
		goto f
	}
g:
	return 0
c:
	g = *(*int32)(unsafe.Add(a, _consts[65]))
	s = *(*int32)(unsafe.Add(a, _consts[66]))
	if g == s {
		goto h
	}
	c = g
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 8
	v = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = v + 16
	goto d
h:
	Fn11217(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, _consts[65]))
	c = u
	goto i
}
func Fn7752(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, v, w, x, f, y, c, z, A, g, h, B, i, d, C, D int32
	var j, k, E, l, n, o, p, q, r, F, e, s, G, t, H, I int32
	var u, J int32
	b = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < b {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto e
	}
	c = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	g = 1
	h = Fn9542(m, c, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 0 {
		l = c
		n = g
		goto g
	}
	i = h
h:
	d = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 6 {
		goto i
	}
	j = 2
	k = Fn9542(m, d, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	l = d
	n = j
g:
	o = 4
	p = l
	q = n
	r = 9
j:
	Fn9525(m, r, q, 0, o, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	J = m.G0
	m.G0 = J + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = Fn7748(m, e, 23079756)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t == 0 {
		goto l
	}
	H = m.T0[t].(func(*base.Module, int32, int32) int32)(m, i, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto m
	}
	u = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto b
e:
	f = 2
	Fn9524(m, f, f)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		o = 0
		p = b
		q = b
		r = 1
		goto j
	}
a:
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	i = A
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	e = D
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
m:
	u = 3
	goto n
}
func Fn7763(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn9548(m, d, b+12, n)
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
	Fn9525(m, g, e, 0, h, f)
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
	z = *(*int32)(unsafe.Add(a, _consts[67]))
	o = Fn11502(m, y, 8511751, z)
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
	D = Fn12047(m, B, C)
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
	Fn9524(m, j, 2)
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
func Fn7896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, c, k, f, l, n, o, g, p, h, q, r, d, e, s int32
	var t, u, v, w, x, i, y int32
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 6 {
		d = l1
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if f&65280 != 0 {
		goto d
	}
	g = f
e:
	if g&255 == 6 {
		goto f
	}
	h = Fn9554(m, b, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if h != 0 {
		d = b
		e = h
		goto b
	}
	Fn9530(m, 1, 4, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = b
g:
	Fn11796(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
b:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if s != 7 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn7893(m, l0, e, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	if d != b {
		goto h
	}
	i = d
	goto g
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	g = o
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	d = b
	e = p
	goto b
a:
	return
i:
	Fn9530(m, 2, 6, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	goto c
}
func Fn7930(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn9542(m, d, l)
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
	q = Fn9542(m, b, p)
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
	F = Fn7769(m, o+t, r+t, e, u, l1)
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
	Fn9525(m, f, h, 0, i, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
e:
	Fn9524(m, 2, -1)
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
	Fn9517(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7943(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn9548(m, c, b+12, g)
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
	Fn9525(m, q, p, 0, n, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	return
c:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if D == 0 {
		goto j
	}
d:
	Fn9048(m, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto i
e:
	f = 2
	Fn9524(m, f, f)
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
	i = Fn9542(m, d, h)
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
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(E)
	goto d
	goto d
}
func Fn8044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, h, x, X, Y, o, p, Z, y, q, z, i, j, aa, A, ab int32
	var ac, B, r, C, s, d, ad, b, ae, e, af, c, t, D, ag, ah int32
	var E, F, u, ai, aj, ak, G, al, g, H, am, an, I, J, ao, k int32
	var ap, aq, K, L, N, ar, l, O, as, P, at, Q, R, S, v, T int32
	var au, n, av, aw, U, ax, w, ay, V, az, f int32
	_ = X
	W = m.G0
	h = W - 16
	m.G0 = h
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto j
	}
	o = x
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(p+(Z|o)<<2)))
	if y == -1 {
		goto l
	}
	q = y + p
	z = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if z == l2 {
		s = q
		goto d
	}
	i = q
	j = z
m:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aa != o {
		goto b
	}
	if j == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if A != ab {
		goto b
	}
	ac = Fn27942(m, j+16, l2+16, A)
	a = m.M
	if ac == 0 {
		s = i
		goto d
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B == -1 {
		goto n
	}
	r = B + p
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if C != l2 {
		i = r
		j = C
		goto m
	}
	s = r
d:
	d = s
e:
	if d == 0 {
		f = -1
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ad != 12 {
		n = d
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ae != 0 {
		n = b
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if af&64 != 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+184))
	K = *(*int32)(unsafe.Add(a, uint32(aq+(b-e-32)>>2)))
	if K != 0 {
		T = K
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+108))
	if N != 0 {
		goto q
	}
r:
	S = 0
s:
	v = S
t:
	if v == 0 {
		goto u
	}
	T = v
p:
	au = *(*int32)(unsafe.Add(a, uint32(T)+28))
	if au&33554431 != 0 {
		f = 0
		goto a
	}
u:
	f = -1
a:
	m.G0 = h + 16
	return f
j:
	X = Fn11765(m, l2)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = Y
	goto k
l:
	d = 0
	goto e
n:
	d = 0
	goto e
f:
	av = Fn11283(m, l0, l2, n)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	if av == 0 {
		goto v
	}
	w = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ay == w {
		f = w
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
	f = w
	goto a
o:
	c = e
w:
	t = (b - c - 32) >> 4
	if t < 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if ag <= t {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D)+184))
	E = *(*int32)(unsafe.Add(a, uint32(ah+t<<2)))
	if E == 0 {
		J = c
		goto i
	}
	k = E
c:
	v = k
	goto t
i:
	ao = Fn11592(m, J, b)
	a = m.M
	k = ao
	goto c
x:
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+184))
	I = *(*int32)(unsafe.Add(a, uint32(an+(b-g-32)>>2)))
	if I != 0 {
		k = I
		goto c
	}
	J = g
	goto i
h:
	F = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u < F {
		k = F
		goto c
	}
	if 1073741824 <= uint32(u) {
		goto y
	}
	g = c
	H = u
z:
	if H&1073741824 != 0 {
		c = g
		goto w
	}
	goto x
y:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = Fn11325(m, 25636660, ai)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	G = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(G)+12))
	g = G
	H = al
	goto z
q:
	ar = *(*int32)(unsafe.Add(a, uint32(L)+104))
	l = ar
	O = N * 24
A:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if as != 0 {
		goto B
	}
C:
	Q = 24
	R = O - Q
	if R != 0 {
		l = l + Q
		O = R
		goto A
	}
	goto r
B:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if at == b-e {
		S = P
		goto s
	}
	goto C
g:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = l3
	U = 0
	Fn8924(m, U, 2, 8546360, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto g
	}
	f = U
	goto a
}
func Fn8068(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, f, g, o, h, p, q, i, e, r, j, s, d, b, c int32
	var t, k, u int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = f + 32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	switch o {
	case 0:
		goto c
	default:
		i = g
	case 10:
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	if e <= 255 {
		goto f
	}
	j = e - 260
	if uint32(j) <= 151 {
		goto g
	}
	d = 0
h:
	if d == 0 {
		goto i
	}
	b = Fn27955(m, d)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(u)
	return
b:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	i = q + 8
	goto e
c:
	h = 0
	Fn11869(m, h, 8656313, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(e&255<<2)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[69])))
	d = s
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
j:
	base.MemoryCopy(m, k, d, b)
	goto k
}
func Fn8070(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9542(m, d, i)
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
	Fn9525(m, r, u, 0, s, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
b:
	Fn8062(m, l1, k, f, 0)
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
	Fn9524(m, h, 2)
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
	B = Fn9548(m, e, b+12, n)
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
func Fn8142(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9542(m, b, 1)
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
	Fn9525(m, j, l, 0, n, k)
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
	Fn9650(m, z, r, 8822797, 8, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn9646(m, x, p, 8822797, 8)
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
	Fn9524(m, f, f)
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
func Fn8143(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9542(m, b, 1)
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
	Fn9525(m, j, l, 0, n, k)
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
	Fn9650(m, z, r, 8877130, 8, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn9646(m, x, p, 8877130, 8)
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
	Fn9524(m, f, f)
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
	i = Fn9542(m, b, 1)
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
	Fn9525(m, j, l, 0, n, k)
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
	Fn9650(m, z, r, 8399427, 5, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn9646(m, x, p, 8399427, 5)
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
	Fn9524(m, f, f)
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
	i = Fn9542(m, b, 1)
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
	Fn9525(m, j, l, 0, n, k)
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
	Fn9650(m, z, r, 8466476, 8, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn9646(m, x, p, 8466476, 8)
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
	Fn9524(m, f, f)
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
func Fn8152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, j, k, l, n, o, c, p, q, d, e int32
	var b, f int64
	_, _ = l, p
	g = Fn2978(m, 25632200, 8192)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	*(*int64)(unsafe.Add(a, _consts[71])) = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = 25632200
	i = Fn3537(m, 25632496)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	base.MemoryCopy(m, int32(25632240), int32(21948592), int32(256))
	k = 255
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(k)
	d = 0
c:
	if d == -1 {
		goto d
	}
	e = 0
e:
	return e
b:
	l = Fn3539(m, 25632496, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, _consts[74])) = b
	*(*int64)(unsafe.Add(a, _consts[75])) = b
	*(*int64)(unsafe.Add(a, _consts[76])) = b
	*(*int64)(unsafe.Add(a, _consts[77])) = b
	*(*int64)(unsafe.Add(a, _consts[78])) = b
	Fn3555(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, _consts[71])) = f
	*(*int64)(unsafe.Add(a, _consts[79])) = f
	c = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = c
	p = Fn2980(m, 25632200, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int64)(unsafe.Add(a, _consts[80])) = 0
		*(*int32)(unsafe.Add(a, _consts[81])) = 0
		d = -1
		goto c
	}
a:
	return 0
d:
	e = -1
	goto e
}
func Fn8241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a0, k, f, z, l, a1, ah, ai, A, a2, aj, B, a3, ak, v, al int32
	var am, an, C, a4, ao, ap, D, a5, aq, E, F, G, a6, ar, g, b int32
	var a7, q, a8, a9, ba, bb, bc, bd, be, H, bf, n, as, at, bg, au int32
	var I, bh, av, J, bi, aw, ax, w, ay, az, K, bj, aA, L, bk, aB int32
	var N, O, P, bl, aC, h, c, bm, r, aD, bn, bo, bp, bq, br, bs int32
	var bt, Q, bu, o, aE, aF, bv, aG, R, bw, aH, S, bx, aI, aJ, x int32
	var aK, aL, T, by, aM, U, bz, aN, V, W, X, bA, aO, i, d, bB int32
	var s, bC, bD, bE, bF, bG, bH, bI, Y, bJ, p, aP, aQ, bK, aR, Z int32
	var bL, aS, aa, bM, aT, aU, y, aV, aW, ab, bN, aX, ac, bO, aY, ad int32
	var ae, af, bP, aZ, j, u, t, bQ, bR, bS, bT, bU, bV, bW, ag, bX int32
	var e int32
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	f = 1
	if l0 == 0 {
		e = f
		goto a
	}
	if l1 == 0 {
		e = f
		goto a
	}
	if uint32(l2) <= uint32(l1) {
		e = f
		goto a
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(z)
	l = k + 12
	if uint32(l2) <= uint32(l1) {
		g = z
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ah = a1 - 48
	switch ah {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3, 4, 5, 6, 7, 8, 9:
		goto u
	default:
		g = z
	}
b:
	b = g
f:
	if b == 0 {
		e = f
		goto a
	}
	if uint32(l2) <= uint32(b) {
		e = f
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a7 != 46 {
		e = f
		goto a
	}
	q = k + 12
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch a8 - 1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
y:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bf)
	n = k + 12
	as = b + 1
	at = 0
	if uint32(l2) <= uint32(as) {
		h = at
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	au = bg - 48
	switch au {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3, 4, 5, 6, 7, 8, 9:
		goto C
	default:
		h = at
	}
c:
	c = h
g:
	if c == 0 {
		e = f
		goto a
	}
	if uint32(l2) <= uint32(c) {
		e = f
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bm != 46 {
		e = f
		goto a
	}
	r = k + 12
	aD = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch bn - aD {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
G:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bu)
	o = k + 12
	aE = c + 1
	aF = 0
	if uint32(l2) <= uint32(aE) {
		i = aF
		goto d
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aG = bv - 48
	switch aG {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3, 4, 5, 6, 7, 8, 9:
		goto K
	default:
		i = aF
	}
d:
	d = i
h:
	if d == 0 {
		e = f
		goto a
	}
	if uint32(l2) <= uint32(d) {
		e = f
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bB != 46 {
		e = f
		goto a
	}
	s = k + 12
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch bC - 1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
O:
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bJ)
	p = k + 12
	aP = d + 1
	aQ = 0
	if uint32(l2) <= uint32(aP) {
		j = aQ
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aR = bK - 48
	switch aR {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3, 4, 5, 6, 7, 8, 9:
		goto S
	default:
		j = aQ
	}
e:
	u = j
i:
	if u != l2 {
		e = f
		goto a
	}
	t = k + 12
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch bQ - 1 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
	}
W:
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bX)
	e = 0
a:
	m.G0 = k + 16
	return e
u:
	Fn8244(m, l, ah&255)
	a = m.M
	G = l1 + 1
	if uint32(l2) <= uint32(G) {
		g = l2
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ar = a6 - 48
	if 9 < uint32(ar&255) {
		g = G
		goto b
	}
	Fn8244(m, l, ar&255)
	a = m.M
	g = l1 + 2
	goto b
t:
	Fn8244(m, l, 2)
	a = m.M
	v = l1 + 1
	if uint32(l2) <= uint32(v) {
		goto X
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	am = al - 48
	switch am {
	case 0, 1, 2, 3, 4:
		goto Y
	case 5:
		goto Z
	case 6, 7, 8, 9:
		goto aa
	default:
		g = v
		goto b
	}
s:
	ai = 1
	Fn8244(m, l, ai)
	a = m.M
	A = l1 + ai
	if uint32(l2) <= uint32(A) {
		goto ab
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aj = (a2 - 48) & 255
	if 9 < uint32(aj) {
		g = A
		goto b
	}
	Fn8244(m, l, aj)
	a = m.M
	B = l1 + 2
	if uint32(l2) <= uint32(B) {
		g = l2
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ak = (a3 - 48) & 255
	if 9 < uint32(ak) {
		g = B
		goto b
	}
	Fn8244(m, l, ak)
	a = m.M
	b = l1 + 3
	goto f
r:
	Fn8244(m, l, 0)
	a = m.M
	b = l1 + 1
	goto f
ab:
	b = l2
	goto f
X:
	b = l2
	goto f
j:
	Fn8244(m, l, F&255)
	a = m.M
	b = v + E
	goto f
aa:
	E = 1
	F = am
	goto j
Z:
	Fn8244(m, l, 5)
	a = m.M
	ap = 2
	D = l1 + ap
	if uint32(l2) <= uint32(D) {
		g = l2
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aq = a5 - 48
	if uint32(aq&255) < 6 {
		E = ap
		F = aq
		goto j
	}
	g = D
	goto b
Y:
	Fn8244(m, l, (al-48)&255)
	a = m.M
	an = 2
	C = l1 + an
	if uint32(l2) <= uint32(C) {
		g = l2
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ao = a4 - 48
	if uint32(ao&255) < 10 {
		E = an
		F = ao
		goto j
	}
	g = C
	goto b
k:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	goto y
x:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	H = bc + (bd*10 + be*100)
	goto k
w:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	H = ba + bb*10
	goto k
v:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	H = a9
	goto k
C:
	Fn8244(m, n, au&255)
	a = m.M
	P = b + 2
	if uint32(l2) <= uint32(P) {
		h = l2
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aC = bl - 48
	if 9 < uint32(aC&255) {
		h = P
		goto c
	}
	Fn8244(m, n, aC&255)
	a = m.M
	h = b + 3
	goto c
B:
	ax = 2
	Fn8244(m, n, ax)
	a = m.M
	w = b + ax
	if uint32(l2) <= uint32(w) {
		goto ac
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	az = ay - 48
	switch az {
	case 0, 1, 2, 3, 4:
		goto ad
	case 5:
		goto ae
	case 6, 7, 8, 9:
		goto af
	default:
		h = w
		goto c
	}
A:
	Fn8244(m, n, 1)
	a = m.M
	I = b + 2
	if uint32(l2) <= uint32(I) {
		goto ag
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	av = (bh - 48) & 255
	if 9 < uint32(av) {
		h = I
		goto c
	}
	Fn8244(m, n, av)
	a = m.M
	J = b + 3
	if uint32(l2) <= uint32(J) {
		h = l2
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aw = (bi - 48) & 255
	if 9 < uint32(aw) {
		h = J
		goto c
	}
	Fn8244(m, n, aw)
	a = m.M
	c = b + 4
	goto g
z:
	Fn8244(m, n, 0)
	a = m.M
	c = b + 2
	goto g
ag:
	c = l2
	goto g
ac:
	c = l2
	goto g
l:
	Fn8244(m, n, O&255)
	a = m.M
	c = w + N
	goto g
af:
	N = 1
	O = az
	goto l
ae:
	Fn8244(m, n, 5)
	a = m.M
	L = b + 3
	if uint32(l2) <= uint32(L) {
		h = l2
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aB = bk - 48
	if uint32(aB&255) < 6 {
		N = 2
		O = aB
		goto l
	}
	h = L
	goto c
ad:
	Fn8244(m, n, (ay-48)&255)
	a = m.M
	K = b + 3
	if uint32(l2) <= uint32(K) {
		h = l2
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aA = bj - 48
	if uint32(aA&255) < 10 {
		N = 2
		O = aA
		goto l
	}
	h = K
	goto c
m:
	*(*uint8)(unsafe.Add(a, uint32(l0+aD))) = uint8(Q)
	goto G
F:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	Q = br + (bs*10 + bt*100)
	goto m
E:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	Q = bp + bq*10
	goto m
D:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	Q = bo
	goto m
K:
	Fn8244(m, o, aG&255)
	a = m.M
	X = c + 2
	if uint32(l2) <= uint32(X) {
		i = l2
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aO = bA - 48
	if 9 < uint32(aO&255) {
		i = X
		goto d
	}
	Fn8244(m, o, aO&255)
	a = m.M
	i = c + 3
	goto d
J:
	aJ = 2
	Fn8244(m, o, aJ)
	a = m.M
	x = c + aJ
	if uint32(l2) <= uint32(x) {
		goto ah
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aL = aK - 48
	switch aL {
	case 0, 1, 2, 3, 4:
		goto ai
	case 5:
		goto aj
	case 6, 7, 8, 9:
		goto ak
	default:
		i = x
		goto d
	}
I:
	Fn8244(m, o, 1)
	a = m.M
	R = c + 2
	if uint32(l2) <= uint32(R) {
		goto al
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aH = (bw - 48) & 255
	if 9 < uint32(aH) {
		i = R
		goto d
	}
	Fn8244(m, o, aH)
	a = m.M
	S = c + 3
	if uint32(l2) <= uint32(S) {
		i = l2
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aI = (bx - 48) & 255
	if 9 < uint32(aI) {
		i = S
		goto d
	}
	Fn8244(m, o, aI)
	a = m.M
	d = c + 4
	goto h
H:
	Fn8244(m, o, 0)
	a = m.M
	d = c + 2
	goto h
al:
	d = l2
	goto h
ah:
	d = l2
	goto h
n:
	Fn8244(m, o, W&255)
	a = m.M
	d = x + V
	goto h
ak:
	V = 1
	W = aL
	goto n
aj:
	Fn8244(m, o, 5)
	a = m.M
	U = c + 3
	if uint32(l2) <= uint32(U) {
		i = l2
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aN = bz - 48
	if uint32(aN&255) < 6 {
		V = 2
		W = aN
		goto n
	}
	i = U
	goto d
ai:
	Fn8244(m, o, (aK-48)&255)
	a = m.M
	T = c + 3
	if uint32(l2) <= uint32(T) {
		i = l2
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aM = by - 48
	if uint32(aM&255) < 10 {
		V = 2
		W = aM
		goto n
	}
	i = T
	goto d
o:
	*(*uint8)(unsafe.Add(a, uint32(l0+2))) = uint8(Y)
	goto O
N:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	Y = bG + (bH*10 + bI*100)
	goto o
M:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	Y = bE + bF*10
	goto o
L:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	Y = bD
	goto o
S:
	Fn8244(m, p, aR&255)
	a = m.M
	af = d + 2
	if uint32(l2) <= uint32(af) {
		j = l2
		goto e
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aZ = bP - 48
	if 9 < uint32(aZ&255) {
		j = af
		goto e
	}
	Fn8244(m, p, aZ&255)
	a = m.M
	j = d + 3
	goto e
R:
	aU = 2
	Fn8244(m, p, aU)
	a = m.M
	y = d + aU
	if uint32(l2) <= uint32(y) {
		goto am
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aW = aV - 48
	switch aW {
	case 0, 1, 2, 3, 4:
		goto an
	case 5:
		goto ao
	case 6, 7, 8, 9:
		goto ap
	default:
		j = y
		goto e
	}
Q:
	Fn8244(m, p, 1)
	a = m.M
	Z = d + 2
	if uint32(l2) <= uint32(Z) {
		goto aq
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aS = (bL - 48) & 255
	if 9 < uint32(aS) {
		j = Z
		goto e
	}
	Fn8244(m, p, aS)
	a = m.M
	aa = d + 3
	if uint32(l2) <= uint32(aa) {
		j = l2
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aT = (bM - 48) & 255
	if 9 < uint32(aT) {
		j = aa
		goto e
	}
	Fn8244(m, p, aT)
	a = m.M
	u = d + 4
	goto i
P:
	Fn8244(m, p, 0)
	a = m.M
	u = d + 2
	goto i
aq:
	u = l2
	goto i
am:
	u = l2
	goto i
p:
	Fn8244(m, p, ae&255)
	a = m.M
	u = y + ad
	goto i
ap:
	ad = 1
	ae = aW
	goto p
ao:
	Fn8244(m, p, 5)
	a = m.M
	ac = d + 3
	if uint32(l2) <= uint32(ac) {
		j = l2
		goto e
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aY = bO - 48
	if uint32(aY&255) < 6 {
		ad = 2
		ae = aY
		goto p
	}
	j = ac
	goto e
an:
	Fn8244(m, p, (aV-48)&255)
	a = m.M
	ab = d + 3
	if uint32(l2) <= uint32(ab) {
		j = l2
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aX = bN - 48
	if uint32(aX&255) < 10 {
		ad = 2
		ae = aX
		goto p
	}
	j = ab
	goto e
q:
	*(*uint8)(unsafe.Add(a, uint32(l0+3))) = uint8(ag)
	goto W
V:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	ag = bU + (bV*10 + bW*100)
	goto q
U:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	ag = bS + bT*10
	goto q
T:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	ag = bR
	goto q
}
func Fn8375(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, f, h, p, q, g, c, r, s, t, u int32
	var v, d, e, w, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = Fn9560(m, k, 8719175, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(o-16)))
	if f == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = -1
	if f == 0 {
		d = g
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if c == 0 {
		d = g
		goto a
	}
	switch q - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		d = g
	}
a:
	e = d
d:
	if e == -1 {
		goto j
	}
	if e != 0 {
		goto k
	}
	i = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
c:
	m.G0 = b + 16
	return
b:
	return
e:
	h = 0
	Fn11869(m, h, 8997141, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto c
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = v
	goto a
h:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e = u
	goto d
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+276))
	e = int32(uint32(t)>>2) & 1
	goto d
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if r != 0 {
		d = 1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+104))
	e = base.B2i32(s != 0)
	goto d
j:
	Fn9533(m, 1, 8390675, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
k:
	i = 3
	goto l
}
func Fn8443(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, o, p, q, g, r, s, t, u, h, i, v, d, j, k int32
	var e, w, f, l, x, y, z, A, B, C, n int32
	c = m.G0
	b = c + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -8
	if p == 8 {
		goto d
	}
	g = 0
e:
	r = Fn9561(m, o, g, 8990639, c+-48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	h = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if h == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if d == 0 {
		goto g
	}
	j = 1
	k = 0
	e = Fn12257(m, d, -1, k)
	a = m.M
	if e == k {
		f = j
		goto c
	}
	if d == e {
		f = j
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = base.B2i32(w&255 != 0)
c:
	l = f
h:
	if l != 0 {
		goto i
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = Fn13146(m, h, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto j
	}
	n = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = b - -64
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	i = 0
	Fn11869(m, i, 8490453, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	l = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826257
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	Fn9533(m, 2, 8683396, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	n = 2
	goto k
}
func Fn8513(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, q, b, r, s, t, u, i, e, v, j, k, l, w, f, n int32
	var x, o, g, y, c, d, z, p, A int32
	h = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	s = Fn9560(m, r, 8701689, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(u-32)))
	if i != 0 {
		goto d
	}
e:
	Fn11873(m, 8490889, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
f:
	j = 8
	k = b + j
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = m.G0
	f = w - 16
	m.G0 = f
	if l&j == 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(e)+32))
	o = x
i:
	g = Fn27671(m, o, f+12, l, e+8)
	a = m.M
	if k == 0 {
		goto c
	}
	if g == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
c:
	m.G0 = f + 16
	if g == 0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = Fn9485(m, c&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	p = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(A)
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	if e != 0 {
		goto f
	}
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if n != 0 {
		o = n
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	base.MemoryCopy(m, p, g, c)
	goto l
}
func Fn8656(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, r, s, c, t, u, v, j, k, b, d, e, f, l, n, o int32
	var w, g, p, q, h, x, y int32
	i = 0
	if l0 == i {
		goto d
	}
	r = Fn27955(m, l0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[83]))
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
	Fn8924(m, o, 2, 8518449, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn8925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, k, l, d, n, b, o, p, q, r, s, e, t int32
	var u, f, v, w, x, g, y int32
	var z, A int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	j = Fn9560(m, i, 8719175, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Fn11639(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = Fn9461(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 77309411328
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(p)
	z = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	q = int32(*(*uint16)(unsafe.Add(a, _consts[86])))
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(q)
	r = Fn11408(m, b, d, 1, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	e = 3
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if t&64 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	f = u - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	g = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
d:
	e = 2
	goto e
}
func Fn9118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, k, i, l, j, f, n, c, o, g, d, p, q, r, b, s int32
	var t, u, v, w, e int32
	if l2&64 != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	i = Fn11325(m, k, l1)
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
	q = Fn9493(m, 1, 20)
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
	t = Fn11296(m, f, l1, c)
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
	Fn9438(m, b)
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
	d = Fn27977(m, g)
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
	Fn27978(m, b)
	a = m.M
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return -1
}
func Fn9208(m *base.Module) {
	a := m.M
	var n, c, b, o, p, q, g, h, e, f, i, r, s, j, k, l int32
	var d int32
	_ = p
	n = m.G0
	c = n - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1000 <= uint32(b) {
		goto a
	}
	if uint32(b) <= 7 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[90]))
	h = b - 8
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(e) <= uint32(h) {
		goto c
	}
	j = b
	k = g
d:
	l = j
	d = k + h*12
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = d
	*(*int32)(unsafe.Add(a, _consts[87])) = l + 1
f:
	m.G0 = c + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn8924(m, 0, 2, 8667735, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = 25561360
		q = *(*int32)(unsafe.Add(a, _consts[88]))
		*(*int32)(unsafe.Add(a, _consts[88])) = q + 1
		goto f
	}
g:
	return
b:
	l = b
	d = b*12 + 25561372
	goto e
c:
	if e != 0 {
		goto h
	}
	f = 8
i:
	i = Fn9486(m, g, f*12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = f
	*(*int32)(unsafe.Add(a, _consts[90])) = i
	s = *(*int32)(unsafe.Add(a, _consts[87]))
	j = s
	k = i
	goto d
h:
	f = e << 1
	goto i
}
func Fn9228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = Fn9469(m)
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
	af = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if ag == 1 {
		goto i
	}
j:
	if l2 == 0 {
		goto f
	}
	ah = Fn27955(m, l2)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[94]))
	aj = Fn11512(m, l2, ah, b, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if aj != 0 {
		goto f
	}
	Fn27978(m, b)
	a = m.M
	return 0
g:
	ab = Fn9436(m, 144)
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
	I = 25491476
l:
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	am = Fn11500(m, b, al)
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
	aq = Fn27955(m, w)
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
	I = 25491480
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
func Fn9561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = *(*int32)(unsafe.Add(a, _consts[95]))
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
	aq = Fn9557(m, l0, g, b+28, 0)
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
	l = *(*int32)(unsafe.Add(a, _consts[95]))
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
	r = *(*int32)(unsafe.Add(a, _consts[95]))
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
	Fn11865(m, 16, 9252257, b)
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
	G = 8675452
x:
	I = G
	goto p
m:
	af = *(*int32)(unsafe.Add(a, _consts[96]))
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
	P = 8675452
z:
	R = P
	goto t
q:
	al = *(*int32)(unsafe.Add(a, _consts[96]))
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
func Fn9610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, g, f, h, i, j, d, e, k, l, n int32
	c = m.G0
	b = c + -64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if l0 == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch l0 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn11863(m, l3, 8503225, c+-48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = b - -64
	return
c:
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f&768 == 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn11863(m, l3, 8870221, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
f:
	if l0 == 1 {
		goto a
	}
	if f&3072 == 0 {
		goto a
	}
	goto g
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	Fn11863(m, l3, 8464333, c+-16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Fn11863(m, l3, 8503819, c+-32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, i, j, f, g, h, r, k, c, s, t, d int32
	var u, v, l, w, x, y, e, z, A int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	p = Fn9560(m, o, 8631468, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&64 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
a:
	m.G0 = b + 16
	return
b:
	return
d:
	j = *(*int32)(unsafe.Add(a, _consts[95]))
	if j != 0 {
		goto f
	}
g:
	c = 0
c:
	if c != 0 {
		goto h
	}
	l = 0
	Fn11869(m, l, 8513740, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
f:
	f = j
i:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if k != 0 {
		f = k
		goto i
	}
	goto g
j:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r != 1 {
		c = h
		goto c
	}
	if h != 0 {
		c = h
		goto c
	}
	goto k
h:
	Fn11863(m, 8192, 8909587, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[46]))
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn9804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, n, o, h, i, j, b, k, p, q, r, c, s, e, t, u int32
	var f, v, w, d, x, y, l, z, A int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if n&8 != 0 {
		goto d
	}
	h = 0
e:
	if g != 0 {
		goto f
	}
	i = 0
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = b + 48
	p = *(*int32)(unsafe.Add(a, uint32(b)+204))
	q = *(*int32)(unsafe.Add(a, uint32(b)+208))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	if r&4 == 0 {
		goto h
	}
	c = Fn9469(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.MemoryCopy(m, c, k, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if t&64 != 0 {
		f = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	f = c
b:
	Fn10032(m, f, p, q, l1, g, i, h, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn10755(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	Fn9438(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = o
	goto e
f:
	i = l0 + 48
	goto g
h:
	f = k
	goto b
a:
	return
}
func Fn9835(m *base.Module) {
	a := m.M
	var b, c, h, d, i, j, k, l, e, n, o, p, f, q, r, s int32
	var g, t, u, v int32
	b = *(*int32)(unsafe.Add(a, _consts[97]))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	d = h - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	if c&128 != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[97])) = 0
	Fn11750(m, 25635584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn11750(m, 25635876)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn11750(m, 25635944)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[98]))
	if e != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, _consts[99]))
	if f != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, _consts[100]))
	if g != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
	return
c:
	Fn27978(m, b)
	a = m.M
	goto b
a:
	return
d:
	Fn11312(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn9482(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 0
	goto e
f:
	Fn11312(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn9482(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 0
	goto g
h:
	Fn11312(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn9482(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
	goto i
}
func Fn10032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var i, a, c, j, k, l, d, e, n, f, g, o, h, p, q int32
	i = m.G0
	a = i - 96
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 48
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = l4
	if l3 != 0 {
		goto d
	}
	c = a + 80
e:
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = l6
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = l7
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	j = Fn10030(m, a+32, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[46]))
	if l != 0 {
		goto b
	}
	d = 9355702
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if e != 0 {
		goto f
	}
	f = d
	g = d
g:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	h = 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = o + h
	Fn11865(m, h, 8558668, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = l3
	goto e
b:
	if l3 == 0 {
		goto h
	}
c:
	m.G0 = a + 96
	return
a:
	return
f:
	n = *(*int32)(unsafe.Add(b, uint32(e)+4))
	f = n + 16
	g = 9158084
	goto g
h:
	Fn11796(m, a+80)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, p, q, b, r, e, j, s, t, f, u, c, v, g, w int32
	var x, h, k, y, z, i, A, l, B, n, C, D, E int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p == 12 {
		goto e
	}
	b = d
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 10 {
		f = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	j = e + 8
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if s == 0 {
		f = j
		goto a
	}
	Fn11174(m, e, 0, l1, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = j
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + x
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if k&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if A == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	return E + 28
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	b = q
	goto f
a:
	Fn11693(m, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		c = f
		goto g
	}
b:
	return 0
}
func Fn10416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, d, p, q, b, r, e, j, s, t, f, u, c, v, g, w int32
	var x, h, k, y, z, i, A, l, B, n, C, D, E int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p == 12 {
		goto e
	}
	b = d
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 10 {
		f = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	j = e + 8
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if s == 0 {
		f = j
		goto a
	}
	Fn11174(m, e, 0, l1, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = j
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + x
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if k&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if A == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	return E + 28
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	b = q
	goto f
a:
	Fn11695(m, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		c = f
		goto g
	}
b:
	return 0
}
func Fn11036(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11796(m, e)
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
	u = *(*int32)(unsafe.Add(a, _consts[46]))
	if u != 0 {
		goto f
	}
	w = 25491588
	x = *(*int32)(unsafe.Add(a, _consts[102]))
	g = x - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 0 {
		goto g
	}
h:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if y == 1 {
		goto i
	}
	i = h
j:
	return i
b:
	k = *(*int32)(unsafe.Add(a, _consts[48]))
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
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
i:
	z = Fn10119(m, l0, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = z
	goto j
}
func Fn11198(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, c, h, i, f, j, k, l, r, g, n, s, d int32
	var t, e, u, v int32
	var w int64
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if h != 3 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if i&1 != 0 {
		e = 8646742
		goto a
	}
	if i&2 != 0 {
		e = 8590484
		goto a
	}
	f = c + 192
	j = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if j&65280 == 0 {
		d = f
		goto b
	}
	if j&255 == 10 {
		goto f
	}
	g = f
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s + 1
	d = g
b:
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
c:
	m.G0 = b + 16
	return
d:
	Fn9523(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto c
	}
h:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn11869(m, u, 8573412, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto h
	}
	goto c
i:
	e = 8919433
	goto a
e:
	if h != 0 {
		goto i
	}
	e = 8903031
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = k + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if r == 0 {
		d = l
		goto b
	}
	g = l
	goto g
}
func Fn11259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, f, o, g, h, p, q, r, s, i, j, k, l, t int32
	var u, v, w, d, x, e int32
	n = m.G0
	b = n - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = c << 1
	if 33554432 <= uint32(c) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if p&128 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = g << 2
	j = s<<4 - i
	k = c<<5 | 8
	l = i + h
	if l1 != 0 {
		goto f
	}
	v = Fn9487(m, l, k, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
b:
	if d == 0 {
		e = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d - x<<2
	e = 0
c:
	m.G0 = b + 16
	return e
d:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn9433(m, l1, 9228268, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = -1
		goto c
	}
a:
	return 0
e:
	q = Fn9492(m, h+g<<2, c<<5|8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
	goto b
f:
	t = Fn9501(m, l, k, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto b
}
func Fn11487(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, q, r, s, c, d, t, e, i, j, f, u, k, v int32
	var w, x, y, z, g, l, n, h int32
	var A, B int64
	_ = u
	b = Fn9458(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Fn9495(m, p, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	c = *(*int32)(unsafe.Add(a, _consts[105]))
	d = *(*int32)(unsafe.Add(a, _consts[106]))
	if c < d {
		goto b
	}
	e = d - -64
	i = c + 1
	if i < e {
		goto c
	}
	j = i
d:
	f = e + (d^-1+j)&-64
	*(*int32)(unsafe.Add(a, _consts[106])) = f
	u = 25640748
	k = *(*int32)(unsafe.Add(a, _consts[107]))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if v == 1 {
		goto e
	}
	y = Fn9490(m, k, 4, f, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
f:
	*(*int32)(unsafe.Add(a, _consts[107])) = g
	l = *(*int32)(unsafe.Add(a, _consts[105]))
	n = l
	h = g + l<<2
g:
	*(*int32)(unsafe.Add(a, _consts[109])) = h + 4
	*(*int32)(unsafe.Add(a, _consts[105])) = n + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	return
a:
	return
b:
	t = *(*int32)(unsafe.Add(a, _consts[109]))
	n = c
	h = t
	goto g
c:
	j = e
	goto d
e:
	w = Fn9491(m, k, 4, f, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w
	goto f
}
func Fn11488(m *base.Module, l0 int32) {
	a := m.M
	var b, j, e, k, f, l, n, o, p, q, r, c, s, g, t, u int32
	var v, w, d, x, h, y, z, A, B int32
	var i int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if j&4 != 0 {
		goto d
	}
	Fn11796(m, b+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&-1008 != 0 {
		goto c
	}
	Fn11207(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	Fn9622(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&-1008 != 0 {
		goto b
	}
	Fn11207(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
g:
	Fn9438(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&-1008 != 0 {
		goto g
	}
	Fn11207(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
h:
	Fn11591(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
e:
	Fn11591(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
f:
	Fn11591(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, e, f, c, g, d, h int32
	b = Fn11844(m, 0, l3, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn11858(m, l0, l1, l2, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	d = g - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	if c&128 != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	Fn27978(m, b)
	a = m.M
	return
}
func Fn12109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, g, h, i, d, j, k, l, n, e, o, p, q, r, s int32
	var f, t, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l4 == 0 {
		goto f
	}
	if l0 == b {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = Fn27948(m, d, j)
	a = m.M
	if k != 0 {
		goto g
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != l {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if n != 1 {
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l3
		return
	}
a:
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if q != l2 {
		goto h
	}
d:
	if l3 != 1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
	return
g:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l0 == e {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = Fn27948(m, d, o)
	a = m.M
	if p != 0 {
		goto a
	}
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == g {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c == i {
		goto b
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l3
	s = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = s + f
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if t != f {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if u != 2 {
		goto e
	}
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(v)
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 4
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l2 != r {
		goto i
	}
	goto d
	goto d
}
func Fn12336(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, d, e, o, p, f, q, g, r, s, h, i, t int32
	var j, u, v, w int32
	var c int64
	k = *(*int32)(unsafe.Add(a, _consts[110]))
	b = m.T0[k].(func(*base.Module, int32) int32)(m, 68)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967297
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + o
b:
	if l1 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[111]))
	f = m.T0[p].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if g != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto c
	}
	m.T0[h].(func(*base.Module, int32))(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto j
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
a:
	return 0
e:
	Fn12594(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
f:
	return b
g:
	return b
h:
	r = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[r].(func(*base.Module, int32))(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto i
j:
	Fn12594(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, l, b, n, o, e, p, q, h, f, i, r, c, s int32
	var t, u, v, g int32
	d = 0
	if l1 == d {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	if l2 < 0 {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	e = Fn27955(m, l0)
	a = m.M
	if l2^2147483647 < e {
		goto g
	}
	h = 0
	if h < e {
		goto h
	}
	f = h
i:
	i = f + l2
	r = *(*int32)(unsafe.Add(a, _consts[113]))
	c = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, i+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
l:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(v)
	g = c
b:
	return g
c:
	return l0
d:
	return l0
e:
	if l0 == 0 {
		g = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
f:
	l = *(*int32)(unsafe.Add(a, _consts[110]))
	b = m.T0[l].(func(*base.Module, int32) int32)(m, l2+1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		g = d
		goto b
	}
	if l2 != 0 {
		goto m
	}
n:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l2))) = uint8(o)
	return b
m:
	base.MemoryCopy(m, b, l1, l2)
	goto n
g:
	p = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
h:
	f = e
	goto i
j:
	t = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
k:
	base.MemoryCopy(m, c+f, l1, l2)
	goto l
}
func Fn12968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[113]))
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
	o = *(*int32)(unsafe.Add(a, _consts[110]))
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
	Fn12202(m, e, e, e, 16, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return -1
b:
	f = 0
	Fn12202(m, f, f, f, 16, f)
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
func Fn12984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, e, g, b, s, c, t, h, d, u, i, j, f, k, v int32
	var w, l, n, o, p, x int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
f:
	o = 0
g:
	p = o
h:
	x = m.G0
	m.G0 = x + 32
	return p
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = l2
i:
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g == 0 {
		goto a
	}
	b = g
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s == 1 {
		goto a
	}
	if l1 == b {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if h&65664 == 128 {
		goto l
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l != 0 {
		b = l
		goto j
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 0 {
		e = n
		goto i
	}
	goto f
k:
	c = 0
	Fn12955(m, l0, 3003, l1, c, 8620208, c, c, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		p = 3003
		goto h
	}
m:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h | 65536
	d = b
n:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u != 4 {
		f = 0
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if i != 0 {
		f = i
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if j != 0 {
		d = j
		goto n
	}
	f = 0
c:
	k = Fn12984(m, l0, l1, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w ^ 65536
	if k != 0 {
		o = k
		goto g
	}
	goto b
	goto b
}
func Fn13180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, y, z, i, A, B, C, j, D, k, E, F, af, ag, l, G int32
	var H, ah, I, ai, J, b, e, aj, f, ak, K, L, N, O, n, P int32
	var Q, R, o, S, T, U, V, g, p, W, q, X, Y, Z, r, aa int32
	var ab, s, t, u, ac, ad, v, w, x, ae, al, am, an, c, d, ao int32
	h = 0
	if l0 == h {
		d = h
		goto a
	}
	if l1 == 0 {
		d = h
		goto a
	}
	if l2 != 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y != 0 {
		goto e
	}
	j = 5
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[114]))))
	if D == 255 {
		goto c
	}
	k = j
	E = D
g:
	F = E & 255 << 3
	af = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[115])))
	ag = Fn27948(m, af, l1)
	a = m.M
	if ag == 0 {
		goto h
	}
	if k <= 62 {
		goto i
	}
	l = 0
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[114]))))
	if G != 255 {
		k = l
		E = G
		goto g
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if H != 0 {
		goto k
	}
l:
	J = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == J {
		d = J
		goto a
	}
	e = 0
	aj = m.G0
	f = aj - 16
	m.G0 = f
	if b == e {
		c = e
		goto b
	}
	if l1 == 0 {
		c = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak == 0 {
		c = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = base.I32_rotl(K, int32(15))
	N = K ^ 15104
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if O != 0 {
		goto m
	}
	U = L
	V = N
n:
	g = V * 9
	p = base.I32_rotl(U+g, int32(7)) * 5
	if l2 == 0 {
		s = p
		t = g
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if W == 0 {
		s = p
		t = g
		goto d
	}
	q = l2 + 1
	X = W
	Y = p
	Z = g
o:
	r = (Z + X&255) * 9
	aa = base.I32_rotl(r+Y, int32(7)) * 5
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ab != 0 {
		q = q + 1
		X = ab
		Y = aa
		Z = r
		goto o
	}
	s = aa
	t = r
d:
	u = 0
	ac = t * 9
	ad = 5
	v = base.I32_rotl(s+ac, int32(7)) * ad
	w = v ^ ac + base.I32_rotl(v, int32(14))
	x = w ^ v + base.I32_rotl(w, int32(26))
	ae = x ^ w + base.I32_rotl(x, ad)
	al = Fn12225(m, b, l1, l2, u, ae^x+base.I32_rotl(ae, int32(24)), f+12)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if am == u {
		c = u
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(al)+16))
	c = an
b:
	m.G0 = f + 16
	d = c
a:
	return d
h:
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[116])))
	return ao
e:
	z = y
	i = l1 + 1
	A = 5381
p:
	B = A*33 + z&255
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if C != 0 {
		z = C
		i = i + 1
		A = B
		goto p
	}
	j = B & 63
	goto f
i:
	l = k + 1
	goto j
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, ah, l1, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto q
	}
	if I != 0 {
		d = I
		goto a
	}
	goto l
q:
	return 0
m:
	n = l1 + 1
	P = O
	Q = L
	R = N
r:
	o = (R + P&255) * 9
	S = base.I32_rotl(o+Q, int32(7)) * 5
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if T != 0 {
		n = n + 1
		P = T
		Q = S
		R = o
		goto r
	}
	U = S
	V = o
	goto n
}
func Fn13204(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, k, e, l, i, n, j, s, b, c, o, p, t, d, q int32
	var u, r, f int32
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch l - 2 {
	case 0:
		goto f
	default:
		b = e
		c = l
	case 16:
		goto g
	}
b:
	if c == 9 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != 0 {
		f = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	d = p
h:
	if d == t {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if q != 0 {
		goto i
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r != 0 {
		d = r
		goto h
	}
a:
	f = 0
c:
	return f
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch h - 2 {
	case 0, 16:
		b = l1
		c = h
		goto b
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		b = l1
		c = h
		goto b
	}
	f = k
	goto c
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if j == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = j
	c = s
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if n != 18 {
		b = i
		c = n
		goto b
	}
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u != 9 {
		f = q
		goto c
	}
	goto d
	goto d
}
func Fn13315(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, i, j, d, k, l, e, n, o, p, q, r, s, f, g int32
	var t, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = Fn27977(m, b<<1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j != 0 {
		goto c
	}
	d = Fn27977(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e = 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o = Fn13277(m, l0+112, l, e, 31, e, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t == f {
		goto f
	}
g:
	return 0
b:
	Fn13308(m, l0, -4, 8397341)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return -1
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	return 0
d:
	Fn27978(m, c)
	a = m.M
	Fn13308(m, l0, -4, 8397341)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return -1
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn27978(m, q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn27978(m, r)
	a = m.M
	Fn13308(m, l0, -4, 8397341)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return -1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto g
}
func Fn13416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn14229(m, 23329300)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	q = Fn14237(m, f, 108, 3, l1)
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
	s = Fn16151(m, f, b+12, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
e:
	Fn14946(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 1
b:
	H = Fn14230(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn17028(m, J)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 16
		return e
	}
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8975150, 867, 8723818)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 20, 524320, g, g)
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
	d = Fn16988(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	w = Fn15738(m, l2, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	z = Fn16457(m, l0, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	C = Fn15736(m, l2, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	j = 0
	E = Fn16151(m, f, b+12, j, j)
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
	Fn16987(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
g:
	Fn16987(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn13565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, o, c, b, p, q, r, k, s, t, u, v, l, w, x int32
	var y, h, e, f, z, A, B, g, C, D, n, E, F, G, i int32
	_ = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j != 0 {
		c = j
		goto c
	}
	d = Fn16444(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	if d != 0 {
		c = d
		goto c
	}
	return 0
c:
	b = Fn15732(m, 9039, 9040)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
i:
	if l1 == 0 {
		goto j
	}
	if b == 0 {
		goto k
	}
	if c == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	h = y
m:
	if 0 < h {
		goto n
	}
d:
	E = Fn13416(m, c, l1, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15734(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = E
e:
	return i
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 9075
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9043
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9041
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9042
	goto i
j:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8975150, 915, 8723814)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 20, 786690, k, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15734(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	goto e
k:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8975150, 920, 8723814)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 20, 524303, l, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15734(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	goto e
l:
	h = -1
	goto m
n:
	e = 0
o:
	f = 0
	if c == f {
		g = f
		goto b
	}
	if e < 0 {
		g = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z <= e {
		g = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+e<<2)))
	g = B
b:
	C = Fn15736(m, b, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = e + 1
	if h != n {
		e = n
		goto o
	}
	goto d
	goto d
}
func Fn13588(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+800))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+800)) = b - c
	if c < b {
		goto b
	}
	Fn15812(m, 2, l0, l0+728)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15844(m, l0+72, 512)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15844(m, l0+588, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	Fn17028(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	Fn15598(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+676))
	Fn16528(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	Fn15841(m, n, 8976840, 916)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	Fn15841(m, p, 8976840, 917)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	Fn15841(m, r, 8976840, 919)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	Fn15841(m, t, 8976840, 920)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	Fn15841(m, v, 8976840, 923)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	Fn15841(m, x, 8976840, 925)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	Fn15841(m, z, 8976840, 926)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15843(m, l0, 808, 8976840, 928)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn13661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, n, b, o, p, e, q, r, s, f, t, g, h, i, j, u int32
	var k, v, l, c int32
	d = 0
	n = m.G0
	b = n - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l0 != 0 {
		goto c
	}
d:
	o = Fn14645(m, l2, 58, 1, 9124, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	f = Fn15743(m, e, 2, 8987455, 4035)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	g = 1
	h = e << (uint(g) % 32)
	if h != 0 {
		goto g
	}
h:
	if l3 != 0 {
		goto i
	}
	i = 36
j:
	j = l1 + i
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if l3 != 0 {
		goto k
	}
	k = 4044
l:
	Fn15841(m, u, 8987455, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l3 != 0 {
		goto m
	}
	l = 40
n:
	*(*int32)(unsafe.Add(a, uint32(l1+l))) = e
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	c = g
b:
	m.G0 = b + 144
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	goto d
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8987455, 4021, 8441665)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn14961(m, 20, 524550, 9263280, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = d
	goto b
f:
	c = 1
	goto b
g:
	base.MemoryCopy(m, f, b+16, h)
	goto h
i:
	i = 44
	goto j
k:
	k = 4040
	goto l
m:
	l = 48
	goto n
}
func Fn13698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, k, d, l, n, o, p, q, e, r, s, t, u, f, v int32
	var w, x, g, y, z, b, h, i int32
	if l2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	switch l2 + 3 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		b = l2
	}
b:
	h = -3
	if b&h != h {
		goto h
	}
	i = 0
i:
	return i
e:
	if l1 != 0 {
		goto j
	}
	c = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	return -1
j:
	c = 2
	goto k
c:
	b = -2
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	f = m.T0[u].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f != -1 {
		goto l
	}
	Fn13930(m, l0, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
f:
	if l1 != 0 {
		goto m
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2008)))
	if n&128 != 0 {
		goto n
	}
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, l3, l4, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn13931(m, l0, 50, 294, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = -3
	goto b
m:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, l3, l4, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 80, 786691, d, d)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
a:
	return 0
n:
	if l0 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 0
	b = -3
	goto b
l:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, l3, l4, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn13931(m, l0, f, 313, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
h:
	i = b | b>>31
	goto i
}
func Fn13866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, l, b, n, c, d, e, o, p, q, f, r, g, s, t int32
	var h, u, v, w, x, y, i, z int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	if o != e {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[117])))
	if g == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[118])))
	w = Fn27941(m, g, d, v)
	a = m.M
	if w == 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2280)) = uint8(d)
	return 1
b:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2480, 8807827)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 50, 110, b, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2489, 8807827)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 50, 110, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2494, 8807827)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 50, 110, h, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2499, 8807827)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 50, 384, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
}
func Fn13868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, l, b, n, c, d, e, o, p, q, f, r, g, s, t int32
	var h, u, v, w, x, y, i, z int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2283)))
	if o != e {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119])))
	if g == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[120])))
	w = Fn27941(m, g, d, v)
	a = m.M
	if w == 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2282)) = uint8(d)
	return 1
b:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2535, 8807963)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 50, 110, b, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2544, 8807963)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 50, 110, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2549, 8807963)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 50, 110, h, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2554, 8807963)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 50, 384, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
}
func Fn13883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, h, e, l, n, c, o, i, p, q, f, r, s, t, j int32
	var u, v, w, x, g, y, d int32
	k = m.G0
	b = k - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(h) < 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	c = l<<8 | n
	if h-2 != c {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	i = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if c != 0 {
		goto e
	}
c:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8977694, 292, 8449248)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 50, 110, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = f
b:
	m.G0 = b + 16
	return d
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s != 0 {
		goto f
	}
d:
	j = 1
	u = Fn13660(m, l0, b+4, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		d = j
		goto b
	}
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977694, 303, 8449248)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn13931(m, l0, 50, 110, g, g)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = g
		goto b
	}
a:
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if t != 0 {
		d = 1
		goto b
	}
	goto d
	goto d
}
func Fn14034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, aB, b, aC, aD, aE, e, L, i, j, aF, N, aG, k, f, O int32
	var P, Q, l, R, S, n, o, T, U, p, q, V, r, s, W, t int32
	var u, X, Y, Z, aa, ab, ac, ad, ae, aH, v, af, ag, w, ah, x int32
	var y, ai, z, A, aj, B, C, ak, al, g, aI, D, aJ, aK, E, am int32
	var an, aL, aM, ao, aN, aO, aP, F, aQ, ap, G, c, aq, ar, as, aR int32
	var at, H, d, I, au, av, aS, aT, aw, ax, ay, az, aA, h, J int32
	if l1 != 0 {
		goto g
	}
	K = Fn14086(m, 2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if K != 0 {
		b = K
		goto c
	}
	E = 0
	am = 488
	an = 524554
h:
	Fn14959(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn14960(m, 8975506, am, 8754875)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ao = 0
	Fn14961(m, 13, an, ao, ao)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if l1 != E {
		goto i
	}
j:
	J = 0
d:
	return J
k:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP == 0 {
		goto l
	}
	ap = 0
	G = Fn14336(m, l0)
	a = m.M
	c = base.I32_div_s(G+7, int32(8))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq == ap {
		goto m
	}
	if uint32(G+14) < 15 {
		goto n
	}
	ar = 1
	as = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = 2
	H = as - aR<<(uint(at)%32)
	d = as
	I = c
	au = ap
o:
	av = 31
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+d&-4)))
	aw = 255
	ax = H >> (uint(av) % 32) & int32(uint32(aT)>>(uint(d<<3)%32)) & aw
	ay = ax + au
	*(*uint8)(unsafe.Add(a, uint32(I+(F-ar)))) = uint8(ay)
	az = 1
	aA = I - az
	if aA != 0 {
		H = H + az
		d = int32(uint32(d+(ar-aq<<(uint(at)%32)))>>(uint(av)%32)) + d
		I = aA
		au = base.B2i32(uint32(ay&aw) < uint32(ax))
		goto o
	}
p:
	h = c
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	J = b
	goto d
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(aC != 0) == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE | 258
e:
	e = 0
	L = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = i - L
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aF&4 != 0 {
		goto q
	}
	if i == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(aH+j<<2)))
	af = 0
	ag = 16
	w = int32(uint32(v) >> (uint(ag) % 32))
	if w != 0 {
		goto s
	}
	ah = af
t:
	if w != 0 {
		goto u
	}
	x = v
v:
	y = int32(uint32(x) >> 8)
	if y != 0 {
		goto w
	}
	ai = 0
x:
	if y != 0 {
		goto y
	}
	z = x
z:
	A = int32(uint32(z) >> 4)
	if A != 0 {
		goto A
	}
	aj = 0
B:
	if A != 0 {
		goto C
	}
	B = z
D:
	C = int32(uint32(B) >> 2)
	if C != 0 {
		goto E
	}
	ak = 0
F:
	if C != 0 {
		goto G
	}
	al = B
H:
	g = j<<5 | base.B2i32(v != af) | ah | ai | aj | ak + base.B2i32(1 < uint32(al))
f:
	aI = base.I32_div_s(g+7, int32(8))
	if uint32(g+14) < 15 {
		goto I
	}
	D = aI
J:
	aJ = Fn14081(m, b, e, D)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto k
	}
	E = b
	am = 501
	an = 524301
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 2
	b = l1
	goto c
a:
	return 0
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < N {
		goto K
	}
	ad = e
L:
	if i != 0 {
		goto M
	}
	ae = 0
N:
	g = ae
	goto f
K:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = aG
	f = j
	O = e
	P = N
	Q = e
O:
	if f != 0 {
		goto P
	}
	l = -1
Q:
	R = 0
	S = 16
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	o = int32(uint32(n) >> (uint(S) % 32))
	if o != 0 {
		goto R
	}
	T = R
S:
	U = 0
	if o != 0 {
		goto T
	}
	p = n
U:
	q = int32(uint32(p) >> 8)
	if q != 0 {
		goto V
	}
	V = U
W:
	if q != 0 {
		goto X
	}
	r = p
Y:
	s = int32(uint32(r) >> 4)
	if s != 0 {
		goto Z
	}
	W = 0
aa:
	if s != 0 {
		goto ab
	}
	t = r
ac:
	u = int32(uint32(t) >> 2)
	if u != 0 {
		goto ad
	}
	X = 0
ae:
	if u != 0 {
		goto af
	}
	Y = t
ag:
	if f != 0 {
		goto ah
	}
	Z = T | base.B2i32(n != U) | V | W | X + base.B2i32(1 < uint32(Y))
ai:
	aa = (l^-1)&32 + O + Z
	ab = 1
	ac = P - ab
	if ac != 0 {
		k = k + 4
		f = f - ab
		O = aa
		P = ac
		Q = l
		goto O
	}
	ad = aa
	goto L
P:
	l = Q
	goto Q
R:
	T = S
	goto S
T:
	p = o
	goto U
V:
	V = 8
	goto W
X:
	r = q
	goto Y
Z:
	W = 4
	goto aa
ab:
	t = s
	goto ac
ad:
	X = 2
	goto ae
af:
	Y = u
	goto ag
ah:
	Z = R
	goto ai
M:
	ae = ad
	goto N
r:
	g = 0
	goto f
s:
	ah = ag
	goto t
u:
	x = w
	goto v
w:
	ai = 8
	goto x
y:
	z = y
	goto z
A:
	aj = 4
	goto B
C:
	B = A
	goto D
E:
	ak = 2
	goto F
G:
	al = C
	goto H
I:
	D = L
	goto J
i:
	Fn14084(m, E)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto j
l:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	J = b
	goto d
m:
	if uint32(G+14) < 15 {
		goto aj
	}
	if c == 0 {
		goto p
	}
	base.MemoryFill(m, F, int32(0), c)
	h = c
	goto b
aj:
	h = 0
	goto b
n:
	h = 0
	goto b
}
func Fn14050(m *base.Module, l0 int32, l1 int32) int32 {
	j := m.M
	var k, d, l, f, a, n, o, b, t, p, q, g, h, i, c, r int32
	var e, s int32
	k = 2147483647
	if uint32(k) <= uint32(l0) {
		goto c
	}
	d = l0
d:
	l = *(*int32)(unsafe.Add(j, uint32(l1)))
	f = l & 10519
	if f == l {
		goto e
	}
	a = f | 8192
f:
	if a&1 != 0 {
		goto g
	}
	b = a
h:
	if b&2 != 0 {
		goto i
	}
	g = b
j:
	if uint32(l0) < 128 {
		goto k
	}
	h = g & 16367
l:
	if 255 < uint32(l0) {
		goto m
	}
	i = h
n:
	if 65535 < uint32(l0) {
		goto o
	}
	c = i
p:
	if c&8192 == 0 {
		goto q
	}
	r = c & 8191
	if 1114111 < uint32(l0) {
		e = r
		goto a
	}
	if l0&2095104 != 55296 {
		s = c
		goto b
	}
	e = r
a:
	if e != 0 {
		s = e
		goto b
	}
	return -1
c:
	d = k
	goto d
e:
	a = f
	goto f
g:
	if uint32(d-48) < 10 {
		goto r
	}
	n = a & 10518
s:
	if l0 == 32 {
		goto t
	}
	o = n
u:
	b = o
	goto h
r:
	n = a
	goto s
t:
	o = a
	goto u
i:
	if uint32(d) <= 127 {
		goto v
	}
	p = 0
w:
	if p != 0 {
		goto x
	}
	q = b & 16381
y:
	g = q
	goto j
v:
	t = int32(*(*uint16)(unsafe.Add(j, uint32(d<<1)+uint32(_consts[121]))))
	p = base.B2i32(2048&t != 0)
	goto w
x:
	q = b
	goto y
b:
	*(*int32)(unsafe.Add(j, uint32(l1))) = s
	return 1
k:
	h = g
	goto l
m:
	i = h & 16379
	goto n
o:
	c = i & 14335
	goto p
q:
	e = c
	goto a
}
func Fn14123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, at, h, au, e, av, r, c, aw, s, b, E, F, G, H, i int32
	var ax, ay, I, J, g, K, t, az, L, N, O, u, v, aA, w, P int32
	var Q, j, k, l, n, aB, R, aC, aD, S, aE, T, d, aF, U, x int32
	var V, W, f, X, aG, Y, y, z, Z, A, aa, ab, o, p, ac, ad int32
	var aH, aI, aJ, aK, ae, aL, af, ag, ah, ai, aj, ak, al, B, am, an int32
	var ao, ap, aq, q, ar, as, C int32
	_, _ = aw, aI
	D = 0
	at = m.G0
	h = at - 16
	m.G0 = h
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = au
	e = Fn14125(m, l0, D, h+12, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if e == -1 {
		C = D
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l3 == -1 {
		goto g
	}
	c = l3
h:
	aw = base.B2i32(e == -2)
	if e == -2 {
		goto i
	}
	s = 0
j:
	if e == -2 {
		goto k
	}
	b = e
l:
	if l1 == 0 {
		goto c
	}
	E = r + 3
	if int32(1)<<(uint(E)%32)&1572865 != 0 {
		goto m
	}
	F = 0
n:
	if F == 0 {
		goto o
	}
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = Fn14125(m, l0, aH, h+12, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if e == -2 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL + e
c:
	af = r + 3
	if int32(1)<<(uint(af)%32)&1572865 != 0 {
		goto r
	}
	ag = 0
s:
	if ag != 0 {
		C = b
		goto b
	}
	if b < 0 {
		goto t
	}
	ah = 1
	if 31 <= c {
		goto u
	}
	B = ah
v:
	if s == 2 {
		goto w
	}
	am = B + 1
	if uint32(b) < 128 {
		q = am
		goto d
	}
	an = am
	ao = b
x:
	ap = an + 1
	aq = int32(uint32(ao) >> 8)
	if aq != 0 {
		an = ap
		ao = aq
		goto x
	}
	q = ap
d:
	if b^2147483647 <= q {
		goto y
	}
	ar = b + q
z:
	as = ar
A:
	C = as
b:
	m.G0 = h + 16
	return C
a:
	return 0
g:
	c = r
	goto h
i:
	s = 2
	goto j
k:
	b = 0
	goto l
m:
	F = base.B2i32(uint32(E) <= 20)
	goto n
o:
	if e == -2 {
		goto B
	}
	G = 0
C:
	H = l4&192 | G
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c <= 30 {
		goto D
	}
	ay = H | 31
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ay)
	I = -1
	J = c
E:
	g = I + 1
	K = int32(uint32(J) >> 7)
	if K != 0 {
		I = g
		J = K
		goto E
	}
	t = g + i
	az = c & 127
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(az)
	if g == 0 {
		goto e
	}
	L = g & 3
	if L != 0 {
		goto F
	}
	P = c
	Q = g
G:
	if uint32(g) < 4 {
		goto e
	}
	j = P
	k = Q - 3
H:
	l = k + i
	n = 128
	aB = int32(uint32(j)>>14) | n
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(aB)
	R = 3
	aC = int32(uint32(j)>>7) | n
	*(*uint8)(unsafe.Add(a, uint32(l+R))) = uint8(aC)
	aD = int32(uint32(j)>>21) | n
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(aD)
	S = int32(uint32(j) >> 28)
	aE = S | n
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aE)
	T = 4
	if T < k+R {
		j = S
		k = k - T
		goto H
	}
e:
	d = t + 2
I:
	if s == 2 {
		goto J
	}
	if 128 <= b {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
f:
	goto p
B:
	G = 32
	goto C
D:
	ax = H | c&31
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ax)
	d = i + 1
	goto I
F:
	N = 0
	O = c
	u = N
L:
	v = int32(uint32(O) >> 7)
	aA = v | 128
	*(*uint8)(unsafe.Add(a, uint32(u+t))) = uint8(aA)
	w = u - 1
	if N-L != w {
		O = v
		u = w
		goto L
	}
	P = v
	Q = g + w
	goto G
J:
	aF = 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	goto f
K:
	U = 0
	x = 1
	V = b
M:
	W = 1
	f = U + W
	X = int32(uint32(V) >> 8)
	if X != 0 {
		U = f
		x = x + W
		V = X
		goto M
	}
	aG = f | 128
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aG)
	if f&3 != 0 {
		goto N
	}
	aa = b
	ab = f
O:
	if 3 <= uint32(f-1) {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + d + 1
	goto f
N:
	Y = 0
	y = b
	z = Y
R:
	*(*uint8)(unsafe.Add(a, uint32(z+(f+d)))) = uint8(y)
	Z = int32(uint32(y) >> 8)
	A = z - 1
	if Y-x&3 != A {
		y = Z
		z = A
		goto R
	}
	aa = Z
	ab = f + A
	goto O
P:
	o = aa
	p = ab - 3
S:
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(p+d))) = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(ac)%32)) ^ base.I32_rotr(o, ac)
	ad = 4
	if ad < p+3 {
		o = 0
		p = p - ad
		goto S
	}
	goto Q
q:
	aK = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae + 2
	goto c
r:
	ag = base.B2i32(uint32(af) <= 20)
	goto s
t:
	as = -1
	goto A
u:
	ai = c
	aj = ah
T:
	ak = aj + 1
	al = int32(uint32(ai) >> 7)
	if al != 0 {
		ai = al
		aj = ak
		goto T
	}
	B = ak
	goto v
w:
	q = B + 3
	goto d
y:
	ar = -1
	goto z
}
func Fn14278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, n, g, h, o, c, p, q, d, r, i, j, k, l, s int32
	var b int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == g {
		b = 1
		goto a
	}
	h = 0
	if uint32(l1) < uint32(g) {
		goto e
	}
f:
	c = Fn15840(m, e, l1, 8978009, 134)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if c == 0 {
		b = h
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
h:
	b = 1
a:
	return b
d:
	f = Fn15838(m, l1, 8978009, 37)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto h
b:
	return 0
i:
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		b = h
		goto a
	}
	goto f
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) < uint32(r) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = l1 - i
	k = i - d
	if k != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s + j
	goto c
j:
	l = d + c
	base.MemoryCopy(m, l+j, l, k)
	goto k
}
func Fn14477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, j, g, e, k, c, l, n, o, h, p, f, q, i, r int32
	var s, t, u, v, w int32
	if l1 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch l0 - 3 {
	case 0:
		goto e
	default:
	case 7:
		goto f
	case 8, 10:
		goto g
	case 9:
		goto c
	}
b:
	return 1
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, v, 8988625, 377)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = Fn14560(m, b, s, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 0 < t {
		goto b
	}
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = Fn14559(m, b, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = i
	if i != 0 {
		goto b
	}
	return 0
f:
	d = Fn14557(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		f = 0
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto h
	}
	c = g
i:
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = c + 8
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l&-49 | 16
	f = 1
d:
	if 0 < f {
		goto c
	}
	return 0
a:
	return 0
j:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8978911, 35, 8700164)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 46, 524334, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	goto d
h:
	e = Fn14086(m, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e == 0 {
		goto j
	}
	c = e
	goto i
}
func Fn14504(m *base.Module, l0 int32) int32 {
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
	g = Fn27955(m, b)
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
	x = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[121]))))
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
	z = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[121]))))
	r = base.B2i32(8&z != 0)
	goto n
}
func Fn14557(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, c, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, e, x, y, z, d, A, f int32
	b = l0 + 4
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn16077(m, g)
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
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8986778, 301, 8460151)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 46, 152, d, d)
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
func Fn14613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, H, I, aA, J, s, K, aB, aC, L, N, O, aD, P, aE, aF int32
	var e, d, j, k, t, aG, u, aH, Q, R, aI, S, l, v, aJ, w int32
	var aK, T, U, aL, V, b, c, aM, aN, n, W, X, Y, o, x, y int32
	var aO, Z, aP, p, aa, f, ab, aQ, ac, ad, g, ae, af, z, A, B int32
	var aR, C, aS, ag, h, ah, aT, ai, aj, q, ak, al, am, r, D, E int32
	var aU, F, aV, an, aW, aX, ao, ap, aY, aq, G, ar, aZ, a0, as, at int32
	var au, a1, av, a2, a3, i, aw, a4, a5, a6, ax, ay int32
	_, _, _, _, _, _, _ = aB, aE, aP, aS, aV, aZ, a2
	az = Fn27955(m, l0)
	a = m.M
	if l0 != 0 {
		goto o
	}
	H = 0
p:
	if H == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I != 0 {
		goto r
	}
	J = Fn27979(m, 1, 4104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	if J == 0 {
		goto s
	}
	s = Fn27747(m, l0)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = s
	if s != 0 {
		N = s
		goto e
	}
	aB = 25709124
	aC = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn27978(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[38])) = aC
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	e = L
a:
	if e == 0 {
		goto f
	}
	d = e
t:
	j = Fn27955(m, d)
	a = m.M
	if 6 <= uint32(j) {
		goto u
	}
	if j != 5 {
		goto g
	}
v:
	l = j + d - 4
	v = 8769115
w:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	w = Fn15801(m, aJ)
	a = m.M
	aK = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	T = Fn15801(m, aK)
	a = m.M
	if w != T {
		V = T
		goto x
	}
	U = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aL != 0 {
		l = l + U
		v = v + U
		goto w
	}
	V = w
x:
	if w-V != 0 {
		goto g
	}
y:
	b = j + (az + 2)
	c = Fn15839(m, b, 8983943, 851)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	if c == 0 {
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aN == 0 {
		goto z
	}
A:
	ag = 0
	if b == ag {
		goto B
	}
	h = ag
C:
	ah = c + h
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aT == 0 {
		goto D
	}
	ai = h + 1
	if b != ai {
		h = ai
		goto C
	}
	F = d
h:
	aV = Fn27955(m, F)
	a = m.M
	an = Fn14281(m, c, 8622652)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	Fn15841(m, c, 8983943, 873)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if an != 0 {
		ay = an
		goto E
	}
g:
	if l0 != 0 {
		goto F
	}
	ao = 0
G:
	if ao == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap != 0 {
		goto I
	}
	aq = Fn27979(m, 1, 4104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	if aq == 0 {
		goto J
	}
	G = Fn27747(m, l0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = G
	if G != 0 {
		at = G
		goto i
	}
	aZ = 25709124
	a0 = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn27978(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[38])) = a0
	as = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	i = as
b:
	if i != 0 {
		d = i
		goto t
	}
f:
	if l1 == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	a5 = Fn27697(m, a4)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn27978(m, a6)
	a = m.M
	switch a5 + 1 {
	case 0:
		goto d
	case 1:
		goto d
	default:
	}
j:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
d:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	ay = ax
E:
	return ay
o:
	H = l1
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	e = 0
	goto a
e:
	O = Fn27698(m, N)
	a = m.M
	if O == 0 {
		goto K
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = 4
	aE = Fn15856(m, aD+P, O+9, 4097)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = aF + P
	goto a
r:
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	N = aA
	goto e
s:
	*(*int32)(unsafe.Add(a, _consts[38])) = 48
	e = 0
	goto a
K:
	e = 0
	goto a
u:
	k = j + d - 5
	t = 8769055
L:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	u = Fn15801(m, aG)
	a = m.M
	aH = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	Q = Fn15801(m, aH)
	a = m.M
	if u != Q {
		S = Q
		goto M
	}
	R = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aI != 0 {
		k = k + R
		t = t + R
		goto L
	}
	S = u
M:
	if u-S != 0 {
		goto v
	}
	goto y
c:
	return 0
z:
	if 2 <= uint32(b) {
		goto N
	}
	if b == 0 {
		Z = l0
		goto O
	}
	x = c
	y = l0
k:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aO)
	Z = y
O:
	aP = Fn27955(m, Z)
	a = m.M
	p = 9215187
	aa = 0
	if b == aa {
		goto P
	}
	f = aa
Q:
	ab = c + f
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aQ == 0 {
		goto R
	}
	ac = f + 1
	if b != ac {
		f = ac
		goto Q
	}
	C = p
l:
	aS = Fn27955(m, C)
	a = m.M
	goto A
N:
	n = 0
S:
	W = c + n
	X = l0 + n
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Y == 0 {
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(Y)
	o = n + 1
	if b-1 != o {
		n = o
		goto S
	}
	x = c + o
	y = l0 + o
	goto k
T:
	x = W
	y = X
	goto k
P:
	C = p
	goto l
R:
	if f == b-1 {
		goto U
	}
	ad = c + f
	g = 0
V:
	ae = g + ad
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[122]))))
	if af == 0 {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(af)
	z = g + 1
	if f^-1+b != z {
		g = z
		goto V
	}
	A = g + 9215188
	B = z + ad
m:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aR)
	C = A
	goto l
U:
	A = p
	B = ab
	goto m
W:
	A = p + g
	B = ae
	goto m
B:
	F = d
	goto h
D:
	if h == b-1 {
		goto X
	}
	aj = c + h
	q = 0
Y:
	ak = q + aj
	al = d + q
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if am == 0 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(am)
	r = q + 1
	if h^-1+b != r {
		q = r
		goto Y
	}
	D = d + r
	E = r + aj
n:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aU)
	F = D
	goto h
X:
	D = d
	E = ah
	goto n
Z:
	D = al
	E = ak
	goto n
F:
	ao = l1
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	i = 0
	goto b
i:
	au = Fn27698(m, at)
	a = m.M
	if au == 0 {
		goto aa
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = 4
	a2 = Fn15856(m, a1+av, au+9, 4097)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = a3 + av
	goto b
I:
	aY = *(*int32)(unsafe.Add(a, uint32(ap)))
	at = aY
	goto i
J:
	*(*int32)(unsafe.Add(a, _consts[38])) = 48
	i = 0
	goto b
aa:
	i = 0
	goto b
	goto d
}
func Fn14647(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, h, l, e, n, c, o, p, q, d, i, r, s, t int32
	var u, v, w, j, x, y, z, k, A, B, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto d
	}
e:
	return
d:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if l0 == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = h
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != 0 {
		goto f
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, B, 8980960, 47)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15841(m, b, 8980960, 48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	e = 0
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	c = n + e*12
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn15841(m, o, 8980960, 39)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q != 0 {
		goto i
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn15841(m, y, 8980960, 44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = e + 1
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(k) < uint32(A) {
		e = k
		goto h
	}
	goto g
a:
	return
i:
	d = 4
	i = 0
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r+d-4)))
	Fn15841(m, s, 8980960, 41)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u+d)))
	Fn15841(m, v, 8980960, 42)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = i + 1
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(j) < uint32(x) {
		d = d + 8
		i = j
		goto j
	}
	goto c
	goto c
}
func Fn14711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, a1, ab, a2, ac, a3, a4, g, h, ad, ae, E, q, a5, i, af int32
	var ag, ah, a6, a7, F, G, ai, aj, ak, al, am, r, s, j, k, an int32
	var ao, H, t, a8, l, ap, aq, ar, a9, ba, I, J, as, at, au, av int32
	var aw, u, v, K, bb, b, ax, bc, L, d, bd, e, be, f, bf, c int32
	var bg, bh, bi, bj, bk, ay, az, N, w, bl, n, aA, aB, aC, bm, bn int32
	var O, P, aD, aE, aF, aG, aH, x, y, aI, aJ, Q, z, bo, o, aK int32
	var aL, aM, bp, bq, R, S, aN, aO, aP, aQ, aR, A, B, p, aS, br int32
	var aT, T, bs, C, aU, D, U, V, aV, aW, bt, bu, W, X, Y, aX int32
	var bv, bw, Z, bx, by, aY, aZ, bz, aa int32
	a0 = Fn14808(m, l0, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ab = Fn14808(m, l0, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a0 != 0 {
		goto u
	}
	ac = 1
	if ab != 0 {
		aa = ac
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if a3 == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if a4 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 0 {
		goto v
	}
	ad = 0
w:
	if ad == 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E != 0 {
		goto y
	}
	q = 1
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E != a5 {
		r = q
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if af < i {
		r = q
		goto b
	}
	if E != 0 {
		goto A
	}
	ag = -1
B:
	if i < af {
		goto m
	}
	if i <= 0 {
		goto C
	}
	ah = i<<2 - 4
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	F = ah + a6
	G = a7 + ah
	ai = i + 1
D:
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(ak) < uint32(aj) {
		r = q
		goto b
	}
	if uint32(aj) < uint32(ak) {
		goto m
	}
	al = 4
	am = ai - 1
	if 2 <= am {
		F = F - al
		G = G - al
		ai = am
		goto D
	}
	s = 0
h:
	if s != 0 {
		aa = ac
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if k != 0 {
		goto E
	}
	an = 0
F:
	if an == 0 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if H != 0 {
		goto H
	}
	t = 1
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H != a8 {
		u = t
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ap < l {
		u = t
		goto c
	}
	if H != 0 {
		goto J
	}
	aq = -1
K:
	if l < ap {
		goto n
	}
	if l <= 0 {
		goto L
	}
	ar = l<<2 - 4
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	I = ar + a9
	J = ba + ar
	as = l + 1
M:
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(au) < uint32(at) {
		u = t
		goto c
	}
	if uint32(at) < uint32(au) {
		goto n
	}
	av = 4
	aw = as - 1
	if 2 <= aw {
		I = I - av
		J = J - av
		as = aw
		goto M
	}
	v = 0
i:
	return base.B2i32(v != 0)
a:
	return 0
u:
	return base.B2i32(ab == 0)
g:
	return aa
l:
	if l3 != 0 {
		b = l3
		ax = 0
		goto o
	}
	K = Fn14313(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if K != 0 {
		b = K
		ax = K
		goto o
	}
	return -1
v:
	ad = g
	goto w
x:
	if g != 0 {
		goto N
	}
	ae = base.B2i32(h != 0)
O:
	s = ae
	goto h
N:
	ae = -1
	goto O
y:
	q = -1
	goto z
b:
	s = r
	goto h
A:
	ag = 1
	goto B
m:
	r = ag
	goto b
C:
	s = 0
	goto h
E:
	an = j
	goto F
G:
	if j != 0 {
		goto P
	}
	ao = base.B2i32(k != 0)
Q:
	v = ao
	goto i
P:
	ao = -1
	goto Q
H:
	t = -1
	goto I
c:
	v = u
	goto i
J:
	aq = 1
	goto K
n:
	u = aq
	goto c
L:
	v = 0
	goto i
o:
	Fn14317(m, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	L = -1
	d = Fn14319(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = Fn14319(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = Fn14319(m, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c = Fn14319(m, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if c == 0 {
		p = L
		goto d
	}
	bh = Fn14807(m, l0, l1, d, e, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		p = L
		goto d
	}
	bj = Fn14807(m, l0, l2, f, c, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		p = L
		goto d
	}
	if f != 0 {
		goto R
	}
	ay = 0
S:
	if ay == 0 {
		goto T
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N != 0 {
		goto U
	}
	w = 1
V:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N != bl {
		x = w
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA < n {
		x = w
		goto e
	}
	if N != 0 {
		goto W
	}
	aB = -1
X:
	if n < aA {
		goto p
	}
	if n <= 0 {
		goto Y
	}
	aC = n<<2 - 4
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	O = aC + bm
	P = bn + aC
	aD = n + 1
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	aF = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(aF) < uint32(aE) {
		x = w
		goto e
	}
	if uint32(aE) < uint32(aF) {
		goto p
	}
	aG = 4
	aH = aD - 1
	if 2 <= aH {
		O = O - aG
		P = P - aG
		aD = aH
		goto Z
	}
	y = 0
j:
	if y != 0 {
		p = 1
		goto d
	}
	if c != 0 {
		goto aa
	}
	aI = 0
ab:
	if aI == 0 {
		goto ac
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Q != 0 {
		goto ad
	}
	z = 1
ae:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != bo {
		A = z
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK < o {
		A = z
		goto f
	}
	if Q != 0 {
		goto af
	}
	aL = -1
ag:
	if o < aK {
		goto q
	}
	if o <= 0 {
		goto ah
	}
	aM = o<<2 - 4
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aM + bp
	S = bq + aM
	aN = o + 1
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(aP) < uint32(aO) {
		A = z
		goto f
	}
	if uint32(aO) < uint32(aP) {
		goto q
	}
	aQ = 4
	aR = aN - 1
	if 2 <= aR {
		R = R - aQ
		S = S - aQ
		aN = aR
		goto ai
	}
	B = 0
k:
	p = base.B2i32(B != 0)
d:
	if b != 0 {
		goto aj
	}
r:
	Fn14316(m, ax)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aa = p
	goto g
R:
	ay = d
	goto S
T:
	if d != 0 {
		goto ak
	}
	az = base.B2i32(f != 0)
al:
	y = az
	goto j
ak:
	az = -1
	goto al
U:
	w = -1
	goto V
e:
	y = x
	goto j
W:
	aB = 1
	goto X
p:
	x = aB
	goto e
Y:
	y = 0
	goto j
aa:
	aI = e
	goto ab
ac:
	if e != 0 {
		goto am
	}
	aJ = base.B2i32(c != 0)
an:
	B = aJ
	goto k
am:
	aJ = -1
	goto an
ad:
	z = -1
	goto ae
f:
	B = A
	goto k
af:
	aL = 1
	goto ag
q:
	A = aL
	goto f
ah:
	B = 0
	goto k
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aS != 0 {
		goto ao
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = br - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(bs+aT<<2)))
	if uint32(T) <= uint32(C) {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = T - C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU - D
	U = 1
	V = (aU - U) & 15
	if D&U == 0 {
		W = D
		X = V
		goto t
	}
	aV = 1
	aW = D - aV
	if V != 0 {
		W = aW
		X = V - aV
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	W = aW
	X = 15
t:
	if T == C+U {
		goto s
	}
	Y = X
	aX = W
ap:
	if Y == 0 {
		goto aq
	}
	Z = Y - 1
ar:
	if Z != 0 {
		goto as
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	aY = 15
at:
	aZ = aX - 2
	if aZ != 0 {
		Y = aY
		aX = aZ
		goto ap
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	goto r
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS - 1
	goto r
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	Z = 15
	goto ar
as:
	aY = Z - 1
	goto at
}
func Fn15009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, o, f, p, q, g, c, d, r, h, s, t, u int32
	var i, v, e int32
	var j, w, x int64
	k = m.G0
	b = k - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	if l0 != 0 {
		goto e
	}
f:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8980983, 37, 8723379)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 147, f, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	e = -2
d:
	m.G0 = b + 80
	return e
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if g == 920 {
		goto c
	}
	if g == 28 {
		goto c
	}
	e = -1
	goto d
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if l&8 != 0 {
		goto g
	}
	goto f
a:
	return 0
c:
	if l1 <= 0 {
		goto b
	}
	c = b + 32
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = 8685517
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	w = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = x
	h = Fn15654(m, l0, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != -2 {
		e = h
		goto d
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8980983, 261, 8685486)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 147, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15077(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn15056(m, l0)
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
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8986275, b, 8400641)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, c, g, g)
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
func Fn15119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = 9132780
d:
	x = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	i = Fn15801(m, x)
	a = m.M
	y = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	n = Fn15801(m, y)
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
	j = 9127648
g:
	B = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	k = Fn15801(m, B)
	a = m.M
	C = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	r = Fn15801(m, C)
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
	E = Fn27955(m, l)
	a = m.M
	w = E
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 8624315
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	c = Fn15643(m, l0, l2, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	G = Fn15634(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto b
	}
	I = Fn15651(m, c, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	K = Fn15635(m, c, g+-4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	Fn15645(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 8507795
	goto c
a:
	return 0
}
func Fn15206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, b, d, h, i, j, s, t, u, v, k, l, n, w, x int32
	var y, o, z, A, f, B, C, D, E, g, F, G, H, p, q, I int32
	var r int32
	e = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = l0 + 8
	h = c + -20
	i = c + -16
	j = c + -12
	if h != 0 {
		goto c
	}
d:
	if i != 0 {
		goto e
	}
f:
	if j != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	k = c + -40
	l = c + -52
	n = c + -56
	if k != 0 {
		goto i
	}
j:
	if l != 0 {
		goto k
	}
l:
	if n != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == -1 {
		g = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == 0 {
		g = e
		goto a
	}
	if o <= 0 {
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -48
	f = Fn14340(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = Fn14348(m, f, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		g = c + -32
		goto a
	}
	p = f
	q = 0
p:
	Fn14339(m, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	r = q
q:
	m.G0 = b - -64
	return r
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	goto l
m:
	y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	goto n
a:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	F = Fn14121(m, c+-20, l1, 23381240)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(b)+36))
		p = H
		q = F
		goto p
	}
b:
	return 0
o:
	r = e
	goto q
}
func Fn15292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, p, q, e, i, j, k, l, n, c, r, s, t, u, v, w int32
	var x, y, z, g, A, B, o, h, C, D, E, F, d, G, f, H int32
	b = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < b {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+64))
	n = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if i == 0 {
		f = b
		goto c
	}
	if k == 0 {
		f = b
		goto c
	}
	if j == 0 {
		f = b
		goto c
	}
	c = Fn15889(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		f = b
		goto c
	}
	s = Fn15894(m, c, 8631466, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		d = b
		goto b
	}
	u = Fn15894(m, c, 8623630, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = b
		goto b
	}
	w = Fn15894(m, c, 8767588, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = b
		goto b
	}
	if l != 0 {
		goto e
	}
	g = 4
f:
	if n != 0 {
		goto g
	}
	o = g
h:
	h = Fn15899(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		d = b
		goto b
	}
	D = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, o, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15947(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = D
b:
	Fn15890(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = d
c:
	H = m.G0
	m.G0 = H + 32
	return f
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	y = Fn15894(m, c, 8990353, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = b
		goto b
	}
	g = 6
	goto f
g:
	A = Fn15894(m, c, 8426733, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		d = b
		goto b
	}
	o = g | 1
	goto h
}
func Fn15298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, e, n, o, f, c, p, q, g, r, s, h, t, b int32
	var u, i, v, w, x, y, j, z int32
	if l2 != 0 {
		goto c
	}
d:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8982176, 35, 8808616)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 16, 124, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if o == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f == 0 {
		goto b
	}
	c = Fn16067(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8982176, 45, 8808616)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 16, 167, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d != 0 {
		goto e
	}
	goto d
a:
	return 0
b:
	b = Fn14083(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	i = Fn14733(m, l2, b+8)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 1
f:
	if c == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = q
l:
	if g != 0 {
		goto j
	}
	goto g
k:
	g = 0
	goto l
h:
	return 0
i:
	Fn14084(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8982176, 59, 8808616)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 16, 524304, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
}
func Fn15394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, o, i, g, j, k, p, l, q, d, e, n, b, f int32
	c = 0
	if l1 == c {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		f = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if k == 0 {
		f = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = 32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	switch d - 1034 {
	case 0:
		e = l
		goto b
	case 1:
		goto g
	default:
	}
	if d == 1087 {
		e = l
		goto b
	}
	e = 57
b:
	if uint32(p) < uint32(e) {
		f = c
		goto a
	}
	n = 32
	switch d - 1034 {
	case 0:
		b = n
		goto c
	case 1:
		goto h
	default:
	}
	if d == 1087 {
		b = n
		goto c
	}
	b = 57
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b == 0 {
		goto d
	}
	base.MemoryCopy(m, l1, k, b)
d:
	f = 1
a:
	return f
f:
	h = 32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	switch i - 1034 {
	case 0:
		g = h
		goto e
	case 1:
		goto i
	default:
	}
	if i == 1087 {
		g = h
		goto e
	}
	g = 57
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 56
	goto d
g:
	e = 56
	goto b
h:
	b = 56
	goto c
}
func Fn15535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, c, k, e, l, f, n, o, p, q, r, g, s int32
	var b int32
	d = Fn15524(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d <= 0 {
		b = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != 2 {
		b = 0
		goto b
	}
	if l0 == 1 {
		goto e
	}
	c = Fn15523(m, l0, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l0 != 7 {
		b = c
		goto b
	}
	if c <= 0 {
		b = c
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	l = Fn27948(m, e, 8476236)
	a = m.M
	if l != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	return c
b:
	return b
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8984482, 1134, 8967603)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 147, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = -2
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(l2)+20)) = 4294967294
	goto c
f:
	p = Fn27948(m, e, 8774881)
	a = m.M
	if p != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 1
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = f
	n = Fn15523(m, 1, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return n
i:
	f = 8774881
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	switch j {
	case 0:
		f = 8476236
		goto d
	case 1:
		goto i
	default:
		goto c
	}
}
func Fn15628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, o, b, p, q, r, e, s, t, u, f, v, w, x, l, y int32
	var z, A, g, c, B, C, D, E, n, F, G, H, I, J, h, i int32
	var j, K, k int32
	d = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p&512 != 0 {
		goto f
	}
	e = Fn15015(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	w = Fn15030(m, e, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
	l = l0
i:
	y = Fn15025(m, l, b+16, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15016(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	Fn15645(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = i
	goto d
c:
	g = -1
	c = Fn15646(m, l4, l3, l5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		i = g
		j = d
		goto b
	}
	C = Fn15673(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= 0 {
		h = g
		goto e
	}
	if l0 == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = E
k:
	F = Fn15660(m, c, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		h = g
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = Fn15674(m, c, l1, l2, b+16, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = I
e:
	i = h
	j = c
	goto b
f:
	q = Fn15025(m, l0, b+16, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	i = d
	j = d
	goto b
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8972613, 34, 8420008)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 524294, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = f
	goto d
h:
	l = e
	goto i
j:
	n = 0
	goto k
}
func Fn15970(m *base.Module, l0 int32) {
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
	Fn15841(m, k, 8984816, 295)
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
	Fn16460(m, b, 10124)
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
	Fn16460(m, c, 10126)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn16043(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn16043(m, r)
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
	Fn15841(m, B, 8984816, 305)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15841(m, l0, 8984816, 306)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto c
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10123
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10125
	goto g
h:
	d = 12
	g = 0
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = u + d
	v = *(*int32)(unsafe.Add(a, uint32(e-12)))
	Fn15841(m, v, 8984816, 282)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e-8)))
	Fn15841(m, x, 8984816, 283)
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
	Fn16460(m, f, 10122)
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 10121
	goto l
}
func Fn15982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, c, l, n, o, p, d, q, e, r, f, s, g, t, u int32
	var v, w, h, x, i, y, z, j int32
	b = Fn15839(m, 116, 8984816, 453)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	j = 0
d:
	return j
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	c = Fn16041(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c == 0 {
		goto e
	}
	e = Fn16041(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	if e == 0 {
		goto b
	}
	f = Fn16041(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto b
	}
	g = Fn16442(m, l2, 10129, 10122)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if g != 0 {
		goto f
	}
b:
	Fn15975(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8984816, 472, 8424911)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 15, 524303, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
e:
	Fn15975(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8984816, 461, 8424911)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 15, 524303, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
f:
	i = Fn15852(m, l0, 8984816, 475)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
		j = b
		goto d
	}
	Fn15975(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
}
func Fn15995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, r, P, s, t, f, Q, R, u, g, v, S, w, x, h int32
	var T, U, V, y, i, z, W, A, B, j, C, X, Y, D, Z, aa int32
	var E, ab, ac, k, ad, F, b, l, d, ae, af, ag, c, G, H, n int32
	var I, ah, J, K, o, ai, aj, ak, L, N, al, O, p int32
	_, _, _ = Q, U, ab
	if l1 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto d
	}
	e = l1
	r = q
h:
	P = Fn27948(m, 8668701, r)
	a = m.M
	if P == 0 {
		goto i
	}
	s = e + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		e = s
		r = t
		goto h
	}
d:
	f = 0
j:
	if f != 0 {
		goto k
	}
l:
	if l1 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto e
	}
	g = l1
	v = u
m:
	S = Fn27948(m, 8824590, v)
	a = m.M
	if S == 0 {
		goto n
	}
	w = g + 20
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		g = w
		v = x
		goto m
	}
e:
	h = 0
o:
	if h != 0 {
		goto p
	}
q:
	if l1 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		goto f
	}
	i = l1
	z = y
r:
	W = Fn27948(m, 8823276, z)
	a = m.M
	if W == 0 {
		goto s
	}
	A = i + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		i = A
		z = B
		goto r
	}
f:
	j = 0
t:
	if j != 0 {
		goto u
	}
v:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		p = 1
		goto g
	}
	if k == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	F = ad
x:
	if 0 < F {
		goto y
	}
z:
	p = 1
g:
	return p
i:
	f = e
	goto j
k:
	Q = Fn15935(m, f, 9187829)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto l
	}
a:
	return 0
n:
	h = g
	goto o
p:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = Fn15935(m, h, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto q
s:
	j = i
	goto t
u:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)+32))
	E = aa
B:
	ab = Fn15935(m, j, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto v
A:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8987018, 219, 8823144)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 37, 786690, D, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	E = 0
	goto B
w:
	F = -1
	goto x
y:
	b = 0
C:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = 0
	if l == d {
		c = d
		goto b
	}
	if b < 0 {
		c = d
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if ae <= b {
		c = d
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af+b<<2)))
	c = ag
b:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == 0 {
		goto c
	}
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto c
	}
	n = l1
	I = H
D:
	ah = Fn27948(m, G, I)
	a = m.M
	if ah == 0 {
		goto E
	}
	J = n + 20
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		n = J
		I = K
		goto D
	}
c:
	o = 0
F:
	if o == 0 {
		goto G
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = Fn15935(m, o, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		p = 0
		goto g
	}
G:
	L = b + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if N == 0 {
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	O = al
I:
	if L < O {
		b = L
		goto C
	}
	goto z
E:
	o = n
	goto F
H:
	O = -1
	goto I
}
func Fn16024(m *base.Module, l0 int32) {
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
			v = Fn27955(m, f)
			a = m.M
			l = v
		}
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
		*(*int32)(unsafe.Add(a, uint32(c))) = 8800171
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
			x = Fn27955(m, g)
			a = m.M
			o = x
		}
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
		*(*int32)(unsafe.Add(a, uint32(d))) = 8808644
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
			z = Fn27955(m, h)
			a = m.M
			q = z
		}
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = 8962159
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
func Fn16028(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn16084(m *base.Module, l0 int32) int32 {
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
	b = Fn14047(m)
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
	j = Fn15852(m, i, 8987138, 46)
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
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8987138, 29, 8624891)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 8, 524301, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
b:
	Fn14046(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = Fn15855(m, r, c, 8987138, 37)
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
	h = Fn15852(m, g, 8987138, 43)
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
func Fn16378(m *base.Module, l0 int32) {
	a := m.M
	var h, i, c, d, e, f, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, b, H, g int32
	var I, J, K, L int32
	_ = j
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c - d
	if d < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if f == 0 {
		goto c
	}
	j = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	Fn15812(m, 9, l0, l0+76)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn16043(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn14339(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn14339(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn14337(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn14337(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn14337(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn14337(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn14337(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn14337(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn16346(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b != 0 {
		goto e
	}
f:
	Fn16460(m, b, 10365)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	Fn16028(m, g, 10372, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn16026(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15841(m, l0, 8987356, 163)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	L = m.G0
	m.G0 = L + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10368
	goto f
}
func Fn16406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, n, c, d, e, o, j, p, f, g, k, q, r, s, t, u int32
	var v, h, w, x, y, z, l, b, A, B int32
	i = 0
	n = m.G0
	c = n - 80
	m.G0 = c
	d = -1
	e = Fn15015(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		b = d
		goto b
	}
	j = Fn15111(m, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if j <= 0 {
		b = d
		goto b
	}
	if l1 <= 0 {
		goto c
	}
	f = i
	g = i
d:
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(k)%32)) ^ base.I32_rotr(f, k)
	q = Fn15022(m, e, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = d
		goto b
	}
	s = Fn15023(m, e, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		b = d
		goto b
	}
	u = Fn15023(m, e, c+76, 4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		b = d
		goto b
	}
	h = g + j
	if h <= l1 {
		goto e
	}
	y = Fn15025(m, e, c, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		b = d
		goto b
	}
	l = l1 - g
	if l == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+g, c, l)
c:
	b = 0
b:
	Fn15844(m, c, 64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15016(m, e)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = c + 80
		return b
	}
a:
	return 0
e:
	w = Fn15025(m, e, l0+g, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		b = d
		goto b
	}
	if h < l1 {
		f = f + 1
		g = h
		goto d
	}
	goto c
	goto c
}
func Fn16531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, b, k, l, n, o, p, q, r, s, e, t, u, v, w int32
	var f, x, g, y, z, h, A, i, B, C, c int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	k = Fn14268(m, l0, 9296361, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k <= 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn14043(m, l0, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= 0 {
		c = d
		goto b
	}
	if l2 != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn16077(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	u = Fn16086(m, e, b+24, b+28)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = Fn15412(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if g == 0 {
		goto c
	}
	y = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, 8, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
b:
	m.G0 = b + 32
	return c
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	q = Fn14268(m, l0, 9157547, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q <= 0 {
		c = d
		goto b
	}
	goto e
c:
	h = Fn14242(m, l0, 9355080, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = base.B2i32(h == 1)
	if l2 == 0 {
		c = i
		goto b
	}
	if h != 1 {
		c = i
		goto b
	}
	B = Fn16532(m, l0, l2, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto b
}
func Fn16600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn16445(m, f)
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
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8974825, 105, 9114512)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 34, 524303, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn16448(m, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10491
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
	l = Fn16071(m, i, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l == 0 {
		goto n
	}
	B = Fn16457(m, b, l)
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
	Fn16460(m, b, 10492)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8974825, 118, 9114512)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	Fn14961(m, 34, 110, 8580213, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	goto c
}
func Fn16634(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn14242(m, l0, 9212211, r)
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[123]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>4))+uint32(_consts[123]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(v)
	f = 2
	w = Fn14242(m, l0, b+14, f)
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o&15)+uint32(_consts[123]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o)>>4))+uint32(_consts[123]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(E)
	F = Fn14242(m, l0, b+14, 2)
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
	A = Fn14242(m, l0, 9326542, 2)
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
func Fn16740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn16846(m, l1, 126, -1)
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
	j = Fn16883(m, r, i)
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
func Fn16805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	V = Fn15799(m, base.I32_extend8_s(A))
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
	Z = Fn15799(m, base.I32_extend8_s(D))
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
	ad = Fn15799(m, base.I32_extend8_s(F))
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
	ah = Fn15799(m, base.I32_extend8_s(J))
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
	am = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[124])))
	v = am
	goto k
}
func Fn16816(m *base.Module, l0 int32, l1 int32) int32 {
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
	G = Fn27942(m, E, F, i)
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
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8974970, 126, 8580630)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = Fn16077(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn16069(m, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	Fn14961(m, 11, 140, 8560351, d)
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
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8974970, 122, 8580630)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 11, 786690, l, l)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		j = h
		goto d
	}
a:
	return 0
b:
	Q = Fn16815(m, l0, l1)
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
func Fn17016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, h, i, c, j, k, d, l, n, o, e, f, p, q, r, s int32
	var t, u, v, w, x, y, z, A, g, B int32
	b = Fn15839(m, 24, 8972816, 112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15841(m, n, 8972816, 51)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	if l3 == e {
		goto c
	}
	f = Fn15852(m, l3, 8972816, 54)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14172(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14084(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15598(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15841(m, w, 8972816, 91)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15841(m, b, 8972816, 92)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8972816, 118, 8419088)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 13, 524299, g, g)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return 0
	}
a:
	return 0
e:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 1
f:
	c = Fn14131(m, 23328664)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c == 0 {
		goto d
	}
	goto g
h:
	d = Fn14086(m, 3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn17039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, N, O, P, Q, R, S, T, U, V, W, X, Y, b, j, k int32
	var l, n, o, p, q, r, s, c, Z, t, u, v, w, x, y, z int32
	var A, B, C, d, e, f, D, aa, ab, ac, E, F, ad, G, ae, h int32
	var H, af, I, ag, ah, J, K, L, i, ai int32
	g = 0
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < g {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[125]))
	Q = *(*int32)(unsafe.Add(a, _consts[126]))
	R = *(*int32)(unsafe.Add(a, _consts[127]))
	S = *(*int32)(unsafe.Add(a, _consts[128]))
	T = *(*int32)(unsafe.Add(a, _consts[129]))
	U = *(*int32)(unsafe.Add(a, _consts[130]))
	V = *(*int32)(unsafe.Add(a, _consts[131]))
	W = *(*int32)(unsafe.Add(a, _consts[132]))
	X = *(*int32)(unsafe.Add(a, _consts[133]))
	Y = *(*int32)(unsafe.Add(a, _consts[134]))
	b = l1
	j = P
	k = Q
	l = R
	n = S
	o = T
	p = U
	q = V
	r = W
	s = X
	c = Y
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	switch Z {
	case 0:
		goto g
	default:
		d = c
	case 40:
		goto h
	case 41:
		goto i
	case 42:
		goto j
	case 43:
		goto k
	case 44:
		goto l
	case 45:
		goto m
	case 46:
		goto n
	case 48:
		goto o
	case 49:
		goto p
	case 50:
		goto q
	}
a:
	b = b + 8
	c = d
	goto b
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G0
	m.G0 = ai + 32
	return i
g:
	e = l1
	f = g
	D = g
e:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	switch aa {
	case 0:
		goto r
	default:
		E = f
	case 2:
		goto s
	case 4:
		goto t
	}
u:
	e = e + 8
	f = E
	goto e
n:
	if c != 0 {
		d = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[134])) = C
	d = C
	goto a
m:
	if s != 0 {
		d = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[133])) = B
	b = b + 8
	s = B
	goto b
l:
	if r != 0 {
		d = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[132])) = A
	b = b + 8
	r = A
	goto b
q:
	if q != 0 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[131])) = z
	b = b + 8
	q = z
	goto b
o:
	if p != 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[130])) = y
	b = b + 8
	p = y
	goto b
p:
	if o != 0 {
		d = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[129])) = x
	b = b + 8
	o = x
	goto b
k:
	if n != 0 {
		d = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[128])) = w
	b = b + 8
	n = w
	goto b
j:
	if l != 0 {
		d = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[127])) = v
	b = b + 8
	l = v
	goto b
i:
	if k != 0 {
		d = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[126])) = u
	b = b + 8
	k = u
	goto b
h:
	if j != 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, _consts[125])) = t
	b = b + 8
	j = t
	goto b
r:
	if f == 0 {
		goto v
	}
	F = Fn19819(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	if F != 0 {
		goto w
	}
	H = 0
x:
	Fn19820(m, H)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
	i = I
	goto d
t:
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	E = ac
	goto u
s:
	ab = *(*int32)(unsafe.Add(a, uint32(e+4)))
	e = e + 8
	D = ab
	goto e
v:
	i = 0
	goto d
c:
	return 0
y:
	ag = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if h != 0 {
		goto z
	}
A:
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J != 0 {
		goto B
	}
C:
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K != 0 {
		goto D
	}
E:
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if L != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 23565968
	i = 1
	goto d
w:
	G = Fn17058(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if G != 0 {
		goto y
	}
	H = h
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ag
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(J))) = l0
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = G
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = D
	goto G
}
func Fn17092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var o, b, f, p, i, q, g, r, c, j, s, k, d, t, e, u int32
	var h, v, w, x, y, l, z int32
	var A, B, C, D, n, E, F int64
	o = m.G0
	b = o - 112
	m.G0 = b
	f = Fn15109(m, l6)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = Fn15434(m, l7, 9100204, l8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = Fn15430(m, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	l = 0
c:
	Fn15436(m, i)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 112
		return l
	}
a:
	return 0
b:
	c = b + 32
	j = 0
	if f == j {
		k = j
		goto d
	}
	s = Fn27955(m, f)
	a = m.M
	k = s
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8445505
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8410788
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	A = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = B
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8636211
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	h = b + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(h))) = n
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	E = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = F
	w = Fn15432(m, g, l0, l1, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15431(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = base.B2i32(0 < w)
	goto c
}
func Fn17222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	z = Fn17233(m, l0, l5)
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
	p = Fn17550(m, l0, l3, l4)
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
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8987504, 120, 8474675)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 109, e, e)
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
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8987504, 131, 8474675)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 105, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	goto c
}
func Fn17304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8976633, 60, 8609616)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 57, 149, t, t)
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
	z = Fn17550(m, l0, l3, l4)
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
	U = Fn17311(m, l0, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = U
	goto e
i:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8976633, 91, 8473923)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 105, j, j)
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
	F = *(*int32)(unsafe.Add(a, _consts[135]))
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
func Fn17480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, j, k, d, e, l, n, o, p, f, g, q, r, s, h, t int32
	var u, v, w, x, y, z, A, B, c, i, C int32
	b = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < b {
		goto d
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	l = e&253 | l6<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(l)
	if l3 != 0 {
		goto e
	}
	if e&4 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = 2
	if uint32(f) < uint32(p-f) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+32, l0, g)
b:
	if l1 != 0 {
		goto f
	}
g:
	A = Fn17540(m, l0, l5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = base.B2i32(A != 0)
c:
	i = c
h:
	C = m.G0
	m.G0 = C + 32
	return i
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = Fn17550(m, l0, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	c = b
	goto c
a:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q != l2 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = b
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	z = y | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(z)
	goto g
i:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8979257, 100, 8473949)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 105, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	goto h
}
func Fn17511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, d, as, e, G, H, I, h, i, v, J, K, at, L, au, b int32
	var av, N, w, x, O, j, P, aw, ax, Q, k, R, S, y, z, T int32
	var l, U, ay, V, az, n, W, X, Y, o, Z, aa, ab, A, B, f int32
	var ac, ad, ae, g, af, aA, ag, aB, c, aC, p, C, D, ah, q, ai int32
	var aD, aE, aj, r, ak, al, E, F, am, s, an, aF, ao, aG, t, ap int32
	var aq, u, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP int64
	ar = m.G0
	d = ar - 16
	m.G0 = d
	as = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	if 1073741824 <= uint32(l3) {
		e = l0 + 32
		G = l0 + 384
		H = l0 + 256
		I = l0 + 128
		h = l1
		i = l2
		v = l3
		for {
			J = 1073741824
			K = d + 12
			at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			L = 1
			au = m.G0
			b = au - 16
			m.G0 = b
			av = *(*int32)(unsafe.Add(a, uint32(K)))
			N = av & 7
			if int32(uint32(at)>>(uint(L)%32))&L != 0 {
				w = i
				x = h
				O = J
				j = N
				for {
					if j == 0 {
						aI = *(*int64)(unsafe.Add(a, uint32(e)))
						*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
						Fn17503(m, b+8, I, H, G)
						a = m.M
						aJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
						*(*int64)(unsafe.Add(a, uint32(e))) = aJ
					} else {
					}
					P = e + j
					aw = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
					ax = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
					Q = aw ^ ax
					*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Q)
					*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
					k = 1
					R = (j + k) & 7
					S = O - k
					if S != 0 {
						w = w + k
						x = x + k
						O = S
						j = R
						continue
					}
					break
					break
				}
				Y = R
			} else {
				y = i
				z = h
				T = J
				l = N
				for {
					if l == 0 {
						aK = *(*int64)(unsafe.Add(a, uint32(e)))
						*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
						Fn17503(m, b+8, I, H, G)
						a = m.M
						aL = *(*int64)(unsafe.Add(a, uint32(b)+8))
						*(*int64)(unsafe.Add(a, uint32(e))) = aL
					} else {
					}
					U = e + l
					ay = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
					V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
					*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(V)
					az = V ^ ay
					*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(az)
					n = 1
					W = (l + n) & 7
					X = T - n
					if X != 0 {
						y = y + n
						z = z + n
						T = X
						l = W
						continue
					}
					break
					break
				}
				Y = W
			}
			*(*int32)(unsafe.Add(a, uint32(K))) = Y
			m.G0 = b + 16
			o = 1073741824
			Z = h + o
			aa = i + o
			ab = v - o
			if v < o {
				h = Z
				i = aa
				v = ab
				continue
			}
			break
			break
		}
		A = Z
		B = aa
		f = ab
	} else {
		A = l1
		B = l2
		f = l3
	}
	if f != 0 {
		ac = l0 + 128
		ad = l0 + 256
		ae = l0 + 384
		g = l0 + 32
		af = d + 12
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
		ag = 1
		aB = m.G0
		c = aB - 16
		m.G0 = c
		aC = *(*int32)(unsafe.Add(a, uint32(af)))
		p = aC & 7
		if int32(uint32(aA)>>(uint(ag)%32))&ag != 0 {
			if f == 0 {
				u = p
			} else {
				C = B
				D = A
				ah = f
				q = p
				for {
					if q == 0 {
						aM = *(*int64)(unsafe.Add(a, uint32(g)))
						*(*int64)(unsafe.Add(a, uint32(c)+8)) = aM
						Fn17503(m, c+8, ac, ad, ae)
						a = m.M
						aN = *(*int64)(unsafe.Add(a, uint32(c)+8))
						*(*int64)(unsafe.Add(a, uint32(g))) = aN
					} else {
					}
					ai = g + q
					aD = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
					aE = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
					aj = aD ^ aE
					*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aj)
					*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aj)
					r = 1
					ak = (q + r) & 7
					al = ah - r
					if al != 0 {
						C = C + r
						D = D + r
						ah = al
						q = ak
						continue
					}
					break
					break
				}
				u = ak
			}
		} else {
			if f == 0 {
				u = p
			} else {
				E = B
				F = A
				am = f
				s = p
				for {
					if s == 0 {
						aO = *(*int64)(unsafe.Add(a, uint32(g)))
						*(*int64)(unsafe.Add(a, uint32(c)+8)) = aO
						Fn17503(m, c+8, ac, ad, ae)
						a = m.M
						aP = *(*int64)(unsafe.Add(a, uint32(c)+8))
						*(*int64)(unsafe.Add(a, uint32(g))) = aP
					} else {
					}
					an = g + s
					aF = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
					ao = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
					*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(ao)
					aG = ao ^ aF
					*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aG)
					t = 1
					ap = (s + t) & 7
					aq = am - t
					if aq != 0 {
						E = E + t
						F = F + t
						am = aq
						s = ap
						continue
					}
					break
					break
				}
				u = ap
			}
		}
		*(*int32)(unsafe.Add(a, uint32(af))) = u
		m.G0 = c + 16
	} else {
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aH
	m.G0 = d + 16
	return 1
}
func Fn17566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, h, i, j, d, k, l, e, n, o, p, q, r, f, s, t int32
	var u, v, w, x, y, g, b, z int32
	c = 0
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < c {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	d = j&-2 | l6
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(d)
	if l3 != 0 {
		goto d
	}
e:
	if l1 != 0 {
		goto f
	}
g:
	x = Fn17567(m, l0, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
h:
	b = g
b:
	z = m.G0
	m.G0 = z + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(l4-129) <= 4294967167 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4
	o = d & 247
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(o)
	if l4 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 1
	goto e
i:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8980292, 73, 8474189)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 109, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = 0
		goto b
	}
a:
	return 0
j:
	base.MemoryCopy(m, l0+53, l3, l4)
	goto k
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != l2 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		g = c
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto g
l:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8980292, 84, 8474189)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 105, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn17606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, g, h, i, j, r, b, k, s, t, l, u, v, n, d, e int32
	var o, p, q, f int32
	c = l7
	g = 0
	if 255 < uint32(c) {
		f = g
		goto a
	}
	h = 0
	if l5 != 0 {
		goto e
	}
	i = h
f:
	j = l4 + i + c + 1
	r = base.I32_rem_u_s(j, c)
	b = j - r
	if uint32(l1) < uint32(b) {
		goto g
	}
	k = h
h:
	if k != 0 {
		f = g
		goto a
	}
	if l0 == 0 {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(c)
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	n = l0 + 2
	if l4 != 0 {
		goto j
	}
k:
	d = l4 + n
	if l5 == 0 {
		e = d
		goto b
	}
	if l6 == 0 {
		e = d
		goto b
	}
	if l6 != 0 {
		goto l
	}
m:
	e = l6 + d
b:
	o = e - l0
	if b == o {
		goto c
	}
	p = b - o
	if p == 0 {
		goto c
	}
	base.MemoryFill(m, e, int32(0), p)
c:
	q = 1
	if l2 == 0 {
		f = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	f = q
a:
	return f
e:
	i = l6
	goto f
g:
	k = l1
	goto h
i:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = b
		return 1
	}
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	Fn14960(m, 8985313, 132, 8936560)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	l = 0
	Fn14961(m, 57, 786690, l, l)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return 0
	}
d:
	return 0
j:
	base.MemoryCopy(m, n, l3, l4)
	goto k
l:
	base.MemoryCopy(m, d, l5, l6)
	goto m
}
func Fn18121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, d, n, o, p, b, q, r, s, t, e int32
	var u, v, w, x, y, z, f, A, B, C, g, D int32
	_, _ = r, w
	if l3 != 0 {
		goto b
	}
	if l4&132 != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1523, 8859845)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 524550, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1523, 8859845)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 524550, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	if l2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if o&4096 == 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 524550, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17066(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	u = Fn16134(m, 11819, l0, 9040166, b, l2, t, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14230(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return base.B2i32(0 < u)
f:
	r = Fn14230(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn18123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, d, n, o, p, b, q, r, s, t, e int32
	var u, v, w, x, y, z, f, A, B, C, g, D int32
	_, _ = r, w
	if l3 != 0 {
		goto b
	}
	if l4&132 != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1524, 8859806)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 524550, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1524, 8859806)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 524550, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	if l2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if o&4096 != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 524550, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17066(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	u = Fn16134(m, 11819, l0, 9040160, b, l2, t, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14230(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return base.B2i32(0 < u)
f:
	r = Fn14230(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn18347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, d, n, o, p, b, q, r, s, t, e int32
	var u, v, w, x, y, z, f, A, B, C, g, D int32
	_, _ = r, w
	if l3 != 0 {
		goto b
	}
	if l4&132 != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1730, 8864035)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 524550, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1730, 8864035)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 524550, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	if l2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if o&4096 == 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 524550, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17066(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	u = Fn16134(m, 11819, l0, 9040166, b, l2, t, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14230(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return base.B2i32(0 < u)
f:
	r = Fn14230(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn18349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, d, n, o, p, b, q, r, s, t, e int32
	var u, v, w, x, y, z, f, A, B, C, g, D int32
	_, _ = r, w
	if l3 != 0 {
		goto b
	}
	if l4&132 != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1732, 8864013)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 524550, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1732, 8864013)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 524550, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	if l2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if o&4096 != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 524550, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17066(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	u = Fn16134(m, 11819, l0, 9040160, b, l2, t, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14230(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return base.B2i32(0 < u)
f:
	r = Fn14230(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn18359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, d, n, o, p, b, q, r, s, t, e int32
	var u, v, w, x, y, z, f, A, B, C, g, D int32
	_, _ = r, w
	if l3 != 0 {
		goto b
	}
	if l4&132 != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1754, 8864119)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 524550, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1754, 8864119)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 524550, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	if l2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if o&4096 == 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 524550, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17066(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	u = Fn16134(m, 11819, l0, 9040166, b, l2, t, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14230(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return base.B2i32(0 < u)
f:
	r = Fn14230(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn18361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, d, n, o, p, b, q, r, s, t, e int32
	var u, v, w, x, y, z, f, A, B, C, g, D int32
	_, _ = r, w
	if l3 != 0 {
		goto b
	}
	if l4&132 != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1756, 8864165)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 524550, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1756, 8864165)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 524550, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
c:
	if l2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if o&4096 != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 524550, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17066(m, p, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
	u = Fn16134(m, 11819, l0, 9040160, b, l2, t, e, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn14230(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return base.B2i32(0 < u)
f:
	r = Fn14230(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn18390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, b, e, n, f, o, p, c, h, q, i, r, j, s, t, u int32
	var v, k, w, x, y, z, A, B, C, g, D, d int32
	l = m.G0
	b = l - 1040
	m.G0 = b
	e = Fn18391(m, l0, l1, l2, l3, l4, l5)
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
	s = Fn15954(m, b+j, 1024, b+12, 0, 1, l5+j)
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
	z = Fn16177(m, -1, x, b+16, y, 0, e, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15844(m, b+16, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = z
c:
	Fn14103(m, e)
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
	Fn14084(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = f
	goto b
h:
	Fn14046(m, l2)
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
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8972491, 129, 9160604)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 159, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = c
	goto c
}
func Fn18587(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, e, f, d, g, u int32
	var v, h, w, i, x, y, z, A, B, C, D, E int32
	var F, c int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15839(m, 48, 8988538, 108)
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
	o = Fn17078(m, l, n, b+12, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = Fn17078(m, q, r, b+4, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	e = 32
	f = b + e
	d = l0 + e
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	i = 1
g:
	if i != 0 {
		F = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
		x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
		return b
	}
b:
	Fn17071(m, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, z, 8988538, 131)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15843(m, B, C, 8988538, 133)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn15841(m, b, 8988538, 143)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
e:
	u = Fn15020(m, g)
	a = m.M
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(d)+4))
		h = v
		goto f
	}
	i = 0
	goto g
}
func Fn18596(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, e, f, d, g, u int32
	var v, h, w, i, x, y, z, A, B, C, D, E int32
	var F, c int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15839(m, 48, 8984372, 146)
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = Fn17078(m, l, n, b+20, b+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = Fn17078(m, q, r, b+12, b+16)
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
	d = l0 + e
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	i = 1
g:
	if i != 0 {
		F = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
		x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
		return b
	}
b:
	Fn17071(m, b+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15841(m, z, 8984372, 156)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15843(m, B, C, 8984372, 157)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn15841(m, b, 8984372, 167)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
e:
	u = Fn15020(m, g)
	a = m.M
	if u != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(d)+4))
		h = v
		goto f
	}
	i = 0
	goto g
}
func Fn18738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, x, d, p, q, e, f, g, j, y, z, k, c, r, s, l int32
	var A, t, h, n, B, o, C, u, v, D, w, E, F, G, b int32
	i = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	if l0 == i {
		goto d
	}
	p = 1
	if l1 == 0 {
		b = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		b = p
		goto a
	}
	e = l1
	f = 0
	g = q
	j = i
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if y != 111 {
		k = f
		c = j
		goto c
	}
	z = Fn27948(m, 8660037, g+1)
	a = m.M
	if z != 0 {
		goto f
	}
	if f != 0 {
		goto g
	}
	k = e
	c = e
c:
	r = e + 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		e = r
		f = k
		g = s
		j = c
		goto e
	}
	if c == 0 {
		b = 1
		goto a
	}
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != 4 {
		b = l
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == 0 {
		b = l
		goto a
	}
	h = 9101390
	n = t
h:
	B = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	o = Fn15801(m, B)
	a = m.M
	C = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	u = Fn15801(m, C)
	a = m.M
	if o != u {
		w = u
		goto i
	}
	v = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D != 0 {
		h = h + v
		n = n + v
		goto h
	}
	w = o
i:
	if o-w != 0 {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = 1
a:
	m.G0 = d + 16
	return b
d:
	b = i
	goto a
g:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn14960(m, 8965414, 108, 8611241)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	Fn14961(m, 57, 252, 8908320, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	b = 0
	goto a
f:
	k = f
	c = j
	goto c
b:
	return 0
}
func Fn18809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, n, J, h, K, o, L, N, b, t, u, v, O, P, i, e int32
	var f, w, x, y, p, j, Q, g, z, A, B, R, S, q, r, C int32
	var D, E, F, G, k, l, c, d, H, T, I int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = Fn14312(m, J)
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
	L = Fn14802(m, s, n, h)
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
	Fn14316(m, h)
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
	O = Fn14803(m, n, u, t, h)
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
func Fn18816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, d, j, e, k, l, n, f, g, o, h, p, q, r, s int32
	var t, u, v, w, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch i - 2 {
	case 0:
		goto f
	default:
		e = b
	case 2:
		d = 23370112
		goto c
	case 4:
		goto g
	}
h:
	if e != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = n & 24576
	if f == 0 {
		g = 23370080
		goto d
	}
	if f != 16384 {
		goto k
	}
	g = 23370096
d:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = o
l:
	if h != 0 {
		goto m
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r&2 != 0 {
		goto o
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = Fn15900(m, l1, l2, 8766830, int32(uint32(u)>>12)&1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
a:
	return c
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = j
	goto h
g:
	d = 23370128
	goto c
f:
	d = 23370120
	goto c
i:
	k = Fn15901(m, l1, l2, 8494271, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		c = b
		goto a
	}
	goto j
b:
	return 0
k:
	if f != 8192 {
		h = 0
		goto l
	}
	g = 23370088
	goto d
m:
	p = Fn15901(m, l1, l2, 8723623, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		c = b
		goto a
	}
	goto n
o:
	s = Fn15900(m, l1, l2, 8968795, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		c = b
		goto a
	}
	goto e
	goto e
}
func Fn18956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, d, i, e, g, j, h, r, b, k, l, n, o, s, t int32
	var u, v, p, w, x, y, z, c int32
	f = 0
	q = m.G0
	d = q - 16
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
	g = i
	j = f
	h = f
e:
	r = Fn27948(m, 8549431, g)
	a = m.M
	if r != 0 {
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
		g = n
		j = b
		h = k
		goto e
	}
	if b == 0 {
		goto c
	}
	o = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 4 {
		c = o
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, t, 8975754, 640)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = Fn15852(m, v, 8975754, 641)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	if p == 0 {
		c = o
		goto b
	}
c:
	c = 1
b:
	m.G0 = d + 16
	return c
d:
	c = 0
	goto b
g:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8964350, 305, 8614148)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	Fn14961(m, 57, 252, 8908320, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
	goto b
f:
	b = j
	k = h
	goto h
a:
	return 0
}
func Fn19097(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, r, s, b, t, u, v, w, x, g, h, c, i, y, z int32
	var j, A, k, B, C, D, E, F, G, H, I, J, d, e, K, l int32
	var n, o, p, L int32
	f = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < f {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19098(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	o = f
d:
	p = o
e:
	L = m.G0
	m.G0 = L + 32
	return p
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = Fn15031(m, u, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15016(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn17071(m, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15844(m, b+32, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15844(m, b+704, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15841(m, b, 8974021, 155)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	goto e
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	if d != 0 {
		goto i
	}
j:
	if e != 0 {
		goto k
	}
l:
	o = b
	goto d
f:
	g = 8
	h = b + g
	c = l0 + g
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != 0 {
		goto m
	}
	j = 0
n:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	k = 1
o:
	if k != 0 {
		goto h
	}
	goto g
m:
	y = Fn15020(m, i)
	a = m.M
	if y != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(c)+4))
		j = z
		goto n
	}
	k = 0
	goto o
i:
	l = 32
	base.MemoryCopy(m, b+l, l0+l, d)
	goto j
k:
	n = 704
	base.MemoryCopy(m, b+n, l0+n, e)
	goto l
}
func Fn19187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var i, b, j, h, e, c, f, k, l, n, g, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var d int32
	i = l1
	b = 0
	j = m.G0
	h = 16
	e = j - h
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(i)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l0 + h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = Fn15490(m, c, f, k, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		d = b
		goto b
	}
	g = l0 + 80
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = Fn15491(m, c, g, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = b
		goto b
	}
	r = Fn15491(m, c, e+15, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = b
		goto b
	}
	if l2 == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	t = Fn15491(m, c, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = b
		goto b
	}
c:
	if l4 == 0 {
		goto d
	}
	if l5 == 0 {
		goto d
	}
	v = Fn15491(m, c, l4, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		d = b
		goto b
	}
d:
	if l6 == 0 {
		goto e
	}
	if l7 == 0 {
		goto e
	}
	x = Fn15491(m, c, l6, l7)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = b
		goto b
	}
e:
	z = Fn15492(m, c, f, 0, 64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		d = b
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = Fn15490(m, c, f, B, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = b
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = Fn15491(m, c, g, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = b
		goto b
	}
	H = Fn15492(m, c, g, 0, 64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = base.B2i32(H != 0)
b:
	m.G0 = e + 16
	return d
a:
	return 0
}
func Fn19445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, p, b, i, c, g, j, h, q, d, k, l, n, r, s, t int32
	var o, u, v, w, x, y, e int32
	f = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	if l0 == f {
		goto d
	}
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto b
	}
	c = l1
	g = i
	j = f
	h = f
e:
	q = Fn27948(m, 8803315, g)
	a = m.M
	if q != 0 {
		goto f
	}
	if h != 0 {
		goto g
	}
	d = c
	k = c
h:
	l = c + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		c = l
		g = n
		j = d
		h = k
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 32768 {
		goto b
	}
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	Fn15841(m, s, 8983269, 1968)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = 0
	o = 0
	u = Fn15926(m, d, l0+156, o, l0+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		e = o
		goto c
	}
b:
	e = 1
c:
	m.G0 = b + 16
	return e
d:
	e = 0
	goto c
g:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8965987, 633, 8611671)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	goto c
f:
	d = j
	k = h
	goto h
a:
	return 0
}
func Fn19541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, b, f, d, g, i, e, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, c int32
	h = m.G0
	b = h - 32
	m.G0 = b
	if l4 == 0 {
		goto e
	}
	f = 0
	if 255 < uint32(l3) {
		c = f
		goto c
	}
	d = l1 + l3 + 2
	if uint32(d) < uint32(l1) {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = d
	if 1025 <= uint32(d) {
		goto f
	}
	e = l5
g:
	j = Fn15874(m, b+4, e, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = Fn15882(m, b+4, 0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn15882(m, b+4, base.I64_extend_i32_u(l3), 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = Fn15884(m, b+4, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = Fn15884(m, b+4, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = Fn15880(m, b+4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	c = e
c:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l6))) = l1
	c = l0
	goto c
f:
	g = Fn15839(m, d, 8987630, 267)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if g == 0 {
		c = f
		goto c
	}
	e = g
	goto g
a:
	return 0
b:
	if l5 != e {
		goto h
	}
d:
	Fn15888(m, b+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = f
	goto c
h:
	Fn15841(m, e, 8987630, 278)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn19700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn19844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, s, h, c, d, i, t, u, j, v, w, e, k, l, f int32
	var n, o, g, x, y, p, z, A, B, q, C, D, E int32
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+80)))
	if 0 <= h {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	q = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn19764(m, l2, l1, l3, B, l0+32, int32(uint32(h)>>(uint(q)%32))&q, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = E
	m.G0 = b + 16
	return 1
c:
	if 268435456 <= uint32(l3) {
		goto d
	}
	n = l1
	o = l2
	g = l3
e:
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	p = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn19764(m, o, n, g<<3, x, l0+32, int32(uint32(y)>>(uint(p)%32))&p, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	c = l1
	d = l2
	i = l3
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	j = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn19764(m, d, c, -2147483648, t, l0+32, int32(uint32(u)>>(uint(j)%32))&j, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 268435456
	k = d + e
	l = c + e
	f = i - e
	if 268435455 < uint32(f) {
		c = l
		d = k
		i = f
		goto f
	}
	n = l
	o = k
	g = f
	goto e
a:
	return 0
}
func Fn19860(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, f, g, e, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_, _ = t, v
	if l1 != 0 {
		goto c
	}
d:
	return
c:
	b = l2 * 20
e:
	c = l1 + b
	d = int32(*(*int8)(unsafe.Add(a, uint32(c-19))))
	if d <= -7 {
		goto f
	}
g:
	e = b - 20
	if e != 0 {
		b = e
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(l1) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(i) <= uint32(l1) {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(k) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(c-4)))
	Fn20064(m, l0, d, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto g
	}
a:
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if n != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, _consts[136]))
	if p != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[x].(func(*base.Module, int32))(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
i:
	Fn19856(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
j:
	q = *(*int32)(unsafe.Add(a, _consts[138]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25702016
	u = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = u - r
	v = 25702052
	w = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = w - 1
	goto k
}
func Fn19951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, l, b, i, n, o, p, q, r, s, d, t, u, j int32
	var e, k, v, w, x, y, f int32
	g = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h == g {
		f = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if h == 2 {
		goto f
	}
g:
	Fn19967(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
d:
	return f
f:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i != 0 {
		e = i
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if o != 2 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if q != 1 {
		goto c
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(r)
e:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(k)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v - k
	w = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn19966(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	goto g
b:
	if l1 != 0 {
		goto e
	}
	if e != 0 {
		f = e
		goto d
	}
	goto e
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	d = Fn19963(m, b, s, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	switch d&255 - 10 {
	case 0, 3:
	default:
		e = d
		goto b
	}
	u = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d != 0 {
		goto h
	}
	j = 14038
i:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = j
	e = d
	goto b
a:
	return 0
h:
	j = 14037
	goto i
}
func Fn19976(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[136]))
	if n != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, _consts[137]))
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
	Fn19856(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto a
	}
c:
	return
i:
	o = *(*int32)(unsafe.Add(a, _consts[138]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = 25702016
	s = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = s - p
	t = 25702052
	u = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = u - 1
	goto j
}
func Fn20041(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn20121(m, h, l1)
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
	x = Fn20240(m, l0, l1)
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
	if d == 14029 {
		goto i
	}
	f = d
j:
	if f == 14030 {
		goto b
	}
	goto a
i:
	j = *(*int32)(unsafe.Add(a, _consts[138]))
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
func Fn20224(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, h, p, c, i, e, j, k, q, l, r, f, n, o, s int32
	var t, u, v, w, x, g, y, z, A int32
	var B, C, D int64
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d < h {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(g)+104)) = D
	Fn20226(m, g, b+228, -1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	return A
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c = d
	i = h
	e = p
	j = d
d:
	k = *(*int32)(unsafe.Add(a, uint32(c+e)))
	if k != 0 {
		goto e
	}
	f = i
	n = e
f:
	o = j + 1
	if o < f {
		c = c + 4
		i = f
		e = n
		j = o
		goto d
	}
	goto b
e:
	Fn20225(m, b, k)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+96))
		*(*int32)(unsafe.Add(a, uint32(l+c))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(b)+24))
		f = r
		n = l
		goto f
	}
c:
	return 0
}
func Fn20277(m *base.Module, l0 int32) int64 {
	a := m.M
	var j, v, k, w, c, b, l, x, n, y, z, A, e, o, f, p int32
	var B, q int32
	var g, r, C, d, D, E, F, h, s, t, G, u, i int64
	j = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if v != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if w == 0 {
		goto c
	}
	g = int64(*(*uint16)(unsafe.Add(a, uint32(k)+24)))
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if c <= 0 {
		i = g
		goto a
	}
	if 4 <= uint32(c) {
		goto d
	}
	s = g
	o = j
e:
	f = o<<2 + l0 + 120
	t = s
	p = c & 3
f:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	G = int64(*(*uint16)(unsafe.Add(a, uint32(B)+24)))
	u = (G + 1) * t
	q = p - 1
	if q != 0 {
		f = f + 4
		t = u
		p = q
		goto f
	}
	i = u
a:
	return i
b:
	return 0
c:
	return -1
d:
	b = l0 + 132
	r = g
	l = j
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	C = int64(*(*uint16)(unsafe.Add(a, uint32(x)+24)))
	d = 1
	n = 4
	y = *(*int32)(unsafe.Add(a, uint32(b-n)))
	D = int64(*(*uint16)(unsafe.Add(a, uint32(y)+24)))
	z = *(*int32)(unsafe.Add(a, uint32(b-8)))
	E = int64(*(*uint16)(unsafe.Add(a, uint32(z)+24)))
	A = *(*int32)(unsafe.Add(a, uint32(b-12)))
	F = int64(*(*uint16)(unsafe.Add(a, uint32(A)+24)))
	h = (C + d) * ((D + d) * ((E + d) * ((F + d) * r)))
	e = l + n
	if c&124 != e {
		b = b + 16
		r = h
		l = e
		goto g
	}
	if c&3 == 0 {
		i = h
		goto a
	}
	s = h
	o = e
	goto e
}
func Fn20316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, c, h, o, d, i, p, b, q, r, s, t, u, v, j int32
	var w, k, x, e, f, y, z, A, B, C, l int32
	_ = B
	g = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	h = Fn19904(m, l0, l2, -1, 128, g, c+12, g)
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
	i = Fn19905(m, d)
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
	b = Fn19927(m, d, 0)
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
	k = Fn19905(m, d)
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
	B = Fn19911(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = f
	goto g
e:
	j = Fn20316(m, l0, l1, b)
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
	y = Fn19928(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn20307(m, l1, l0, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20369(m *base.Module, l0 int32) int32 {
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
	Fn20370(m, l0)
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
	o = *(*int32)(unsafe.Add(a, _consts[136]))
	if o != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, _consts[137]))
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
	Fn19856(m, b, l0)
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
	p = *(*int32)(unsafe.Add(a, _consts[138]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 25702016
	t = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = t - q
	u = 25702052
	v = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = v - 1
	goto h
}
func Fn20387(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, f, g, h, i, j, k, l, n, b, d, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	_, _, _ = p, v, x
	e = m.G0
	c = e - 32
	m.G0 = c
	switch l2 + 4 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 3:
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	l = Fn19881(m, 9062918, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = l
b:
	if l0 == 0 {
		goto c
	}
	if b != 0 {
		goto g
	}
	Fn19997(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	return
d:
	j = Fn19881(m, 8629680, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
	goto b
f:
	h = Fn19881(m, 9068794, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = h
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	f = Fn19881(m, 9062893, c+16)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto b
	}
a:
	return
g:
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn19921(m, o, b, -1, d, -1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[136]))
	if r != 0 {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[z].(func(*base.Module, int32))(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
h:
	s = *(*int32)(unsafe.Add(a, _consts[138]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 25702016
	w = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = w - t
	x = 25702052
	y = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = y - 1
	goto i
}
func Fn20490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, f, g, h, k, l, n, i, o, d, j, p, q, r, s int32
	var e, t, u, v, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	if c == 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f < c {
		d = f
		goto b
	}
	g = b + 8
	h = *(*int32)(unsafe.Add(a, uint32(g+c<<4-16)))
	if h != 0 {
		goto d
	}
	i = c
e:
	*(*int32)(unsafe.Add(a, uint32(i<<4+g-16))) = l3
	return
f:
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = Fn20442(m, u, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = v
	return
b:
	j = d + 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(j)
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p <= d {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	e = b + d<<4
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b
	return
a:
	if b == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	d = o
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19857(m, k, h)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
		i = n
		goto e
	}
c:
	return
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn20508(m, q, b, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = r
	return
}
func Fn20685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn19917(m, l0, 8651362, 0)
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
	g = Fn19881(m, 8562329, b+32)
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
	u = Fn19881(m, 8389937, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = u
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn19917(m, l0, 8904283, b)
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
func Fn20762(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20909(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, o, f, p, g, q, r, h, i, c, s, j, t int32
	var u, v, d, w, x, y, z, A, B, C, D, E, F, e int32
	_, _, _ = u, A, C
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)+104))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = n + o*20
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if p != 67 {
		goto c
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if g&8 != 0 {
		goto d
	}
	h = 8418572
e:
	if g&4 != 0 {
		goto f
	}
	i = h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	c = Fn19881(m, 8566580, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Fn19921(m, t, c, -1, j, -1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
	if c == d {
		e = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[136]))
	if w != 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = d
b:
	m.G0 = b + 16
	return e
c:
	e = 1
	goto b
d:
	h = 8673379
	goto e
f:
	i = 8458619
	goto g
a:
	return 0
h:
	x = *(*int32)(unsafe.Add(a, _consts[138]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 25702016
	B = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = B - y
	C = 25702052
	D = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = D - 1
	goto i
}
func Fn20956(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, o, p, h, i, j, k, d, q, f, b, r, s, t, g int32
	var l, n, u, v, w, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(l1) <= uint32(e) {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(e-l1) < uint32(c) {
		goto d
	}
	h = 1
	i = int32(uint32(c) >> (uint(h) % 32))
	j = i
	k = i - h
e:
	d = j
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = q + d<<2
a:
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b != 0 {
		goto g
	}
	if d != k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1 - 1
	goto c
d:
	o = base.I32_rem_u_s(l1, c)
	p = base.I32_rem_u_s(e, c)
	j = o
	k = p
	goto e
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if !(uint32(l1) <= uint32(r)) {
		f = b + 16
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = t - 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g != 0 {
		goto i
	}
j:
	Fn20954(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto k
	}
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = u - 1
	goto j
k:
	return
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = base.I32_rem_u_s(d+1, w)
	d = x
	goto f
}
func Fn20958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, d, f, o, p, g, q, h, r, s, i, t, u, e, b, v int32
	var j, k, w, c int32
	var l int64
	n = m.G0
	d = n - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = Fn20098(m, f, l1, -1, 1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
d:
	s = Fn27955(m, l1)
	a = m.M
	i = 7
	t = Fn19861(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		c = i
		goto b
	}
	e = s + 1
	l = base.I64_extend_i32_u(e) + 24
	b = Fn19863(m, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		c = i
		goto b
	}
	j = base.I32_wrap_i64(l)
	if j != 0 {
		goto e
	}
f:
	k = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	c = 0
b:
	m.G0 = d + 16
	return c
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	g = Fn19881(m, 8580213, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	h = Fn20097(m, f, l1, -1, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	goto d
i:
	c = 7
	goto b
e:
	base.MemoryFill(m, b, int32(0), j)
	goto f
g:
	base.MemoryCopy(m, k, l1, e)
	goto h
}
func Fn20973(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = Fn19921(m, p, 9254498, -1, h, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn19983(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	Fn19997(m, l0)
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
	n = Fn19987(m, b, 1)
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
	Fn19920(m, e, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
}
func Fn21019(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, b, c, n, f, g, h, o, p, q, i, r, s, t, j int32
	var u, v, k, w, x, y, d int32
	var z, A int64
	e = 0
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	h = Fn20984(m, n, e, 9156106, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if p != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if s == 3 {
		goto f
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn21053(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto b
	}
	x = Fn21033(m, l0, 8670099, 0, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
b:
	m.G0 = b + 48
	return d
a:
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	i = Fn20984(m, q, 0, 9156489, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	j = Fn20984(m, t, 0, 9156194, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto b
	}
	goto c
	goto c
}
func Fn21056(m *base.Module, l0 int32, l1 int32, l2 int64) {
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
	T = Fn19861(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	o = Fn19865(m, S, f)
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
func Fn21202(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, c, b, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	_, _, _, _, _ = k, n, s, y, A
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	Fn21203(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 + 56
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = Fn19911(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[136]))
	if u != 0 {
		goto e
	}
f:
	C = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[C].(func(*base.Module, int32))(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = m.G0
	m.G0 = E + 32
	return 0
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	g = *(*int32)(unsafe.Add(a, _consts[136]))
	if g != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, _consts[137]))
	m.T0[p].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
g:
	h = *(*int32)(unsafe.Add(a, _consts[138]))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 25702016
	l = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = l - i
	n = 25702052
	o = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = o - 1
	goto h
e:
	v = *(*int32)(unsafe.Add(a, _consts[138]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 25702016
	z = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[139])) = z - w
	A = 25702052
	B = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = B - 1
	goto f
}
func Fn21246(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, e, i, l, n, c, f, j, o, p, d, g, k, q, r int32
	h = 0
	if l0 == h {
		goto c
	}
	b = h
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))))
	if e == i {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[142]))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[142]))))
	if l == n {
		goto b
	}
	c = 0
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))))
	if f != j {
		goto g
	}
	if f == 0 {
		goto a
	}
h:
	c = c + 1
	goto f
c:
	return 0
b:
	b = b + 1
	goto d
a:
	return 1
e:
	if e == 0 {
		goto a
	}
	goto b
i:
	d = 0
j:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))))
	if g != k {
		goto k
	}
	if g == 0 {
		goto a
	}
l:
	d = d + 1
	goto j
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[142]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[142]))))
	if o == p {
		goto h
	}
	goto i
k:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[142]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[142]))))
	if q == r {
		goto l
	}
	return 0
}
func Fn21608(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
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
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = uint8(n)
	h = Fn21595(m, q, b+16, g, b+4127, n)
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
	Fn21447(m, l0, 8935302, 0)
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
	Fn21447(m, l0, 8438487, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 26
	goto a
}
func Fn21684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, e, b, d, f, g, k, l, n, h, o, p, q, i, r, s int32
	var t, u, v, w, x, y, z int32
	var c int64
	j = l3
	e = m.G0
	b = e + -64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[146]))
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	n = Fn27955(m, l2)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	h = Fn21685(m, l0, e+-52, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	i = h
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s = *(*int32)(unsafe.Add(a, _consts[146]))
	m.T0[s].(func(*base.Module, int32))(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = *(*int32)(unsafe.Add(a, _consts[146]))
	m.T0[v].(func(*base.Module, int32))(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	y = *(*int32)(unsafe.Add(a, _consts[146]))
	m.T0[y].(func(*base.Module, int32))(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = b - -64
	return i
c:
	g = f - 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	if g != 0 {
		goto b
	}
	goto d
a:
	return 0
e:
	p = Fn21686(m, e+-52, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = p
	goto f
}
func Fn21788(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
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
	f = Fn12023(m, b, e, base.I32_wrap_i64(P))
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
	s = Fn12025(m, d, d, d, d, o)
	a = m.M
	if s == d {
		h = g
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[38]))
	h = 0 - (base.B2i32(s != -1) | base.B2i32(S != 27))
c:
	m.G0 = c + 16
	n = h
	goto b
B:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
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
	X = *(*int32)(unsafe.Add(a, _consts[38]))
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
	W = Fn22137(m, l2)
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
func Fn22052(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto c
	}
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	F = E & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(F)
	G = m.G0
	m.G0 = G + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+56))
	m.T0[f].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	i = h & 253
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(i)
	Fn21687(m, b+4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn21687(m, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, _consts[146]))
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, _consts[146]))
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn22088(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	w = *(*int32)(unsafe.Add(a, _consts[146]))
	m.T0[w].(func(*base.Module, int32))(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Fn21272(m, b+68)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = *(*int32)(unsafe.Add(a, _consts[146]))
	m.T0[A].(func(*base.Module, int32))(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[146]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		goto d
	}
a:
	return
}
func Fn22207(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn13288(m, r, i)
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
	n = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if n == 0 {
		h = l
		goto c
	}
	f = 8699955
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
	Fn22172(m, l0, b)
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
	s = Fn13289(m, r, i)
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
	v = 8865744
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = v
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[148])))
	v = H
	goto p
}
func Fn22637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, b, e, n, o, p, q, r, s, f, t, u, c, g, v int32
	var w, x, y, d, z, h, A, B, C, D, E, i, j, F, G int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+28))
	f = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, o, p, q, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = u
	g = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l1, l2, l3, g, b+32, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(c) < uint32(d) {
		goto e
	}
	i = d
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(j) <= uint32(i) {
		goto g
	}
h:
	G = m.G0
	m.G0 = G + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = e
	g = n
	goto d
a:
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = d - c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, l0, z+c<<2, 0, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = D + h
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = E
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + j
	goto h
}
func Fn22641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, l, b, e, n, o, p, q, r, s, f, t, u, c, g, v int32
	var w, x, y, d, z, h, A, B, C, D, E, i, j, F, G int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+28))
	f = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, o, p, q, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = u
	g = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l1, l2, l3, g, b+32, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(c) < uint32(d) {
		goto e
	}
	i = d
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(j) <= uint32(i) {
		goto g
	}
h:
	G = m.G0
	m.G0 = G + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = e
	g = n
	goto d
a:
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = d - c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, l0, z+c<<2, 0, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = D + h
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = E
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + j
	goto h
}
func Fn22855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, n, o, f, p, q, r, s, t, g, u, v, w, x, h int32
	var i, j, d, y, e, k, z, A, B, C, D, E, F, G, b, H int32
	c = 0
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < c {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < o {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+36))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < t {
		b = c
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if g&1 == 0 {
		goto e
	}
	e = c
	k = g
f:
	if k&2 == 0 {
		goto g
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = base.B2i32(G != 0)
a:
	H = m.G0
	m.G0 = H + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+124))
	m.T0[v].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < x {
		b = c
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if h&20 == 4 {
		goto h
	}
	i = -12
i:
	j = i&h | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(j)
	d = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < y {
		b = d
		goto a
	}
	e = d
	k = j
	goto f
h:
	i = -10
	goto i
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+128))
	m.T0[A].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < C {
		b = e
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	E = D | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < F {
		b = e
		goto a
	}
	goto c
	goto c
}
func Fn22905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, q, b, r, h, s, t, f, u, v, i, w, x, y, z, d int32
	var A, B, e, j, C, k, l, n, o, D, c int32
	var p int64
	g = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < r {
		c = g
		goto a
	}
	h = 1
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0+101))))
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0+100))))
	if t < s {
		goto c
	}
	f = 0
d:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0+100+f))))
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if v < u {
		goto e
	}
	i = 19
f:
	if i == 19 {
		goto g
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	if 0 < y {
		goto h
	}
	d = h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	A = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if 0 < A {
		goto j
	}
	e = 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	j = d + -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = j
	if 1^base.B2i32(j < d) != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = base.I64_extend_i32_s(int32(60)) * base.I64_extend_i32_s(C)
	*(*uint32)(unsafe.Add(a, uint32(b+8))) = uint32(p)
	if uint64(p-2147483648) < 18446744069414584320 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = e + k
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l
	if base.B2i32(k < 0)^base.B2i32(l < e) != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = n + -2637
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	if 1^base.B2i32(o < n) == 0 {
		goto l
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = 0
a:
	m.G0 = b + 16
	return c
c:
	f = h
	goto d
e:
	i = f
	goto f
g:
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if w <= 0 {
		c = 1
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = x
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = z
	goto i
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = B
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = D
	goto a
}
func Fn23154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, c, f, p, q, r, s, t, u, v, w, x, i, y, z, A int32
	var B, C, D, E, F, j, b, d, g, G, H, I, J, K, e, h int32
	var k, L, l, n, N, O, P, Q, R, S int32
	_, _, _ = z, P, R
	o = m.G0
	c = o - 144
	m.G0 = c
	f = Fn26638(m, c+72, l1, -1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = Fn26376(m, s, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 1 {
		goto e
	}
f:
	R = Fn26647(m, f)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = c + 144
		return
	}
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[149])))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	i = Fn25405(m, 64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
h:
	Fn26382(m, x, i, 1, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+140, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = E
	j = 8
	b = c + j
	d = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	g = *(*int32)(unsafe.Add(a, uint32(c+136)))
	if g == 0 {
		goto i
	}
	if d < -1 {
		goto b
	}
	if 0&base.B2i32(d == -1) != 0 {
		goto b
	}
	if d == -1 {
		goto j
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<1))))
	if H != 0 {
		goto b
	}
	e = d
	h = 8
c:
	if e <= 1023 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	k = h | -32
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 1
d:
	L = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if l&1 != 0 {
		goto m
	}
	n = l & 30
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+12)) = uint16(n)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn23130(m, N, b, f, 1, l0+8, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn26647(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
g:
	z = Fn26640(m, i, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
i:
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(G)
	goto d
j:
	if d != -1 {
		e = d
		h = 8
		goto c
	}
	J = Fn26892(m, g)
	a = m.M
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	e = J
	h = K
	goto c
b:
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto d
k:
	k = h&31 | e<<5
	goto l
m:
	n = 2
	goto n
}
func Fn23156(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, d, e, k, b, f, l, n, o, p, q, r, s, g, t int32
	var h, u, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if c < 0 {
		goto c
	}
	d = c >> 5
d:
	switch d - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return -1
b:
	return i
g:
	u = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[150])))
	i = u
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto h
	}
	g = s
i:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	h = (t - 72) & 65535
	if uint32(h) < 36 {
		goto g
	}
	goto a
f:
	e = 6
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c&2 != 0 {
		goto j
	}
	b = k
k:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch f - 72 {
	case 0:
		goto l
	case 1, 2:
		goto a
	case 3:
		goto m
	default:
	}
	if f != 104 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if l == 98 {
		goto n
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if n != 66 {
		goto a
	}
	return 5
c:
	d = j
	goto d
l:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if q == 98 {
		goto o
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if r != 66 {
		goto a
	}
	return 9
m:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if o == 98 {
		i = e
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if p != 66 {
		goto a
	}
	return 7
j:
	b = l0 + e
	goto k
n:
	return 4
o:
	return 8
h:
	g = l0 + 6
	goto i
}
func Fn23269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, l, n, d, o, p, e, q, r, g, s, t, u, v, h int32
	var w, x, y, z, A, B, C, D, E, F, i, G, j, b, c, H int32
	f = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < f {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < n {
		b = f
		goto a
	}
	d = 1970
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0+101))))
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0+119))))
	if p < o {
		goto e
	}
	e = 19
f:
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0+117))))
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0+100+e))))
	if r < q {
		goto g
	}
	g = e
h:
	switch g - 1 {
	case 0:
		goto i
	default:
		b = d
	case 16:
		goto j
	case 18:
		goto k
	}
a:
	c = b
b:
	H = m.G0
	m.G0 = H + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+180))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, A, B, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto l
	}
	i = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G <= i {
		goto m
	}
	j = i
n:
	b = j
	goto a
i:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+100)))
	if u <= 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch v {
	case 0:
		goto o
	case 1:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = 0
	goto b
k:
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0)+119)))
	if s <= 0 {
		b = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = t
	goto b
e:
	e = 1
	goto f
g:
	g = 17
	goto h
c:
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if y <= 0 {
		b = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = z
	goto b
o:
	h = 0
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+101)))
	if w <= h {
		b = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = 1 - x
	goto b
l:
	return 0
m:
	j = E
	goto n
}
func Fn23439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, u, v, w, x, y, e, f, g, h, i, j, z, b, A int32
	var k, l, n, o, p, q, r, B, c, C, s, D int32
	if l0 == l1 {
		return 1
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	u = *(*int32)(unsafe.Add(a, uint32(t-d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w-d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if v != y {
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(e)+52))
		if f != 0 {
			g = f
		} else {
			g = 9355702
		}
		k = g
	} else {
		h = -1
		i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
		if i < 0 {
			b = h
		} else {
			j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
			if j < 0 {
				b = h
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[151])))
				b = z + j
			}
		}
		A = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[152])))
		k = A
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l)+52))
		if n != 0 {
			o = n
		} else {
			o = 9355702
		}
		s = o
	} else {
		p = -1
		q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
		if q < 0 {
			c = p
		} else {
			r = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
			if r < 0 {
				c = p
			} else {
				B = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[151])))
				c = B + r
			}
		}
		C = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[152])))
		s = C
	}
	D = Fn27948(m, k, s)
	a = m.M
	return base.B2i32(D == 0)
}
func Fn23502(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, q, a, g, r, s, t, h, u, i, v, j, e, w, f, k int32
	var l, x, n, y, z, o, A, d, B, C, D, E, p int32
	_, _ = B, D
	c = 0
	q = m.G0
	a = q - 144
	m.G0 = a
	g = Fn12103(m, l1, 23895640, 23906588, c)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	p = c
d:
	m.G0 = a + 144
	return p & 1
a:
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(a)+140)) = 0
	Fn23850(m, a+76, l0+80, a+140)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23850(m, a+12, g+80, a+140)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(a)+80)))
	if h&1 != 0 {
		goto e
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(a)+16)))
	if i&1 != 0 {
		d = c
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+84))
	j = base.I32_extend16_s(h)
	if j < 0 {
		goto f
	}
	e = j >> 5
g:
	w = *(*int32)(unsafe.Add(b, uint32(a)+20))
	f = base.I32_extend16_s(i)
	if f < 0 {
		goto h
	}
	k = f >> 5
i:
	if e != k {
		d = c
		goto b
	}
	l = a + 76
	x = *(*int32)(unsafe.Add(b, uint32(a)+28))
	if f&2 != 0 {
		goto j
	}
	n = x
k:
	y = *(*int32)(unsafe.Add(b, uint32(l)+16))
	z = int32(*(*uint16)(unsafe.Add(b, uint32(l)+4)))
	if z&2 != 0 {
		goto l
	}
	o = y
m:
	A = Fn27942(m, o, n, e<<1)
	b = m.M
	d = base.B2i32(base.B2i32(A == 0) != 0)
b:
	B = Fn26647(m, a+12)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn26647(m, a+76)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = d
	goto d
e:
	u = int32(*(*uint16)(unsafe.Add(b, uint32(a)+16)))
	d = u
	goto b
f:
	e = v
	goto g
h:
	k = w
	goto i
j:
	n = a + 18
	goto k
l:
	o = a + 82
	goto m
}
func Fn23575(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, d, b, c, h int32
	_ = f
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	f = Fn22968(m, l0+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+720)) = uint8(d)
	b = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+652)) = uint16(b)
	c = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+588)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+524)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+460)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+456)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+440)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+376)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+364)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+304)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+176)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	Fn23576(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
}
func Fn23580(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 23903124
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 23903124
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
	*(*int32)(unsafe.Add(a, uint32(l0+184))) = 23950300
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
func Fn23679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, e, f, r, s, t, c, u, v, g, h, i, d, w, j int32
	var x, y, k, l, n, z, o, A, B, C, D, E, F, G, H, I int32
	var p int64
	_, _, _, _, _ = s, x, B, E, H
	q = m.G0
	b = q - 32
	m.G0 = b
	e = 4
	f = Fn22966(m, b+e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn22966(m, l0+e, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = b + 24
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch u {
	case 0:
		i = 9355702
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
	w = Fn27955(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
h:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l0 + 33
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(j)
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	x = Fn25397(m, l0+24, base.I32_wrap_i64(p), base.I32_wrap_i64(int64(uint64(p)>>32)), l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+148)) = uint16(k)
	l = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = l
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l
	n = l0 + 80
	Fn26629(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = l0 + 144
	Fn26629(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn23435(m, f)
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
	h = 9355702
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
	E = Fn26653(m, n, l3+516)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto j
k:
	H = Fn26653(m, o, l3+580)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn23870(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23914920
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
	Fn24872(m, l0)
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
	v = Fn23869(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn24872(m, v)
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
	Fn25407(m, A)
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
	Fn25407(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var k, ah, c, ai, b, l, aj, ak, al, am, an, y, ao, ap, n, aq int32
	var z, ar, as, at, A, o, p, au, av, aw, q, B, r, e, i, ax int32
	var C, s, D, ay, az, E, t, aA, aB, aC, F, G, u, H, I, aD int32
	var aE, v, f, J, K, aF, L, N, aG, O, P, Q, w, R, aH, g int32
	var S, d, T, U, aI, V, aJ, W, aK, aL, aM, X, Y, Z, aa, aN int32
	var ab, aO, aP, aQ, j int32
	var x, ac, ad, ae, aR, aS, aT, aU, aV, aW, h, af int64
	var ag float64
	k = 0
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l8)))
	if k < ai {
		j = k
		goto c
	}
	if 1 < uint32(l1) {
		goto a
	}
	if 11 < uint32(l3) {
		goto a
	}
	if l4 <= 0 {
		goto a
	}
	if uint32(l7-32) < 4294967292 {
		goto a
	}
	if 86399999 < uint32(l6) {
		goto a
	}
	if uint32((l5-8)&255) < 249 {
		goto a
	}
	if l4 <= l7 {
		goto g
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 1
	j = k
c:
	m.G0 = c + 16
	return j
g:
	if l1 != 0 {
		goto h
	}
	b = 0 - l2
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b < aj {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l, l1, b, l3, l4, l5, l6, l7, l8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto j
	}
	j = am
	goto c
h:
	b = l2
	goto i
d:
	x = base.I64_extend_i32_s(b) - 1
	ac = x * 365
	if 0 < b {
		goto k
	}
	n = 0 - b
	aq = base.I32_div_u_s(n, int32(400))
	z = -1
	ar = base.I32_div_u_s(n, int32(100))
	ad = base.I64_extend_i32_s(1721422-int32(uint32(n)>>2)) + base.I64_extend_i32_s(aq^z) + ac
	ae = base.I64_extend_i32_s(ar ^ z)
l:
	if b&3 != 0 {
		o = 0
		goto e
	}
	as = base.I32_rem_s(b, int32(100))
	if as != 0 {
		o = 12
		goto e
	}
	at = base.I32_rem_s(b, int32(400))
	if at != 0 {
		goto m
	}
	A = 12
n:
	o = A
e:
	aR = int64(*(*int16)(unsafe.Add(a, uint32(l3<<1+o<<1)+uint32(_consts[153]))))
	p = c + 12
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	q = base.I32_extend16_s(au + (av + aw))
	if 0 < q {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aN * 1000
	ab = aa + 4
p:
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aO * 1000
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = aP + aQ
	goto c
j:
	return 0
k:
	y = base.I32_wrap_i64(x)
	ao = base.I32_div_u_s(y, int32(400))
	ap = base.I32_div_u_s(y, int32(100))
	ad = base.I64_extend_i32_u(ao) + (ac + int64(uint64(x)>>2)&1073741823) + 1721423
	ae = base.I64_extend_i32_u(ap)
	goto l
m:
	A = 0
	goto n
o:
	ag = base.F64_floor(base.F64_div(base.F64_convert_i64_s(base.I64_extend_i32_u(l6)+(aR+(base.I64_extend_i32_s(l4)+ad-ae)-2440586)*86400000), float64(1000)))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	r = q
	e = q&65535 - 1
q:
	i = r - 1
	if base.I32_extend16_s(r) <= B {
		goto r
	}
	s = base.I32_extend16_s(i - B)
	D = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	if s < D {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	E = az + base.I32_extend16_s(s-D)<<3
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(E+4))))
	h = aV<<32 | aW
f:
	if base.F64_ge(ag, base.F64_convert_i64_s(h-86400)) == 0 {
		af = h
		goto t
	}
	if e == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	u = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+(e-u)&65535))))
	I = F + H<<3
	aD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	v = F
	f = aD + aE
	J = G
	K = H<<(uint(u)%32) | u
v:
	aF = *(*int32)(unsafe.Add(a, uint32(K<<2+v)))
	L = 0
	N = base.B2i32(aF == L)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(J+i&65535))))
	O = v + aG<<3
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Q = base.B2i32(P != L)
	w = N & Q
	R = Q | N ^ 1
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	g = P + aH
	if f <= g {
		goto w
	}
	if R&1 != 0 {
		goto x
	}
	if w&0 != 0 {
		goto y
	}
	if w != 0 {
		goto z
	}
	S = g
A:
	d = S
b:
	af = h + base.I64_extend_i32_s(d)
t:
	if base.F64_ge(ag, base.F64_convert_i64_s(af)) != 0 {
		goto B
	}
	T = base.I32_extend16_s(e)
	if 0 < T {
		r = T
		e = e - 1
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aI * 1000
	Y = U
	Z = 1
C:
	ab = Z<<2 + Y
	goto p
B:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	W = aJ + i&65535
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aL = *(*int32)(unsafe.Add(a, uint32(V+aK<<3)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aL * 1000
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	X = 1
	Y = V
	Z = aM<<(uint(X)%32) | X
	goto C
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	C = ax + i&65535<<3
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(C+4))))
	h = aS<<32 | aT
	goto f
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aU = int64(*(*int32)(unsafe.Add(a, uint32(ay+s<<2))))
	h = aU
	goto f
u:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	v = t
	f = aA + aB
	J = aC
	K = 1
	goto v
w:
	if 0&R != 0 {
		d = f
		goto b
	}
	if 1&w != 0 {
		d = f
		goto b
	}
	d = g
	goto b
x:
	d = g
	goto b
y:
	d = g
	goto b
z:
	S = f
	goto A
}
func Fn24118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, d, e, k, l, n, o, p, q, r, f, s, t, c, u int32
	var v, w, x, g, y, h, i, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _, _, _, _, _ = p, s, w, z, F, H
	j = m.G0
	b = j - 80
	m.G0 = b
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if d&1 != 0 {
		goto c
	}
	e = d & 30
d:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(e)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+52))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(n)
	p = Fn26628(m, l1, b+12, 0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+272))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	g = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if h < g {
		goto f
	}
	i = h >> 5
g:
	z = Fn26686(m, l1, b+12, g, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+52))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+78)) = uint16(D)
	F = Fn26628(m, l1, b+78, 0, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn26647(m, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.G0 = b + 80
	return
c:
	e = 2
	goto d
a:
	return
e:
	s = Fn26641(m, b+12, f+4, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	i = y
	goto g
}
func Fn24507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, c, l, b, n, o, g, p, q, i, d, r, s, t, u int32
	var v, w, x, y, z, A, e int32
	var h, j int64
	_ = v
	f = 0
	k = m.G0
	c = k - 96
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < l {
		e = f
		goto b
	}
	b = Fn25405(m, 152)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307000
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if p == 0 {
		goto d
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = j
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 24307284
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 0 {
		goto e
	}
f:
	v = Fn26647(m, c+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x <= 0 {
		goto g
	}
	y = Fn26540(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn24872(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = f
b:
	m.G0 = c + 96
	return e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	e = f
	goto b
d:
	e = b
	goto b
e:
	d = c + 12
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = i
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn26974(m, s, 0, 16580, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto f
g:
	e = b
	goto b
}
func Fn24592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = Fn27942(m, u, t, i<<1)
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
func Fn24679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, J, av, K, L, N, g, h, aw, z, O, ax, P, A, ay, B int32
	var C, az, D, Q, d, R, S, T, i, U, t, V, b, W, aA, E int32
	var F, aB, G, j, X, o, c, Y, aC, aD, Z, aE, aF, aG, p, q int32
	var aa, ab, e, u, ac, ad, ae, aH, af, aI, aJ, H, ag, ah, ai, aK int32
	var aj, aL, aM, v, k, aN, ak, aO, aP, aQ, r, s, al, am, f, w int32
	var an, ao, ap, aR, aq, aS, aT, I, ar, as, at, aU, au, aV, aW, x int32
	var l, n int32
	y = 0
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if J&1 != 0 {
		n = y
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = base.I32_extend16_s(J)
	if K < 0 {
		goto o
	}
	L = K >> 5
p:
	if L == 0 {
		n = y
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N == g {
		n = y
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if z < 0 {
		goto q
	}
	O = z >> 5
r:
	if uint32(O) <= uint32(g) {
		t = 65535
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if z&2 != 0 {
		goto s
	}
	P = ax
t:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+P))))
	if A&64512 != 55296 {
		t = A
		goto j
	}
	if N <= g+1 {
		t = A
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if B < 0 {
		goto u
	}
	C = B >> 5
v:
	if uint32(C) <= uint32(g) {
		i = 65535
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if B&2 != 0 {
		goto w
	}
	D = az
x:
	Q = D + g<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if d&63488 != 55296 {
		i = d
		goto a
	}
	if d&1024 == 0 {
		goto y
	}
	if g <= 0 {
		i = d
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(Q-2))))
	if T&64512 != 55296 {
		i = d
		goto a
	}
	i = d + T<<10 - 56613888
a:
	U = i
z:
	b = U
A:
	W = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if E < W {
		goto B
	}
	F = E >> 5
C:
	if uint32(F) <= uint32(W) {
		o = 65535
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E&2 != 0 {
		goto D
	}
	G = aB
E:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(G+0))))
	if j&63488 != 55296 {
		o = j
		goto e
	}
	if j&1024 == 0 {
		goto F
	}
	o = j
e:
	c = o
G:
	Y = base.B2i32(b == c)
	if b == c {
		n = Y
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aC&1 == 0 {
		n = Y
		goto b
	}
	if uint32(b) <= 55295 {
		goto H
	}
	if uint32(b) <= 65535 {
		goto I
	}
	if 1114111 < uint32(b) {
		p = 3596
		goto f
	}
	if 919551 < uint32(b) {
		p = 13540
		goto f
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[154]))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aF<<1)+uint32(_consts[155]))))
	p = b&31 + aG<<2
f:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[155]))))
	if q&8 == 0 {
		goto J
	}
	aa = int32(uint32(q)>>3) & 8190
	ab = int32(*(*int16)(unsafe.Add(a, uint32(aa)+uint32(_consts[156]))))
	if 0 <= ab {
		goto k
	}
	if b == 73 {
		goto K
	}
	if b != 304 {
		goto k
	}
	k = 105
c:
	if uint32(c) <= 55295 {
		goto L
	}
	if uint32(c) <= 65535 {
		goto M
	}
	if 1114111 < uint32(c) {
		r = 3596
		goto g
	}
	if 919551 < uint32(c) {
		r = 13540
		goto g
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[154]))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aP<<1)+uint32(_consts[155]))))
	r = c&31 + aQ<<2
g:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[155]))))
	if s&8 == 0 {
		goto N
	}
	al = int32(uint32(s)>>3) & 8190
	am = int32(*(*int16)(unsafe.Add(a, uint32(al)+uint32(_consts[156]))))
	if 0 <= am {
		goto l
	}
	if c == 73 {
		goto O
	}
	if c != 304 {
		goto l
	}
	l = 105
d:
	n = base.B2i32(k == l)
b:
	return n
o:
	L = av
	goto p
j:
	if t&63488 == 55296 {
		goto P
	}
	V = t
Q:
	b = V
	goto A
q:
	O = aw
	goto r
s:
	P = h + 6
	goto t
u:
	C = ay
	goto v
w:
	D = h + 6
	goto x
y:
	R = g + 1
	if R == C {
		i = d
		goto a
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(D+R<<1))))
	if S&64512 != 56320 {
		i = d
		goto a
	}
	U = d<<10 + S - 56613888
	goto z
P:
	V = -1
	goto Q
B:
	F = aA
	goto C
D:
	G = l1 + 6
	goto E
F:
	if 1 == F {
		o = j
		goto e
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(G+2))))
	if X&64512 != 56320 {
		o = j
		goto e
	}
	c = j<<10 + X - 56613888
	goto G
h:
	k = v
	goto c
H:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[155]))))
	p = b&31 + aD<<2
	goto f
I:
	if uint32(b) < 56320 {
		goto R
	}
	Z = 0
S:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+Z)+uint32(_consts[155]))))
	p = b&31 + aE<<2
	goto f
R:
	Z = 640
	goto S
J:
	if q&2 == 0 {
		v = b
		goto h
	}
	k = b + base.I32_extend16_s(q)>>7
	goto c
k:
	e = ab & 65535
	if e&512 != 0 {
		v = b
		goto h
	}
	u = aa + 24075186
	if e&16 != 0 {
		goto T
	}
	ac = 0
U:
	if ac == 0 {
		goto V
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[157]))))
	ae = 0
	if e&256 == ae {
		goto W
	}
	af = u + ad<<2
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(af)+2)))
	H = aI<<16 | aJ
X:
	if e&1024 != 0 {
		goto Y
	}
	ag = H
Z:
	k = ag + b
	goto c
K:
	k = 305
	goto c
m:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(ah)%32))^int64(int32(-1)))&e)+uint32(_consts[157]))))
	if e&256 == 0 {
		goto aa
	}
	aj = u + ai<<2
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	v = aL<<16 | aM
	goto h
ab:
	if e&1 == 0 {
		v = b
		goto h
	}
	ah = 0
	goto m
T:
	ac = q & 2
	goto U
V:
	if e&2 == 0 {
		goto ab
	}
	ah = 1
	goto m
W:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(u+ad<<1))))
	H = aH
	goto X
Y:
	ag = ae - H
	goto Z
aa:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(u+ai<<1))))
	k = aK
	goto c
i:
	l = x
	goto d
L:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[155]))))
	r = c&31 + aN<<2
	goto g
M:
	if uint32(c) < 56320 {
		goto ac
	}
	ak = 0
ad:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ak)+uint32(_consts[155]))))
	r = c&31 + aO<<2
	goto g
ac:
	ak = 640
	goto ad
N:
	if s&2 == 0 {
		x = c
		goto i
	}
	l = c + base.I32_extend16_s(s)>>7
	goto d
l:
	f = am & 65535
	if f&512 != 0 {
		x = c
		goto i
	}
	w = al + 24075186
	if f&16 != 0 {
		goto ae
	}
	an = 0
af:
	if an == 0 {
		goto ag
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f&15)+uint32(_consts[157]))))
	ap = 0
	if f&256 == ap {
		goto ah
	}
	aq = w + ao<<2
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+2)))
	I = aS<<16 | aT
ai:
	if f&1024 != 0 {
		goto aj
	}
	ar = I
ak:
	l = ar + c
	goto d
O:
	l = 305
	goto d
n:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(as)%32))^int64(int32(-1)))&f)+uint32(_consts[157]))))
	if f&256 == 0 {
		goto al
	}
	au = w + at<<2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(au)+2)))
	x = aV<<16 | aW
	goto i
am:
	if f&1 == 0 {
		x = c
		goto i
	}
	as = 0
	goto n
ae:
	an = s & 2
	goto af
ag:
	if f&2 == 0 {
		goto am
	}
	as = 1
	goto n
ah:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(w+ao<<1))))
	I = aR
	goto ai
aj:
	ar = ap - I
	goto ak
al:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(w+at<<1))))
	l = aU
	goto d
}
func Fn24770(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23939352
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
	Fn26371(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn26371(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	Fn24872(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn24815(m, l0+200)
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
	B = Fn25953(m, l0+120)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn25953(m, l0+52)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn25523(m, l0+4)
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
	Fn26371(m, g)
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
	Fn24872(m, e)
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
func Fn24808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, d, l, n, e, o, f, p, g, q, c, r, s int32
	var t, u, v, w, x, y, h, z int32
	_, _ = l, w
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < i {
		goto b
	}
	b = Fn25405(m, 76)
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
	Fn27005(m, h, b, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	return
c:
	w = Fn26647(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn24872(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	g = Fn25405(m, 24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	c = Fn26999(m, g, 16970, 0, l4)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	d = b + 4
	l = Fn26641(m, d, l3, 0)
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
func Fn24818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, t, u, v, k, w, f, l, x, g, h, n, b, y, o, p int32
	var q, c, d, r, s, z, A, B, i, j int32
	e = Fn26680(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		i = 23939844
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn26376(m, v, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		i = k
		goto b
	}
	f = 0
d:
	l = f + 2
	x = int32(*(*uint16)(unsafe.Add(a, uint32(e+f))))
	if x != 0 {
		f = l
		goto d
	}
	g = (l - 2) >> 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if g < 2000-n {
		goto e
	}
	if 2000 <= g {
		goto f
	}
	b = Fn25405(m, 4008)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	p = b
	q = o
h:
	c = p + q<<1 + 8
	d = 0
i:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e+d))))
	*(*uint16)(unsafe.Add(a, uint32(c+d))) = uint16(r)
	if r != 0 {
		d = d + 2
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g + z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26378(m, A, c, c, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = c
b:
	j = i
c:
	return j
a:
	return 0
e:
	p = h
	q = n
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	j = 23939844
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	j = 23939844
	goto c
}
func Fn24850(m *base.Module, l0 int32, l1 int32) {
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
	if O != 23940004 {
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
	if y != 23940004 {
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
	Fn24852(m, y, aa, 0, l0+56, l1)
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
	Fn24852(m, O, 0, ah, l0+56, l1)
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
func Fn25106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, q, d, b, r, s, t, g, l, u, e, v, w, x, h, y int32
	var c, z, A, n, B, C, D, E, F, G, H, I, J, K, o, L int32
	var i, p, N, O, P int32
	var j, k int64
	_, _ = r, O
	f = 0
	q = m.G0
	d = q - 160
	m.G0 = d
	b = d + 8
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + 60
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307000
	r = Fn26564(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t <= 0 {
		goto c
	}
	g = f
	l = f
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = *(*int32)(unsafe.Add(a, uint32(u+g)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+60))
	m.T0[w].(func(*base.Module, int32, int32))(m, e, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if h == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y != 24307000 {
		goto f
	}
	Fn26569(m, b, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	Fn26560(m, l1, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K != 1 {
		i = 0
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if o == 0 {
		i = 1
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = base.B2i32(L == 0)
d:
	if i == 0 {
		goto c
	}
	p = l + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if p < N {
		g = g + 4
		l = p
		goto e
	}
c:
	O = Fn26540(m, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		m.G0 = d + 160
		return
	}
a:
	return
f:
	c = Fn25405(m, 152)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307000
	n = *(*int32)(unsafe.Add(a, uint32(e)+68))
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	m.T0[C].(func(*base.Module, int32, int32))(m, n+4, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn26569(m, b, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn26540(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn24872(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, r, s, d, t, j, e, f, g, k, u, l, v, w, x, b int32
	var y, z, n, h, i, o, p, A, q, B int32
	c = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < c {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t <= 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	e = d
	f = c
	g = c
	k = c
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = j
	if j == e {
		q = g
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = *(*int32)(unsafe.Add(a, uint32(u+f)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+44))
	m.T0[w].(func(*base.Module, int32, int32, int32, int32))(m, l, l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	if l3 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = n
	h = n
	i = z
a:
	o = g - e + i
	p = k + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if p < A {
		e = h
		f = f + 4
		g = o
		k = p
		goto d
	}
	q = o
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = d + q
h:
	B = m.G0
	m.G0 = B + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	goto h
f:
	return
g:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b != y {
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = b
		h = b
		i = b
		goto a
	}
	h = b
	i = b
	goto a
}
func Fn25348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var a, j, b, f, k, l, g, h, i, n, d, o, e, p, q, r int32
	var s int32
	a = l1
	j = m.G0
	b = j - 16
	m.G0 = b
	f = 1
	if uint32(a) <= 127 {
		goto a
	}
	if uint32(a) <= 2047 {
		goto b
	}
	if uint32(a) <= 65535 {
		goto c
	}
	l = int32(uint32(a)>>12)&63 | 128
	*(*uint8)(unsafe.Add(c, uint32(b)+13)) = uint8(l)
	g = b + 14
	h = int32(uint32(a)>>18) | -16
	i = 3
d:
	n = int32(uint32(a)>>6)&63 | 128
	*(*uint8)(unsafe.Add(c, uint32(g))) = uint8(n)
	*(*uint8)(unsafe.Add(c, uint32(b)+12)) = uint8(h)
	d = i
e:
	o = a&63 | 128
	*(*uint8)(unsafe.Add(c, uint32(b+12+d))) = uint8(o)
	e = d + 1
f:
	if l3 != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(c, uint32(l2)))
	r = *(*int32)(unsafe.Add(c, uint32(q)+8))
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, l2, b+12, e)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	m.G0 = b + 16
	return
a:
	*(*uint8)(unsafe.Add(c, uint32(b)+12)) = uint8(a)
	e = f
	goto f
b:
	k = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(c, uint32(b)+12)) = uint8(k)
	d = f
	goto e
c:
	g = b + 13
	h = int32(uint32(a)>>12) | -32
	i = 2
	goto d
g:
	Fn25420(m, l3, l0, e)
	c = m.M
	p = m.ExcPending
	if p == 0 {
		goto h
	}
i:
	return
}
func Fn25378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, o, h, p, q, r, c, f, i, b, d, s, t, u, v, j int32
	var e, w, x, k, l, n, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(o+l1<<3)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = r + l3
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f < c {
		goto c
	}
	k = f
	l = g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if l3 == 0 {
		goto a
	}
	n = h >> 31
	base.MemoryCopy(m, l+(k-c), q+(h^n-n)+l2+1, l3)
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	return y
c:
	i = f
e:
	b = i << 1
	if b <= c {
		i = b
		goto e
	}
	d = Fn25405(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto g
	}
h:
	Fn25407(m, j)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
		k = b
		l = d
		goto d
	}
b:
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn25407(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	return v
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	base.MemoryCopy(m, d+(b-e), j+(w-e), e)
	goto h
}
func Fn25488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	r = Fn27955(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	A = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn26432(m, b+20, b, b+76)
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
	v = Fn25487(m, 8672729, l1, 23949852, 0, l, l, l2, l3, l4)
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
	Fn25407(m, y)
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
	p = Fn25518(m)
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
func Fn25489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	r = Fn27955(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	A = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn26433(m, b+20, b, b+76)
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
	v = Fn25487(m, 8764595, l1, 23949862, 0, l, l, l2, l3, l4)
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
	Fn25407(m, y)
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
	p = Fn25518(m)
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
func Fn25604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, p, q, c, b, r, e, s, i, j, f, g, k, l, t, u int32
	var v, w, x, h, n, y, d int32
	o = l3
	p = l4
	q = *(*int32)(unsafe.Add(a, uint32(l5)))
	if q <= 0 {
		goto d
	}
e:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r <= c {
		goto f
	}
	h = c
	n = b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = h + 1
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	d = y + h<<4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	goto e
f:
	if c <= 0 {
		goto a
	}
	e = Fn25405(m, c<<5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c < j {
		goto h
	}
	f = j
i:
	g = c << 1
	if f < g {
		goto j
	}
	k = g
k:
	l = k << 4
	if l != 0 {
		goto l
	}
m:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t != 0 {
		goto n
	}
c:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	w = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	h = x
	n = w
	goto g
b:
	return
h:
	f = c
	goto i
j:
	k = f
	goto k
l:
	base.MemoryCopy(m, e, i, l)
	goto m
n:
	Fn25407(m, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn25821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, b, n, o, d, p, q, e, f, r, s, t, u, v, h int32
	var y, g, i, w, x, j, z, k int32
	_ = y
	l = 0
	c = l0 + 24
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = c + b<<2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if l1 < o {
		k = l
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		p = c + d<<2
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		if q < l1 {
			k = l
		} else {
			if l1 == o {
				*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
				j = n
			} else {
				if l1 != q {
					if b != d {
						e = b
						f = d
						for {
							if f < e {
								r = 128
							} else {
								r = 0
							}
							s = 2
							t = base.I32_div_s(e+f+r, s)
							u = 127
							v = t & u
							h = *(*int32)(unsafe.Add(a, uint32(c+v<<(uint(s)%32))))
							y = base.B2i32(l1 < h)
							if l1 < h {
								g = e
							} else {
								g = (t + 1) & u
							}
							if l1 < h {
								i = v
							} else {
								i = f
							}
							if g != i {
								e = g
								f = i
								continue
							}
							break
							break
						}
						w = g
					} else {
						w = b
					}
					x = (w - 1) & 127
					*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
					j = c + x<<2
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
					j = p
				}
			}
			z = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
			k = 1
		}
	}
	return k
}
func Fn25854(m *base.Module, l0 int32, l1 int32) {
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
	Fn25854(m, l0, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn25854(m, l0, v)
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
	Fn25855(m, l0, N, O)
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
	Fn25855(m, l0, C, E)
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
func Fn25897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, n, d, o, g, h, i, p, q, f, e, c, r, j, s, k int32
	var t, u, l, v, w, x, y, z int32
	_, _ = w, y
	b = Fn25866(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = 24041120
	d = Fn26640(m, b+72, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(g)
	h = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	i = b + 136
	Fn26629(m, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = int32(*(*int16)(unsafe.Add(a, uint32(b)+76)))
	if f < 0 {
		goto d
	}
	e = f >> 5
e:
	if e == 0 {
		goto b
	}
	c = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if f&1 != 0 {
		goto f
	}
	if c&1 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c < 0 {
		goto g
	}
	j = c >> 5
h:
	if e != j {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if c&2 != 0 {
		goto i
	}
	k = s
j:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if u&2 != 0 {
		goto k
	}
	l = t
l:
	v = Fn27942(m, l, k, e<<1)
	a = m.M
	if v == 0 {
		goto b
	}
c:
	w = Fn26653(m, i, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = Fn26653(m, b+200, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
d:
	e = q
	goto e
f:
	if c&1 == 0 {
		goto c
	}
	goto b
g:
	j = r
	goto h
i:
	k = l3 + 6
	goto j
k:
	l = d + 6
	goto l
}
func Fn25959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	d = Fn26631(m, l0, l2+(r^-1), 0)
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
	p = Fn26631(m, l0, -1, 0)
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
	t = Fn26628(m, d, j, 0, k)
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
func Fn26267(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, c, f, g, d, p, e, h, q, i, r, j int32
	var s int32
	var t, u int64
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if k == 0 {
		goto b
	}
c:
	return
b:
	b = Fn25405(m, 48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto c
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 65535
	*(*int32)(unsafe.Add(a, uint32(b))) = 65534
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = o & 15
	if uint32(c) <= 8 {
		goto e
	}
	Fn25407(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return
e:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(f)
	t = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = t
	u = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+33)) = u
	g = c * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[161]))))
	e = p << 7
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(e)
	h = b + 26
	q = Fn27955(m, h)
	a = m.M
	i = q + h
	r = c | 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(r)
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(i+f))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	return
}
func Fn26286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, b, h, i, d, j, k, l, n, e, o, C, D, c, p int32
	var q, f, r, s, t, u, g, v, E, w, x, F, y, z, G int32
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto d
	}
	b = l0 + l1<<10
	h = *(*int32)(unsafe.Add(a, uint32(b)+644))
	if base.B2i32(h < 0)&base.B2i32(h&15728640 != 7340032) != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if base.B2i32(i < 0)&base.B2i32(i&15728640 != 7340032) != 0 {
		goto a
	}
	d = 0
e:
	j = d + b
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k < 0)&base.B2i32(k&15728640 != 7340032) != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if base.B2i32(l < 0)&base.B2i32(l&15728640 != 7340032) != 0 {
		goto a
	}
	n = d + 8
	if n != 1024 {
		d = n
		goto e
	}
	e = 0
f:
	o = *(*int32)(unsafe.Add(a, uint32(e+b)))
	if 0 <= o {
		goto g
	}
h:
	y = e + 4
	if y != 1024 {
		e = y
		goto f
	}
	z = 0
i:
	G = m.G0
	m.G0 = G + 32
	return z
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = 1
	goto i
g:
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto j
	}
	c = l0 + int32(uint32(o)>>24)<<10
	p = *(*int32)(unsafe.Add(a, uint32(c)+644))
	if base.B2i32(p < 0)&base.B2i32(p&15728640 != 7340032) != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if base.B2i32(q < 0)&base.B2i32(q&15728640 != 7340032) != 0 {
		goto b
	}
	f = 0
k:
	r = f + c
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s < 0)&base.B2i32(s&15728640 != 7340032) != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if base.B2i32(t < 0)&base.B2i32(t&15728640 != 7340032) != 0 {
		goto b
	}
	u = f + 8
	if u != 1024 {
		f = u
		goto k
	}
	g = 0
l:
	v = *(*int32)(unsafe.Add(a, uint32(g+c)))
	if 0 <= v {
		goto m
	}
c:
	w = g + 4
	if w != 1024 {
		g = w
		goto l
	}
	x = 0
n:
	F = m.G0
	m.G0 = F + 32
	if x != 0 {
		goto a
	}
	goto h
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = 1
	goto n
m:
	E = Fn26286(m, l0, int32(uint32(v)>>24))
	a = m.M
	if E != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn26414(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[162]))))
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
	t = int32(uint32(e)>>4)&11 + 24328617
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
	t = b&15 + 9209741
	goto t
p:
	if uint32(c) <= 239 {
		goto u
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>4))+uint32(_consts[162]))))
	if int32(uint32(G)>>(uint(c&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	f = 65533
	goto c
u:
	v = c & 15
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[163]))))
	if int32(uint32(F)>>(uint(int32(uint32(b)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	n = b<<6&4032 | v<<12 | u
	goto d
}
func Fn26551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, w, x, o, d, h, p, i, y, z, A, B, j, C, k, b int32
	var D, q, r, e, s, l, E, f, g, t, c, u, v, F int32
	_ = E
	n = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto c
	}
	i = o
d:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, i, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	v = A
f:
	F = m.G0
	m.G0 = F + 32
	return v
b:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l1 <= 1114111 {
		goto h
	}
	u = 0
i:
	v = u
	goto f
c:
	d = l0
j:
	h = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if h == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if p == 0 {
		d = h + 4
		goto j
	}
	i = p
	goto d
e:
	return 0
h:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if l1 < C {
		c = n
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b = k - 1
	if k < 2 {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j+k<<2-8)))
	if D <= l1 {
		c = b
		goto a
	}
	q = int32(uint32(b) >> 1)
	if q == 0 {
		c = b
		goto a
	}
	r = 0
	e = q
	s = b
k:
	l = *(*int32)(unsafe.Add(a, uint32(j+e<<2)))
	E = base.B2i32(l1 < l)
	if l1 < l {
		goto l
	}
	f = e
m:
	if l1 < l {
		goto n
	}
	g = s
o:
	t = int32(uint32(f+g) >> 1)
	if f != t {
		r = f
		e = t
		s = g
		goto k
	}
	c = g
a:
	u = c & 1
	goto i
l:
	f = r
	goto m
n:
	g = e
	goto o
}
func Fn26555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, E, F, g, s, t, i, u, G, v, w, x, y, h, j int32
	var H, d, k, l, I, J, K, b, L, z, N, n, o, O, p, c int32
	var A, e, B, C, D, P, f int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 2
	E = base.I32_div_s(q, r)
	if r <= q {
		goto f
	}
g:
	h = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == h {
		f = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if H <= 0 {
		f = h
		goto a
	}
	d = 0
	k = j
h:
	l = 0
	if d < l {
		b = l
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if I <= d {
		b = l
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+d<<2)))
	b = K
c:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(L) < 32 {
		goto d
	}
	z = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < z {
		goto i
	}
	o = n >> 5
j:
	if uint32(o) <= uint32(z) {
		e = 65535
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n&2 != 0 {
		goto k
	}
	p = O
l:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(p+0))))
	if c&63488 != 55296 {
		e = c
		goto b
	}
	if c&1024 == 0 {
		goto m
	}
	e = c
b:
	B = e
n:
	if l1 != B&255 {
		goto d
	}
	return 1
a:
	return f
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = F
	s = E
o:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	i = 255
	u = t & i
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	v = G - 1
	w = v & i
	if uint32(t^v) <= uint32(i) {
		goto p
	}
	x = 1
	if uint32(u) <= uint32(l1) {
		f = x
		goto a
	}
	if uint32(l1) <= uint32(w) {
		f = x
		goto a
	}
e:
	y = s - 1
	if y != 0 {
		g = g + 8
		s = y
		goto o
	}
	goto g
p:
	if uint32(l1) < uint32(u) {
		goto e
	}
	if uint32(w) < uint32(l1) {
		goto e
	}
	return 1
q:
	f = h
	goto a
d:
	C = d + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	P = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if C < P {
		d = C
		k = D
		goto h
	}
	goto q
i:
	o = N
	goto j
k:
	p = b + 6
	goto l
m:
	if 1 == o {
		e = c
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if A&64512 != 56320 {
		e = c
		goto b
	}
	B = c<<10 + A - 56613888
	goto n
}
func Fn26576(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	s = Fn26628(m, l0, b+14, 0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
e:
	u = Fn26658(m, l0, l1)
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
	Fn26962(m, l0, l1)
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
	o = Fn26628(m, l0, b+12, 0, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	goto e
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[164]))))
	j = int32(uint32(q)>>2) & 1
	goto o
}
func Fn26617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, a, i, j, c, e, k, t, f, l, n, o, d, g, u, p int32
	var q, r, v, s, w int32
	h = l1
	a = 0
c:
	i = l0 + a
	j = i - 1
	c = h
a:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if e != 32 {
		goto d
	}
	k = c + 1
	if a == 0 {
		c = k
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if t == 32 {
		c = k
		goto a
	}
e:
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(e)
	f = 1
	l = a | f
	n = l0 + l
	o = n - f
	d = c + f
f:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if g != 32 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if u == 32 {
		d = d + 1
		goto f
	}
h:
	if a == 126 {
		goto i
	}
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(g)
	h = d + 1
	a = a + 2
	goto c
j:
	if r != 0 {
		goto k
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	s = p - base.B2i32(v == 32)
l:
	w = 0
	*(*uint8)(unsafe.Add(b, uint32(s+l0))) = uint8(w)
	return 1
b:
	goto j
d:
	if e != 0 {
		goto e
	}
	p = a
	q = j
	r = base.B2i32(a == 0)
	goto b
g:
	if g != 0 {
		goto h
	}
	p = l
	q = o
	r = 0
	goto b
i:
	return 0
k:
	s = 0
	goto l
}
func Fn26681(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn25407(m, v-4)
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
	Fn25407(m, n-4)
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
	Fn25407(m, r-4)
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
func Fn26777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aK = Fn26778(m, l0, c, b, l1, l3)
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
	aI = Fn26778(m, l0, ac, aH, l1, l3)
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
	ay = Fn26778(m, l0, y, ax, l1, l3)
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
	r = 24325648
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
	ai = Fn26892(m, e)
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
func Fn26839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn27182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, c, n, f, g, o, p, d, b, j, q, r, s, t, u, v int32
	var h, k, e, w, x, i, y, z, A int32
	_, _, _, _, _ = o, r, u, w, y
	l = m.G0
	c = l - 16
	m.G0 = c
	if l4 != 0 {
		i = 9268553
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = l2 + n
	g = 0
	o = Fn27316(m, l0, 9272110, g)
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
		i = 9272111
		goto b
	}
	w = Fn27911(m, e+f, 1, l1-e, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 9272111
b:
	y = Fn27316(m, l0, i, 0)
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
	r = Fn27911(m, d+f, 1, b-d, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	u = Fn27316(m, l0, 8421527, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = b + 1
	goto g
}
func Fn27374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, j, k, l, n, o, y, c, p, z, A, d, f, q int32
	var B, C, D, g, r, E, F, s, e, h, t, G, H, I, i, u int32
	var v, J int32
	w = m.G0
	b = w - 16
	m.G0 = b
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+236))))
	if x != 0 {
		Fn27368(m, l0)
		a = m.M
	} else {
		j = l0 + 224
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		l = l0 + 228
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		if k == n {
			Fn27368(m, l0)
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
		Fn27368(m, l0)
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
func Fn27589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b = Fn27977(m, l2+l3)
	a = m.M
	if b == 0 {
		goto g
	}
	e = base.I64_extend_i32_u(l2)
	if l0 != 0 {
		goto h
	}
	q = Fn27651(m, l1, b, e)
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
	Fn27978(m, b)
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
	j = Fn27625(m, l1)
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
	Fn27978(m, b)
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
	Fn27978(m, b)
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
func Fn27642(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, g, s, t, d, u, e, h, v, w, b, i, j, x, y int32
	var k, l, z, n, A, B, o, p, C, f, c, D int32
	var E, F int64
	_ = A
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto g
	}
	g = -1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if s != 0 {
		f = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if t == 3 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u != 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto c
	}
	v = Fn27642(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if 0 <= v {
		goto c
	}
	b = l0 + 12
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto j
	}
	j = Fn27625(m, i)
	a = m.M
	if b == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = y
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
e:
	c = -1
a:
	D = m.G0
	m.G0 = D + 32
	return c
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = f
	goto a
h:
	d = l0 + 12
	if d != 0 {
		goto l
	}
m:
	c = -1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto m
f:
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+52)) = uint16(o)
	p = l0 + 12
	if p != 0 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C + 1
	f = o
	goto b
i:
	E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if E&64 != 0 {
		goto f
	}
	e = l0 + 12
	if e != 0 {
		goto p
	}
q:
	c = -1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 29
	goto q
c:
	l = 0
	F = Fn27609(m, l0, l, 0, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	if 0 <= F {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		f = g
		goto b
	}
	A = Fn27610(m, n)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		c = -1
		goto a
	}
d:
	return 0
j:
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 18
	k = 0
	goto k
n:
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto o
}
func Fn27673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, y, z, A, B, C, b, p, D, t, E, u, U, l, q, c int32
	var r, d, F, n, v, V, w, x, s, W, X, G, Y, o, g, h int32
	var H, I, J, e, f, i, K, L, N, O, P, Q, R, j, S, T int32
	var Z, aa int32
	_ = V
	k = l1
	if k != 0 {
		goto f
	}
g:
	return 0
f:
	y = 1
	z = int32(uint32(l2)>>11) & 3
	switch z - y {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		B = y
		C = z
	}
k:
	b = Fn27977(m, 20)
	a = m.M
	if b == 0 {
		goto l
	}
	p = Fn27977(m, k+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p == 0 {
		goto m
	}
	if k != 0 {
		goto n
	}
o:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*uint8)(unsafe.Add(a, uint32(k+p))) = uint8(D)
	if B != 0 {
		goto p
	}
	t = 0
	if b == t {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == 0 {
		goto r
	}
	S = E
s:
	T = S
t:
	if T != 5 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27978(m, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27978(m, aa)
	a = m.M
	Fn27978(m, b)
	a = m.M
	if l3 != 0 {
		goto v
	}
w:
	goto g
d:
	B = 0
	C = A
	goto k
h:
	A = 2
	goto d
j:
	if l3 != 0 {
		goto x
	}
y:
	return 0
i:
	A = 4
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto y
l:
	if l3 != 0 {
		goto z
	}
A:
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 14
	goto A
m:
	Fn27978(m, b)
	a = m.M
	return 0
n:
	base.MemoryCopy(m, p, l0, k)
	goto o
p:
	return b
q:
	T = 1
	goto t
r:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if u == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	l = 0
	q = 1
	c = t
C:
	r = l + U
	d = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 0 <= base.I32_extend8_s(d) {
		goto D
	}
	n = 1
	v = 0
	V = base.B2i32(d&224 == 192)
	if d&224 == 192 {
		w = v
		x = n
		goto e
	}
	if d&240 == 224 {
		goto E
	}
	if d&248 != 240 {
		goto F
	}
	w = v
	x = 3
e:
	s = x + l
	if uint32(u) <= uint32(s) {
		goto G
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(r)+1)))
	if -64 <= W {
		goto H
	}
	if d&224 == 192 {
		goto I
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	if -65 < X {
		goto J
	}
	if w != 0 {
		goto K
	}
	G = 0
	Y = int32(*(*int8)(unsafe.Add(a, uint32(r)+3)))
	if -64 <= Y {
		e = G
		f = c
		i = n
		goto a
	}
	o = s
	g = G
	h = c
b:
	H = o + 1
	if uint32(H) < uint32(u) {
		l = H
		q = g
		c = h
		goto C
	}
	I = g
	J = h
L:
	e = I
	f = J
	i = 0
a:
	switch C {
	case 0:
		goto M
	case 1:
		goto N
	case 2, 3:
		goto O
	default:
		j = 4
	case 5:
		goto P
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	S = j
	goto s
B:
	I = 1
	J = t
	goto L
D:
	if 31 < uint32(d) {
		o = l
		g = q
		h = c
		goto b
	}
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto Q
	}
	F = 0
R:
	if F != 0 {
		o = l
		g = q
		h = c
		goto b
	}
	o = l
	g = q
	h = 1
	goto b
Q:
	F = base.B2i32(uint32(d) <= 13)
	goto R
E:
	w = 1
	x = 2
	goto e
F:
	e = v
	f = c
	i = n
	goto a
G:
	e = 0
	f = c
	i = n
	goto a
H:
	e = 0
	f = c
	i = n
	goto a
I:
	o = s
	g = 0
	h = c
	goto b
J:
	e = 0
	f = c
	i = n
	goto a
K:
	o = s
	g = 0
	h = c
	goto b
P:
	j = 5
	goto c
M:
	O = 1
	if (e^-1|f)&O == 0 {
		j = O
		goto c
	}
	P = 4
	if e&f != 0 {
		goto S
	}
	Q = 3
T:
	if i != 0 {
		goto U
	}
	R = Q
V:
	j = R
	goto c
N:
	if f != 0 {
		goto W
	}
	L = 1
X:
	if e != 0 {
		goto Y
	}
	N = 5
Z:
	j = N
	goto c
O:
	if i != 0 {
		goto aa
	}
	K = 2
ab:
	j = K
	goto c
aa:
	K = 5
	goto ab
W:
	L = 5
	goto X
Y:
	N = L
	goto Z
S:
	Q = P
	goto T
U:
	R = P
	goto V
u:
	return b
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 18
	goto w
}
func Fn27695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, c, b, o, g, d, e, p, i, q, j, k, r, s, f, t int32
	var u, v, w, l int32
	var n int64
	h = l2
	c = l0 + 8
	if l1 == 0 {
		goto a
	}
	if uint32((h-260)&65535) < 65533 {
		goto a
	}
	if l4 != 0 {
		goto d
	}
a:
	if c != 0 {
		goto e
	}
f:
	return 0
d:
	b = Fn27977(m, 52)
	a = m.M
	if b == 0 {
		goto g
	}
	o = Fn27955(m, l4)
	a = m.M
	g = o + 1
	d = Fn27977(m, g)
	a = m.M
	if d == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, d, l4, g)
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		goto h
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(h)
	e = b + 40
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	i = Fn27640(m, l0, l1, 18425, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if i != 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = Fn27955(m, j)
	a = m.M
	if k != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27978(m, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn27978(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f != 0 {
		goto l
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn27692(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	Fn27978(m, b)
	a = m.M
	l = 0
n:
	return l
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 18
	goto f
g:
	if c != 0 {
		goto o
	}
p:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 14
	goto p
h:
	Fn27978(m, b)
	a = m.M
	if c != 0 {
		goto q
	}
r:
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 14
	goto r
c:
	return 0
i:
	l = i
	goto n
j:
	base.MemoryFill(m, j, int32(0), k)
	goto k
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if t == 1 {
		goto s
	}
t:
	Fn27978(m, f)
	a = m.M
	goto m
s:
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn27978(m, u)
	a = m.M
	goto t
}
func Fn27907(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var E, F, G, H, I, J, k, b, l, p, q, g, r, s, d, t int32
	var n, u, c, K, e, v, L, N, O, P, w, Q, R, S, h, x int32
	var i, y, z, T, U, V, A, W, X, Y, Z, B, aa, ab, ac, j int32
	var C, f, D, ad int32
	var o, ae int64
	_, _ = R, X
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if G < 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	I = 25709512
	J = *(*int32)(unsafe.Add(a, _consts[165]))
	if J != I {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, _consts[166]))
	if H&-1073741825 == k {
		i = 0
		goto b
	}
	b = l0 + 68
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto k
	}
	p = k
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = 1
	if l == 0 {
		i = q
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	r = k | 1073741824
	if g != 0 {
		goto m
	}
	s = r
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if g == 0 {
		i = q
		goto b
	}
	d = g
o:
	if d&1073741824 == 0 {
		goto p
	}
	c = d
q:
	K = m.G0
	e = K - 16
	m.G0 = e
	v = -100
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	w = v + 4
	if w != 0 {
		v = w
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q != c {
		goto a
	}
s:
	R = Fn27966(m, b, c, 0)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S == c {
		goto s
	}
a:
	m.G0 = e + 16
t:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto u
	}
	x = r
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if h != 0 {
		d = h
		goto o
	}
	i = 1
b:
	y = base.B2i32(i == 0)
w:
	if 3 <= uint32(l2) {
		goto x
	}
	if l2 != 1 {
		o = l1
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		o = l1
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = l1 - base.I64_extend_i32_s(z-T)
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if U == V {
		goto e
	}
	A = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, l0, A, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Z != 0 {
		goto e
	}
	j = -1
c:
	if y == 0 {
		goto y
	}
z:
	ad = m.G0
	m.G0 = ad + 32
	return j
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	y = 1
	goto w
i:
	Fn27768(m)
	a = m.M
	goto j
k:
	p = l
	goto l
m:
	s = g
	goto n
p:
	t = d | 1073741824
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == n {
		goto A
	}
	u = n
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if d != n {
		goto t
	}
	c = t
	goto q
A:
	u = t
	goto B
u:
	x = h
	goto v
x:
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	j = -1
	goto c
e:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ae = m.T0[aa].(func(*base.Module, int32, int64, int32) int64)(m, l0, o, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
	if ae < 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac & -17
	j = B
	goto c
f:
	return 0
C:
	j = -1
	goto c
y:
	C = l0 + 68
D:
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	if f != f {
		goto E
	}
	D = 0
F:
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if f != f {
		goto D
	}
	goto z
E:
	D = f
	goto F
}
