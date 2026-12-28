//go:build !arm64 && !amd64

package p151

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p150"
	"unsafe"
)

func Fn142(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, t, U, p, V, W, u, v, X, w, h, x, Y, y, z, Z int32
	var A, aa, i, B, ab, C, D, E, j, F, b, ac, k, ad, G, ae int32
	var q, r, H, I, J, l, K, n, L, af, N, O, P, Q, ag, c int32
	var d, e, f, g, ah, s, R, ai, S, aj, ak, al, T, am, an, ao int32
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t&-2 != 2 {
		goto i
	}
	p = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto j
	}
	u = 1
	v = Fn9542(m, p, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if v != 0 {
		w = v
		goto g
	}
	c = 0
	d = 4
	e = p
	f = u
	g = 9
b:
	Fn9525(m, g, f, c, d, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	return
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if R != 0 {
		goto k
	}
	S = ai
l:
	aj = Fn9569(m, l1, S)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = 16
	am = Fn138(m, al-8, D+T, C, w+T, s, 2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto c
	}
	Fn11796(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	s = j
	goto d
i:
	Fn9524(m, 2, 3)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		c = 0
		d = o
		e = o
		f = o
		g = 1
		goto b
	}
a:
	return
g:
	h = l0 - -64
	x = 16
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y != 6 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A != 0 {
		i = A
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, 12))
	C = aa
	D = 0
n:
	E = 0
	if t == 2 {
		s = E
		goto d
	}
	j = l0 + 80
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if F == 8 {
		goto o
	}
	N = F
p:
	if N&255 == 1 {
		s = E
		goto d
	}
	O = 0
	P = 3
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == O {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = ag + 16
	d = 0
	e = j
	f = P
	g = 4
	goto b
j:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	w = W
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = Fn27955(m, i+16)
	a = m.M
	if B == ab {
		C = B
		D = i
		goto n
	}
	c = 0
	d = x
	e = h
	f = 2
	g = 9
	goto b
m:
	y = 2
	z = Fn9542(m, h, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if z != 0 {
		i = z
		goto h
	}
	c = 0
	d = x
	e = h
	f = y
	g = 9
	goto b
o:
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if k == b {
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ad&1 != 0 {
		goto r
	}
	J = k
s:
	l = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(l == b)
	if l == b {
		n = K
		goto f
	}
	if l != 0 {
		J = l
		goto s
	}
	n = K
f:
	L = n
t:
	if L != 0 {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	N = af
	goto p
r:
	G = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if G == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+288))
	q = ae
	r = G - 1
v:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = base.B2i32(H == b)
	if H == b {
		n = I
		goto f
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto v
	}
	n = I
	goto f
u:
	L = 0
	goto t
q:
	c = O
	d = 19
	e = j
	f = P
	g = 9
	goto b
k:
	S = R
	goto l
}
func Fn143(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, t, U, p, V, W, u, v, X, w, h, x, Y, y, z, Z int32
	var A, aa, i, B, ab, C, D, E, j, F, b, ac, k, ad, G, ae int32
	var q, r, H, I, J, l, K, n, L, af, N, O, P, Q, ag, c int32
	var d, e, f, g, ah, s, R, ai, S, aj, ak, al, T, am, an, ao int32
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t&-2 != 2 {
		goto i
	}
	p = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto j
	}
	u = 1
	v = Fn9542(m, p, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if v != 0 {
		w = v
		goto g
	}
	c = 0
	d = 4
	e = p
	f = u
	g = 9
b:
	Fn9525(m, g, f, c, d, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	return
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	if R != 0 {
		goto k
	}
	S = ai
l:
	aj = Fn9569(m, l1, S)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = 16
	am = Fn138(m, al-8, D+T, C, w+T, s, 2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto c
	}
	Fn11796(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	s = j
	goto d
i:
	Fn9524(m, 2, 3)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		c = 0
		d = o
		e = o
		f = o
		g = 1
		goto b
	}
a:
	return
g:
	h = l0 - -64
	x = 16
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y != 6 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A != 0 {
		i = A
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, 12))
	C = aa
	D = 0
n:
	E = 0
	if t == 2 {
		s = E
		goto d
	}
	j = l0 + 80
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if F == 8 {
		goto o
	}
	N = F
p:
	if N&255 == 1 {
		s = E
		goto d
	}
	O = 0
	P = 3
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q == O {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = ag + 16
	d = 0
	e = j
	f = P
	g = 4
	goto b
j:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	w = W
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = Fn27955(m, i+16)
	a = m.M
	if B == ab {
		C = B
		D = i
		goto n
	}
	c = 0
	d = x
	e = h
	f = 2
	g = 9
	goto b
m:
	y = 2
	z = Fn9542(m, h, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if z != 0 {
		i = z
		goto h
	}
	c = 0
	d = x
	e = h
	f = y
	g = 9
	goto b
o:
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if k == b {
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ad&1 != 0 {
		goto r
	}
	J = k
s:
	l = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = base.B2i32(l == b)
	if l == b {
		n = K
		goto f
	}
	if l != 0 {
		J = l
		goto s
	}
	n = K
f:
	L = n
t:
	if L != 0 {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	N = af
	goto p
r:
	G = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if G == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+288))
	q = ae
	r = G - 1
v:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = base.B2i32(H == b)
	if H == b {
		n = I
		goto f
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto v
	}
	n = I
	goto f
u:
	L = 0
	goto t
q:
	c = O
	d = 19
	e = j
	f = P
	g = 9
	goto b
k:
	S = R
	goto l
}
func Fn210(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, w, b, n, x, o, y, g, z, A, p, q, B, r, s, t int32
	var u, C, h, D, c, i, E, F, G, H, I, J, f, K, v, j int32
	var L, N, O, P, Q, R, S, T, U, V, W, d, e, X, Y, Z int32
	var aa, ab, ac, k, ad int32
	_, _ = I, V
	l = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	n = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != n {
		goto f
	}
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto g
	}
	p = 1
	q = Fn9542(m, g, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if q != 0 {
		h = q
		goto c
	}
	r = 9
	s = g
	t = p
	u = 4
h:
	Fn9525(m, r, t, 0, u, s)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	return
c:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	i = h + 16
	Fn345(m, i, D, b+44, b+40, b+36, b+32, b+28)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if 0 < G {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if L == 0 {
		goto e
	}
	Fn338(m, j, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn338(m, O, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S = Fn349(m, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = S
	e = 1
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn329(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9438(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(k-8))) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(k-16))) = d
	*(*int32)(unsafe.Add(a, uint32(k-12))) = 2
	goto d
f:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		r = n
		s = l
		t = l
		u = 0
		goto h
	}
a:
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	h = A
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = Fn10001(m, H, 0, 9232290, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f == 0 {
		d = f
		e = c
		goto b
	}
	Fn324(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = f
	e = c
	goto b
j:
	d = v
	e = 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = Fn10001(m, U, 0, 9232772, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = j
	e = c
	goto b
}
func Fn218(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, w, b, i, x, j, y, g, z, A, k, l, B, n, o, p int32
	var q, C, c, D, r, s, d, E, t, F, h, u, G, H, v, I int32
	var J, K, L, N, O, P, Q, R, S, e, T, U, V, W, X, Y int32
	var Z, aa int32
	_ = R
	f = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	i = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != i {
		goto e
	}
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	k = 1
	l = Fn9542(m, g, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	n = g
	o = k
	p = 9
	q = 4
g:
	Fn9525(m, p, o, 0, q, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	m.G0 = b + 32
	return
b:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if r != 0 {
		goto i
	}
	s = 9748244
j:
	d = Fn288(m, c+16, D, b+28, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 0 < F {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if K != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if L != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if N == 0 {
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn11869(m, O, 8505008, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Fn320(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn329(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
e:
	j = 1
	Fn9524(m, j, j)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		n = f
		o = f
		p = i
		q = 0
		goto g
	}
a:
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	c = A
	goto b
i:
	s = r
	goto j
k:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if u != 0 {
		goto m
	}
	v = 32
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.I32_extend8_s(v)
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn11869(m, I, 8577844, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
m:
	v = u
	goto n
l:
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = Fn9569(m, l1, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = Fn325(m, d+72)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e-16))) = T
	V = 257
	*(*uint16)(unsafe.Add(a, uint32(e-8))) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(e-12))) = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e-4))) = c
	goto d
o:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
	goto p
}
func Fn920(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, g, x, h, y, i, j, z, A, e, B, C, D, E, k int32
	var l, n, o, p, q, r, F, s, G, H, I, J, t, u, f, K int32
	var c, d, L, v, N, O, P, Q, R, S int32
	w = m.G0
	b = w - 16
	m.G0 = b
	g = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != g {
		goto d
	}
	j = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 9 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	if k != 0 {
		goto g
	}
	l = 14
h:
	if k != 0 {
		goto i
	}
	n = 9
j:
	o = l
	p = j
	q = n
	r = 1
k:
	Fn9525(m, q, r, 0, o, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if G != 9899568 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	t = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	u = t & (t >> 31)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = u
	f = *(*int32)(unsafe.Add(a, uint32(23242224-u<<2)))
	switch l2 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto b
d:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		i = 0
		o = i
		p = 0
		q = g
		r = i
		goto k
	}
a:
	return
e:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == B {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C == D {
		goto c
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
g:
	l = 0
	goto h
i:
	n = 1
	goto j
l:
	Fn9532(m, 1, 8701253, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
n:
	O = Fn11253(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9572(m, l1, 8633510, 5, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn9577(m, l1, 8580736, 6, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	c = Fn27955(m, f)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	v = d + 16
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c+v))) = uint8(N)
	goto b
o:
	base.MemoryCopy(m, v, f, c)
	goto p
}
func Fn1003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, d, t, u, v, w, x, y, g, h, k, i, z, f, l int32
	var A, B, n, C, o, p, q, D, E, e, F, r, G, H, I, J int32
	var K, L, N, O, P, j, Q, R, c int32
	_ = u
	s = m.G0
	b = s - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+32))
	switch t {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		c = l2
	case 4:
		goto g
	}
b:
	m.G0 = b + 48
	return c
f:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+504))
	*(*int32)(unsafe.Add(a, uint32(l3)+504)) = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3 + 504
	e = Fn9485(m, l2&-8+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	r = e + 16
	if l2 != 0 {
		goto h
	}
i:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+r))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Fn1036(m, l3, d, b, 2, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I == 0 {
		goto j
	}
	Fn981(m, l3, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if K == 4 {
		goto k
	}
	N = Fn11633(m, b, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = N
c:
	Fn11796(m, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = j
	goto b
g:
	if l2 == 0 {
		goto l
	}
	g = d + 24
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h != 0 {
		goto m
	}
	f = l2
n:
	l = -1
	A = Fn11736(m, g, f, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f == -1 {
		c = l
		goto b
	}
	if A == 0 {
		c = l
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = n
	p = f
	q = C
o:
	if l2 != 0 {
		goto p
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = p
	c = l2
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = Fn27911(m, l0, 1, l2, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto b
d:
	u = Fn8985(m, l0, l2)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		c = l2
		goto b
	}
a:
	return 0
l:
	c = 0
	goto b
m:
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = k + l2
	z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(i) < uint32(z) {
		o = h
		p = i
		q = k
		goto o
	}
	f = i
	goto n
p:
	base.MemoryCopy(m, o+q+16, l0, l2)
	goto q
h:
	base.MemoryCopy(m, r, l0, l2)
	goto i
j:
	j = -1
	goto c
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	j = L
	goto c
}
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, f, t, e, u, g, h, l, i, v, j, w, x, n, y int32
	var o, p, q, z, A, B, C, D, E, F, d, G, r, H, I, J int32
	var K, L, N, O, P, Q, k, R, S, c int32
	_, _ = w, A
	s = m.G0
	b = s - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	t = *(*int32)(unsafe.Add(a, uint32(f)+32))
	switch t {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	case 7:
		c = l2
		goto b
	}
	c = -1
b:
	m.G0 = b + 48
	return c
g:
	F = *(*int32)(unsafe.Add(a, uint32(l3)+504))
	*(*int32)(unsafe.Add(a, uint32(l3)+504)) = F + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3 + 504
	d = Fn9485(m, l2&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = d + 16
	if l2 != 0 {
		goto h
	}
i:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+r))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn1036(m, l3, f, b, 2, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J == 0 {
		goto j
	}
	Fn981(m, l3, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if L == 4 {
		goto k
	}
	O = Fn11633(m, b, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = O
c:
	Fn11796(m, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = k
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = Fn27911(m, l0, 1, l2, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto b
e:
	if l2 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if u != 4 {
		goto d
	}
	g = e + 24
	h = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if h != 0 {
		goto l
	}
	j = l2
m:
	w = Fn11736(m, g, j, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = j
	p = n
	q = y
n:
	if l2 != 0 {
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = o
	c = l2
	goto b
d:
	A = Fn8985(m, l0, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = l2
	goto b
l:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = l + l2
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(i) < uint32(v) {
		o = i
		p = h
		q = l
		goto n
	}
	j = i
	goto m
a:
	return 0
o:
	base.MemoryCopy(m, p+q+16, l0, l2)
	goto p
h:
	base.MemoryCopy(m, r, l0, l2)
	goto i
j:
	k = -1
	goto c
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	k = N
	goto c
}
func Fn1219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, f, k, z, A, B, l, e, C, D, n, E, o int32
	var g, h, d, F, G, H, I, i, c, J, K, p, q, L, N, r int32
	var s, j, t, O, P, u, Q, R, v int32
	_, _ = L, Q
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	e = Fn11253(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Fn11262(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if n != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if o == 0 {
		goto c
	}
	g = o
h:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto i
	}
	i = Fn27955(m, h)
	a = m.M
	c = Fn9488(m, 1, i, 24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	base.MemoryCopy(m, c+16, int32(8527451), int32(5))
	K = 58
	*(*uint8)(unsafe.Add(a, uint32(c+21))) = uint8(K)
	p = i + 1
	if p != 0 {
		goto j
	}
k:
	q = c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	L = Fn11300(m, e, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r != 0 {
		g = r
		goto h
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if s == 0 {
		goto b
	}
	j = s
m:
	t = Fn1361(m, j, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	P = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if P&64 != 0 {
		goto n
	}
	u = 262
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	Q = Fn11300(m, e, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if v != 0 {
		j = v
		goto m
	}
b:
	m.G0 = b + 32
	return
d:
	Fn9523(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto b
	}
a:
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn11869(m, 0, 9034556, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if E == 2 {
		goto c
	}
	goto g
i:
	d = Fn9459(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	I = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(I)
	q = d
	goto l
j:
	base.MemoryCopy(m, c+22, h, p)
	goto k
n:
	u = 6
	goto o
}
func Fn1596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, W, w, X, f, Y, x, y, Z, z, g, A, aa, ab, b, h int32
	var ac, B, C, ad, D, i, E, ae, af, d, ag, ah, F, G, ai, H int32
	var aj, I, ak, al, am, J, an, K, ao, L, ap, aq, e, ar, N, as int32
	var at, r, s, au, O, t, P, j, k, av, Q, aw, ax, R, u, S int32
	var v, c, ay, az, aA, aB, T, aC, U, V, l, n, o, p, aD int32
	_ = as
	q = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 2 {
		goto i
	}
	f = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y != 6 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		g = z
		goto d
	}
	b = 0
k:
	h = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac != 6 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D != 0 {
		i = D
		goto e
	}
	d = 0
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ag == 0 {
		goto n
	}
	F = b + 16
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = Fn27950(m, F, G)
	a = m.M
	H = ai + F
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aj != 0 {
		goto o
	}
	I = 0
p:
	if I != 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if al == 0 {
		goto r
	}
	J = d + 16
	an = Fn27950(m, J, G)
	a = m.M
	K = an + J
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ao != 0 {
		goto s
	}
	L = 0
t:
	if L != 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = aq - 72
	Fn1584(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N == 0 {
		goto v
	}
	r = N
w:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(s+(au|r)<<2)))
	if O == -1 {
		goto x
	}
	t = O + s
	P = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if P == b {
		v = t
		goto f
	}
	j = t
	k = P
y:
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if av != r {
		goto c
	}
	if k == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q != aw {
		goto c
	}
	ax = Fn27942(m, k+16, b+16, Q)
	a = m.M
	if ax == 0 {
		v = j
		goto f
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if R == -1 {
		goto z
	}
	u = R + s
	S = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if S != b {
		j = u
		k = S
		goto y
	}
	v = u
f:
	c = v
g:
	if c == 0 {
		goto A
	}
	ay = Fn11305(m, e, c, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aB&64 != 0 {
		goto C
	}
	T = 262
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
E:
	Fn1593(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
b:
	Fn9525(m, p, n, 0, o, l)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return
i:
	w = 2
	Fn9524(m, w, w)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		l = q
		n = q
		o = q
		p = 1
		goto b
	}
a:
	return
h:
	l = U
	n = V
	o = 16
	p = 9
	goto b
d:
	A = 16
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = Fn27955(m, g+A)
	a = m.M
	if aa == ab {
		b = g
		goto k
	}
	l = f
	n = 1
	o = A
	p = 9
	goto b
j:
	x = 1
	y = Fn9542(m, f, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y != 0 {
		g = y
		goto d
	}
	U = f
	V = x
	goto h
e:
	E = 16
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = Fn27955(m, i+E)
	a = m.M
	if ae == af {
		d = i
		goto m
	}
	l = h
	n = 2
	o = E
	p = 9
	goto b
l:
	B = 2
	C = Fn9542(m, h, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if C == 0 {
		U = h
		V = B
		goto h
	}
	i = C
	goto e
n:
	Fn1200(m, 12, 8686424, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return
o:
	I = H
	goto p
q:
	Fn1200(m, 5, 8873543, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return
r:
	Fn1200(m, 12, 8686424, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return
s:
	L = K
	goto t
u:
	Fn1200(m, 5, 8873543, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
v:
	as = Fn11765(m, b)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = at
	goto w
x:
	c = 0
	goto g
z:
	c = 0
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
B:
	Fn11307(m, e, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto E
C:
	T = 6
	goto D
}
func Fn1613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, z, d, n, A, p, B, k, C, h, q, D, l, E, F, r int32
	var G, H, I, J, K, L, N, s, O, P, i, Q, R, t, S, o int32
	var T, u, b, e, U, V, W, j, X, Y, f, Z, v, w, x, y int32
	var aa, ab, ac, c int32
	g = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	n = Fn12704(m, 1111, d+8, l3, l1|32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		c = g
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Q&64 != 0 {
		c = g
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	t = R - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t != 0 {
		c = g
		goto b
	}
	Fn9438(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = g
b:
	m.G0 = d + 16
	return c
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	c = ac
	goto b
a:
	return 0
e:
	p = Fn12180(m, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = Fn12606(m, 1111, 0, d+8, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		goto i
	}
	Fn12184(m, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = -1
j:
	O = Fn12719(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 0 <= O|s {
		goto g
	}
	goto f
i:
	h = 0
	if l0 == h {
		l = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		l = h
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)+8))
	l = D
c:
	if l != 0 {
		goto k
	}
	r = h
l:
	G = Fn1616(m, n, k, l0, l2, h, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn12597(m, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn12596(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = G | I | K
	goto j
k:
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = F
	goto l
h:
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(o+T)+16)) = uint8(u)
	b = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b == u {
		c = g
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(U) <= uint32(e) {
		goto m
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V&64 != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W != 1 {
		goto d
	}
	j = Fn9490(m, b, 1, e, 24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Y & -513
	c = j
	goto b
m:
	c = b
	goto b
d:
	f = Fn9485(m, e&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) < uint32(v) {
		goto n
	}
	w = v
o:
	x = w + 1
	if x != 0 {
		goto p
	}
q:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aa&64 != 0 {
		c = f
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab - 1
	c = f
	goto b
n:
	w = e
	goto o
p:
	y = 16
	base.MemoryCopy(m, f+y, b+y, x)
	goto q
}
func Fn1711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, u, b, v, w, x, i, j, y, z, A, B, c, k, C, D int32
	var E, F, l, G, n, H, I, J, o, p, K, g, q, L, r, s int32
	var N, h, O, P, d, e, Q, t, R int32
	f = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	i = 16
	*(*int32)(unsafe.Add(a, uint32(b+i))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if w == 8 {
		goto c
	}
	j = f
d:
	y = Fn9561(m, v, j, 9287403, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	c = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if c == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if n != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	if o != 0 {
		q = o
		goto h
	}
	p = Fn9266(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = p
	g = p
i:
	if g == 0 {
		goto b
	}
	q = g
h:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	r = L
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s != 0 {
		goto l
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = Fn1712(m, c, N, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P != 0 {
		goto n
	}
o:
	if h == 0 {
		goto p
	}
	d = Fn27955(m, h)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(R)
b:
	m.G0 = b + 48
	return
c:
	j = l0 + i
	goto d
a:
	return
e:
	k = 0
	Fn11869(m, k, 8490925, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if F == 8 {
		goto s
	}
	l = 2
t:
	Fn9538(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
s:
	l = 1
	goto t
g:
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	I = Fn11503(m, n, 8435288, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = I
	goto i
j:
	r = -1
	goto k
l:
	if c == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
u:
	goto m
n:
	if c == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
v:
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	base.MemoryCopy(m, t, h, d)
	goto r
}
func Fn1829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, D, E, b, F, ah, ai, aj, q, aU, ak, al, am, G, an, ao int32
	var ap, H, d, I, e, J, aV, aW, K, aq, ar, as, r, s, aX, aY int32
	var aZ, at, au, L, f, N, g, O, a0, a1, P, av, aw, ax, t, u int32
	var a2, a3, a4, ay, az, Q, h, R, i, S, a5, a6, T, aA, aB, aC int32
	var v, w, a7, a8, a9, aD, aE, U, j, V, k, W, ba, bb, X, aF int32
	var aG, aH, x, y, bc, bd, be, aI, aJ, Y, l, Z, n, aa, bf, bg int32
	var ab, aK, aL, aM, z, A, bh, bi, bj, aN, aO, aP, ac, o, ad, p int32
	var ae, bk, bl, af, aQ, aR, aS, B, C, bm, bn, bo, bp, bq, br, c int32
	var bs, aT int32
	ag = 2
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E == 0 {
		c = ag
		goto a
	}
	b = D + 16
	F = 0 - E
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ai = ah - 9
	if int32(1)<<(uint(ai)%32)&8388631 != 0 {
		goto l
	}
	aj = 0
m:
	if aj == 0 {
		goto n
	}
	al = 1
	am = F + al
	if am != 0 {
		b = b + al
		F = am
		goto k
	}
	c = ag
a:
	Fn11796(m, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	aT = 0
o:
	return aT
p:
	G = 2
	switch q - F {
	case 0:
		c = G
		goto a
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	default:
	}
b:
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	if bp != 0 {
		aT = 0
		goto o
	}
	if l1&268435456 != 0 {
		goto v
	}
	Fn11796(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto i
	}
	if l1&134217728 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	return 0
j:
	goto p
l:
	aj = base.B2i32(uint32(ai) <= 23)
	goto m
n:
	q = 0
x:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q+(D+E+15)))))
	ak = aU - 9
	if 23 < uint32(ak) {
		goto j
	}
	if int32(1)<<(uint(ak)%32)&8388631 == 0 {
		goto j
	}
	q = q - 1
	goto x
y:
	c = 2
	goto a
z:
	aN = 8633733
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aO != 0 {
		goto A
	}
	aS = aN
B:
	B = aS
	C = 0
c:
	bm = Fn27806(m, C)
	a = m.M
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bo = Fn27806(m, bn)
	a = m.M
	if bm-bo == 0 {
		c = G
		goto a
	}
	goto b
t:
	aI = 8779819
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aJ != 0 {
		goto C
	}
	aM = aI
D:
	z = aM
	A = 0
d:
	bh = Fn27806(m, A)
	a = m.M
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bj = Fn27806(m, bi)
	a = m.M
	if bh-bj != 0 {
		goto b
	}
	c = 3
	goto a
u:
	aD = 8799752
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aE != 0 {
		goto E
	}
	aH = aD
F:
	x = aH
	y = 0
e:
	bc = Fn27806(m, y)
	a = m.M
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	be = Fn27806(m, bd)
	a = m.M
	if bc-be != 0 {
		goto b
	}
	c = G
	goto a
s:
	at = 8537793
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if au != 0 {
		goto G
	}
	ax = at
H:
	t = ax
	u = 0
f:
	a2 = Fn27806(m, u)
	a = m.M
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	a4 = Fn27806(m, a3)
	a = m.M
	if a2-a4 == 0 {
		c = 3
		goto a
	}
	ay = 8770542
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az != 0 {
		goto I
	}
	aC = ay
J:
	v = aC
	w = 0
g:
	a7 = Fn27806(m, w)
	a = m.M
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	a9 = Fn27806(m, a8)
	a = m.M
	if a7-a9 != 0 {
		goto b
	}
	c = 2
	goto a
r:
	an = 8673057
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ao != 0 {
		goto K
	}
	as = an
L:
	r = as
	s = 0
h:
	aX = Fn27806(m, s)
	a = m.M
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aZ = Fn27806(m, aY)
	a = m.M
	if aX-aZ != 0 {
		goto z
	}
	c = 3
	goto a
q:
	switch ah - 48 {
	case 0:
		goto y
	case 1:
		c = 3
		goto a
	default:
		goto b
	}
K:
	ap = 1
	H = b + ap
	d = an
	I = ap
	e = ao
M:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if J == 0 {
		r = d
		s = e
		goto h
	}
	if I == 0 {
		r = d
		s = e
		goto h
	}
	if e != J {
		goto N
	}
O:
	K = 1
	aq = d + K
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ar != 0 {
		H = H + K
		d = aq
		I = I - K
		e = ar
		goto M
	}
	as = aq
	goto L
N:
	aV = Fn27806(m, e)
	a = m.M
	aW = Fn27806(m, J)
	a = m.M
	if aV != aW {
		r = d
		s = e
		goto h
	}
	goto O
G:
	L = b + 1
	f = at
	N = 2
	g = au
P:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if O == 0 {
		t = f
		u = g
		goto f
	}
	if N == 0 {
		t = f
		u = g
		goto f
	}
	if g != O {
		goto Q
	}
R:
	P = 1
	av = f + P
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aw != 0 {
		L = L + P
		f = av
		N = N - P
		g = aw
		goto P
	}
	ax = av
	goto H
Q:
	a0 = Fn27806(m, g)
	a = m.M
	a1 = Fn27806(m, O)
	a = m.M
	if a0 != a1 {
		t = f
		u = g
		goto f
	}
	goto R
I:
	Q = b + 1
	h = ay
	R = 2
	i = az
S:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if S == 0 {
		v = h
		w = i
		goto g
	}
	if R == 0 {
		v = h
		w = i
		goto g
	}
	if i != S {
		goto T
	}
U:
	T = 1
	aA = h + T
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aB != 0 {
		Q = Q + T
		h = aA
		R = R - T
		i = aB
		goto S
	}
	aC = aA
	goto J
T:
	a5 = Fn27806(m, i)
	a = m.M
	a6 = Fn27806(m, S)
	a = m.M
	if a5 != a6 {
		v = h
		w = i
		goto g
	}
	goto U
E:
	U = b + 1
	j = aD
	V = 4
	k = aE
V:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W == 0 {
		x = j
		y = k
		goto e
	}
	if V == 0 {
		x = j
		y = k
		goto e
	}
	if k != W {
		goto W
	}
X:
	X = 1
	aF = j + X
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aG != 0 {
		U = U + X
		j = aF
		V = V - X
		k = aG
		goto V
	}
	aH = aF
	goto F
W:
	ba = Fn27806(m, k)
	a = m.M
	bb = Fn27806(m, W)
	a = m.M
	if ba != bb {
		x = j
		y = k
		goto e
	}
	goto X
C:
	Y = b + 1
	l = aI
	Z = 3
	n = aJ
Y:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa == 0 {
		z = l
		A = n
		goto d
	}
	if Z == 0 {
		z = l
		A = n
		goto d
	}
	if n != aa {
		goto Z
	}
aa:
	ab = 1
	aK = l + ab
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aL != 0 {
		Y = Y + ab
		l = aK
		Z = Z - ab
		n = aL
		goto Y
	}
	aM = aK
	goto D
Z:
	bf = Fn27806(m, n)
	a = m.M
	bg = Fn27806(m, aa)
	a = m.M
	if bf != bg {
		z = l
		A = n
		goto d
	}
	goto aa
A:
	aP = 1
	ac = b + aP
	o = aN
	ad = aP
	p = aO
ab:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ae == 0 {
		B = o
		C = p
		goto c
	}
	if ad == 0 {
		B = o
		C = p
		goto c
	}
	if p != ae {
		goto ac
	}
ad:
	af = 1
	aQ = o + af
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aR != 0 {
		ac = ac + af
		o = aQ
		ad = ad - af
		p = aR
		goto ab
	}
	aS = aQ
	goto B
ac:
	bk = Fn27806(m, p)
	a = m.M
	bl = Fn27806(m, ae)
	a = m.M
	if bk != bl {
		B = o
		C = p
		goto c
	}
	goto ad
v:
	Fn11796(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		return -1
	}
i:
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	return 0
}
func Fn1988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var q, b, g, r, h, s, i, t, j, u, v, w, x, y, k, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, d, V, W, l, e, X, n, c, Y, Z, o, aa int32
	var ab, ac, ad, p, ae, f int32
	q = m.G0
	b = q - 16
	m.G0 = b
	g = Fn2046(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g == -1 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(g)
	h = Fn2046(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if h == -1 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(h)
	i = Fn2046(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	j = Fn2046(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if j == -1 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(j)
	v = *(*int32)(unsafe.Add(a, uint32(b)+11))
	if v != 3302503 {
		goto a
	}
	w = Fn2048(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	k = 1
	if uint32(k) < uint32(y-k) {
		goto a
	}
	z = Fn2048(m, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto a
	}
	B = Fn2048(m, l2, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto a
	}
	D = Fn2048(m, l3, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(F-4097) < 4294963263 {
		goto a
	}
	G = Fn2048(m, l5, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 1 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 3 < uint32(I-1) {
		goto a
	}
	J = Fn2048(m, l6, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 1 {
		goto a
	}
	L = Fn2048(m, l7, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 1 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l5)))
	switch O - 2 {
	case 0, 2:
		goto f
	default:
		f = 1
	}
d:
	m.G0 = b + 16
	return f
e:
	*(*int32)(unsafe.Add(a, uint32(l8))) = e
	f = 1
	goto d
a:
	f = 0
	goto d
b:
	return 0
f:
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	Q = *(*int32)(unsafe.Add(a, uint32(l7)))
	R = Fn2084(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l7)))
	U = *(*int32)(unsafe.Add(a, uint32(l6)))
	d = T * U
	V = Fn2084(m, 8, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto a
	}
	l = d << 3
	if l <= 0 {
		goto a
	}
	e = Fn9498(m, l, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if e == 0 {
		f = 0
		goto d
	}
	if d <= 0 {
		goto e
	}
	n = d
	c = e
g:
	Y = Fn2050(m, c, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 1 {
		goto c
	}
	o = c + 4
	aa = Fn2050(m, o, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac < 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 2147483646 < uint32(ad) {
		goto c
	}
	p = n - 1
	if p != 0 {
		n = p
		c = c + 8
		goto g
	}
	goto e
h:
	Fn9438(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
c:
	goto h
}
func Fn2358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, L, i, N, O, x, y, P, q, z, A, Q, r, j, R, B int32
	var S, k, C, d, f, s, D, E, l, T, F, U, V, W, n, X int32
	var G, Y, Z, aa, b, o, t, H, h, ab, ac, u, v, ad, I, w int32
	var ae, J, p, g, K, af, ag, ah, ai, aj, ak, al, am, c int32
	e = 0
	L = m.G0
	i = L - 16
	m.G0 = i
	N = Fn9151(m, l1, i+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		c = e
		goto b
	}
	x = 46
	y = Fn27947(m, l0, x)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if P == x {
		goto e
	}
	q = 0
f:
	if q == 0 {
		c = e
		goto b
	}
	z = 46
	A = Fn27947(m, q+1, z)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Q == z {
		goto g
	}
	r = 0
h:
	if r == 0 {
		c = e
		goto b
	}
	j = r + 1
	R = Fn27950(m, j, 9224809)
	a = m.M
	B = R + j
	S = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if S != 0 {
		goto i
	}
	k = 0
j:
	if k == 0 {
		c = e
		goto b
	}
	C = k + 1
	d = Fn27955(m, C)
	a = m.M
	f = k - j
	if 63 < uint32(f) {
		c = e
		goto b
	}
	if 63 < uint32(d) {
		c = e
		goto b
	}
	s = 1
	D = f + s
	E = d + s
	if l2 == 0 {
		goto k
	}
	n = Fn9436(m, 156)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	G = Fn9436(m, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = G
	Z = Fn9436(m, D)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = n
	o = G
	t = n + 8
	H = s
	h = Z
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if d != 0 {
		goto m
	}
n:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(ab)
	if f != 0 {
		goto o
	}
p:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(f+h))) = uint8(ac)
	u = Fn27810(m, o)
	a = m.M
	if u == -1 {
		goto d
	}
	v = Fn27810(m, h)
	a = m.M
	if v == -1 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[17]))))
	if uint32(ad) < 216 {
		goto q
	}
d:
	*(*int32)(unsafe.Add(a, _consts[18])) = 28
	g = -1
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g == -1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	al = Fn9150(m, 20813816, b, l2, 1, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = al
b:
	m.G0 = i + 16
	return c
a:
	return 0
e:
	q = y
	goto f
g:
	r = A
	goto h
i:
	k = B
	goto j
k:
	l = Fn9469(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	F = Fn9485(m, E)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	V = Fn9485(m, D)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = l
	o = F
	t = l + 8
	H = 0
	h = V
	goto l
m:
	base.MemoryCopy(m, o, C, d)
	goto n
o:
	base.MemoryCopy(m, h, j, f)
	goto p
q:
	I = 1
	w = u<<(uint(I)%32) | v<<16 | I
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[17]))))
	J = ae - 202
	if 8 < uint32(J) {
		goto s
	}
	if int32(1)<<(uint(J)%32)&263 == 0 {
		goto t
	}
	p = Fn27977(m, 8)
	a = m.M
	if p == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = w
	g = p
	goto c
s:
	g = w
	goto c
t:
	g = w
	goto c
u:
	g = -1
	goto c
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l2 != 0 {
		goto v
	}
	Fn9438(m, K)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn9438(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = 0
	goto b
v:
	Fn27978(m, K)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn27978(m, af)
	a = m.M
	Fn27978(m, b)
	a = m.M
	c = 0
	goto b
}
func Fn3040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, f, u, g, v, w, x, y, h, i, j, z, A, k, B int32
	var e, C, D, E, F, G, H, I, l, n, o, J, K, L, c, N int32
	var O, p, q, r, s, P, Q, R, t, S int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = l1
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if f != 10 {
		goto g
	}
	Fn3067(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = Fn3066(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+52))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = x
	return 1
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 2136
	return 1
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = 12
	r = p - q
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(p-8)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+51)) = uint8(t)
	return t
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O == 0 {
		goto b
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn3067(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
h:
	c = 3
	goto c
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L == 0 {
		goto b
	}
	goto d
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = l - 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l-8)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = K
	return 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch k - 43 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto e
	case 19:
		c = 2
		goto c
	default:
	}
	switch k - 124 {
	case 0:
		goto l
	default:
		goto e
	case 2:
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = h - 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	A = *(*int32)(unsafe.Add(a, uint32(h-8)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
	return 1
g:
	switch f - 12 {
	case 0:
		goto k
	default:
		goto i
	case 8:
		goto j
	case 16:
		goto n
	}
a:
	return 0
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn3113(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if G != 12 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H != 124 {
		goto b
	}
	Fn3067(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = 5
	goto c
m:
	c = 4
	goto c
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+52))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = E
	return 1
}
func Fn3604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, g, k, l, A, n, h, o, p, q, B, r, s, t, u, C int32
	var v, c, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, d, ab, i, e, f, ac, w int32
	var ad, j, b, ae, af, ag, ah, ai, aj, ak, al, x, am, an, y, ao int32
	var ap, aq int64
	z = m.G0
	g = z - 16
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(k) {
		goto f
	}
	if k == 0 {
		goto d
	}
	h = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o == 6 {
		goto g
	}
	p = 1
	if o == p {
		goto d
	}
	q = Fn9542(m, h, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if q != 0 {
		j = q
		goto e
	}
	r = 9
	s = h
	t = p
	u = 5
h:
	Fn9525(m, r, t, 0, u, s)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
c:
	m.G0 = g + 16
	return
e:
	b = Fn9461(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(af)
	ap = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ag)
	ah = Fn11407(m, b, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if am&64 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	y = an - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto c
	}
j:
	Fn9438(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto c
d:
	c = *(*int32)(unsafe.Add(a, _consts[22]))
	D = 22737260
	E = *(*int32)(unsafe.Add(a, _consts[23]))
	if c == E {
		d = D
		goto a
	}
	F = 22737148
	G = *(*int32)(unsafe.Add(a, _consts[24]))
	if c == G {
		d = F
		goto a
	}
	H = 22737176
	I = *(*int32)(unsafe.Add(a, _consts[25]))
	if c == I {
		d = H
		goto a
	}
	J = 22737288
	K = *(*int32)(unsafe.Add(a, _consts[26]))
	if c == K {
		d = J
		goto a
	}
	L = 22737316
	N = *(*int32)(unsafe.Add(a, _consts[27]))
	if c == N {
		d = L
		goto a
	}
	O = 22737120
	P = *(*int32)(unsafe.Add(a, _consts[28]))
	if c == P {
		d = O
		goto a
	}
	Q = 22737092
	R = *(*int32)(unsafe.Add(a, _consts[29]))
	if c == R {
		d = Q
		goto a
	}
	S = 22737232
	T = *(*int32)(unsafe.Add(a, _consts[30]))
	if c == T {
		d = S
		goto a
	}
	U = 22737400
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	if c == V {
		d = U
		goto a
	}
	W = 22737344
	X = *(*int32)(unsafe.Add(a, _consts[32]))
	if c == X {
		d = W
		goto a
	}
	Y = 22737372
	Z = *(*int32)(unsafe.Add(a, _consts[33]))
	if c == Z {
		d = Y
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[34]))
	if aa != c {
		i = 9355702
		goto k
	}
	d = 22737204
a:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ab
k:
	e = Fn27955(m, i)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	w = f + 16
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(ad)
	goto c
g:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v != 0 {
		j = v
		goto e
	}
	goto d
f:
	l = 1
	Fn9524(m, 0, l)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		n = 0
		r = l
		s = n
		t = 0
		u = n
		goto h
	}
b:
	return
l:
	base.MemoryCopy(m, w, i, e)
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 16
	Fn9533(m, 1, 8683579, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ak&64 != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	x = al - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x == 0 {
		goto j
	}
	goto c
	goto c
}
func Fn3759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, h, w, x, i, y, p, e, j, k, l, q, r, s, z, A int32
	var B, J, C, t, D, E, F, b, f, g, G, c, d, n, H, I int32
	var u, o int32
	v = base.B2i32(l3 != 0)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = h + w
	i = x - 1
	if w < 2 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	y = l2 + l3<<2
	p = l2
	e = h
f:
	j = e + 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	l = k & 255
	if 0 <= k {
		goto g
	}
	q = -1
	if uint32(l-254) < 2 {
		goto h
	}
	if l == 128 {
		goto i
	}
	r = e + 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 189 < uint32((s-65)&255) {
		goto j
	}
	if uint32(k) < 4294967239 {
		goto k
	}
	if uint32(s) < 161 {
		C = 0
		goto l
	}
	z = 22314288
	A = 188
	B = -37734
m:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(B+(z+l*A+s<<1)))))
	C = J
l:
	t = C & 65535
	if t != 0 {
		goto n
	}
	D = j
o:
	if k == -55 {
		goto p
	}
	E = r
q:
	if t != 0 {
		goto r
	}
	F = -1
s:
	b = E
	f = F
a:
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	g = p + 4
	G = base.B2i32(uint32(g) < uint32(y))
	if uint32(i) <= uint32(b) {
		c = g
		d = b
		n = G
		goto b
	}
	if uint32(g) < uint32(y) {
		p = g
		e = b
		goto f
	}
	c = g
	d = b
	n = G
b:
	if d != i {
		goto t
	}
	if n == 0 {
		goto u
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if H < 0 {
		goto v
	}
	I = H & 255
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	u = c + 4
	o = x
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - o + 1
	return (u - l2) >> 2
d:
	c = l2
	d = h
	n = v
	goto b
e:
	c = l2
	d = h
	n = v
	goto b
g:
	b = j
	f = l
	goto a
h:
	b = j
	f = q
	goto a
i:
	b = j
	f = q
	goto a
j:
	b = r
	f = q
	goto a
k:
	z = 22287680
	A = 380
	B = -49150
	goto m
n:
	D = r
	goto o
p:
	E = D
	goto q
r:
	F = t
	goto s
t:
	u = c
	o = d
	goto c
u:
	u = c
	o = d
	goto c
v:
	I = -1
	goto w
}
func Fn3980(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, f, t, u, g, v, h, w, x, d, e, y int32
	var z, A, B, C, D, E, c, i, F, G, H, j, I, J, K, L int32
	var N, O, k, P, Q, R, S, T, l, U, V, W, X, Y, n, Z int32
	var aa, ab, ac, ad, o, ae, af, ag, ah, ai int32
	p = m.G0
	b = p - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	if r == 8 {
		goto d
	}
	f = 0
e:
	t = Fn9561(m, q, f, 8719011, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g <= 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(B) <= 1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(j)+856))
	J = *(*int32)(unsafe.Add(a, uint32(I)+52))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, j, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if v == 8 {
		goto k
	}
	h = 2
l:
	Fn9533(m, h, 9211844, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
k:
	h = 1
	goto l
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Fn11869(m, 0, 8914978, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if N&1 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(k)+856))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+68))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(l)+856))
	V = *(*int32)(unsafe.Add(a, uint32(U)+76))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+856))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+68))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+856))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn4094(m, W, ab, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, b, t, u, v, w, i, x, y, z, j, A, B, C, D int32
	var f, E, g, F, d, G, H, I, k, J, K, L, l, N, O, P int32
	var n, Q, o, R, h, S, T, p, U, V, e, W, X, Y, q, Z int32
	var r, aa, ab, ac, ad, ae int32
	_, _ = y, ab
	s = m.G0
	c = s - 256
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	if t != 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u != l0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		goto b
	}
	if uint32(l1) < 4 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	i = Fn27036(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn27037(m, i, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn27978(m, i)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto j
	}
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	if B != 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C != l0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	f = Fn27096(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	if f == 0 {
		goto c
	}
	g = f
l:
	if g == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d = F
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn27076(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	switch d - 3 {
	case 0:
		goto f
	case 1, 5:
		goto o
	default:
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	h = Fn27096(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	if h != 0 {
		g = h
		goto l
	}
c:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+51)) = uint8(T)
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto d
	}
	if l1&2 == 0 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if U&1 == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn27104(m, V, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if e != 0 {
		goto p
	}
q:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(ae)
d:
	m.G0 = c + 256
	return
a:
	return
j:
	Fn27076(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto k
m:
	d = 7
	goto n
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	l = Fn27108(m, L, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 < l {
		goto h
	}
	o = l
r:
	if o < -1 {
		goto c
	}
	goto g
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 4 {
		goto s
	}
	k = 0
t:
	J = Fn27099(m, I, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 0 {
		goto c
	}
	if d != 8 {
		goto g
	}
	goto f
s:
	k = 9067535
	goto t
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn27978(m, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	n = Fn27108(m, P, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 < n {
		goto h
	}
	o = n
	goto r
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if X == 0 {
		goto i
	}
	if e == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+28))
	q = Y
v:
	if q != 1 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = Fn27955(m, r)
	a = m.M
	ab = Fn11310(m, Z, r, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	Fn27076(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto q
u:
	q = 7
	goto v
}
func Fn4505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, i, j, p, q, r, s, t, u, v, w, k, x, y int32
	var z, A, l, B, C, D, E, F, c, G, d, e, H, I, J, g int32
	var n, f, K, L, N, O int32
	var P int64
	h = 0
	o = m.G0
	b = o - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8675452
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i-8)))
	p = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if p == h {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+60))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+56))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 108
	v = Fn9560(m, u, 8703647, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	P = int64(*(*int32)(unsafe.Add(a, uint32(b)+84)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = A & 2
	B = Fn20044(m, k, x, y, z, P, int32(uint32(l)>>1), b+76)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	c = Fn9458(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	if e == d {
		g = d
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if I == 0 {
		g = d
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	g = J
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if l != 0 {
		goto f
	}
	n = 8990680
g:
	f = Fn9228(m, 22761688, c, 0, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 112
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
e:
	D = Fn19928(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	Fn11863(m, 2, 8577186, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	n = 8993328
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	N = int32(*(*uint16)(unsafe.Add(a, uint32(f)+64)))
	O = N | 16
	*(*uint16)(unsafe.Add(a, uint32(f)+64)) = uint16(O)
	goto b
}
func Fn4580(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, D, b, E, F, G, H, l, I, n, J, o, h, K, L, p int32
	var q, N, r, s, t, u, O, P, Q, v, w, R, i, S, x, y int32
	var T, U, j, z, f, A, g, V, W, X, c, d, e, Y, B, Z int32
	var C, aa int32
	k = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	G = Fn9556(m, E, 8556645, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	v = *(*int32)(unsafe.Add(a, uint32(Q-16)))
	if v != 0 {
		j = v
		goto d
	}
	w = 0
	Fn11869(m, w, 8915501, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	C = 0
	Fn11869(m, C, 8479551, C)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = 0
	if j == f {
		c = f
		goto c
	}
	if z == 0 {
		c = f
		goto c
	}
	A = j + 580
i:
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	if g == 0 {
		c = f
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = Fn27948(m, V, z)
	a = m.M
	if W != 0 {
		A = g
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = X
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto g
	}
	d = Fn27955(m, c)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	B = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+B))) = uint8(Z)
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i + 16
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	x = *(*int32)(unsafe.Add(a, _consts[38]))
	y = 0
	Fn8924(m, y, 8192, 8910371, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(x-16)))
	j = U
	goto d
a:
	return
f:
	l = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != l {
		goto l
	}
	h = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto m
	}
	p = 1
	q = Fn9542(m, h, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q != 0 {
		i = q
		goto e
	}
	r = h
	s = 9
	t = p
	u = 4
n:
	Fn9525(m, s, t, 0, u, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
l:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	r = o
	s = l
	t = k
	u = o
	goto n
m:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	i = L
	goto e
j:
	base.MemoryCopy(m, B, c, d)
	goto k
}
func Fn4601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, e, o, B, p, C, g, b, h, D, E, q, F, r, G, i int32
	var j, k, H, s, I, l, J, K, L, n, t, u, c, N, O, P int32
	var v, Q, R, S, f, T, w, U, x, V, W, X, y, z, d int32
	A = m.G0
	e = A - 16
	m.G0 = e
	if 0 <= l2 {
		goto d
	}
	if l3 != 0 {
		goto d
	}
	o = 0
	Fn9533(m, 2, 9211118, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = o
b:
	m.G0 = e + 16
	return d
d:
	if l4&3 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if b == 0 {
		goto g
	}
	if l3 == 0 {
		goto h
	}
	i = 0
	j = g - 8
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k < i {
		d = i
		goto b
	}
	if b == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	s = H
j:
	if s <= k {
		d = i
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	l = k
k:
	J = Fn11253(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	if b == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = L
m:
	if n <= 0 {
		d = 1
		goto b
	}
	t = l4 & 1
	u = l4 & 2
	c = 0
n:
	N = Fn27123(m, b, l, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto o
	}
	f = Fn27121(m, b, l, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	w = Fn27955(m, f)
	a = m.M
	if u != 0 {
		goto p
	}
e:
	if t == 0 {
		goto c
	}
	x = Fn27114(m, b, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn27955(m, x)
	a = m.M
	Fn9578(m, l0, x, W, f, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	y = 1
	z = c + y
	if n != z {
		c = z
		goto n
	}
	d = y
	goto b
a:
	return 0
f:
	p = 0
	Fn9533(m, 3, 9089417, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = p
	goto b
g:
	h = 0
	Fn11869(m, h, 8915411, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = h
	goto b
h:
	if b == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	q = E
r:
	if q <= l2 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g-8))) = l2
	l = l2
	goto k
q:
	q = 0
	goto r
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	r = 0
	Fn8924(m, r, 2, 8953259, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = r
	goto b
i:
	s = 0
	goto j
l:
	n = 0
	goto m
o:
	if u != 0 {
		goto t
	}
u:
	if t == 0 {
		goto c
	}
	v = Fn27114(m, b, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn27955(m, v)
	a = m.M
	Fn9573(m, l0, v, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
t:
	Fn9581(m, l0, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto u
p:
	Fn9585(m, l0, c, f, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4701(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, p, b, q, r, s, t, u, v, w, e, h, x, y, c, z int32
	var i, A, B, C, j, k, D, f, E, d, F, G, H, l, I, J int32
	var K, L, n, o, N, O, P int32
	g = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	q = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if q != 1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[41]))
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	if r|s&8 == 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 35
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	v = Fn9556(m, u, 9287410, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if h == 0 {
		goto h
	}
i:
	c = Fn4699(m, e, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	if j != 0 {
		f = j
		goto d
	}
	k = Fn9266(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = k
	f = k
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = Fn9264(m, c+16, E, 8, 0, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	l = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto e
	}
	Fn9438(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	if d == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	L = K | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(L)
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
c:
	m.G0 = b + 48
	return
b:
	O = *(*int32)(unsafe.Add(a, _consts[40]))
	m.T0[O].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
f:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if t&8 != 0 {
		goto b
	}
	goto g
a:
	return
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if x == 47 {
		goto b
	}
	y = Fn27963(m, e+16, 9214126)
	a = m.M
	if y != 0 {
		goto b
	}
	goto i
j:
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	B = Fn11503(m, i, 8435288, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn4760(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, b, r, s, t, h, u, v, d, e, w, i, x, y, z int32
	var A, B, j, C, D, f, E, F, G, k, H, l, n, o, I, J int32
	var K, L, N, O, P, p, Q, R, S, T, U, V, q, W, X, Y int32
	var Z, aa, ab int32
	_, _, _, _, _, _ = x, C, O, R, W, aa
	g = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -16
	s = Fn9560(m, r, 9286849, c+-32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	d = h - v
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if z != 1 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+228)))
	if A&128 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[46]))
	j = 0
	C = Fn10001(m, B, j, 8402162, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, _consts[44]))
	i = 0
	x = Fn10001(m, w, i, 8490495, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 18 < uint32(f) {
		goto d
	}
	if int32(1)<<(uint(f)%32)&458782 == 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+229)))
	if E&1 != 0 {
		goto f
	}
	l = e
	n = f
g:
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = n
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(o)+228)))
	J = I | 2
	*(*uint16)(unsafe.Add(a, uint32(o)+228)) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, _consts[47])) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[48])) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = Fn4818(m, N, c+-8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Q = *(*int32)(unsafe.Add(a, _consts[49]))
	R = Fn10001(m, Q, 0, 8580213, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9438(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
h:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[49]))
	aa = Fn10001(m, Z, 0, 8787063, c+-48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
d:
	V = *(*int32)(unsafe.Add(a, _consts[46]))
	q = 0
	W = Fn10001(m, V, q, 8930757, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	F = Fn4880(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if F == -1 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = k
	n = H
	goto g
}
func Fn4799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, K, p, L, N, c, e, O, q, P, Q, R, S, T int32
	var U, r, V, W, X, Y, s, Z, aa, t, ab, ac, u, h, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, v, an, d, w, ao, ap, i, j int32
	var aq, x, k, y, f, g, ar, z, as, at, A, l, B, n, o, C int32
	var D, au, E, av, F, aw, ax, G, ay, az, aA, aB, aC, aD, H, aE int32
	var aF, aG, aH, aI int32
	_, _, _, _, _, _, _ = P, V, Z, ak, ao, aC, aF
	I = m.G0
	b = I - 32
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(p)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	c = p - N
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if R != 1 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+88))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+228)))
	if T&128 != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[44]))
	r = 0
	V = Fn10001(m, U, r, 8401616, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
g:
	Fn9523(m)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto b
	}
a:
	return
h:
	O = *(*int32)(unsafe.Add(a, _consts[44]))
	q = 0
	P = Fn10001(m, O, q, 8490946, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
d:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e)+106)))
	if X&32 != 0 {
		goto i
	}
	t = e + 24
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ab != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+16))
	u = base.B2i32(ac != 0)
k:
	if u != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	Y = *(*int32)(unsafe.Add(a, _consts[44]))
	s = 0
	Z = Fn10001(m, Y, s, 8994788, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
j:
	u = 1
	goto k
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h)+107)))
	if ad&1 != 0 {
		goto m
	}
	D = h
n:
	Fn4812(m, D+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(E)+106)))
	F = 2
	aw = av | F
	*(*uint16)(unsafe.Add(a, uint32(E)+106)) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(ax)+88))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(G)+228)))
	az = ay | F
	*(*uint16)(unsafe.Add(a, uint32(G)+228)) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	aC = Fn4818(m, aB, b+28)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if H != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
m:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	af = Fn4880(m, b+28)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = am + 36
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(an)+48))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		goto q
	}
	i = w
r:
	j = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(j+(aq|i)<<2)))
	if x == -1 {
		goto s
	}
	k = x + j
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if y == d {
		n = k
		goto e
	}
	f = k
	g = y
t:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ar != i {
		goto c
	}
	if g == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != as {
		goto c
	}
	at = Fn27942(m, g+16, d+16, z)
	a = m.M
	if at == 0 {
		n = f
		goto e
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A == -1 {
		goto u
	}
	l = A + j
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if B != d {
		f = l
		g = B
		goto t
	}
	n = l
e:
	o = n
f:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	D = C
	goto n
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[49]))
	ak = Fn10001(m, aj, 0, 8787063, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
q:
	ao = Fn11765(m, d)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = ap
	goto r
s:
	o = 0
	goto f
u:
	o = 0
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	aE = *(*int32)(unsafe.Add(a, _consts[49]))
	aF = Fn10001(m, aE, 0, 8580213, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9438(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, c, w, x, d, y, k, z, l, A, n, B, o, p, q, C int32
	var r, D, E, F, G, H, I, s, t, g, f, J, K, e, L, N int32
	var u, O, b, h, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, i, ac, ad, j int32
	_, _, _ = G, W, ac
	v = m.G0
	c = v - 16
	m.G0 = c
	w = Fn4882(m, l0, l2, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		j = -1
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	if k&128 != 0 {
		goto f
	}
	Fn9438(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = 0
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	B = n << 25 >> 31 & 48
	*(*uint8)(unsafe.Add(a, uint32(l1)+96)) = uint8(B)
	o = n
g:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = p
	q = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = q
	C = o | q
	*(*uint16)(unsafe.Add(a, uint32(l1)+106)) = uint16(C)
	r = Fn9183(m, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = r
	if r == 0 {
		goto h
	}
	G = Fn4873(m, l0, 0, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if I == 0 {
		b = l0
		goto b
	}
	s = l0
	t = l0
i:
	g = 0
	f = Fn4870(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f == 0 {
		b = g
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if K == 0 {
		goto j
	}
	e = Fn4870(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		b = g
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if N == 0 {
		goto k
	}
	u = Fn4870(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u != e {
		s = e
		t = u
		goto i
	}
	b = g
b:
	if b != 0 {
		goto l
	}
	h = l0
m:
	P = Fn4871(m, h, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = Fn9253(m, P, R, S, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		j = 0
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	W = Fn9230(m, V, 3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab + i
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z + i
	ac = Fn11843(m, l2, 4096, 9279209, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
n:
	j = -1
d:
	m.G0 = c + 16
	return j
a:
	return 0
e:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	o = y
	goto g
f:
	Fn27978(m, d)
	a = m.M
	goto c
h:
	E = Fn9494(m, 8831182)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	goto n
j:
	b = f
	goto b
k:
	b = e
	goto b
l:
	h = b
	goto m
}
func Fn5000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, y, e, k, z, l, A, B, h, C, D, n, o, E, p, q int32
	var r, s, F, c, b, G, H, d, I, f, J, t, K, L, g, N int32
	var u, O, P, v, Q, w, R int32
	var S, i, x int64
	j = 0
	y = m.G0
	e = y - 16
	m.G0 = e
	k = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != k {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto f
	}
	n = 1
	o = Fn9542(m, h, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o != 0 {
		c = o
		goto c
	}
	p = h
	q = 9
	r = n
	s = 4
g:
	Fn9525(m, q, r, 0, s, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(b) <= 1 {
		goto h
	}
	d = Fn9485(m, b&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if b != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(J)
	S = *(*int64)(unsafe.Add(a, uint32(B-16)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = S
	t = e + 8
	if b < 2 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+4))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	g = b - 1
	i = base.I64_extend_i32_u(b) - 1
k:
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	u = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, 0, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	if P != 0 {
		goto d
	}
	if base.I64_extend_i32_s(u) != i {
		goto l
	}
m:
	x = i - 1
	if x != 0 {
		g = g - 1
		i = x
		goto k
	}
d:
	goto b
e:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		p = j
		q = k
		r = j
		s = 0
		goto g
	}
a:
	return
f:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	c = D
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
i:
	base.MemoryCopy(m, f, c+16, b)
	goto j
l:
	v = g + f
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = u + f
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Q)
	goto m
}
func Fn5427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, k, g, l, n, o, p, q, r, s, h, f, d, e, t int32
	var i, u, v, w, x, y, z, A, B, C, D, E, F, b int32
	var G float64
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	g = 2
	l = Fn9560(m, k, 8719175, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == -1 {
		b = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch o - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	default:
		b = g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	m.G0 = c + 16
	return
c:
	return
a:
	b = 4
	goto b
q:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	F = base.I32_div_u_s(E, int32(1000))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto a
p:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	D = base.I32_div_u_s(C, int32(1000))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto a
h:
	z = int32(*(*int16)(unsafe.Add(a, uint32(l3)+10)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto a
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+158)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto a
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+157)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto a
g:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+152))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto a
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+159)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto a
f:
	G = *(*float64)(unsafe.Add(a, uint32(l2)+32))
	*(*float64)(unsafe.Add(a, uint32(l1))) = G
	b = 5
	goto b
e:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	if f == 0 {
		goto s
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = Fn9485(m, d&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(i+d))) = uint8(u)
	b = 262
	goto b
r:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+92)))
	if s != 0 {
		goto v
	}
	h = 2
w:
	b = h
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	goto a
j:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto a
v:
	h = 3
	goto w
s:
	b = 1
	goto b
t:
	base.MemoryCopy(m, i, f+16, d)
	goto u
}
func Fn6065(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, e, o, x, y, p, z, h, A, B, C, D int32
	var E, F, G, H, c, i, I, f, j, J, g, K, k, l, L, n int32
	var d, N, q, O, r, P, Q, R, s, S, T int32
	_ = S
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if e == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if A == 1 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(h)+68))
	c = H
j:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if base.B2i32(2 <= uint32(i-63))&base.B2i32(i != 164) == 0 {
		goto k
	}
f:
	c = c + 28
	goto j
a:
	m.G0 = b + 16
	return
g:
	Fn9523(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto a
	}
b:
	return
h:
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	if o != 0 {
		goto l
	}
m:
	p = 0
	Fn11869(m, p, 8491073, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = *(*int32)(unsafe.Add(a, _consts[50]))
	if x == y {
		goto a
	}
	goto m
c:
	R = *(*int32)(unsafe.Add(a, _consts[50]))
	s = 0
	S = Fn10001(m, R, s, 8780831, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
e:
	if k&255 != 11 {
		d = 2
		goto d
	}
	l = 3
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(L)+8)))
	if n == 2 {
		d = l
		goto d
	}
	if n == 65 {
		d = l
		goto d
	}
	if n == 517 {
		d = l
		goto d
	}
	d = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if N == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	r = O - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if B&4 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = Fn9660(m, b, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == -1 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	k = F
	goto e
n:
	if i != 64 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if g&65280 == 0 {
		k = g
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	k = g
	goto e
k:
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if I == G+1 {
		goto n
	}
	goto f
	goto f
}
func Fn6278(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, K, f, r, L, s, N, t, u, n, O, P, v, w, Q, x int32
	var y, z, A, R, c, S, T, B, d, b, U, g, C, e, h, V int32
	var D, i, E, j, o, p, W, X, F, G, Y, k, H, I, Z, aa int32
	var ab, J, ac, ad, ae, af, l, ag, ah, ai int32
	_ = ae
	q = 0
	K = m.G0
	f = K - 16
	m.G0 = f
	r = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != r {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto g
	}
	v = 1
	w = Fn9542(m, n, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if w != 0 {
		c = w
		goto c
	}
	x = n
	y = 9
	z = v
	A = 4
h:
	Fn9525(m, y, z, 0, A, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
c:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	B = base.B2i32(T == 92)
	d = S - B
	b = Fn9485(m, d&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	C = c + 16
	e = C + B
	if d == g {
		i = g
		goto d
	}
	h = d
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h+(e-1)))))
	if 92 != V {
		goto j
	}
	i = e + h - 1
d:
	if i != 0 {
		goto k
	}
	k = q
l:
	H = d - k
	if H != 0 {
		goto m
	}
n:
	I = Fn9956(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aa&64 != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	J = ab - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto e
	}
	Fn9438(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	if I == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(u-16))) = I
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11796(m, l+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = c
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 != 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 262
	goto b
f:
	s = 1
	Fn9524(m, s, s)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		t = 0
		x = t
		y = r
		z = q
		A = t
		goto h
	}
a:
	return
g:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	c = P
	goto c
j:
	D = h - 1
	if D != 0 {
		h = D
		goto i
	}
	i = g
	goto d
k:
	E = b + 16
	j = i - C
	if j != 0 {
		goto q
	}
r:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(E+j))) = uint8(Y)
	k = j
	goto l
q:
	o = e
	p = E
s:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(X)
	F = 1
	G = o + F
	if uint32(G) < uint32(e+j) {
		o = G
		p = p + F
		goto s
	}
	goto r
m:
	base.MemoryCopy(m, b+k+16, k+e, H)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	ad = *(*int32)(unsafe.Add(a, _consts[50]))
	ae = Fn10001(m, ad, 0, 8440557, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 6
	goto b
}
func Fn6293(m *base.Module, l0 int32) {
	a := m.M
	var i, b, r, e, s, f, t, u, j, v, w, x, y, d, k, z int32
	var l, A, B, C, D, g, E, F, n, G, H, h, I, J, o, K int32
	var L, c, p, N, q, O, P, Q, R, S int32
	i = l0 - 16
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if b == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	switch r - 1 {
	case 0:
		goto i
	default:
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 7:
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	Fn11796(m, l0-32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn11595(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	q = N - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto c
	}
	if p&128 != 0 {
		goto n
	}
	Fn9438(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn9438(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if I&64 != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	o = J - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	if o != 0 {
		goto e
	}
	Fn9438(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	Fn9438(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if D&4 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if E&64 != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if n != 0 {
		goto f
	}
	Fn9438(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	Fn11569(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if y&1 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto d
	}
	if k&128 != 0 {
		goto o
	}
	Fn9438(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	Fn9438(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto g
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if s&4 == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if t&64 != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j != 0 {
		goto h
	}
	Fn9438(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
h:
	Fn11569(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	Fn9438(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	return
o:
	Fn27978(m, d)
	a = m.M
	Fn9438(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
n:
	Fn27978(m, c)
	a = m.M
	goto c
}
func Fn6383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, t, e, f, d, u, c, N, v, k, g, h, w, i, l int32
	var x, y, O, z, P, A, n, B, C, o, D, E, Q, F, R, p int32
	var q, G, S, T, H, U, I, V, r, W, s, J, X, Y, K, Z int32
	var aa, j int32
	_ = V
	L = m.G0
	b = L - 4096
	m.G0 = b
	t = -1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(e) <= uint32(d) {
		j = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uint32(c+(e+d<<1)-4086) < 4294963199 {
		j = t
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	N = 47
	*(*uint8)(unsafe.Add(a, uint32(c+b))) = uint8(N)
	v = c + 1
	k = l1 + 16
	if d <= 0 {
		p = c
		q = v
		goto c
	}
	if d == 1 {
		goto f
	}
	g = c
	h = k
	w = d & 2147483646
g:
	i = g + b
	l = 2
	x = 47
	*(*uint8)(unsafe.Add(a, uint32(i+l))) = uint8(x)
	y = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(O)
	z = 4
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(x)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h+y))))
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(P)
	A = h + l
	n = g + z
	B = w - l
	if B != 0 {
		g = n
		h = A
		w = B
		goto g
	}
	C = g + 5
	if d&1 == 0 {
		p = n
		q = C
		goto c
	}
	o = n
	D = A
	E = C
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(E+b))) = uint8(Q)
	F = o + 2
	R = 47
	*(*uint8)(unsafe.Add(a, uint32(b+F))) = uint8(R)
	p = F
	q = o + 3
c:
	G = q + b
	S = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(G)+4)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(G))) = T
	H = p + b + 6
	if e != 0 {
		goto i
	}
j:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(H+e))) = uint8(U)
	I = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if I == -1 {
		goto b
	}
	V = Fn12021(m, I)
	a = m.M
	r = -1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	W = m.G0
	s = W - 16
	m.G0 = s
	J = Fn27732(m, b, s+12, 25709156, 25709160, 1)
	a = m.M
	if J == r {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, _consts[54]))
	Y = Fn27728(m, J, X)
	a = m.M
	K = Y
l:
	m.G0 = s + 16
	if K != -1 {
		goto b
	}
	Z = Fn12066(m, b, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto m
	}
	if Z != 0 {
		goto b
	}
	j = -1
a:
	m.G0 = b + 4096
	return j
d:
	base.MemoryCopy(m, b, u+16, c)
	goto e
f:
	o = c
	D = k
	E = v
	goto h
i:
	base.MemoryCopy(m, H, k, e)
	goto j
b:
	j = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[18])) = 44
	K = r
	goto l
m:
	return 0
}
func Fn6387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, q, r, e, d, s, c, K, t, i, f, g, u, h, j int32
	var v, w, L, x, N, y, k, z, A, B, l, C, D, O, E, P int32
	var n, o, F, Q, R, G, H, S, T, I, p int32
	J = m.G0
	b = J - 4240
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryFill(m, b, int32(0), int32(144))
	r = -1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(e) <= uint32(d) {
		p = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(c+(e+d<<1)-4086) < 4294963199 {
		p = r
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	K = 47
	*(*uint8)(unsafe.Add(a, uint32(b+144+c))) = uint8(K)
	t = c + 1
	i = l1 + 16
	if d <= 0 {
		n = c
		o = t
		goto b
	}
	if d == 1 {
		goto e
	}
	f = i
	g = c
	u = d & 2147483646
f:
	h = b + 144 + g
	j = 2
	v = 47
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(v)
	w = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(h+w))) = uint8(L)
	x = 4
	*(*uint8)(unsafe.Add(a, uint32(h+x))) = uint8(v)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(N)
	y = f + j
	k = g + x
	z = u - j
	if z != 0 {
		f = y
		g = k
		u = z
		goto f
	}
	A = g + 5
	if d&1 == 0 {
		n = k
		o = A
		goto b
	}
	B = y
	l = k
	C = A
g:
	D = b + 144
	O = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(D+C))) = uint8(O)
	E = l + 2
	P = 47
	*(*uint8)(unsafe.Add(a, uint32(E+D))) = uint8(P)
	n = E
	o = l + 3
b:
	F = b + 144 + o
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(F)+4)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(F))) = R
	G = n + b + 150
	if e != 0 {
		goto h
	}
i:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(G+e))) = uint8(H)
	S = Fn12064(m, b+144, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto j
	}
	if S != 0 {
		goto k
	}
	I = H
l:
	p = I
a:
	m.G0 = b + 4240
	return p
c:
	base.MemoryCopy(m, b+144, s+16, c)
	goto d
e:
	B = i
	l = c
	C = t
	goto g
h:
	base.MemoryCopy(m, G, i, e)
	goto i
j:
	return 0
k:
	I = -1
	goto l
}
func Fn6435(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, b, ax, ay, az, aA, aB, h, aC, aD, aE, F, aF, G, H, k int32
	var aG, I, l, aH, t, J, u, aI, aJ, K, aK, f, L, aL, aM, v int32
	var w, aN, N, x, O, n, o, aO, P, aP, aQ, Q, y, R, z, A int32
	var S, aR, aS, B, aT, T, aU, aV, e, aW, aX, g, aY, U, C, aZ int32
	var V, p, D, a0, W, a1, a2, X, q, Y, a3, i, j, Z, a4, E int32
	var aa, ab, a5, ac, a6, ad, ae, af, r, ag, s, ah, ai, aj, ak, al int32
	var am, c, d, an, ao, ap, aq, ar, as, at, au, a7, a8, a9, ba, av int32
	var bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	_ = aL
	aw = m.G0
	b = aw - 16
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	az = Fn9560(m, ay, 9289696, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == -1 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = Fn391(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if h == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if aE == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch G - 9 {
	case 0, 4:
		goto m
	default:
		t = h
		J = G
	}
n:
	if J != 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		goto o
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aJ == 2 {
		goto p
	}
q:
	B = 0
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = Fn9485(m, (aW-int32(uint32(aX^-1)>>30)&1)<<4+120)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = 72
	base.MemoryFill(m, g, int32(0), U)
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = B
	C = g + U
	Fn11593(m, C, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = V
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if p == V {
		goto c
	}
	D = g + 104
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if a0&2 == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if W == 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[56]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+W)))
	X = a2
r:
	q = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = q + p<<4
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a3 != 1 {
		goto s
	}
	af = p & 3
	if af != 0 {
		goto t
	}
	al = D
	am = q
u:
	if uint32((p-1)&268435455) < 3 {
		goto c
	}
	c = al
	d = am
v:
	be = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bf
	an = 24
	bg = *(*int64)(unsafe.Add(a, uint32(d+an)))
	*(*int64)(unsafe.Add(a, uint32(c+an))) = bg
	ao = 16
	bh = *(*int64)(unsafe.Add(a, uint32(d+ao)))
	*(*int64)(unsafe.Add(a, uint32(c+ao))) = bh
	ap = 40
	bi = *(*int64)(unsafe.Add(a, uint32(d+ap)))
	*(*int64)(unsafe.Add(a, uint32(c+ap))) = bi
	aq = 32
	bj = *(*int64)(unsafe.Add(a, uint32(d+aq)))
	*(*int64)(unsafe.Add(a, uint32(c+aq))) = bj
	ar = 48
	bk = *(*int64)(unsafe.Add(a, uint32(d+ar)))
	*(*int64)(unsafe.Add(a, uint32(c+ar))) = bk
	as = 56
	bl = *(*int64)(unsafe.Add(a, uint32(d+as)))
	*(*int64)(unsafe.Add(a, uint32(c+as))) = bl
	at = -64
	au = d - at
	if au != Y {
		c = c - at
		d = au
		goto v
	}
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(T-aV)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	Fn394(m, g, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn392(m, g, t, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
b:
	m.G0 = b + 16
	return
a:
	return
k:
	Fn9532(m, 1, 8851293, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
l:
	F = 0
	Fn8924(m, F, 2, 8465267, F)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	av = 0
	Fn8924(m, av, 2, 8447811, av)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
m:
	if h == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H == 0 {
		goto h
	}
	k = H
w:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aG == 1 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if I != 0 {
		k = I
		goto w
	}
h:
	l = 0
y:
	if l == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	t = l
	J = aH
	goto n
x:
	l = k
	goto y
o:
	aI = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	B = 0
	goto f
p:
	K = u + 44
	aK = *(*int32)(unsafe.Add(a, _consts[57]))
	f = *(*int32)(unsafe.Add(a, uint32(aK)+304))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if L == 0 {
		goto z
	}
	v = L
A:
	w = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w+(aN|v)<<2)))
	if N == -1 {
		goto B
	}
	x = N + w
	O = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if O == f {
		z = x
		goto i
	}
	n = x
	o = O
C:
	aO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aO != v {
		goto d
	}
	if o == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P != aP {
		goto d
	}
	aQ = Fn27942(m, o+16, f+16, P)
	a = m.M
	if aQ == 0 {
		z = n
		goto i
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Q == -1 {
		goto D
	}
	y = Q + w
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if R != f {
		n = y
		o = R
		goto C
	}
	z = y
i:
	A = z
j:
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	aR = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aS = *(*int32)(unsafe.Add(a, _consts[55]))
	if aR != aS {
		B = S
		goto f
	}
	goto q
z:
	aL = Fn11765(m, f)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = aM
	goto A
B:
	A = 0
	goto j
D:
	A = 0
	goto j
g:
	X = e + 32
	goto r
s:
	i = D
	j = q
E:
	Z = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(j+Z)))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = 8
	ab = *(*int32)(unsafe.Add(a, uint32(j+aa)))
	*(*int32)(unsafe.Add(a, uint32(i+aa))) = ab
	*(*int32)(unsafe.Add(a, uint32(i+Z))) = a4
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if ab&65280 != 0 {
		goto F
	}
G:
	ac = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(j+ac)))
	*(*int32)(unsafe.Add(a, uint32(i+ac))) = a6
	ad = 16
	ae = j + ad
	if ae != Y {
		i = i + ad
		j = ae
		goto E
	}
	goto c
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a5 + 1
	goto G
t:
	r = D
	ag = af
	s = q
H:
	bc = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(r))) = bd
	ah = 16
	ai = r + ah
	aj = s + ah
	ak = ag - 1
	if ak != 0 {
		r = ai
		ag = ak
		s = aj
		goto H
	}
	al = ai
	am = aj
	goto u
}
func Fn6610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, d, y, l, z, A, B, b, C, n, e, o, g, D, E, F int32
	var G, h, p, H, q, r, I, J, s, j, t, f, K, u, L, v int32
	var N, w, O, c int32
	var k, i int64
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y == -1 {
		goto e
	}
	A = Fn6613(m, l1, d+8, d+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto f
	}
	b = Fn9469(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 545460846592
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	n = 16
	e = b + n
	o = l0 + n
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	i = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch l2 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	Fn27482(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 16
	return c
e:
	l = 0
	Fn11873(m, 8750242, l)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = l
		goto b
	}
a:
	return 0
f:
	c = 0
	goto b
c:
	if t != 0 {
		goto i
	}
	w = Fn27955(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(w+e))) = uint8(O)
	c = b
	goto b
g:
	G = m.G0
	h = G - 16
	m.G0 = h
	p = 0
	base.MemoryFill(m, e, p, int32(128))
	if base.B2i32(uint32(g) < 2147483649)&base.B2i32(uint64(i|k) <= 4294967295) == p {
		goto j
	}
	if base.B2i32(8191 < uint32(g))&base.B2i32(3 <= uint64(i)) == 0 {
		goto k
	}
	Fn27474(m, h, 16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	r = 1
	I = Fn27405(m, base.I32_wrap_i64(i), int32(uint32(g)>>10), r, o, base.I32_wrap_i64(k), h, 16, q, 32, e, 128, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto l
	}
	s = q
m:
	j = s
d:
	m.G0 = h + 16
	t = j
	goto c
h:
	D = Fn27408(m, e, o, k, i, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = D
	goto c
j:
	*(*int32)(unsafe.Add(a, _consts[18])) = 22
	j = -1
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[18])) = 28
	j = -1
	goto d
l:
	s = -1
	goto m
i:
	f = 0
	Fn11873(m, 8876981, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u&64 != 0 {
		c = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	v = L - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		c = f
		goto b
	}
	if u&128 != 0 {
		goto n
	}
	Fn9438(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = f
	goto b
n:
	Fn27978(m, b)
	a = m.M
	c = f
	goto b
}
func Fn6840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, c, q, Y, Z, aa, d, e, ab, ac, ad, z, ae, A, af, B int32
	var C, n, ag, ah, D, r, f, g, s, E, ai, aj, ak, F, al, G int32
	var am, H, I, o, an, ao, J, t, h, i, u, K, ap, aq, ar, L int32
	var as, N, at, O, P, p, au, av, Q, v, j, aw, ax, ay, az, aA int32
	var aB, aC, w, R, S, aD, aE, k, T, U, aF, l, b, aG, x, aH int32
	var y, V, aI, aJ, W, aK, aL int32
	_ = aA
	X = m.G0
	c = X - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	Z = Fn9560(m, Y, 8744695, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == -1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ab&4 != 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A+(af|e)<<2)))
	if B == -1 {
		r = e
		goto c
	}
	C = B
n:
	n = C + A
	ag = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ag != e {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ah != 0 {
		goto g
	}
	f = n
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = 1
	E = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai&4 != 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G+(am|s)<<2)))
	if H == -1 {
		t = E
		goto d
	}
	I = H
p:
	o = I + G
	an = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if an != s {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ao != 0 {
		goto i
	}
	h = o
j:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = 2
	K = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ap&4 != 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+16))
	at = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+(at|u)<<2)))
	if O == -1 {
		v = K
		goto e
	}
	P = O
r:
	p = P + N
	au = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if au != u {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if av != 0 {
		goto k
	}
	j = p
l:
	if f == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	if j == 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aw != 4 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ax != 7 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ay == 7 {
		goto s
	}
a:
	az = *(*int32)(unsafe.Add(a, _consts[46]))
	aA = Fn9980(m, az, 8996607, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
f:
	m.G0 = c + 16
	return
b:
	return
c:
	f = r
	goto h
m:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(e) < uint32(ac) {
		goto t
	}
u:
	f = 0
	goto h
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = ad + 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if ae != 0 {
		r = z
		goto c
	}
	goto u
v:
	r = e
	goto c
g:
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if D != -1 {
		C = D
		goto n
	}
	goto v
d:
	h = t
	goto j
o:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(s) < uint32(aj) {
		goto w
	}
x:
	h = 0
	goto j
w:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	F = ak + 16
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if al != 0 {
		t = F
		goto d
	}
	goto x
y:
	t = E
	goto d
i:
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if J != -1 {
		I = J
		goto p
	}
	goto y
e:
	j = v
	goto l
q:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(u) < uint32(aq) {
		goto z
	}
A:
	j = 0
	goto l
z:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	L = ar + 32
	as = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if as != 0 {
		v = L
		goto e
	}
	goto A
B:
	v = K
	goto e
k:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if Q != -1 {
		P = Q
		goto r
	}
	goto B
s:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(q-12))) = aC
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if R != 0 {
		goto C
	}
D:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn9568(m, q, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto f
C:
	S = 24
	aD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	k = aE
	T = R
E:
	U = k + 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aF != 0 {
		goto F
	}
G:
	W = T - 1
	if W != 0 {
		k = k + (aD<<1&8 ^ S)
		T = W
		goto E
	}
	goto D
F:
	l = *(*int32)(unsafe.Add(a, uint32(q-S)))
	b = Fn9459(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	aH = *(*int32)(unsafe.Add(a, uint32(k+4)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if V&65280 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if x != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b
K:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aJ + 1
	goto G
H:
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aI + 1
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = b
	goto K
}
func Fn7151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, b, j, Z, C, k, D, e, l, E, F, aa, n, ab, ac, f int32
	var G, o, H, I, ad, p, q, c, r, ae, J, s, K, t, g, L int32
	var N, af, u, ag, ah, O, h, v, P, Q, ai, w, x, d, aj, y int32
	var z, A, R, ak, S, al, T, B, U, i, V, W, X int32
	Y = m.G0
	b = Y - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto c
	}
	C = b + 31
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k < 0 {
		goto d
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ac)
	f = k
	G = C
e:
	o = G - 1
	H = 10
	I = base.I32_div_u_s(f, H)
	ad = f - I*H | 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ad)
	if 9 < uint32(f) {
		f = I
		G = o
		goto e
	}
	p = o
f:
	q = p
	c = C - p
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if r != 0 {
		goto h
	}
	J = b + 19
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s < 0 {
		goto i
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(ah)
	O = J
	h = s
j:
	v = O - 1
	P = 10
	Q = base.I32_div_u_s(h, P)
	ai = h - Q*P | 48
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ai)
	if 9 < uint32(h) {
		O = v
		h = Q
		goto j
	}
	w = v
k:
	x = w
	d = J - w
l:
	if q == x {
		goto m
	}
	aj = base.B2i32(uint32(c) < uint32(d))
	if uint32(c) < uint32(d) {
		goto n
	}
	y = d
o:
	if y == 0 {
		goto a
	}
	z = q
	A = x
	R = y
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[51]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[51]))))
	if S == T {
		goto q
	}
	i = S - T
b:
	if i == 0 {
		goto r
	}
	X = i
s:
	m.G0 = b + 32
	return X
c:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = j + 16
	c = Z
	goto g
d:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(D)
	e = D - k
	l = b + 30
t:
	E = 10
	F = base.I32_div_u_s(e, E)
	aa = e - F*E | 48
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aa)
	n = l - 1
	if 9 < uint32(e) {
		e = F
		l = n
		goto t
	}
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ab)
	p = n
	goto f
h:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	x = r + 16
	d = ae
	goto l
i:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(K)
	t = b + 18
	g = K - s
u:
	L = 10
	N = base.I32_div_u_s(g, L)
	af = g - N*L | 48
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(af)
	u = t - 1
	if 9 < uint32(g) {
		t = u
		g = N
		goto u
	}
	ag = 45
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ag)
	w = u
	goto k
m:
	i = 0
	goto b
a:
	i = base.B2i32(uint32(d) < uint32(c)) - aj
	goto b
n:
	y = c
	goto o
q:
	B = 1
	U = R - B
	if U != 0 {
		z = z + B
		A = A + B
		R = U
		goto p
	}
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = base.B2i32(uint32(W) < uint32(V)) - base.B2i32(uint32(V) < uint32(W))
	goto s
}
func Fn7152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, b, i, U, y, j, z, e, k, A, B, V, l, W, X, f int32
	var C, n, D, E, Y, o, p, c, q, Z, F, r, G, s, g, H int32
	var I, aa, t, ab, ac, J, h, u, K, L, ad, v, w, d, ae, N int32
	var O, P, x, Q, R, S int32
	T = m.G0
	b = T - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(i)+12))
		p = i + 16
		c = U
	} else {
		y = b + 31
		j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if j < 0 {
			z = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(z)
			e = z - j
			k = b + 30
			for {
				A = 10
				B = base.I32_div_u_s(e, A)
				V = e - B*A | 48
				*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(V)
				l = k - 1
				if 9 < uint32(e) {
					e = B
					k = l
					continue
				}
				break
				break
			}
			W = 45
			*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(W)
			o = l
		} else {
			X = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(X)
			f = j
			C = y
			for {
				n = C - 1
				D = 10
				E = base.I32_div_u_s(f, D)
				Y = f - E*D | 48
				*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Y)
				if 9 < uint32(f) {
					f = E
					C = n
					continue
				}
				break
				break
			}
			o = n
		}
		p = o
		c = y - o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(q)+12))
		w = q + 16
		d = Z
	} else {
		F = b + 19
		r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if r < 0 {
			G = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(G)
			s = b + 18
			g = G - r
			for {
				H = 10
				I = base.I32_div_u_s(g, H)
				aa = g - I*H | 48
				*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aa)
				t = s - 1
				if 9 < uint32(g) {
					s = t
					g = I
					continue
				}
				break
				break
			}
			ab = 45
			*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ab)
			v = t
		} else {
			ac = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(ac)
			J = F
			h = r
			for {
				u = J - 1
				K = 10
				L = base.I32_div_u_s(h, K)
				ad = h - L*K | 48
				*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ad)
				if 9 < uint32(h) {
					J = u
					h = L
					continue
				}
				break
				break
			}
			v = u
		}
		w = v
		d = F - v
	}
	if p == w {
		x = 0
	} else {
		ae = base.B2i32(uint32(c) < uint32(d))
		if uint32(c) < uint32(d) {
			N = c
		} else {
			N = d
		}
		O = Fn27942(m, p, w, N)
		a = m.M
		if O != 0 {
			P = O
		} else {
			P = base.B2i32(uint32(d) < uint32(c)) - ae
		}
		x = P
	}
	if x == 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		S = base.B2i32(uint32(R) < uint32(Q)) - base.B2i32(uint32(Q) < uint32(R))
	} else {
		S = x
	}
	m.G0 = b + 32
	return S
}
func Fn7305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, w, b, n, x, o, j, p, c, y, z, A, q, e, r, s int32
	var B, k, d, t, f, C, D, E, F, g, G, u, H, h, i, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, v int32
	_, _ = L, T
	l = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n != 0 {
		goto d
	}
e:
	m.G0 = b + 16
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = l
	j = l
	p = n
	c = x
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if y&4 != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = A
	e = z
	r = j
	s = c + 24
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch B - 6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
b:
	v = p - 1
	if v != 0 {
		o = e
		j = r
		p = v
		c = s
		goto f
	}
	goto e
g:
	q = j
	e = o
	r = j + 1
	s = c + 16
	goto h
j:
	O = Fn11253(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn7305(m, Q, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = Fn11285(m, S, e, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
i:
	k = 6
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&64 != 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch f {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if t&128 == 0 {
		goto n
	}
	g = Fn9485(m, f&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	u = g + 16
	if f != 0 {
		goto o
	}
p:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(u+f))) = uint8(H)
	h = g
	i = 262
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if e != 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = Fn11302(m, K, q, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	h = d
	i = k
	goto c
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[58])))
	h = E
	i = k
	goto c
l:
	C = *(*int32)(unsafe.Add(a, _consts[13]))
	h = C
	i = k
	goto c
n:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
	h = d
	i = 262
	goto c
a:
	return
o:
	base.MemoryCopy(m, u, d+16, f)
	goto p
q:
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9579(m, l1, e+16, I, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7456(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, T, b, U, v, V, f, W, w, x, X, y, g, z, Y, Z int32
	var A, l, aa, ab, B, ac, ad, n, o, p, C, D, E, F, ae, c int32
	var G, h, af, H, q, d, r, e, s, ag, ah, t, I, J, K, i int32
	var j, ai, aj, ak, al, am, an, L, ao, ap, N, aq, ar, as, at, O int32
	var P, Q, R, S, au, av, aw, ax, u, ay int32
	k = 0
	T = m.G0
	b = T - 16
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 2 {
		goto h
	}
	f = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W != 6 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y != 0 {
		g = y
		goto d
	}
	A = 0
j:
	l = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 4 {
		goto k
	}
	B = 2
	ac = Fn9548(m, l, b+12, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto e
	}
	n = l
	o = B
	p = 0
f:
	C = n
	D = o
	E = p
	F = 9
l:
	Fn9525(m, F, D, 0, E, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	c = A + 16
	G = 0
	h = Fn9259(m, c, G, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if h == 25491428 {
		goto m
	}
	if h == 0 {
		goto g
	}
n:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(an)+40))
	if L == 0 {
		goto g
	}
	ao = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, c, 6, b+12, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	v = 2
	Fn9524(m, v, v)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		C = k
		D = k
		E = k
		F = 1
		goto l
	}
a:
	return
d:
	z = 16
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = Fn27955(m, g+z)
	a = m.M
	if Y == Z {
		A = g
		goto j
	}
	n = f
	o = 1
	p = z
	goto f
i:
	w = 1
	x = Fn9542(m, f, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if x != 0 {
		g = x
		goto d
	}
	n = f
	o = w
	p = 16
	goto f
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	goto e
p:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = Fn12067(m, c, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == -1 {
		goto q
	}
	u = 0
	Fn7451(m, u, u, u)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
g:
	N = 0
	Fn8924(m, N, 2, 8700879, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if H != 0 {
		goto r
	}
	K = c
s:
	i = K
	j = 0
c:
	ai = Fn27806(m, j)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ak = Fn27806(m, aj)
	a = m.M
	if ai-ak == 0 {
		goto n
	}
	al = Fn8907(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	q = 9214073
	d = c
	r = 6
	e = H
t:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s == 0 {
		i = d
		j = e
		goto c
	}
	if r == 0 {
		i = d
		j = e
		goto c
	}
	if e != s {
		goto u
	}
v:
	t = 1
	I = d + t
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if J != 0 {
		q = q + t
		d = I
		r = r - t
		e = J
		goto t
	}
	K = I
	goto s
u:
	ag = Fn27806(m, e)
	a = m.M
	ah = Fn27806(m, s)
	a = m.M
	if ag != ah {
		i = d
		j = e
		goto c
	}
	goto v
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
q:
	O = *(*int32)(unsafe.Add(a, _consts[18]))
	P = *(*int32)(unsafe.Add(a, _consts[60]))
	if P == 0 {
		goto w
	}
	R = P
x:
	if uint32(O) <= 76 {
		goto y
	}
	S = 0
z:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[61]))))
	av = *(*int32)(unsafe.Add(a, uint32(R)+20))
	aw = Fn27816(m, au+24457136, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	Fn8924(m, 0, 2, 8580213, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	Q = 25709480
	*(*int32)(unsafe.Add(a, _consts[60])) = Q
	R = Q
	goto x
y:
	S = O
	goto z
}
func Fn7558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, c, i, P, u, j, k, v, Q, w, R, x, l, y int32
	var n, d, z, A, o, B, p, S, q, T, U, C, V, e, D, E int32
	var F, r, W, X, Y, G, Z, H, I, aa, ab, f, s, J, K, L int32
	var t, N, O, ac int32
	_, _ = T, X
	b = l0
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g == 9 {
		goto b
	}
	if g == 32 {
		goto b
	}
	h = g
	c = 1
g:
	i = h & 255
	if 13 < uint32(i) {
		goto c
	}
	if int32(1)<<(uint(i)%32)&9217 == 0 {
		goto c
	}
	K = h
	L = b + c - 1
h:
	t = L
	N = K
i:
	switch N & 255 {
	case 0:
		goto j
	default:
		b = t
		goto a
	case 10, 13:
		goto k
	}
b:
	b = b + 1
	goto a
l:
	if c != 20 {
		goto d
	}
	u = 9157303
	if b == u {
		goto m
	}
	j = b
	k = u
	v = 20
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[51]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[51]))))
	if w == x {
		goto o
	}
	n = w - x
e:
	if n != 0 {
		goto d
	}
	d = c
p:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	if int32(1)<<(uint(z)%32)&9217 != 0 {
		goto q
	}
	A = 0
r:
	if A == 0 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o != 0 {
		goto t
	}
	q = d
u:
	T = Fn11736(m, l1, q, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e = q
	D = C
	E = V
v:
	if d != 0 {
		goto w
	}
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = e
	r = e + 2
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(W) <= uint32(r) {
		goto y
	}
	H = F
	I = e
z:
	aa = 2573
	*(*uint16)(unsafe.Add(a, uint32(H+I)+16)) = uint16(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = r
	return 0
c:
	if i == 58 {
		goto l
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	h = P
	c = c + 1
	goto g
d:
	f = b + c
A:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if int32(1)<<(uint(s)%32)&9217 != 0 {
		goto B
	}
	J = 0
C:
	if J == 0 {
		goto D
	}
	K = s
	L = f
	goto h
m:
	n = 0
	goto e
E:
	n = 0
	goto e
o:
	l = 1
	y = v - l
	if y != 0 {
		j = j + l
		k = k + l
		v = y
		goto n
	}
	goto E
q:
	A = base.B2i32(uint32(z) <= 13)
	goto r
s:
	d = d + 1
	goto p
t:
	B = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = B + d
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(p) < uint32(S) {
		e = p
		D = o
		E = B
		goto v
	}
	q = p
	goto u
f:
	return 0
w:
	base.MemoryCopy(m, D+E+16, b, d)
	goto x
y:
	X = Fn11736(m, l1, r, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = G
	I = Z
	goto z
B:
	J = base.B2i32(uint32(s) <= 13)
	goto C
D:
	f = f + 1
	goto A
j:
	return -1
k:
	O = t + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	t = O
	N = ac
	goto i
}
func Fn7734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, B, b, j, k, C, g, D, l, n, E, F, o, p, q, r int32
	var G, H, s, t, u, v, c, I, w, d, J, K, L, N, h, O int32
	var P, Q, R, S, T, U, V, W, X int32
	var e, Y, Z, x, y, z, A, f int64
	_ = J
	i = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(j) {
		goto f
	}
	if j == 0 {
		v = 1
		goto b
	}
	g = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 4 {
		goto g
	}
	n = 1
	E = Fn9548(m, g, b+12, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	o = n
	p = 9
	q = g
i:
	r = 0
	Fn9525(m, p, o, r, r, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	c = b + 16
	switch v - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 28
	h = -1
d:
	if h == -1 {
		goto l
	}
	O = Fn11253(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9572(m, l1, 8970221, 16, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9572(m, l1, 8970317, 15, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9572(m, l1, 8970238, 16, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9572(m, l1, 8970333, 15, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
e:
	t = 1
	if s == t {
		goto m
	}
	u = t
n:
	v = u
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = H
	goto e
f:
	k = 1
	Fn9524(m, 0, k)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		o = 0
		p = k
		q = i
		goto i
	}
a:
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	s = l
	goto e
m:
	u = 2
	goto n
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	h = 0
	goto d
j:
	I = m.G0
	w = 16
	d = I - w
	m.G0 = d
	J = Fn27705(m, 24457104, d)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, _consts[62]))
	Z = *(*int64)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, _consts[63]))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + w
	x = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(Z-Y), float64(1e+09)), base.F64_convert_i32_s(K)), base.F64_convert_i32_s(L)))
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	z = 1000000000
	A = base.I64_div_u_s(x, z)
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	N = base.I32_div_u_s(base.I32_wrap_i64(x-A*z), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(N)
	h = 0
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn7785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, t, e, u, f, g, v, w, c, x, y, z, A, h, i, j int32
	var k, l, n, o, B, b, C, D, E, F, G, H, I, J, K, L int32
	var N, p, O, P, q, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, r, ad, s, ae, af int32
	d = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != d {
		goto d
	}
	g = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 9 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 0 {
		goto g
	}
	i = 9
h:
	if h != 0 {
		goto i
	}
	j = 14
j:
	k = j
	l = g
	n = i
	o = 1
k:
	Fn9525(m, n, o, 0, k, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = Fn11253(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	Fn9208(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9238(m, b, 11, 0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto l
	}
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if N != 0 {
		goto n
	}
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q != 0 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	Fn9577(m, l1, 8808224, 11, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn9577(m, l1, 8854400, 4, b+66)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9572(m, l1, 8539606, 12, X-Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if ab != 0 {
		goto r
	}
	r = 1
s:
	Fn9574(m, l1, 8839306, 8, base.B2i32(r == 0))
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s != 0 {
		goto t
	}
c:
	Fn9211(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
d:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = 0
		k = f
		l = 0
		n = d
		o = f
		goto k
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == x {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == z {
		goto b
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
g:
	i = 1
	goto h
i:
	j = 0
	goto j
l:
	Fn9574(m, l1, 8437811, 9, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9574(m, l1, 8929180, 7, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9237(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn9574(m, l1, 8768745, 3, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
n:
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
	Fn9579(m, l1, 8995439, 12, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto o
p:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	Fn9577(m, l1, 8808105, 12, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto q
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	r = ac & 1
	goto s
t:
	Fn9577(m, l1, 8726661, 3, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7824(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, H, l, I, n, e, J, K, o, p, L, q, r, s, t, N int32
	var f, g, u, O, c, b, P, v, d, h, i, w, x, y, z, j int32
	var A, B, C, D, Q, E, R, S, F, T, G, U int32
	k = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != k {
		goto d
	}
	e = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 6 {
		goto e
	}
	o = 1
	p = Fn9542(m, e, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto b
	}
	q = o
	r = 9
	s = e
	t = 4
f:
	Fn9525(m, r, q, 0, t, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g&1 != 0 {
		goto g
	}
	c = int32(uint32(g) >> 1)
	b = Fn9485(m, c&2147483640+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	if g != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+c))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if S&64 != 0 {
		goto j
	}
	F = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	return
d:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		n = 0
		q = n
		r = k
		s = 0
		t = n
		goto f
	}
a:
	return
e:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	f = K
	goto b
g:
	u = 0
	Fn8924(m, u, 2, 8736152, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	Fn9438(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	G = 0
	Fn8924(m, G, 2, 8756080, G)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
h:
	d = f + 17
	h = v
l:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	w = i & 223
	x = w - 65 ^ (w - 71)
	y = 31
	if int32(uint32(x)>>(uint(y)%32))|(i^48-10)>>(uint(y)%32) == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	j = z & 223
	A = j - 65 ^ (j - 71)
	B = 31
	if int32(uint32(A)>>(uint(B)%32))|(z^48-10)>>(uint(B)%32) == 0 {
		goto c
	}
	C = 16
	D = 31
	Q = j + A>>(uint(D)%32)&217 - C | (x>>(uint(D)%32)&9+i)<<4
	*(*uint8)(unsafe.Add(a, uint32(h+b+C))) = uint8(Q)
	E = h + 1
	if c != E {
		d = d + 2
		h = E
		goto l
	}
	goto i
j:
	F = 6
	goto k
}
func Fn7888(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, C, d, n, o, D, g, E, F, p, q, G, e, h, H, I int32
	var r, s, J, i, K, t, u, L, N, O, c, b, P, j, v, Q int32
	var R, S, k, f, T, U, V, W, w, x, y, z, A, B, X int32
	l = 0
	C = m.G0
	d = C - 256
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto e
	}
	g = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto f
	}
	p = 1
	q = Fn9542(m, g, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q == 0 {
		w = g
		x = p
		goto c
	}
	e = q
g:
	if n == 1 {
		goto h
	}
	h = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 6 {
		goto i
	}
	r = 2
	s = Fn9542(m, h, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if s == 0 {
		w = h
		x = r
		goto c
	}
	i = s
j:
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = i + 16
	u = K
k:
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L == 0 {
		goto l
	}
	Fn7831(m, t, u, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = Fn9485(m, c&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	j = b + 16
	if c != 0 {
		goto m
	}
n:
	v = j + c
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(S)
	if c < 2 {
		goto b
	}
	k = j
o:
	f = k + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d+T))))
	if U != 0 {
		goto p
	}
q:
	if uint32(f) < uint32(v-1) {
		k = f
		goto o
	}
b:
	m.G0 = d + 256
	return
d:
	Fn9525(m, y, A, 0, B, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	o = 1
	Fn9524(m, o, 2)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		y = o
		z = l
		A = l
		B = 0
		goto d
	}
a:
	return
c:
	y = 9
	z = w
	A = x
	B = 4
	goto d
f:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	e = F
	goto g
h:
	t = 9298543
	u = 6
	goto k
i:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	i = I
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	goto b
m:
	base.MemoryCopy(m, j, e+16, c)
	goto n
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[64]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(W)
	goto q
}
func Fn8004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, y, b, z, k, A, f, B, C, l, n, D, e, o, p, E int32
	var F, g, h, i, j, G, H, I, J, K, L, N, d, q, r, O int32
	var P, s, Q, R, S, T, t, U, V, u, v, W, w, X, Y, x int32
	var Z, aa, ab int32
	_ = aa
	c = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto e
	}
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	l = 1
	n = Fn9542(m, f, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto c
	}
	g = f
	h = l
	i = 4
	j = 9
d:
	Fn9525(m, j, h, 0, i, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
g:
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if K&268435539 != 0 {
		goto i
	}
	N = m.G0
	d = N - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[65]))
	if q == 0 {
		goto j
	}
	t = q
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = 23082276
	U = Fn11283(m, t, e, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.G0 = d + 16
	if U == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, _consts[66]))
	if u == 0 {
		goto m
	}
	x = u
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = Fn11284(m, x, e, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
e:
	k = 2
	Fn9524(m, k, k)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		g = c
		h = c
		i = c
		j = 1
		goto d
	}
a:
	return
c:
	o = 2
	p = l0 - -64
	E = Fn9541(m, p, b+12, o, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	g = p
	h = o
	i = c
	j = 1
	goto d
f:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	e = C
	goto c
h:
	Fn9533(m, 1, 8755015, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	Fn9533(m, 2, 8513550, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	r = Fn9462(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = r
	P = *(*int32)(unsafe.Add(a, _consts[67]))
	s = 0
	Fn11252(m, r, P+1, s, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn11320(m, R, 25634880, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[65]))
	t = T
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	v = Fn9462(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = v
	w = 0
	Fn11252(m, v, 8, w, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[66]))
	x = Y
	goto n
}
func Fn8047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, aO, ab, d, ac, q, aP, ad, aQ, aR, C, D, aS, aT, cf, aU int32
	var aV, ae, e, af, r, aW, ag, aX, aY, E, F, aZ, a0, cg, ch, a1 int32
	var a2, ah, f, ai, s, a3, aj, a4, a5, G, H, a6, a7, ci, cj, a8 int32
	var a9, ba, ak, g, al, t, bb, am, bc, bd, I, J, be, bf, ck, bg int32
	var bh, bi, an, h, ao, u, bj, ap, bk, bl, K, L, bm, bn, cl, cm int32
	var bo, bp, bq, aq, i, ar, v, br, as, bs, bt, N, O, bu, bv, cn int32
	var co, b, cp, at, bw, bx, au, j, av, w, by, aw, bz, bA, P, Q int32
	var bB, bC, cq, bD, bE, ax, k, ay, x, bF, az, bG, bH, R, S, bI int32
	var bJ, cr, cs, bK, bL, aA, l, aB, y, bM, aC, bN, bO, T, U, bP int32
	var bQ, ct, cu, bR, bS, bT, aD, n, aE, z, bU, aF, bV, bW, V, W int32
	var bX, bY, cv, bZ, b0, b1, aG, o, aH, A, b2, aI, b3, b4, X, Y int32
	var b5, b6, cw, cx, b7, b8, b9, aJ, p, aK, B, ca, aL, cb, cc, Z int32
	var aa, cd, ce, cy, cz, c, cA, aM int32
	aN = 8427016
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aO == 0 {
		goto o
	}
	ab = l0 + 1
	d = aN
	ac = 2
	q = aO
p:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q != aP {
		C = d
		D = q
		goto c
	}
	if aP == 0 {
		C = d
		D = q
		goto c
	}
	if ac == 0 {
		C = d
		D = q
		goto c
	}
	ad = 1
	aQ = d + ad
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aR != 0 {
		ab = ab + ad
		d = aQ
		ac = ac - ad
		q = aR
		goto p
	}
	C = aQ
	D = 0
c:
	aS = C
	aT = D
q:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if aT-cf == 0 {
		b = 23082736
		goto a
	}
	aU = 9003234
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aV == 0 {
		goto r
	}
	ae = l0 + 1
	e = aU
	af = 4
	r = aV
s:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != aW {
		E = e
		F = r
		goto d
	}
	if aW == 0 {
		E = e
		F = r
		goto d
	}
	if af == 0 {
		E = e
		F = r
		goto d
	}
	ag = 1
	aX = e + ag
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aY != 0 {
		ae = ae + ag
		e = aX
		af = af - ag
		r = aY
		goto s
	}
	E = aX
	F = 0
d:
	aZ = E
	a0 = F
t:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if a0-cg == 0 {
		b = 23082748
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ch == 97 {
		b = 23082760
		goto a
	}
	a1 = 8994083
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a2 == 0 {
		goto u
	}
	ah = l0 + 1
	f = a1
	ai = 3
	s = a2
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s != a3 {
		G = f
		H = s
		goto e
	}
	if a3 == 0 {
		G = f
		H = s
		goto e
	}
	if ai == 0 {
		G = f
		H = s
		goto e
	}
	aj = 1
	a4 = f + aj
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a5 != 0 {
		ah = ah + aj
		f = a4
		ai = ai - aj
		s = a5
		goto v
	}
	G = a4
	H = 0
e:
	a6 = G
	a7 = H
w:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if a7-ci == 0 {
		b = 23082772
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cj == 98 {
		b = 23082784
		goto a
	}
	a8 = 9126053
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a9 == 0 {
		goto x
	}
	ba = 1
	ak = l0 + ba
	g = a8
	al = ba
	t = a9
y:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t != bb {
		I = g
		J = t
		goto f
	}
	if bb == 0 {
		I = g
		J = t
		goto f
	}
	if al == 0 {
		I = g
		J = t
		goto f
	}
	am = 1
	bc = g + am
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bd != 0 {
		ak = ak + am
		g = bc
		al = al - am
		t = bd
		goto y
	}
	I = bc
	J = 0
f:
	be = I
	bf = J
z:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if bf-ck == 0 {
		b = 23082796
		goto a
	}
	bg = 8962535
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bh == 0 {
		goto A
	}
	bi = 1
	an = l0 + bi
	h = bg
	ao = bi
	u = bh
B:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u != bj {
		K = h
		L = u
		goto g
	}
	if bj == 0 {
		K = h
		L = u
		goto g
	}
	if ao == 0 {
		K = h
		L = u
		goto g
	}
	ap = 1
	bk = h + ap
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bl != 0 {
		an = an + ap
		h = bk
		ao = ao - ap
		u = bl
		goto B
	}
	K = bk
	L = 0
g:
	bm = K
	bn = L
C:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if bn-cl == 0 {
		b = 23082808
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cm == 35 {
		b = 23082820
		goto a
	}
	bo = 8703746
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bp == 0 {
		goto D
	}
	bq = 1
	aq = l0 + bq
	i = bo
	ar = bq
	v = bp
E:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v != br {
		N = i
		O = v
		goto h
	}
	if br == 0 {
		N = i
		O = v
		goto h
	}
	if ar == 0 {
		N = i
		O = v
		goto h
	}
	as = 1
	bs = i + as
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bt != 0 {
		aq = aq + as
		i = bs
		ar = ar - as
		v = bt
		goto E
	}
	N = bs
	O = 0
h:
	bu = N
	bv = O
F:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if bv-cn == 0 {
		b = 23082832
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if co != 112 {
		at = -1
		goto G
	}
	b = 23082844
a:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = cp
G:
	bw = 8427016
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bx == 0 {
		goto H
	}
	au = l1 + 1
	j = bw
	av = 2
	w = bx
I:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w != by {
		P = j
		Q = w
		goto i
	}
	if by == 0 {
		P = j
		Q = w
		goto i
	}
	if av == 0 {
		P = j
		Q = w
		goto i
	}
	aw = 1
	bz = j + aw
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bA != 0 {
		au = au + aw
		j = bz
		av = av - aw
		w = bA
		goto I
	}
	P = bz
	Q = 0
i:
	bB = P
	bC = Q
J:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if bC-cq == 0 {
		c = 23082736
		goto b
	}
	bD = 9003234
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bE == 0 {
		goto K
	}
	ax = l1 + 1
	k = bD
	ay = 4
	x = bE
L:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x != bF {
		R = k
		S = x
		goto j
	}
	if bF == 0 {
		R = k
		S = x
		goto j
	}
	if ay == 0 {
		R = k
		S = x
		goto j
	}
	az = 1
	bG = k + az
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bH != 0 {
		ax = ax + az
		k = bG
		ay = ay - az
		x = bH
		goto L
	}
	R = bG
	S = 0
j:
	bI = R
	bJ = S
M:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if bJ-cr == 0 {
		c = 23082748
		goto b
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cs == 97 {
		c = 23082760
		goto b
	}
	bK = 8994083
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bL == 0 {
		goto N
	}
	aA = l1 + 1
	l = bK
	aB = 3
	y = bL
O:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != bM {
		T = l
		U = y
		goto k
	}
	if bM == 0 {
		T = l
		U = y
		goto k
	}
	if aB == 0 {
		T = l
		U = y
		goto k
	}
	aC = 1
	bN = l + aC
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bO != 0 {
		aA = aA + aC
		l = bN
		aB = aB - aC
		y = bO
		goto O
	}
	T = bN
	U = 0
k:
	bP = T
	bQ = U
P:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if bQ-ct == 0 {
		c = 23082772
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cu == 98 {
		c = 23082784
		goto b
	}
	bR = 9126053
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bS == 0 {
		goto Q
	}
	bT = 1
	aD = l1 + bT
	n = bR
	aE = bT
	z = bS
R:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z != bU {
		V = n
		W = z
		goto l
	}
	if bU == 0 {
		V = n
		W = z
		goto l
	}
	if aE == 0 {
		V = n
		W = z
		goto l
	}
	aF = 1
	bV = n + aF
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if bW != 0 {
		aD = aD + aF
		n = bV
		aE = aE - aF
		z = bW
		goto R
	}
	V = bV
	W = 0
l:
	bX = V
	bY = W
S:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if bY-cv == 0 {
		c = 23082796
		goto b
	}
	bZ = 8962535
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b0 == 0 {
		goto T
	}
	b1 = 1
	aG = l1 + b1
	o = bZ
	aH = b1
	A = b0
U:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A != b2 {
		X = o
		Y = A
		goto m
	}
	if b2 == 0 {
		X = o
		Y = A
		goto m
	}
	if aH == 0 {
		X = o
		Y = A
		goto m
	}
	aI = 1
	b3 = o + aI
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if b4 != 0 {
		aG = aG + aI
		o = b3
		aH = aH - aI
		A = b4
		goto U
	}
	X = b3
	Y = 0
m:
	b5 = X
	b6 = Y
V:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if b6-cw == 0 {
		c = 23082808
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cx == 35 {
		c = 23082820
		goto b
	}
	b7 = 8703746
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b8 == 0 {
		goto W
	}
	b9 = 1
	aJ = l1 + b9
	p = b7
	aK = b9
	B = b8
X:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B != ca {
		Z = p
		aa = B
		goto n
	}
	if ca == 0 {
		Z = p
		aa = B
		goto n
	}
	if aK == 0 {
		Z = p
		aa = B
		goto n
	}
	aL = 1
	cb = p + aL
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if cc != 0 {
		aJ = aJ + aL
		p = cb
		aK = aK - aL
		B = cc
		goto X
	}
	Z = cb
	aa = 0
n:
	cd = Z
	ce = aa
Y:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if ce-cy == 0 {
		c = 23082832
		goto b
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cz != 112 {
		aM = -1
		goto Z
	}
	c = 23082844
b:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = cA
Z:
	return base.B2i32(aM < at) - base.B2i32(at < aM)
o:
	aS = aN
	aT = 0
	goto q
r:
	aZ = aU
	a0 = 0
	goto t
u:
	a6 = a1
	a7 = 0
	goto w
x:
	be = a8
	bf = 0
	goto z
A:
	bm = bg
	bn = 0
	goto C
D:
	bu = bo
	bv = 0
	goto F
H:
	bB = bw
	bC = 0
	goto J
K:
	bI = bD
	bJ = 0
	goto M
N:
	bP = bK
	bQ = 0
	goto P
Q:
	bX = bR
	bY = 0
	goto S
T:
	b5 = bZ
	b6 = 0
	goto V
W:
	cd = b7
	ce = 0
	goto Y
}
func Fn8242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, H, w, I, d, J, K, e, L, f, N, x, g, O, h, P int32
	var y, i, Q, z, j, R, c, A, B, S, k, T, C, l, U, D int32
	var V, n, W, E, o, X, F, p, q, Y, r, Z, aa, s, ab, t int32
	var ac, G, ad, u, ae, b int32
	v = 0
	if uint32(l2) <= uint32(l1) {
		b = v
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	w = H - 48
	switch w {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3, 4, 5, 6, 7, 8, 9:
		goto f
	default:
		b = v
	}
a:
	return b
f:
	aa = w & 255
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(s) <= 2 {
		goto g
	}
h:
	t = l1 + 1
	if uint32(l2) <= uint32(t) {
		b = l2
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	G = ac - 48
	if 9 < uint32(G&255) {
		b = t
		goto a
	}
	ad = G & 255
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(u) <= 2 {
		goto i
	}
j:
	b = l1 + 2
	goto a
e:
	z = 2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(j) <= uint32(z) {
		goto k
	}
l:
	c = l1 + 1
	if uint32(l2) <= uint32(c) {
		goto m
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = A - 48
	switch B {
	case 0, 1, 2, 3, 4:
		goto n
	case 5:
		goto o
	case 6, 7, 8, 9:
		goto p
	default:
		b = c
		goto a
	}
d:
	K = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(e) <= 2 {
		goto q
	}
r:
	f = l1 + 1
	if uint32(l2) <= uint32(f) {
		goto s
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	x = (N - 48) & 255
	if 9 < uint32(x) {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(g) <= 2 {
		goto t
	}
u:
	h = l1 + 2
	if uint32(l2) <= uint32(h) {
		b = l2
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = (P - 48) & 255
	if 9 < uint32(y) {
		b = h
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(i) <= 2 {
		goto v
	}
w:
	return l1 + 3
c:
	I = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(d) <= 2 {
		goto x
	}
y:
	return l1 + 1
x:
	J = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(l0+d)+1)) = uint8(I)
	goto y
q:
	L = e + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0+e)+1)) = uint8(K)
	goto r
s:
	return l2
t:
	O = g + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(l0+g)+1)) = uint8(x)
	goto u
v:
	Q = i + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(l0+i)+1)) = uint8(y)
	goto w
k:
	R = j + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(l0+j)+1)) = uint8(z)
	goto l
m:
	return l2
b:
	Y = q & 255
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(r) <= 2 {
		goto z
	}
A:
	return c + p
p:
	p = 1
	q = B
	goto b
o:
	V = 5
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(n) <= 2 {
		goto B
	}
C:
	E = 2
	o = l1 + E
	if uint32(l2) <= uint32(o) {
		b = l2
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	F = X - 48
	if uint32(F&255) < 6 {
		p = E
		q = F
		goto b
	}
	b = o
	goto a
n:
	S = (A - 48) & 255
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(k) <= 2 {
		goto D
	}
E:
	C = 2
	l = l1 + C
	if uint32(l2) <= uint32(l) {
		b = l2
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	D = U - 48
	if uint32(D&255) < 10 {
		p = C
		q = D
		goto b
	}
	b = l
	goto a
D:
	T = k + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(l0+k)+1)) = uint8(S)
	goto E
B:
	W = n + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(l0+n)+1)) = uint8(V)
	goto C
z:
	Z = r + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0+r)+1)) = uint8(Y)
	goto A
g:
	ab = s + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(l0+s)+1)) = uint8(aa)
	goto h
i:
	ae = u + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(l0+u)+1)) = uint8(ad)
	goto j
}
func Fn8512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var au, g, av, aw, ax, ay, C, c, az, aA, K, aB, h, aC, L, N int32
	var O, D, E, F, P, q, Q, R, S, T, d, U, w, V, aD, aE int32
	var aF, b, x, W, G, aG, r, y, e, z, i, X, s, H, aH, I int32
	var J, A, aI, aJ, Y, aK, t, l, n, Z, aa, ab, j, k, o, ac int32
	var ad, ae, af, ag, ah, ai, p, aj, ak, aL, aM, f, B, aN, aO, v int32
	var al, am, an, aP, aQ, aR, aS, ao, ap, aT, aq, aU, aV, ar, aW, as int32
	var u, at int32
	_ = aH
	au = m.G0
	g = au - 16
	m.G0 = g
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 12
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 8
	aw = Fn9560(m, av, 8580241, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto f
	}
	if aw == -1 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(ay-32)))
	if C != 0 {
		goto n
	}
o:
	Fn11873(m, 8490889, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto f
	}
g:
	m.G0 = g + 16
	return
f:
	return
p:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(C)+14)))
	if aA == 1 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 65536 <= uint32(h) {
		goto r
	}
	L = 2
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if O&L != 0 {
		goto s
	}
	if O&8 != 0 {
		goto t
	}
	if N != 0 {
		goto h
	}
	if h == 0 {
		goto h
	}
	F = c + 8
	if F != 0 {
		goto u
	}
v:
	u = -1
a:
	if u != 0 {
		goto w
	}
	at = 3
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at
	goto g
n:
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	if c != 0 {
		goto p
	}
	goto o
q:
	K = 0
	Fn11869(m, K, 8915667, K)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto f
	}
	goto g
r:
	Fn9533(m, 1, 8541821, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	goto g
s:
	D = c + 8
	if D != 0 {
		goto y
	}
z:
	u = -1
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = 25
	goto z
t:
	E = c + 8
	if E != 0 {
		goto A
	}
B:
	u = -1
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = 34
	goto B
h:
	P = 0
	if h == P {
		f = P
		goto i
	}
	q = c + 8
	if h != 0 {
		goto C
	}
D:
	b = 0
b:
	if b == 0 {
		as = -1
		goto j
	}
	x = 0
	if b == x {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W == 0 {
		goto F
	}
	aj = W
G:
	ak = aj
H:
	if ak != 4 {
		f = b
		goto i
	}
	if b != 0 {
		goto I
	}
J:
	if q != 0 {
		goto K
	}
L:
	u = -1
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = 18
	goto v
j:
	u = as
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if B != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if v != 0 {
		goto O
	}
	aq = 1
P:
	if f != 0 {
		goto k
	}
	if aq == 0 {
		goto k
	}
Q:
	if f != 0 {
		goto R
	}
S:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ar)
	u = ar
	goto a
C:
	switch int32(-1) {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
		S = 1
		T = 0
	}
W:
	d = Fn27977(m, 20)
	a = m.M
	if d == 0 {
		goto X
	}
	w = Fn27977(m, h+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w == 0 {
		goto Y
	}
	if h != 0 {
		goto Z
	}
aa:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(h+w))) = uint8(V)
	if S != 0 {
		goto ab
	}
	aD = Fn27679(m, d, T)
	a = m.M
	if aD != 5 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn27978(m, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27978(m, aF)
	a = m.M
	Fn27978(m, d)
	a = m.M
	Fn27552(m, q, 18, 0)
	a = m.M
	goto D
l:
	S = 0
	T = R
	goto W
T:
	R = 2
	goto l
V:
	Q = 0
	Fn27552(m, q, 18, Q)
	a = m.M
	b = Q
	goto b
U:
	R = 4
	goto l
X:
	U = 0
	Fn27552(m, q, 14, U)
	a = m.M
	b = U
	goto b
Y:
	Fn27978(m, d)
	a = m.M
	b = 0
	goto b
Z:
	base.MemoryCopy(m, w, N, h)
	goto aa
ab:
	b = d
	goto b
ac:
	b = d
	goto b
E:
	ak = 1
	goto H
F:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if G == 0 {
		goto ad
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	r = 0
	y = 1
	e = x
ae:
	z = r + aG
	i = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if 0 <= base.I32_extend8_s(i) {
		goto af
	}
	s = 1
	H = 0
	aH = base.B2i32(i&224 == 192)
	if i&224 == 192 {
		I = H
		J = s
		goto m
	}
	if i&240 == 224 {
		goto ag
	}
	if i&248 != 240 {
		goto ah
	}
	I = H
	J = 3
m:
	A = J + r
	if uint32(G) <= uint32(A) {
		goto ai
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	if -64 <= aI {
		goto aj
	}
	if i&224 == 192 {
		goto ak
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	if -65 < aJ {
		goto al
	}
	if I != 0 {
		goto am
	}
	Y = 0
	aK = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	if -64 <= aK {
		j = Y
		k = e
		o = s
		goto c
	}
	t = A
	l = Y
	n = e
d:
	Z = t + 1
	if uint32(Z) < uint32(G) {
		r = Z
		y = l
		e = n
		goto ae
	}
	aa = l
	ab = n
an:
	j = aa
	k = ab
	o = 0
c:
	switch x {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2, 3:
		goto aq
	default:
		p = 4
	case 5:
		goto ar
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	aj = p
	goto G
ad:
	aa = 1
	ab = x
	goto an
af:
	if 31 < uint32(i) {
		t = r
		l = y
		n = e
		goto d
	}
	if int32(1)<<(uint(i)%32)&9728 != 0 {
		goto as
	}
	X = 0
at:
	if X != 0 {
		t = r
		l = y
		n = e
		goto d
	}
	t = r
	l = y
	n = 1
	goto d
as:
	X = base.B2i32(uint32(i) <= 13)
	goto at
ag:
	I = 1
	J = 2
	goto m
ah:
	j = H
	k = e
	o = s
	goto c
ai:
	j = 0
	k = e
	o = s
	goto c
aj:
	j = 0
	k = e
	o = s
	goto c
ak:
	t = A
	l = 0
	n = e
	goto d
al:
	j = 0
	k = e
	o = s
	goto c
am:
	t = A
	l = 0
	n = e
	goto d
ar:
	p = 5
	goto e
ao:
	af = 1
	if (j^-1|k)&af == 0 {
		p = af
		goto e
	}
	ag = 4
	if j&k != 0 {
		goto au
	}
	ah = 3
av:
	if o != 0 {
		goto aw
	}
	ai = ah
ax:
	p = ai
	goto e
ap:
	if k != 0 {
		goto ay
	}
	ad = 1
az:
	if j != 0 {
		goto aA
	}
	ae = 5
aB:
	p = ae
	goto e
aq:
	if o != 0 {
		goto aC
	}
	ac = 2
aD:
	p = ac
	goto e
aC:
	ac = 5
	goto aD
ay:
	ad = 5
	goto az
aA:
	ae = ad
	goto aB
au:
	ah = ag
	goto av
aw:
	ai = ag
	goto ax
I:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27978(m, aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27978(m, aM)
	a = m.M
	Fn27978(m, b)
	a = m.M
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = 18
	goto L
M:
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn27978(m, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn27978(m, aO)
	a = m.M
	Fn27978(m, B)
	a = m.M
	goto N
k:
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	as = 0
	goto j
O:
	al = 0
	if f != 0 {
		goto aE
	}
	am = al
aF:
	if am == 0 {
		goto aG
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if an == aP {
		goto aH
	}
	ao = al
aI:
	ap = ao
aJ:
	if ap != 0 {
		goto Q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aq = base.B2i32(aT == 0)
	goto P
aE:
	am = v
	goto aF
aG:
	ap = base.B2i32(v == f)
	goto aJ
aH:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = Fn27942(m, aQ, aR, an)
	a = m.M
	ao = base.B2i32(aS == 0)
	goto aI
R:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn27978(m, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn27978(m, aV)
	a = m.M
	Fn27978(m, f)
	a = m.M
	goto S
w:
	at = L
	goto x
}
func Fn8741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, A, b, B, g, c, o, C, D, E, F, G, f, d, p, H int32
	var q, I, r, J, e, K, L, N, O, P, Q, s, h, i, j, k int32
	var l, t, R, S, u, v, T, U, w int32
	var x, y, z, V float64
	n = 0
	x = float64(0)
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = -2
	if l2 == n {
		f = g
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(o) <= 250 {
		goto g
	}
	switch o - 251 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	if uint32(l2) < 9 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 9
	G = *(*int32)(unsafe.Add(a, uint32(c)+1))
	f = G
a:
	d = f
b:
	if d == 0 {
		goto k
	}
	if l2 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(d) <= uint32(l2+(B-H)) {
		goto e
	}
	q = 0
	Fn8924(m, q, 2, 8485387, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
d:
	m.G0 = b + 48
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(l-1) <= 5 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	v = Fn11845(m, 0, 8430101, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	U = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if U&64 != 0 {
		goto m
	}
	w = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = C
	goto b
j:
	if uint32(l2) < 4 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 4
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	d = E | F<<16
	goto b
i:
	if uint32(l2) < 3 {
		f = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 3
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	d = D
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 1
	d = -1
	goto b
k:
	p = 0
	h = 9355702
	i = p
	z = x
	j = n
	k = p
	goto f
e:
	if uint32(d) <= 7 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+1))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 12 <= uint32(d) {
		goto p
	}
	y = x
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = e + d
	if N != 0 {
		goto r
	}
	s = 9355702
s:
	h = s
	i = P
	z = y
	j = Q
	k = L*24 + K
	goto f
c:
	return
o:
	r = 0
	Fn8924(m, r, 2, 8813677, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto d
p:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = base.F64_convert_i32_u(O)
	goto q
r:
	s = 9225772
	goto s
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	V = Fn27848(m, float64(10), base.F64_convert_i32_u(6-l))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+20))) = base.I32_trunc_sat_f64_u(base.F64_div(z, V))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	t = Fn11845(m, 0, 8430232, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	S = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if S&64 != 0 {
		goto t
	}
	u = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	goto d
t:
	u = 6
	goto u
m:
	w = 6
	goto n
}
func Fn9074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, R, S, v, T, w, g, x, c, U, V, W, d, b, y, z int32
	var X, A, Y, Z, o, p, aa, B, q, C, h, i, ab, D, ac, ad int32
	var E, r, F, s, j, G, ae, af, ag, H, ah, I, ai, J, K, k int32
	var aj, ak, L, t, l, e, al, am, N, an, ao, ap, aq, ar, as, at int32
	var O, au, av, aw, f, ax, P, ay, az, aA, aB, u, aC, aD, Q, aE int32
	_, _, _ = Y, ar, av
	n = 0
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < n {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if v != 0 {
		goto m
	}
n:
	aE = m.G0
	m.G0 = aE + 32
	return
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = n
	g = n
	x = v
	c = T
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if U&4 != 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = W
	b = V
	y = g
	z = c + 24
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch X {
	case 0:
		goto a
	default:
	case 7:
		goto r
	}
c:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if am != 0 {
		goto s
	}
t:
	if b != 0 {
		goto u
	}
	av = Fn11302(m, l0, d, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
a:
	Q = x - 1
	if Q != 0 {
		w = b
		g = y
		x = Q
		c = z
		goto o
	}
	goto n
p:
	d = g
	b = w
	y = g + 1
	z = c + 16
	goto q
v:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ax) < 2 {
		goto w
	}
	P = Fn11278(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if az&64 != 0 {
		u = P
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aA - 1
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	u = aB
f:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9074(m, u, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto a
r:
	if b != 0 {
		goto x
	}
	G = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ae&4 != 0 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I+(ai|d)<<2)))
	if J == -1 {
		t = G
		goto d
	}
	K = J
z:
	k = K + I
	aj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aj != d {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ak != 0 {
		goto g
	}
	l = k
h:
	if l == 0 {
		goto c
	}
	e = l
A:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if al == 7 {
		goto v
	}
	goto c
x:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == 0 {
		goto B
	}
	o = A
C:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(p+(aa|o)<<2)))
	if B == -1 {
		goto D
	}
	q = B + p
	C = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if C == b {
		s = q
		goto i
	}
	h = q
	i = C
E:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ab != o {
		goto e
	}
	if i == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D != ac {
		goto e
	}
	ad = Fn27942(m, i+16, b+16, D)
	a = m.M
	if ad == 0 {
		s = h
		goto i
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E == -1 {
		goto F
	}
	r = E + p
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if F != b {
		h = r
		i = F
		goto E
	}
	s = r
i:
	j = s
j:
	if j != 0 {
		e = j
		goto A
	}
	goto c
B:
	Y = Fn11765(m, b)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = Z
	goto C
D:
	j = 0
	goto j
F:
	j = 0
	goto j
d:
	l = t
	goto h
y:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(af) {
		goto G
	}
H:
	l = 0
	goto h
G:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = ag + d<<4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if ah != 0 {
		t = H
		goto d
	}
	goto H
I:
	t = G
	goto d
g:
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if L != -1 {
		K = L
		goto z
	}
	goto I
s:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
	goto t
u:
	if l0 != 25636192 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ao != 7 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(b+19)))
	if ap^1112493127|(aq^1397506370) == 0 {
		goto J
	}
k:
	ar = Fn11285(m, l0, b, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto a
J:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if at == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = au - 1
	goto a
b:
	return
w:
	u = f
	goto f
}
func Fn9080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, F, G, v, j, k, l, H, e, f, n, o, g, p, q int32
	var w, x, y, r, I, c, z, J, s, K, h, i, t, A, L, B int32
	var C, D, E, u, N int32
	b = l1
f:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(d-9) < 5 {
		goto b
	}
	switch d {
	case 0:
		goto g
	default:
	case 32:
		goto b
	case 34, 39:
		goto h
	}
	c = 1
	z = d
i:
	switch z & 255 {
	case 0, 9, 10, 11, 12, 13, 32:
		goto j
	default:
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	c = c + 1
	z = J
	goto i
h:
	v = 1
	j = b + v
	k = Fn27955(m, j)
	a = m.M
	l = Fn9485(m, k+v)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		r = l
		goto c
	}
	e = l
	f = 0
k:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f+j))))
	if n == d {
		r = e
		goto c
	}
	if n == 92 {
		goto l
	}
m:
	p = n
	q = f
d:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	w = 1
	x = e + w
	y = q + w
	if uint32(y) < uint32(k) {
		e = x
		f = y
		goto k
	}
	r = x
c:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(I)
	return l
g:
	F = Fn9494(m, 9355702)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
b:
	b = b + 1
	goto f
a:
	return 0
l:
	o = f + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(j+o))))
	if g == 92 {
		p = g
		q = o
		goto d
	}
	if d == g {
		p = g
		q = o
		goto d
	}
	goto m
j:
	s = Fn9485(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 1 {
		u = s
		goto e
	}
	h = s
	i = 0
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
	if t != 92 {
		goto o
	}
	A = i + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	if L == 92 {
		B = A
		goto p
	}
q:
	B = i
p:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(t)
	C = 1
	D = h + C
	E = B + C
	if uint32(E) < uint32(c-1) {
		h = D
		i = E
		goto n
	}
	u = D
e:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(N)
	return s
o:
	if t != 0 {
		goto q
	}
	u = h
	goto e
}
func Fn9235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, A, B, h, g, l, r, n, s, d, C, D, E, F, t, u int32
	var i, e, c, G, H, I, J, K, j, L, N, O, P, v, w, f int32
	var Q, R, k, S, T, x, o, U, y, b, V, W, X, z, p, Y int32
	q = 0
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < q {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	h = l1
	g = l2
	l = q
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if n < r {
		goto i
	}
	i = h
	e = g
	c = l
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if H&2 == 0 {
		goto k
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if 0 <= j {
		goto m
	}
	if c != 0 {
		b = c
		goto a
	}
	z = j
n:
	p = z
d:
	Y = m.G0
	m.G0 = Y + 32
	return p
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = 0
	goto d
o:
	if 0 < b {
		goto p
	}
q:
	z = b
	goto n
a:
	goto o
i:
	s = r - n
	if uint32(s) < uint32(g) {
		goto r
	}
	d = g
s:
	if d != 0 {
		goto t
	}
u:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = D + d
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	F = E | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(F)
	t = d + l
	u = g - d
	if u == 0 {
		b = t
		goto a
	}
	i = h + d
	e = u
	c = t
	goto j
r:
	d = s
	goto s
t:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	base.MemoryCopy(m, h, C+n, d)
	goto u
e:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	T = S | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(T)
	x = e - k
	o = k + c
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if U != 25491428 {
		goto v
	}
w:
	if x != 0 {
		h = i + k
		g = x
		l = o
		goto h
	}
	b = o
	goto a
m:
	if j == 0 {
		b = c
		goto a
	}
	k = j
	goto e
b:
	N = Fn9233(m, l0, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N != 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	w = P - v
	if uint32(w) < uint32(e) {
		goto y
	}
	f = e
z:
	if f <= 0 {
		b = c
		goto a
	}
	if f != 0 {
		goto A
	}
B:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = R + f
	k = f
	goto e
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if I != 1 {
		goto b
	}
	goto l
c:
	return 0
x:
	if c != 0 {
		b = c
		goto a
	}
	p = -1
	goto d
y:
	f = w
	goto z
A:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	base.MemoryCopy(m, i, Q+v, f)
	goto B
v:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(y != 23125868)&base.B2i32(y != 23125904) != 0 {
		b = o
		goto a
	}
	goto w
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = V + b
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	X = W & 65407
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(X)
	goto q
}
func Fn9307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, T, c, b, z, h, U, A, V, B, W, C, X, s, e, i int32
	var j, k, D, E, F, f, l, G, H, I, Y, J, Z, t, u, K int32
	var aa, L, N, ab, n, ac, v, ad, ae, af, ag, o, p, q, ah, ai int32
	var aj, ak, al, O, w, g, am, an, P, x, ao, ap, d int32
	var r, aq, Q, R, ar, as, S int64
	_ = W
	y = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == y {
		d = -1
		goto a
	}
	z = -1
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == z {
		d = z
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if U != 1 {
		o = h
		p = y
		goto c
	}
	A = 64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if V&128 != 0 {
		o = h
		p = A
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto i
	}
j:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(B)
	W = base.B2i32(r == -1)
	if r == -1 {
		goto k
	}
	C = 64
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 12289
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	s = c + 8
	e = 1
	if r == -1 {
		i = -1
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if 2147482 < uint64(Q) {
		i = -1
		goto e
	}
	R = 1000
	ar = *(*int64)(unsafe.Add(a, uint32(b)+16))
	as = base.I64_div_s(ar, R)
	i = base.I32_wrap_i64(Q*R + as)
e:
	j = s
	k = 1
l:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= D {
		goto m
	}
	if uint32(k) < uint32(e) {
		goto f
	}
n:
	ab = Fn12024(m, s, e, i)
	a = m.M
	n = ab
g:
	ac = int32(*(*int16)(unsafe.Add(a, uint32(c)+14)))
	if 0 < n {
		goto o
	}
	v = n
p:
	if v == 0 {
		goto q
	}
	if v < 0 {
		goto r
	}
s:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if af != 0 {
		d = -1
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	o = ag
	p = C
c:
	q = Fn12015(m, o, l1, l2, p)
	a = m.M
	if q < 0 {
		goto t
	}
	if q == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if O == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if w == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if am&1 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	P = an + q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	x = 0
	ao = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Fn9234(m, w, 7, x, x, x, P, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto v
	}
b:
	d = q
a:
	m.G0 = c + 16
	return d
i:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if aq == 0 {
		o = h
		p = A
		goto c
	}
	goto j
k:
	C = B
	goto d
f:
	j = j + 8
	k = k + 1
	goto l
h:
	if E == F {
		goto n
	}
	f = Fn27977(m, 8)
	a = m.M
	if f != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 48
	n = -1
	goto g
m:
	E = Fn12031(m, D)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(e) <= uint32(k) {
		goto h
	}
	if E != F {
		goto h
	}
	goto f
w:
	l = 0
	G = e
x:
	H = l + f
	S = *(*int64)(unsafe.Add(a, uint32(s+l)))
	*(*int64)(unsafe.Add(a, uint32(H))) = S
	I = base.I32_wrap_i64(S)
	if 0 <= I {
		goto y
	}
z:
	J = G - 1
	if J != 0 {
		l = l + 8
		G = J
		goto x
	}
	Z = Fn12024(m, f, e, i)
	a = m.M
	t = f + 6
	u = c + 14
	K = 1
A:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aa)
	L = 8
	N = K - 1
	if N != 0 {
		t = t + L
		u = u + L
		K = N
		goto A
	}
	Fn27978(m, f)
	a = m.M
	n = Z
	goto g
y:
	Y = Fn12031(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = Y
	goto z
o:
	v = ac
	goto p
q:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ad)
	d = -1
	goto a
r:
	ae = *(*int32)(unsafe.Add(a, _consts[18]))
	if ae == 27 {
		goto d
	}
	goto s
t:
	ah = *(*int32)(unsafe.Add(a, _consts[18]))
	if ah == 6 {
		d = 0
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	aj = ai | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(aj)
	goto b
u:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	al = ak | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(al)
	d = 0
	goto a
v:
	return 0
}
func Fn9413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, k, C, c, l, D, E, F, n, o, p, q, d, G, b, r int32
	var H, s, e, I, f, J, K, L, N, t, u, v, O, w, g, P int32
	var x, Q, j, h, R, S, T, i, U, V, W, y, z, A int32
	Fn9414(m, l0+4, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if k != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if p != 0 {
		goto i
	}
j:
	return
b:
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	c = C
	l = k * 24
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if D != 0 {
		goto l
	}
m:
	n = 24
	o = l - n
	if o != 0 {
		c = c + n
		l = o
		goto k
	}
	goto h
l:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9414(m, E, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto m
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	d = q
n:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch G {
	case 0, 14:
		goto e
	default:
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r != 0 {
		goto o
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = v * 24
	g = O
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if P == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Q != b {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if j == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if R != b {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if S&16 != 0 {
		goto d
	}
	Fn9414(m, h, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U != b {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if V&16 != 0 {
		goto a
	}
	Fn9414(m, i, l1, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
a:
	y = 24
	z = w - y
	if z != 0 {
		w = z
		g = g + y
		goto p
	}
e:
	A = d + 24
	if A != q+p*24 {
		d = A
		goto n
	}
	goto j
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = r * 24
	e = H
q:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if I == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if J != b {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if K != 2 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if L&1048640 != 0 {
		goto c
	}
	Fn9414(m, f, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
c:
	t = 24
	u = s - t
	if u != 0 {
		s = u
		e = e + t
		goto q
	}
	goto f
	goto f
}
func Fn9444(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, o, g, p, h, i, A, q, B, c, r, j, s, d int32
	var k, C, t, e, D, E, F, G, u, l, H, f, I, J, K, n int32
	var v, L, N, w, x, O, P, Q, R int32
	_ = Q
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[68]))
	if z != 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if I == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[70]))
	K = *(*int32)(unsafe.Add(a, _consts[71]))
	n = J
	v = K
g:
	if n != 0 {
		w = n
		x = v
		goto h
	}
f:
	L = *(*int32)(unsafe.Add(a, _consts[57]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+44))
	w = N
	x = 0
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, _consts[72]))
	Q = Fn27900(m, P, 9325244, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
	Fn27720(m, 137)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = *(*int32)(unsafe.Add(a, _consts[73]))
	if o != 0 {
		c = o
		goto a
	}
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[68]))
	if p == g {
		c = g
		goto a
	}
	h = p
j:
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if q != 0 {
		h = q
		goto j
	}
	c = g
a:
	r = *(*int32)(unsafe.Add(a, _consts[74]))
	if r != -1 {
		f = r
		goto b
	}
	j = 0
	s = *(*int32)(unsafe.Add(a, _consts[68]))
	if s == j {
		f = j
		goto b
	}
	d = s
m:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto n
	}
o:
	t = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if t != 0 {
		d = t
		goto m
	}
	f = j
b:
	n = c
	v = f
	goto g
p:
	B = *(*int32)(unsafe.Add(a, uint32(i)+104))
	c = B
	goto a
k:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A != 1 {
		goto p
	}
	goto l
q:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if E == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if F != 149 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if G != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[75]))
	if u != 0 {
		l = u
		goto d
	}
c:
	l = e
d:
	H = *(*int32)(unsafe.Add(a, uint32(l)+20))
	f = H
	goto b
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if C != 1 {
		goto q
	}
	goto o
r:
	D = *(*int32)(unsafe.Add(a, uint32(k)+68))
	l = D
	goto d
i:
	return
}
func Fn9567(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, f, j, N, n, O, P, o, g, p, Q, d, e, q, R, k int32
	var r, s, S, t, T, u, v, w, h, x, i, y, z, A, B, C int32
	var D, b, c, E, F, G, H, I, J, K, L int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad int64
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if f == l {
		goto a
	}
	j = l0 + 32
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if N&2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if n == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	P = *(*int32)(unsafe.Add(a, uint32(O+n)))
	o = P
c:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	p = g + f<<4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Q != 1 {
		goto d
	}
	w = f & 3
	if w != 0 {
		goto e
	}
	C = j
	D = g
f:
	if uint32((f-1)&268435455) < 3 {
		goto a
	}
	b = C
	c = D
g:
	W = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	E = 24
	Y = *(*int64)(unsafe.Add(a, uint32(c+E)))
	*(*int64)(unsafe.Add(a, uint32(b+E))) = Y
	F = 16
	Z = *(*int64)(unsafe.Add(a, uint32(c+F)))
	*(*int64)(unsafe.Add(a, uint32(b+F))) = Z
	G = 40
	aa = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = aa
	H = 32
	ab = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = ab
	I = 48
	ac = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ac
	J = 56
	ad = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ad
	K = -64
	L = c - K
	if L != p {
		b = b - K
		c = L
		goto g
	}
a:
	return
b:
	o = l1 + 32
	goto c
d:
	d = j
	e = g
h:
	q = 4
	R = *(*int32)(unsafe.Add(a, uint32(e+q)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	r = 8
	s = *(*int32)(unsafe.Add(a, uint32(e+r)))
	*(*int32)(unsafe.Add(a, uint32(d+r))) = s
	*(*int32)(unsafe.Add(a, uint32(d+q))) = R
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if s&65280 != 0 {
		goto i
	}
j:
	t = 12
	T = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = T
	u = 16
	v = e + u
	if v != p {
		d = d + u
		e = v
		goto h
	}
	goto a
i:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
	goto j
e:
	h = j
	x = w
	i = g
k:
	U = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	y = 16
	z = h + y
	A = i + y
	B = x - 1
	if B != 0 {
		h = z
		x = B
		i = A
		goto k
	}
	C = z
	D = A
	goto f
}
func Fn9691(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, z, A, B, C, c, d, e, D, f, E, g, F, G, H, h int32
	var t, I, J, K, L, u, N, v, O, i, P, j, Q, k, R, S int32
	var T, l, w, U, V, W, X, n, o, p, Y, q, Z, r, aa, ab int32
	var ac, s, x, ad, ae, af, ag, y, ah, ai int32
	_, _, _ = F, R, aa
	b = 0
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < b {
		goto c
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch B - 144 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	v = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if O&v != 0 {
		goto f
	}
g:
	Fn9699(m, l0, l1, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	ai = m.G0
	m.G0 = ai + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto b
	}
	n = l1 + 12
	o = b
h:
	if o != 0 {
		goto i
	}
j:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn9691(m, l0, af, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = o + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(y) < uint32(ah) {
		n = n + 4
		o = y
		goto h
	}
	goto b
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto b
	}
	c = l1 + 12
	d = b
k:
	if d != 0 {
		goto l
	}
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9691(m, l0, K, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = d + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(u) < uint32(N) {
		c = c + 4
		d = u
		goto k
	}
	goto b
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(E) {
		h = f
		t = e
		goto o
	}
	g = f
p:
	F = Fn11736(m, l0, g, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = g
	t = H
o:
	I = 38
	*(*uint8)(unsafe.Add(a, uint32(h+t+15))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	goto m
n:
	g = 1
	goto p
a:
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto q
	}
	k = v
r:
	R = Fn11736(m, l0, k, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = k
	w = T
s:
	U = 63
	*(*uint8)(unsafe.Add(a, uint32(l+w+15))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = l
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = P + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(Q) {
		l = j
		w = i
		goto s
	}
	k = j
	goto r
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(Z) {
		s = q
		x = p
		goto u
	}
	r = q
v:
	aa = Fn11736(m, l0, r, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = r
	x = ac
u:
	ad = 124
	*(*uint8)(unsafe.Add(a, uint32(s+x+15))) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = s
	goto j
t:
	r = 1
	goto v
}
func Fn9743(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, f, x, d, y, k, z, A, B, c, C, D int32
	var E, l, F, n, G, H, I, h, o, J, i, K, e, L, p, q int32
	var r, N, j, s, O, g, P int32
	var Q int64
	t = m.G0
	b = t - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	v = Fn9560(m, u, 8719175, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f < 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if y&1 == 0 {
		goto c
	}
	k = 0
	Fn11869(m, k, 8816075, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
b:
	return
e:
	Fn9533(m, 1, 9211118, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
c:
	A = *(*int32)(unsafe.Add(a, _consts[68]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+27)))
	if B&2 != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(H) <= uint32(f) {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(o) <= uint32(f) {
		goto h
	}
	e = d + f<<4 + 48
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p&65280 == 0 {
		g = e
		goto d
	}
	if p&255 == 10 {
		goto j
	}
	j = e
k:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
	g = j
d:
	Q = *(*int64)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l1))) = Q
	goto a
f:
	c = Fn10019(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	Fn11869(m, 0, 8403319, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l&64 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	if l&128 != 0 {
		goto l
	}
	Fn9438(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
l:
	Fn27978(m, c)
	a = m.M
	goto a
g:
	Fn9533(m, 1, 8652235, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
h:
	J = *(*int32)(unsafe.Add(a, uint32(h)+60))
	i = 4
	K = *(*int32)(unsafe.Add(a, uint32(h)+44))
	e = d + J<<(uint(i)%32) + K<<(uint(i)%32) + (f-o)<<(uint(i)%32) + 48
	goto i
j:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = q + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if N == 0 {
		g = r
		goto d
	}
	j = r
	goto k
}
func Fn9759(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, w, S, h, T, U, x, y, V, d, z, A, B, C, W, X int32
	var Y, D, Z, aa, E, ab, ac, ad, ae, c, i, j, af, F, k, l int32
	var n, G, H, I, o, J, p, b, ag, ah, K, ai, q, r, L, N int32
	var O, e, P, f, Q, R, s, t, u, v, aj int32
	g = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w&-2 != 2 {
		goto l
	}
	h = l0 - -64
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T == 6 {
		goto m
	}
	x = 2
	y = Fn9542(m, h, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y != 0 {
		d = y
		goto e
	}
	s = h
	t = 9
	u = 4
	v = x
f:
	Fn9525(m, t, v, 0, u, s)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
l:
	Fn9524(m, 2, 3)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		s = g
		t = 1
		u = g
		v = g
		goto f
	}
a:
	return
e:
	if w != 2 {
		goto n
	}
	if l2 == 0 {
		goto b
	}
g:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 6 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	D = Fn10037(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if D != 0 {
		c = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
m:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	d = U
	goto e
i:
	return
h:
	if l2 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != i {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
b:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch aa - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
n:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z == 3 {
		goto g
	}
	if z == 2 {
		goto b
	}
	A = 3
	B = l0 + 80
	C = Fn9545(m, B, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	switch C {
	case 0:
		goto b
	default:
		goto g
	case 2:
		s = B
		t = 9
		u = C
		v = A
		goto f
	}
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	c = ae
	goto h
q:
	if l2 != 0 {
		goto s
	}
	E = 8799642
t:
	Fn11863(m, 8192, E, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	if ac != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
s:
	E = 8799575
	goto t
c:
	b = Fn10036(m, d, 0, 128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if b == 0 {
		goto u
	}
	if l2 == 0 {
		goto j
	}
	if c != b {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
o:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != af {
		goto c
	}
	F = 16
	k = 0
	if j == k {
		p = k
		goto k
	}
	l = i + F
	n = d + F
	G = j
v:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if H == I {
		goto w
	}
	p = H - I
k:
	if p != 0 {
		goto c
	}
	goto p
w:
	o = 1
	J = G - o
	if J != 0 {
		l = l + o
		n = n + o
		G = J
		goto v
	}
	p = k
	goto k
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
j:
	if c != b {
		goto x
	}
y:
	R = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto i
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ah&1 != 0 {
		goto A
	}
	O = c
B:
	e = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(e == b)
	if e == b {
		f = P
		goto d
	}
	if e != 0 {
		O = e
		goto B
	}
	f = P
d:
	Q = f
C:
	if Q == 0 {
		R = 2
		goto z
	}
	goto y
A:
	K = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if K == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+288))
	q = ai
	r = K - 1
E:
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = base.B2i32(L == b)
	if L == b {
		f = N
		goto d
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto E
	}
	f = N
	goto d
D:
	Q = 0
	goto C
}
func Fn9861(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, c, q, r, s, g, t, u, d, v, h, w, x, i, j int32
	var y, z, k, l, e, f, A, B, C, n, D, E, o, F, G int32
	_ = A
	p = m.G0
	b = p - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&33554431 == 0 {
		goto b
	}
	if c&16384 != 0 {
		goto c
	}
	if c&131072 != 0 {
		goto d
	}
	if l0 == 0 {
		goto e
	}
	if c&114687 == 1022 {
		goto f
	}
	h = 0
g:
	if h != 0 {
		goto b
	}
	if l0 != 0 {
		goto h
	}
	f = 0
	A = Fn9860(m, f, 124, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn11865(m, 64, 9246870, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = *(*int32)(unsafe.Add(a, _consts[76]))
	if E != 0 {
		goto j
	}
	o = 8652636
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	Fn11865(m, 64, 8641535, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	C = *(*int32)(unsafe.Add(a, _consts[76]))
	if C != 0 {
		goto m
	}
	n = 8652636
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	Fn11865(m, 64, 9246964, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l0 == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q == 1 {
		goto o
	}
p:
	s = *(*int32)(unsafe.Add(a, _consts[76]))
	if s != 0 {
		goto q
	}
	g = 8652636
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	Fn11865(m, 64, 8783371, b - -64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if r == 1 {
		goto l
	}
	goto p
q:
	g = 8879568
	goto r
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, _consts[76]))
	if u != 0 {
		goto s
	}
	d = 8652636
t:
	if c&2 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11865(m, 64, 8783329, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d = 8879568
	goto t
f:
	h = l0
	goto g
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w == 1 {
		goto u
	}
v:
	i = 0
	j = Fn9860(m, i, 124, l0, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 1 {
		goto b
	}
	k = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+27)) = uint8(k)
	l = *(*int32)(unsafe.Add(a, _consts[77]))
	e = *(*int32)(unsafe.Add(a, uint32(l)+44))
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = e + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	goto b
u:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if int32(uint32(c)>>(uint(x)%32))&1 != 0 {
		goto b
	}
	goto v
m:
	n = 8879568
	goto n
j:
	o = 8879568
	goto k
}
func Fn9905(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, y, z, A, k, B, C, l, n, D, E, b, F, o, c, d int32
	var g, p, q, r, h, G, s, H, I, J, t, u, K, L, e, N int32
	var O, P, i, j, Q, v, w, x, R, S, T int32
	var U int64
	_, _ = A, R
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if uint32(f-512) < 4 {
		goto b
	}
	if uint32(f-768) < 3 {
		goto b
	}
	if 1 < uint32((f-263)&65535) {
		goto a
	}
b:
	y = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	if y < 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[78]))
	if l0 == z {
		goto a
	}
e:
	A = 25635944
	k = *(*int32)(unsafe.Add(a, _consts[78]))
	if k <= 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[79]))
	C = *(*int32)(unsafe.Add(a, _consts[80]))
	l = B + C*(k-1)
g:
	n = *(*int32)(unsafe.Add(a, _consts[77]))
	D = *(*int32)(unsafe.Add(a, uint32(n)+68))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	b = D + E*28
	F = *(*int32)(unsafe.Add(a, uint32(n)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(o)
	if o == 1 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if v == 263 {
		goto j
	}
	w = 0
k:
	if v == 264 {
		goto l
	}
	x = w
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q | x
	R = 25635944
	S = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = S - 1
	T = *(*int32)(unsafe.Add(a, _consts[78]))
	if l0 != T {
		goto e
	}
a:
	return
f:
	l = 0
	goto g
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if K != 6 {
		i = u
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[81]))
	e = m.T0[L].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if O&64 == 0 {
		i = e
		goto d
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(P)
	i = e
d:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	j = t + d<<4
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	goto i
o:
	J = *(*int32)(unsafe.Add(a, uint32(c)+124))
	t = J
	goto c
h:
	c = *(*int32)(unsafe.Add(a, _consts[77]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = d + 1
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(d) < uint32(g) {
		goto o
	}
	p = g
	q = g << 4
p:
	r = q + 256
	h = p + 16
	if uint32(h) <= uint32(d) {
		p = h
		q = r
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = h
	G = *(*int32)(unsafe.Add(a, uint32(c)+124))
	s = Fn9486(m, G, r)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+124)) = s
		t = s
		goto c
	}
n:
	return
j:
	w = 2
	goto k
l:
	x = 1
	goto m
}
func Fn10162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, v, f, w, c, b, j, x, k, y, z, l, A, B, n, C int32
	var D, E, o, d, F, p, g, G, q, H, r, I, J, s, K, L int32
	var N, O, P, h, Q, t, R, u, S, T, U, e int32
	_ = N
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w == 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = Fn11668(m, l0+L, i, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if Q == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	u = R - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = U
a:
	return e + 28
d:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = E + j
	d = Fn9485(m, o&-8+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	p = d + 16
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto f
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = G + 1
	if q != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C&D&512 | 22
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + H
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 262
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I&64 != 0 {
		e = l1
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		e = l1
		goto a
	}
j:
	Fn9438(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = l1
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + x
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	l = 262
l:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 != 0 {
		e = l1
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n == 0 {
		goto j
	}
	e = l1
	goto a
k:
	l = 6
	goto l
b:
	return 0
f:
	base.MemoryCopy(m, p, c+16, g)
	goto g
h:
	base.MemoryCopy(m, p+g, b+16, q)
	goto i
}
func Fn10488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, g, u, v, h, d, i, w, j, k, x, y, z, A int32
	var B, C, l, n, D, E, o, e, p, F, q, r, G, H, I, s int32
	var t, J, K int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = m.G0
	b = c + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u == 1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[83]))
	h = 9355702
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i != 0 {
		goto c
	}
	j = h
	k = h
d:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = *(*int32)(unsafe.Add(a, uint32(g)+104))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c+-4))) = l
	*(*int32)(unsafe.Add(a, uint32(c+-12))) = C
	*(*int32)(unsafe.Add(a, uint32(c+-16))) = A
	if l == z {
		goto e
	}
	n = 8446148
f:
	*(*int32)(unsafe.Add(a, uint32(c+-8))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	Fn11869(m, v, 8906788, c+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
g:
	m.G0 = b - -64
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	return K
a:
	E = *(*int32)(unsafe.Add(a, _consts[83]))
	o = 9355702
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p != 0 {
		goto h
	}
	q = o
	r = o
i:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = s
	if s == I {
		goto j
	}
	t = 8446148
k:
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11869(m, E, 8906718, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto g
c:
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = w + 16
	k = 9158084
	goto d
e:
	n = 8401187
	goto f
b:
	return 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = F + 16
	r = 9158084
	goto i
j:
	t = 8401187
	goto k
}
func Fn10907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, i, r, j, k, e, s, t, u, v, w, x, y, z, A int32
	var B, C, D, c, E, F, G, f, H, I, g, l, J, K, L, n int32
	var o, N, O, P, p int32
	var h, Q, q float64
	_ = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = d
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i != 10 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	b = C + 8
	goto d
a:
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if E != 0 {
		goto f
	}
	if c != 0 {
		goto g
	}
	p = l1 + 28
h:
	return p
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(D != 0)
	goto a
e:
	switch i - 3 {
	case 0:
		goto b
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
	default:
	}
o:
	c = 0
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c = base.B2i32(B != 0)
	goto a
p:
	y = Fn11660(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	c = y
	goto a
b:
	c = 1
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x != 3283 {
		goto p
	}
	goto b
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	c = base.B2i32(u != 0)
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto b
	}
	e = 0
	if k == e {
		c = e
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if s != 48 {
		goto b
	}
	c = e
	goto a
j:
	h = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(h, h) != 0 {
		goto q
	}
	q = h
r:
	if base.F64_ne(q, float64(0)) != 0 {
		goto b
	}
	goto o
q:
	Fn11636(m, 18)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		Q = *(*float64)(unsafe.Add(a, uint32(b)))
		q = Q
		goto r
	}
c:
	return 0
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	return G
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + I
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if l&65280 != 0 {
		goto s
	}
t:
	K = 25491588
	L = *(*int32)(unsafe.Add(a, _consts[84]))
	n = L - 1
	*(*int32)(unsafe.Add(a, _consts[84])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto u
	}
v:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	if N != 1 {
		p = o
		goto h
	}
	O = Fn10119(m, l0, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	return O
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[84])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto v
}
func Fn10927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, w, x, y, z, A, B, C, d, j, D, k, e, l, E int32
	var n, f, F, o, p, q, G, H, g, r, I, c, h, J, i, K int32
	var L, s, t, N, O, P, u int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if v&2 != 0 {
		goto d
	}
	Fn11796(m, b+56)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	if B&16 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	if n&65280 == 0 {
		goto b
	}
	f = l
f:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + o
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if q == 0 {
		goto g
	}
	g = p
	r = q
h:
	if r&255 == 10 {
		goto i
	}
	c = g
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	if i&65280 != 0 {
		goto k
	}
	s = i
l:
	if s&255 != 4 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t <= N {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
d:
	w = Fn10924(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return w
	}
a:
	return 0
e:
	Fn11863(m, 8, 8870686, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if k&65280 != 0 {
		f = j
		goto f
	}
	goto b
g:
	Fn10097(m, o, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	g = 25636024
	r = H
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	c = I + 8
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	s = L
	goto l
m:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1
	goto n
}
func Fn11239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, t, b, u, e, v, w, x, y, f, z, A, l, c, B int32
	var C, D, E, g, F, G, n, d, H, I, J, K, h, L, N, o int32
	var i, O, P, Q, R, j, S, p, T, U, k, V, W, X, Y, q int32
	var Z int32
	var aa, ab, ac int64
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if U&1 != 0 {
		goto c
	}
	V = 25637248
	W = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[88])) = W
	X = Fn11222(m, V, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	Z = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (Z - q) >> 4
	return X
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if t&64 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 56
		*(*int32)(unsafe.Add(a, uint32(l2))) = 3
		return 0
	}
	b = 25637248
	u = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[88])) = u
	e = *(*int32)(unsafe.Add(a, _consts[88]))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if v != 0 {
		goto d
	}
	c = e
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+81)))
	if B != 0 {
		goto f
	}
	d = c
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	if H != 0 {
		goto h
	}
	i = d
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	P = *(*int32)(unsafe.Add(a, _consts[89]))
	if P == i {
		goto j
	}
	j = i
k:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = O - 48
	S = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = S + 16
	p = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	T = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (T - p) >> 4
	return 0
d:
	w = *(*int32)(unsafe.Add(a, _consts[89]))
	if w == e {
		goto l
	}
	f = e
m:
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = aa
	A = *(*int32)(unsafe.Add(a, _consts[88]))
	l = A + 16
	*(*int32)(unsafe.Add(a, _consts[88])) = l
	c = l
	goto e
l:
	Fn11217(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, _consts[88]))
		f = y
		goto m
	}
a:
	return 0
f:
	C = *(*int32)(unsafe.Add(a, _consts[89]))
	if C == c {
		goto n
	}
	g = c
o:
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(g))) = ab
	G = *(*int32)(unsafe.Add(a, _consts[88]))
	n = G + 16
	*(*int32)(unsafe.Add(a, _consts[88])) = n
	d = n
	goto g
n:
	Fn11217(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[88]))
	g = E
	goto o
h:
	I = *(*int32)(unsafe.Add(a, _consts[89]))
	if I == d {
		goto p
	}
	h = d
q:
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(h))) = ac
	N = *(*int32)(unsafe.Add(a, _consts[88]))
	o = N + 16
	*(*int32)(unsafe.Add(a, _consts[88])) = o
	i = o
	goto i
p:
	Fn11217(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[88]))
	h = K
	goto q
j:
	Fn11217(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[88]))
	j = R
	goto k
c:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	return k
}
func Fn11250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, v, w, x, S, T, U, V, W, X, Y, Z, e, y, z int32
	var A, g, c, d, B, aa, h, C, ab, i, D, ac, j, E, ad, k int32
	var F, ae, l, G, af, H, I, ag, n, J, ah, K, L, f, ai, o int32
	var aj, p, q, r, N, O, P, s, Q, t, R int32
	u = 5381
	if 8 <= uint32(l2) {
		goto i
	}
	c = l1
	d = u
	B = l2
j:
	switch B - 1 {
	case 0:
		H = c
		I = d
		goto b
	case 1:
		l = c
		G = d
		goto c
	case 2:
		k = c
		F = d
		goto d
	case 3:
		j = c
		E = d
		goto e
	case 4:
		i = c
		D = d
		goto f
	case 5:
		h = c
		C = d
		goto g
	case 6:
		goto k
	default:
		n = d
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+(ah|n)<<2)))
	if K != -1 {
		goto m
	}
n:
	return 0
i:
	b = l1
	v = u
	w = l2
o:
	x = 7
	S = int32(*(*int8)(unsafe.Add(a, uint32(b+x))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	y = S + (T+(U+(V+(W+(X+(Y+(Z+v*e)*e)*e)*e)*e)*e)*e)*e
	z = 8
	A = b + z
	g = w - z
	if uint32(x) < uint32(g) {
		b = A
		v = y
		w = g
		goto o
	}
	c = A
	d = y
	B = g
	goto j
b:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	n = ag + I*33
	goto l
c:
	af = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	H = l + 1
	I = af + G*33
	goto b
d:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	G = ae + F*33
	goto c
e:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	F = ad + E*33
	goto d
f:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	E = ac + D*33
	goto e
g:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	i = h + 1
	D = ab + C*33
	goto f
k:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	h = c + 1
	C = aa + d*33
	goto g
m:
	L = K
p:
	f = L + J
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ai != n|-2147483648 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if o == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aj != l2 {
		goto a
	}
	p = 0
	if l2 == p {
		t = p
		goto h
	}
	q = o + 16
	r = l1
	N = l2
q:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if O == P {
		goto r
	}
	t = O - P
h:
	if t == 0 {
		return f
	}
a:
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if R != -1 {
		L = R
		goto p
	}
	goto n
r:
	s = 1
	Q = N - s
	if Q != 0 {
		q = q + s
		r = r + s
		N = Q
		goto q
	}
	t = p
	goto h
}
func Fn11290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, y, z, A, ad, ae, af, ag, ah, ai, aj, ak, e, B, C int32
	var D, i, c, E, d, al, j, F, am, k, G, an, l, H, ao, n int32
	var I, ap, o, J, aq, K, L, ar, N, h, O, as, at, au, P, av int32
	var Q, R, p, aw, q, ax, r, s, t, S, T, U, u, V, v, W int32
	var ay, az, aA, aB, w, X, aC, Y, Z, aD, aE, aa, aF, aG, aH, aI int32
	var f, g, ab, aJ, aK, aL, aM, ac, aN, aO, aP int32
	var aQ int64
	_, _ = at, aA
	x = 5381
	if 8 <= uint32(l2) {
		goto l
	}
	c = l1
	E = l2
	d = x
m:
	switch E - 1 {
	case 0:
		K = c
		L = d
		goto e
	case 1:
		o = c
		J = d
		goto f
	case 2:
		n = c
		I = d
		goto g
	case 3:
		l = c
		H = d
		goto h
	case 4:
		k = c
		G = d
		goto i
	case 5:
		j = c
		F = d
		goto j
	case 6:
		goto n
	default:
		N = d
	}
o:
	h = N | -2147483648
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O&12 != 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P+(av|h)<<2)))
	if Q == -1 {
		goto c
	}
	R = Q
q:
	p = R + P
	aw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aw != h {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if q == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ax != l2 {
		goto a
	}
	r = 0
	if l2 == r {
		v = r
		goto k
	}
	s = q + 16
	t = l1
	S = l2
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if T == U {
		goto s
	}
	v = T - U
k:
	if v != 0 {
		goto a
	}
	return 0
l:
	b = l1
	y = l2
	z = x
t:
	A = 7
	ad = int32(*(*int8)(unsafe.Add(a, uint32(b+A))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	B = ad + (ae+(af+(ag+(ah+(ai+(aj+(ak+z*e)*e)*e)*e)*e)*e)*e)*e
	C = 8
	D = b + C
	i = y - C
	if uint32(A) < uint32(i) {
		b = D
		y = i
		z = B
		goto t
	}
	c = D
	E = i
	d = B
	goto m
e:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	N = ar + L*33
	goto o
f:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	K = o + 1
	L = aq + J*33
	goto e
g:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	J = ap + I*33
	goto f
h:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	I = ao + H*33
	goto g
i:
	an = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	H = an + G*33
	goto h
j:
	am = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	G = am + F*33
	goto i
n:
	al = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	j = c + 1
	F = al + d*33
	goto j
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + X
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aC + X
	Y = 24
	Z = l2&-8 + Y
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = aE & 128
	if aa != 0 {
		goto u
	}
	aH = Fn9485(m, Z)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	f = aH
v:
	g = w*Y + aD
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa | 22
	ab = f + 16
	if l2 != 0 {
		goto w
	}
x:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+ab))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK & -17
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(g))) = aQ
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = (aM | h) << 2
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(ac+aN)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aP+ac))) = w * 24
	return g
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ay) < uint32(az) {
		goto d
	}
	aA = Fn11287(m, l0, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto d
p:
	if O&8 != 0 {
		goto y
	}
	at = Fn11266(m, l0, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto c
y:
	Fn11264(m, l0)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto d
	}
b:
	return 0
a:
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W != -1 {
		R = W
		goto q
	}
	goto c
s:
	u = 1
	V = S - u
	if V != 0 {
		s = s + u
		t = t + u
		S = V
		goto r
	}
	v = r
	goto k
u:
	aF = Fn9436(m, Z)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	f = aF
	goto v
w:
	base.MemoryCopy(m, ab, l1, l2)
	goto x
}
func Fn11367(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, D, c, f, q, E, r, b, g, j, F, k, s, t, u, G int32
	var l, d, h, v, w, H, e, x, I, J, K, L, N, y, z, n int32
	var O, A, B, P, Q, R, S, T, o, U, C, p, V, W, X, Y int32
	_ = L
	i = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto e
	}
	r = i
f:
	if f == 0 {
		n = i
		goto b
	}
	b = 0
	g = f
	j = i
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	k = F + b<<2
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if s == 0 {
		goto h
	}
	if l1 != s {
		l = b
		d = g
		h = j
		goto c
	}
	if uint32(r) <= uint32(b) {
		goto i
	}
	l = b
	d = g
	h = 1
c:
	v = l + 1
	if uint32(v) < uint32(d) {
		b = v
		g = d
		j = h
		goto g
	}
	if h == 0 {
		n = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if w == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	e = H
	x = w * 24
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if I != 0 {
		goto k
	}
l:
	y = 24
	z = x - y
	if z != 0 {
		e = e + y
		x = z
		goto j
	}
d:
	m.G0 = c + 16
	return
e:
	E = *(*int32)(unsafe.Add(a, uint32(q)+272))
	r = E
	goto f
i:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	Fn11865(m, 64, 9036278, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(n) < uint32(f) {
		goto m
	}
	A = f<<2 + 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if P == 1 {
		goto n
	}
	S = Fn9486(m, B, A)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = S
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = o
	U = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	C = o
	p = U
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = p + 1
	*(*int32)(unsafe.Add(a, uint32(C+p<<2))) = l1
	Fn11368(m, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
h:
	t = g - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = t
	u = (t - b) << 2
	if u != 0 {
		goto q
	}
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	l = b - 1
	d = G
	h = j
	goto c
q:
	base.MemoryCopy(m, k, k+4, u)
	goto r
k:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e+20)))
	L = Fn11360(m, l0, J, K)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto l
	}
a:
	return
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	C = O
	p = n
	goto p
n:
	Q = Fn9492(m, B, A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = Q
	goto o
}
func Fn11655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, c, K, L, b, N, O, d, P, Q, q, r, i, s, R, j int32
	var t, u, S, v, o, g, T, U, V, w, W, X, Y, Z, aa, x int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, y, e, h, am, an int32
	var z, A, k, B, ao, l, C, D, ap, E, p, n, aq, ar, as, at int32
	var f int32
	var F, au, av, G, H, aw, ax, I float64
	var ay, az, aA int64
	J = m.G0
	c = J - 48
	m.G0 = c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 10 {
		goto m
	}
	b = l1
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if N == 10 {
		goto o
	}
	d = l2
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	q = P | Q<<4&240
	if q != 68 {
		goto q
	}
	r = 1
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	switch i + r {
	case 0:
		goto r
	case 1:
		o = r
		goto h
	default:
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	j = R
s:
	t = base.I32_div_s(j, i)
	if j == t*i {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(j), base.F64_convert_i32_s(i))
c:
	v = 5
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	o = 0
h:
	g = o
f:
	if g == 0 {
		f = g
		goto b
	}
	if g == 1 {
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T != 8 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	w = *(*int32)(unsafe.Add(a, uint32(V)+92))
	if w == 0 {
		goto j
	}
	W = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, 4, l0, b, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto d
	}
	f = 0
b:
	m.G0 = c + 48
	return f
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = L + 8
	goto n
o:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = O + 8
	goto p
v:
	G = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(G, float64(0)) != 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(S), G)
	goto c
x:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 0 {
		goto y
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(av, base.F64_convert_i32_s(u))
	goto c
z:
	F = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(F, float64(0)) != 0 {
		goto A
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(au, F)
	goto c
q:
	switch q - 69 {
	case 0:
		goto v
	default:
		o = 2
		goto h
	case 15:
		goto x
	case 16:
		goto z
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != -2147483648 {
		j = s
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4746794007248502784
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	v = 4
	goto u
A:
	g = 1
	goto f
y:
	g = 1
	goto f
w:
	g = 1
	goto f
i:
	if l0 != b {
		goto B
	}
C:
	as = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn11869(m, as, 8632827, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = -1
	goto b
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ad&254 == 4 {
		goto D
	}
	af = Fn11649(m, b, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto E
	}
F:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ah&254 == 4 {
		goto G
	}
	aj = Fn11649(m, d, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != -1 {
		goto k
	}
E:
	Fn11650(m, 9215187, b, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = -1
	if l0 == b {
		f = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = y
	goto b
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Y != 8 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	x = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	if x == 0 {
		goto d
	}
	ab = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 4, l0, b, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto d
	}
	f = 0
	goto b
a:
	return 0
k:
	e = c + 32
	h = c + 16
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	z = am | an<<4&240
	if z != 68 {
		goto H
	}
	A = 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	switch k + A {
	case 0:
		goto I
	case 1:
		p = A
		goto l
	default:
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	l = ao
J:
	C = base.I32_div_s(l, k)
	if l == C*k {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_div(base.F64_convert_i32_s(l), base.F64_convert_i32_s(k))
e:
	E = 5
L:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	p = 0
l:
	n = p
g:
	if n != 0 {
		goto i
	}
	if l0 == b {
		goto M
	}
N:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	aA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	f = 0
	goto b
D:
	ay = *(*int64)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ay
	goto F
G:
	az = *(*int64)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	goto k
O:
	I = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(I, float64(0)) != 0 {
		goto P
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_div(base.F64_convert_i32_s(ap), I)
	goto e
Q:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == 0 {
		goto R
	}
	ax = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_div(ax, base.F64_convert_i32_s(D))
	goto e
S:
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(H, float64(0)) != 0 {
		goto T
	}
	aw = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_div(aw, H)
	goto e
H:
	switch z - 69 {
	case 0:
		goto O
	default:
		p = 2
		goto l
	case 15:
		goto Q
	case 16:
		goto S
	}
I:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B != -2147483648 {
		l = B
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 4746794007248502784
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	E = 4
	goto L
T:
	n = 1
	goto g
R:
	n = 1
	goto g
P:
	n = 1
	goto g
M:
	Fn11796(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto N
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto C
}
func Fn12023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, f, g, b, Q, t, u, v, R, o, e, w, d, h, x, y int32
	var c, S, z, A, B, T, p, i, C, D, U, j, E, k, F, l int32
	var V, G, W, H, X, I, Y, q, J, K, r, s, L, Z, N, O int32
	var aa int32
	var P int64
	n = 0
	if l1 == n {
		goto c
	}
	f = l0
	g = 1
h:
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= b {
		goto i
	}
	if uint32(g) < uint32(l1) {
		goto d
	}
c:
	aa = Fn12024(m, l0, l1, l2)
	a = m.M
	return aa
d:
	f = f + 8
	g = g + 1
	goto h
e:
	if e == w {
		goto c
	}
	d = Fn27977(m, l1<<3)
	a = m.M
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 48
	return -1
i:
	if b < 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, _consts[91]))
	if Q <= b {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, _consts[92]))
	if t == 0 {
		goto m
	}
	u = t + b*20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 <= v {
		o = v
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if R != 1 {
		o = b
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8
	o = -1
f:
	e = o
a:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(l1) <= uint32(g) {
		goto e
	}
	if e != w {
		goto e
	}
	goto d
k:
	e = b
	goto a
l:
	e = b
	goto a
m:
	e = b
	goto a
j:
	h = 0
	x = l1
n:
	y = h + d
	P = *(*int64)(unsafe.Add(a, uint32(l0+h)))
	*(*int64)(unsafe.Add(a, uint32(y))) = P
	c = base.I32_wrap_i64(P)
	if 0 <= c {
		goto o
	}
p:
	C = x - 1
	if C != 0 {
		h = h + 8
		x = C
		goto n
	}
	D = l1 & 3
	U = Fn12024(m, d, l1, l2)
	a = m.M
	if 4 <= uint32(l1) {
		goto q
	}
	J = n
r:
	K = J<<3 | 6
	r = d + K
	s = l0 + K
	L = D
s:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(Z)
	N = 8
	O = L - 1
	if O != 0 {
		r = r + N
		s = s + N
		L = O
		goto s
	}
t:
	Fn27978(m, d)
	a = m.M
	return U
o:
	if c < 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, _consts[91]))
	if S <= c {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, _consts[92]))
	if z == 0 {
		goto w
	}
	A = z + c*20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 0 <= B {
		p = B
		goto g
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if T != 1 {
		p = c
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8
	p = -1
g:
	i = p
b:
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	goto p
u:
	i = c
	goto b
v:
	i = c
	goto b
w:
	i = c
	goto b
q:
	j = 0
	E = n
x:
	k = l0 + j
	F = 6
	l = j + d
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l+F))))
	*(*uint16)(unsafe.Add(a, uint32(k+F))) = uint16(V)
	G = 14
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l+G))))
	*(*uint16)(unsafe.Add(a, uint32(k+G))) = uint16(W)
	H = 22
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l+H))))
	*(*uint16)(unsafe.Add(a, uint32(k+H))) = uint16(X)
	I = 30
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l+I))))
	*(*uint16)(unsafe.Add(a, uint32(k+I))) = uint16(Y)
	q = E + 4
	if l1&-4 != q {
		j = j + 32
		E = q
		goto x
	}
	if D == 0 {
		goto t
	}
	J = q
	goto r
}
func Fn12239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, h, i, aH, k, J, K, L, N, O, l, P, Q, n, R, S int32
	var T, U, j, o, V, W, p, X, Y, q, Z, aa, ab, ac, ad, ae int32
	var af, r, s, t, ag, ah, ai, u, aj, aI, v, ak, w, al, x, am int32
	var c, an, aJ, aK, aL, aM, y, aN, aO, ao, d, z, ap, A, B, b int32
	var aP, aq, aQ, aR, aS, ar, aT, aU, as, aV, aW, at, aX, aY, au, av int32
	var aw, C, ax, D, E, e, F, ay, az, G, aA, aB, aC, H, f, aZ int32
	var aD, I, aE, aF, a0, g int32
	var a1, a2 int64
	aG = m.G0
	h = aG - 16
	m.G0 = h
	i = -1
	if l0 == 0 {
		g = i
		goto a
	}
	if l1 == 0 {
		g = i
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aH == 0 {
		g = i
		goto a
	}
	k = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = base.I32_rotl(J, int32(15))
	L = J ^ 15104
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if N == k {
		goto k
	}
	O = L
	l = 0
	P = K
	Q = N
l:
	n = (O + Q) * 9
	R = base.I32_rotl(n+P, int32(7)) * 5
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1+l))))
	if S != 0 {
		O = n
		l = l + 1
		P = R
		Q = S
		goto l
	}
	T = n
	U = R
m:
	j = T * 9
	o = base.I32_rotl(U+j, int32(7)) * 5
	if l2 == 0 {
		ad = j
		ae = o
		goto n
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if V == 0 {
		goto o
	}
	W = j
	p = 0
	X = o
	Y = V
p:
	q = (W + Y) * 9
	Z = base.I32_rotl(q+X, int32(7)) * 5
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1+p))))
	if aa != 0 {
		W = q
		p = p + 1
		X = Z
		Y = aa
		goto p
	}
	ab = q
	ac = Z
q:
	ad = ab
	ae = ac
n:
	af = ad * 9
	r = base.I32_rotl(ae+af, int32(7)) * 5
	s = af ^ r + base.I32_rotl(r, int32(14))
	t = s ^ r + base.I32_rotl(s, int32(26))
	ag = t ^ s + base.I32_rotl(t, int32(5))
	ah = ag ^ t + base.I32_rotl(ag, int32(24))
	ai = h + 12
	u = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = aI - 1
	ak = v & ah
	w = aj + ak*20
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == u {
		goto r
	}
	x = 0
	am = al
	c = w
s:
	if am != ah|-2147483648 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aJ == 0 {
		goto d
	}
	if l1 != an {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK != l2 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aL == k {
		goto e
	}
d:
	aM = Fn27948(m, an, l1)
	a = m.M
	if aM != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l2 == 0 {
		goto f
	}
	if y == 0 {
		goto f
	}
	aN = Fn27948(m, y, l2)
	a = m.M
	if aN == 0 {
		goto g
	}
b:
	ao = x + (ak + 1)
	if ao&v != 0 {
		goto t
	}
	d = aj
u:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
		A = d
		B = u
		goto h
	}
	ap = x + 1
	if uint32(ap) <= uint32((ao-z)&v) {
		x = ap
		am = z
		c = d
		goto s
	}
	A = d
	B = u
h:
	*(*int32)(unsafe.Add(a, uint32(ai))) = B
	b = A
v:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aP == 0 {
		g = i
		goto a
	}
	if l3 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aq == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[l3].(func(*base.Module, int32, int32))(m, aq, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
i:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aS != 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ar != 0 {
		goto w
	}
x:
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if as != 0 {
		goto y
	}
z:
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if at == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[aX].(func(*base.Module, int32))(m, at)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
j:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = 1
	aw = au - av
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = base.I32_div_s(b-C, int32(20))
	D = ax + av
	E = ax ^ -1
	e = b
A:
	if D&aw != 0 {
		goto B
	}
	F = C
C:
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	if ay != 0 {
		goto D
	}
E:
	G = b + 20
	if uint32(e) < uint32(b) {
		goto F
	}
	aD = G
	I = b
G:
	aE = e - I
	if aE != 0 {
		goto H
	}
I:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0 - 1
	g = aF
a:
	m.G0 = h + 16
	return g
k:
	T = L
	U = K
	goto m
o:
	ab = j
	ac = o
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	b = w
	goto v
e:
	A = c
	B = 1
	goto h
g:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k|aO != 0 {
		goto b
	}
	goto e
f:
	if l2|y != 0 {
		goto b
	}
	goto g
t:
	d = c + 20
	goto u
c:
	return 0
w:
	aT = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[aT].(func(*base.Module, int32))(m, ar)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	goto x
y:
	aV = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[aV].(func(*base.Module, int32))(m, as)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	goto z
B:
	F = e + 20
	goto C
D:
	az = 1
	if aw&(ay+E) != 0 {
		D = D + az
		E = E - az
		e = F
		goto A
	}
	goto E
F:
	aA = C + au*20
	aB = aA - G
	if aB != 0 {
		goto J
	}
K:
	aC = 20
	H = aA - aC
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aZ
	a1 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(H))) = a2
	aD = f + aC
	I = f
	goto G
J:
	base.MemoryCopy(m, b, G, aB)
	goto K
H:
	base.MemoryCopy(m, I, aD, aE)
	goto I
}
func Fn12447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, D, E, p, q, r, F, s, G, c, t, u, v, f, w, g int32
	var H, x, y, h, z, I, i, J, K, d, L, N, O, P, Q, R int32
	var S, j, k, T, A, l, B, U, n, e, C, V, W, X, o, Y int32
	b = 0
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < b {
		goto i
	}
	if l0 == 0 {
		e = b
		goto a
	}
	if l1 == 0 {
		e = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 18 {
		e = b
		goto a
	}
	if l0 == l1 {
		e = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 18 {
		e = b
		goto a
	}
	if p == 3 {
		goto j
	}
	if q == 2 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = U
l:
	if l1 != n {
		C = n
		goto e
	}
	e = l1
a:
	o = e
f:
	Y = m.G0
	m.G0 = Y + 32
	return o
i:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = Fn12443(m, V, l1, l0, C, 0, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	o = W
	goto f
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if r != 0 {
		goto m
	}
n:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if k != 0 {
		goto q
	}
r:
	if j != 0 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	Fn12410(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	o = l0
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = Fn12635(m, F, r, -1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if s == 0 {
		e = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto c
	}
	if c == l0+44 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t == 0 {
		i = c
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+80))
	if u == 0 {
		i = c
		goto g
	}
	v = -1
	if c == 0 {
		h = v
		goto h
	}
	f = u
u:
	if f == 0 {
		h = v
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w != 0 {
		goto v
	}
w:
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if y != 0 {
		f = y
		goto u
	}
	h = 0
h:
	z = h
x:
	if z != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = I
g:
	J = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[J].(func(*base.Module, int32))(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
	goto n
b:
	return 0
v:
	g = w
y:
	if uint32(c) < uint32(g+20) {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(uint32(H) < uint32(c)) {
		z = 1
		goto x
	}
z:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != 0 {
		g = x
		goto y
	}
	goto w
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == 2 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l1 == P {
		goto B
	}
C:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if R != l1 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto p
A:
	N = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if N != l1 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = O
	goto d
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	goto C
q:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = j
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = k
	goto t
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A == 0 {
		goto D
	}
	l = A
E:
	B = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if B != 0 {
		l = B
		goto E
	}
	n = l
	goto l
D:
	C = 0
	goto e
}
func Fn12545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, B, C, j, D, b, E, k, e, g, l, n, F, d, G, o int32
	var H, I, J, f, p, K, L, N, O, P, h, q, r, s, Q, t int32
	var u, R, v, w, S, x, y, T, z, U, A, V int32
	var c, W int64
	i = 0
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < i {
		goto e
	}
	j = 0
	D = *(*int32)(unsafe.Add(a, _consts[94]))
	b = m.T0[D].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	z = j
g:
	A = z
h:
	V = m.G0
	m.G0 = V + 32
	return A
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn12543(m, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		A = 0
		goto h
	}
a:
	return 0
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	W = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if r != 0 {
		goto k
	}
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto m
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != 0 {
		goto o
	}
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x != 0 {
		goto q
	}
c:
	z = b
	goto g
i:
	e = j
	g = k
	l = i
r:
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, _consts[94]))
	d = m.T0[F].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d != 0 {
		goto s
	}
t:
	if e != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	goto j
d:
	if e != 0 {
		goto x
	}
	h = d
y:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q != 0 {
		e = h
		g = q
		l = d
		goto r
	}
	goto w
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	if n == 0 {
		goto d
	}
	o = Fn12622(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	if o != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[I].(func(*base.Module, int32))(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto t
u:
	f = e
z:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[L].(func(*base.Module, int32))(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[O].(func(*base.Module, int32))(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto z
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	h = e
	goto y
k:
	s = Fn12622(m, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	if s == 0 {
		goto b
	}
	goto l
m:
	u = Fn12622(m, t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if u == 0 {
		goto b
	}
	goto n
o:
	w = Fn12622(m, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	if w == 0 {
		goto b
	}
	goto p
q:
	y = Fn12622(m, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if y == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, G, f, j, H, u, v, w, x, y, d, e, I, J, g, z int32
	var K, k, l, h, c, n, o, p, A, L, B, N, q, r, s, C int32
	var O, D, E, P, t, F, Q, R, S, T, U, b int32
	i = 0
	G = m.G0
	f = G - 16
	m.G0 = f
	if l0 == i {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 0 {
		goto h
	}
	w = 9355702
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x != 0 {
		goto j
	}
	y = 9355702
k:
	d = w
	e = y
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if I == 0 {
		goto m
	}
	g = i
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		b = g
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = K
o:
	if k <= 0 {
		b = g
		goto a
	}
	l = k
p:
	h = l - 1
	c = *(*int32)(unsafe.Add(a, uint32(z+h<<2)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == n {
		goto c
	}
	if n == 0 {
		goto b
	}
	o = n
	p = e
q:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A != L {
		goto r
	}
	B = 1
	if A != 0 {
		o = o + B
		p = p + B
		goto q
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == q {
		t = c
		goto d
	}
	if q == 0 {
		E = c
		goto e
	}
	r = q
	s = d
s:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C != O {
		goto t
	}
	D = 1
	if C != 0 {
		r = r + D
		s = s + D
		goto s
	}
	t = c
d:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if F == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	T = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, Q, t, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto v
	}
	b = T
a:
	m.G0 = f + 16
	return b
f:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	Fn12644(m, l2, j, 115, j, 9303953, f)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		b = i
		goto a
	}
v:
	return 0
g:
	u = 9355702
	d = u
	e = u
	goto l
h:
	w = v
	goto i
j:
	y = x
	goto k
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	g = base.B2i32(J == 0)
	goto n
w:
	b = g
	goto a
r:
	if base.B2i32(l < 2) == 0 {
		l = h
		goto p
	}
	goto w
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if P == 0 {
		t = E
		goto d
	}
	b = 0
	goto a
b:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if N != 0 {
		k = h
		goto o
	}
	if c != 0 {
		goto c
	}
	E = 0
	goto e
t:
	b = 0
	goto a
u:
	b = 1
	goto a
}
func Fn12704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, u, e, v, h, w, x, i, y, z, j, A, B, C, D int32
	var E, F, f, d, G, g, H, k, I, l, n, J, o, p, c, K int32
	var q, L, N, O, r, P, Q, s, R, S, T, U int32
	_, _ = A, R
	t = *(*int32)(unsafe.Add(a, _consts[94]))
	b = m.T0[t].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	base.MemoryFill(m, b, int32(0), int32(100))
	if l2 != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, _consts[95]))
	if f == 0 {
		goto b
	}
	d = Fn27955(m, f)
	a = m.M
	if uint32(d-61) < 4294967236 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	G = base.I32_div_u_s(int32(60), d&255)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	g = 0
h:
	if d != 0 {
		goto i
	}
j:
	k = g + 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k < I {
		g = k
		goto h
	}
b:
	l = 1
	if l3&l == 0 {
		goto k
	}
	n = l
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
m:
	if l3&256 != 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, _consts[96]))
	if J != 0 {
		goto o
	}
	o = l3
p:
	p = o
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	c = b
c:
	if c == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = Fn12606(m, l0, 0, l1, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	if q != 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn12184(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 0 {
		goto t
	}
u:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 0 {
		goto v
	}
d:
	T = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[T].(func(*base.Module, int32))(m, c)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return 0
	}
a:
	return 0
e:
	e = 0
	Fn12202(m, e, e, e, 7, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	goto c
f:
	h = Fn12179(m, l2, 1, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		goto w
	}
	E = Fn12622(m, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	goto g
w:
	Fn12703(m, 0, h, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto x
	}
y:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 0 {
		goto z
	}
A:
	C = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	goto c
x:
	y = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[y].(func(*base.Module, int32))(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto y
z:
	A = Fn12596(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto A
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, b+24+H*g, f, d)
	goto j
k:
	if l3&128 == 0 {
		goto m
	}
	n = 2
	goto l
n:
	p = l3
	goto q
o:
	o = l3 | 4
	goto p
r:
	return 0
s:
	return c
t:
	P = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[P].(func(*base.Module, int32))(m, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto u
v:
	R = Fn12596(m, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13147(m *base.Module, l0 int32) {
	a := m.M
	var g, h, z, c, i, A, B, C, D, E, F, G, j, H, I, k int32
	var J, K, l, e, n, o, L, b, p, N, O, q, P, Q, r, R int32
	var S, T, U, V, f, s, t, W, X, u, Y, d, v, Z, aa, ab int32
	var ac, ad, ae, af, ag, w, ah, ai, x, aj, ak, y, al, am, an int32
	g = 0
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h != 0 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < l {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u != 0 {
		goto k
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if y != 0 {
		goto m
	}
b:
	am = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[am].(func(*base.Module, int32))(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 0 < z {
		goto n
	}
	k = h
o:
	J = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[J].(func(*base.Module, int32))(m, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
n:
	c = 4
	i = g
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = *(*int32)(unsafe.Add(a, uint32(A+c-4)))
	Fn12417(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	E = *(*int32)(unsafe.Add(a, uint32(D+c)))
	F = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[F].(func(*base.Module, int32))(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = i + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j < H {
		c = c + 12
		i = j
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = I
	goto o
a:
	return
g:
	e = 0
	n = l
	o = g
q:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(L+e)))
	if b != 0 {
		goto r
	}
	f = n
s:
	s = o + 1
	if s < f {
		e = e + 4
		n = f
		o = s
		goto q
	}
	goto h
r:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto t
	}
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 0 {
		goto v
	}
w:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto x
	}
y:
	T = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[T].(func(*base.Module, int32))(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = V
	goto s
t:
	N = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[N].(func(*base.Module, int32))(m, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto u
v:
	P = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[P].(func(*base.Module, int32))(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto w
x:
	R = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[R].(func(*base.Module, int32))(m, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto y
i:
	W = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[W].(func(*base.Module, int32))(m, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto j
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < Y {
		goto z
	}
	x = u
A:
	aj = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[aj].(func(*base.Module, int32))(m, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto l
z:
	d = 4
	v = 0
B:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+d-4)))
	ab = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[ab].(func(*base.Module, int32))(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+d)))
	af = *(*int32)(unsafe.Add(a, _consts[93]))
	m.T0[af].(func(*base.Module, int32))(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = v + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w < ah {
		d = d + 8
		v = w
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = ai
	goto A
m:
	Fn13187(m, y)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13400(m *base.Module, l0 int32) {
	a := m.M
	var g, h, i, w, x, y, e, j, z, d, k, A, B, l, C, D int32
	var n, E, F, o, G, H, p, I, J, K, L, N, O, P, Q, R int32
	var S, T, b, q, r, c, s, t, U, V, W, X, Y, Z, f, u int32
	var aa, v, ab, ac, ad, ae, af, ag int32
	g = 0
	if l0 == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = h - i
	if i < h {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15598(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y != 0 {
		goto c
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15841(m, J, 8975150, 285)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15841(m, L, 8975150, 286)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15841(m, O, 8975150, 287)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn16858(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn16858(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = l0 + 68
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 0 {
		goto e
	}
	v = q
f:
	Fn15841(m, v, 8974993, 453)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn15841(m, ac, 8975150, 292)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15841(m, ae, 8975150, 294)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15841(m, l0, 8975150, 296)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	e = 16
	j = g
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = z + e
	k = d - 16
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn17028(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	l = d - 12
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn15598(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = d - 8
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn16528(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	o = d - 4
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn15841(m, G, 8975150, 257)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	p = j + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(p) < uint32(I) {
		e = e + 20
		j = p
		goto g
	}
	goto d
e:
	c = q + 16
	s = 0
	t = r
h:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U == 9326 {
		goto i
	}
	f = t
j:
	u = s + 1
	if uint32(u) < uint32(f) {
		c = c + 36
		s = u
		t = f
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	v = aa
	goto f
i:
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn15841(m, V, 8974993, 450)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Fn15841(m, X, 8974993, 451)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = Z
	goto j
}
func Fn13641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, C, g, D, n, E, F, o, G, H, I, J, p, q, r, s int32
	var K, L, j, t, k, N, O, P, u, Q, R, S, T, v, w, x int32
	var d, l, U, h, e, i, V, W, X, f, Y, Z, aa, y, z, ab int32
	var ac, ad, A, B, ae, af, ag, ah, b int32
	c = 0
	C = m.G0
	g = C - 16
	m.G0 = g
	if l2 == c {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if D == 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(n)+116))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+40)))
	if F&8 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o < 772 {
		goto g
	}
	if o == 65536 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if G == 116 {
		b = c
		goto a
	}
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if I < 772 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if J == 116 {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if 10 < uint32(p) {
		goto c
	}
	if int32(1)<<(uint(p)%32)&1027 != 0 {
		b = c
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if 8 < uint32(r) {
		goto l
	}
	s = Fn13425(m, r, q)
	a = m.M
	if s == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+1012))
	L = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = base.B2i32(K&L != 0)
h:
	if j != 0 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if base.B2i32(2 <= uint32(t-979))&base.B2i32(t != 811) != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if N != 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q != 65536 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if R < 772 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if 771 < S {
		b = c
		goto a
	}
	if l0 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	if v != 0 {
		d = v
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x != 0 {
		d = x
		goto i
	}
d:
	d = 0
i:
	if d == 0 {
		b = c
		goto a
	}
	l = 0
	if d == l {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	h = U
p:
	if h <= 0 {
		z = l
		goto j
	}
	e = l
q:
	i = 0
	if d == i {
		f = i
		goto e
	}
	if e < 0 {
		f = i
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V <= e {
		f = i
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W+e<<2)))
	f = X
e:
	Y = Fn13649(m, l0, f, 65537, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	if Y == 0 {
		goto r
	}
k:
	y = e + 1
	if h != y {
		e = y
		goto q
	}
	b = 0
a:
	m.G0 = g + 16
	return b
l:
	j = 0
	goto h
m:
	j = 1
	goto h
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = Fn13646(m, ab, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	B = 8
	ae = A<<(uint(B)%32) | int32(uint32(A)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ag = Fn13422(m, l0, l1, ac, af, g+14)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	b = ag
	goto a
n:
	O = *(*int32)(unsafe.Add(a, uint32(k)+116))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+40)))
	if P&8 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u < 772 {
		goto b
	}
	if u == 65536 {
		goto b
	}
	b = c
	goto a
j:
	if z == h {
		b = 0
		goto a
	}
	goto b
o:
	h = -1
	goto p
f:
	return 0
r:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if aa&528 != 0 {
		z = e
		goto j
	}
	goto k
	goto k
}
func Fn13855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, b, l, w, x, n, y, z, e, o, A, p, q, f, g, r int32
	var d, B, C, h, D, E, F, G, H, I, J, K, i, L, N, O int32
	var P, j, Q, s, R, S, t, T, k, U, u, c int32
	v = m.G0
	b = v - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if w != 0 {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l)+444))
	if n == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = q
	g = p
f:
	if f == 0 {
		goto g
	}
	r = f - 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(d) <= uint32(r) {
		goto h
	}
i:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1890, 8792606)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 50, 110, h, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = h
b:
	m.G0 = b + 16
	return c
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if x != 0 {
		c = 1
		goto b
	}
	goto d
e:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1912, 8642480)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	o = 110
	Fn13931(m, l0, o, o, e, e)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = e
		goto b
	}
a:
	return 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(a, uint32(l)+448))
	G = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, E, b+12, b+11, p, q, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto j
	}
k:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1928, 8642480)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 40, 110, i, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = i
	goto b
h:
	if d != 0 {
		f = r - d
		g = d + g + 1
		goto f
	}
	goto i
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2216))
	Fn15841(m, N, 8975409, 1936)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	j = Fn15838(m, P, 8975409, 1937)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2216)) = j
	if j == 0 {
		goto m
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if k != 0 {
		goto n
	}
o:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+904)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+2220)) = k
	c = u
	goto b
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if I != 0 {
		goto l
	}
	goto k
m:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2220)) = s
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1940, 8642480)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = 0
	Fn13931(m, l0, 80, 786691, t, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = s
	goto b
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, j, U, k)
	goto o
}
func Fn14096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, z, b, o, p, A, f, B, C, d, D, E, F, G, H, I int32
	var J, K, i, L, N, q, O, P, r, s, Q, R, S, t, u, T int32
	var j, k, v, U, V, w, l, W, X, e, g, Y, Z, aa, x, ab int32
	var ac, n, y, ad, ae, c int32
	var af int64
	_, _ = B, E
	h = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l0 == h {
		f = h
		goto d
	}
	p = Fn15611(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto d
	}
	c = 0
b:
	m.G0 = b + 80
	return c
d:
	B = Fn14963(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = Fn14101(m, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn14964(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	j = f
	k = 8969735
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	if l1 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != 0 {
		goto h
	}
	l = b + 72
i:
	W = Fn14935(m, l, 9060949, k, j, 135, l4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	e = l
	g = W
j:
	if g == 0 {
		goto c
	}
	Y = Fn14897(m, g, l2, b+76)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14922(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x == 0 {
		goto c
	}
	ab = Fn15454(m, x, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if l1 == 0 {
		c = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	c = n
	goto b
a:
	return 0
e:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = Fn14029(m, b, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8977907, 57, 8610401)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 13, 203, i, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14103(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = i
	goto b
m:
	if f != 0 {
		u = f
		goto n
	}
	q = b + 12
	if q != 0 {
		goto o
	}
p:
	r = b + 16
	s = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = Fn16076(m, r, 50, Q, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto q
	}
	t = s
r:
	u = t
n:
	Fn14103(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = u
	k = 8637626
	goto f
k:
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(af) < 2 {
		goto m
	}
	goto l
o:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	goto p
q:
	t = r
	goto r
g:
	v = b + 72
	U = Fn14935(m, v, 9060949, k, j, 135, l4, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = v
	g = U
	goto j
h:
	l = l1
	goto i
c:
	y = 0
	if e == l1 {
		c = y
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn15598(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = y
	goto b
}
func Fn14420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, t, O, P, Q, u, j, k, l, v, n, d, w, x, y, e int32
	var z, f, g, b, A, B, C, o, p, q, D, h, i, E, F, G int32
	var H, r, I, J, s, K, L, N, R, S int32
	c = base.I32_div_s(l2, int32(32))
	t = c + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = Fn14345(m, l0, t+O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		return 0
	}
	if P == 0 {
		return 0
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = 2
		l = j + c<<(uint(k)%32)
		v = u << (uint(k) % 32)
		n = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*int32)(unsafe.Add(a, uint32(n+v-4)))
		w = 0
		x = w - l2
		y = 31
		e = x & y
		z = w - e
		f = int32(uint32(z)>>8) | z
		*(*int32)(unsafe.Add(a, uint32(l+v))) = int32(uint32(d)>>(uint(x)%32)) & f
		g = l2 & y
		b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if b < k {
			s = d
		} else {
			if b&1 != 0 {
				o = b
				p = d
			} else {
				A = b - 1
				B = 2
				C = *(*int32)(unsafe.Add(a, uint32(n+b<<(uint(B)%32)-8)))
				*(*int32)(unsafe.Add(a, uint32(l+A<<(uint(B)%32)))) = int32(int64(d<<(uint(g)%32)) | int64(int32(uint32(C)>>(uint(e)%32))&f))
				o = A
				p = C
			}
			if b == 2 {
				s = p
			} else {
				q = 2
				D = o << (uint(q) % 32)
				h = D + c<<(uint(q)%32) + j - 8
				i = n + D - 12
				E = o + q
				F = p
				for {
					G = 4
					H = *(*int32)(unsafe.Add(a, uint32(i+G)))
					*(*int32)(unsafe.Add(a, uint32(h+G))) = int32(int64(int32(uint32(H)>>(uint(e)%32))&f) | int64(F<<(uint(g)%32)))
					r = *(*int32)(unsafe.Add(a, uint32(i)))
					*(*int32)(unsafe.Add(a, uint32(h))) = int32(int64(int32(uint32(r)>>(uint(e)%32))&f) | int64(H<<(uint(g)%32)))
					I = 8
					J = E - 2
					if 3 < J {
						h = h - I
						i = i - I
						E = J
						F = r
						continue
					}
					break
					break
				}
				s = r
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l))) = s << (uint(g) % 32)
		L = j
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(K+c<<2))) = 0
		L = K
	}
	if uint32(l2+31) < 63 {
	} else {
		N = c << 2
		if N == 0 {
		} else {
			base.MemoryFill(m, L, int32(0), N)
		}
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t + S
	return 1
}
func Fn14436(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, s, d, c, t, u, W, v, X, w, Y, i, j, Z, x, y int32
	var z, A, k, l, B, aa, n, C, o, D, E, b, e, F, G, H int32
	var ab, ac, I, J, ad, K, ae, L, N, af, O, ag, p, f, ah, P int32
	var ai, Q, R, S, T, g, h, U, aj, ak, q, V int32
	if l1 != 0 {
		goto b
	}
	o = int32(uint32(l2) >> 1)
	if o == 0 {
		goto a
	}
	D = o & 3
	E = l0 + l2
	if 8 <= uint32(l2) {
		goto c
	}
	S = l0
	T = E
d:
	g = S
	h = T - 1
	U = D
e:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aj)
	q = 1
	V = U - q
	if V != 0 {
		g = g + q
		h = h - q
		U = V
		goto e
	}
a:
	return
b:
	if l2 == 0 {
		goto a
	}
	r = l2 & 3
	s = l0 + l2
	if 4 <= uint32(l2) {
		goto f
	}
	z = s
	A = l1
g:
	k = z - 1
	l = A
	B = r
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aa)
	n = 1
	C = B - n
	if C != 0 {
		k = k - n
		l = l + n
		B = C
		goto h
	}
	goto a
f:
	d = s
	c = l1
	t = l2 & -4
i:
	u = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d-u))) = uint8(W)
	v = 2
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+u))))
	*(*uint8)(unsafe.Add(a, uint32(d-v))) = uint8(X)
	w = 3
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+v))))
	*(*uint8)(unsafe.Add(a, uint32(d-w))) = uint8(Y)
	i = 4
	j = d - i
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+w))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Z)
	x = c + i
	y = t - i
	if y != 0 {
		d = j
		c = x
		t = y
		goto i
	}
	if r == 0 {
		goto a
	}
	z = j
	A = x
	goto g
c:
	b = l0
	e = E
	F = o & 2147483644
j:
	G = 1
	H = e - G
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ab)
	I = 2
	J = e - I
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = b + G
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ad)
	L = 3
	N = e - L
	af = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	O = b + I
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(af)
	p = 4
	f = e - p
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	P = b + L
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ah)
	Q = b + p
	R = F - p
	if R != 0 {
		b = Q
		e = f
		F = R
		goto j
	}
	if D == 0 {
		goto a
	}
	S = Q
	T = f
	goto d
}
func Fn14565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, A, p, B, C, q, D, f, r, E, s, c, k, g, F int32
	var G, H, d, I, J, K, L, N, t, u, O, v, P, w, Q, R int32
	var x, S, h, T, i, U, j, V, W, X, Y, Z, aa, ab, y, ac int32
	var b, ad, ae, z, af, e, ag, l int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = o + 1
	if base.B2i32(n < o) == 0 {
		l = n
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn16077(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	switch p - 22 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if p != 1059 {
		goto m
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if q != 0 {
		f = q
		goto f
	}
	e = 0
b:
	if e != 0 {
		l = 1
		goto e
	}
	Fn17028(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = 0
e:
	return l
m:
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8986778, 507, 8552413)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 46, 152, z, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = 0
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	s = E
o:
	if 0 < s {
		goto p
	}
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = Fn16077(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	switch w - 22 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	if w != 1059 {
		goto t
	}
s:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if x != 0 {
		h = x
		goto g
	}
	b = 0
c:
	if b == 0 {
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = 1
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = D + 12
	goto f
a:
	return 0
n:
	s = -1
	goto o
p:
	c = 0
u:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	if k == g {
		d = g
		goto d
	}
	if c < 0 {
		d = g
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F <= c {
		d = g
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+c<<2)))
	d = H
d:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = Fn16828(m, J, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto h
	}
	Fn17028(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = 1
	goto b
h:
	t = c + 1
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	v = O
w:
	if t < v {
		c = t
		goto u
	}
	goto q
v:
	v = -1
	goto w
t:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8986778, 507, 8552413)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 46, 152, y, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = 0
	goto c
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T != 0 {
		goto i
	}
	i = Fn16444(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if i != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto i
	}
	b = 0
	goto c
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = S + 12
	goto g
i:
	j = Fn14131(m, 23344344)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if j != 0 {
		goto z
	}
j:
	b = 0
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 9548
	goto y
z:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	X = Fn16457(m, W, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		b = j
		goto c
	}
	Fn14126(m, j, 23344344)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn14753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, t, g, u, v, w, b, x, h, y, z, A, d, B int32
	var C, D, E, i, F, j, e, G, H, I, J, K, L, f, N, O int32
	var P, Q, R, S, k, T, U, V, W, l, X, Y, n, o, p, Z int32
	var aa, ab, c, ac int32
	var ad int64
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto g
	}
	if l0 == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = Fn14783(m, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
j:
	c = 0
c:
	ac = m.G0
	m.G0 = ac + 32
	return c
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8985643, 609, 8624765)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 16, 786690, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		c = 0
		goto c
	}
a:
	return 0
i:
	if l1&4 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	d = Fn14785(m, y, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = Fn14789(m, d, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
d:
	if l1&2 == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto b
	}
	e = Fn14790(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = Fn14791(m, e, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
f:
	if l1&1 == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L == 0 {
		goto b
	}
	f = Fn14340(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if f == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = Fn14344(m, f, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	k = *(*int32)(unsafe.Add(a, uint32(S)+180))
	if k == 0 {
		goto e
	}
	T = m.T0[k].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
e:
	if l1&128 != 0 {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	l = 36
	X = Fn15810(m, 8, b+l, l0+l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if o == 0 {
		goto n
	}
	p = 3
	if l1&p != p {
		goto b
	}
	Z = m.T0[o].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		c = b
		goto c
	}
b:
	Fn14757(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
k:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ad
	goto l
m:
	c = b
	goto c
n:
	c = b
	goto c
}
func Fn15358(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, D, E, e, d, g, F, h, i, G, j, k, b, H, c, l int32
	var n, o, p, q, r, s, t, u, v, w, x int32
	var y, I, z, J, A, B, C int64
	f = 0
	D = m.G0
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = f - E&1
	*(*int32)(unsafe.Add(a, uint32(D-16)+12)) = e
	d = f
	y = 0
	for {
		g = l0 + d
		F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
		h = l1 + d
		I = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
		z = base.I64_extend_i32_u(F&e) + (y + I)
		*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(z)
		i = 4
		G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
		J = int64(*(*uint32)(unsafe.Add(a, uint32(h+i))))
		A = 32
		B = base.I64_extend_i32_u(G&e) + (J + int64(uint64(z)>>(uint(A)%64)))
		*(*uint32)(unsafe.Add(a, uint32(g+i))) = uint32(B)
		C = int64(uint64(B) >> (uint(A) % 64))
		j = d + 8
		if j != 56 {
			d = j
			y = C
			continue
		}
		break
		break
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = 31
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k<<(uint(b)%32) | int32(uint32(H)>>(uint(c)%32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l<<(uint(b)%32) | int32(uint32(n)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n<<(uint(b)%32) | int32(uint32(k)>>(uint(c)%32))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o<<(uint(b)%32) | int32(uint32(l)>>(uint(c)%32))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p<<(uint(b)%32) | int32(uint32(o)>>(uint(c)%32))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q<<(uint(b)%32) | int32(uint32(p)>>(uint(c)%32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r<<(uint(b)%32) | int32(uint32(q)>>(uint(c)%32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s<<(uint(b)%32) | int32(uint32(r)>>(uint(c)%32))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t<<(uint(b)%32) | int32(uint32(s)>>(uint(c)%32))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u<<(uint(b)%32) | int32(uint32(t)>>(uint(c)%32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v<<(uint(b)%32) | int32(uint32(u)>>(uint(c)%32))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = w<<(uint(b)%32) | int32(uint32(v)>>(uint(c)%32))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = base.I32_wrap_i64(C)<<(uint(b)%32) | int32(uint32(x)>>(uint(c)%32))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x<<(uint(b)%32) | int32(uint32(w)>>(uint(c)%32))
	return
}
func Fn15812(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, f, G, o, H, I, J, u, K, v, L, w, x, N, b, y int32
	var O, c, d, g, p, h, P, Q, R, i, z, S, j, A, e, T int32
	var B, q, r, k, U, C, s, l, V, W, X, n, t, Y, Z, aa int32
	var ab, ac, D, E, ad, ae, af int32
	F = m.G0
	f = F - 80
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = Fn15763(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	if 18 <= uint32(l0) {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.B2i32(L == 1) == 0 {
		goto b
	}
	w = o + l0<<2
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	b = N
j:
	if b <= 0 {
		goto e
	}
	if 10 <= uint32(b) {
		goto k
	}
	c = f
l:
	d = 0
	g = c
m:
	p = *(*int32)(unsafe.Add(a, uint32(w+4)))
	h = 0
	if p == h {
		i = h
		goto c
	}
	if d < 0 {
		i = h
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if P <= d {
		i = h
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+d<<2)))
	i = R
c:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	z = d + 1
	if b != z {
		d = z
		g = g + 8
		goto m
	}
	Fn27931(m, c, b, 8, 10088)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = c
	A = b
n:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if T == 0 {
		goto f
	}
	B = j + 4
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if r == q {
		t = q
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	if r == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	C = U
p:
	if C <= k {
		t = q
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = 0
	if s == l {
		n = l
		goto d
	}
	if k < 0 {
		n = l
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if V <= k {
		n = l
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W+k<<2)))
	n = X
d:
	t = n
g:
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l1, t, l2, Y, Z, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	D = A - 1
	if D != 0 {
		j = j + 8
		A = D
		goto n
	}
	if c == f {
		goto b
	}
	E = c
q:
	Fn15841(m, E, 8987578, 411)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn16448(m, ae)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		*(*int64)(unsafe.Add(a, uint32(l2))) = 0
		m.G0 = f + 80
		return
	}
a:
	return
h:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8987578, 37, 8722876)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 15, 524550, u, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
e:
	E = 0
	goto q
i:
	b = -1
	goto j
k:
	y = Fn15743(m, b, 8, 8987578, 388)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	c = y
	goto l
o:
	C = -1
	goto p
}
func Fn16363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, j, k, C, h, D, E, l, F, G, H, I, J, K, i int32
	var L, d, N, e, O, n, o, P, Q, R, S, T, U, p, f, q int32
	var V, W, X, Y, Z, aa, g, ab, r, s, t, u, v, w, ac, x int32
	var ad, y, z, A, ae, c int32
	var af, ag, ah, ai int64
	B = m.G0
	b = B - 48
	m.G0 = b
	j = b + 8
	k = b + 4
	if j != 0 {
		goto f
	}
g:
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if k == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = E
c:
	l = 1
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = Fn16077(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 912 {
		c = l
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	switch I + 1 {
	case 0:
		c = l
		goto b
	default:
	case 17:
		goto i
	}
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8985666, 665, 8864898)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 4, 149, i, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 48
	return c
f:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto c
a:
	return 0
i:
	d = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = Fn14072(m, 23544564, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if e != 0 {
		goto j
	}
	Fn16346(m, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = d
	goto b
k:
	if l0 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p == 0 {
		goto d
	}
	f = l0 + 48
	if f == 0 {
		goto d
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	V = Fn16362(m, p, b+44, b+40, b+36, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		c = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	g = b + 12
	if g == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	af = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(g))) = ag
	r = 1
m:
	if r == 0 {
		c = d
		goto b
	}
	s = b + 12
	if s == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	t = 1
o:
	if t == 0 {
		c = d
		goto b
	}
	u = b + 12
	if u == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aa
	v = 1
q:
	if v == 0 {
		c = d
		goto b
	}
	w = b + 12
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ac
	x = 1
s:
	if x == 0 {
		c = d
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = 0
	z = b + 12
	if z == y {
		A = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ad
	A = 1
t:
	if A == 0 {
		c = d
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ae
	ah = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
d:
	c = 1
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n == 0 {
		goto e
	}
	o = Fn14181(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	if o != 0 {
		goto e
	}
	Fn16346(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn16346(m, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = d
	goto b
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn16346(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	goto k
l:
	r = 0
	goto m
n:
	t = 0
	goto o
p:
	v = 0
	goto q
r:
	x = 0
	goto s
}
func Fn16589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, d, c, q, r, i, e, g, s, t, u, b, v, f, j, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, k int32
	var N, l, O, P, n, Q, R, S, o, T, U, V, W, X, h int32
	p = m.G0
	d = p - 16
	m.G0 = d
	c = Fn14131(m, 23552844)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8985758, 380, 8629876)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 34, 524301, n, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	Fn14126(m, c, 23552844)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = 0
e:
	m.G0 = d + 16
	return h
g:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8985758, 408, 8629876)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 34, 106, o, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 9155146
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(d))) = 9155195
	Fn14957(m, 4, d)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	return 0
f:
	if l2 == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = r
i:
	if i <= 0 {
		h = c
		goto e
	}
	e = 0
j:
	g = 0
	if l2 == g {
		b = g
		goto d
	}
	if e < 0 {
		b = g
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s <= e {
		b = g
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t+e<<2)))
	b = u
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = Fn16577(m, c, l1, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < j {
		goto c
	}
	if j < 0 {
		goto b
	}
	x = Fn27948(m, f, 8601947)
	a = m.M
	if x == 0 {
		goto k
	}
	A = Fn27948(m, f, 9135830)
	a = m.M
	if A == 0 {
		goto l
	}
	D = Fn27948(m, f, 9136019)
	a = m.M
	if D == 0 {
		goto m
	}
	G = Fn27948(m, f, 9079129)
	a = m.M
	if G == 0 {
		goto n
	}
	J = Fn27948(m, f, 8523673)
	a = m.M
	if J != 0 {
		goto g
	}
	K = Fn16578(m, c+12, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
c:
	k = e + 1
	if l2 == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = N
p:
	if k < l {
		e = k
		goto j
	}
	h = c
	goto e
h:
	i = -1
	goto i
k:
	y = Fn16794(m, b, c+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	goto b
l:
	B = Fn16794(m, b, c+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	goto b
m:
	E = Fn16794(m, b, c+20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	goto b
n:
	H = Fn16794(m, b, c+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto c
	}
	goto b
o:
	l = -1
	goto p
}
func Fn16697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, v, ab, ac, ad, ae, b, w, af, x, h, f, l, i, ag, ah int32
	var ai, c, y, aj, ak, z, al, A, n, am, B, an, ao, ap, C, D int32
	var aq, E, F, o, ar, as, G, at, H, au, p, av, e, I, J, aw int32
	var K, L, ax, N, g, q, j, ay, az, aA, d, O, aB, aC, P, aD int32
	var Q, r, aE, R, aF, aG, aH, S, T, aI, U, V, s, aJ, aK, W int32
	var aL, X, aM, t, aN, Y, Z, aO, aa, u int32
	k = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == k {
		goto h
	}
	b = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	x = af
k:
	if x <= 0 {
		goto g
	}
	h = k
	f = k
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 0
	if l == i {
		c = i
		goto c
	}
	if f < 0 {
		c = i
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if ag <= f {
		c = i
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+f<<2)))
	c = ai
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if b != aj {
		e = h
		goto b
	}
	if b == 0 {
		goto m
	}
n:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = base.B2i32(aq == 0)
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F != 0 {
		goto o
	}
	H = E
p:
	if H == 0 {
		goto q
	}
	if h == 2 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	p = Fn16698(m, b, l0, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if p == 0 {
		e = 2
		goto b
	}
	if p != 47 {
		u = p
		goto d
	}
	e = 1
b:
	I = f + 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aw
t:
	if I < K {
		h = e
		f = I
		goto l
	}
	if e != 1 {
		goto g
	}
	return 47
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = Fn16077(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		b = base.B2i32(ad == 1208)
		goto i
	}
a:
	return 0
d:
	return u
g:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == 0 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ax
v:
	if 0 < N {
		goto w
	}
x:
	u = 0
	goto d
j:
	x = -1
	goto k
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(al)))
	n = *(*int32)(unsafe.Add(a, uint32(z)+12))
	am = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = n - am
	if B != 0 {
		goto y
	}
	if n == 0 {
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ap = Fn27942(m, an, ao, n)
	a = m.M
	C = ap
A:
	D = C
B:
	if D != 0 {
		e = h
		goto b
	}
	goto n
y:
	C = B
	goto A
z:
	D = 0
	goto B
o:
	o = Fn14035(m, F, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if o != 0 {
		goto C
	}
D:
	G = 0
E:
	Fn14339(m, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	H = G
	goto p
C:
	as = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if as == 0 {
		G = E
		goto E
	}
	goto D
q:
	return 49
r:
	e = 2
	goto b
s:
	K = -1
	goto t
u:
	N = -1
	goto v
w:
	g = 0
F:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = 0
	if q == j {
		d = j
		goto e
	}
	if g < 0 {
		d = j
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if ay <= g {
		d = j
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az+g<<2)))
	d = aA
e:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if b != aB {
		goto f
	}
	if b == 0 {
		goto G
	}
H:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = base.B2i32(aI == 0)
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V != 0 {
		goto I
	}
	X = U
J:
	if X == 0 {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	t = Fn16698(m, b, l0, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if t == 47 {
		goto f
	}
	if t != 0 {
		u = t
		goto d
	}
	return 48
f:
	Y = g + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Z == 0 {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aO
M:
	if Y < aa {
		g = Y
		goto F
	}
	goto x
G:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aD)))
	r = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = r - aE
	if R != 0 {
		goto N
	}
	if r == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(P)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	aH = Fn27942(m, aF, aG, r)
	a = m.M
	S = aH
P:
	T = S
Q:
	if T != 0 {
		goto f
	}
	goto H
N:
	S = R
	goto P
O:
	T = 0
	goto Q
I:
	s = Fn14035(m, V, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if s != 0 {
		goto R
	}
S:
	W = 0
T:
	Fn14339(m, s)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	X = W
	goto J
R:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aK == 0 {
		W = U
		goto T
	}
	goto S
K:
	return 49
L:
	aa = -1
	goto M
}
func Fn16744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, b, g, f, l, i, n, o, j, p, q, h, r, s, t int32
	var e, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, d int32
	c = 0
	k = m.G0
	b = k - 80
	m.G0 = b
	g = l3 + 4
	f = c
f:
	if l1 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = l
h:
	if i <= f {
		goto i
	}
	if f == 0 {
		goto d
	}
	n = Fn14245(m, l2, 9355080)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 < n {
		goto d
	}
	d = c
b:
	m.G0 = b + 80
	return d
g:
	i = -1
	goto h
i:
	d = 1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	j = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	p = Fn14268(m, l2, 9337397, b - -64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		d = c
		goto b
	}
	h = 0
	if l1 == h {
		e = h
		goto c
	}
	if f < 0 {
		e = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= f {
		e = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+f<<2)))
	e = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	u = Fn14268(m, l2, 9296820, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = Fn16751(m, l2, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= 0 {
		d = c
		goto b
	}
	z = Fn14245(m, l2, 9355080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z <= 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	B = Fn14268(m, l2, 9295838, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		d = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = Fn16751(m, l2, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		d = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G != 0 {
		goto j
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P != 0 {
		goto l
	}
e:
	X = Fn14245(m, l2, 9355080)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 1 {
		f = j
		goto f
	}
	d = c
	goto b
a:
	return 0
j:
	H = Fn14245(m, l2, 9355080)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	J = Fn14268(m, l2, 9157117, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		d = c
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = Fn16530(m, l2, L, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		d = c
		goto b
	}
	goto k
l:
	Q = Fn14245(m, l2, 9355080)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	S = Fn14268(m, l2, 9337078, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S <= 0 {
		d = c
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = Fn16809(m, l2, U, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= 0 {
		d = c
		goto b
	}
	goto e
	goto e
}
func Fn17208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, b, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab int32
	var f, n, o, p, q, r, s, t, g, ac, ad, y, z, u, c, i int64
	var v, d, e, h, C, j, k, D, E, l, F, w, G, A, x, H int64
	var I, B, J int64
	K = m.G0
	b = K - 16
	m.G0 = b
	if l1&7 != 0 {
		L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
		N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(N)
		O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
		*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(O)
		P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
		*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(P)
		Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(Q)
		R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(R)
		S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
		*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(S)
		T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
		*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(T)
		U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(U)
		V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
		*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(V)
		W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
		*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(W)
		X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
		*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(X)
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(Y)
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(Z)
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aa)
		ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ab)
		f = *(*int64)(unsafe.Add(a, uint32(b)))
		n = 56
		o = 65280
		p = 40
		q = 16711680
		r = 24
		s = 4278190080
		t = 8
		g = *(*int64)(unsafe.Add(a, uint32(b)+8))
		y = f<<(uint(n)%64) | f&o<<(uint(p)%64) | (f&q<<(uint(r)%64) | f&s<<(uint(t)%64)) | (int64(uint64(f)>>(uint(t)%64))&s | int64(uint64(f)>>(uint(r)%64))&q | (int64(uint64(f)>>(uint(p)%64))&o | int64(uint64(f)>>(uint(n)%64))))
		z = g<<(uint(n)%64) | g&o<<(uint(p)%64) | (g&q<<(uint(r)%64) | g&s<<(uint(t)%64)) | (int64(uint64(g)>>(uint(t)%64))&s | int64(uint64(g)>>(uint(r)%64))&q | (int64(uint64(g)>>(uint(p)%64))&o | int64(uint64(g)>>(uint(n)%64))))
	} else {
		ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		ad = *(*int64)(unsafe.Add(a, uint32(l1)))
		y = ac
		z = ad
	}
	u = 63
	c = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y<<(uint(u)%64) | int64(uint64(z)>>(uint(c)%64))
	i = 0
	v = -2233785415175766016
	*(*int64)(unsafe.Add(a, uint32(b))) = (i-z&c)&v ^ int64(uint64(y)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	d = *(*int64)(unsafe.Add(a, uint32(b)))
	e = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = d
	h = d<<(uint(u)%64) | int64(uint64(e)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = e ^ h
	C = int64(uint64(d) >> (uint(c) % 64))
	j = C ^ (i-e&c)&v
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = j
	k = C<<(uint(u)%64) | int64(uint64(h)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = d ^ j
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = e ^ k
	D = k ^ h
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = D
	E = int64(uint64(j) >> (uint(c) % 64))
	l = E ^ (i-h&c)&v
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = e ^ D
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = d ^ l
	F = j ^ l
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = F
	w = E<<(uint(u)%64) | int64(uint64(k)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = d ^ F
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = e ^ w
	G = w ^ h
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = G
	A = k ^ w
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = A
	x = (i-k&c)&v ^ int64(uint64(l)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = e ^ G
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = e ^ A
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = x ^ d
	H = A ^ h
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = H
	I = x ^ j
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = I
	B = x ^ l
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = e ^ H
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = d ^ I
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = d ^ B
	J = B ^ j
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = J ^ d
	m.G0 = b + 16
	return
}
func Fn17390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, x, c, r, s, h, i, f, g, j, y, z, A, t, B, C int32
	var D, k, d, e, u, v, E, F, G, H, n, I, J, K, L, o int32
	var N, w, O, P, Q, R, p, S, T, U, V, q, W, b int32
	l = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	if l0 == l {
		b = l
		goto b
	}
	r = 1
	if l1 == 0 {
		b = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		b = r
		goto b
	}
	h = s
	i = l1
	f = 0
	g = l
	j = l
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch y - 105 {
	case 0:
		goto g
	default:
		k = f
		d = g
		e = j
	case 2:
		goto h
	}
c:
	u = i + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		h = v
		i = u
		f = k
		g = d
		j = e
		goto f
	}
	if d == 0 {
		goto d
	}
	E = Fn15912(m, d, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J == 32 {
		goto d
	}
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8988881, 157, 8530091)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 105, o, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = o
b:
	m.G0 = c + 16
	return b
e:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8967481, t, 8612692)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = 0
	goto b
h:
	A = Fn27948(m, 8685434, h+1)
	a = m.M
	if A != 0 {
		k = f
		d = g
		e = j
		goto c
	}
	if g == 0 {
		k = f
		d = i
		e = j
		goto c
	}
	t = 123
	goto e
g:
	z = Fn27948(m, 8685448, h+1)
	a = m.M
	if z != 0 {
		k = f
		d = g
		e = j
		goto c
	}
	if f == 0 {
		k = i
		d = g
		e = i
		goto c
	}
	t = 112
	goto e
a:
	return 0
d:
	w = 1
	if e == 0 {
		b = w
		goto b
	}
	O = Fn15912(m, e, c+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T == 16 {
		b = w
		goto b
	}
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8988881, 168, 8530091)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 57, 109, q, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	b = q
	goto b
i:
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8988881, 153, 8530091)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 103, n, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	b = n
	goto b
j:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8988881, 164, 8530091)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 57, 103, p, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	b = p
	goto b
}
func Fn17799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b int32
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int64
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 424 <= uint32(b) {
		goto a
	}
	return 0
b:
	if l3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 424
		return 1
	}
	return 0
a:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 3564118898783765835
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(l1)
	c = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+372)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = c
	d = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+368)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = d
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+376)))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = f
	g = int64(*(*int32)(unsafe.Add(a, uint32(l0)+396)))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l2)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+128)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l2)+136)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l2)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l2)+160)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l2)+168)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l2)+176)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l2)+184)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(l2)+192)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(l2)+200)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(l2)+208)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	*(*int64)(unsafe.Add(a, uint32(l2)+216)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*int64)(unsafe.Add(a, uint32(l2)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	*(*int64)(unsafe.Add(a, uint32(l2)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	*(*int64)(unsafe.Add(a, uint32(l2)+240)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	*(*int64)(unsafe.Add(a, uint32(l2)+248)) = G
	if l3 != 0 {
		goto c
	}
d:
	base.MemoryCopy(m, l2+256, l0+200, int32(168))
	return 1
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 424
	goto d
}
func Fn18120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, f, r, s, t, g, u, v, h, w, b, x, y, z, A int32
	var B, C, c, D, E, F, G, i, H, I, J, j, K, L, k, N int32
	var d, O, P, Q, R, l, S, T, e, U, V, W, X, n, Y, Z int32
	var aa, o, ab int32
	_, _ = D, U
	if l3 != 0 {
		goto e
	}
	if l4&1 != 0 {
		goto f
	}
	if l4&2 != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1521, 8859883)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 524550, o, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1521, 8859883)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 524550, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
f:
	if l2 == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if v&61440 == 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 524550, i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
h:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 786690, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
i:
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17066(m, w, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		c = h
		goto b
	}
	if l5 != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn16134(m, 11811, l0, 9010644, b, l2, A, 10246, l0+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = base.B2i32(0 < B)
b:
	D = Fn14230(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return c
j:
	y = Fn15952(m, l0+16, l5, l6)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		c = h
		goto b
	}
	goto k
g:
	if l2 == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if L&61440 == 0 {
		goto m
	}
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 524550, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
l:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 786690, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
m:
	k = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17066(m, N, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		e = k
		goto c
	}
	if l5 != 0 {
		goto n
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = 0
	S = Fn16134(m, 11812, l0, 9011309, d, l2, R, l, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = base.B2i32(0 < S)
c:
	U = Fn14230(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return e
n:
	P = Fn15952(m, l0+16, l5, l6)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		e = k
		goto c
	}
	goto d
	goto d
}
func Fn18345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, f, r, s, t, g, u, v, h, w, b, x, y, z, A int32
	var B, C, c, D, E, F, G, i, H, I, J, j, K, L, k, N int32
	var d, O, P, Q, R, l, S, T, e, U, V, W, X, n, Y, Z int32
	var aa, o, ab int32
	_, _ = D, U
	if l3 != 0 {
		goto e
	}
	if l4&1 != 0 {
		goto f
	}
	if l4&2 != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1727, 8864075)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 524550, o, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1727, 8864075)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 524550, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
f:
	if l2 == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if v&61440 == 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 524550, i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
h:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 786690, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
i:
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17066(m, w, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		c = h
		goto b
	}
	if l5 != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn16134(m, 11811, l0, 9010644, b, l2, A, 10246, l0+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = base.B2i32(0 < B)
b:
	D = Fn14230(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return c
j:
	y = Fn15952(m, l0+16, l5, l6)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		c = h
		goto b
	}
	goto k
g:
	if l2 == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if L&61440 == 0 {
		goto m
	}
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 524550, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
l:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 786690, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
m:
	k = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17066(m, N, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		e = k
		goto c
	}
	if l5 != 0 {
		goto n
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = 0
	S = Fn16134(m, 11812, l0, 9011309, d, l2, R, l, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = base.B2i32(0 < S)
c:
	U = Fn14230(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return e
n:
	P = Fn15952(m, l0+16, l5, l6)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		e = k
		goto c
	}
	goto d
	goto d
}
func Fn18355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, f, r, s, t, g, u, v, h, w, b, x, y, z, A int32
	var B, C, c, D, E, F, G, i, H, I, J, j, K, L, k, N int32
	var d, O, P, Q, R, l, S, T, e, U, V, W, X, n, Y, Z int32
	var aa, o, ab int32
	_, _ = D, U
	if l3 != 0 {
		goto e
	}
	if l4&1 != 0 {
		goto f
	}
	if l4&2 != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1749, 8864216)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 524550, o, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1749, 8864216)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 524550, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
f:
	if l2 == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if v&61440 == 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 524550, i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
h:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 786690, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
i:
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17066(m, w, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		c = h
		goto b
	}
	if l5 != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn16134(m, 11811, l0, 9010644, b, l2, A, 10246, l0+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = base.B2i32(0 < B)
b:
	D = Fn14230(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return c
j:
	y = Fn15952(m, l0+16, l5, l6)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		c = h
		goto b
	}
	goto k
g:
	if l2 == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if L&61440 == 0 {
		goto m
	}
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 524550, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
l:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 786690, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
m:
	k = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17066(m, N, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		e = k
		goto c
	}
	if l5 != 0 {
		goto n
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = 0
	S = Fn16134(m, 11812, l0, 9011309, d, l2, R, l, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = base.B2i32(0 < S)
c:
	U = Fn14230(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return e
n:
	P = Fn15952(m, l0+16, l5, l6)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		e = k
		goto c
	}
	goto d
	goto d
}
func Fn18357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, f, r, s, t, g, u, v, h, w, b, x, y, z, A int32
	var B, C, c, D, E, F, G, i, H, I, J, j, K, L, k, N int32
	var d, O, P, Q, R, l, S, T, e, U, V, W, X, n, Y, Z int32
	var aa, o, ab int32
	_, _ = D, U
	if l3 != 0 {
		goto e
	}
	if l4&1 != 0 {
		goto f
	}
	if l4&2 != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1751, 8864189)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 524550, o, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1751, 8864189)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 524550, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
f:
	if l2 == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if v&61440 == 4096 {
		goto i
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 524550, i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
h:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 786690, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
i:
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17066(m, w, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		c = h
		goto b
	}
	if l5 != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn16134(m, 11811, l0, 9010566, b, l2, A, 10246, l0+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = base.B2i32(0 < B)
b:
	D = Fn14230(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return c
j:
	y = Fn15952(m, l0+16, l5, l6)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		c = h
		goto b
	}
	goto k
g:
	if l2 == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if L&61440 == 4096 {
		goto m
	}
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1259, 8854502)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 524550, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
l:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 786690, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
m:
	k = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17066(m, N, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		e = k
		goto c
	}
	if l5 != 0 {
		goto n
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = 0
	S = Fn16134(m, 11812, l0, 9011256, d, l2, R, l, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = base.B2i32(0 < S)
c:
	U = Fn14230(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return e
n:
	P = Fn15952(m, l0+16, l5, l6)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		e = k
		goto c
	}
	goto d
	goto d
}
func Fn18716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, p, q, r, f, s, t, c, g, u, v, h, w, x, y, i int32
	var z, A, B, C, j, D, E, F, k, G, H, I, J, l, K, n int32
	var L, N, O, P, b, o, Q, e int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if p == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if l1 == 0 {
		goto e
	}
	if l3 == 0 {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(A) < uint32(c) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	if l4 == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(H) <= 31 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n != 0 {
		goto k
	}
	O = Fn17928(m, l1, c, l3, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = O
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o == 0 {
		e = b
		goto c
	}
	Fn15844(m, o, 32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	e = b
c:
	return e
d:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8980079, 186, 8789573)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 128, f, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = f
		goto b
	}
a:
	return 0
e:
	g = 0
	if l2|l4 == g {
		e = g
		goto c
	}
	if l2 != 0 {
		goto l
	}
m:
	if l4 == 0 {
		e = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 32
	return 1
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto m
f:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8980079, 203, 8789573)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 248, 8609422, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = h
	goto b
g:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8980079, 209, 8789573)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 247, 8598770, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = i
	goto b
h:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8980079, 213, 8789573)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 106, 8711131, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = j
	goto b
i:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8980079, 221, 8789573)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 247, 8598814, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = k
	goto b
j:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8980079, 225, 8789573)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 57, 106, 8711183, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = l
	goto b
k:
	L = Fn17925(m, l1, c, l3, n, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = L
	goto b
}
func Fn18835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, y, e, p, q, f, h, i, k, l, j, z, A, B, r, C int32
	var D, E, n, c, d, o, s, t, F, G, H, I, J, K, L, N int32
	var O, u, P, v, Q, R, w, x, S, b int32
	g = 0
	y = m.G0
	e = y - 16
	m.G0 = e
	if l0 == g {
		b = g
		goto a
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
	f = l1
	h = 0
	i = q
	k = g
	l = g
	j = g
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch z - 101 {
	case 0:
		goto h
	default:
		n = h
		c = k
		d = l
		o = j
	case 11:
		goto i
	}
c:
	s = f + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		f = s
		h = n
		i = t
		k = c
		l = d
		j = o
		goto g
	}
	if c != 0 {
		goto j
	}
k:
	u = 1
	if d == 0 {
		b = u
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P == 4 {
		goto l
	}
	b = 0
a:
	m.G0 = e + 16
	return b
l:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, Q, 8975800, 427)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	if v == w {
		b = u
		goto a
	}
	x = Fn15852(m, v, 8975800, 430)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	b = base.B2i32(x != 0)
	goto a
d:
	b = 0
	goto a
e:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn14960(m, 8964398, r, 8614125)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	Fn14961(m, 57, 252, 8908320, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto d
m:
	if j == 0 {
		n = h
		c = k
		d = f
		o = f
		goto c
	}
	r = 484
	goto e
f:
	n = h
	c = k
	d = l
	o = j
	goto c
i:
	B = Fn27948(m, 8549525, i+1)
	a = m.M
	if B == 0 {
		goto m
	}
	goto f
h:
	A = Fn27948(m, 8407715, i+1)
	a = m.M
	if A != 0 {
		goto f
	}
	if h == 0 {
		n = f
		c = f
		d = l
		o = j
		goto c
	}
	r = 473
	goto e
b:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 + 9
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if F != G {
		goto d
	}
	H = Fn15926(m, c, e+12, 57, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn15843(m, J, K, 8975800, 452)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	O = N | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(O)
	goto k
}
func Fn18928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, h, l, n, c, o, d, p, q, r, s, t, u, v, i int32
	var w, x, y, z, A, B, C, j, D, E, F, G, H, e int32
	var f, g, I, J, K, L, N, O, P, Q int64
	k = m.G0
	b = k - 112
	m.G0 = b
	h = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l == 0 {
		e = h
		goto c
	}
	if l1&3 == 0 {
		e = h
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n == 0 {
		e = h
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = Fn15838(m, o, 8975846, 116)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	if l1&1 != 0 {
		goto d
	}
	g = 6148914691236517205
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = Fn17925(m, d, t, b+48, b+80, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = u
e:
	if i != 1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = Fn17929(m, b+16, d, w, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 1 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	J = *(*int64)(unsafe.Add(a, uint32(b)+48))
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	L = *(*int64)(unsafe.Add(a, uint32(b)+56))
	N = *(*int64)(unsafe.Add(a, uint32(b+32)))
	O = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	P = *(*int64)(unsafe.Add(a, uint32(b+40)))
	Q = *(*int64)(unsafe.Add(a, uint32(b+72)))
	if I^J|(K^L)|(N^O|(P^Q)) != 0 {
		goto b
	}
	j = 1
f:
	Fn15844(m, b+80, 32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15844(m, b+48, 32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15844(m, b+16, 32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn15843(m, d, G, 8975846, 159)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = j
c:
	m.G0 = b + 112
	return e
b:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8975846, 151, 8444813)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn14961(m, 57, 158, 8787967, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		j = 0
		goto f
	}
a:
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = Fn17928(m, d, q, b+48, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = r
	goto e
}
func Fn18935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, b, l, e, d, i, f, g, j, r, s, h, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, n, S, T, U, o, V, W, k, X, Y, p int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	q = m.G0
	c = q - 80
	m.G0 = c
	if l1 != 4 {
		k = 0
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if e != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if v == 0 {
		goto d
	}
	w = Fn17920(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Fn15848(m, e, P, 8975846, 537)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15844(m, c+16, 64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = b
j:
	m.G0 = c + 80
	return p
c:
	Fn15844(m, c+16, 64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn17911(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = 0
	goto j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		k = b
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn15848(m, e, V, 8975846, 544)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = b
	goto c
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	Fn14961(m, 57, 158, n, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if y == 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if z&4 == 0 {
		goto g
	}
	A = Fn17920(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = Fn18936(m, e, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	goto b
i:
	d = c + 16
	i = 0
	if b == i {
		j = i
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f == 0 {
		j = i
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ac
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ag
	j = 1
h:
	if j == 0 {
		goto f
	}
	ah = *(*int64)(unsafe.Add(a, uint32(c)+48))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = e + s - 32
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	aj = *(*int64)(unsafe.Add(a, uint32(c+56)))
	ak = *(*int64)(unsafe.Add(a, uint32(h+8)))
	al = *(*int64)(unsafe.Add(a, uint32(c - -64)))
	am = *(*int64)(unsafe.Add(a, uint32(h+16)))
	an = *(*int64)(unsafe.Add(a, uint32(c+72)))
	ao = *(*int64)(unsafe.Add(a, uint32(h+24)))
	if ah^ai|(aj^ak)|(al^am|(an^ao)) == 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8975846, 361, 8932818)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = 8933010
		goto e
	}
a:
	return 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	G = Fn17919(m, e, F, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	L = Fn18928(m, b, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto d
k:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8975846, 529, 8936993)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 8408482
	goto e
}
func Fn19100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, r, b, h, s, t, u, v, w, x, y, i, z, A, j, B int32
	var C, D, E, f, F, G, H, k, I, l, J, K, L, n, o, p int32
	var N, O, P, Q, q, R, S, e, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, g, ae, d int32
	var af, ag, ah, ai, aj int64
	_ = J
	c = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = Fn19101(m, l0, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		d = c
		goto b
	}
	if l1 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8974021, 320, 8474629)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 114, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b + 48
	return d
a:
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = l0 + 8
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = Fn15022(m, A, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		d = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	f = Fn15110(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f <= 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == 0 {
		goto g
	}
	n = l
h:
	o = 0
	p = l0 + 704
	N = Fn17606(m, o, o, b, 23704616, 6, p, n, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn15838(m, S, 8974021, 348)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = Fn17606(m, e, U, 0, 23704616, 6, p, V, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		g = c
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = Fn15023(m, h, e, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		g = c
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = Fn15023(m, h, l0+32, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = base.B2i32(ac != 0)
d:
	Fn15841(m, e, 8974021, 355)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = g
	goto b
e:
	u = Fn19102(m, l0, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = c
		goto b
	}
	goto c
f:
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8974021, 329, 8474629)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 166, k, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = c
	goto b
g:
	af = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	J = Fn19101(m, l0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = L
	goto h
i:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8974021, 345, 8474629)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 57, 786691, q, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = c
	goto b
}
func Fn19675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, e, x, y, z, A, d, f, p, g, q, B, r, b, s, S int32
	var C, T, c, D, U, h, i, t, u, E, F, V, W, G, j, H int32
	var I, k, v, w, J, K, X, L, Y, l, N, O, n, o, P, Z int32
	var Q int32
	var aa, ab, ac, ad int64
	R = m.G0
	e = R - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	if l3 != 0 {
		y = l0 + 128
		z = 1073741824
		if uint32(z) <= uint32(l3) {
			A = z
		} else {
			A = l3
		}
		d = l0 + 32
		p = l1
		q = l2
		r = l3
		s = A
		f = p
		g = q
		B = r
		b = s
		for {
			S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			C = 1
			T = m.G0
			c = T - 16
			m.G0 = c
			D = e + 12
			U = *(*int32)(unsafe.Add(a, uint32(D)))
			h = U & 7
			if int32(uint32(S)>>(uint(C)%32))&C != 0 {
				if b == 0 {
					n = h
				} else {
					i = h
					t = g
					u = f
					E = b
					for {
						if i == 0 {
							aa = *(*int64)(unsafe.Add(a, uint32(d)))
							*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
							Fn17501(m, c+8, y, 1)
							a = m.M
							ab = *(*int64)(unsafe.Add(a, uint32(c)+8))
							*(*int64)(unsafe.Add(a, uint32(d))) = ab
						} else {
						}
						F = i + d
						V = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
						W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
						G = V ^ W
						*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(G)
						*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
						j = 1
						H = (i + j) & 7
						I = E - j
						if I != 0 {
							i = H
							t = t + j
							u = u + j
							E = I
							continue
						}
						break
						break
					}
					n = H
				}
			} else {
				if b == 0 {
					n = h
				} else {
					k = h
					v = g
					w = f
					J = b
					for {
						if k == 0 {
							ac = *(*int64)(unsafe.Add(a, uint32(d)))
							*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
							Fn17501(m, c+8, y, 1)
							a = m.M
							ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
							*(*int64)(unsafe.Add(a, uint32(d))) = ad
						} else {
						}
						K = k + d
						X = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
						L = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
						*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(L)
						Y = L ^ X
						*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Y)
						l = 1
						N = (k + l) & 7
						O = J - l
						if O != 0 {
							k = N
							v = v + l
							w = w + l
							J = O
							continue
						}
						break
						break
					}
					n = N
				}
			}
			*(*int32)(unsafe.Add(a, uint32(D))) = n
			m.G0 = c + 16
			o = B - b
			if uint32(o) < uint32(b) {
				P = o
			} else {
				P = b
			}
			if o != 0 {
				p = f + b
				q = g + b
				r = o
				s = P
				f = p
				g = q
				B = r
				b = s
				continue
			}
			break
			break
		}
		Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
		Q = Z
	} else {
		Q = x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = Q
	m.G0 = e + 16
	return 1
}
func Fn19725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, o, af, b, ag, ah, k, t, R, u, S, ai, T, c, U, a6 int32
	var aj, a7, d, ak, a8, v, w, V, W, al, x, am, an, ao, e, p int32
	var X, y, f, ap, Y, a9, ba, z, A, aq, ar, g, bb, bc, as, l int32
	var at, q, au, B, av, aw, Z, ax, C, D, bd, ay, be, az, bf, aA int32
	var bg, aB, aC, aD, bh, bi, aE, E, aF, aG, F, aa, ab, aH, G, aI int32
	var aJ, aK, h, r, ac, H, i, aL, ad, bj, bk, I, J, aM, aN, j int32
	var bl, bm, aO, n, aP, s, aQ, K, aR, aS, ae, aT, L, N, bn, aU int32
	var bo, aV, bp, aW, bq, aX, aY, aZ, br, a0, bs, O, a1, a2, P, Q int32
	var a3, bt, a4 int32
	var bu, bv, bw, bx int64
	a5 = m.G0
	o = a5 - 16
	m.G0 = o
	af = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = af
	if l3 != 0 {
		b = l0 + 128
		ag = 1073741824
		if uint32(ag) <= uint32(l3) {
			ah = ag
		} else {
			ah = l3
		}
		k = l0 + 32
		R = l1
		S = l2
		T = l3
		U = ah
		t = R
		u = S
		ai = T
		c = U
		for {
			a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			aj = 1
			a7 = m.G0
			d = a7 - 16
			m.G0 = d
			ak = o + 12
			a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
			v = a8 & 7
			if int32(uint32(a6)>>(uint(aj)%32))&aj != 0 {
				if c == 0 {
					P = v
				} else {
					w = v
					V = u
					W = t
					al = c
					for {
						if w == 0 {
							bu = *(*int64)(unsafe.Add(a, uint32(k)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = bu
							x = d + 8
							am = *(*int32)(unsafe.Add(a, uint32(x)+4))
							an = 16
							ao = *(*int32)(unsafe.Add(a, uint32(x)))
							e = int32(uint32(am) >> (uint(an) % 32))
							p = am
							X = ao
							y = int32(uint32(ao) >> (uint(an) % 32))
							f = b
							ap = 3
							Y = 5
							for {
								a9 = *(*int32)(unsafe.Add(a, uint32(f+12)))
								ba = *(*int32)(unsafe.Add(a, uint32(f)))
								z = -1
								A = 65535
								aq = (ba + (y&(e^z) + X + e&p)) & A
								ar = 1
								g = aq<<(uint(ar)%32) | int32(uint32(aq)>>15)
								bb = *(*int32)(unsafe.Add(a, uint32(f+8)))
								bc = *(*int32)(unsafe.Add(a, uint32(f+4)))
								as = (bc + y + p&(g^z) + e&g) & A
								l = as<<2 | int32(uint32(as)>>14)
								at = (bb + p + e&(l^z) + g&l) & A
								q = at<<3 | int32(uint32(at)>>13)
								au = (a9 + e + g&(q^z) + q&l) & A
								B = au<<5 | int32(uint32(au)>>11)
								av = f + 16
								aw = Y - ar
								if aw != 0 {
									e = B
									p = q
									X = g
									y = l
									f = av
									Y = aw
									continue
								}
								Z = ap - 1
								if Z != 0 {
									if Z == 2 {
										ax = 6
									} else {
										ax = 5
									}
									C = 63
									D = 2
									bd = *(*int32)(unsafe.Add(a, uint32(b+B&C<<(uint(D)%32))))
									ay = bd + g
									be = *(*int32)(unsafe.Add(a, uint32(b+ay&C<<(uint(D)%32))))
									az = be + l
									bf = *(*int32)(unsafe.Add(a, uint32(b+az&C<<(uint(D)%32))))
									aA = bf + q
									bg = *(*int32)(unsafe.Add(a, uint32(b+aA&C<<(uint(D)%32))))
									e = bg + B
									p = aA
									X = ay
									y = az
									f = av
									ap = Z
									Y = ax
									continue
								}
								break
								break
							}
							aB = 65535
							aC = 16
							*(*int32)(unsafe.Add(a, uint32(x)+4)) = q&aB | B<<(uint(aC)%32)
							*(*int32)(unsafe.Add(a, uint32(x))) = g&aB | l<<(uint(aC)%32)
							bv = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(k))) = bv
						} else {
						}
						aD = w + k
						bh = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
						bi = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
						aE = bh ^ bi
						*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aE)
						*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(aE)
						E = 1
						aF = (w + E) & 7
						aG = al - E
						if aG != 0 {
							w = aF
							V = V + E
							W = W + E
							al = aG
							continue
						}
						break
						break
					}
					P = aF
				}
			} else {
				if c == 0 {
					P = v
				} else {
					F = v
					aa = u
					ab = t
					aH = c
					for {
						if F == 0 {
							bw = *(*int64)(unsafe.Add(a, uint32(k)))
							*(*int64)(unsafe.Add(a, uint32(d)+8)) = bw
							G = d + 8
							aI = *(*int32)(unsafe.Add(a, uint32(G)+4))
							aJ = 16
							aK = *(*int32)(unsafe.Add(a, uint32(G)))
							h = int32(uint32(aI) >> (uint(aJ) % 32))
							r = aI
							ac = aK
							H = int32(uint32(aK) >> (uint(aJ) % 32))
							i = b
							aL = 3
							ad = 5
							for {
								bj = *(*int32)(unsafe.Add(a, uint32(i+12)))
								bk = *(*int32)(unsafe.Add(a, uint32(i)))
								I = -1
								J = 65535
								aM = (bk + (H&(h^I) + ac + h&r)) & J
								aN = 1
								j = aM<<(uint(aN)%32) | int32(uint32(aM)>>15)
								bl = *(*int32)(unsafe.Add(a, uint32(i+8)))
								bm = *(*int32)(unsafe.Add(a, uint32(i+4)))
								aO = (bm + H + r&(j^I) + h&j) & J
								n = aO<<2 | int32(uint32(aO)>>14)
								aP = (bl + r + h&(n^I) + j&n) & J
								s = aP<<3 | int32(uint32(aP)>>13)
								aQ = (bj + h + j&(s^I) + s&n) & J
								K = aQ<<5 | int32(uint32(aQ)>>11)
								aR = i + 16
								aS = ad - aN
								if aS != 0 {
									h = K
									r = s
									ac = j
									H = n
									i = aR
									ad = aS
									continue
								}
								ae = aL - 1
								if ae != 0 {
									if ae == 2 {
										aT = 6
									} else {
										aT = 5
									}
									L = 63
									N = 2
									bn = *(*int32)(unsafe.Add(a, uint32(b+K&L<<(uint(N)%32))))
									aU = bn + j
									bo = *(*int32)(unsafe.Add(a, uint32(b+aU&L<<(uint(N)%32))))
									aV = bo + n
									bp = *(*int32)(unsafe.Add(a, uint32(b+aV&L<<(uint(N)%32))))
									aW = bp + s
									bq = *(*int32)(unsafe.Add(a, uint32(b+aW&L<<(uint(N)%32))))
									h = bq + K
									r = aW
									ac = aU
									H = aV
									i = aR
									aL = ae
									ad = aT
									continue
								}
								break
								break
							}
							aX = 65535
							aY = 16
							*(*int32)(unsafe.Add(a, uint32(G)+4)) = s&aX | K<<(uint(aY)%32)
							*(*int32)(unsafe.Add(a, uint32(G))) = j&aX | n<<(uint(aY)%32)
							bx = *(*int64)(unsafe.Add(a, uint32(d)+8))
							*(*int64)(unsafe.Add(a, uint32(k))) = bx
						} else {
						}
						aZ = F + k
						br = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
						a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
						*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(a0)
						bs = a0 ^ br
						*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bs)
						O = 1
						a1 = (F + O) & 7
						a2 = aH - O
						if a2 != 0 {
							F = a1
							aa = aa + O
							ab = ab + O
							aH = a2
							continue
						}
						break
						break
					}
					P = a1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(ak))) = P
			m.G0 = d + 16
			Q = ai - c
			if uint32(Q) < uint32(c) {
				a3 = Q
			} else {
				a3 = c
			}
			if Q != 0 {
				R = t + c
				S = u + c
				T = Q
				U = a3
				t = R
				u = S
				ai = T
				c = U
				continue
			}
			break
			break
		}
		bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
		a4 = bt
	} else {
		a4 = af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a4
	m.G0 = o + 16
	return 1
}
func Fn20205(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, c, g, l, n, e, h, o, p, z, b, q, A, B, r int32
	var s, t, C, D, u, v, E, w, x, d, F, y, G, H, I, i int32
	var j int32
	var J, K, L, N, O, P, Q, R, S, T, U, V int64
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(f)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = 16
	n = -16711936
	e = 8
	h = int32(uint32((g^base.I32_rotr(g, l))&n)>>(uint(e)%32)) ^ base.I32_rotr(g, e) + f
	o = int32(uint32((h^base.I32_rotr(h, l))&n)>>(uint(e)%32)) ^ base.I32_rotr(h, e)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	p = 3007000
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = p
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = z + f
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	r = q + B + 6014000
	s = q + A + r + p
	t = s + r
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = s + D + t
	v = t + C + u
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	w = u + E + v
	x = o + v + w
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l1 + w + x
	J = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l0)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	d = l0 + 52
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if F != 2 {
		goto a
	}
b:
	Q = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = i
	j = -1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = j
	return
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+60))
	m.T0[H].(func(*base.Module, int32))(m, y)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
	return
}
func Fn20280(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, j, t int64
	var E, e, f, k, g, F, l, n, G, H, u, v, d, o, h, w int32
	var I, x, y, J, K, L, z, i, A, B, p, q, C, N, r, D int32
	var s, c, O, P, Q, R, S, T, U, V int32
	b = l1
	if !(uint64(b) <= 72057594037927935) {
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b)
		s = base.I32_wrap_i64(b)
		c = 128
		O = int32(uint32(s)>>8) | c
		*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(O)
		P = int32(uint32(s)>>15) | c
		*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(P)
		Q = int32(uint32(s)>>22) | c
		*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(Q)
		R = base.I32_wrap_i64(int64(uint64(b)>>29)) | c
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(R)
		S = base.I32_wrap_i64(int64(uint64(b)>>36)) | c
		*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(S)
		T = base.I32_wrap_i64(int64(uint64(b)>>43)) | c
		*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(T)
		U = base.I32_wrap_i64(int64(uint64(b)>>50)) | c
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(U)
		V = base.I32_wrap_i64(int64(uint64(b)>>57)) | c
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(V)
		return 9
	}
	E = m.G0
	e = E - 16
	j = b
	f = 1
	k = e + 3
	g = 0
a:
	F = base.I32_wrap_i64(j) | 128
	*(*uint8)(unsafe.Add(a, uint32(g+(e+6)))) = uint8(F)
	l = 1
	n = g + l
	t = int64(uint64(j) >> 7)
	if t != 0 {
		j = t
		f = f + l
		k = k + l
		g = n
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	H = G & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(H)
	u = f & 3
	v = 0
	if 4 <= uint32(f) {
		goto b
	}
	A = g
	B = v
c:
	p = l0 + B
	q = e + 6 + A
	C = u
d:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(N)
	r = 1
	D = C - r
	if D != 0 {
		p = p + r
		q = q - r
		C = D
		goto d
	}
e:
	return n
b:
	d = k
	o = v
f:
	h = l0 + o
	w = 3
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+w))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(I)
	x = 1
	y = 2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+y))))
	*(*uint8)(unsafe.Add(a, uint32(h+x))) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+x))))
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(h+w))) = uint8(L)
	z = 4
	i = o + z
	if f&-4 != i {
		d = d - z
		o = i
		goto f
	}
	if u == 0 {
		goto e
	}
	A = i ^ -1 + n
	B = i
	goto c
}
func Fn20330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, F, b, G, i, s, j, t, u, H, v, w, I, k, d, e int32
	var f, g, l, n, J, c, K, L, x, N, y, o, p, O, q, P int32
	var z, A, Q, R, B, S, C, D, E, r int32
	h = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	if l5 <= h {
		r = h
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = l6 + 40
	j = s
	t = -1
d:
	u = t + 1
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	v = j + 4
	if H <= l4 {
		j = v
		t = u
		goto d
	}
	w = 1
	I = *(*int32)(unsafe.Add(a, uint32(v-28)))
	k = l3
	d = l4 + w
	e = I
	f = u
	g = G
	l = l4 << (uint(w) % 32)
	n = l4 << 2
e:
	J = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(J+l))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if K == 0 {
		goto f
	}
g:
	x = Fn20302(m, l0, c, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if x != 0 {
		o = x
		p = g
		goto h
	}
i:
	if g-l1 < c {
		goto j
	}
	y = g - c
	o = y
	p = y
h:
	O = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	q = *(*int32)(unsafe.Add(a, uint32(O+n)))
	if uint32(e) <= uint32(q) {
		goto c
	}
	if uint32(c+q) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 81002
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	Fn19851(m, 11, 9005116, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
j:
	r = 1
a:
	m.G0 = b + 16
	return r
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	r = h
	goto a
c:
	if c != 0 {
		goto l
	}
m:
	z = o - i
	A = 8
	Q = z<<(uint(A)%32) | int32(uint32(z&65280)>>(uint(A)%32))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Q)
	if d < l4+l5 {
		goto n
	}
	goto k
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if L == 0 {
		goto i
	}
	goto g
b:
	return 0
l:
	base.MemoryCopy(m, o, q, c)
	goto m
n:
	R = *(*int32)(unsafe.Add(a, uint32(s+f<<2)))
	if R <= d {
		goto o
	}
	C = e
	D = f
p:
	E = 2
	k = k + E
	d = d + 1
	e = C
	f = D
	g = p
	l = l + E
	n = n + 4
	goto e
o:
	B = f + 1
	S = *(*int32)(unsafe.Add(a, uint32(l6+16+B<<2)))
	C = S
	D = B
	goto p
}
func Fn20501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, B, C, k, l, n, f, o, D, p, q, r, E, F, b int32
	var G, d, s, H, I, t, J, K, L, N, O, u, v, e, P, g int32
	var h, i, w, Q, R, x, y, z, S, T, U, j int32
	A = m.G0
	c = A - 16
	m.G0 = c
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if B&1 != 0 {
		goto e
	}
	q = l1 + 52
f:
	r = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	b = Fn20045(m, l0, r, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(s)+528))
	if H == 0 {
		goto g
	}
h:
	Fn19853(m, s, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
	L = K | 1024
	*(*uint16)(unsafe.Add(a, uint32(l1)+21)) = uint16(L)
	if b == 0 {
		j = r
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if O&2 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 0 {
		goto i
	}
j:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	Fn19917(m, l0, 8569586, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	U = T | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(U)
	j = z
c:
	m.G0 = c + 16
	return j
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(C)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if l == 0 {
		goto k
	}
	n = -1
	f = k + 12
l:
	o = n + 1
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if D != l {
		n = o
		f = f + 16
		goto l
	}
	p = o
m:
	q = k + p<<4
	goto f
k:
	p = -32768
	goto m
a:
	return 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+24))
	t = I - 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	if t != 0 {
		goto b
	}
	goto h
d:
	j = b
	goto c
i:
	e = v
n:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	g = u
	h = P
o:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i == w {
		goto p
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[107]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[107]))))
	if Q != R {
		goto q
	}
r:
	x = 1
	g = g + x
	h = h + x
	goto o
q:
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if y != 0 {
		e = y
		goto n
	}
	goto j
p:
	if i != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = e
	goto d
}
func Fn20534(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, p, q, L, r, s, N, t, u, O, c, v, i, j, w, x int32
	var y, P, Q, d, z, e, A, k, l, B, C, D, R, S, f, E int32
	var g, F, n, o, G, H, I, T, U, h, J, K int32
	if l0 != 0 {
		b = l0
		for {
			p = *(*int32)(unsafe.Add(a, uint32(b)+28))
			if p == 0 {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(p)+24))
				L = *(*int32)(unsafe.Add(a, uint32(l1)))
				if q <= L {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = q
				}
			}
			r = *(*int32)(unsafe.Add(a, uint32(b)+36))
			if r == 0 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(r)+24))
				N = *(*int32)(unsafe.Add(a, uint32(l1)))
				if s <= N {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = s
				}
			}
			t = *(*int32)(unsafe.Add(a, uint32(b)+52))
			if t == 0 {
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(t)+24))
				O = *(*int32)(unsafe.Add(a, uint32(l1)))
				if u <= O {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = u
				}
			}
			c = *(*int32)(unsafe.Add(a, uint32(b)+20))
			if c == 0 {
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				if v <= 0 {
				} else {
					i = c + 8
					j = v
					w = 0
					for {
						x = *(*int32)(unsafe.Add(a, uint32(i)))
						if x == 0 {
							d = j
						} else {
							y = *(*int32)(unsafe.Add(a, uint32(x)+24))
							P = *(*int32)(unsafe.Add(a, uint32(l1)))
							if y <= P {
								d = j
							} else {
								*(*int32)(unsafe.Add(a, uint32(l1))) = y
								Q = *(*int32)(unsafe.Add(a, uint32(c)))
								d = Q
							}
						}
						z = w + 1
						if z < d {
							i = i + 16
							j = d
							w = z
							continue
						}
						break
						break
					}
				}
			}
			e = *(*int32)(unsafe.Add(a, uint32(b)+32))
			if e == 0 {
			} else {
				A = *(*int32)(unsafe.Add(a, uint32(e)))
				if A <= 0 {
				} else {
					k = e + 8
					l = A
					B = 0
					for {
						C = *(*int32)(unsafe.Add(a, uint32(k)))
						if C == 0 {
							f = l
						} else {
							D = *(*int32)(unsafe.Add(a, uint32(C)+24))
							R = *(*int32)(unsafe.Add(a, uint32(l1)))
							if D <= R {
								f = l
							} else {
								*(*int32)(unsafe.Add(a, uint32(l1))) = D
								S = *(*int32)(unsafe.Add(a, uint32(e)))
								f = S
							}
						}
						E = B + 1
						if E < f {
							k = k + 16
							l = f
							B = E
							continue
						}
						break
						break
					}
				}
			}
			g = *(*int32)(unsafe.Add(a, uint32(b)+40))
			if g == 0 {
			} else {
				F = *(*int32)(unsafe.Add(a, uint32(g)))
				if F <= 0 {
				} else {
					n = g + 8
					o = F
					G = 0
					for {
						H = *(*int32)(unsafe.Add(a, uint32(n)))
						if H == 0 {
							h = o
						} else {
							I = *(*int32)(unsafe.Add(a, uint32(H)+24))
							T = *(*int32)(unsafe.Add(a, uint32(l1)))
							if I <= T {
								h = o
							} else {
								*(*int32)(unsafe.Add(a, uint32(l1))) = I
								U = *(*int32)(unsafe.Add(a, uint32(g)))
								h = U
							}
						}
						J = G + 1
						if J < h {
							n = n + 16
							o = h
							G = J
							continue
						}
						break
						break
					}
				}
			}
			K = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if K != 0 {
				b = K
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn20809(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, y, z, A, B, C, c, e, f, D, E, n, F, G int32
	var H, b, o, I, J, K, L, g, N, p, h, q, r, s, O, t int32
	var u, P, v, w, Q, R, i, j, x, S, T, U, V int32
	_ = K
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	l = 514
	if k&l != l {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if y != 1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = d
	e = z
d:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if f&2 == 0 {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if D != 1 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = E
b:
	if e != 0 {
		goto g
	}
h:
	return
c:
	if k&1 != 0 {
		c = d
		e = 0
		goto d
	}
	A = Fn19870(m, d, 1)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l2)))
		c = C
		e = A
		goto d
	}
a:
	return
e:
	if f&16 != 0 {
		goto i
	}
	if f&1 != 0 {
		b = 0
		goto b
	}
	G = Fn19987(m, c, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = G
	goto b
i:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f&1024 == 0 {
		b = n
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	b = F + n
	goto b
j:
	Fn19997(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(o)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+120))
	if J <= b {
		goto k
	}
	g = Fn19863(m, base.I64_extend_i32_s(b)+1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	if b <= 0 {
		goto f
	}
	p = 0
	if b != 1 {
		goto l
	}
	j = p
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j+e))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[108]))))
	T = x & (S ^ -1 | 223)
	*(*uint8)(unsafe.Add(a, uint32(j+g))) = uint8(T)
f:
	Fn19995(m, l0, g, b, 1, 14029)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	K = Fn19921(m, o, 8765921, -1, 1, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
l:
	h = p
n:
	q = h + g
	r = h + e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[108]))))
	t = -1
	u = 223
	P = s & (O ^ t | u)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(P)
	v = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(r+v))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[108]))))
	R = w & (Q ^ t | u)
	*(*uint8)(unsafe.Add(a, uint32(q+v))) = uint8(R)
	i = h + 2
	if b&2147483646 != i {
		h = i
		goto n
	}
	if b&1 == 0 {
		goto f
	}
	j = i
	goto m
}
func Fn21248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, u, v, d, w, x, y, l, z, A, n, o, e, B, f int32
	var C, D, E, F, G, H, I, J, K, g, h, L, p, N, i, O int32
	var P, Q, R, S, c, T, U, V, W, q, X, j int32
	var k, Y, Z, r, aa, s int64
	_, _, _, _ = F, H, J, T
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if t != 0 {
		goto g
	}
h:
	j = 0
c:
	return j
g:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	u = Fn20025(m, b, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if u != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if w&144 != 0 {
		goto i
	}
	y = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(y)
	*(*int64)(unsafe.Add(a, uint32(d))) = k
b:
	Y = int64(*(*int32)(unsafe.Add(a, uint32(l0)+16)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = Fn20025(m, b, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	o = 0
	e = Fn19921(m, n+40, l, Y, o, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	*(*uint8)(unsafe.Add(a, uint32(n)+58)) = uint8(C)
	if e != 0 {
		goto j
	}
k:
	H = Fn19905(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < Z {
		goto m
	}
n:
	p = Fn19915(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(O)
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	P = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	if p == i {
		goto o
	}
e:
	R = Fn19916(m, h, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
f:
	T = Fn20025(m, b, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aa != 0 {
		j = c
		goto c
	}
	if c != 0 {
		j = c
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int64)(unsafe.Add(a, uint32(V)+40))
	W = base.I32_rem_u_s(base.I32_wrap_i64(s), int32(97))
	q = l0 + W<<2
	X = *(*int32)(unsafe.Add(a, uint32(q)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = X
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+112)) = l1
	goto h
a:
	return 0
i:
	Fn19920(m, d, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
d:
	J = Fn19905(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g
	if b == g {
		c = g
		goto f
	}
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = e
	Fn19925(m, f, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = Fn19916(m, E, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto k
m:
	Fn19914(m, h, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto n
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if Q == 0 {
		c = 0
		goto f
	}
	goto e
	goto e
}
func Fn21363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, b, o, p, t, u, v, z, w, d, q, x, f, e, y, g int32
	var h, i, j, k, l, r, s, n int32
	a = 0
	if l2 != 0 {
		goto h
	}
i:
	if l3 != 0 {
		goto j
	}
k:
	if l1 == 0 {
		g = a
		h = a
		i = a
		j = a
		goto a
	}
	b = a
l:
	o = l0 + b
	p = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	if p == 0 {
		goto m
	}
	if uint32((p-48)&255) < 10 {
		goto d
	}
	switch p - 37 {
	case 0:
		goto n
	default:
		g = b
		h = b
		i = a
		j = a
	case 9, 21, 28, 29, 30, 31, 32, 33, 60, 61, 62, 63, 64, 65:
		goto d
	}
a:
	if l1 != h {
		n = a
		goto c
	}
	k = g
	l = i
	r = j
e:
	if l2 == 0 {
		goto f
	}
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(c, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(c, uint32(l2))) = l0
f:
	s = 1
	if l3 == 0 {
		n = s
		goto c
	}
	if l == 0 {
		n = s
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(l3)+4)) = l
	*(*int32)(unsafe.Add(c, uint32(l3))) = r
	n = s
c:
	return n
h:
	*(*int64)(unsafe.Add(c, uint32(l2))) = 0
	goto i
j:
	*(*int64)(unsafe.Add(c, uint32(l3))) = 0
	goto k
n:
	u = 1
	v = int32(*(*uint8)(unsafe.Add(c, uint32(o+u))))
	if v != 50 {
		goto o
	}
	z = int32(*(*uint8)(unsafe.Add(c, uint32(o+2))))
	w = 53 - z
p:
	if w != 0 {
		goto q
	}
	d = b + 3
r:
	q = d + l0
	if uint32(l1) <= uint32(d) {
		g = b
		h = d
		i = a
		j = q
		goto a
	}
	x = l1 - d
	f = a
s:
	e = int32(*(*uint8)(unsafe.Add(c, uint32(f+(l0+d)))))
	if e == 0 {
		goto g
	}
	if uint32((e&223-65)&255) < 26 {
		goto b
	}
	if uint32((e-48)&255) < 10 {
		goto b
	}
	if uint32(e-45) < 2 {
		goto b
	}
	if e == 126 {
		goto b
	}
	if e != 95 {
		goto g
	}
b:
	y = f + 1
	if x != y {
		f = y
		goto s
	}
	k = b
	l = x
	r = q
	goto e
t:
	k = l1
	l = a
	r = a
	goto e
m:
	g = b
	h = b
	i = a
	j = a
	goto a
d:
	t = b + 1
	if l1 != t {
		b = t
		goto l
	}
	goto t
o:
	w = 50 - v
	goto p
q:
	d = b + u
	goto r
g:
	g = b
	h = d + f
	i = f
	j = q
	goto a
}
func Fn21880(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var o, s, g, c, t, u, v, k, d, l, e, w, x, h, y, f int32
	var z, A, i, B, b, C, D, E, F, n, p, G, H, j int32
	var q, I, J, r int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = m.G0
	g = s - 32
	c = l1 + 1728
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	v = u | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(v)
	if o != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	j = c
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if r == l2 {
		goto f
	}
	if l2 < r {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	j = c
	goto a
c:
	b = d
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	k = g
	d = o
	l = g
d:
	q = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if l2 < q {
		goto h
	}
	if l2 <= q {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if l2 <= J {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if A == 0 {
		b = f
		goto b
	}
	i = f
j:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	B = *(*int32)(unsafe.Add(a, uint32(i+4)))
	k = i
	d = B
	goto d
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if I <= l2 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x == 0 {
		b = e
		goto b
	}
	h = e
l:
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	d = y
	l = h
	goto d
k:
	h = d
	goto l
i:
	i = d
	goto j
f:
	n = b
m:
	p = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if p != 0 {
		n = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	j = b
	goto a
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	j = c
	goto a
}
func Fn21915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, e, P, u, v, w, Q, R, f, b, x, S, T, y, z, A int32
	var U, V, B, g, C, W, X, Y, Z, d, aa, ab, ac, D, ad, E int32
	var ae, af, h, F, i, j, c, k, G, l, H, n, I, o, ag, ah int32
	var p, q, J, ai, K, aj, L, ak, al, r, am, an, N, ao, ap, s int32
	var O int32
	t = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[109]))))
	v = u & l1
	w = *(*int32)(unsafe.Add(a, uint32(e+v<<2)))
	if w == t {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = t
	b = v
	x = w
b:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b+R))))
	if uint32(S) < uint32(f&255) {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	if l1 != T {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	B = e
e:
	g = b & 255
	C = g << 2
	W = *(*int32)(unsafe.Add(a, uint32(B+C)))
	X = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[X].(func(*base.Module, int32))(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(Z+C))) = d
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aa+g))) = uint8(d)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ab+g))) = uint8(d)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	D = 1
	ad = ac - D
	*(*uint16)(unsafe.Add(a, uint32(l0)+60)) = uint16(ad)
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[109]))))
	h = af & (b + D)
	F = *(*int32)(unsafe.Add(a, uint32(E+h<<2)))
	if F == d {
		goto a
	}
	j = h
	k = h
	l = E
	n = b
	o = F
	i = j
	c = k
	G = l
	H = n
	I = o
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+c))))
	if ah == 0 {
		goto a
	}
	p = H & 255
	q = 2
	*(*int32)(unsafe.Add(a, uint32(G+p<<(uint(q)%32)))) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+J))))
	*(*uint8)(unsafe.Add(a, uint32(J+p))) = uint8(ai)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	L = 1
	ak = aj - L
	*(*uint8)(unsafe.Add(a, uint32(K+p))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(al+c<<(uint(q)%32)))) = r
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(am+c))) = uint8(r)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(an+c))) = uint8(r)
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+62)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[109]))))
	s = ap & (i + L)
	O = *(*int32)(unsafe.Add(a, uint32(N+s<<(uint(q)%32))))
	if O != 0 {
		j = s
		k = s
		l = N
		n = i
		o = O
		i = j
		c = k
		G = l
		H = n
		I = o
		goto g
	}
a:
	return
c:
	y = 1
	z = (b + y) & u
	A = *(*int32)(unsafe.Add(a, uint32(e+z<<2)))
	if A != 0 {
		f = f + y
		b = z
		x = A
		goto b
	}
	goto a
d:
	Fn22115(m, x)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l0)))
		B = V
		goto e
	}
f:
	return
}
func Fn21931(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, b, p, d, q, e, r, f, s, t, g, u, v, w int32
	var h, x, i, y, j, z, A, B, C int32
	var c, k int64
	l = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = l
	n = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = n
	o = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = o
	b = l0 + 780
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	p = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 824
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 792
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = 14623
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = 14757
	k = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+448)) = k
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+1024)) = uint8(d)
	q = 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+1004)) = uint16(q)
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = k
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1018)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(l0)+728)) = 60000
	*(*int32)(unsafe.Add(a, uint32(l0)+720)) = 86400
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = r&-245769 | 180224
	f = l0 + 520
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+78)))
	t = s | 19
	*(*uint8)(unsafe.Add(a, uint32(f)+78)) = uint8(t)
	g = l0 + 616
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+78)))
	v = u | 19
	*(*uint8)(unsafe.Add(a, uint32(g)+78)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+716)) = 83886080
	*(*int64)(unsafe.Add(a, uint32(l0)+888)) = 15
	*(*int64)(unsafe.Add(a, uint32(l0)+880)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+876)) = 420
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = w | 196608
	h = l0 + 520
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = 0
	x = 6
	*(*uint8)(unsafe.Add(a, uint32(h)+77)) = uint8(x)
	i = l0 + 616
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = 0
	y = 6
	*(*uint8)(unsafe.Add(a, uint32(i)+77)) = uint8(y)
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+904)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+896)) = 0
	z = 1000
	*(*uint16)(unsafe.Add(a, uint32(l0)+1006)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(l0)+988)) = 257698037820
	A = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+1027)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(l0)+736)) = 281474976727040
	*(*int64)(unsafe.Add(a, uint32(l0)+996)) = 21474836489
	*(*int64)(unsafe.Add(a, uint32(l0)+968)) = 60000
	*(*int64)(unsafe.Add(a, uint32(l0)+936)) = 200
	*(*uint8)(unsafe.Add(a, uint32(l0)+1025)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(l0)+440)) = 86400000
	*(*int64)(unsafe.Add(a, uint32(l0)+432)) = 118000
	B = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	*(*int32)(unsafe.Add(a, uint32(l0)+1033)) = B&-3670241 | 128
	C = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = C&2147221359 | -2147483632
	return
}
func Fn22080(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+78)))
	if b&32 != 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[g].(func(*base.Module, int32))(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[j].(func(*base.Module, int32))(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[t].(func(*base.Module, int32))(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[w].(func(*base.Module, int32))(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	z = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[z].(func(*base.Module, int32))(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[C].(func(*base.Module, int32))(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	F = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[F].(func(*base.Module, int32))(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	I = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[I].(func(*base.Module, int32))(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	L = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[L].(func(*base.Module, int32))(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[P].(func(*base.Module, int32))(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[S].(func(*base.Module, int32))(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	V = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[V].(func(*base.Module, int32))(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Y = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[Y].(func(*base.Module, int32))(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ab = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[ab].(func(*base.Module, int32))(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ae = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[ae].(func(*base.Module, int32))(m, ad)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+78)))
		ah = ag & 223
		*(*uint8)(unsafe.Add(a, uint32(l0)+78)) = uint8(ah)
		goto c
	}
a:
	return
}
func Fn22098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, A, B, e, C, c, p, d, D, f, E, q, F, j, r int32
	var G, H, I, s, J, K, k, L, N, t, l, h, g, u, b, O int32
	var P, Q, v, R, w, S, x, T, U, V, W, i, y, z int32
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	if l1 != 0 {
		goto b
	}
	z = 0
c:
	return z
b:
	if 16000000 < uint32(l1) {
		goto d
	}
	o = 2
	A = base.I32_div_u_s(l1+o, int32(3))
	B = *(*int32)(unsafe.Add(a, _consts[113]))
	e = m.T0[B].(func(*base.Module, int32) int32)(m, A<<(uint(o)%32)|1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	if e == 0 {
		goto f
	}
	if uint32(l1) < 3 {
		goto g
	}
	c = l0
	p = l1
	d = e
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f = 2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(f)%32)))+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	q = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = 4
	r = c + q
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F<<(uint(j)%32)&48|int32(uint32(G)>>(uint(j)%32)))+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = c + f
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(I<<(uint(f)%32)&60|int32(uint32(J)>>6))+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(K)
	k = 3
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L&63)+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(N)
	t = c + k
	l = d + j
	h = p - k
	if uint32(f) < uint32(h) {
		c = t
		p = h
		d = l
		goto h
	}
	if h == 0 {
		i = l
		goto a
	}
	g = t
	u = h
	b = l
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O)>>2))+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	v = Q << 4 & 48
	if u == 1 {
		goto j
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	x = 4
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v|int32(uint32(S)>>(uint(x)%32)))+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U<<2&60)+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(V)
	W = 61
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(W)
	i = b + x
a:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l3))) = i - e
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	z = y
	goto c
d:
	return 100
e:
	return 0
f:
	return 27
g:
	g = l0
	u = l1
	b = e
	goto i
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(R)
	w = 61
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(w)
	i = b + 4
	goto a
}
func Fn22239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, n, c, e, h, o, f, p, q, r, s, t, g, u, v, w int32
	var x, i, j, d, y, z, A, B, C, D, E, k, l, F, G int32
	var H int64
	b = l3
	n = m.G0
	c = n - 256
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	if uint32(b-1) <= 255 {
		goto f
	}
	Fn22150(m, l0, l1, 8192, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	Fn22180(m, l0, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = 0
e:
	if l4 != 0 {
		goto g
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(b)
	if b == 0 {
		goto d
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = F | 8192
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G | 16
d:
	m.G0 = c + 256
	return
f:
	e = 0
	h = base.B2i32(b == e)
	if h == e {
		goto i
	}
j:
	Fn22150(m, l0, l1, 8192, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = Fn22182(m, l0, 256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = f
	base.MemoryFill(m, f, int32(255), int32(256))
	if h == 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = q | 8192
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r | 16
	s = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	Fn22180(m, l0, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = Fn22182(m, l0, 256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = g
	base.MemoryFill(m, g, int32(255), int32(256))
	if b == e {
		goto e
	}
	base.MemoryCopy(m, g, c, b)
	goto e
i:
	base.MemoryCopy(m, c, l2, b)
	goto j
a:
	return
k:
	base.MemoryCopy(m, f, c, b)
	goto l
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if 15 < uint32(i) {
		goto b
	}
	j = -1
	d = int32(int64(j<<(uint(i)%32)) ^ int64(j))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	switch y {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
b:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+128)) = uint16(E)
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l1)+120)) = H
	k = 1
	if uint32(b) <= uint32(k) {
		goto o
	}
	l = b
p:
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(l)
	goto h
c:
	Fn22167(m, l0, 8733943)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
n:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+2)))
	if uint32(d) < uint32(A) {
		goto c
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if uint32(d) < uint32(B) {
		goto c
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+6)))
	if uint32(C) <= uint32(d) {
		goto b
	}
	goto c
m:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+8)))
	if uint32(d) < uint32(z) {
		goto c
	}
	goto b
o:
	l = k
	goto p
}
func Fn22260(m *base.Module, l0 int32) int32 {
	e := m.M
	var u, v, b, R, a, w, d, c, g, x, y, h, z, i, A, B int32
	var j, k, C, D, E, l, F, n, G, H, o, p, I, J, K, q int32
	var r, L, N, s, t, O, P, Q, f int32
	u = -1
	v = *(*int32)(unsafe.Add(e, uint32(l0)+376))
	if 32767 < uint32(v) {
		f = u
		goto a
	}
	b = *(*int32)(unsafe.Add(e, uint32(l0)+364))
	if 32767 < uint32(b) {
		f = u
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+436)))
	if R != 0 {
		goto b
	}
	f = (v + 1) * b
a:
	return f
b:
	a = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+442)))
	w = 3
	d = int32(uint32(a) >> (uint(w) % 32))
	c = *(*int32)(unsafe.Add(e, uint32(l0)+360))
	g = int32(uint32(c+7) >> (uint(w) % 32))
	if g != 0 {
		goto c
	}
	h = 0
d:
	z = 3
	i = int32(uint32(c+z) >> (uint(z) % 32))
	if i != 0 {
		goto e
	}
	j = h
f:
	k = int32(uint32(c+3) >> 2)
	if k != 0 {
		goto g
	}
	l = j
h:
	F = c + 1
	n = int32(uint32(F) >> 2)
	if n != 0 {
		goto i
	}
	o = l
j:
	p = int32(uint32(F) >> 1)
	if p != 0 {
		goto k
	}
	q = o
l:
	r = int32(uint32(c) >> 1)
	if r != 0 {
		goto m
	}
	t = q
n:
	if c == 0 {
		f = t
		goto a
	}
	O = 7
	if uint32(O) < uint32(a) {
		goto o
	}
	P = int32(uint32(c*a+O) >> 3)
p:
	Q = 1
	return (P+Q)*int32(uint32(b)>>(uint(Q)%32)) + t
c:
	x = 7
	if uint32(x) < uint32(a) {
		goto q
	}
	y = int32(uint32(g*a+x) >> 3)
r:
	h = (y + 1) * int32(uint32(b+7)>>3)
	goto d
q:
	y = g * d
	goto r
e:
	A = 7
	if uint32(A) < uint32(a) {
		goto s
	}
	B = int32(uint32(a*i+A) >> 3)
t:
	j = (B+1)*int32(uint32(b+7)>>3) + h
	goto f
s:
	B = i * d
	goto t
g:
	C = 7
	if uint32(C) < uint32(a) {
		goto u
	}
	D = int32(uint32(a*k+C) >> 3)
v:
	E = 3
	l = (D+1)*int32(uint32(b+E)>>(uint(E)%32)) + j
	goto h
u:
	D = k * d
	goto v
i:
	G = 7
	if uint32(G) < uint32(a) {
		goto w
	}
	H = int32(uint32(a*n+G) >> 3)
x:
	o = (H+1)*int32(uint32(b+3)>>2) + l
	goto j
w:
	H = n * d
	goto x
k:
	I = 7
	if uint32(I) < uint32(a) {
		goto y
	}
	J = int32(uint32(a*p+I) >> 3)
z:
	K = 1
	q = (J+K)*int32(uint32(b+K)>>2) + o
	goto l
y:
	J = p * d
	goto z
m:
	L = 7
	if uint32(L) < uint32(a) {
		goto A
	}
	N = int32(uint32(a*r+L) >> 3)
B:
	s = 1
	t = (N+s)*int32(uint32(b+s)>>(uint(s)%32)) + q
	goto n
A:
	N = r * d
	goto B
o:
	P = c * d
	goto p
}
func Fn22470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, u, g, h, i, H, v, w, j, b, k, e, l, x, f, y int32
	var z, n, A, o, p, B, q, C, D, c, r, E, s, I, t, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto a
	}
	u = d & 3
	g = l2
	h = l3
	i = l4
b:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(d) < 4) == j {
		goto c
	}
	C = w
	D = j
d:
	c = C
	r = D + v
	E = u
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	I = 255
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(s)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	F = E - t
	if F != 0 {
		c = c + 4
		r = r + t
		E = F
		goto e
	}
f:
	G = 1
	if 2 <= i {
		g = g + G
		h = h + 4
		i = i - G
		goto b
	}
a:
	return
c:
	b = w
	k = j
g:
	e = k + v
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	x = 3
	f = 255
	*(*uint8)(unsafe.Add(a, uint32(b+x))) = uint8(f)
	y = 2
	*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(l)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b+z))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(n)
	A = 4
	*(*uint8)(unsafe.Add(a, uint32(b+A))) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+y))))
	*(*uint8)(unsafe.Add(a, uint32(b+11))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b+10))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+9))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+x))))
	*(*uint8)(unsafe.Add(a, uint32(b+15))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b+14))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b+13))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(p)
	B = b + 16
	q = k + A
	if d&-4 != q {
		b = B
		k = q
		goto g
	}
	if u == 0 {
		goto f
	}
	C = B
	D = q
	goto d
}
func Fn22497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, H, t, g, h, i, u, v, j, c, b, w, x, k, l, y int32
	var f, n, z, o, p, A, q, B, C, r, d, D, E, s, I, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = e & 3
	g = l2
	h = l3
	i = l4
b:
	u = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(e) < 4) == j {
		goto c
	}
	B = v
	C = j
d:
	r = u + C<<1
	d = B
	D = t
e:
	E = 2
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(d+E))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(s)
	I = 4095
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	F = D - 1
	if F != 0 {
		r = r + E
		d = d + 8
		D = F
		goto e
	}
f:
	G = 1
	if 2 <= i {
		g = g + G
		h = h + 4
		i = i - G
		goto b
	}
a:
	return
c:
	c = u
	b = v
	w = j
g:
	x = 2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(k)
	l = 4
	*(*uint16)(unsafe.Add(a, uint32(b+l))) = uint16(k)
	y = 6
	f = 4095
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(k)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(f)
	z = 8
	*(*uint16)(unsafe.Add(a, uint32(b+z))) = uint16(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+l))))
	*(*uint16)(unsafe.Add(a, uint32(b+18))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(o)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+y))))
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+28))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(p)
	A = b + 32
	q = w + l
	if e&-4 != q {
		c = c + z
		b = A
		w = q
		goto g
	}
	if t == 0 {
		goto f
	}
	B = A
	C = q
	goto d
}
func Fn22500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, H, t, g, h, i, u, v, j, c, b, w, x, k, l, y int32
	var f, n, z, o, p, A, q, B, C, r, d, D, s, E, I, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = e & 3
	g = l2
	h = l3
	i = l4
b:
	u = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(e) < 4) == j {
		goto c
	}
	B = v
	C = j
d:
	r = u + C<<1
	d = B
	D = t
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(s)
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(d+E))) = uint16(s)
	I = 4095
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(I)
	F = D - 1
	if F != 0 {
		r = r + E
		d = d + 8
		D = F
		goto e
	}
f:
	G = 1
	if 2 <= i {
		g = g + G
		h = h + 4
		i = i - G
		goto b
	}
a:
	return
c:
	c = u
	b = v
	w = j
g:
	x = 6
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(k)
	l = 4
	*(*uint16)(unsafe.Add(a, uint32(b+l))) = uint16(k)
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(k)
	f = 4095
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(f)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+y))))
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(n)
	z = 8
	*(*uint16)(unsafe.Add(a, uint32(b+z))) = uint16(f)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+l))))
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+18))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(f)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+28))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(f)
	A = b + 32
	q = w + l
	if e&-4 != q {
		c = c + z
		b = A
		w = q
		goto g
	}
	if t == 0 {
		goto f
	}
	B = A
	C = q
	goto d
}
func Fn22501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, H, t, g, h, i, u, v, j, c, b, w, k, l, x, y int32
	var f, n, z, o, p, A, q, B, C, r, d, D, s, E, I, F int32
	var G int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = e & 3
	g = l2
	h = l3
	i = l4
b:
	u = *(*int32)(unsafe.Add(a, uint32(H+g<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	if base.B2i32(uint32(e) < 4) == j {
		goto c
	}
	B = v
	C = j
d:
	r = u + C<<1
	d = B
	D = t
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(s)
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(s)
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(d+E))) = uint16(s)
	I = 4095
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(I)
	F = D - 1
	if F != 0 {
		r = r + E
		d = d + 8
		D = F
		goto e
	}
f:
	G = 1
	if 2 <= i {
		g = g + G
		h = h + 4
		i = i - G
		goto b
	}
a:
	return
c:
	c = u
	b = v
	w = j
g:
	k = 4
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(b+k))) = uint16(l)
	x = 6
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(l)
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(l)
	f = 4095
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(f)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+y))))
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(n)
	z = 8
	*(*uint16)(unsafe.Add(a, uint32(b+z))) = uint16(f)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+k))))
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+18))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(f)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	*(*uint16)(unsafe.Add(a, uint32(b+28))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(f)
	A = b + 32
	q = w + k
	if e&-4 != q {
		c = c + z
		b = A
		w = q
		goto g
	}
	if t == 0 {
		goto f
	}
	B = A
	C = q
	goto d
}
func Fn22648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, O, P, o, f, w, c, d, x, Q, R, h, y, i, z, S int32
	var A, B, T, j, U, V, W, p, C, q, D, e, g, E, F, b int32
	var X, G, H, k, Y, Z, I, aa, ab, l, ac, J, ad, ae, r, af int32
	var ag, K, n, s, t, u, ah, L, ai, N, aj int32
	v = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if v < O {
		P = *(*int32)(unsafe.Add(a, uint32(l3)))
		o = v
		for {
			f = 2
			w = o << (uint(f) % 32)
			c = *(*int32)(unsafe.Add(a, uint32(P+w)))
			d = *(*int32)(unsafe.Add(a, uint32(l2+w)))
			x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
			Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
			R = int32(uint32(Q+x*3+f) >> (uint(f) % 32))
			*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(R)
			h = c + f
			y = d + 1
			i = *(*int32)(unsafe.Add(a, uint32(l1)+40))
			z = i - f
			if z == 0 {
				n = y
				s = c
				t = h
			} else {
				if i&1 == 0 {
					p = y
					C = c
					q = h
					D = z
				} else {
					S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
					A = 3
					B = S * A
					T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					j = 2
					U = int32(uint32(B+T+1) >> (uint(j) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(U)
					V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
					W = int32(uint32(B+V+j) >> (uint(j) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(W)
					p = d + j
					C = h
					q = c + 4
					D = i - A
				}
				if i == 3 {
					n = p
					s = h
					t = q
				} else {
					e = p
					g = q - 2
					E = C
					F = D
					for {
						b = 2
						X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
						G = 3
						H = X * G
						k = 1
						Y = int32(*(*uint8)(unsafe.Add(a, uint32(e-k))))
						Z = int32(uint32(H+Y+k) >> (uint(b) % 32))
						*(*uint8)(unsafe.Add(a, uint32(g+b))) = uint8(Z)
						I = e + k
						aa = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
						ab = int32(uint32(H+aa+b) >> (uint(b) % 32))
						*(*uint8)(unsafe.Add(a, uint32(E)+3)) = uint8(ab)
						l = g + 4
						ac = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
						J = ac * G
						ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
						ae = int32(uint32(J+ad+k) >> (uint(b) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ae)
						r = e + b
						af = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
						ag = int32(uint32(J+af+b) >> (uint(b) % 32))
						*(*uint8)(unsafe.Add(a, uint32(g+5))) = uint8(ag)
						K = F - b
						if K != 0 {
							e = r
							g = l
							E = l
							F = K
							continue
						}
						break
						break
					}
					n = r
					s = l
					t = g + 6
				}
			}
			u = 1
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(n-u))))
			L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
			ai = int32(uint32(ah+L*3+u) >> 2)
			*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ai)
			*(*uint8)(unsafe.Add(a, uint32(s)+3)) = uint8(L)
			N = o + u
			aj = *(*int32)(unsafe.Add(a, uint32(l0)+312))
			if N < aj {
				o = N
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, l, j, ap, aq, x, d, b, e, y, n, o, z, A, B, ar int32
	var p, q, as, C, at, r, D, i, s, E, F, G, au, t, u, av int32
	var H, aw, c, I, J, K, L, v, N, w, ax, ay, O, P, Q, R int32
	var S, T, U, f, g, V, W, k, az, aA, X, aB, aC, Y, aD, aE int32
	var Z, aF, aG, aa, ab, ac, ad, aH, ae, aI, af, ag, ah, ai, aj, ak int32
	var al, am, aJ, aK, an, ao int32
	h = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l <= h {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = ap + aq
	d = int32(*(*uint8)(unsafe.Add(a, uint32(x+174))))
	b = d - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(x+164))))
	if e != 0 {
		goto e
	}
	if 2 <= uint32(d) {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	an = 0
g:
	if aK != 0 {
		goto b
	}
	ao = an + d
	if ao < l {
		an = ao
		goto g
	}
a:
	return
b:
	goto b
e:
	if uint32(d) <= 1 {
		goto h
	}
	i = h
	s = h
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if E != 0 {
		goto j
	}
	c = 0
k:
	if b <= 0 {
		goto c
	}
	I = 2
	J = j + i<<(uint(I)%32)
	K = j + (i+1)<<(uint(I)%32)
	L = b & 3
	if L == 0 {
		goto l
	}
	v = J
	N = L
	w = K
m:
	if c != 0 {
		goto n
	}
o:
	O = 4
	P = w + O
	Q = v + O
	R = N - 1
	if R != 0 {
		v = Q
		N = R
		w = P
		goto m
	}
	S = b & -4
	T = Q
	U = P
p:
	if uint32(b) < 4 {
		goto c
	}
	f = T
	g = U
	V = S + 4
q:
	W = 0
	k = base.B2i32(c == W)
	if k == W {
		goto r
	}
s:
	if k == 0 {
		goto t
	}
u:
	if k == 0 {
		goto v
	}
w:
	if k == 0 {
		goto x
	}
y:
	aa = 16
	ab = 4
	ac = V - ab
	if ab < ac {
		f = f + aa
		g = g + aa
		V = ac
		goto q
	}
c:
	ad = i + d
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if ad < aH {
		i = ad
		s = s + 1
		goto i
	}
	goto a
h:
	y = l
	n = h
	o = h
z:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if z != 0 {
		goto A
	}
	r = y
B:
	D = n + d
	if D < r {
		y = r
		n = D
		o = o + 1
		goto z
	}
	goto a
A:
	A = 2
	B = *(*int32)(unsafe.Add(a, uint32(j+n<<(uint(A)%32))))
	ar = *(*int32)(unsafe.Add(a, uint32(l2+o<<(uint(A)%32))))
	p = ar
	q = B
C:
	if e != 0 {
		goto D
	}
E:
	C = e + q
	if uint32(C) < uint32(B+z) {
		p = p + 1
		q = C
		goto C
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	r = at
	goto B
D:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	base.MemoryFill(m, q, as, e)
	goto E
j:
	F = 2
	G = *(*int32)(unsafe.Add(a, uint32(j+i<<(uint(F)%32))))
	au = *(*int32)(unsafe.Add(a, uint32(l2+s<<(uint(F)%32))))
	t = au
	u = G
F:
	if e != 0 {
		goto G
	}
H:
	H = e + u
	if uint32(H) < uint32(G+E) {
		t = t + 1
		u = H
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c = aw
	goto k
G:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	base.MemoryFill(m, u, av, e)
	goto H
l:
	S = b
	T = J
	U = K
	goto p
n:
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	base.MemoryCopy(m, ax, ay, c)
	goto o
r:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, az, aA, c)
	goto s
t:
	X = 4
	aB = *(*int32)(unsafe.Add(a, uint32(g+X)))
	aC = *(*int32)(unsafe.Add(a, uint32(f+X)))
	base.MemoryCopy(m, aB, aC, c)
	goto u
v:
	Y = 8
	aD = *(*int32)(unsafe.Add(a, uint32(g+Y)))
	aE = *(*int32)(unsafe.Add(a, uint32(f+Y)))
	base.MemoryCopy(m, aD, aE, c)
	goto w
x:
	Z = 12
	aF = *(*int32)(unsafe.Add(a, uint32(g+Z)))
	aG = *(*int32)(unsafe.Add(a, uint32(f+Z)))
	base.MemoryCopy(m, aF, aG, c)
	goto y
f:
	ae = 0
I:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if aI != 0 {
		goto b
	}
	if b <= 0 {
		goto d
	}
	af = b & 3
	if af == 0 {
		goto J
	}
	ag = af
K:
	ah = ag - 1
	if ah != 0 {
		ag = ah
		goto K
	}
	ai = b & -4
L:
	if uint32(b) < 4 {
		goto d
	}
	aj = ai + 4
M:
	ak = 4
	al = aj - ak
	if ak < al {
		aj = al
		goto M
	}
d:
	am = ae + d
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if am < aJ {
		ae = am
		goto I
	}
	goto a
J:
	ai = b
	goto L
}
func Fn22864(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) int32 {
	a := m.M
	var e, j, b, k, c, l, n, o, p, q, r, s, t, u, f, v int32
	var g, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, h, N, O, P, Q, R, S, T, U, V, W, X, i int32
	var d float64
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k <= e {
		goto f
	}
	i = e
g:
	m.G0 = b + 16
	return i
f:
	d = base.F64_add(l1, l2)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if c == 0 {
		goto d
	}
	l = Fn12103(m, c, 23938628, 23919884, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	o = Fn12103(m, c, 23938628, 23935408, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	q = Fn12103(m, c, 23938628, 23933520, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
	}
	s = Fn12103(m, c, 23938628, 23947904, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
c:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	if u&7 == 1 {
		goto h
	}
	f = 4
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if v&224 == 32 {
		goto j
	}
	g = 12
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+80))
	m.T0[x].(func(*base.Module, int32, float64, int32, int32, int32, int32, int32))(m, c, d, f, g, b+12, b+8, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = W + X
	goto g
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	m.T0[A].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, c, d, 1, b+12, b+8, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if C&224 != 32 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	m.T0[G].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, c, base.F64_add(base.F64_sub(d, base.F64_convert_i32_s(D+E)), float64(-2.16e+07)), 0, b+4, b, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	h = I + J - (K + L)
	if 0 <= h {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	m.T0[O].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, c, base.F64_add(d, base.F64_convert_i32_s(h)), 1, b+12, b+8, l3)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	return 0
h:
	f = 12
	goto i
j:
	g = 4
	goto k
e:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	if Q&7 != 1 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	m.T0[U].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, c, base.F64_sub(d, base.F64_convert_i32_s(R+S)), 0, b+12, b+8, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23028(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b, d, f, h, j, l, o, q, s, u, w, y, A, C, E, G
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = I, K, N, P, R, T, V, X, Z, ab, ad, af, ah, aj, al, an
	_, _, _, _, _, _, _ = ap, ar, at, av, ax, az, aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23891328
	b = Fn26647(m, l0+2360)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn26647(m, l0+2296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn26647(m, l0+2232)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn26647(m, l0+2168)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26647(m, l0+2104)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26647(m, l0+2040)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn25523(m, l0+2000)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn25523(m, l0+1964)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn25523(m, l0+1928)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26647(m, l0+1860)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn26647(m, l0+1796)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26647(m, l0+1732)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn26647(m, l0+1668)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn26647(m, l0+1604)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn26647(m, l0+1540)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26647(m, l0+1476)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn26647(m, l0+1412)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn26647(m, l0+1348)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn26647(m, l0+1284)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn26647(m, l0+1220)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn26647(m, l0+1156)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn26647(m, l0+1092)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26647(m, l0+1028)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn26647(m, l0+964)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn26647(m, l0+900)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn26647(m, l0+836)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26647(m, l0+772)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26647(m, l0+708)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26647(m, l0+644)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn26647(m, l0+580)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn26647(m, l0+516)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn26647(m, l0+452)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn26647(m, l0+388)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn26647(m, l0+324)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn26647(m, l0+260)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn26647(m, l0+196)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26647(m, l0+132)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn26647(m, l0+68)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn26647(m, l0+4)
	a = m.M
	aC = m.ExcPending
	if aC == 0 {
		return l0
	}
a:
	return 0
}
func Fn23177(m *base.Module, l0 int32) {
	a := m.M
	var q, r, s, e, t, u, v, c, d, j, k, l, n, f, w, x int32
	var o, p, b, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, g, Q, R, S, h, T, U, V, i, W, X, Y int32
	var Z int32
	_, _, _, _, _, _, _, _, _ = w, y, A, C, E, G, I, K, N
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch s - 3 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	case 3:
		goto h
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	Z = m.G0
	m.G0 = Z + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.T0[R].(func(*base.Module, int32))(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-4)))
	if d == 0 {
		goto d
	}
	j = c + d*96
	k = d & 7
	if k != 0 {
		goto l
	}
	p = j
m:
	if uint32((d-1)&134217727) < 7 {
		goto d
	}
	b = p - 768
n:
	y = Fn23181(m, b+672)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn23181(m, b+576)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn23181(m, b+480)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn23181(m, b+384)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn23181(m, b+288)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn23181(m, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn23181(m, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn23181(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b != c {
		b = b - 768
		goto n
	}
d:
	Fn24872(m, c-8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[u].(func(*base.Module, int32))(m, e)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
l:
	l = j
	n = k
o:
	f = l - 96
	w = Fn23181(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = n - 1
	if o != 0 {
		l = f
		n = o
		goto o
	}
	p = f
	goto m
i:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn24872(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn24872(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto j
k:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.T0[X].(func(*base.Module, int32))(m, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23181(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	_ = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23895492
	Fn23177(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn26647(m, l0+28)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return l0
	}
a:
	return 0
}
func Fn23244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, p, f, q, g, r, s, t, u, k, v, w, c, h, x, y int32
	var z, A, l, B, C, D, d, i, E, F, G, H, n, I, J, K int32
	var e, j, L, N, O, P, o, Q, R, S, T, U int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto b
	}
	if l3 <= l2 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < p {
		goto b
	}
	f = l0 + 16
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if -1 <= g {
		goto d
	}
e:
	s = Fn27028(m, b, g+1, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = u
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(v+k<<2))) = q
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if -1 <= h {
		goto h
	}
i:
	y = Fn27028(m, c, h+1, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = A
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(B+l<<2))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + 1
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if -1 <= i {
		goto l
	}
m:
	F = Fn27028(m, d, i+1, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = H
o:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(I+n<<2))) = l2 + D
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J + 1
n:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if -1 <= j {
		goto p
	}
c:
	N = Fn27028(m, e, j+1, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = P
r:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(Q+o<<2))) = K + l3
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R + 1
q:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S <= 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn27024(m, T, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g < r {
		k = g
		goto g
	}
	goto e
a:
	return
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h < x {
		l = h
		goto k
	}
	goto i
l:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i < E {
		n = i
		goto o
	}
	goto m
p:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j < L {
		o = j
		goto r
	}
	goto c
	goto c
}
func Fn23787(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, E, b, r, F, u, G, H, I, v, e, k, J, K, L, N int32
	var O, h, l, w, P, Q, R, S, c, s, T, x, U, V, W, y int32
	var f, n, X, Y, Z, aa, ab, i, o, z, ac, ad, d, t, ae, A int32
	var af, ag, ah, B, g, p, ai, aj, ak, al, am, j, q, C, an, ao int32
	var ap int32
	_, _, _ = H, V, ag
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	switch D {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	}
	Fn23680(m, l0, l1+40, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
p:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	return
o:
	ad = m.G0
	d = ad - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	t = l1 + 56
	ae = *(*int32)(unsafe.Add(a, uint32(l1+40)+24))
	A = Fn26325(m, t, ae, 4, d+12, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if A == t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	B = 8
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	p = *(*int32)(unsafe.Add(a, uint32(d+B)))
	if p == 0 {
		goto r
	}
	if g < -1 {
		goto b
	}
	if 0&base.B2i32(g == -1) != 0 {
		goto b
	}
	if g == -1 {
		goto s
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(p+g<<1))))
	if aj != 0 {
		goto b
	}
	j = g
	q = 8
e:
	if j <= 1023 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	C = q | -32
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
f:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
v:
	m.G0 = d + 16
	return
n:
	S = m.G0
	c = S - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	s = l1 + 56
	T = *(*int32)(unsafe.Add(a, uint32(l1+40)+24))
	x = Fn26325(m, s, T, 3, c+12, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x == s {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	y = 8
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	n = *(*int32)(unsafe.Add(a, uint32(c+y)))
	if n == 0 {
		goto x
	}
	if f < -1 {
		goto c
	}
	if 0&base.B2i32(f == -1) != 0 {
		goto c
	}
	if f == -1 {
		goto y
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(n+f<<1))))
	if Y != 0 {
		goto c
	}
	i = f
	o = 8
g:
	if i <= 1023 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	z = o | -32
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
B:
	m.G0 = c + 16
	return
m:
	Fn23681(m, l0, l1+40)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
l:
	Fn23680(m, l0, l1+40, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
k:
	E = m.G0
	b = E - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	r = l1 + 56
	F = *(*int32)(unsafe.Add(a, uint32(l1+40)+24))
	u = Fn26325(m, r, F, 2, b+12, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if u == r {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = 8
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	k = *(*int32)(unsafe.Add(a, uint32(b+v)))
	if k == 0 {
		goto D
	}
	if e < -1 {
		goto d
	}
	if 0&base.B2i32(e == -1) != 0 {
		goto d
	}
	if e == -1 {
		goto E
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(k+e<<1))))
	if K != 0 {
		goto d
	}
	h = e
	l = 8
i:
	if h <= 1023 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	w = l | -32
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
H:
	m.G0 = b + 16
	return
a:
	return
C:
	H = Fn26634(m, l0, r, 3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto H
D:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(J)
	goto j
E:
	if e != -1 {
		h = e
		l = 8
		goto i
	}
	N = Fn26892(m, k)
	a = m.M
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	h = N
	l = O
	goto i
d:
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto j
F:
	w = l&31 | h<<5
	goto G
w:
	V = Fn26634(m, l0, s, 3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto B
x:
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(X)
	goto h
y:
	if f != -1 {
		i = f
		o = 8
		goto g
	}
	aa = Fn26892(m, n)
	a = m.M
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	i = aa
	o = ab
	goto g
c:
	Z = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(Z)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto h
z:
	z = o&31 | i<<5
	goto A
q:
	ag = Fn26634(m, l0, t, 3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto v
r:
	ai = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ai)
	goto f
s:
	if g != -1 {
		j = g
		q = 8
		goto e
	}
	al = Fn26892(m, p)
	a = m.M
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	j = al
	q = am
	goto e
b:
	ak = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ak)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto f
t:
	C = q&31 | j<<5
	goto u
}
func Fn24035(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, j, g, p, k, b, q, r, s, t, h, u, l, i, v int32
	var n, c, w, x, y, z, A, B, C int32
	var d, e int64
	_, _, _ = s, y, B
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = l0 + 24
	o = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(o)
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = 23903124
	g = l0 + 36
	p = 17
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(p)
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = 23903124
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = -2
	q = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+172)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+136)) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = d
	r = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+108)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+160)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = 12884901888
	s = Fn25525(m, l0+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 2
	h = l0 + 256
	u = 17
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(u)
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h))) = 23903124
	i = l0 + 268
	v = 17
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(v)
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i))) = 23903124
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+348)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = -2
	w = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = c
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+408)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+404)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+396)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+368)) = uint8(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+360)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(l0)+352)) = e
	x = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+340)) = uint16(x)
	*(*int64)(unsafe.Add(a, uint32(l0)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+384)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+392)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+416)) = 12884901888
	y = Fn25525(m, l0+424)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+476)) = 8589934592
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(A)
	B = Fn25525(m, l0+484)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return l0
	}
a:
	return 0
}
func Fn24374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, c, t, j, u, v, w, x, f, g, k, l, d, n, h, o int32
	var y, z, A, B, b int32
	var C, i, p, q, e, r int64
	s = m.G0
	c = s - 128
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < t {
		goto f
	}
	if 32 <= uint32(l2) {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 27
	b = 0
a:
	m.G0 = c + 128
	return b
f:
	b = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	b = 0
	goto a
j:
	switch l2 {
	case 0:
		b = l2
		goto a
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
b:
	f = l1
	g = c
	k = l2
m:
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	r = int64(uint64(e) >> 32)
	l = base.I32_wrap_i64(r)
	d = base.I32_wrap_i64(e)
	if e&281470698455295 != 0 {
		goto n
	}
	n = int32(uint32(d)>>8)&255 | int32(uint32(d)>>16) | l
	if n == 1 {
		goto c
	}
	h = n
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	o = k - 1
	if o != 0 {
		f = f + 8
		g = g + 4
		k = o
		goto m
	}
	y = Fn24373(m, l0, c, l2, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	b = y
	goto a
h:
	u = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if base.B2i32(u == 0) == 0 {
		goto j
	}
	goto i
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+609)))
	if x != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	if i&72057594037862655 != 83886080 {
		goto b
	}
	p = int64(uint64(i) >> 32)
	if p == 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if q&-4278190081 != 1280 {
		goto b
	}
	b = base.I32_wrap_i64(int64(uint64(q)>>16)) | (base.I32_wrap_i64(p) | base.I32_wrap_i64(i)<<8) | 196
	goto a
k:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	v = Fn24370(m, l0, C, l3)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		b = v
		goto a
	}
e:
	return 0
c:
	A = Fn24372(m, l0, l1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	b = A
	goto a
n:
	if e&1099511627775 == 83887360 {
		goto o
	}
	if r != 0 {
		goto c
	}
	if d&255 != 0 {
		goto c
	}
	h = d | 194
	goto d
o:
	h = l | 193
	goto d
}
func Fn24586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, e, k, l, i, v, f, n, g, o, w, p, q, r, b, c int32
	var d, s, h, t, x, y, z, u int32
	_ = y
	if l2 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3
	j = 1
	if uint32(l3) <= uint32(j) {
		goto e
	}
	e = l3
f:
	k = e << 6
	if 67108863 < uint32(l3) {
		goto g
	}
	l = k | 4
h:
	i = Fn25405(m, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	f = i + 4
	n = e & 7
	if n != 0 {
		goto i
	}
	r = f
j:
	if 7 <= uint32((e-1)&67108863) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if 0 < l3 {
		goto m
	}
c:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
e:
	e = j
	goto f
g:
	l = -1
	goto h
a:
	return
i:
	g = f
	o = n
n:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(g+4))) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24307284
	p = g - -64
	q = o - 1
	if q != 0 {
		g = p
		o = q
		goto n
	}
	r = p
	goto j
k:
	b = r
o:
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(b+452))) = uint16(c)
	d = 24307284
	*(*int32)(unsafe.Add(a, uint32(b+448))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+388))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+384))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+324))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+320))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+260))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+256))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+196))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+192))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+132))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b+128))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+68))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	s = b + 512
	if s != f+k {
		b = s
		goto o
	}
	goto l
m:
	h = 0
	t = l3
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = Fn26654(m, x+h, h+l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	u = t - 1
	if u != 0 {
		h = h - -64
		t = u
		goto p
	}
	goto c
	goto c
}
func Fn24704(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, b, z, A, B, l, C, D, g, E, F, G, H, I, n, c int32
	var J, K, o, h, L, N, O, p, P, q, r, Q, i, R, s, S int32
	var T, t, U, V, d, W, X, u, j, Y, Z, aa, ab, ac, ad int32
	var k, v, e, w, x, f float64
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < z {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+32))
	l = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	if l2 != 0 {
		goto g
	}
	k = base.F64_add(l1, base.F64_convert_i32_s(l))
h:
	D = m.G0
	g = D - 16
	m.G0 = g
	E = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < E {
		goto c
	}
	v = float64(8.64e+07)
	e = base.F64_floor(base.F64_div(k, v))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(k), base.F64_mul(e, v)))
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto i
	}
	Fn23281(m, base.I32_trunc_sat_f64_s(e), b+12, b+7, b+6, b+5, g+14, l5)
	a = m.M
c:
	m.G0 = g + 16
	F = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < F {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c&3 != 0 {
		h = 0
		goto d
	}
	J = base.I32_rem_s(c, int32(100))
	if J != 0 {
		h = 12
		goto d
	}
	K = base.I32_rem_s(c, int32(400))
	if K != 0 {
		goto j
	}
	o = 12
k:
	h = o
d:
	L = int32(*(*int8)(unsafe.Add(a, uint32(n+23896832+h))))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	p = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, c, n, I, H&255, G, L, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = p - q
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	if l2 == 0 {
		goto a
	}
	if p == q {
		goto a
	}
	w = base.F64_sub(l1, base.F64_convert_i32_s(r))
	Q = m.G0
	i = Q - 16
	m.G0 = i
	R = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < R {
		goto e
	}
	x = float64(8.64e+07)
	f = base.F64_floor(base.F64_div(w, x))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(w), base.F64_mul(f, x)))
	if base.F64_lt(f, float64(-2.147483648e+09))|base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto l
	}
	Fn23281(m, base.I32_trunc_sat_f64_s(f), b+12, b+7, b+6, b+5, i+14, l5)
	a = m.M
e:
	m.G0 = i + 16
	s = 0
	S = *(*int32)(unsafe.Add(a, uint32(l5)))
	if s < S {
		goto a
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	t = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d&3 != 0 {
		j = s
		goto f
	}
	W = base.I32_rem_s(d, int32(100))
	if W != 0 {
		j = 12
		goto f
	}
	X = base.I32_rem_s(d, int32(400))
	if X != 0 {
		goto m
	}
	u = 12
n:
	j = u
f:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(t+23896832+j))))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, d, t, T, V&255, U, Y, l5)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab - ad
a:
	m.G0 = b + 16
	return
b:
	return
g:
	k = l1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto c
j:
	o = 0
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto e
m:
	u = 0
	goto n
}
func Fn24931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, I, J, b, K, c, L, s, t, u, v, h, N, w, i, x int32
	var O, P, Q, y, R, S, e, T, j, z, U, V, W, X, Y, d int32
	var Z, k, A, aa, ab, ac, ad, ae, af, ag, l, B, ah, f, n, ai int32
	var aj, C, ak, al, D, E, o, am, an, F, G, p, ao, H, ap, aq int32
	var ar, as, at, au, av, aw, ax, q, ay, az, r, aA, aB, aC, aD, aE int32
	var aF, aG, aH int32
	var aI, aJ int64
	_, _, _ = ae, au, ay
	g = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if I == g {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if aA == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if aD == 0 {
		goto k
	}
	aG = Fn24934(m, l1, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	return aG
i:
	J = m.G0
	b = J - 112
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		r = g
		goto c
	}
	c = l1 + 44
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch L {
	case 0:
		i = 9355702
		goto d
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 112
	return r
h:
	O = Fn26804(m, 8710446, x, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+120)) = O
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q == 2 {
		goto n
	}
	e = Fn25528(m, b+20, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	z = 0
	if l2 == z {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U <= 0 {
		goto p
	}
q:
	d = 0
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Z {
		q = g
		goto e
	}
	k = 0
	A = Fn25527(m, b - -64, d, k, k, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn25531(m, l1+8, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn25530(m, c, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn25523(m, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	if ag != 0 {
		goto r
	}
s:
	C = 9355702
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch ak {
	case 0:
		o = C
		goto f
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = i
	goto h
l:
	i = l1 + 63
	goto d
m:
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t != 0 {
		i = t
		goto d
	}
	u = 9355702
	v = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if v != 0 {
		goto w
	}
	h = u
x:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N == 64 {
		goto y
	}
	w = h
z:
	x = w
	goto h
w:
	h = v
	goto x
y:
	w = u
	goto z
a:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -127
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = S
	goto c
o:
	d = 0
	goto b
p:
	if j == 0 {
		goto A
	}
	switch z {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto q
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = 0
	goto b
C:
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	d = Y
	goto b
B:
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	d = W
	goto b
e:
	ay = Fn25523(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = q
	goto c
r:
	l = b - -64
	B = 8661969
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	ah = Fn27955(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ah
	f = b + 56
	n = l1 + 80
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n == 0 {
		goto D
	}
	ai = Fn27955(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
E:
	aI = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	Fn25548(m, c, b+8, b, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto s
D:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto E
F:
	if base.B2i32(ao == 0) == 0 {
		goto G
	}
	aw = Fn24932(m, l1, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	q = aw
	goto e
g:
	ao = Fn27948(m, o, p)
	a = m.M
	goto F
H:
	p = l1 + 63
	goto g
f:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch am {
	case 0:
		p = C
		goto g
	case 1:
		goto H
	case 2:
		goto I
	default:
		goto v
	}
t:
	o = e + 19
	goto f
u:
	al = *(*int32)(unsafe.Add(a, uint32(e)+28))
	D = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if D != 0 {
		goto J
	}
	E = 9355702
K:
	o = E
	goto f
J:
	E = D
	goto K
I:
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if F != 0 {
		goto L
	}
	G = 9355702
M:
	p = G
	goto g
L:
	G = F
	goto M
G:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23941404
	ap = Fn25528(m, b+76, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn22808(m, ar, b - -64, l1, b+56, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23941404
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	au = Fn25523(m, ap)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	q = at
	goto e
j:
	aB = Fn24932(m, l1, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	return aB
k:
	aE = Fn24933(m, l1, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return aE
}
func Fn25593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, e, b, f, h, i, j, u, k, l, v, n, w, c, o, x int32
	var p, y, z, A, B, C, D, E, F, G, H, I, J, g, K, L int32
	var N, O, P int32
	var q, r, s, t int64
	_, _, _ = A, F, I
	d = 0
	q = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if uint32((h-48)&255) <= 9 {
		goto d
	}
	l = h - 65
	if 25 < uint32(l) {
		c = d
		goto a
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	n = v - 65
	if 25 < uint32(n) {
		c = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if w != 0 {
		c = d
		goto a
	}
	c = l*26 + n + 1001
a:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l5)))
	if o < x {
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + -47
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	y = Fn25397(m, e+-56, base.I32_wrap_i64(r), base.I32_wrap_i64(int64(uint64(r)>>32)), l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = Fn25400(m, y, 0, l5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	D = Fn25397(m, e+-56, base.I32_wrap_i64(s), base.I32_wrap_i64(int64(uint64(s)>>32)), l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn25400(m, D, 0, l5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	I = Fn25397(m, e+-56, base.I32_wrap_i64(t), base.I32_wrap_i64(int64(uint64(t)>>32)), l5)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	g = Fn25393(m, e+-56, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	L = *(*int32)(unsafe.Add(a, uint32(l5)))
	if L <= 0 {
		goto e
	}
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
c:
	m.G0 = b - -64
	return
d:
	i = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((i-58)&255) < 246 {
		c = d
		goto a
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((j-58)&255) < 246 {
		c = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if u != 0 {
		c = d
		goto a
	}
	k = 10
	c = (h*k+i)*k + j - 5327
	goto a
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + C
	goto f
}
func Fn25642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, K, L, r, s, N, O, P, e, l, Q, R, g, S, t int32
	var T, u, v, n, w, x, U, o, y, z, V, A, W, B, X, h int32
	var i, Y, c, C, Z, j, aa, D, E, ab, ac, F, G, p, ad, H int32
	var I, J, q, ae, d, f int32
	k = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if l1 < K {
		d = k
		goto a
	}
	if uint32(l1) <= 65535 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(l1) <= 1114111 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = X - 1
	i = l
c:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(i+h<<1))))
	c = Y
g:
	C = c & 65535
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if uint32(C) <= uint32(Z) {
		f = 1
		goto b
	}
	j = 1
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if C == aa|j {
		d = j
		goto a
	}
	D = c & 65535
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(D) < uint32(E) {
		goto h
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if uint32(ac) <= uint32(D) {
		goto i
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(G) <= uint32(c&65535) {
		p = G
		goto d
	}
	f = base.B2i32(uint32(c&6) < 3)
b:
	return f
a:
	f = d
	goto b
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(l1)>>8)))))
	if r == 0 {
		d = k
		goto a
	}
	if int32(1)<<(uint(int32(uint32(l1)>>5)&7)%32)&r == 0 {
		d = k
		goto a
	}
	if l1&64512 == 55296 {
		c = 1
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N+int32(uint32(l1)>>5)&134217726))))
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h = O + l1&63
	i = P
	goto c
f:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Q <= l1 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+22)))
	if S != 0 {
		goto k
	}
	t = 2040
l:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(g+l1>>14<<1+t))))
	u = int32(*(*int16)(unsafe.Add(a, uint32(g+int32(uint32(l1)>>8)&62+T<<1))))
	v = u & 65535
	n = int32(uint32(l1) >> 4)
	w = n & 31
	if 0 <= u {
		goto m
	}
	o = 1
	y = 2
	z = g + v&32767<<(uint(o)%32) + n&24<<(uint(o)%32) + int32(uint32(w)>>(uint(y)%32))&6
	V = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	A = n & 7 << (uint(o) % 32)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(z+A)+2)))
	B = V<<(uint(A+y)%32)&196608 | W
n:
	h = B + l1&15
	i = l
	goto c
j:
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = R - 2
	i = l
	goto c
k:
	t = 128
	goto l
m:
	x = 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(g+w<<(uint(x)%32)+v<<(uint(x)%32)))))
	B = U
	goto n
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	H = 65535
	if uint32(c&H) < uint32(p&H) {
		goto o
	}
	I = c + E - p
p:
	J = ad + I&65534
	q = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if 511 < uint32(q) {
		f = 0
		goto b
	}
	if uint32(q) < 256 {
		d = j
		goto a
	}
	if q&128 == 0 {
		d = j
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(J-2))))
	d = base.B2i32(uint32(ae) < 256)
	goto a
h:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	p = ab
	goto d
i:
	F = c & 65535
	f = base.B2i32(uint32(F) < 64513) | base.B2i32(F == 65024)
	goto b
o:
	I = c
	goto p
}
func Fn25675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, c, aa, ab, d, ac, D, E, e, l, ad, F, g, ae, h, n int32
	var af, t, u, G, o, H, ag, v, I, J, ah, ai, w, x, K, p int32
	var aj, L, ak, al, N, i, am, O, P, y, an, ao, Q, ap, z, q int32
	var aq, A, j, ar, R, S, b, T, as, f, at, au, av, aw, ax, ay int32
	var az, r, U, V, W, s, X, aA, B, k, aB, Y, aC, Z int32
	C = l1
	c = l2
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aa == 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto k
	}
l:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(C)
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(c)
	O = 2
	P = i + O
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	if uint32(c) < uint32(O) {
		Y = P
		goto e
	}
f:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC - Z
	return Z
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = ac - D
	e = E >> 1
	if e < -1 {
		goto g
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if l&16 == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = l & 2
	if F != 0 {
		goto m
	}
	g = ad
n:
	if e == -1 {
		goto o
	}
	if e < g {
		goto p
	}
	G = g
q:
	o = G
r:
	if o <= 1023 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	H = l | -32
t:
	ag = H & 65519
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ag)
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = 1
	J = e + I
	ah = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if ai&2 != 0 {
		goto u
	}
	w = ah << (uint(I) % 32)
v:
	if w < J {
		goto w
	}
	x = w
x:
	if x <= 256 {
		goto y
	}
	K = x
z:
	p = Fn26651(m, v, K)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	if p == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p + E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + (ab - D)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(L)+12))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if al&2 != 0 {
		goto C
	}
	N = ak
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N - e
	goto j
m:
	g = 29
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F != 0 {
		goto E
	}
	h = ae
F:
	if g <= 0 {
		u = h
		goto h
	}
	n = h
G:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		u = n
		goto h
	}
	t = n + 2
	if uint32(t) < uint32(h+g<<1) {
		n = t
		goto G
	}
	u = t
h:
	o = (u - h) >> 1
	goto r
E:
	h = d + 6
	goto F
p:
	G = e
	goto q
s:
	H = l&31 | o<<5
	goto t
u:
	w = 58
	goto v
w:
	x = J
	goto x
y:
	K = 256
	goto z
A:
	return 0
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return 0
C:
	N = 29
	goto D
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	y = i - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	an = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if an&64512 != 56320 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(ao) {
		goto a
	}
	Q = i - 4
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if ap&64512 != 55296 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Q
a:
	z = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(q) <= uint32(aq) {
		s = z
		goto b
	}
	A = q - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	j = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if j&64512 != 56320 {
		b = j
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(A) <= uint32(ar) {
		b = j
		goto c
	}
	R = q - 4
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if S&64512 != 55296 {
		b = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
	b = j + S<<10 - 56613888
c:
	if b&-1024 == 55296 {
		s = z
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(T)+6)))
	if uint32(b) < uint32(as) {
		s = z
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(T)+32))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(b) <= 65535 {
		goto I
	}
	if uint32(b) <= 1114111 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = az - 1
d:
	U = 1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(at+r<<(uint(U)%32)))))
	if 64511 < uint32(V) {
		goto K
	}
	W = 0
L:
	s = W
b:
	if uint32(c) < uint32(s&255) {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X + 2
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = X
M:
	k = B - 2
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aB)
	if k != aA {
		B = k
		goto M
	}
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(C)
	if 1 < uint32(c) {
		goto f
	}
	Y = k + 2
	goto e
k:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if uint32(c) < uint32(am) {
		goto H
	}
	goto l
I:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au+int32(uint32(b)>>5)&134217726))))
	r = av + b&63
	goto d
J:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if !(aw <= b) {
		ay = Fn26316(m, f, b)
		a = m.M
		r = ay
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = ax - 2
	goto d
K:
	W = int32(uint32(V) >> (uint(U) % 32))
	goto L
}
func Fn25782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, f, b, s, i, g, t, u, h, d, v, w, e, x, y, z int32
	var A, c, B, k, l, n, C, D, j, o, E, F, G, H, I, J int32
	var p, q int64
	_, _, _ = v, y, C
	r = m.G0
	f = r - 16
	m.G0 = f
	b = Fn25340(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 481036337152
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 878368812
	*(*int32)(unsafe.Add(a, uint32(b))) = 24038916
	i = 0
	base.MemoryFill(m, b+128, i, int32(132))
	g = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 24039020
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = 24277620
	*(*int32)(unsafe.Add(a, uint32(g))) = 24277828
	t = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	if l1 != 0 {
		goto d
	}
	d = f + 8
e:
	v = Fn26930(m, b+112, h, 0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = Fn25405(m, 44)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < A {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
b:
	c = Fn25405(m, 812)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = 24039080
	C = Fn27020(m, c+792, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+536)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o <= j {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = o
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
i:
	if e == 0 {
		goto c
	}
	H = Fn25812(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn24872(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = f + 16
	return b
a:
	return 0
d:
	d = l1
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	y = Fn27020(m, e+4, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = p
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k <= 0 {
		goto j
	}
	n = k
k:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = n
	goto i
j:
	l = 7
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	n = l
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e
	goto c
}
func Fn26035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var f, a, n, o, p, h, q, r, d, s, i, b, t, u, j, v int32
	var w, x, e, y, k, l, g int32
	f = 0
	if l0 == f {
		goto f
	}
	a = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if a < 0 {
		g = f
		goto d
	}
	if 55296 <= uint32(a) {
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[115]))))
	d = a&31 + r<<2
a:
	s = int32(*(*uint16)(unsafe.Add(c, uint32(d<<1)+uint32(_consts[115]))))
	i = s & 7
	if 4 <= uint32(i) {
		goto e
	}
	l = i
h:
	g = base.B2i32(l != 0)
d:
	return g
f:
	return 0
c:
	return 0
g:
	if 65536 <= uint32(a) {
		goto i
	}
	if uint32(a) < 56320 {
		goto j
	}
	h = 0
k:
	q = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&268435454+h)+uint32(_consts[115]))))
	d = a&31 + q<<2
	goto a
i:
	if 1114111 < uint32(a) {
		d = 3596
		goto a
	}
	if 919551 < uint32(a) {
		d = 13540
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[116]))))
	p = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(a)>>4)&126+o<<1)+uint32(_consts[115]))))
	d = a&31 + p<<2
	goto a
j:
	h = 640
	goto k
e:
	b = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if b < 0 {
		g = f
		goto d
	}
	if uint32(b) <= 55295 {
		goto l
	}
	if uint32(b) <= 65535 {
		goto m
	}
	if 1114111 < uint32(b) {
		e = 3596
		goto b
	}
	if 919551 < uint32(b) {
		e = 13540
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[116]))))
	x = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(b)>>4)&126+w<<1)+uint32(_consts[115]))))
	e = b&31 + x<<2
b:
	y = int32(*(*uint16)(unsafe.Add(c, uint32(e<<1)+uint32(_consts[115]))))
	k = y & 7
	if 3 < uint32(k) {
		goto e
	}
	l = k
	goto h
l:
	u = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[115]))))
	e = b&31 + u<<2
	goto b
m:
	if uint32(b) < 56320 {
		goto n
	}
	j = 0
o:
	v = int32(*(*uint16)(unsafe.Add(c, uint32(int32(uint32(b)>>4)&268435454+j)+uint32(_consts[115]))))
	e = b&31 + v<<2
	goto b
n:
	j = 640
	goto o
}
func Fn26734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, R, b, u, S, T, c, U, V, v, w, x, W, y, X, Y int32
	var z, o, Z, g, aa, A, B, ab, ac, C, d, ad, h, i, ae, D int32
	var e, af, f, j, ag, p, q, E, k, F, ah, l, ai, G, aj, H int32
	var ak, I, r, al, s, J, K, am, L, an, ao, N, ap, n, O, aq int32
	var ar, as, at, P int32
	var Q int64
	_, _, _ = ab, aq, as
	t = 0
	R = m.G0
	b = R - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = t
	u = Fn25467(m, b+172)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if T <= 0 {
		goto f
	}
	P = t
g:
	m.G0 = b + 176
	return P
a:
	return 0
f:
	c = b + 108
	U = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	if uint32(l1) <= 65535 {
		goto h
	}
	if 1114111 < uint32(l1) {
		goto i
	}
	V = int32(uint32(l1)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(V)
	v = l1&1023 | -9216
	w = 8
	x = 66
j:
	*(*uint16)(unsafe.Add(a, uint32(c+w))) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(x)
i:
	W = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 24307284
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	X = Fn25670(m, b+8, 5, b+172)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C != 0 {
		goto m
	}
n:
	l = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ai <= l {
		goto o
	}
	O = l
p:
	aq = Fn26647(m, b+44)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn26647(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	P = O & 1
	goto g
h:
	v = l1
	w = 6
	x = 34
	goto j
k:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = base.I32_extend16_s(z)
	if z&17 != 0 {
		g = y
		goto c
	}
	if o&2 != 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = Z
c:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o < 0 {
		goto r
	}
	A = o >> 5
s:
	B = 1
	ab = Fn25695(m, u, g, g+A<<(uint(B)%32), 0, B, b+8, b+172)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto l
q:
	g = b + 114
	goto c
r:
	A = aa
	goto s
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = (ad - C) >> 1
	if h < -1 {
		goto d
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if i&16 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = i & 2
	if D != 0 {
		goto t
	}
	e = ae
u:
	if h == -1 {
		goto v
	}
	if h < e {
		goto w
	}
	E = e
x:
	k = E
y:
	if k <= 1023 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	F = i | -32
A:
	ah = F & 65519
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ah)
d:
	goto n
t:
	e = 29
	goto u
v:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D != 0 {
		goto B
	}
	f = af
C:
	if e <= 0 {
		q = f
		goto e
	}
	j = f
D:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if ag == 0 {
		q = j
		goto e
	}
	p = j + 2
	if uint32(p) < uint32(f+e<<1) {
		j = p
		goto D
	}
	q = p
e:
	k = (q - f) >> 1
	goto y
B:
	f = d + 6
	goto C
w:
	E = h
	goto x
z:
	F = i&31 | k<<5
	goto A
o:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if G&1 != 0 {
		goto E
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if H&1 != 0 {
		n = l
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
	I = base.I32_extend16_s(G)
	if I < 0 {
		goto F
	}
	r = I >> 5
G:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = base.I32_extend16_s(H)
	if s < 0 {
		goto H
	}
	J = s >> 5
I:
	if r != J {
		n = l
		goto b
	}
	K = b + 44
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s&2 != 0 {
		goto J
	}
	L = am
K:
	an = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	if ao&2 != 0 {
		goto L
	}
	N = an
M:
	ap = Fn27942(m, N, L, r<<1)
	a = m.M
	n = base.B2i32(base.B2i32(ap == 0) != 0)
b:
	O = n ^ 1
	goto p
E:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	n = aj
	goto b
F:
	r = ak
	goto G
H:
	J = al
	goto I
J:
	L = b + 114
	goto K
L:
	N = b + 50
	goto M
}
func Fn26768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, aO, S, aP, aQ, aR, T, U, aS, l, aT, V, aU, W, aV, x int32
	var aW, X, b, y, z, c, A, aX, f, d, aY, aZ, Y, Z, B, aa int32
	var ab, C, ac, ad, ae, D, af, g, i, n, ag, ah, ai, E, aj, ak int32
	var F, o, al, G, p, q, H, am, an, ao, ap, e, a0, aq, ar, as int32
	var I, at, au, av, J, aw, K, ax, L, ay, az, h, j, r, aA, aB int32
	var aC, N, aD, aE, O, s, aF, P, t, u, Q, aG, aH, aI, aJ, aK int32
	var aL, v, a1, a2, aM, w, a3, aN, a4, k int32
	R = 0
	if l1 == R {
		k = l0
		goto d
	}
	if l0 == l1 {
		k = l0
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aO {
		k = l0
		goto d
	}
	if l0 == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if aQ == 19700503 {
		goto l
	}
	T = 1
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U != 0 {
		goto n
	}
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if W != 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto g
	}
	if x == l0+20 {
		goto g
	}
	Fn25407(m, x)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
g:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X
	b = l0
	y = T
r:
	base.MemoryCopy(m, b, l1, int32(112))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == z {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aX)
	f = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	if 63 <= A {
		goto s
	}
	e = f
t:
	if (c^e)&3 != 0 {
		goto u
	}
	if c&3 == 0 {
		h = c
		j = e
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aq)
	if aq == 0 {
		goto a
	}
	ar = 1
	as = e + ar
	I = c + ar
	if I&3 == 0 {
		goto v
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(at)
	if at == 0 {
		goto a
	}
	au = 2
	av = e + au
	J = c + au
	if J&3 == 0 {
		goto w
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aw)
	if aw == 0 {
		goto a
	}
	K = 3
	ax = e + K
	L = c + K
	if L&K == 0 {
		goto x
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(ay)
	if ay == 0 {
		goto a
	}
	az = 4
	h = c + az
	j = e + az
e:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = -2139062144
	if (16843008-r|r)&aA != aA {
		P = h
		t = r
		u = j
		goto h
	}
	aB = h
	aC = r
	N = j
y:
	*(*int32)(unsafe.Add(a, uint32(N))) = aC
	aD = 4
	aE = N + aD
	O = aB + aD
	s = *(*int32)(unsafe.Add(a, uint32(O)))
	aF = -2139062144
	if (16843008-s|s)&aF == aF {
		aB = O
		aC = s
		N = aE
		goto y
	}
	P = O
	t = s
	u = aE
h:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(t)
	if t&255 == 0 {
		goto a
	}
	Q = P + 1
	aG = u
z:
	aH = 1
	aI = aG + aH
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aJ)
	if aJ != 0 {
		Q = Q + aH
		aG = aI
		goto z
	}
a:
	if y != 0 {
		goto A
	}
	aK = 19641227
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	if y != 0 {
		goto C
	}
	aL = 19700503
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		k = b
		goto d
	}
	Fn26494(m, 25708868)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+64))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = a2 + 1
	aM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aM != 0 {
		goto E
	}
i:
	a4 = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn27779(m, a4)
	a = m.M
	k = b
d:
	return k
k:
	S = Fn25405(m, 112)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if S != 0 {
		b = S
		y = R
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return 0
b:
	return 0
l:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	T = base.B2i32(aR != 19641227)
	goto m
n:
	Fn26494(m, 25708868)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	l = U
F:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+64))
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = aT - 1
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if V != 0 {
		l = V
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn27779(m, aU)
	a = m.M
	goto o
p:
	Fn25407(m, W)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto q
s:
	d = Fn25405(m, A+1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	if d == 0 {
		goto G
	}
	if (f^d)&3 != 0 {
		goto H
	}
	if f&3 == 0 {
		g = f
		i = d
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Y)
	if Y == 0 {
		goto c
	}
	Z = d + 1
	B = b + 21
	if B&3 == 0 {
		goto I
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aa)
	if aa == 0 {
		goto c
	}
	ab = d + 2
	C = b + 22
	if C&3 == 0 {
		goto J
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ac)
	if ac == 0 {
		goto c
	}
	ad = 3
	ae = d + ad
	D = b + 23
	if D&ad == 0 {
		goto K
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(af)
	if af == 0 {
		goto c
	}
	g = b + 24
	i = d + 4
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = -2139062144
	if (16843008-n|n)&ag != ag {
		G = g
		p = n
		q = i
		goto j
	}
	ah = g
	ai = n
	E = i
L:
	*(*int32)(unsafe.Add(a, uint32(E))) = ai
	aj = 4
	ak = E + aj
	F = ah + aj
	o = *(*int32)(unsafe.Add(a, uint32(F)))
	al = -2139062144
	if (16843008-o|o)&al == al {
		ah = F
		ai = o
		E = ak
		goto L
	}
	G = F
	p = o
	q = ak
j:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(p)
	if p&255 == 0 {
		goto c
	}
	H = G + 1
	am = q
M:
	an = 1
	ao = am + an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	if ap != 0 {
		H = H + an
		am = ao
		goto M
	}
c:
	e = d
	goto t
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto a
H:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	G = f
	p = aZ
	q = d
	goto j
I:
	g = B
	i = Z
	goto f
J:
	g = C
	i = ab
	goto f
K:
	g = D
	i = ae
	goto f
u:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = c
	t = a0
	u = e
	goto h
v:
	h = I
	j = as
	goto e
w:
	h = J
	j = av
	goto e
x:
	h = L
	j = ax
	goto e
A:
	aK = 0
	goto B
C:
	aL = 0
	goto D
E:
	w = aM
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+64))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = a3 + 1
	aN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aN != 0 {
		w = aN
		goto N
	}
	goto i
	goto i
}
func Fn27176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, F, G, e, H, I, d, J, c, K, q, r, j, L, N, O int32
	var s, t, u, P, Q, v, k, R, S, T, w, x, y, U, V, z int32
	var W, X, Y, o, b, Z, aa, h, A, l, ab, ac, ad, ae, B, af int32
	var ag, i, ah, ai, aj, ak, al, p, am, an, C, D, ao, ap, E, f int32
	var g, aq, ar int32
	n = 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+707)))
	if F == 1 {
		goto i
	}
	aq = Fn27177(m, l0, l1, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return aq
i:
	G = m.G0
	e = G - 304
	m.G0 = e
j:
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	Fn14946(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	d = Fn13492(m, I, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	if c != 0 {
		goto k
	}
	b = base.B2i32(d <= 0)
b:
	if d < 0 {
		goto f
	}
	if b != 0 {
		goto f
	}
	f = d
	g = n
c:
	*(*int32)(unsafe.Add(a, _consts[18])) = g
	m.G0 = e + 304
	return f
l:
	switch b {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		f = 0
		g = n
		goto c
	default:
	case 5:
		goto o
	case 6:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn27161(m, l0, 8961149, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
q:
	E = -1
r:
	f = E
	g = 15
	goto c
a:
	return 0
k:
	if 0 < d {
		o = 0
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K != 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+124))
	switch q - 1 {
	case 0:
		o = q
		goto d
	case 1:
		goto e
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if r == 3 {
		goto t
	}
	v = r
u:
	if v == 2 {
		goto v
	}
w:
	V = *(*int32)(unsafe.Add(a, uint32(c)+52))
	z = V - 4
	if uint32(z) < 5 {
		goto x
	}
g:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if W&2 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if X != 0 {
		goto e
	}
	b = 6
	goto b
d:
	b = o
	goto b
s:
	b = 1
	goto b
x:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[118]))))
	o = Y
	goto d
e:
	b = 5
	goto b
t:
	j = *(*int32)(unsafe.Add(a, uint32(c)+40))
	L = Fn14235(m, j, 1)
	a = m.M
	if L != 0 {
		goto y
	}
	N = Fn14235(m, j, 2)
	a = m.M
	if N != 0 {
		goto z
	}
	O = Fn14235(m, j, 4)
	a = m.M
	if O != 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	v = Q
	goto u
y:
	b = 2
	goto b
z:
	b = 3
	goto b
A:
	s = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if s == 3 {
		goto B
	}
	t = 5
C:
	if s == 2 {
		goto D
	}
	u = t
E:
	b = u
	goto b
B:
	t = 8
	goto C
D:
	u = 7
	goto E
v:
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	R = Fn14235(m, k, 2)
	a = m.M
	if R != 0 {
		goto F
	}
	S = Fn14235(m, k, 1)
	a = m.M
	if S != 0 {
		goto G
	}
	T = Fn14235(m, k, 4)
	a = m.M
	if T != 0 {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U != 0 {
		goto g
	}
	goto w
F:
	b = 3
	goto b
G:
	b = 2
	goto b
H:
	w = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if w == 3 {
		goto I
	}
	x = 5
J:
	if w == 2 {
		goto K
	}
	y = x
L:
	b = y
	goto b
I:
	x = 8
	goto J
K:
	y = 7
	goto L
f:
	Z = Fn14949(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if b == 3 {
		goto j
	}
	goto l
p:
	Fn27161(m, l0, 8403674, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto q
n:
	p = Fn27198(m, Z)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = p
	Fn27161(m, l0, 8571525, e+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = -1
	D = 15
	if p == 25521744 {
		f = C
		g = D
		goto c
	}
	Fn27978(m, p)
	a = m.M
	f = C
	g = D
	goto c
o:
	if 0 <= d {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	if i == 0 {
		goto h
	}
	if base.B2i32(i != 64)&base.B2i32(i != 15) == 0 {
		goto M
	}
	ai = Fn27317(m, i, e+48, 256)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	Fn27161(m, l0, 8571539, e+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = d
	g = i
	goto c
m:
	if 0 <= d {
		goto N
	}
	h = l0 + 724
	A = 9315577
	l = Fn27955(m, A)
	a = m.M
	ab = Fn27190(m, h, l)
	a = m.M
	if ab != 0 {
		goto O
	}
P:
	f = d
	g = 15
	goto c
N:
	f = d
	g = n
	goto c
O:
	if l != 0 {
		goto Q
	}
R:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = ae + l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(af+B))) = uint8(ag)
	goto P
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	base.MemoryCopy(m, ac+ad, A, l)
	goto R
h:
	Fn27161(m, l0, 8906048, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = -1
	goto r
M:
	Fn27161(m, l0, 9215811, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = d
	g = i
	goto c
}
func Fn27490(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, c, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, r int32
	var ac, ad, s, ae, af, a2, t, a3, a4, a5, a6, u, a7, a8, a9, ba int32
	var d, v, e, ag, f, bb, w, ah, bc, g, ai, x, y, z, aj, A int32
	var ak, bd, al, be, am, B, C, an, bf, bg, ao, D, E, ap, bh, aq int32
	var F, G, ar, bi, bj, b4, bk, b5, l, bl, b6, bm, b7, bn, b8, bo int32
	var b9, bp, ca, bq, cb, cc, br, as, at, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, H, au, av, I, aw, ax, bE, J, bF, bG, bH int32
	var bI, K, bJ, bK, bL, bM, h, L, i, ay, j, bN, N, az, bO, k int32
	var aA, O, P, Q, aB, R, aC, bP, aD, bQ, aE, S, T, aF, bR, bS int32
	var aG, U, V, aH, bT, aI, W, X, aJ, bU, bV, bW, bX, Y, cd, aK int32
	var aL, aM, bY, aN, ce, aO, bZ, cf, p, n, cg, Z, ch, ci, cj, b0 int32
	var ck, q, o, cl, aa, cm, cn, co, b1 int32
	var cp, cq, cr, cs, ct, b2, ab, aP int64
	b3 = m.G0
	b = b3 - 112
	m.G0 = b
	if l1 != 0 {
		goto b
	}
c:
	m.G0 = b + 112
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	if 64 <= uint64(l1) {
		goto d
	}
	as = l0
	aP = l1
e:
	at = 0
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	bt = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bw = *(*int32)(unsafe.Add(a, uint32(b+96)))
	bx = *(*int32)(unsafe.Add(a, uint32(b+100)))
	by = *(*int32)(unsafe.Add(a, uint32(b+104)))
	bz = *(*int32)(unsafe.Add(a, uint32(b+108)))
	bA = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bB = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bC = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	H = 2036477234
	au = bD
	av = bA
	I = 1634760805
	aw = bs
	ax = bw
	bE = bx
	J = 1797285236
	bF = bt
	bG = bu
	bH = bv
	bI = by
	K = 857760878
	bJ = bC
	bK = bz
	bL = bB
	bM = at
f:
	h = 7
	L = base.I32_rotl(au+I, h) ^ bH
	i = 9
	ay = base.I32_rotl(L+I, i) ^ bI
	j = 13
	bN = base.I32_rotl(ay+L, j) ^ au
	N = bG ^ base.I32_rotl(av+J, h)
	az = base.I32_rotl(N+J, i) ^ bE
	bO = base.I32_rotl(az+N, j) ^ av
	k = 18
	aA = base.I32_rotl(bO+az, k) ^ J
	O = base.I32_rotl(H+ax, h) ^ bL
	P = bN ^ base.I32_rotl(aA+O, h)
	Q = base.I32_rotl(aw+K, h) ^ bK
	aB = base.I32_rotl(Q+K, i) ^ bJ
	R = base.I32_rotl(P+aA, i) ^ aB
	aC = base.I32_rotl(R+P, j) ^ O
	bP = base.I32_rotl(aC+R, k) ^ aA
	aD = base.I32_rotl(H+O, i) ^ bF
	bQ = base.I32_rotl(O+aD, j) ^ ax
	aE = base.I32_rotl(bQ+aD, k) ^ H
	S = base.I32_rotl(aE+Q, h) ^ bO
	T = base.I32_rotl(S+aE, i) ^ ay
	aF = base.I32_rotl(T+S, j) ^ Q
	bR = base.I32_rotl(aF+T, k) ^ aE
	bS = base.I32_rotl(Q+aB, j) ^ aw
	aG = base.I32_rotl(aB+bS, k) ^ K
	U = base.I32_rotl(aG+L, h) ^ bQ
	V = az ^ base.I32_rotl(U+aG, i)
	aH = base.I32_rotl(V+U, j) ^ L
	bT = base.I32_rotl(aH+V, k) ^ aG
	aI = base.I32_rotl(ay+bN, k) ^ I
	W = base.I32_rotl(aI+N, h) ^ bS
	X = base.I32_rotl(W+aI, i) ^ aD
	aJ = base.I32_rotl(X+W, j) ^ N
	bU = base.I32_rotl(aJ+X, k) ^ aI
	bV = bM + 2
	if uint32(bV) < 20 {
		H = bR
		au = P
		av = S
		I = bU
		aw = W
		ax = U
		bE = V
		J = bP
		bF = X
		bG = aJ
		bH = aH
		bI = T
		K = bT
		bJ = R
		bK = aF
		bL = aC
		bM = bV
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+92))) = bP + 1797285236
	*(*int32)(unsafe.Add(a, uint32(b+88))) = aC + bB
	*(*int32)(unsafe.Add(a, uint32(b+84))) = R + bC
	*(*int32)(unsafe.Add(a, uint32(b+80))) = P + bD
	*(*int32)(unsafe.Add(a, uint32(b+76))) = S + bA
	*(*int32)(unsafe.Add(a, uint32(b+72))) = bR + 2036477234
	*(*int32)(unsafe.Add(a, uint32(b+68))) = aF + bz
	*(*int32)(unsafe.Add(a, uint32(b+64))) = T + by
	*(*int32)(unsafe.Add(a, uint32(b+60))) = V + bx
	*(*int32)(unsafe.Add(a, uint32(b+56))) = U + bw
	*(*int32)(unsafe.Add(a, uint32(b+52))) = bT + 857760878
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH + bv
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aJ + bu
	*(*int32)(unsafe.Add(a, uint32(b+40))) = X + bt
	*(*int32)(unsafe.Add(a, uint32(b+36))) = W + bs
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bU + 1634760805
	bW = base.I32_wrap_i64(aP)
	bX = bW & 3
	if 4 <= uint64(aP) {
		goto g
	}
	aL = at
h:
	aM = as + aL
	bY = bX
	aN = b + 32 + aL
i:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(ce)
	aO = 1
	bZ = bY - aO
	if bZ != 0 {
		aM = aM + aO
		bY = bZ
		aN = aN + aO
		goto i
	}
a:
	cf = m.G0
	p = cf - 16
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b + 32
	n = 0
j:
	cg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(cg+n))) = uint8(Z)
	ch = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(ch+n+1))) = uint8(Z)
	ci = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(ci+n+2))) = uint8(Z)
	cj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(cj+n+3))) = uint8(Z)
	b0 = n + 4
	if 64 != b0 {
		n = b0
		goto j
	}
	ck = m.G0
	q = ck - 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	o = 0
k:
	cl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(cl+o))) = uint8(aa)
	cm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(cm+o+1))) = uint8(aa)
	cn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(cn+o+2))) = uint8(aa)
	co = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(co+o+3))) = uint8(aa)
	b1 = o + 4
	if 32 != b1 {
		o = b1
		goto k
	}
	goto c
d:
	c = l0
	b2 = l1
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+96)))
	aV = *(*int32)(unsafe.Add(a, uint32(b+100)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+104)))
	aX = *(*int32)(unsafe.Add(a, uint32(b+108)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	r = 2036477234
	ac = a1
	ad = aY
	s = 1634760805
	ae = aQ
	af = aU
	a2 = aV
	t = 1797285236
	a3 = aR
	a4 = aS
	a5 = aT
	a6 = aW
	u = 857760878
	a7 = a0
	a8 = aX
	a9 = aZ
	ba = 0
m:
	d = 7
	v = base.I32_rotl(ac+s, d) ^ a5
	e = 9
	ag = base.I32_rotl(v+s, e) ^ a6
	f = 13
	bb = base.I32_rotl(ag+v, f) ^ ac
	w = a4 ^ base.I32_rotl(ad+t, d)
	ah = base.I32_rotl(w+t, e) ^ a2
	bc = base.I32_rotl(ah+w, f) ^ ad
	g = 18
	ai = base.I32_rotl(bc+ah, g) ^ t
	x = base.I32_rotl(r+af, d) ^ a9
	y = bb ^ base.I32_rotl(ai+x, d)
	z = base.I32_rotl(ae+u, d) ^ a8
	aj = base.I32_rotl(z+u, e) ^ a7
	A = base.I32_rotl(y+ai, e) ^ aj
	ak = base.I32_rotl(A+y, f) ^ x
	bd = base.I32_rotl(ak+A, g) ^ ai
	al = base.I32_rotl(r+x, e) ^ a3
	be = base.I32_rotl(x+al, f) ^ af
	am = base.I32_rotl(be+al, g) ^ r
	B = base.I32_rotl(am+z, d) ^ bc
	C = base.I32_rotl(B+am, e) ^ ag
	an = base.I32_rotl(C+B, f) ^ z
	bf = base.I32_rotl(an+C, g) ^ am
	bg = base.I32_rotl(z+aj, f) ^ ae
	ao = base.I32_rotl(aj+bg, g) ^ u
	D = base.I32_rotl(ao+v, d) ^ be
	E = ah ^ base.I32_rotl(D+ao, e)
	ap = base.I32_rotl(E+D, f) ^ v
	bh = base.I32_rotl(ap+E, g) ^ ao
	aq = base.I32_rotl(ag+bb, g) ^ s
	F = base.I32_rotl(aq+w, d) ^ bg
	G = base.I32_rotl(F+aq, e) ^ al
	ar = base.I32_rotl(G+F, f) ^ w
	bi = base.I32_rotl(ar+G, g) ^ aq
	bj = ba + 2
	if uint32(bj) < 20 {
		r = bf
		ac = y
		ad = B
		s = bi
		ae = F
		af = D
		a2 = E
		t = bd
		a3 = G
		a4 = ar
		a5 = ap
		a6 = C
		u = bh
		a7 = A
		a8 = an
		a9 = ak
		ba = bj
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+60))) = bd + 1797285236
	*(*int32)(unsafe.Add(a, uint32(c+56))) = ak + aZ
	*(*int32)(unsafe.Add(a, uint32(c+52))) = A + a0
	*(*int32)(unsafe.Add(a, uint32(c+48))) = y + a1
	*(*int32)(unsafe.Add(a, uint32(c+44))) = B + aY
	*(*int32)(unsafe.Add(a, uint32(c+40))) = bf + 2036477234
	*(*int32)(unsafe.Add(a, uint32(c+36))) = an + aX
	*(*int32)(unsafe.Add(a, uint32(c+32))) = C + aW
	*(*int32)(unsafe.Add(a, uint32(c+28))) = E + aV
	*(*int32)(unsafe.Add(a, uint32(c+24))) = D + aU
	*(*int32)(unsafe.Add(a, uint32(c+20))) = bh + 857760878
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ap + aT
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ar + aS
	*(*int32)(unsafe.Add(a, uint32(c+8))) = G + aR
	*(*int32)(unsafe.Add(a, uint32(c+4))) = F + aQ
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1634760805
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	bk = b4 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bk)
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	l = 8
	bl = b5 + int32(uint32(bk)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(bl)
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+106)))
	bm = b6 + int32(uint32(bl)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(bm)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	bn = b7 + int32(uint32(bm)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(bn)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	bo = b8 + int32(uint32(bn)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(bo)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+109)))
	bp = b9 + int32(uint32(bo)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+109)) = uint8(bp)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+110)))
	bq = ca + int32(uint32(bp)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+110)) = uint8(bq)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	cc = cb + int32(uint32(bq)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(cc)
	br = c - -64
	ab = b2 + -64
	if 63 < uint64(ab) {
		c = br
		b2 = ab
		goto l
	}
	if ab == 0 {
		goto a
	}
	as = br
	aP = ab
	goto e
g:
	Y = at
n:
	cd = *(*int32)(unsafe.Add(a, uint32(b+32+Y)))
	*(*int32)(unsafe.Add(a, uint32(as+Y))) = cd
	aK = Y + 4
	if bW&60 != aK {
		Y = aK
		goto n
	}
	if bX == 0 {
		goto a
	}
	aL = aK
	goto h
}
func Fn27545(m *base.Module, l0 int32) {
	a := m.M
	var l, E, F, G, H, I, d, J, K, e, L, N, c, n, o, p int32
	var g, O, q, h, r, P, i, s, Q, t, u, j, R, S, T, v int32
	var k, U, w, V, f, W, X, b, x, Y, Z, y, aa, ab, z, ac int32
	var ad, A, B, ae, af, C, D, ag int64
	_ = E
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn27978(m, I)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e != 0 {
		goto i
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if c != 0 {
		goto k
	}
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if u != 0 {
		goto m
	}
n:
	af = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	if af != 0 {
		goto o
	}
p:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn27978(m, X)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if b != 0 {
		goto q
	}
r:
	z = l0 + 8
	ac = *(*int32)(unsafe.Add(a, uint32(z)+8))
	Fn27978(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	Fn27978(m, l0)
	a = m.M
	goto d
e:
	E = Fn27610(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn27633(m, G)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto f
	}
a:
	return
g:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn27978(m, J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27978(m, K)
	a = m.M
	Fn27978(m, d)
	a = m.M
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn27978(m, L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27978(m, N)
	a = m.M
	Fn27978(m, e)
	a = m.M
	goto j
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n != 0 {
		goto s
	}
t:
	Fn27978(m, c)
	a = m.M
	goto l
s:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto u
	}
	t = n
v:
	Fn27978(m, t)
	a = m.M
	goto t
u:
	p = o
	g = 0
w:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(O+g<<2)))
	if q != 0 {
		goto x
	}
	i = p
y:
	s = g + 1
	if uint32(s) < uint32(i) {
		p = i
		g = s
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = Q
	goto v
x:
	h = q
z:
	r = *(*int32)(unsafe.Add(a, uint32(h)+24))
	Fn27978(m, h)
	a = m.M
	if r != 0 {
		h = r
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	i = P
	goto y
m:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if ad != 0 {
		goto A
	}
	v = u
B:
	Fn27978(m, v)
	a = m.M
	goto n
A:
	j = 0
	A = 0
C:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn27546(m, R+j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = A + 1
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(B) < uint64(ae) {
		j = j + 16
		A = B
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = T
	goto B
o:
	k = 0
	C = 0
D:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = *(*int32)(unsafe.Add(a, uint32(U+k)))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+40)) = uint8(V)
	f = w + 12
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if W == 0 {
		goto E
	}
F:
	D = C + 1
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	if uint64(D) < uint64(ag) {
		k = k + 4
		C = D
		goto D
	}
	goto p
E:
	if f != 0 {
		goto G
	}
H:
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 8
	goto H
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y != 0 {
		goto K
	}
b:
	Fn27978(m, b)
	a = m.M
	goto r
I:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[x].(func(*base.Module, int32))(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto J
K:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.T0[y].(func(*base.Module, int32))(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn27660(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32, l10 int32) int32 {
	a := m.M
	var y, e, l, n, c, o, p, b, g, z, A, q, r, s, B, t int32
	var j, u, C, D, E, F, G, h, H, I, f int32
	var v, i, J, K, L, N, k, w, x, d, O, P, Q, R, S int64
	y = m.G0
	e = y - 32
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	if l2 < -1 {
		goto b
	}
	if l7 != 0 {
		goto c
	}
	if l8 == 0 {
		goto c
	}
b:
	l = 0
	if l10 != 0 {
		goto e
	}
f:
	f = l
a:
	m.G0 = e + 32
	return f
c:
	if l2 < 0 {
		goto d
	}
	if uint64(l2) <= uint64(l1^-1) {
		goto d
	}
	n = 0
	if l10 != 0 {
		goto g
	}
h:
	f = n
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l10)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l10))) = 18
	goto f
d:
	c = Fn27977(m, 176)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = l1
	if l2 == -1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l1 + l2
	p = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(p)
	b = c + 40
	v = -1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = l4
	g = c + 112
	if l5 != 0 {
		goto l
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
m:
	if l6 != 0 {
		goto n
	}
	q = 0
o:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l7
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(q)
	r = c + 144
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	N = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	s = 16
	*(*int32)(unsafe.Add(a, uint32(e+s))) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 21474836487
	*(*int64)(unsafe.Add(a, uint32(e))) = 60129542165
	B = m.G0
	t = B - s
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
	j = e
	k = int64(1) << (uint(base.I64_extend_i32_u(int32(19))) % 64)
p:
	u = j + 4
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	w = int64(*(*int32)(unsafe.Add(a, uint32(j))))
	if 0 <= w {
		j = u
		k = k | int64(1)<<(uint(w)%64)
		goto p
	}
	x = k | N&16639
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = x
	C = int32(uint32(base.I32_wrap_i64(x))>>6) & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+168)) = uint8(C)
	if l3 == 0 {
		goto q
	}
	d = *(*int64)(unsafe.Add(a, uint32(l3)))
	if d&2 != 0 {
		goto r
	}
s:
	if d&4 != 0 {
		goto t
	}
u:
	if d&8 != 0 {
		goto v
	}
w:
	if d&16 != 0 {
		goto x
	}
y:
	if d&32 != 0 {
		goto z
	}
A:
	if d&64 != 0 {
		goto B
	}
C:
	if d&128 != 0 {
		goto D
	}
E:
	if d&256 != 0 {
		goto F
	}
G:
	S = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S | d
q:
	h = Fn27641(m, l0, 18416, c, l10)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto H
	}
	if l9 != 0 {
		f = h
		goto a
	}
	if h == 0 {
		f = h
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = I + 1
	f = h
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l10)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l10))) = 18
	goto h
i:
	o = 0
	if l10 != 0 {
		goto I
	}
J:
	f = o
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l10)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l10))) = 14
	goto J
j:
	p = 0
	goto k
l:
	J = *(*int64)(unsafe.Add(a, uint32(l5)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(g))) = L
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = A
	q = 1
	goto o
r:
	O = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	goto s
t:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	goto u
v:
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	goto w
x:
	R = *(*int64)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	goto y
z:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	goto A
B:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+52)))
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(E)
	goto C
D:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+54)))
	*(*uint16)(unsafe.Add(a, uint32(b)+54)) = uint16(F)
	goto E
F:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	goto G
H:
	return 0
}
func Fn27727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, n, c, x, f, G, H, I, aI, d, y, J, aJ, o, aK, K int32
	var L, aL, i, z, g, N, O, aM, e, A, P, aN, p, aO, Q, R int32
	var aP, q, aQ, aR, S, b, T int32
	var h, j, U, r, V, W, B, X, Y, Z, s, aa, ab, ac, ad, ae int64
	var af, aS, aT, ag, aU, aV, ah, ai, C, aj, ak, al, am, an, k, l int64
	var ao, t, ap, aq, D, ar, as, at, u, au, av, aw, ax, ay, az, aW int64
	var aX, aA, aY, aZ, aB, aC, E, aD, aE, aF, aG, aH, v, w int64
	F = 0
	h = 0
	n = m.G0
	c = n + -64
	m.G0 = c
	if l2 == F {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch x + 2 {
	case 0:
		i = F
		k = h
		goto c
	case 1:
		goto i
	default:
	}
	f = 28
	if 999999999 < uint32(x) {
		b = f
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	if j < 0 {
		b = f
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	H = n + -32
	I = n + -4
	aI = m.G0
	d = aI - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	if j|int64(-9223372036854775807-1) == 0 {
		goto d
	}
	if uint64(j) < 2 {
		goto e
	}
	y = 16
	J = d + y
	aJ = m.G0
	o = aJ - y
	m.G0 = o
	aK = m.G0
	K = aK - y
	m.G0 = K
	U = 3087900671
	r = 3671234140
j:
	if 4294967295 < uint64(r) {
		goto k
	}
	B = r
l:
	X = -4 - B*-1266874889709551616
	Y = 4000000000
	Z = base.I64_div_u_s(X, Y)
	s = Z
	aa = X - Z*Y
m:
	if 4294967295 < uint64(s) {
		goto n
	}
	ad = s
o:
	ae = ad + B<<32
	*(*int64)(unsafe.Add(a, uint32(o))) = ae
	af = 9223372036
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = af
	L = 16
	m.G0 = K + L
	*(*int64)(unsafe.Add(a, uint32(J))) = ae
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = af
	m.G0 = o + L
	aS = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aT = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(aS == 0)&base.B2i32(uint64(aT) < uint64(j)) != 0 {
		goto d
	}
e:
	ag = 0
	Fn27987(m, d, 1000000000, ag, j, ag)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(H))) = aV
	m.G0 = d + 48
	aL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ah = 0
	ai = *(*int64)(unsafe.Add(a, uint32(c)+40))
	C = ah - ai&1
	if aL|base.B2i32(C^ai != ah) != 0 {
		b = f
		goto a
	}
	if C < 0 {
		b = f
		goto a
	}
	aj = 0
	ak = *(*int64)(unsafe.Add(a, uint32(c)+32))
	al = ak + base.I64_extend_i32_u(x)
	am = base.I64_extend_i32_u(base.B2i32(uint64(al) < uint64(ak))) + C
	an = aj - am&1
	if an^am != aj {
		b = f
		goto a
	}
	if an < 0 {
		b = f
		goto a
	}
	i = 1
	k = al
c:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	switch z + 2 {
	case 0:
		q = i
		v = k
		w = h
		goto b
	case 1:
		goto p
	default:
	}
	g = 28
	if 999999999 < uint32(z) {
		b = g
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if l < 0 {
		b = g
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	O = n + -36
	aM = m.G0
	e = aM - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	if l|int64(-9223372036854775807-1) == 0 {
		goto f
	}
	if uint64(l) < 2 {
		goto g
	}
	A = 16
	P = e + A
	aN = m.G0
	p = aN - A
	m.G0 = p
	aO = m.G0
	Q = aO - A
	m.G0 = Q
	ao = 3087900671
	t = 3671234140
q:
	if 4294967295 < uint64(t) {
		goto r
	}
	D = t
s:
	ar = -4 - D*-1266874889709551616
	as = 4000000000
	at = base.I64_div_u_s(ar, as)
	u = at
	au = ar - at*as
t:
	if 4294967295 < uint64(u) {
		goto u
	}
	ax = u
v:
	ay = ax + D<<32
	*(*int64)(unsafe.Add(a, uint32(p))) = ay
	az = 9223372036
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = az
	R = 16
	m.G0 = Q + R
	*(*int64)(unsafe.Add(a, uint32(P))) = ay
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = az
	m.G0 = p + R
	aW = *(*int64)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(aW == 0)&base.B2i32(uint64(aX) < uint64(l)) != 0 {
		goto f
	}
g:
	aA = 0
	Fn27987(m, e, 1000000000, aA, l, aA)
	a = m.M
	aY = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	m.G0 = e + 48
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aB = 0
	aC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	E = aB - aC&1
	if aP|base.B2i32(E^aC != aB) != 0 {
		b = g
		goto a
	}
	if E < 0 {
		b = g
		goto a
	}
	aD = 0
	aE = *(*int64)(unsafe.Add(a, uint32(c)))
	aF = aE + base.I64_extend_i32_u(z)
	aG = base.I64_extend_i32_u(base.B2i32(uint64(aF) < uint64(aE))) + E
	aH = aD - aG&1
	if aH^aG != aD {
		b = g
		goto a
	}
	if aH < 0 {
		b = g
		goto a
	}
	q = i | 4
	v = k
	w = aF
b:
	aQ = Fn27955(m, l1)
	a = m.M
	aR = m.Wasi_snapshot_preview1.Path_filestat_set_times(m, l0, int32(1), l1, aQ, v, w, q)
	a = m.M
	S = aR & 65535
	if S != 0 {
		b = S
		goto a
	}
	T = 0
w:
	m.G0 = c - -64
	return T
a:
	*(*int32)(unsafe.Add(a, _consts[18])) = b
	T = -1
	goto w
h:
	q = 10
	v = h
	w = h
	goto b
i:
	i = 2
	k = h
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	goto e
k:
	V = r - 1
	W = U + 4000000000
	if uint64(W) < 4294967296 {
		U = W
		r = V
		goto j
	}
	B = V
	goto l
n:
	ab = s - 1
	ac = aa + 4000000000
	if uint64(ac) < 4294967296 {
		s = ab
		aa = ac
		goto m
	}
	ad = ab
	goto o
p:
	q = i | 8
	v = k
	w = h
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	goto g
r:
	ap = t - 1
	aq = ao + 4000000000
	if uint64(aq) < 4294967296 {
		ao = aq
		t = ap
		goto q
	}
	D = ap
	goto s
u:
	av = u - 1
	aw = au + 4000000000
	if uint64(aw) < 4294967296 {
		u = av
		au = aw
		goto t
	}
	ax = av
	goto v
}
func Fn27889(m *base.Module) {
	a := m.M
	var aL, aM, R, f, aN, aO, aP, aQ, E, b, F, S, w, T, U, o int32
	var V, G, W, j, aR, p, X, aS, aT, aU, aV, Y, aW, aX, aY, x int32
	var Z, aZ, a0, aa, a1, a2, a3, ab, ac, a4, a5, ad, g, a6, a7, a8 int32
	var a9, H, c, I, ae, y, af, ag, q, ah, J, ai, k, ba, r, aj int32
	var bb, bc, bd, be, ak, bf, bg, bh, z, al, bi, bj, am, bk, bl, bm int32
	var an, ao, bn, bo, h, bp, bq, br, bs, K, d, L, ap, A, aq, ar int32
	var s, as, N, at, l, bt, t, au, bu, bv, bw, bx, av, by, bz, bA int32
	var B, aw, bB, bC, ax, bD, bE, bF, ay, az, bG, bH, i, bI, bJ, bK int32
	var bL, O, e, P, aA, C, aB, aC, u, aD, Q, aE, n, bM, v, aF int32
	var bN, bO, bP, bQ, aG, bR, bS, bT, D, aH, bU, bV, aI, bW, bX, bY int32
	var aJ, aK, bZ, b0, b1 int32
	var b2, b3, b4, b5 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aX, a2, bg, bl, bz, bE, bS, bX, b2, b3, b4, b5
	aL = m.G0
	m.G0 = aL - 32
	aM = m.G0
	if aM < 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, _consts[119]))
	if R != 0 {
		goto o
	}
p:
	g = *(*int32)(unsafe.Add(a, _consts[120]))
	if g == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if 0 <= a6 {
		goto q
	}
r:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bi != bj {
		goto s
	}
t:
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if an == ao {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+36))
	b3 = m.T0[bn].(func(*base.Module, int32, int64, int32) int64)(m, g, base.I64_extend_i32_s(an-ao), 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
j:
	h = *(*int32)(unsafe.Add(a, _consts[121]))
	if h == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if 0 <= bp {
		goto u
	}
v:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bB != bC {
		goto w
	}
x:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ay == az {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)+36))
	b4 = m.T0[bG].(func(*base.Module, int32, int64, int32) int64)(m, h, base.I64_extend_i32_s(ay-az), 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
k:
	i = *(*int32)(unsafe.Add(a, _consts[122]))
	if i == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if 0 <= bI {
		goto y
	}
z:
	bU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bU != bV {
		goto A
	}
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aJ == aK {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	b5 = m.T0[bZ].(func(*base.Module, int32, int64, int32) int64)(m, i, base.I64_extend_i32_s(aJ-aK), 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
l:
	b1 = m.G0
	m.G0 = b1 + 32
	return
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f = R
B:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if 0 <= aN {
		goto C
	}
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aZ != a0 {
		goto E
	}
F:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ab != ac {
		goto G
	}
H:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if ad != 0 {
		f = ad
		goto B
	}
	goto p
C:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+68))
	aP = 25709512
	aQ = *(*int32)(unsafe.Add(a, _consts[123]))
	if aQ != aP {
		goto I
	}
J:
	E = *(*int32)(unsafe.Add(a, _consts[124]))
	if aO&-1073741825 == E {
		goto f
	}
	b = f + 68
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != 0 {
		goto K
	}
	S = E
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if F == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	T = E | 1073741824
	if w != 0 {
		goto M
	}
	U = T
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if w == 0 {
		goto f
	}
	o = w
O:
	if o&1073741824 == 0 {
		goto P
	}
	j = o
Q:
	aR = m.G0
	p = aR - 16
	m.G0 = p
	X = -100
R:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if aS != j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if aT != j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if aU != j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if aV != j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	Y = X + 4
	if Y != 0 {
		X = Y
		goto R
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if aW != j {
		goto b
	}
S:
	aX = Fn27966(m, b, j, 0)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if aY == j {
		goto S
	}
b:
	m.G0 = p + 16
T:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 0 {
		goto U
	}
	Z = T
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if x != 0 {
		o = x
		goto O
	}
f:
	goto D
I:
	Fn27768(m)
	a = m.M
	goto J
K:
	S = F
	goto L
M:
	U = w
	goto N
P:
	V = o | 1073741824
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == G {
		goto W
	}
	W = G
X:
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if o != G {
		goto T
	}
	j = V
	goto Q
W:
	W = V
	goto X
U:
	Z = x
	goto V
E:
	aa = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, f, aa, aa)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		goto F
	}
a:
	return
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	b2 = m.T0[a4].(func(*base.Module, int32, int64, int32) int64)(m, f, base.I64_extend_i32_s(ab-ac), 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto H
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	a8 = 25709512
	a9 = *(*int32)(unsafe.Add(a, _consts[123]))
	if a9 != a8 {
		goto Y
	}
Z:
	H = *(*int32)(unsafe.Add(a, _consts[124]))
	if a7&-1073741825 == H {
		goto g
	}
	c = g + 68
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 0 {
		goto aa
	}
	ae = H
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if I == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	af = H | 1073741824
	if y != 0 {
		goto ac
	}
	ag = af
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if y == 0 {
		goto g
	}
	q = y
ae:
	if q&1073741824 == 0 {
		goto af
	}
	k = q
ag:
	ba = m.G0
	r = ba - 16
	m.G0 = r
	aj = -100
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb != k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc != k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd != k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be != k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	ak = aj + 4
	if ak != 0 {
		aj = ak
		goto ah
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf != k {
		goto c
	}
ai:
	bg = Fn27966(m, c, k, 0)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh == k {
		goto ai
	}
c:
	m.G0 = r + 16
aj:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != 0 {
		goto ak
	}
	al = af
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if z != 0 {
		q = z
		goto ae
	}
g:
	goto r
Y:
	Fn27768(m)
	a = m.M
	goto Z
aa:
	ae = I
	goto ab
ac:
	ag = y
	goto ad
af:
	ah = q | 1073741824
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == J {
		goto am
	}
	ai = J
an:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if q != J {
		goto aj
	}
	k = ah
	goto ag
am:
	ai = ah
	goto an
ak:
	al = z
	goto al
s:
	am = 0
	bk = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, g, am, am)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto t
u:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+68))
	br = 25709512
	bs = *(*int32)(unsafe.Add(a, _consts[123]))
	if bs != br {
		goto ao
	}
ap:
	K = *(*int32)(unsafe.Add(a, _consts[124]))
	if bq&-1073741825 == K {
		goto h
	}
	d = h + 68
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L != 0 {
		goto aq
	}
	ap = K
ar:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if L == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = K | 1073741824
	if A != 0 {
		goto as
	}
	ar = aq
at:
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if A == 0 {
		goto h
	}
	s = A
au:
	if s&1073741824 == 0 {
		goto av
	}
	l = s
aw:
	bt = m.G0
	t = bt - 16
	m.G0 = t
	au = -100
ax:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu != l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if bv != l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw != l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx != l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	av = au + 4
	if av != 0 {
		au = av
		goto ax
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by != l {
		goto d
	}
ay:
	bz = Fn27966(m, d, l, 0)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if bA == l {
		goto ay
	}
d:
	m.G0 = t + 16
az:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B != 0 {
		goto aA
	}
	aw = aq
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if B != 0 {
		s = B
		goto au
	}
h:
	goto v
ao:
	Fn27768(m)
	a = m.M
	goto ap
aq:
	ap = L
	goto ar
as:
	ar = A
	goto at
av:
	as = s | 1073741824
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == N {
		goto aC
	}
	at = N
aD:
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if s != N {
		goto az
	}
	l = as
	goto aw
aC:
	at = as
	goto aD
aA:
	aw = B
	goto aB
w:
	ax = 0
	bD = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bE = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, h, ax, ax)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto x
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+68))
	bK = 25709512
	bL = *(*int32)(unsafe.Add(a, _consts[123]))
	if bL != bK {
		goto aE
	}
aF:
	O = *(*int32)(unsafe.Add(a, _consts[124]))
	if bJ&-1073741825 == O {
		goto i
	}
	e = i + 68
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if P != 0 {
		goto aG
	}
	aA = O
aH:
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if P == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = O | 1073741824
	if C != 0 {
		goto aI
	}
	aC = aB
aJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if C == 0 {
		goto i
	}
	u = C
aK:
	if u&1073741824 == 0 {
		goto aL
	}
	n = u
aM:
	bM = m.G0
	v = bM - 16
	m.G0 = v
	aF = -100
aN:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if bN != n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bO != n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if bP != n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bQ != n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	aG = aF + 4
	if aG != 0 {
		aF = aG
		goto aN
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if bR != n {
		goto e
	}
aO:
	bS = Fn27966(m, e, n, 0)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if bT == n {
		goto aO
	}
e:
	m.G0 = v + 16
aP:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D != 0 {
		goto aQ
	}
	aH = aB
aR:
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if D != 0 {
		u = D
		goto aK
	}
i:
	goto z
aE:
	Fn27768(m)
	a = m.M
	goto aF
aG:
	aA = P
	goto aH
aI:
	aC = C
	goto aJ
aL:
	aD = u | 1073741824
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == Q {
		goto aS
	}
	aE = Q
aT:
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if u != Q {
		goto aP
	}
	n = aD
	goto aM
aS:
	aE = aD
	goto aT
aQ:
	aH = D
	goto aR
A:
	aI = 0
	bW = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, i, aI, aI)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto m
	goto m
}
