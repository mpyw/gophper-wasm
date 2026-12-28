//go:build !arm64 && !amd64

package p188

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p187"
	"unsafe"
)

func Fn91(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, i, j, k, l, n int32
	_, _ = i, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = Fn11536(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = Fn11278(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = Fn11292(m, c, 8808426, 13, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn203(m, l0-24, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn11292(m, c, 8816709, 8, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn95(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, f, e, g, h, i, j int32
	c = l0 - 4
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	Fn324(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11595(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	e = f - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	if d&128 != 0 {
		goto e
	}
	Fn9438(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto d
e:
	Fn27978(m, b)
	a = m.M
	goto b
a:
	return
}
func Fn301(m *base.Module, l0 int32) {
	a := m.M
	var b, R, k, c, d, l, n, o, p, S, ay, T, az, U, q, V int32
	var W, X, Y, Z, r, s, t, e, f, u, v, w, x, aa, aA, ab int32
	var aB, ac, y, ad, ae, af, ag, ah, z, A, B, g, h, C, D, E int32
	var F, ai, aC, aj, aD, ak, G, al, am, an, ao, ap, H, I, J, i int32
	var j, K, L, N, O, aq, aE, ar, aF, as, P, at, au, av, aw, ax int32
	var Q, aG int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(R-9) < 5 {
		goto a
	}
	if R == 32 {
		goto a
	}
	k = 8884813
	c = Fn27955(m, b)
	a = m.M
	d = Fn27955(m, k)
	a = m.M
	if b == k {
		goto k
	}
	if uint32(c) < uint32(d) {
		goto l
	}
	l = d
m:
	if 2 < uint32(l) {
		goto n
	}
	n = l
o:
	if n == 0 {
		goto c
	}
	o = b
	p = k
	S = n
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[0]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[0]))))
	if T == U {
		goto q
	}
	r = T - U
d:
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 8878273
	e = Fn27955(m, s)
	a = m.M
	f = Fn27955(m, t)
	a = m.M
	if s == t {
		goto r
	}
	if uint32(e) < uint32(f) {
		goto s
	}
	u = f
t:
	if 2 < uint32(u) {
		goto u
	}
	v = u
v:
	if v == 0 {
		goto e
	}
	w = s
	x = t
	aa = v
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[0]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[0]))))
	if ab == ac {
		goto x
	}
	z = ab - ac
f:
	if z == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = 8446225
	g = Fn27955(m, A)
	a = m.M
	h = Fn27955(m, B)
	a = m.M
	if A == B {
		goto y
	}
	if uint32(g) < uint32(h) {
		goto z
	}
	C = h
A:
	if 2 < uint32(C) {
		goto B
	}
	D = C
C:
	if D == 0 {
		goto g
	}
	E = A
	F = B
	ai = D
D:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[0]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[0]))))
	if aj == ak {
		goto E
	}
	H = aj - ak
h:
	if H == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = 8738749
	i = Fn27955(m, I)
	a = m.M
	j = Fn27955(m, J)
	a = m.M
	if I == J {
		goto F
	}
	if uint32(i) < uint32(j) {
		goto G
	}
	K = j
H:
	if 2 < uint32(K) {
		goto I
	}
	L = K
J:
	if L == 0 {
		goto i
	}
	N = I
	O = J
	aq = L
K:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[0]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[0]))))
	if ar == as {
		goto L
	}
	Q = ar - as
j:
	if Q != 0 {
		goto a
	}
b:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 2
a:
	return
k:
	r = 0
	goto d
c:
	W = 2
	if uint32(W) < uint32(c) {
		goto M
	}
	X = c
N:
	Y = 2
	if uint32(Y) < uint32(d) {
		goto O
	}
	Z = d
P:
	r = X - Z
	goto d
l:
	l = c
	goto m
n:
	n = 2
	goto o
q:
	q = 1
	V = S - q
	if V != 0 {
		o = o + q
		p = p + q
		S = V
		goto p
	}
	goto c
M:
	X = W
	goto N
O:
	Z = Y
	goto P
r:
	z = 0
	goto f
e:
	ae = 2
	if uint32(ae) < uint32(e) {
		goto Q
	}
	af = e
R:
	ag = 2
	if uint32(ag) < uint32(f) {
		goto S
	}
	ah = f
T:
	z = af - ah
	goto f
s:
	u = e
	goto t
u:
	v = 2
	goto v
x:
	y = 1
	ad = aa - y
	if ad != 0 {
		w = w + y
		x = x + y
		aa = ad
		goto w
	}
	goto e
Q:
	af = ae
	goto R
S:
	ah = ag
	goto T
y:
	H = 0
	goto h
g:
	am = 2
	if uint32(am) < uint32(g) {
		goto U
	}
	an = g
V:
	ao = 2
	if uint32(ao) < uint32(h) {
		goto W
	}
	ap = h
X:
	H = an - ap
	goto h
z:
	C = g
	goto A
B:
	D = 2
	goto C
E:
	G = 1
	al = ai - G
	if al != 0 {
		E = E + G
		F = F + G
		ai = al
		goto D
	}
	goto g
U:
	an = am
	goto V
W:
	ap = ao
	goto X
F:
	Q = 0
	goto j
i:
	au = 2
	if uint32(au) < uint32(i) {
		goto Y
	}
	av = i
Z:
	aw = 2
	if uint32(aw) < uint32(j) {
		goto aa
	}
	ax = j
ab:
	Q = av - ax
	goto j
G:
	K = i
	goto H
I:
	L = 2
	goto J
L:
	P = 1
	at = aq - P
	if at != 0 {
		N = N + P
		O = O + P
		aq = at
		goto K
	}
	goto i
Y:
	av = au
	goto Z
aa:
	ax = aw
	goto ab
}
func Fn307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, d, u, e, f, g, h, i, j, k, q, v, r, w, s int32
	var l, t, b, n, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != 0 {
		goto c
	}
d:
	return 0
c:
	c = 0
	d = p - 1
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = int32(uint32(c+d) >> 1)
	f = *(*int32)(unsafe.Add(a, uint32(u+e<<3)))
	g = Fn27955(m, l0)
	a = m.M
	h = Fn27955(m, f)
	a = m.M
	if l0 == f {
		goto f
	}
	if uint32(g) < uint32(h) {
		goto g
	}
	i = h
h:
	if i == 0 {
		goto a
	}
	j = l0
	k = f
	q = i
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[0]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[0]))))
	if r == s {
		goto j
	}
	b = r - s
b:
	if b < 0 {
		goto k
	}
	if b == 0 {
		goto l
	}
	n = e + 1
	o = d
m:
	if n <= o {
		c = n
		d = o
		goto e
	}
	goto d
f:
	b = 0
	goto b
a:
	b = g - h
	goto b
g:
	i = g
	goto h
j:
	l = 1
	t = q - l
	if t != 0 {
		j = j + l
		k = k + l
		q = t
		goto i
	}
	goto a
k:
	n = c
	o = e - 1
	goto m
l:
	return 1
}
func Fn337(m *base.Module, l0 int32) int64 {
	d := m.M
	var h, b, e, i, j, a, f, g, c, k, l int64
	h = *(*int64)(unsafe.Add(d, uint32(l0)+16))
	b = *(*int64)(unsafe.Add(d, uint32(l0)+8))
	if 2 < b {
		e = -3
	} else {
		e = 9
	}
	i = base.I64_div_s((e+b)*153+2, int64(5))
	j = *(*int64)(unsafe.Add(d, uint32(l0)))
	a = j - base.I64_extend_i32_u(base.B2i32(b < 3))
	if a < 0 {
		f = a - 399
	} else {
		f = a
	}
	g = base.I64_div_s(f, int64(400))
	c = g*-400 + a
	k = base.I64_div_s(c, int64(4))
	l = base.I64_div_s(c, int64(-100))
	return h + i + g*146097 + k + c*365 + l - 719469
}
func Fn443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, c, f, k, d, l, g, n, o, p, q, e, h, r int32
	var s, t, u int32
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l1 == 1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8922(m, 0, 2, l2, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
c:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k != 1 {
		goto e
	}
	h = f
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9534(m, j, h, l0, l2, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l == 1 {
		e = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if n&252 != 204 {
		e = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<2)))
	e = q
b:
	h = e
	goto f
a:
	return
}
func Fn514(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, h, e, i, j, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	if e == 23439644 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn541(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn544(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
c:
	Fn15598(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		goto d
	}
a:
	return
e:
	Fn14628(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
g:
	Fn14628(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto h
}
func Fn553(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, i, j, e, k, f, l, n, g, o, c int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	e = Fn14556(m, i, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e == 0 {
		c = d
		goto b
	}
	f = 0
	l = Fn16139(m, 9545, 9042780, l0, b+12, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto c
	}
	Fn14552(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 16
	return c
a:
	return 0
c:
	c = g
	goto b
}
func Fn720(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, d, k, c, e, l, n, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b-12)))
	if i != 0 {
		goto c
	}
d:
	d = 0
	Fn11869(m, d, 8915167, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
b:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(b-16)))
	if c == 0 {
		goto f
	}
	if c != 0 {
		goto g
	}
	f = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b-8))))
	if j != 0 {
		goto e
	}
	goto d
f:
	e = 0
	Fn11869(m, e, 8915007, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
g:
	n = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	f = n
	goto h
}
func Fn725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, d, k, c, e, l, n, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b-12)))
	if i != 0 {
		goto c
	}
d:
	d = 0
	Fn11869(m, d, 8915167, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
b:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(b-16)))
	if c == 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	f = int32(uint32(n)>>6) & 1
h:
	if f != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b-8))))
	if j != 0 {
		goto e
	}
	goto d
f:
	e = 0
	Fn11869(m, e, 8915007, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
g:
	f = 1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn726(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, d, k, c, e, l, n, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b-12)))
	if i != 0 {
		goto c
	}
d:
	d = 0
	Fn11869(m, d, 8915167, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
b:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(b-16)))
	if c == 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+151)))
	f = base.B2i32(n == 2)
h:
	if f != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b-8))))
	if j != 0 {
		goto e
	}
	goto d
f:
	e = 0
	Fn11869(m, e, 8915007, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
g:
	f = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn727(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, d, k, c, e, l, n, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b-12)))
	if i != 0 {
		goto c
	}
d:
	d = 0
	Fn11869(m, d, 8915167, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
b:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(b-16)))
	if c == 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	f = int32(uint32(n)>>2) & 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b-8))))
	if j != 0 {
		goto e
	}
	goto d
f:
	e = 0
	Fn11869(m, e, 8915007, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
g:
	f = 0
	goto h
}
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, c, h, i, j, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(e) <= uint32(d+l2) {
		f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		g = f | 8
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(g)
		c = e - d
	} else {
		c = l2
	}
	if c == 0 {
		return 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = Fn20069(m, h, l1, c, i, 14042)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if j != 0 {
		return -1
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + c
	return c
}
func Fn895(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, g, p, c, d, h, i, j, k, l, n, e, q, o, f int32
	a = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g != 0 {
		goto b
	}
	e = a
c:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if q != 0 {
		goto d
	}
	o = e
e:
	f = o
a:
	return f
b:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	c = a
	d = p
	h = g
f:
	if 214748364 < c {
		f = a
		goto a
	}
	i = c * 10
	j = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if j^2147483647 < i {
		f = a
		goto a
	}
	k = 1
	l = i + j
	n = h - k
	if n != 0 {
		c = l
		d = d + k
		h = n
		goto f
	}
	e = l
	goto c
d:
	o = 0 - e
	goto e
}
func Fn907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, n, f, g, h, o, c, d, i, j, k, b int32
	e = 1
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	if l0 == l {
		b = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l1) < uint32(f) {
		goto b
	}
	g = f
c:
	h = n + g
	if h == 0 {
		b = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = o
	d = h - 1
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = base.B2i32(i == 0)
	if i != 0 {
		b = j
		goto a
	}
	k = 1
	if d != 0 {
		c = c + k
		d = d - k
		goto d
	}
	b = j
a:
	return b
b:
	g = l1
	goto c
}
func Fn934(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, g, d, h, i, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto b
	}
c:
	return
b:
	Fn12123(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if f == 1 {
		goto d
	}
	Fn9438(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if h == 1 {
		goto f
	}
	Fn9438(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if j == 1 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	return
d:
	Fn27978(m, c)
	a = m.M
	goto e
f:
	Fn27978(m, d)
	a = m.M
	goto g
h:
	Fn27978(m, b)
	a = m.M
	return
}
func Fn943(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, a, p, q, r, f, e, g, c, h, s, i, j, k, l, n int32
	var t, d int32
	o = m.G0
	a = o - 32
	m.G0 = a
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 24
	q = Fn9560(m, p, 8710550, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q != -1 {
		goto d
	}
e:
	m.G0 = a + 32
	return
c:
	return
d:
	f = *(*int32)(unsafe.Add(b, uint32(a)+28))
	e = *(*int32)(unsafe.Add(b, uint32(a)+24))
	g = *(*int32)(unsafe.Add(b, uint32(a)+20))
	c = 0
	if f == c {
		d = c
		goto a
	}
	if uint32(f-2147478848) < 2147483734 {
		d = c
		goto a
	}
	if uint32(e-13) < 4294967284 {
		d = c
		goto a
	}
	if uint32(g-32) < 4294967265 {
		d = c
		goto a
	}
	if f != -4714 {
		goto b
	}
	if uint32(e) < 11 {
		d = c
		goto a
	}
	if e != 11 {
		goto b
	}
	if uint32(g) < 25 {
		d = c
		goto a
	}
b:
	if f < 0 {
		goto f
	}
	h = 4800
g:
	s = base.B2i32(uint32(e) < 3)
	i = h + f - s
	j = 100
	k = base.I32_div_u_s(i, j)
	l = 2
	if uint32(e) < 3 {
		goto h
	}
	n = 65533
i:
	t = base.I32_div_u_s(((n+e)*153+2)&65535, int32(5))
	d = g + int32(uint32((i-k*j)*1461)>>(uint(l)%32)) + int32(uint32(k*146097)>>(uint(l)%32)) + t - 32045
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	goto e
f:
	h = 4801
	goto g
h:
	n = 9
	goto i
}
func Fn945(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, k, l, n, e, f, g, c, h, o, i, p, d int32
	j = m.G0
	a = j - 32
	m.G0 = a
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 24
	l = Fn9560(m, k, 8710550, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l != -1 {
		goto d
	}
e:
	m.G0 = a + 32
	return
c:
	return
d:
	e = *(*int32)(unsafe.Add(b, uint32(a)+28))
	f = *(*int32)(unsafe.Add(b, uint32(a)+24))
	g = *(*int32)(unsafe.Add(b, uint32(a)+20))
	c = 0
	if e == c {
		d = c
		goto a
	}
	if uint32(e-2147478848) < 2147483735 {
		d = c
		goto a
	}
	if uint32(f-13) < 4294967284 {
		d = c
		goto a
	}
	if uint32(g-32) < 4294967265 {
		d = c
		goto a
	}
	if e != -4713 {
		goto b
	}
	if f != 1 {
		goto b
	}
	if g == 1 {
		d = c
		goto a
	}
b:
	if e < 0 {
		goto f
	}
	h = 4800
g:
	o = base.B2i32(uint32(f) < 3)
	if uint32(f) < 3 {
		goto h
	}
	i = 65533
i:
	p = base.I32_div_u_s(((i+f)*153+2)&65535, int32(5))
	d = g + int32(uint32((h+e-o)*1461)>>2) + p - 32083
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	goto e
f:
	h = 4801
	goto g
h:
	i = 9
	goto i
}
func Fn948(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i, j int32
	c = m.G0
	a = c - 32
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 24
	e = Fn9560(m, d, 8710550, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	if e != -1 {
		g = *(*int32)(unsafe.Add(b, uint32(a)+28))
		h = *(*int32)(unsafe.Add(b, uint32(a)+24))
		i = *(*int32)(unsafe.Add(b, uint32(a)+20))
		j = Fn959(m, g, h, i)
		b = m.M
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = j
	} else {
	}
	m.G0 = a + 32
	return
}
func Fn950(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, e, f, g, d, c int32
	h = m.G0
	a = h - 32
	m.G0 = a
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 24
	j = Fn9560(m, i, 8710550, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	if j != -1 {
		e = *(*int32)(unsafe.Add(b, uint32(a)+28))
		f = *(*int32)(unsafe.Add(b, uint32(a)+24))
		g = *(*int32)(unsafe.Add(b, uint32(a)+20))
		d = 0
		if uint32(e-15) < 4294967282 {
			c = d
		} else {
			if uint32(f-14) < 4294967283 {
				c = d
			} else {
				if uint32(g-31) < 4294967266 {
					c = d
				} else {
					c = f*30 + int32(uint32(e*1461)>>2) + g + 2375444
				}
			}
		}
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = c
	} else {
	}
	m.G0 = a + 32
	return
}
func Fn1052(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, d, S, l, T, p, h, n, U, q, V, W, r, i, s int32
	var X, f, g, t, Y, o, u, v, Z, w, aa, x, y, z, j, A int32
	var k, B, C, D, E, F, G, b, c, H, I, J, K, L, N, O int32
	var P int32
	var e, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9485(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+104)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	l = d + 56
	Fn11593(m, l, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == p {
		goto a
	}
	n = d + 88
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if U&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	W = *(*int32)(unsafe.Add(a, uint32(V+q)))
	r = W
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	s = i + h<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X != 1 {
		goto e
	}
	z = h & 3
	if z != 0 {
		goto f
	}
	F = n
	G = i
g:
	if uint32((h-1)&268435455) < 3 {
		goto a
	}
	b = F
	c = G
h:
	ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	H = 24
	af = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = af
	I = 16
	ag = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ag
	J = 40
	ah = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ah
	K = 32
	ai = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ai
	L = 48
	aj = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = aj
	N = 56
	ak = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = ak
	O = -64
	P = c - O
	if P != s {
		b = b - O
		c = P
		goto h
	}
a:
	return l
b:
	return 0
c:
	r = l0 + 32
	goto d
e:
	f = n
	g = i
i:
	t = 4
	Y = *(*int32)(unsafe.Add(a, uint32(g+t)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(g+u)))
	*(*int32)(unsafe.Add(a, uint32(f+u))) = v
	*(*int32)(unsafe.Add(a, uint32(f+t))) = Y
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if v&65280 != 0 {
		goto j
	}
k:
	w = 12
	aa = *(*int32)(unsafe.Add(a, uint32(g+w)))
	*(*int32)(unsafe.Add(a, uint32(f+w))) = aa
	x = 16
	y = g + x
	if y != s {
		f = f + x
		g = y
		goto i
	}
	goto a
j:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	goto k
f:
	j = n
	A = z
	k = i
l:
	ab = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ac
	B = 16
	C = j + B
	D = k + B
	E = A - 1
	if E != 0 {
		j = C
		A = E
		k = D
		goto l
	}
	F = C
	G = D
	goto g
}
func Fn1083(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, c, d, j, k, l, e, n, o, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if d == 0 {
		goto c
	}
	e = 2
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if o == e {
		goto d
	}
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
a:
	m.G0 = b + 16
	return
b:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
f:
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn11869(m, 0, 9034556, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	goto a
d:
	f = 3
	goto e
}
func Fn1126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, c, d, j, b, k, l, e, n, f, o, p, q, r, g int32
	var s int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	b = j
a:
	if b == 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l == 1 {
		goto f
	}
	e = l1
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f != 0 {
		goto h
	}
b:
	q = Fn12622(m, n+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	g = 0
i:
	s = m.G0
	m.G0 = s + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1201(m, 11, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		g = -1
		goto i
	}
c:
	return 0
f:
	e = 25641172
	goto g
h:
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[o].(func(*base.Module, int32))(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn1330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, d, k, e, l, n, g, o, h, i, j, p int32
	_ = l
	b = Fn27955(m, l1)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto a
	}
	e = b
b:
	l = Fn11736(m, l0, e, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = e
	i = g
	j = o
d:
	if b != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = f + b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(k) {
		h = d
		i = c
		j = f
		goto d
	}
	e = d
	goto b
c:
	return 0
e:
	base.MemoryCopy(m, i+j+16, l1, b)
	goto f
}
func Fn1353(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, k, q, d, g, e, l, h, i, j, n, r, o, f, p, s int32
	var b int32
	c = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k == c {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if q != 13 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	if g == e {
		goto c
	}
	if g&1 != 0 {
		goto d
	}
	l = g
e:
	if l != 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == e {
		goto f
	}
	if h == 0 {
		goto g
	}
	if e == 0 {
		goto h
	}
	i = h
	j = e
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if n != r {
		goto j
	}
	o = 1
	if n != 0 {
		i = i + o
		j = j + o
		goto i
	}
	f = 1
b:
	if f == 0 {
		b = c
		goto a
	}
	p = 1
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s != 0 {
		b = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	b = p
a:
	return b
c:
	return 1
d:
	l = 0
	goto e
f:
	f = 1
	goto b
g:
	f = 0
	goto b
h:
	f = 0
	goto b
j:
	f = 0
	goto b
}
func Fn1354(m *base.Module, l0 int32) {
	a := m.M
	var i, c, l, d, n, e, o, f, g, h, j, p, k, b, q, r int32
	var s, t int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = Fn12479(m, c, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if e == f {
		goto e
	}
	if e == 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	g = e
	h = f
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if j != p {
		goto i
	}
	k = 1
	if j != 0 {
		g = g + k
		h = h + k
		goto h
	}
	b = 1
a:
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	return
b:
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn12481(m, s, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
d:
	return
e:
	b = 1
	goto a
f:
	b = 0
	goto a
g:
	b = 0
	goto a
i:
	b = 0
	goto a
}
func Fn1367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, j, b, k, l, e, f, i, n, g, o, c, p, q int32
	d = 0
	if l0 == d {
		b = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	b = j
a:
	if b == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l == 18 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = o
f:
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p == 1 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return 0
d:
	Fn1201(m, 11, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return -1
	}
h:
	return 0
g:
	Fn1506(m, c, l1, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	return 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if e == 0 {
		goto b
	}
	f = 0
	if e == f {
		g = f
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		g = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	g = n
c:
	c = g
	goto f
}
func Fn1425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, c, d, h, i, j, k, l int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = Fn12465(m, k, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
a:
	m.G0 = b + 16
	return
b:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
d:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn11869(m, 0, 9034556, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn1481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, c, j, k, l, n, d, o int32
	_ = g
	b = l0 + 48
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	g = Fn9569(m, b, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	c = 0
	Fn1444(m, l0, i-16, c, c, c, 9906584)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 2 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11207(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return 0
a:
	return 0
}
func Fn1530(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, b, S, T, l, U, p, h, n, V, q, W, X, r, i int32
	var s, Y, e, f, t, Z, o, u, v, aa, w, ab, x, y, z, j int32
	var A, k, B, C, D, E, F, G, c, d, H, I, J, K, L, N int32
	var O, P int32
	var g, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9485(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+88)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25535104
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(T)
	l = b + 40
	Fn11593(m, l, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == p {
		goto a
	}
	n = b + 72
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if V&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	X = *(*int32)(unsafe.Add(a, uint32(W+q)))
	r = X
d:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	s = i + h<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 1 {
		goto e
	}
	z = h & 3
	if z != 0 {
		goto f
	}
	F = n
	G = i
g:
	if uint32((h-1)&268435455) < 3 {
		goto a
	}
	c = F
	d = G
h:
	ae = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = af
	H = 24
	ag = *(*int64)(unsafe.Add(a, uint32(d+H)))
	*(*int64)(unsafe.Add(a, uint32(c+H))) = ag
	I = 16
	ah = *(*int64)(unsafe.Add(a, uint32(d+I)))
	*(*int64)(unsafe.Add(a, uint32(c+I))) = ah
	J = 40
	ai = *(*int64)(unsafe.Add(a, uint32(d+J)))
	*(*int64)(unsafe.Add(a, uint32(c+J))) = ai
	K = 32
	aj = *(*int64)(unsafe.Add(a, uint32(d+K)))
	*(*int64)(unsafe.Add(a, uint32(c+K))) = aj
	L = 48
	ak = *(*int64)(unsafe.Add(a, uint32(d+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = ak
	N = 56
	al = *(*int64)(unsafe.Add(a, uint32(d+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = al
	O = -64
	P = d - O
	if P != s {
		c = c - O
		d = P
		goto h
	}
a:
	return l
b:
	return 0
c:
	r = l0 + 32
	goto d
e:
	e = n
	f = i
i:
	t = 4
	Z = *(*int32)(unsafe.Add(a, uint32(f+t)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = v
	*(*int32)(unsafe.Add(a, uint32(e+t))) = Z
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if v&65280 != 0 {
		goto j
	}
k:
	w = 12
	ab = *(*int32)(unsafe.Add(a, uint32(f+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = ab
	x = 16
	y = f + x
	if y != s {
		e = e + x
		f = y
		goto i
	}
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
	goto k
f:
	j = n
	A = z
	k = i
l:
	ac = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ad
	B = 16
	C = j + B
	D = k + B
	E = A - 1
	if E != 0 {
		j = C
		A = E
		k = D
		goto l
	}
	F = C
	G = D
	goto g
}
func Fn1552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, h, i, j, e, k, f, l, g, n, b, c int32
	d = 0
	if l3 != 0 {
		goto d
	}
e:
	f = Fn12404(m, l0, l1, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != 0 {
		b = f
		c = d
		goto b
	}
	g = Fn1551(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		b = g
		c = d
		goto b
	}
c:
	b = 0
	c = 14
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	return b
d:
	h = Fn27948(m, l3, 8708488)
	a = m.M
	if h == 0 {
		goto f
	}
g:
	j = Fn27948(m, l3, 8527451)
	a = m.M
	e = 0
	k = Fn27948(m, l1, 9212347)
	a = m.M
	if base.B2i32(j == e)^base.B2i32(k == e) != 0 {
		goto c
	}
	goto e
f:
	i = Fn27948(m, l1, 8873668)
	a = m.M
	if i != 0 {
		goto c
	}
	goto g
a:
	return 0
}
func Fn1569(m *base.Module, l0 int32) {
	a := m.M
	var i, b, d, j, c, e, k, l, n, f, g, o, h, p, q, r int32
	var s int32
	Fn11312(m, l0+16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if b != 0 {
		goto c
	}
d:
	Fn9438(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 0 {
		goto e
	}
	h = b
f:
	Fn11312(m, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn9482(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = j
	e = d * 24
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if k != 0 {
		goto h
	}
b:
	f = 24
	g = e - f
	if g != 0 {
		c = c + f
		e = g
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	h = o
	goto f
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12410(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, k, l, n, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	g = Fn1582(m, l1, b+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if i == 1 {
		goto d
	}
	Fn1583(m, l0-72, l3, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l3
b:
	m.G0 = b + 16
	return d
c:
	c = 0
	Fn11869(m, c, 8443450, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		d = c
		goto b
	}
a:
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn11870(m, k, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn1588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, i, e, j, d, k, l, n, o int32
	_ = n
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn27955(m, b+16)
	a = m.M
	if f != g {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		d = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = i + 1
	if e == 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = j
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn1556(m, l, 0, 8513853, d+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	return 0
b:
	Fn11873(m, 8540408, 0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return -1
	}
c:
	return 0
}
func Fn1594(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, c, k, f, g, l, n, o, d, p, h, e, q, r, s int32
	var i, t int32
	_ = r
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if j&8 != 0 {
		goto c
	}
	f = l0 + 48
	if b != 0 {
		goto d
	}
	g = 0
e:
	l = Fn1592(m, g, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
g:
	return
c:
	c = 0
	Fn9525(m, 10, b, c, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
d:
	g = f
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = o - 72
	Fn1584(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
b:
	Fn1593(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
h:
	h = b
	e = f
i:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = Fn11308(m, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = h - 1
	if i != 0 {
		h = i
		e = e + 16
		goto i
	}
	goto b
	goto b
}
func Fn1735(m *base.Module, l0 int32) {
	return
}
func Fn1742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, c, i, g, d, h int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	if l1 == e {
		goto c
	}
	b = l0
	f = l1
d:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 159 < uint32(c) {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	if i == 1 {
		goto a
	}
	return 0
c:
	return 1
b:
	return 1
a:
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + d
	*(*int32)(unsafe.Add(a, uint32(l2+g<<2))) = c
	h = f - d
	if h != 0 {
		b = b + d
		f = h
		goto d
	}
	goto b
	goto b
}
func Fn1786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, c, d, f, g, h, i int32
	_ = h
	e = m.G0
	a = e - 16
	m.G0 = a
	c = 1
	d = int32(uint32(l1)>>3)&266338304 | (int32(uint32(l1)>>2)&2080768 | (int32(uint32(l1)>>(uint(c)%32))&16256 | l1&127))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+40)))
	if f&c != 0 {
		goto a
	}
b:
	m.G0 = a + 16
	return d
a:
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	g = *(*int32)(unsafe.Add(b, _consts[12]))
	h = Fn27900(m, g, 9302644, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	return 0
}
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, j, g, k, h, c, d, i, q, r, l, n, o, e, f, s int32
	var t, u, v, w, p int32
	b = -252
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	g = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if k == g {
		e = j
		f = g
		goto a
	}
	h = l1 + 17
	c = j
	d = k
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i == 0 {
		goto e
	}
	if d == i {
		goto b
	}
	q = Fn27806(m, d)
	a = m.M
	r = Fn27806(m, i)
	a = m.M
	if q == r {
		goto b
	}
	e = c
	f = d
a:
	s = Fn27806(m, f)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	u = Fn27806(m, t)
	a = m.M
	if s-u == 0 {
		goto f
	}
	p = b + 12
	if p != 0 {
		b = p
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 516
g:
	return 0
h:
	e = n
	f = g
	goto a
e:
	e = c
	f = d
	goto a
b:
	l = 1
	n = c + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o != 0 {
		h = h + l
		c = n
		d = o
		goto d
	}
	goto h
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, _consts[14])) = v
	if b == -84 {
		goto g
	}
	Fn11863(m, 8192, 8910632, 0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
	return 0
}
func Fn1955(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9560(m, 1, 9067766, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(i-8)))
	k = Fn1980(m, j, 20746592, float32(16), float32(0))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 1 {
		goto d
	}
	c = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	goto c
d:
	c = 3
	goto e
}
func Fn1957(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9560(m, 1, 9067766, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(i-8)))
	k = Fn1980(m, j, 20746640, float32(1), float32(0))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 1 {
		goto d
	}
	c = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	goto c
d:
	c = 3
	goto e
}
func Fn2003(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, d float64
	b = float64(0)
	if base.F64_lt(l0, b) != 0 {
		a = base.F64_neg(l0)
	} else {
		a = l0
	}
	if base.F64_lt(a, float64(0.5)) != 0 {
		return base.F64_sub(float64(0.75), base.F64_mul(a, a))
	}
	if base.F64_lt(a, float64(1.5)) != 0 {
		c = base.F64_add(a, float64(-1.5))
		d = base.F64_mul(base.F64_mul(c, c), float64(0.5))
	} else {
		d = b
	}
	return d
}
func Fn2016(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c float64
	b = float64(0)
	if base.F64_lt(l0, b) != 0 {
		a = base.F64_neg(l0)
	} else {
		a = l0
	}
	if base.F64_le(a, float64(0.5)) != 0 {
		return base.F64_sub(float64(1), base.F64_mul(a, base.F64_add(a, a)))
	}
	if base.F64_le(a, float64(1.5)) != 0 {
		c = base.F64_add(base.F64_add(base.F64_mul(a, a), base.F64_mul(a, float64(-2.5))), float64(1.5))
	} else {
		c = b
	}
	return c
}
func Fn2050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, d, i, j, e, k, l, f, n, o, g, p, b int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = m.T0[h].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == -1 {
		b = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = m.T0[j].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == -1 {
		b = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == -1 {
		b = c
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g == -1 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e<<16 | d<<24 | f<<8 | g
	b = 1
b:
	return b
a:
	return 0
}
func Fn2082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, j, e, f, g, k, l, n, h, o, i, p, b int32
	var q, r, s int64
	c = 0
	d = Fn27955(m, l2)
	a = m.M
	j = d + 17
	if uint32(l1) <= uint32(j) {
		b = c
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	r = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if q^7381244140190130514|(r^7309475734889000041)|(s^32) != 0 {
		b = c
		goto a
	}
	e = 0
	if d == e {
		i = e
		goto b
	}
	f = l0 + 17
	g = l2
	k = d
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l == n {
		goto d
	}
	i = l - n
b:
	if i != 0 {
		b = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+j))))
	b = base.B2i32(p == 0)
a:
	return b
d:
	h = 1
	o = k - h
	if o != 0 {
		f = f + h
		g = g + h
		k = o
		goto c
	}
	i = e
	goto b
}
func Fn2113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b int32
	if l1 == -1 {
		goto b
	}
	if l1 < -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	if c != 0 {
		goto c
	}
	if 255 < uint32(l1) {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if b != -1 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+uint32(_consts[19]))) = 127
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = -1
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = l1
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0+b<<2)+uint32(_consts[19]))) = 0
	goto e
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, j, d, k, l, n, o, p, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	if l2 < e {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	if f < l2 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if l1 < g {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if h < l1 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	if i != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n+l2<<2)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+l1))))
	b = p
a:
	return b
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	d = 2
	k = *(*int32)(unsafe.Add(a, uint32(j+l2<<(uint(d)%32))))
	l = *(*int32)(unsafe.Add(a, uint32(k+l1<<(uint(d)%32))))
	return l
}
func Fn2268(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	var h, i, j, k int64
	Fn2269(m, l1)
	a = m.M
	b = 0
	c = 8
	for {
		d = l0 + b
		e = l1 + b&-8
		h = *(*int64)(unsafe.Add(a, uint32(e)))
		i = int64(uint64(h) >> (uint(base.I64_extend_i32_u((c-8)&48)) % 64))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i)
		j = *(*int64)(unsafe.Add(a, uint32(e)))
		k = int64(uint64(j) >> (uint(base.I64_extend_i32_u(c&56)) % 64))
		*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(k)
		f = 16
		g = b + 2
		if g != f {
			b = g
			c = c + f
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(104))
	return
}
func Fn2270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	var g, h, i, j int64
	Fn2269(m, l1)
	a = m.M
	b = 0
	c = 8
	for {
		d = l0 + b
		e = l1 + b&-8
		g = *(*int64)(unsafe.Add(a, uint32(e)))
		h = int64(uint64(g) >> (uint(base.I64_extend_i32_u((c-8)&48)) % 64))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(h)
		i = *(*int64)(unsafe.Add(a, uint32(e)))
		j = int64(uint64(i) >> (uint(base.I64_extend_i32_u(c&56)) % 64))
		*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(j)
		f = b + 2
		if f != 20 {
			b = f
			c = c + 16
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(104))
	return
}
func Fn2271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	var g, h, i, j int64
	Fn2269(m, l1)
	a = m.M
	b = 0
	c = 8
	for {
		d = l0 + b
		e = l1 + b&-8
		g = *(*int64)(unsafe.Add(a, uint32(e)))
		h = int64(uint64(g) >> (uint(base.I64_extend_i32_u((c-8)&48)) % 64))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(h)
		i = *(*int64)(unsafe.Add(a, uint32(e)))
		j = int64(uint64(i) >> (uint(base.I64_extend_i32_u(c&56)) % 64))
		*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(j)
		f = b + 2
		if f != 24 {
			b = f
			c = c + 16
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(104))
	return
}
func Fn2362(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, g, h, f, i, j, c, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d&1 == 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g != 0 {
		goto d
	}
	Fn9438(m, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		goto f
	}
	Fn9438(m, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k != 0 {
		goto h
	}
	Fn9438(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
b:
	Fn27978(m, d)
	a = m.M
	goto c
d:
	Fn27978(m, e)
	a = m.M
	goto e
a:
	return
f:
	Fn27978(m, f)
	a = m.M
	goto g
h:
	Fn27978(m, c)
	a = m.M
	return
}
func Fn2431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, i, j, c, k, b, d, l, n, o, p, q, e, r int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	Fn2371(m, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2371(m, c-16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if b == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
	e = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
b:
	r = m.G0
	m.G0 = r + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
e:
	d = 0
	Fn11869(m, d, 8585756, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
f:
	e = 2
	goto g
}
func Fn2447(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, d, S, T, l, U, p, g, n, V, q, W, X, r, h int32
	var s, Y, e, f, t, Z, o, u, v, aa, w, ab, x, y, z, i int32
	var A, j, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P int32
	var k, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9485(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	Fn2501(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = d + 32
	Fn11593(m, l, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == p {
		goto b
	}
	n = d + 64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if V&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	X = *(*int32)(unsafe.Add(a, uint32(W+q)))
	r = X
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = h + g<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 1 {
		goto e
	}
	z = g & 3
	if z != 0 {
		goto f
	}
	F = n
	G = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto b
	}
	b = F
	c = G
h:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	H = 24
	ag = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = ag
	I = 16
	ah = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ah
	J = 40
	ai = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ai
	K = 32
	aj = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = aj
	L = 48
	ak = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = ak
	N = 56
	al = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = al
	O = -64
	P = c - O
	if P != s {
		b = b - O
		c = P
		goto h
	}
b:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	return l
a:
	return 0
c:
	r = l0 + 32
	goto d
e:
	e = n
	f = h
i:
	t = 4
	Z = *(*int32)(unsafe.Add(a, uint32(f+t)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = v
	*(*int32)(unsafe.Add(a, uint32(e+t))) = Z
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if v&65280 != 0 {
		goto j
	}
k:
	w = 12
	ab = *(*int32)(unsafe.Add(a, uint32(f+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = ab
	x = 16
	y = f + x
	if y != s {
		e = e + x
		f = y
		goto i
	}
	goto b
j:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
	goto k
f:
	i = n
	A = z
	j = h
l:
	ac = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ad
	B = 16
	C = i + B
	D = j + B
	E = A - 1
	if E != 0 {
		i = C
		A = E
		j = D
		goto l
	}
	F = C
	G = D
	goto g
}
func Fn2708(m *base.Module, l0 int32) {
	a := m.M
	var g, h, c, d, i, e, f, j, k, b, l, n, o, p, q int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = c - 40
	Fn2380(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = c - 32
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	b = f
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+40))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
	q = m.G0
	m.G0 = q + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	Fn2377(m, d, 27, 8905096)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	b = k
	goto d
}
func Fn2749(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, i, d, j, k int32
	var e, f, l, c, n int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e = Fn26917(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	f = base.I64_extend32_s(e)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	c = f - l
	if c < 0 {
		goto a
	}
	n = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	if n <= c {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = base.I32_wrap_i64(c)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i+d<<1))))
	if 56319 < uint32(j) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = -1
	return base.I32_wrap_i64(e)
a:
	Fn26919(m, b, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
b:
	return 0
}
func Fn2779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, h, b, c, i, e, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	d = Fn2382(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = Fn27955(m, d)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(j)
	return
b:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
c:
	base.MemoryCopy(m, e, d, b)
	goto d
}
func Fn2929(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h int32
	var c int64
	_ = f
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	f = Fn2910(m, l0, l1, 1, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	c = 0
	*(*int64)(unsafe.Add(a, _consts[26])) = c
	*(*int64)(unsafe.Add(a, _consts[27])) = c
	*(*int32)(unsafe.Add(a, _consts[28])) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[29])) = h
	m.G0 = b + 16
	return
}
func Fn3146(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if l0 == e {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
		} else {
		}
		g = *(*int32)(unsafe.Add(a, uint32(b)+36))
		if g != l0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	} else {
	}
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	return
}
func Fn3480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, l, c, i, d, e, f, n, g, j, k int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	c = l + b<<2 - 4
	i = b
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(l1 == f)&base.B2i32(e == 2) != 0 {
		k = d
		goto d
	}
	if 197 < uint32(f) {
		g = l2
		goto b
	}
	if 7 < uint32(e) {
		g = l2
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f<<5+25477440+e<<2)))
	g = base.B2i32(n&l2 != 0)
b:
	if g&1 != 0 {
		goto a
	}
	j = i - 1
	if j != 0 {
		c = c - 4
		i = j
		goto c
	}
a:
	k = 0
d:
	return k
}
func Fn3482(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, l, c, g, d, e, n, h, o, i, j, k int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	c = l + b<<2 - 4
	g = b
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e&-2 == 142 {
		goto d
	}
b:
	h = 8
	if 197 < uint32(e) {
		i = h
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(e<<5)+uint32(_consts[30])))
	i = base.B2i32(o&h != 0)
e:
	if i&1 != 0 {
		goto a
	}
	j = g - 1
	if j != 0 {
		c = c - 4
		g = j
		goto c
	}
a:
	k = 0
f:
	return k
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == 2 {
		k = d
		goto f
	}
	goto b
	goto b
}
func Fn3504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if f == 2 {
		b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		if uint32(g) <= uint32(b) {
		} else {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			if h != 10 {
			} else {
				c = 1
				*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b + c
				i = *(*int32)(unsafe.Add(a, uint32(l1)))
				*(*int32)(unsafe.Add(a, uint32(l1))) = i + c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
		j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		d = base.B2i32(j == k)
	} else {
		d = 0
	}
	return d
}
func Fn3522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, h, d, e, f, i, j, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	d = h + c<<2 - 4
	e = c
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i != l1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j != 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e - 1
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
b:
	g = e - 1
	if g != 0 {
		d = d - 4
		e = g
		goto d
	}
	goto c
	goto c
}
func Fn3524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, l, c, d, n, h, i, b, j, k, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g != 0 {
		goto b
	}
c:
	b = 0
	if l2 == b {
		e = b
		goto a
	}
	j = b
	k = b
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	e = j
a:
	return e
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	c = l
	d = 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == n {
		goto f
	}
	i = d + 1
	if g != i {
		c = c + 4
		d = i
		goto e
	}
	goto c
f:
	h = 1
	if l2 != 0 {
		j = h
		k = d
		goto d
	}
	e = h
	goto a
}
func Fn3541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var g, a, f, i, h, j, c, b, k, l, n, d int32
	g = 0
	if l1 == g {
		d = g
		goto a
	}
	a = l0
	f = l0
d:
	i = *(*int32)(unsafe.Add(e, uint32(a)))
	if i == 46 {
		goto e
	}
	c = f
f:
	b = a + 4
	if uint32(b) < uint32(l0+l1<<2) {
		a = b
		f = c
		goto d
	}
	if uint32(b) <= uint32(c) {
		goto g
	}
b:
	l = Fn3542(m, c, b, l2)
	e = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	d = l
a:
	return d
e:
	h = Fn3542(m, f, a, l2)
	e = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if h != 0 {
		d = h
		goto a
	}
	c = a + 4
	goto f
c:
	return 0
g:
	k = *(*int32)(unsafe.Add(e, uint32(b-4)))
	if k != 46 {
		d = 0
		goto a
	}
	goto b
	goto b
}
func Fn3585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, h, i, j, k, l, n, e, f, o, g int32
	b = l1 + 1
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if uint32(h) < uint32(b) {
		goto a
	}
	e = d
b:
	if l1 != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(o+l1))) = uint8(g)
	return g
a:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = Fn2993(m, c, i, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	if j == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	e = n
	goto b
e:
	return 0
f:
	return 2
c:
	base.MemoryCopy(m, e, l0, l1)
	goto d
}
func Fn3596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	var l int64
	_ = i
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[32])) = d
	e = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[34])) = e
	l = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, _consts[36])) = l
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
	Fn3597(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[31]))
	h = *(*int32)(unsafe.Add(a, _consts[38]))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = m.G0
	m.G0 = k + 32
	return 0
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn3775(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, d, i, j, k, l, b, e, n, o, p, c, q int32
	_ = o
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if h&15 != 0 {
		goto d
	}
e:
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == b {
		c = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = m.T0[e].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = b
a:
	q = m.G0
	m.G0 = q + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k < 0 {
		c = d
		goto a
	}
	goto e
b:
	return 0
}
func Fn3784(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, d, i, j, k, l, b, e, n, o, p, c, q int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if h&15 != 0 {
		goto d
	}
e:
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == b {
		c = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = m.T0[e].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = o
a:
	q = m.G0
	m.G0 = q + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k < 0 {
		c = d
		goto a
	}
	goto e
b:
	return 0
}
func Fn3800(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, d, i, j, k, l, b, e, n, o, p, c, q int32
	_ = o
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 17 {
		goto d
	}
e:
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == b {
		c = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = m.T0[e].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = b
a:
	q = m.G0
	m.G0 = q + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k < 0 {
		c = d
		goto a
	}
	goto e
b:
	return 0
}
func Fn3926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	var e, f, g, h, i, j, k int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		m.T0[b].(func(*base.Module, int32, int32))(m, l0, l1)
		a = m.M
		c = m.ExcPending
		if c != 0 {
			return
		}
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = k
	return
}
func Fn3978(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, d, i, j, c, k, l, e, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	b = Fn9493(m, 1, 20)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = Fn8674(m, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		goto c
	}
	c = Fn9493(m, 1, 12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	l = *(*int32)(unsafe.Add(a, _consts[39]))
	e = Fn4117(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(e-8))) = c
	return
b:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
c:
	Fn9438(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn4108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, e, f, h, i, j, k, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto b
	}
c:
	f = -1
	if l2 != 0 {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn11869(m, 0, 8914978, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	c = f
a:
	m.G0 = b + 16
	return c
e:
	k = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	c = 0
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto e
	}
	goto c
d:
	return 0
}
func Fn4112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, u, e, k, v, w, f, g, x, l, h, n, b, c, y, o int32
	var z, A, p, i, q, j, d, B, C, D, E, r, F, G, s, H int32
	_ = v
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto g
	}
	f = k
h:
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = *(*int32)(unsafe.Add(a, uint32(g+(x|f)<<2)))
	if l == -1 {
		goto i
	}
	h = l + g
	n = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if n == l1 {
		j = h
		goto c
	}
	b = h
	c = n
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y != f {
		goto a
	}
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o != z {
		goto a
	}
	A = Fn27942(m, c+16, l1+16, o)
	a = m.M
	if A == 0 {
		j = b
		goto c
	}
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == -1 {
		goto k
	}
	i = p + g
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if q != l1 {
		b = i
		c = q
		goto j
	}
	j = i
c:
	d = j
d:
	if d == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0-8, l4, base.B2i32(l2 == 3))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	if D != 0 {
		goto l
	}
	r = l4
m:
	s = r
n:
	H = m.G0
	m.G0 = H + 32
	return s
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = Fn11550(m, l0, l1, l2, l3, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	s = F
	goto n
g:
	v = Fn11765(m, l1)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = w
	goto h
i:
	d = 0
	goto d
k:
	d = 0
	goto d
e:
	return 0
l:
	r = 25636024
	goto m
}
func Fn4242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	var g, h, i, j, k int64
	c = 0
	g = *(*int64)(unsafe.Add(a, uint32(l0)+256))
	if g == 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[40]))
	if d != 0 {
		goto b
	}
c:
	e = Fn4241(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	if e == -1 {
		b = -1
		goto a
	}
	j = *(*int64)(unsafe.Add(a, _consts[41]))
	k = int64(*(*uint32)(unsafe.Add(a, _consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = j + k
	b = 0
a:
	return b
b:
	h = *(*int64)(unsafe.Add(a, uint32(l0)+312))
	i = *(*int64)(unsafe.Add(a, _consts[41]))
	if i <= h {
		b = c
		goto a
	}
	goto c
d:
	return 0
}
func Fn4323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = Fn11250(m, 25635220, 8639846, 3)
	a = m.M
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	i = Fn11290(m, 25544212, h, g, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.G0 = b + 16
	if i != 0 {
		goto c
	}
	c = -1
d:
	return c
b:
	Fn11865(m, 1, 8515955, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	c = 0
	goto d
}
func Fn4339(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var k, c, l, e, n, o, p, f, g, q, h, i, r, s, t, j int32
	var a, u, d int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	switch l - 2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if f == 10 {
		goto g
	}
	h = l1
	i = f
h:
	switch i&255 - 2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8, 9, 13, 15:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 14:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	default:
		j = 8710061
	}
x:
	a = j
a:
	*(*int32)(unsafe.Add(b, uint32(c))) = a
	Fn11871(m, 8680963, c)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	d = 0
b:
	m.G0 = c + 16
	return d
f:
	o = Fn11659(m, l1)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	d = 1
	goto b
d:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(n)
	d = 1
	goto b
e:
	e = 1
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(e)
	d = e
	goto b
c:
	return 0
v:
	j = 8704188
	goto x
j:
	a = 8779819
	goto a
i:
	a = 8799752
	goto a
q:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a = 8493834
	goto a
u:
	a = 8894789
	goto a
t:
	a = 8890053
	goto a
n:
	a = 8414624
	goto a
s:
	a = 8837936
	goto a
r:
	a = 8838188
	goto a
p:
	a = 8868385
	goto a
m:
	a = 8757634
	goto a
l:
	a = 8493975
	goto a
k:
	a = 8459706
	goto a
o:
	r = *(*int32)(unsafe.Add(b, uint32(h)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+16))
	t = *(*int32)(unsafe.Add(b, uint32(s)+4))
	a = t + 16
	goto a
g:
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	h = g + 8
	i = q
	goto h
}
func Fn4377(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c, g, h, i, j, k int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if g == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c-16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
a:
	m.G0 = b + 16
	return
b:
	Fn9523(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
d:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn4382(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c, g, h, i, j, k int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(c-24)))
	if g == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c-56)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
a:
	m.G0 = b + 16
	return
b:
	Fn9523(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
d:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn4550(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, c, g, h, i, j, k, d, l, n, o int32
	_, _ = j, l
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
b:
	c = Fn27096(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	Fn27049(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = 25544640
	k = *(*int32)(unsafe.Add(a, _consts[42]))
	d = 1
	*(*int32)(unsafe.Add(a, _consts[42])) = k - d
	l = 25544636
	n = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = n - d
	o = m.G0
	m.G0 = o + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	Fn27076(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4939(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, w, af, f, x, d, ag, y, g, z, b, A, B, ah, C int32
	var o, D, E, h, F, G, ai, i, H, I, aj, J, K, ak, p, L int32
	var j, q, e, al, N, O, P, k, am, Q, R, c, S, r, an, T int32
	var l, U, V, s, W, X, ao, n, Y, Z, ap, aa, aq, ar, t, ab int32
	var ac, ad, ae int32
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 624 <= uint32(u) {
		v = 0
		w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if af != 0 {
			j = v
			q = w
			for {
				e = l1 + j
				al = *(*int32)(unsafe.Add(a, uint32(e+1596)))
				N = 0
				O = 1
				P = e + 12
				k = *(*int32)(unsafe.Add(a, uint32(P)))
				*(*int32)(unsafe.Add(a, uint32(e+8))) = al ^ (N-q&O)&-1727483681 ^ int32(uint32(k&2147483646|q&-2147483648)>>(uint(O)%32))
				if base.B2i32(j == 904) == N {
					am = *(*int32)(unsafe.Add(a, uint32(e+1600)))
					Q = 1
					R = *(*int32)(unsafe.Add(a, uint32(e+16)))
					*(*int32)(unsafe.Add(a, uint32(P))) = am ^ (0-k&Q)&-1727483681 ^ int32(uint32(R&2147483646|k&-2147483648)>>(uint(Q)%32))
					j = j + 8
					q = R
					continue
				}
				break
				break
			}
			c = e - 896
			S = -396
			r = k
			for {
				an = *(*int32)(unsafe.Add(a, uint32(c)))
				T = 0
				l = 1
				U = -1727483681
				V = c + 912
				s = *(*int32)(unsafe.Add(a, uint32(V)))
				W = 2147483646
				X = -2147483648
				*(*int32)(unsafe.Add(a, uint32(c+908))) = an ^ (T-r&l)&U ^ int32(uint32(s&W|r&X)>>(uint(l)%32))
				ao = *(*int32)(unsafe.Add(a, uint32(c+4)))
				n = *(*int32)(unsafe.Add(a, uint32(c+916)))
				*(*int32)(unsafe.Add(a, uint32(V))) = ao ^ (T-s&l)&U ^ int32(uint32(n&W|s&X)>>(uint(l)%32))
				Y = c + 8
				Z = S + 2
				if Z != 0 {
					c = Y
					S = Z
					r = n
					continue
				}
				break
				break
			}
			ap = *(*int32)(unsafe.Add(a, uint32(Y)))
			aa = 1
			aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			*(*int32)(unsafe.Add(a, uint32(c+916))) = ap ^ (0-n&aa)&-1727483681 ^ int32(uint32(aq&2147483646|n&-2147483648)>>(uint(aa)%32))
		} else {
			f = v
			x = w
			for {
				d = l1 + f
				ag = *(*int32)(unsafe.Add(a, uint32(d+1596)))
				y = d + 12
				g = *(*int32)(unsafe.Add(a, uint32(y)))
				z = 1
				*(*int32)(unsafe.Add(a, uint32(d+8))) = ag ^ int32(uint32(g&2147483646|x&-2147483648)>>(uint(z)%32)) ^ (0-g&z)&-1727483681
				if f == 904 {
					break
				}
				ak = *(*int32)(unsafe.Add(a, uint32(d+1600)))
				p = *(*int32)(unsafe.Add(a, uint32(d+16)))
				L = 1
				*(*int32)(unsafe.Add(a, uint32(y))) = ak ^ int32(uint32(p&2147483646|g&-2147483648)>>(uint(L)%32)) ^ (0-p&L)&-1727483681
				f = f + 8
				x = p
				continue
				break
			}
			b = d - 896
			A = -396
			B = g
			for {
				ah = *(*int32)(unsafe.Add(a, uint32(b)))
				C = b + 912
				o = *(*int32)(unsafe.Add(a, uint32(C)))
				D = 2147483646
				E = -2147483648
				h = 1
				F = 0
				G = -1727483681
				*(*int32)(unsafe.Add(a, uint32(b+908))) = ah ^ int32(uint32(o&D|B&E)>>(uint(h)%32)) ^ (F-o&h)&G
				ai = *(*int32)(unsafe.Add(a, uint32(b+4)))
				i = *(*int32)(unsafe.Add(a, uint32(b+916)))
				*(*int32)(unsafe.Add(a, uint32(C))) = ai ^ int32(uint32(i&D|o&E)>>(uint(h)%32)) ^ (F-i&h)&G
				H = b + 8
				I = A + 2
				if I != 0 {
					b = H
					A = I
					B = i
					continue
				}
				break
				break
			}
			aj = *(*int32)(unsafe.Add(a, uint32(H)))
			J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			K = 1
			*(*int32)(unsafe.Add(a, uint32(b+916))) = aj ^ int32(uint32(J&2147483646|i&-2147483648)>>(uint(K)%32)) ^ (0-J&K)&-1727483681
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		ar = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = ar
	} else {
		t = u
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1+t<<2)+8))
	ac = int32(uint32(ab)>>11) ^ ab
	ad = ac<<7&-1658038656 ^ ac
	ae = ad<<15&-272236544 ^ ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(int32(uint32(ae)>>18) ^ ae)
	return
}
func Fn4985(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, f, T, k, U, o, g, l, V, p, W, X, q, h, r int32
	var Y, d, e, s, Z, n, t, u, aa, v, ab, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, P, ac, ad, Q int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9485(m, (R-int32(uint32(S^-1)>>30)&1)<<4+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	k = f + 8
	Fn11593(m, k, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == o {
		goto b
	}
	l = f + 40
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if V&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	X = *(*int32)(unsafe.Add(a, uint32(W+p)))
	q = X
d:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = h + g<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 1 {
		goto e
	}
	y = g & 3
	if y != 0 {
		goto f
	}
	E = l
	F = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto b
	}
	b = E
	c = F
h:
	ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	G = 24
	ai = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = ai
	H = 16
	aj = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = aj
	I = 40
	ak = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ak
	J = 32
	al = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = al
	K = 48
	am = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = am
	L = 56
	an = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = an
	N = -64
	O = c - N
	if O != r {
		b = b - N
		c = O
		goto h
	}
b:
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	if P != 0 {
		goto i
	}
	Q = 0
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f))) = 22788336
	return k
a:
	return 0
c:
	q = l0 + 32
	goto d
e:
	d = l
	e = h
k:
	s = 4
	Z = *(*int32)(unsafe.Add(a, uint32(e+s)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if u&65280 != 0 {
		goto l
	}
m:
	v = 12
	ab = *(*int32)(unsafe.Add(a, uint32(e+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = ab
	w = 16
	x = e + w
	if x != r {
		d = d + w
		e = x
		goto k
	}
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	goto m
f:
	i = l
	z = y
	j = h
n:
	ae = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = af
	A = 16
	B = i + A
	C = j + A
	D = z - 1
	if D != 0 {
		i = B
		z = D
		j = C
		goto n
	}
	E = B
	F = C
	goto g
i:
	ac = Fn9493(m, 1, P)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Q = ac
	goto j
}
func Fn4986(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, f, T, k, U, o, g, l, V, p, W, X, q, h, r int32
	var Y, d, e, s, Z, n, t, u, aa, v, ab, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, P, ac, ad, Q int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9485(m, (R-int32(uint32(S^-1)>>30)&1)<<4+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	k = f + 8
	Fn11593(m, k, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == o {
		goto b
	}
	l = f + 40
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if V&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	X = *(*int32)(unsafe.Add(a, uint32(W+p)))
	q = X
d:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = h + g<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 1 {
		goto e
	}
	y = g & 3
	if y != 0 {
		goto f
	}
	E = l
	F = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto b
	}
	b = E
	c = F
h:
	ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	G = 24
	ai = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = ai
	H = 16
	aj = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = aj
	I = 40
	ak = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ak
	J = 32
	al = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = al
	K = 48
	am = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = am
	L = 56
	an = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = an
	N = -64
	O = c - N
	if O != r {
		b = b - N
		c = O
		goto h
	}
b:
	P = *(*int32)(unsafe.Add(a, _consts[45]))
	if P != 0 {
		goto i
	}
	Q = 0
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f))) = 22788356
	return k
a:
	return 0
c:
	q = l0 + 32
	goto d
e:
	d = l
	e = h
k:
	s = 4
	Z = *(*int32)(unsafe.Add(a, uint32(e+s)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if u&65280 != 0 {
		goto l
	}
m:
	v = 12
	ab = *(*int32)(unsafe.Add(a, uint32(e+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = ab
	w = 16
	x = e + w
	if x != r {
		d = d + w
		e = x
		goto k
	}
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	goto m
f:
	i = l
	z = y
	j = h
n:
	ae = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = af
	A = 16
	B = i + A
	C = j + A
	D = z - 1
	if D != 0 {
		i = B
		z = D
		j = C
		goto n
	}
	E = B
	F = C
	goto g
i:
	ac = Fn9493(m, 1, P)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Q = ac
	goto j
}
func Fn4987(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, f, T, k, U, o, g, l, V, p, W, X, q, h, r int32
	var Y, d, e, s, Z, n, t, u, aa, v, ab, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, P, ac, ad, Q int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9485(m, (R-int32(uint32(S^-1)>>30)&1)<<4+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	k = f + 8
	Fn11593(m, k, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == o {
		goto b
	}
	l = f + 40
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if V&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	X = *(*int32)(unsafe.Add(a, uint32(W+p)))
	q = X
d:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = h + g<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 1 {
		goto e
	}
	y = g & 3
	if y != 0 {
		goto f
	}
	E = l
	F = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto b
	}
	b = E
	c = F
h:
	ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	G = 24
	ai = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = ai
	H = 16
	aj = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = aj
	I = 40
	ak = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ak
	J = 32
	al = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = al
	K = 48
	am = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = am
	L = 56
	an = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = an
	N = -64
	O = c - N
	if O != r {
		b = b - N
		c = O
		goto h
	}
b:
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	if P != 0 {
		goto i
	}
	Q = 0
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f))) = 22788416
	return k
a:
	return 0
c:
	q = l0 + 32
	goto d
e:
	d = l
	e = h
k:
	s = 4
	Z = *(*int32)(unsafe.Add(a, uint32(e+s)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if u&65280 != 0 {
		goto l
	}
m:
	v = 12
	ab = *(*int32)(unsafe.Add(a, uint32(e+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = ab
	w = 16
	x = e + w
	if x != r {
		d = d + w
		e = x
		goto k
	}
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	goto m
f:
	i = l
	z = y
	j = h
n:
	ae = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = af
	A = 16
	B = i + A
	C = j + A
	D = z - 1
	if D != 0 {
		i = B
		z = D
		j = C
		goto n
	}
	E = B
	F = C
	goto g
i:
	ac = Fn9493(m, 1, P)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Q = ac
	goto j
}
func Fn4988(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, f, T, k, U, o, g, l, V, p, W, X, q, h, r int32
	var Y, d, e, s, Z, n, t, u, aa, v, ab, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, P, ac, ad, Q int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9485(m, (R-int32(uint32(S^-1)>>30)&1)<<4+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	k = f + 8
	Fn11593(m, k, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = o
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == o {
		goto b
	}
	l = f + 40
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if V&2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if p == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	X = *(*int32)(unsafe.Add(a, uint32(W+p)))
	q = X
d:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	r = h + g<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 1 {
		goto e
	}
	y = g & 3
	if y != 0 {
		goto f
	}
	E = l
	F = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto b
	}
	b = E
	c = F
h:
	ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	G = 24
	ai = *(*int64)(unsafe.Add(a, uint32(c+G)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = ai
	H = 16
	aj = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = aj
	I = 40
	ak = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ak
	J = 32
	al = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = al
	K = 48
	am = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = am
	L = 56
	an = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = an
	N = -64
	O = c - N
	if O != r {
		b = b - N
		c = O
		goto h
	}
b:
	P = *(*int32)(unsafe.Add(a, _consts[47]))
	if P != 0 {
		goto i
	}
	Q = 0
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f))) = 22788376
	return k
a:
	return 0
c:
	q = l0 + 32
	goto d
e:
	d = l
	e = h
k:
	s = 4
	Z = *(*int32)(unsafe.Add(a, uint32(e+s)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	t = 8
	u = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(d+t))) = u
	*(*int32)(unsafe.Add(a, uint32(d+s))) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if u&65280 != 0 {
		goto l
	}
m:
	v = 12
	ab = *(*int32)(unsafe.Add(a, uint32(e+v)))
	*(*int32)(unsafe.Add(a, uint32(d+v))) = ab
	w = 16
	x = e + w
	if x != r {
		d = d + w
		e = x
		goto k
	}
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	goto m
f:
	i = l
	z = y
	j = h
n:
	ae = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = af
	A = 16
	B = i + A
	C = j + A
	D = z - 1
	if D != 0 {
		i = B
		z = D
		j = C
		goto n
	}
	E = B
	F = C
	goto g
i:
	ac = Fn9493(m, 1, P)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Q = ac
	goto j
}
func Fn5324(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, s, t, j, b, k, c, l, G, H, n, u, v, w, f, g int32
	var I, J, K, x, y, z, o, d, p, e, q, L, N, r, A, B int32
	var C, h, i, O, P, Q, D, E int32
	F = Fn27955(m, l0)
	a = m.M
	switch F - 6 {
	case 0:
		goto d
	case 1, 2, 4, 6, 9:
		goto e
	case 3:
		E = 34
		goto c
	case 5:
		goto f
	case 7, 10:
		goto g
	case 8:
		goto h
	default:
	}
	return 2
c:
	return E
f:
	y = 9106707
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 0 {
		goto i
	}
	C = y
j:
	h = C
	i = 0
a:
	O = Fn27806(m, i)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Q = Fn27806(m, P)
	a = m.M
	if O-Q != 0 {
		goto k
	}
	D = 31
l:
	E = D
	goto c
e:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	return 16
g:
	return 18
d:
	s = 9114367
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t != 0 {
		goto m
	}
	w = s
n:
	f = w
	g = 0
b:
	I = Fn27806(m, g)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	K = Fn27806(m, J)
	a = m.M
	if I-K != 0 {
		goto o
	}
	x = 30
p:
	return x
m:
	j = l0 + 1
	b = s
	k = 5
	c = t
q:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l == 0 {
		f = b
		g = c
		goto b
	}
	if k == 0 {
		f = b
		g = c
		goto b
	}
	if c != l {
		goto r
	}
s:
	n = 1
	u = b + n
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if v != 0 {
		j = j + n
		b = u
		k = k - n
		c = v
		goto q
	}
	w = u
	goto n
r:
	G = Fn27806(m, c)
	a = m.M
	H = Fn27806(m, l)
	a = m.M
	if G != H {
		f = b
		g = c
		goto b
	}
	goto s
o:
	x = 66
	goto p
i:
	o = l0 + 1
	d = y
	p = 10
	e = z
t:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q == 0 {
		h = d
		i = e
		goto a
	}
	if p == 0 {
		h = d
		i = e
		goto a
	}
	if e != q {
		goto u
	}
v:
	r = 1
	A = d + r
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B != 0 {
		o = o + r
		d = A
		p = p - r
		e = B
		goto t
	}
	C = A
	goto j
u:
	L = Fn27806(m, e)
	a = m.M
	N = Fn27806(m, q)
	a = m.M
	if L != N {
		h = d
		i = e
		goto a
	}
	goto v
k:
	D = 16
	goto l
}
func Fn5565(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var d, e, f, b, g, h, c, i, j, k int32
	var l, n int64
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch d - 1 {
	case 0:
		goto a
	default:
	case 5:
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(base.B2i32(k == 0))
	n = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	return n
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 1 {
		goto c
	}
	c = 0
d:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = Fn27937(m, i+16, 0, 10)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	return l
a:
	Fn11632(m, l0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(f)
		return 0
	}
e:
	return 0
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	c = base.B2i32(h == 48)
	goto d
}
func Fn5651(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, g, h, i, j, c, k, d, l, n, o int32
	b = Fn9458(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn11253(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	h = Fn5648(m, l0, l1, 9028205, 4, b, 4225)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h < 0 {
		goto c
	}
d:
	return
a:
	return
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if j == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	d = k - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	Fn9438(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn5657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, g, h, i, j, c, k, d, l, n, o int32
	b = Fn9458(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn11253(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	h = Fn5655(m, l0, l1, 9012756, 6, b, 4227)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto c
	}
d:
	return
a:
	return
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if j == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	d = k - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	Fn9438(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn5940(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var f, b, c, g, h, i, j, k, l, n, o int32
	var d, e int64
	_ = k
	f = m.G0
	b = f - 32
	m.G0 = b
	if l2 != 0 {
		goto c
	}
d:
	m.G0 = b + 32
	return 0
c:
	d = l2
e:
	c = Fn5458(m, l0, b+28)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	Fn9588(m, l1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	e = d - 1
	if e != 0 {
		d = e
		goto e
	}
	goto d
a:
	return 0
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5459(m, l0, c, h, b+8)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = Fn11300(m, j, b+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h int64
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[48])))
	if d != 58 {
		goto b
	}
	if b != 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[49])))
	Fn9586(m, l2+81952, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
b:
	if b != 1 {
		goto d
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	return
c:
	h = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(h)
	return
}
func Fn5982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, h, f, i, g, j int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	if l1 != 0 {
		goto e
	}
f:
	Fn9438(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto d
e:
	d = l1
	c = l0
g:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e&64 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	f = h - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	g = d - 1
	if g != 0 {
		d = g
		c = c + 4
		goto g
	}
	goto f
h:
	Fn27978(m, b)
	a = m.M
	goto a
b:
	return
}
func Fn6001(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, R, S, j, T, k, U, p, f, l, V, q, W, X, r, g int32
	var s, Y, d, e, t, Z, n, u, v, aa, w, ab, x, y, z, h int32
	var A, i, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P, Q int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	o = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = Fn9493(m, o, (R-int32(uint32(S^-1)>>30)&o)<<4+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	k = j + 8
	Fn11593(m, k, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == p {
		goto a
	}
	l = j + 40
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if V&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	X = *(*int32)(unsafe.Add(a, uint32(W+q)))
	r = X
d:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	s = g + f<<4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 1 {
		goto e
	}
	z = f & 3
	if z != 0 {
		goto f
	}
	F = l
	G = g
g:
	if uint32((f-1)&268435455) < 3 {
		goto a
	}
	b = F
	c = G
h:
	ae = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	H = 24
	ag = *(*int64)(unsafe.Add(a, uint32(c+H)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = ag
	I = 16
	ah = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ah
	J = 40
	ai = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ai
	K = 32
	aj = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = aj
	L = 48
	ak = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = ak
	N = 56
	al = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = al
	O = -64
	P = c - O
	if P != s {
		b = b - O
		c = P
		goto h
	}
a:
	Q = 25549228
	base.MemoryCopy(m, Q, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[50])) = 4549
	*(*int32)(unsafe.Add(a, _consts[51])) = 8
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = Q
	return k
b:
	return 0
c:
	r = l0 + 32
	goto d
e:
	d = l
	e = g
i:
	t = 4
	Z = *(*int32)(unsafe.Add(a, uint32(e+t)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(e+u)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = v
	*(*int32)(unsafe.Add(a, uint32(d+t))) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if v&65280 != 0 {
		goto j
	}
k:
	w = 12
	ab = *(*int32)(unsafe.Add(a, uint32(e+w)))
	*(*int32)(unsafe.Add(a, uint32(d+w))) = ab
	x = 16
	y = e + x
	if y != s {
		d = d + x
		e = y
		goto i
	}
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	goto k
f:
	h = l
	A = z
	i = g
l:
	ac = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ad
	B = 16
	C = h + B
	D = i + B
	E = A - 1
	if E != 0 {
		h = C
		A = E
		i = D
		goto l
	}
	F = C
	G = D
	goto g
}
func Fn6019(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, b, c, i, j, d, k, l, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l&12582912 == 4194304 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
e:
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	if i == j {
		goto e
	}
	goto h
c:
	e = 3
	goto d
}
func Fn6039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, c, h, i, j, k, b, l, n int32
	_ = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-32)))
	c = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = *(*int32)(unsafe.Add(a, uint32(k)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
d:
	return
b:
	h = *(*int32)(unsafe.Add(a, _consts[53]))
	i = Fn9980(m, h, 8587271, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6041(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, b, h, i, j, k, c, l int32
	_ = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-32)))
	b = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if b == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if k == 8 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
d:
	return
b:
	h = *(*int32)(unsafe.Add(a, _consts[53]))
	i = Fn9980(m, h, 8587271, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
}
func Fn6056(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, b, c, i, j, d, k, l, n, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n&262141 == 4096 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
e:
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	if i == j {
		goto e
	}
	goto h
c:
	e = 3
	goto d
}
func Fn6057(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, b, c, l, n, d, o, e, p, f, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if b == 0 {
		goto b
	}
	e = 2
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if int32(uint32(f&e)>>1) != 0 {
		goto c
	}
	g = e
d:
	if f&33554431 != 0 {
		goto e
	}
	h = 3
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
g:
	return
a:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
h:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto i
	}
j:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	return
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	if l == n {
		goto g
	}
	goto j
c:
	g = 3
	goto d
e:
	h = g
	goto f
}
func Fn6059(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, b, c, i, j, d, k, l, n, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n&100663296 == 33554432 {
		goto c
	}
	e = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
e:
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	if i == j {
		goto e
	}
	goto h
c:
	e = 2
	goto d
}
func Fn6138(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, b, d, h, i, e, j, k, l, n, f, o int32
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if b == c {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+304))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l == 2 {
		goto c
	}
	f = c
d:
	Fn6026(m, l0, l1, k, 0, b, 1, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[52]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	Fn11869(m, e, 8491073, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = *(*int32)(unsafe.Add(a, _consts[53]))
	if h == i {
		goto e
	}
	goto g
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+320))
	f = n
	goto d
}
func Fn6185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, e, f, q, r, g, s, h, i, j, c, b, t, k int32
	var d, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = h + 16
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = 0
	if j == c {
		d = c
		goto a
	}
	b = j
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b+(i-1)))))
	if 92 != t {
		goto e
	}
	d = i + b - 1
a:
	if d != 0 {
		goto f
	}
	l = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
h:
	return
b:
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
i:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	if f != 0 {
		goto j
	}
k:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	return
j:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = *(*int32)(unsafe.Add(a, _consts[53]))
	if q == r {
		goto h
	}
	goto k
e:
	k = b - 1
	if k != 0 {
		b = k
		goto d
	}
	d = c
	goto a
f:
	l = 3
	goto g
}
func Fn6192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, b, c, j, k, d, l, e, n, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto c
	}
	f = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
e:
	return
a:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, _consts[53]))
	if j == k {
		goto e
	}
	goto h
c:
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = n&1 | 2
	goto d
}
func Fn6193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, b, c, k, l, d, n, e, o, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto c
	}
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
e:
	return
a:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	if k == l {
		goto e
	}
	goto h
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&4 != 0 {
		goto i
	}
	f = 2
j:
	g = f
	goto d
i:
	f = 3
	goto j
}
func Fn6194(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, b, c, l, n, d, o, e, f, p, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto c
	}
	h = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
e:
	return
a:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	if l == n {
		goto e
	}
	goto h
c:
	f = 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if p&f != 0 {
		goto i
	}
	g = f
j:
	h = g
	goto d
i:
	g = 3
	goto j
}
func Fn6195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, b, c, k, l, d, n, e, o, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto c
	}
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
e:
	return
a:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	if k == l {
		goto e
	}
	goto h
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if o&16 != 0 {
		goto i
	}
	f = 2
j:
	g = f
	goto d
i:
	f = 3
	goto j
}
func Fn6196(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, b, c, k, l, d, n, e, o, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto c
	}
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
e:
	return
a:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	if k == l {
		goto e
	}
	goto h
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if o&8 != 0 {
		goto i
	}
	f = 2
j:
	g = f
	goto d
i:
	f = 3
	goto j
}
func Fn6197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, b, c, k, l, d, n, e, o, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto c
	}
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
e:
	return
a:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	if k == l {
		goto e
	}
	goto h
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&16 != 0 {
		goto i
	}
	f = 2
j:
	g = f
	goto d
i:
	f = 3
	goto j
}
func Fn6198(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, b, c, k, l, d, n, e, o, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto c
	}
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
e:
	return
a:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	if k == l {
		goto e
	}
	goto h
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&128 != 0 {
		goto i
	}
	f = 2
j:
	g = f
	goto d
i:
	f = 3
	goto j
}
func Fn6199(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, b, c, k, l, d, n, e, o, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto c
	}
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
e:
	return
a:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	if k == l {
		goto e
	}
	goto h
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&64 != 0 {
		goto i
	}
	f = 2
j:
	g = f
	goto d
i:
	f = 3
	goto j
}
func Fn6200(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, b, c, l, n, d, o, e, f, p, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto c
	}
	h = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
e:
	return
a:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	if l == n {
		goto e
	}
	goto h
c:
	f = 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if p&f != 0 {
		goto i
	}
	g = f
j:
	h = g
	goto d
i:
	g = 3
	goto j
}
func Fn6203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, b, c, k, l, d, n, e, o, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto c
	}
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
e:
	return
a:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	if k == l {
		goto e
	}
	goto h
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if o&1 != 0 {
		goto i
	}
	f = 2
j:
	g = f
	goto d
i:
	f = 3
	goto j
}
func Fn6219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, b, c, k, l, d, n, e, o, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto c
	}
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
e:
	return
a:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	if k == l {
		goto e
	}
	goto h
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if o&33554431 != 0 {
		goto i
	}
	f = 2
j:
	g = f
	goto d
i:
	f = 3
	goto j
}
func Fn6222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, b, c, k, l, d, n, e, o, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto c
	}
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
e:
	return
a:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	if k == l {
		goto e
	}
	goto h
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if o != 0 {
		goto i
	}
	f = 2
j:
	g = f
	goto d
i:
	f = 3
	goto j
}
func Fn6226(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, b, c, k, l, d, n, e, o, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto c
	}
	g = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
e:
	return
a:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	if k == l {
		goto e
	}
	goto h
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&32 != 0 {
		goto i
	}
	f = 2
j:
	g = f
	goto d
i:
	f = 3
	goto j
}
func Fn6256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, e, f, q, r, g, s, t, h, i, j, c, b, u int32
	var k, d, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if e == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	i = h + 16
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = 0
	if j == c {
		d = c
		goto a
	}
	b = j
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+(i-1)))))
	if 92 != u {
		goto e
	}
	d = i + b - 1
a:
	if d != 0 {
		goto f
	}
	l = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
h:
	return
b:
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
i:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	if f != 0 {
		goto j
	}
k:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	return
j:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = *(*int32)(unsafe.Add(a, _consts[53]))
	if q == r {
		goto h
	}
	goto k
e:
	k = b - 1
	if k != 0 {
		b = k
		goto d
	}
	d = c
	goto a
f:
	l = 3
	goto g
}
func Fn6263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, d, i, j, k, l, n, o int32
	_ = n
	e = m.G0
	b = e - 16
	m.G0 = b
	Fn6123(m, l0, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if j&16 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	l = *(*int32)(unsafe.Add(a, _consts[53]))
	n = Fn10001(m, l, -1, 8690468, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
b:
	return
c:
	d = 0
	Fn11869(m, d, 8491073, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6280(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, e, f, q, r, g, s, h, i, j, c, b, t, k int32
	var d, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = h + 16
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = 0
	if j == c {
		d = c
		goto a
	}
	b = j
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b+(i-1)))))
	if 92 != t {
		goto e
	}
	d = i + b - 1
a:
	if d != 0 {
		goto f
	}
	l = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
h:
	return
b:
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
i:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	if f != 0 {
		goto j
	}
k:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	return
j:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = *(*int32)(unsafe.Add(a, _consts[53]))
	if q == r {
		goto h
	}
	goto k
e:
	k = b - 1
	if k != 0 {
		b = k
		goto d
	}
	d = c
	goto a
f:
	l = 3
	goto g
}
func Fn6315(m *base.Module, l0 int32) {
	b := m.M
	var e, a, d, c, f, g, h int32
	e = m.G0
	a = e - 32
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, _consts[54]))
	if d != 0 {
		goto a
	}
	c = 0
b:
	f = *(*int32)(unsafe.Add(b, _consts[55]))
	if c != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	Fn8924(m, 0, 2, 8580213, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
e:
	m.G0 = a + 32
	return
a:
	c = d + 16
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l0
	Fn8924(m, 0, 2, 9242744, a+16)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		goto e
	}
d:
	return
}
func Fn6376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, e, i, j, k, z, l, n, o, p, q, f, r, s, t int32
	var u, A, v, g, b, w, B, x, C, y, D, h int32
	d = l1 + 16
a:
	c = d + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	i = e & 255
	if i == 32 {
		d = c
		goto a
	}
	if 4294967290 < uint32(e-14) {
		d = c
		goto a
	}
	j = 1
	switch i - 43 {
	case 0:
		k = j
		goto b
	default:
	case 2:
		goto d
	}
	l = c - 1
	n = e
	o = j
e:
	p = 0
	q = n - 48
	if uint32(q) <= 9 {
		goto f
	}
	g = p
g:
	if o != 0 {
		goto h
	}
	b = g
i:
	if b < 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x == 0 {
		h = b
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x)+15)))
	if C != 37 {
		h = b
		goto c
	}
	if 101 <= uint32(b) {
		goto k
	}
	h = 0 - b
c:
	*(*int32)(unsafe.Add(a, _consts[56])) = h
	return 0
b:
	z = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	l = c
	n = z
	o = k
	goto e
d:
	k = 0
	goto b
f:
	f = l + 1
	r = q
	s = p
l:
	t = 10
	u = s*t - r
	A = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	v = A - 48
	if uint32(v) < uint32(t) {
		f = f + 1
		r = v
		s = u
		goto l
	}
	g = u
	goto g
h:
	b = 0 - g
	goto i
j:
	w = 0
	Fn8924(m, w, 2, 9210981, w)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return -1
	}
m:
	return 0
k:
	y = 0
	Fn8924(m, y, 2, 9272158, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto m
	}
	return -1
}
func Fn6463(m *base.Module, l0 int32) {
	a := m.M
	var b, g, c, h, d, e, f, i, j, k, l, n, o int32
	_ = n
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if g != 0 {
		goto b
	}
c:
	return
b:
	c = b + 32
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(h-72)))
	if d != 0 {
		goto d
	}
e:
	f = 0
	Fn11869(m, f, 8893834, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11796(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	return
f:
	Fn11796(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	n = Fn6401(m, b, l, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto f
	}
	goto e
a:
	return
}
func Fn6464(m *base.Module, l0 int32) {
	a := m.M
	var b, h, i, d, c, e, j, f, k, l, g, n, o int32
	_ = n
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if h != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 0 {
		goto d
	}
e:
	e = 0
	Fn11869(m, e, 8893834, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
b:
	Fn11796(m, b+32)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		goto c
	}
a:
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(f) <= 3 {
		goto g
	}
	g = c
h:
	n = Fn6401(m, b, g, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		goto f
	}
	goto e
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))))
	l = *(*int32)(unsafe.Add(a, uint32(c+k)))
	g = l
	goto h
}
func Fn6475(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h int32
	c = m.G0
	a = c - 48
	m.G0 = a
	Fn7596(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 8928772
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 8446773
	Fn7598(m, 2, a+32)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 9192029
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 8668916
	Fn7598(m, 2, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 9192029
	*(*int32)(unsafe.Add(b, uint32(a))) = 8668798
	Fn7598(m, 2, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn7599(m)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
}
func Fn6488(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	b = Fn9466(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	f = Fn27338(m, b+48, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(l)
	return
b:
	Fn9523(m)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
c:
	Fn9438(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	j = Fn9980(m, i, 8590594, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
}
func Fn6548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, g, b, h, i int32
	var j, k int64
	d = m.G0
	c = d - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	Fn27474(m, c, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = Fn9461(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	j = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
c:
	m.G0 = c + 16
	return
b:
	Fn9523(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
a:
	return
}
func Fn6561(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, c, s, f, d, t, u, g, b, h, i, j, k, l, e int32
	var n, o, p, v int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	c = Fn9463(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = m.G0
	d = f + -64
	m.G0 = d
	Fn27474(m, d, 64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = m.G0
	g = 896
	b = u - g
	m.G0 = b
	h = b + 848
	Fn27412(m, h, d)
	a = m.M
	i = b + 800
	Fn27412(m, i, f+-32)
	a = m.M
	j = b + 320
	Fn27439(m, j, h)
	a = m.M
	k = b + 160
	Fn27439(m, k, i)
	a = m.M
	l = b + 640
	Fn27421(m, l, k)
	a = m.M
	e = b + 480
	Fn27417(m, e, j, l)
	a = m.M
	n = b + 600
	Fn27416(m, b, e, n)
	a = m.M
	o = b + 520
	p = b + 560
	Fn27416(m, b+40, o, p)
	a = m.M
	Fn27416(m, b+80, p, n)
	a = m.M
	Fn27416(m, b+120, e, o)
	a = m.M
	Fn27437(m, c+16, b)
	a = m.M
	m.G0 = b + g
	m.G0 = d - -64
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(v)
	return
b:
	Fn9523(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
}
func Fn6628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, c, k, d, e, l, f, g, h, i, n, o, p int32
	b = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != b {
		goto a
	}
	e = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l == 8 {
		goto b
	}
	f = 18
	g = e
	h = 9
	i = 1
c:
	Fn9525(m, h, i, 0, f, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	return
a:
	c = 1
	Fn9524(m, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = 0
		f = d
		g = 0
		h = b
		i = d
		goto c
	}
d:
	return
}
func Fn6660(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	e = Fn9560(m, d, 8701689, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != -1 {
		goto c
	}
b:
	m.G0 = a + 32
	return
a:
	return
c:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 4
	g = *(*int32)(unsafe.Add(b, uint32(a)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	Fn6661(m, l1, h-56, 8446335, 5, a+8)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6662(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	e = Fn9560(m, d, 8701689, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != -1 {
		goto c
	}
b:
	m.G0 = a + 32
	return
a:
	return
c:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 4
	g = *(*int32)(unsafe.Add(b, uint32(a)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = g
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	Fn6661(m, l1, h-56, 8446285, 5, a+8)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6679(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, z, A, B, C, d, o, p, D, E, q, F, r, b, c int32
	var G, s, H, g, h, I, t, u, J, i, j, K, v, e, L, k int32
	var N, O, w, f, x, y int32
	_ = L
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = l - 56
	z = Fn6635(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	o = l - 36
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == -1 {
		goto e
	}
	q = p
f:
	F = *(*int32)(unsafe.Add(a, _consts[59]))
	r = 4
	b = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = *(*int32)(unsafe.Add(a, uint32(F+q*12+r)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = G & r
	if s == 0 {
		goto g
	}
	u = 3
	if uint32(b) <= uint32(c) {
		f = u
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = c
	j = J + c<<4 + 8
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K != 0 {
		e = i
		goto c
	}
	v = i + 1
	if b != v {
		i = v
		j = j + 16
		goto h
	}
	f = u
a:
	x = f
i:
	if x == 3 {
		goto j
	}
	y = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	return
b:
	return
d:
	Fn9523(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	return
e:
	Fn6646(m, d, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	q = E
	goto f
c:
	L = base.B2i32(uint32(b) <= uint32(e))
	if uint32(b) <= uint32(e) {
		goto l
	}
	k = 2
m:
	if s != 0 {
		f = k
		goto a
	}
	if uint32(b) <= uint32(e) {
		f = k
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N+e*24)+20))
	if O != 0 {
		goto n
	}
	w = 2
o:
	f = w
	goto a
g:
	if uint32(b) <= uint32(c) {
		e = c
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = c
	h = H + c*24 + 8
p:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if I != 0 {
		e = g
		goto c
	}
	t = g + 1
	if b != t {
		g = t
		h = h + 24
		goto p
	}
	x = 3
	goto i
l:
	k = 3
	goto m
n:
	w = 1
	goto o
j:
	y = 2
	goto k
}
func Fn6692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, c, j, k, l, n, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if f&2 == 0 {
		goto a
	}
	g = Fn11584(m, l0, l1, 2, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i&64 != 0 {
		goto c
	}
	c = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	j = Fn6634(m, 1, l0, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
e:
	m.G0 = b + 16
	return d
a:
	l = Fn11584(m, l0, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
b:
	return 0
c:
	c = 6
	goto d
}
func Fn6694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, c, j, k, l, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if f&2 == 0 {
		goto a
	}
	g = Fn11584(m, l0, l1, 2, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i&64 != 0 {
		goto c
	}
	c = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn6640(m, 1, l0, b, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = l2
e:
	m.G0 = b + 16
	return d
a:
	k = Fn11554(m, l0, l1, l2, l3)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = k
		goto e
	}
b:
	return 0
c:
	c = 6
	goto d
}
func Fn6695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, c, j, k, l, n, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if f&2 == 0 {
		goto a
	}
	g = Fn11584(m, l0, l1, 2, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i&64 != 0 {
		goto c
	}
	c = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	j = Fn6684(m, l0, b, l2, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
e:
	m.G0 = b + 16
	return d
a:
	l = Fn11550(m, l0, l1, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
b:
	return 0
c:
	c = 6
	goto d
}
func Fn6726(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, e, j, d, k, f, l, c int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b-4128)))
	if i == 0 {
		goto d
	}
	d = 2
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b-4104))))
	if k != 46 {
		c = d
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b-4103))))
	if f != 0 {
		goto e
	}
b:
	c = 3
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	return
c:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
f:
	return
d:
	e = 0
	Fn11869(m, e, 8894106, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	return
e:
	if f != 46 {
		c = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b-4102))))
	if l != 0 {
		c = d
		goto a
	}
	goto b
	goto b
}
func Fn6763(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, b, j, c, k, d, l, e, f, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(i-4128)))
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 23125776 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto c
	}
	e = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	return
b:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
e:
	return
a:
	f = 0
	Fn11869(m, f, 8894191, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	return
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if k != 0 {
		goto f
	}
	d = 0
g:
	l = *(*int32)(unsafe.Add(a, uint32(c+d)))
	e = l
	goto d
f:
	d = 76
	goto g
}
func Fn6770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, k, c, d, e, l, n, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b-4144))))
	if i&2 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b-4128)))
	if e == 0 {
		goto c
	}
	l = Fn9237(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		goto e
	}
	f = 3
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	return
a:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
d:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(b-4096)))
	if j != 0 {
		goto g
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b-4104))))
	if k != 0 {
		goto h
	}
	c = 2
i:
	d = c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	return
g:
	d = 3
	goto j
h:
	c = 3
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	f = 2
	goto f
}
func Fn6872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, d, h, e, i, f, j, k int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, _consts[60]))
	if c == d {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+248))
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == d {
		goto a
	}
	if l1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	f = b
d:
	Fn10033(m, e, l0, f, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
e:
	m.G0 = b + 16
	return
a:
	Fn6866(m, l0-16, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto e
c:
	f = l1
	goto d
b:
	return
}
func Fn6904(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, n, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9560(m, f, 8389319, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != -1 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	c = 0
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	if i == c {
		goto d
	}
	d = c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = Fn11676(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto e
}
func Fn6907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, n, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9560(m, f, 8389319, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != -1 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	c = 0
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	if i == c {
		goto d
	}
	d = c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = Fn11676(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
	goto e
}
func Fn6939(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, i, d, j, k, l, n int32
	_ = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = *(*int32)(unsafe.Add(a, uint32(c-16)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if e&1 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i == 0 {
		goto c
	}
	d = l0 + 80
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if j == 0 {
		goto d
	}
a:
	return d
b:
	f = *(*int32)(unsafe.Add(a, _consts[61]))
	g = Fn9980(m, f, 9222753, 0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
e:
	return 0
c:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(c-12)))
	Fn6898(m, d, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn6955(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	g = Fn9560(m, f, 8701689, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c <= -2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e-72))) = c
a:
	m.G0 = b + 16
	return
b:
	return
c:
	Fn9533(m, 1, 9205471, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, h, d, i, b, j, k, l, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c-88)))
	if h == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c-8)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j&64 == 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l&64 != 0 {
		goto e
	}
	e = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	return
a:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
g:
	return
b:
	d = 0
	Fn11869(m, d, 8922423, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto g
	}
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
	goto d
e:
	e = 6
	goto f
}
func Fn6992(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, d, j, k int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9560(m, f, 8719175, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if i == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c-40))) = k
a:
	m.G0 = b + 16
	return
b:
	return
c:
	d = 0
	Fn11869(m, d, 8922423, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6994(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, d, j, k int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9560(m, f, 8719175, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if i == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c-36))) = k
a:
	m.G0 = b + 16
	return
b:
	return
c:
	d = 0
	Fn11869(m, d, 8922423, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7001(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, c, j, d, k, l, n, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if i == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b-36)))
	if d != -1 {
		goto c
	}
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b-80))))
	if n != 0 {
		goto e
	}
	e = 2
f:
	f = e
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	return
a:
	Fn9523(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
h:
	return
b:
	c = 0
	Fn11869(m, c, 8922423, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto h
	}
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(b-56)))
	l = *(*int32)(unsafe.Add(a, uint32(b-40)))
	if d <= k-l {
		f = 2
		goto g
	}
	goto d
e:
	e = 3
	goto f
}
func Fn7024(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, i, b, j, c, k, d, l, n, o, p, e, q int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if j == -1 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b-96)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+64))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto f
	}
	e = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
b:
	q = m.G0
	m.G0 = q + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
e:
	c = 0
	Fn11869(m, c, 8922423, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
f:
	e = 2
	goto g
}
func Fn7043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, i, b, j, d, k, l, e, n, o, p, q, c, r int32
	_ = p
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 2
	k = *(*int32)(unsafe.Add(a, _consts[52]))
	if k != 0 {
		c = d
		goto b
	}
	if b == 0 {
		c = d
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if l != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = Fn11300(m, o, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
b:
	r = m.G0
	m.G0 = r + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
	goto e
}
func Fn7048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, g, h, e, i, b, j, k, c, l int32
	if l2 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g-88)))
	if h == 0 {
		goto c
	}
	b = Fn9465(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn11458(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 22876688
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	return b
b:
	d = 0
	Fn11869(m, d, 8870425, d)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
c:
	e = 0
	Fn11869(m, e, 8894165, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
}
func Fn7060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, h, c, i, d, j, k, l int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = *(*int32)(unsafe.Add(a, uint32(b-88)))
	h = *(*int32)(unsafe.Add(a, uint32(b-84)))
	c = *(*int32)(unsafe.Add(a, uint32(g+h*40)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	d = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if d != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
c:
	l = m.G0
	m.G0 = l + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.T0[d].(func(*base.Module, int32, int32))(m, c, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto c
	}
	return
}
func Fn7224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(l1))) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	return
}
func Fn7289(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, l, e, n, c, o, f, p, g, q, h, d, i, r int32
	var s, t int32
	Fn7596(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b))) = 8447148
	Fn7598(m, 2, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 16
	m.G0 = b + e
	n = m.G0
	c = n - e
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[62]))
	f = Fn11250(m, o, 8737796, 13)
	a = m.M
	if f != 0 {
		goto b
	}
	d = 0
c:
	if d != 0 {
		goto d
	}
	i = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = 8712876
	Fn7598(m, 2, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = c + 16
	Fn7599(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9028(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(p+20)))
	q = *(*int32)(unsafe.Add(a, _consts[63]))
	if g != 0 {
		goto f
	}
	h = q
g:
	d = h
	goto c
f:
	h = g
	goto g
d:
	i = d + 16
	goto e
}
func Fn7351(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e int32
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = 52
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 32
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto b
	}
	return
}
func Fn7355(m *base.Module, l0 int32) {
	a := m.M
	var d, c, g, h, e, b, i, j, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if g&64 != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		e = h - 1
		*(*int32)(unsafe.Add(a, uint32(c))) = e
		if e != 0 {
		} else {
			Fn27978(m, c)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b == 0 {
	} else {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		if i&64 != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)))
			f = j - 1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn27978(m, b)
				a = m.M
			}
		}
	}
	Fn27978(m, d)
	a = m.M
	return
}
func Fn7356(m *base.Module, l0 int32) {
	a := m.M
	var d, c, g, h, e, i, b, j, k, f, l, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if g&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	e = h - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if j&64 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
a:
	Fn9438(m, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
c:
	return
}
func Fn7445(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, h, b, c, i, e, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	d = Fn9045(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = Fn27955(m, d)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(j)
	return
b:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
c:
	base.MemoryCopy(m, e, d, b)
	goto d
}
func Fn7480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, v, w, c, ae, i, d, af, ag, ah, b, e, f, x, y, p int32
	var g, ai, z, aj, A, ak, B, al, q, C, j, D, am, E, F, k int32
	var l, G, H, an, ao, I, J, ap, aq, r, K, L, N, s, h, O int32
	var ar, as, P, Q, at, au, R, S, av, aw, T, U, ax, ay, t, V int32
	var W, n, X, az, aA, Y, Z, aB, o, aa, ab, ac, ad int32
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u == 0 {
		goto b
	}
	v = u
	w = 0
c:
	c = Fn9145(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = 22920176
	ag = 22920240
	ah = m.G0
	b = ah - 256
	m.G0 = b
	switch int32(52) {
	case 0:
		goto a
	case 1:
		goto e
	default:
	}
	base.MemoryFill(m, b, int32(0), int32(256))
	k = af
	l = ag
	G = 52
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ao = an - H
	*(*uint8)(unsafe.Add(a, uint32(b+H))) = uint8(ao)
	I = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k+I))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l+I))))
	aq = ap - J
	*(*uint8)(unsafe.Add(a, uint32(b+J))) = uint8(aq)
	r = 2
	K = G - r
	if K != 0 {
		k = k + r
		l = l + r
		G = K
		goto f
	}
	if d == 0 {
		goto a
	}
	L = d & 3
	N = 0
	if 4 <= uint32(d) {
		goto g
	}
	V = N
h:
	W = L
	n = i + V
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+X))))
	aA = az + X
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aA)
	Y = 1
	Z = W - Y
	if Z != 0 {
		W = Z
		n = n + Y
		goto i
	}
a:
	m.G0 = b + 256
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if c != o {
		goto j
	}
k:
	ab = w + aB
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac != 0 {
		v = ac
		w = ab
		goto c
	}
	ad = ab
l:
	if l4 != 0 {
		goto m
	}
n:
	return 2
b:
	ad = 0
	goto l
d:
	return 0
e:
	if d == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	x = d & 3
	y = 0
	if 4 <= uint32(d) {
		goto o
	}
	C = y
p:
	j = i + C
	D = x
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if f == am {
		goto r
	}
s:
	E = 1
	F = D - E
	if F != 0 {
		j = j + E
		D = F
		goto q
	}
	goto a
o:
	p = y
t:
	g = i + p
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if f == ai {
		goto u
	}
v:
	z = g + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if f == aj {
		goto w
	}
x:
	A = g + 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if f == ak {
		goto y
	}
z:
	B = g + 3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if f == al {
		goto A
	}
B:
	q = p + 4
	if d&-4 != q {
		p = q
		goto t
	}
	if x == 0 {
		goto a
	}
	C = q
	goto p
u:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	goto v
w:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(e)
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(e)
	goto z
A:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(e)
	goto B
r:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(e)
	goto s
g:
	s = N
C:
	h = i + s
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+O))))
	as = ar + O
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(as)
	P = h + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	au = at + Q
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(au)
	R = h + 2
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+S))))
	aw = av + S
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aw)
	T = h + 3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+U))))
	ay = ax + U
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ay)
	t = s + 4
	if d&-4 != t {
		s = t
		goto C
	}
	if L == 0 {
		goto a
	}
	V = t
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	if o != 0 {
		goto D
	}
	aa = l3
E:
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	goto k
D:
	aa = o
	goto E
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ad
	goto n
}
func Fn7482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, v, w, c, ae, i, d, af, ag, ah, b, e, f, x, y, p int32
	var g, ai, z, aj, A, ak, B, al, q, C, j, D, am, E, F, k int32
	var l, G, H, an, ao, I, J, ap, aq, r, K, L, N, s, h, O int32
	var ar, as, P, Q, at, au, R, S, av, aw, T, U, ax, ay, t, V int32
	var W, n, X, az, aA, Y, Z, aB, o, aa, ab, ac, ad int32
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u == 0 {
		goto b
	}
	v = u
	w = 0
c:
	c = Fn9145(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = 22920304
	ag = 22920336
	ah = m.G0
	b = ah - 256
	m.G0 = b
	switch int32(26) {
	case 0:
		goto a
	case 1:
		goto e
	default:
	}
	base.MemoryFill(m, b, int32(0), int32(256))
	k = af
	l = ag
	G = 26
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ao = an - H
	*(*uint8)(unsafe.Add(a, uint32(b+H))) = uint8(ao)
	I = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k+I))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l+I))))
	aq = ap - J
	*(*uint8)(unsafe.Add(a, uint32(b+J))) = uint8(aq)
	r = 2
	K = G - r
	if K != 0 {
		k = k + r
		l = l + r
		G = K
		goto f
	}
	if d == 0 {
		goto a
	}
	L = d & 3
	N = 0
	if 4 <= uint32(d) {
		goto g
	}
	V = N
h:
	W = L
	n = i + V
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+X))))
	aA = az + X
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aA)
	Y = 1
	Z = W - Y
	if Z != 0 {
		W = Z
		n = n + Y
		goto i
	}
a:
	m.G0 = b + 256
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if c != o {
		goto j
	}
k:
	ab = w + aB
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac != 0 {
		v = ac
		w = ab
		goto c
	}
	ad = ab
l:
	if l4 != 0 {
		goto m
	}
n:
	return 2
b:
	ad = 0
	goto l
d:
	return 0
e:
	if d == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	x = d & 3
	y = 0
	if 4 <= uint32(d) {
		goto o
	}
	C = y
p:
	j = i + C
	D = x
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if f == am {
		goto r
	}
s:
	E = 1
	F = D - E
	if F != 0 {
		j = j + E
		D = F
		goto q
	}
	goto a
o:
	p = y
t:
	g = i + p
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if f == ai {
		goto u
	}
v:
	z = g + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if f == aj {
		goto w
	}
x:
	A = g + 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if f == ak {
		goto y
	}
z:
	B = g + 3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if f == al {
		goto A
	}
B:
	q = p + 4
	if d&-4 != q {
		p = q
		goto t
	}
	if x == 0 {
		goto a
	}
	C = q
	goto p
u:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	goto v
w:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(e)
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(e)
	goto z
A:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(e)
	goto B
r:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(e)
	goto s
g:
	s = N
C:
	h = i + s
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+O))))
	as = ar + O
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(as)
	P = h + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	au = at + Q
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(au)
	R = h + 2
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+S))))
	aw = av + S
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aw)
	T = h + 3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+U))))
	ay = ax + U
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ay)
	t = s + 4
	if d&-4 != t {
		s = t
		goto C
	}
	if L == 0 {
		goto a
	}
	V = t
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	if o != 0 {
		goto D
	}
	aa = l3
E:
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	goto k
D:
	aa = o
	goto E
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ad
	goto n
}
func Fn7484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, v, w, c, ae, i, d, af, ag, ah, b, e, f, x, y, p int32
	var g, ai, z, aj, A, ak, B, al, q, C, j, D, am, E, F, k int32
	var l, G, H, an, ao, I, J, ap, aq, r, K, L, N, s, h, O int32
	var ar, as, P, Q, at, au, R, S, av, aw, T, U, ax, ay, t, V int32
	var W, n, X, az, aA, Y, Z, aB, o, aa, ab, ac, ad int32
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u == 0 {
		goto b
	}
	v = u
	w = 0
c:
	c = Fn9145(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = 22920336
	ag = 22920304
	ah = m.G0
	b = ah - 256
	m.G0 = b
	switch int32(26) {
	case 0:
		goto a
	case 1:
		goto e
	default:
	}
	base.MemoryFill(m, b, int32(0), int32(256))
	k = af
	l = ag
	G = 26
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ao = an - H
	*(*uint8)(unsafe.Add(a, uint32(b+H))) = uint8(ao)
	I = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k+I))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l+I))))
	aq = ap - J
	*(*uint8)(unsafe.Add(a, uint32(b+J))) = uint8(aq)
	r = 2
	K = G - r
	if K != 0 {
		k = k + r
		l = l + r
		G = K
		goto f
	}
	if d == 0 {
		goto a
	}
	L = d & 3
	N = 0
	if 4 <= uint32(d) {
		goto g
	}
	V = N
h:
	W = L
	n = i + V
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+X))))
	aA = az + X
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aA)
	Y = 1
	Z = W - Y
	if Z != 0 {
		W = Z
		n = n + Y
		goto i
	}
a:
	m.G0 = b + 256
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if c != o {
		goto j
	}
k:
	ab = w + aB
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac != 0 {
		v = ac
		w = ab
		goto c
	}
	ad = ab
l:
	if l4 != 0 {
		goto m
	}
n:
	return 2
b:
	ad = 0
	goto l
d:
	return 0
e:
	if d == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	x = d & 3
	y = 0
	if 4 <= uint32(d) {
		goto o
	}
	C = y
p:
	j = i + C
	D = x
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if f == am {
		goto r
	}
s:
	E = 1
	F = D - E
	if F != 0 {
		j = j + E
		D = F
		goto q
	}
	goto a
o:
	p = y
t:
	g = i + p
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if f == ai {
		goto u
	}
v:
	z = g + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if f == aj {
		goto w
	}
x:
	A = g + 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if f == ak {
		goto y
	}
z:
	B = g + 3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if f == al {
		goto A
	}
B:
	q = p + 4
	if d&-4 != q {
		p = q
		goto t
	}
	if x == 0 {
		goto a
	}
	C = q
	goto p
u:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	goto v
w:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(e)
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(e)
	goto z
A:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(e)
	goto B
r:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(e)
	goto s
g:
	s = N
C:
	h = i + s
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+O))))
	as = ar + O
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(as)
	P = h + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	au = at + Q
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(au)
	R = h + 2
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+S))))
	aw = av + S
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aw)
	T = h + 3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+U))))
	ay = ax + U
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ay)
	t = s + 4
	if d&-4 != t {
		s = t
		goto C
	}
	if L == 0 {
		goto a
	}
	V = t
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	if o != 0 {
		goto D
	}
	aa = l3
E:
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	goto k
D:
	aa = o
	goto E
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ad
	goto n
}
func Fn7567(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, g, c, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if f != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
c:
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
	return
b:
	b = *(*int32)(unsafe.Add(a, _consts[70]))
	g = *(*int32)(unsafe.Add(a, _consts[71]))
	c = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if c&65280 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
	return
}
func Fn7651(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, h, i, j, e, k, l, n, o, f, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		c = -1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, _consts[72]))
	j = *(*int32)(unsafe.Add(a, _consts[73]))
	e = Fn11501(m, h, 0, i, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e == 0 {
		c = -1
		goto a
	}
	l = Fn9138(m, e, 536870917, b+12, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto c
	}
	f = o
d:
	c = f
a:
	m.G0 = b + 16
	return c
b:
	return 0
c:
	f = -1
	goto d
}
func Fn7709(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, n, e, o, b, p, q, f, g, r, h, i, j, k, s int32
	var l, t int32
	c = 0
	d = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != d {
		goto c
	}
	b = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 6 {
		goto d
	}
	f = 1
	g = Fn9542(m, b, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		l = g
		goto b
	}
	h = b
	i = 9
	j = f
	k = 4
e:
	Fn9525(m, i, j, 0, k, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	Fn7708(m, l, 2, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = c
		i = d
		j = c
		k = 0
		goto e
	}
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	l = q
	goto b
}
func Fn7710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, n, e, o, b, p, q, f, g, r, h, i, j, k, s int32
	var l, t int32
	c = 0
	d = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != d {
		goto c
	}
	b = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 6 {
		goto d
	}
	f = 1
	g = Fn9542(m, b, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		l = g
		goto b
	}
	h = b
	i = 9
	j = f
	k = 4
e:
	Fn9525(m, i, j, 0, k, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	Fn7708(m, l, 16, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = c
		i = d
		j = c
		k = 0
		goto e
	}
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	l = q
	goto b
}
func Fn7711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, n, e, o, b, p, q, f, g, r, h, i, j, k, s int32
	var l, t int32
	c = 0
	d = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != d {
		goto c
	}
	b = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 6 {
		goto d
	}
	f = 1
	g = Fn9542(m, b, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		l = g
		goto b
	}
	h = b
	i = 9
	j = f
	k = 4
e:
	Fn9525(m, i, j, 0, k, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
b:
	Fn7708(m, l, 8, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
c:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = c
		i = d
		j = c
		k = 0
		goto e
	}
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	l = q
	goto b
}
func Fn7972(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, g, e, l, f, n, o, h, p, i, j, k, q int32
	_ = n
	c = l0 + 32
	b = l2 - l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		goto a
	}
	f = b
b:
	n = Fn11736(m, c, f, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = f
	j = h
	k = p
d:
	if b != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	return
a:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = g + b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(e) < uint32(l) {
		i = e
		j = d
		k = g
		goto d
	}
	f = e
	goto b
c:
	return
e:
	base.MemoryCopy(m, j+k+16, l1, b)
	goto f
}
func Fn8194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn9485(m, b&-8+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if b != 0 {
		base.MemoryCopy(m, d, f, b)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(e)
	return e
}
func Fn8205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, j, d, k, l, f, n, g, h, i, o int32
	_ = k
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != 0 {
		goto b
	}
	d = l1
c:
	k = Fn11736(m, l2, d, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = d
	h = f
	i = n
e:
	if l1 != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
a:
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = e + l1
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(c) < uint32(j) {
		g = c
		h = b
		i = e
		goto e
	}
	d = c
	goto c
d:
	return 0
f:
	base.MemoryCopy(m, h+i+16, l0, l1)
	goto g
}
func Fn8213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, c, g, e, h, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d != 0 {
		goto a
	}
	f = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f
	return 0
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = Fn9485(m, b&-8+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(h)
	f = 262
	goto b
c:
	return 0
d:
	base.MemoryCopy(m, e, d, b)
	goto e
}
func Fn8214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, c, g, e, h, f int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d != 0 {
		goto a
	}
	f = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = f
	return 0
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = Fn9485(m, b&-8+24)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(h)
	f = 262
	goto b
c:
	return 0
d:
	base.MemoryCopy(m, e, d, b)
	goto e
}
func Fn8226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, f, e, g, h, i, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto c
	}
d:
	return 0
c:
	b = c
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[h].(func(*base.Module, int32, int32))(m, l1, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[j].(func(*base.Module, int32, int32))(m, l1, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if d != 0 {
		b = d
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto d
b:
	return 0
}
func Fn8303(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h int32
	c = m.G0
	a = c - 48
	m.G0 = a
	Fn7596(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 8776876
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 8447562
	Fn7598(m, 2, a+32)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 8776876
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 8447392
	Fn7598(m, 2, a+16)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 9182600
	*(*int32)(unsafe.Add(b, uint32(a))) = 8671015
	Fn7598(m, 2, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn7599(m)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 48
		return
	}
a:
	return
}
func Fn8335(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9560(m, d, 9067766, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	if f != -1 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		j = *(*int32)(unsafe.Add(a, uint32(i-280)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+12))
		l = *(*int32)(unsafe.Add(a, uint32(k)+84))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = l
	} else {
	}
	m.G0 = b + 16
	return
}
func Fn8337(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9560(m, d, 9067766, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	if f != -1 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		j = *(*int32)(unsafe.Add(a, uint32(i-280)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+12))
		l = *(*int32)(unsafe.Add(a, uint32(k)+36))
		n = *(*int32)(unsafe.Add(a, uint32(l)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
	} else {
	}
	m.G0 = b + 16
	return
}
func Fn8338(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9560(m, d, 9067766, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	if f != -1 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		j = *(*int32)(unsafe.Add(a, uint32(i-280)))
		k = *(*int32)(unsafe.Add(a, uint32(j)+12))
		l = *(*int32)(unsafe.Add(a, uint32(k)+36))
		n = *(*int32)(unsafe.Add(a, uint32(l)+32))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
	} else {
	}
	m.G0 = b + 16
	return
}
func Fn8465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, e, l, u, v, f, g, w, n, h, o, c, d, x, p int32
	var y, z, q, i, r, j, k, A, B, C, D, E, s int32
	_ = u
	t = m.G0
	b = t - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto f
	}
	f = l
g:
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g+(w|f)<<2)))
	if n == -1 {
		goto h
	}
	h = n + g
	o = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if o == l1 {
		j = h
		goto c
	}
	c = h
	d = o
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x != f {
		goto a
	}
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p != y {
		goto a
	}
	z = Fn27942(m, d+16, l1+16, p)
	a = m.M
	if z == 0 {
		j = c
		goto c
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == -1 {
		goto j
	}
	i = q + g
	r = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if r != l1 {
		c = i
		d = r
		goto i
	}
	j = i
c:
	k = j
d:
	if k == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn11869(m, 0, 9031263, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	s = 25636040
k:
	m.G0 = b + 16
	return s
b:
	D = Fn11554(m, l0, l1, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	s = D
	goto k
f:
	u = Fn11765(m, l1)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = v
	goto g
h:
	k = 0
	goto d
j:
	k = 0
	goto d
e:
	return 0
}
func Fn8575(m *base.Module, l0 int32) {
	a := m.M
	var b, d, g, e, c, h, i, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto b
	}
c:
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(d) < uint32(b) {
		goto d
	}
e:
	e = d
a:
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn9438(m, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(b) <= uint32(c) {
		e = c
		goto a
	}
	if uint32(i) < uint32(b) {
		e = c
		goto a
	}
	f = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(b) <= uint32(g) {
		f = d
		goto g
	}
	goto e
f:
	return
}
func Fn8589(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, b, i, c, j, k, l, n, o, d, p int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	b = m.T0[h].(func(*base.Module, int32) int32)(m, l0+692)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if 6 < uint32(b) {
		goto b
	}
	if int32(1)<<(uint(b)%32)&67 == 0 {
		goto b
	}
	c = 0
	Fn8924(m, c, 2, 8915619, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 1
d:
	p = m.G0
	m.G0 = p + 32
	return d
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	l = *(*int32)(unsafe.Add(a, uint32(k)+160))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = n
		goto d
	}
a:
	return 0
}
func Fn8649(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k int32
	_ = g
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	if b != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l0 + 132
	k = m.G0
	m.G0 = k + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, b, 1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+704)) = 0
		goto c
	}
f:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto e
}
func Fn8729(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, c, h, i, j, d, e, k, l, n, o, p int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto b
	}
	d = b
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e != 0 {
		goto d
	}
e:
	p = m.G0
	m.G0 = p + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.T0[h].(func(*base.Module, int32))(m, b+20)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		d = j
		goto c
	}
f:
	return
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	l = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[l].(func(*base.Module, int32, int32))(m, e, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	goto e
}
func Fn8890(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i, j int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+588)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = 0
	j = m.G0
	m.G0 = j + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+584)) = 0
		goto c
	}
f:
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+592)) = 0
	goto e
}
func Fn9094(m *base.Module) {
	a := m.M
	var e, f, g, b, h, c, i, d int32
	Fn9093(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[77]))
	if f != 0 {
		goto b
	}
c:
	b = *(*int32)(unsafe.Add(a, _consts[78]))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, _consts[79]))
	if c != 0 {
		goto f
	}
g:
	d = 0
	*(*uint16)(unsafe.Add(a, _consts[80])) = uint16(d)
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(d)
	return
a:
	return
b:
	Fn9075(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
d:
	Fn9438(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 0
	goto e
f:
	Fn9438(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 0
	goto g
}
func Fn9170(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, d, f, c, g, h, i, j, k int32
	b = Fn9458(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = Fn9228(m, 23125868, b, d, 8990680)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h | 2
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if j&64 == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = l0
	return c
a:
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	goto c
}
func Fn9192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, l, f, c, n, o, p, g, d, h, q, i, e, r, s, j int32
	var k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = 20
	if l&f != f {
		goto b
	}
c:
	base.MemoryCopy(m, l1, b+24, int32(144))
	k = 0
d:
	return k
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = q
f:
	e = Fn12035(m, i, b+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto h
	}
	j = 4
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s&-5 | j
	if e != 0 {
		k = e
		goto d
	}
	goto c
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if n < 0 {
		goto j
	}
	p = Fn27882(m, c)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if p == 0 {
		d = g
		goto a
	}
	Fn27883(m, c)
	a = m.M
	d = g
a:
	if d < 0 {
		goto k
	}
	h = d
l:
	i = h
	goto f
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d = o
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[64])) = 8
	h = -1
	goto l
g:
	return 0
h:
	j = 0
	goto i
}
func Fn9222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, h, b, i, c, j, d, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[83]))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9654(m, g, h, 8515591, 6, 1, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if d&65280 != 0 {
		goto c
	}
d:
	return
a:
	Fn9523(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
b:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	goto d
}
func Fn9240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, i, j, k, l, n, d, o, e int32
	b = 0
	if l2 == b {
		e = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		goto d
	}
	l = Fn9239(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = l
e:
	if d == 0 {
		e = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = o | -2147483648
	e = d
a:
	return e
c:
	c = 0
	Fn9216(m, l0, c, 8, c, 13, 8836280, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return -1
	}
b:
	return 0
d:
	j = Fn9231(m, l0, l1, l2, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = j
	goto e
}
func Fn9242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, d, b, i, e, j, k, l, f, n, o, c, p int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	d = 0
	base.MemoryFill(m, l1, d, int32(144))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == d {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e == 0 {
		goto a
	}
	j = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	c = j
b:
	p = m.G0
	m.G0 = p + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if f == 0 {
		goto e
	}
	n = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto b
	}
d:
	return 0
e:
	c = -1
	goto b
}
func Fn9277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, g, h, i, d int32
	var e int64
	f = m.G0
	a = f - 32
	m.G0 = a
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l1
	c = Fn9238(m, l0, 8, 0, a+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	Fn9216(m, l0, 8631876, 2, 1, 56, 8631836, 0)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = c
c:
	m.G0 = a + 32
	return d
a:
	return 0
b:
	h = *(*int32)(unsafe.Add(b, uint32(a)+24))
	d = h
	goto c
}
func Fn9278(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a, c, d, h, i, j, e int32
	var f int64
	g = m.G0
	a = g - 32
	m.G0 = a
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	c = 8
	d = Fn9238(m, l0, c, 0, a+c)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	Fn9216(m, l0, 8631876, 2, 1, 56, 8631836, 0)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = d
c:
	m.G0 = a + 32
	return e
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(b, uint32(a)+20))
	e = i
	goto c
}
func Fn9419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, l, e, n int32
	f = *(*int32)(unsafe.Add(a, _consts[84]))
	b = *(*int32)(unsafe.Add(a, uint32(l0+f<<2+132)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = base.I32_div_s(l1-h, int32(28))
	c = *(*int32)(unsafe.Add(a, uint32(g+i*36)+20))
	if c < 0 {
		return 1
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = *(*int32)(unsafe.Add(a, uint32(k+c<<5)+20))
	if d != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(d)+44))
		e = l
	} else {
		e = c
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(j+e*24))))
	return base.B2i32(n&1984 != 0)
}
func Fn9455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, f, c, g, h, e, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d != 0 {
		goto c
	}
d:
	Fn9435(m, 8903246)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9435(m, 8903246)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn9435(m, 8903246)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = d
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 == f {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		b = e
		goto f
	}
	goto d
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[85]))
	if (g-1)&c != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(h) < uint32(c) {
		goto e
	}
	return c
a:
	return 0
}
func Fn9488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, j, c int32
	var d int64
	e = m.G0
	b = e - 16
	m.G0 = b
	d = base.I64_extend_i32_u(l2) + base.I64_extend_i32_u(l1)*base.I64_extend_i32_u(l0)
	if 4294967296 <= uint64(d) {
		goto a
	}
	i = Fn9485(m, base.I32_wrap_i64(d))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = i
c:
	m.G0 = b + 16
	return c
a:
	f = *(*int32)(unsafe.Add(a, _consts[86]))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+164)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	Fn9433(m, g, 9228203, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = 0
		goto c
	}
b:
	return 0
}
func Fn9494(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, b, g, c, i, j, k, d, l, e int32
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	g = Fn27955(m, l0)
	a = m.M
	c = g + 1
	if c == f {
		goto b
	}
	d = Fn9485(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if c == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l0, c)
	e = d
a:
	m.G0 = b + 16
	return e
b:
	i = *(*int32)(unsafe.Add(a, _consts[86]))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+164)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn9433(m, j, 9248412, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		e = f
		goto a
	}
c:
	return 0
}
func Fn9545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, i, e, f, j, k, l, n, o, g, b int32
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	c = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(0 <= i) {
		return 2
	}
a:
	e = 2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 6 < uint32(f) {
		b = e
		goto b
	}
	if f == 1 {
		goto d
	}
e:
	l = Fn11659(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[52]))
	if o != 0 {
		goto f
	}
	g = l
g:
	b = g
b:
	return b
d:
	j = Fn9544(m, 8704188, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j == 0 {
		b = e
		goto b
	}
	goto e
c:
	return 0
f:
	g = 2
	goto g
}
func Fn9546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, e, f, i, j, k, l, n, g, b int32
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(0 <= h) {
		return 2
	}
a:
	e = 2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if 6 < uint32(f) {
		b = e
		goto b
	}
	if f == 1 {
		goto d
	}
e:
	k = Fn11659(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[52]))
	if n != 0 {
		goto f
	}
	g = k
g:
	b = g
b:
	return b
d:
	i = Fn9544(m, 8704188, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if i == 0 {
		b = e
		goto b
	}
	goto e
c:
	return 0
f:
	g = 2
	goto g
}
func Fn9680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, i, j int32
	var k int64
	_ = e
	if l2 == 0 {
		goto a
	}
	e = 25637292
	k = *(*int64)(unsafe.Add(a, _consts[87]))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[87])) = f
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if g&65534 == 64 {
		goto b
	}
	b = 4
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1+b)))
	*(*int32)(unsafe.Add(a, _consts[88])) = h
	i = Fn9681(m, l0, l1, l2, l3, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[87])) = k
	return i
a:
	c = Fn9681(m, l0, l1, 0, l3, l4)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return c
	}
d:
	return 0
b:
	b = 20
	goto c
}
func Fn9783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, g, c, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		Fn9523(m)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return
		}
		return
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if f == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, _consts[90]))
		g = *(*int32)(unsafe.Add(a, _consts[91]))
		c = *(*int32)(unsafe.Add(a, _consts[89]))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		if c&65280 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
	}
	return
}
func Fn9785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, h, i, c, j, k, b, l, n int32
	var o int64
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if f != 0 {
		goto b
	}
c:
	h = 25636600
	i = *(*int32)(unsafe.Add(a, _consts[93]))
	if i == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, _consts[93]))
	if c <= 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[94]))
	k = *(*int32)(unsafe.Add(a, _consts[95]))
	b = j + k*(c-1)
f:
	o = *(*int64)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[92])) = l
	*(*int64)(unsafe.Add(a, _consts[96])) = o
	n = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = n - 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
a:
	Fn9523(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
h:
	return
b:
	Fn11796(m, 25636552)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto h
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[92])) = 0
	goto g
e:
	b = 0
	goto f
}
func Fn9786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, g, c, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		Fn9523(m)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return
		}
		return
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if f == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, _consts[96]))
		g = *(*int32)(unsafe.Add(a, _consts[97]))
		c = *(*int32)(unsafe.Add(a, _consts[92]))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		if c&65280 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
	}
	return
}
func Fn9794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, c, l, d, e, f, n, g, h, i, j, o, p, q int32
	b = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != b {
		goto a
	}
	e = l0 + 48
	f = 9
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n == f {
		goto b
	}
	g = 14
	h = e
	i = f
	j = 1
c:
	Fn9525(m, i, j, 0, g, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	return
a:
	c = 1
	Fn9524(m, c, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = 0
		g = d
		h = 0
		i = b
		j = d
		goto c
	}
d:
	return
}
func Fn9815(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, d, b, h, e, i, c, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h&12582912 == 4194304 {
		goto c
	}
a:
	e = 0
	Fn11869(m, e, 8803603, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	return
b:
	Fn9523(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
d:
	return
c:
	c = b - 48
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
}
func Fn9951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, d, i, j, k, l, n int32
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[98]))
	c = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2<<8 | 4
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h&64 != 0 {
		goto b
	}
	d = 262
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	i = *(*int32)(unsafe.Add(a, _consts[98]))
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, 9120462, 3, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	l = Fn9946(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 32
		return l
	}
a:
	return 0
b:
	d = 6
	goto c
}
func Fn9978(m *base.Module) {
	a := m.M
	var b, c, f, d, g, h, i, e, j int32
	b = *(*int32)(unsafe.Add(a, _consts[52]))
	if b == 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = c
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	d = f - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == c {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h&-1008 != 0 {
		goto b
	}
	Fn11207(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if e == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
a:
	return
c:
	Fn11591(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
d:
	return
}
func Fn10001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, b, g, h, i, d, j, e, k int32
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	b = Fn11844(m, 0, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn9981(m, l0, b, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	e = j - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	if d&128 != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return h
a:
	return 0
c:
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn10002(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, c, q, r, b, s, h, t, f, g, i, j, k, d, l, e int32
	var n, u, o, v, w, x int32
	p = m.G0
	c = p - 16
	m.G0 = c
	q = Fn9981(m, l0, l1, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[100]))
	if b != l0 {
		goto d
	}
	o = b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	v = *(*int32)(unsafe.Add(a, _consts[101]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+116))
	Fn9644(m, o, q, w, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	return
b:
	return
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if s&1 != 0 {
		goto f
	}
	k = l0
g:
	d = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = base.B2i32(d == b)
	if d == b {
		e = l
		goto a
	}
	if d != 0 {
		k = d
		goto g
	}
	e = l
a:
	n = e
h:
	if n == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[100]))
	o = u
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if h == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	f = t
	g = h - 1
j:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = base.B2i32(i == b)
	if i == b {
		e = j
		goto a
	}
	if g != 0 {
		f = f + 4
		g = g - 1
		goto j
	}
	e = j
	goto a
i:
	n = 0
	goto h
}
func Fn10004(m *base.Module, l0 int32) {
	a := m.M
	var r, h, c, b, s, i, t, f, g, j, k, l, d, n, e, o int32
	var u, p, v, w, q, x, y int32
	if l0 == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if r != 8 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if c == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[102]))
	if b != c {
		goto e
	}
	p = h
f:
	Fn9975(m, p)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
d:
	q = 0
	Fn11869(m, q, 8836013, q)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn11796(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
c:
	Fn11865(m, 16, 8646771, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if s&1 != 0 {
		goto g
	}
	l = c
h:
	d = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = base.B2i32(d == b)
	if d == b {
		e = n
		goto b
	}
	if d != 0 {
		l = d
		goto h
	}
	e = n
b:
	o = e
i:
	if o == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = u
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if i == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+288))
	f = t
	g = i - 1
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	k = base.B2i32(j == b)
	if j == b {
		e = k
		goto b
	}
	if g != 0 {
		f = f + 4
		g = g - 1
		goto k
	}
	e = k
	goto b
j:
	o = 0
	goto i
a:
	return
}
func Fn10007(m *base.Module, l0 int32) {
	a := m.M
	var i, j, c, k, b, l, d, n, e, o, f, p, g, h, q int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i == 12 {
		goto b
	}
	c = l0
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if k == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = l - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 26 {
		goto e
	}
	g = b
	h = e
f:
	if h&-1008 != 0 {
		goto a
	}
	Fn11207(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
a:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = j
	goto c
d:
	Fn11795(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
g:
	return
e:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if o&2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	h = p
	goto f
}
func Fn10029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, d, b, g, e, c, h, i, j int32
	var k int64
	f = m.G0
	d = 48
	b = f - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if l0 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = g
	} else {
		e = 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	i = Fn10030(m, b, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	m.G0 = b + 48
	return i
}
func Fn10035(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, b, e, i, f, g, h int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if d == 0 {
		goto a
	}
	a = l0 + 16
	b = d - 1
b:
	e = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	i = *(*int32)(unsafe.Add(c, uint32(int32(uint32(e)>>3)&28)+uint32(_consts[103])))
	f = int32(1) << (uint(e) % 32) & i
	g = 0
	if f == g {
		goto c
	}
	h = 1
	if b != 0 {
		a = a + h
		b = b - h
		goto b
	}
c:
	return base.B2i32(f != g)
a:
	return 1
}
func Fn10046(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, a, g, h, c, d, e, i int32
	f = m.G0
	a = f - 16
	m.G0 = a
	if l1&256 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[52]))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	c = l1 & 15
	if c == 6 {
		goto d
	}
	d = 8880636
e:
	if c == 5 {
		goto f
	}
	e = d
g:
	Fn10045(m, l1, e, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	m.G0 = a + 16
	return
c:
	if l1&512 != 0 {
		goto a
	}
	Fn10003(m, 8741324, 0)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
d:
	d = 8880582
	goto e
f:
	e = 8880658
	goto g
}
func Fn10145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, i, d, e, f, j, k, g, l, n, o, p int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h == 0 {
		goto b
	}
	d = c
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + e
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if j == 0 {
		goto d
	}
	g = f
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11655(m, l0+l, d, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	return p + 28
b:
	Fn10097(m, b, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = 25636024
		goto c
	}
a:
	return 0
d:
	Fn10097(m, e, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 25636024
	goto e
}
func Fn10154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + f
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 4 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 4 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(31 < uint32(d)) {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + j
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = i << (uint(d) % 32)
		return l1 + 28
	}
a:
	k = Fn10153(m, l0, l1, c, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
	return 0
}
func Fn10155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, i, j, e, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 4 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 4 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(31 < uint32(d)) {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + j
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = i << (uint(d) % 32)
		return l1 + 28
	}
a:
	k = Fn10153(m, l0, l1, c, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
	return 0
}
func Fn10156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, i, d, j, k, e, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 4 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(31 < uint32(d)) {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + k
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = j << (uint(d) % 32)
		return l1 + 28
	}
a:
	l = Fn10153(m, l0, l1, c, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
	return 0
}
func Fn10159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, d, i, j, e, k, l int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + f
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 4 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 4 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(31 < uint32(d)) {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + j
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = i >> (uint(d) % 32)
		return l1 + 28
	}
a:
	k = Fn10158(m, l0, l1, c, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
	return 0
}
func Fn10160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, i, j, e, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 4 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 4 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(31 < uint32(d)) {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + j
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = i >> (uint(d) % 32)
		return l1 + 28
	}
a:
	k = Fn10158(m, l0, l1, c, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
	return 0
}
func Fn10161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, i, d, j, k, e, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 4 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 4 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(31 < uint32(d)) {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		e = l0 + k
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(e))) = j >> (uint(d) % 32)
		return l1 + 28
	}
a:
	l = Fn10158(m, l0, l1, c, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
	return 0
}
func Fn10173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, i, j, k, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 4 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 4 {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		d = l0 + k
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(d))) = i | j
		return l1 + 28
	}
a:
	l = Fn10171(m, l0, l1, c, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
	return 0
}
func Fn10177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, i, j, k, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 4 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 4 {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		d = l0 + k
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(d))) = i & j
		return l1 + 28
	}
a:
	l = Fn10175(m, l0, l1, c, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
	return 0
}
func Fn10181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, i, j, k, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 4 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 4 {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		d = l0 + k
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(d))) = i ^ j
		return l1 + 28
	}
a:
	l = Fn10179(m, l0, l1, c, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
	return 0
}
func Fn10190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, i, d, e, f, j, k, g, l, n, o, p int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h == 0 {
		goto b
	}
	d = c
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + e
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if j == 0 {
		goto d
	}
	g = f
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11653(m, l0+l, d, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	return p + 28
b:
	Fn10097(m, b, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = 25636024
		goto c
	}
a:
	return 0
d:
	Fn10097(m, e, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 25636024
	goto e
}
func Fn10202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, i, d, e, f, j, k, g, l, n, o, p int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h == 0 {
		goto b
	}
	d = c
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + e
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if j == 0 {
		goto d
	}
	g = f
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11658(m, l0+l, d, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	return p + 28
b:
	Fn10097(m, b, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = 25636024
		goto c
	}
a:
	return 0
d:
	Fn10097(m, e, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 25636024
	goto e
}
func Fn10406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, g, h, e, i, b, j, k, l int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g == 0 {
		goto a
	}
	e = d
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j == 0 {
		goto c
	}
d:
	Fn10389(m, l0+f, e, b, l1, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	return l + 56
a:
	Fn10097(m, c, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		e = 25636024
		goto b
	}
e:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto d
}
func Fn10944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, b, e, g, h, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	if e&65280 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = h
	Fn11220(m, b, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	return 1
}
func Fn10949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, i, j, k, l, d, e, n, o, p, f int32
	_ = k
	b = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + g
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+68))
	j = base.I32_div_s(l1-i, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	k = 25491588
	l = *(*int32)(unsafe.Add(a, _consts[104]))
	d = l - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == b {
		goto a
	}
b:
	n = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if n == 1 {
		goto c
	}
	f = e
d:
	return f
a:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto b
c:
	o = Fn10119(m, l0, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = o
		goto d
	}
	return 0
}
func Fn10969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, i, d, e, f, j, k, g, l, n, o, p int32
	_ = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h == 0 {
		goto b
	}
	d = c
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + e
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if j == 0 {
		goto d
	}
	g = f
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = Fn11675(m, l0+l, d, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	return p + 28
b:
	Fn10097(m, b, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = 25636024
		goto c
	}
a:
	return 0
d:
	Fn10097(m, e, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 25636024
	goto e
}
func Fn10989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, d, h, i, j, k int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if e == 8 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		c = l0 + f
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(c))) = b
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
		return l1 + 28
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = 0
	Fn11869(m, d, 8433848, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i&6 != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+j)+8)) = 0
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	return k
}
func Fn11076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, c, j, d, e, f int32
	var g int64
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	g = base.I64_extend_i32_s(c) * base.I64_extend_i32_s(d)
	e = base.I32_wrap_i64(g)
	if base.I32_wrap_i64(int64(uint64(g)>>32)) != e>>31 {
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_mul(base.F64_convert_i32_s(c), base.F64_convert_i32_s(d))
		f = 5
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		f = 4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return l1 + 28
}
func Fn11080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == h {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if f != h {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if f == h {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if f != h {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_eq(l, n) != 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_ne(l, n) != 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l0+f)))
	if base.F64_eq(l, n) != 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l0+f)))
	if base.F64_ne(l, n) != 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if f < h {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if h <= f {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if f < h {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h <= f {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if f < h {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if h <= f {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l0+f)))
	if base.F64_lt(l, n) != 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l0+f)))
	if base.F64_lt(l, n) == 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(l, n) != 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(l, n) == 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l0+f)))
	if base.F64_lt(l, n) != 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l0+f)))
	if base.F64_lt(l, n) == 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if f <= h {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if h < f {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if f <= h {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h < f {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if f <= h {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if h < f {
		goto a
	}
	i = 25491588
	j = *(*int32)(unsafe.Add(a, _consts[104]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10119(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l0+f)))
	if base.F64_le(l, n) != 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l0+f)))
	if base.F64_le(l, n) == 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_le(l, n) != 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_le(l, n) == 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l0+f)))
	if base.F64_le(l, n) != 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	var l, n float64
	_ = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*float64)(unsafe.Add(a, uint32(l0+e)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l0+f)))
	if base.F64_le(l, n) == 0 {
		goto a
	}
	g = 25491588
	h = *(*int32)(unsafe.Add(a, _consts[104]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[104])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10119(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11215(m *base.Module) int32 {
	a := m.M
	var e, b, f, g, h, c, d, i, j, k, l int32
	_ = i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[106]))
	g = Fn9569(m, b, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != -1 {
		goto c
	}
	Fn11865(m, 1, 8618952, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11865(m, 1, 8618919, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25491856
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 48
	*(*int32)(unsafe.Add(a, _consts[107])) = c
	d = 0
	i = Fn10001(m, d, d, 8693545, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, l, n, g, b, d, e, o, p, h, i, q, j, r, k int32
	var s int32
	f = m.G0
	c = l2 + 1
	if 32769 <= uint32(c) {
		goto b
	}
	g = f - (l2+16)&-16
	m.G0 = g
	b = g
c:
	if l2 != 0 {
		goto d
	}
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l2))) = uint8(q)
	j = Fn11250(m, l0, b, l2)
	a = m.M
	if j != 0 {
		goto f
	}
	k = 0
g:
	if 32769 <= uint32(c) {
		goto h
	}
a:
	m.G0 = f
	return k
b:
	l = Fn9485(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto c
	}
i:
	return 0
d:
	d = l1
	e = b
j:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[108]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	h = 1
	i = d + h
	if uint32(i) < uint32(l1+l2) {
		d = i
		e = e + h
		goto j
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	k = r
	goto g
h:
	Fn9438(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	goto a
	goto a
}
func Fn11263(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, j, k, b, l, n, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if e&128 != 0 {
		goto c
	}
	if c == 8 {
		goto d
	}
	j = Fn9497(m, c<<4|8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
b:
	if b == 0 {
		goto e
	}
	l = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = b - n<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(d-8))) = -1
	return 0
c:
	f = Fn9436(m, c<<4|8)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		b = f
		goto b
	}
a:
	return 0
d:
	h = Fn9497(m, 136)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = h
	goto b
e:
	return -1
}
func Fn11335(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int64
	var f, g, h, i int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l0)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = h
	return
}
func Fn11778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, e, c, d, f int32
	a = Fn9488(m, 1, l1, l3&-8+24)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1 + l3
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(a))) = 94489280513
	c = a + 16
	if l1 != 0 {
		base.MemoryCopy(m, c, l0, l1)
	} else {
	}
	d = l1 + c
	if l3 != 0 {
		base.MemoryCopy(m, d, l2, l3)
	} else {
	}
	f = 0
	*(*uint8)(unsafe.Add(b, uint32(d+l3))) = uint8(f)
	return a
}
func Fn11790(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = l0 - 4
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(1) << (uint(c) % 32)
	if 8 <= c {
		Fn27978(m, b)
		a = m.M
	} else {
		d = c << 2
		e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109]))) = b
	}
	f = *(*int32)(unsafe.Add(a, _consts[110]))
	if f == l0 {
		*(*int32)(unsafe.Add(a, _consts[110])) = 0
	} else {
	}
	return
}
func Fn11829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, e, h, c, i, f, j, k, l, n int32
	_ = l
	g = m.G0
	b = g - 16
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	e = Fn11253(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if c != 0 {
		goto b
	}
	f = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	j = *(*int32)(unsafe.Add(a, _consts[101]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = Fn11285(m, e, k, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 16
		return e
	}
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	f = 776
	goto c
}
func Fn11831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, d, h, c, i, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn9465(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn11458(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23226080
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	if d&65280 != 0 {
		goto b
	}
c:
	j = Fn11274(m, e-48, 0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
		return b
	}
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	goto c
}
func Fn11832(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, e, j int32
	var c int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9485(m, (f-int32(uint32(g^-1)>>30)&1)<<4+96)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	d = b + 48
	Fn11593(m, d, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	Fn11252(m, b, e, 1104, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return d
	}
a:
	return 0
}
func Fn11839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, d, B, e, p, q, C, D, r, f, b, E, s, h, F, i int32
	var j, G, t, k, H, l, n, I, u, g, v, J, w, x, K, c int32
	var y, L, o, N, z int32
	A = m.G0
	d = A - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = B - 48
	p = 12
	q = d + 8
	C = *(*int32)(unsafe.Add(a, _consts[59]))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = 4
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = *(*int32)(unsafe.Add(a, uint32(C+D*p+r)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = E & r
	if s != 0 {
		goto c
	}
	k = 3
	if uint32(f) <= uint32(b) {
		c = k
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = b
	n = H + b*24 + 8
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if I != 0 {
		g = l
		v = k
		goto b
	}
	u = l + 1
	if f != u {
		l = u
		n = n + 24
		goto d
	}
	c = k
a:
	y = c
e:
	if y != 3 {
		goto f
	}
	z = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	m.G0 = d + 16
	return
b:
	if uint32(f) <= uint32(g) {
		c = v
		goto a
	}
	if s != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = J + g*24
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if x != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(q))) = K
j:
	c = 2
	goto a
c:
	h = 3
	if uint32(f) <= uint32(b) {
		c = h
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = b
	j = F + b<<4 + 8
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if G != 0 {
		g = i
		v = h
		goto b
	}
	t = i + 1
	if f != t {
		i = t
		j = j + 16
		goto k
	}
	c = h
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(d+p))) = x
	y = 1
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = L << 3
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	z = 776
	goto g
}
func Fn11853(m *base.Module) {
	a := m.M
	var d, e, c, b, f, g int32
	d = *(*int32)(unsafe.Add(a, _consts[111]))
	if d == 0 {
		goto b
	}
	c = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(c)
	b = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = b
	*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[115])) = b
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	f = *(*int32)(unsafe.Add(a, _consts[111]))
	Fn12098(m, f, -1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn27763(m, -1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn12031(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, e, g, b int32
	if l0 < 0 {
		return l0
	}
	f = *(*int32)(unsafe.Add(a, _consts[117]))
	if f <= l0 {
		return l0
	}
	c = *(*int32)(unsafe.Add(a, _consts[118]))
	if c == 0 {
		return l0
	}
	d = c + l0*20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= e {
		b = e
	} else {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
		if g != 1 {
			b = l0
		} else {
			*(*int32)(unsafe.Add(a, _consts[64])) = 8
			b = -1
		}
	}
	return b
}
func Fn12047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, d int32
	var g int64
	_ = e
	if l0 != 42 {
		goto a
	}
	b = 0
b:
	if b == 0 {
		goto c
	}
	d = m.Gophper.Proc_kill(m, l0, l1)
	a = m.M
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = d
	return -1
a:
	b = l0
	goto b
c:
	if l1 == 0 {
		goto e
	}
	if 63 <= uint32(l1-1) {
		goto f
	}
	e = 25686040
	g = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, _consts[119])) = g | int64(1)<<(uint(base.I64_extend_i32_u(l1))%64)
	Fn12077(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto g
	}
	c = 0
h:
	return c
e:
	return 0
f:
	*(*int32)(unsafe.Add(a, _consts[64])) = 28
	c = -1
	goto h
g:
	return 0
d:
	return 0
}
func Fn12184(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, b, i, j, k, l, n, o, p, q int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if e&1 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[g].(func(*base.Module, int32))(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto e
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[o].(func(*base.Module, int32))(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = m.G0
	m.G0 = q + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[b].(func(*base.Module, int32))(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.T0[l].(func(*base.Module, int32))(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12333(m *base.Module, l0 int32) {
	a := m.M
	var b, h, q, r, g, c, e, f, s, k, t, u, d, l, n, o int32
	var p, i, j, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+16))
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		g = q - r
		if uint32(g) < 81 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(h)+16))
			e = g - 80
			f = 0
			if c == f {
				d = f
			} else {
				if e == 0 {
					d = f
				} else {
					s = *(*int32)(unsafe.Add(a, uint32(c)+20))
					if s&3 != 0 {
						d = f
					} else {
						k = *(*int32)(unsafe.Add(a, uint32(c)+8))
						if uint32(k) < uint32(e) {
							d = f
						} else {
							*(*int32)(unsafe.Add(a, uint32(c)+8)) = k - e
							t = *(*int32)(unsafe.Add(a, uint32(c)))
							*(*int32)(unsafe.Add(a, uint32(c))) = t + e
							u = *(*int32)(unsafe.Add(a, uint32(c)+12))
							*(*int32)(unsafe.Add(a, uint32(c)+12)) = u - e
							d = e
						}
					}
				}
			}
			if d != 0 {
				l = *(*int32)(unsafe.Add(a, uint32(b)+36))
				n = l + d
				if uint32(n) < uint32(l) {
					o = -1
				} else {
					o = n
				}
				*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
				p = g - d
			} else {
				p = g
			}
			i = *(*int32)(unsafe.Add(a, uint32(h)+16))
			if i == 0 {
			} else {
				if b == 0 {
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(i)))
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + j
					v = *(*int32)(unsafe.Add(a, uint32(i)+8))
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + v
				}
			}
		}
	}
	return
}
func Fn12373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, j, K, h, e, L, N, O, P, Q, R, k, S, T, l, U int32
	var V, n, W, X, Y, Z, o, p, q, r, aa, ab, s, ac, ad, ae int32
	var b, af, t, ag, aJ, aK, aL, aM, aN, aO, ah, u, v, ai, aP, c int32
	var aj, ak, al, i, f, am, an, ao, ap, aq, ar, w, as, at, x, au int32
	var av, y, aw, ax, ay, az, z, A, B, C, aA, aB, D, aC, aD, aE int32
	var d, aF, E, aG, aQ, aR, aS, aT, aU, aV, aH, F, G, aI, aW, g int32
	var H, I int32
	if l0 == 0 {
		goto l
	}
	J = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == J {
		I = J
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if K == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(K)+60))
	if h == 0 {
		goto h
	}
	e = 0
	if h == e {
		c = e
		goto a
	}
	if l1 == 0 {
		c = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if L == 0 {
		c = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	O = base.I32_rotl(N, int32(15))
	P = N ^ 15104
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Q != 0 {
		goto m
	}
	n = P
	W = O
n:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = n * 81
	Z = 7
	o = 5
	p = base.I32_rotl(Y+base.I32_rotl(W+n*9, Z)*o, Z) * o
	q = p ^ Y + base.I32_rotl(p, int32(14))
	r = q ^ p + base.I32_rotl(q, int32(26))
	aa = r ^ q + base.I32_rotl(r, o)
	ab = aa ^ r + base.I32_rotl(aa, int32(24))
	s = L - 1
	ac = ab & s
	ad = X + ac*20
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 0 {
		c = e
		goto a
	}
	b = ad
	af = ae
	t = 0
o:
	if af != ab|-2147483648 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aJ == 0 {
		goto d
	}
	if l1 != ag {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aK != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aL == 0 {
		goto i
	}
d:
	aM = Fn27948(m, ag, l1)
	a = m.M
	if aM != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aN != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aO == 0 {
		goto i
	}
c:
	ah = t + (ac + 1)
	if ah&s != 0 {
		goto p
	}
	u = X
q:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		c = e
		goto a
	}
	ai = t + 1
	if uint32(ai) <= uint32((ah-v)&s) {
		b = u
		af = v
		t = ai
		goto o
	}
	c = e
a:
	if c != 0 {
		H = c
		goto j
	}
h:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if ak == aj {
		I = aj
		goto g
	}
	al = 0
	i = *(*int32)(unsafe.Add(a, uint32(ak)+60))
	if i == al {
		H = al
		goto j
	}
	f = 0
	if i == f {
		g = f
		goto b
	}
	if l1 == 0 {
		g = f
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if am == 0 {
		g = f
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ao = base.I32_rotl(an, int32(15))
	ap = an ^ 15104
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aq != 0 {
		goto r
	}
	y = ap
	aw = ao
s:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = y * 81
	az = 7
	z = 5
	A = base.I32_rotl(ay+base.I32_rotl(aw+y*9, az)*z, az) * z
	B = A ^ ay + base.I32_rotl(A, int32(14))
	C = B ^ A + base.I32_rotl(B, int32(26))
	aA = C ^ B + base.I32_rotl(C, z)
	aB = aA ^ C + base.I32_rotl(aA, int32(24))
	D = am - 1
	aC = aB & D
	aD = ax + aC*20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == 0 {
		g = f
		goto b
	}
	d = aD
	aF = aE
	E = 0
t:
	if aF != aB|-2147483648 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aQ == 0 {
		goto f
	}
	if l1 != aG {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR != 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aS == 0 {
		goto k
	}
f:
	aT = Fn27948(m, aG, l1)
	a = m.M
	if aT != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aV == 0 {
		goto k
	}
e:
	aH = E + (aC + 1)
	if aH&D != 0 {
		goto u
	}
	F = ax
v:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		g = f
		goto b
	}
	aI = E + 1
	if uint32(aI) <= uint32((aH-G)&D) {
		d = F
		aF = G
		E = aI
		goto t
	}
	g = f
b:
	H = g
j:
	I = H
g:
	return I
l:
	return 0
m:
	R = Q
	k = l1 + 1
	S = P
	T = O
w:
	l = (S + R&255) * 9
	U = base.I32_rotl(l+T, int32(7)) * 5
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if V != 0 {
		R = V
		k = k + 1
		S = l
		T = U
		goto w
	}
	n = l
	W = U
	goto n
x:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = aP
	goto a
i:
	goto x
p:
	u = b + 20
	goto q
r:
	ar = aq
	w = l1 + 1
	as = ap
	at = ao
y:
	x = (as + ar&255) * 9
	au = base.I32_rotl(x+at, int32(7)) * 5
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if av != 0 {
		ar = av
		w = w + 1
		as = x
		at = au
		goto y
	}
	y = x
	aw = au
	goto s
z:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = aW
	goto b
k:
	goto z
u:
	F = d + 20
	goto v
}
func Fn12490(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, f, d, a, g, e int32
	if l0 == 0 {
		goto a
	}
	c = 1
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(c) < uint32(f-3) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if d == 0 {
		e = c
		goto b
	}
	a = d
c:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch g {
	case 0:
		goto d
	default:
	case 9, 10, 13, 32:
		goto e
	}
a:
	e = 0
b:
	return e
d:
	return 1
e:
	a = a + 1
	goto c
}
func Fn12510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, f, g, h, i, c, k, j, l, d int32
	e = 0
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	if a <= e {
		goto b
	}
	if 1048575 < uint32(a) {
		d = e
		goto a
	}
	f = 1048576
	g = 1
	h = int32(uint32(a+g) >> (uint(g) % 32))
	if uint32(f-h) < uint32(a) {
		goto c
	}
	i = h + a
d:
	c = i
e:
	k = *(*int32)(unsafe.Add(b, _consts[120]))
	j = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, c+1)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	if j == 0 {
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	d = j
a:
	return d
b:
	c = 80
	goto e
c:
	i = f
	goto d
f:
	return 0
}
func Fn12622(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, g, h, a, i, b, j, k, e, f, l int32
	d = 0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < d {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	a = Fn27955(m, l0)
	c = m.M
	if a < 0 {
		e = d
		goto a
	}
	i = *(*int32)(unsafe.Add(c, _consts[121]))
	b = m.T0[i].(func(*base.Module, int32) int32)(m, a+1)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if b == 0 {
		e = d
		goto a
	}
	if a != 0 {
		goto e
	}
f:
	k = 0
	*(*uint8)(unsafe.Add(c, uint32(a+b))) = uint8(k)
	e = b
a:
	f = e
g:
	l = m.G0
	m.G0 = l + 32
	return f
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 0
	goto g
d:
	return 0
e:
	base.MemoryCopy(m, b, l0, a)
	goto f
}
func Fn12627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.M
	var a, b, c, i, e, f, d, g int32
	if l0 == l1 {
		goto a
	}
	if l2 <= 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	a = l0
	b = l1
	c = l2 - 1
d:
	i = int32(*(*uint8)(unsafe.Add(h, uint32(a))))
	e = int32(*(*uint8)(unsafe.Add(h, uint32(b))))
	f = i - e
	if f != 0 {
		g = f
		goto e
	}
	if c == 0 {
		goto a
	}
	d = 1
	if e != 0 {
		a = a + d
		b = b + d
		c = c - d
		goto d
	}
a:
	g = 0
e:
	return g
b:
	return -1
c:
	return 1
}
func Fn12644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var e, d, a, f, g, c, h int32
	e = m.G0
	d = e - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l5
	a = 0
	f = Fn12205(m, a, a, a, l0, l1, 21, l2, 2, a, a, l3, a, a, a, a, l4, l5)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 0 {
		goto d
	}
e:
	m.G0 = d + 16
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = l2
	goto c
a:
	return
d:
	if l0 != 0 {
		goto f
	}
g:
	c = 0
	Fn12202(m, c, c, c, 21, c)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = 2
	goto g
}
func Fn12687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, d int32
	if l0 == 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l1 & 74000869
	c = l1 & 256
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(c)>>8) == 0)
	if c != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(e)+72)) = 8811
	} else {
	}
	if l1&524288 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+296))
		if b == 0 {
		} else {
			d = 0
			if b == d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
	return
}
func Fn12773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h, i, j, k, l, n int32
	_ = f
	d = 0
	if l0 == d {
		goto b
	}
	c = Fn12612(m, l0, l1, l2, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	b = Fn12743(m, c, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j | 1
	k = Fn12772(m, b, l3, l4, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 <= k {
		goto e
	}
	Fn12751(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
f:
	return d
b:
	return 0
a:
	return 0
c:
	if l1 == 0 {
		goto f
	}
	f = m.T0[l1].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
d:
	Fn12594(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
e:
	return b
}
func Fn12827(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, h, c, i, d, j, e, k, l, n, o int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto j
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[l].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = m.G0
	m.G0 = o + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn12827(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto e
	}
a:
	return
f:
	Fn12827(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto g
h:
	Fn12220(m, d, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto i
j:
	Fn12220(m, e, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12882(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, g, c, h, i, d int32
	var e int64
	f = *(*int32)(unsafe.Add(b, _consts[121]))
	a = m.T0[f].(func(*base.Module, int32) int32)(m, 116)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	base.MemoryFill(m, a, int32(0), int32(116))
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+44)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l0
	*(*int64)(unsafe.Add(b, uint32(a)+52)) = e
	if l0 != 0 {
		goto c
	}
d:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	return a
a:
	return 0
b:
	c = 0
	Fn12202(m, c, c, c, 19, c)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return a
c:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = i
	goto d
}
func Fn12934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, e, d, g, h, i, j, b int32
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 1 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d&64 != 0 {
		goto b
	}
	if d&16777600 != 256 {
		b = c
		goto a
	}
	if d&33554432 != 0 {
		goto c
	}
b:
	g = Fn13097(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	return g
a:
	return b
c:
	i = Fn13096(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	b = i
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch e - 1 {
	case 0:
		b = c
		goto a
	case 1:
		goto c
	default:
	}
	if e != 46 {
		goto b
	}
	b = c
	goto a
d:
	return 0
}
func Fn13166(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, j, h, i, k, d int32
	b = 0
	if l0 == b {
		d = b
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if c <= 0 {
			d = b
		} else {
			e = 1
			f = c - e
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
			g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			if c != e {
				j = *(*int32)(unsafe.Add(a, uint32(g+c<<2-8)))
				h = j
			} else {
				h = b
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
			i = g + f<<2
			k = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = 0
			d = k
		}
	}
	return d
}
func Fn13177(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, d, h, i, j, e int32
	var c int64
	f = *(*int32)(unsafe.Add(a, _consts[121]))
	b = m.T0[f].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = 0
c:
	return e
a:
	return 0
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	d = Fn13172(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[i].(func(*base.Module, int32))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	goto c
d:
	return b
}
func Fn13202(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, e, d, f, g, h, i, j, b int32
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if e == 0 {
		b = a
		goto a
	}
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	switch i - 9 {
	case 0, 4:
		b = a
		goto a
	default:
	}
	j = *(*int32)(unsafe.Add(c, uint32(l1)+24))
	b = j
a:
	return b
b:
	d = *(*int32)(unsafe.Add(c, uint32(e)+4))
	if d == 0 {
		b = a
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(d)+4))
	if 14 < uint32(f) {
		b = a
		goto a
	}
	g = int32(1) << (uint(f) % 32)
	if g&20986|g&11776 == 0 {
		b = a
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(d)+12))
	return h
}
func Fn13322(m *base.Module, l0 int32) {
	a := m.M
	var j, f, b, k, e, c, l, g, h, n, o, p, q, r, s, t int32
	var i, d, u int32
	_ = p
	j = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	f = *(*int32)(unsafe.Add(a, uint32(j)+276))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b != 0 {
		goto c
	}
d:
	if b != 0 {
		goto e
	}
f:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	goto d
e:
	e = b
g:
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	if h == n {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	Fn13960(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	Fn13347(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	i = *(*int32)(unsafe.Add(a, uint32(t)+276))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != 0 {
		goto h
	}
i:
	if d != 0 {
		e = d
		goto g
	}
	goto f
b:
	return
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	goto i
}
func Fn13356(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, h, i, j, k, l, n, d, o, p int32
	_, _ = j, o
	b = Fn14229(m, 23329356)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	j = Fn14230(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	Fn15016(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = b
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = d
	o = Fn14237(m, b, 9, 1, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return 1
	}
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8986388, 30, 8972077)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn13931(m, l0, 80, 524320, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
}
func Fn13377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, i, g, j, k, l, d, n, o, e, p, f, q, r, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if i == 0 {
		c = b
		goto a
	}
	g = l0 + 2708
	j = Fn13701(m, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		c = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if l != 0 {
		c = b
		goto a
	}
	if l1 == 0 {
		goto e
	}
c:
	Fn13929(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 0
	f = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = q + f
	r = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = r + f
	c = f
a:
	return c
b:
	return 0
e:
	d = 0
	if l0 == d {
		e = d
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		e = d
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	e = o
d:
	if e != 0 {
		c = b
		goto a
	}
	goto c
	goto c
}
func Fn13449(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b, n, o int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, c, 8984677, 87)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15841(m, e, 8984677, 88)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn15598(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn15841(m, i, 8984677, 90)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15841(m, k, 8984677, 91)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b != 0 {
		goto d
	}
e:
	Fn16460(m, b, 9051)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15841(m, l0, 8984677, 93)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9050
	goto e
}
func Fn13541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, k, d, l, n, o, p, q, c int32
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		c = b
		goto b
	}
	f = Fn15586(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn13422(m, l0, 262151, f, 0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn15598(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l1
	c = 1
b:
	return c
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8987124, 7788, 8406011)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 20, 394, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn13559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, i, e, f, g, c, j, h, k, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto e
	}
	e = b + 1784
f:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if g != 0 {
		h = g
		goto b
	}
	c = Fn16853(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = c
	if c != 0 {
		h = c
		goto b
	}
	return 0
a:
	return 1
b:
	if l1 == 0 {
		goto a
	}
	k = Fn16841(m, h, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k != 0 {
		goto a
	}
	return 0
d:
	e = d + 216
	goto f
e:
	return 0
c:
	return 0
}
func Fn13562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, i, e, f, g, c, j, h, k, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto e
	}
	e = b + 1784
f:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if g != 0 {
		h = g
		goto b
	}
	c = Fn16853(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = c
	if c != 0 {
		h = c
		goto b
	}
	return 0
a:
	return 1
b:
	if l1 == 0 {
		goto a
	}
	k = Fn16841(m, h, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k != 0 {
		goto a
	}
	return 0
d:
	e = d + 216
	goto f
e:
	return 0
c:
	return 0
}
func Fn13575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, d, k, l, n, o int32
	if l1 == 0 {
		goto b
	}
	c = Fn13670(m, 0, l0, l1, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	n = Fn13572(m, l, l1, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return n
b:
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8987616, 246, 8793457)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 20, 786690, b, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8987616, 252, 8793457)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 20, c, d, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn13656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, g, h, i, b, e, j, k, l, n, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto c
	}
	i = m.G0
	b = i - 16
	m.G0 = b
	e = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn15713(m, j, l1, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	if k <= 0 {
		goto e
	}
	if l2 == 0 {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	c = e
a:
	m.G0 = b + 16
	return c
b:
	f = Fn15492(m, d, l1, l2, 64)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
d:
	return 0
c:
	return 0
e:
	c = 0
	goto a
}
func Fn13708(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var c, t int32
	_, _ = k, r
	b = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < b {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	if d == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	if g == 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, h, i)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	q = *(*int32)(unsafe.Add(a, uint32(p)+48))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, n, o)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 1
a:
	t = m.G0
	m.G0 = t + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn13736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, c, h, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+2504))
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2508))
	c = g + l1
	if uint64(base.I64_extend_i32_u(b)+base.I64_extend_i32_u(l2)) < uint64(base.I64_extend_i32_u(c)) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2508)) = c
	return 1
b:
	Fn14959(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn14960(m, 8979225, 504, 8720589)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn13731(m, l0, 10, 164)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8979225, 513, 8720589)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn13731(m, l0, 10, 164)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
}
func Fn13802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, g, h, i, j, f, k, l, d, n, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if e&4608 == 4096 {
		goto c
	}
	c = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if g != 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if h == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	j = *(*int32)(unsafe.Add(a, uint32(i)+784))
	if (j^int32(uint32(e)>>9))&1 == 0 {
		b = c
		goto a
	}
	f = 1539
d:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn14960(m, 8977024, f, 8528706)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = 0
	Fn13931(m, l0, 40, 104, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = d
a:
	return b
c:
	f = 1530
	goto d
b:
	return 0
}
func Fn13904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, l, b, n, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2132))
	if d != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+2132)) = 0
	return 2
e:
	g = Fn15882(m, l1, 35, 2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
b:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1748, 8484778)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 80, 786691, b, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = b
g:
	return c
c:
	e = Fn13650(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	goto d
a:
	return 0
f:
	i = Fn15882(m, l1, 0, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		c = 1
		goto g
	}
	goto b
	goto b
}
func Fn13916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, b, o int32
	var p int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if c == 0 {
		goto c
	}
	d = Fn15882(m, l1, 41, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn15871(m, l1, 2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	p = int64(*(*int32)(unsafe.Add(a, uint32(l0)+2256)))
	h = Fn15882(m, l1, p, 2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	j = Fn15872(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	return 1
c:
	return 2
b:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8977694, 2282, 8719532)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 80, 786691, b, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
}
func Fn13930(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, c, f, g, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	m.T0[c].(func(*base.Module, int32, int32))(m, f, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 1
	if l1 == -1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	if h == 0 {
		goto a
	}
	Fn13390(m, l0, 2, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if e == 1 {
		goto a
	}
	goto e
c:
	return
}
func Fn14038(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, h, b, d, i, j, k, l, f, a int32
	var g int64
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 == e {
		goto b
	}
	d = -1
	i = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if i&-257 != 10 {
		a = d
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(l0)))
	if 4 < j {
		a = d
		goto a
	}
	k = Fn14030(m, b+8, l0, 10)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		a = d
		goto a
	}
	g = *(*int64)(unsafe.Add(c, uint32(b)+8))
	if uint64(g-2147483648) < 18446744069414584320 {
		goto d
	}
	f = base.I32_wrap_i64(g)
e:
	a = f
a:
	m.G0 = b + 16
	return a
b:
	a = e
	goto a
c:
	return 0
d:
	f = -1
	goto e
}
func Fn14068(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, j, k, c, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch h - 1 {
	case 0, 4:
		c = l0
		goto a
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		c = l0
		goto a
	}
	d = 0
	Fn14129(m, b+12, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = k
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l2 != 0 {
		goto c
	}
	e = 0
d:
	if l1 == 1 {
		goto e
	}
	f = l2
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	m.G0 = b + 16
	return
b:
	return
c:
	e = 255
	goto d
e:
	f = e
	goto f
}
func Fn14070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, r, j, k, d, s, l, t, u, v, n, o, w, x, e int32
	var f, g, y, p, z, A, q, B, C, h, b int32
	c = -1
	if l0 == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != r {
		b = c
		goto a
	}
	switch i - 1 {
	case 0:
		goto d
	default:
	case 4:
		b = 0
		goto a
	case 5:
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	p = g - y
	if p != 0 {
		h = p
		goto b
	}
	if g != 0 {
		goto f
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = B - C
b:
	b = h
a:
	return b
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	return w - x
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = d - s
	if l != 0 {
		goto g
	}
	if d == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+16))
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	v = Fn27942(m, t, u, d)
	a = m.M
	n = v
i:
	o = n
j:
	return o
g:
	n = l
	goto i
h:
	o = 0
	goto j
f:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = Fn27942(m, z, A, g)
	a = m.M
	if q != 0 {
		h = q
		goto b
	}
	goto c
	goto c
}
func Fn14239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, c, j, d, k, l, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l2 < 0 {
		goto b
	}
	d = Fn14240(m, l0, l1, l2, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < d {
		goto c
	}
	e = d
d:
	f = e
e:
	m.G0 = b + 16
	return f
b:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8987039, 323, 8947736)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 32, 524550, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		f = -1
		goto e
	}
a:
	return 0
c:
	e = l
	goto d
}
func Fn14297(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, i, j int32
	if l0 == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if f&2 != 0 {
		goto d
	}
e:
	Fn14433(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, h, 8979957, 153)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	Fn15841(m, b, 8979957, 154)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	return 1
c:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto e
b:
	return 0
}
func Fn14333(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, b, f, g, h, d, i, j, k, a int32
	e = 0
	b = base.I32_div_s(l1, int32(32))
	if l1 < -31 {
		a = e
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+4))
		if f <= b {
			a = e
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(l0)))
			h = *(*int32)(unsafe.Add(c, uint32(g+b<<2)))
			d = l1 - b<<5
			if d == 0 {
				a = h
			} else {
				i = int32(uint32(h) >> (uint(d) % 32))
				j = b + 1
				if f <= j {
					a = i
				} else {
					k = *(*int32)(unsafe.Add(c, uint32(g+j<<2)))
					a = int32(int64(k<<(uint(32-d)%32)) | int64(i))
				}
			}
		}
	}
	return a
}
func Fn14339(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b&2 != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&8 != 0 {
		goto d
	}
	Fn15841(m, c, 8987060, 209)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if g&1 == 0 {
		goto a
	}
	Fn15841(m, l0, 8987060, 231)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15848(m, c, d<<2, 8987060, 205)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto b
	}
c:
	return
}
func Fn14366(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d int32
	if 15359 < l0 {
		a = 256
		goto a
	}
	if 7679 < l0 {
		a = 192
		goto a
	}
	if 3071 < l0 {
		a = 128
		goto a
	}
	if 2047 < l0 {
		a = 112
		goto a
	}
	if l0 < 1024 {
		goto b
	}
	a = 80
a:
	if l1 != -1 {
		goto c
	}
	d = a
d:
	return d
b:
	return 0
c:
	if l1 < 160 {
		goto e
	}
	b = int32(uint32(l1) >> 1)
	if uint32(b) < uint32(a) {
		goto f
	}
	c = a
g:
	d = c
	goto d
e:
	return 0
f:
	c = b
	goto g
}
func Fn14399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, x, y, z, A, c, B, C, D, E, F, G, H, d, o, I int32
	var p, g, J, e, q, f, h, i, r, s, K, L, j, k, l, t int32
	var N, O, n, P, Q, u, v, w int32
	b = 0
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if x+y <= z<<1 {
		goto f
	}
	w = b
g:
	return w
f:
	Fn14317(m, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = Fn14319(m, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		d = b
		goto b
	}
	if l1 == l2 {
		goto h
	}
	E = Fn14414(m, c, l1, l2, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		d = b
		goto b
	}
i:
	G = Fn14400(m, l0, c, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
b:
	if l4 != 0 {
		goto j
	}
c:
	w = d
	goto g
a:
	return 0
h:
	C = Fn14424(m, c, l1, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto i
	}
	d = b
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if o != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	p = I - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	J = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	e = *(*int32)(unsafe.Add(a, uint32(J+p<<2)))
	if uint32(g) <= uint32(e) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	f = g - e
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = q - f
	h = 1
	i = (q - h) & 15
	if f&h == 0 {
		j = f
		k = i
		goto e
	}
	r = 1
	s = f - r
	if i != 0 {
		j = s
		k = i - r
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = L
	j = s
	k = 15
e:
	if g == e+h {
		goto d
	}
	l = k
	t = j
l:
	if l == 0 {
		goto m
	}
	n = l - 1
n:
	if n != 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Q
	u = 15
p:
	v = t - 2
	if v != 0 {
		l = u
		t = v
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = e
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = o - 1
	goto c
m:
	N = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = O
	n = 15
	goto n
o:
	u = n - 1
	goto p
}
func Fn14489(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, e int32
	b = Fn15839(m, 64, 8988670, 101)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	e = 0
c:
	return e
a:
	return 0
b:
	c = Fn15838(m, 20, 8988670, 121)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 17179869184
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 20
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
		d = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
		e = d
		goto c
	}
	Fn15841(m, b, 8988670, 106)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
}
func Fn14511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, i, j, k, c int32
	d = 0
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 9042780
	f = Fn14268(m, l0, 9343068, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 0 {
		c = d
		goto b
	}
	h = Fn14497(m, l0, l1, l2, l3, 23346988)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 9042780
	j = Fn14268(m, l0, 9343088, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = int32(uint32(j^-1) >> 31)
b:
	m.G0 = a + 32
	return c
a:
	return 0
}
func Fn14524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, d, e, f, k, c, l, n, g, o, h int32
	var i, p, q, b, r int64
	_ = l
	j = m.G0
	d = j - 16
	m.G0 = d
	if l0 == 0 {
		e = 8
		f = d + e
		k = m.G0
		c = k - 16
		m.G0 = c
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		i = 1000000000
		l = Fn27713(m, 0, i, c+e)
		a = m.M
		p = *(*int64)(unsafe.Add(a, uint32(c)+8))
		q = base.I64_div_u_s(p, i)
		if f != 0 {
			*(*int64)(unsafe.Add(a, uint32(f))) = q
		} else {
		}
		m.G0 = c + 16
		b = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = b
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = b
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = b
		*(*int64)(unsafe.Add(a, uint32(l1)+16)) = b
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l1))) = b
		r = *(*int64)(unsafe.Add(a, uint32(d+8)))
		n = Fn14514(m, r, l1)
		a = m.M
		if n != 0 {
			g = l1
		} else {
			g = 0
		}
		h = base.B2i32(g != 0)
	} else {
		o = Fn14522(m, l1, l0)
		a = m.M
		h = o
	}
	m.G0 = d + 16
	return h
}
func Fn14571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, i, d, j, k, l, e, n, o, p int32
	b = Fn16732(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = Fn14082(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14084(m, o)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		return 1
	}
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn14960(m, 8986778, 777, 8889407)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 46, 160, c, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
c:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8986778, 782, 8889407)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 46, 524301, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
}
func Fn14581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b, f, g, h, c, i, d, j, k, l, n, e, o, p, q int32
	b = Fn15014(m, l5, 0, l7, l8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = 0
	j = Fn15477(m, b, d, l6, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
	e = d
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15645(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15016(m, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return e
	}
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn14960(m, 8979645, 131, 8419761)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 13, 524294, c, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
c:
	l = Fn14582(m, l0, l1, l2, l3, l4, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
	goto d
}
func Fn14617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, g, E, h, F, q, r, G, s, c, i, H, j, I, t int32
	var u, J, v, w, d, k, K, l, L, x, y, N, z, e, n, O int32
	var o, P, A, B, Q, C, R, S, D, T, f int32
	p = 1
	b = l0
	g = 8673057
c:
	E = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = Fn15801(m, E)
	a = m.M
	F = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	q = Fn15801(m, F)
	a = m.M
	if h != q {
		s = q
		goto d
	}
	r = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if G != 0 {
		b = b + r
		g = g + r
		goto c
	}
	s = h
d:
	if h-s == 0 {
		f = p
		goto a
	}
	c = l0
	i = 8779819
e:
	H = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	j = Fn15801(m, H)
	a = m.M
	I = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	t = Fn15801(m, I)
	a = m.M
	if j != t {
		v = t
		goto f
	}
	u = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if J != 0 {
		c = c + u
		i = i + u
		goto e
	}
	v = j
f:
	if j-v == 0 {
		f = p
		goto a
	}
	w = 0
	d = l0
	k = 8770542
g:
	K = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	l = Fn15801(m, K)
	a = m.M
	L = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	x = Fn15801(m, L)
	a = m.M
	if l != x {
		z = x
		goto h
	}
	y = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if N != 0 {
		d = d + y
		k = k + y
		goto g
	}
	z = l
h:
	if l-z == 0 {
		f = w
		goto a
	}
	e = l0
	n = 8799752
i:
	O = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	o = Fn15801(m, O)
	a = m.M
	P = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	A = Fn15801(m, P)
	a = m.M
	if o != A {
		C = A
		goto j
	}
	B = 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q != 0 {
		e = e + B
		n = n + B
		goto i
	}
	C = o
j:
	if o-C == 0 {
		f = w
		goto a
	}
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn14960(m, 8983943, 201, 8704075)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	D = 0
	Fn14961(m, 14, 122, D, D)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return 1
b:
	return 0
}
func Fn14619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, d, f, g, h, i, j int32
	_, _ = g, i
	e = m.G0
	b = e - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	i = Fn14268(m, l1, 9326497, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	g = Fn14268(m, l1, 9308293, b+16)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
b:
	return
}
func Fn14639(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h int32
	Fn14644(m, 8653266, 9579, 9580)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn14644(m, 8653226, 9585, 9586)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14644(m, 8653239, 9791, 0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn14644(m, 8769016, 9593, 9594)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14644(m, 8520562, 10119, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14644(m, 8694496, 10323, 10324)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = 1
		*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(h)
		return
	}
a:
	return
}
func Fn14708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, d, i, j, k, l, c, n, e, o, p, f, q, r, s int32
	var b, t int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	d = 1
	i = Fn14808(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i != 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		b = d
		goto a
	}
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if e == c {
		b = c
		goto a
	}
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = Fn14684(m, f, q, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = r
a:
	t = m.G0
	m.G0 = t + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn14779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, i, j, b, f, k, g, l, n, d, o, c int32
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn14794(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = base.I32_div_s(i+7, int32(8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		c = e
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if uint32(l2) < uint32(b) {
		c = e
		goto b
	}
	if b < 0 {
		goto d
	}
	k = Fn14352(m, f, l1, b, 0, 1)
	a = m.M
	g = k
e:
	if g != -1 {
		c = b
		goto b
	}
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8972899, 945, 8487981)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 16, 100, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = d
b:
	return c
a:
	return 0
c:
	return b
d:
	g = -1
	goto e
}
func Fn14816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, c, j int32
	if l0 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 407 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if f == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
		goto d
	}
a:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn14960(m, 8987316, 1383, 8534256)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = 0
	Fn14961(m, 16, 786689, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	return 0
c:
	return 0
d:
	if l1 != 0 {
		goto e
	}
f:
	return 1
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	goto f
}
func Fn14918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, i, f, j, k, b, l, n, o, g, p, h, q int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d <= c {
		goto c
	}
	if l0 != 0 {
		h = d
		goto b
	}
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8982417, 494, 8617143)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 60, 786690, g, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	return c
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	return base.B2i32(q == h)
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+40))
	f = i
f:
	j = Fn15787(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn15786(m, j, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b <= 0 {
		goto d
	}
	h = b
	goto b
e:
	f = 0
	goto f
a:
	return 0
}
func Fn14998(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, d, h, i, c, e, f int32
	b = Fn15839(m, 8512, 8986296, 73)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	f = 0
c:
	return f
a:
	return 0
b:
	d = Fn15058(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		c = 1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
		e = b + 320
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		f = c
		goto c
	}
	Fn15841(m, b, 8986296, 78)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
}
func Fn15117(m *base.Module, l0 int32) {
	b := m.M
	var f, a, c, d, g, h int32
	var e int64
	_ = g
	f = m.G0
	a = f - 48
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	d = c | 1
	*(*int32)(unsafe.Add(b, uint32(l0)+92)) = d
	if (c^d)&8192 != 0 {
		goto a
	}
b:
	m.G0 = a + 48
	return
a:
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 2
	*(*int32)(unsafe.Add(b, uint32(a))) = 8507709
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 0
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = e
	g = Fn15063(m, l0, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		goto b
	}
	return
}
func Fn15156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, h, d, i, j, k, l, n, e, b, o int32
	c = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < c {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch h - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		e = c
	}
g:
	b = e
a:
	o = m.G0
	m.G0 = o + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = 1
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = l
	goto g
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[d].(func(*base.Module, int32, int32, int32))(m, l1, l2, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	b = 1
	goto a
h:
	b = 1
	goto a
b:
	return 0
}
func Fn15229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, h, b, i, e, f, j, k, l, n, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		b = d
		goto a
	}
	c = Fn15175(m, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = 8
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = Fn15699(m, b+e, f+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		goto c
	}
	if i != 23381612 {
		goto d
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n + g
	return g
b:
	return 0
c:
	return 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	goto e
}
func Fn15327(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, c, F, R, S, T, U, V, W, X, Y, Z, G, H, d, e int32
	var i, aa, aC, ab, aD, j, aE, I, aF, ac, B, J, aG, k, ad, aH int32
	var K, aI, aJ, l, aK, aL, ae, aM, n, af, aN, ag, aO, aP, o, aQ int32
	var aR, aS, p, aT, aU, ah, aV, q, aW, aX, aY, r, aZ, ai, a0, a1 int32
	var C, a2, a3, a4, a5, b, f, aj, ak, al, am, an, ao, ap, aq, ar int32
	var L, N, g, h, s, as, a6, at, a7, t, a8, O, a9, au, D, P int32
	var ba, u, av, bb, Q, bc, bd, v, be, bf, aw, bg, w, ax, bh, ay int32
	var bi, bj, x, bk, bl, bm, y, bn, bo, az, bp, z, bq, br, bs, A int32
	var bt, aA, bu, bv, E, bw, bx, by, bz, bA, bB, bC int32
	aB = m.G0
	c = aB - 176
	m.G0 = c
	F = c + 96
	Fn15333(m, F, l1+80)
	a = m.M
	Fn15331(m, c+48, l1, F)
	a = m.M
	Fn15331(m, c, l1+40, F)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	H = 19
	d = 25
	e = 26
	i = ((R+(S+(T+(U+(V+(W+(X+(Y+(Z+(G*H+16777216)>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32)+G)>>(uint(d)%32)*H + Z
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	aa = 16
	aC = int32(uint32(i) >> (uint(aa) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(aC)
	ab = 8
	aD = int32(uint32(i) >> (uint(ab) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aD)
	j = Y + i>>(uint(e)%32)
	aE = int32(uint32(j) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(aE)
	I = 6
	aF = int32(uint32(j) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aF)
	ac = 24
	B = 3
	J = 2
	aG = int32(uint32(i)>>(uint(ac)%32))&B | j<<(uint(J)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(aG)
	k = X + j>>(uint(d)%32)
	ad = 13
	aH = int32(uint32(k) >> (uint(ad) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aH)
	K = 5
	aI = int32(uint32(k) >> (uint(K) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(aI)
	aJ = k<<(uint(B)%32) | int32(uint32(j&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(aJ)
	l = W + k>>(uint(e)%32)
	aK = int32(uint32(l) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(aK)
	aL = int32(uint32(l) >> (uint(B) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(aL)
	ae = 21
	aM = l<<(uint(K)%32) | int32(uint32(k&65011712)>>(uint(ae)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(aM)
	n = V + l>>(uint(d)%32)
	af = 18
	aN = int32(uint32(n) >> (uint(af) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aN)
	ag = 10
	aO = int32(uint32(n) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(aO)
	aP = int32(uint32(n) >> (uint(J) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(aP)
	o = U + n>>(uint(e)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(o)
	aQ = n<<(uint(I)%32) | int32(uint32(l&33030144)>>(uint(H)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aQ)
	aR = int32(uint32(o) >> (uint(aa) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(aR)
	aS = int32(uint32(o) >> (uint(ab) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aS)
	p = T + o>>(uint(d)%32)
	aT = int32(uint32(p) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(aT)
	aU = int32(uint32(p) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aU)
	ah = 1
	aV = int32(uint32(o)>>(uint(ac)%32))&ah | p<<(uint(ah)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aV)
	q = S + p>>(uint(e)%32)
	aW = int32(uint32(q) >> (uint(ad) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aW)
	aX = int32(uint32(q) >> (uint(K) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(aX)
	aY = q<<(uint(B)%32) | int32(uint32(p&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aY)
	r = R + q>>(uint(d)%32)
	aZ = int32(uint32(r) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(aZ)
	ai = 4
	a0 = int32(uint32(r) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(a0)
	a1 = r<<(uint(ai)%32) | int32(uint32(q&31457280)>>(uint(ae)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(a1)
	C = G + r>>(uint(e)%32)
	a2 = int32(uint32(C) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(a2)
	a3 = int32(uint32(C) >> (uint(J) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(a3)
	a4 = int32(uint32(C&33292288) >> (uint(af) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(a4)
	a5 = C<<(uint(I)%32) | int32(uint32(r&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(a5)
	b = c + 144
	f = c + 48
	aj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+28))
	al = *(*int32)(unsafe.Add(a, uint32(f)+24))
	am = *(*int32)(unsafe.Add(a, uint32(f)+20))
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+36))
	N = 19
	g = 25
	h = 26
	s = ((aj+(ak+(al+(am+(an+(ao+(ap+(aq+(ar+(L*N+16777216)>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32))>>(uint(g)%32))>>(uint(h)%32)+L)>>(uint(g)%32)*N + ar
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	as = 16
	a6 = int32(uint32(s) >> (uint(as) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(a6)
	at = 8
	a7 = int32(uint32(s) >> (uint(at) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a7)
	t = aq + s>>(uint(h)%32)
	a8 = int32(uint32(t) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(a8)
	O = 6
	a9 = int32(uint32(t) >> (uint(O) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(a9)
	au = 24
	D = 3
	P = 2
	ba = int32(uint32(s)>>(uint(au)%32))&D | t<<(uint(P)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(ba)
	u = ap + t>>(uint(g)%32)
	av = 13
	bb = int32(uint32(u) >> (uint(av) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bb)
	Q = 5
	bc = int32(uint32(u) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bc)
	bd = u<<(uint(D)%32) | int32(uint32(t&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(bd)
	v = ao + u>>(uint(h)%32)
	be = int32(uint32(v) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(be)
	bf = int32(uint32(v) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bf)
	aw = 21
	bg = v<<(uint(Q)%32) | int32(uint32(u&65011712)>>(uint(aw)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bg)
	w = an + v>>(uint(g)%32)
	ax = 18
	bh = int32(uint32(w) >> (uint(ax) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bh)
	ay = 10
	bi = int32(uint32(w) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(bi)
	bj = int32(uint32(w) >> (uint(P) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bj)
	x = am + w>>(uint(h)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(x)
	bk = w<<(uint(O)%32) | int32(uint32(v&33030144)>>(uint(N)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bk)
	bl = int32(uint32(x) >> (uint(as) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bl)
	bm = int32(uint32(x) >> (uint(at) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(bm)
	y = al + x>>(uint(g)%32)
	bn = int32(uint32(y) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bn)
	bo = int32(uint32(y) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bo)
	az = 1
	bp = int32(uint32(x)>>(uint(au)%32))&az | y<<(uint(az)%32)
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bp)
	z = ak + y>>(uint(h)%32)
	bq = int32(uint32(z) >> (uint(av) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bq)
	br = int32(uint32(z) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(br)
	bs = z<<(uint(D)%32) | int32(uint32(y&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(bs)
	A = aj + z>>(uint(g)%32)
	bt = int32(uint32(A) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bt)
	aA = 4
	bu = int32(uint32(A) >> (uint(aA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(bu)
	bv = A<<(uint(aA)%32) | int32(uint32(z&31457280)>>(uint(aw)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(bv)
	E = L + A>>(uint(h)%32)
	bw = int32(uint32(E) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(bw)
	bx = int32(uint32(E) >> (uint(P) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(bx)
	by = int32(uint32(E&33292288) >> (uint(ax) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(by)
	bz = E<<(uint(O)%32) | int32(uint32(A&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	bC = bA ^ bB<<7
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(bC)
	m.G0 = c + 176
	return
}
func Fn15380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, d, e, f, j, k, l, n, o, p, q, r, c, g, s int32
	var t, u, v, w, h int32
	_ = v
	i = m.G0
	b = i - 16
	m.G0 = b
	d = b + 12
	e = b + 4
	if d != 0 {
		goto b
	}
c:
	if e != 0 {
		goto d
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	c = 0
	g = Fn15378(m, n, o, p, r, c, c, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		h = 0
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = Fn15603(m, l0, u, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 1
f:
	m.G0 = b + 16
	return h
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = k
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	goto e
a:
	return 0
}
func Fn15382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, l, n, o, p, y, q, b, c, d, r, s, z, t int32
	var A, u, B, C, e, f, g, v, D, E, w, x, h int32
	i = -2
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		h = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		h = i
		goto b
	}
	l = 9
	n = k + l
	o = j + l
	p = 32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(y)))
	switch q - 1034 {
	case 0:
		b = p
		goto a
	case 1:
		goto c
	default:
	}
	if q == 1087 {
		b = p
		goto a
	}
	b = 57
a:
	c = 0
	if b == c {
		goto d
	}
	if b != 1 {
		goto e
	}
	g = c
	v = c
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o+g))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n+g))))
	w = v | (D ^ E)
g:
	x = w
h:
	h = base.B2i32(x == 0)
b:
	return h
c:
	b = 56
	goto a
d:
	x = 0
	goto h
e:
	d = c
	r = c
i:
	s = o + d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = n + d
	A = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s+u))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	e = r | (z ^ A) | (B ^ C)
	f = d + 2
	if b&-2 != f {
		d = f
		r = e
		goto i
	}
	if b&1 == 0 {
		w = e
		goto g
	}
	g = f
	v = e
	goto f
}
func Fn15413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, d, e, r, h, s, i, c, j, t, u, v, w, k, f int32
	var x, l, g, n, o, p int32
	if l1 == -1 {
		goto c
	}
	b = l1
d:
	d = 56
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if r&1 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = Fn27955(m, h)
	a = m.M
	if s != b {
		goto a
	}
	i = 0
	if b == i {
		goto f
	}
	c = i
g:
	j = h + c
	t = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	u = Fn15801(m, t)
	a = m.M
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0+c))))
	w = Fn15801(m, v)
	a = m.M
	k = u - w
	if k != 0 {
		g = k
		goto b
	}
	f = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x == f {
		g = f
		goto b
	}
	l = c + 1
	if uint32(l) < uint32(b) {
		c = l
		goto g
	}
	g = f
b:
	n = g
h:
	if n == 0 {
		p = e
		goto i
	}
a:
	o = d - 4
	if o != -4 {
		d = o
		goto e
	}
	p = 0
i:
	return p
c:
	q = Fn27955(m, l0)
	a = m.M
	b = q
	goto d
f:
	n = 0
	goto h
}
func Fn15501(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, c, n, o, p, q, r int32
	var s, t, u, v, w int32
	_ = v
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn16069(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn16056(m, b, 1, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn16070(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn16056(m, i, 1, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == c {
		goto b
	}
	o = Fn16069(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn16056(m, o, 32769, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = Fn16070(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn16056(m, t, 32769, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	return
a:
	return
c:
	return
d:
	return
}
func Fn15625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, b, c, e, k, l, n, g, o, h, f int32
	var i, p, q int64
	d = 0
	j = m.G0
	b = j - 80
	m.G0 = b
	if l1 == d {
		f = d
		goto a
	}
	c = b + 32
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	p = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = q
	l = Fn15617(m, l0, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		f = d
		goto a
	}
	g = b + 32
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = base.B2i32(o != -1)
d:
	f = base.B2i32(h != 0)
a:
	m.G0 = b + 80
	return f
b:
	return 0
c:
	h = 0
	goto d
}
func Fn15645(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	Fn15647(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15841(m, c, 8987182, 1237)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15841(m, e, 8987182, 1238)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15461(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15841(m, i, 8987182, 247)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn15598(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn15598(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn14339(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15841(m, l0, 8987182, 251)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	return
}
func Fn15697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, c, g, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto d
	}
e:
	if l1 == 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	c = Fn15855(m, l1, l2, 8977171, 92)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if c != 0 {
		e = l2
		goto b
	}
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	return 1
d:
	if l1 == b {
		goto c
	}
	Fn15841(m, b, 8977171, 88)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
f:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	goto c
a:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	e = d
	goto b
}
func Fn15755(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, i, j, k, l, n, o, d, p, e, a, q, f, g, h int32
	if l0 != 0 {
		goto c
	}
	c = 0
	i = Fn16044(m, 25696244, 10066)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		a = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[125]))
	if k == 0 {
		a = c
		goto a
	}
	l = Fn16044(m, 25696252, 10067)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		a = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[126]))
	if o == 0 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[127]))
	if uint32(d) <= 255 {
		goto d
	}
	e = 0
e:
	a = e
a:
	q = int32(*(*uint8)(unsafe.Add(b, _consts[124])))
	if q&1 != 0 {
		goto f
	}
	f = a
g:
	if a != 0 {
		goto h
	}
	g = f
i:
	h = g
j:
	return h
c:
	h = l0
	goto j
b:
	return 0
d:
	p = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[128])))
	e = p
	goto e
f:
	f = 25696076
	goto g
h:
	g = a
	goto i
}
func Fn15761(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, h, i, j, k, l, n, d, o, e, a, p, f, g int32
	c = 0
	if l0 == c {
		goto c
	}
	h = Fn16044(m, 25696244, 10066)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		a = c
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[125]))
	if j == 0 {
		a = c
		goto a
	}
	k = Fn16044(m, 25696252, 10067)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		a = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[126]))
	if n == 0 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[127]))
	if uint32(d) <= 255 {
		goto d
	}
	e = 0
e:
	a = e
a:
	p = int32(*(*uint8)(unsafe.Add(b, _consts[124])))
	if p&1 != 0 {
		goto f
	}
	f = a
g:
	if a != 0 {
		goto h
	}
	g = f
i:
	return base.B2i32(l0 == g)
c:
	return 1
b:
	return 0
d:
	o = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[128])))
	e = o
	goto e
f:
	f = 25696076
	goto g
h:
	g = a
	goto i
}
func Fn15874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, c int32
	b = 0
	f = m.G0
	d = f - 16
	m.G0 = d
	if l1 == b {
		c = b
		goto a
	}
	if l2 == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	h = g & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = Fn15839(m, 20, 8976472, 110)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		c = b
		goto a
	}
	c = 1
a:
	m.G0 = d + 16
	return c
b:
	return 0
}
func Fn15883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, d, g, h, i, j, e, b int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = 1
	if l1 == 0 {
		b = d
		goto a
	}
	g = Fn15868(m, l0, l1, c+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + l1
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		b = d
		goto a
	}
	if l1 == 0 {
		b = d
		goto a
	}
	base.MemoryFill(m, e, int32(0), l1)
	b = d
a:
	m.G0 = c + 16
	return b
b:
	return 0
c:
	b = 0
	goto a
}
func Fn15884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, d, g, h, i, j, e, b int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = 1
	if l2 == 0 {
		b = d
		goto a
	}
	g = Fn15868(m, l0, l2, c+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + l2
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + l2
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		b = d
		goto a
	}
	if l2 == 0 {
		b = d
		goto a
	}
	base.MemoryCopy(m, e, l1, l2)
	b = d
a:
	m.G0 = c + 16
	return b
b:
	return 0
c:
	b = 0
	goto a
}
func Fn16053(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, e, y, p, b, f, c, z, A, B, d, C, D, E, F int32
	var g, h, q, i, j, k, l, r, s, t, n, u, o, v, G, H int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[129]))
	if e == 0 {
		goto b
	}
	if e == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	p = y
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p <= b {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[129]))
	c = 0
	if f == c {
		d = c
		goto a
	}
	if b < 0 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z <= b {
		d = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+b<<2)))
	d = B
a:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	v = E
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = m.G0
	m.G0 = H + 32
	return v ^ G
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = 0
	if g == h {
		o = h
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q == 0 {
		o = h
		goto c
	}
	i = 0
	j = q
	k = g + 1
	l = 256
i:
	r = j & 223
	s = (int32(uint32(r)>>2) ^ j) & 15
	t = l | base.I32_extend8_s(r)
	n = int32(int64(i<<(uint(s)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(i))>>(uint(base.I64_extend_i32_u(32-s))%64))))) ^ t*t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u != 0 {
		i = n
		j = u
		k = k + 1
		l = l + 256
		goto i
	}
	o = int32(uint32(n)>>16) ^ n
c:
	v = o
	goto h
e:
	p = -1
	goto f
g:
	return 0
}
func Fn16068(m *base.Module) {
	a := m.M
	var d, g, e, b, h, i, j, f, c int32
	d = Fn16041(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = d
	e = 0
	if d == e {
		c = e
		goto b
	}
	b = Fn15732(m, 10204, 10205)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[132])) = b
	if b != 0 {
		c = 1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn16043(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[130])) = f
	c = f
b:
	*(*int32)(unsafe.Add(a, _consts[131])) = c
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10209
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10208
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10206
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10207
	goto d
}
func Fn16112(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, i, j, k, l, d, n, o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = Fn16077(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 365 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = Fn14093(m, o, 23539300)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return p
b:
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8981391, 120, 8968320)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 39, 108, c, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8981391, 124, 8968320)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 39, 104, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
}
func Fn16290(m *base.Module, l0 int32, l1 int32) int32 {
	var a, g, d, h, e, i, j, k, f, l, n, c, o, p, q, r int32
	var b int32
	a = Fn15755(m, l0)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	d = Fn16031(m, 1, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto b
	}
	e = Fn16286(m, l0, l1)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	j = Fn16031(m, 2, a)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
d:
	c = Fn16292(m, a, e, 65536, 420)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn16034(m, 1, a, c)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		b = c
		goto b
	}
	Fn16275(m, c)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	b = 0
b:
	return b
a:
	return 0
e:
	f = 0
	l = Fn15837(m, f, a, 10322)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		b = f
		goto b
	}
	goto d
	goto d
}
func Fn16294(m *base.Module, l0 int32, l1 int32) int32 {
	var a, g, d, h, e, i, j, k, f, l, n, c, o, p, q, r int32
	var b int32
	a = Fn15755(m, l0)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	d = Fn16031(m, 2, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto b
	}
	e = Fn16286(m, l0, l1)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	j = Fn16031(m, 1, a)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
d:
	c = Fn16292(m, a, e, 65536, 420)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn16034(m, 2, a, c)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		b = c
		goto b
	}
	Fn16275(m, c)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	b = 0
b:
	return b
a:
	return 0
e:
	f = 0
	l = Fn15837(m, f, a, 10322)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		b = f
		goto b
	}
	goto d
	goto d
}
func Fn16382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, f, g, h, i, j, k, e, l, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1|d == b {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l2|f == 0 {
		c = b
		goto a
	}
	if l1 != 0 {
		goto c
	}
d:
	if l2 != 0 {
		goto e
	}
b:
	e = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l + e
	c = e
a:
	return c
c:
	Fn14337(m, d)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
		h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h | 4
		goto d
	}
f:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn14337(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l2
	k = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = k | 4
	goto b
	goto b
}
func Fn16434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, f, g, h, b, i, j, e, k, l, n, o, p, c int32
	_, _ = i, o
	d = 0
	f = Fn14344(m, l1, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h | 4
	b = 1
e:
	i = Fn15156(m, l4, 0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = Fn15160(m, l1, l3, l2, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 0 < e {
		goto b
	}
	if e < 0 {
		c = d
		goto c
	}
	l = Fn14429(m, l1, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		b = b + 1
		goto e
	}
	c = d
c:
	return c
a:
	return 0
d:
	return 0
b:
	o = Fn15156(m, l4, 2, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 1
	goto c
	goto b
}
func Fn16537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, b, c, d, i, j, e, k, l, n, f, o int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != 0 {
		goto d
	}
b:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8983790, 483, 8653180)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 34, 148, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
e:
	o = m.G0
	m.G0 = o + 32
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = m.T0[d].(func(*base.Module, int32, int32) int32)(m, b, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		f = l
		goto e
	}
a:
	return 0
}
func Fn16566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var e, f, b, g, a, h, i, j, c, k, l, n, o, p, d int32
	if l2 == 0 {
		goto b
	}
	a = Fn14086(m, 22)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	l = Fn27955(m, l2)
	n = Fn14081(m, a, l2, l)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	Fn14084(m, a)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
e:
	return d
b:
	Fn14959(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8988026, 48, 9095907)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 34, 107, b, b)
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
c:
	Fn14959(m)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8988026, 52, 9095907)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 34, 524301, c, c)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
d:
	d = a
	goto e
}
func Fn16593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, l, n, h, c, e, o, p, q, f, r, s, i, t int32
	var j, u, v, k, w int32
	g = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn16988(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	k = g
e:
	return k
c:
	Fn16987(m, d)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
a:
	return 0
d:
	if b == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	h = n
g:
	if 0 < h {
		goto h
	}
i:
	u = Fn16986(m, d, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 0 {
		goto c
	}
	k = d
	goto e
f:
	h = -1
	goto g
h:
	c = g
j:
	e = 0
	if b == e {
		f = e
		goto b
	}
	if c < 0 {
		f = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o <= c {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p+c<<2)))
	f = q
b:
	r = Fn16954(m, d, f, base.B2i32(c == 0))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	i = c + 1
	if b == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	j = t
l:
	if i < j {
		c = i
		goto j
	}
	goto i
k:
	j = -1
	goto l
}
func Fn16599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, f, c, d, l, n, o, e, p, q, r, s, g, t int32
	var h, u, i int32
	_, _ = p, r
	j = m.G0
	b = j - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l2
	if l1 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = k
d:
	if 0 < f {
		goto e
	}
	i = l2
f:
	m.G0 = b + 96
	return i
c:
	f = -1
	goto d
e:
	c = 0
g:
	d = 0
	if l1 == d {
		e = d
		goto a
	}
	if c < 0 {
		e = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l <= c {
		e = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n+c<<2)))
	e = o
a:
	p = Fn14042(m, b, 80, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = Fn16786(m, 0, b, b+92)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	g = c + 1
	if l1 == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = t
i:
	if g < h {
		c = g
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = u
	goto f
b:
	return 0
h:
	h = -1
	goto i
}
func Fn16688(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, c, i, d, j, f, g, k, l, n, o, p, q, r, e int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = Fn16686(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		e = 0
		goto b
	}
	if l0 != 0 {
		goto c
	}
	d = 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, 0, b+12, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = q
b:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	d = l0 + 8
	goto d
e:
	k = m.T0[g].(func(*base.Module) int32)(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn14112(m, 0, b+12, f, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
	goto b
}
func Fn16791(m *base.Module, l0 int32, l1 int32) int32 {
	var a, g, b, h, c, d, i, j, e, k, f, l int32
	if l1 == 0 {
		goto b
	}
	a = Fn14035(m, l1, 0)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	b = Fn16790(m, a)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		f = b
		goto d
	}
	c = 191
	d = 524322
e:
	Fn14959(m)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8980752, c, 9059826)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 34, d, e, e)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
d:
	Fn14339(m, a)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return f
b:
	return 0
a:
	return 0
c:
	c = 189
	d = 524301
	goto e
}
func Fn16795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, i, j, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn16792(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	d = 1
c:
	m.G0 = b + 16
	return d
a:
	return 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9155146
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 9155195
	Fn14957(m, 4, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	goto c
}
func Fn16814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, j, k, e, f, l, n, g, o, b, p, q, r, c int32
	if l0 == 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = k
e:
	f = 0
	if base.B2i32(l1 < e)&base.B2i32(f <= l1) == f {
		goto f
	}
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	if l1 < 0 {
		c = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p <= l1 {
		c = b
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q+l1<<2)))
	c = r
b:
	return c
c:
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8974970, 59, 8580540)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 11, 786690, d, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
d:
	e = -1
	goto e
f:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8974970, 63, 8580540)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 11, 524550, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn16953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, r, h, k, c, s, i, b, d, t, u, v, e, l, j, w int32
	var n, x, y, z, o, p, q, f int32
	g = Fn16067(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if g == 0 {
		goto d
	}
	h = -1
	if l0 == 0 {
		f = h
		goto a
	}
	k = l2 | l2>>31 + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	i = s
f:
	if i <= k {
		f = h
		goto a
	}
	b = k
g:
	d = 0
	if c == d {
		e = d
		goto b
	}
	if b < 0 {
		e = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t <= b {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u+b<<2)))
	e = v
b:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(l)+12))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = j - w
	if n != 0 {
		goto h
	}
	if j == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	z = Fn27942(m, x, y, j)
	a = m.M
	o = z
j:
	p = o
k:
	if p != 0 {
		goto l
	}
	f = b
a:
	return f
c:
	return 0
d:
	return -2
e:
	i = -1
	goto f
h:
	o = n
	goto j
i:
	p = 0
	goto k
l:
	q = b + 1
	if q < i {
		b = q
		goto g
	}
	f = h
	goto a
}
func Fn16961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	var j, k int64
	b = Fn15101(m, l1, 9201853)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if d&1048832 != 256 {
		goto a
	}
	if l3 != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = e
	j = *(*int64)(unsafe.Add(a, uint32(l0)+188))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l0)+180))
	*(*int64)(unsafe.Add(a, uint32(l2))) = k
	return 1
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	h = Fn14596(m, 23565700, l1, l0, l2, l3, f, g)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return h
	}
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 20
	goto d
}
func Fn17031(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, d, e, i, j, c int32
	a = Fn14133(m, 23565700, l0, l1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a != 0 {
		goto d
	}
b:
	c = 0
c:
	return c
a:
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(a)+216)) = l0
	g = *(*int32)(unsafe.Add(b, uint32(a)+220))
	Fn15841(m, g, 8987835, 144)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(a)+220)) = d
	if l1 == d {
		c = a
		goto c
	}
	e = Fn15852(m, l1, 8987835, 147)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+220)) = e
	if e != 0 {
		c = a
		goto c
	}
	Fn14126(m, a, 23565700)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17275(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, d, h, i int32
	if l0 == 0 {
		goto b
	}
	a = Fn15855(m, l0, 384, 8978565, 78)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+88))
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+92))
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)+96))
	d = Fn15855(m, c, g, 8978565, 82)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = d
	if d != 0 {
		goto e
	}
	Fn15841(m, a, 8978565, 84)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	return 0
a:
	return 0
c:
	return a
d:
	return a
e:
	return a
}
func Fn17389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, f, g, b, h, i, j, k, l, n, o, d, e, p int32
	_ = k
	c = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < c {
		goto c
	}
	b = Fn17538(m, l0, l1, l2, l3, l4, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	n = Fn17390(m, l0, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	d = 0
f:
	e = d
g:
	p = m.G0
	m.G0 = p + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	if b == 0 {
		e = c
		goto g
	}
	goto d
e:
	d = b
	goto f
}
func Fn17391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, f, g, b, h, i, j, k, l, n, o, d, e, p int32
	_ = k
	c = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < c {
		goto c
	}
	b = Fn17541(m, l0, l1, l2, l3, l4, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	n = Fn17390(m, l0, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	d = 0
f:
	e = d
g:
	p = m.G0
	m.G0 = p + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	if b == 0 {
		e = c
		goto g
	}
	goto d
e:
	d = b
	goto f
}
func Fn17394(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, d, h, i int32
	if l0 == 0 {
		goto b
	}
	a = Fn15855(m, l0, 248, 8988881, 83)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+88))
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+92))
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)+96))
	d = Fn15855(m, c, g, 8988881, 86)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = d
	if d != 0 {
		goto e
	}
	Fn15841(m, a, 8988881, 88)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	return 0
a:
	return 0
c:
	return a
d:
	return a
e:
	return a
}
func Fn17400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l1 != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = b
		c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = c
		d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = d
		e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = e
		f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = f
		g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = g
		h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = h
		i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = i
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	return 1
}
func Fn17405(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, d, h, i int32
	if l0 == 0 {
		goto b
	}
	a = Fn15855(m, l0, 704, 8988076, 70)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+88))
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+92))
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(a)+96))
	d = Fn15855(m, c, g, 8988076, 73)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = d
	if d != 0 {
		goto e
	}
	Fn15841(m, a, 8988076, 75)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	return 0
a:
	return 0
c:
	return a
d:
	return a
e:
	return a
}
func Fn17406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, f, g, b, h, i, j, k, l, n, o, d, e, p int32
	_ = k
	c = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < c {
		goto c
	}
	b = Fn17538(m, l0, l1, l2, l3, l4, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+696)) = 1
d:
	n = Fn17407(m, l0, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	d = 0
f:
	e = d
g:
	p = m.G0
	m.G0 = p + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	if b == 0 {
		e = c
		goto g
	}
	goto d
e:
	d = b
	goto f
}
func Fn17408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, f, g, b, h, i, j, k, l, n, o, d, e, p int32
	_ = k
	c = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < c {
		goto c
	}
	b = Fn17541(m, l0, l1, l2, l3, l4, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+696)) = 1
d:
	n = Fn17407(m, l0, l5)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	d = 0
f:
	e = d
g:
	p = m.G0
	m.G0 = p + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	if b == 0 {
		e = c
		goto g
	}
	goto d
e:
	d = b
	goto f
}
func Fn17432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var e, f, b, a, d int32
	e = 0
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f != 0 {
		a = l5
		goto b
	}
	b = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if b == 0 {
		a = l5
		goto b
	}
	if uint32(l5) < uint32(b) {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = l4 + l5 - b
	a = l5 - b
b:
	if uint32(l3) < uint32(a) {
		d = e
		goto c
	}
	if l1 == 0 {
		goto a
	}
	if l1 == l4 {
		goto a
	}
	if a == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, l4, a)
a:
	*(*int32)(unsafe.Add(c, uint32(l2))) = a
	d = 1
c:
	return d
}
func Fn17528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, h, i, f, g, j, k, b, l, c int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	e = 1
	if l5 == d {
		c = e
		goto b
	}
	if uint32(l3) < uint32(l5) {
		goto c
	}
	h = Fn17526(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		c = e
		goto b
	}
	f = 165
	g = 102
d:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8978809, f, 8791811)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, g, b, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = b
b:
	return c
c:
	f = 160
	g = 106
	goto d
a:
	return 0
}
func Fn17550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, b, h, i, j, c, d int32
	if uint32(l2) <= 16 {
		goto b
	}
c:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8979176, 680, 8426605)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn14961(m, 57, 109, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	j = i | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(j)
	c = 0
	d = base.B2i32(l2 == c)
	if d == c {
		goto e
	}
f:
	if d == 0 {
		goto g
	}
h:
	return 1
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l2 == e {
		goto d
	}
	goto c
a:
	return 0
e:
	base.MemoryCopy(m, l0+32, l1, l2)
	goto f
g:
	base.MemoryCopy(m, l0, l1, l2)
	goto h
}
func Fn17551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) {
	a := m.M
	var d, e, b, f, g, h, c int32
	if l5&512 != 0 {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
		e = d | 64
		*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(e)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l4
	b = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = int32(uint32(l3) >> (uint(b) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = int32(uint32(l1) >> (uint(b) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = int32(uint32(l2) >> (uint(b) % 32))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	g = f | int32(uint32(base.I32_wrap_i64(l5))>>(uint(b)%32))&32 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(g)
	if l7 != 0 {
		if l7 == 0 {
			c = 0
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l7)+4))
			c = h
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = c
	} else {
	}
	return
}
func Fn17561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, g, a, d, f, h, i, e int32
	b = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*uint8)(unsafe.Add(c, uint32(a)+15)) = uint8(b)
	*(*uint8)(unsafe.Add(c, uint32(a)+14)) = uint8(b)
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if d&2 == b {
		e = b
		goto a
	}
	if d&4 == 0 {
		goto b
	}
	f = 9
	if d&f == f {
		goto b
	}
	h = Fn17560(m, l0, a+14, l2, a+15, 0)
	c = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	if h == 0 {
		e = b
		goto a
	}
b:
	*(*int32)(unsafe.Add(c, uint32(l2))) = 0
	e = 1
a:
	m.G0 = a + 16
	return e
c:
	return 0
}
func Fn17645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, d, l, h, f, i, n, j, k, c, o, p, q, r, s int32
	var b int32
	g = 0
	base.MemoryFill(m, l0+16, g, int32(76))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	e = l0 + 92
	base.MemoryFill(m, l0+112, int32(0), int32(76))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1009589776
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(e))) = -1167088121787636991
	if l0 == 0 {
		b = g
		goto a
	}
	d = 1
	if l1 == 0 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == 0 {
		b = d
		goto a
	}
	if l1 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		goto b
	}
	f = l1
	i = h
c:
	n = Fn27948(m, 8531833, i)
	a = m.M
	if n == 0 {
		goto d
	}
	j = f + 20
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		f = j
		i = k
		goto c
	}
b:
	c = 0
e:
	if c == 0 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o != 5 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = Fn17638(m, l0, p, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	b = base.B2i32(r != 0)
a:
	return b
d:
	c = f
	goto e
f:
	return 0
}
func Fn17664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, c, e int32
	f = m.G0
	b = f - 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = base.B2i32(uint32(l0) < 9)
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		return 0
	}
	d = 4 - l0
	c = d & (l0 - 8380422) >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = c ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l1))) = e&d | c&(8380421-l0)
	return 1
}
func Fn17879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, c, g, h, d, b, i, j, k, l, n, o, p, q, r int32
	var s, t int32
	_, _, _, _ = i, k, n, p
	e = 0
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+144))
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryFill(m, b, e, int32(200))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = e
	i = Fn17787(m, b, l1, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn17787(m, b, l2, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn17787(m, b, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn17788(m, b, c, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn15884(m, l5, c, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15844(m, c, 32)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = c + 32
		return r
	}
a:
	return 0
}
func Fn17892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, f, c, b, g, h, i, j, k, l int32
	var d int64
	_, _, _, _, _, _ = g, h, i, j, k, l
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+144))
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b))) = 7640891576956012808
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 274877906944
	g = Fn17721(m, b, l1, c)
	a = m.M
	h = Fn17721(m, b, 23647216, 128-c)
	a = m.M
	i = Fn17721(m, b, l2, 22)
	a = m.M
	j = Fn17721(m, b, l3, c)
	a = m.M
	k = Fn17721(m, b, l4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	l = Fn17719(m, l5, b)
	a = m.M
	return 1
}
func Fn17893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, f, c, b, g, h, i, j, k, l, n, o int32
	var d int64
	_, _, _, _, _ = g, h, i, j, o
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+144))
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b))) = 7640891576956012808
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 274877906944
	g = Fn17721(m, b, l1, c)
	a = m.M
	h = Fn17721(m, b, 23647216, 128-c)
	a = m.M
	i = Fn17721(m, b, l2, 22)
	a = m.M
	j = Fn17721(m, b, l3, l4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+144))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = n
	o = Fn17719(m, l5, b)
	a = m.M
	return 1
}
func Fn18151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, d, h, b, i, j, k, e, l, n, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c == 0 {
		goto b
	}
	b = Fn14034(m, c, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = Fn14143(m, b, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14087(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return n
b:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8972491, 518, 8616925)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 221, d, d)
	a = m.M
	h = m.ExcPending
	if h == 0 {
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
	Fn14960(m, 8972491, 522, 8616925)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 160, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn18156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, d, h, b, i, j, k, e, l, n, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if c == 0 {
		goto b
	}
	b = Fn14034(m, c, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = Fn14143(m, b, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14087(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return n
b:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8972491, 496, 8616988)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 220, d, d)
	a = m.M
	h = m.ExcPending
	if h == 0 {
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
	Fn14960(m, 8972491, 500, 8616988)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 160, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn18165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, d, h, b, i, j, k, e, l, n, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if c == 0 {
		goto b
	}
	b = Fn14034(m, c, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = Fn14143(m, b, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14087(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return n
b:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8972491, 634, 8616948)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 221, d, d)
	a = m.M
	h = m.ExcPending
	if h == 0 {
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
	Fn14960(m, 8972491, 638, 8616948)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 160, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn18170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, d, h, b, i, j, k, e, l, n, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c == 0 {
		goto b
	}
	b = Fn14034(m, c, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = Fn14143(m, b, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14087(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return n
b:
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8972491, 612, 8617030)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 220, d, d)
	a = m.M
	h = m.ExcPending
	if h == 0 {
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
	Fn14960(m, 8972491, 616, 8617030)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 160, e, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn18560(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n int32
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15487(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn17071(m, l0+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	Fn15843(m, f, g, 8984244, 73)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn15843(m, i, j, 8984244, 74)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15844(m, l0, 168)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = b
	Fn15841(m, l0, 8984244, 85)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto c
	}
a:
	return
}
func Fn18579(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k int32
	var b int64
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn17068(m, l0+4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, e, f, 8984290, 90)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15843(m, h, i, 8984290, 91)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	Fn15841(m, l0, 8984290, 80)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	return
}
func Fn18588(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i int32
	var b int64
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	Fn17071(m, l0+32)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15841(m, d, 8988538, 131)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15843(m, f, g, 8988538, 133)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	Fn15841(m, l0, 8988538, 143)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
}
func Fn18597(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i int32
	var b int64
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	Fn17071(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15841(m, d, 8984372, 156)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, f, g, 8984372, 157)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	Fn15841(m, l0, 8984372, 167)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
}
func Fn18598(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i int32
	var b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn17071(m, l0+4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15841(m, e, 8984372, 156)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, g, h, 8984372, 157)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
a:
	return
}
func Fn18616(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k int32
	var b int64
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn17071(m, l0+4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, e, f, 8984046, 113)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15843(m, h, i, 8984046, 114)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	Fn15841(m, l0, 8984046, 103)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
a:
	return
}
func Fn18687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var k, l, e, f, n, g, h, a, o, c, i, p, j, d int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	Fn14757(m, k)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if l1 == e {
		d = 1
		goto b
	}
	f = -2
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(b, uint32(n)+16))
	h = 0
	switch g - 713 {
	case 0:
		goto e
	case 1, 4, 5, 6, 7, 9, 11, 12, 15:
		c = h
		goto d
	case 2:
		goto f
	case 3:
		goto g
	case 8:
		goto h
	case 10:
		a = 23374192
		goto a
	case 13:
		goto i
	case 14:
		goto j
	case 16:
		goto k
	case 17:
		goto l
	case 18:
		goto m
	case 19:
		goto n
	case 20:
		goto o
	case 21:
		goto p
	default:
	}
	switch g - 409 {
	case 0:
		goto q
	default:
		c = h
	case 6:
		goto r
	}
d:
	if c == 0 {
		d = f
		goto b
	}
	i = Fn15723(m, c)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = i
	if i == 0 {
		d = f
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+28))
	*(*int32)(unsafe.Add(b, uint32(l1)+28)) = j + 1
	if base.B2i32(0 < j) == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 9100185
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	d = 1
b:
	return d
c:
	return 0
a:
	o = *(*int32)(unsafe.Add(b, uint32(a)))
	c = o
	goto d
g:
	a = 23374304
	goto a
f:
	a = 23374296
	goto a
r:
	a = 23374288
	goto a
e:
	a = 23374280
	goto a
q:
	a = 23374272
	goto a
o:
	a = 23374264
	goto a
m:
	a = 23374256
	goto a
k:
	a = 23374248
	goto a
i:
	a = 23374240
	goto a
h:
	a = 23374232
	goto a
p:
	a = 23374224
	goto a
n:
	a = 23374216
	goto a
l:
	a = 23374208
	goto a
j:
	a = 23374200
	goto a
s:
	return 0
}
func Fn18705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, i, j, d, e, k, f, l, n, c int32
	b = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if g == b {
		c = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15372(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if j != 0 {
		goto c
	}
	d = 9159098
d:
	e = Fn15723(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 9100185
	f = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = f + 1
	if base.B2i32(0 < f) == 0 {
		c = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8192
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = Fn18702(m, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	return c
a:
	return 0
c:
	d = 9162276
	goto d
e:
	return -2
}
func Fn18741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, l, f, n, o, g, p, h, c, q, i, r, j, s int32
	var t, d int32
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 == e {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = l
d:
	n = Fn18742(m, f, b+12, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		d = g
		goto a
	}
	if l0 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = p
f:
	c = Fn15175(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	i = 0
	if c == i {
		d = i
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = r & -61441
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(j)+76))
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = s | 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = t
a:
	m.G0 = b + 16
	return d
c:
	f = 0
	goto d
b:
	return 0
e:
	h = 0
	goto f
}
func Fn18766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, l, f, n, o, g, p, h, c, q, i, r, j, s int32
	var t, d int32
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if l0 == e {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = l
d:
	n = Fn18742(m, f, b+12, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		d = g
		goto a
	}
	if l0 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = p
f:
	c = Fn15175(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	i = 0
	if c == i {
		d = i
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = r & -61441
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(j)+76))
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = s | 4096
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = t
a:
	m.G0 = b + 16
	return d
c:
	f = 0
	goto d
b:
	return 0
e:
	h = 0
	goto f
}
func Fn18910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, h, d, c, i, j, k, l, n, o, e, p, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn18895(m, f, g, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d != 0 {
		goto d
	}
e:
	k = Fn17678(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8976031, 494, 8687454)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 121, e, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
g:
	Fn17675(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
d:
	c = 0
	i = Fn17672(m, b, c, c, l0+8, d, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	goto e
f:
	return b
}
func Fn18945(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, b, g, h, e, i int32
	if l0 != 0 {
		goto b
	}
	d = 0
c:
	b = Fn15838(m, 28, 8975754, 95)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	Fn15841(m, 0, 8975754, 108)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
b:
	if l0 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = f
f:
	d = c
	goto c
e:
	c = 0
	goto f
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = *(*int32)(unsafe.Add(a, _consts[133]))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23698192
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	return b
}
func Fn18955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, d, b, f, g, h, i, j, k int32
	if l0 != 0 {
		goto c
	}
	d = 0
d:
	if l1&5 == 0 {
		goto b
	}
	b = Fn15839(m, 16, 8975754, 658)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = Fn18956(m, b, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, i, 8975754, 734)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15841(m, b, 8975754, 735)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return 0
c:
	if l0 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = e
g:
	d = c
	goto d
f:
	c = 0
	goto g
a:
	return 0
e:
	return b
}
func Fn18965(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, b, g, h, e, i int32
	if l0 != 0 {
		goto b
	}
	d = 0
c:
	b = Fn15838(m, 28, 8975754, 95)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	Fn15841(m, 0, 8975754, 108)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
b:
	if l0 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = f
f:
	d = c
	goto c
e:
	c = 0
	goto f
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = *(*int32)(unsafe.Add(a, _consts[134]))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23698220
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	return b
}
func Fn18966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, d, b, f, g, h, i, j, k int32
	if l0 != 0 {
		goto c
	}
	d = 0
d:
	if l1&5 == 0 {
		goto b
	}
	b = Fn15839(m, 16, 8975754, 658)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	g = Fn18956(m, b, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, i, 8975754, 734)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15841(m, b, 8975754, 735)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return 0
c:
	if l0 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = e
g:
	d = c
	goto d
f:
	c = 0
	goto g
a:
	return 0
e:
	return b
}
func Fn18967(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, b, g, h, e, i int32
	if l0 != 0 {
		goto b
	}
	d = 0
c:
	b = Fn15838(m, 28, 8975754, 95)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	Fn15841(m, 0, 8975754, 108)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
b:
	if l0 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = f
f:
	d = c
	goto c
e:
	c = 0
	goto f
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = *(*int32)(unsafe.Add(a, _consts[133]))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23698248
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	return b
}
func Fn18968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, d, b, f, g, h, i, j, k int32
	if l0 != 0 {
		goto c
	}
	d = 0
d:
	if l1&5 == 0 {
		goto b
	}
	b = Fn15839(m, 16, 8975754, 658)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	g = Fn18956(m, b, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, i, 8975754, 734)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15841(m, b, 8975754, 735)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return 0
c:
	if l0 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = e
g:
	d = c
	goto d
f:
	c = 0
	goto g
a:
	return 0
e:
	return b
}
func Fn18969(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, b, g, h, e, i int32
	if l0 != 0 {
		goto b
	}
	d = 0
c:
	b = Fn15838(m, 28, 8975754, 95)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	Fn15841(m, 0, 8975754, 108)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
b:
	if l0 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = f
f:
	d = c
	goto c
e:
	c = 0
	goto f
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = *(*int32)(unsafe.Add(a, _consts[134]))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23698276
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	return b
}
func Fn18970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, d, b, f, g, h, i, j, k int32
	if l0 != 0 {
		goto c
	}
	d = 0
d:
	if l1&5 == 0 {
		goto b
	}
	b = Fn15839(m, 16, 8975754, 658)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 3
	g = Fn18956(m, b, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, i, 8975754, 734)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15841(m, b, 8975754, 735)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return 0
c:
	if l0 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = e
g:
	d = c
	goto d
f:
	c = 0
	goto g
a:
	return 0
e:
	return b
}
func Fn18971(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, b, g, h, e, i int32
	if l0 != 0 {
		goto b
	}
	d = 0
c:
	b = Fn15838(m, 28, 8975754, 95)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	Fn15841(m, 0, 8975754, 108)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
b:
	if l0 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = f
f:
	d = c
	goto c
e:
	c = 0
	goto f
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = *(*int32)(unsafe.Add(a, _consts[133]))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23698304
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	return b
}
func Fn18972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, d, b, f, g, h, i, j, k int32
	if l0 != 0 {
		goto c
	}
	d = 0
d:
	if l1&5 == 0 {
		goto b
	}
	b = Fn15839(m, 16, 8975754, 658)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	g = Fn18956(m, b, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, i, 8975754, 734)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15841(m, b, 8975754, 735)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return 0
c:
	if l0 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = e
g:
	d = c
	goto d
f:
	c = 0
	goto g
a:
	return 0
e:
	return b
}
func Fn18989(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, c, i, f, g, j, a, k, h, l, b int32
	e = 0
	if l0 == e {
		b = e
		goto a
	}
	if l1&3 == 0 {
		goto c
	}
	c = 0
	i = base.B2i32(l1&2 == c)
	f = *(*int32)(unsafe.Add(d, uint32(l0)+16))
	g = i & base.B2i32(f != c)
	if l1&2 == c {
		a = g
		goto b
	}
	if f == 0 {
		a = g
		goto b
	}
	j = *(*int32)(unsafe.Add(d, uint32(l0)+20))
	a = base.B2i32(j != 0)
b:
	k = base.B2i32(l1&1 == 0)
	h = k & a
	if l1&1 == 0 {
		b = h
		goto a
	}
	if a == 0 {
		b = h
		goto a
	}
	l = *(*int32)(unsafe.Add(d, uint32(l0)+24))
	b = base.B2i32(l != 0)
a:
	return b
c:
	return 1
}
func Fn19098(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, i, j, k, l, n, d int32
	b = Fn15839(m, 1220, 8974021, 171)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	d = 0
c:
	return d
a:
	return 0
b:
	c = Fn15015(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		d = b
		goto c
	}
	Fn15016(m, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn17071(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15844(m, b+32, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15844(m, b+704, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15841(m, b, 8974021, 155)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
}
func Fn19155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, g, d, h, i, f, j, k, l, n, o, e, p, c int32
	b = 0
	g = m.G0
	d = g - 32
	m.G0 = d
	if l0 == b {
		c = b
		goto a
	}
	h = Fn19156(m, l5, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	k = Fn19157(m, l0, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto e
	}
	e = b
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		c = e
		goto a
	}
	c = e
a:
	m.G0 = d + 32
	return c
b:
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.B2i32(j == 1) == 0 {
		c = b
		goto a
	}
	goto d
e:
	n = Fn19133(m, l0, l1, l2, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = n
	goto f
}
func Fn19158(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, d, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 1 {
		return 0
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Fn15844(m, b+28, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15844(m, b+60, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15844(m, b+76, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15844(m, b+96, 48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
	}
c:
	return 1
a:
	return 0
	goto c
}
func Fn19171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, c, h, i, f, j, g, k, l, b, n, o, p, d int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15016(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	f = Fn15015(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if f == 0 {
		d = e
		goto b
	}
	g = c + 16
	k = Fn19184(m, l0, g, 255, l1, l2, l3, l4, l5, l6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		d = e
		goto b
	}
	b = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	o = Fn19184(m, l0, c+127, b, g, n, b, b, b, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = o
b:
	return d
a:
	return 0
}
func Fn19175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, g, d, h, i, f, j, k, l, n, o, e, p, c int32
	b = 0
	g = m.G0
	d = g - 32
	m.G0 = d
	if l0 == b {
		c = b
		goto a
	}
	h = Fn19176(m, l5, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	k = Fn19177(m, l0, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto e
	}
	e = b
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		c = e
		goto a
	}
	c = e
a:
	m.G0 = d + 32
	return c
b:
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.B2i32(j == 1) == 0 {
		c = b
		goto a
	}
	goto d
e:
	n = Fn19133(m, l0, l1, l2, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = n
	goto f
}
func Fn19196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, g, d, h, i, f, j, k, l, n, o, e, p, c int32
	b = 0
	g = m.G0
	d = g - 32
	m.G0 = d
	if l0 == b {
		c = b
		goto a
	}
	h = Fn19197(m, l5, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	k = Fn19198(m, l0, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto e
	}
	e = b
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		c = e
		goto a
	}
	c = e
a:
	m.G0 = d + 32
	return c
b:
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.B2i32(j == 1) == 0 {
		c = b
		goto a
	}
	goto d
e:
	n = Fn19133(m, l0, l1, l2, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = n
	goto f
}
func Fn19261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, g, a, e, h, i, j, f, k, l, d int32
	b = 0
	g = m.G0
	a = g - 80
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b
	if l0 == b {
		d = b
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)+340))
	if e == 0 {
		d = b
		goto a
	}
	if l1 != 0 {
		goto c
	}
	f = 0
d:
	k = Fn19236(m, l0, l1, l2, l3, a+16, f)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
a:
	m.G0 = a + 80
	return d
c:
	h = Fn15025(m, e, a+16, a+12)
	c = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		d = b
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(a)+12))
	f = j
	goto d
b:
	return 0
}
func Fn19328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, g, a, e, h, i, j, f, k, l, d int32
	b = 0
	g = m.G0
	a = g - 80
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b
	if l0 == b {
		d = b
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)+336))
	if e == 0 {
		d = b
		goto a
	}
	if l1 != 0 {
		goto c
	}
	f = 0
d:
	k = Fn19303(m, l0, l1, l2, l3, a+16, f)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = k
a:
	m.G0 = a + 80
	return d
c:
	h = Fn15025(m, e, a+16, a+12)
	c = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		d = b
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(a)+12))
	f = j
	goto d
b:
	return 0
}
func Fn19436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, i, e, j, k int32
	b = Fn15839(m, 168, 8983269, 246)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	Fn15841(m, b, 8983269, 249)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	if l0 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = i
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = -4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	k = j | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(k)
	return b
a:
	return 0
c:
	if l1 == 0 {
		goto g
	}
	c = Fn15852(m, l1, 8983269, 248)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		d = c
		goto b
	}
	goto d
g:
	d = 0
	goto b
e:
	e = 0
	goto f
}
func Fn19452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, g, h, f, i, j, k, l, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if d&1 != 0 {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		c = b
		goto a
	}
	if d&8 == 0 {
		goto c
	}
	j = d & 222
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(j)
	k = Fn15023(m, e, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
a:
	return c
c:
	Fn14959(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn14960(m, 8983269, 847, 8792038)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	f = 0
	Fn14961(m, 57, 240, f, f)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
b:
	return 0
}
func Fn19569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, d, g, h int32
	b = Fn15839(m, 344, 8983556, 124)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = f
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if l1 == 0 {
		goto b
	}
	d = Fn15852(m, l1, 8983556, 130)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d != 0 {
		goto b
	}
	Fn15841(m, b, 8983556, 131)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
c:
	return 0
d:
	c = 0
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+13)) = 3362131
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 32
	return b
}
func Fn19572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, b, j, e, k, d, f, g, l, n, o, p, h, c int32
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn14741(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	return 0
c:
	d = 0
	if uint32(l3) < uint32(e) {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if l5 != f {
		goto e
	}
	g = 0
f:
	if g != 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = Fn19567(m, l4, l5, l1, b+12, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n <= 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = p
	goto d
e:
	g = f
	goto f
}
func Fn19598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, d, j, k, l int32
	_ = k
	c = Fn17066(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	b = Fn15839(m, 48, 8984697, 132)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	Fn19596(m, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn14960(m, 8984697, 161, 8700128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 524345, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn14230(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	return b
}
func Fn19809(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, d, j, k, e, b, f, l, g, n, o, p, h int32
	i = m.G0
	c = i - 32
	m.G0 = c
	d = Fn15839(m, 28, 8984087, 51)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	h = 0
d:
	m.G0 = c + 32
	return h
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	if l0 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = k
f:
	b = c + 12
	f = 9201853
	l = Fn27955(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 8445505
	g = d + 20
	n = Fn17074(m, g, c+12, 0, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
b:
	h = d
	goto d
e:
	e = 0
	goto f
g:
	Fn17071(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l2 - d
	if uint32(c) < uint32(e) {
		b = c
	} else {
		b = e
	}
	if b != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l3)))
		base.MemoryCopy(m, l0+d, f, b)
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = g - b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + b
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = i + b
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	return j & (0 - l2)
}
func Fn19828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l4)))
	if b != 0 {
		goto b
	}
c:
	return 1
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(c+b) {
		goto d
	}
	if b != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + j
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto c
d:
	Fn14959(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14960(m, 8981523, 70, 8994474)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 786691, d, d)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
e:
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	base.MemoryCopy(m, l0+c, h, b)
	goto f
}
func Fn19829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, e, d, g, h, i, j, f int32
	c = l3
	a = l0 + 56
	e = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	d = 14 - e&7
	if uint32(d) <= uint32(l2) {
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+15)) = uint8(c)
		g = int32(uint32(c) >> 8)
		*(*uint8)(unsafe.Add(b, uint32(a)+14)) = uint8(g)
		h = int32(uint32(c) >> 16)
		*(*uint8)(unsafe.Add(b, uint32(a)+13)) = uint8(h)
		i = int32(uint32(c) >> 24)
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(i)
		j = e & 191
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(j)
		if d != 0 {
			base.MemoryCopy(m, l0+57, l1, d)
		} else {
		}
		f = 0
	} else {
		f = -1
	}
	return base.B2i32(f == 0)
}
func Fn19838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, i, j, k, l, n, o, p, q, r, b int32
	var s int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		b = c
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, l4, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = base.B2i32(q != 0)
b:
	s = m.G0
	m.G0 = s + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn19864(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	_, _ = h, j
	b = m.G0
	m.G0 = b - 32
	c = m.G0
	if c < 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
c:
	o = m.G0
	m.G0 = o + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = *(*int32)(unsafe.Add(a, _consts[135]))
	if d != 0 {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[l].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	goto c
d:
	e = *(*int32)(unsafe.Add(a, _consts[136]))
	f = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = 25702016
		i = *(*int32)(unsafe.Add(a, _consts[137]))
		*(*int32)(unsafe.Add(a, _consts[137])) = i - f
		j = 25702052
		k = *(*int32)(unsafe.Add(a, _consts[138]))
		*(*int32)(unsafe.Add(a, _consts[138])) = k - 1
		goto e
	}
f:
	return
}
func Fn19884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d, f, j, k, g, h, i int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	b = l0
	c = l1
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d == f {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[140]))))
	g = j - k
	if g != 0 {
		i = g
		goto a
	}
f:
	h = 1
	b = b + h
	c = c + h
	goto d
a:
	return i
b:
	if l1 != 0 {
		goto g
	}
	e = 0
h:
	i = e
	goto a
g:
	e = -1
	goto h
c:
	return 1
e:
	if d != 0 {
		goto f
	}
	return 0
}
func Fn19893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c, i, j, k int32
	var l int64
	d = m.G0
	b = d - 144
	m.G0 = b
	if l2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[142]))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l1, 6)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.B2i32(j == 0)
c:
	m.G0 = b + 144
	return 0
b:
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l1, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = *(*int64)(unsafe.Add(a, uint32(b)+48))
	c = base.B2i32(h&61440 != 32768) | base.B2i32(0 < l)
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	goto c
a:
	return 0
d:
	c = 0
	goto e
}
func Fn19950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, i, e, j, f, k, g, h, l, n, o, p, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+40))
	e = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, c, 21, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	switch e {
	case 0, 12:
		goto b
	default:
		b = e
	}
a:
	return b
b:
	f = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if k != 0 {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if g == 0 {
		b = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, h, g)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = o
		goto a
	}
c:
	return 0
}
func Fn20060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, c, h, i, b, d int32
	e = l1
a:
	f = Fn20050(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if h <= c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = i + c*20
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(d)
	return c
b:
	return 0
c:
	return 1
}
func Fn20061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, b, i, j int32
	d = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e <= c {
		f = Fn20049(m, l0, d, l2, l3, l4, l5)
		a = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		return f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = h + c*20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(i)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	j = 253
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(j)
	return c
}
func Fn20168(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, b, d, e, l, f, n, o, g, h, i, p int32
	c = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < c {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if 0 <= e {
		goto c
	}
	h = c
d:
	i = h
e:
	p = m.G0
	m.G0 = p + 32
	return i
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = 0
	goto e
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+452))
	f = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	if f != 0 {
		goto g
	}
	g = -1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = g
	h = f
	goto d
f:
	return 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+456))
	g = o + 1
	goto h
}
func Fn20221(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n int32
	_, _ = g, i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto a
	}
b:
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	return
a:
	c = *(*int32)(unsafe.Add(a, _consts[135]))
	if c != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	goto b
c:
	d = *(*int32)(unsafe.Add(a, _consts[136]))
	e = m.T0[d].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		g = 25702016
		h = *(*int32)(unsafe.Add(a, _consts[137]))
		*(*int32)(unsafe.Add(a, _consts[137])) = h - e
		i = 25702052
		j = *(*int32)(unsafe.Add(a, _consts[138]))
		*(*int32)(unsafe.Add(a, _consts[138])) = j - 1
		goto d
	}
e:
	return
}
func Fn20229(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p int32
	_, _, _ = d, j, l
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto b
	}
c:
	f = *(*int32)(unsafe.Add(a, _consts[135]))
	if f != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[o].(func(*base.Module, int32))(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto c
	}
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[136]))
	h = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 25702016
	k = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = k - h
	l = 25702052
	n = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = n - 1
	goto e
}
func Fn20324(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, i, b, j, k, l, n, d, o int32
	var e, f, g int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, uint32(i)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	j = *(*int32)(unsafe.Add(a, _consts[143]))
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if l1 < 0 {
		e = 1000000000
		l = *(*int32)(unsafe.Add(a, uint32(b)+36))
		n = *(*int32)(unsafe.Add(a, uint32(b)+32))
		f = base.I64_div_s(0-base.I64_extend_i32_s(l1)<<10, base.I64_extend_i32_s(l+n))
		if e <= f {
			g = e
		} else {
			g = f
		}
		d = base.I32_wrap_i64(g)
	} else {
		d = l1
	}
	m.T0[j].(func(*base.Module, int32, int32))(m, k, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	return
}
func Fn20353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, f, g, h, i, b, d int32
	e = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f <= c {
		g = Fn20060(m, l0, e, l2, l3, 0)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		return g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = i + c*20
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(d)
	return c
}
func Fn20354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, c, f, g, h, i, b, d int32
	e = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f <= c {
		g = Fn20060(m, l0, e, l2, l3, l4)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		return g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = i + c*20
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(d)
	return c
}
func Fn20395(m *base.Module, l0 int32) int32 {
	d := m.M
	var f, a, b, c, e, g, h, i int32
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+1)))
	a = 1
	b = 7
	c = 9
	e = 15
	g = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	h = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+2)))
	i = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+3)))
	return (int32(uint32(base.I32_extend8_s(f<<(uint(a)%32)))>>(uint(b)%32))&c+f)&e<<8 | (int32(uint32(base.I32_extend8_s(g<<(uint(a)%32)))>>(uint(b)%32))&c+g)&e<<12 | (int32(uint32(base.I32_extend8_s(h<<(uint(a)%32)))>>(uint(b)%32))&c+h)<<4&240 | (int32(uint32(base.I32_extend8_s(i<<(uint(a)%32)))>>(uint(b)%32))&c+i)&e
}
func Fn20492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, d, h, i, j, b, e, f int32
	_ = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g <= c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = j + c*20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 70
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(f)
	return
a:
	d = 0
	h = Fn20060(m, l0, 70, l1, d, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	return
}
func Fn20500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, b, i, e, j, c, k, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(h)+280))
	if d == 0 {
		goto a
	}
	b = d
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 == i {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != 0 {
		b = e
		goto b
	}
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if j&3 != 0 {
		goto a
	}
	c = d
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1+44 == k {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		c = g
		goto e
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto d
f:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	return f
}
func Fn20536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, i, c, d, j, k, l int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+219)))
	if f != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn19933(m, g, l2, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+108))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	k = Fn20477(m, c, 190, d, j, 0, h, -7)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = d
a:
	m.G0 = b + 16
	return
b:
	return
}
func Fn20572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, d, j int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if f&2 != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c = (h + 120) & 255
	if uint32(c) <= 2 {
		goto b
	}
	d = 9072463
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn19917(m, l0, 8527236, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
e:
	m.G0 = b + 16
	return
a:
	Fn19917(m, l0, 8528150, 0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto e
	}
d:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[144])))
	d = i
	goto c
}
func Fn20601(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, d, g, h, i, c, e int32
	_ = g
	if 0 < l1 {
		goto a
	}
b:
	return
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if !(f <= d) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = d + 1
		i = *(*int32)(unsafe.Add(a, uint32(b)+104))
		c = i + d*20
		e = 0
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(c))) = 161
		goto b
	}
	g = Fn20060(m, b, 161, l1, l2, 0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
	return
}
func Fn20701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, i, p, q, r, s, t, u, b, v, d, w, j, e, k int32
	var f, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, l, O, g, P, Q, h, R, S, T, U, V, W, n int32
	_, _ = q, S
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(5 <= uint32(i-54))&base.B2i32(i != 45) != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = Fn20733(m, c, p, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t != 0 {
		n = 1
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = u
a:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = v
k:
	switch d - 139 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto d
	case 29:
		goto m
	case 31:
		goto n
	case 33:
		goto o
	case 38:
		goto e
	case 39:
		goto p
	default:
	}
	if d == 36 {
		goto q
	}
d:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if L&1056 != 0 {
		goto r
	}
	if d == 176 {
		goto s
	}
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	g = O
g:
	h = base.I32_extend8_s(g)
h:
	if h == 66 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = Fn20733(m, c, R, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = Fn20733(m, c, l1, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	n = V
j:
	return n
c:
	return 0
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = Fn20414(m, P, 0)
	a = m.M
	h = base.I32_extend8_s(Q)
	goto h
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J+8)))
	b = K
	goto a
o:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if I != 88 {
		goto d
	}
	goto e
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	G = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<4+8)))
	b = H
	goto a
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B+8)))
	b = C
	goto a
i:
	k = 68
	f = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if f < 0 {
		g = k
		goto g
	}
	x = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	if x <= f {
		g = k
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+f*12)+5)))
	h = base.I32_extend8_s(z)
	goto h
n:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j == 0 {
		goto d
	}
	e = j
	goto i
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = w
	goto i
r:
	N = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = N
	goto a
s:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if l != 176 {
		d = l
		goto k
	}
	goto f
	goto f
}
func Fn20749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, e, l, f, g, n, o, d, h, p, i, q, b int32
	c = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j != 168 {
		b = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k != l {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f)+52)))
	if g != 0 {
		goto c
	}
b:
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(q)
	b = 2
a:
	return b
c:
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	d = n
	h = g
d:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if o == p {
		b = c
		goto a
	}
	i = h - 1
	if i != 0 {
		d = d + 2
		h = i
		goto d
	}
	goto b
	goto b
}
func Fn20816(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, f, i, c, j, k, l int32
	var g, d, e int64
	h = m.G0
	b = h - 16
	m.G0 = b
	f = 8
	Fn19883(m, f, b+f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	g = 0
	d = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if d < g {
		goto c
	}
	e = d
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if j&144 != 0 {
		goto e
	}
	l = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(c))) = e
b:
	m.G0 = b + 16
	return
a:
	return
c:
	e = g - d&9223372036854775807
	goto d
e:
	Fn19920(m, c, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20928(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, d, i, c, j, k, l int32
	e = m.G0
	b = e - 128
	m.G0 = b
	f = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(f)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn20917(m, b, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn20402(m, b, d, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = 74
		*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(j)
		k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
		l = k | 2048
		*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(l)
		m.G0 = b + 128
		return
	}
a:
	return
}
func Fn20950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, d, b, e, f, c, g, h, j, k, l int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto a
	}
b:
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = d - e + 2147418112
	if uint32(l1) < uint32(f) {
		goto c
	}
	c = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	g = e + (c - d)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	h = 10
	j = base.I32_div_u_s(c*9, h)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g - k + h
	Fn20951(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	goto b
c:
	c = l1
	goto d
e:
	return
}
func Fn21210(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var c, d, b int32
	var e, f, g, h, i, j, k, l int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	b = c + l2*d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	f = int64(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	j = int64(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	k = int64(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	return e<<48 | f<<56 | g<<40 | h<<32 | i<<24 | j<<16 | k<<8 + l
}
func Fn21272(m *base.Module, l0 int32) {
	a := m.M
	var d, b, i, j, k, e, f, c, l, n, o, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto e
	}
a:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	return
c:
	b = d
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		b = e
		goto f
	}
	goto d
b:
	return
e:
	c = f
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[n].(func(*base.Module, int32))(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		c = g
		goto g
	}
	goto a
	goto a
}
func Fn21281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, i, j, f, c, g, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) <= uint32(h) {
		goto b
	}
	c = b
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(uint32(g) <= uint32(d)) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = d + c + 16
		*(*int32)(unsafe.Add(a, uint32(l2))) = g - d
		return 1
	}
a:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	return e
b:
	Fn21280(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto a
	}
	c = f
	goto c
d:
	return 0
}
func Fn21282(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, e, f, h, d, i, g, k, j int32
	if l1 == 0 {
		goto a
	}
	c = l1
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == f {
		g = 0
		goto b
	}
	h = e - f
	if uint32(h) < uint32(c) {
		goto d
	}
	d = c
e:
	i = d + f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if i != e {
		g = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	g = d
b:
	Fn21280(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	j = c - g
	if j != 0 {
		c = j
		goto c
	}
a:
	return
d:
	d = h
	goto e
f:
	return
}
func Fn21318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, b, d, h, i, j, k, l, f, n, e int32
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if d == c {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+52))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, l0, 14, b+12, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = l
b:
	m.G0 = b + 16
	return e & 255
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		e = c
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+454)))
	e = n
	goto b
c:
	return 0
}
func Fn21528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, f, l, g, n, o, h, b, p, i, d, q, r, s int32
	var t, u, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	if j&1 != 0 {
		goto d
	}
e:
	g = 0
	n = Fn21785(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if h != 0 {
		goto f
	}
g:
	d = 0
h:
	if d != 0 {
		goto i
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)+216))
	t = Fn21798(m, l0, l1, s, 2, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
b:
	return c
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)+216))
	f = Fn21798(m, l0, l1, k, 1, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	goto e
a:
	return 0
f:
	b = h
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 23802676 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		b = i
		goto j
	}
	goto g
k:
	d = b
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if r == 1 {
		c = g
		goto b
	}
	goto c
	goto c
}
func Fn21561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, I, f, g, J, K, L, h, N, i, j, k, O, l int32
	var n, P, Q, R, o, S, p, q, r, T, s, t, U, V, W, u int32
	var X, v, w, x, Y, y, z, Z, aa, ab, A, ac, B, C, D, ad int32
	var E, F, ae, af, ag, G, ah, H, b int32
	c = 0
	if l0 == l1 {
		goto l
	}
	if l0 == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = 0
	if d == I {
		goto b
	}
	if e == 0 {
		goto b
	}
	f = d
	g = e
	J = I
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	h = J | base.I32_extend8_s(K^L)
	if L == 0 {
		i = h
		goto c
	}
	N = 1
	if K != 0 {
		f = f + N
		g = g + N
		J = h
		goto m
	}
	i = h
c:
	if i != 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = 0
	if j == O {
		goto d
	}
	if k == 0 {
		goto d
	}
	l = j
	n = k
	P = O
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	o = P | base.I32_extend8_s(Q^R)
	if R == 0 {
		p = o
		goto e
	}
	S = 1
	if Q != 0 {
		l = l + S
		n = n + S
		P = o
		goto n
	}
	p = o
e:
	if p != 0 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = 0
	if q == T {
		goto f
	}
	if r == 0 {
		goto f
	}
	s = q
	t = r
	U = T
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	u = U | base.I32_extend8_s(V^W)
	if W == 0 {
		v = u
		goto g
	}
	X = 1
	if V != 0 {
		s = s + X
		t = t + X
		U = u
		goto o
	}
	v = u
g:
	if v != 0 {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = 0
	if w == Y {
		goto h
	}
	if x == 0 {
		goto h
	}
	y = w
	z = x
	Z = Y
p:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	A = Z | base.I32_extend8_s(aa^ab)
	if ab == 0 {
		B = A
		goto i
	}
	ac = 1
	if aa != 0 {
		y = y + ac
		z = z + ac
		Z = A
		goto p
	}
	B = A
i:
	if B != 0 {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = 0
	if C == ad {
		goto j
	}
	if D == 0 {
		goto j
	}
	E = C
	F = D
	ae = ad
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	G = ae | base.I32_extend8_s(af^ag)
	if ag == 0 {
		H = G
		goto k
	}
	ah = 1
	if af != 0 {
		E = E + ah
		F = F + ah
		ae = G
		goto q
	}
	H = G
k:
	b = base.B2i32(H == 0)
a:
	return b
l:
	return 1
b:
	i = base.B2i32(d|e != 0)
	goto c
d:
	p = base.B2i32(j|k != 0)
	goto e
f:
	v = base.B2i32(q|r != 0)
	goto g
h:
	B = base.B2i32(w|x != 0)
	goto i
j:
	H = base.B2i32(C|D != 0)
	goto k
}
func Fn21610(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, n, d, e, b, o, p, q, r, f, g, c, h, s int32
	var i, t int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
	if l0 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if l == 268435457 {
		goto d
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 4 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto a
	}
	b = e
f:
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto g
	}
	if b == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if q == 268435457 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 4 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto b
	}
	c = g
j:
	Fn21610(m, c)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != 0 {
		c = h
		goto j
	}
b:
	s = m.G0
	m.G0 = s + 32
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		b = i
		goto f
	}
a:
	t = m.G0
	m.G0 = t + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = 1
	goto e
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	goto i
}
func Fn21714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l int32
	_ = k
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	b = Fn21473(m, l0, 8394642)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[h].(func(*base.Module, int32))(m, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == -1 {
		goto b
	}
	k = Fn12021(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
b:
	l = m.G0
	m.G0 = l + 32
	return 0
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn21768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, d, c, e, f, p, g, q, r, h, i, j, k, l, n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = l2 - 1
	if d != 0 {
		goto b
	}
	k = l1
c:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(l)
	n = l
d:
	m.G0 = b + 16
	return n
b:
	c = l1
	e = d
a:
	f = Fn22049(m, l0, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	if f != 0 {
		n = f
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 4294967291 < uint32(g) {
		goto a
	}
	q = base.I32_rem_u_s(g, int32(62))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[146]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
	h = 1
	i = c + h
	j = e - h
	if j != 0 {
		c = i
		e = j
		goto a
	}
	k = i
	goto c
e:
	return 0
}
func Fn21786(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, h, i, j, f, c, k, l, g, n, o, b int32
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if d&256 == 0 {
		goto b
	}
	e = 1
	if d&2 != 0 {
		b = e
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1112)+72)))
	if h&1 != 0 {
		b = e
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	if i&2 != 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if j&4 != 0 {
		goto d
	}
e:
	n = Fn21897(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	b = n ^ 1
a:
	return b
b:
	return 0
c:
	return 0
d:
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+212)))
	if c == f {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = base.B2i32(uint32(l) <= uint32(k))
h:
	if g == 0 {
		b = f
		goto a
	}
	goto e
g:
	g = 1
	goto h
f:
	return 0
}
func Fn21841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, i, j, k, l, c, n int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	if l2&1 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if f&8 == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+278)))
	if g&4 != 0 {
		goto a
	}
	Fn21446(m, l0, 3, l3, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b, l2, l3, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
e:
	n = m.G0
	m.G0 = n + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
d:
	c = 23
	goto e
}
func Fn21867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, i, b, j, e, d, f, k, l int32
	g = *(*int32)(unsafe.Add(a, _consts[147]))
	c = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	return 0
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, _consts[148]))
	b = m.T0[i].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if l0 == e {
		goto e
	}
	d = l0
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f != 0 {
		d = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	return l0
e:
	return b
}
func Fn22017(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, ae, d, y, e, f, z, af, ag, ah, A, B, C, D, ai, g int32
	var h, E, i, j, F, aj, ak, al, G, H, I, J, am, k, l, K int32
	var n, o, L, an, ao, ap, N, O, P, Q, aq, p, q, R, r, s int32
	var S, ar, as, at, T, U, V, W, au, t, u, X, v, w, Y, av int32
	var aw, ax, Z, aa, ab, ac, ay, x, ad, b int32
	c = 1
	if l0 == 0 {
		b = c
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ae == 0 {
		b = c
		goto a
	}
	d = 9076920
	if l0 == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y != 0 {
		goto h
	}
	D = d
i:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	g = base.B2i32(ai == 0)
b:
	if g != 0 {
		b = c
		goto a
	}
	h = 9060949
	if l0 == 0 {
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if E != 0 {
		goto k
	}
	J = h
l:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	k = base.B2i32(am == 0)
c:
	if k != 0 {
		goto m
	}
	l = 9016520
	if l0 == 0 {
		goto n
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if K != 0 {
		goto o
	}
	Q = l
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	p = base.B2i32(aq == 0)
d:
	if p != 0 {
		goto q
	}
	q = 9097722
	if l0 == 0 {
		goto r
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if R != 0 {
		goto s
	}
	W = q
t:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	t = base.B2i32(au == 0)
e:
	if t != 0 {
		goto u
	}
	u = 9192201
	if l0 == 0 {
		goto v
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X != 0 {
		goto w
	}
	ac = u
x:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	x = base.B2i32(ay == 0)
f:
	if x != 0 {
		goto y
	}
	ad = -1
z:
	b = ad
a:
	return b
g:
	g = base.B2i32(l0|d == 0)
	goto b
h:
	e = l0 + 1
	f = d
	z = y
A:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[149]))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[149]))))
	if af != ah {
		goto B
	}
	A = 1
	B = f + A
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if C != 0 {
		e = e + A
		f = B
		z = C
		goto A
	}
	D = B
	goto i
B:
	g = 0
	goto b
j:
	k = base.B2i32(l0|h == 0)
	goto c
k:
	i = l0 + 1
	j = h
	F = E
C:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[149]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[149]))))
	if aj != al {
		goto D
	}
	G = 1
	H = j + G
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I != 0 {
		i = i + G
		j = H
		F = I
		goto C
	}
	J = H
	goto l
D:
	k = 0
	goto c
m:
	return 2
n:
	p = base.B2i32(l0|l == 0)
	goto d
o:
	n = l0 + 1
	o = l
	L = K
E:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[149]))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[149]))))
	if an != ap {
		goto F
	}
	N = 1
	O = o + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if P != 0 {
		n = n + N
		o = O
		L = P
		goto E
	}
	Q = O
	goto p
F:
	p = 0
	goto d
q:
	return 44
r:
	t = base.B2i32(l0|q == 0)
	goto e
s:
	r = l0 + 1
	s = q
	S = R
G:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[149]))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[149]))))
	if ar != at {
		goto H
	}
	T = 1
	U = s + T
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if V != 0 {
		r = r + T
		s = U
		S = V
		goto G
	}
	W = U
	goto t
H:
	t = 0
	goto e
u:
	return 42
v:
	x = base.B2i32(l0|u == 0)
	goto f
w:
	v = l0 + 1
	w = u
	Y = X
I:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[149]))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[149]))))
	if av != ax {
		goto J
	}
	Z = 1
	aa = w + Z
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ab != 0 {
		v = v + Z
		w = aa
		Y = ab
		goto I
	}
	ac = aa
	goto x
J:
	x = 0
	goto f
y:
	ad = 43
	goto z
}
func Fn22022(m *base.Module) int32 {
	a := m.M
	var p, q, r, d, e, k, g, s, h, l, i, j, t, n, u, o int32
	var c, f, b, v, w, x int32
	_ = p
	p = Fn13445(m, 64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[150]))
	if r != 0 {
		goto b
	}
	d = 9112233
	e = 0
	Fn27733(m)
	a = m.M
	k = Fn27947(m, d, 61)
	a = m.M
	if d == k {
		goto e
	}
	g = k - d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[151]))))
	if s != 0 {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[152]))
	if h == 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		c = e
		goto a
	}
	i = l
	j = h + 4
f:
	t = Fn27958(m, d, i, g)
	a = m.M
	if t == 0 {
		goto g
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if o != 0 {
		i = o
		j = j + 4
		goto f
	}
	c = e
a:
	f = c
h:
	*(*int32)(unsafe.Add(a, _consts[153])) = f
	if f == 0 {
		goto b
	}
	b = Fn27895(m, f, 9004428)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = b
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 10
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x | 64
b:
	return 1
c:
	return 0
e:
	f = 0
	goto h
j:
	c = n + 1
	goto a
g:
	n = i + g
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if u == 61 {
		goto j
	}
	goto d
	goto d
}
func Fn22027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, i, j, k, l, n, o, d int32
	if l0 != 0 {
		goto c
	}
	k = Fn16288(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		return 2
	}
b:
	n = Fn16295(m, l1, l2&2147483647)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 1 {
		goto d
	}
	d = 0
e:
	return d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto f
	}
g:
	f = Fn16288(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	Fn21447(m, l0, 8511309, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 2
f:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+488)))
	if e&8 != 0 {
		goto b
	}
	goto g
a:
	return 0
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+488)))
	i = h | 8
	*(*uint16)(unsafe.Add(a, uint32(b)+488)) = uint16(i)
	goto b
d:
	d = 2
	goto e
}
func Fn22037(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, b, d, i, e, j, k, l, f, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	h = g & 251
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(h)
	b = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto f
	}
g:
	return
b:
	Fn13466(m, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
		goto c
	}
a:
	return
d:
	Fn13463(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	l = k & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(l)
	goto e
f:
	Fn14260(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto g
}
func Fn22084(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, i, f, c, j, g, k, h, l, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		if l1 != 0 {
			e = 430
		} else {
			e = 350
		}
		b = d + e
		i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		if l1 != 0 {
			f = 694
		} else {
			f = 598
		}
		c = l0 + f
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		g = i&-3 | j&2
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
		k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		h = g&-2 | k&1
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
		l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		n = h&251 | l&4
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	} else {
	}
	return
}
func Fn22101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, d, h, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b) < uint32(l1) {
		return 43
	}
	if l1 == b {
		return 0
	}
	if l1 == 0 {
		if b != 0 {
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			g = 0
			*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(g)
		} else {
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		return c
	}
	if l1 != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		base.MemoryCopy(m, d, d+(b-l1), l1)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(h+l1))) = uint8(e)
	return e
}
func Fn22118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, i, d, e, f, j, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	b = 0
a:
	c = b + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = 32
	if i|d != d {
		goto b
	}
	if b == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	g = 0
d:
	return g
b:
	e = 1
	f = b + e
	if uint32(f) <= uint32(l2) {
		b = f
		goto a
	}
	g = e
	goto d
c:
	return 2
}
func Fn22119(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, d, e, f, h int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	b = 0
a:
	c = b + g
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if int32(1)<<(uint(d)%32)&9217 != 0 {
		goto b
	}
	e = 0
c:
	if e == 0 {
		goto d
	}
	if b == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
f:
	return
b:
	e = base.B2i32(uint32(d) <= 13)
	goto c
d:
	f = b + 1
	if uint32(f) <= uint32(l2) {
		b = f
		goto a
	}
	goto f
e:
	return
}
func Fn22328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, e, f, g, j, d, k, h int32
	var l, n, i, o, p float32
	b = l0
	c = 0
	for {
		e = l2 + c
		l = *(*float32)(unsafe.Add(a, uint32(e)))
		f = l1 + c
		n = *(*float32)(unsafe.Add(a, uint32(f)))
		i = float32(16384.5)
		g = 16384
		j = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(l, n), i)) - g
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(j)
		d = 4
		o = *(*float32)(unsafe.Add(a, uint32(e+d)))
		p = *(*float32)(unsafe.Add(a, uint32(f+d)))
		k = base.I32_trunc_sat_f32_s(base.F32_add(base.F32_mul(o, p), i)) - g
		*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(k)
		h = c + 8
		if h != 256 {
			b = b + d
			c = h
			continue
		}
		break
		break
	}
	return
}
func Fn22385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, c, g, h, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if f == 0 {
		goto b
	}
c:
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15041
	goto c
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto e
	}
	return
}
func Fn22387(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, c, g, h, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if f == 0 {
		goto b
	}
c:
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15043
	goto c
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto e
	}
	return
}
func Fn22389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, c, g, h, i int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if f == 0 {
		goto b
	}
c:
	i = m.G0
	m.G0 = i + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15045
	goto c
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto e
	}
	return
}
func Fn22818(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, f, b float64
	var g, h, i, j, k, l, d, e, n, o int32
	c = float64(0)
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < g {
		b = c
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if h&1 == 0 {
		goto b
	}
c:
	f = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	b = f
a:
	return b
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+124))
	m.T0[j].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < l {
		b = c
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if d&20 == 4 {
		goto e
	}
	e = -12
f:
	n = e&d | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < o {
		b = c
		goto a
	}
	goto c
d:
	return float64(0)
e:
	e = -10
	goto f
}
func Fn22880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, g, b, h, c, i, j, k, l, n, d, o, p, q, r, s int32
	var f int32
	_, _, _ = l, p, r
	e = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h <= e {
		goto c
	}
	f = e
d:
	m.G0 = b + 48
	return f
c:
	c = Fn25525(m, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+44))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = Fn25405(m, 256)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
b:
	r = Fn25523(m, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = d
		goto d
	}
a:
	return 0
e:
	p = Fn23249(m, d, c, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	b := m.M
	var c, d, e, f, g, h, i, o, p, q, r int32
	var j, a, k, s, l, t, n int64
	if 0 <= l2 {
		c = 13
		d = base.I32_div_u_s(l2, c)
		i = l2 - d*c
		j = base.I64_extend_i32_u(d)
	} else {
		e = -1
		f = l2 ^ e
		g = 13
		h = base.I32_div_u_s(f, g)
		i = h*g - f + 12
		j = base.I64_extend_i32_s(h ^ e)
	}
	a = j + base.I64_extend_i32_s(l1)
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+228))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	k = 4
	if 0 <= a {
		s = base.I64_div_s(a, k)
		n = s
	} else {
		l = 1
		t = base.I64_div_s(a+l, k)
		n = t - l
	}
	return base.I64_extend_i32_u(i*30) + a*365 + base.I64_extend_i32_s(q) + n - 1
}
func Fn22960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, i, j, k int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = Fn25405(m, 20)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn23442(m, l0, l1, 0, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23890316
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn22965(m, c, b+12, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn23442(m, l0, l1, g, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	goto c
}
func Fn23056(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, c, e, f, j, k, g, h, l int32
	d = l1
	i = m.G0
	b = i - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	e = 0
	f = base.B2i32(d == e)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+448)))
	if j == e {
		goto b
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+97)) = uint8(d)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+452)) = f
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+448)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	Fn23046(m, l0, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
a:
	m.G0 = b + 16
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if k == f {
		goto a
	}
	goto c
d:
	return
}
func Fn23078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, d, f, g, h, i, j, k, l int32
	e = m.G0
	b = e - 16
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+744))
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23046(m, l0, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[g].(func(*base.Module, int32))(m, d)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto e
	}
b:
	return
}
func Fn23081(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, d, f, g, h, i, j, k, l int32
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c != 0 {
		goto c
	}
	if l1 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23046(m, l0, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[g].(func(*base.Module, int32))(m, d)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto e
	}
b:
	return
}
func Fn23150(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l, n, o, p, q int32
	_, _ = i, o
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23894076
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if b != 0 {
		goto d
	}
e:
	i = Fn26647(m, l0+72)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if c != 0 {
		goto f
	}
b:
	o = Fn26647(m, l0+4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = m.G0
	m.G0 = q + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto e
	}
a:
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, r, s, t, u, b, c, v, h, w, x, i, j, d, y, z int32
	var k, l, e, A, B, C, n, o, p, q, f int32
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r <= g {
		goto h
	}
i:
	s = Fn25541(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		f = g
		goto a
	}
	b = s
e:
	c = Fn25541(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	h = 9355702
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch w {
	case 0:
		d = h
		goto b
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return f
h:
	switch l1 {
	case 0:
		goto m
	case 1:
		b = l0 + 40
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto i
m:
	b = l0 + 4
	goto e
d:
	return 0
n:
	if A == 0 {
		f = 8454269
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch B {
	case 0:
		p = 9355702
		goto f
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = Fn27948(m, d, e)
	a = m.M
	goto n
q:
	e = b + 19
	goto c
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch y {
	case 0:
		e = h
		goto c
	case 1:
		goto q
	case 2:
		goto r
	default:
		goto l
	}
j:
	d = c + 19
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if i != 0 {
		goto s
	}
	j = 9355702
t:
	d = j
	goto b
s:
	j = i
	goto t
r:
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if k != 0 {
		goto u
	}
	l = 9355702
v:
	e = l
	goto c
u:
	l = k
	goto v
g:
	f = q
	goto a
f:
	q = p
	goto g
o:
	p = b + 19
	goto f
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if n != 0 {
		goto w
	}
	o = 9355702
x:
	q = o
	goto g
w:
	o = n
	goto x
}
func Fn23222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, i, j, e, b, c, f, k, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if d <= 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j != 0 {
		goto b
	}
	e = l0 + 84
c:
	b = h + e
	c = d - 1
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = base.B2i32(l1&255 == f)
	if l1&255 == f {
		goto e
	}
	g = 1
	if c != 0 {
		b = b + g
		c = c - g
		goto d
	}
e:
	return k
a:
	return 0
b:
	e = i
	goto c
}
func Fn23250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, c, i, j, k, l int32
	d = Fn24702(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn25519(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = Fn22804(m, l0, d, f, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+248)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(b))) = 23896028
	Fn22825(m, b, 0, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn22825(m, b, 1, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn22825(m, b, 2, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn22825(m, b, 5, l3)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return b
	}
a:
	return 0
}
func Fn23284(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var i, z, j, A, r, k, B, b, C, D, c, E, s, F, l, d int32
	var G, t, H, e, f, I, u, J, n, g, K, v, L, h, w, x int32
	var y, o, p int32
	var q float64
	i = 0
	z = m.G0
	j = z - 16
	m.G0 = j
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < A {
		p = i
	} else {
		q = base.F64_floor(base.F64_div(l0, float64(8.64e+07)))
		if base.F64_gt(q, float64(2.147483647e+09))|base.F64_lt(q, float64(-2.147483648e+09)) != 0 {
			*(*int32)(unsafe.Add(a, uint32(l1))) = 1
			p = i
		} else {
			r = base.I32_trunc_sat_f64_s(q)
			k = 0
			B = m.G0
			b = B - 16
			m.G0 = b
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
			C = *(*int32)(unsafe.Add(a, uint32(l1)))
			if k < C {
				o = k
			} else {
				D = Fn25721(m, r, 719162, b+12)
				a = m.M
				if D != 0 {
					*(*int32)(unsafe.Add(a, uint32(l1))) = 1
					o = k
				} else {
					c = *(*int32)(unsafe.Add(a, uint32(b)+12))
					if 0 <= c {
						E = base.I32_div_u_s(c, int32(146097))
						l = E
					} else {
						s = -1
						F = base.I32_div_u_s(c^s, int32(146097))
						l = F ^ s
					}
					d = l*-146097 + c
					if 0 <= d {
						G = base.I32_div_u_s(d, int32(36524))
						e = G
					} else {
						t = -1
						H = base.I32_div_u_s(d^t, int32(36524))
						e = H ^ t
					}
					f = e*-36524 + d
					if 0 <= f {
						I = base.I32_div_u_s(f, int32(1461))
						n = I
					} else {
						u = -1
						J = base.I32_div_u_s(f^u, int32(1461))
						n = J ^ u
					}
					g = n*-1461 + f
					if 0 <= g {
						K = base.I32_div_u_s(g, int32(365))
						h = K
					} else {
						v = -1
						L = base.I32_div_u_s(g^v, int32(365))
						h = L ^ v
					}
					w = 4
					x = base.B2i32(e != w) & base.B2i32(h != w)
					if x != 0 {
						y = h*65171 + g + 1
					} else {
						y = 366
					}
					*(*uint16)(unsafe.Add(a, uint32(j+14))) = uint16(y)
					o = e*100 + l*400 + n<<2 + h + x
				}
			}
			m.G0 = b + 16
			p = o
		}
	}
	m.G0 = j + 16
	return p
}
func Fn23355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var h, i, j, k, b, l, n, o, p, q, c int32
	var d, e, f, g int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+228))
	d = m.T0[i].(func(*base.Module, int32, int32, int32) int64)(m, l0, l1, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < k {
		goto b
	}
	if 0 < l2 {
		goto c
	}
	g = d
d:
	return g
a:
	return 0
b:
	return 0
c:
	e = d
	b = 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+164))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, b, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < q {
		goto f
	}
	f = e + base.I64_extend_i32_s(o)
	c = b + 1
	if l2 != c {
		e = f
		b = c
		goto e
	}
	g = f
	goto d
f:
	return 0
}
func Fn23402(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h, i, j, k, l, n, o int32
	_, _ = i, k
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23902484
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto c
	}
d:
	o = m.G0
	m.G0 = o + 32
	return l0
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if c != 0 {
		goto e
	}
f:
	i = Fn25953(m, b+72)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn25953(m, b+4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn24872(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[g].(func(*base.Module, int32))(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto f
	}
a:
	return 0
}
func Fn23437(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, c, j int32
	b = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	if b == -1 {
		return 9355702
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(d)+52))
		if e != 0 {
			f = e
		} else {
			f = 9355702
		}
		return f
	}
	g = -1
	if b < 0 {
		c = g
	} else {
		h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
		if h < 0 {
			c = g
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[154])))
			c = i + h
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[155])))
	return j
}
func Fn23443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, h, i, j, b, k, l, n, o, d, p int32
	_ = i
	c = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23905556
	g = Fn23174(m, l0+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	if l0 != l1 {
		goto c
	}
d:
	p = m.G0
	m.G0 = p + 32
	return l0
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	i = Fn23178(m, g, l1+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if b != 0 {
		goto e
	}
	d = c
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = n
	goto f
}
func Fn23547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, b, n, e, f, g, h, i, j, k, c int32
	d = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == d {
		c = d
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		f = e + l1
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
		g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		h = g + l1
		*(*int32)(unsafe.Add(a, uint32(l0+32))) = h
		if (base.B2i32(l1 < 0)^base.B2i32(f < e)|(base.B2i32(l1 < 0)^base.B2i32(h < g)))&255 != 0 {
			c = 1
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			k = i + j
			*(*int32)(unsafe.Add(a, uint32(b+12))) = k
			c = base.B2i32(base.B2i32(j < 0)^base.B2i32(k < i) != 0)
		}
	}
	m.G0 = b + 16
	return c
}
func Fn23597(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, d, h, j, b, k, l, n, o, p, e, i, q, r int32
	var s int32
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < f {
		goto c
	}
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if q != 0 {
		goto e
	}
a:
	return
c:
	g = f
	d = c
	h = c
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(j+d)))
	if b != 0 {
		goto g
	}
	e = g
h:
	i = h + 1
	if i < e {
		g = e
		d = d + 4
		h = i
		goto f
	}
	goto d
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k != 0 {
		goto i
	}
j:
	Fn24872(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = p
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25407(m, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto j
	}
b:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25407(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn23637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, b, e, c, f, l, g, h, i, j int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if k != 1 {
		d = 65535
		g = 65534
		h = d
		i = d
		j = 0
	} else {
		b = int32(*(*int16)(unsafe.Add(a, uint32(l1)+56)))
		e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+728)))
		if base.I32_extend16_s(e) <= 0 {
			c = b
		} else {
			c = e
		}
		if 0 < b {
			f = b
		} else {
			f = c
		}
		l = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		g = l
		h = f
		i = c
		j = 5
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(h)
	return
}
func Fn23641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, g, c, d, h, e, i int32
	var j int64
	b = l2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if f == 1 {
		goto b
	}
	c = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if 999 < uint32(b) {
		goto a
	}
	if b < c {
		goto a
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	return
a:
	if b != -1 {
		i = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0))) = 65810
		return
	}
	h = -1
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
	return
}
func Fn23642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, g, h, i, j, d, k, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e <= 0 {
		goto b
	}
c:
	return
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if f == 1 {
		goto d
	}
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	if b == -1 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if h != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i+j-1 <= b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
a:
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k < d {
		goto f
	}
g:
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	Fn23538(m, l1, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto h
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
e:
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if g < c {
		goto i
	}
j:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = c
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = d
	goto g
h:
	return
}
func Fn23686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, e, f, g, a, k, c, h, l, i, n, j int32
	if l1&512 != 0 {
		d = 196
	} else {
		d = 68
	}
	if l1&256 != 0 {
		e = 4
	} else {
		e = d
	}
	f = 768
	if l1&f == f {
		g = 132
	} else {
		g = e
	}
	a = l0 + g
	k = *(*int32)(unsafe.Add(b, uint32(a)+8))
	c = int32(*(*int16)(unsafe.Add(b, uint32(a)+4)))
	if c < 0 {
		h = k
	} else {
		h = c >> 5
	}
	if uint32(l2) < uint32(h) {
		l = *(*int32)(unsafe.Add(b, uint32(a)+16))
		if c&2 != 0 {
			i = a + 6
		} else {
			i = l
		}
		n = int32(*(*uint16)(unsafe.Add(b, uint32(l2<<1+i))))
		j = n
	} else {
		j = 65535
	}
	return j
}
func Fn23741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, c, g, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	if l0 != l1 {
		goto c
	}
d:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = Fn25405(m, 88)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto f
a:
	return
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn23887(m, c, h, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23821(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, c, b int32
	switch l0 {
	case 0, 3:
		goto d
	case 1, 4:
		goto e
	case 2:
		b = 0
		goto c
	case 5, 6:
		goto f
	case 7, 8:
		goto g
	default:
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return b
b:
	c = int32(*(*uint8)(unsafe.Add(d, uint32(a+l1))))
	b = c
	goto c
g:
	if 4 <= uint32(l1) {
		goto a
	}
	a = 23912432
	goto b
f:
	if 4 <= uint32(l1) {
		goto a
	}
	a = 23912428
	goto b
e:
	if 4 <= uint32(l1) {
		goto a
	}
	a = 23912424
	goto b
d:
	if 4 <= uint32(l1) {
		goto a
	}
	a = 23912420
	goto b
}
func Fn23847(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, g, h int32
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l1 != 0 {
		goto a
	}
	if b&1 == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if d&1 != 0 {
		goto b
	}
c:
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < 0 {
		goto d
	}
	c = b >> 5
e:
	if uint32(l1) < uint32(c) {
		goto f
	}
g:
	return
b:
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e)
	goto c
d:
	c = f
	goto e
f:
	if l1 <= 1023 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	h = b | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(h)
i:
	goto g
h:
	g = b&31 | l1<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	goto i
}
func Fn23934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, u, i, K, f, L, j, k, N, c, v, l, w, O, n, g int32
	var o, x, y, z, b, P, A, p, Q, d, R, q, r, B, C, s int32
	var D, t, E, F, G, H, I, e, J int32
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if u&1 != 0 {
		goto b
	}
	i = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < i {
		goto c
	}
	f = h >> 5
d:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = base.I32_extend16_s(u)
	if j&2 != 0 {
		goto e
	}
	k = L
f:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j < 0 {
		goto g
	}
	c = j >> 5
h:
	v = 0
	if v < c {
		goto i
	}
	l = v
j:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if w&1 != 0 {
		e = 255
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = base.I32_extend16_s(w)
	if n < 0 {
		goto k
	}
	g = n >> 5
l:
	if i < g {
		goto m
	}
	o = g
n:
	x = g - o
	if f < x {
		goto o
	}
	y = x
p:
	z = 0
	if z <= f {
		goto q
	}
	b = z
r:
	if k == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = c & (c >> 31) << 1
	p = k + A
	if l < 0 {
		goto t
	}
	d = l
u:
	R = base.B2i32(b < d)
	q = base.B2i32(d < b) - R
	if b < d {
		goto v
	}
	r = d
w:
	if r <= 0 {
		e = q
		goto a
	}
	if n&2 != 0 {
		goto x
	}
	B = P
y:
	C = o<<1 + B
	if C == p {
		e = q
		goto a
	}
	s = C
	D = r + 1
	t = p
z:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if E == F {
		goto A
	}
	e = int32(uint32(E-F)>>15) | 1
a:
	J = base.I32_extend8_s(e)
B:
	return J
b:
	return (h ^ -1) & 1
c:
	f = K
	goto d
e:
	k = l1 + 6
	goto f
g:
	c = N
	goto h
i:
	l = c
	goto j
k:
	g = O
	goto l
m:
	o = i
	goto n
o:
	y = f
	goto p
q:
	b = y
	goto r
s:
	J = base.I32_extend8_s(base.B2i32(b != 0))
	goto B
t:
	Q = Fn26892(m, p+A)
	a = m.M
	d = Q
	goto u
v:
	r = b
	goto w
x:
	B = l0 + 6
	goto y
A:
	G = 2
	H = 1
	I = D - H
	if H < I {
		s = s + G
		D = I
		t = t + G
		goto z
	}
	e = q
	goto a
}
func Fn24007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	_ = k
	e = l2
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23917532
	b = Fn25960(m, 11)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	c = l0 + 4
	d = l1 + 388
	h = Fn26552(m, b, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	k = Fn26653(m, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23917712
	return l0
a:
	return 0
c:
	Fn26629(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	_ = k
	e = l2
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23917532
	b = Fn25960(m, 12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	c = l0 + 4
	d = l1 + 452
	h = Fn26552(m, b, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	k = Fn26653(m, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23917932
	return l0
a:
	return 0
c:
	Fn26629(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, c, d, h, i, j, k, l int32
	_ = k
	e = l2
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23917532
	b = Fn25960(m, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	c = l0 + 4
	d = l1 + 1796
	h = Fn26552(m, b, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	k = Fn26653(m, c, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23917976
	return l0
a:
	return 0
c:
	Fn26629(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, r, s, h, t, u, v, w, x, d, y, i, z, A, B int32
	var C, D, j, E, k, F, l, e, G, f, n, H, o, I, b, J int32
	var K, L, N, g, p, O int32
	c = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < c {
		goto c
	}
	if l0 == l1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 4
	t = *(*int32)(unsafe.Add(a, uint32(s-h)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v-h)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if u != x {
		g = c
		goto b
	}
	d = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 4
	z = *(*int32)(unsafe.Add(a, uint32(y-i)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B-i)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if A != D {
		b = d
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if j&1 != 0 {
		goto e
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if k&1 != 0 {
		b = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = base.I32_extend16_s(j)
	if l < 0 {
		goto f
	}
	e = l >> 5
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = base.I32_extend16_s(k)
	if f < 0 {
		goto h
	}
	n = f >> 5
i:
	if e != n {
		b = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f&2 != 0 {
		goto j
	}
	o = H
k:
	I = Fn26659(m, l0+4, o, e)
	a = m.M
	b = base.B2i32(I != 0)
a:
	if b&1 == 0 {
		g = c
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+44))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto l
	}
	g = base.B2i32(L != 0)
b:
	p = g
m:
	O = m.G0
	m.G0 = O + 32
	return p
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = 1
	goto m
e:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	b = E
	goto a
f:
	e = F
	goto g
h:
	n = G
	goto i
j:
	o = l1 + 10
	goto k
l:
	return 0
}
func Fn24066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, f, g, h, d, b, i, j, k, l, n, e int32
	if 12 <= uint32(l3) {
		goto b
	}
	if l2&3 != 0 {
		b = 0
		goto a
	}
	g = base.I32_rem_s(l2, int32(100))
	if g != 0 {
		b = 12
		goto a
	}
	h = base.I32_rem_s(l2, int32(400))
	if h != 0 {
		goto c
	}
	d = 12
d:
	b = d
a:
	i = int32(*(*int8)(unsafe.Add(a, uint32(b+(l3+23896832)))))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5, l6, i, l7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	e = l
f:
	return e
b:
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l7)))
	if c < f {
		e = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	return 0
c:
	d = 0
	goto d
e:
	return 0
}
func Fn24069(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Z, aa, ab, h, ac, ad, ae, af, ag, ah, i, u, v, j, w, ai int32
	var aj, x, y, ak, z, k, d, f, al, A, l, B, am, an, C, n int32
	var ao, ap, aq, D, E, o, F, G, ar, as, p, g, H, I, at, J int32
	var K, au, L, N, O, P, Q, av, e, b, R, S, aw, T, ax, U int32
	var ay, az, aA, V, W, X, Y, aB, q, aC, aD int32
	var aE, r float64
	var aF, aG, aH, aI, aJ, s, aK, aL, aM, aN, aO, c, t int64
	Z = m.G0
	m.G0 = Z - 32
	aa = m.G0
	if aa < 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ab <= 0 {
		goto i
	}
b:
	aD = m.G0
	m.G0 = aD + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if h == 0 {
		goto c
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	if base.F64_ge(l1, aE) == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.T0[ad].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, h, l1, l2, l3, l4, l5)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto j
	}
	goto b
c:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	i = base.I32_extend16_s(af + (ag + ah))
	if 0 < i {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aB * 1000
	q = Y + 4
d:
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aC * 1000
	goto b
j:
	return
k:
	r = base.F64_floor(base.F64_div(l1, float64(1000)))
	if l2 != 0 {
		goto l
	}
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	if 0 < u {
		goto m
	}
	j = base.I32_extend16_s(0 - u)
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	if j < w {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	x = aj + base.I32_extend16_s(j-w)<<3
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(x+4))))
	s = aI<<32 | aJ
e:
	if base.F64_lt(r, base.F64_convert_i64_s(s)) != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		ak = *(*int32)(unsafe.Add(a, uint32(y)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = ak * 1000
		q = y + 4
		goto d
	}
l:
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	k = i
	d = i&65535 - 1
o:
	f = k - 1
	if base.I32_extend16_s(k) <= z {
		goto p
	}
	l = base.I32_extend16_s(f - z)
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	if l < B {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	C = an + base.I32_extend16_s(l-B)<<3
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(C+4))))
	c = aN<<32 | aO
f:
	if l2 == 0 {
		t = c
		goto g
	}
	if base.F64_ge(r, base.F64_convert_i64_s(c-86400)) == 0 {
		t = c
		goto g
	}
	if d == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	o = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+(d-o)&65535))))
	G = D + F<<3
	ar = *(*int32)(unsafe.Add(a, uint32(G)+4))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	p = D
	g = ar + as
	H = E
	I = F<<(uint(o)%32) | o
s:
	at = *(*int32)(unsafe.Add(a, uint32(I<<2+p)))
	J = 0
	K = base.B2i32(at == J)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(H+f&65535))))
	L = p + au<<3
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	O = base.B2i32(N != J)
	P = K & O
	Q = O | K ^ 1
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	e = N + av
	if g <= e {
		goto t
	}
	if Q&0 != 0 {
		goto u
	}
	if P&0 != 0 {
		goto v
	}
	b = e
a:
	t = c + base.I64_extend_i32_s(b)
g:
	if base.F64_ge(r, base.F64_convert_i64_s(t)) != 0 {
		goto w
	}
	R = base.I32_extend16_s(d)
	if 0 < R {
		k = R
		d = d - 1
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aw * 1000
	W = S
	X = 1
x:
	q = X<<2 + W
	goto d
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(v+4))))
	s = aF<<32 | aG
	goto e
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aH = int64(*(*int32)(unsafe.Add(a, uint32(ai+j<<2))))
	s = aH
	goto e
w:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	U = ax + f&65535
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	az = *(*int32)(unsafe.Add(a, uint32(T+ay<<3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = az * 1000
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = 1
	W = T
	X = aA<<(uint(V)%32) | V
	goto x
p:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	A = al + f&65535<<3
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(A+4))))
	c = aK<<32 | aL
	goto f
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aM = int64(*(*int32)(unsafe.Add(a, uint32(am+l<<2))))
	c = aM
	goto f
r:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	p = n
	g = ao + ap
	H = aq
	I = 1
	goto s
t:
	if 0&Q != 0 {
		b = g
		goto a
	}
	if 0&P != 0 {
		b = g
		goto a
	}
	b = e
	goto a
u:
	b = e
	goto a
v:
	b = e
	goto a
}
func Fn24070(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ag, ah, ai, l, aj, ak, al, am, an, ao, n, y, g, h, z, o int32
	var p, e, i, ap, A, q, B, aq, ar, C, r, as, at, au, D, E int32
	var s, F, G, av, aw, t, b, H, I, ax, J, K, ay, L, N, O int32
	var j, k, az, c, aA, aB, u, P, v, Q, R, aC, aD, w, S, x int32
	var T, U, d, V, W, aE, X, aF, Y, aG, aH, aI, Z, aa, ab, ac int32
	var aJ, ad, aK, aL int32
	var aM, ae float64
	var aN, aO, aP, aQ, aR, f, af int64
	ag = m.G0
	m.G0 = ag - 32
	ah = m.G0
	if ah < 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l6)))
	if ai <= 0 {
		goto f
	}
b:
	aL = m.G0
	m.G0 = aL + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if l == 0 {
		goto c
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	if base.F64_ge(l1, aM) == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+80))
	m.T0[ak].(func(*base.Module, int32, float64, int32, int32, int32, int32, int32))(m, l, l1, l2, l3, l4, l5, l6)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto g
	}
	goto b
c:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	n = base.I32_extend16_s(am + (an + ao))
	if 0 < n {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aJ * 1000
	ad = ac + 4
i:
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aK * 1000
	goto b
g:
	return
h:
	ae = base.F64_floor(base.F64_div(l1, float64(1000)))
	y = 3
	g = l3 & y
	h = l2 & y
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+68)))
	o = 12
	p = n
	e = n&65535 - 1
j:
	i = p - 1
	if base.I32_extend16_s(p) <= z {
		goto k
	}
	q = base.I32_extend16_s(i - z)
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+70)))
	if q < B {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	C = ar + base.I32_extend16_s(q-B)<<3
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(C+4))))
	f = aQ<<32 | aR
d:
	if base.F64_ge(ae, base.F64_convert_i64_s(f-86400)) == 0 {
		af = f
		goto m
	}
	if e == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	s = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+(e-s)&65535))))
	G = D + F<<3
	av = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	t = D
	b = av + aw
	H = E
	I = F<<(uint(s)%32) | s
o:
	ax = *(*int32)(unsafe.Add(a, uint32(I<<2+t)))
	J = 0
	K = base.B2i32(ax == J)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(H+i&65535))))
	L = t + ay<<3
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	O = base.B2i32(N != J)
	j = K & O
	k = O | K ^ 1
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	c = N + az
	if b <= c {
		goto p
	}
	aC = base.B2i32(g == 1)
	if k&aC != 0 {
		goto q
	}
	aD = base.B2i32(g == 3)
	if j&aD != 0 {
		goto r
	}
	if l3&o == 4 {
		goto s
	}
	w = c
t:
	if k != 0 {
		goto u
	}
	S = w
v:
	if g == 3 {
		goto w
	}
	x = w
x:
	if j != 0 {
		goto y
	}
	T = x
z:
	if g == 1 {
		goto A
	}
	U = x
B:
	d = U
a:
	af = f + base.I64_extend_i32_s(d)
m:
	if base.F64_ge(ae, base.F64_convert_i64_s(af)) != 0 {
		goto C
	}
	V = base.I32_extend16_s(e)
	if 0 < V {
		p = V
		e = e - 1
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aE * 1000
	aa = W
	ab = 1
D:
	ad = ab<<2 + aa
	goto i
C:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Y = aF + i&65535
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aH = *(*int32)(unsafe.Add(a, uint32(X+aG<<3)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aH * 1000
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Z = 1
	aa = X
	ab = aI<<(uint(Z)%32) | Z
	goto D
k:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	A = ap + i&65535<<3
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(A+4))))
	f = aN<<32 | aO
	goto d
l:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aP = int64(*(*int32)(unsafe.Add(a, uint32(aq+q<<2))))
	f = aP
	goto d
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = r
	b = as + at
	H = au
	I = 1
	goto o
p:
	aA = base.B2i32(h == 1)
	if aA&k != 0 {
		d = b
		goto a
	}
	aB = base.B2i32(h == 3)
	if aB&j != 0 {
		d = b
		goto a
	}
	if l2&o != o {
		goto E
	}
	u = b
F:
	if k != 0 {
		goto G
	}
	P = u
H:
	if h == 3 {
		goto I
	}
	v = u
J:
	if j != 0 {
		goto K
	}
	Q = v
L:
	if h == 1 {
		goto M
	}
	R = v
N:
	d = R
	goto a
E:
	u = c
	goto F
G:
	P = c
	goto H
I:
	v = P
	goto J
K:
	Q = c
	goto L
M:
	R = Q
	goto N
q:
	d = c
	goto a
r:
	d = c
	goto a
s:
	w = b
	goto t
u:
	S = b
	goto v
w:
	x = S
	goto x
y:
	T = b
	goto z
A:
	U = T
	goto B
}
func Fn24183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, h, i, e, f, g, j, k, c int32
	b = 0
	if l1 < b {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l1 < d {
		goto b
	}
	if l1&2147483640 != 4096 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = 1
	f = i + d<<(uint(e)%32) + l1<<(uint(e)%32) + -8192
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if g == 0 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+g<<1))))
	c = k << 16
a:
	return c
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = h + l1<<1
	goto c
}
func Fn24184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, i, j, e, f, g, k, h, l, c int32
	b = 0
	if l1 < b {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l1 < d {
		goto b
	}
	if l1&2147483640 != 4096 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = 1
	f = j + d<<(uint(e)%32) + l1<<(uint(e)%32) + -8192
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if g == 0 {
		c = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = 1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k+g<<(uint(h)%32))+2)))
	c = l<<16 - h
a:
	return c
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = i + l1<<1
	goto c
}
func Fn24197(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, c, f, j, k, l, g, d, n, o, h, p, q, r, s int32
	var e int32
	b = 0
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if b <= i {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = 0
	d = k + base.B2i32(l != g)
	if d < g {
		e = b
		goto b
	}
	if f <= d {
		e = b
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n+d<<2)))
	return o
b:
	return e
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		e = r
		goto b
	}
	return 0
}
func Fn24288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, e, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c <= 0 {
		goto a
	}
b:
	return
a:
	switch l2 + 1 {
	case 0:
		goto c
	default:
	case 17:
		goto d
	case 18:
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (l3^b)&l1 ^ b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e & (l1 ^ -1)
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d | l1
	return
}
func Fn24290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c <= 0 {
		goto a
	}
b:
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = d & -13
	switch l1 + 1 {
	case 0:
		goto c
	default:
	case 21:
		goto d
	case 22:
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b | l2&12
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b | 4
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	return
}
func Fn24304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, e, f, g, h, i, j, k, l, d, n, a int32
	c = 0
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l3))))
	if uint32(e) < 20 {
		a = c
	} else {
		f = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+4)))
		if f != 0 {
			a = c
		} else {
			g = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+5)))
			if g != 0 {
				a = c
			} else {
				h = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+8)))
				if h != 85 {
					a = c
				} else {
					i = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+9)))
					if i != 67 {
						a = c
					} else {
						j = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+10)))
						if j != 111 {
							a = c
						} else {
							k = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+11)))
							if k != 108 {
								a = c
							} else {
								l = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+12)))
								if l != 5 {
									a = c
								} else {
									d = 1
									if l0 == 0 {
										a = d
									} else {
										n = *(*int32)(unsafe.Add(b, uint32(l3)+16))
										*(*int32)(unsafe.Add(b, uint32(l0))) = n
										a = d
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn24375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, f, g, h, e, i, j, k, l, n, b int32
	_ = k
	c = 1
	if l3 == -1 {
		b = c
		goto b
	}
	if l3 == 192 {
		b = c
		goto b
	}
	d = Fn24376(m, l0, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = l0 + 264
	Fn26978(m, h, l1, l2, d, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d&207 == 199 {
		goto d
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	b = base.B2i32(n <= 0)
b:
	return b
a:
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn26530(m, j+84, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, d, c, e, i, j, k, l, n, o, p, f int32
	_ = o
	g = m.G0
	b = g + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if d < 0 {
		goto b
	}
	c = d >> 5
c:
	if c == 0 {
		goto d
	}
	Fn26627(m, b, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn24380(m, l0, b, c, l3, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26647(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = l
e:
	m.G0 = b - -64
	return f
b:
	c = h
	goto c
d:
	e = 0
	i = Fn24380(m, l0, l2, e, l3, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		f = i
		goto e
	}
a:
	return 0
}
func Fn24403(m *base.Module, l0 int32, l1 int32) int64 {
	e := m.M
	var c, f, a int64
	var g, b, d int32
	c = 4311744768
	if l1&254 == 0 {
		a = c
	} else {
		if uint32(int32(uint32(l1)>>8)&254-70) < 4294967232 {
			a = c
		} else {
			g = *(*int32)(unsafe.Add(e, uint32(l0)+4))
			b = l1 - 1077937696
			d = 8
			f = *(*int64)(unsafe.Add(e, uint32(g+int32(uint32(b)>>(uint(d)%32))&8323072+int32(uint32(b)>>7)&65024+int32(uint32(b)>>5)&504)))
			a = f | base.I64_extend_i32_u(l1<<(uint(d)%32)&49152)
		}
	}
	return a
}
func Fn24404(m *base.Module, l0 int32, l1 int64) int64 {
	d := m.M
	var e, b int32
	var a, f, c int64
	if 3221225472 <= uint32(base.I32_wrap_i64(l1)-1174405120) {
		e = *(*int32)(unsafe.Add(d, uint32(l0)+4))
		a = l1 - 4629700417037541376
		b = 3
		f = *(*int64)(unsafe.Add(d, uint32(e+base.I32_wrap_i64(int64(uint64(a)>>43))&1040384<<(uint(b)%32)+base.I32_wrap_i64(int64(uint64(a)>>42))&8128<<(uint(b)%32)+int32(uint32(base.I32_wrap_i64(a))>>21)&504)))
		c = f | l1&49152
	} else {
		c = 4311744768
	}
	return c
}
func Fn24453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, f, g, h, d, b, i, j, k, l, n, e int32
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l7)))
	if f <= c {
		goto b
	}
	e = c
c:
	return e
b:
	if 12 <= uint32(l3) {
		goto d
	}
	if l2&3 != 0 {
		b = 0
		goto a
	}
	g = base.I32_rem_s(l2, int32(100))
	if g != 0 {
		b = 12
		goto a
	}
	h = base.I32_rem_s(l2, int32(400))
	if h != 0 {
		goto e
	}
	d = 12
f:
	b = d
a:
	i = int32(*(*int8)(unsafe.Add(a, uint32(b+(l3+23896832)))))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5, l6, i, l7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	e = l
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	return 0
e:
	d = 0
	goto f
g:
	return 0
}
func Fn24504(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, g, h, i, j, d, k, e, l int32
	var n, o int64
	_ = g
	b = Fn25405(m, 64)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
b:
	return b
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23931136
	*(*int32)(unsafe.Add(a, uint32(b))) = 23934216
	n = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = o
	c = 20
	g = Fn25528(m, b+c, l0+c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(j)
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k + 1
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l + 1
	goto b
	goto b
}
func Fn24520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, g, e, a, f, h, c int32
	d = 0
	g = *(*int32)(unsafe.Add(b, uint32(l3)))
	if d < g {
		c = d
		goto a
	}
	if 0 <= l2 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 1
	return 0
a:
	return c
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	a = *(*int32)(unsafe.Add(b, uint32(e)+44))
	if a == 0 {
		goto e
	}
	if l2 < a {
		goto f
	}
	f = a << 2
	if f == 0 {
		c = a
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+40))
	base.MemoryCopy(m, l1, h, f)
	c = a
	goto a
c:
	if l1 != 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	goto d
e:
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 15
	return a
}
func Fn24527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, k, g, d, h, l, e, i, n, b, c, o, p, j int32
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	if k <= f {
		goto c
	}
	j = f
d:
	return j
c:
	if l2 != 0 {
		goto e
	}
	g = 1
f:
	if g != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	return 0
b:
	if 0 <= l2 {
		goto i
	}
	if l4 < 0 {
		b = l2
		c = l4
		goto a
	}
	e = 0
j:
	i = e + 2
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1+e))))
	if n != 0 {
		e = i
		goto j
	}
	b = (i - 2) >> 1
	c = l4
a:
	o = Fn24523(m, l0, l1, b, l3, c, l5)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto k
	}
	j = o
	goto d
e:
	g = l1
	goto f
g:
	if l3 != 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	goto h
i:
	if 0 <= l4 {
		b = l2
		c = l4
		goto a
	}
	d = 0
l:
	h = d + 2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l3+d))))
	if l != 0 {
		d = h
		goto l
	}
	b = l2
	c = (h - 2) >> 1
	goto a
k:
	return 0
}
func Fn24530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, g, e, h, i, b, c, j, k, f int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l5)))
	if g <= d {
		goto c
	}
	f = d
d:
	return f
c:
	if l2 != 0 {
		goto e
	}
	e = 1
f:
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	return 0
b:
	if 0 <= l2 {
		goto i
	}
	if l4 < 0 {
		b = l2
		c = l4
		goto a
	}
	i = Fn27955(m, l1)
	a = m.M
	b = i
	c = l4
a:
	j = Fn24529(m, l0, l1, b, l3, c, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto j
	}
	f = j
	goto d
e:
	e = l1
	goto f
g:
	if l3 != 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	goto h
i:
	if 0 <= l4 {
		b = l2
		c = l4
		goto a
	}
	h = Fn27955(m, l3)
	a = m.M
	b = l2
	c = h
	goto a
j:
	return 0
}
func Fn24643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, s, e, l, f, B, c, g, C, n, D, t, u, o, E int32
	var p, h, F, v, w, G, x, H, q, i, y, I, z, J, K, d int32
	var L, r, j, A int32
	_, _ = G, L
	k = 0
	if l3 <= k {
		goto d
	}
	b = l2
	s = -1
	e = k
	l = k
e:
	f = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if g&17 != 0 {
		n = f
		goto b
	}
	if g&2 != 0 {
		n = l0 + 6
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = C
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < 0 {
		goto f
	}
	t = g >> 5
g:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	o = base.I32_extend16_s(u)
	if u&17 != 0 {
		p = f
		goto c
	}
	if o&2 != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = E
c:
	h = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o < h {
		goto i
	}
	v = o >> 5
j:
	w = 0
	G = Fn26873(m, n+l1<<1, t-l1, p, v, w, c+8, c+4, c+12)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if q < w {
		goto k
	}
	i = q >> 5
l:
	if x != i {
		goto m
	}
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = K
a:
	m.G0 = c + 16
	L = base.B2i32(e < d)
	if e < d {
		goto o
	}
	r = e
p:
	if e < d {
		goto q
	}
	j = s
r:
	A = l + 1
	if l3 != A {
		b = b - -64
		s = j
		e = r
		l = A
		goto e
	}
	if !(j < 0) {
		*(*int32)(unsafe.Add(a, uint32(l4))) = j
		return l1 + r
	}
d:
	return 0 - l1
f:
	t = D
	goto g
h:
	p = b + 6
	goto c
i:
	v = F
	goto j
k:
	i = H
	goto l
m:
	if i == 0 {
		d = h
		goto a
	}
	y = i - 1
	if x != y {
		d = h
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q&2 != 0 {
		goto s
	}
	z = I
t:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1+z))))
	if J != 46 {
		d = h
		goto a
	}
	goto n
s:
	z = b + 6
	goto t
o:
	r = d
	goto p
q:
	j = l
	goto r
}
func Fn24774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, j, b, k, l, n, c, d, o, p, q, e, r, f, g int32
	var s, t int32
	_ = s
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(h) <= 31 {
		goto b
	}
	Fn26494(m, 25704980)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = Fn24772(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[156]))
	Fn27779(m, l)
	a = m.M
	if b == 0 {
		goto c
	}
	c = 0
d:
	d = c + 2
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
	if o != 0 {
		c = d
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if p&1 != 0 {
		goto e
	}
f:
	e = 0
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if f < e {
		goto g
	}
	g = f >> 5
h:
	s = Fn26644(m, l2, e, g, b, 0, (d-2)>>1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	Fn26629(m, l2)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
a:
	return
c:
	Fn26629(m, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
e:
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(q)
	goto f
g:
	g = r
	goto h
}
func Fn24823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, f, b, n, g, o, p, q, h, d, r, s, i, t, j int32
	var k, u, v, e int32
	_ = u
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < l {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if f == 0 {
		e = c
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if n <= b {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = b + 1
	g = 0
	if b < g {
		h = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o <= b {
		h = g
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p+b<<2)))
	h = q
b:
	d = l0 + 4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&1 != 0 {
		goto c
	}
d:
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if j < i {
		goto e
	}
	k = j >> 5
f:
	u = Fn26644(m, d, i, k, h, 0, -1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto g
	}
	e = d
a:
	return e
c:
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(s)
	goto d
e:
	k = t
	goto f
g:
	return 0
}
func Fn24836(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, d, g, h, i, j, k int32
	_, _ = h, j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23939928
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d != 0 {
		goto f
	}
g:
	h = Fn24815(m, l0+56)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn25523(m, l0+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return l0
b:
	Fn26767(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		goto c
	}
a:
	return 0
d:
	Fn26371(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto e
f:
	Fn26371(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto g
}
func Fn24837(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, d, g, h, i, j, k, l int32
	_, _ = h, j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23939928
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b != 0 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d != 0 {
		goto f
	}
g:
	h = Fn24815(m, l0+56)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn25523(m, l0+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn24872(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
b:
	Fn26767(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		goto c
	}
a:
	return
d:
	Fn26371(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto e
f:
	Fn26371(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto g
}
func Fn24839(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, d, b, j, f, g, k, l, c, h, n int32
	var e int64
	_ = k
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	b = Fn25405(m, 88)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
b:
	m.G0 = d + 16
	return b
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23939928
	f = 4
	g = l0 + f
	k = Fn25528(m, b+f, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+46)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	c = b + 56
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 16989
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23939836
	Fn24831(m, b, g, d+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24858(m *base.Module, l0 int32) {
	a := m.M
	var d, h, b, i, c, e, j, k, f, l, n, g, o, p int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23940088
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto b
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto d
	}
e:
	Fn24872(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
b:
	Fn25407(m, d)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
a:
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < i {
		goto f
	}
	g = b
g:
	Fn25407(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	c = b
	e = 0
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn25407(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = e + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f < l {
		c = c + 4
		e = f
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = n
	goto g
}
func Fn24900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, b, e, f, c, g int32
	_ = e
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23940836
	e = Fn26640(m, l0+4, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l2
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23940996
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn24901(m, l0, l4, l5, b+12)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 16
		return l0
	}
a:
	return 0
}
func Fn24953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, i, b, j, d, k, l, e, n, o, f, p int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+376))
		i = *(*int32)(unsafe.Add(a, uint32(c)+44))
		b = m.T0[i].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		j = m.ExcPending
		if j != 0 {
			return 0
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		if b < 0 {
			f = 192
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			k = *(*int32)(unsafe.Add(a, uint32(d)+8))
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			e = 4
			n = int32(*(*uint16)(unsafe.Add(a, uint32(l+int32(uint32(b)>>(uint(e)%32))&268435454))))
			o = *(*int32)(unsafe.Add(a, uint32(k+n<<(uint(e)%32)+b&31<<2)))
			f = o
		}
		p = m.G0
		m.G0 = p + 32
		return f
	}
}
func Fn24962(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, d, i, j, k, e, l, n, f, b, o int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if c <= 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if c != 2 {
		goto d
	}
	f = e
e:
	b = f
a:
	o = m.G0
	m.G0 = o + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, d, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto a
	}
	return 0
d:
	if e != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+392))
		f = n
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	b = l
	goto a
}
func Fn24973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, B, f, o, p, q, g, r, s, h, b, i, c, t int32
	var j, u, v, d, e, w, x, C, y, z, A int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	A = 0
d:
	return A
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = B
	o = k
e:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q != 0 {
		goto f
	}
	g = 9355702
g:
	if l == 0 {
		goto h
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r == 0 {
		goto i
	}
	s = 1
	h = g + s
	b = n
	i = l - s
	c = r
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c != t {
		d = b
		e = c
		goto a
	}
	if t == 0 {
		d = b
		e = c
		goto a
	}
	if i == 0 {
		d = b
		e = c
		goto a
	}
	j = 1
	u = b + j
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if v != 0 {
		h = h + j
		b = u
		i = i - j
		c = v
		goto j
	}
	d = u
	e = 0
a:
	w = d
	x = e
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	y = x - C
l:
	if y == 0 {
		A = p
		goto d
	}
	z = o - 1
	if z != 0 {
		f = f + 4
		o = z
		goto e
	}
	goto c
f:
	g = q
	goto g
h:
	y = 0
	goto l
i:
	w = n
	x = 0
	goto k
}
func Fn25005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, j, b, g, k, e, l, n, o, p, q, d, f, h, r int32
	var s, t, u int32
	_ = t
	i = m.G0
	c = i - 80
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < j {
		goto b
	}
	if l1 != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
b:
	m.G0 = c + 80
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	b = c + 16
	g = int32(uint32(l2) >> 31)
	k = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		goto h
	}
	if l2 < -1 {
		goto a
	}
	if base.B2i32(g == 0)&base.B2i32(l2 == -1) != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	if l2 == -1 {
		goto d
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e+l2<<1))))
	if n != 0 {
		goto a
	}
	d = l2
	f = 8
e:
	if d <= 1023 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = f | -32
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + base.B2i32(g != 0)
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	Fn24200(m, l0, b, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	t = Fn26647(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	goto b
h:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	goto f
d:
	if l2 != -1 {
		d = l2
		f = 8
		goto e
	}
	p = Fn26892(m, e)
	a = m.M
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	d = p
	f = q
	goto e
a:
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto f
i:
	h = f&31 | d<<5
	goto j
g:
	return
}
func Fn25016(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, a, f, g, b int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if d <= l1 {
		b = -1
	} else {
		e = *(*int32)(unsafe.Add(c, uint32(l0)))
		a = int32(*(*uint16)(unsafe.Add(c, uint32(e+l1<<1))))
		if a&64512 != 55296 {
			b = a
		} else {
			f = l1 + 1
			if f == d {
				b = a
			} else {
				g = int32(*(*uint16)(unsafe.Add(c, uint32(e+f<<1))))
				if g&64512 != 56320 {
					b = a
				} else {
					b = a<<10 + g - 56613888
				}
			}
		}
	}
	return b
}
func Fn25022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, b int32
	c = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&e != 0 {
		b = c
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if f&g != 0 {
			b = c
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if h&i != 0 {
				b = c
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				if j&k != 0 {
					b = c
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
					n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
					if l&n != 0 {
						b = c
					} else {
						o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
						p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
						if o&p != 0 {
							b = c
						} else {
							q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
							r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
							b = base.B2i32(q&r != 0)
						}
					}
				}
			}
		}
	}
	return b
}
func Fn25034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, e, f, g, h, i, j, k, l, d, n, a int32
	c = 0
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l3))))
	if uint32(e) < 20 {
		a = c
	} else {
		f = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+4)))
		if f != 0 {
			a = c
		} else {
			g = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+5)))
			if g != 0 {
				a = c
			} else {
				h = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+8)))
				if h != 67 {
					a = c
				} else {
					i = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+9)))
					if i != 102 {
						a = c
					} else {
						j = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+10)))
						if j != 117 {
							a = c
						} else {
							k = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+11)))
							if k != 32 {
								a = c
							} else {
								l = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+12)))
								if l != 2 {
									a = c
								} else {
									d = 1
									if l0 == 0 {
										a = d
									} else {
										n = *(*int32)(unsafe.Add(b, uint32(l3)+16))
										*(*int32)(unsafe.Add(b, uint32(l0))) = n
										a = d
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn25035(m *base.Module) int32 {
	a := m.M
	var b, c, d, g, h, i, e, j, k, f int32
	b = *(*int32)(unsafe.Add(a, _consts[157]))
	if b != 0 {
		goto c
	}
d:
	return 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c - d
	if c == d {
		goto e
	}
f:
	f = 0
	*(*int32)(unsafe.Add(a, _consts[158])) = f
	*(*int32)(unsafe.Add(a, _consts[157])) = f
	goto d
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if g != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto i
	}
a:
	Fn24872(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25407(m, h)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto h
	}
b:
	return 0
i:
	Fn26356(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn25177(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, d, b, g, h, i, c, j, k, l, n int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23944180
	d = l0 - 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 23944132
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto e
	}
a:
	n = m.G0
	m.G0 = n + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto d
	}
f:
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn25179(m *base.Module, l0 int32) {
	a := m.M
	var e, f, d, b, g, h, i, c, j, k, l, n, o int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23944180
	d = l0 - 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 23944132
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto f
	}
a:
	Fn24872(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = m.G0
	m.G0 = o + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto e
	}
b:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn25180(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, j, k, d, l, n, o, p, q int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	b = Fn25405(m, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	q = m.G0
	m.G0 = q + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23944180
	*(*int32)(unsafe.Add(a, uint32(b))) = 23944132
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = m.T0[i].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	goto d
}
func Fn25227(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, e, j, b, k, f, l, d, g, h, n, o, p, q, r int32
	_ = p
	i = m.G0
	c = i - 80
	m.G0 = c
	e = Fn25405(m, 76)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
c:
	m.G0 = c + 80
	return e
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23944940
	b = c + 16
	k = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f == 0 {
		goto d
	}
	d = Fn26892(m, f)
	a = m.M
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if d <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = g | -32
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 1
g:
	n = Fn25293(m, e, b, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26647(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n))) = 23944968
	goto c
d:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	goto g
e:
	h = g&31 | d<<5
	goto f
}
func Fn25251(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, b, h, i, j, c, k, l, n, o, p, q, r int32
	_ = f
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23945992
	f = Fn26647(m, l0+84)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c != 0 {
		goto f
	}
b:
	o = Fn25294(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn24872(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = m.G0
	m.G0 = r + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.T0[i].(func(*base.Module, int32))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, e, j, b, k, f, l, d, g, h, n, o, p, q, r int32
	_ = p
	i = m.G0
	c = i - 80
	m.G0 = c
	e = Fn25405(m, 76)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
c:
	m.G0 = c + 80
	return e
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23946112
	b = c + 16
	k = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f == 0 {
		goto d
	}
	d = Fn26892(m, f)
	a = m.M
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if d <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = g | -32
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 1
g:
	n = Fn25293(m, e, b, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26647(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n))) = 23946168
	goto c
d:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	goto g
e:
	h = g&31 | d<<5
	goto f
}
func Fn25275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, b, g int32
	var h, i, j, k int64
	c = Fn25405(m, 80)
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
	d = Fn25293(m, c, l0, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 23946792
	b = Fn25405(m, 30)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = b
	goto c
d:
	h = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = h
	i = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	goto e
}
func Fn25404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, c, b, n, A, o, d, B, j, C, D, E, F, G, k, e int32
	var H, p, q, r, s, t, f, g, u, h, I, v, i, J, w, l int32
	var x, K, y, L, N int32
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < z {
		goto a
	}
	c = l1
	b = l2
e:
	if b < 0 {
		goto f
	}
	if b == 0 {
		goto g
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	o = b - 1
	d = A
h:
	if uint32(d) <= 127 {
		goto i
	}
j:
	j = 0
b:
	if j == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = Fn25396(m, l0, l2+C+1, 0, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto l
	}
	if D == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = F + G
	if l2 <= 0 {
		goto c
	}
	if l2&1 != 0 {
		goto m
	}
	r = l1
	s = k
	t = l2
n:
	if l2 == 1 {
		goto c
	}
	f = r
	g = s
	u = t + 2
o:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(h) <= 127 {
		goto p
	}
q:
	v = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(v)
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	if uint32(i) <= 127 {
		goto s
	}
d:
	w = 0
t:
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(w)
	l = 2
	x = u - l
	if l < x {
		f = f + 4
		g = g + l
		u = x
		goto o
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	y = K + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = y
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(L+y))) = uint8(N)
a:
	return
f:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if n != 0 {
		o = b
		d = n
		goto h
	}
	j = 1
	goto b
g:
	j = 1
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d)>>3)&8188)+uint32(_consts[163])))
	if int32(uint32(B)>>(uint(d)%32))&1 != 0 {
		c = c + 2
		b = o
		goto e
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 26
	return
l:
	return
m:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if uint32(e) <= 127 {
		goto u
	}
v:
	p = 0
w:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(p)
	q = 1
	r = l1 + 2
	s = k + q
	t = l2 - q
	goto n
u:
	H = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[163])))
	if int32(uint32(H)>>(uint(e)%32))&1 != 0 {
		p = e
		goto w
	}
	goto v
p:
	I = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[163])))
	if int32(uint32(I)>>(uint(h)%32))&1 != 0 {
		v = h
		goto r
	}
	goto q
s:
	J = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[163])))
	if int32(uint32(J)>>(uint(i)%32))&1 != 0 {
		w = i
		goto t
	}
	goto d
	goto d
}
func Fn25473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, g, c, h, i, j, k, l, f, n, o, p, q, r, s int32
	var d int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = Fn27948(m, g, h)
	a = m.M
	if i != 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = Fn27948(m, j, k)
	a = m.M
	if l != 0 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f != n {
		d = e
		goto a
	}
	if f <= 0 {
		goto c
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = base.B2i32(r == s)
a:
	return d
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn27948(m, o, p)
	a = m.M
	if q != 0 {
		d = e
		goto a
	}
	goto b
	goto b
}
func Fn25528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, b, c, f, g int32
	var h, i, j, k int64
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23950300
	d = 4
	b = l0 + d
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	c = l1 + d
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch f {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return l0
b:
	h = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	goto a
c:
	Fn25514(m, b, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
	return 0
}
func Fn25530(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, c, f, g int32
	var h, i, j, k int64
	if l0 == l1 {
		goto a
	}
	b = l0 + 4
	Fn25521(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	c = l1 + 4
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch f {
	case 0:
		goto a
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	return
c:
	h = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	goto a
d:
	Fn25514(m, b, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return
}
func Fn25561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, d, j, k, l, n, e, f, b, g, o, p, q, c int32
	_ = l
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < h {
		c = -1
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if i == 1 {
		goto c
	}
	d = Fn26376(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = Fn25400(m, k, 0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(e)+52))
	b = 0
d:
	g = b + 2
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1+b))))
	if o != 0 {
		b = g
		goto d
	}
	Fn25404(m, e, l1, (g-2)>>1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn26382(m, l0, l1, f, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = f
b:
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 30
	return -1
a:
	return 0
}
func Fn25576(m *base.Module) int32 {
	a := m.M
	var e, f, c, g, h, i, b, j, k, l, d, n int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[164]))
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[164])) = 0
	b = *(*int32)(unsafe.Add(a, _consts[165]))
	if b != 0 {
		goto f
	}
a:
	d = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = d
	*(*int32)(unsafe.Add(a, _consts[165])) = d
	n = m.G0
	m.G0 = n + 32
	return 1
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = Fn25575(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn24872(m, g)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto e
	}
b:
	return 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn25617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, g, h, i, j, k, l, n, o, d int32
	var e int64
	_ = n
	c = 0
	f = m.G0
	b = f - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g <= c {
		goto b
	}
	d = c
c:
	m.G0 = b + 80
	return d
b:
	e = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	Fn26649(m, b+16, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+44))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+16, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26647(m, b+16)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = base.B2i32(k != 0)
		goto c
	}
a:
	return 0
}
func Fn25639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, e, f, g, b, h, i, j, k, l, n, o int32
	var c int64
	_ = i
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l5)))
	if f <= 0 {
		goto b
	}
c:
	o = m.G0
	m.G0 = o + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l1&8192 != 0 {
		goto d
	}
	if l4 != 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l4)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(l4)+8)) = c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = Fn25690(m, g, l1, b, b+h, l3, l4, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.T0[l].(func(*base.Module, int32))(m, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto c
	}
e:
	return
}
func Fn25648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, e, f, g, h, b, i, j, k, l, n, o, p int32
	var c int64
	_ = j
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l5)))
	if f <= 0 {
		goto b
	}
c:
	p = m.G0
	m.G0 = p + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l1&8192 != 0 {
		goto d
	}
	if l4 != 0 {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l4)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(l4)+8)) = c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = Fn25698(m, g, l1, h, b, b+i, l3, l4, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.T0[n].(func(*base.Module, int32))(m, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
e:
	return
}
func Fn25669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, e, c, f, g, h, d, i int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = Fn26651(m, l2, 8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(h)
	if g&2 != 0 {
		d = 29
	} else {
		d = f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	if b != 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 0 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l3))) = 7
		}
	}
	return
}
func Fn25753(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l, n, o, p, q int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24037792
	b = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if c != 0 {
		goto f
	}
b:
	o = Fn25727(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = m.G0
	m.G0 = q + 32
	return o
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn26371(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn26767(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24872(m, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25754(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l, n, o, p, q, r int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24037792
	b = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if c != 0 {
		goto f
	}
b:
	o = Fn25727(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn24872(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = m.G0
	m.G0 = r + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn26371(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn26767(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24872(m, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.T0[l].(func(*base.Module, int32))(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25811(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, i, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if c != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[167]))
	if d == 2 {
		goto b
	}
	e = Fn26496(m, 25706368)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	b = Fn25405(m, 64)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[168])) = b
	Fn26125(m, 3, 17679)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn26497(m, 25706368)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	return k
c:
	return c + 36
a:
	return 0
d:
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	goto e
}
func Fn25913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var d int32
	_, _ = l, r
	e = m.G0
	b = e + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+20))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l1, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = Fn26376(m, o, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn26647(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = base.B2i32(p != 0)
c:
	m.G0 = b - -64
	return d
a:
	return 0
b:
	d = 0
	goto c
}
func Fn25917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i int32
	var b int64
	_, _ = c, g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24041536
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24040836
	c = Fn26640(m, l0+8, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24041296
	e = Fn25519(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn25528(m, l0+92, e)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		i = 2
		*(*uint16)(unsafe.Add(a, uint32(l0)+132)) = uint16(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 24307284
		return l0
	}
a:
	return 0
}
func Fn25929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, b, i, j, k, c, l, n, o, p, d int32
	_ = o
	e = 0
	f = Fn25928(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = m.G0
	b = h + -64
	m.G0 = b
	if l1 == 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < i {
		d = e
		goto b
	}
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	Fn25587(m, l1, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn25405(m, 264)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
c:
	o = Fn26647(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b - -64
	return d
a:
	return 0
d:
	Fn25897(m, c, l1, b, f, -1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, b, i, j, k, c, l, n, o, p, d int32
	_ = o
	e = 0
	f = Fn25928(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = m.G0
	b = h + -64
	m.G0 = b
	if l1 == 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < i {
		d = e
		goto b
	}
	j = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	Fn25587(m, l1, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn25405(m, 264)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
c:
	o = Fn26647(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = c
b:
	m.G0 = b - -64
	return d
a:
	return 0
d:
	Fn25897(m, c, l1, b, f, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, k, d, e, l, f, g, n, h, i, o, p, q int32
	var c int64
	_ = p
	b = Fn25405(m, 152)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	return b
a:
	return 0
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307056
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307000
	d = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[169])))
	if d != 0 {
		goto d
	}
	e = 25706520
e:
	Fn26560(m, b, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[169])))
	if f != 0 {
		goto f
	}
	g = 25706520
g:
	Fn26560(m, b, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[170]))
	if h != 0 {
		goto h
	}
	i = 25706520
i:
	Fn26560(m, b, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26581(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
d:
	e = d
	goto e
f:
	g = f
	goto g
h:
	i = h
	goto i
}
func Fn25982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	var b int32
	c = 0
	if l0 == l1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	g = *(*int32)(unsafe.Add(a, uint32(f-d)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i-d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if h != k {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l != n {
		b = c
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if e != o {
		b = c
		goto a
	}
	if e != 0 {
		goto d
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = base.B2i32(r == s)
a:
	return b
c:
	return 1
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p != q {
		b = c
		goto a
	}
	goto b
	goto b
}
func Fn25998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, f, h, i, d, g, j, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 <= i {
		b = 1
		goto a
	}
	d = 0
	if l2 == d {
		b = d
		goto a
	}
	g = Fn25406(m, e, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if g == 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3
	b = 1
a:
	return b
c:
	if l2 == 0 {
		b = c
		goto a
	}
	f = Fn25405(m, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f != 0 {
		goto d
	}
	b = c
	goto a
b:
	return 0
}
func Fn26071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, b, i, d, j, k, e, f int32
	c = 0
	Fn26072(m, l0, c, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h <= 0 {
		goto b
	}
	f = c
c:
	return f
a:
	return 0
b:
	b = Fn25405(m, 16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
		d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		e = d + (j-k)<<1
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	return 0
}
func Fn26106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, d, f, h, i, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 < b {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c < l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	d = l1
	f = c
d:
	if f <= d {
		e = 65535
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h+d<<1))))
	e = i
a:
	return e & 65535
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = b
	f = g
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	e = 65535
	goto a
}
func Fn26121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, k, b, c, e, f, d, g int32
	switch l2 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = h
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e <= c {
		goto f
	}
	d = e
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	g = d
h:
	return g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	c = b
	goto e
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = k + l1
	goto a
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = j + l1
	goto a
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = i + l1
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c <= f {
		g = c
		goto h
	}
	d = f
	goto g
}
func Fn26156(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, c, h, i, d, j, e, k, l, n int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto d
	}
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto e
	}
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto i
	}
b:
	Fn25407(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
a:
	n = m.G0
	m.G0 = n + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = b - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	if c != 0 {
		goto a
	}
	goto f
g:
	m.T0[d].(func(*base.Module, int32))(m, l0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto h
	}
c:
	return
i:
	Fn26356(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn26182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, ah, s, N, ai, aj, ak, al, O, P, z, am, an, ao, j, Q int32
	var R, S, ap, aq, A, k, l, t, u, T, U, v, c, d, w, V int32
	var W, X, B, C, Y, p, q, Z, f, aa, g, D, ar, ab, ac, as int32
	var E, at, F, G, au, x, y, ad, e, n, av, r, i, h, H, ae int32
	var o, I, J, K, af, ag, L int32
	_ = au
	b = 0
	ah = m.G0
	s = ah - 16
	m.G0 = s
	if l0 == b {
		o = b
		goto b
	}
	N = l1 >> 10
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ai <= N {
		o = b
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = l0 + al
	P = 3
	z = 1
	am = int32(*(*uint16)(unsafe.Add(a, uint32(O+N<<(uint(z)%32)))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(O+int32(uint32(l1)>>(uint(P)%32))&126+am<<(uint(z)%32)))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0+ak+an<<(uint(P)%32)+l1&15<<(uint(z)%32)))))
	j = *(*int32)(unsafe.Add(a, uint32(l0+aj+ao<<2)))
	if j == 0 {
		o = b
		goto b
	}
	if uint32(j) <= 2031615 {
		goto h
	}
	if j&536870912 != 0 {
		o = b
		goto b
	}
	if base.B2i32(l3 == 0)&(base.B2i32(uint32(j) < 1073741824)&base.B2i32(uint32(l1-63744) < 4294960896))&base.B2i32(uint32(l1-1114112) < 4294836224) != 0 {
		o = b
		goto b
	}
	H = j
	ae = 2
i:
	if H == -2147483647 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s+12))) = H
	o = ae
b:
	I = o
e:
	if I < 2 {
		L = b
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	K = int32(uint32(J)>>24) & 31
	if 3 < uint32(K) {
		L = b
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = J & 16777215
	af = 0
	if J < af {
		goto k
	}
	ag = af - K
l:
	L = ag
f:
	m.G0 = s + 16
	return L
a:
	if h != 0 {
		H = i
		ae = h
		goto i
	}
	I = 0
	goto e
m:
	i = c
	h = d
	goto a
h:
	Q = base.B2i32(l3 == 0)
	R = l1 - 63744
	S = l1 - 1114112
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = j
	k = b
	l = b
	t = b
	u = b
n:
	T = l0 + aq + A<<1
	U = l0 + ap + A<<2
	v = *(*int32)(unsafe.Add(a, uint32(U)))
	if v == 0 {
		c = t
		d = u
		goto d
	}
	if v&536870912 != 0 {
		c = t
		d = u
		goto d
	}
	if base.B2i32(uint32(v) < 1073741824)&(Q&(base.B2i32(uint32(R) < 4294960896)&base.B2i32(uint32(S) < 4294836224))) != 0 {
		c = t
		d = u
		goto d
	}
	c = v
	d = k + l + 2
d:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if k < b {
		goto o
	}
	if b <= l {
		goto m
	}
	W = 1
	X = b + l<<(uint(W)%32)
	B = k
	C = l + W
p:
	Y = 2
	p = T + Y
	q = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	Z = 0
	if uint32(w) < uint32(Y) {
		e = Z
		n = w
		goto c
	}
	f = Z
	aa = w
	g = w
q:
	if uint32(aa) <= 4 {
		goto r
	}
	F = base.I32_div_s(f+g, int32(2))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(p+F<<1))))
	au = base.B2i32(uint32(q&65535) < uint32(G))
	if uint32(q&65535) < uint32(G) {
		goto s
	}
	x = g
t:
	if uint32(q&65535) < uint32(G) {
		goto u
	}
	y = F
v:
	ad = x - y
	if 1 < ad {
		f = y
		aa = ad
		g = x
		goto q
	}
	e = y
	n = x
c:
	if n <= e {
		i = c
		h = d
		goto a
	}
	if e < 0 {
		i = c
		h = d
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(p+e<<1))))
	if av != q&65535 {
		i = c
		h = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(U+4+e<<2)))
	if uint32(r) < 16777216 {
		A = r
		k = B
		l = C
		t = c
		u = d
		goto n
	}
	if r&536870912 != 0 {
		i = c
		h = d
		goto a
	}
	if base.B2i32(uint32(r) < 1073741824)&base.B2i32(uint32(R) < 4294960896)&Q&base.B2i32(uint32(S) < 4294836224) != 0 {
		i = c
		h = d
		goto a
	}
	i = r
	h = B + C + 2
	goto a
o:
	V = 1
	X = b + k<<(uint(V)%32)
	B = k + V
	C = l
	goto p
r:
	D = q & 65535
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(p+f<<1))))
	if uint32(D) <= uint32(ar) {
		e = f
		n = g
		goto c
	}
	ab = 1
	ac = f + ab
	as = int32(*(*uint16)(unsafe.Add(a, uint32(p+ac<<(uint(ab)%32)))))
	if uint32(D) <= uint32(as) {
		goto w
	}
	E = f + 2
	if g <= E {
		goto g
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(p+E<<1))))
	if uint32(at) < uint32(D) {
		goto g
	}
	e = E
	n = g
	goto c
w:
	e = ac
	n = g
	goto c
g:
	e = f + 3
	n = g
	goto c
s:
	x = F
	goto t
u:
	y = f
	goto v
j:
	I = 1
	goto e
k:
	ag = K
	goto l
}
func Fn26264(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, d, e, g, h, i, c, j, k, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if g != 0 {
		h = 0
		*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(h)
		i = 32126
		*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(i)
		c = b + 14
	} else {
		c = b + 12
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l <= 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		Fn26168(m, n, b+12, c-b-11, l0+16, o, l0+24, l1, l2)
		a = m.M
	} else {
	}
	m.G0 = b + 16
	return
}
func Fn26301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b, l, n, o int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if e&128 != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	Fn26284(m, b, l1, l2, base.B2i32(l == 219), l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	o = m.G0
	m.G0 = o + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, f, 0, 55295)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, i, 57344, 1114111)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto d
	}
a:
	return
}
func Fn26364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, d, g, e, h, i, j, k, b int32
	c = 0
	f = m.G0
	d = f - 16
	m.G0 = d
	if l0 == c {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < g {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	b = c
a:
	m.G0 = d + 16
	return b
b:
	b = c
	goto a
c:
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	j = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	b = j
	goto a
d:
	h = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto a
	}
e:
	return 0
}
func Fn26387(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, c, d, i, e, f, j int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 <= g {
		goto d
	}
e:
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h - 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto a
	}
	m.T0[c].(func(*base.Module, int32))(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto f
	}
	f = 0
g:
	if f != 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 2147483648
	goto e
b:
	return
f:
	f = e
	goto g
h:
	m.T0[e].(func(*base.Module, int32))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn26392(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d, e, i, o, f, j, g, k, l, n, h int32
	a = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == a {
		return 0
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+4))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == 0 {
		h = a
	} else {
		if d <= 0 {
			h = a
		} else {
			i = 32
			o = base.I32_div_s(d-i, i)
			f = e
			j = a
			for {
				g = int32(*(*int8)(unsafe.Add(b, uint32(f))))
				if uint32((g-65)&255) < 26 {
					k = g | 32
				} else {
					k = g
				}
				l = j*37 + k&255
				n = f + o + 1
				if uint32(n) < uint32(e+d) {
					f = n
					j = l
					continue
				}
				break
				break
			}
			h = l
		}
	}
	return h
}
func Fn26441(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, b, g, d, h int32
	var e int64
	c = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g <= c {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	d = b + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(d))) = 23948564
	e = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	Fn26440(m, b+8, d, 0, l2)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto b
	}
	return
}
func Fn26480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, j, k, c, l, n int32
	if 1114112 <= uint32(l1) {
		d = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		return d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e <= l1 {
		f = *(*int32)(unsafe.Add(a, uint32(l0+44)))
		return f
	}
	b = int32(uint32(l1) >> 4)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b)+52)))
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		i = *(*int32)(unsafe.Add(a, uint32(h+b<<2)))
		return i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 2
	l = *(*int32)(unsafe.Add(a, uint32(k+b<<(uint(c)%32))))
	n = *(*int32)(unsafe.Add(a, uint32(j+l<<(uint(c)%32)+l1&15<<(uint(c)%32))))
	return n
}
func Fn26633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, c, d int32
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	if uint32(l1) <= 65535 {
		goto a
	}
	if 1114111 < uint32(l1) {
		goto b
	}
	f = int32(uint32(l1)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(f)
	b = l1&1023 | -9216
	c = 8
	d = 66
c:
	*(*uint16)(unsafe.Add(a, uint32(l0+c))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(d)
b:
	return l0
a:
	b = l1
	c = 6
	d = 34
	goto c
}
func Fn26658(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, f, a, g, h, d, i, j, e int32
	b = l1
	f = m.G0
	a = f - 16
	m.G0 = a
	if uint32(b) <= 65535 {
		goto a
	}
	if 1114111 < uint32(b) {
		e = l0
		goto b
	}
	g = b&1023 | 56320
	*(*uint16)(unsafe.Add(c, uint32(a)+14)) = uint16(g)
	h = int32(uint32(b)>>10) - 10304
	*(*uint16)(unsafe.Add(c, uint32(a)+12)) = uint16(h)
	d = 2
c:
	i = Fn26628(m, l0, a+12, 0, d)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	e = i
b:
	m.G0 = a + 16
	return e
a:
	*(*uint16)(unsafe.Add(c, uint32(a)+12)) = uint16(b)
	d = 1
	goto c
d:
	return 0
}
func Fn26665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, d, i, e, f, j, k, g int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if b < c {
		goto a
	}
	d = b >> 5
b:
	if uint32(l1) < uint32(d) {
		goto c
	}
	g = c
d:
	return g
a:
	d = h
	goto b
c:
	if l1 <= 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b&2 != 0 {
		goto f
	}
	e = i
g:
	f = l1<<1 + e
	j = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if j&-1024 != 56320 {
		goto h
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(f-2))))
	g = l1 - base.B2i32(k&64512 == 55296)
	goto d
e:
	return l1
f:
	e = l0 + 6
	goto g
h:
	return l1
}
func Fn26682(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, d, l, e, n, o, b, f, g, h, i, p, q, j int32
	k = l2
	c = 0
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = -1
	n = Fn26635(m, l0, e, e, 1, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	if n == 0 {
	} else {
		if d < 0 {
			b = l
		} else {
			b = d >> 5
		}
		if b <= 0 {
		} else {
			f = b - 1
			if uint32(l1) < uint32(f) {
				g = l1
			} else {
				g = f
			}
			h = 0
			if h <= l1 {
				i = g
			} else {
				i = h
			}
			p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
			if q&2 != 0 {
				j = l0 + 6
			} else {
				j = p
			}
			*(*uint16)(unsafe.Add(a, uint32(i<<1+j))) = uint16(k)
		}
	}
	return
}
func Fn26683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var b, e, a, f, g, d, h, i int32
	_ = h
	b = l3
	e = m.G0
	a = e - 16
	m.G0 = a
	if uint32(b) <= 65535 {
		*(*uint16)(unsafe.Add(c, uint32(a)+12)) = uint16(b)
		d = 1
	} else {
		if 1114111 < uint32(b) {
			d = 0
		} else {
			f = b&1023 | 56320
			*(*uint16)(unsafe.Add(c, uint32(a)+14)) = uint16(f)
			g = int32(uint32(b)>>10) - 10304
			*(*uint16)(unsafe.Add(c, uint32(a)+12)) = uint16(g)
			d = 2
		}
	}
	h = Fn26644(m, l0, l1, l2, a+12, 0, d)
	c = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn26824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, d, e, i, j, b, k, f, g int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h <= c {
		goto a
	}
	g = c
b:
	return g
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d&-268435456 != 805306368 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 17
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		g = f
		goto b
	}
	e = d & 268435455
	if e != 0 {
		goto c
	}
	b = 24325648
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	return b + 4
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = j + e<<2
	goto d
}
func Fn26827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, d, e, i, j, b, k, f, g int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h <= c {
		goto a
	}
	g = c
b:
	return g
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d&-268435456 != -536870912 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 17
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		g = f
		goto b
	}
	e = d & 268435455
	if e != 0 {
		goto c
	}
	b = 24325656
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	return b + 4
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = j + e<<2
	goto d
}
func Fn26828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, d, e, i, j, b, k, f, g int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h <= c {
		goto a
	}
	g = c
b:
	return g
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d&-268435456 != 268435456 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 17
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		g = f
		goto b
	}
	e = d & 268435455
	if e != 0 {
		goto c
	}
	b = 24325656
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	return b + 4
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = j + e<<2
	goto d
}
func Fn26925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, j, k, l, c, d, n int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < g {
		c = l0
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < k {
		c = b
		goto a
	}
	if b == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l & -9
	c = b
a:
	d = c
e:
	n = m.G0
	m.G0 = n + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	d = 0
	goto e
}
func Fn26932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, c, d, j, k, l int32
	var n int64
	b = Fn26933(m, l0, l1, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	n = m.T0[h].(func(*base.Module, int32) int64)(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = base.I32_wrap_i64(n) + 1
	d = Fn25405(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l | 32
b:
	return b
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	base.MemoryCopy(m, d, k, c)
	goto e
}
func Fn26961(m *base.Module, l0 int32) int32 {
	var b, c, a int32
	b = 0
	if l0 < 32 {
		goto b
	}
	if uint32(l0) < 127 {
		a = b
		goto a
	}
	if uint32(l0) < 160 {
		goto c
	}
	if uint32(l0) < 55296 {
		a = b
		goto a
	}
	c = 65534
	if l0&c == c {
		goto d
	}
	if uint32(l0) < 57344 {
		goto e
	}
	if uint32(l0-64976) < 32 {
		a = 1
		goto a
	}
	a = base.B2i32(1114111 < uint32(l0))
a:
	return a
b:
	return 1
c:
	return 1
d:
	return 1
e:
	return 1
}
func Fn26963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, f, r, d, j, g, s, k, h, l, b, n, e, t, o, p int32
	var c, q int32
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	f = base.I32_extend16_s(i)
	if i&17 != 0 {
		d = 0
		goto b
	}
	if f&2 != 0 {
		d = l0 + 6
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = r
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = d + j<<1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f < 0 {
		goto c
	}
	k = f >> 5
d:
	h = k - j
	if h <= 0 {
		c = g
		goto a
	}
	l = 1
	b = g
	n = h + l
e:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 256 <= uint32(e) {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))))
	if t&4 == 0 {
		c = b
		goto a
	}
g:
	o = 1
	p = n - o
	if o < p {
		b = b + 2
		n = p
		goto e
	}
	c = g + h<<(uint(l)%32)
a:
	q = (c - d) >> 1
	if l2 != 0 {
		goto h
	}
i:
	return q
c:
	k = s
	goto d
f:
	if uint32((e-8234)&65535) < 65508 {
		c = b
		goto a
	}
	if 24 <= uint32((e-8208)&65535) {
		goto g
	}
	c = b
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto i
}
func Fn26998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, d, g int32
	var e int64
	c = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24329684
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f <= c {
		goto a
	}
b:
	return l0
a:
	if uint32(l1-536870912) < 3758096385 {
		goto c
	}
	b = l1
d:
	d = Fn25405(m, b<<2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	goto b
c:
	b = 8
	goto d
e:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return l0
}
func Fn27007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, d, e, f, i, j, c, g, k int32
	if l2 < 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h <= l2 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = l2 << 2
	e = *(*int32)(unsafe.Add(a, uint32(b+d)))
	if e == 0 {
		c = b
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		c = b
		goto b
	}
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = j
b:
	*(*int32)(unsafe.Add(a, uint32(d+c))) = l1
	return
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		goto e
	}
d:
	return
c:
	return
e:
	m.T0[g].(func(*base.Module, int32))(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn27011(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, o, p, e, c, f, q, g, h, r, i, j, s, k, l int32
	var n int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b < d {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		p = *(*int32)(unsafe.Add(a, uint32(0+o)))
		e = d - 1
		if e != 0 {
			c = b
			f = b
			for {
				q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				g = q + c
				h = 4
				r = *(*int32)(unsafe.Add(a, uint32(g+h)))
				*(*int32)(unsafe.Add(a, uint32(g))) = r
				i = 1
				j = f + i
				s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				k = s - i
				if j < k {
					c = c + h
					f = j
					continue
				}
				break
				break
			}
			l = k
		} else {
			l = e
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		n = p
	} else {
		n = b
	}
	return n
}
func Fn27086(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	switch d {
	case 0, 1:
		goto d
	case 2:
		goto e
	default:
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = l1
	goto c
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	switch f {
	case 0, 7:
		goto f
	default:
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 1
	return
f:
	Fn27091(m, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
	return
}
func Fn27114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, e, f, i, g, j, d int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = 0
	if base.B2i32(l1 < e)&base.B2i32(f <= l1) == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g+l1*28)))
	d = j
a:
	m.G0 = b + 16
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e - 1
	Fn27078(m, l0+100, 8952559, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = c
		goto a
	}
	return 0
}
func Fn27116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, e, f, i, g, j, d int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = 0
	if base.B2i32(l1 < e)&base.B2i32(f <= l1) == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g+l1*28)+4))
	d = j
a:
	m.G0 = b + 16
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e - 1
	Fn27078(m, l0+100, 8952559, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = c
		goto a
	}
	return 0
}
func Fn27117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, e, f, i, g, j, d int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = 0
	if base.B2i32(l1 < e)&base.B2i32(f <= l1) == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g+l1*28)+16))
	d = j
a:
	m.G0 = b + 16
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e - 1
	Fn27078(m, l0+100, 8952559, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = c
		goto a
	}
	return 0
}
func Fn27118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, e, f, i, g, j, d int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = 0
	if base.B2i32(l1 < e)&base.B2i32(f <= l1) == f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g+l1*28)+20))
	d = j
a:
	m.G0 = b + 16
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e - 1
	Fn27078(m, l0+100, 8952559, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = c
		goto a
	}
	return 0
}
func Fn27156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, h, f, i, q, b, C, r, D, k, s, c, E, t, u, l int32
	var g, j, v, d, F, w, G, n, x, e, H, y, z, o, I, J int32
	var A, B int32
	p = l0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+660))
	if p == 0 {
		goto g
	}
	g = h + 5
	j = *(*int32)(unsafe.Add(a, uint32(l1)+656))
	if uint32(j) < uint32(g) {
		goto h
	}
	z = 0
i:
	o = z
e:
	if o != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+660))
	*(*uint8)(unsafe.Add(a, uint32(I+J))) = uint8(p)
	A = h + 1
	B = g
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+668)) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+664)) = A
	return 0
g:
	f = h + 4
	i = *(*int32)(unsafe.Add(a, uint32(l1)+656))
	if uint32(i) < uint32(f) {
		goto l
	}
	u = 0
m:
	l = u
f:
	if l == 0 {
		A = h
		B = f
		goto k
	}
	return -1
l:
	q = i
n:
	b = q << 1
	if 0 < b {
		goto o
	}
p:
	if uint32(b) < uint32(f) {
		k = i
		goto a
	}
	if b <= 0 {
		k = i
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	r = Fn27980(m, C, b)
	a = m.M
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+656)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+652)) = r
	l = 0
	goto f
o:
	if uint32(b) < uint32(f) {
		q = b
		goto n
	}
	goto p
a:
	s = k
r:
	c = s - -8192
	if 0 < c {
		goto s
	}
t:
	if uint32(c) < uint32(f) {
		goto b
	}
	if c <= 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	t = Fn27980(m, E, c)
	a = m.M
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+656)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+652)) = t
	l = 0
	goto f
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+656))
	k = D
	goto a
s:
	if uint32(c) < uint32(f) {
		s = c
		goto r
	}
	goto t
b:
	Fn27193(m, l1+724, 9314235)
	a = m.M
	u = -1
	goto m
h:
	v = j
u:
	d = v << 1
	if 0 < d {
		goto v
	}
w:
	if uint32(d) < uint32(g) {
		n = j
		goto c
	}
	if d <= 0 {
		n = j
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	w = Fn27980(m, F, d)
	a = m.M
	if w == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+656)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+652)) = w
	o = 0
	goto e
v:
	if uint32(d) < uint32(g) {
		v = d
		goto u
	}
	goto w
c:
	x = n
y:
	e = x - -8192
	if 0 < e {
		goto z
	}
A:
	if uint32(e) < uint32(g) {
		goto d
	}
	if e <= 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+652))
	y = Fn27980(m, H, e)
	a = m.M
	if y == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+656)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+652)) = y
	o = 0
	goto e
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+656))
	n = G
	goto c
z:
	if uint32(e) < uint32(g) {
		x = e
		goto y
	}
	goto A
d:
	Fn27193(m, l1+724, 9314235)
	a = m.M
	z = -1
	goto i
j:
	return -1
}
func Fn27189(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, g, f int32
	if l0 != 0 {
		goto a
	}
b:
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 24330144 {
		goto c
	}
	e = 256
	b = Fn27977(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b == 0 {
		goto d
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
	f = e
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	goto b
c:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24330144
	f = 0
	goto e
}
func Fn27238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, c, d, e, f, g, h, q, r int32
	b = Fn27291(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	j = Fn27292(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 0 {
		goto b
	}
	l = Fn27293(m, b, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		goto b
	}
	o = Fn27294(m, b, l3, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= o {
		goto d
	}
b:
	if b == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == 1 {
		goto g
	}
	e = 8511821
h:
	if d == 2 {
		goto i
	}
	f = e
j:
	g = f
k:
	h = g
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	Fn27295(m, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return -1
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8397341
	return -1
d:
	Fn27295(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
e:
	h = 8397341
	goto l
f:
	g = c
	goto k
g:
	e = 8711214
	goto h
i:
	f = 8805110
	goto j
}
func Fn27239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, c, d, e, f, g, h, q, r int32
	b = Fn27297(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	j = Fn27298(m, b, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 0 {
		goto b
	}
	l = Fn27299(m, b, 8411327, 10)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		goto b
	}
	o = Fn27300(m, b, l3, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= o {
		goto d
	}
b:
	if b == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 1 {
		goto g
	}
	e = 8511821
h:
	if d == 2 {
		goto i
	}
	f = e
j:
	g = f
k:
	h = g
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	Fn27301(m, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return -1
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8397341
	return -1
d:
	Fn27301(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
e:
	h = 8397341
	goto l
f:
	g = c
	goto k
g:
	e = 8711214
	goto h
i:
	f = 8805110
	goto j
}
func Fn27240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, c, d, e, f, g, h, q, r int32
	b = Fn27297(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	j = Fn27298(m, b, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 0 {
		goto b
	}
	l = Fn27299(m, b, 8411338, 10)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		goto b
	}
	o = Fn27300(m, b, l3, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= o {
		goto d
	}
b:
	if b == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 1 {
		goto g
	}
	e = 8511821
h:
	if d == 2 {
		goto i
	}
	f = e
j:
	g = f
k:
	h = g
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	Fn27301(m, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return -1
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8397341
	return -1
d:
	Fn27301(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
e:
	h = 8397341
	goto l
f:
	g = c
	goto k
g:
	e = 8711214
	goto h
i:
	f = 8805110
	goto j
}
func Fn27268(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, i, j, k, d, b, q, r, e, l, n, s, h, f, a, o int32
	var p int32
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	i = base.I32_extend8_s(g)
	if 0 <= i {
		goto g
	}
	if g&224 == 192 {
		d = 2
		goto c
	}
	if g&240 == 224 {
		d = 3
		goto c
	}
	if g&248 == 240 {
		goto h
	}
	k = 1
i:
	d = k
c:
	if d <= l1 {
		goto j
	}
	p = -1
k:
	return p
g:
	if i != 0 {
		goto l
	}
	j = -1
m:
	return j
l:
	j = 1
	goto m
h:
	k = 4
	goto i
j:
	b = 0
	switch d - 1 {
	case 0:
		goto n
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto o
	default:
		a = b
	}
a:
	if a != 0 {
		goto p
	}
	o = -1
q:
	p = o
	goto k
b:
	a = base.B2i32(uint32(f&255) < 245)
	goto a
f:
	if base.I32_extend8_s(h) < -62 {
		a = b
		goto a
	}
	f = h
	goto b
n:
	s = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	h = s
	goto f
d:
	e = int32(*(*int8)(unsafe.Add(c, uint32(l0)+1)))
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch l - 224 {
	case 0:
		goto r
	default:
	case 13:
		goto s
	case 16:
		goto t
	case 20:
		goto u
	}
	if e <= -65 {
		h = l
		goto f
	}
	a = b
	goto a
e:
	r = int32(*(*int8)(unsafe.Add(c, uint32(l0)+2)))
	if -65 < r {
		a = b
		goto a
	}
	goto d
o:
	q = int32(*(*int8)(unsafe.Add(c, uint32(l0)+3)))
	if -65 < q {
		a = b
		goto a
	}
	goto e
u:
	if -113 < e {
		a = b
		goto a
	}
	f = 244
	goto b
t:
	if uint32((e - -64)&255) < 208 {
		a = b
		goto a
	}
	f = 240
	goto b
s:
	if -97 < e {
		a = b
		goto a
	}
	f = 237
	goto b
r:
	n = 224
	if uint32(n) <= uint32((e - -64)&255) {
		f = n
		goto b
	}
	a = b
	goto a
p:
	o = d
	goto q
}
func Fn27281(m *base.Module, l0 int32, l1 int32) int32 {
	i := m.M
	var c, a, d, f, e, g, h, b int32
	if l1 <= 0 {
		b = l0
		goto a
	}
	c = l1
	a = l0
b:
	d = int32(*(*int8)(unsafe.Add(i, uint32(a))))
	if 0 <= d {
		goto c
	}
	if c == 1 {
		b = a
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(i, uint32(a)+1)))
	if base.B2i32(d == -115)&base.B2i32(f == 32) != 0 {
		b = a
		goto a
	}
	if f&255 == 0 {
		b = a
		goto a
	}
	e = 2
d:
	g = e + a
	h = c - e
	if 0 < h {
		c = h
		a = g
		goto b
	}
	b = g
a:
	return b - l0
c:
	if d == 0 {
		b = a
		goto a
	}
	e = 1
	goto d
}
func Fn27305(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A int32
	a = Fn16288(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 1 {
		goto b
	}
	Fn16284(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn16288(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 1 {
		goto b
	}
	Fn16284(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn16288(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 1 {
		goto b
	}
	Fn16284(m)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn16288(m)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 1 {
		goto b
	}
	Fn16284(m)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn16288(m)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 1 {
		goto b
	}
	Fn16284(m)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn16288(m)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 1 {
		goto b
	}
	Fn16284(m)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn16288(m)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 1 {
		goto b
	}
	Fn16284(m)
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn16288(m)
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 1 {
		goto b
	}
	Fn16284(m)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = Fn16295(m, l0, l1)
	A = m.ExcPending
	if A == 0 {
		return base.B2i32(z == 1)
	}
a:
	return 0
}
func Fn27306(m *base.Module, l0 int32, l1 int32) int32 {
	i := m.M
	var d, e, a, b, c, f, g, h int32
	d = l0
	e = l1
b:
	a = int32(*(*uint8)(unsafe.Add(i, uint32(d))))
	b = int32(*(*uint8)(unsafe.Add(i, uint32(e))))
	if a == b {
		g = a
		goto a
	}
	if uint32((a-65)&255) < 26 {
		goto c
	}
	c = a
d:
	if uint32((b-65)&255) < 26 {
		goto e
	}
	f = b
f:
	if c == f {
		g = c
		goto a
	}
	return c - f
g:
	return 0
a:
	h = 1
	if g != 0 {
		d = d + h
		e = e + h
		goto b
	}
	goto g
c:
	c = a | 32
	goto d
e:
	f = b | 32
	goto f
}
func Fn27601(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	a := m.M
	var c, b, e int64
	var f, d int32
	if l3 != 0 {
		goto a
	}
b:
	return 1
a:
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	b = c + l3
	if uint64(c) <= uint64(b) {
		goto c
	}
d:
	if l4 != 0 {
		goto e
	}
f:
	return 0
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn27980(m, f, base.I32_wrap_i64(l2*b))
	a = m.M
	if d == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto b
c:
	e = base.I64_div_u_s(int64(4294967295), l2)
	if uint64(b) <= uint64(e) {
		goto g
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 14
	goto f
h:
	if l4 != 0 {
		goto i
	}
j:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 14
	goto j
}
func Fn27612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, h, d, e, f int32
	b = Fn27977(m, 76)
	a = m.M
	if b == 0 {
		g = *(*int32)(unsafe.Add(a, _consts[64]))
		if l2 != 0 {
			*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
			*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		} else {
		}
		return b
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(c)
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	if l1 == 65535 {
		d = 8
	} else {
		d = 9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = 9
	if uint32(e) <= uint32(l1-1) {
		f = e
	} else {
		f = l1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return b
}
func Fn27619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, e, f int32
	b = Fn27977(m, 76)
	a = m.M
	if b == 0 {
		g = *(*int32)(unsafe.Add(a, _consts[64]))
		if l2 != 0 {
			*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
			*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		} else {
		}
		return b
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	if l1 == 65535 {
		d = 8
	} else {
		d = 9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = 9
	if uint32(e) <= uint32(l1-1) {
		f = e
	} else {
		f = l1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	return b
}
func Fn27653(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var g, b, d, h, i, e, j, f, c int32
	var k int64
	g = m.G0
	b = g - 16
	m.G0 = b
	d = -1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if h != 0 {
		c = d
		goto a
	}
	if uint32(l2) <= 2 {
		goto b
	}
c:
	e = l0 + 12
	if e != 0 {
		goto d
	}
e:
	c = d
a:
	m.G0 = b + 16
	return c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(b))) = l1
	k = Fn27609(m, l0, b, 16, 6)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto g
	}
	if k < 0 {
		c = d
		goto a
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(f)
	c = f
	goto a
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		goto f
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 18
	goto e
g:
	return 0
}
func Fn27655(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var f, b, g, c, h, d, i, e int32
	var j int64
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = l1
	j = Fn27609(m, l0, b, 16, 12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	e = base.I32_wrap_i64(j >> 63)
a:
	m.G0 = b + 16
	return e
b:
	c = l0 + 12
	if c != 0 {
		goto e
	}
f:
	e = -1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 28
	goto f
c:
	d = l0 + 12
	if d != 0 {
		goto g
	}
h:
	e = -1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 18
	goto h
d:
	return 0
}
func Fn27768(m *base.Module) {
	a := m.M
	var b, c, d int32
	b = 25709512
	*(*int32)(unsafe.Add(a, _consts[172])) = b
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
	c = 8388608
	*(*int32)(unsafe.Add(a, _consts[174])) = c
	*(*int32)(unsafe.Add(a, _consts[175])) = c
	d = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, _consts[177])) = d
	*(*int32)(unsafe.Add(a, _consts[178])) = c
	*(*int32)(unsafe.Add(a, _consts[179])) = b
	*(*int32)(unsafe.Add(a, _consts[180])) = b
	return
}
func Fn27869(m *base.Module, l0 int32) int32 {
	i := m.M
	var d, a, b, e, f, c, g, j, h int32
	if l0 == 0 {
		return 0
	}
	if l0 != 0 {
		d = 24624428
		for {
			a = d + 4
			b = *(*int32)(unsafe.Add(i, uint32(a)))
			if l0 != b {
				e = b
			} else {
				e = 0
			}
			if e != 0 {
				d = a
				continue
			}
			break
			break
		}
		if b != 0 {
			f = a
		} else {
			f = 0
		}
		h = f
	} else {
		c = 0
		for {
			g = c + 4
			j = *(*int32)(unsafe.Add(i, uint32(c)+uint32(_consts[181])))
			if j != 0 {
				c = g
				continue
			}
			break
			break
		}
		h = (g-4)&-4 + 24624432
	}
	return base.B2i32(h != 0)
}
func Fn27922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, i, b, f, g, j, h, c, k, l, n, d int32
	e = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	f = -1
	g = Fn27923(m, e, e, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if g < 0 {
		d = f
		goto b
	}
	h = g + 1
	c = Fn27977(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c == 0 {
		d = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = Fn27923(m, c, h, l1, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn27939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h int32
	var i int64
	d = m.G0
	a = d - 128
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	c = -1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = base.I64_extend_i32_s(l0 - l0)
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = c
	i = Fn27936(m, a, l2, 1, 4294967295)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if l1 != 0 {
		f = *(*int32)(unsafe.Add(b, uint32(a)+104))
		g = *(*int32)(unsafe.Add(b, uint32(a)+4))
		h = *(*int32)(unsafe.Add(b, uint32(a)+40))
		*(*int32)(unsafe.Add(b, uint32(l1))) = f + (l0 + (g - h))
	} else {
	}
	m.G0 = a + 128
	return base.I32_wrap_i64(i)
}
func Fn27940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h int32
	var i int64
	d = m.G0
	a = d - 128
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	c = -1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = base.I64_extend_i32_s(l0 - l0)
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = c
	i = Fn27936(m, a, l2, 1, 2147483648)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if l1 != 0 {
		f = *(*int32)(unsafe.Add(b, uint32(a)+104))
		g = *(*int32)(unsafe.Add(b, uint32(a)+4))
		h = *(*int32)(unsafe.Add(b, uint32(a)+40))
		*(*int32)(unsafe.Add(b, uint32(l1))) = f + (l0 + (g - h))
	} else {
	}
	m.G0 = a + 128
	return base.I32_wrap_i64(i)
}
