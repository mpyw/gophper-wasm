//go:build !arm64 && !amd64

package p157

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p156"
	"math"
	"unsafe"
)

func Fn350(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, j, k, l, n, o, p, q int32
	var d, e, f, g, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int64
	var U, V, h, i, W, X int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if j != 3 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if k != 3 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Fn27948(m, n, p)
	a = m.M
	if q != 0 {
		goto c
	}
	d = *(*int64)(unsafe.Add(a, uint32(c)))
	e = *(*int64)(unsafe.Add(a, uint32(b)))
	if e < d {
		goto a
	}
	if d != e {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(c)+8))
	g = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if g < f {
		goto a
	}
	if f != g {
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(c)+16))
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if s < r {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(c)+16))
	u = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if t == u {
		goto g
	}
e:
	x = *(*int64)(unsafe.Add(a, uint32(c)+16))
	y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if x != y {
		goto f
	}
	z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if z != A {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(c)+32))
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if C < B {
		goto a
	}
f:
	D = *(*int64)(unsafe.Add(a, uint32(c)+16))
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if D != E {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(c)+24))
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if F != G {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(c)+32))
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if H != I {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(c)+40))
	K = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if K < J {
		goto a
	}
d:
	L = *(*int64)(unsafe.Add(a, uint32(c)+16))
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if L != N {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(c)+24))
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if O != P {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)+32))
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if Q != R {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(c)+40))
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if S != T {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(c)+48))
	V = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if V < U {
		goto a
	}
b:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto b
c:
	h = *(*int64)(unsafe.Add(a, uint32(c)+176))
	i = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if i < h {
		goto a
	}
	if h != i {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)+48))
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if W <= X {
		goto b
	}
	goto a
g:
	v = *(*int64)(unsafe.Add(a, uint32(c)+24))
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if w < v {
		goto a
	}
	goto e
	goto e
}
func Fn538(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, g, c, t, h, e, u, i, v int32
	var w, x, j, d, y, k, f, z, A int32
	l = m.G0
	b = l - 96
	m.G0 = b
	n = Fn11253(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	p = Fn27955(m, l1)
	a = m.M
	Fn9579(m, l0, l1, p, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn15620(m, l2, 8426733, b+32, 64, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 0 < r {
		goto b
	}
c:
	w = Fn15620(m, l2, 8990353, b+32, 64, b+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < w {
		goto d
	}
e:
	m.G0 = b + 96
	return
a:
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = Fn9485(m, g&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e != 0 {
		goto f
	}
g:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(h+e))) = uint8(u)
	i = 8
	Fn9576(m, b+i, 8406805, i, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
f:
	base.MemoryCopy(m, h, b+32, e)
	goto g
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = Fn9485(m, j&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f != 0 {
		goto h
	}
i:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(f+k))) = uint8(z)
	Fn9576(m, b+8, 8407647, 7, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
h:
	base.MemoryCopy(m, k, b+32, f)
	goto i
}
func Fn1044(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, w, P, f, Q, g, c, R, k, h, S, x, T, l int32
	var n, y, z, A, i, B, j, C, U, d, o, D, E, p, q, F int32
	var V, W, G, r, H, s, I, t, u, X, Y, Z, v, aa, ab, ac int32
	var ad, ae, J, af, K, ag, e, ah, ai, aj, ak, al, L int32
	N = m.G0
	b = N - 16
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != 2 {
		goto g
	}
	g = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 8 {
		goto h
	}
	v = c
i:
	if v == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Fn9525(m, 3, 1, ab+16, 0, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	w = 2
	Fn9524(m, w, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto b
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	af = *(*int32)(unsafe.Add(a, uint32(d-56)))
	K = Fn21650(m, af, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ah != 0 {
		goto k
	}
	Fn11797(m, e+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 4
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
e:
	L = 4
	*(*int32)(unsafe.Add(a, uint32(d-L))) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto b
l:
	ad = Fn11633(m, u, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	J = ad
	goto d
h:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		d = k
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if h == c {
		d = k
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if S&1 != 0 {
		goto m
	}
	A = h
n:
	i = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(i == c)
	if i == c {
		j = B
		goto c
	}
	if i != 0 {
		A = i
		goto n
	}
	j = B
c:
	C = j
o:
	if C == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	d = U
f:
	o = d - 52
	D = b + 8
	if D != 0 {
		goto q
	}
	E = o + 24
r:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	if p != 0 {
		goto s
	}
	q = 0
t:
	if q != 0 {
		goto u
	}
v:
	u = l0 - -64
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if X != 4 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	J = Y
	goto d
p:
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Z
	goto i
m:
	x = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if x == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+288))
	l = T
	n = x - 1
x:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = base.B2i32(y == c)
	if y == c {
		j = z
		goto c
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto x
	}
	j = z
	goto c
w:
	C = 0
	goto o
q:
	E = D
	goto r
s:
	q = p + 8
	goto t
u:
	F = q
y:
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	Fn981(m, V-504, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	G = b + 8
	if G != 0 {
		goto z
	}
	r = o + 24
A:
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == 0 {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto C
	}
	I = 0
D:
	t = I
E:
	if t != 0 {
		F = t
		goto y
	}
	goto v
z:
	r = G
	goto A
B:
	t = 0
	goto E
C:
	I = s + 8
	goto D
j:
	Fn9525(m, 9, 1, 0, 18, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9634(m, e, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, O, c, P, u, Q, h, b, R, S, e, T, v, U, i, j int32
	var w, x, y, f, z, g, A, V, k, B, l, W, C, D, X, Y int32
	var Z, n, o, E, F, aa, ab, ac, ad, ae, af, G, H, ag, I, ah int32
	var J, K, L, N, p, q, r, s, t, ai int32
	d = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 3 {
		goto h
	}
	h = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 8 {
		goto i
	}
	k = b
j:
	B = 1
	if k != 0 {
		goto k
	}
	p = 9
	q = h
	r = d
	s = B
	t = 18
d:
	Fn9525(m, p, s, r, t, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	return
h:
	u = 3
	Fn9524(m, u, u)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		p = 1
		q = d
		r = d
		s = d
		t = 0
		goto d
	}
a:
	return
f:
	p = N
	q = J
	r = K
	s = L
	t = 0
	goto d
k:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	J = h
	K = ah + 16
	L = B
	N = 3
	goto f
b:
	l = l0 - -64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W == 4 {
		goto l
	}
	D = 2
	X = Fn9548(m, l, c+12, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = Z
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	E = 1
	if uint32(n-E) <= uint32(E) {
		goto o
	}
	Fn9533(m, 2, 8645942, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o-4))) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
i:
	if b == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if e == b {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if T&1 != 0 {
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
	if A != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	k = V
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if v == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = U
	j = v - 1
t:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = base.B2i32(w == b)
	if w == b {
		g = x
		goto c
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto t
	}
	g = x
	goto c
s:
	A = 0
	goto r
l:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	n = C
	goto n
m:
	J = l
	K = d
	L = D
	N = 9
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	H = Fn21428(m, aa, n, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o-4))) = H
	if H != 0 {
		goto u
	}
	I = 3
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto e
w:
	ae = Fn11633(m, F, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	G = ae
	goto g
o:
	F = l0 + 80
	aa = *(*int32)(unsafe.Add(a, uint32(o-8)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ab != 4 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ac
	goto g
u:
	I = 2
	goto v
}
func Fn1268(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, x, e, k, y, l, z, f, A, B, n, o, C, p, q, r int32
	var s, D, g, t, b, u, E, F, G, v, H, c, h, I, J, K int32
	var L, N, O, P, Q, i, R, S, d, T, U, w, V int32
	_ = O
	j = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	k = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != k {
		goto e
	}
	f = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto f
	}
	n = 1
	o = Fn9542(m, f, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		g = o
		goto c
	}
	p = 9
	q = f
	r = n
	s = 4
g:
	Fn9525(m, p, r, 0, s, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = t - 16
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if l2 != 0 {
		goto i
	}
	S = m.G0
	d = S - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	T = Fn1478(m, v, b, g, 756, d+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
k:
	m.G0 = d + 16
	goto b
e:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		p = k
		q = j
		r = j
		s = 0
		goto g
	}
a:
	return
f:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	g = B
	goto c
h:
	E = *(*int32)(unsafe.Add(a, uint32(t)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	Fn11869(m, 0, 9034556, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	H = m.G0
	c = H - 16
	m.G0 = c
	h = Fn11253(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	J = Fn1478(m, v, b, g, 757, c+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = Fn9569(m, l1, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(Q-16)))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+42)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 9906512
m:
	m.G0 = c + 16
	goto b
l:
	Fn11314(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
n:
	Fn1506(m, w, l1, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto k
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w != 0 {
		goto n
	}
	goto d
	goto d
}
func Fn1414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, aA, R, S, T, r, s, U, aB, V, aC, W, t, X, u int32
	var aD, Y, Z, aa, v, w, ab, aE, ac, aF, ad, x, ae, y, j, k int32
	var e, af, z, A, B, ag, aG, ah, f, aH, aI, ai, c, g, C, aj int32
	var D, ak, aJ, aK, al, aL, l, am, aM, n, an, E, F, ao, aN, ap int32
	var o, G, H, I, aq, aO, ar, h, J, as, K, L, at, aP, au, p int32
	var av, aw, aQ, ax, N, O, aR, P, aS, ay, q, aT, az, Q, d int32
	i = 0
	b = l0
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch aA - 1 {
	case 0:
		goto n
	default:
	case 8, 12:
		goto o
	case 10, 13:
		d = i
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if P == 0 {
		d = i
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aS == 1 {
		b = P
		goto h
	}
	d = i
a:
	return d
o:
	if b == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ay == 0 {
		goto i
	}
	q = ay
p:
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aT == 1 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if az != 0 {
		q = az
		goto p
	}
i:
	Q = 0
r:
	if Q != 0 {
		b = Q
		goto h
	}
	d = i
	goto a
n:
	if l1 == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if R == 3 {
		goto s
	}
	Y = R
t:
	if Y != 5 {
		goto j
	}
	Z = l1 + 16
	aa = 8527451
	if Z == aa {
		goto u
	}
	v = Z
	w = aa
	ab = 5
v:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[3]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[3]))))
	if ac == ad {
		goto w
	}
	y = ac - ad
k:
	if y == 0 {
		return 9212347
	}
j:
	j = l1 + 16
	if l1 != 0 {
		goto x
	}
	k = 0
y:
	e = b
z:
	af = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if af == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if z == k {
		goto A
	}
	if z == 0 {
		goto B
	}
	if k == 0 {
		goto C
	}
	A = z
	B = k
D:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ag != aG {
		goto E
	}
	ah = 1
	if ag != 0 {
		A = A + ah
		B = B + ah
		goto D
	}
	f = 1
c:
	if f == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	return aI
s:
	S = l1 + 16
	T = 8708488
	if S == T {
		goto F
	}
	r = S
	s = T
	U = 3
G:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[3]))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[3]))))
	if V == W {
		goto H
	}
	u = V - W
m:
	if u == 0 {
		goto I
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = aD
	goto t
F:
	u = 0
	goto m
J:
	u = 0
	goto m
H:
	t = 1
	X = U - t
	if X != 0 {
		r = r + t
		s = s + t
		U = X
		goto G
	}
	goto J
I:
	return 8873668
u:
	y = 0
	goto k
K:
	y = 0
	goto k
w:
	x = 1
	ae = ab - x
	if ae != 0 {
		v = v + x
		w = w + x
		ab = ae
		goto v
	}
	goto K
x:
	k = j
	goto y
L:
	d = N
	goto a
l:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ai != 0 {
		goto M
	}
N:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if O == N {
		d = N
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aR == 1 {
		e = O
		goto z
	}
	goto L
A:
	f = 1
	goto c
B:
	f = 0
	goto c
C:
	f = 0
	goto c
E:
	f = 0
	goto c
M:
	c = ai
O:
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = 0
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C == D {
		goto P
	}
	if D&1 != 0 {
		goto Q
	}
	ak = D
R:
	if ak != 0 {
		l = aj
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = Fn12625(m, aJ, C)
	a = m.M
	if aK == 0 {
		l = aj
		goto e
	}
	al = 1
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aL != 0 {
		l = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	l = al
e:
	am = l
S:
	if am == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	n = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if l1 != 0 {
		goto T
	}
	if n != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = 8527451
	if J == as {
		goto U
	}
	if J == 0 {
		goto V
	}
	K = J
	L = as
W:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if at != aP {
		goto X
	}
	au = 1
	if at != 0 {
		K = K + au
		L = L + au
		goto W
	}
	p = 1
f:
	if p == 0 {
		goto b
	}
Y:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av != 0 {
		goto Z
	}
aa:
	return 0
b:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ax != 0 {
		c = ax
		goto O
	}
	goto N
P:
	am = 1
	goto S
Q:
	ak = 0
	goto R
T:
	an = 8527451
	if n == an {
		goto ab
	}
	if n == 0 {
		goto ac
	}
	E = n
	F = an
ad:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ao != aN {
		goto ae
	}
	ap = 1
	if ao != 0 {
		E = E + ap
		F = F + ap
		goto ad
	}
	o = 1
g:
	if o == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == j {
		goto af
	}
	if G == 0 {
		goto ag
	}
	if j == 0 {
		goto ah
	}
	H = G
	I = j
ai:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aq != aO {
		goto aj
	}
	ar = 1
	if aq != 0 {
		H = H + ar
		I = I + ar
		goto ai
	}
	h = 1
d:
	if h != 0 {
		goto Y
	}
	goto b
ab:
	o = 1
	goto g
ac:
	o = 0
	goto g
ae:
	o = 0
	goto g
af:
	h = 1
	goto d
ag:
	h = 0
	goto d
ah:
	h = 0
	goto d
aj:
	h = 0
	goto d
U:
	p = 1
	goto f
V:
	p = 0
	goto f
X:
	p = 0
	goto f
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+40))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if aQ != 0 {
		d = aw
		goto a
	}
	goto aa
q:
	Q = q
	goto r
}
func Fn1426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, c, u, ab, v, ac, w, d, x, y, z, A, B, ad, C, h int32
	var e, ae, D, af, o, p, E, F, G, i, H, j, I, q, k, f int32
	var ag, J, ah, r, s, K, L, N, l, O, n, P, ai, g, Q, aj int32
	var ak, al, R, S, am, an, ao, ap, aq, t, T, U, V, W, ar, X int32
	var Y, as, at, au, Z, b, av int32
	aa = m.G0
	c = aa - 48
	m.G0 = c
	u = 1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab != u {
		goto g
	}
	d = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 8 {
		goto h
	}
	if x == 1 {
		goto i
	}
	y = 1
	z = 9
	A = d
	B = 19
j:
	Fn9525(m, z, y, 0, B, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
b:
	m.G0 = c + 48
	return
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(C)+16))
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	if h == e {
		g = C
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ae&1 != 0 {
		goto k
	}
	G = h
l:
	i = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(i == e)
	if i == e {
		j = H
		goto e
	}
	if i != 0 {
		G = i
		goto l
	}
	j = H
e:
	I = j
m:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if I != 0 {
		g = q
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(q)+16))
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	if k == f {
		g = q
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ag&1 != 0 {
		goto n
	}
	N = k
o:
	l = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(l == f)
	if l == f {
		n = O
		goto f
	}
	if l != 0 {
		N = l
		goto o
	}
	n = O
f:
	P = n
p:
	if P == 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	g = ai
d:
	Q = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if Q == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R-16)))
	if S == 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	t = aq
t:
	if t == ap {
		U = 3
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if T != 0 {
		t = T
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	v = 1
	Fn9524(m, v, v)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		w = 0
		y = w
		z = u
		A = 0
		B = w
		goto j
	}
c:
	return
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V == 10 {
		goto v
	}
	X = d
	Y = V
w:
	switch Y&255 - 2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8, 9, 13, 15:
		goto F
	case 10:
		goto G
	case 11:
		goto H
	case 12:
		goto I
	case 14:
		goto J
	case 16:
		goto K
	case 17:
		goto L
	default:
		Z = 8710061
	}
M:
	b = Z
a:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	Fn9532(m, 1, 8680326, c+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if D == 0 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+288))
	o = af
	p = D - 1
O:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = base.B2i32(E == e)
	if E == e {
		j = F
		goto e
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto O
	}
	j = F
	goto e
N:
	I = 0
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if J == 0 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)+288))
	r = ah
	s = J - 1
Q:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = base.B2i32(K == f)
	if K == f {
		n = L
		goto f
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto Q
	}
	n = L
	goto f
P:
	P = 0
	goto p
r:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	Fn11869(m, 0, 9034556, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	goto b
s:
	am = *(*int32)(unsafe.Add(a, uint32(R)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	Fn11869(m, 0, 9034556, c+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	goto b
K:
	Z = 8704188
	goto M
y:
	b = 8779819
	goto a
x:
	b = 8799752
	goto a
F:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b = 8493834
	goto a
J:
	b = 8894789
	goto a
I:
	b = 8890053
	goto a
C:
	b = 8414624
	goto a
H:
	b = 8837936
	goto a
G:
	b = 8838188
	goto a
E:
	b = 8868385
	goto a
B:
	b = 8757634
	goto a
A:
	b = 8493975
	goto a
z:
	b = 8459706
	goto a
D:
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	b = au + 16
	goto a
v:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	X = W + 8
	Y = ar
	goto w
}
func Fn1440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, g, v, w, K, f, x, L, N, O, h, P, c, l, i, Q int32
	var n, o, e, y, p, z, q, A, r, B, C, D, s, R, E, t int32
	var F, G, j, S, d, T, k, U int32
	var b, H, u, I float64
	J = m.G0
	g = J - 16
	m.G0 = g
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v == 10 {
		goto g
	}
	f = l1
	x = v
h:
	switch x&255 - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
b:
	m.G0 = g + 16
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	goto b
k:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	l = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < l {
		k = c
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l <= 47 {
		goto m
	}
n:
	n = c + 16
	o = g + 12
	e = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = base.B2i32(y == 45)
	z = n + p
	q = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(q == 48)&base.B2i32(2 <= uint32(i)) != 0 {
		d = e
		goto a
	}
	A = i - p
	if 10 < A {
		d = e
		goto a
	}
	if base.B2i32(A == 10)&base.B2i32(51 <= q) != 0 {
		d = e
		goto a
	}
	r = q - 48
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	if y == 45 {
		goto o
	}
	B = 1
p:
	if i != B {
		goto q
	}
	j = r
r:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if S == 45 {
		goto s
	}
	if j < 0 {
		d = e
		goto a
	}
t:
	d = 1
a:
	if d != 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	k = T
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	b = *(*float64)(unsafe.Add(a, uint32(f)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto u
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto v
	}
	h = base.I32_trunc_sat_f64_s(b)
e:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(b, base.F64_convert_i32_s(h)) != 0 {
		goto d
	}
	Fn11643(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	f = w + 8
	x = K
	goto h
u:
	Fn11644(m, b)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		h = 0
		goto e
	}
f:
	return
v:
	Fn11644(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	H = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), H)), b)
	if base.F64_lt(u, float64(0)) != 0 {
		goto w
	}
	I = u
x:
	h = base.I32_trunc_sat_f64_u(I)
	goto e
w:
	I = base.F64_add(base.F64_ceil(u), H)
	goto x
m:
	if l != 45 {
		k = c
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((Q-58)&255) < 246 {
		k = c
		goto c
	}
	goto n
o:
	B = 2
	goto p
q:
	C = p ^ -1 + i
	D = r
	s = z + 1
y:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	E = (R - 48) & 255
	if 9 < uint32(E) {
		d = e
		goto a
	}
	t = D*10 + E
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	F = 1
	G = C - F
	if G != 0 {
		C = G
		D = t
		s = s + F
		goto y
	}
	j = t
	goto r
s:
	if j-1 < 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0 - j
	goto t
}
func Fn1816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, r, i, b, s, j, c, d, t, k, u, v, l, w, x, y int32
	var n, e, o, z, p, A, B, C, D, q, g int32
	var f int64
	h = 0
	r = m.G0
	i = 256
	b = r - i
	m.G0 = b
	base.MemoryFill(m, b, h, i)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if s == h {
		goto c
	}
d:
	Fn1817(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l1&128 == 0 {
		goto e
	}
f:
	if l1&64 != 0 {
		goto g
	}
h:
	if l1&16 != 0 {
		goto i
	}
j:
	if l1&32 != 0 {
		goto k
	}
l:
	x = Fn1818(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		g = -1
		goto b
	}
	n = 1
	e = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = Fn7917(m, o+16, z, e, e, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = p
	if p != 0 {
		g = e
		goto b
	}
	Fn11796(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l1&256 != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	q = 6
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	g = e
b:
	m.G0 = b + 256
	return g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(j)+12))
	d = Fn9485(m, c&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(u)
	goto d
a:
	return 0
o:
	base.MemoryCopy(m, k, j+16, c)
	goto p
e:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(l)
	goto f
g:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(w)
	goto h
i:
	f = 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	goto j
k:
	base.MemoryFill(m, b+127, int32(1), int32(129))
	goto l
m:
	q = n
	goto n
}
func Fn1932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, I, c, n, J, o, K, p, e, q, r, f, d, L, s, N int32
	var i, j, t, u, v, g, w, h, x, O, y, z, A, P, Q, R int32
	var k, S, T, B, C, D, E, U, F, V, G, W, X, Y, Z, aa int32
	var ab, H, ac, b, ad int32
	l = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	if l2 != 0 {
		goto f
	}
	n = 8
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 1 {
		goto h
	}
	e = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 8 {
		goto i
	}
	y = q
j:
	if y&255 == 4 {
		goto k
	}
	A = 1
	P = Fn9548(m, e, c+12, A)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = R
m:
	switch k - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	default:
	}
	if k <= 0 {
		goto s
	}
	H = 24665620
t:
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	b = ac
a:
	ad = *(*int32)(unsafe.Add(a, uint32(n+b)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
u:
	m.G0 = c + 16
	return
f:
	n = 12
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	b = ab
	goto a
q:
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	b = aa
	goto a
p:
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	b = Z
	goto a
o:
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	b = Y
	goto a
n:
	X = *(*int32)(unsafe.Add(a, _consts[12]))
	b = X
	goto a
d:
	W = *(*int32)(unsafe.Add(a, uint32(G-8)))
	b = W
	goto a
v:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F != 0 {
		G = F
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[12]))
	b = V
	goto a
e:
	Fn9525(m, C, B, E, 0, D)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	goto u
h:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		p = 0
		B = p
		C = 1
		D = l
		E = p
		goto e
	}
c:
	return
l:
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	B = A
	C = 7
	D = e
	E = T + 16
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(r)+16))
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	if f == d {
		G = r
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if L&1 != 0 {
		goto w
	}
	v = f
x:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == d)
	if g == d {
		h = w
		goto b
	}
	if g != 0 {
		v = g
		goto x
	}
	h = w
b:
	x = h
y:
	if x != 0 {
		goto v
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	y = O
	goto j
w:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = N
	j = s - 1
A:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = base.B2i32(t == d)
	if t == d {
		h = u
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto A
	}
	h = u
	goto b
z:
	x = 0
	goto y
k:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	k = z
	goto m
s:
	H = 24752020
	goto t
}
func Fn2719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, w, x, y, h, z, i, A, f, B, C, j, k, D, l, n int32
	var o, p, E, b, d, g, F, q, G, r, H, c, s, I, J, K int32
	var L, t, N, O, P, Q, R, S, T, u, U, V, W, v, X int32
	var Y int64
	e = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < e {
		goto d
	}
	Fn2371(m, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != h {
		goto e
	}
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	j = 1
	k = Fn9542(m, f, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		b = k
		goto c
	}
	l = 9
	n = f
	o = j
	p = 4
g:
	Fn9525(m, l, o, 0, p, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	X = m.G0
	m.G0 = X + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = d - 40
	Fn2371(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = d - 32
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == 0 {
		goto h
	}
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	c = d - 36
	s = Fn26928(m, 0, b+16, Y, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[14])) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < K {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+32))
	m.T0[O].(func(*base.Module, int32, int32, int32))(m, t, s, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn26927(m, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[14])) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < S {
		goto j
	}
	u = d - 24
	Fn11796(m, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V&64 != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 1
	v = 262
l:
	*(*int32)(unsafe.Add(a, uint32(d-16))) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
e:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = h
	n = e
	o = e
	p = 0
	goto g
f:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	b = C
	goto c
h:
	r = 0
	Fn11869(m, r, 8586021, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
i:
	Fn2379(m, g, 8436316)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	Fn2379(m, g, 9250928)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	v = 6
	goto l
}
func Fn3133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, j int64
	var k, l, n, o, p, q, b, r, s, t, c, u, v, w, d, x int32
	var y, z, e, A, B, C, f, D, E, F, g, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	_, _, _, _, _, _ = K, O, R, U, X, aa
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 20862056
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	b = Fn2949(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b
	s = Fn2978(m, b, 32768)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	c = Fn2949(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c
	v = Fn2978(m, c, 49152)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	d = Fn2969(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d
	y = Fn2970(m, d, 128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	e = Fn2969(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = e
	B = Fn2970(m, e, 128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto b
	}
	f = Fn2969(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = f
	E = Fn2970(m, f, 128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	g = Fn2969(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = g
	H = Fn2970(m, g, 128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l0
	return 0
c:
	return 3
d:
	h = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+122)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	q = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+120)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = p
	return 0
a:
	return 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	K = Fn2980(m, J, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	O = Fn2980(m, N, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	R = Fn2972(m, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	U = Fn2972(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	X = Fn2972(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = Fn2972(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 1
}
func Fn3372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, j, r, s, t, u, k, v, w, x, f, y, z, A, l int32
	var B, C, b, D, E, F, n, g, h, o, e, G, i, H, c, I int32
	var J, d int64
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j != 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if r != 1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, s, t, 13)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = J
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if v&16 == 0 {
		goto f
	}
	f = k
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if y&1 != 0 {
		goto h
	}
	l = f
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	if b == 0 {
		goto j
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = F
	c = l2
b:
	I = m.G0
	m.G0 = I + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(n) < uint32(g+1) {
		goto k
	}
	i = g
l:
	H = 45
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2517
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + 1
	c = l1
	goto b
e:
	if j != 45 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2518
	c = l1 + 1
	goto b
a:
	return 0
f:
	Fn3365(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = x
	goto g
h:
	Fn3366(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = A
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if E == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = n - h + 4097
	e = Fn3530(m, h, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	if e == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e + o
	i = e + (g - h)
	goto l
}
func Fn3377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, g, r, h, i, s, t, u, v, e, w, j, x, y, k int32
	var z, l, n, A, B, o, C, D, b, E, F, G, H, I, f, d int32
	var J int32
	var c int64
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if g != 0 {
		goto e
	}
	h = l1
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 5
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch s {
	case 0:
		goto g
	default:
	case 9, 10, 12, 13, 32:
		goto h
	case 62:
		f = l1
		goto c
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, H, l1, 31)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = l1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2526
	d = f
b:
	J = m.G0
	m.G0 = J + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	h = r
	goto f
g:
	if g == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, t, u, 14)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(e)+44))
	j = w | 4
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = j
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if x&16 != 0 {
		goto j
	}
	Fn3365(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = *(*int32)(unsafe.Add(a, uint32(k)+44))
	l = k
	n = z
k:
	if n&1 != 0 {
		goto l
	}
	o = l
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	if b == 0 {
		goto n
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = G
	d = l2
	goto b
h:
	f = l1 + 1
	goto c
a:
	return 0
j:
	l = e
	n = j
	goto k
l:
	Fn3366(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = B
	goto m
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto b
	}
	d = l2
	goto b
}
func Fn3607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, h, B, C, D, am, l, E, F, G, an, H, i, b, c, ao int32
	var I, J, K, L, N, ap, aq, O, e, f, ar, P, as, Q, R, n int32
	var d, o, g, S, p, T, U, j, k, V, W, at, X, au, av, Y int32
	var aw, ax, Z, ay, az, aa, aA, aB, ab, aC, aD, aE, aF, ac, ad, ae int32
	var af, aG, aH, q, r, s, t, aI, aJ, ag, u, v, w, ah, x, y int32
	var aK, aL, ai, aj, z, A, aM, ak, aN int32
	al = m.G0
	h = al - 16
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(B) {
		goto k
	}
	if B == 0 {
		goto d
	}
	l = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E != 6 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H == 0 {
		goto d
	}
	i = H
m:
	b = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = i + 16
	ao = Fn27955(m, c)
	a = m.M
	if b == ao {
		goto n
	}
	I = 1
o:
	J = 9
	K = 17
	L = l
	N = I
p:
	Fn9525(m, J, N, 0, K, L)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	m.G0 = h + 16
	return
n:
	if b != 4 {
		goto g
	}
	Q = 8512440
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if R == 0 {
		goto q
	}
	n = i + 17
	d = Q
	o = 3
	g = R
r:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if g != S {
		j = d
		k = g
		goto f
	}
	if S == 0 {
		j = d
		k = g
		goto f
	}
	if o == 0 {
		j = d
		k = g
		goto f
	}
	p = 1
	T = d + p
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if U != 0 {
		n = n + p
		d = T
		o = o - p
		g = U
		goto r
	}
	j = T
	k = 0
f:
	V = j
	W = k
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if W-at != 0 {
		goto g
	}
	ak = 22736532
t:
	*(*int32)(unsafe.Add(a, _consts[15])) = ak
	aN = 1
	*(*uint8)(unsafe.Add(a, _consts[16])) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto e
d:
	aq = *(*int32)(unsafe.Add(a, _consts[15]))
	O = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	e = Fn27955(m, O)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	P = f + 16
	if e != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(e+P))) = uint8(as)
	goto e
k:
	C = 1
	D = 0
	Fn9524(m, D, C)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		J = C
		K = D
		L = 0
		N = 0
		goto p
	}
a:
	return
l:
	F = 1
	if E == F {
		goto d
	}
	G = Fn9542(m, l, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if G != 0 {
		i = G
		goto m
	}
	I = F
	goto o
u:
	base.MemoryCopy(m, P, O, e)
	goto v
g:
	X = b - 2
	if 21 < uint32(X) {
		goto b
	}
	switch X {
	case 0:
		ab = b
		goto w
	case 1, 2:
		aa = b
		goto x
	case 3:
		Z = b
		goto y
	case 4:
		Y = b
		goto z
	default:
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[17]))))
	Y = b + av
z:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[17]))))
	Z = Y + ax
y:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[17]))))
	aa = Z + az
x:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[17]))))
	ab = aa + aB
w:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+b-1))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[17]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[17]))))
	ac = aD + (ab + aF)
	if 108 < uint32(ac) {
		goto b
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(ac)+uint32(_consts[18]))))
	if ad < 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[19])))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aG = Fn27955(m, af)
	a = m.M
	if aG != b {
		goto b
	}
	aH = Fn27956(m, af, c, b)
	a = m.M
	if aH == 0 {
		z = ae
		goto h
	}
b:
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	if q != 0 {
		goto A
	}
B:
	z = 0
h:
	A = z
C:
	if A != 0 {
		ak = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	Fn9533(m, 1, 8683484, h)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto e
q:
	V = Q
	W = 0
	goto s
A:
	r = q
	s = 25486388
D:
	t = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if t == 0 {
		goto i
	}
	aI = Fn27955(m, t)
	a = m.M
	if aI != b {
		goto i
	}
	aJ = Fn27956(m, t, c, b)
	a = m.M
	if aJ == 0 {
		z = r
		goto h
	}
i:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if ag != 0 {
		r = ag
		s = s + 4
		goto D
	}
	u = 25486384
	v = q
E:
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if ah == 0 {
		goto c
	}
	x = ah
	y = w + 4
F:
	aK = Fn27955(m, x)
	a = m.M
	if aK != b {
		goto j
	}
	aL = Fn27956(m, c, x, b)
	a = m.M
	if aL != 0 {
		goto j
	}
	A = v
	goto C
c:
	aj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aj != 0 {
		u = u + 4
		v = aj
		goto E
	}
	goto B
j:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if ai != 0 {
		x = ai
		y = y + 4
		goto F
	}
	goto c
	goto c
}
func Fn3768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, g, v, w, h, x, n, e, o, p, q, r, i, y, s, z int32
	var A, B, b, j, f, C, c, d, k, D, E, t, l int32
	u = base.B2i32(l3 != 0)
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = g + v
	h = w - 1
	if v < 2 {
		goto e
	}
	if l3 == 0 {
		goto f
	}
	x = l2 + l3<<2
	n = l2
	e = g
g:
	o = e + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = base.I32_extend8_s(p)
	if 0 <= q {
		goto h
	}
	if 88 < uint32((q+95)&255) {
		goto i
	}
	r = e + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((i+-64)&255) < 63 {
		goto c
	}
	if uint32((i+95)&255) <= 93 {
		goto c
	}
	b = r
	j = -1
a:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	f = n + 4
	C = base.B2i32(uint32(f) < uint32(x))
	if uint32(h) <= uint32(b) {
		c = f
		d = b
		k = C
		goto b
	}
	if uint32(f) < uint32(x) {
		n = f
		e = b
		goto g
	}
	c = f
	d = b
	k = C
b:
	if d != h {
		goto j
	}
	if k == 0 {
		goto k
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if D < 0 {
		goto l
	}
	E = D & 255
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	t = c + 4
	l = w
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - l + 1
	return (t - l2) >> 2
e:
	c = l2
	d = g
	k = u
	goto b
f:
	c = l2
	d = g
	k = u
	goto b
h:
	b = o
	j = p
	goto a
i:
	b = o
	j = -1
	goto a
c:
	if uint32(i) < 127 {
		goto n
	}
	y = -98
o:
	s = int32(*(*uint16)(unsafe.Add(a, uint32((p*157+i+y)<<1)+uint32(_consts[20]))))
	if s != 0 {
		goto p
	}
	z = o
q:
	if q == -56 {
		goto r
	}
	A = r
s:
	if s != 0 {
		goto t
	}
	B = -1
u:
	b = A
	j = B
	goto a
n:
	y = -64
	goto o
p:
	z = r
	goto q
r:
	A = z
	goto s
t:
	B = s
	goto u
j:
	t = c
	l = d
	goto d
k:
	t = c
	l = d
	goto d
l:
	E = -1
	goto m
}
func Fn3816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, f, o, g, p, q, r, s, t, u, v, w, h int32
	var i, x, y, z, A, B, C, D, E, F, G, H, j, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, b, c, d, V int32
	e = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < e {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch n - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	if l0 == 61 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto e
	}
	d = -1
d:
	V = m.G0
	m.G0 = V + 32
	return d
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = c
	goto d
e:
	c = 0
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	goto e
f:
	b = 0
	goto b
j:
	if l0 == 10 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 <= P {
		b = e
		goto b
	}
	d = -1
	goto d
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0&255<<2)+uint32(_consts[21])))
	if h < 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[21])))
	j = H<<4 | h
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, j, I)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 0 <= K {
		b = e
		goto b
	}
	d = -1
	goto d
h:
	f = 2
	o = *(*int32)(unsafe.Add(a, uint32(l0&255<<(uint(f)%32))+uint32(_consts[21])))
	if 0 <= o {
		goto n
	}
	switch l0 - 10 {
	case 0:
		goto f
	default:
	case 3:
		b = 3
		goto b
	}
	g = -1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, 61, p)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 0 {
		c = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		b = 0
		goto b
	}
	c = g
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	b = f
	goto b
a:
	return 0
l:
	i = -1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 61, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		c = i
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, B, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 <= E {
		j = l0
		goto m
	}
	c = i
	goto c
k:
	b = 1
	goto b
}
func Fn3982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, o, p, q, g, r, s, t, e, f, u, v, w, x, y int32
	var z, A, d, h, B, C, D, i, E, F, G, H, I, J, j, K int32
	var L, N, O, P, k, Q, R, S, T, U, l, V, W, X, Y, Z int32
	var n, aa, ab, ac, ad, ae int32
	c = m.G0
	b = c + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if p == 8 {
		goto d
	}
	g = 0
e:
	r = Fn9561(m, o, g, 9067766, c+-16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(x) <= 1 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(i)+856))
	F = *(*int32)(unsafe.Add(a, uint32(E)+32))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b - -64
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11869(m, 0, 8914978, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	I = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if I&1 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(j)+856))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+856))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+76))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(l)+856))
	W = *(*int32)(unsafe.Add(a, uint32(V)+68))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn4094(m, S, X, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, g, t, u, v, d, e, w, x, y, z, A int32
	var B, C, c, h, D, E, i, F, G, j, H, I, J, K, k, L int32
	var N, O, P, l, Q, R, S, T, n, U, V, W, X, Y, f, Z int32
	var aa, o, ab int32
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if r == 8 {
		goto d
	}
	g = 0
e:
	t = Fn9561(m, q, g, 9067766, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(z) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+80))
	i = m.T0[E].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	f = Fn9493(m, 1, 12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	aa = *(*int32)(unsafe.Add(a, _consts[25]))
	o = Fn4117(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(o-8))) = f
b:
	m.G0 = b + 48
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn11869(m, 0, 8914978, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if G&1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+108))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+116))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+112))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn4094(m, O, S, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4052(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, g, t, u, v, d, e, w, x, y, z, A int32
	var B, C, c, h, D, E, i, F, G, j, H, I, J, K, k, L int32
	var N, O, P, l, Q, R, S, T, n, U, V, W, X, Y, f, Z int32
	var aa, o, ab int32
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if r == 8 {
		goto d
	}
	g = 0
e:
	t = Fn9561(m, q, g, 9067766, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(z) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	i = m.T0[E].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	f = Fn9493(m, 1, 12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	aa = *(*int32)(unsafe.Add(a, _consts[25]))
	o = Fn4117(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(o-8))) = f
b:
	m.G0 = b + 48
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn11869(m, 0, 8914978, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if G&1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+108))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+116))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+112))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn4094(m, O, S, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, w, j, k, b, c, l, x, y, z, A, B, n, d, o int32
	var C, D, E, F, G, p, e, q, H, I, J, K, L, r, N, f int32
	var s, g, t, O, P, Q, R, S, u, T, v, U int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == h {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	j = i - w
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	k = j
g:
	b = l3 + k
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto l
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N != 0 {
		goto n
	}
o:
	return
f:
	k = 0
	goto g
h:
	l = *(*int32)(unsafe.Add(a, _consts[26]))
	x = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if uint32(c) < uint32(x) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)+132))
	if uint32(y) <= uint32(c) {
		goto b
	}
	z = Fn4176(m, c, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	goto i
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	n = c - B
	goto p
a:
	return
j:
	o = *(*int32)(unsafe.Add(a, _consts[26]))
	C = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if uint32(d) < uint32(C) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+132))
	if uint32(D) <= uint32(d) {
		goto c
	}
	E = Fn4176(m, d, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = E
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	goto k
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	p = d - G
	goto q
l:
	q = *(*int32)(unsafe.Add(a, _consts[26]))
	H = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if uint32(e) < uint32(H) {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if uint32(I) <= uint32(e) {
		goto d
	}
	J = Fn4176(m, e, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = J
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	goto m
d:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	r = e - L
	goto r
n:
	f = b + 32
	s = h
s:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto t
	}
u:
	Fn4187(m, f+8, l1, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(v) < uint32(U) {
		f = f + 24
		s = v
		goto s
	}
	goto o
t:
	t = *(*int32)(unsafe.Add(a, _consts[26]))
	O = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if uint32(g) < uint32(O) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+132))
	if uint32(P) <= uint32(g) {
		goto e
	}
	Q = Fn4176(m, g, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = Q
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	goto u
e:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	u = g - S
	goto v
}
func Fn4254(m *base.Module) int32 {
	a := m.M
	var e, b, d, u, v, g, w, x, y, z, f, c, A, B, C, D int32
	var E, h, i, j, k, l, F, G, H, I, J, n, K, L, o, p int32
	var q, r, s, N, O, P, Q, R, S int32
	var t int64
	e = m.G0
	b = e + -64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[27]))
	if d != 0 {
		goto e
	}
f:
	Fn4208(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if y != 1 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if z&1 == 0 {
		goto b
	}
	f = m.G0
	c = f + -64
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if A == 1 {
		goto g
	}
h:
	m.G0 = c - -64
	n = *(*int32)(unsafe.Add(a, _consts[31]))
	if n == -1 {
		goto c
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + -32
	K = Fn12022(m, n, 8, e+-48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != -1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[32]))
	p = *(*int32)(unsafe.Add(a, _consts[33]))
	if p == 0 {
		goto i
	}
	r = p
j:
	if uint32(o) <= 76 {
		goto k
	}
	s = 0
l:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[34]))))
	O = *(*int32)(unsafe.Add(a, uint32(r)+20))
	P = Fn27816(m, N+24457136, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	Fn4139(m, 4, 9241777, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	S = 0
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(S)
b:
	m.G0 = b - -64
	return 0
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto d
	}
	Fn9438(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
	goto f
a:
	return 0
m:
	h = *(*int32)(unsafe.Add(a, _consts[32]))
	i = *(*int32)(unsafe.Add(a, _consts[33]))
	if i == 0 {
		goto n
	}
	k = i
o:
	if uint32(h) <= 76 {
		goto p
	}
	l = 0
q:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[34]))))
	G = *(*int32)(unsafe.Add(a, uint32(k)+20))
	H = Fn27816(m, F+24457136, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	Fn4141(m, 1, 9241700, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = 0
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + -32
	C = *(*int32)(unsafe.Add(a, _consts[31]))
	D = Fn12022(m, C, 8, f+-48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto m
	}
	goto h
n:
	j = 25709480
	*(*int32)(unsafe.Add(a, _consts[33])) = j
	k = j
	goto o
p:
	l = h
	goto q
i:
	q = 25709480
	*(*int32)(unsafe.Add(a, _consts[33])) = q
	r = q
	goto j
k:
	s = o
	goto l
}
func Fn4279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, h, l, i, b, e, d, j, z, A, f, B, n, o, C, D int32
	var k, p, q, E, g, F, r, s, t, u, c int32
	var v, G, w, H, x, I int64
	y = m.G0
	h = y - 32
	if l1 == 0 {
		goto c
	}
	l = 24
	i = l0 + l1*l
	b = l0
	e = l0 + l
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if z&8 == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if A != 2 {
		goto a
	}
	f = e
f:
	if uint32(i) <= uint32(f) {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = f + 24
	if j != B {
		f = n
		goto f
	}
	c = n - 24
g:
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	G = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	H = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	I = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = x
	goto d
c:
	return
a:
	o = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if o == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if C&8 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+288))
	k = 0
h:
	p = 2
	q = *(*int32)(unsafe.Add(a, uint32(D+k<<(uint(p)%32))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if E != p {
		goto e
	}
	g = e
i:
	if uint32(i) <= uint32(g) {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	r = g + 24
	if q != F {
		g = r
		goto i
	}
	c = r - 24
	goto g
b:
	t = 24
	u = b + t
	if uint32(u) < uint32(i) {
		b = u
		e = e + t
		goto d
	}
	goto c
e:
	s = k + 1
	if s != o {
		k = s
		goto h
	}
	goto b
	goto b
}
func Fn4326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, c, k, l, n, g, o, p, e, f, q, r, s, t, d int32
	var u, v, h, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, i, P int32
	_ = w
	j = m.G0
	b = j - 80
	m.G0 = b
	if l1 != 0 {
		goto d
	}
	c = l0 + 32
e:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if n == 0 {
		goto b
	}
	g = Fn11250(m, 25544576, c, 5)
	a = m.M
	if g == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	e = p
g:
	if e != 0 {
		goto h
	}
	f = 9154477
i:
	if l3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	s = Fn11845(m, 0, 8577265, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if u != 2 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, _consts[36]))
	w = Fn9569(m, b - -64, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9650(m, y, z, 8848424, 7, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[37]))
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9651(m, B, C, 8866045, 4, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11253(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	Fn9592(m, b+48, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn9586(m, b+48, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9645(m, h, I, 8638936, 9, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn11796(m, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn10004(m, b - -64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	i = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
d:
	c = l1 + 8
	goto e
f:
	e = 0
	goto g
h:
	f = e
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	q = Fn11845(m, 0, 8571233, b+32)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = q
		goto k
	}
a:
	return
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 16
	Fn8924(m, 0, 2, 8580213, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4449(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, b, v, w, c, x, y, i, z, d, j, A, e, B, k int32
	var C, l, D, E, n, F, G, H, f, I, J, K, g, L, N, O int32
	var P, Q, R, o, S, T, U, V, W, X, p, Y, Z, aa, ab, ac int32
	var ad, ae, af, q, ag, ah, h, ai, aj, ak, al, am, an, r, ao, ap int32
	var aq, ar, s, as int32
	_, _, _ = J, O, ak
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	w = v | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(w)
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g != 0 {
		goto h
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(o)+856))
	T = *(*int32)(unsafe.Add(a, uint32(S)+36))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
j:
	s = 1
k:
	as = m.G0
	m.G0 = as + 32
	return s
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if x != 0 {
		goto l
	}
	f = c
m:
	I = *(*int32)(unsafe.Add(a, uint32(f)+108))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, f, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto g
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	i = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9438(m, F)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		H = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = H
		goto m
	}
a:
	return 0
n:
	d = 0
	j = i
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = A + d
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if B == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	n = j - 1
	if n != 0 {
		d = d + 16
		j = n
		goto p
	}
	goto o
h:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+32))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+856))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+856))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	h = m.T0[ah].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if h != 0 {
		goto r
	}
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	r = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+856))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto b
	}
	goto j
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4423(m, ac, l0, 8975526, 854)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = 0
	goto k
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+108))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, n, b, o, p, q, r, s, t, u, d, h, v, w, c, x int32
	var i, y, z, A, j, k, B, e, f, C, D, E, l, F, G, H int32
	var I, J, K, L int32
	_ = I
	g = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	o = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if o != 1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	q = *(*int32)(unsafe.Add(a, _consts[41]))
	if p|q&8 == 0 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	t = Fn9556(m, s, 9287417, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if h == 0 {
		goto h
	}
i:
	c = Fn4699(m, d, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, _consts[43]))
	if j != 0 {
		e = j
		goto c
	}
	k = Fn9266(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = k
	e = k
c:
	f = Fn9264(m, c+16, 8990680, 8, 0, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	l = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto d
	}
	Fn9438(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	if f == 0 {
		goto k
	}
	G = Fn9251(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn9230(m, f, 3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
e:
	m.G0 = b + 32
	return
b:
	K = *(*int32)(unsafe.Add(a, _consts[39]))
	m.T0[K].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
f:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if r&8 != 0 {
		goto b
	}
	goto g
a:
	return
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if v == 47 {
		goto b
	}
	w = Fn27963(m, d+16, 9214126)
	a = m.M
	if w != 0 {
		goto b
	}
	goto i
j:
	y = *(*int32)(unsafe.Add(a, _consts[44]))
	z = Fn11503(m, i, 8435288, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
}
func Fn4814(m *base.Module, l0 int32) {
	a := m.M
	var n, d, g, o, p, h, q, r, b, i, s, j, t, u, v, w int32
	var e, x, y, z, k, A, c, B, C, D, l, E, f, F, G int32
	var H int64
	_, _ = o, q
	n = m.G0
	d = n - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if g != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h != 0 {
		goto g
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b != 0 {
		goto i
	}
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if u != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto b
	}
	if y&256 != 0 {
		goto m
	}
	Fn9438(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if c != 0 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if f != 0 {
		goto p
	}
q:
	m.G0 = d + 16
	return
e:
	o = Fn9230(m, g, 3)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		goto f
	}
a:
	return
g:
	q = Fn9230(m, h, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto h
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto c
	}
	if i&128 != 0 {
		goto r
	}
	Fn9438(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto j
r:
	Fn27978(m, b)
	a = m.M
	goto c
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	H = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = H
	Fn11796(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto l
m:
	Fn27978(m, e)
	a = m.M
	goto b
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto d
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	l = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto d
	}
	if C&256 != 0 {
		goto s
	}
	Fn9438(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto o
s:
	Fn27978(m, c)
	a = m.M
	goto d
p:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	if F&1 != 0 {
		goto t
	}
	Fn9438(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto q
t:
	Fn27978(m, f)
	a = m.M
	goto u
}
func Fn4947(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, L, b, o, N, p, O, q, P, r, s, t, u, Q, d, c int32
	var R, S, T, v, U, V, e, W, X, Y, w, Z, x, aa, y, z int32
	var h, ab, ac, A, j, f, ad, ae, af, B, ag, ah, ai, aj, ak, al int32
	var am, C, an, ao, k, D, ap, aq, ar, E, as, F, at, G, H, i int32
	var au, av, I, l, g, aw, ax, ay, J, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, K, aJ, aK int32
	_, _, _, _, _ = U, ag, an, az, aJ
	n = 0
	L = m.G0
	b = L - 80
	m.G0 = b
	o = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != o {
		goto j
	}
	q = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 7 {
		goto k
	}
	r = q
	s = 9
	t = 6
	u = 1
l:
	Fn9525(m, s, u, 0, t, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if R != 2 {
		goto m
	}
	e = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W&4 != 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x+(aa|e)<<2)))
	if y == -1 {
		j = e
		goto c
	}
	z = y
o:
	h = z + x
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ab != e {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ac != 0 {
		goto e
	}
	f = h
f:
	if f != 0 {
		goto p
	}
q:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	B = 0
	ag = Fn10001(m, B, B, 8492129, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
j:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		r = n
		s = o
		t = n
		u = 0
		goto l
	}
a:
	return
m:
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	v = 0
	U = Fn10001(m, v, v, 8492129, b - -64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
r:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9568(m, d, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[45]))
	if ak != 0 {
		goto s
	}
	k = 1
	D = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ap&4 != 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F+(at|k)<<2)))
	if G == -1 {
		l = D
		goto d
	}
	H = G
u:
	i = H + F
	au = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if au != k {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if av != 0 {
		goto g
	}
	g = i
h:
	if g != 0 {
		goto v
	}
i:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	J = 0
	az = Fn10001(m, J, J, 8492129, b+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
c:
	f = j
	goto f
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(e) < uint32(X) {
		goto w
	}
x:
	f = 0
	goto f
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = Y + 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if Z != 0 {
		j = w
		goto c
	}
	goto x
y:
	j = e
	goto c
e:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if A != -1 {
		z = A
		goto o
	}
	goto y
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ad == 7 {
		goto r
	}
	goto q
s:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	C = 0
	an = Fn10001(m, C, C, 8492129, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
z:
	aB = *(*int32)(unsafe.Add(a, uint32(d-4)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = *(*int32)(unsafe.Add(a, uint32(d-8)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, aB, aC)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	K = 0
	aJ = Fn10001(m, K, K, 8492129, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
d:
	g = l
	goto h
t:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(k) < uint32(aq) {
		goto A
	}
B:
	g = 0
	goto h
A:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = ar + 16
	as = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if as != 0 {
		l = E
		goto d
	}
	goto B
C:
	l = D
	goto d
g:
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if I != -1 {
		H = I
		goto u
	}
	goto C
v:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aw == 7 {
		goto z
	}
	goto i
	goto i
}
func Fn4997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, x, b, y, h, z, i, c, A, d, B, C, j, D, E, e int32
	var F, k, l, G, H, n, o, p, q, r, s, I, J, f, t, K int32
	var u, L, N, O, P, v, Q, R, S, w, T int32
	var U int64
	g = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-12)))
	A = *(*int32)(unsafe.Add(a, uint32(i-16)))
	d = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 4 {
		goto f
	}
	j = 1
	D = Fn9548(m, d, b+28, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		n = d
		o = j
		goto g
	}
h:
	e = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto i
	}
	l = 2
	G = Fn9548(m, e, b+24, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto j
	}
	n = e
	o = l
g:
	p = n
	q = o
	r = 9
k:
	s = 0
	Fn9525(m, r, q, s, s, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f < t {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(A)+8))
	L = *(*int32)(unsafe.Add(a, _consts[46]))
	if u != L {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[47]))
	m.T0[O].(func(*base.Module, int32, int32))(m, b+8, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = v + base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_convert_i64_u(int64(uint64(U)>>1)), float64(4.656612873077393e-10)), base.F64_add(base.F64_sub(base.F64_convert_i32_s(Q), base.F64_convert_i32_s(v)), float64(1))))
m:
	T = *(*int32)(unsafe.Add(a, _consts[45]))
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = J
	goto c
e:
	h = 2
	Fn9524(m, h, h)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		p = g
		q = g
		r = 1
		goto k
	}
a:
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	f = k
	goto c
l:
	Fn9533(m, 2, 9235195, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
d:
	R = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, c, t, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = R
	goto m
}
func Fn5329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, x, b, d, k, y, e, z, A, l, n, B, f, g, C, o int32
	var p, D, E, q, r, s, t, u, v, w, F, G, h, H, i, I int32
	var J, K, L, N, O, P, Q, R, S, j int32
	c = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 6379
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(d) {
		goto g
	}
	if d == 0 {
		i = c
		goto b
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto h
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
		goto c
	}
	q = e
	r = l
	s = 4
i:
	t = s
	u = q
	v = r
	w = 9
j:
	Fn9525(m, w, v, 0, t, u)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = -1
d:
	m.G0 = b + 32
	return j
b:
	I = Fn27955(m, l1)
	a = m.M
	Fn5440(m, b+16, 2, l1, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K == 2 {
		goto k
	}
	Fn5441(m, b+16, 9066464, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn5441(m, b+16, 9108849, 3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	j = 0
	goto d
f:
	if uint32(h) < 65536 {
		i = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn8924(m, 0, 2, 8889136, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = -1
	goto d
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = G
	goto f
g:
	k = 0
	Fn9524(m, k, 2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		t = k
		u = c
		v = c
		w = 1
		goto j
	}
a:
	return 0
c:
	if d != 2 {
		i = f
		goto b
	}
	g = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 4 {
		goto m
	}
	p = 2
	D = Fn9548(m, g, b+12, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto l
	}
	q = g
	r = p
	s = 0
	goto i
h:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	f = A
	goto c
m:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	h = o
	goto f
k:
	Fn5479(m, b+16, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5476(m, b+16, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, D, b, E, o, F, h, G, H, p, q, I, r, s, J, i int32
	var j, k, l, K, e, t, u, L, N, v, O, w, c, x, y, f int32
	var P, Q, R, g, z, A, B, S, T, U, V, C, W, X, n int32
	d = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 2 {
		goto f
	}
	h = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto g
	}
	p = 1
	q = Fn9542(m, h, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q != 0 {
		r = q
		goto b
	}
	i = h
	j = 4
	k = p
	l = 9
c:
	Fn9525(m, l, k, 0, j, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = -1
d:
	m.G0 = b + 16
	return n
h:
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if t == 0 {
		n = -1
		goto d
	}
	u = 1
	Fn5440(m, b, t<<(uint(u)%32)|u, 9027514, 5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn5481(m, b, r, l1, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if v != 0 {
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = X
	n = 0
	goto d
f:
	o = 2
	Fn9524(m, o, o)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		i = d
		j = d
		k = d
		l = 1
		goto c
	}
a:
	return 0
b:
	s = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 7 {
		goto h
	}
	i = s
	j = 6
	k = 2
	l = 9
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	r = H
	goto b
i:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = 0
	c = O
	x = v
	y = w
	f = w
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if P&4 != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = Q
	z = f
	A = R
	B = c + 24
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S != 0 {
		goto n
	}
o:
	C = x - 1
	if C != 0 {
		c = B
		x = C
		y = g
		f = z
		goto k
	}
	goto j
l:
	g = y
	z = f + 1
	A = f
	B = c + 16
	goto m
n:
	if g != 0 {
		goto p
	}
	Fn5476(m, b, A)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	Fn5478(m, b, c, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto o
p:
	Fn5479(m, b, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5620(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, l, A, B, n, C, D, d, g, o, p, E int32
	var h, i, q, j, r, F, G, H, s, e, t, I, f, c, J, K int32
	var u, L, k, N, v, O int32
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	z = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	if y == 8 {
		goto d
	}
	l = 0
e:
	A = Fn9561(m, x, l, 8701666, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if C == 8 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 32
	return
d:
	l = l0 + 16
	goto e
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if o < p {
		goto j
	}
k:
	e = 0
l:
	if e == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(t-3) <= 4294967293 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	Fn5628(m, e, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if J != 10 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if v&65280 == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
	goto a
g:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(D-8)))
	if d != 0 {
		goto i
	}
	goto h
j:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = E
	i = o
	q = p
p:
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	if j != g {
		goto q
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = H - i
	goto l
c:
	s = q - 1
	if s != 0 {
		h = h + 4
		i = i - 16
		q = s
		goto p
	}
	goto k
q:
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if r != F {
		goto c
	}
	G = Fn27942(m, g+16, j+16, r)
	a = m.M
	if G != 0 {
		goto c
	}
	goto r
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if u&65280 == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	goto a
}
func Fn5831(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, g, h, w, d, x, i, j, y, z, k, l, n, o int32
	var A, B, p, q, C, e, D, r, E, F, c, G, H, s, I, f int32
	var J, t, K int32
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto e
	}
	if h == 0 {
		goto c
	}
	d = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto f
	}
	j = 1
	y = Fn9548(m, d, b+12, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto g
	}
	k = d
	l = 9
	n = j
h:
	o = 0
	Fn9525(m, l, n, o, o, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(v-83312)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e)+120)))
	if D == 1 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e)+164)) = 0
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+120)) = uint16(F)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G != 10 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if t&65280 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
	goto a
d:
	if p == 1 {
		goto c
	}
	q = 0
	Fn8924(m, q, 2, 9096684, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto c
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = B
	goto d
e:
	Fn9524(m, 0, 1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		k = 0
		l = g
		n = 0
		goto h
	}
b:
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	p = i
	goto d
i:
	r = 0
	Fn8924(m, r, 2, 8758369, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if s&65280 == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	goto a
}
func Fn6126(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, c, h, s, t, i, u, v, w, x, y int32
	var z, e, A, B, C, D, E, F, G, H, j, I, J, K, d, k int32
	var L, N, O, P, Q, f, g, R, l, S int32
	_, _ = x, F
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	p = Fn9560(m, o, 8389914, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if c == 0 {
		goto d
	}
	v = Fn9565(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	x = 25636348
	y = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = c
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = Fn11578(m, c, z, 1, b+36)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = y
	if e == 0 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if H == 10 {
		goto f
	}
	d = e
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	L = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if L&33554431 != 0 {
		goto h
	}
c:
	Fn11796(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if l&65280 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
b:
	m.G0 = b + 48
	return
a:
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[45]))
	if h != 0 {
		goto i
	}
j:
	i = 0
	Fn11869(m, i, 8491073, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = *(*int32)(unsafe.Add(a, _consts[49]))
	if s == t {
		goto b
	}
	goto j
e:
	Fn9978(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	E = *(*int32)(unsafe.Add(a, _consts[49]))
	F = Fn10001(m, E, 0, 8440368, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	J = Fn10098(m, j, I, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	d = j + 8
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = Fn10065(m, k, N, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, Q, u, v, R, S, w, T, U, V, x, y, W int32
	var g, z, X, Y, j, Z, e, aa, ab, k, A, f, l, h, ac, n int32
	var o, d, B, p, C, q, D, r, E, F, G, s, ad, H, t, I int32
	var J, i, ae, c, af, ag, ah, ai, aj, K, L int32
	_, _ = ag, ai
	N = m.G0
	b = N - 32
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(Q-16)))
	if u == 0 {
		goto h
	}
	U = Fn11253(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	x = *(*int32)(unsafe.Add(a, _consts[51]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if y == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+16))
	g = W
	z = y * 24
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if X == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)+84))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if Y != Z {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if e == 0 {
		k = 1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aa&64 != 0 {
		k = 6
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
	k = 262
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	l = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < l {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l <= 47 {
		goto j
	}
k:
	n = f + 16
	o = b + 28
	d = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = base.B2i32(B == 45)
	C = n + p
	q = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(q == 48)&base.B2i32(2 <= uint32(h)) != 0 {
		c = d
		goto a
	}
	D = h - p
	if 10 < D {
		c = d
		goto a
	}
	if base.B2i32(D == 10)&base.B2i32(51 <= q) != 0 {
		c = d
		goto a
	}
	r = q - 48
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	if B == 45 {
		goto l
	}
	E = 1
m:
	if h != E {
		goto n
	}
	i = r
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ae == 45 {
		goto p
	}
	if i < 0 {
		c = d
		goto a
	}
q:
	c = 1
a:
	if c == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ag = Fn11302(m, A, af, b+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
e:
	K = 24
	L = z - K
	if L != 0 {
		g = g + K
		z = L
		goto i
	}
c:
	m.G0 = b + 32
	return
g:
	Fn9523(m)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto c
	}
b:
	return
h:
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	if v != 0 {
		goto r
	}
s:
	w = 0
	Fn11869(m, w, 8491073, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto c
r:
	R = *(*int32)(unsafe.Add(a, uint32(v)+16))
	S = *(*int32)(unsafe.Add(a, _consts[49]))
	if R == S {
		goto c
	}
	goto s
d:
	ai = Fn11285(m, A, f, b+8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto e
j:
	if l != 45 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ac-58)&255) < 246 {
		goto d
	}
	goto k
l:
	E = 2
	goto m
n:
	F = p ^ -1 + h
	G = r
	s = C + 1
t:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	H = (ad - 48) & 255
	if 9 < uint32(H) {
		c = d
		goto a
	}
	t = G*10 + H
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	I = 1
	J = F - I
	if J != 0 {
		F = J
		G = t
		s = s + I
		goto t
	}
	i = t
	goto o
p:
	if i-1 < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0 - i
	goto q
}
func Fn6331(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, n, o, f, p, q, r, s, g, d, e, t, h, i int32
	var u, b, v, w, x, y, z, A, B, j, C int32
	var D, E, F int64
	_ = y
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	n = Fn9560(m, l, 9289563, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[53]))
	if p != 2 {
		goto c
	}
	Fn6317(m, 2, 8776086)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
a:
	return
c:
	if f == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if r&1 == 0 {
		goto d
	}
	Fn6315(m, 8462155)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = Fn9485(m, d&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(i)
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == i {
		goto b
	}
	b = Fn9461(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 90194313216
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(w)
	D = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+29)) = F
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = Fn11407(m, b, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	j = B - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	base.MemoryCopy(m, h, g+16, d)
	goto f
}
func Fn6479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, K, L, N, j, p, q, r, O, c, s, P, Q int32
	var R, h, S, T, d, e, U, t, V, W, u, X, Y, Z, k, f int32
	var aa, ab, ac, v, w, g, i, x, l, ad, y, ae, z, A, B, af int32
	var ag, C, D, E, n, o, F, G, ah, ai, aj int32
	_ = Q
	H = m.G0
	b = H - 32
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	J = Fn9560(m, I, 8496025, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if p == 10 {
		goto d
	}
	c = j
	s = p
e:
	if s&255 != 6 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if S != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = Fn9485(m, d&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto i
	}
j:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if W != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	k = Z
m:
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f != aa {
		goto n
	}
	v = k + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = 0
	if f == g {
		goto b
	}
	if f != 1 {
		goto o
	}
	o = g
	F = g
p:
	G = v + o
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(w+o))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aj = ah + (ai + F)
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aj)
b:
	m.G0 = b + 32
	return
a:
	return
c:
	L = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn6476(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	r = q + 8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	c = r
	s = O
	goto e
f:
	P = *(*int32)(unsafe.Add(a, _consts[58]))
	Q = Fn9980(m, P, 8917093, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(T) < 2 {
		k = h
		goto m
	}
	goto h
i:
	base.MemoryCopy(m, t, h+16, d)
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = X - 1
	goto l
n:
	ab = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn9536(m, ab, 1, 8736703, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
o:
	i = g
	x = g
q:
	l = v + i
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	y = w + i
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = x + ad + ae
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(z)
	A = 1
	B = l + A
	af = int32(*(*uint8)(unsafe.Add(a, uint32(y+A))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = 8
	D = af + (ag + int32(uint32(z)>>(uint(C)%32)))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(D)
	E = int32(uint32(D) >> (uint(C) % 32))
	n = i + 2
	if f&-2 != n {
		i = n
		x = E
		goto q
	}
	if f&1 == 0 {
		goto b
	}
	o = n
	F = E
	goto p
}
func Fn6482(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s, t, d, u, v int32
	var w, e, c, x, f, y, z, A, B, C, D, E, F int32
	var g int64
	_, _ = v, C
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	j = Fn9560(m, i, 8509548, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != 24 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r != 32 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(d+41) <= 16 {
		goto f
	}
	e = d + 16
	c = Fn9485(m, e&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	if 4294967280 <= uint64(g) {
		goto g
	}
	C = Fn27444(m, c+32, f, y, g, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(f+E+16))) = uint8(F)
b:
	m.G0 = b + 48
	return
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn6476(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	p = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn9536(m, p, 2, 8748870, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn9536(m, s, 3, 8746487, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(a, _consts[58]))
	v = Fn9980(m, u, 8424405, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	Fn27482(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6575(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, c, x, y int32
	var z, A, B, C, D, E, F, G int64
	d = m.G0
	b = d - 176
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 172
	f = Fn9560(m, e, 8514385, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if j != 32 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+172))
	o = *(*int32)(unsafe.Add(a, uint32(b)+168))
	p = Fn27479(m, b+144, n, o)
	a = m.M
	if p != 0 {
		goto e
	}
	Fn27474(m, b+128, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+164))
	u = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[u].(func(*base.Module, int32, int32, int32, int32))(m, b+96, b+144, b+128, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn27475(m, b+16, 65, b+96, 32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = Fn9466(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
b:
	m.G0 = b + 176
	return
a:
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn6476(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn9536(m, k, 2, 8746593, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	q = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn9536(m, q, 1, 8510771, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, k, z, V, W, X, Y, c, A, B, Z, aa, C, ab, D int32
	var h, i, d, ac, E, ad, r, s, ae, F, af, t, u, ag, G, l int32
	var H, e, j, I, J, ah, v, w, K, ai, f, L, aj, N, n, ak int32
	var g, al, O, am, x, y, P, Q, R, o, S, p, T, an, q, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	_ = av
	U = m.G0
	b = U - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = k - 56
	V = Fn6635(m, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	A = k - 36
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto h
	}
	C = B
i:
	ab = *(*int32)(unsafe.Add(a, _consts[60]))
	D = 4
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(ab+C*12+D)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = ac & D
	if E != 0 {
		goto j
	}
	if uint32(i) <= uint32(d) {
		e = h
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = d
	u = af + d*24 + 8
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ag != 0 {
		l = t
		goto e
	}
	G = t + 1
	if i != G {
		t = G
		u = u + 24
		goto k
	}
	e = h
a:
	j = e
l:
	if j == 0 {
		goto m
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if I == 12 {
		goto n
	}
	v = j
	w = I
o:
	if w&255 == 10 {
		goto p
	}
	f = v
	L = w
q:
	if L&255 != 8 {
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k-32))))
	if aj&4 != 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if n != g {
		goto s
	}
	q = N
t:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
c:
	m.G0 = b + 32
	return
b:
	return
g:
	Fn9523(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto c
h:
	Fn6646(m, c, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	C = aa
	goto i
e:
	if uint32(i) <= uint32(l) {
		e = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E != 0 {
		goto u
	}
	e = H + l*24
	goto a
j:
	if uint32(i) <= uint32(d) {
		e = h
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = d
	s = ad + d<<4 + 8
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ae != 0 {
		l = r
		goto e
	}
	F = r + 1
	if i != F {
		r = F
		s = s + 16
		goto v
	}
	e = h
	goto a
u:
	j = H + l<<4
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
n:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	v = J
	w = ah
	goto o
f:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	as = *(*int32)(unsafe.Add(a, uint32(k-32)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = Fn9570(m, l1, au, 2, b, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto c
p:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	f = K + 8
	L = ai
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
s:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if al&1 != 0 {
		goto w
	}
	R = n
x:
	o = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(o == g)
	if o == g {
		p = S
		goto d
	}
	if o != 0 {
		R = o
		goto x
	}
	p = S
d:
	T = p
y:
	if T == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	q = an
	goto t
w:
	O = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if O == 0 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+288))
	x = am
	y = O - 1
A:
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = base.B2i32(P == g)
	if P == g {
		p = Q
		goto d
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto A
	}
	p = Q
	goto d
z:
	T = 0
	goto y
}
func Fn6757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, w, b, g, h, i, j, k, l, x, n, o, p, q int32
	var y, c, r, s, z, A, B, C, t, D, E, F, G, u, v, H int32
	var I, J int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(d) {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 0
	if d == g {
		c = g
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if h == 3 {
		c = 1
		goto b
	}
	i = 2
	if h == i {
		goto h
	}
	j = 1
	k = l0 + 48
	l = Fn9545(m, k, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l != 2 {
		goto i
	}
	n = k
	o = 9
	p = j
	q = i
j:
	Fn9525(m, o, p, 0, q, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b-4104))))
	if r == 0 {
		goto e
	}
	if r != 46 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b-4103))))
	if s == 0 {
		goto e
	}
	if s != 46 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b-4102))))
	if z != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
i:
	c = base.B2i32(l != 0)
	goto b
h:
	c = 0
	goto b
g:
	e = 1
	f = 0
	Fn9524(m, f, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		n = f
		o = e
		p = 0
		q = 0
		goto j
	}
a:
	return
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b-8))))
	switch A - 3 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	B = Fn6721(m, b-4168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto c
	}
	t = b - 4152
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn7459(m, D, 18, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if F == 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = G & 61440
	if u != 40960 {
		goto m
	}
	if c != 0 {
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b-4143))))
	if H&64 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
c:
	return
m:
	if u == 16384 {
		goto n
	}
	v = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	return
n:
	v = 3
	goto o
f:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn7459(m, I, 13, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, D, E, F, G, d, n, o, H, p, q, e, c, I int32
	var h, J, f, r, K, s, L, N, O, t, P, u, Q, b, v, w int32
	var x, R, g, y, z, S, T, A, U, V, W, X, Y, B, C, i int32
	_, _, _ = N, V, X
	j = 0
	k = l0 - 16
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == j {
		goto g
	}
	d = l
h:
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if n != 0 {
		goto i
	}
	if d == 0 {
		goto j
	}
	o = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if H == o {
		i = o
		goto d
	}
	e = 0
	c = d
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	h = Fn11256(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l1 == 5 {
		goto f
	}
	if e <= 0 {
		goto f
	}
	f = I
	r = e
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if K != 0 {
		goto l
	}
m:
	N = Fn11300(m, h, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = r - 1
	if t != 0 {
		f = f + 16
		r = t
		goto k
	}
f:
	if c == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if P == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b = Q
	v = u * 24
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if w == 12 {
		goto o
	}
	g = b
	y = w
p:
	if y&255 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+20)))
	S = *(*int32)(unsafe.Add(a, uint32(b+16)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if T != 0 {
		goto q
	}
r:
	if z != 0 {
		goto s
	}
	X = Fn11302(m, h, S, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	B = 24
	C = v - B
	if C != 0 {
		b = b + B
		v = C
		goto n
	}
b:
	i = h
d:
	return i
t:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if q == p {
		i = p
		goto d
	}
	e = q
	c = j
	goto e
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto t
	}
	F = Fn11536(m, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		d = F
		goto h
	}
a:
	return 0
i:
	e = n
	c = d
	goto e
j:
	return 0
l:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
	goto m
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	g = x
	y = R
	goto p
q:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
	goto r
s:
	V = Fn11284(m, h, z, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, v, w, b, x, i, y, j, z, c, k, A, B, C, e int32
	var D, l, n, E, F, f, G, H, I, J, o, K, L, d, N, g int32
	var O, p, P, h, q, Q, r, R, S, T, U, s, V int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if x == -1 {
		goto f
	}
	j = b - 120
	Fn6971(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = b - 96
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(k)+64))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.T0[B].(func(*base.Module, int32))(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = b - 56
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	l = D + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	n = *(*int32)(unsafe.Add(a, uint32(b-36)))
	if n != -1 {
		goto g
	}
h:
	Fn6971(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+64))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(o)+64))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d = m.T0[L].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b-80))) = p
	*(*int32)(unsafe.Add(a, uint32(b-84))) = O
	*(*int32)(unsafe.Add(a, uint32(b-88))) = g
	if p&65280 == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
c:
	h = b - 72
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+64))
	r = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if r != 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	s = 4
j:
	*(*int32)(unsafe.Add(a, uint32(b+-64))) = s
b:
	V = m.G0
	m.G0 = V + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9523(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	return
f:
	i = 0
	Fn11869(m, i, 8922423, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(b-40)))
	if n <= l-E {
		goto b
	}
	goto h
i:
	m.T0[r].(func(*base.Module, int32, int32))(m, q, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[45]))
	if S == 0 {
		goto b
	}
	Fn11796(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
	goto j
}
func Fn7013(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, b, aj, ak, al, h, am, H, an, ao, ap, aq, ar, as, at, d int32
	var c, q, i, au, r, s, f, I, t, J, u, K, v, L, N, O int32
	var w, av, P, x, Q, R, j, aw, e, k, S, ax, ay, az, T, aA int32
	var U, aB, V, W, l, aC, aD, X, y, z, Y, aE, aF, A, B, aG int32
	var Z, C, aa, n, o, aH, ab, aI, aJ, ac, D, ad, E, F, g, aK int32
	var aL, ae, af, ag, aM, G, ah, aN, p, aO int32
	var aP int64
	_, _ = as, aE
	ai = m.G0
	b = ai - 48
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 40
	ak = Fn9560(m, aj, 9051863, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak == -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(h-48)))
	if am == -1 {
		goto l
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h-39))))
	if ao&1 == 0 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(h-16)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < q {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q <= 47 {
		goto n
	}
o:
	r = c + 16
	s = b + 44
	f = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	t = base.B2i32(I == 45)
	J = r + t
	u = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	if base.B2i32(u == 48)&base.B2i32(2 <= uint32(i)) != 0 {
		e = f
		goto a
	}
	K = i - t
	if 10 < K {
		e = f
		goto a
	}
	if base.B2i32(K == 10)&base.B2i32(51 <= u) != 0 {
		e = f
		goto a
	}
	v = u - 48
	*(*int32)(unsafe.Add(a, uint32(s))) = v
	if I == 45 {
		goto p
	}
	L = 1
q:
	if i != L {
		goto r
	}
	j = v
s:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aw == 45 {
		goto t
	}
	if j < 0 {
		e = f
		goto a
	}
u:
	e = 1
a:
	if e == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ax&4 != 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U+(aB|k)<<2)))
	if V == -1 {
		y = S
		goto e
	}
	W = V
w:
	l = W + U
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aC != k {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aD != 0 {
		goto g
	}
	z = l
h:
	g = z
x:
	if g == 0 {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ae&65280 == 0 {
		p = g
		goto i
	}
	if ae&255 == 10 {
		goto z
	}
	G = g
A:
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
	p = G
i:
	aP = *(*int64)(unsafe.Add(a, uint32(p)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l1))) = aP
c:
	m.G0 = b + 48
	return
b:
	return
l:
	H = 0
	Fn11869(m, H, 8922423, H)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto c
m:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int32)(unsafe.Add(a, _consts[61]))
	as = Fn10001(m, ar, 0, 9230003, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto c
d:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Y == 0 {
		goto B
	}
	A = Y
C:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(B+(aG|A)<<2)))
	if Z == -1 {
		goto D
	}
	C = Z + B
	aa = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aa == c {
		E = C
		goto j
	}
	n = C
	o = aa
E:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != A {
		goto f
	}
	if o == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab != aI {
		goto f
	}
	aJ = Fn27942(m, o+16, c+16, ab)
	a = m.M
	if aJ == 0 {
		E = n
		goto j
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ac == -1 {
		goto F
	}
	D = ac + B
	ad = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ad != c {
		n = D
		o = ad
		goto E
	}
	E = D
j:
	F = E
k:
	g = F
	goto x
n:
	if q != 45 {
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((au-58)&255) < 246 {
		goto d
	}
	goto o
p:
	L = 2
	goto q
r:
	N = t ^ -1 + i
	O = v
	w = J + 1
G:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	P = (av - 48) & 255
	if 9 < uint32(P) {
		e = f
		goto a
	}
	x = O*10 + P
	*(*int32)(unsafe.Add(a, uint32(s))) = x
	Q = 1
	R = N - Q
	if R != 0 {
		N = R
		O = x
		w = w + Q
		goto G
	}
	j = x
	goto s
t:
	if j-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0 - j
	goto u
e:
	z = y
	goto h
v:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(k) < uint32(ay) {
		goto H
	}
I:
	z = 0
	goto h
H:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = az + k<<4
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aA != 0 {
		y = T
		goto e
	}
	goto I
J:
	y = S
	goto e
g:
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if X != -1 {
		W = X
		goto w
	}
	goto J
B:
	aE = Fn11765(m, c)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = aF
	goto C
D:
	F = 0
	goto k
F:
	F = 0
	goto k
y:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	Fn11863(m, 2, 9282927, b+16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto c
z:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = af + 8
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aM == 0 {
		p = ag
		goto i
	}
	G = ag
	goto A
}
func Fn7071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, d, w, Y, x, Z, y, z, aa, A, B, C, D, ab, ac, c int32
	var ad, ae, af, b, E, ag, ah, l, n, ai, F, o, G, e, f, aj int32
	var H, ak, al, I, p, J, q, g, h, K, am, an, ao, L, ap, N int32
	var aq, O, P, i, ar, as, Q, r, j, at, au, s, av, aw, R, ax int32
	var ay, S, az, aA, t, u, T, U, V, aB, v, W, aC, k, aD int32
	var aE int64
	_, _ = ag, az
	X = m.G0
	d = X - 16
	m.G0 = d
	w = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != w {
		goto m
	}
	z = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 8 {
		goto n
	}
	A = 1
	B = z
	C = 9
	D = 18
o:
	Fn9525(m, C, A, 0, D, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = ac + -64
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = Fn7066(m, d+8, c, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		goto p
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b != 0 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if am&4 != 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+(aq|h)<<2)))
	if O == -1 {
		r = K
		goto c
	}
	P = O
s:
	i = P + N
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ar != h {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if as != 0 {
		goto e
	}
	j = i
f:
	if j == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	t = at
t:
	u = t + 8
	T = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if T&65280 == 0 {
		k = u
		goto h
	}
	if T&255 == 10 {
		goto u
	}
	v = u
v:
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
	k = v
h:
	aE = *(*int64)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l1))) = aE
	goto b
m:
	x = 1
	Fn9524(m, x, x)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		y = 0
		A = y
		B = 0
		C = w
		D = y
		goto o
	}
a:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
g:
	ay = *(*int32)(unsafe.Add(a, _consts[62]))
	S = 0
	az = Fn10001(m, ay, S, 8879935, S)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
i:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if av&64 != 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	R = aw - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto j
	}
	Fn9438(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	if s != 0 {
		t = s
		goto t
	}
	goto g
w:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	s = au
	goto i
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == 0 {
		goto x
	}
	l = E
y:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n+(ai|l)<<2)))
	if F == -1 {
		goto z
	}
	o = F + n
	G = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if G == b {
		q = o
		goto k
	}
	e = o
	f = G
A:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aj != l {
		goto d
	}
	if f == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H != ak {
		goto d
	}
	al = Fn27942(m, f+16, b+16, H)
	a = m.M
	if al == 0 {
		q = e
		goto k
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I == -1 {
		goto B
	}
	p = I + n
	J = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if J != b {
		e = p
		f = J
		goto A
	}
	q = p
k:
	g = q
l:
	if g != 0 {
		goto w
	}
	s = 0
	goto i
x:
	ag = Fn11765(m, b)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = ah
	goto y
z:
	g = 0
	goto l
B:
	g = 0
	goto l
c:
	j = r
	goto f
r:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(h) < uint32(an) {
		goto C
	}
D:
	j = 0
	goto f
C:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = ao + h<<4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if ap != 0 {
		r = L
		goto c
	}
	goto D
E:
	r = K
	goto c
e:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Q != -1 {
		P = Q
		goto s
	}
	goto E
u:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = U + 8
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U)+17)))
	if aB == 0 {
		k = V
		goto h
	}
	v = V
	goto v
}
func Fn7189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, c, C, p, q, D, d, k, l, E, r, F, G, H, I, e int32
	var J, K, s, L, f, t, N, O, P, Q, R, S, T, u, U, V int32
	var g, n, o, W, v, X, Y, Z, aa, h, ab, ac, w, ad, i, x int32
	var ae, af, y, ag, z, ah, b int32
	var A, ai, j float64
	B = m.G0
	c = B - 32
	m.G0 = c
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch C - 5 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(p)
	b = 4
a:
	m.G0 = c + 32
	return b
e:
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	if base.F64_eq(j, j) != 0 {
		b = 5
		goto a
	}
	z = 0
	Fn9533(m, l1, 8934400, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	b = z
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if D == 0 {
		goto k
	}
	P = Fn11694(m, q, l2, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	switch P - 4 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if V != 1 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = 6
	goto a
h:
	A = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = A
	j = A
	goto e
k:
	d = 0
	k = *(*int32)(unsafe.Add(a, _consts[63]))
	if k == d {
		f = d
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if E == 1 {
		e = l
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if F&252 != 204 {
		e = l
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	H = *(*int32)(unsafe.Add(a, uint32(r)+16))
	I = *(*int32)(unsafe.Add(a, uint32(G+H<<2)))
	e = I
f:
	if l1 == 0 {
		f = d
		goto c
	}
	if e == 0 {
		f = d
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(J) < uint32(l1) {
		f = d
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+28))
	s = 20
	L = *(*int32)(unsafe.Add(a, uint32(K+l1*s-s)))
	f = L + 16
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	t = 0
	Fn8924(m, t, 2, 9211153, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[45]))
	if O != 0 {
		b = t
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = 4
	goto a
b:
	return 0
m:
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = ai
	goto e
l:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if T == 1 {
		goto p
	}
	u = 4
q:
	b = u
	goto a
p:
	u = 7
	goto q
n:
	g = 0
	n = *(*int32)(unsafe.Add(a, _consts[63]))
	if n == g {
		i = g
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if W == 1 {
		h = o
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	if X&252 != 204 {
		h = o
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, _consts[64]))
	Z = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+Z<<2)))
	h = aa
g:
	if l1 == 0 {
		i = g
		goto d
	}
	if h == 0 {
		i = g
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ab) < uint32(l1) {
		i = g
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+28))
	w = 20
	ad = *(*int32)(unsafe.Add(a, uint32(ac+l1*w-w)))
	i = ad + 16
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	x = 0
	Fn8924(m, x, 2, 8916329, c+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[45]))
	if af != 0 {
		b = x
		goto a
	}
	goto o
j:
	y = 0
	Fn9533(m, l1, 8934438, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	b = y
	goto a
}
func Fn7280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, B, h, e, p, d, q, f, C, r, i, s, D, j, t int32
	var E, F, u, v, k, l, n, b, w, x, G, y, z, A, H, I int32
	var J, K, L, g, N int32
	o = base.I32_div_u_s(l1+2, int32(3))
	c = Fn9488(m, o, 4, 24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o << 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	if uint32(l1) < 3 {
		l = l0
		n = l1
		b = h
	} else {
		e = l0
		p = l1
		d = h
		for {
			q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
			f = 2
			C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(f)%32)))+uint32(_consts[65]))))
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(C)
			r = 1
			i = 4
			s = int32(*(*uint8)(unsafe.Add(a, uint32(e+r))))
			D = int32(*(*uint8)(unsafe.Add(a, uint32(q<<(uint(i)%32)&48|int32(uint32(s)>>(uint(i)%32)))+uint32(_consts[65]))))
			*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(D)
			j = 3
			t = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
			E = int32(*(*uint8)(unsafe.Add(a, uint32(t&63)+uint32(_consts[65]))))
			*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(E)
			F = int32(*(*uint8)(unsafe.Add(a, uint32(s<<(uint(f)%32)&60|int32(uint32(t)>>6))+uint32(_consts[65]))))
			*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(F)
			u = e + j
			v = d + i
			k = p - j
			if uint32(f) < uint32(k) {
				e = u
				p = k
				d = v
				continue
			}
			break
			break
		}
		l = u
		n = k
		b = v
	}
	if n == 0 {
		g = b
	} else {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
		x = 2
		G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(x)%32)))+uint32(_consts[65]))))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(G)
		y = w << 4 & 48
		if n == x {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
			A = 4
			H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(A)%32))|y)+uint32(_consts[65]))))
			*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(H)
			I = int32(*(*uint8)(unsafe.Add(a, uint32(z<<2&60)+uint32(_consts[65]))))
			*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(I)
			J = 61
			*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(J)
			g = b + A
		} else {
			K = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[65]))))
			*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(K)
			L = 15677
			*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(L)
			g = b + 4
		}
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g - h
	return c
}
func Fn7309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, t, b, i, u, d, v, j, w, x, e, k, l, y, z, n int32
	var o, p, A, B, q, C, D, E, c, r, F, G, f, g, s, H int32
	var I, J int32
	var K, L int64
	h = 0
	t = m.G0
	b = t - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if i == h {
		goto d
	}
	j = l0 + 48
	w = Fn9627(m, j, b+32, b+12, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
	Fn9622(m, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = i - 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	o = 0
	if n != 0 {
		goto f
	}
	p = o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if A&8 != 0 {
		goto h
	}
	q = o
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 80
	C = Fn10030(m, b+32, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	switch E {
	case 0:
		goto b
	default:
	case 10:
		goto j
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	L = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = L
b:
	m.G0 = b + 96
	return
d:
	Fn9524(m, 1, -1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto k
	}
	k = 9
l:
	if e != 0 {
		goto m
	}
	l = 12
n:
	Fn9525(m, k, 1, e, l, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
k:
	k = 2
	goto l
m:
	l = 0
	goto n
f:
	p = l0 - -64
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	q = B
	goto i
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r - 1
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if s&65280 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	goto c
o:
	K = *(*int64)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	Fn9481(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7310(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, h, r, d, s, i, t, u, e, j, k, v, l, w int32
	var x, y, z, A, B, C, D, c, n, E, F, f, g, o, G, H int32
	var I int32
	var J, K int64
	p = m.G0
	b = p - 96
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if q != 2 {
		goto d
	}
	i = l0 + 48
	t = Fn9627(m, i, b+32, b+12, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	l = l0 - -64
	Fn9622(m, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x != 7 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 80
	B = Fn10030(m, b+32, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	switch D {
	case 0:
		goto b
	default:
	case 10:
		goto g
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	K = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = K
b:
	m.G0 = b + 96
	return
d:
	h = 2
	Fn9524(m, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto h
	}
	j = 9
i:
	if e != 0 {
		goto j
	}
	k = 12
k:
	Fn9525(m, j, 1, e, k, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
h:
	j = 2
	goto i
j:
	k = 0
	goto k
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9525(m, 9, 2, y, 6, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n - 1
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if o&65280 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
	goto c
l:
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn9481(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7316(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, s, b, t, u, v, w, l, x, n, f, y, g, z, o, A int32
	var B, C, c, p, D, h, d, i, E, F, j, q, G, r, H, I int32
	var J int32
	var k int64
	_ = I
	e = 0
	s = m.G0
	b = s - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	u = Fn9560(m, t, 9226164, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != -1 {
		goto c
	}
d:
	m.G0 = b + 112
	return
a:
	return
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w == 25637016 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if g != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto b
	}
	A = Fn9488(m, o, 16, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto b
	}
	c = 4
	p = e
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = D + c
	d = 4
	i = *(*int32)(unsafe.Add(a, uint32(h-d)))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = F + c
	q = *(*int32)(unsafe.Add(a, uint32(h+d)))
	*(*int32)(unsafe.Add(a, uint32(j+d))) = q
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	*(*int32)(unsafe.Add(a, uint32(j-d))) = i
	if q&65280 != 0 {
		goto l
	}
m:
	r = p + 1
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(r) < uint32(H) {
		c = c + 16
		p = r
		goto k
	}
b:
	I = Fn7317(m, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
e:
	l = Fn9469(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, l, n, int32(156))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	goto f
g:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
	goto j
l:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	goto m
}
func Fn7407(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, E, c, F, n, G, d, H, o, p, I, q, e, r, J, K int32
	var s, f, L, t, u, N, O, l, v, w, P, x, y, g, h, i int32
	var j, Q, z, b, R, S, T, A, U, V, B, W, C, X, Y, D int32
	var Z int32
	_ = V
	k = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 2 {
		goto e
	}
	d = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 6 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		e = q
		goto d
	}
	s = 0
g:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L != 6 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	l = O
i:
	v = *(*int32)(unsafe.Add(a, uint32(l)+12))
	w = l + 16
	P = Fn27955(m, w)
	a = m.M
	if v == P {
		goto j
	}
	x = f
	y = 2
k:
	g = x
	h = 16
	i = y
	j = 9
b:
	Fn9525(m, j, i, 0, h, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
j:
	z = 0
	b = Fn7854(m, w, v, z, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 64 <= uint32(S) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	A = Fn9046(m, s+16, b+16, c+12, 5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= A {
		goto n
	}
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if X&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	D = Y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
e:
	n = 2
	Fn9524(m, n, n)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		g = k
		h = k
		i = k
		j = 1
		goto b
	}
a:
	return
d:
	r = 16
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = Fn27955(m, e+r)
	a = m.M
	if J == K {
		s = e
		goto g
	}
	g = d
	h = r
	i = 1
	j = 9
	goto b
f:
	o = 1
	p = Fn9542(m, d, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p == 0 {
		x = d
		y = o
		goto k
	}
	e = p
	goto d
h:
	t = 2
	u = Fn9542(m, f, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if u != 0 {
		l = u
		goto i
	}
	g = f
	h = 16
	i = t
	j = 9
	goto b
l:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(T)
	goto m
n:
	V = Fn12021(m, A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	W = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if W&64 != 0 {
		goto p
	}
	C = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	goto o
p:
	C = 6
	goto q
}
func Fn7540(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, v, b, g, h, w, c, x, i, j, y, z, k, l, n, o int32
	var A, B, d, C, D, p, e, E, F, q, G, H, r, I, J, s int32
	var K, t, u int32
	_ = K
	f = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto f
	}
	if g == 0 {
		goto c
	}
	c = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto g
	}
	j = 1
	y = Fn9548(m, c, b+12, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
	k = 9
	l = c
	n = j
i:
	o = 0
	Fn9525(m, k, n, o, o, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	u = *(*int32)(unsafe.Add(a, _consts[66]))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto b
d:
	if d == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if C != 1 {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if D&1 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[68]))
	if p != 0 {
		goto k
	}
	e = 0
l:
	E = *(*int32)(unsafe.Add(a, _consts[69]))
	if e != 0 {
		goto m
	}
	q = 0
	Fn8924(m, q, 2, 8461495, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = B
	goto d
f:
	h = 1
	Fn9524(m, 0, h)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		k = h
		l = 0
		n = f
		goto i
	}
a:
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = i
	goto d
e:
	H = *(*int32)(unsafe.Add(a, _consts[70]))
	if H != 0 {
		goto o
	}
	s = d
p:
	K = 25634412
	t = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = s
	if t != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	e = p + 16
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn8924(m, 0, 2, 9240251, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto n
o:
	r = 0
	Fn8924(m, r, 2, 8492735, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = J
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn7573(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, J, b, q, r, K, j, L, N, s, O, P, t, u, v, w int32
	var x, Q, k, l, n, o, R, g, c, y, S, z, T, U, V, A int32
	var W, B, X, C, D, h, Y, Z, E, p, i, aa, F, ab, G, H int32
	var d, e, ac, I, ad int32
	_ = S
	f = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto i
	}
	j = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 4 {
		goto j
	}
	s = 1
	O = Fn9548(m, j, b+12, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto d
	}
	k = 9
	l = j
	n = f
	o = s
e:
	Fn9525(m, k, o, 0, n, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = c - 1
	if 20 <= uint32(y) {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[71])))
	G = ab
l:
	H = G + g
	d = Fn27955(m, H)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	I = e + 16
	if d != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(d+I))) = uint8(ad)
	goto f
o:
	g = base.B2i32(x == 0)
	goto b
p:
	g = 1
	goto b
i:
	r = 1
	Fn9524(m, r, 2)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		k = r
		l = f
		n = f
		o = f
		goto e
	}
a:
	return
d:
	t = 0
	if q == 1 {
		g = t
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if u == 3 {
		g = t
		goto b
	}
	v = 2
	if u == v {
		goto p
	}
	w = l0 - -64
	x = Fn9545(m, w, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x != 2 {
		goto o
	}
	k = 9
	l = w
	n = v
	o = 2
	goto e
j:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	goto d
k:
	S = 25561480
	z = 0
	T = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if T&4 != 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	X = *(*int32)(unsafe.Add(a, _consts[74]))
	C = *(*int32)(unsafe.Add(a, uint32(B+(X|c)<<2)))
	if C == -1 {
		p = z
		goto c
	}
	D = C
r:
	h = D + B
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if Y != c {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if Z != 0 {
		goto g
	}
	i = h
h:
	if i != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
c:
	i = p
	goto h
q:
	U = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(c) < uint32(U) {
		goto u
	}
v:
	i = 0
	goto h
u:
	V = *(*int32)(unsafe.Add(a, _consts[73]))
	A = V + c<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if W != 0 {
		p = A
		goto c
	}
	goto v
w:
	p = z
	goto c
g:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E != -1 {
		D = E
		goto r
	}
	goto w
s:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if F != 0 {
		G = F
		goto l
	}
	goto t
m:
	base.MemoryCopy(m, I, H, d)
	goto n
}
func Fn7750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, A, b, k, B, e, C, D, l, n, E, f, c, o, p, F int32
	var q, G, H, I, g, r, J, h, i, j, s, t, u, v, K, L int32
	var w, N, O, x, P, y, Q, R, S, T, z int32
	d = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto g
	}
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto h
	}
	l = 1
	n = Fn9542(m, e, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		f = n
		goto c
	}
	h = e
	i = l
	j = 4
d:
	s = h
	t = i
	u = j
	v = 9
i:
	Fn9525(m, v, t, 0, u, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = Fn7751(m, N, O, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if x == 0 {
		goto j
	}
	y = Fn7748(m, f, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x != y {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+12))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto l
	}
	z = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto b
n:
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	w = L
	goto e
g:
	Fn9524(m, 2, 3)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		s = d
		t = d
		u = 0
		v = 1
		goto i
	}
a:
	return
c:
	c = l0 - -64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if o != 6 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
p:
	g = 0
f:
	if k == 2 {
		w = 0
		goto e
	}
	r = l0 + 80
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == 7 {
		goto n
	}
	h = r
	i = 3
	j = 6
	goto d
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	f = D
	goto c
o:
	switch o - 1 {
	case 0:
		goto q
	default:
	case 3:
		goto r
	}
	q = 2
	G = Fn9555(m, c, b+12, b+8, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto p
	}
	h = c
	i = q
	j = 29
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	goto f
r:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	g = p
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
l:
	z = 3
	goto m
}
func Fn7751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, r, ah, I, ai, aj, s, t, ak, J, u, K, j, k, al, L int32
	var am, an, N, v, O, w, g, ao, ap, b, aq, l, ar, as, at, P int32
	var au, av, x, y, aw, Q, z, R, n, o, ax, S, ay, az, T, A int32
	var U, B, h, aA, aB, e, V, aC, W, aD, X, c, aE, Y, aF, Z int32
	var aG, aH, C, D, aI, aa, E, ab, p, q, aJ, ac, aK, aL, ad, F int32
	var ae, G, i, aM, aN, f, af, aO, ag, aP, d int32
	_, _, _, _, _, _ = ah, ai, at, au, aF, aG
	H = 23079756
	if l2 != 0 {
		d = H
		goto a
	}
	if l0 != 0 {
		goto n
	}
	switch l1 {
	case 0, 1:
		d = H
		goto a
	case 2:
		goto o
	case 3:
		goto p
	default:
	}
	d = 0
a:
	return d
n:
	r = 0
	ah = 25562016
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I == r {
		goto q
	}
	s = I
r:
	t = *(*int32)(unsafe.Add(a, _consts[76]))
	ak = *(*int32)(unsafe.Add(a, _consts[77]))
	J = *(*int32)(unsafe.Add(a, uint32(t+(ak|s)<<2)))
	if J == -1 {
		goto s
	}
	u = J + t
	K = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if K == l0 {
		w = u
		goto f
	}
	j = u
	k = K
t:
	al = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if al != s {
		goto b
	}
	if k == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L != am {
		goto b
	}
	an = Fn27942(m, k+16, l0+16, L)
	a = m.M
	if an == 0 {
		w = j
		goto f
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N == -1 {
		goto u
	}
	v = N + t
	O = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if O != l0 {
		j = v
		k = O
		goto t
	}
	w = v
f:
	g = w
g:
	if g == 0 {
		d = r
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ao != 13 {
		d = r
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	return ap
q:
	ai = Fn11765(m, l0)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = aj
	goto r
s:
	g = 0
	goto g
u:
	g = 0
	goto g
p:
	X = 0
	c = Fn9460(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(Y)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 7235369726244254305
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	aF = 25562016
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z == Y {
		goto v
	}
	C = Z
w:
	D = *(*int32)(unsafe.Add(a, _consts[76]))
	aI = *(*int32)(unsafe.Add(a, _consts[77]))
	aa = *(*int32)(unsafe.Add(a, uint32(D+(aI|C)<<2)))
	if aa == -1 {
		goto x
	}
	E = aa + D
	ab = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ab == c {
		G = E
		goto h
	}
	p = E
	q = ab
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aJ != C {
		goto d
	}
	if q == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac != aK {
		goto d
	}
	aL = Fn27942(m, q+16, c+16, ac)
	a = m.M
	if aL == 0 {
		G = p
		goto h
	}
d:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ad == -1 {
		goto z
	}
	F = ad + D
	ae = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ae != c {
		p = F
		q = ae
		goto y
	}
	G = F
h:
	i = G
i:
	if i == 0 {
		f = X
		goto j
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aM != 13 {
		f = X
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	f = aN
j:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af&64 != 0 {
		d = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = aO - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		d = f
		goto a
	}
	if af&128 != 0 {
		goto A
	}
	Fn9438(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	return f
o:
	b = Fn9459(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(l)
	ar = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = as
	at = 25562016
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P == l {
		goto B
	}
	x = P
C:
	y = *(*int32)(unsafe.Add(a, _consts[76]))
	aw = *(*int32)(unsafe.Add(a, _consts[77]))
	Q = *(*int32)(unsafe.Add(a, uint32(y+(aw|x)<<2)))
	if Q == -1 {
		goto D
	}
	z = Q + y
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if R == b {
		B = z
		goto k
	}
	n = z
	o = R
E:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ax != x {
		goto e
	}
	if o == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S != ay {
		goto e
	}
	az = Fn27942(m, o+16, b+16, S)
	a = m.M
	if az == 0 {
		B = n
		goto k
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if T == -1 {
		goto F
	}
	A = T + y
	U = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if U != b {
		n = A
		o = U
		goto E
	}
	B = A
k:
	h = B
l:
	if h == 0 {
		e = l
		goto m
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aA != 13 {
		e = l
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	e = aB
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if V&64 != 0 {
		d = e
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	W = aC - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		d = e
		goto a
	}
	if V&128 != 0 {
		goto G
	}
	Fn9438(m, b)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		return e
	}
c:
	return 0
B:
	au = Fn11765(m, b)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = av
	goto C
D:
	h = 0
	goto l
F:
	h = 0
	goto l
G:
	Fn27978(m, b)
	a = m.M
	return e
v:
	aG = Fn11765(m, c)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = aH
	goto w
x:
	i = 0
	goto i
z:
	i = 0
	goto i
A:
	Fn27978(m, c)
	a = m.M
	return f
}
func Fn7932(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, z, A, k, B, l, C, n, e, D, E, o, p, F, q, r int32
	var s, t, G, f, b, c, H, u, I, J, K, g, h, d, L, v int32
	var N, O, w, P, x, Q, R int32
	var i, y int64
	j = 0
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < j {
		goto d
	}
	k = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != k {
		goto e
	}
	e = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto f
	}
	o = 1
	p = Fn9542(m, e, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto c
	}
	q = o
	r = e
	s = 9
	t = 4
g:
	Fn9525(m, s, q, 0, t, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	R = m.G0
	m.G0 = R + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = Fn9485(m, b&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	u = c + 16
	if b != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b+u))) = uint8(I)
	if uint32(b) < 2 {
		goto b
	}
	J = Fn4972(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h < 2 {
		goto b
	}
	d = h + 15
	i = base.I64_extend_i32_u(h) - 1
j:
	L = *(*int32)(unsafe.Add(a, _consts[46]))
	v = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 0, d-16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[45]))
	if O != 0 {
		goto b
	}
	if base.I64_extend_i32_s(v) != i {
		goto k
	}
l:
	y = i - 1
	if y != 0 {
		d = d - 1
		i = y
		goto j
	}
	goto b
e:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		n = 0
		q = n
		r = j
		s = k
		t = n
		goto g
	}
a:
	return
f:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	f = E
	goto c
h:
	base.MemoryCopy(m, u, f+16, b)
	goto i
k:
	w = d + g
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	x = v + (g + 16)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(P)
	goto l
}
func Fn8056(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bB, bC, c5, c6, e5, c7, c8, c9, da, db, dc, dd, de, bD, bE, bF int64
	var bG, bH, bI, bJ, bK, N, b, c, d, e, f, g, h, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, e6, e7, bL, bM int64
	var ba, bN, br, bO, bb, bP, df, bQ, aZ, bR, dg, bS, a0, bT, bc, bU int64
	var e8, e9, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, fa, dA, dB, dC, fb, fc, fd, fe, ff, fg, fh int64
	var fi, fj, bV, bW, bX, bY, bZ, b0, b1, b2, ad, i, j, k, l, n int64
	var o, p, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	var as, fk, fl, b3, b4, bd, b5, bs, b6, be, b7, dD, b8, a1, b9, dE int64
	var ca, a2, cb, bf, cc, fm, fn, dF, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, fo, dS, dT, dU, dV, dW, dX, dY, dZ, cd, ce, cf int64
	var cg, ch, ci, cj, ck, at, q, r, s, t, u, v, w, au, av, aw int64
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, fp, fq, cl, cm int64
	var bg, cn, bt, co, bh, cp, d0, cq, a3, cr, d1, cs, a4, ct, bi, cu int64
	var fr, fs, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, eh, ei, ej, ek, el, em, ft, fu, fv, fw, fx, fy, fz, fA, fB int64
	var cv, cw, cx, cy, cz, cA, cB, cC, aJ, x, y, z, A, B, C, D int64
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, fC int64
	var fD, cD, cE, bj, cF, bu, cG, bk, cH, en, cI, a5, cJ, eo, cK, a6 int64
	var cL, bl, cM, fE, fF, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int64
	var bv, cN, eA, a7, eB, fG, E, eC, I, eD, cO, bm, eE, eF, bw, cP int32
	var eG, eH, eI, a8, a9, eJ, cQ, eK, eL, fH, F, J, eM, cR, bn, eN int32
	var eO, bx, cS, eP, eQ, cT, eR, cU, cV, fI, G, eS, K, eT, cW, bo int32
	var eU, eV, by, cX, eW, eX, eY, cY, cZ, bp, c0, eZ, c1, fJ, H, L int32
	var e0, c2, bq, e1, e2, bz, c3, e3, e4, bA, c4 int32
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	if bB != 0 {
		goto d
	}
	a8 = l0
	a9 = l1
e:
	if 128 <= uint32(a9) {
		goto f
	}
	eY = a8
	cY = a9
g:
	if cY == 0 {
		goto h
	}
	cZ = eY
	bp = cY
a:
	c0 = l2 + 88
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	if bp != 0 {
		goto i
	}
j:
	c1 = bp + eZ
	if uint32(c1) < 128 {
		c4 = c1
		goto b
	}
	fJ = m.G0
	H = fJ - 640
	m.G0 = H
	el = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	em = el + base.I64_extend_i32_u(int32(128))
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = em
	if uint64(em) < uint64(el) {
		goto k
	}
l:
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	L = c0
	cv = fu
	cw = fv
	cx = fw
	cy = fx
	cz = fy
	cA = fz
	cB = fA
	cC = fB
	e0 = 16
m:
	aJ = *(*int64)(unsafe.Add(a, uint32(L)))
	x = 56
	y = 65280
	z = 40
	A = 16711680
	B = 24
	C = 4278190080
	D = 8
	*(*int64)(unsafe.Add(a, uint32(H))) = aJ<<(uint(x)%64) | aJ&y<<(uint(z)%64) | (aJ&A<<(uint(B)%64) | aJ&C<<(uint(D)%64)) | (int64(uint64(aJ)>>(uint(D)%64))&C | int64(uint64(aJ)>>(uint(B)%64))&A | (int64(uint64(aJ)>>(uint(z)%64))&y | int64(uint64(aJ)>>(uint(x)%64))))
	aK = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aK<<(uint(x)%64) | aK&y<<(uint(z)%64) | (aK&A<<(uint(B)%64) | aK&C<<(uint(D)%64)) | (int64(uint64(aK)>>(uint(D)%64))&C | int64(uint64(aK)>>(uint(B)%64))&A | (int64(uint64(aK)>>(uint(z)%64))&y | int64(uint64(aK)>>(uint(x)%64))))
	aL = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = aL<<(uint(x)%64) | aL&y<<(uint(z)%64) | (aL&A<<(uint(B)%64) | aL&C<<(uint(D)%64)) | (int64(uint64(aL)>>(uint(D)%64))&C | int64(uint64(aL)>>(uint(B)%64))&A | (int64(uint64(aL)>>(uint(z)%64))&y | int64(uint64(aL)>>(uint(x)%64))))
	aM = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = aM<<(uint(x)%64) | aM&y<<(uint(z)%64) | (aM&A<<(uint(B)%64) | aM&C<<(uint(D)%64)) | (int64(uint64(aM)>>(uint(D)%64))&C | int64(uint64(aM)>>(uint(B)%64))&A | (int64(uint64(aM)>>(uint(z)%64))&y | int64(uint64(aM)>>(uint(x)%64))))
	aN = *(*int64)(unsafe.Add(a, uint32(L)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = aN<<(uint(x)%64) | aN&y<<(uint(z)%64) | (aN&A<<(uint(B)%64) | aN&C<<(uint(D)%64)) | (int64(uint64(aN)>>(uint(D)%64))&C | int64(uint64(aN)>>(uint(B)%64))&A | (int64(uint64(aN)>>(uint(z)%64))&y | int64(uint64(aN)>>(uint(x)%64))))
	aO = *(*int64)(unsafe.Add(a, uint32(L)+40))
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = aO<<(uint(x)%64) | aO&y<<(uint(z)%64) | (aO&A<<(uint(B)%64) | aO&C<<(uint(D)%64)) | (int64(uint64(aO)>>(uint(D)%64))&C | int64(uint64(aO)>>(uint(B)%64))&A | (int64(uint64(aO)>>(uint(z)%64))&y | int64(uint64(aO)>>(uint(x)%64))))
	aP = *(*int64)(unsafe.Add(a, uint32(L)+48))
	*(*int64)(unsafe.Add(a, uint32(H)+48)) = aP<<(uint(x)%64) | aP&y<<(uint(z)%64) | (aP&A<<(uint(B)%64) | aP&C<<(uint(D)%64)) | (int64(uint64(aP)>>(uint(D)%64))&C | int64(uint64(aP)>>(uint(B)%64))&A | (int64(uint64(aP)>>(uint(z)%64))&y | int64(uint64(aP)>>(uint(x)%64))))
	aQ = *(*int64)(unsafe.Add(a, uint32(L)+56))
	*(*int64)(unsafe.Add(a, uint32(H)+56)) = aQ<<(uint(x)%64) | aQ&y<<(uint(z)%64) | (aQ&A<<(uint(B)%64) | aQ&C<<(uint(D)%64)) | (int64(uint64(aQ)>>(uint(D)%64))&C | int64(uint64(aQ)>>(uint(B)%64))&A | (int64(uint64(aQ)>>(uint(z)%64))&y | int64(uint64(aQ)>>(uint(x)%64))))
	aR = *(*int64)(unsafe.Add(a, uint32(L)+64))
	*(*int64)(unsafe.Add(a, uint32(H)+64)) = aR<<(uint(x)%64) | aR&y<<(uint(z)%64) | (aR&A<<(uint(B)%64) | aR&C<<(uint(D)%64)) | (int64(uint64(aR)>>(uint(D)%64))&C | int64(uint64(aR)>>(uint(B)%64))&A | (int64(uint64(aR)>>(uint(z)%64))&y | int64(uint64(aR)>>(uint(x)%64))))
	aS = *(*int64)(unsafe.Add(a, uint32(L)+72))
	*(*int64)(unsafe.Add(a, uint32(H)+72)) = aS<<(uint(x)%64) | aS&y<<(uint(z)%64) | (aS&A<<(uint(B)%64) | aS&C<<(uint(D)%64)) | (int64(uint64(aS)>>(uint(D)%64))&C | int64(uint64(aS)>>(uint(B)%64))&A | (int64(uint64(aS)>>(uint(z)%64))&y | int64(uint64(aS)>>(uint(x)%64))))
	aT = *(*int64)(unsafe.Add(a, uint32(L)+80))
	*(*int64)(unsafe.Add(a, uint32(H)+80)) = aT<<(uint(x)%64) | aT&y<<(uint(z)%64) | (aT&A<<(uint(B)%64) | aT&C<<(uint(D)%64)) | (int64(uint64(aT)>>(uint(D)%64))&C | int64(uint64(aT)>>(uint(B)%64))&A | (int64(uint64(aT)>>(uint(z)%64))&y | int64(uint64(aT)>>(uint(x)%64))))
	aU = *(*int64)(unsafe.Add(a, uint32(L)+88))
	*(*int64)(unsafe.Add(a, uint32(H)+88)) = aU<<(uint(x)%64) | aU&y<<(uint(z)%64) | (aU&A<<(uint(B)%64) | aU&C<<(uint(D)%64)) | (int64(uint64(aU)>>(uint(D)%64))&C | int64(uint64(aU)>>(uint(B)%64))&A | (int64(uint64(aU)>>(uint(z)%64))&y | int64(uint64(aU)>>(uint(x)%64))))
	aV = *(*int64)(unsafe.Add(a, uint32(L)+96))
	*(*int64)(unsafe.Add(a, uint32(H)+96)) = aV<<(uint(x)%64) | aV&y<<(uint(z)%64) | (aV&A<<(uint(B)%64) | aV&C<<(uint(D)%64)) | (int64(uint64(aV)>>(uint(D)%64))&C | int64(uint64(aV)>>(uint(B)%64))&A | (int64(uint64(aV)>>(uint(z)%64))&y | int64(uint64(aV)>>(uint(x)%64))))
	aW = *(*int64)(unsafe.Add(a, uint32(L)+104))
	*(*int64)(unsafe.Add(a, uint32(H)+104)) = aW<<(uint(x)%64) | aW&y<<(uint(z)%64) | (aW&A<<(uint(B)%64) | aW&C<<(uint(D)%64)) | (int64(uint64(aW)>>(uint(D)%64))&C | int64(uint64(aW)>>(uint(B)%64))&A | (int64(uint64(aW)>>(uint(z)%64))&y | int64(uint64(aW)>>(uint(x)%64))))
	aX = *(*int64)(unsafe.Add(a, uint32(L)+112))
	*(*int64)(unsafe.Add(a, uint32(H)+112)) = aX<<(uint(x)%64) | aX&y<<(uint(z)%64) | (aX&A<<(uint(B)%64) | aX&C<<(uint(D)%64)) | (int64(uint64(aX)>>(uint(D)%64))&C | int64(uint64(aX)>>(uint(B)%64))&A | (int64(uint64(aX)>>(uint(z)%64))&y | int64(uint64(aX)>>(uint(x)%64))))
	aY = *(*int64)(unsafe.Add(a, uint32(L)+120))
	*(*int64)(unsafe.Add(a, uint32(H)+120)) = aY<<(uint(x)%64) | aY&y<<(uint(z)%64) | (aY&A<<(uint(B)%64) | aY&C<<(uint(D)%64)) | (int64(uint64(aY)>>(uint(D)%64))&C | int64(uint64(aY)>>(uint(B)%64))&A | (int64(uint64(aY)>>(uint(z)%64))&y | int64(uint64(aY)>>(uint(x)%64))))
	c2 = 0
n:
	bq = H + c2
	fC = *(*int64)(unsafe.Add(a, uint32(bq)))
	fD = *(*int64)(unsafe.Add(a, uint32(bq+72)))
	cD = *(*int64)(unsafe.Add(a, uint32(bq+112)))
	e1 = 8
	cE = *(*int64)(unsafe.Add(a, uint32(bq+e1)))
	*(*int64)(unsafe.Add(a, uint32(bq+128))) = fC + (fD + (base.I64_rotl(cD, int64(45)) ^ base.I64_rotl(cD, int64(3)) ^ int64(uint64(cD)>>6))) + (base.I64_rotl(cE, int64(63)) ^ base.I64_rotl(cE, int64(56)) ^ int64(uint64(cE)>>7))
	e2 = c2 + e1
	if e2 != 512 {
		c2 = e2
		goto n
	}
	c3 = 0
	cF = cB
	cG = cx
	cH = cA
	cI = cz
	cJ = cy
	cK = cv
	cL = cC
	cM = cw
	bz = c3
	bj = cF
	bu = cG
	bk = cH
	en = cI
	a5 = cJ
	eo = cK
	a6 = cL
	bl = cM
o:
	fE = *(*int64)(unsafe.Add(a, uint32(bz+H)))
	fF = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[80])))
	ep = fE + (fF + (eo + (bl ^ (bl^bu)&a5) + (base.I64_rotl(a5, int64(50)) ^ base.I64_rotl(a5, int64(46)) ^ base.I64_rotl(a5, int64(23)))))
	eq = ep + (base.I64_rotl(a6, int64(36)) ^ base.I64_rotl(a6, int64(30)) ^ base.I64_rotl(a6, int64(25)) + (a6&(bj^bk) ^ bj&bk))
	er = ep + en
	e3 = bz + 8
	if e3 != 640 {
		c3 = e3
		cF = a6
		cG = a5
		cH = bj
		cI = bk
		cJ = er
		cK = bl
		cL = eq
		cM = bu
		bz = c3
		bj = cF
		bu = cG
		bk = cH
		en = cI
		a5 = cJ
		eo = cK
		a6 = cL
		bl = cM
		goto o
	}
	es = cv + bl
	et = cw + bu
	eu = a5 + cx
	ev = er + cy
	ew = bk + cz
	ex = bj + cA
	ey = a6 + cB
	ez = cC + eq
	e4 = e0 - 16
	if e4 != 0 {
		L = L + 128
		cv = es
		cw = et
		cx = eu
		cy = ev
		cz = ew
		cA = ex
		cB = ey
		cC = ez
		e0 = e4
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = es
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = et
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = eu
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = ev
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = ew
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = ex
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ey
	*(*int64)(unsafe.Add(a, uint32(l2))) = ez
	m.G0 = H + 640
	bA = c1 - 128
	if bA == 0 {
		c4 = bA
		goto b
	}
	base.MemoryCopy(m, c0, l2+216, bA)
	c4 = bA
b:
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = base.I64_extend_i32_u(c4)
h:
	return
d:
	bv = l2 + 88
	cN = base.I32_wrap_i64(bB)
	eA = 256 - cN
	if uint32(eA) < uint32(l1) {
		goto p
	}
	a7 = l1
q:
	if a7 != 0 {
		goto r
	}
s:
	bC = bB + base.I64_extend_i32_u(a7)
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = bC
	if uint64(bC) < 129 {
		goto c
	}
	eB = base.I32_wrap_i64(bC) & -128
	fG = m.G0
	E = fG - 640
	m.G0 = E
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	c6 = c5 + base.I64_extend_i32_u(eB)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c6
	eC = int32(uint32(eB) >> 3)
	if uint64(c6) < uint64(c5) {
		goto t
	}
u:
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	da = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	db = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	if eC != 0 {
		goto v
	}
	ds = c7
	dt = c8
	du = c9
	dv = da
	dw = db
	dx = dc
	dy = dd
	dz = de
w:
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = ds
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = dt
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = du
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = dv
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = dw
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = dx
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = dy
	*(*int64)(unsafe.Add(a, uint32(l2))) = dz
	m.G0 = E + 640
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	dA = fa & 127
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = dA
	eI = base.I32_wrap_i64(dA)
	if eI == 0 {
		goto c
	}
	base.MemoryCopy(m, bv, bv+(a7+cN)&-128, eI)
c:
	a8 = l0 + a7
	a9 = l1 - a7
	goto e
p:
	a7 = eA
	goto q
r:
	base.MemoryCopy(m, bv+cN, l0, a7)
	goto s
t:
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = e5 + 1
	goto u
v:
	I = bv
	bD = c7
	bE = c8
	bF = c9
	bG = da
	bH = db
	bI = dc
	bJ = dd
	bK = de
	eD = eC
x:
	N = *(*int64)(unsafe.Add(a, uint32(I)))
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	*(*int64)(unsafe.Add(a, uint32(E))) = N<<(uint(b)%64) | N&c<<(uint(d)%64) | (N&e<<(uint(f)%64) | N&g<<(uint(h)%64)) | (int64(uint64(N)>>(uint(h)%64))&g | int64(uint64(N)>>(uint(f)%64))&e | (int64(uint64(N)>>(uint(d)%64))&c | int64(uint64(N)>>(uint(b)%64))))
	O = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = O<<(uint(b)%64) | O&c<<(uint(d)%64) | (O&e<<(uint(f)%64) | O&g<<(uint(h)%64)) | (int64(uint64(O)>>(uint(h)%64))&g | int64(uint64(O)>>(uint(f)%64))&e | (int64(uint64(O)>>(uint(d)%64))&c | int64(uint64(O)>>(uint(b)%64))))
	P = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = P<<(uint(b)%64) | P&c<<(uint(d)%64) | (P&e<<(uint(f)%64) | P&g<<(uint(h)%64)) | (int64(uint64(P)>>(uint(h)%64))&g | int64(uint64(P)>>(uint(f)%64))&e | (int64(uint64(P)>>(uint(d)%64))&c | int64(uint64(P)>>(uint(b)%64))))
	Q = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = Q<<(uint(b)%64) | Q&c<<(uint(d)%64) | (Q&e<<(uint(f)%64) | Q&g<<(uint(h)%64)) | (int64(uint64(Q)>>(uint(h)%64))&g | int64(uint64(Q)>>(uint(f)%64))&e | (int64(uint64(Q)>>(uint(d)%64))&c | int64(uint64(Q)>>(uint(b)%64))))
	R = *(*int64)(unsafe.Add(a, uint32(I)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = R<<(uint(b)%64) | R&c<<(uint(d)%64) | (R&e<<(uint(f)%64) | R&g<<(uint(h)%64)) | (int64(uint64(R)>>(uint(h)%64))&g | int64(uint64(R)>>(uint(f)%64))&e | (int64(uint64(R)>>(uint(d)%64))&c | int64(uint64(R)>>(uint(b)%64))))
	S = *(*int64)(unsafe.Add(a, uint32(I)+40))
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = S<<(uint(b)%64) | S&c<<(uint(d)%64) | (S&e<<(uint(f)%64) | S&g<<(uint(h)%64)) | (int64(uint64(S)>>(uint(h)%64))&g | int64(uint64(S)>>(uint(f)%64))&e | (int64(uint64(S)>>(uint(d)%64))&c | int64(uint64(S)>>(uint(b)%64))))
	T = *(*int64)(unsafe.Add(a, uint32(I)+48))
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = T<<(uint(b)%64) | T&c<<(uint(d)%64) | (T&e<<(uint(f)%64) | T&g<<(uint(h)%64)) | (int64(uint64(T)>>(uint(h)%64))&g | int64(uint64(T)>>(uint(f)%64))&e | (int64(uint64(T)>>(uint(d)%64))&c | int64(uint64(T)>>(uint(b)%64))))
	U = *(*int64)(unsafe.Add(a, uint32(I)+56))
	*(*int64)(unsafe.Add(a, uint32(E)+56)) = U<<(uint(b)%64) | U&c<<(uint(d)%64) | (U&e<<(uint(f)%64) | U&g<<(uint(h)%64)) | (int64(uint64(U)>>(uint(h)%64))&g | int64(uint64(U)>>(uint(f)%64))&e | (int64(uint64(U)>>(uint(d)%64))&c | int64(uint64(U)>>(uint(b)%64))))
	V = *(*int64)(unsafe.Add(a, uint32(I)+64))
	*(*int64)(unsafe.Add(a, uint32(E)+64)) = V<<(uint(b)%64) | V&c<<(uint(d)%64) | (V&e<<(uint(f)%64) | V&g<<(uint(h)%64)) | (int64(uint64(V)>>(uint(h)%64))&g | int64(uint64(V)>>(uint(f)%64))&e | (int64(uint64(V)>>(uint(d)%64))&c | int64(uint64(V)>>(uint(b)%64))))
	W = *(*int64)(unsafe.Add(a, uint32(I)+72))
	*(*int64)(unsafe.Add(a, uint32(E)+72)) = W<<(uint(b)%64) | W&c<<(uint(d)%64) | (W&e<<(uint(f)%64) | W&g<<(uint(h)%64)) | (int64(uint64(W)>>(uint(h)%64))&g | int64(uint64(W)>>(uint(f)%64))&e | (int64(uint64(W)>>(uint(d)%64))&c | int64(uint64(W)>>(uint(b)%64))))
	X = *(*int64)(unsafe.Add(a, uint32(I)+80))
	*(*int64)(unsafe.Add(a, uint32(E)+80)) = X<<(uint(b)%64) | X&c<<(uint(d)%64) | (X&e<<(uint(f)%64) | X&g<<(uint(h)%64)) | (int64(uint64(X)>>(uint(h)%64))&g | int64(uint64(X)>>(uint(f)%64))&e | (int64(uint64(X)>>(uint(d)%64))&c | int64(uint64(X)>>(uint(b)%64))))
	Y = *(*int64)(unsafe.Add(a, uint32(I)+88))
	*(*int64)(unsafe.Add(a, uint32(E)+88)) = Y<<(uint(b)%64) | Y&c<<(uint(d)%64) | (Y&e<<(uint(f)%64) | Y&g<<(uint(h)%64)) | (int64(uint64(Y)>>(uint(h)%64))&g | int64(uint64(Y)>>(uint(f)%64))&e | (int64(uint64(Y)>>(uint(d)%64))&c | int64(uint64(Y)>>(uint(b)%64))))
	Z = *(*int64)(unsafe.Add(a, uint32(I)+96))
	*(*int64)(unsafe.Add(a, uint32(E)+96)) = Z<<(uint(b)%64) | Z&c<<(uint(d)%64) | (Z&e<<(uint(f)%64) | Z&g<<(uint(h)%64)) | (int64(uint64(Z)>>(uint(h)%64))&g | int64(uint64(Z)>>(uint(f)%64))&e | (int64(uint64(Z)>>(uint(d)%64))&c | int64(uint64(Z)>>(uint(b)%64))))
	aa = *(*int64)(unsafe.Add(a, uint32(I)+104))
	*(*int64)(unsafe.Add(a, uint32(E)+104)) = aa<<(uint(b)%64) | aa&c<<(uint(d)%64) | (aa&e<<(uint(f)%64) | aa&g<<(uint(h)%64)) | (int64(uint64(aa)>>(uint(h)%64))&g | int64(uint64(aa)>>(uint(f)%64))&e | (int64(uint64(aa)>>(uint(d)%64))&c | int64(uint64(aa)>>(uint(b)%64))))
	ab = *(*int64)(unsafe.Add(a, uint32(I)+112))
	*(*int64)(unsafe.Add(a, uint32(E)+112)) = ab<<(uint(b)%64) | ab&c<<(uint(d)%64) | (ab&e<<(uint(f)%64) | ab&g<<(uint(h)%64)) | (int64(uint64(ab)>>(uint(h)%64))&g | int64(uint64(ab)>>(uint(f)%64))&e | (int64(uint64(ab)>>(uint(d)%64))&c | int64(uint64(ab)>>(uint(b)%64))))
	ac = *(*int64)(unsafe.Add(a, uint32(I)+120))
	*(*int64)(unsafe.Add(a, uint32(E)+120)) = ac<<(uint(b)%64) | ac&c<<(uint(d)%64) | (ac&e<<(uint(f)%64) | ac&g<<(uint(h)%64)) | (int64(uint64(ac)>>(uint(h)%64))&g | int64(uint64(ac)>>(uint(f)%64))&e | (int64(uint64(ac)>>(uint(d)%64))&c | int64(uint64(ac)>>(uint(b)%64))))
	cO = 0
y:
	bm = E + cO
	e6 = *(*int64)(unsafe.Add(a, uint32(bm)))
	e7 = *(*int64)(unsafe.Add(a, uint32(bm+72)))
	bL = *(*int64)(unsafe.Add(a, uint32(bm+112)))
	eE = 8
	bM = *(*int64)(unsafe.Add(a, uint32(bm+eE)))
	*(*int64)(unsafe.Add(a, uint32(bm+128))) = e6 + (e7 + (base.I64_rotl(bL, int64(45)) ^ base.I64_rotl(bL, int64(3)) ^ int64(uint64(bL)>>6))) + (base.I64_rotl(bM, int64(63)) ^ base.I64_rotl(bM, int64(56)) ^ int64(uint64(bM)>>7))
	eF = cO + eE
	if eF != 512 {
		cO = eF
		goto y
	}
	cP = 0
	bN = bJ
	bO = bF
	bP = bI
	bQ = bH
	bR = bG
	bS = bD
	bT = bK
	bU = bE
	bw = cP
	ba = bN
	br = bO
	bb = bP
	df = bQ
	aZ = bR
	dg = bS
	a0 = bT
	bc = bU
z:
	e8 = *(*int64)(unsafe.Add(a, uint32(bw+E)))
	e9 = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[80])))
	dh = e8 + (e9 + (dg + (bc ^ (bc^br)&aZ) + (base.I64_rotl(aZ, int64(50)) ^ base.I64_rotl(aZ, int64(46)) ^ base.I64_rotl(aZ, int64(23)))))
	di = dh + (base.I64_rotl(a0, int64(36)) ^ base.I64_rotl(a0, int64(30)) ^ base.I64_rotl(a0, int64(25)) + (a0&(ba^bb) ^ ba&bb))
	dj = dh + df
	eG = bw + 8
	if eG != 640 {
		cP = eG
		bN = a0
		bO = aZ
		bP = ba
		bQ = bb
		bR = dj
		bS = bc
		bT = di
		bU = br
		bw = cP
		ba = bN
		br = bO
		bb = bP
		df = bQ
		aZ = bR
		dg = bS
		a0 = bT
		bc = bU
		goto z
	}
	dk = bD + bc
	dl = bE + br
	dm = aZ + bF
	dn = dj + bG
	do = bb + bH
	dp = ba + bI
	dq = a0 + bJ
	dr = bK + di
	eH = eD - 16
	if eH != 0 {
		I = I + 128
		bD = dk
		bE = dl
		bF = dm
		bG = dn
		bH = do
		bI = dp
		bJ = dq
		bK = dr
		eD = eH
		goto x
	}
	ds = dk
	dt = dl
	du = dm
	dv = dn
	dw = do
	dx = dp
	dy = dq
	dz = dr
	goto w
f:
	if a8&7 != 0 {
		goto A
	}
	cV = a9 & -128
	fI = m.G0
	G = fI - 640
	m.G0 = G
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	dR = dQ + base.I64_extend_i32_u(cV)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = dR
	eS = int32(uint32(cV) >> 3)
	if uint64(dR) < uint64(dQ) {
		goto B
	}
C:
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	dW = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	if eS != 0 {
		goto D
	}
	ed = dS
	ee = dT
	ef = dU
	eg = dV
	eh = dW
	ei = dX
	ej = dY
	ek = dZ
E:
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = ed
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = ee
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = ef
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = eg
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = eh
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = ei
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ej
	*(*int64)(unsafe.Add(a, uint32(l2))) = ek
	m.G0 = G + 640
	eY = a8 + cV
	cY = a9 & 127
	goto g
A:
	if a9 == 128 {
		goto F
	}
	eJ = l2 + 88
	cQ = a8
	eK = a9
G:
	eL = 128
	base.MemoryCopy(m, eJ, cQ, eL)
	fH = m.G0
	F = fH - 640
	m.G0 = F
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	dC = dB + base.I64_extend_i32_u(eL)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = dC
	if uint64(dC) < uint64(dB) {
		goto H
	}
I:
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	J = eJ
	bV = fc
	bW = fd
	bX = fe
	bY = ff
	bZ = fg
	b0 = fh
	b1 = fi
	b2 = fj
	eM = 16
J:
	ad = *(*int64)(unsafe.Add(a, uint32(J)))
	i = 56
	j = 65280
	k = 40
	l = 16711680
	n = 24
	o = 4278190080
	p = 8
	*(*int64)(unsafe.Add(a, uint32(F))) = ad<<(uint(i)%64) | ad&j<<(uint(k)%64) | (ad&l<<(uint(n)%64) | ad&o<<(uint(p)%64)) | (int64(uint64(ad)>>(uint(p)%64))&o | int64(uint64(ad)>>(uint(n)%64))&l | (int64(uint64(ad)>>(uint(k)%64))&j | int64(uint64(ad)>>(uint(i)%64))))
	ae = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = ae<<(uint(i)%64) | ae&j<<(uint(k)%64) | (ae&l<<(uint(n)%64) | ae&o<<(uint(p)%64)) | (int64(uint64(ae)>>(uint(p)%64))&o | int64(uint64(ae)>>(uint(n)%64))&l | (int64(uint64(ae)>>(uint(k)%64))&j | int64(uint64(ae)>>(uint(i)%64))))
	af = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = af<<(uint(i)%64) | af&j<<(uint(k)%64) | (af&l<<(uint(n)%64) | af&o<<(uint(p)%64)) | (int64(uint64(af)>>(uint(p)%64))&o | int64(uint64(af)>>(uint(n)%64))&l | (int64(uint64(af)>>(uint(k)%64))&j | int64(uint64(af)>>(uint(i)%64))))
	ag = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = ag<<(uint(i)%64) | ag&j<<(uint(k)%64) | (ag&l<<(uint(n)%64) | ag&o<<(uint(p)%64)) | (int64(uint64(ag)>>(uint(p)%64))&o | int64(uint64(ag)>>(uint(n)%64))&l | (int64(uint64(ag)>>(uint(k)%64))&j | int64(uint64(ag)>>(uint(i)%64))))
	ah = *(*int64)(unsafe.Add(a, uint32(J)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = ah<<(uint(i)%64) | ah&j<<(uint(k)%64) | (ah&l<<(uint(n)%64) | ah&o<<(uint(p)%64)) | (int64(uint64(ah)>>(uint(p)%64))&o | int64(uint64(ah)>>(uint(n)%64))&l | (int64(uint64(ah)>>(uint(k)%64))&j | int64(uint64(ah)>>(uint(i)%64))))
	ai = *(*int64)(unsafe.Add(a, uint32(J)+40))
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = ai<<(uint(i)%64) | ai&j<<(uint(k)%64) | (ai&l<<(uint(n)%64) | ai&o<<(uint(p)%64)) | (int64(uint64(ai)>>(uint(p)%64))&o | int64(uint64(ai)>>(uint(n)%64))&l | (int64(uint64(ai)>>(uint(k)%64))&j | int64(uint64(ai)>>(uint(i)%64))))
	aj = *(*int64)(unsafe.Add(a, uint32(J)+48))
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = aj<<(uint(i)%64) | aj&j<<(uint(k)%64) | (aj&l<<(uint(n)%64) | aj&o<<(uint(p)%64)) | (int64(uint64(aj)>>(uint(p)%64))&o | int64(uint64(aj)>>(uint(n)%64))&l | (int64(uint64(aj)>>(uint(k)%64))&j | int64(uint64(aj)>>(uint(i)%64))))
	ak = *(*int64)(unsafe.Add(a, uint32(J)+56))
	*(*int64)(unsafe.Add(a, uint32(F)+56)) = ak<<(uint(i)%64) | ak&j<<(uint(k)%64) | (ak&l<<(uint(n)%64) | ak&o<<(uint(p)%64)) | (int64(uint64(ak)>>(uint(p)%64))&o | int64(uint64(ak)>>(uint(n)%64))&l | (int64(uint64(ak)>>(uint(k)%64))&j | int64(uint64(ak)>>(uint(i)%64))))
	al = *(*int64)(unsafe.Add(a, uint32(J)+64))
	*(*int64)(unsafe.Add(a, uint32(F)+64)) = al<<(uint(i)%64) | al&j<<(uint(k)%64) | (al&l<<(uint(n)%64) | al&o<<(uint(p)%64)) | (int64(uint64(al)>>(uint(p)%64))&o | int64(uint64(al)>>(uint(n)%64))&l | (int64(uint64(al)>>(uint(k)%64))&j | int64(uint64(al)>>(uint(i)%64))))
	am = *(*int64)(unsafe.Add(a, uint32(J)+72))
	*(*int64)(unsafe.Add(a, uint32(F)+72)) = am<<(uint(i)%64) | am&j<<(uint(k)%64) | (am&l<<(uint(n)%64) | am&o<<(uint(p)%64)) | (int64(uint64(am)>>(uint(p)%64))&o | int64(uint64(am)>>(uint(n)%64))&l | (int64(uint64(am)>>(uint(k)%64))&j | int64(uint64(am)>>(uint(i)%64))))
	an = *(*int64)(unsafe.Add(a, uint32(J)+80))
	*(*int64)(unsafe.Add(a, uint32(F)+80)) = an<<(uint(i)%64) | an&j<<(uint(k)%64) | (an&l<<(uint(n)%64) | an&o<<(uint(p)%64)) | (int64(uint64(an)>>(uint(p)%64))&o | int64(uint64(an)>>(uint(n)%64))&l | (int64(uint64(an)>>(uint(k)%64))&j | int64(uint64(an)>>(uint(i)%64))))
	ao = *(*int64)(unsafe.Add(a, uint32(J)+88))
	*(*int64)(unsafe.Add(a, uint32(F)+88)) = ao<<(uint(i)%64) | ao&j<<(uint(k)%64) | (ao&l<<(uint(n)%64) | ao&o<<(uint(p)%64)) | (int64(uint64(ao)>>(uint(p)%64))&o | int64(uint64(ao)>>(uint(n)%64))&l | (int64(uint64(ao)>>(uint(k)%64))&j | int64(uint64(ao)>>(uint(i)%64))))
	ap = *(*int64)(unsafe.Add(a, uint32(J)+96))
	*(*int64)(unsafe.Add(a, uint32(F)+96)) = ap<<(uint(i)%64) | ap&j<<(uint(k)%64) | (ap&l<<(uint(n)%64) | ap&o<<(uint(p)%64)) | (int64(uint64(ap)>>(uint(p)%64))&o | int64(uint64(ap)>>(uint(n)%64))&l | (int64(uint64(ap)>>(uint(k)%64))&j | int64(uint64(ap)>>(uint(i)%64))))
	aq = *(*int64)(unsafe.Add(a, uint32(J)+104))
	*(*int64)(unsafe.Add(a, uint32(F)+104)) = aq<<(uint(i)%64) | aq&j<<(uint(k)%64) | (aq&l<<(uint(n)%64) | aq&o<<(uint(p)%64)) | (int64(uint64(aq)>>(uint(p)%64))&o | int64(uint64(aq)>>(uint(n)%64))&l | (int64(uint64(aq)>>(uint(k)%64))&j | int64(uint64(aq)>>(uint(i)%64))))
	ar = *(*int64)(unsafe.Add(a, uint32(J)+112))
	*(*int64)(unsafe.Add(a, uint32(F)+112)) = ar<<(uint(i)%64) | ar&j<<(uint(k)%64) | (ar&l<<(uint(n)%64) | ar&o<<(uint(p)%64)) | (int64(uint64(ar)>>(uint(p)%64))&o | int64(uint64(ar)>>(uint(n)%64))&l | (int64(uint64(ar)>>(uint(k)%64))&j | int64(uint64(ar)>>(uint(i)%64))))
	as = *(*int64)(unsafe.Add(a, uint32(J)+120))
	*(*int64)(unsafe.Add(a, uint32(F)+120)) = as<<(uint(i)%64) | as&j<<(uint(k)%64) | (as&l<<(uint(n)%64) | as&o<<(uint(p)%64)) | (int64(uint64(as)>>(uint(p)%64))&o | int64(uint64(as)>>(uint(n)%64))&l | (int64(uint64(as)>>(uint(k)%64))&j | int64(uint64(as)>>(uint(i)%64))))
	cR = 0
K:
	bn = F + cR
	fk = *(*int64)(unsafe.Add(a, uint32(bn)))
	fl = *(*int64)(unsafe.Add(a, uint32(bn+72)))
	b3 = *(*int64)(unsafe.Add(a, uint32(bn+112)))
	eN = 8
	b4 = *(*int64)(unsafe.Add(a, uint32(bn+eN)))
	*(*int64)(unsafe.Add(a, uint32(bn+128))) = fk + (fl + (base.I64_rotl(b3, int64(45)) ^ base.I64_rotl(b3, int64(3)) ^ int64(uint64(b3)>>6))) + (base.I64_rotl(b4, int64(63)) ^ base.I64_rotl(b4, int64(56)) ^ int64(uint64(b4)>>7))
	eO = cR + eN
	if eO != 512 {
		cR = eO
		goto K
	}
	cS = 0
	b5 = b1
	b6 = bX
	b7 = b0
	b8 = bZ
	b9 = bY
	ca = bV
	cb = b2
	cc = bW
	bx = cS
	bd = b5
	bs = b6
	be = b7
	dD = b8
	a1 = b9
	dE = ca
	a2 = cb
	bf = cc
L:
	fm = *(*int64)(unsafe.Add(a, uint32(bx+F)))
	fn = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[80])))
	dF = fm + (fn + (dE + (bf ^ (bf^bs)&a1) + (base.I64_rotl(a1, int64(50)) ^ base.I64_rotl(a1, int64(46)) ^ base.I64_rotl(a1, int64(23)))))
	dG = dF + (base.I64_rotl(a2, int64(36)) ^ base.I64_rotl(a2, int64(30)) ^ base.I64_rotl(a2, int64(25)) + (a2&(bd^be) ^ bd&be))
	dH = dF + dD
	eP = bx + 8
	if eP != 640 {
		cS = eP
		b5 = a2
		b6 = a1
		b7 = bd
		b8 = be
		b9 = dH
		ca = bf
		cb = dG
		cc = bs
		bx = cS
		bd = b5
		bs = b6
		be = b7
		dD = b8
		a1 = b9
		dE = ca
		a2 = cb
		bf = cc
		goto L
	}
	dI = bV + bf
	dJ = bW + bs
	dK = a1 + bX
	dL = dH + bY
	dM = be + bZ
	dN = bd + b0
	dO = a2 + b1
	dP = b2 + dG
	eQ = eM - 16
	if eQ != 0 {
		J = J + 128
		bV = dI
		bW = dJ
		bX = dK
		bY = dL
		bZ = dM
		b0 = dN
		b1 = dO
		b2 = dP
		eM = eQ
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = dI
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = dJ
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = dK
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = dL
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = dM
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = dN
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = dO
	*(*int64)(unsafe.Add(a, uint32(l2))) = dP
	m.G0 = F + 640
	cT = 128
	eR = cQ + cT
	cU = eK - cT
	if uint32(cT) < uint32(cU) {
		cQ = eR
		eK = cU
		goto G
	}
	cZ = eR
	bp = cU
	goto a
F:
	cZ = a8
	bp = 128
	goto a
H:
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = fb + 1
	goto I
B:
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = fo + 1
	goto C
D:
	K = a8
	cd = dS
	ce = dT
	cf = dU
	cg = dV
	ch = dW
	ci = dX
	cj = dY
	ck = dZ
	eT = eS
M:
	at = *(*int64)(unsafe.Add(a, uint32(K)))
	q = 56
	r = 65280
	s = 40
	t = 16711680
	u = 24
	v = 4278190080
	w = 8
	*(*int64)(unsafe.Add(a, uint32(G))) = at<<(uint(q)%64) | at&r<<(uint(s)%64) | (at&t<<(uint(u)%64) | at&v<<(uint(w)%64)) | (int64(uint64(at)>>(uint(w)%64))&v | int64(uint64(at)>>(uint(u)%64))&t | (int64(uint64(at)>>(uint(s)%64))&r | int64(uint64(at)>>(uint(q)%64))))
	au = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = au<<(uint(q)%64) | au&r<<(uint(s)%64) | (au&t<<(uint(u)%64) | au&v<<(uint(w)%64)) | (int64(uint64(au)>>(uint(w)%64))&v | int64(uint64(au)>>(uint(u)%64))&t | (int64(uint64(au)>>(uint(s)%64))&r | int64(uint64(au)>>(uint(q)%64))))
	av = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = av<<(uint(q)%64) | av&r<<(uint(s)%64) | (av&t<<(uint(u)%64) | av&v<<(uint(w)%64)) | (int64(uint64(av)>>(uint(w)%64))&v | int64(uint64(av)>>(uint(u)%64))&t | (int64(uint64(av)>>(uint(s)%64))&r | int64(uint64(av)>>(uint(q)%64))))
	aw = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = aw<<(uint(q)%64) | aw&r<<(uint(s)%64) | (aw&t<<(uint(u)%64) | aw&v<<(uint(w)%64)) | (int64(uint64(aw)>>(uint(w)%64))&v | int64(uint64(aw)>>(uint(u)%64))&t | (int64(uint64(aw)>>(uint(s)%64))&r | int64(uint64(aw)>>(uint(q)%64))))
	ax = *(*int64)(unsafe.Add(a, uint32(K)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = ax<<(uint(q)%64) | ax&r<<(uint(s)%64) | (ax&t<<(uint(u)%64) | ax&v<<(uint(w)%64)) | (int64(uint64(ax)>>(uint(w)%64))&v | int64(uint64(ax)>>(uint(u)%64))&t | (int64(uint64(ax)>>(uint(s)%64))&r | int64(uint64(ax)>>(uint(q)%64))))
	ay = *(*int64)(unsafe.Add(a, uint32(K)+40))
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = ay<<(uint(q)%64) | ay&r<<(uint(s)%64) | (ay&t<<(uint(u)%64) | ay&v<<(uint(w)%64)) | (int64(uint64(ay)>>(uint(w)%64))&v | int64(uint64(ay)>>(uint(u)%64))&t | (int64(uint64(ay)>>(uint(s)%64))&r | int64(uint64(ay)>>(uint(q)%64))))
	az = *(*int64)(unsafe.Add(a, uint32(K)+48))
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = az<<(uint(q)%64) | az&r<<(uint(s)%64) | (az&t<<(uint(u)%64) | az&v<<(uint(w)%64)) | (int64(uint64(az)>>(uint(w)%64))&v | int64(uint64(az)>>(uint(u)%64))&t | (int64(uint64(az)>>(uint(s)%64))&r | int64(uint64(az)>>(uint(q)%64))))
	aA = *(*int64)(unsafe.Add(a, uint32(K)+56))
	*(*int64)(unsafe.Add(a, uint32(G)+56)) = aA<<(uint(q)%64) | aA&r<<(uint(s)%64) | (aA&t<<(uint(u)%64) | aA&v<<(uint(w)%64)) | (int64(uint64(aA)>>(uint(w)%64))&v | int64(uint64(aA)>>(uint(u)%64))&t | (int64(uint64(aA)>>(uint(s)%64))&r | int64(uint64(aA)>>(uint(q)%64))))
	aB = *(*int64)(unsafe.Add(a, uint32(K)+64))
	*(*int64)(unsafe.Add(a, uint32(G)+64)) = aB<<(uint(q)%64) | aB&r<<(uint(s)%64) | (aB&t<<(uint(u)%64) | aB&v<<(uint(w)%64)) | (int64(uint64(aB)>>(uint(w)%64))&v | int64(uint64(aB)>>(uint(u)%64))&t | (int64(uint64(aB)>>(uint(s)%64))&r | int64(uint64(aB)>>(uint(q)%64))))
	aC = *(*int64)(unsafe.Add(a, uint32(K)+72))
	*(*int64)(unsafe.Add(a, uint32(G)+72)) = aC<<(uint(q)%64) | aC&r<<(uint(s)%64) | (aC&t<<(uint(u)%64) | aC&v<<(uint(w)%64)) | (int64(uint64(aC)>>(uint(w)%64))&v | int64(uint64(aC)>>(uint(u)%64))&t | (int64(uint64(aC)>>(uint(s)%64))&r | int64(uint64(aC)>>(uint(q)%64))))
	aD = *(*int64)(unsafe.Add(a, uint32(K)+80))
	*(*int64)(unsafe.Add(a, uint32(G)+80)) = aD<<(uint(q)%64) | aD&r<<(uint(s)%64) | (aD&t<<(uint(u)%64) | aD&v<<(uint(w)%64)) | (int64(uint64(aD)>>(uint(w)%64))&v | int64(uint64(aD)>>(uint(u)%64))&t | (int64(uint64(aD)>>(uint(s)%64))&r | int64(uint64(aD)>>(uint(q)%64))))
	aE = *(*int64)(unsafe.Add(a, uint32(K)+88))
	*(*int64)(unsafe.Add(a, uint32(G)+88)) = aE<<(uint(q)%64) | aE&r<<(uint(s)%64) | (aE&t<<(uint(u)%64) | aE&v<<(uint(w)%64)) | (int64(uint64(aE)>>(uint(w)%64))&v | int64(uint64(aE)>>(uint(u)%64))&t | (int64(uint64(aE)>>(uint(s)%64))&r | int64(uint64(aE)>>(uint(q)%64))))
	aF = *(*int64)(unsafe.Add(a, uint32(K)+96))
	*(*int64)(unsafe.Add(a, uint32(G)+96)) = aF<<(uint(q)%64) | aF&r<<(uint(s)%64) | (aF&t<<(uint(u)%64) | aF&v<<(uint(w)%64)) | (int64(uint64(aF)>>(uint(w)%64))&v | int64(uint64(aF)>>(uint(u)%64))&t | (int64(uint64(aF)>>(uint(s)%64))&r | int64(uint64(aF)>>(uint(q)%64))))
	aG = *(*int64)(unsafe.Add(a, uint32(K)+104))
	*(*int64)(unsafe.Add(a, uint32(G)+104)) = aG<<(uint(q)%64) | aG&r<<(uint(s)%64) | (aG&t<<(uint(u)%64) | aG&v<<(uint(w)%64)) | (int64(uint64(aG)>>(uint(w)%64))&v | int64(uint64(aG)>>(uint(u)%64))&t | (int64(uint64(aG)>>(uint(s)%64))&r | int64(uint64(aG)>>(uint(q)%64))))
	aH = *(*int64)(unsafe.Add(a, uint32(K)+112))
	*(*int64)(unsafe.Add(a, uint32(G)+112)) = aH<<(uint(q)%64) | aH&r<<(uint(s)%64) | (aH&t<<(uint(u)%64) | aH&v<<(uint(w)%64)) | (int64(uint64(aH)>>(uint(w)%64))&v | int64(uint64(aH)>>(uint(u)%64))&t | (int64(uint64(aH)>>(uint(s)%64))&r | int64(uint64(aH)>>(uint(q)%64))))
	aI = *(*int64)(unsafe.Add(a, uint32(K)+120))
	*(*int64)(unsafe.Add(a, uint32(G)+120)) = aI<<(uint(q)%64) | aI&r<<(uint(s)%64) | (aI&t<<(uint(u)%64) | aI&v<<(uint(w)%64)) | (int64(uint64(aI)>>(uint(w)%64))&v | int64(uint64(aI)>>(uint(u)%64))&t | (int64(uint64(aI)>>(uint(s)%64))&r | int64(uint64(aI)>>(uint(q)%64))))
	cW = 0
N:
	bo = G + cW
	fp = *(*int64)(unsafe.Add(a, uint32(bo)))
	fq = *(*int64)(unsafe.Add(a, uint32(bo+72)))
	cl = *(*int64)(unsafe.Add(a, uint32(bo+112)))
	eU = 8
	cm = *(*int64)(unsafe.Add(a, uint32(bo+eU)))
	*(*int64)(unsafe.Add(a, uint32(bo+128))) = fp + (fq + (base.I64_rotl(cl, int64(45)) ^ base.I64_rotl(cl, int64(3)) ^ int64(uint64(cl)>>6))) + (base.I64_rotl(cm, int64(63)) ^ base.I64_rotl(cm, int64(56)) ^ int64(uint64(cm)>>7))
	eV = cW + eU
	if eV != 512 {
		cW = eV
		goto N
	}
	cX = 0
	cn = cj
	co = cf
	cp = ci
	cq = ch
	cr = cg
	cs = cd
	ct = ck
	cu = ce
	by = cX
	bg = cn
	bt = co
	bh = cp
	d0 = cq
	a3 = cr
	d1 = cs
	a4 = ct
	bi = cu
O:
	fr = *(*int64)(unsafe.Add(a, uint32(by+G)))
	fs = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[80])))
	d2 = fr + (fs + (d1 + (bi ^ (bi^bt)&a3) + (base.I64_rotl(a3, int64(50)) ^ base.I64_rotl(a3, int64(46)) ^ base.I64_rotl(a3, int64(23)))))
	d3 = d2 + (base.I64_rotl(a4, int64(36)) ^ base.I64_rotl(a4, int64(30)) ^ base.I64_rotl(a4, int64(25)) + (a4&(bg^bh) ^ bg&bh))
	d4 = d2 + d0
	eW = by + 8
	if eW != 640 {
		cX = eW
		cn = a4
		co = a3
		cp = bg
		cq = bh
		cr = d4
		cs = bi
		ct = d3
		cu = bt
		by = cX
		bg = cn
		bt = co
		bh = cp
		d0 = cq
		a3 = cr
		d1 = cs
		a4 = ct
		bi = cu
		goto O
	}
	d5 = cd + bi
	d6 = ce + bt
	d7 = a3 + cf
	d8 = d4 + cg
	d9 = bh + ch
	ea = bg + ci
	eb = a4 + cj
	ec = ck + d3
	eX = eT - 16
	if eX != 0 {
		K = K + 128
		cd = d5
		ce = d6
		cf = d7
		cg = d8
		ch = d9
		ci = ea
		cj = eb
		ck = ec
		eT = eX
		goto M
	}
	ed = d5
	ee = d6
	ef = d7
	eg = d8
	eh = d9
	ei = ea
	ej = eb
	ek = ec
	goto E
i:
	base.MemoryCopy(m, eZ+c0, cZ, bp)
	goto j
k:
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = ft + 1
	goto l
}
func Fn8077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var n, b, d, o, p, q, r, g, s, t, u, h, v, w, x, e int32
	var i, j, y, z, k, l, A, f, B, C, D, E, F, G, H, I int32
	var J, c, K, L, N, O, P, Q, R int32
	var S int64
	_, _ = v, D
	n = m.G0
	b = n - 32
	m.G0 = b
	if l5 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if t&16 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = u
g:
	v = Fn9569(m, l1, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = x
h:
	i = *(*int32)(unsafe.Add(a, uint32(e-8)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l3 != 0 {
		goto i
	}
	k = j
j:
	if l6 != 0 {
		goto k
	}
	l = 0
l:
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2+16, y, k, l, l4^1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if I == 0 {
		goto c
	}
	if l6 == 0 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l6)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if K != 0 {
		goto o
	}
	Fn11797(m, c+8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = S
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
d:
	P = *(*int32)(unsafe.Add(a, _consts[45]))
	if P == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.T0[Q].(func(*base.Module, int32))(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if o == 0 {
		e = d
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11869(m, 0, 9033064, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return
f:
	h = g
	goto g
i:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	k = z
	goto j
k:
	l = b + 16
	goto l
m:
	if l4 != 0 {
		goto p
	}
	F = Fn8078(m, l6, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	Fn11796(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
p:
	Fn11796(m, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23159960
	D = Fn8078(m, l6, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(e-4))) = f
	goto b
n:
	Fn11796(m, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
o:
	Fn9631(m, c, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, u, b, j, k, l, v, c, n, e, f, w, x, o, y, z int32
	var A, B, C, p, g, D, i, d, E, F, q, r, s, G, t, H int32
	var I, J, K, L, N int32
	var O int64
	h = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	if j != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23159960
	d = h
f:
	E = *(*int32)(unsafe.Add(a, _consts[82]))
	if E != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if d != 0 {
		goto h
	}
	q = 9355702
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if d != 0 {
		goto j
	}
	r = 9355702
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if d != 0 {
		goto l
	}
	s = 9355702
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	G = *(*int32)(unsafe.Add(a, _consts[83]))
	t = Fn10001(m, G, 0, 8558530, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)+16))
	Fn9645(m, I, t, 8515591, 6, b+24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l0 != 0 {
		goto n
	}
	Fn11796(m, b+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
o:
	l = Fn11256(m, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	c = *(*int32)(unsafe.Add(a, _consts[81]))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		i = h
		goto c
	}
	e = h
	f = 0
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = w + x*f
	y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = Fn8188(m, l, y, z, b+44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e != 0 {
		goto q
	}
	p = C
r:
	if A != 0 {
		goto s
	}
	g = e
t:
	D = *(*int32)(unsafe.Add(a, _consts[82]))
	if D != 0 {
		i = g
		goto c
	}
	if f != n-1 {
		e = g
		f = f + 1
		goto p
	}
	i = g
c:
	if c != 0 {
		goto u
	}
v:
	d = i
	goto f
d:
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k != 0 {
		goto o
	}
	goto e
a:
	return
q:
	p = e
	goto r
s:
	g = p
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto v
g:
	Fn9513(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
h:
	q = 9258761
	goto i
j:
	r = d
	goto k
l:
	s = 9258561
	goto m
n:
	Fn11796(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto b
}
func Fn8462(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, y, b, o, z, h, A, p, q, r, B, c, s, C, D, i int32
	var t, E, F, j, u, G, H, k, f, I, d, e, J, v, K, L int32
	var g, N, O, w, x, l int32
	_ = N
	n = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	o = l0 - 28
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z == n {
		goto e
	}
	h = Fn11536(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if q == 0 {
		l = h
		goto c
	}
	r = l0 - 32
	B = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c = B
	s = q * 24
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if C != 0 {
		goto g
	}
h:
	w = 24
	x = s - w
	if x != 0 {
		c = c + w
		s = x
		goto f
	}
	l = h
c:
	m.G0 = b + 32
	return l
e:
	l = n
	goto c
a:
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(c+20)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if t != 0 {
		goto i
	}
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == j {
		goto j
	}
	G = m.T0[u].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = G
	f = j
d:
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	switch I - 4 {
	case 0:
		goto k
	default:
		g = 1
	case 2:
		goto l
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	N = Fn11285(m, h, D, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
i:
	E = m.T0[t].(func(*base.Module, int32, int32) int32)(m, r, b+28)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	f = E
	goto d
j:
	k = 0
	f = j
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	g = 4
	goto b
l:
	if f == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[7]))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
		g = 6
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = Fn9485(m, d&-8+24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	v = e + 16
	if d != 0 {
		goto m
	}
n:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(d+v))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	g = 262
	goto b
m:
	base.MemoryCopy(m, v, f, d)
	goto n
}
func Fn8727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var u, b, l, v, f, w, x, y, z, n, A, B, C, c, D, o int32
	var E, F, g, h, G, p, H, I, J, q, K, L, N, i, e, r int32
	var O, P, Q, R, S, T, s, j, t, k, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, d int32
	_ = X
	u = m.G0
	b = u - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if v == 1 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, l3, l4, l5)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = af
b:
	m.G0 = b + 16
	return d
d:
	f = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if f == 0 {
		i = l2
		e = l3
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+24))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if uint32(x) < uint32(l3) {
		goto e
	}
	c = l3
f:
	if c != 0 {
		goto g
	}
	g = l2
	h = l3
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(G)+20))
	H = *(*int32)(unsafe.Add(a, uint32(p)+16))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		i = g
		e = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(q)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+28))
	m.T0[L].(func(*base.Module, int32))(m, q+20)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = g
	e = h
c:
	if e == 0 {
		goto i
	}
	r = 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+112))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+12, 4, l4, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 1 {
		d = r
		goto b
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	s = S | T<<16
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+25)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if t != k {
		goto j
	}
	V = k + 1
	*(*uint8)(unsafe.Add(a, uint32(j)+25)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(j)+60))
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, s, l4, l5)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, i, e, l4, l5)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		d = ab
		goto b
	}
a:
	return 0
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(z)+20))
	A = *(*int32)(unsafe.Add(a, uint32(n)+24))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(D)+20))
	E = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, o, c, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = l2 + c
	h = l3 - c
	goto h
i:
	d = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11863(m, 2, 8427490, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = r
	goto b
}
func Fn8869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, d, p, q, r, e, s, t, u, v, w, x, f int32
	var g, y, z, A, B, C, D, E, F, h, i, j, G, H, I, J int32
	var K, L, N, O, P, Q, c, R, k, S int32
	var T, U int64
	l = m.G0
	b = l - 576
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.T0[n].(func(*base.Module, int32))(m, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = m.T0[r].(func(*base.Module, int32, int32) int32)(m, p, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 1 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if x == 255 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if j != 0 {
		goto f
	}
g:
	if i != 0 {
		goto h
	}
i:
	if l3 == 0 {
		goto j
	}
k:
	c = e
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if k != 0 {
		goto l
	}
c:
	m.G0 = b + 576
	return c
a:
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+520))
	if t == 2006 {
		c = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32, int32, int32, int32))(m, l1, 2027, 9209277, 8485458)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = d
	goto b
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	g = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if g != 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	m.T0[A].(func(*base.Module, int32))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
n:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = C & -9
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32))(m, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = 1
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[y].(func(*base.Module, int32, int32, int32, int32))(m, l1, g, b+565, b+52)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto n
f:
	G = *(*int32)(unsafe.Add(a, _consts[84]))
	m.T0[G].(func(*base.Module, int32))(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	goto g
h:
	I = *(*int32)(unsafe.Add(a, _consts[85]))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, i, h, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.T0[N].(func(*base.Module, int32))(m, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Q
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = U
	goto k
l:
	m.T0[k].(func(*base.Module, int32))(m, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, c, r, s, t, u, v, g, h, f, w, i, x int32
	var d, y, z, A, e, B, j, C, D, E, F, G, H, k, I, J int32
	var K, l, L, N int32
	var n, O, P, Q int64
	_, _, _ = y, F, J
	o = m.G0
	b = o - 48
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if p != 0 {
		goto b
	}
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(q)
	c = *(*int32)(unsafe.Add(a, _consts[87]))
	if c == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 6 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c+20))))
	if s^1819507059|(t^26479) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn9051(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(v)
b:
	m.G0 = b + 48
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[88]))
	if l != 0 {
		goto g
	}
e:
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(N)
	goto b
d:
	g = *(*int32)(unsafe.Add(a, _consts[89]))
	if 511 <= uint32(g-1) {
		goto h
	}
	h = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	f = Fn12033(m, c+16, 268439553, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == -1 {
		goto c
	}
	i = b + 40
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	n = 1000000000
	y = Fn27713(m, 0, n, d+8)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	P = base.I64_div_u_s(O, n)
	if i != 0 {
		goto j
	}
k:
	m.G0 = d + 16
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	e = Fn121(m, 8875584, 13, Q, z&A&1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9355080
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	j = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + j
	C = Fn11843(m, b+36, 0, 8559375, b+j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = Fn12018(m, f, E, C)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9438(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k&64 != 0 {
		goto f
	}
	if k&128 != 0 {
		goto l
	}
	Fn9438(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	J = Fn12021(m, f)
	a = m.M
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(K)
	goto b
a:
	return
h:
	h = 420
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(i))) = P
	goto k
l:
	Fn27978(m, e)
	a = m.M
	goto f
g:
	m.T0[l].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn8971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var T, b, r, i, d, j, k, l, x, y, z, e, n, A, B, C int32
	var U, D, V, E, s, t, F, W, G, H, X, o, Y, I, Z, p int32
	var aa, ab, ac, u, ad, J, ae, af, c, f, q, v, K, L, ag, N int32
	var O, w, g, h, ah, P, ai int32
	var Q, R, aj, ak, S int64
	_ = ae
	T = m.G0
	b = T - 1088
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 12289
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	r = -1
	i = b - -64
	d = 1
	if l4 == 0 {
		j = r
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	if 2147482 < uint64(Q) {
		j = -1
		goto c
	}
	R = 1000
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ak = base.I64_div_s(aj, R)
	j = base.I32_wrap_i64(Q*R + ak)
c:
	k = i
	l = 1
g:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 <= x {
		goto h
	}
	if uint32(l) < uint32(d) {
		goto d
	}
i:
	X = Fn12024(m, i, d, j)
	a = m.M
	o = X
e:
	Y = int32(*(*int16)(unsafe.Add(a, uint32(b)+70)))
	if 0 < o {
		goto j
	}
	I = o
k:
	switch I + 1 {
	case 0:
		goto l
	case 1:
		c = 73
		f = r
		goto a
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 48
	p = Fn12008(m, l0, b+16, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if p != -1 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, _consts[32]))
	c = af
	f = -1
a:
	if l6 != 0 {
		goto n
	}
o:
	if l5 != 0 {
		goto p
	}
q:
	m.G0 = b + 1088
	return f
d:
	k = k + 8
	l = l + 1
	goto g
f:
	if y == z {
		goto i
	}
	e = Fn27977(m, 8)
	a = m.M
	if e != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 48
	o = -1
	goto e
h:
	y = Fn12031(m, x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(d) <= uint32(l) {
		goto f
	}
	if y != z {
		goto f
	}
	goto d
r:
	n = 0
	A = d
s:
	B = n + e
	S = *(*int64)(unsafe.Add(a, uint32(i+n)))
	*(*int64)(unsafe.Add(a, uint32(B))) = S
	C = base.I32_wrap_i64(S)
	if 0 <= C {
		goto t
	}
u:
	D = A - 1
	if D != 0 {
		n = n + 8
		A = D
		goto s
	}
	V = Fn12024(m, e, d, j)
	a = m.M
	E = 6
	s = e + E
	t = i + E
	F = 1
v:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(W)
	G = 8
	H = F - 1
	if H != 0 {
		s = s + G
		t = t + G
		F = H
		goto v
	}
	Fn27978(m, e)
	a = m.M
	o = V
	goto e
t:
	U = Fn12031(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	goto u
l:
	Z = *(*int32)(unsafe.Add(a, _consts[32]))
	c = Z
	f = r
	goto a
j:
	I = Y
	goto k
b:
	return 0
m:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8970(m, b+16, ab, l1, l2, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	u = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if ad&1 == u {
		c = u
		f = p
		goto a
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	ae = Fn12014(m, p, 6, J, b - -64, 4)
	a = m.M
	c = u
	f = p
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l6))) = c
	goto o
p:
	q = b - -64
	v = Fn27759(m, c)
	a = m.M
	K = Fn27955(m, v)
	a = m.M
	if 1024 <= uint32(K) {
		goto w
	}
	N = K + 1
	if N != 0 {
		goto x
	}
y:
	O = 0
z:
	if O != 0 {
		goto A
	}
	w = q
B:
	g = Fn27955(m, w)
	a = m.M
	h = Fn9485(m, g&-8+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	P = h + 16
	if g != 0 {
		goto C
	}
D:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(P+g))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	goto q
w:
	L = 1023
	base.MemoryCopy(m, q, v, L)
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(q+L))) = uint8(ag)
	O = 68
	goto z
x:
	base.MemoryCopy(m, q, v, N)
	goto y
A:
	w = 8589576
	goto B
C:
	base.MemoryCopy(m, P, w, g)
	goto D
}
func Fn8987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, u, v, w, c, g, x, y, d, z, h, i, j, A, B int32
	var k, l, n, C, D, e, o, E, F, f, G, p, q, r, s int32
	var H, I, J int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if t&32 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l & n
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = C&n | l&1
	return k
b:
	return s
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&1 == 0 {
		f = e
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == 0 {
		f = e
		goto c
	}
	Fn9438(m, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = F
c:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	J = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = J
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = q & r
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = q&1 | f&r
	s = p
	goto b
e:
	u = Fn8988(m, b, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	switch u - 1 {
	case 0:
	case 1:
		s = 1
		goto b
	default:
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c&1 == 0 {
		d = c
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == 0 {
		d = c
		goto d
	}
	Fn9438(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = y
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	H = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = H
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i & j
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i&1 | d&j
	return h
a:
	return 0
i:
	return 0
f:
	return 0
h:
	return 0
}
func Fn9244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, T, t, x, f, h, c, u, g, k, y, U, V, z, l, W int32
	var n, o, p, i, A, X, Y, d, B, e, C, D, Z, E, F, aa int32
	var ab, G, H, b, I, v, w, J, ac, ad, K, L, N, ae, af, O int32
	var P, Q, ag, ah, ai, aj, R, ak, j, q, r, al, S int32
	_ = ab
	s = 0
	if l1 == s {
		goto g
	}
	if l2 == 0 {
		return 0
	}
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	t = l2
	x = T
	f = s
	h = l1
	c = l1
	u = s
h:
	g = t - 1
	k = x
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if k != y {
		goto j
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if ae&8 != 0 {
		j = f
		q = h
		r = c
		goto a
	}
	if l1 == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(g) < uint32(O) {
		goto l
	}
	P = O
m:
	Q = P
n:
	ag = Fn9233(m, l0, Q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if ag != -1 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if ai&2 == 0 {
		goto d
	}
	if l1 != 0 {
		S = 0
		goto e
	}
	Fn9438(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	return 0
e:
	return S
o:
	if j == 0 {
		goto p
	}
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(al)
	if l3 != 0 {
		goto q
	}
r:
	S = r
	goto e
a:
	goto o
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	l = V - z
	W = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	n = W + z
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if o&4 != 0 {
		goto s
	}
	if o&8 != 0 {
		goto t
	}
	Y = Fn27941(m, n, 10, l)
	a = m.M
	d = Y
b:
	B = k + U
	if d != 0 {
		goto u
	}
	e = y - k
v:
	C = 0
	D = base.B2i32(d != C)
	if l1 == C {
		goto w
	}
	ab = base.B2i32(uint32(e) < uint32(g))
	if uint32(e) < uint32(g) {
		goto x
	}
	G = g
y:
	if uint32(e) < uint32(g) {
		goto z
	}
	H = 1
A:
	b = G
	I = H
	v = h
	w = c
	J = u
B:
	if b != 0 {
		goto C
	}
D:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ac + b
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	K = ad + b
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = K
	L = b + f
	N = b + v
	if I == 0 {
		t = t - b
		x = K
		f = L
		h = N
		c = w
		u = J
		goto h
	}
	j = L
	q = N
	r = w
	goto a
s:
	p = Fn27941(m, n, 13, l)
	a = m.M
	i = Fn27941(m, n, 10, l)
	a = m.M
	if p == 0 {
		goto f
	}
	if i == p+1 {
		goto f
	}
	if uint32(i) < uint32(p) {
		goto E
	}
	A = 0
F:
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = o&-13 | 8
		d = p
		goto b
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = o & -5
	d = i
	goto b
f:
	if i != 0 {
		goto G
	}
	d = 0
	goto b
E:
	A = i
	goto F
t:
	X = Fn27941(m, n, 13, l)
	a = m.M
	d = X
	goto b
u:
	e = d - B + 1
	goto v
w:
	Z = *(*int32)(unsafe.Add(a, _consts[82]))
	if Z != 0 {
		j = f
		q = h
		r = c
		goto a
	}
	E = e + u + 1
	F = Fn9486(m, c, E)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		b = e
		I = D
		v = F + f
		w = F
		J = E
		goto B
	}
c:
	return 0
x:
	G = e
	goto y
z:
	H = D
	goto A
C:
	base.MemoryCopy(m, v, B, b)
	goto D
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if R != ak {
		k = R
		goto i
	}
	j = f
	q = h
	r = c
	goto a
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Q = af
	goto n
l:
	P = g
	goto m
p:
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	goto r
}
func Fn9301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, c, h, n, o, e, f, p, i, q, b, r, s, t, u, v int32
	var w, x, y, z, j, A, B, C, D, E, F, k, g, G, l int32
	d = m.G0
	c = d + -64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9297(m, h, l3, d+-48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if o == 0 {
		goto d
	}
	e = Fn27955(m, l1)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	i = f + 16
	if e != 0 {
		goto e
	}
f:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	b = Fn9459(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = int32(*(*uint16)(unsafe.Add(a, _consts[93])))
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = Fn10034(m, v, b, d+-16, 1, d+-32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	Fn11796(m, d+-32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11796(m, d+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if w == -1 {
		goto g
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if k&254 != 2 {
		g = 0
		goto c
	}
	g = base.B2i32(k == 3)
c:
	Fn11796(m, d+-16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = g
h:
	m.G0 = c - -64
	return l
a:
	return 0
d:
	l = 0
	goto h
e:
	base.MemoryCopy(m, i, l1, e)
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 16
	Fn9215(m, l0, l3, 8, 2, 1, 39, 9289075, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	goto c
}
func Fn9432(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, G, b, H, g, p, I, J, q, K, r, L, N, h, i, s int32
	var O, d, t, c, j, P, k, Q, u, R, v, w, x, l, y, S int32
	var e, z, A, B, C, n, T, D, E, o, U, F int32
	f = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = G + l1*56
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H != 0 {
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r != 0 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if A < 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = B + A*56
	n = *(*int32)(unsafe.Add(a, uint32(C)+40))
	if l1 == n {
		goto g
	}
	if n < 0 {
		goto a
	}
	D = n
h:
	E = B + D*56
	o = *(*int32)(unsafe.Add(a, uint32(E)+44))
	if o < 0 {
		goto a
	}
	if l1 != o {
		D = o
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = U
a:
	F = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	return
c:
	g = f
	p = f
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(I+g)))
	Fn9428(m, l0, l1, J)
	a = m.M
	q = p + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(q) < uint32(K) {
		g = g + 4
		p = q
		goto i
	}
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = r
	i = f
j:
	s = *(*int32)(unsafe.Add(a, uint32(L+N<<2+i<<2)))
	if s < 0 {
		e = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = O + s*56
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if t == 0 {
		e = h
		goto b
	}
	c = 0
	j = t
k:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	k = P + c<<2
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if l1 == Q {
		goto l
	}
	x = c
	l = j
m:
	y = x + 1
	if uint32(y) < uint32(l) {
		c = y
		j = l
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = S
b:
	z = i + 1
	if uint32(z) < uint32(e) {
		h = e
		i = z
		goto j
	}
	goto f
l:
	u = (j + (c ^ -1)) << 2
	if u != 0 {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = 1
	w = R - v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	x = c - v
	l = w
	goto m
n:
	base.MemoryCopy(m, k, k+4, u)
	goto o
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = T
	goto a
}
func Fn9620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, e, p, E, g, F, f, q, G, H, I, J, r, b, s, t int32
	var u, i, j, K, L, v, w, N, x, O, P, Q, R, y, c, z int32
	var k, l, S, T, A, B, U, n, V, W, d, X, Y, Z, aa, ab int32
	var ac, C, ad, o, ae, af, ag, h int32
	D = m.G0
	e = D - 16
	m.G0 = e
	if l3 == 0 {
		g = l3
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[94]))
	if p == 0 {
		g = l3
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p)+76)))
	g = base.B2i32(E != 2)
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F == 92 {
		goto e
	}
	x = l1&-8 + 24
	if g != 0 {
		goto f
	}
	Q = Fn9485(m, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = 22
	c = Q
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	z = c + 16
	if l1 != 0 {
		goto h
	}
i:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(z+l1))) = uint8(U)
	n = c
j:
	Fn9831(m, n, 8556175)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[95]))
	d = m.T0[W].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 14
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	Y = *(*int32)(unsafe.Add(a, _consts[96]))
	Z = Fn11283(m, Y, d, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ab&64 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ac - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto d
	}
	Fn9438(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	if Z == 0 {
		goto k
	}
	o = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ae != 2 {
		h = o
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if af&1 == 0 {
		h = o
		goto b
	}
	Fn11607(m, l2, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = o
b:
	m.G0 = e + 16
	return h
e:
	f = l1 - 1
	q = f&-8 + 24
	if g != 0 {
		goto l
	}
	I = Fn9485(m, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 22
	b = I
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = b + 16
	u = l0 + s
	if f != 0 {
		goto n
	}
o:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(t+f))) = uint8(N)
	n = b
	goto j
l:
	G = Fn9436(m, q)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		r = 150
		b = G
		goto m
	}
a:
	return 0
n:
	i = u
	j = t
p:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(L)
	v = 1
	w = i + v
	if uint32(w) < uint32(u+f) {
		i = w
		j = j + v
		goto p
	}
	goto o
f:
	O = Fn9436(m, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = 150
	c = O
	goto g
h:
	k = l0
	l = z
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(T)
	A = 1
	B = k + A
	if uint32(B) < uint32(l0+l1) {
		k = B
		l = l + A
		goto q
	}
	goto i
k:
	h = -1
	goto b
}
func Fn9923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, e, Q, f, l, g, R, n, o, c, y, p, z, q, A, r int32
	var B, C, D, s, S, E, t, F, G, h, T, b, d, i, u, H int32
	var I, J, v, U, K, V, W, L, N, X, Y, j, Z, aa, ab, w int32
	var k, x, ac, ad, ae, af, ag, O, ah, ai, aj int32
	var ak int64
	_ = ad
	P = m.G0
	e = P - 16
	m.G0 = e
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if Q != 6 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < l {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l <= 47 {
		goto d
	}
e:
	n = f + 16
	o = e + 12
	c = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = base.B2i32(y == 45)
	z = n + p
	q = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(q == 48)&base.B2i32(2 <= uint32(g)) != 0 {
		b = c
		goto a
	}
	A = g - p
	if 10 < A {
		b = c
		goto a
	}
	if base.B2i32(A == 10)&base.B2i32(51 <= q) != 0 {
		b = c
		goto a
	}
	r = q - 48
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	if y == 45 {
		goto f
	}
	B = 1
g:
	if g != B {
		goto h
	}
	h = r
i:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if T == 45 {
		goto j
	}
	if h < 0 {
		b = c
		goto a
	}
k:
	b = 1
a:
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[98]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = i + 1
	u = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(u) <= uint32(i) {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+124))
	L = W
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if X != 6 {
		w = N
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[95]))
	j = m.T0[Y].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aa&64 == 0 {
		w = j
		goto c
	}
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(ab)
	w = j
c:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	k = 4
	x = L + i<<(uint(k)%32)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = 25635612
	ae = *(*int32)(unsafe.Add(a, _consts[98]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+124))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = af + ag<<(uint(k)%32)
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(O))) = ac
	ah = *(*int32)(unsafe.Add(a, _consts[98]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+124))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ai+aj<<(uint(k)%32))+12)) = 1
b:
	m.G0 = e + 16
	return
d:
	if l != 45 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((R-58)&255) < 246 {
		goto b
	}
	goto e
f:
	B = 2
	goto g
h:
	C = p ^ -1 + g
	D = r
	s = z + 1
o:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	E = (S - 48) & 255
	if 9 < uint32(E) {
		b = c
		goto a
	}
	t = D*10 + E
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	F = 1
	G = C - F
	if G != 0 {
		C = G
		D = t
		s = s + F
		goto o
	}
	h = t
	goto i
j:
	if h-1 < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0 - h
	goto k
l:
	H = u
	I = u << 4
p:
	J = I + 256
	v = H + 16
	if uint32(v) <= uint32(i) {
		H = v
		I = J
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = v
	U = *(*int32)(unsafe.Add(a, uint32(d)+124))
	K = Fn9486(m, U, J)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+124)) = K
		L = K
		goto m
	}
n:
	return
}
func Fn9932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, v, S, w, g, T, U, h, V, W, x, X, y, z, i, j int32
	var A, Y, B, Z, C, k, D, l, d, E, n, F, o, G, p, H int32
	var I, aa, q, r, J, K, ab, s, L, t, ac, N, ad, ae, u, O int32
	var P, e, af, ag, ah, ai, aj, f, Q, ak, R, al, b int32
	c = 0
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch v - 768 {
	case 0, 2:
		goto f
	case 1:
		b = c
		goto a
	default:
	}
	if v != 516 {
		b = c
		goto a
	}
f:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if S != 516 {
		goto g
	}
	w = 12
h:
	g = *(*int32)(unsafe.Add(a, uint32(w+l0)))
	if g == 0 {
		b = c
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if T != 3 {
		b = c
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if U != 516 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if V != 64 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if W != 6 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if X != 6 {
		goto b
	}
	y = x + 16
	z = 8448881
	if y == z {
		goto i
	}
	i = y
	j = z
	A = 6
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[3]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[3]))))
	if B == C {
		goto k
	}
	l = B - C
e:
	if l == 0 {
		b = c
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(g)+16))
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E == 0 {
		goto l
	}
	n = d + 12
	F = E
	o = c
	G = c
m:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if H == 549 {
		goto n
	}
	q = p
	r = G
	J = H
o:
	if J&65535 == 4 {
		goto p
	}
	s = o
q:
	L = F - 1
	if L != 0 {
		n = n + 4
		F = L
		o = s
		G = r
		goto m
	}
	t = s
r:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	N = Fn9674(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae == 0 {
		b = N
		goto a
	}
	u = d + 12
	O = N
	P = 0
s:
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	if e == t {
		f = l1
		goto d
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if af != 549 {
		f = e
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t != ag {
		f = e
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = Fn9667(m, 549, ah, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	f = ai
d:
	Q = Fn9678(m, O, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	R = P + 1
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(R) < uint32(al) {
		u = u + 4
		O = Q
		P = R
		goto s
	}
	b = Q
a:
	return b
g:
	w = 16
	goto h
i:
	l = 0
	goto e
t:
	l = 0
	goto e
k:
	k = 1
	D = A - k
	if D != 0 {
		i = i + k
		j = j + k
		A = D
		goto j
	}
	goto t
l:
	t = c
	goto r
n:
	I = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	q = I
	r = 1
	J = aa
	goto o
p:
	K = 0
	if o != 0 {
		b = K
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	if base.B2i32(ab == 1)&r != 0 {
		b = K
		goto a
	}
	s = q
	goto q
c:
	return 0
}
func Fn9975(m *base.Module, l0 int32) {
	a := m.M
	var c, r, s, e, t, u, v, w, x, f, g, y, z, h, i, j int32
	var A, k, b, l, B, n, C, o, d, D, p, E, q, F, G, H int32
	var I, J, K int32
	_, _ = F, H
	if l0 != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[63]))
	if h == 0 {
		goto f
	}
	i = h
g:
	j = *(*int32)(unsafe.Add(a, _consts[100]))
	if j != 0 {
		goto h
	}
	b = i
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l == 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if B == 1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if C == 149 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = 25636712
b:
	return
j:
	Fn11865(m, 16, 8822116, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if D == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if p == 25638008 {
		goto c
	}
	if p == 25638340 {
		goto c
	}
	Fn11874(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[45]))
	if q == 0 {
		goto b
	}
	F = Fn9976(m, q, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
f:
	o = *(*int32)(unsafe.Add(a, _consts[45]))
	if o == 0 {
		goto j
	}
	d = o
	goto d
e:
	c = *(*int32)(unsafe.Add(a, _consts[45]))
	if c != 0 {
		goto k
	}
	Fn9972(m, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = l0
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	if f != 0 {
		i = f
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, _consts[103]))
	if g == y {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[104]))
	if g != z {
		d = l0
		goto d
	}
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r == 25638008 {
		goto l
	}
	Fn9972(m, l0, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = l0
	return
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = s - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u&-1008 != 0 {
		goto b
	}
	Fn11207(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
m:
	Fn11591(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
h:
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[63]))
	if k == 0 {
		goto b
	}
	b = k
	goto i
c:
	H = Fn9976(m, d, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn11853(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, s, j, k, f, L, t, N, u, l, n, g, O, v, P, w int32
	var Q, R, x, c, o, S, p, T, U, y, z, V, A, B, C, q int32
	var D, W, X, Y, d, r, E, Z, F, aa, ab, ac, h, G, H, ad int32
	var I, ae, J, e, K, af, ag, b int32
	i = l1 & 15
h:
	if i != 4 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, _consts[105]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+260))
	q = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if A == q {
		goto j
	}
	d = A
	r = B
k:
	E = *(*int32)(unsafe.Add(a, uint32(r)+264))
	Z = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if Z == d {
		goto l
	}
	h = d
	G = r
m:
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ad != h {
		goto n
	}
	I = 16
	ae = Fn11669(m, l0+I, h, H+I, h)
	a = m.M
	if ae != 0 {
		goto o
	}
	J = 3
p:
	e = J
d:
	if e != 0 {
		i = e
		goto h
	}
q:
	K = Fn10036(m, l0, 0, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if K != 0 {
		b = K
		goto b
	}
	Fn10046(m, l0, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = 0
b:
	return b
i:
	switch i - 1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
	default:
		goto q
	}
	x = *(*int32)(unsafe.Add(a, _consts[63]))
	if x == 0 {
		goto c
	}
	c = x
t:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if S == 8 {
		goto u
	}
	if o != 0 {
		b = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto v
	}
w:
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if y != 0 {
		c = y
		goto t
	}
c:
	Fn10045(m, l1, 8776752, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
s:
	u = *(*int32)(unsafe.Add(a, _consts[63]))
	if u == 0 {
		goto e
	}
	l = u
x:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != 0 {
		goto y
	}
z:
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if v != 0 {
		l = v
		goto x
	}
e:
	Fn10045(m, l1, 8776400, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
r:
	s = *(*int32)(unsafe.Add(a, _consts[63]))
	if s == 0 {
		goto f
	}
	j = s
A:
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != 0 {
		goto B
	}
C:
	t = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if t != 0 {
		j = t
		goto A
	}
f:
	Fn10045(m, l1, 8776600, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return 0
D:
	if f != 0 {
		b = f
		goto b
	}
	goto f
B:
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L != 1 {
		goto D
	}
	if f != 0 {
		b = f
		goto b
	}
	goto C
a:
	return 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w != 0 {
		b = w
		goto b
	}
	Fn10045(m, l1, 8462735, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	return R
E:
	if g != 0 {
		goto g
	}
	goto e
y:
	g = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O != 1 {
		goto E
	}
	if g != 0 {
		goto g
	}
	goto z
u:
	z = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if z != 0 {
		b = z
		goto b
	}
	goto c
v:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if T != 1 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if U != 0 {
		goto c
	}
	goto w
j:
	D = 16
	W = Fn11669(m, l0+D, q, C+D, q)
	a = m.M
	if W != 0 {
		X = *(*int32)(unsafe.Add(a, _consts[105]))
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		d = Y
		r = X
		goto k
	}
	e = 1
	goto d
l:
	F = 16
	aa = Fn11669(m, l0+F, d, E+F, d)
	a = m.M
	if aa != 0 {
		ab = *(*int32)(unsafe.Add(a, _consts[105]))
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		h = ac
		G = ab
		goto m
	}
	e = 2
	goto d
n:
	e = 0
	goto d
o:
	J = 0
	goto p
}
func Fn10496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, s, b, t, f, g, u, v, w, j, x, c, k, l, y, z int32
	var d, A, B, n, C, h, D, o, E, p, F, G, e, H, I, q int32
	var J, K, r, L int32
	var N, O, P int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = i + s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(v)>>(uint(w<<1+6)%32))&3 != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if g&255 == 10 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b))) = e
a:
	return l1 + 28
c:
	if g&255 == 12 {
		goto e
	}
	c = f
	k = g
f:
	if k&255 == 10 {
		goto g
	}
	d = Fn9460(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	n = d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if D == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	p = E - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	c = j
	k = x
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	n = z
	goto h
b:
	return 0
d:
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	q = I - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q == 0 {
		goto i
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if K == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
	goto a
i:
	Fn9481(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, u, e, g, h, v, w, x, i, y, z, j, A, B, k int32
	var C, D, l, b, n, E, o, F, G, p, q, H, I, J, r, s int32
	var K, t, L, N, f int32
	_, _ = F, I
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + u
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if int32(uint32(c)>>(uint(g)%32))&1 != 0 {
		j = e
		goto b
	}
	switch g {
	case 0:
		goto g
	default:
		b = d
	case 10:
		goto h
	}
a:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto i
	}
	if b != 0 {
		goto j
	}
	F = 25491588
	G = *(*int32)(unsafe.Add(a, _consts[106]))
	p = G - 1
	*(*int32)(unsafe.Add(a, _consts[106])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		goto k
	}
l:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if H == 1 {
		t = q
		goto c
	}
	f = q
d:
	return f
b:
	if c != 512 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = Fn11325(m, 25640828, B)
	a = m.M
	if k == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = D
n:
	if l != 0 {
		goto e
	}
	b = d
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10091(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[45]))
	if x == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z
h:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if int32(uint32(c)>>(uint(v)%32))&1 == 0 {
		b = d
		goto a
	}
	j = h + 8
	goto b
f:
	return 0
o:
	i = 1
	b = int32(uint32(c)>>(uint(i)%32)) & i
	goto a
e:
	b = 1
	goto a
m:
	l = 0
	goto n
c:
	L = Fn10119(m, l0, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	f = L
	goto d
p:
	if b == 0 {
		goto q
	}
	I = 25491588
	J = *(*int32)(unsafe.Add(a, _consts[106]))
	r = J - 1
	*(*int32)(unsafe.Add(a, _consts[106])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r == 0 {
		goto r
	}
s:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if K != 1 {
		f = s
		goto d
	}
	t = s
	goto c
i:
	if n == 34 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto t
	}
	o = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = o
	return l1 + 28
t:
	o = 3
	goto u
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[106])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
q:
	return l1 + 56
r:
	*(*int32)(unsafe.Add(a, _consts[106])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
}
func Fn10846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, ae, af, h, u, e, ag, j, k, g, ah, ai, v, aj, ak, w int32
	var o, x, al, y, z, A, B, f, C, D, l, E, F, G, H, p int32
	var I, J, K, L, q, N, O, P, i, Q, R, S, am, an, n, T int32
	var U, r, s, V, W, X, Y, Z, c, aa, d, ab, ac, t, ao, ap int32
	var ad, aq int32
	var ar, as, at int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + af
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ag) < uint32(e) {
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if an&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u + e*28
a:
	n = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(n) <= uint32(e) {
		goto b
	}
	T = b + e<<4 + 48
	U = n - e
	r = U & 7
	if r != 0 {
		goto e
	}
	Y = T
	Z = U
f:
	if 4294967288 < uint32(e-n) {
		goto b
	}
	c = Y
	aa = Z
g:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c+120))) = d
	*(*int32)(unsafe.Add(a, uint32(c+104))) = d
	*(*int32)(unsafe.Add(a, uint32(c+88))) = d
	*(*int32)(unsafe.Add(a, uint32(c+72))) = d
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int32)(unsafe.Add(a, uint32(c+40))) = d
	*(*int32)(unsafe.Add(a, uint32(c+24))) = d
	ab = 8
	*(*int32)(unsafe.Add(a, uint32(c+ab))) = d
	ac = aa - ab
	if ac != 0 {
		c = c + 128
		aa = ac
		goto g
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if t&1 != 0 {
		goto h
	}
	ad = t
i:
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	return aq | 1
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if ah&1 == 0 {
		goto j
	}
k:
	v = j << 4
	aj = *(*int32)(unsafe.Add(a, uint32(k)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+60))
	w = aj + ak
	if g == w {
		goto l
	}
	z = b + v
	A = (w - g) << 4
	if g+1 == j {
		goto m
	}
	B = j - g
	f = z
	C = 0
	D = B & -2
n:
	l = f + A
	E = 40
	F = f + E
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(l+E))) = G
	H = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	p = 32
	ar = *(*int64)(unsafe.Add(a, uint32(f+p)))
	*(*int64)(unsafe.Add(a, uint32(l+p))) = ar
	I = 24
	J = f + I
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(l+I))) = K
	L = 16
	as = *(*int64)(unsafe.Add(a, uint32(f+L)))
	*(*int64)(unsafe.Add(a, uint32(l+L))) = as
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	q = K | (C | G)
	N = f - p
	O = D - 2
	if O != 0 {
		f = N
		C = q
		D = O
		goto n
	}
	if B&1 == 0 {
		S = q
		goto o
	}
	P = q
	i = N + 32
p:
	Q = A + i
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = R
	at = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = at
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	S = P | R
o:
	if S&65280 == 0 {
		goto c
	}
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am | 524288
c:
	goto a
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + g*28
	goto k
l:
	o = b + v + 41
	x = g - j
r:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if al != 0 {
		goto q
	}
	y = x + 1
	if y != 0 {
		o = o - 16
		x = y
		goto r
	}
	goto c
m:
	P = 0
	i = z + 32
	goto p
e:
	s = T
	V = r
s:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 0
	W = s + 16
	X = V - 1
	if X != 0 {
		s = W
		V = X
		goto s
	}
	Y = W
	Z = n - e - r
	goto f
h:
	ao = *(*int32)(unsafe.Add(a, _consts[108]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+t)))
	ad = ap
	goto i
}
func Fn10978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, f, B, j, C, D, E, k, F, l, n, o, p, G, b, q int32
	var c, H, r, I, g, J, K, L, N, O, h, s, P, Q, d, R int32
	var S, t, u, v, T, i, w, U, e, V, x, y, z, W int32
	var X int64
	A = m.G0
	f = A - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = B & -4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if C != 1 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch D {
	case 0:
		goto h
	case 1:
		goto c
	default:
	}
b:
	o = f + 12
	p = Fn10095(m, o, j, 5, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if p != 0 {
		b = p
		q = o
		goto e
	}
	d = 25636024
a:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R))) = d
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = S
	z = 12
i:
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = z
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return W + 28
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t&65280 == 0 {
		e = b
		goto f
	}
	if t&255 == 10 {
		goto k
	}
	i = b
l:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
	e = i
f:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+x))) = X
	y = x
	z = V
	goto i
e:
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if H&28 == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, _consts[50]))
	if r == 0 {
		goto n
	}
	g = r
o:
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == J {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if K&8 == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	O = Fn11543(m, N, g)
	a = m.M
	h = O
g:
	if h != 0 {
		goto r
	}
	s = 25636024
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch P {
	case 0:
		d = s
		goto a
	default:
	case 8:
		goto j
	}
	Fn10064(m, c, 8405026)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	d = s
	goto a
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = F + j
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if n == 0 {
		goto b
	}
	b = n
	q = l + 8
	goto e
h:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 1
	if uint32(k) < uint32(E&15-k) {
		goto b
	}
	goto c
d:
	return 0
m:
	d = b
	goto a
n:
	I = Fn10026(m)
	a = m.M
	g = I
	goto o
p:
	h = 1
	goto g
q:
	h = 0
	goto g
r:
	d = b
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = u + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if T == 0 {
		e = v
		goto f
	}
	i = v
	goto l
}
func Fn11018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, f, w, b, g, h, i, x, j, y, k, z, A, B, c, C int32
	var d, D, l, E, n, F, G, H, I, o, J, p, K, L, q, r int32
	var N, O, P, s, t, Q, u, R, S, e int32
	_, _ = K, O
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + w
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g == 7 {
		k = b
		goto b
	}
	if g == 10 {
		goto f
	}
	j = b
g:
	Fn11013(m, j, f, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if D == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	n = E - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, _consts[45]))
	if H != 0 {
		goto i
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o != 18 {
		goto j
	}
	if c != 0 {
		goto k
	}
	K = 25491588
	L = *(*int32)(unsafe.Add(a, _consts[106]))
	q = L - 1
	*(*int32)(unsafe.Add(a, _consts[106])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto l
	}
m:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if N == 1 {
		u = r
		goto d
	}
	e = r
e:
	return e
b:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	A = Fn11012(m, z, f, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A
	goto h
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = h + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if x == 7 {
		k = i
		goto b
	}
	j = i
	goto g
a:
	return 0
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	return I
d:
	R = Fn10119(m, l0, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = R
	goto e
n:
	if c == 0 {
		goto o
	}
	O = 25491588
	P = *(*int32)(unsafe.Add(a, _consts[106]))
	s = P - 1
	*(*int32)(unsafe.Add(a, _consts[106])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if s == 0 {
		goto p
	}
q:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if Q != 1 {
		e = t
		goto e
	}
	u = t
	goto d
j:
	if o == 34 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto r
	}
	p = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = p
	return l1 + 28
r:
	p = 3
	goto s
k:
	return l1 + 56
l:
	*(*int32)(unsafe.Add(a, _consts[106])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
o:
	return l1 + 56
p:
	*(*int32)(unsafe.Add(a, _consts[106])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
}
func Fn11274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, p, B, b, g, q, C, D, d, r, E, h, s, F, t int32
	var u, v, e, G, i, w, x, H, I, f, j, k, c, J, l, y int32
	var z, A int32
	n = *(*int32)(unsafe.Add(a, _consts[109]))
	o = *(*int32)(unsafe.Add(a, _consts[60]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if p != 255 {
		goto c
	}
d:
	if n != 0 {
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, _consts[109]))
	t = F*12 + 96
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	v = 25636820
	if u == v {
		goto g
	}
	x = Fn9486(m, u, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = x
	I = *(*int32)(unsafe.Add(a, _consts[109]))
	f = I
	j = x
b:
	*(*int32)(unsafe.Add(a, _consts[109])) = f + 8
	k = 12
	c = j + f*k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	base.MemoryFill(m, c+k, int32(0), int32(84))
	J = *(*int32)(unsafe.Add(a, _consts[60]))
	l = base.I32_div_s(c-J, k)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	y = l + 1
	z = l
h:
	*(*int32)(unsafe.Add(a, _consts[110])) = y
	A = z
i:
	return A
c:
	B = p + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(B)
	goto d
e:
	b = o
	g = 0 - o
	q = n * 12
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == 0 {
		goto k
	}
	h = 12
	s = q - h
	if s != 0 {
		b = b + h
		g = g - h
		q = s
		goto j
	}
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
	D = *(*int32)(unsafe.Add(a, _consts[60]))
	d = base.I32_div_s(0-(D+g), int32(12))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	r = d + 1
	E = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(E) < uint32(r) {
		y = r
		z = d
		goto h
	}
	A = d
	goto i
g:
	e = Fn9485(m, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = e
	i = *(*int32)(unsafe.Add(a, _consts[109]))
	w = i * 12
	if w == 0 {
		f = i
		j = e
		goto b
	}
	base.MemoryCopy(m, e, v, w)
	f = i
	j = e
	goto b
a:
	return 0
}
func Fn11289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, H, q, I, J, f, r, K, s, g, t, c, d, L, h int32
	var N, i, j, k, u, v, w, l, x, n, y, o, z, O, P, Q int32
	var R, S, T, U, V, W, A, p, X, B, C, b, D, Y, E, Z int32
	var e int32
	_, _, _ = I, O, S
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q&12 != 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(f+(r|K)<<2)))
	if s == -1 {
		goto a
	}
	g = s + f
	t = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if t == l1 {
		e = g
		goto b
	}
	c = g
	d = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L != r {
		goto c
	}
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != N {
		goto c
	}
	i = 0
	if h == i {
		n = i
		goto e
	}
	j = d + 16
	k = l1 + 16
	u = h
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if v == w {
		goto l
	}
	n = v - w
e:
	if n == 0 {
		e = c
		goto b
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y == -1 {
		goto a
	}
	o = y + f
	z = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if z != l1 {
		c = o
		d = z
		goto j
	}
	e = o
b:
	return e
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = Fn11766(m, l1+16, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	goto h
d:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if U&64 == 0 {
		goto m
	}
n:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + p
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = X + p
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = A * 24
	b = B + C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = B + (D|Y)<<2
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(E))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	e = b
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Q) < uint32(R) {
		goto d
	}
	S = Fn11287(m, l0, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	goto d
o:
	O = Fn11266(m, l0, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	goto a
i:
	if q&8 == 0 {
		goto o
	}
	I = Fn11265(m, l0, 0)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		goto d
	}
f:
	return 0
l:
	l = 1
	x = u - l
	if x != 0 {
		j = j + l
		k = k + l
		u = x
		goto k
	}
	n = i
	goto e
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W & -17
	goto n
}
func Fn11344(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, l, p, q, n, r, i, c, f, g, s, t, u, v, j int32
	var h, w, x, y, z, A, k, d, B, C, D, E, F, G, H, I int32
	var J, K, e, L, N, O int32
	_, _, _, _, _, _, _, _ = p, u, z, B, D, F, H, J
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = *(*int32)(unsafe.Add(a, _consts[111]))
	if l != 0 {
		goto e
	}
	i = l0
	c = l0 + l1
f:
	if uint32(i) < uint32(c) {
		goto g
	}
h:
	L = *(*int32)(unsafe.Add(a, _consts[111]))
	if L != 0 {
		goto i
	}
d:
	m.G0 = b + 16
	return
e:
	p = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+8, b+4, l0, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		r = *(*int32)(unsafe.Add(a, uint32(b)+4))
		i = n
		c = n + r
		goto f
	}
a:
	return
g:
	f = i
j:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g == 32 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	d = *(*int32)(unsafe.Add(a, _consts[112]))
	switch g - 38 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23:
		goto m
	case 22:
		goto n
	case 24:
		goto o
	default:
	}
	if g == 9 {
		goto p
	}
m:
	H = m.T0[d].(func(*base.Module, int32, int32) int32)(m, b+15, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	e = f + 1
c:
	if uint32(e) < uint32(c) {
		f = e
		goto j
	}
	goto h
k:
	s = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, _consts[112]))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b+14, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = f + 1
	if uint32(c) <= uint32(j) {
		e = j
		goto c
	}
	h = j
q:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if w != 32 {
		e = h
		goto c
	}
	x = 32
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, _consts[112]))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, b+14, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = h + 1
	if uint32(k) < uint32(c) {
		h = k
		goto q
	}
	e = k
	goto c
p:
	J = m.T0[d].(func(*base.Module, int32, int32) int32)(m, 9298438, 4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
l:
	F = m.T0[d].(func(*base.Module, int32, int32) int32)(m, 9155486, 5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
o:
	D = m.T0[d].(func(*base.Module, int32, int32) int32)(m, 9155434, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
n:
	B = m.T0[d].(func(*base.Module, int32, int32) int32)(m, 9155429, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, c, G, d, H, g, k, l, I, e, n, J, K, o, p int32
	var h, L, N, O, q, r, P, i, s, t, Q, f, u, R, j, S int32
	var v, T, U, w, x, y, z, V, W, X, A, B, Y, C, Z, aa int32
	var ab, D, E, ac, ad, ae int32
	F = m.G0
	b = F - 48
	m.G0 = b
	c = Fn11384(m, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn11384(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l4 != 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = 20
	if i == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	f = Q
	u = t << 4
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if R == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if S != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if T != s {
		goto b
	}
	U = Fn27942(m, v+16, 8846063, s)
	a = m.M
	if U == 0 {
		y = j
		goto h
	}
b:
	w = 16
	x = u - w
	if x != 0 {
		f = f + w
		u = x
		goto g
	}
d:
	y = 0
h:
	if y != 0 {
		goto c
	}
	z = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if V == 2 {
		goto i
	}
	A = z
	B = z
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn11860(m, 8192, B, A, 8872828, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	Fn9438(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
k:
	C = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Z == 2 {
		goto l
	}
	D = C
	E = C
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11860(m, 64, E, D, 9034509, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
f:
	if l4 != -1 {
		goto k
	}
	g = 0
	k = *(*int32)(unsafe.Add(a, _consts[113]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l == g {
		h = g
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e = I + 20
	n = l * 24
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e-12))))
	if J != 0 {
		goto o
	}
	o = 24
	p = n - o
	if p != 0 {
		e = e + o
		n = p
		goto n
	}
	h = 0
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if L == 2 {
		goto p
	}
	q = g
	r = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn11860(m, 64, q, r, 8838547, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
o:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	h = K
	goto e
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	q = O
	r = N
	goto q
i:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	A = X
	B = W
	goto j
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	D = ab
	E = aa
	goto m
}
func Fn12196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var s, k, t, D, l, n, a, c, o, g, h, u, E, F, v, w int32
	var G, x, H, y, I, J, z, p, q, A, B, r, i, j, C, d int32
	var e, f int32
	s = 0
	if l3 == s {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l4)))
	if t <= 0 {
		i = l1
		j = l3
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l2)))
	l = l1 + D
	n = l3 + t
	a = l3
	c = s
	o = l1
e:
	g = l1 + c
	h = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	if 0 <= h {
		goto f
	}
	u = h & 255
	if uint32(h) <= 4294967263 {
		goto g
	}
	w = -2
	if 4294967279 < uint32(h) {
		d = a
		e = c
		f = w
		goto a
	}
	if n-a < 3 {
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0+u&47))))
	x = 6
	H = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	y = 63
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0+G<<(uint(x)%32)+H&y)+48)))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0+I<<(uint(x)%32)+J&y)+48)))
	if z == 0 {
		d = a
		e = c
		f = w
		goto a
	}
	if uint32(l) <= uint32(g) {
		goto i
	}
	p = z
	q = 3
c:
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(p)
	A = 1
	B = c + A
	r = a + q
	if uint32(r) < uint32(n) {
		a = r
		c = B
		o = o + A
		goto e
	}
	i = l1 + B
	j = r
b:
	C = i - l1
	d = j
	e = C
	f = C
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	*(*int32)(unsafe.Add(b, uint32(l4))) = d - l3
	return f
d:
	k = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = k
	*(*int32)(unsafe.Add(b, uint32(l4))) = k
	return k
f:
	if uint32(g) < uint32(l) {
		p = h
		q = 1
		goto c
	}
	d = a
	e = c
	f = -3
	goto a
g:
	if n-a < 2 {
		i = g
		j = a
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0+u&31))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0+E<<6+F&63)+48)))
	if v == 0 {
		goto j
	}
	if uint32(l) <= uint32(g) {
		goto k
	}
	p = v
	q = 2
	goto c
j:
	d = a
	e = c
	f = -2
	goto a
k:
	d = a
	e = c
	f = -3
	goto a
h:
	i = o
	j = a
	goto b
i:
	d = a
	e = c
	f = -3
	goto a
}
func Fn12224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, x, y, z, e, A, B, C, f, D, E, F, G, H, c, g int32
	var I, J, h, K, L, N, i, O, P, j, Q, k, l, n, d, o int32
	var R, S, p, T, U, V, q, W, X, r, Y, s, t, b, u, v int32
	var Z int32
	w = base.I32_rotl(l0, int32(15))
	x = l0 ^ 15104
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y == 0 {
		F = x
		G = 0
		H = w
	} else {
		z = x
		e = 0
		A = w
		B = y
		for {
			C = e + 1
			f = (z + B) * 9
			D = base.I32_rotl(f+A, int32(7)) * 5
			E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1+e))))
			if E != 0 {
				z = f
				e = C
				A = D
				B = E
				continue
			}
			break
			break
		}
		F = f
		G = C
		H = D
	}
	if l4 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = G
	} else {
	}
	c = F * 9
	g = base.I32_rotl(H+c, int32(7)) * 5
	if l2 == 0 {
		l = c
		n = g
	} else {
		I = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
		if I == 0 {
			j = c
			Q = 0
			k = g
		} else {
			J = c
			h = 0
			K = g
			L = I
			for {
				N = h + 1
				i = (J + L) * 9
				O = base.I32_rotl(i+K, int32(7)) * 5
				P = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1+h))))
				if P != 0 {
					J = i
					h = N
					K = O
					L = P
					continue
				}
				break
				break
			}
			j = i
			Q = N
			k = O
		}
		if l4 == 0 {
			l = j
			n = k
		} else {
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Q
			l = j
			n = k
		}
	}
	d = l * 9
	o = base.I32_rotl(n+d, int32(7)) * 5
	if l3 == 0 {
		t = d
		b = o
	} else {
		R = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
		if R == 0 {
			r = d
			Y = 0
			s = o
		} else {
			S = d
			p = 0
			T = o
			U = R
			for {
				V = p + 1
				q = (S + U) * 9
				W = base.I32_rotl(q+T, int32(7)) * 5
				X = int32(*(*uint8)(unsafe.Add(a, uint32(l3+1+p))))
				if X != 0 {
					S = q
					p = V
					T = W
					U = X
					continue
				}
				break
				break
			}
			r = q
			Y = V
			s = W
		}
		if l4 == 0 {
			t = r
			b = s
		} else {
			*(*int32)(unsafe.Add(a, uint32(l4)+8)) = Y
			t = r
			b = s
		}
	}
	u = t ^ b + base.I32_rotl(b, int32(14))
	v = u ^ b + base.I32_rotl(u, int32(26))
	Z = v ^ u + base.I32_rotl(v, int32(5))
	return Z ^ v + base.I32_rotl(Z, int32(24))
}
func Fn12283(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, j, t, u, g, v, w, e, b, c, f, x, y, z, d int32
	var k, l, n, o, h, A, p, B, C, D, E, F, G, H, I, i int32
	var q, J int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32((j&223-65)&255) <= 25 {
		goto d
	}
	Fn12329(m, l0, 79, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	u = *(*int32)(unsafe.Add(a, _consts[114]))
	g = m.T0[u].(func(*base.Module, int32) int32)(m, 10)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	if t&8 != 0 {
		goto f
	}
	e = 50000
g:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
	b = 10
	c = g
	f = 1
h:
	Fn12334(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32((d-48)&255) < 10 {
		goto b
	}
	if uint32((d&-33-65)&255) < 26 {
		goto b
	}
	if uint32(d-45) < 2 {
		goto b
	}
	if d != 95 {
		goto i
	}
b:
	k = f + 1
	if k < b {
		goto j
	}
	if 0 < b {
		goto k
	}
	h = 1
l:
	A = *(*int32)(unsafe.Add(a, _consts[115]))
	p = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if p != 0 {
		i = p
		q = h
		goto c
	}
	Fn12324(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return 0
	}
a:
	return 0
e:
	Fn12324(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
f:
	e = 10000000
	goto g
c:
	*(*uint8)(unsafe.Add(a, uint32(i+f))) = uint8(d)
	b = q
	c = i
	f = k
	goto h
m:
	Fn12329(m, l0, 110, 8828015)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[H].(func(*base.Module, int32))(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
i:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(F)
	return c
j:
	i = c
	q = b
	goto c
k:
	if uint32(e) <= uint32(b) {
		goto m
	}
	l = 1
	n = int32(uint32(b+l) >> (uint(l) % 32))
	if e-n < b {
		goto n
	}
	o = n + b
o:
	h = o
	goto l
n:
	o = e
	goto o
}
func Fn12350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, y, d, n, o, p, e, q, i, r, z, A, j, B, s, C int32
	var D, t, u, E, v, k, c, F, w, l, x, a, f, G, H, g int32
	h = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	if l0 == h {
		g = h
		goto c
	}
	if l1 == 0 {
		g = h
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	o = 16
	p = m.G0
	e = p + -64
	m.G0 = e
	q = 115
	i = d + 12
	if i == 0 {
		c = q
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(b, uint32(i))) = r
	if l1 == r {
		c = q
		goto d
	}
	z = *(*int32)(unsafe.Add(b, _consts[117]))
	if z != 0 {
		goto i
	}
	s = Fn12598(m, l1, 0, int32(uint32(n)>>7)&o|int32(uint32(n)>>21)&8^o, p+-56)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if s != 0 {
		k = s
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(e)+8))
	t = D
j:
	u = Fn12347(m, t, l1)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = u
	if u != 0 {
		goto k
	}
	v = 2
l:
	k = v
e:
	c = k
d:
	m.G0 = e - -64
	switch c - 1524 {
	case 0:
		goto m
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto f
	case 19:
		l = 2
		goto g
	default:
	}
	if c == 0 {
		goto n
	}
	if c != 1500 {
		goto f
	}
m:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	if F != 0 {
		goto o
	}
	w = 1
p:
	l = w
g:
	switch c - 1 {
	case 0:
		goto q
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		x = 8782231
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		goto x
	case 17:
		goto y
	case 18:
		goto z
	case 19:
		goto A
	case 20:
		goto B
	case 22:
		goto C
	case 23:
		goto D
	case 24:
		goto E
	case 31:
		goto F
	case 32:
		goto G
	case 33:
		goto H
	case 35, 36:
		goto I
	case 37:
		goto J
	case 38:
		goto K
	case 42:
		goto L
	case 43:
		goto M
	case 45:
		goto N
	case 47:
		goto O
	case 48:
		goto P
	case 49:
		goto Q
	case 50:
		goto R
	case 51:
		goto S
	case 53:
		goto T
	case 54:
		goto U
	case 55:
		goto V
	case 56:
		goto W
	case 58:
		goto X
	case 59:
		goto Y
	case 60:
		goto Z
	case 61:
		goto aa
	case 63:
		goto ab
	case 66:
		goto ac
	case 68:
		goto ad
	case 69:
		goto ae
	case 70:
		goto af
	case 72:
		goto ag
	case 73:
		goto ah
	case 74:
		goto ai
	case 77:
		goto aj
	case 78:
		goto ak
	case 79:
		goto al
	case 80:
		goto am
	case 81:
		goto an
	case 82:
		goto ao
	case 83:
		goto ap
	case 84:
		goto aq
	case 85:
		goto ar
	case 87:
		goto as
	case 88:
		goto at
	case 91:
		goto au
	case 94:
		goto av
	case 95:
		goto aw
	case 109:
		goto ax
	case 113:
		goto ay
	case 114:
		goto h
	case 115:
		goto az
	case 116:
		goto aA
	case 117:
		goto aB
	default:
	}
	switch c - 1500 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 7:
		goto aJ
	case 8:
		goto aK
	case 9:
		goto aL
	case 10:
		goto aM
	case 11:
		goto aN
	case 12:
		goto aO
	case 13:
		goto aP
	case 14:
		goto aQ
	case 15:
		goto h
	case 16:
		goto aR
	case 17:
		goto aS
	case 18:
		goto aT
	case 19:
		goto aU
	case 20:
		goto aV
	case 21:
		goto aW
	case 22:
		goto aX
	case 23:
		goto aY
	case 24:
		goto aZ
	case 25:
		goto a0
	case 26:
		goto a1
	case 27:
		goto a2
	case 28:
		goto a3
	case 29:
		goto a4
	case 30:
		goto a5
	case 31:
		goto a6
	case 32:
		goto a7
	case 33:
		goto a8
	case 34:
		goto a9
	case 35:
		goto ba
	case 36:
		goto bb
	case 37:
		goto bc
	case 38:
		goto bd
	case 39:
		goto be
	case 40:
		goto bf
	case 41:
		goto bg
	case 42:
		goto bh
	case 43:
		goto bi
	case 44:
		goto bj
	case 45:
		goto bk
	case 46:
		goto bl
	case 47:
		goto bm
	case 48:
		goto bn
	case 49:
		goto bo
	case 50:
		goto bp
	case 51:
		goto bq
	case 52:
		goto br
	case 53:
		goto bs
	case 54:
		goto bt
	case 55:
		goto bu
	case 56:
		goto bv
	case 57:
		goto bw
	default:
	}
r:
	x = 8847984
u:
	a = x
a:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = a
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	f = 0
	Fn12326(m, l0, 8, c, l, l1, f, f, f, 9313022, d)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	g = f
c:
	m.G0 = d + 16
	return g
i:
	A = *(*int32)(unsafe.Add(b, _consts[117]))
	j = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = j
	if j != 0 {
		t = j
		goto j
	}
	k = 1524
	goto e
b:
	return 0
k:
	v = 0
	goto l
n:
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	g = H
	goto c
f:
	l = 3
	goto g
o:
	w = 2
	goto p
bw:
	a = 8704451
	goto a
bv:
	a = 8403380
	goto a
bu:
	a = 8796871
	goto a
bt:
	a = 8796945
	goto a
bs:
	a = 8719826
	goto a
br:
	a = 8913087
	goto a
bq:
	a = 8907313
	goto a
bp:
	a = 8484498
	goto a
bo:
	a = 8590991
	goto a
bn:
	a = 8710124
	goto a
bm:
	a = 8436728
	goto a
bl:
	a = 8591069
	goto a
bk:
	a = 8590796
	goto a
bj:
	a = 8589328
	goto a
bi:
	a = 8392755
	goto a
bh:
	a = 8721439
	goto a
bg:
	a = 8437914
	goto a
bf:
	a = 8511675
	goto a
be:
	a = 8722333
	goto a
bd:
	a = 8698073
	goto a
bc:
	a = 8843456
	goto a
bb:
	a = 8816206
	goto a
ba:
	a = 8897885
	goto a
a9:
	a = 8510638
	goto a
a8:
	a = 8659806
	goto a
a7:
	a = 8902004
	goto a
a6:
	a = 8391051
	goto a
a5:
	a = 8396211
	goto a
a4:
	a = 8903988
	goto a
a3:
	a = 8872648
	goto a
a2:
	a = 8874390
	goto a
a1:
	a = 8838796
	goto a
a0:
	a = 8588863
	goto a
aZ:
	a = 8395825
	goto a
aY:
	a = 8872672
	goto a
aX:
	a = 8698000
	goto a
aW:
	a = 8750773
	goto a
aV:
	a = 8736022
	goto a
aU:
	a = 8533634
	goto a
aT:
	a = 8547728
	goto a
aS:
	a = 8396337
	goto a
aR:
	a = 8588482
	goto a
aQ:
	a = 8711800
	goto a
aP:
	a = 8510551
	goto a
aO:
	a = 8843851
	goto a
aN:
	a = 8510759
	goto a
aM:
	a = 8501018
	goto a
aL:
	a = 8590169
	goto a
aK:
	a = 8934476
	goto a
aJ:
	a = 8543642
	goto a
aI:
	a = 8927668
	goto a
aH:
	a = 8394596
	goto a
aG:
	a = 8848283
	goto a
aF:
	a = 8582861
	goto a
aE:
	a = 8838233
	goto a
aD:
	a = 8929579
	goto a
aC:
	a = 8592251
	goto a
x:
	a = 8601802
	goto a
F:
	a = 8762507
	goto a
aA:
	a = 8392786
	goto a
az:
	a = 8551947
	goto a
h:
	a = 8464191
	goto a
ay:
	a = 8934763
	goto a
am:
	a = 8762168
	goto a
ax:
	a = 8750872
	goto a
aw:
	a = 8669475
	goto a
ar:
	a = 8720911
	goto a
aq:
	a = 8935852
	goto a
t:
	a = 8464673
	goto a
s:
	a = 8391071
	goto a
aj:
	a = 9265304
	goto a
ak:
	a = 8826196
	goto a
G:
	a = 9286225
	goto a
H:
	a = 9271275
	goto a
ai:
	a = 9268582
	goto a
ah:
	a = 8880471
	goto a
Z:
	a = 8907543
	goto a
C:
	a = 9268599
	goto a
an:
	a = 8817123
	goto a
W:
	a = 8907029
	goto a
V:
	a = 8917191
	goto a
X:
	a = 8915280
	goto a
av:
	a = 8906663
	goto a
Y:
	a = 8481132
	goto a
aB:
	a = 8481272
	goto a
ao:
	a = 8906954
	goto a
ag:
	a = 9268569
	goto a
B:
	a = 8481211
	goto a
U:
	a = 8907108
	goto a
T:
	a = 8907146
	goto a
ad:
	a = 8906991
	goto a
S:
	a = 8907068
	goto a
R:
	a = 8660290
	goto a
ac:
	a = 8660250
	goto a
Q:
	a = 8660208
	goto a
au:
	a = 8895295
	goto a
ap:
	a = 8917005
	goto a
P:
	a = 8660751
	goto a
O:
	a = 8806536
	goto a
ab:
	a = 8826742
	goto a
N:
	a = 8825374
	goto a
al:
	a = 9235406
	goto a
af:
	a = 8753033
	goto a
ae:
	a = 8753184
	goto a
aa:
	a = 8460261
	goto a
M:
	a = 8907211
	goto a
L:
	a = 8907181
	goto a
J:
	a = 8538880
	goto a
K:
	a = 8907287
	goto a
as:
	a = 8481169
	goto a
I:
	a = 8907258
	goto a
at:
	a = 8626288
	goto a
E:
	a = 9268624
	goto a
D:
	a = 8825789
	goto a
A:
	a = 8745530
	goto a
z:
	a = 8745492
	goto a
y:
	a = 8464618
	goto a
q:
	a = 8590594
	goto a
w:
	a = 8783238
	goto a
v:
	a = 8782266
	goto a
}
func Fn12598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, j, b, z, e, c, k, f, g, A, l, B, C, D int32
	var h, E, F, G, n, H, o, p, q, r, I, s, J, t, K, L int32
	var N, u, O, P, Q, v, w, i int32
	var R int64
	_, _ = D, L
	x = m.G0
	d = x - 16
	m.G0 = d
	Fn12395(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	if l0 == j {
		goto e
	}
	b = Fn12593(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, _consts[118]))
	if 0 < e {
		goto g
	}
h:
	q = 1524
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 0 {
		goto l
	}
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		goto n
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u != 0 {
		goto p
	}
q:
	P = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[P].(func(*base.Module, int32))(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = 0
	w = q
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	i = w
c:
	m.G0 = d + 16
	return i
a:
	return 0
e:
	i = 115
	goto c
f:
	i = 2
	goto c
d:
	v = b
	w = 0
	goto r
g:
	c = e<<4 + 25695280
	k = e + 1
s:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 8836 {
		goto t
	}
	if f == 0 {
		goto b
	}
	E = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = m.T0[G].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		R = *(*int64)(unsafe.Add(a, uint32(c+8)))
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = R
		goto d
	}
b:
	o = 1
	p = k - o
	if uint32(o) < uint32(p) {
		c = c - 16
		k = p
		goto s
	}
	goto h
t:
	g = Fn12599(m, l0, 0, d+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g == 1524 {
		goto b
	}
	if g == 0 {
		goto u
	}
	h = g
v:
	if h != 0 {
		q = h
		goto i
	}
	goto d
u:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = Fn12588(m, b, l, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn12021(m, l)
	a = m.M
	h = B
	goto v
j:
	Fn12135(m, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto k
l:
	Fn12184(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto m
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = m.T0[t].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto o
p:
	Fn12135(m, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto q
}
func Fn12669(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, z, b, r, i, j, k, A, s, t, l, u, v, w, c, d int32
	var n, B, C, D, E, F, G, o, H, f, I, g, p, e, x, q int32
	var J, K, L, y int32
	h = 0
	z = m.G0
	b = z - 2000
	m.G0 = b
	r = 9157808
	if l0 == r {
		goto d
	}
	if l0 == 0 {
		goto g
	}
	i = l0
	j = r
	k = 12
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = A - s
	if t != 0 {
		u = t
		goto i
	}
	if k == 0 {
		goto d
	}
	l = 1
	if s != 0 {
		i = i + l
		j = j + l
		k = k - l
		goto h
	}
d:
	u = 0
i:
	v = u
j:
	if v == 0 {
		goto k
	}
	y = h
l:
	m.G0 = b + 2000
	return y
g:
	v = -1
	goto j
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if w == 0 {
		q = h
		goto e
	}
	c = l0 + 13
	d = h
	n = w
m:
	switch n - 37 {
	case 0:
		goto n
	default:
	case 6:
		goto o
	case 21:
		goto p
	case 22:
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(n)
	g = c + 1
c:
	p = g
	e = d + 1
r:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if x == 0 {
		q = e
		goto e
	}
	if uint32(e) <= 1996 {
		c = p
		d = e
		n = x
		goto m
	}
	q = e
e:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(q+b))) = uint8(J)
	K = Fn12622(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto s
	}
	y = K
	goto l
f:
	p = c + 1
	e = d + 2
	goto r
a:
	I = 37
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(I)
	g = c + 1
	goto c
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch E - 50 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto a
	}
q:
	D = 14906
	*(*uint16)(unsafe.Add(a, uint32(d+b))) = uint16(D)
	goto f
p:
	C = 12079
	*(*uint16)(unsafe.Add(a, uint32(d+b))) = uint16(C)
	goto f
o:
	B = 32
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(B)
	g = c + 1
	goto c
b:
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(f)
	g = c + 3
	goto c
t:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	o = (G - 51) & 255
	if 20 <= uint32(o) {
		goto a
	}
	if int32(base.Ui32(int32(557077))>>(uint(o)%32))&1 == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[119]))))
	f = H
	goto b
u:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch F - 65 {
	case 0:
		f = 58
		goto b
	case 1:
		goto v
	default:
		goto a
	case 5:
	}
	f = 63
	goto b
v:
	f = 59
	goto b
s:
	return 0
}
func Fn12680(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, w, d, x, y, e, n, z, o, A, B, C, f, b, i, D int32
	var j, E, p, F, g, q, G, r, H, k, I, s, J, h, t, K int32
	var u, L, N, O, c int32
	var v int64
	l = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	Fn12676(m, d+8, l1, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	if 4294967296 <= uint64(v) {
		goto c
	}
d:
	m.G0 = d + 16
	return
a:
	return
c:
	Fn12679(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z != 61 {
		c = l
		goto b
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n + o
	A = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A + o
	Fn12679(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+362)))
	if C&8 != 0 {
		goto e
	}
	f = 10000000
f:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch D - 34 {
	case 0:
		goto g
	default:
	case 5:
		goto h
	}
	N = Fn12682(m, l1, 23258072, 0, 1, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto d
e:
	f = 1000000000
	goto f
h:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i + k
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + k
	s = Fn12682(m, l1, 23258064, 0, k, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if K != 39 {
		c = s
		goto b
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = t + u
	L = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = L + u
	c = s
	goto b
g:
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i + j
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + j
	p = Fn12682(m, l1, 23258056, 0, j, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if G != 34 {
		c = p
		goto b
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q + r
	H = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = H + r
	c = p
	goto b
}
func Fn13065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, x, l, d, e, y, b, z, f, A, B, C, D, n, o int32
	var p, E, F, q, r, g, s, G, H, I, J, c, K, h, L, N int32
	var O, P, t, u, v, Q, R, S, w, i int32
	j = 0
	k = -1
	if l1 == j {
		i = k
		goto b
	}
	if l2 == 0 {
		i = k
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = x
	l = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if l != 0 {
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r != 0 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if I != 0 {
		goto g
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = w
	i = w
b:
	return i
c:
	d = l
	e = j
h:
	y = *(*int32)(unsafe.Add(a, _consts[114]))
	b = m.T0[y].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b
k:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		d = q
		e = b
		goto h
	}
	goto d
a:
	return 0
i:
	f = 0
	if l0 != 0 {
		goto l
	}
	n = f
	o = f
	p = f
m:
	Fn12202(m, o, n, p, 16, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return -1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = D
	o = C
	p = B
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = b
	goto k
e:
	g = r
n:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[G].(func(*base.Module, int32))(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if s != 0 {
		g = s
		goto n
	}
	goto f
g:
	J = *(*int32)(unsafe.Add(a, _consts[114]))
	c = m.T0[J].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = c
		*(*int64)(unsafe.Add(a, uint32(c))) = 0
		R = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		S = *(*int32)(unsafe.Add(a, uint32(R)+4))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
		return 0
	}
	h = 0
	if l0 != 0 {
		goto o
	}
	t = h
	u = h
	v = h
p:
	Fn12202(m, u, t, v, 16, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	return -1
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = P
	u = O
	v = N
	goto p
}
func Fn13156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cO, aI, bq, br, av, cP, c, b, F, I, gj, gk, bs, bt, gl, gm int32
	var cQ, aw, gn, cR, cS, bu, gp, bv, cT, gq, gr, cU, cV, aJ, aK, aL int32
	var j, aM, aa, aN, aO, gs, cW, ax, gt, cX, cY, bw, gu, bx, cZ, gv int32
	var ay, J, am, by, c0, c1, aP, gw, c2, c3, bz, c4, bA, x, gx, gy int32
	var bB, bC, gz, gA, o, p, gB, gC, aQ, c5, aR, c6, c7, c8, y, c9 int32
	var da, aS, db, dc, dd, de, ab, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var bD, do, dp, gD, gE, gF, gG, gH, gI, gJ, dq, dr, bE, an, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, bF, dB, dC, gK, gL, gM, gN, gO, gP int32
	var gQ, dD, dE, bG, K, L, bH, bI, gR, gS, gT, gU, bJ, bK, gV, gW int32
	var dF, bL, ac, d, w, h, N, gX, gY, bM, bN, gZ, g0, dG, az, g1 int32
	var dH, dI, bO, g2, bP, dJ, g3, g4, dK, dL, aT, aU, aV, k, aW, ad int32
	var aX, aY, g5, dM, aA, g6, dN, dO, bQ, g7, bR, dP, g8, aB, O, ao int32
	var bS, dQ, dR, aZ, g9, dS, dT, bT, dU, bU, z, ha, hb, bV, bW, hc int32
	var hd, q, r, he, hf, a0, dV, a1, dW, dX, dY, A, dZ, d0, a2, d1 int32
	var d2, d3, d4, ae, d5, d6, d7, d8, d9, ea, eb, ec, ed, bX, ee, ef int32
	var hg, hh, hi, hj, hk, hl, hm, eg, eh, bY, ap, ei, ej, ek, el, em int32
	var en, eo, ep, eq, bZ, er, es, hn, ho, hp, hq, hr, hs, ht, et, eu int32
	var b0, P, Q, b1, b2, hu, hv, hw, hx, b3, b4, hy, hz, ev, b5, af int32
	var e, G, R, hA, hB, b6, b7, hC, hD, ew, aC, hE, ex, ey, b8, hF int32
	var b9, ez, hG, hH, eA, eB, a3, a4, a5, l, a6, ag, a7, a8, hI, eC int32
	var aD, hJ, eD, eE, ca, hK, cb, eF, hL, aE, S, aq, cc, eG, eH, a9 int32
	var hM, eI, eJ, cd, eK, ce, B, hN, hO, cf, cg, hP, hQ, s, t, hR int32
	var hS, ba, eL, bb, eM, eN, eO, C, eP, eQ, bc, eR, eS, eT, eU, ah int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, ch, e4, e5, hT, hU, hV, hW int32
	var hX, hY, hZ, e6, e7, ci, ar, e8, e9, fa, fb, fc, fd, fe, ff, fg int32
	var cj, fh, fi, h0, h1, h2, h3, h4, h5, h6, fj, fk, ck, T, U, cl int32
	var cm, h7, h8, h9, ia, cn, co, ib, ic, fl, cp, ai, f, cq, V, cr int32
	var i, H, W, id, ie, cs, ct, ig, ih, fm, aF, ii, fn, fo, cu, ij int32
	var cv, fp, ik, il, fq, fr, bd, be, bf, n, bg, aj, bh, bi, im, fs int32
	var aG, in, ft, fu, cw, io, cx, fv, ip, aH, X, as, cy, fw, fx, bj int32
	var iq, fy, fz, cz, fA, cA, D, ir, is, cB, cC, it, iu, u, v, iv int32
	var iw, bk, fB, bl, fC, fD, fE, E, fF, fG, bm, fH, fI, fJ, fK, ak int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, cD, fU, fV, ix, iy, iz, iA int32
	var iB, iC, iD, fW, fX, cE, at, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var cF, f7, f8, iE, iF, iG, iH, iI, iJ, iK, f9, ga, cG, Y, Z, cH int32
	var cI, iL, iM, iN, iO, cJ, cK, iP, iQ, gb, cL, al, g, gc, gd, ge int32
	var cM, gf, gg, bn, au, bo, bp, iR, cN, gh, gi int32
	if uint32(l1) < uint32(l2) {
		goto aj
	}
ak:
	return
aj:
	cO = 2
	aI = l1
	bq = l1 - cO
	br = l1<<(uint(cO)%32) + l0 - 4
al:
	av = aI - 1
	cP = 2
	c = *(*int32)(unsafe.Add(a, uint32(l0+av<<(uint(cP)%32))))
	b = *(*int32)(unsafe.Add(a, uint32(l0+aI<<(uint(cP)%32))))
	F = 0
	if c == F {
		goto am
	}
	if b == 0 {
		goto an
	}
	if c == b {
		goto ao
	}
	I = 1
	gj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch gj - I {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2, 3, 6, 7:
		goto ar
	default:
		j = c
		aM = F
		aa = F
		aN = I
	case 17:
		ac = I
		goto e
	}
C:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 18 < uint32(aO) {
		ay = F
		goto q
	}
	if int32(1)<<(uint(aO)%32)&408 == 0 {
		goto as
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cW != 0 {
		goto at
	}
	cY = b
au:
	bw = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	if bw == 0 {
		ay = b
		goto q
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if gu != 1 {
		ay = b
		goto q
	}
	bx = bw
	cZ = 2
av:
	gv = *(*int32)(unsafe.Add(a, uint32(bx)+40))
	if 0 <= gv {
		ay = b
		goto q
	}
	J = bx
	am = cZ
	by = b
P:
	if J == j {
		goto aw
	}
	if aa < 2 {
		goto D
	}
	if am != 3 {
		goto D
	}
	c3 = j
ax:
	bz = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	if bz == 0 {
		goto D
	}
	if bz != J {
		c3 = bz
		goto ax
	}
	d = 1
a:
	if d == -2 {
		goto Q
	}
	if 0 <= d {
		goto Q
	}
	w = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == w {
		goto ay
	}
	if h == 0 {
		goto az
	}
	if b == h {
		goto aA
	}
	N = 1
	gX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch gX - N {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2, 3, 6, 7:
		goto aD
	default:
		k = b
		aW = w
		ad = w
		aX = N
	case 17:
		af = N
		goto f
	}
E:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 18 < uint32(aY) {
		aB = w
		goto r
	}
	if int32(1)<<(uint(aY)%32)&408 == 0 {
		goto aE
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if dM != 0 {
		goto aF
	}
	dO = h
aG:
	bQ = *(*int32)(unsafe.Add(a, uint32(dO)+20))
	if bQ == 0 {
		aB = h
		goto r
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if g7 != 1 {
		aB = h
		goto r
	}
	bR = bQ
	dP = 2
aH:
	g8 = *(*int32)(unsafe.Add(a, uint32(bR)+40))
	if 0 <= g8 {
		aB = h
		goto r
	}
	O = bR
	ao = dP
	bS = h
R:
	if O == k {
		goto aI
	}
	if ad < 2 {
		goto F
	}
	if ao != 3 {
		goto F
	}
	dT = k
aJ:
	bT = *(*int32)(unsafe.Add(a, uint32(dT)+20))
	if bT == 0 {
		goto F
	}
	if bT != O {
		dT = bT
		goto aJ
	}
	e = 1
b:
	if e == -2 {
		au = w
		goto G
	}
	if 0 < e {
		au = w
		goto G
	}
	G = 0
	if b == G {
		goto aK
	}
	if c == 0 {
		goto aL
	}
	if b == c {
		goto aM
	}
	R = 1
	hA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch hA - R {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2, 3, 6, 7:
		goto aP
	default:
		l = b
		a6 = G
		ag = G
		a7 = R
	case 17:
		ai = R
		goto g
	}
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 18 < uint32(a8) {
		aE = G
		goto s
	}
	if int32(1)<<(uint(a8)%32)&408 == 0 {
		goto aQ
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eC != 0 {
		goto aR
	}
	eE = c
aS:
	ca = *(*int32)(unsafe.Add(a, uint32(eE)+20))
	if ca == 0 {
		aE = c
		goto s
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if hK != 1 {
		aE = c
		goto s
	}
	cb = ca
	eF = 2
aT:
	hL = *(*int32)(unsafe.Add(a, uint32(cb)+40))
	if 0 <= hL {
		aE = c
		goto s
	}
	S = cb
	aq = eF
	cc = c
S:
	if S == l {
		goto aU
	}
	if ag < 2 {
		goto I
	}
	if aq != 3 {
		goto I
	}
	eJ = l
aV:
	cd = *(*int32)(unsafe.Add(a, uint32(eJ)+20))
	if cd == 0 {
		goto I
	}
	if cd != S {
		eJ = cd
		goto aV
	}
	f = 1
c:
	if f == -2 {
		goto T
	}
	if 0 <= f {
		goto T
	}
	au = av
G:
	bo = br
	bp = bq
aW:
	iR = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo+4))) = iR
	if bp == -1 {
		cN = au
		goto U
	}
	if uint32(au) <= uint32(bp) {
		bo = bo - 4
		bp = bp - 1
		goto aW
	}
	cN = au
U:
	*(*int32)(unsafe.Add(a, uint32(l0+cN<<2))) = b
Q:
	gh = 1
	gi = aI + gh
	if gi != l2 {
		aI = gi
		bq = bq + gh
		br = br + 4
		goto al
	}
	goto ak
am:
	d = -2
	goto a
an:
	d = -2
	goto a
ao:
	d = 0
	goto a
e:
	d = ac
	goto a
h:
	gB = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if gB == p {
		goto aX
	}
	gC = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if gC == p {
		goto aY
	}
	aQ = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if c5 != 0 {
		goto aZ
	}
	y = aQ
	c9 = o
a0:
	da = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if da != 0 {
		goto a1
	}
	de = p
	ab = aQ
a2:
	if de != c9 {
		goto a3
	}
	if ab <= y {
		bE = p
		an = ab
		goto V
	}
	df = (ab - y) & 7
	if df == 0 {
		goto a4
	}
	dg = ab
	dh = p
	di = df
a5:
	dj = 1
	dk = dg - dj
	dl = *(*int32)(unsafe.Add(a, uint32(dh)+20))
	dm = di - dj
	if dm != 0 {
		dg = dk
		dh = dl
		di = dm
		goto a5
	}
	dn = dk
	bD = dl
a6:
	if 4294967288 < uint32(y-ab) {
		bE = bD
		an = y
		goto V
	}
	do = dn
	dp = bD
a7:
	gD = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+20))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+20))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+20))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(gJ)+20))
	dr = do - 8
	if y < dr {
		do = dr
		dp = dq
		goto a7
	}
	bE = dq
	an = y
V:
	if y <= an {
		bG = o
		goto W
	}
	ds = (y - an) & 7
	if ds == 0 {
		goto a8
	}
	dt = y
	du = o
	dv = ds
a9:
	dw = 1
	dx = dt - dw
	dy = *(*int32)(unsafe.Add(a, uint32(du)+20))
	dz = dv - dw
	if dz != 0 {
		dt = dx
		du = dy
		dv = dz
		goto a9
	}
	dA = dx
	bF = dy
ba:
	if 4294967288 < uint32(an-y) {
		bG = bF
		goto W
	}
	dB = dA
	dC = bF
bb:
	gK = *(*int32)(unsafe.Add(a, uint32(dC)+20))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+20))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+20))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+20))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(gQ)+20))
	dE = dB - 8
	if an < dE {
		dB = dE
		dC = dD
		goto bb
	}
	bG = dD
W:
	K = bG
	L = bE
bc:
	bH = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if bH == bI {
		goto bd
	}
	if bH == 0 {
		goto be
	}
	if bI != 0 {
		K = bI
		L = bH
		goto bc
	}
	d = -2
	goto a
J:
	o = b
	p = c
	goto h
u:
	j = aJ
	aM = c
	aa = aK
	aN = aL
	goto C
X:
	aJ = cU
	aK = cV
	aL = 0
	goto u
aq:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cU = gr
	cV = 1
	goto X
ar:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cQ != 0 {
		goto bf
	}
	cS = c
bg:
	bu = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	if bu == 0 {
		goto bh
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if gp != 1 {
		goto bi
	}
	bv = bu
	cT = 2
bj:
	gq = *(*int32)(unsafe.Add(a, uint32(bv)+40))
	if gq < 0 {
		cU = bv
		cV = cT
		goto X
	}
	aJ = c
	aK = 0
	aL = I
	goto u
ap:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if gk != 1 {
		goto bk
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= bs {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= bt {
		goto J
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if gl != gm {
		goto J
	}
	if bt < bs {
		goto bl
	}
	if bt <= bs {
		goto bm
	}
	d = -1
	goto a
bk:
	j = c
	aM = F
	aa = F
	aN = I
	goto C
bl:
	d = 1
	goto a
bm:
	j = c
	aM = F
	aa = F
	aN = I
	goto C
bf:
	aw = cQ
bn:
	gn = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if gn == 1 {
		bv = aw
		cT = 3
		goto bj
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	if cR != 0 {
		aw = cR
		goto bn
	}
	cS = aw
	goto bg
bh:
	aJ = c
	aK = F
	aL = I
	goto u
bi:
	aJ = c
	aK = F
	aL = I
	goto u
v:
	gx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if gx != 1 {
		o = x
		p = j
		goto h
	}
	gy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if gy != 1 {
		o = x
		p = j
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if 0 <= bB {
		o = x
		p = j
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if 0 <= bC {
		o = x
		p = j
		goto h
	}
	gz = *(*int32)(unsafe.Add(a, uint32(j)+32))
	gA = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if gz != gA {
		o = x
		p = j
		goto h
	}
	if bC < bB {
		goto bo
	}
	if bC <= bB {
		o = x
		p = j
		goto h
	}
	d = -1
	goto a
q:
	if aN != 0 {
		x = b
		goto v
	}
	J = b
	am = 0
	by = ay
	goto P
as:
	if aO == 2 {
		gs = *(*int32)(unsafe.Add(a, uint32(b)+20))
		J = gs
		am = 1
		by = b
		goto P
	}
	if aO != 18 {
		ay = F
		goto q
	}
	d = 1
	goto a
at:
	ax = cW
bp:
	gt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if gt == 1 {
		bx = ax
		cZ = 3
		goto av
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	if cX != 0 {
		ax = cX
		goto bp
	}
	cY = ax
	goto au
aw:
	if am == aa {
		goto bq
	}
	if aa < am {
		goto br
	}
	c2 = -1
bs:
	d = c2
	goto a
bq:
	c0 = by
bt:
	c1 = -1
	aP = *(*int32)(unsafe.Add(a, uint32(c0)+28))
	if aP == 0 {
		ac = c1
		goto e
	}
	if aP == aM {
		goto bu
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if gw != 1 {
		c0 = aP
		goto bt
	}
	ac = c1
	goto e
bu:
	d = 1
	goto a
br:
	c2 = 1
	goto bs
D:
	if aa != 3 {
		x = J
		goto v
	}
	if am < 2 {
		x = J
		goto v
	}
	c4 = J
bv:
	bA = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if bA == 0 {
		x = J
		goto v
	}
	if bA != j {
		c4 = bA
		goto bv
	}
	ac = -1
	goto e
bo:
	d = 1
	goto a
aX:
	d = 1
	goto a
aY:
	d = -1
	goto a
aZ:
	aR = c5
	c6 = aQ
bw:
	if aR == p {
		ac = 1
		goto e
	}
	c7 = c6 + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if c8 != 0 {
		aR = c8
		c6 = c7
		goto bw
	}
	y = c7
	c9 = aR
	goto a0
a1:
	aS = da
	db = aQ
bx:
	if o == aS {
		goto by
	}
	dc = db + 1
	dd = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if dd != 0 {
		aS = dd
		db = dc
		goto bx
	}
	de = aS
	ab = dc
	goto a2
by:
	d = -1
	goto a
a3:
	d = -2
	goto a
a4:
	dn = ab
	bD = p
	goto a6
a8:
	dA = y
	bF = o
	goto ba
bd:
	gR = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if L == gR {
		ac = 1
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if gS == L {
		goto bz
	}
	gT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if gT != 1 {
		goto m
	}
	gU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if gU != 1 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+40))
	if 0 <= bJ {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)+40))
	if 0 <= bK {
		goto m
	}
	gV = *(*int32)(unsafe.Add(a, uint32(L)+32))
	gW = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if gV != gW {
		goto m
	}
	if bK < bJ {
		goto bA
	}
	if bK <= bJ {
		goto m
	}
	d = -1
	goto a
be:
	d = -2
	goto a
bz:
	d = -1
	goto a
m:
	dF = L
bB:
	bL = *(*int32)(unsafe.Add(a, uint32(dF)+24))
	if bL == 0 {
		goto bC
	}
	if K != bL {
		dF = bL
		goto bB
	}
	ac = 1
	goto e
bA:
	d = 1
	goto a
bC:
	d = -1
	goto a
ay:
	e = -2
	goto b
az:
	e = -2
	goto b
aA:
	e = 0
	goto b
f:
	e = af
	goto b
i:
	he = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if he == r {
		goto bD
	}
	hf = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if hf == r {
		goto bE
	}
	a0 = 0
	dV = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if dV != 0 {
		goto bF
	}
	A = a0
	dZ = q
bG:
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if d0 != 0 {
		goto bH
	}
	d4 = r
	ae = a0
bI:
	if d4 != dZ {
		goto bJ
	}
	if ae <= A {
		bY = r
		ap = ae
		goto Y
	}
	d5 = (ae - A) & 7
	if d5 == 0 {
		goto bK
	}
	d6 = ae
	d7 = r
	d8 = d5
bL:
	d9 = 1
	ea = d6 - d9
	eb = *(*int32)(unsafe.Add(a, uint32(d7)+20))
	ec = d8 - d9
	if ec != 0 {
		d6 = ea
		d7 = eb
		d8 = ec
		goto bL
	}
	ed = ea
	bX = eb
bM:
	if 4294967288 < uint32(A-ae) {
		bY = bX
		ap = A
		goto Y
	}
	ee = ed
	ef = bX
bN:
	hg = *(*int32)(unsafe.Add(a, uint32(ef)+20))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+20))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+20))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+20))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+20))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+20))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(hm)+20))
	eh = ee - 8
	if A < eh {
		ee = eh
		ef = eg
		goto bN
	}
	bY = eg
	ap = A
Y:
	if A <= ap {
		b0 = q
		goto Z
	}
	ei = (A - ap) & 7
	if ei == 0 {
		goto bO
	}
	ej = A
	ek = q
	el = ei
bP:
	em = 1
	en = ej - em
	eo = *(*int32)(unsafe.Add(a, uint32(ek)+20))
	ep = el - em
	if ep != 0 {
		ej = en
		ek = eo
		el = ep
		goto bP
	}
	eq = en
	bZ = eo
bQ:
	if 4294967288 < uint32(ap-A) {
		b0 = bZ
		goto Z
	}
	er = eq
	es = bZ
bR:
	hn = *(*int32)(unsafe.Add(a, uint32(es)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+20))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+20))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+20))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+20))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+20))
	et = *(*int32)(unsafe.Add(a, uint32(ht)+20))
	eu = er - 8
	if ap < eu {
		er = eu
		es = et
		goto bR
	}
	b0 = et
Z:
	P = b0
	Q = bY
bS:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if b1 == b2 {
		goto bT
	}
	if b1 == 0 {
		goto bU
	}
	if b2 != 0 {
		P = b2
		Q = b1
		goto bS
	}
	e = -2
	goto b
K:
	q = h
	r = b
	goto i
w:
	k = aT
	aW = b
	ad = aU
	aX = aV
	goto E
aa:
	aT = dK
	aU = dL
	aV = 0
	goto w
aC:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dK = g4
	dL = 1
	goto aa
aD:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dG != 0 {
		goto bV
	}
	dI = b
bW:
	bO = *(*int32)(unsafe.Add(a, uint32(dI)+20))
	if bO == 0 {
		goto bX
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if g2 != 1 {
		goto bY
	}
	bP = bO
	dJ = 2
bZ:
	g3 = *(*int32)(unsafe.Add(a, uint32(bP)+40))
	if g3 < 0 {
		dK = bP
		dL = dJ
		goto aa
	}
	aT = b
	aU = 0
	aV = N
	goto w
aB:
	gY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if gY != 1 {
		goto b0
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= bM {
		goto K
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if 0 <= bN {
		goto K
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if gZ != g0 {
		goto K
	}
	if bN < bM {
		goto b1
	}
	if bN <= bM {
		goto b2
	}
	e = -1
	goto b
b0:
	k = b
	aW = w
	ad = w
	aX = N
	goto E
b1:
	e = 1
	goto b
b2:
	k = b
	aW = w
	ad = w
	aX = N
	goto E
bV:
	az = dG
b3:
	g1 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if g1 == 1 {
		bP = az
		dJ = 3
		goto bZ
	}
	dH = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if dH != 0 {
		az = dH
		goto b3
	}
	dI = az
	goto bW
bX:
	aT = b
	aU = w
	aV = N
	goto w
bY:
	aT = b
	aU = w
	aV = N
	goto w
x:
	ha = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ha != 1 {
		q = z
		r = k
		goto i
	}
	hb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if hb != 1 {
		q = z
		r = k
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if 0 <= bV {
		q = z
		r = k
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if 0 <= bW {
		q = z
		r = k
		goto i
	}
	hc = *(*int32)(unsafe.Add(a, uint32(k)+32))
	hd = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if hc != hd {
		q = z
		r = k
		goto i
	}
	if bW < bV {
		goto b4
	}
	if bW <= bV {
		q = z
		r = k
		goto i
	}
	e = -1
	goto b
r:
	if aX != 0 {
		z = h
		goto x
	}
	O = h
	ao = 0
	bS = aB
	goto R
aE:
	if aY == 2 {
		g5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
		O = g5
		ao = 1
		bS = h
		goto R
	}
	if aY != 18 {
		aB = w
		goto r
	}
	e = 1
	goto b
aF:
	aA = dM
b5:
	g6 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if g6 == 1 {
		bR = aA
		dP = 3
		goto aH
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	if dN != 0 {
		aA = dN
		goto b5
	}
	dO = aA
	goto aG
aI:
	if ao == ad {
		goto b6
	}
	if ad < ao {
		goto b7
	}
	dS = -1
b8:
	e = dS
	goto b
b6:
	dQ = bS
b9:
	dR = -1
	aZ = *(*int32)(unsafe.Add(a, uint32(dQ)+28))
	if aZ == 0 {
		af = dR
		goto f
	}
	if aZ == aW {
		goto ca
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if g9 != 1 {
		dQ = aZ
		goto b9
	}
	af = dR
	goto f
ca:
	e = 1
	goto b
b7:
	dS = 1
	goto b8
F:
	if ad != 3 {
		z = O
		goto x
	}
	if ao < 2 {
		z = O
		goto x
	}
	dU = O
cb:
	bU = *(*int32)(unsafe.Add(a, uint32(dU)+20))
	if bU == 0 {
		z = O
		goto x
	}
	if bU != k {
		dU = bU
		goto cb
	}
	af = -1
	goto f
b4:
	e = 1
	goto b
bD:
	e = 1
	goto b
bE:
	e = -1
	goto b
bF:
	a1 = dV
	dW = a0
cc:
	if a1 == r {
		af = 1
		goto f
	}
	dX = dW + 1
	dY = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if dY != 0 {
		a1 = dY
		dW = dX
		goto cc
	}
	A = dX
	dZ = a1
	goto bG
bH:
	a2 = d0
	d1 = a0
cd:
	if q == a2 {
		goto ce
	}
	d2 = d1 + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if d3 != 0 {
		a2 = d3
		d1 = d2
		goto cd
	}
	d4 = a2
	ae = d2
	goto bI
ce:
	e = -1
	goto b
bJ:
	e = -2
	goto b
bK:
	ed = ae
	bX = r
	goto bM
bO:
	eq = A
	bZ = q
	goto bQ
bT:
	hu = *(*int32)(unsafe.Add(a, uint32(P)+28))
	if Q == hu {
		af = 1
		goto f
	}
	hv = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if hv == Q {
		goto cf
	}
	hw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if hw != 1 {
		goto n
	}
	hx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if hx != 1 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	if 0 <= b3 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(P)+40))
	if 0 <= b4 {
		goto n
	}
	hy = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	hz = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if hy != hz {
		goto n
	}
	if b4 < b3 {
		goto cg
	}
	if b4 <= b3 {
		goto n
	}
	e = -1
	goto b
bU:
	e = -2
	goto b
cf:
	e = -1
	goto b
n:
	ev = Q
ch:
	b5 = *(*int32)(unsafe.Add(a, uint32(ev)+24))
	if b5 == 0 {
		goto ci
	}
	if P != b5 {
		ev = b5
		goto ch
	}
	af = 1
	goto f
cg:
	e = 1
	goto b
ci:
	e = -1
	goto b
T:
	cq = 0
	V = int32(uint32(av) >> 1)
	cr = av
cj:
	i = *(*int32)(unsafe.Add(a, uint32(l0+V<<2)))
	H = 0
	if b == H {
		goto ck
	}
	if i == 0 {
		goto cl
	}
	if b == i {
		goto cm
	}
	W = 1
	id = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch id - W {
	case 0:
		goto cn
	case 1:
		goto co
	case 2, 3, 6, 7:
		goto cp
	default:
		n = b
		bg = H
		aj = H
		bh = W
	case 17:
		al = W
		goto j
	}
L:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 18 < uint32(bi) {
		aH = H
		goto t
	}
	if int32(1)<<(uint(bi)%32)&408 == 0 {
		goto cq
	}
	fs = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if fs != 0 {
		goto cr
	}
	fu = i
cs:
	cw = *(*int32)(unsafe.Add(a, uint32(fu)+20))
	if cw == 0 {
		aH = i
		goto t
	}
	io = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if io != 1 {
		aH = i
		goto t
	}
	cx = cw
	fv = 2
ct:
	ip = *(*int32)(unsafe.Add(a, uint32(cx)+40))
	if 0 <= ip {
		aH = i
		goto t
	}
	X = cx
	as = fv
	cy = i
ab:
	if X == n {
		goto cu
	}
	if aj < 2 {
		goto M
	}
	if as != 3 {
		goto M
	}
	fz = n
cv:
	cz = *(*int32)(unsafe.Add(a, uint32(fz)+20))
	if cz == 0 {
		goto M
	}
	if cz != X {
		fz = cz
		goto cv
	}
	g = 1
d:
	gc = 0
	if base.B2i32(g != -2)&base.B2i32(g <= gc) == gc {
		goto cw
	}
	ge = cr - V
	if uint32(ge) <= 1 {
		goto cx
	}
	cM = V
	gf = cr
	gg = ge
cy:
	cq = cM
	V = int32(uint32(gg)>>1) + cM
	cr = gf
	goto cj
aK:
	f = -2
	goto c
aL:
	f = -2
	goto c
aM:
	f = 0
	goto c
g:
	f = ai
	goto c
k:
	hR = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if hR == t {
		goto cz
	}
	hS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if hS == t {
		goto cA
	}
	ba = 0
	eL = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if eL != 0 {
		goto cB
	}
	C = ba
	eP = s
cC:
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if eQ != 0 {
		goto cD
	}
	eU = t
	ah = ba
cE:
	if eU != eP {
		goto cF
	}
	if ah <= C {
		ci = t
		ar = ah
		goto ac
	}
	eV = (ah - C) & 7
	if eV == 0 {
		goto cG
	}
	eW = ah
	eX = t
	eY = eV
cH:
	eZ = 1
	e0 = eW - eZ
	e1 = *(*int32)(unsafe.Add(a, uint32(eX)+20))
	e2 = eY - eZ
	if e2 != 0 {
		eW = e0
		eX = e1
		eY = e2
		goto cH
	}
	e3 = e0
	ch = e1
cI:
	if 4294967288 < uint32(C-ah) {
		ci = ch
		ar = C
		goto ac
	}
	e4 = e3
	e5 = ch
cJ:
	hT = *(*int32)(unsafe.Add(a, uint32(e5)+20))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+20))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+20))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+20))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+20))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+20))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(hZ)+20))
	e7 = e4 - 8
	if C < e7 {
		e4 = e7
		e5 = e6
		goto cJ
	}
	ci = e6
	ar = C
ac:
	if C <= ar {
		ck = s
		goto ad
	}
	e8 = (C - ar) & 7
	if e8 == 0 {
		goto cK
	}
	e9 = C
	fa = s
	fb = e8
cL:
	fc = 1
	fd = e9 - fc
	fe = *(*int32)(unsafe.Add(a, uint32(fa)+20))
	ff = fb - fc
	if ff != 0 {
		e9 = fd
		fa = fe
		fb = ff
		goto cL
	}
	fg = fd
	cj = fe
cM:
	if 4294967288 < uint32(ar-C) {
		ck = cj
		goto ad
	}
	fh = fg
	fi = cj
cN:
	h0 = *(*int32)(unsafe.Add(a, uint32(fi)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+20))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+20))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+20))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(h6)+20))
	fk = fh - 8
	if ar < fk {
		fh = fk
		fi = fj
		goto cN
	}
	ck = fj
ad:
	T = ck
	U = ci
cO:
	cl = *(*int32)(unsafe.Add(a, uint32(U)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if cl == cm {
		goto cP
	}
	if cl == 0 {
		goto cQ
	}
	if cm != 0 {
		T = cm
		U = cl
		goto cO
	}
	f = -2
	goto c
N:
	s = c
	t = b
	goto k
y:
	l = a3
	a6 = b
	ag = a4
	a7 = a5
	goto H
ae:
	a3 = eA
	a4 = eB
	a5 = 0
	goto y
aO:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eA = hH
	eB = 1
	goto ae
aP:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ew != 0 {
		goto cR
	}
	ey = b
cS:
	b8 = *(*int32)(unsafe.Add(a, uint32(ey)+20))
	if b8 == 0 {
		goto cT
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if hF != 1 {
		goto cU
	}
	b9 = b8
	ez = 2
cV:
	hG = *(*int32)(unsafe.Add(a, uint32(b9)+40))
	if hG < 0 {
		eA = b9
		eB = ez
		goto ae
	}
	a3 = b
	a4 = 0
	a5 = R
	goto y
aN:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if hB != 1 {
		goto cW
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= b6 {
		goto N
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= b7 {
		goto N
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if hC != hD {
		goto N
	}
	if b7 < b6 {
		goto cX
	}
	if b7 <= b6 {
		goto cY
	}
	f = -1
	goto c
cW:
	l = b
	a6 = G
	ag = G
	a7 = R
	goto H
cX:
	f = 1
	goto c
cY:
	l = b
	a6 = G
	ag = G
	a7 = R
	goto H
cR:
	aC = ew
cZ:
	hE = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if hE == 1 {
		b9 = aC
		ez = 3
		goto cV
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	if ex != 0 {
		aC = ex
		goto cZ
	}
	ey = aC
	goto cS
cT:
	a3 = b
	a4 = G
	a5 = R
	goto y
cU:
	a3 = b
	a4 = G
	a5 = R
	goto y
z:
	hN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if hN != 1 {
		s = B
		t = l
		goto k
	}
	hO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if hO != 1 {
		s = B
		t = l
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if 0 <= cf {
		s = B
		t = l
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if 0 <= cg {
		s = B
		t = l
		goto k
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l)+32))
	hQ = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if hP != hQ {
		s = B
		t = l
		goto k
	}
	if cg < cf {
		goto c0
	}
	if cg <= cf {
		s = B
		t = l
		goto k
	}
	f = -1
	goto c
s:
	if a7 != 0 {
		B = c
		goto z
	}
	S = c
	aq = 0
	cc = aE
	goto S
aQ:
	if a8 == 2 {
		hI = *(*int32)(unsafe.Add(a, uint32(c)+20))
		S = hI
		aq = 1
		cc = c
		goto S
	}
	if a8 != 18 {
		aE = G
		goto s
	}
	f = 1
	goto c
aR:
	aD = eC
c1:
	hJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if hJ == 1 {
		cb = aD
		eF = 3
		goto aT
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	if eD != 0 {
		aD = eD
		goto c1
	}
	eE = aD
	goto aS
aU:
	if aq == ag {
		goto c2
	}
	if ag < aq {
		goto c3
	}
	eI = -1
c4:
	f = eI
	goto c
c2:
	eG = cc
c5:
	eH = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(eG)+28))
	if a9 == 0 {
		ai = eH
		goto g
	}
	if a9 == a6 {
		goto c6
	}
	hM = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if hM != 1 {
		eG = a9
		goto c5
	}
	ai = eH
	goto g
c6:
	f = 1
	goto c
c3:
	eI = 1
	goto c4
I:
	if ag != 3 {
		B = S
		goto z
	}
	if aq < 2 {
		B = S
		goto z
	}
	eK = S
c7:
	ce = *(*int32)(unsafe.Add(a, uint32(eK)+20))
	if ce == 0 {
		B = S
		goto z
	}
	if ce != l {
		eK = ce
		goto c7
	}
	ai = -1
	goto g
c0:
	f = 1
	goto c
cz:
	f = 1
	goto c
cA:
	f = -1
	goto c
cB:
	bb = eL
	eM = ba
c8:
	if bb == t {
		ai = 1
		goto g
	}
	eN = eM + 1
	eO = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	if eO != 0 {
		bb = eO
		eM = eN
		goto c8
	}
	C = eN
	eP = bb
	goto cC
cD:
	bc = eQ
	eR = ba
c9:
	if s == bc {
		goto da
	}
	eS = eR + 1
	eT = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	if eT != 0 {
		bc = eT
		eR = eS
		goto c9
	}
	eU = bc
	ah = eS
	goto cE
da:
	f = -1
	goto c
cF:
	f = -2
	goto c
cG:
	e3 = ah
	ch = t
	goto cI
cK:
	fg = C
	cj = s
	goto cM
cP:
	h7 = *(*int32)(unsafe.Add(a, uint32(T)+28))
	if U == h7 {
		ai = 1
		goto g
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if h8 == U {
		goto db
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if h9 != 1 {
		goto o
	}
	ia = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ia != 1 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(U)+40))
	if 0 <= cn {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if 0 <= co {
		goto o
	}
	ib = *(*int32)(unsafe.Add(a, uint32(U)+32))
	ic = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if ib != ic {
		goto o
	}
	if co < cn {
		goto dc
	}
	if co <= cn {
		goto o
	}
	f = -1
	goto c
cQ:
	f = -2
	goto c
db:
	f = -1
	goto c
o:
	fl = U
dd:
	cp = *(*int32)(unsafe.Add(a, uint32(fl)+24))
	if cp == 0 {
		goto de
	}
	if T != cp {
		fl = cp
		goto dd
	}
	ai = 1
	goto g
dc:
	f = 1
	goto c
de:
	f = -1
	goto c
af:
	if uint32(av) < uint32(bn) {
		cN = bn
		goto U
	}
	au = bn
	goto G
cx:
	bn = V + 1
	goto af
ck:
	g = -2
	goto d
cl:
	g = -2
	goto d
cm:
	g = 0
	goto d
j:
	g = al
	goto d
l:
	iv = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if iv == v {
		goto df
	}
	iw = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if iw == v {
		goto dg
	}
	bk = 0
	fB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if fB != 0 {
		goto dh
	}
	E = bk
	fF = u
di:
	fG = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if fG != 0 {
		goto dj
	}
	fK = v
	ak = bk
dk:
	if fK != fF {
		goto dl
	}
	if ak <= E {
		cE = v
		at = ak
		goto ag
	}
	fL = (ak - E) & 7
	if fL == 0 {
		goto dm
	}
	fM = ak
	fN = v
	fO = fL
dn:
	fP = 1
	fQ = fM - fP
	fR = *(*int32)(unsafe.Add(a, uint32(fN)+20))
	fS = fO - fP
	if fS != 0 {
		fM = fQ
		fN = fR
		fO = fS
		goto dn
	}
	fT = fQ
	cD = fR
do:
	if 4294967288 < uint32(E-ak) {
		cE = cD
		at = E
		goto ag
	}
	fU = fT
	fV = cD
dp:
	ix = *(*int32)(unsafe.Add(a, uint32(fV)+20))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+20))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+20))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+20))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+20))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+20))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(iD)+20))
	fX = fU - 8
	if E < fX {
		fU = fX
		fV = fW
		goto dp
	}
	cE = fW
	at = E
ag:
	if E <= at {
		cG = u
		goto ah
	}
	fY = (E - at) & 7
	if fY == 0 {
		goto dq
	}
	fZ = E
	f0 = u
	f1 = fY
dr:
	f2 = 1
	f3 = fZ - f2
	f4 = *(*int32)(unsafe.Add(a, uint32(f0)+20))
	f5 = f1 - f2
	if f5 != 0 {
		fZ = f3
		f0 = f4
		f1 = f5
		goto dr
	}
	f6 = f3
	cF = f4
ds:
	if 4294967288 < uint32(at-E) {
		cG = cF
		goto ah
	}
	f7 = f6
	f8 = cF
dt:
	iE = *(*int32)(unsafe.Add(a, uint32(f8)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+20))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+20))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+20))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(iK)+20))
	ga = f7 - 8
	if at < ga {
		f7 = ga
		f8 = f9
		goto dt
	}
	cG = f9
ah:
	Y = cG
	Z = cE
du:
	cH = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if cH == cI {
		goto dv
	}
	if cH == 0 {
		goto dw
	}
	if cI != 0 {
		Y = cI
		Z = cH
		goto du
	}
	g = -2
	goto d
O:
	u = i
	v = b
	goto l
A:
	n = bd
	bg = b
	aj = be
	bh = bf
	goto L
ai:
	bd = fq
	be = fr
	bf = 0
	goto A
co:
	il = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fq = il
	fr = 1
	goto ai
cp:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if fm != 0 {
		goto dx
	}
	fo = b
dy:
	cu = *(*int32)(unsafe.Add(a, uint32(fo)+20))
	if cu == 0 {
		goto dz
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if ij != 1 {
		goto dA
	}
	cv = cu
	fp = 2
dB:
	ik = *(*int32)(unsafe.Add(a, uint32(cv)+40))
	if ik < 0 {
		fq = cv
		fr = fp
		goto ai
	}
	bd = b
	be = 0
	bf = W
	goto A
cn:
	ie = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ie != 1 {
		goto dC
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= cs {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if 0 <= ct {
		goto O
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ih = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if ig != ih {
		goto O
	}
	if ct < cs {
		goto dD
	}
	if ct <= cs {
		goto dE
	}
	g = -1
	goto d
dC:
	n = b
	bg = H
	aj = H
	bh = W
	goto L
dD:
	g = 1
	goto d
dE:
	n = b
	bg = H
	aj = H
	bh = W
	goto L
dx:
	aF = fm
dF:
	ii = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if ii == 1 {
		cv = aF
		fp = 3
		goto dB
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if fn != 0 {
		aF = fn
		goto dF
	}
	fo = aF
	goto dy
dz:
	bd = b
	be = H
	bf = W
	goto A
dA:
	bd = b
	be = H
	bf = W
	goto A
B:
	ir = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ir != 1 {
		u = D
		v = n
		goto l
	}
	is = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if is != 1 {
		u = D
		v = n
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if 0 <= cB {
		u = D
		v = n
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)+40))
	if 0 <= cC {
		u = D
		v = n
		goto l
	}
	it = *(*int32)(unsafe.Add(a, uint32(n)+32))
	iu = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if it != iu {
		u = D
		v = n
		goto l
	}
	if cC < cB {
		goto dG
	}
	if cC <= cB {
		u = D
		v = n
		goto l
	}
	g = -1
	goto d
t:
	if bh != 0 {
		D = i
		goto B
	}
	X = i
	as = 0
	cy = aH
	goto ab
cq:
	if bi == 2 {
		im = *(*int32)(unsafe.Add(a, uint32(i)+20))
		X = im
		as = 1
		cy = i
		goto ab
	}
	if bi != 18 {
		aH = H
		goto t
	}
	g = 1
	goto d
cr:
	aG = fs
dH:
	in = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if in == 1 {
		cx = aG
		fv = 3
		goto ct
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	if ft != 0 {
		aG = ft
		goto dH
	}
	fu = aG
	goto cs
cu:
	if as == aj {
		goto dI
	}
	if aj < as {
		goto dJ
	}
	fy = -1
dK:
	g = fy
	goto d
dI:
	fw = cy
dL:
	fx = -1
	bj = *(*int32)(unsafe.Add(a, uint32(fw)+28))
	if bj == 0 {
		al = fx
		goto j
	}
	if bj == bg {
		goto dM
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if iq != 1 {
		fw = bj
		goto dL
	}
	al = fx
	goto j
dM:
	g = 1
	goto d
dJ:
	fy = 1
	goto dK
M:
	if aj != 3 {
		D = X
		goto B
	}
	if as < 2 {
		D = X
		goto B
	}
	fA = X
dN:
	cA = *(*int32)(unsafe.Add(a, uint32(fA)+20))
	if cA == 0 {
		D = X
		goto B
	}
	if cA != n {
		fA = cA
		goto dN
	}
	al = -1
	goto j
dG:
	g = 1
	goto d
df:
	g = 1
	goto d
dg:
	g = -1
	goto d
dh:
	bl = fB
	fC = bk
dO:
	if bl == v {
		al = 1
		goto j
	}
	fD = fC + 1
	fE = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if fE != 0 {
		bl = fE
		fC = fD
		goto dO
	}
	E = fD
	fF = bl
	goto di
dj:
	bm = fG
	fH = bk
dP:
	if u == bm {
		goto dQ
	}
	fI = fH + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if fJ != 0 {
		bm = fJ
		fH = fI
		goto dP
	}
	fK = bm
	ak = fI
	goto dk
dQ:
	g = -1
	goto d
dl:
	g = -2
	goto d
dm:
	fT = ak
	cD = v
	goto do
dq:
	f6 = E
	cF = u
	goto ds
dv:
	iL = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	if Z == iL {
		al = 1
		goto j
	}
	iM = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if iM == Z {
		goto dR
	}
	iN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if iN != 1 {
		goto p
	}
	iO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if iO != 1 {
		goto p
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if 0 <= cJ {
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	if 0 <= cK {
		goto p
	}
	iP = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	iQ = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	if iP != iQ {
		goto p
	}
	if cK < cJ {
		goto dS
	}
	if cK <= cJ {
		goto p
	}
	g = -1
	goto d
dw:
	g = -2
	goto d
dR:
	g = -1
	goto d
p:
	gb = Z
dT:
	cL = *(*int32)(unsafe.Add(a, uint32(gb)+24))
	if cL == 0 {
		goto dU
	}
	if Y != cL {
		gb = cL
		goto dT
	}
	al = 1
	goto j
dS:
	g = 1
	goto d
dU:
	g = -1
	goto d
cw:
	gd = V - cq
	if 2 <= uint32(gd) {
		cM = cq
		gf = V
		gg = gd
		goto cy
	}
	bn = V
	goto af
}
func Fn13437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, v, i, j, E, F, w, x, q, y, r, k, G, z, l, H int32
	var I, J, A, K, B, h, L, n, o, b, c, d, e, N, O, P int32
	var s, C, f, g, t, u, Q, D int32
	p = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v != 0 {
		goto e
	}
	r = p
f:
	k = Fn15744(m, r+1, 4, 8982751, 897)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if k != 0 {
		goto g
	}
	D = p
h:
	return D
e:
	i = v
	j = p
i:
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if E != 0 {
		goto j
	}
	q = j
k:
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if y != 0 {
		i = y
		j = q
		goto i
	}
	r = q
	goto f
j:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if j < w {
		goto l
	}
	x = j
m:
	q = x
	goto k
l:
	x = w
	goto m
b:
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		goto n
	}
o:
	h = r
p:
	L = *(*int32)(unsafe.Add(a, uint32(k+h<<2)))
	if 0 < L {
		goto q
	}
r:
	if 0 < h {
		h = h - 1
		goto p
	}
	Fn15841(m, k, 8982751, 919)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	D = 1
	goto h
n:
	l = z
s:
	H = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if H != 0 {
		goto t
	}
u:
	B = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if B != 0 {
		l = B
		goto s
	}
	goto o
t:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+56))
	A = k + J<<2
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
	goto u
q:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	b = n
	c = o
	d = n
v:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+56))
	if h != O {
		f = c
		g = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if P == 0 {
		f = c
		g = d
		goto a
	}
	if b == c {
		f = c
		g = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s != 0 {
		goto w
	}
x:
	if e != 0 {
		goto y
	}
z:
	if b == d {
		goto A
	}
	C = d
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = b
	g = C
a:
	if b == o {
		t = f
		u = g
		goto d
	}
	if e != 0 {
		b = e
		c = f
		d = g
		goto v
	}
	t = f
	u = g
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto r
c:
	t = o
	u = n
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	goto z
A:
	C = e
	goto B
}
func Fn13551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, J, s, t, d, c, e, u, K, b, v, i, L, N, O int32
	var P, Q, R, w, j, x, S, T, U, V, y, n, W, z, o, A int32
	var X, f, B, g, p, C, D, q, E, F, G, H, I, k int32
	var r, Y, Z int64
	h = 0
	if l0 == h {
		k = h
		goto a
	}
	l = 1
	if l1 == -1 {
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch J - 43 {
	case 0:
		goto g
	default:
		d = l0
		c = l1
		e = l
	case 2:
		goto h
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	if u == 0 {
		k = h
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	b = K
	v = h
	i = u
i:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if L&N&12 == 0 {
		f = i
		goto c
	}
	if base.B2i32(c != -1) == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if Q != c {
		f = i
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	w = 0
	if c == w {
		goto k
	}
	j = w
l:
	x = R + j
	S = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	T = Fn15801(m, S)
	a = m.M
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+j))))
	V = Fn15801(m, U)
	a = m.M
	y = T - V
	if y != 0 {
		o = y
		goto d
	}
	n = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if W == n {
		o = n
		goto d
	}
	z = j + 1
	if uint32(z) < uint32(c) {
		j = z
		goto l
	}
	o = n
d:
	A = o
m:
	if A == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	f = X
c:
	B = v + 1
	if uint32(B) < uint32(f) {
		b = b + 24
		v = B
		i = f
		goto i
	}
	return 0
a:
	return k
f:
	d = l0
	c = -1
	e = l
	goto b
h:
	t = 1
	d = l0 + t
	c = l1 - t
	e = 0
	goto b
g:
	s = 1
	d = l0 + s
	c = l1 - s
	e = l
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if g == 0 {
		goto n
	}
	r = *(*int64)(unsafe.Add(a, uint32(b+16)))
	p = 1
	C = *(*int32)(unsafe.Add(a, uint32(b+8)))
	D = C & p
	q = C & 3840
	if q != 0 {
		goto o
	}
	if D != e {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = Z & (r ^ -1)
	k = p
	goto a
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = Fn27948(m, O, d)
	a = m.M
	if P != 0 {
		f = i
		goto c
	}
	goto e
k:
	A = 0
	goto m
n:
	return 1
o:
	if q == 256 {
		goto q
	}
	if q != 512 {
		k = p
		goto a
	}
	E = 36
r:
	F = *(*int32)(unsafe.Add(a, uint32(E+l2)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = base.I32_wrap_i64(r)
	if D == e {
		goto s
	}
	I = G | H
t:
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	return 1
q:
	E = 32
	goto r
s:
	I = G & (H ^ -1)
	goto t
p:
	Y = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = Y | r
	return 1
}
func Fn13668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, r, i, j, s, t, u, v, w, c, x, b, y, z, A, B int32
	var C, l, e, D, f, g, E, F, G, H, I, n, o, J, k, p int32
	var K, L, q, d int32
	h = 0
	r = m.G0
	i = r + -64
	m.G0 = i
	j = Fn16834(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	t = Fn15612(m, j, 9127648)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	v = Fn15616(m, j, i, 50, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		f = h
		goto e
	}
	c = Fn16078(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		f = h
		goto e
	}
	b = -360
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	if c != y {
		goto i
	}
	e = b + 23322040
d:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	f = D
e:
	g = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	F = Fn13636(m, l0, f, base.B2i32(E == g))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = g
		goto b
	}
	if l2 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+18)))
	if I&3 == 0 {
		goto c
	}
	switch f - 23 {
	case 0:
		n = 794
		goto f
	case 1:
		goto j
	default:
		d = g
	}
b:
	m.G0 = i - -64
	return d
a:
	return 0
g:
	d = h
	goto b
c:
	d = 1
	goto b
k:
	e = b + 23322048
	goto d
l:
	e = b + 23322056
	goto d
m:
	e = b + 23322064
	goto d
n:
	e = b + 23322072
	goto d
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	if z == c {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if A == c {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if B == c {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if C == c {
		goto n
	}
	l = b + 40
	if l != 0 {
		b = l
		goto h
	}
	f = h
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	if o == 0 {
		d = g
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	k = J
	p = o
o:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if n == L {
		goto c
	}
	q = p - 1
	if q != 0 {
		k = k + 4
		p = q
		goto o
	}
	d = g
	goto b
j:
	n = 795
	goto f
}
func Fn13669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, v, c, i, j, w, x, k, y, z, g, A, B, C, l, D int32
	var E, F, G, H, n, I, o, J, K, e, L, N, p, q, r, O int32
	var P, Q, R, h, S, d, s, T, t, U, V, W, u, b int32
	_, _ = B, F
	f = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto e
	}
	k = f
f:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+672))
	g = Fn15015(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if g == 0 {
		n = -1
		goto g
	}
	B = Fn14963(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	l = 0
	D = Fn15475(m, g, l, k, y, z, l3, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn14964(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn15016(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	n = D
g:
	if n <= 0 {
		b = f
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if I != 0 {
		goto h
	}
	o = 2280
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o))))
	if J == 2 {
		goto d
	}
	if l2 == 0 {
		b = f
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	if K == 0 {
		b = 1
		goto a
	}
	e = 0
	L = Fn16879(m, l2, c+12, c+8, e, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		b = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	if p == 0 {
		b = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+960))
	if r == 0 {
		b = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(q)+968))
	h = 0
j:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(O+h<<1))))
	d = R + 20
	s = r
k:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d-12))))
	if S != T {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if U == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if Q != V {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if P == W {
		goto d
	}
c:
	u = h + 1
	if u != p {
		h = u
		goto j
	}
	b = 0
a:
	m.G0 = c + 16
	return b
e:
	w = Fn16069(m, j)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = w
		goto f
	}
b:
	return 0
d:
	b = 1
	goto a
h:
	o = 2282
	goto i
l:
	t = s - 1
	if t != 0 {
		d = d + 60
		s = t
		goto k
	}
	goto c
	goto c
}
func Fn14217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, c, b, n, E, F, G, H, o, I, J, p, e, d, K, L int32
	var N, q, r, O, P, Q, R, s, S, T, U, f, i, V, t, u int32
	var v, j, w, k, x, W, y, X, Y, g, Z, z, A, B, C, l int32
	var h int32
	_ = T
	D = m.G0
	c = D - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 0 {
		goto d
	}
	if l2 != 0 {
		goto g
	}
h:
	if l0 == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = H
j:
	I = Fn14244(m, o, l1, l2, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = I
c:
	m.G0 = c + 16
	return h
b:
	h = 0
	goto c
d:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	if l2 == p {
		goto k
	}
	e = l1
	d = l2
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K != 0 {
		goto m
	}
n:
	f = 0
o:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	V = base.B2i32(i == 10)
	if i == 10 {
		u = f
		goto p
	}
	t = f + 1
	if d != t {
		f = t
		goto o
	}
	u = d
p:
	v = u + V
	if v != 0 {
		goto q
	}
	C = e
	l = d
r:
	if i == 10 {
		goto s
	}
t:
	if l != 0 {
		e = C
		d = l
		goto l
	}
	h = 1
	goto c
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if E != 0 {
		goto d
	}
	goto f
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(G == 10)
	goto h
i:
	o = 0
	goto j
a:
	return 0
k:
	h = 1
	goto c
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L != 0 {
		goto u
	}
v:
	if l0 == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	s = R
x:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	T = Fn14268(m, s, 8558177, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto n
u:
	if l0 == 0 {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	q = N
z:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	O = Fn27955(m, r)
	a = m.M
	P = Fn14244(m, q, r, O, c+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	goto v
y:
	q = 0
	goto z
w:
	s = 0
	goto x
q:
	j = e
	w = d
	k = v
A:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if l0 == x {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	y = W
C:
	X = Fn14244(m, y, j, k, c+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + Z
	z = w - g
	A = j + g
	B = k - g
	if B != 0 {
		j = A
		w = z
		k = B
		goto A
	}
	C = A
	l = z
	goto r
B:
	y = 0
	goto C
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto t
}
func Fn14523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, e, c, l, n, t, o, u, f, g, p, v, b, w, x, h int32
	var q, i, y, z, A, B, C, d, D, j int32
	var E, F, r, G, H, s int64
	k = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	l = 1
	switch l2 + l {
	case 0:
		goto f
	default:
		d = k
	case 24:
		goto g
	case 25:
		f = l2
		g = l
		goto c
	}
b:
	if l0 == d {
		goto d
	}
	Fn14084(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	j = 0
e:
	m.G0 = c - -64
	return j
c:
	if l0 == 0 {
		goto h
	}
	b = l0
i:
	w = Fn14081(m, b, 0, 20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		d = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h == 2147483647 {
		d = b
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g != 0 {
		goto j
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	s = 32
	*(*int64)(unsafe.Add(a, uint32(e+-16))) = base.I64_rotl(H, s)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h + 1
	A = base.I32_rem_s(i, int32(100))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_rotl(G, s)
	B = Fn14270(m, q, 20, 9006463, e+-32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	j = b
	goto e
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(u-150) < 4294967196 {
		d = k
		goto b
	}
	f = 23
	g = 0
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = base.B2i32(uint32(n-150) < 4294967196)
	if uint32(n-150) < 4294967196 {
		goto k
	}
	o = 23
l:
	f = o
	g = t
	goto c
k:
	o = 24
	goto l
h:
	p = Fn14083(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	b = p
	goto i
a:
	return 0
j:
	if 2147481747 < i {
		d = b
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	r = 32
	*(*int64)(unsafe.Add(a, uint32(e+-48))) = base.I64_rotl(F, r)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1900
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(E, r)
	y = Fn14270(m, q, 20, 9006437, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	j = b
	goto e
}
func Fn14594(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, d, g, C, D, h, E, F, i, G, H, j, I, J, k, K int32
	var L, l, N, O, n, P, Q, o, R, S, p, T, U, q, V, W int32
	var r, X, Y, s, Z, aa, t, ab, ac, u, ad, ae, v, af, ag, w int32
	var ah, ai, x, aj, ak, al, am, y, an, c, z, ao, A, e, ap, f int32
	var b int32
	B = m.G0
	d = B - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	g = 9181198
	C = Fn15612(m, l0, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		b = g
		goto b
	}
	h = 9175334
	E = Fn15612(m, l0, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		b = h
		goto b
	}
	i = 9165100
	G = Fn15612(m, l0, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		b = i
		goto b
	}
	j = 9159121
	I = Fn15612(m, l0, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		b = j
		goto b
	}
	k = 9162297
	K = Fn15612(m, l0, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		b = k
		goto b
	}
	l = 8771673
	N = Fn15612(m, l0, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		b = l
		goto b
	}
	n = 8557173
	P = Fn15612(m, l0, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		b = n
		goto b
	}
	o = 8771939
	R = Fn15612(m, l0, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		b = o
		goto b
	}
	p = 8557392
	T = Fn15612(m, l0, p)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		b = p
		goto b
	}
	q = 8771795
	V = Fn15612(m, l0, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		b = q
		goto b
	}
	r = 8557280
	X = Fn15612(m, l0, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		b = r
		goto b
	}
	s = 8771627
	Z = Fn15612(m, l0, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		b = s
		goto b
	}
	t = 8557127
	ab = Fn15612(m, l0, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		b = t
		goto b
	}
	u = 8771893
	ad = Fn15612(m, l0, u)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		b = u
		goto b
	}
	v = 8557346
	af = Fn15612(m, l0, v)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		b = v
		goto b
	}
	w = 8771749
	ah = Fn15612(m, l0, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		b = w
		goto b
	}
	x = 8557234
	aj = Fn15612(m, l0, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		b = x
		goto b
	}
	al = Fn15614(m, l0, d+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 0 < al {
		b = 0
		goto b
	}
	y = 0
	an = m.G0
	c = an - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if z != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		f = y
		goto c
	}
	e = 0
	Fn15414(m, e, e, e, c+12, A)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = ap
c:
	m.G0 = c + 16
	b = f
b:
	m.G0 = d + 16
	return b
a:
	return 0
d:
	ao = *(*int32)(unsafe.Add(a, uint32(z)+12))
	f = ao
	goto c
}
func Fn15271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, u, c, e, k, v, w, x, l, y, f, z, A, B, g, C int32
	var n, D, E, F, o, G, b, h, H, i, I, J, K, p, L, q int32
	var N, O, P, Q, r, R, s, S, T, U, V, d, W, X, Y, t int32
	j = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = -1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if v == j {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == 0 {
		goto c
	}
	l = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if y == l {
		b = l
		h = k
		goto d
	}
	f = Fn14083(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	n = Fn15264(m, e, f+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if 0 < n {
		b = f
		h = 16
		goto d
	}
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8982220, 108, 8864419)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 10, 524301, o, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = f
b:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15841(m, W, 8982220, 138)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14084(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
f:
	m.G0 = c + 16
	return t
d:
	H = *(*int32)(unsafe.Add(a, uint32(e)+64))
	i = Fn14034(m, H, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	q = Fn14143(m, i, c+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14084(m, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q <= 0 {
		goto h
	}
	s = Fn16067(m, 116)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s == 0 {
		d = b
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = Fn17010(m, l0, s, h, b, T, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		t = 1
		goto f
	}
	d = b
	goto b
c:
	b = 0
	h = k
	goto d
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8982220, 103, 8864419)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 10, 524301, g, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = g
	goto b
g:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8982220, 118, 8864419)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 10, 524301, p, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = b
	goto b
h:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8982220, 126, 8864419)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 10, 524301, r, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = b
	goto b
}
func Fn15702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, n, o, p, q, r, s, e, t, u, f, v, w, x, y int32
	var z, A, B, c, g, C, D, E, F, G, h, H, I, i, j, J int32
	var K, L, N, k, O, P, Q, R, S, T, d int32
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn15192(m, l0, 9157984, n, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = Fn15192(m, l0, 9158030, q, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if x != 0 {
		goto h
	}
i:
	k = 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if O == -1 {
		d = k
		goto c
	}
	P = Fn14249(m, l0, l2, 128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = Fn14268(m, l0, 9325735, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 < S {
		d = k
		goto c
	}
b:
	d = 0
c:
	m.G0 = b + 32
	return d
a:
	return 0
d:
	t = Fn15192(m, l0, 9157966, e, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	goto e
f:
	v = Fn15192(m, l0, 9157068, f, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	goto g
h:
	y = Fn14249(m, l0, l2, 128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = Fn14245(m, l0, 9157837)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= 0 {
		goto b
	}
	c = 0
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(c) < uint32(g) {
		goto k
	}
	L = Fn14242(m, l0, 9355080, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		goto b
	}
	goto i
k:
	if c&15 == 0 {
		goto l
	}
	h = g
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+c))))
	i = c + 1
	if i == h {
		goto n
	}
	j = 9158226
o:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	J = Fn14268(m, l0, 8558181, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 0 < J {
		c = i
		goto j
	}
	goto b
l:
	C = Fn14245(m, l0, 9355080)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= 0 {
		goto b
	}
	E = Fn14249(m, l0, l2+4, 128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = G
	goto m
n:
	j = 9355702
	goto o
}
func Fn15718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, n, o, f, p, g, q, c, r, s, t, h, u, v, w, i int32
	var x, b, y, j, z, A, B, k, C, D, E, d, F, l, G, H int32
	var I, J, K, L int32
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	f = Fn15724(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = Fn15725(m, n&65535)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	c = Fn15726(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8985173, 824, 8425211)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 15, 524550, h, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
e:
	if 2 <= uint32(l1) {
		goto f
	}
	b = Fn15839(m, 112, 8985173, 831)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	return 0
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8985173, 828, 8425211)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 15, 524550, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(L)
	return b
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	if l3 == 0 {
		goto d
	}
	j = Fn15852(m, l3, 8985173, 836)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = A
i:
	Fn15057(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, H, 8985173, 857)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15841(m, b, 8985173, 858)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto h
d:
	if e == 65535 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = Fn15078(m, l2, B, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8985173, 843, 8425211)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 15, 524557, d, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = d
	goto i
}
func Fn15968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ah, b, c, ai, aj, D, i, k, ak, al, am, l, E, an, F, ao int32
	var ap, G, aq, ar, as, n, H, I, J, o, K, L, at, au, t, N int32
	var e, O, av, P, Q, f, R, S, u, v, w, aw, T, ax, ay, x int32
	var az, U, j, p, aA, aB, aC, g, aD, aE, y, aF, V, q, W, h int32
	var X, aG, Y, Z, r, aa, ab, ac, s, z, A, aH, ad, aI, aJ, ae int32
	var aK, af, aL, ag, B, aM, C, aN, aO, aP, aQ, aR, d int32
	_, _, _ = au, ax, aI
	ah = m.G0
	b = ah - 512
	m.G0 = b
	c = Fn14623(m, l4, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
	if l0 != 0 {
		goto m
	}
	aQ = Fn15981(m, l1+12, l2, l3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = aQ
b:
	m.G0 = b + 512
	return d
a:
	return 0
l:
	if l5 == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l5)))
	D = aj
o:
	if D <= 0 {
		goto e
	}
	i = 0
p:
	k = 0
	if l5 == k {
		l = k
		goto c
	}
	if i < 0 {
		l = k
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ak <= i {
		l = k
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al+i<<2)))
	l = am
c:
	if l != l3 {
		goto q
	}
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8983752, 100, 8716351)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 14, 126, G, G)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = -1
	goto b
e:
	ar = Fn16457(m, l5, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	x = 0
t:
	if c == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	U = az
v:
	if U <= 0 {
		goto f
	}
	j = 0
w:
	p = 0
	if c == p {
		g = p
		goto d
	}
	if j < 0 {
		g = p
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA <= j {
		g = p
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+j<<2)))
	g = aC
d:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = Fn27955(m, aD)
	a = m.M
	if 512 <= uint32(aE+x) {
		goto x
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(x+b))) = uint8(V)
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = 512
	h = V
y:
	X = b + h
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aG == 0 {
		goto z
	}
	Y = h + 1
	if W != Y {
		h = Y
		goto y
	}
	ad = q
A:
	aI = Fn27955(m, ad)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = Fn15968(m, l0, l1, b, aJ, l4, l5)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if 0 <= ae {
		goto B
	}
	if l5 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	if B == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = B - 1
	aM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = base.B2i32(aM != 0) | base.B2i32(B < 3)
g:
	d = ae
	goto b
n:
	D = -1
	goto o
q:
	E = i + 1
	if l5 == 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(l5)))
	F = an
D:
	if E < F {
		i = E
		goto p
	}
	goto e
C:
	F = -1
	goto D
r:
	d = -1
	goto b
s:
	n = 0
E:
	H = b + n
	I = l2 + n
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J == 0 {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(J)
	o = n + 1
	if 511 != o {
		n = o
		goto E
	}
	K = b + o
	L = l2 + o
G:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(at)
	au = Fn27955(m, L)
	a = m.M
	t = 9225378
	N = 512
	e = 0
H:
	O = b + e
	av = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if av == 0 {
		goto I
	}
	P = e + 1
	if N != P {
		e = P
		goto H
	}
	T = t
J:
	ax = Fn27955(m, T)
	a = m.M
	ay = Fn27955(m, b)
	a = m.M
	x = ay
	goto t
F:
	K = H
	L = I
	goto G
I:
	if e == 511 {
		goto K
	}
	Q = b + e
	f = 0
L:
	R = f + Q
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[127]))))
	if S == 0 {
		goto M
	}
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(S)
	u = f + 1
	if e^-1+N != u {
		f = u
		goto L
	}
	v = f + 9225379
	w = u + Q
h:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aw)
	T = v
	goto J
K:
	v = t
	w = O
	goto h
M:
	v = t + f
	w = R
	goto h
f:
	if l5 == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l5)))
	if C == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = C - 1
	aN = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = base.B2i32(aN != 0) | base.B2i32(C < 3)
i:
	d = 1
	goto b
u:
	U = -1
	goto v
x:
	if l5 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l5)))
	if y == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = y - 1
	aF = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = base.B2i32(aF != 0) | base.B2i32(y < 3)
j:
	d = -1
	goto b
z:
	if h == 511 {
		goto N
	}
	Z = b + h
	r = 0
O:
	aa = r + Z
	ab = q + r
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 0 {
		goto P
	}
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ac)
	s = r + 1
	if h^-1+W != s {
		r = s
		goto O
	}
	z = q + s
	A = s + Z
k:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aH)
	ad = z
	goto A
N:
	z = q
	A = X
	goto k
P:
	z = ab
	A = aa
	goto k
B:
	af = j + 1
	if c == 0 {
		goto Q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = aL
R:
	if ag <= af {
		goto f
	}
	j = af
	goto w
Q:
	ag = -1
	goto R
m:
	aO = Fn15981(m, l0+36, l2, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = aO
	goto b
}
func Fn16221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, h, w, x, y, z, A, B, i, C, D, E, b, F, G int32
	var j, H, I, k, J, c, K, L, l, N, O, n, P, d, e, Q int32
	var R, S, f, g, T, U, o, V, W, X, p, Y, Z, aa, q, ab int32
	var ac, r, ad, ae, s, af, t, ag int32
	if l0 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = Fn16077(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 22 {
		goto e
	}
	D = Fn16213(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = Fn16215(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	j = G
g:
	if j <= 0 {
		goto h
	}
	c = Fn16444(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
j:
	if c != 0 {
		goto k
	}
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8984985, 395, 8518771)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 33, 524303, n, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8984985, 375, 8518771)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 33, 143, h, h)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8984985, 380, 8518771)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 33, 113, i, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
f:
	j = -1
	goto g
h:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8984985, 390, 8518771)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 33, 142, k, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
l:
	d = 0
m:
	e = 0
	if b == e {
		f = e
		goto b
	}
	if d < 0 {
		f = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q <= d {
		f = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+d<<2)))
	f = S
b:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = Fn16833(m, l1, T, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if o != 0 {
		r = o
		goto c
	}
	if l2&16 == 0 {
		goto n
	}
o:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8984985, 410, 8518771)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 33, 128, q, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn16448(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10278
	goto j
k:
	if b == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	l = L
q:
	if 0 < l {
		goto l
	}
	return c
p:
	l = -1
	goto q
r:
	Fn16448(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return 0
s:
	return c
c:
	ad = Fn16457(m, c, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto r
	}
	s = d + 1
	if b == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	t = af
u:
	if s < t {
		d = s
		goto m
	}
	goto s
n:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = Fn16833(m, D, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if p != 0 {
		r = p
		goto c
	}
	goto o
t:
	t = -1
	goto u
}
func Fn16249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, E, b, p, q, F, r, e, c, h, s, t, i, u, d, f int32
	var j, k, G, v, H, I, w, x, y, z, J, A, K, L, N, O int32
	var l, B, n, C, P, D, Q, R, S, T, U, V, o int32
	g = 0
	E = m.G0
	b = E - 144
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if uint32(q) <= 127 {
		goto d
	}
	r = g
e:
	if r != 0 {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8984578, 67, 8824364)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	Fn14961(m, 55, 103, 8559845, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
c:
	m.G0 = b + 144
	return o
h:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+32+d))) = uint8(l)
	if f == l {
		goto i
	}
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8984578, 88, 8824364)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	Fn14961(m, 55, 100, 8559845, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = l
	goto c
d:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[128]))))
	r = base.B2i32(3&F != 0)
	goto e
f:
	e = g
	c = p
	h = g
	s = g
b:
	if 98 < uint32(e) {
		goto j
	}
	t = 32
	i = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if uint32(i-65) < 26 {
		goto k
	}
	u = i
l:
	*(*uint8)(unsafe.Add(a, uint32(b+t+e))) = uint8(u)
	d = e + 1
	f = h
m:
	j = c + 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if k == 95 {
		e = d
		c = j
		h = f
		goto b
	}
	if uint32(k) <= 127 {
		goto n
	}
	v = 0
o:
	if v != 0 {
		e = d
		c = j
		h = f
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if H != 46 {
		goto h
	}
	if 98 < uint32(d) {
		goto p
	}
	I = 46
	*(*uint8)(unsafe.Add(a, uint32(b+32+d))) = uint8(I)
	w = d + 1
	x = f
q:
	y = c + 2
	z = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if uint32(z) <= 127 {
		goto r
	}
	A = 0
s:
	if A != 0 {
		e = w
		c = y
		h = x
		s = 1
		goto b
	}
	goto g
j:
	d = e
	f = 1
	goto m
k:
	u = i ^ t
	goto l
n:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[128]))))
	v = base.B2i32(7&G != 0)
	goto o
p:
	w = d
	x = 1
	goto q
r:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[128]))))
	A = base.B2i32(3&J != 0)
	goto s
a:
	return 0
i:
	B = c
t:
	n = B + 1
	C = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if uint32(C) <= 127 {
		goto u
	}
	D = 0
v:
	if D != 0 {
		B = n
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	Q = Fn16264(m, l0, b+32, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	o = 1
	goto c
u:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[128]))))
	D = base.B2i32(8&P != 0)
	goto v
}
func Fn16255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, p, q, g, j, k, c, b, d, h, r, x, s, t, y int32
	var z, u, A, B, C, D, E, F, i, v, w, l, n, o int32
	var G, H int64
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f <= e {
		goto h
	}
	p = e
	q = e
	g = e
i:
	j = l1 + 8 + g*24
	k = p
	c = q
j:
	b = l0 + k*24
	d = k
k:
	h = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if h == 2 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x <= g {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t < s {
		l = d
		n = c
		goto f
	}
	if s != t {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if y == z {
		goto m
	}
	u = 1
n:
	if u == h {
		goto o
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if A&1 != 0 {
		w = c
		goto g
	}
	return -1
h:
	return 0
p:
	return o
b:
	goto p
f:
	if l < f {
		p = l
		q = n
		g = g + 1
		goto i
	}
	o = n
	goto b
q:
	l = d + 1
	n = w
	goto f
l:
	r = d + 1
	if r < f {
		b = b + 24
		d = r
		goto k
	}
	o = c
	goto b
g:
	goto q
e:
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	switch B {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if F&1 != 0 {
		i = c
		goto d
	}
	return -1
m:
	G = *(*int64)(unsafe.Add(a, uint32(b+24)))
	H = *(*int64)(unsafe.Add(a, uint32(j)+16))
	u = base.B2i32(G != H)
	goto n
o:
	w = c + 1
	goto g
d:
	v = d + 1
	if v < f {
		k = v
		c = i
		goto j
	}
	o = i
	goto b
a:
	i = c + 1
	goto d
r:
	switch h {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto a
	}
s:
	if h == 1 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if C&1 != 0 {
		i = c
		goto d
	}
	return -1
t:
	E = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if E != 2 {
		goto c
	}
	goto a
u:
	D = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if D != 2 {
		goto a
	}
	goto c
	goto c
}
func Fn16530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, t, u, j, v, w, x, y, z, A, d, B, e, C int32
	var D, k, l, f, E, F, n, G, g, H, I, J, K, o, h, L int32
	var p, N, O, P, Q, c int32
	var q, i int64
	_, _, _ = v, z, B
	r = m.G0
	b = r - 96
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		goto c
	}
	v = Fn14963(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn14029(m, b+88, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn14964(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	k = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if d == 258 {
		goto e
	}
	l = k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	f = -1
	E = Fn14268(m, l0, 8558259, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		c = f
		goto b
	}
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= G {
		goto g
	}
	p = n
h:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+p))))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = Fn14268(m, l0, 8421885, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P <= 0 {
		c = f
		goto b
	}
i:
	c = 0
b:
	m.G0 = b + 96
	return c
c:
	t = Fn14245(m, l0, 9226350)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		goto j
	}
	j = 0
k:
	c = j
	goto b
a:
	return 0
j:
	j = -1
	goto k
d:
	B = base.B2i32(d == 258)
	if d == 258 {
		goto l
	}
	e = 9355702
m:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if d == 258 {
		goto n
	}
	i = q
o:
	*(*int64)(unsafe.Add(a, uint32(b+72))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	C = Fn14268(m, l0, 9227384, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < C {
		goto i
	}
	c = -1
	goto b
l:
	e = 9225772
	goto m
n:
	i = 0 - q
	goto o
e:
	l = 9236699
	goto f
g:
	g = n
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+g))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 58
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	J = Fn14268(m, l0, 8988963, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		goto q
	}
	o = 1
	h = g + o
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < L-o {
		g = h
		goto p
	}
	p = h
	goto h
q:
	c = f
	goto b
}
func Fn16685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, v, e, w, k, f, g, x, y, z, c, A, B, h, C, D int32
	var E, F, G, H, I, J, K, L, N, l, n, O, o, P, p, q int32
	var Q, R, S, T, U, V, W, X, d, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, i, r, ai, aj, s, t, ak, u, b int32
	j = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	if l1 == j {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = w
f:
	if k <= 0 {
		b = 1
		goto b
	}
	f = j
g:
	g = 0
	if l1 == g {
		c = g
		goto c
	}
	if f < 0 {
		c = g
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x <= f {
		c = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y+f<<2)))
	c = z
c:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(e))) = l3
	A = Fn14268(m, l2, 8558177, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= 0 {
		goto h
	}
	h = 0
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	switch C {
	case 0:
		goto i
	case 1:
		goto j
	default:
		b = h
	}
b:
	m.G0 = e + 16
	return b
e:
	k = -1
	goto f
k:
	b = s
	goto b
a:
	return 0
h:
	b = 0
	goto b
d:
	if r <= 0 {
		b = i
		goto b
	}
	ai = Fn14245(m, l2, 9355080)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai <= 0 {
		b = i
		goto b
	}
	s = 1
	t = f + s
	if l1 == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = ak
m:
	if t < u {
		f = t
		goto g
	}
	goto k
j:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = Fn16077(m, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn16077(m, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn14043(m, l2, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto n
	}
	W = Fn14245(m, l2, 9158226)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		goto o
	}
	d = 0
	Y = Fn16967(m, l2, Q, P, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y <= 0 {
		b = d
		goto b
	}
	aa = Fn14245(m, l2, 9295165)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa <= 0 {
		b = d
		goto b
	}
	ac = Fn14043(m, l2, p)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac <= 0 {
		b = d
		goto b
	}
	ae = Fn14245(m, l2, 9158226)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		b = d
		goto b
	}
	ag = Fn16967(m, l2, S, O, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = d
	r = ag
	goto d
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = Fn14043(m, l2, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		b = h
		goto b
	}
	H = Fn14245(m, l2, 9295165)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		b = h
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	L = Fn14043(m, l2, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = h
	r = L
	goto d
n:
	b = 0
	goto b
o:
	b = 0
	goto b
l:
	u = -1
	goto m
}
func Fn16716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, w, c, x, f, d, y, e, g, z, A, B, b, C, p, D int32
	var E, F, G, q, h, H, r, I, i, J, s, K, L, N, O, j int32
	var P, Q, R, t, S, T, U, u, V, W, v, X, l, n, Y, Z int32
	var aa, o int32
	_ = T
	k = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	if l2 == k {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = x
f:
	d = Fn16445(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
h:
	if d != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8976948, 75, 9044988)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 34, 524303, v, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = k
d:
	m.G0 = c + 32
	return o
b:
	Fn14046(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14046(m, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn16460(m, d, 10612)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = 0
	goto d
e:
	f = -1
	goto f
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 10611
	goto h
i:
	if 0 < f {
		goto j
	}
k:
	o = d
	goto d
j:
	e = k
l:
	g = 0
	if l2 == g {
		b = g
		goto c
	}
	if e < 0 {
		b = g
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z <= e {
		b = g
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+e<<2)))
	b = B
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C != 0 {
		goto m
	}
n:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8976948, 82, 9044988)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	Fn14961(m, 34, 110, 8580213, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 0
	l = q
	n = q
	goto b
o:
	h = Fn16071(m, p, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = Fn16071(m, I, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if i != 0 {
		goto p
	}
	s = r
q:
	if s == 0 {
		goto r
	}
	j = Fn14131(m, 23559280)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	T = Fn16457(m, d, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = e + 1
	if f != u {
		e = u
		goto l
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p != 0 {
		goto o
	}
	goto n
p:
	s = h
	goto q
r:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8976948, 89, 9044988)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	Fn14961(m, 34, 110, 8580213, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = h
	n = i
	goto b
s:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8976948, 95, 9044988)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 34, 524301, t, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = h
	n = i
	goto b
}
func Fn17604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, D, b, o, p, q, r, E, c, s, h, t, d, u, e, f int32
	var F, i, G, v, H, w, I, j, x, y, k, l, z, J, A, B int32
	var C, K, L int32
	var g int64
	n = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = -1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	o = l1 + 48
	p = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	r = 64 - q
	if r != 0 {
		goto c
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	Fn17603(m, l1, o, E)
	a = m.M
	if p&3 != 0 {
		goto e
	}
	c = l0
f:
	s = p + 3
	h = int32(uint32(s) >> 2)
	if h == 0 {
		goto a
	}
	t = h & 3
	if 16 <= uint32(s) {
		goto g
	}
	x = n
h:
	y = x << 2
	k = c + y
	l = l1 + y
	z = t
i:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	A = 4
	B = z - 1
	if B != 0 {
		k = k + A
		l = l + A
		z = B
		goto i
	}
a:
	if l0 != c {
		goto j
	}
k:
	Fn15844(m, l1, 120)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.G0 = b + 32
	return 1
c:
	base.MemoryFill(m, o+q, int32(0), r)
	goto d
e:
	c = b
	goto f
g:
	d = 0
	u = n
l:
	e = d + c
	f = l1 + d
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	i = 4
	G = *(*int32)(unsafe.Add(a, uint32(f+i)))
	*(*int32)(unsafe.Add(a, uint32(e+i))) = G
	v = 8
	H = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = H
	w = 12
	I = *(*int32)(unsafe.Add(a, uint32(f+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = I
	j = u + i
	if h&1073741820 != j {
		d = d + 16
		u = j
		goto l
	}
	if t == 0 {
		goto a
	}
	x = j
	goto h
j:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if C != 0 {
		goto m
	}
n:
	Fn15844(m, c, 32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto k
m:
	base.MemoryCopy(m, l0, c, C)
	goto n
b:
	return 0
}
func Fn17887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, y, b, h, i, z, n, A, d, q, B, r, o, C, s, D int32
	var t, j, k, e, u, E, v, F, l, p, G, w, H, I, J, K int32
	var L, N, O, P, Q, R, f, S int32
	var c, T, U, x, V, W int64
	g = 0
	y = m.G0
	b = y - 160
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+144))
	n = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 0 {
		goto c
	}
	d = b + 32
	q = *(*int32)(unsafe.Add(a, uint32(i)+160))
	if q != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+156))
	r = B
e:
	o = Fn15109(m, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	if o == s {
		t = s
		goto f
	}
	D = Fn27955(m, o)
	a = m.M
	t = D
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8445505
	j = b + 52
	k = *(*int32)(unsafe.Add(a, uint32(i)+136))
	if k != 0 {
		goto g
	}
	l = j
h:
	p = b + 12
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(p))) = x
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = G
	V = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	w = b + 32
i:
	H = Fn15490(m, h, l1, n, w)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 1 {
		f = g
		goto b
	}
	J = Fn15491(m, h, l2, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 1 {
		f = g
		goto b
	}
	L = Fn15491(m, h, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 1 {
		f = g
		goto b
	}
	O = Fn15492(m, h, b+96, 0, 64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 1 {
		f = g
		goto b
	}
	Q = Fn15884(m, l5, b+96, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = base.B2i32(Q != 0)
b:
	Fn15844(m, b+96, 64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = b + 160
	return f
c:
	w = 0
	goto i
d:
	r = q
	goto e
a:
	return 0
g:
	e = b + 12
	u = 0
	if k == u {
		v = u
		goto j
	}
	E = Fn27955(m, k)
	a = m.M
	v = E
j:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8549431
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	T = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(j))) = U
	l = b + 72
	goto h
}
func Fn17910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, k, o, p, q, l, b, r, f, s, g, t, h, u, i int32
	var v, j, w, x, y, z, A, B, C, D, E, F, d int32
	var e int64
	n = m.G0
	c = n - 32
	m.G0 = c
	k = l2 - 1454
	if 3 <= uint32(k) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[129])))
	b = Fn15838(m, 128, 8980122, 1680)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	f = Fn15034(m, l0, 9162810, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = Fn15034(m, l0, 9167800, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn15034(m, l0, 9171674, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = Fn15034(m, l0, 9193369, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	if f == j {
		goto b
	}
	if g == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	d = b
c:
	m.G0 = c + 32
	return d
d:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8980122, 1675, 8424805)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	Fn14961(m, 15, 524550, 8960880, c+16)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = 0
		goto c
	}
a:
	return 0
e:
	d = 0
	goto c
b:
	Fn15012(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15012(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15012(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15012(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn17908(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15841(m, b, 8980122, 1779)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8980122, 1700, 8424805)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	Fn14961(m, 15, 786691, 8407934, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = j
	goto c
}
func Fn18747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, h, d, t, u, i, v, w, x, f, y, e, z, A, l int32
	var B, n, j, C, c, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, o, b, S, k, T, U, p, V, q, W, X, r, Y int32
	var Z int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != 0 {
		goto i
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if C != 4 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if c == 0 {
		goto c
	}
	D = Fn15864(m, 9162314, c)
	a = m.M
	if D == 0 {
		goto k
	}
	E = Fn15864(m, 9190864, c)
	a = m.M
	if E == 0 {
		goto l
	}
	F = Fn15864(m, 9166641, c)
	a = m.M
	if F == 0 {
		goto m
	}
	G = Fn15864(m, 9181039, c)
	a = m.M
	if G == 0 {
		goto n
	}
	H = Fn15864(m, 9190640, c)
	a = m.M
	if H == 0 {
		goto o
	}
	I = Fn15864(m, 9172288, c)
	a = m.M
	if I == 0 {
		goto p
	}
	J = Fn15864(m, 9162324, c)
	a = m.M
	if J == 0 {
		goto q
	}
	K = Fn15864(m, 9190874, c)
	a = m.M
	if K == 0 {
		goto r
	}
	L = Fn15864(m, 9166651, c)
	a = m.M
	if L == 0 {
		goto s
	}
	N = Fn15864(m, 9181049, c)
	a = m.M
	if N == 0 {
		goto t
	}
	O = Fn15864(m, 9190650, c)
	a = m.M
	if O == 0 {
		goto u
	}
	P = Fn15864(m, 9207578, c)
	a = m.M
	if P == 0 {
		goto v
	}
	Q = Fn15864(m, 9181356, c)
	a = m.M
	if Q == 0 {
		goto w
	}
	R = Fn15864(m, 9167592, c)
	a = m.M
	if R != 0 {
		goto x
	}
	o = 23445692
y:
	b = o
a:
	if b == 0 {
		goto c
	}
	if b == 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = S
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	if k != 0 {
		goto f
	}
c:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Fn14960(m, 8975895, 642, 8530712)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	p = 0
	Fn14961(m, 57, 524550, p, p)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	return 0
i:
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s == 4 {
		goto B
	}
C:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn14960(m, 8975895, 628, 8530712)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	l = 0
	Fn14961(m, 57, 524550, l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	goto j
B:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = Fn27948(m, d, 8472682)
	a = m.M
	if t == 0 {
		goto D
	}
	u = Fn27948(m, 8624315, d)
	a = m.M
	if u == 0 {
		f = 23439840
		goto d
	}
	i = -1
	if h != 4096 {
		goto E
	}
	w = Fn27948(m, 9177471, d)
	a = m.M
	if w == 0 {
		f = 23439864
		goto d
	}
	x = Fn27948(m, 9189729, d)
	a = m.M
	if x != 0 {
		e = i
		goto e
	}
	f = 23439876
d:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = y
e:
	if e != -1 {
		n = e
		goto g
	}
	goto C
D:
	n = base.B2i32(h == 4096)
	goto g
E:
	if h != 0 {
		e = i
		goto e
	}
	v = Fn27948(m, 8587029, d)
	a = m.M
	if v != 0 {
		e = i
		goto e
	}
	f = 23439852
	goto d
b:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q == 0 {
		goto h
	}
	W = Fn15912(m, q, l0+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto h
	}
	return 0
k:
	b = 23445328
	goto a
l:
	b = 23445356
	goto a
m:
	b = 23445384
	goto a
n:
	b = 23445412
	goto a
o:
	b = 23445440
	goto a
p:
	b = 23445468
	goto a
q:
	b = 23445496
	goto a
r:
	b = 23445524
	goto a
s:
	b = 23445552
	goto a
t:
	b = 23445580
	goto a
u:
	b = 23445608
	goto a
v:
	b = 23445636
	goto a
w:
	b = 23445664
	goto a
x:
	o = 0
	goto y
z:
	k = 0
	goto A
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto F
	}
	Y = Fn15907(m, r, l0+52)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		return 0
	}
F:
	return 1
}
func Fn19198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, o, v, c, w, x, j, y, z, d, k, A, B, C, D int32
	var p, q, E, F, l, G, H, I, J, K, L, r, N, O, P, e int32
	var Q, R, S, T, U, V, W, n, s, X, Y, Z, f, aa, t, u int32
	var g, ab, ac, h int32
	_, _, _, _ = w, A, K, U
	i = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == i {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = v
h:
	w = Fn14963(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		d = i
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if y != 4 {
		d = i
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = z
e:
	if b == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if C != 4 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if d != 0 {
		goto j
	}
	p = 8472249
k:
	q = Fn15034(m, c, D, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	Fn15012(m, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = Fn17077(m, b, l, l, G, H, 9128487, l, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto l
	}
c:
	K = Fn14964(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = Fn17074(m, b+4, r, N, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto m
	}
	e = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = Fn17077(m, b, e, e, Q, R, 9128487, e, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	h = e
d:
	return h
g:
	c = 0
	goto h
a:
	return 0
b:
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if n == 0 {
		goto f
	}
	s = 0
	X = Fn19147(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		h = s
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z == 0 {
		goto f
	}
	f = Fn15111(m, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if f <= 0 {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	t = 256
	u = f << 3 & 2147483584
	if uint32(t) <= uint32(u) {
		goto n
	}
	g = u
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = int32(uint32(g) >> 4)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = int32(uint32(g) >> 3)
f:
	ab = Fn19146(m, l0, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = ab
	goto d
l:
	U = Fn14966(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn17075(m, b+4, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	A = Fn14966(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
j:
	p = d
	goto k
m:
	return 0
n:
	g = t
	goto o
}
func Fn19416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, Q, b, z, R, S, A, T, B, U, V, W, C, X, Y, j int32
	var Z, aa, k, e, l, ab, n, ac, D, E, ad, F, f, o, ae, p int32
	var af, G, H, ag, I, g, q, ah, r, ai, J, K, aj, L, s, ak int32
	var al, am, an, ao, ap, h, aq, ar, as, t, at, d, u, N, O, P int32
	var v, au, av, aw, ax, w, x, ay, y, az, aA, i int32
	c = 0
	Q = m.G0
	b = Q - 32
	m.G0 = b
	if l0 == c {
		i = c
		goto c
	}
	if l1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = l1
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	V = *(*int32)(unsafe.Add(a, uint32(B)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if U != W {
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = 0
	C = l0 + 316
	X = Fn15875(m, b+4, C, 256)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto e
	}
	j = b + 4
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	k = *(*int32)(unsafe.Add(a, uint32(aa)))
	e = k
	l = 9181198
j:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	n = Fn15801(m, ab)
	a = m.M
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	D = Fn15801(m, ac)
	a = m.M
	if n != D {
		F = D
		goto k
	}
	E = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ad != 0 {
		e = e + E
		l = l + E
		goto j
	}
	F = n
k:
	if n-F == 0 {
		s = 23759805
		goto f
	}
	f = k
	o = 9175334
l:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	p = Fn15801(m, ae)
	a = m.M
	af = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	G = Fn15801(m, af)
	a = m.M
	if p != G {
		I = G
		goto m
	}
	H = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ag != 0 {
		f = f + H
		o = o + H
		goto l
	}
	I = p
m:
	if p-I == 0 {
		s = 23759816
		goto f
	}
	g = k
	q = 9165100
n:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	r = Fn15801(m, ah)
	a = m.M
	ai = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	J = Fn15801(m, ai)
	a = m.M
	if r != J {
		L = J
		goto o
	}
	K = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aj != 0 {
		g = g + K
		q = q + K
		goto n
	}
	L = r
o:
	if r-L != 0 {
		h = c
		goto d
	}
	s = 23759827
f:
	ak = Fn18672(m, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		h = c
		goto d
	}
	am = Fn18667(m, j, -1, s, 11)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		h = c
		goto d
	}
	ao = Fn18673(m, j)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	h = base.B2i32(ao != 0)
d:
	if h == 0 {
		goto e
	}
	aq = Fn15880(m, b+4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto p
	}
e:
	Fn15888(m, b+4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = 0
	az = Fn19424(m, l0, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	i = az
c:
	m.G0 = b + 32
	return i
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		B = z
		goto i
	}
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8983411, 187, 8474287)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 57, 114, A, A)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		i = c
		goto c
	}
a:
	return 0
p:
	t = l0 + 572
	if t == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	*(*int32)(unsafe.Add(a, uint32(t))) = at
q:
	d = b + 4
	u = 0
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N == u {
		goto r
	}
	v = N
s:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if au&1 != 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = v + ax
g:
	x = w
u:
	Fn15888(m, b+4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if y == 0 {
		goto b
	}
	if y == 0 {
		goto b
	}
	base.MemoryCopy(m, C, x, y)
	goto b
r:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O == 0 {
		w = u
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		w = u
		goto g
	}
	v = P
	goto s
t:
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = v + av - aw
	goto u
}
func Fn19552(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, r, c, s, g, h, i, t, u, d, b, v, w, j, x int32
	var y, z, A, k, l, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, e, n, o, P, Q, R, S, T, p, U int32
	f = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < f {
		goto e
	}
	c = Fn15855(m, l0, 584, 8983460, 122)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	n = f
g:
	p = n
h:
	U = m.G0
	m.G0 = U + 32
	return p
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn17895(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+316))
	Fn15841(m, Q, 8983460, 83)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15844(m, c+268, 32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15841(m, c, 8983460, 85)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		p = 0
		goto h
	}
a:
	return 0
f:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if h == g {
		goto i
	}
	i = Fn15852(m, h, 8983460, 127)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = i
	if i == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(c)+4))
		o = u
		goto b
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn15839(m, 32, 8973368, 59)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
c:
	e = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e == 0 {
		o = f
		goto b
	}
	n = c
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	x = *(*int32)(unsafe.Add(a, uint32(j)+152))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k == 0 {
		e = b
		goto d
	}
	l = Fn15488(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l != 0 {
		e = b
		goto d
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15843(m, C, D, 8973368, 101)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15843(m, F, G, 8973368, 102)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15843(m, I, J, 8973368, 103)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15487(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15841(m, b, 8973368, 105)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19749(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var al, b, c, H, I, J, K, r, C, L, s, t, i, N, am, O int32
	var j, an, ao, D, k, ap, u, aq, P, ar, as, Q, at, au, R, av int32
	var aw, S, d, g, T, U, V, W, v, E, X, w, x, l, Y, ax int32
	var Z, n, F, o, ay, y, az, aa, aA, aB, ab, aC, aD, ac, aE, aF int32
	var ad, e, h, ae, af, ag, ah, z, G, ai, A, B, p, aj, aG, ak int32
	var q, aH int32
	var f int64
	_ = an
	al = m.G0
	b = al + -64
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	if 65 <= uint32(l2) {
		goto f
	}
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, b, l1, l2)
d:
	D = 0
g:
	k = D + b
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = 54
	aq = ap ^ u
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aq)
	P = k + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	as = ar ^ u
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(as)
	Q = k + 2
	at = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	au = at ^ u
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(au)
	R = k + 3
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aw = av ^ u
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aw)
	S = D + 4
	if S != 64 {
		D = S
		goto g
	}
	d = l0 + 392
	base.MemoryFill(m, l0+408, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(d))) = -1167088121787636991
	g = 64
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = U + 512
	if uint32(V) < uint32(U) {
		goto h
	}
	W = T
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W + 0
	v = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if v != 0 {
		goto j
	}
	x = b
	l = g
k:
	Y = int32(uint32(l) >> 6)
	if Y != 0 {
		goto l
	}
	Z = x
	n = l
m:
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = n
	if n == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+416, Z, n)
b:
	F = 0
n:
	o = F + b
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	y = 106
	az = ay ^ y
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(az)
	aa = o + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aB = aA ^ y
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aB)
	ab = o + 2
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aD = aC ^ y
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aD)
	ac = o + 3
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aF = aE ^ y
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aF)
	ad = F + 4
	if ad != 64 {
		F = ad
		goto n
	}
	e = l0 + 484
	base.MemoryFill(m, l0+500, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(e))) = -1167088121787636991
	h = 64
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = af + 512
	if uint32(ag) < uint32(af) {
		goto o
	}
	ah = ae
p:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ah + 0
	z = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if z != 0 {
		goto q
	}
	B = b
	p = h
r:
	aj = int32(uint32(p) >> 6)
	if aj != 0 {
		goto s
	}
	ak = B
	q = p
t:
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = q
	if q == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+508, ak, q)
c:
	Fn15844(m, b, 64)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	m.G0 = b - -64
	return
f:
	c = l0 + 392
	base.MemoryFill(m, l0+408, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c))) = -1167088121787636991
	if l2 == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = I + l2<<3
	if uint32(J) < uint32(I) {
		goto u
	}
	K = H
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K + int32(uint32(l2)>>29)
	r = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if r != 0 {
		goto w
	}
	t = l1
	i = l2
x:
	N = int32(uint32(i) >> 6)
	if N != 0 {
		goto y
	}
	O = t
	j = i
z:
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = j
	if j == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+416, O, j)
a:
	an = Fn17628(m, b, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
	goto d
u:
	K = H + 1
	goto v
y:
	Fn17626(m, c, t, N)
	a = m.M
	O = t + i&-64
	j = i & 63
	goto z
A:
	if l2 != 0 {
		goto B
	}
C:
	am = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = am + l2
	goto a
w:
	C = l0 + 416
	L = C + r
	if uint32(l2+r|l2) < 64 {
		goto A
	}
	s = 64 - r
	if s != 0 {
		goto D
	}
E:
	Fn17626(m, c, C, 1)
	a = m.M
	base.MemoryFill(m, C, int32(0), int32(68))
	t = l1 + s
	i = l2 - s
	goto x
D:
	base.MemoryCopy(m, L, l1, s)
	goto E
B:
	base.MemoryCopy(m, L, l1, l2)
	goto C
e:
	return
h:
	W = T + 1
	goto i
l:
	Fn17626(m, d, x, Y)
	a = m.M
	Z = x + l&-64
	n = l & 63
	goto m
F:
	base.MemoryCopy(m, X, b, g)
	ax = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ax + g
	goto b
j:
	E = l0 + 416
	X = E + v
	if uint32(g+v|g) < 64 {
		goto F
	}
	w = 64 - v
	if w != 0 {
		goto G
	}
H:
	Fn17626(m, d, E, 1)
	a = m.M
	base.MemoryFill(m, E, int32(0), int32(68))
	x = b + w
	l = g - w
	goto k
G:
	base.MemoryCopy(m, X, b, w)
	goto H
o:
	ah = ae + 1
	goto p
s:
	Fn17626(m, e, B, aj)
	a = m.M
	ak = B + p&-64
	q = p & 63
	goto t
I:
	base.MemoryCopy(m, ai, b, h)
	aG = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aG + h
	goto c
q:
	G = l0 + 508
	ai = G + z
	if uint32(h+z|h) < 64 {
		goto I
	}
	A = 64 - z
	if A != 0 {
		goto J
	}
K:
	Fn17626(m, e, G, 1)
	a = m.M
	base.MemoryFill(m, G, int32(0), int32(68))
	B = b + A
	p = h - A
	goto r
J:
	base.MemoryCopy(m, ai, b, A)
	goto K
}
func Fn19928(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, i, j, p, q, r, f, d, k, l, s, t, u, v, g int32
	var w, e, n, h, x, b int32
	o = m.G0
	c = o - 32
	m.G0 = c
	i = 8397341
	if l0 == 0 {
		b = i
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	switch j - 109 {
	case 0, 9:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto g
	default:
	}
	if j == 186 {
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8891348
	Fn19851(m, 21, 8598610, c+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 190102
	*(*int32)(unsafe.Add(a, uint32(c))) = 8796037
	Fn19851(m, 21, 9005116, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	b = 8796010
a:
	m.G0 = c + 32
	return b
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if r != 0 {
		b = i
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if d == 0 {
		e = f
		goto d
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	l = 514
	if k&l != l {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if s != 1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = t
i:
	if g != 0 {
		b = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	e = w
d:
	switch e - 100 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if e != 516 {
		goto l
	}
	b = 9086583
	goto a
b:
	return 0
f:
	if int32(1)<<(uint(h)%32)&21037060 != 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[130])))
	b = x
	goto a
h:
	h = 0
	goto f
e:
	if k&1 != 0 {
		e = f
		goto d
	}
	u = Fn19870(m, d, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	g = u
	goto i
l:
	n = e & 255
	if uint32(n) <= 28 {
		h = n
		goto f
	}
	b = 8589549
	goto a
k:
	b = 8838729
	goto a
j:
	b = 8838418
	goto a
m:
	b = 8589549
	goto a
}
func Fn20051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, v, j, k, w, l, n, x, y, o, h, z, e, p, q, A int32
	var r, s, B, C, t, i, D, c, E, F, G, d, H, f, I, J int32
	var g, K, u, L int32
	b = l3
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if v != 0 {
		goto f
	}
g:
	if b < 0 {
		goto h
	}
	if b == 0 {
		goto i
	}
	if l2 != 0 {
		d = b
		goto c
	}
	g = 0
b:
	K = 249
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g
a:
	return
f:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(j)
	goto g
d:
	if b == -12 {
		goto a
	}
	Fn20064(m, u, b, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if w != 0 {
		u = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	n = l1 - l
	x = base.I32_div_u_s(n, int32(20))
	if n < 0 {
		goto j
	}
	o = x
k:
	h = l + o*20
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if z != 0 {
		goto l
	}
	c = h
m:
	if b == -3 {
		goto n
	}
	if l2 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	if b != -12 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = F + 1
	return
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	o = y - 1
	goto k
l:
	e = h
o:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if A != 0 {
		u = q
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	s = e - r
	B = base.I32_div_u_s(s, int32(20))
	if s < 0 {
		goto p
	}
	t = B
q:
	i = r + t*20
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if D != 0 {
		e = i
		goto o
	}
	c = i
	goto m
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	t = C - 1
	goto q
n:
	E = 253
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	return
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn19876(m, H, base.I64_extend_i32_u(d+1))
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	if f == 0 {
		goto r
	}
	if d != 0 {
		goto s
	}
t:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d))) = uint8(J)
	g = f
	goto b
u:
	G = Fn27955(m, l2)
	a = m.M
	d = G & 1073741823
	goto c
i:
	if l2 != 0 {
		goto u
	}
	g = 0
	goto b
e:
	return
r:
	g = 0
	goto b
s:
	base.MemoryCopy(m, f, l2, d)
	goto t
}
func Fn20075(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var h, n, d, i, o, b, j, e, p, c, k, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, l, I, f int32
	var J, K, g int32
	_, _ = C, E
	h = 0
	n = m.G0
	d = n - 32
	m.G0 = d
	if l0 == h {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = 0
	e = Fn20053(m, l0, l1, d+28)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto h
	}
	l = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if I == l {
		g = h
		goto c
	}
	f = l
b:
	J = Fn19916(m, b, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = J
c:
	m.G0 = d + 32
	return g
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 106499
	*(*int32)(unsafe.Add(a, uint32(d))) = 8796037
	i = 21
	Fn19851(m, i, 9005116, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = i
		goto c
	}
a:
	return 0
g:
	f = 4
	goto b
h:
	c = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	if c != 0 {
		goto i
	}
	k = 0
j:
	Fn19930(m, b, e, k, d+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		f = e
		goto b
	}
	if b == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(r) <= uint32(c) {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(s) <= uint32(c) {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(u) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
	f = e
	goto b
i:
	k = 8580213
	goto j
d:
	y = *(*int32)(unsafe.Add(a, _consts[131]))
	if y != 0 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = e
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if w == 0 {
		goto d
	}
	Fn19856(m, b, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = e
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	f = e
	goto b
l:
	z = *(*int32)(unsafe.Add(a, _consts[133]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 25702016
	D = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = D - A
	E = 25702052
	F = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = F - 1
	goto m
}
func Fn20223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	_, _, _, _ = p, r, G, I
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if c == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if b == 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(d) <= uint32(b) {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(e) <= uint32(b) {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(g) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(v) <= uint32(l1) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(w) <= uint32(l1) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(y) {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[131]))
	if k != 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if i == 0 {
		goto c
	}
	Fn19856(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
a:
	return
h:
	l = *(*int32)(unsafe.Add(a, _consts[133]))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 25702016
	q = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = q - n
	r = 25702052
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = s - 1
	goto i
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if A != 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, _consts[131]))
	if C != 0 {
		goto k
	}
l:
	K = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[K].(func(*base.Module, int32))(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
j:
	Fn19856(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
k:
	D = *(*int32)(unsafe.Add(a, _consts[133]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 25702016
	H = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = H - E
	I = 25702052
	J = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = J - 1
	goto l
}
func Fn20288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, d, h, s, i, j, t, u, v, w, k, x, y, l, z int32
	var n, A, f, B, C, D, c, E, e, F, G, H, o, I, p, J int32
	var q, K, g int32
	r = m.G0
	b = r - 32
	m.G0 = b
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if 19 <= d {
		goto c
	}
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(i)
	j = 1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	*(*uint16)(unsafe.Add(a, uint32(l0+d<<(uint(j)%32)+72))) = uint16(t)
	u = d + j
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	w = v & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(w)
	k = l0 + 120
	x = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(k+d<<2))) = x
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(i)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = l0 + 116
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	n = Fn20295(m, y, l1, l, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	p = n
e:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	q = J - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(q)
	K = *(*int32)(unsafe.Add(a, uint32(k+base.I32_extend8_s(q)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = K
	g = p
b:
	m.G0 = b + 32
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 78686
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	h = 11
	Fn19851(m, h, 9005116, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		g = h
		goto b
	}
a:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	if B != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(f)+72))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if E&32 != 0 {
		goto h
	}
	Fn19910(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78700
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	o = 11
	Fn19851(m, o, 9005116, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = o
	goto e
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if C == D {
		g = 0
		goto b
	}
	goto g
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = G - 1
	goto i
}
func Fn20488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, H, b, p, j, q, r, s, t, u, c, v, f, k, w, d int32
	var I, J, x, K, y, L, N, O, g, P, Q, h, z, A, R, B int32
	var C, S, T, l, D, n, o, E, F, G, i int32
	_ = N
	e = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	if l1 == e {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = p & -134254609
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14107
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14108
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = p & 134254608
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < t {
		goto c
	}
	F = j
	G = s
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F | G
	i = e
a:
	m.G0 = b + 32
	return i
b:
	i = e
	goto a
c:
	u = t
	c = r
	v = j
	f = s
	k = l1 + 8
	w = e
e:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d != 0 {
		goto f
	}
	l = u
	D = c
	n = v
	o = f
g:
	E = w + 1
	if E < l {
		u = l
		c = D
		v = n
		f = o
		k = k + 16
		w = E
		goto e
	}
	F = n
	G = o
	goto d
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)+228))
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	x = I + J
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = x
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(K)+132))
	if y < x {
		goto h
	}
	N = Fn20461(m, b+4, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(g)+228))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+228)) = P - Q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = h & 134254608
	if z == 0 {
		goto j
	}
	A = h & -134254609
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R | h&32784
	B = A
	C = f | z
k:
	S = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 < S {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = T
	D = g
	n = B
	o = C
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn19917(m, c, 9242617, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		i = 1
		goto a
	}
i:
	return 0
j:
	B = h
	C = f
	goto k
l:
	i = 1
	goto a
}
func Fn20495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, d, h, i, b, j, c, k, l, n, o, p, e, f, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	_, _, _ = r, E, G
	g = m.G0
	d = g - 80
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h != 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if i != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l2
	c = Fn19933(m, b, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	p = o + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(p)
	e = l0 + 208
	f = 76
	base.MemoryCopy(m, d, e, f)
	base.MemoryFill(m, e, int32(0), f)
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q | 2
	r = Fn20081(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	t = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(t) <= uint32(c) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(u) <= uint32(c) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(w) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
c:
	base.MemoryCopy(m, e, d, int32(76))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	L = K - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(L)
b:
	m.G0 = d + 80
	return
a:
	return
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if l == 0 {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n + 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 18
	goto h
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if y != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, _consts[131]))
	if A != 0 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[I].(func(*base.Module, int32))(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto c
i:
	Fn19856(m, b, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
j:
	B = *(*int32)(unsafe.Add(a, _consts[133]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25702016
	F = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = F - C
	G = 25702052
	H = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = H - 1
	goto k
}
func Fn20603(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, i, p, q, r, s, t, u, v, d, j, w, k, l, x int32
	var c, y, f, z, A, B, C, e, n, g, D, E, F, G, H, I int32
	var h, J int32
	_ = A
	o = m.G0
	b = o - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		goto d
	}
	d = i
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if j == 0 {
		goto f
	}
	l = j - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(l)
	x = *(*int32)(unsafe.Add(a, uint32(l0+l&255<<2)+136))
	c = x
g:
	if l1 <= 1 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(d)+108))
	z = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if z <= f {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = f + 1
	C = *(*int32)(unsafe.Add(a, uint32(d)+104))
	e = C + f*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = 146
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if n != 0 {
		goto l
	}
	g = l0
m:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(g)+27)))
	E = D | 2
	*(*uint16)(unsafe.Add(a, uint32(g)+27)) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G+l2<<4)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	Fn20495(m, l0, 8952682, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(h) {
		goto b
	}
	J = h + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0+h<<2)+136)) = c
b:
	m.G0 = b + 16
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+80)))
	if r&8 != 0 {
		goto c
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	t = s | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(t)
c:
	u = Fn20048(m, l0)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		d = u
		goto e
	}
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = w + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k
	c = k
	goto g
h:
	Fn19917(m, l0, 9001459, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
j:
	A = Fn20060(m, d, 146, l1, c, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto k
l:
	g = n
	goto m
}
func Fn20752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, h, k, z, l, n, c, A, B, d, C, D, o, E, p int32
	var e, f, F, q, i, g, G, r, j, H, I, J, s, t, K, L int32
	var N, O, u, P, v, w, Q, x int32
	_ = L
	y = m.G0
	b = y - 32
	m.G0 = b
	h = l3
f:
	k = l0 + 8 + h*48
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if l != 0 {
		goto g
	}
h:
	w = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w < Q {
		h = w
		goto f
	}
	x = 0
i:
	m.G0 = b + 32
	return x
g:
	n = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = l
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if A == 0 {
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if B == 0 {
		goto b
	}
	d = 0
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C+d<<1))))
	if D != 65534 {
		goto a
	}
	o = d << 4
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	p = *(*int32)(unsafe.Add(a, uint32(o+E)+8))
	e = 0
	if l2 == e {
		i = e
		goto c
	}
	f = l2
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if F&32 == 0 {
		i = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != 0 {
		f = q
		goto l
	}
	i = 0
c:
	if p == 0 {
		j = e
		goto d
	}
	g = p
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if G&32 == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if r != 0 {
		g = r
		goto m
	}
	j = e
d:
	H = Fn20651(m, 0, i, j, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	if H != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	s = *(*int32)(unsafe.Add(a, uint32(J+o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14044
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14045
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(K)
	if s == t {
		goto a
	}
	L = Fn20461(m, b+4, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -2
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	x = 1
	goto i
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v != 0 {
		c = v
		goto j
	}
	goto h
a:
	u = d + 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if uint32(u) < uint32(P) {
		d = u
		goto k
	}
	goto b
n:
	j = g
	goto d
e:
	return 0
}
func Fn20830(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var t, b, i, j, k, l, n, o, p, q, r int32
	var s int64
	var c, d, u, v, w, x, y, e, f, z, A, B, C, D, g, h float64
	var E, F, G, H, I float64
	t = m.G0
	b = t - 32
	if uint64(l1-4503599627370496) <= 18437736874454810624 {
		s = base.I64_rem_s(l1, int64(16384))
		c = base.F64_convert_i64_s(l1 - s)
		*(*float64)(unsafe.Add(a, uint32(b)+24)) = c
		d = *(*float64)(unsafe.Add(a, uint32(l0)))
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(d, c)
		i = base.F64_gt(base.F64_abs(d), base.F64_abs(c))
		if i != 0 {
			j = b + 16
		} else {
			j = b + 24
		}
		u = *(*float64)(unsafe.Add(a, uint32(j)))
		v = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		if i != 0 {
			k = b + 24
		} else {
			k = b + 16
		}
		w = *(*float64)(unsafe.Add(a, uint32(k)))
		x = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(v, base.F64_add(w, base.F64_sub(u, x)))
		y = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = y
		e = base.F64_convert_i64_s(s)
		*(*float64)(unsafe.Add(a, uint32(b)+24)) = e
		f = *(*float64)(unsafe.Add(a, uint32(l0)))
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = f
		*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(f, e)
		l = base.F64_gt(base.F64_abs(f), base.F64_abs(e))
		if l != 0 {
			n = b + 16
		} else {
			n = b + 24
		}
		z = *(*float64)(unsafe.Add(a, uint32(n)))
		A = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		if l != 0 {
			o = b + 24
		} else {
			o = b + 16
		}
		B = *(*float64)(unsafe.Add(a, uint32(o)))
		C = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(A, base.F64_add(B, base.F64_sub(z, C)))
		D = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = D
		return
	}
	g = base.F64_convert_i64_s(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(h, g)
	p = base.F64_gt(base.F64_abs(h), base.F64_abs(g))
	if p != 0 {
		q = b + 16
	} else {
		q = b + 24
	}
	E = *(*float64)(unsafe.Add(a, uint32(q)))
	F = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if p != 0 {
		r = b + 24
	} else {
		r = b + 16
	}
	G = *(*float64)(unsafe.Add(a, uint32(r)))
	H = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(F, base.F64_add(G, base.F64_sub(E, H)))
	I = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = I
	return
}
func Fn20872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, e, n, o, u, v, w, x, h, b, j, y, z, p, f, A int32
	var B, C, D, q, E, F, G, g, r, H, I, s, k, J, d, K int32
	var t, L, N, c int64
	var l float64
	_, _ = D, F
	i = 0
	t = 0
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == i {
		h = i
		goto c
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	o = 514
	if n&o != o {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if u != 1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = v
c:
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if j&36 != 0 {
		goto f
	}
	if j&8 != 0 {
		goto g
	}
	if j&18 == 0 {
		c = t
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == 0 {
		c = t
		goto a
	}
	z = m.G0
	p = 16
	f = z - p
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	D = Fn20042(m, A, f+8, B, C)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + p
	c = N
a:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = Fn19921(m, E, h, -1, q, -1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	g = base.I32_wrap_i64(c)
	if g != 0 {
		goto h
	}
	r = -1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if I&1 != 0 {
		goto j
	}
k:
	return
d:
	if n&1 != 0 {
		h = i
		goto c
	}
	w = Fn19870(m, e, 1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		h = w
		goto c
	}
e:
	return
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	c = L
	goto a
g:
	l = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(l, float64(-9.223372036854775e+18)) != 0 {
		goto l
	}
	if base.F64_gt(l, float64(9.223372036854775e+18)) != 0 {
		goto m
	}
	c = base.I64_trunc_sat_f64_s(l)
	goto a
l:
	c = int64(-9223372036854775807 - 1)
	goto a
m:
	c = 9223372036854775807
	goto a
h:
	r = g
	goto i
j:
	switch g - 100 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if g == 516 {
		d = 9086583
		goto b
	}
	s = 8589549
	k = g & 255
	if 28 < uint32(k) {
		d = s
		goto b
	}
	if int32(1)<<(uint(k)%32)&21037060 != 0 {
		d = s
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[130])))
	d = J
b:
	Fn19995(m, l0, d, -1, 1, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	goto k
o:
	d = 8838729
	goto b
n:
	d = 8838418
	goto b
}
func Fn20986(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, t, h, d, u, i, v, c, w, b, j, k, l, n, e int32
	var o, f, x, y, z, A, B, C, D, E, F, G, H, g, p, I int32
	var J, K, L, N, O, P, Q, R, S, T, q, U int32
	var V, W int64
	_, _, _, _ = B, D, N, P
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if h == 0 {
		goto b
	}
	d = h
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if l0 != u {
		goto f
	}
	q = 0
g:
	U = m.G0
	m.G0 = U + 32
	return q
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(v)+4))
	V = Fn21057(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(c)+96))
	if V == W {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if b == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j - k
	if j <= k {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
c:
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	q = T
	goto g
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i != 0 {
		d = i
		goto e
	}
	goto b
a:
	return 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < l {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, _consts[131]))
	if I != 0 {
		goto l
	}
m:
	R = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[R].(func(*base.Module, int32))(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto i
j:
	n = 0
	e = b + 40
	o = l
n:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto o
	}
	g = o
p:
	p = n + 1
	if p < g {
		n = p
		e = e + 12
		o = g
		goto n
	}
	goto k
o:
	x = *(*int32)(unsafe.Add(a, _consts[131]))
	if x != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[F].(func(*base.Module, int32))(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = H
	goto p
q:
	y = *(*int32)(unsafe.Add(a, _consts[133]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 25702016
	C = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = C - z
	D = 25702052
	E = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = E - 1
	goto r
l:
	J = *(*int32)(unsafe.Add(a, _consts[133]))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 25702016
	O = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = O - K
	P = 25702052
	Q = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = Q - 1
	goto m
}
func Fn21074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, y, z, l, n, A, B, C, D, E, F, G, H, I, J int32
	var K, L, o, p, c, q, r, f, N, O, s, g, t, h, i, d int32
	var u, P, Q, v, e, R, S, w, j, x int32
	_, _ = G, I
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 3 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y != k {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	l = z << 2
	if l != 0 {
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A + B
	C = *(*int32)(unsafe.Add(a, _consts[131]))
	if C != 0 {
		goto e
	}
f:
	K = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[K].(func(*base.Module, int32))(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o <= b {
		goto b
	}
	c = o
h:
	q = 1
	r = b + q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if (c-b)&q != 0 {
		goto i
	}
	t = f
	h = b
j:
	if c == r {
		goto b
	}
	i = t
	d = h<<2 + l0 + 44
	u = c - h
k:
	P = *(*int32)(unsafe.Add(a, uint32(d-4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = Q + 1
	if v < i {
		goto l
	}
	e = v
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = S + 1
	if w < e {
		goto n
	}
	j = w
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	x = u - 2
	if x != 0 {
		i = j
		d = d + 8
		u = x
		goto k
	}
b:
	return
a:
	p = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(l0+b<<2+40))) = l1
	c = p
	goto h
c:
	n = 40
	base.MemoryCopy(m, l0+b<<2+n, l1+n, l)
	goto d
e:
	D = *(*int32)(unsafe.Add(a, _consts[133]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 25702016
		H = *(*int32)(unsafe.Add(a, _consts[134]))
		*(*int32)(unsafe.Add(a, _consts[134])) = H - E
		I = 25702052
		J = *(*int32)(unsafe.Add(a, _consts[135]))
		*(*int32)(unsafe.Add(a, _consts[135])) = J - 1
		goto f
	}
g:
	return
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0+40+b<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = O + 1
	if s < f {
		goto p
	}
	g = s
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	t = g
	h = r
	goto j
p:
	g = f
	goto q
l:
	e = i
	goto m
n:
	j = e
	goto o
}
func Fn21086(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, h, X, c, Y, Z, aa, v, w, x, k, y, ab, z, l, ac int32
	var ad, ae, b, A, n, B, C, D, d, o, E, F, G, p, H, f int32
	var I, i, J, q, K, L, r, j, N, O, P, Q, R, S, af, T int32
	var e, ag, s, t, u, U, V, ah, g int32
	W = m.G0
	h = W - 16
	m.G0 = h
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if X == 0 {
		goto e
	}
f:
	m.G0 = h + 16
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	if Z == 1 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	b = ae + c
	A = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	n = A & 255
	if 0 <= A {
		goto h
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	C = B & 255
	if 0 <= B {
		goto i
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if 0 <= D {
		goto j
	}
	d = h + 8
	o = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= o {
		goto k
	}
	E = 255
	F = o & E
	G = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	p = G & E
	if 0 <= G {
		goto l
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	f = (H&127 | F<<14) & 2080895
	if 0 <= H {
		goto m
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	i = (p<<14 | I&127) & 2080895
	if 0 <= I {
		goto n
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	q = J | f<<14
	K = base.I32_extend8_s(J)
	if 0 <= K {
		goto o
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	r = L&255 | i<<14
	j = i | f<<7
	if 0 <= L {
		goto p
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	O = N&255 | q<<14
	if 0 <= N {
		goto q
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	R = Q&255 | r<<14
	S = O & 2080895
	if 0 <= Q {
		goto r
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	T = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(R<<8&532709120|(af|S<<(uint(T)%32))) | base.I64_extend_i32_u(int32(uint32(K)>>3)&T|j<<4)<<32
	e = 9
a:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = e
	t = ag & 2147483647
c:
	u = t
	U = s + c
s:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = int32(uint32(u) >> (uint(V) % 32))
	ah = u & V
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(ah)
	g = U
b:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_s(g)
	goto f
g:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if v < x {
		goto t
	}
	k = x
u:
	if k <= c {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y+c))))
	if ab != 0 {
		goto w
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(z)
	l = c + z
	if k <= l {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+y))))
	if ac != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	g = c + 2
	goto b
t:
	k = v
	goto u
v:
	g = c
	goto b
w:
	g = c
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 0
	g = l
	goto b
h:
	u = n
	U = c + 1
	goto s
i:
	s = 2
	t = n<<7&16256 | C
	goto c
j:
	s = 3
	t = C<<7&16256 | n<<14&2080768 | D
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(o) & 255
	e = 1
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(F<<7&16256 | p)
	e = 2
	goto a
m:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(f | p<<7&16256)
	e = 3
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(i | f<<7)
	e = 4
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(q|i<<7) | base.I64_extend_i32_u(int32(uint32(f)>>18))<<32
	e = 5
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(r|q<<7&266354560) | base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
	e = 6
	goto a
q:
	P = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(O&-266354561|r<<(uint(P)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(j)>>11))<<32
	e = P
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(R&-266354561|S<<7) | base.I64_extend_i32_u(int32(uint32(j)>>4))<<32
	e = 8
	goto a
}
func Fn21188(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var t, i, u, j, d, e, C, k, l, n, o, D, v, w, E, a int32
	var x, p, y, q, f, g, F, c, r, s, G, z, H, A, B, h int32
	_, _ = C, F
	if l0 <= 127 {
		goto c
	}
	if uint32(l0) <= 65535 {
		goto d
	}
	A = 40
	if uint32(l0-66560) < uint32(A) {
		goto e
	}
	B = l0
f:
	h = B
a:
	return h
c:
	if uint32(l0-65) < 26 {
		goto g
	}
	t = l0
h:
	return t
g:
	t = l0 | 32
	goto h
d:
	i = 0
	u = -1
	j = 162
i:
	d = int32(uint32(i+j) >> 1)
	e = int32(*(*uint16)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[136]))))
	C = base.B2i32(uint32(l0) < uint32(e))
	if uint32(l0) < uint32(e) {
		goto j
	}
	k = d
k:
	if uint32(l0) < uint32(e) {
		goto l
	}
	l = j
m:
	if uint32(l0) < uint32(e) {
		goto n
	}
	n = d + 1
o:
	if n <= l {
		i = n
		u = k
		j = l
		goto i
	}
	o = k << 2
	D = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[137]))))
	v = int32(*(*uint16)(unsafe.Add(b, uint32(o)+uint32(_consts[136]))))
	if uint32(D+v) <= uint32(l0) {
		a = l0
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[138]))))
	if w&(l0^v)&1 != 0 {
		a = l0
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(w&254)+uint32(_consts[139]))))
	a = (E + l0) & 65535
b:
	if l1 == 0 {
		h = a
		goto a
	}
	x = 0
	p = 125
	y = x
	q = x
p:
	f = base.I32_div_s(p+q, int32(2))
	g = int32(*(*uint16)(unsafe.Add(b, uint32(f<<1)+uint32(_consts[140]))))
	F = base.B2i32(uint32(a<<3|7) < uint32(g))
	if uint32(a<<3|7) < uint32(g) {
		goto q
	}
	c = f
r:
	if uint32(a<<3|7) < uint32(g) {
		goto s
	}
	r = p
t:
	if uint32(a<<3|7) < uint32(g) {
		goto u
	}
	s = f + 1
v:
	if s <= r {
		p = r
		y = c
		q = s
		goto p
	}
	if l1 != 2 {
		goto w
	}
x:
	z = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[140]))))
	if uint32(int32(uint32(z)>>3)+z&7) < uint32(a) {
		h = a
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[141]))))
	return H & 127
j:
	k = u
	goto k
l:
	l = d - 1
	goto m
n:
	n = i
	goto o
q:
	c = y
	goto r
s:
	r = f - 1
	goto t
u:
	s = q
	goto v
w:
	G = int32(*(*int8)(unsafe.Add(b, uint32(c)+uint32(_consts[141]))))
	if G < 0 {
		h = a
		goto a
	}
	goto x
e:
	B = l0 + A
	goto f
}
func Fn21551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, c, f, n, o, p, q, g, r, h, s, t, u, d, v, w int32
	var j, x, y, e, z, k, A, B, i, C, D, b int32
	l = m.G0
	c = l - 32
	m.G0 = c
	if l2&1 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = Fn21549(m, l0, g+16, r, l3, l4, c+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if h != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if w == 8 {
		goto g
	}
	i = 0
	if l2&128 == i {
		b = i
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if C&1 != 0 {
		b = i
		goto a
	}
	Fn21447(m, l0, 8759357, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = 18
a:
	m.G0 = c + 32
	return b
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	b = p
	goto a
h:
	b = 23
	goto a
b:
	return 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(g)+28))
	switch t - 1 {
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
	default:
		d = 9085515
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	Fn21447(m, l0, 8761931, c+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = h
	goto a
m:
	d = 8397355
	goto c
l:
	d = 8881094
	goto c
k:
	d = 8881121
	goto c
j:
	d = 8869297
	goto c
i:
	d = 8617462
	goto c
n:
	Fn21447(m, l0, 8701053, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = h
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	y = x | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(y)
	e = 0
	if l0 == e {
		b = e
		goto a
	}
	if j == l4 {
		b = e
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if z&8 == 0 {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto o
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4 - j
	Fn21450(m, l0, 8540002, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = e
	goto a
o:
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if A <= 0 {
		b = e
		goto a
	}
	goto d
	goto d
}
func Fn21739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, h, r, d, s, i, t, c, e, u, g, v, j, w, x int32
	var y, z, A, k, B, C, D, E, l, F, G, H, I, n, o, p int32
	var J, K, b int32
	q = m.G0
	f = q - 16
	m.G0 = f
	h = 2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn21941(m, r, 8673079)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	i = Fn21473(m, l0, 8394622)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if d == 0 {
		b = h
		goto a
	}
	if i == 0 {
		b = h
		goto a
	}
	c = 0
	e = Fn21716(m, l0, d, c, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+152)))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(base.B2i32(g == 0))
	if e != 0 {
		goto d
	}
	if g != 0 {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if z != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(k)+440))
	*(*int32)(unsafe.Add(a, uint32(k)+440)) = B | 64
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+155)))
	D = C | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+155)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if E&8 == 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if l != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[142]))
	if H <= 0 {
		b = c
		goto a
	}
h:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+152)))
	n = I
	o = 9189421
	p = 0
i:
	J = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	Fn21459(m, l0, o, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	b = p
a:
	m.G0 = f + 16
	return b
b:
	return 0
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if v&8 == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if j != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, _consts[142]))
	if 0 < y {
		goto c
	}
	b = e
	goto a
j:
	b = e
	goto a
c:
	n = g
	o = 8925840
	p = e
	goto i
k:
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if w <= 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, _consts[142]))
	if 0 < x {
		goto c
	}
	b = e
	goto a
l:
	b = e
	goto a
e:
	Fn21895(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto f
g:
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if F <= 0 {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[142]))
	if 0 < G {
		goto h
	}
	b = c
	goto a
}
func Fn21965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, w, o, x, y, z, A, B, g, C, D, E, p, F, G int32
	var h, H, c, i, I, J, q, K, L, f, N, O, r, P, e, j int32
	var s, k, t, l, Q, R, u, n, S, T, U, V, W, d int32
	v = m.G0
	b = v - 32
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if w&8 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if o != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[144]))
	if z <= 0 {
		goto b
	}
f:
	Fn21457(m, l0, 8739152, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1035)))
	if B&16 != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	p = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = Fn21941(m, G, 8673060)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	c = C + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = base.B2i32(uint32(J) <= uint32(I))
j:
	if q != 0 {
		goto d
	}
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	if K&1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	f = Fn21956(m, h+8, l0, c, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f != 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = base.B2i32(uint32(R) <= uint32(Q))
n:
	if u == 0 {
		goto k
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
c:
	m.G0 = b + 32
	return d
e:
	x = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if x <= 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[144]))
	if 0 < y {
		goto f
	}
	goto b
a:
	return 0
h:
	Fn21447(m, l0, 8608669, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = 2
	goto c
g:
	d = 23
	goto c
i:
	q = 1
	goto j
l:
	if f == 81 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn21447(m, l0, 8954753, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	d = f
	goto c
p:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = r
	k = P
	e = j
	s = k
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if t != 0 {
		j = t
		k = e
		e = j
		s = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto q
m:
	u = 1
	goto n
o:
	d = 23
	goto c
}
func Fn22226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, w, b, i, x, y, z, f, j, A, B, C, D, k, l, E int32
	var n, F, G, o, H, I, p, g, J, q, r, s, K, c, L, N int32
	var O, P, Q, t, u, v, h, R, S, T, d int32
	_ = A
	e = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	i = 3
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if x != i {
		goto f
	}
	f = 8
	j = i
g:
	if j != l2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f & 255 * 16843009
	Fn22187(m, l0, b+12, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	l = 768
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if E&32 != 0 {
		goto i
	}
	n = base.B2i32(k&2048 == 0)
j:
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	G = Fn13275(m, F, b+12, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = G
d:
	o = 0
	H = Fn22194(m, l0, o, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		d = e
		goto b
	}
	if l2 == 0 {
		goto e
	}
	p = l2
	g = b + 12
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = 255
	if uint32((J-1)&q) < uint32(f&q) {
		goto l
	}
	Fn22175(m, l0, 8891348)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = e
b:
	m.G0 = b + 16
	return d
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+443)))
	f = y
	j = z
	goto g
h:
	A = Fn22194(m, l0, l2, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn22175(m, l0, 8736994)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		d = e
		goto b
	}
a:
	return 0
i:
	n = base.B2i32(k&l != l)
	goto j
e:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if L&2 != 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+571)) = uint8(c)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	t = Q
	u = c
	v = c
n:
	*(*uint8)(unsafe.Add(a, uint32(l0)+572)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(l0)+570)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(l0)+569)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(l0)+568)) = uint8(c)
	h = l0 + 568
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+112)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T | 2
c:
	d = 3
	goto b
l:
	r = 1
	s = p - r
	if s != 0 {
		p = s
		g = g + r
		goto k
	}
	goto e
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	t = N
	u = O
	v = P
	goto n
}
func Fn22269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, d, t, u, e, v, w, x, f, g, y, z, A, B, C int32
	var h, D, E, c, F, G, H, I, i, J, K, L, j, N, O, P int32
	var k, l, Q, R, S, T, U, V, n, o, p, q, W, r, X int32
	s = m.G0
	b = s - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if u != 0 {
		goto c
	}
	if d == 8 {
		goto b
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 15
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 101 {
		goto e
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(C) <= uint32(B) {
		goto g
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if J != 0 {
		goto k
	}
l:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	N = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	k = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if k == j {
		goto m
	}
	n = k
n:
	o = 1
	p = O - N
	if uint32(o) < uint32(p) {
		goto o
	}
	q = p
p:
	m.T0[n].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, b+12, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = r + X
	m.G0 = b + 16
	return r
c:
	if uint32(d-9) < 4294967289 {
		goto d
	}
	goto b
a:
	return 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 20
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 123
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.T0[D].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[K].(func(*base.Module, int32))(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto l
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 15
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	m.T0[S].(func(*base.Module, int32))(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	n = V
	goto n
o:
	q = o
	goto p
}
func Fn22359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, j, F, d, o, p, e, q, k, r, l, G, c, s, t, u int32
	var v, w, f, b, x, g, y, H, h, I, z, J, K, A, L, i int32
	var N, O, P, B, Q, C, n, R, D, S, T, U int32
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = E - j
	F = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	d = l5 - 1
	if d == 0 {
	} else {
		o = d & 3
		if o != 0 {
			p = l4
			e = 0
			q = j
			for {
				k = 1
				r = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e+k))))
				l = p + 4
				G = int32(*(*uint8)(unsafe.Add(a, uint32(l2+e+k))))
				*(*int32)(unsafe.Add(a, uint32(l))) = G - q
				c = e + k
				if o != c {
					p = l
					e = c
					q = r
					continue
				}
				break
				break
			}
			s = l2 + c
			t = l3 + c
			u = l
			v = r
			w = d - c
		} else {
			s = l2
			t = l3
			u = l4
			v = j
			w = d
		}
		if uint32(l5-2) < 3 {
		} else {
			f = 0
			b = u + 16
			x = v
			for {
				g = t + f
				y = 1
				H = int32(*(*uint8)(unsafe.Add(a, uint32(g+y))))
				h = s + f
				I = int32(*(*uint8)(unsafe.Add(a, uint32(h+y))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = I - x
				z = 2
				J = int32(*(*uint8)(unsafe.Add(a, uint32(g+z))))
				K = int32(*(*uint8)(unsafe.Add(a, uint32(h+z))))
				*(*int32)(unsafe.Add(a, uint32(b-8))) = K - H
				A = 3
				L = int32(*(*uint8)(unsafe.Add(a, uint32(g+A))))
				i = 4
				N = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
				*(*int32)(unsafe.Add(a, uint32(b-i))) = N - J
				O = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
				P = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
				*(*int32)(unsafe.Add(a, uint32(b))) = P - L
				B = f + i
				if w != B {
					f = B
					b = b + 16
					x = O
					continue
				}
				break
				break
			}
		}
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if Q == 0 {
	} else {
		C = F + l1<<2
		n = C + 52
		R = *(*int32)(unsafe.Add(a, uint32(n)))
		D = R - 1
		*(*int32)(unsafe.Add(a, uint32(n))) = D
		if D != 0 {
		} else {
			S = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			T = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			U = base.I32_div_u_s(S, T)
			*(*int32)(unsafe.Add(a, uint32(n))) = U
			*(*int32)(unsafe.Add(a, uint32(C+12))) = 15010
		}
	}
	return
}
func Fn22370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, k, I, c, p, q, d, r, s, l, n, J, t, u, e, v int32
	var w, x, y, z, f, b, A, B, g, C, K, h, i, L, j, N int32
	var D, O, P, Q, R, S, E, T, F, o, U, G, V, W, X int32
	H = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = H - k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = l5 - 1
	if c == 0 {
	} else {
		p = c & 3
		if p != 0 {
			q = l4
			d = 0
			r = k
			s = c
			for {
				l = q + 4
				n = 2
				J = int32(*(*int16)(unsafe.Add(a, uint32(l2+d+n))))
				*(*int32)(unsafe.Add(a, uint32(l))) = J - r
				t = s - 1
				u = int32(*(*int16)(unsafe.Add(a, uint32(l3+d+n))))
				e = d + n
				if e != p<<1 {
					q = l
					d = e
					r = u
					s = t
					continue
				}
				break
				break
			}
			v = l2 + e
			w = l3 + e
			x = l
			y = u
			z = t
		} else {
			v = l2
			w = l3
			x = l4
			y = k
			z = c
		}
		if uint32(l5-2) < 3 {
		} else {
			f = 0
			b = x + 16
			A = y
			B = z
			for {
				g = v + f
				C = 2
				K = int32(*(*int16)(unsafe.Add(a, uint32(g+C))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = K - A
				h = 8
				i = 4
				L = int32(*(*int16)(unsafe.Add(a, uint32(g+i))))
				j = w + f
				N = int32(*(*int16)(unsafe.Add(a, uint32(j+C))))
				*(*int32)(unsafe.Add(a, uint32(b-h))) = L - N
				D = 6
				O = int32(*(*int16)(unsafe.Add(a, uint32(g+D))))
				P = int32(*(*int16)(unsafe.Add(a, uint32(j+i))))
				*(*int32)(unsafe.Add(a, uint32(b-i))) = O - P
				Q = int32(*(*int16)(unsafe.Add(a, uint32(g+h))))
				R = int32(*(*int16)(unsafe.Add(a, uint32(j+D))))
				*(*int32)(unsafe.Add(a, uint32(b))) = Q - R
				S = int32(*(*int16)(unsafe.Add(a, uint32(j+h))))
				E = B - i
				if E != 0 {
					f = f + h
					b = b + 16
					A = S
					B = E
					continue
				}
				break
				break
			}
		}
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if T == 0 {
	} else {
		F = I + l1<<2
		o = F + 52
		U = *(*int32)(unsafe.Add(a, uint32(o)))
		G = U - 1
		*(*int32)(unsafe.Add(a, uint32(o))) = G
		if G != 0 {
		} else {
			V = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			W = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			X = base.I32_div_u_s(V, W)
			*(*int32)(unsafe.Add(a, uint32(o))) = X
			*(*int32)(unsafe.Add(a, uint32(F+12))) = 15021
		}
	}
	return
}
func Fn22380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, k, I, c, p, q, d, r, s, l, n, J, t, u, e, v int32
	var w, x, y, z, f, b, A, B, g, C, K, h, i, L, j, N int32
	var D, O, P, Q, R, S, E, T, F, o, U, G, V, W, X int32
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = H - k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = l5 - 1
	if c == 0 {
	} else {
		p = c & 3
		if p != 0 {
			q = l4
			d = 0
			r = k
			s = c
			for {
				l = q + 4
				n = 2
				J = int32(*(*uint16)(unsafe.Add(a, uint32(l2+d+n))))
				*(*int32)(unsafe.Add(a, uint32(l))) = J - r
				t = s - 1
				u = int32(*(*uint16)(unsafe.Add(a, uint32(l3+d+n))))
				e = d + n
				if e != p<<1 {
					q = l
					d = e
					r = u
					s = t
					continue
				}
				break
				break
			}
			v = l2 + e
			w = l3 + e
			x = l
			y = u
			z = t
		} else {
			v = l2
			w = l3
			x = l4
			y = k
			z = c
		}
		if uint32(l5-2) < 3 {
		} else {
			f = 0
			b = x + 16
			A = y
			B = z
			for {
				g = v + f
				C = 2
				K = int32(*(*uint16)(unsafe.Add(a, uint32(g+C))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = K - A
				h = 8
				i = 4
				L = int32(*(*uint16)(unsafe.Add(a, uint32(g+i))))
				j = w + f
				N = int32(*(*uint16)(unsafe.Add(a, uint32(j+C))))
				*(*int32)(unsafe.Add(a, uint32(b-h))) = L - N
				D = 6
				O = int32(*(*uint16)(unsafe.Add(a, uint32(g+D))))
				P = int32(*(*uint16)(unsafe.Add(a, uint32(j+i))))
				*(*int32)(unsafe.Add(a, uint32(b-i))) = O - P
				Q = int32(*(*uint16)(unsafe.Add(a, uint32(g+h))))
				R = int32(*(*uint16)(unsafe.Add(a, uint32(j+D))))
				*(*int32)(unsafe.Add(a, uint32(b))) = Q - R
				S = int32(*(*uint16)(unsafe.Add(a, uint32(j+h))))
				E = B - i
				if E != 0 {
					f = f + h
					b = b + 16
					A = S
					B = E
					continue
				}
				break
				break
			}
		}
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if T == 0 {
	} else {
		F = I + l1<<2
		o = F + 52
		U = *(*int32)(unsafe.Add(a, uint32(o)))
		G = U - 1
		*(*int32)(unsafe.Add(a, uint32(o))) = G
		if G != 0 {
		} else {
			V = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			W = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			X = base.I32_div_u_s(V, W)
			*(*int32)(unsafe.Add(a, uint32(o))) = X
			*(*int32)(unsafe.Add(a, uint32(F+12))) = 15032
		}
	}
	return
}
func Fn22496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, G, s, f, g, h, t, u, i, c, b, v, w, j, k, x int32
	var l, y, n, o, z, p, A, B, q, d, C, D, r, E, F int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = e & 3
	f = l2
	g = l3
	h = l4
b:
	t = *(*int32)(unsafe.Add(a, uint32(G+f<<2)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	i = 0
	if base.B2i32(uint32(e) < 4) == i {
		goto c
	}
	A = u
	B = i
d:
	q = t + B<<1
	d = A
	C = s
e:
	D = 2
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(d+D))) = uint16(r)
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(r)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	E = C - 1
	if E != 0 {
		q = q + D
		d = d + 6
		C = E
		goto e
	}
f:
	F = 1
	if 2 <= h {
		f = f + F
		g = g + 4
		h = h - F
		goto b
	}
a:
	return
c:
	c = t
	b = u
	v = i
g:
	w = 2
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(b+w))) = uint16(j)
	k = 4
	*(*uint16)(unsafe.Add(a, uint32(b+k))) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(j)
	x = 8
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c+w))))
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(l)
	y = 6
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(l)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+k))))
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+y))))
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+18))) = uint16(o)
	z = b + 24
	p = v + k
	if e&-4 != p {
		c = c + x
		b = z
		v = p
		goto g
	}
	if s == 0 {
		goto f
	}
	A = z
	B = p
	goto d
}
func Fn22498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, G, s, f, g, h, t, u, i, c, b, v, j, k, w, l int32
	var x, y, n, o, z, p, A, B, q, d, C, r, D, E, F int32
	if l4 <= 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = e & 3
	f = l2
	g = l3
	h = l4
b:
	t = *(*int32)(unsafe.Add(a, uint32(G+f<<2)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	i = 0
	if base.B2i32(uint32(e) < 4) == i {
		goto c
	}
	A = u
	B = i
d:
	q = t + B<<1
	d = A
	C = s
e:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(r)
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(d+D))) = uint16(r)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(r)
	E = C - 1
	if E != 0 {
		q = q + D
		d = d + 6
		C = E
		goto e
	}
f:
	F = 1
	if 2 <= h {
		f = f + F
		g = g + 4
		h = h - F
		goto b
	}
a:
	return
c:
	c = t
	b = u
	v = i
g:
	j = 4
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(b+j))) = uint16(k)
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(b+w))) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(k)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c+w))))
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(l)
	x = 8
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(l)
	y = 6
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(l)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+j))))
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+y))))
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+18))) = uint16(o)
	z = b + 24
	p = v + j
	if e&-4 != p {
		c = c + x
		b = z
		v = p
		goto g
	}
	if s == 0 {
		goto f
	}
	A = z
	B = p
	goto d
}
func Fn23257(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, h, L, N, O, P, Q, R, o, p, i, d, q, S, r, T int32
	var s, e, j, t, u, v, w, x, k, U, b, l, y, f, V, W int32
	var n, g, z, X, A int32
	var B, C, D float64
	var c, E, Y, F, Z, G, H, aa, I, ab, J int64
	K = m.G0
	h = K - 16
	m.G0 = h
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if L <= 0 {
		N = *(*int32)(unsafe.Add(a, uint32(l0)+240))
		if N <= l1 {
			O = *(*int32)(unsafe.Add(a, uint32(l0)+152))
			P = int32(*(*int8)(unsafe.Add(a, uint32(l0)+157)))
			Q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+156)))
			R = int32(*(*int16)(unsafe.Add(a, uint32(l0)+158)))
			b = O
			l = Q
			y = P
			f = R
		} else {
			o = l1 - 1721424
			B = base.F64_add(base.F64_mul(base.F64_convert_i32_s(o), float64(4)), float64(1464))
			p = h + 12
			C = base.F64_convert_i32_s(int32(1461))
			D = base.F64_floor(base.F64_div(B, C))
			if p != 0 {
				*(*int32)(unsafe.Add(a, uint32(p))) = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(B), base.F64_mul(D, C)))
			} else {
			}
			i = base.I32_trunc_sat_f64_s(D)
			d = i - 1
			q = 4
			if 0 <= d {
				S = base.I32_div_s(d, q)
				s = S
			} else {
				r = 1
				T = base.I32_div_s(d+r, q)
				s = T - r
			}
			e = o - s + d*-365
			j = i & 3
			if j != 0 {
				t = 23896304
			} else {
				t = 23896272
			}
			if j != 0 {
				u = 2
			} else {
				u = 1
			}
			if j != 0 {
				v = 59
			} else {
				v = 60
			}
			if v <= e {
				w = u
			} else {
				w = 0
			}
			x = base.I32_div_s((e+w)*12+6, int32(367))
			k = 1
			U = int32(*(*int16)(unsafe.Add(a, uint32(t+x<<(uint(k)%32)))))
			b = i
			l = x
			y = e - U + k
			f = e + k
		}
		V = *(*int32)(unsafe.Add(a, uint32(l0)+244))
		if b != V {
			n = f
		} else {
			W = *(*int32)(unsafe.Add(a, uint32(l0)+240))
			if l1 < W {
				n = f
			} else {
				c = base.I64_extend_i32_s(b) - 1
				E = 400
				if 0 <= c {
					Y = base.I64_div_s(c, E)
					G = Y
				} else {
					F = 1
					Z = base.I64_div_s(c+F, E)
					G = Z - F
				}
				H = 100
				if 0 <= c {
					aa = base.I64_div_s(c, H)
					J = aa
				} else {
					I = 1
					ab = base.I64_div_s(c+I, H)
					J = ab - I
				}
				n = f + base.I32_wrap_i64(G-J) + 2
			}
		}
		g = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
		*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
		z = 257
		*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(z)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
		*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b
		*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(z)
		X = base.B2i32(0 < b)
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
		if 0 < b {
			A = b
		} else {
			A = g - b
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	} else {
	}
	m.G0 = h + 16
	return
}
func Fn23497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, y, b, z, l, n, c, h, o, i, p, A, j, k, B, q int32
	var C, D, r, s, E, t, u, f, F, G, H, v, g, w, x, d int32
	var I, J int64
	e = 0
	y = m.G0
	b = y - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l < e {
		goto e
	}
	n = l >> 5
f:
	if n == 0 {
		d = e
		goto a
	}
	c = 0
	h = e
	o = e
	i = e
	p = e
g:
	if c != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if t < 0 {
		goto i
	}
	u = t >> 5
j:
	if u <= 0 {
		d = h
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn23494(m, b+32, b, l0, l1)
	a = m.M
	f = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f < F {
		d = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 <= g {
		goto c
	}
	w = 5
	if uint32(g+w) < uint32(w) {
		goto c
	}
	x = g + 15
	if 9 < uint32(x) {
		goto d
	}
	if int32(1)<<(uint(x)%32)&993 == 0 {
		goto d
	}
	d = 1
a:
	m.G0 = b + 48
	return d
e:
	n = z
	goto f
k:
	d = f
	goto a
h:
	switch i {
	case 0:
	default:
		goto b
	case 2:
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if r < 0 {
		goto m
	}
	s = r >> 5
n:
	if c < s {
		goto b
	}
	d = h
	goto a
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if j < 0 {
		goto o
	}
	k = j >> 5
p:
	if uint32(k) <= uint32(c) {
		goto b
	}
	if c != k-1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j&2 != 0 {
		goto q
	}
	q = B
r:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+q))))
	if C != 39 {
		goto b
	}
	d = 0
	goto a
o:
	k = A
	goto p
q:
	q = l0 + 6
	goto r
m:
	s = D
	goto n
i:
	u = E
	goto j
c:
	if 0 <= v {
		c = v
		h = f
		o = g
		i = G
		p = H
		goto g
	}
	goto k
d:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23573(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, b, t, u, v, f, w, x, k, y, z, g, e, c, l int32
	var h, A, n, o, B, C, p, D, i, q, E, F, G int32
	var H, d, j, I int64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s+l1 < 16 {
		goto c
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	b = Fn25405(m, 40)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v <= 0 {
		goto b
	}
	f = 0
	j = H
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	x = base.I32_wrap_i64(j) & 15
	*(*uint8)(unsafe.Add(a, uint32(w+f))) = uint8(x)
	k = f + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k < y {
		f = k
		j = int64(uint64(j) >> 4)
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 1 {
		goto c
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = g + l1
	if e != 0 {
		goto f
	}
	i = g
g:
	if i != 0 {
		goto h
	}
i:
	if l1 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	base.MemoryFill(m, E, int32(0), l1)
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F - l1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G + l1
	return
c:
	I = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = I << (uint(base.I64_extend_i32_u(l1<<2)) % 64)
	goto d
a:
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c < e {
		goto j
	}
	p = g
k:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(D)
	i = p
	goto g
j:
	l = e << 1
	h = Fn25405(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto l
	}
m:
	o = e - c
	if o != 0 {
		goto n
	}
o:
	Fn25407(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = C
	goto k
l:
	base.MemoryCopy(m, h, n, c)
	goto m
n:
	base.MemoryFill(m, h+c, int32(0), o)
	goto o
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	base.MemoryCopy(m, q+l1, q, i)
	goto i
}
func Fn23583(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, p, q, c, r, s, t, d, u, v, w, e, x, y, z int32
	var f, A, B, C, g, D, E, F, h, G, H, I, i, J, K, L int32
	var j, N, O, P, k, Q, R, S, l, T, U, V, n, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	_, _, _ = ac, ae, ah
	b = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	if c != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if d != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	if e != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if f != 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if g != 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if h != 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	if i != 0 {
		goto q
	}
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	if j != 0 {
		goto s
	}
t:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	if k != 0 {
		goto u
	}
v:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	if l != 0 {
		goto w
	}
x:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if n != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 23908748
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+368)))
	if Z != 0 {
		goto A
	}
b:
	ac = Fn23435(m, l0+344)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 23910712
	ae = Fn26647(m, l0+252)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 23911232
	Fn23744(m, l0+232)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26647(m, l0+36)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return l0
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.T0[p].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto d
	}
a:
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.T0[s].(func(*base.Module, int32))(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32))(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto l
m:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.T0[E].(func(*base.Module, int32))(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32))(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.T0[K].(func(*base.Module, int32))(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto r
s:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.T0[O].(func(*base.Module, int32))(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto t
u:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.T0[R].(func(*base.Module, int32))(m, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto v
w:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.T0[U].(func(*base.Module, int32))(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto x
y:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.T0[X].(func(*base.Module, int32))(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto z
A:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	Fn25407(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23638(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, j, G, H, k, l, n, o, e, I, J, K, p, L int32
	var N, O, c, P, q, Q, R, r, s, t, u, f, S, T, U, v int32
	var V, W, X, d, Y, w, x, g, y, Z, z, A, B, h, C int32
	var i, D int64
	E = m.G0
	b = E - 16
	m.G0 = b
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	switch F - 65533 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
k:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if y != 65534 {
		goto l
	}
m:
	if y == 65532 {
		goto n
	}
	z = -1
o:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	A = base.I32_wrap_i64(int64(uint64(i) >> 16))
	B = 65535
	if A&B == B {
		goto p
	}
	h = base.I32_wrap_i64(i)
q:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(h)
	D = 281470681743360
	if i&D == D {
		goto r
	}
	C = A
s:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(C)
t:
	m.G0 = b + 16
	return
b:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	goto k
i:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch Q {
	case 0:
		t = 9355702
		goto c
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	switch G {
	case 0:
		n = 9355702
		goto d
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = Fn26784(m, j, o, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	J = Fn26785(m, e, 8507433, b+8, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 1
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < L {
		c = p
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != 1 {
		c = p
		goto f
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	c = O - 48
f:
	if e == 0 {
		g = c
		goto b
	}
	Fn26767(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = c
	goto b
d:
	o = n
	goto e
w:
	n = l2 + 19
	goto d
x:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	k = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if k != 0 {
		goto y
	}
	l = 9355702
z:
	o = l
	goto e
y:
	l = k
	goto z
a:
	return
g:
	f = Fn26784(m, q, u, b+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	T = Fn26785(m, f, 8507433, b+8, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = 1
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < V {
		d = v
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W != 1 {
		d = v
		goto h
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	d = base.I32_extend16_s(X - 48)
h:
	if f != 0 {
		goto A
	}
B:
	w = 2
	if d < w {
		goto C
	}
	x = d
D:
	g = x
	goto b
c:
	u = t
	goto g
u:
	t = l2 + 19
	goto c
v:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	r = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if r != 0 {
		goto E
	}
	s = 9355702
F:
	u = s
	goto g
E:
	s = r
	goto F
A:
	Fn26767(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto B
C:
	x = w
	goto D
l:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if Z != 65532 {
		goto t
	}
	goto m
n:
	z = 3
	goto o
p:
	h = z
	goto q
r:
	C = h
	goto s
}
func Fn23646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, e, i, g, c, h, f, l, n, o, p, q, r, s, t int32
	var u, d, v, w, x, y, z, A, B, C, D, E, F, G, j, H int32
	var I, J, K int32
	var L, N, O, P int64
	_, _, _, _, _, _, _ = o, y, B, D, F, H, J
	k = m.G0
	b = k - 256
	m.G0 = b
	e = b + 96
	i = b + 32
	g = l1
	c = l0 + 76
	h = 0
e:
	f = Fn26640(m, b+192, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if n&1 == 0 {
		goto b
	}
	o = Fn26653(m, f, l1+320)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if q&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
c:
	J = Fn26647(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	m.G0 = b + 256
	return
f:
	H = Fn25953(m, b+124)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto c
	}
a:
	return
b:
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < r {
		goto c
	}
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+132)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 24307284
	Fn25954(m, b+124, f, 0, 1, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if !(u <= 0) {
		goto f
	}
	d = b + 16
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 4
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	w = Fn23714(m, b+28, b+124, l2, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26655(m, c+-64, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 23910712
	A = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	N = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	B = Fn26647(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn25953(m, b+124)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn26647(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = h + 1
	if j != 8 {
		g = g - -64
		c = c + 96
		h = j
		goto e
	}
	goto d
	goto d
}
func Fn23906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, b, w, o, x, y, g, h, z, A, i, B, f, p, C, j int32
	var k, l, q, n, r, D, E, e, F, G, H, I, J, K, L, N int32
	var O, P, Q, c, s, t, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, d int32
	var u, aj int64
	var ak float64
	_, _, _, _ = T, Y, ad, ah
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < w {
		d = l2
		goto b
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if y == 6 {
		goto d
	}
	g = o
e:
	if g != 0 {
		goto f
	}
g:
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(A)
	c = l1
h:
	u = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	if uint64(u) < 6 {
		goto i
	}
	s = 0
j:
	if s&1 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+76))
	T = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, t, l2, l3, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = l2
b:
	m.G0 = b + 16
	return d
k:
	i = b + 4
	B = *(*int32)(unsafe.Add(a, uint32(h)+104))
	f = 0
l:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(B+12+f))))
	*(*uint16)(unsafe.Add(a, uint32(i+f))) = uint16(p)
	if p != 0 {
		f = f + 2
		goto l
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(C)
	j = h + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = i
	l = l0 + 98
m:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if n == 0 {
		goto n
	}
	r = 2
	if q == n {
		k = k + r
		l = l + r
		goto m
	}
n:
	if n-q == 0 {
		c = j
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e = m.T0[E].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+124))
	m.T0[H].(func(*base.Module, int32, int32, int32))(m, e, i, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	L = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, j, l2, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.T0[P].(func(*base.Module, int32))(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = L
	goto b
d:
	g = x
	goto e
f:
	h = Fn12103(m, g, 24307492, 23890332, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h != 0 {
		goto k
	}
	goto g
a:
	return 0
c:
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch V - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	case 4:
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = l2
	goto b
i:
	s = base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568)) >> (uint(u<<3) % 64)))
	goto j
q:
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+60))
	ah = m.T0[ag].(func(*base.Module, int32, int64, int32, int32, int32) int32)(m, l0, aj, l2, l3, l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = l2
	goto b
p:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aa, l2, l3, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = l2
	goto b
o:
	ak = *(*float64)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+36))
	Y = m.T0[X].(func(*base.Module, int32, float64, int32, int32, int32) int32)(m, l0, ak, l2, l3, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = l2
	goto b
}
func Fn23907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, b, w, o, x, y, g, h, z, A, i, B, f, p, C, j int32
	var k, l, q, n, r, D, E, e, F, G, H, I, J, K, L, N int32
	var O, P, Q, c, s, t, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, d int32
	var u, aj int64
	var ak float64
	_, _, _, _ = T, Y, ad, ah
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < w {
		d = l2
		goto b
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if y == 6 {
		goto d
	}
	g = o
e:
	if g != 0 {
		goto f
	}
g:
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(A)
	c = l1
h:
	u = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	if uint64(u) < 6 {
		goto i
	}
	s = 0
j:
	if s&1 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+72))
	T = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, t, l2, l3, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = l2
b:
	m.G0 = b + 16
	return d
k:
	i = b + 4
	B = *(*int32)(unsafe.Add(a, uint32(h)+104))
	f = 0
l:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(B+12+f))))
	*(*uint16)(unsafe.Add(a, uint32(i+f))) = uint16(p)
	if p != 0 {
		f = f + 2
		goto l
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(C)
	j = h + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = i
	l = l0 + 98
m:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if n == 0 {
		goto n
	}
	r = 2
	if q == n {
		k = k + r
		l = l + r
		goto m
	}
n:
	if n-q == 0 {
		c = j
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e = m.T0[E].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+124))
	m.T0[H].(func(*base.Module, int32, int32, int32))(m, e, i, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	L = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, j, l2, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.T0[P].(func(*base.Module, int32))(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = L
	goto b
d:
	g = x
	goto e
f:
	h = Fn12103(m, g, 24307492, 23890332, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h != 0 {
		goto k
	}
	goto g
a:
	return 0
c:
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch V - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	case 4:
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = l2
	goto b
i:
	s = base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568)) >> (uint(u<<3) % 64)))
	goto j
q:
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+64))
	ah = m.T0[ag].(func(*base.Module, int32, int64, int32, int32, int32) int32)(m, l0, aj, l2, l3, l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = l2
	goto b
p:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aa, l2, l3, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = l2
	goto b
o:
	ak = *(*float64)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+40))
	Y = m.T0[X].(func(*base.Module, int32, float64, int32, int32, int32) int32)(m, l0, ak, l2, l3, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = l2
	goto b
}
func Fn24450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, l, K, y, L, N, O, P, Q, n, R, z, S, T, U int32
	var V, W, A, X, B, Y, C, o, Z, p, D, aa, E, ab, d, F int32
	var ac, ad, ae, af, ag, e, f, q, ah, b, r, ai, aj, ak, j, s int32
	var al, am, an, t, ao, ap, G, aq, g, h, u, ar, c, v, as, at int32
	var au, k, w, av, aw, ax, x, ay, az, H, aA, i, aB int32
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto k
	}
	l = 1
	if l0 == l1 {
		i = l
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = 4
	L = *(*int32)(unsafe.Add(a, uint32(K-y)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O-y)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if N != Q {
		goto a
	}
	n = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 4
	S = *(*int32)(unsafe.Add(a, uint32(R-z)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U-z)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if T != W {
		d = n
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if A&1 != 0 {
		goto l
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if B&1 != 0 {
		d = n
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = base.I32_extend16_s(A)
	if C < 0 {
		goto m
	}
	o = C >> 5
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = base.I32_extend16_s(B)
	if p < 0 {
		goto o
	}
	D = p >> 5
p:
	if o != D {
		d = n
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if p&2 != 0 {
		goto q
	}
	E = aa
r:
	ab = Fn26659(m, l0+4, E, o)
	a = m.M
	d = base.B2i32(ab != 0)
c:
	if d&1 == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, F, ac)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	if af != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if e|f == 0 {
		goto e
	}
	if e == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q != ah {
		goto a
	}
	if q <= 0 {
		goto e
	}
	b = 0
s:
	r = 0
	if b < r {
		j = r
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ai <= b {
		j = r
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+b<<2)))
	j = ak
f:
	s = 0
	if b < s {
		t = s
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if al <= b {
		t = s
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+b<<2)))
	t = an
g:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	G = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, j, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	if G == 0 {
		goto t
	}
u:
	if G != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if g|h == 0 {
		i = l
		goto b
	}
	if g == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u != ar {
		goto a
	}
	if u <= 0 {
		i = l
		goto b
	}
	c = 0
v:
	v = 0
	if c < v {
		k = v
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if as <= c {
		k = v
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at+c<<2)))
	k = au
h:
	w = 0
	if c < w {
		x = w
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if av <= c {
		x = w
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+c<<2)))
	x = ax
i:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	H = m.T0[az].(func(*base.Module, int32, int32) int32)(m, k, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	if H == 0 {
		goto w
	}
j:
	if H == 0 {
		i = 1
		goto b
	}
a:
	i = 0
b:
	aB = m.G0
	m.G0 = aB + 32
	return i
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	d = X
	goto c
m:
	o = Y
	goto n
o:
	D = Z
	goto p
q:
	E = l1 + 10
	goto r
d:
	return 0
t:
	if b != q-1 {
		b = b + 1
		goto s
	}
	goto u
w:
	if c != u-1 {
		c = c + 1
		goto v
	}
	goto j
	goto j
}
func Fn24514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, k, l, n, A, B, C, D, o, E, p, d, j, e, q, F int32
	var r, G, f, H, I, J, b, g, K, c, h, s, L, N, t, u int32
	var v, O, w, P, i, Q, R, S, x, T, U, V, y, W int32
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < z {
		goto d
	}
	k = -1
	if l1 != k {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if o == p {
		goto f
	}
	d = o
	j = p
	e = k
	q = l0 + 8
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F < 2 {
		goto h
	}
	r = Fn25405(m, 824)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r == 0 {
		goto i
	}
	f = Fn24281(m, r, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn25951(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J + 1
	b = f
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == -1 {
		goto k
	}
	c = l1
l:
	h = 0
	if c < h {
		i = h
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if c < s {
		goto m
	}
	if c&2147483640 != 4096 {
		i = h
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+64))
	t = 1
	u = N + s<<(uint(t)%32) + c<<(uint(t)%32) + -8192
n:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if v == 0 {
		i = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+68))
	w = 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O+v<<(uint(w)%32))+2)))
	i = P<<16 - w
b:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R <= 0 {
		goto o
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < T {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = Fn24299(m, U, b, b+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l1 == -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = y | 256
d:
	return l0
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return l0
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = W & -257
	return l0
e:
	if l1&-4 != 4096 {
		goto q
	}
	l = l1 - 4096
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if l != int32(uint32(A)>>4)&7 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = D | 256
	return l0
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return l0
r:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	d = n
	j = C
	e = l
	q = l0 + 8
	goto g
h:
	b = d
	goto j
a:
	return 0
k:
	K = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c = int32(uint32(K)>>4)&7 | 4096
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(g)+64))
	u = L + c<<1
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x | e<<4
	goto c
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = S & -113
	if uint32(e) < 4 {
		goto s
	}
	if e != -1 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x | Q&112
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = y & -257
	return l0
}
func Fn24573(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var d, s, b, t, u, v, w, x, y, z, A, g, h, i, j, B int32
	var C, D, E, F, G, k, l, H, I, J, K, n, L, o, p, N int32
	var O, P, Q, c int32
	var q, e, f, R, r float64
	d = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if t == d {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn26494(m, 25704324)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if v != 0 {
		goto f
	}
	Fn24572(m, l0, b+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn27779(m, z)
	a = m.M
	if 0 < y {
		c = d
		goto a
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	q = *(*float64)(unsafe.Add(a, uint32(A)+8))
	if base.F64_lt(l1, q) != 0 {
		c = d
		goto a
	}
	if base.B2i32(l2 == 0)&base.F64_eq(l1, q) != 0 {
		c = d
		goto a
	}
	g = l0 + 132
	h = l0 + 128
	i = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	B = *(*int32)(unsafe.Add(a, uint32(j)+68))
	C = *(*int32)(unsafe.Add(a, uint32(j)+72))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+40))
	F = m.T0[E].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, i, l1, B, C, l2, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	H = *(*int32)(unsafe.Add(a, uint32(l)+68))
	I = *(*int32)(unsafe.Add(a, uint32(l)+72))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+40))
	n = m.T0[K].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, k, l1, H, I, l2, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if F != 0 {
		goto h
	}
	if n != 0 {
		goto i
	}
	c = 0
a:
	m.G0 = b + 32
	return c
b:
	return 0
f:
	w = *(*int32)(unsafe.Add(a, _consts[145]))
	Fn27779(m, w)
	a = m.M
	goto g
c:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn24918(m, l3, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn24919(m, l3, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	c = 1
	goto a
d:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = r
	o = h
	p = g
	goto c
i:
	R = *(*float64)(unsafe.Add(a, uint32(b)+8))
	r = R
	goto d
j:
	if base.F64_lt(e, f) != 0 {
		r = f
		goto d
	}
	c = 0
	goto a
h:
	e = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if n != 0 {
		goto k
	}
e:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = e
	o = g
	p = h
	goto c
k:
	f = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_gt(e, f) == 0 {
		goto j
	}
	goto e
	goto e
}
func Fn24734(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, o, p, c, q, r, s, d, t, u, v, e, w int32
	var x, y, f, z, A, B, g, C, D, E, h, F, G, H, i, I int32
	var J, K, j, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	_, _, _, _, _, _, _, _, _, _, _ = P, R, T, V, X, Z, ab, ad, af, ah, aj
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23938732
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+836))
	if d != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	if e != 0 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+812))
	if f != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	if g != 0 {
		goto n
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if h != 0 {
		goto p
	}
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if i != 0 {
		goto r
	}
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	if j != 0 {
		goto t
	}
b:
	P = Fn26647(m, l0+744)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn26647(m, l0+680)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn26647(m, l0+612)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26647(m, l0+508)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn26647(m, l0+444)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn26647(m, l0+380)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn26647(m, l0+316)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26647(m, l0+252)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26647(m, l0+188)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26647(m, l0+124)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn25523(m, l0+76)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn23198(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = m.G0
	m.G0 = an + 32
	return al
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32))(m, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto e
	}
a:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[u].(func(*base.Module, int32))(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32))(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto k
l:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.T0[A].(func(*base.Module, int32))(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto m
n:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[D].(func(*base.Module, int32))(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto o
p:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.T0[G].(func(*base.Module, int32))(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto q
r:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.T0[J].(func(*base.Module, int32))(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto s
t:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.T0[N].(func(*base.Module, int32))(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, b, W, X, Y, Z, A, aa, B, f, C, q, ab, ac, k, ad int32
	var D, r, ae, af, g, l, E, s, F, ag, G, ah, ai, H, I, J int32
	var c, aj, ak, al, am, h, t, u, n, an, K, ao, L, ap, d, e int32
	var N, aq, O, ar, as, at, au, av, v, aw, P, i, Q, w, ax, ay int32
	var o, az, x, aA, aB, j, p, R, y, S, aC, T, aD, aE, U, z int32
	V = m.G0
	b = V - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+44))
	m.T0[X].(func(*base.Module, int32, int32, int32))(m, b, l2, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Z {
		goto f
	}
	A = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aa <= A {
		I = A
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = 0
	r = *(*int32)(unsafe.Add(a, uint32(ad+D)))
	if D <= r {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = k
	l = af + r&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+0)))
	H = ai
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = H
	I = 1
i:
	if I == 0 {
		goto f
	}
	J = l0 + 4
	c = 1
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	h = -1
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u == 0 {
		d = h
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if n == 0 {
		d = h
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if an != 0 {
		d = h
		goto a
	}
	switch u - 108 {
	case 0:
		goto o
	default:
	case 7:
		goto p
	}
	e = 0 - (base.B2i32(u != 101) | base.B2i32(n != 99))
g:
	if al != 0 {
		goto q
	}
	if e == -1 {
		goto b
	}
	O = J + e<<2
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+28, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au
b:
	v = 0
	if c < v {
		z = v
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw <= c {
		z = v
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P != 0 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(az+c<<2)))
	if 0 <= x {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	j = o
	p = aB + x&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = p
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R != 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+c<<2)))
	U = aE
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = U
	z = 1
h:
	if z != 0 {
		c = c + 1
		goto n
	}
f:
	m.G0 = b + 32
	return
c:
	return
j:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(B+0))))
	if !(q < C) {
		ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
		g = f
		l = ac + q - C
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	l = ab + q
	goto d
k:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = k
	l = ae + r
	goto d
l:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(E+0))))
	F = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if F <= s {
		goto v
	}
	G = s
w:
	H = G | 1610612736
	goto m
v:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+28))
	G = ag + (s - F)
	goto w
a:
	e = d
	goto g
p:
	L = (n - 100) & 255
	if 16 <= uint32(L) {
		d = h
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[146])))
	d = ap
	goto a
o:
	K = (n - 100) & 255
	if 16 <= uint32(K) {
		d = h
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[147])))
	e = ao
	goto g
q:
	if e == -1 {
		goto b
	}
	N = J + e<<2
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 23940666
	goto b
r:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(P+c<<1))))
	if !(w < Q) {
		ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		p = ay + w - Q
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	p = ax + w
	goto e
s:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	j = o
	p = aA + x
	goto e
t:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(R+c<<1))))
	S = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if S <= y {
		goto x
	}
	T = y
y:
	U = T | 1610612736
	goto u
x:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+28))
	T = aC + (y - S)
	goto y
}
func Fn25006(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, F, G, r, s, i, b, j, H, k, t, I, u, J, l, K int32
	var L, N, O, P, n, o, Q, p, v, c, w, x, y, d, z, R int32
	var S, A, e, f, B, T, U, V, W, X, Y, C, Z, aa, g, ab int32
	var q, h, D, ac, ad, ae, af int32
	var ag int64
	_ = ag
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E <= 0 {
		goto f
	}
g:
	return
f:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < F {
		goto d
	}
	if l1 <= 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	if r < 0 {
		goto i
	}
	s = r >> 5
j:
	if s <= l1 {
		goto k
	}
	i = l0 + 24
	b = l1
	j = l1 << 1
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	if k < 0 {
		goto m
	}
	t = k >> 5
n:
	if uint32(b) < uint32(t) {
		goto o
	}
	l = 65535
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = Fn24543(m, K, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		e = b
		goto e
	}
	if l&64512 == 55296 {
		goto q
	}
r:
	A = b - 1
	if A != 0 {
		b = A
		j = j - 2
		goto l
	}
	e = 0
e:
	if l1 <= e {
		goto s
	}
	f = e
t:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	m.T0[U].(func(*base.Module, int32, int32))(m, B, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
u:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = Fn24199(m, W, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Y {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	g = m.T0[aa].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == f {
		goto u
	}
	if l1 < g {
		goto v
	}
	q = g
w:
	if g < l1 {
		f = q
		goto t
	}
	h = q
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	m.T0[ad].(func(*base.Module, int32, int32))(m, D, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
d:
	goto g
h:
	h = l1
	goto c
i:
	s = G
	goto j
k:
	h = l1
	goto c
m:
	t = H
	goto n
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k&2 != 0 {
		goto x
	}
	u = I
y:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(u+j))))
	l = J
	goto p
x:
	u = l0 + 30
	goto y
a:
	return
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if n < 0 {
		goto z
	}
	o = n >> 5
A:
	if uint32(o) <= uint32(b) {
		d = 65535
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if n&2 != 0 {
		goto B
	}
	p = Q
C:
	v = p + b<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if c&63488 != 55296 {
		d = c
		goto b
	}
	if c&1024 == 0 {
		goto D
	}
	if b <= 0 {
		d = c
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(v-2))))
	if y&64512 != 55296 {
		d = c
		goto b
	}
	d = c + y<<10 - 56613888
b:
	z = d
E:
	R = Fn24543(m, O, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		e = b
		goto e
	}
	goto r
z:
	o = P
	goto A
B:
	p = l0 + 30
	goto C
D:
	w = b + 1
	if w == o {
		d = c
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(p+w<<1))))
	if x&64512 != 56320 {
		d = c
		goto b
	}
	z = c<<10 + x - 56613888
	goto E
s:
	h = l1
	goto c
v:
	q = f
	goto w
}
func Fn25072(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, n, y, d, e, i, c, o, z, p, q, A, r, j int32
	var B, s, t, u, v, k, l, w, C, x, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if f == g {
		b = -1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	n = h + f
	if 0 <= g {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = f
	return -1
a:
	return b
b:
	d = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = d
	e = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	i = e & 255
	if 0 <= e {
		goto c
	}
	c = 65533
	if d == g {
		b = c
		goto a
	}
	if 4294967264 <= uint32(e) {
		goto d
	}
	if uint32(e) < 4294967234 {
		b = c
		goto a
	}
	l = d
	w = i & 31
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l+h))))
	x = (C ^ -128) & 255
	if 63 < uint32(x) {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = l + 1
	b = w<<6 | x
	goto a
c:
	return i
d:
	if uint32(e) <= 4294967279 {
		goto f
	}
	if 4294967284 < uint32(e) {
		b = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+h))))
	A = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(q)>>4))+uint32(_consts[149]))))
	r = i - 240
	if int32(uint32(A)>>(uint(r)%32))&1 == 0 {
		b = c
		goto a
	}
	j = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = j
	if j == g {
		b = c
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j+h))))
	s = B ^ -128
	if 63 < uint32(s&255) {
		b = c
		goto a
	}
	t = s
	u = j
	v = q&63 | r<<6
g:
	k = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = k
	if k == g {
		b = c
		goto a
	}
	l = k
	w = t&255 | v<<6
	goto e
f:
	o = i & 15
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[148]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d+h))))
	if int32(uint32(z)>>(uint(int32(uint32(p)>>5))%32))&1 == 0 {
		b = c
		goto a
	}
	t = p & 63
	u = d
	v = o
	goto g
}
func Fn25074(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, f, c, d, l, t, e, g, n, o, u, h, v, w, i, x int32
	var j, y, k, p, b, q, r int32
	if l1 <= 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	d = s
	l = l1 + 1
d:
	if c <= d {
		goto e
	}
f:
	e = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = e
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	if uint32((g+11)&255) < 205 {
		b = e
		goto a
	}
	if e == c {
		b = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	o = base.I32_extend8_s(n)
	if g&240 == 224 {
		goto g
	}
	if uint32(g) <= 223 {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[149]))))
	if int32(uint32(w)>>(uint(g&7)%32))&1 == 0 {
		b = e
		goto a
	}
	i = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = i
	if i == c {
		b = c
		goto a
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(i+f))))
	if -65 < x {
		b = i
		goto a
	}
	j = d + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = j
	if j == c {
		b = c
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(j+f))))
	if -65 < y {
		b = j
		goto a
	}
	k = 4
c:
	p = k + d
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = p
	b = p
a:
	q = 1
	r = l - q
	if q < r {
		d = b
		l = r
		goto d
	}
b:
	return
e:
	if 0 <= c {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	if t == 0 {
		goto b
	}
	goto f
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[148]))))
	if int32(uint32(u)>>(uint(int32(uint32(o&224)>>5))%32))&1 == 0 {
		b = e
		goto a
	}
	h = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = h
	if h == c {
		b = c
		goto a
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(h+f))))
	if -64 <= v {
		b = h
		goto a
	}
	k = 3
	goto c
h:
	if -64 <= o {
		b = e
		goto a
	}
	k = 2
	goto c
}
func Fn25749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, b, c, l, n, o, p, q, r, s, t, f, u, v, g, w int32
	var x, d, y, z, A, B, h, C, D, E, F, G, H, I, J, K int32
	var i, e, L, N, O, P, j, Q, R, S int32
	var T int64
	k = m.G0
	b = k - 16
	m.G0 = b
	c = l3 - l2
	if 0 <= c {
		goto d
	}
e:
	n = Fn27028(m, l4, c, l6)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
f:
	if 0 <= c {
		goto g
	}
h:
	q = Fn27028(m, l5, c, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < s {
		goto b
	}
	Fn26919(m, l1, base.I64_extend_i32_s(l2))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l6)))
	if f < u {
		goto b
	}
j:
	T = Fn26918(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = base.I32_wrap_i64(T)
	if l3 <= g {
		goto b
	}
	w = Fn26915(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(w)
	d = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if -1 <= d {
		goto k
	}
l:
	z = Fn27028(m, l4, d+1, l6)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	h = B
n:
	C = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(C+h<<2))) = g
	D = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = D + 1
m:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = Fn26377(m, F, b+8, b+15)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if I == 0 {
		goto o
	}
	i = G
p:
	e = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if -1 <= e {
		goto q
	}
c:
	N = Fn27028(m, l5, e+1, l6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	j = P
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	*(*int32)(unsafe.Add(a, uint32(Q+j<<2))) = i
	R = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = R + 1
r:
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	if S <= 0 {
		goto j
	}
b:
	m.G0 = b + 16
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if c <= l {
		goto f
	}
	goto e
a:
	return
g:
	p = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if c <= p {
		goto i
	}
	goto h
k:
	y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if d < y {
		h = d
		goto n
	}
	goto l
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	i = K
	goto p
q:
	L = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if e < L {
		j = e
		goto s
	}
	goto c
	goto c
}
func Fn25826(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, e, h, i, j, k, l, n, o, p, b, q, r, s, c int32
	var t, u, v, d, w, x, y, z, A, B int32
	_ = z
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch k {
	case 0, 2:
		goto f
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25827(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn25827(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if b != 0 {
		goto g
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c != 0 {
		goto i
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if d != 0 {
		goto k
	}
b:
	z = Fn26647(m, l0+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = m.G0
	m.G0 = B + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = Fn26540(m, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24872(m, h)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	return 0
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[r].(func(*base.Module, int32))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32))(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25827(m *base.Module, l0 int32) {
	a := m.M
	var h, b, e, i, j, d, k, l, n, o, p, q, f, r, g, c int32
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l0 == h {
		goto b
	}
	b = l0
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch j {
	case 0, 2:
		goto d
	default:
	}
	if e != 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r != 0 {
		c = f
		goto a
	}
	g = f
k:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	c = g
a:
	if c == h {
		goto b
	}
	if c != 0 {
		b = c
		goto f
	}
b:
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b == k {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l != b {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
c:
	n = Fn25826(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	Fn24872(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	c = d
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto d
	}
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto c
e:
	return
i:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q == 0 {
		g = e
		goto k
	}
	c = e
	goto a
j:
	c = b
	goto a
}
func Fn26133(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, f, e, l, n, o, g, d, p, q, r, h, c, s, i int32
	var t, j, u int32
	var v, w, x, y, z, A int64
	k = m.G0
	b = k - 32
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	if l2 == 0 {
		goto a
	}
	if uint32(l1) <= 1 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 17868 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	z = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, q, b, d, d, d, 3, b+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(l1) <= 1 {
		goto g
	}
d:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+253)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = -1
	*(*uint16)(unsafe.Add(a, uint32(l0)+63)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
h:
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	j = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if j == 0 {
		goto b
	}
	m.T0[j].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
b:
	m.G0 = b + 32
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 17867 {
		goto i
	}
j:
	if l1 == 1 {
		goto a
	}
	goto f
i:
	v = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	w = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, n, b, e, e, 3, b+28)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto j
	}
c:
	return
g:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+254)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+62)) = uint8(c)
	s = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	if l1 == 1 {
		goto h
	}
	goto d
	goto d
}
func Fn26162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, b, l, n, o, c, p, q, r, g, s, t, u, v, h int32
	var d, w, x, e, y, i, z, A, B, C, D, E, j int32
	var F, G, H int64
	f = 0
	k = m.G0
	b = k - 512
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	F = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n <= f {
		goto c
	}
	j = f
d:
	m.G0 = b + 512
	return j
c:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	c = Fn26159(m, l0, b+28, b, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < q {
		goto e
	}
	g = 0
	base.MemoryFill(m, b+252, g, int32(260))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+285)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u == g {
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if i == 0 {
		goto b
	}
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, b+252, b, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A <= 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 0 {
		goto b
	}
	Fn26128(m, b+252)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	Fn26157(m, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(l1)))
		j = base.B2i32(E <= 0)
		goto d
	}
a:
	return 0
e:
	Fn26157(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 17867
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 17868
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = v
	h = b + 360
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+71)))
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(x)
	e = int32(*(*int8)(unsafe.Add(a, uint32(d)+76)))
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(e)
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 1
	goto g
h:
	base.MemoryCopy(m, h, d+72, e)
	goto i
}
func Fn26561(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, d, p, q, c, r, s, t, u, v, w int32
	var e, x, y, z, A, f, B, g, C, D, E, F, G, H, I, J int32
	var K, L, h, N, i, O, P int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k|l != 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if n&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if o != 0 {
		goto c
	}
	d = Fn25405(m, 24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	c = Fn26997(m, d, 15796, 15813, 1, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s <= 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	Fn26538(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = Fn25405(m, 64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	E = Fn26640(m, e, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn27016(m, G, E, 18057, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I <= 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if J|K != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i == 0 {
		goto d
	}
	Fn27001(m, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(P)
	goto b
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	Fn26538(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if y|z != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f != 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		goto e
	}
	Fn27001(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(D)
	goto b
j:
	Fn25407(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto k
h:
	Fn25407(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto i
}
func Fn26630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, c, f, z, j, g, k, A, l, n, o, p, B, C, D, h int32
	var d, E, q, r, s, F, G, b, t, H, u, v, w, I, J, K int32
	var L, N, e, O, P, Q, R int32
	var i, x int64
	_, _, _ = B, O, Q
	y = m.G0
	c = y - 80
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 0 <= f {
		goto d
	}
e:
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(A)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
f:
	m.G0 = c + 80
	return
g:
	l = 2147483647
	n = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if n != l {
		goto h
	}
	p = l
i:
	B = Fn26631(m, c+12, p, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if h < 0 {
		goto j
	}
	d = h >> 5
k:
	if d != 0 {
		goto l
	}
	b = c + 12
m:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if t&17 != 0 {
		e = b
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	x = int64(uint64(i) >> 32)
	if x == 0 {
		e = b
		goto b
	}
	if i < 0 {
		goto n
	}
	L = Fn26628(m, b, base.I32_wrap_i64(i), 0, base.I32_wrap_i64(x))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
b:
	O = Fn26640(m, l0, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn26647(m, c+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if j < 0 {
		goto o
	}
	g = j >> 5
p:
	k = g + f
	*(*int32)(unsafe.Add(a, uint32(c+76))) = k
	if base.B2i32(f < 0)^base.B2i32(k < g) == 0 {
		goto g
	}
	goto e
o:
	g = z
	goto p
h:
	o = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = o
	p = o
	goto i
a:
	return
j:
	d = D
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h&2 != 0 {
		goto q
	}
	q = E
r:
	r = 0
	if r < d {
		goto s
	}
	s = r
t:
	F = Fn26628(m, c+12, q, d&(d>>31), s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = F
	goto m
q:
	q = l1 + 6
	goto r
s:
	s = d
	goto t
n:
	if t&4 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = H - 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v - w
	if v != w {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25407(m, I-4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	e = b
	goto b
}
func Fn26715(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, z, A, B, C, k, c, D, l, d, e, E, b, n, o, f int32
	var p, q, r, F, G, g, s, t, H, I, J, u, v, K, L, h int32
	var w, N, O, i, P, x, Q, y int32
	j = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= j {
		goto f
	}
	y = j
g:
	return y
f:
	A = *(*int32)(unsafe.Add(a, _consts[162]))
	if A == 2 {
		goto b
	}
	B = Fn26496(m, 25708856)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	k = 0
	c = Fn26350(m, k, 8429849, 8436969, 18111, k, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < l {
		i = l
		goto c
	}
	d = 0
	if c == d {
		b = d
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == 0 {
		b = d
		goto d
	}
	E = Fn26336(m, e)
	a = m.M
	b = E + e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n <= 11 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = n << 2
	q = f - p
	if 16 <= q {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = g - f
	if 16 <= s {
		goto k
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = J - g
	if 16 <= u {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, _consts[165])) = int32(uint32(h) >> 24)
	w = 255
	*(*int32)(unsafe.Add(a, _consts[166])) = int32(uint32(h)>>16) & w
	*(*int32)(unsafe.Add(a, _consts[167])) = int32(uint32(h)>>8) & w
	Fn26125(m, 19, 18112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = O
c:
	*(*int32)(unsafe.Add(a, _consts[163])) = i
	Fn26497(m, 25708856)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = base.B2i32(Q <= 0)
	goto g
b:
	x = *(*int32)(unsafe.Add(a, _consts[163]))
	if x <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	goto e
a:
	return 0
h:
	o = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	i = o
	goto c
i:
	r = -1
	F = Fn26315(m, r, r, b+p, q, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = F
	goto j
k:
	t = -1
	H = Fn26315(m, t, t, b+f, s, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[169])) = H
	goto l
m:
	v = -1
	K = Fn26315(m, v, v, b+g, u, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[170])) = K
	goto n
}
func Fn26840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, v, b, w, d, e, x, f, H, I, y, g, z, h, i int32
	var A, J, j, k, l, c, n, K, L, B, C, o, p, q, r, D int32
	var s, E, N, F, O, P, G int32
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A <= 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = A
	l = t
d:
	c = int32(uint32(k+l) >> 1)
	n = *(*int32)(unsafe.Add(a, uint32(J+c<<2)))
	if 0 <= n {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = L + n&2147483647
f:
	C = Fn27948(m, l1, B)
	a = m.M
	if C < 0 {
		goto g
	}
	if C == 0 {
		q = c
		r = j
		goto a
	}
	o = k
	p = c + 1
h:
	if p < o {
		k = o
		l = p
		goto d
	}
	return 0
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O+q<<2)))
	G = P
j:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = G
	return 1
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v <= 0 {
		goto k
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = v
	e = t
l:
	x = d + e
	f = int32(*(*uint16)(unsafe.Add(a, uint32(u+x&-2))))
	if f < w {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = I + f + (0 - w)
n:
	g = int32(uint32(x) >> 1)
	z = Fn27948(m, l1, y)
	a = m.M
	if z < 0 {
		goto o
	}
	if z == 0 {
		q = g
		r = b
		goto a
	}
	h = d
	i = g + 1
p:
	if i < h {
		d = h
		e = i
		goto l
	}
	return 0
k:
	return 0
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = H + f
	goto n
o:
	h = g
	i = e
	goto p
c:
	return 0
e:
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = K + n
	goto f
g:
	o = c
	p = l
	goto h
i:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(D+q<<1))))
	E = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if E <= s {
		goto q
	}
	F = s
r:
	G = F | 1610612736
	goto j
q:
	N = *(*int32)(unsafe.Add(a, uint32(r)+28))
	F = N + (s - E)
	goto r
}
func Fn26962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var c, J, K, L int32
	_, _, _, _, _, _, _, _, _, _, _ = f, i, l, p, s, v, y, B, E, H, K
	d = m.G0
	b = d - 16
	m.G0 = b
	e = 92
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(e)
	f = Fn26628(m, l0, b+14, 0, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if 65536 <= uint32(l1) {
		goto c
	}
	x = 117
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(x)
	y = Fn26628(m, l0, b+14, 0, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>11)&30)+uint32(_consts[171]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(A)
	B = Fn26628(m, l0, b+14, 0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>7)&30)+uint32(_consts[171]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(D)
	E = Fn26628(m, l0, b+14, 0, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>3)&30)+uint32(_consts[171]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(G)
	H = Fn26628(m, l0, b+14, 0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1&15<<(uint(c)%32))+uint32(_consts[171]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(J)
	K = Fn26628(m, l0, b+14, 0, c)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
c:
	h = 85
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(h)
	i = Fn26628(m, l0, b+14, 0, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>27)&30)+uint32(_consts[171]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(k)
	l = Fn26628(m, l0, b+14, 0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>23)&30)+uint32(_consts[171]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(o)
	p = Fn26628(m, l0, b+14, 0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>19)&30)+uint32(_consts[171]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(r)
	s = Fn26628(m, l0, b+14, 0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>15)&30)+uint32(_consts[171]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(u)
	v = Fn26628(m, l0, b+14, 0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, w, d, x, q, y, i, z, e, r, s, f, j, t, k, A int32
	var g, l, B, n, C, u, b, c, v, D, o, E, F, G, H, h int32
	_, _ = B, E
	p = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l6)))
	if p < x {
		h = p
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if q&17 != 0 {
		i = 0
		goto d
	}
	if q&2 != 0 {
		i = l1 + 6
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = y
d:
	if 5 <= l3 {
		goto e
	}
f:
	D = 65533
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(D)
	o = 0
	E = Fn26644(m, l1, l2+l3, o, d+14, o, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if G&1 != 0 {
		goto h
	}
	h = l3 + 1
a:
	m.G0 = d + 16
	return h
i:
	if l3 < 64 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	if c&255 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = H | 2
b:
	h = l3
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = 1
	r = i + l2<<(uint(e)%32)
	s = e
	f = r + 8
	j = e
j:
	t = 0
	k = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 127 < uint32(k) {
		b = t
		c = t
		goto c
	}
	if k == 46 {
		goto k
	}
	g = 0
	l = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[172]))))
	B = base.B2i32(g <= l)
	if g <= l {
		goto l
	}
	n = g
m:
	if g <= l {
		b = n
		c = j
		goto c
	}
	if z&2 == 0 {
		b = n
		c = j
		goto c
	}
n:
	C = 65533
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(C)
	u = 0
	b = u
	c = u
c:
	v = f + 2
	if uint32(v) < uint32(r+l3<<(uint(e)%32)) {
		s = b
		f = v
		j = c
		goto j
	}
	if b&255 == 0 {
		goto i
	}
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = A | 512
	goto n
l:
	n = s
	goto m
g:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	h = o
	goto a
}
func Fn27103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, v, e, h, w, x, b, y, i, j, z, A, B, k, C int32
	var D, E, F, G, l, f, H, I, d, J, K, L, N, n, O, P int32
	var Q, R, o, p, S, T, U, q, V, W, X, Y, Z, aa, ab, ac int32
	var g, ad, ae, r, af, ag, s, ah, c int32
	t = l1
	u = Fn27085(m, l0, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		c = 0
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if e == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = x
	b = e
e:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	y = 67
	i = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	j = i + 5
	z = Fn27147(m, j, l0)
	a = m.M
	if z != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(A+B))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = i + 1
	k = 0
g:
	if k < 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	D = Fn27147(m, C+1, l0)
	a = m.M
	if D != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*uint8)(unsafe.Add(a, uint32(E+F))) = uint8(t)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = G + 1
	l = 0
i:
	if l < 0 {
		goto a
	}
	if l2 != 0 {
		goto j
	}
	f = 9355702
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	I = Fn27955(m, f)
	a = m.M
	d = I + 1
	J = Fn27147(m, H+d, l0)
	a = m.M
	if J != 0 {
		goto l
	}
	if d != 0 {
		goto m
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = N + d
	n = 0
o:
	if n < 0 {
		goto a
	}
	O = Fn27157(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O < 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if Q == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	X = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if X == 1 {
		goto r
	}
s:
	Z = Fn27162(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z < 0 {
		goto a
	}
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if ab == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = b
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = b
	g = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	switch ad {
	case 0, 1:
		goto w
	case 2:
		goto x
	default:
		c = g
	}
c:
	return c
b:
	return 0
d:
	h = Fn27977(m, 12)
	a = m.M
	if h != 0 {
		b = h
		goto e
	}
	Fn27161(m, l0, 8397341, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return 0
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 0 {
		goto y
	}
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = b
	c = 0
	goto c
f:
	k = -1
	goto g
h:
	l = -1
	goto i
j:
	f = l2
	goto k
l:
	n = -1
	goto o
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, K+L, f, d)
	goto n
p:
	R = 83
	o = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	p = o + 5
	S = Fn27147(m, p, l0)
	a = m.M
	if S != 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(T+U))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = o + 1
	q = 0
B:
	if q < 0 {
		goto a
	}
	V = Fn27157(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V < 0 {
		goto a
	}
	goto q
A:
	q = -1
	goto B
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	if Y < 65536 {
		goto t
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = b
	goto v
x:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	switch af {
	case 0, 7:
		goto C
	default:
		c = g
		goto c
	}
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if ae != 0 {
		c = g
		goto c
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = r
	return r
C:
	Fn27091(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	return 1
y:
	Fn27978(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto z
}
func Fn27310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, f, b, d, l, n, h, c, A, o, p, B, C, i, q, r int32
	var D, E, F, s, t, j, u, e, G, v, w, H, I, k, x, y int32
	var J, K, L, N, g int32
	if l1 != 1 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		g = e
		goto c
	}
	if uint32(e) < uint32(v) {
		g = e
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if w == 0 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	if I != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e == k {
		goto a
	}
	x = e - k
	y = Fn27911(m, k, 1, x, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = y + K
	if x == y {
		goto a
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(L)
a:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = N
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(G)
	return
e:
	if 0 < l1 {
		goto g
	}
h:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = l0
	b = l1
	d = z
i:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l != 0 {
		goto j
	}
	h = b
k:
	if uint32(h) < uint32(b) {
		goto l
	}
	c = b
m:
	if c != 0 {
		goto n
	}
o:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = A + c
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	t = f + c
	j = b - c
	u = o
p:
	if 0 < j {
		f = t
		b = j
		d = u
		goto i
	}
	goto h
q:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if p == 0 {
		goto r
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	if C != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d == i {
		goto b
	}
	q = d - i
	r = Fn27911(m, i, 1, q, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = r + E
	if r == q {
		goto b
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(F)
b:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	t = f
	j = b
	u = s
	goto p
j:
	n = l - d
	if n <= 0 {
		goto q
	}
	h = n
	goto k
l:
	c = h
	goto m
n:
	base.MemoryCopy(m, d, f, c)
	goto o
r:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = B + b
	return
d:
	return
f:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = H + 1
	return
}
func Fn27318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var j, k, a, e, l, n, f, g, o, p, q, c, r, s, d, t int32
	var u, h, b, v, i, w int32
	j = 0
	k = m.G0
	a = (k - 192) & -32
	m.G0 = a
	Fn27319(m, l8, l7, a - -64)
	if 64 <= uint32(l6) {
		e = j
		for {
			l = -64
			Fn27320(m, l5+e, a-l)
			n = e - l
			if uint32(e+128) <= uint32(l6) {
				e = n
				continue
			}
			break
			break
		}
		f = n
	} else {
		f = j
	}
	if uint32(f|32) <= uint32(l6) {
		g = f
		for {
			o = -64
			Fn27321(m, l5+g, a-o)
			p = g + 32
			if uint32(g-o) <= uint32(l6) {
				g = p
				continue
			}
			break
			break
		}
		q = p
	} else {
		q = f
	}
	c = l6 & 31
	if c != 0 {
		r = 32 - c
		if r != 0 {
			base.MemoryFill(m, a+32|c, int32(0), r)
		} else {
		}
		if c != 0 {
			base.MemoryCopy(m, a+32, l5+q, c)
		} else {
		}
		Fn27321(m, a+32, a - -64)
	} else {
	}
	s = 0
	if 32 <= uint32(l4) {
		d = s
		for {
			t = -64
			Fn27322(m, l0+d, l3+d, a-t)
			u = d + 32
			if uint32(d-t) <= uint32(l4) {
				d = u
				continue
			}
			break
			break
		}
		h = u
	} else {
		h = s
	}
	b = l4 & 31
	if b == 0 {
	} else {
		v = 32 - b
		if v != 0 {
			base.MemoryFill(m, a+32|b, int32(0), v)
		} else {
		}
		i = 0
		w = base.B2i32(b == i)
		if w == i {
			base.MemoryCopy(m, a+32, l3+h, b)
		} else {
		}
		Fn27322(m, a, a+32, a - -64)
		if b == i {
		} else {
			base.MemoryCopy(m, l0+h, a, b)
		}
	}
	Fn27323(m, l1, l2, base.I64_extend_i32_u(l6), base.I64_extend_i32_u(l4), a - -64)
	m.G0 = k
	return 0
}
func Fn27573(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var h, U, V, W, X, Y, Z, aa, aH, H, I, ab, J, K, L, ac int32
	var N, ad, ae, af, ag, e, ah, y, ai, aI, aJ, aK, d, z, aj, O int32
	var aL, q, A, f, B, g, ak, r, P, aM, Q, R, C, aN, aO, al int32
	var aP, s, l, n, am, an, ao, i, j, o, ap, aq, ar, as, at, au int32
	var av, p, aw, ax, c, aQ, k, ay, D, aR, aS, E, aT, az, aA, v int32
	var aB, aC, aD, aU, aV, aW, aX, aE, aF, aY, S, aG, b, t, aZ, a0 int32
	var T, a1, a2, F, a3, a4, a5, G, w, a6, x int32
	var a7, u int64
	_ = aM
	h = l3
	U = -1
	V = 18
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(a7) <= uint64(l1) {
		H = V
		goto f
	}
	W = base.I32_wrap_i64(l1)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Y = *(*int32)(unsafe.Add(a, uint32(X+W<<4)+4))
	if Y != 0 {
		I = Y
		goto g
	}
	Z = X + W<<4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		H = V
		goto f
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+12)))
	if aH&1 == 0 {
		I = aa
		goto g
	}
	H = 23
f:
	Fn27552(m, l0+8, H, 0)
	a = m.M
	I = 0
g:
	if I == 0 {
		x = U
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab&2 != 0 {
		goto o
	}
	if ab&8 != 0 {
		goto p
	}
	if l2 != 0 {
		goto h
	}
	if h == 0 {
		goto h
	}
	L = l0 + 8
	if L != 0 {
		goto q
	}
r:
	return -1
a:
	return x
o:
	J = l0 + 8
	if J != 0 {
		goto s
	}
t:
	return -1
s:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = 25
	goto t
p:
	K = l0 + 8
	if K != 0 {
		goto u
	}
v:
	return -1
u:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = 34
	goto v
h:
	ac = 0
	if h == ac {
		c = 0
		goto i
	}
	N = l0 + 8
	if h != 0 {
		goto w
	}
x:
	d = 0
b:
	if d == 0 {
		x = U
		goto a
	}
	z = 0
	if d == z {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj == 0 {
		goto z
	}
	aw = aj
A:
	ax = aw
B:
	if ax != 3 {
		c = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	c = d
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = aQ + base.I32_wrap_i64(l1)<<4
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ay != 0 {
		goto C
	}
	az = ac
D:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if aA == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	if v == 0 {
		goto j
	}
	aB = 0
	if c != 0 {
		goto E
	}
	aC = aB
F:
	if aC == 0 {
		goto G
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aD == aU {
		goto H
	}
	aE = aB
I:
	aF = aE
J:
	if aF != 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	S = aY
K:
	if S != 0 {
		F = S
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	b = Fn27977(m, 104)
	a = m.M
	if b != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	if b != 0 {
		F = b
		goto l
	}
	T = l0 + 8
	if T != 0 {
		goto N
	}
O:
	if c != 0 {
		goto P
	}
Q:
	return -1
q:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = 18
	goto r
w:
	switch int32(-1) {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
		af = 1
		ag = 0
	}
U:
	e = Fn27977(m, 20)
	a = m.M
	if e == 0 {
		goto V
	}
	y = Fn27977(m, h+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y == 0 {
		goto W
	}
	if h != 0 {
		goto X
	}
Y:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(h)
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(ai)
	if af != 0 {
		goto Z
	}
	aI = Fn27679(m, e, ag)
	a = m.M
	if aI != 5 {
		goto aa
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn27978(m, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn27978(m, aK)
	a = m.M
	Fn27978(m, e)
	a = m.M
	Fn27552(m, N, 18, 0)
	a = m.M
	goto x
m:
	af = 0
	ag = ae
	goto U
R:
	ae = 2
	goto m
T:
	ad = 0
	Fn27552(m, N, 18, ad)
	a = m.M
	d = ad
	goto b
S:
	ae = 4
	goto m
V:
	ah = 0
	Fn27552(m, N, 14, ah)
	a = m.M
	d = ah
	goto b
W:
	Fn27978(m, e)
	a = m.M
	d = 0
	goto b
X:
	base.MemoryCopy(m, y, l2, h)
	goto Y
Z:
	d = e
	goto b
aa:
	d = e
	goto b
y:
	ax = 1
	goto B
z:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if O == 0 {
		goto ab
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	A = 1
	f = z
ac:
	B = q + aL
	g = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 0 <= base.I32_extend8_s(g) {
		goto ad
	}
	r = 1
	P = 0
	aM = base.B2i32(g&224 == 192)
	if g&224 == 192 {
		Q = P
		R = r
		goto n
	}
	if g&240 == 224 {
		goto ae
	}
	if g&248 != 240 {
		goto af
	}
	Q = P
	R = 3
n:
	C = R + q
	if uint32(O) <= uint32(C) {
		goto ag
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(B)+1)))
	if -64 <= aN {
		goto ah
	}
	if g&224 == 192 {
		goto ai
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	if -65 < aO {
		goto aj
	}
	if Q != 0 {
		goto ak
	}
	al = 0
	aP = int32(*(*int8)(unsafe.Add(a, uint32(B)+3)))
	if -64 <= aP {
		i = al
		j = f
		o = r
		goto c
	}
	s = C
	l = al
	n = f
d:
	am = s + 1
	if uint32(am) < uint32(O) {
		q = am
		A = l
		f = n
		goto ac
	}
	an = l
	ao = n
al:
	i = an
	j = ao
	o = 0
c:
	switch z {
	case 0:
		goto am
	case 1:
		goto an
	case 2, 3:
		goto ao
	default:
		p = 4
	case 5:
		goto ap
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	aw = p
	goto A
ab:
	an = 1
	ao = z
	goto al
ad:
	if 31 < uint32(g) {
		s = q
		l = A
		n = f
		goto d
	}
	if int32(1)<<(uint(g)%32)&9728 != 0 {
		goto aq
	}
	ak = 0
ar:
	if ak != 0 {
		s = q
		l = A
		n = f
		goto d
	}
	s = q
	l = A
	n = 1
	goto d
aq:
	ak = base.B2i32(uint32(g) <= 13)
	goto ar
ae:
	Q = 1
	R = 2
	goto n
af:
	i = P
	j = f
	o = r
	goto c
ag:
	i = 0
	j = f
	o = r
	goto c
ah:
	i = 0
	j = f
	o = r
	goto c
ai:
	s = C
	l = 0
	n = f
	goto d
aj:
	i = 0
	j = f
	o = r
	goto c
ak:
	s = C
	l = 0
	n = f
	goto d
ap:
	p = 5
	goto e
am:
	as = 1
	if (i^-1|j)&as == 0 {
		p = as
		goto e
	}
	at = 4
	if i&j != 0 {
		goto as
	}
	au = 3
at:
	if o != 0 {
		goto au
	}
	av = au
av:
	p = av
	goto e
an:
	if j != 0 {
		goto aw
	}
	aq = 1
ax:
	if i != 0 {
		goto ay
	}
	ar = 5
az:
	p = ar
	goto e
ao:
	if o != 0 {
		goto aA
	}
	ap = 2
aB:
	p = ap
	goto e
aA:
	ap = 5
	goto aB
aw:
	aq = 5
	goto ax
ay:
	ar = aq
	goto az
as:
	au = at
	goto at
au:
	av = at
	goto av
C:
	D = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if D != 0 {
		goto aC
	}
aD:
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aT & -5
	az = E
	goto D
aC:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn27978(m, aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn27978(m, aS)
	a = m.M
	Fn27978(m, D)
	a = m.M
	goto aD
k:
	if c != 0 {
		goto aE
	}
aF:
	G = 0
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if w == G {
		x = G
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a6 != 0 {
		x = G
		goto a
	}
	if w != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	x = G
	goto a
j:
	if c == 0 {
		goto k
	}
	S = az
	goto K
E:
	aC = v
	goto F
G:
	aF = base.B2i32(v == c)
	goto J
H:
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = Fn27942(m, aV, aW, aD)
	a = m.M
	aE = base.B2i32(aX == 0)
	goto I
l:
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = c
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = a3 | 4
	return 0
L:
	if aG != 0 {
		goto aI
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 656191
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aZ)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -2118778880
aJ:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto M
aI:
	base.MemoryCopy(m, b, aG, int32(104))
	goto aJ
N:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = 14
	goto O
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn27978(m, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn27978(m, a2)
	a = m.M
	Fn27978(m, c)
	a = m.M
	goto Q
aE:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn27978(m, a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn27978(m, a5)
	a = m.M
	Fn27978(m, c)
	a = m.M
	goto aF
aG:
	Fn27536(m, w)
	a = m.M
	Fn27978(m, w)
	a = m.M
	goto aH
}
