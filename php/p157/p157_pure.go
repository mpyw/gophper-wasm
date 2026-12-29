//go:build !arm64 && !amd64

package p157

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p156"
	"math"
	"unsafe"
)

func Fn355(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = Fn28015(m, n, p)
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
func Fn573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, H, b, n, I, o, p, q, J, K, r, L, N, O, i, P int32
	var Q, R, S, T, U, s, V, t, W, X, j, u, Y, v, w, x int32
	var Z, aa, y, ab, ac, ad, k, ae, af, l, e, ag, z, ah, c, ai int32
	var A, B, aj, ak, C, d, f, al, am, an, g, ao, ap, aq, ar, as int32
	var at, au, av, D, aw, E, F, ax, G, ay, az int32
	_, _, _ = S, ar, au
	h = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if n != 0 {
		goto h
	}
	o = h
i:
	p = 8703260
	q = 8449435
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	K = Fn28022(m, p)
	a = m.M
	r = Fn11258(m, J, p, K)
	a = m.M
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	N = Fn28022(m, q)
	a = m.M
	O = Fn11258(m, L, q, N)
	a = m.M
	i = O
k:
	if i == 0 {
		j = h
		goto d
	}
	P = Fn11668(m, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		j = h
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	S = Fn9574(m, b+16, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(U-8))) = l2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if s != 0 {
		goto l
	}
	t = 0
m:
	Fn9273(m, t, 8703260, 8794361, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = 1
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if u != 0 {
		goto n
	}
	v = 0
o:
	w = 8703260
	x = 8676321
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aa = Fn28022(m, w)
	a = m.M
	y = Fn11258(m, Z, w, aa)
	a = m.M
	if y == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	ac = Fn28022(m, x)
	a = m.M
	ad = Fn11258(m, ab, x, ac)
	a = m.M
	k = ad
q:
	if k == 0 {
		goto e
	}
	ae = Fn11668(m, k)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = 0
	if l == e {
		c = e
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if ag != 0 {
		c = e
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)+1896))
	if z == 0 {
		c = e
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z)+676))
	c = ah
b:
	if c == 0 {
		goto f
	}
	if c == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ai
s:
	if A <= 0 {
		goto f
	}
	B = Fn11261(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if c == 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ak
u:
	if C <= 0 {
		goto g
	}
	d = 0
v:
	f = 0
	if c == f {
		g = f
		goto c
	}
	if d < 0 {
		g = f
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al <= d {
		g = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am+d<<2)))
	g = an
c:
	ao = Fn17096(m, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = Fn9574(m, b+16, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(at-8))) = ao
	au = Fn11308(m, B, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = d + 1
	if c == 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aw
x:
	if D < E {
		d = D
		goto v
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if F != 0 {
		goto y
	}
	G = 0
z:
	Fn9273(m, G, 8703260, 8676385, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return j
h:
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = I
	goto i
j:
	i = 0
	goto k
a:
	return 0
l:
	V = *(*int32)(unsafe.Add(a, uint32(s)+16))
	t = V
	goto m
n:
	Y = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = Y
	goto o
p:
	k = 0
	goto q
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto g
r:
	A = -1
	goto s
t:
	C = -1
	goto u
w:
	E = -1
	goto x
y:
	ax = *(*int32)(unsafe.Add(a, uint32(F)+16))
	G = ax
	goto z
}
func Fn676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, d, l, n, o, e, c, f, g, p, q, r, s, t, u int32
	var v, w, h, x, y, z, A, B, C, i, D, E, F, G, j, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = p, r, t, v, x, z, B, D, F, H, J, L, O, Q, S, V
	_, _, _ = X, Z, ab
	Fn11412(m, 9893056, l1, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn28044(m, 18)
	a = m.M
	if b == 0 {
		goto c
	}
	switch int32(11) {
	case 0:
		goto d
	case 1, 8, 13:
		goto e
	default:
		e = -34
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	case 11:
		goto m
	case 12:
		goto n
	case 14:
		goto o
	case 15:
		goto p
	}
q:
	c = e
b:
	if c != 0 {
		goto r
	}
	Fn28045(m, b)
	a = m.M
	f = 0
s:
	*(*int32)(unsafe.Add(a, _consts[2])) = f
	g = 1
	p = Fn9955(m, 9061923, 18, g, g, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9955(m, 9061908, 14, 2, 1, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9955(m, 9107909, 19, 256, 1, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn9955(m, 9082078, 22, 512, 1, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 1
	x = Fn9955(m, 9008607, 19, h, h, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9955(m, 9107929, 24, 2, 1, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9955(m, 9107883, 25, 4, 1, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 1
	D = Fn9955(m, 9022335, 16, i, i, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9955(m, 9056720, 13, 0, 1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 1
	H = Fn9955(m, 9057315, 19, j, j, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9955(m, 9056277, 26, 2, 1, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9955(m, 9056250, 26, 3, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9955(m, 9058212, 19, 4, 1, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9955(m, 9056330, 26, 5, 1, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9955(m, 9056304, 25, 6, 1, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = Fn9958(m, 9073409, 12, U, 1, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn9955(m, 9058339, 18, 10, 1, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn9955(m, 9058316, 18, 44, 1, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn9954(m, 9021888, 16, 0, 1, l1)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		return 0
	}
a:
	return 0
m:
	o = Fn639(m, b, 9167293)
	a = m.M
	e = o + 1
	goto q
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	c = 0
	goto b
t:
	c = n + 1
	goto b
l:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn639(m, b, l)
	a = m.M
	goto t
c:
	c = 17
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1088
	c = 0
	goto b
e:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	c = d
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 250
	c = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = 10000000
	c = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 20000000
	c = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 10000000
	c = 0
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	c = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	c = 0
	goto b
r:
	f = b
	goto s
}
func Fn860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, w, b, g, x, h, y, d, i, z, j, A, B, k, l, n int32
	var o, C, D, p, q, E, F, G, H, e, f, I, J, K, r, s int32
	var L, N, O, P, t, Q, u, v, R, S int32
	c = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	g = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != g {
		goto e
	}
	d = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 6 {
		goto f
	}
	if i == 4 {
		goto g
	}
	j = 1
	A = Fn9560(m, d, b+24, b+20, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	k = d
	l = j
	n = 9
	o = 28
h:
	Fn9530(m, n, l, 0, o, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = p - 8
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if E != 0 {
		goto i
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if f == e {
		goto j
	}
	r = 16
	s = f + r
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = Fn910(m, b+r, s, s+L, 0, b+28, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t < 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = t
	v = Q
m:
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	*(*int32)(unsafe.Add(a, uint32(p-12))) = u
	goto c
f:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	goto b
e:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		k = c
		l = c
		n = g
		o = 0
		goto h
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	goto b
i:
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn10068(m, G+16, 8784536)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
d:
	Fn895(m, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 1, 8959838, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
j:
	J = Fn892(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = e
	v = J
	goto m
k:
	Fn9538(m, 1, 8923640, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1049(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn9530(m, 3, 1, ab+16, 0, g)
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
	Fn9529(m, w, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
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
	K = Fn21717(m, af, b+12)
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
	Fn11806(m, e+8)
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
	ad = Fn11642(m, u, 0)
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
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn986(m, V-504, 1)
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
	Fn9530(m, 9, 1, 0, 18, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9640(m, e, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1063(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn9530(m, p, s, r, t, q)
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
	Fn9529(m, u, u)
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
	X = Fn9553(m, l, c+12, D)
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
	Fn9538(m, 2, 8646647, 0)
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
	V = *(*int32)(unsafe.Add(a, _consts[5]))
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
	H = Fn21495(m, aa, n, c)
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
	ae = Fn11642(m, F, 0)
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
func Fn1419(m *base.Module, l0 int32, l1 int32) int32 {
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
	aa = 8527647
	if Z == aa {
		goto u
	}
	v = Z
	w = aa
	ab = 5
v:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[6]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[6]))))
	if ac == ad {
		goto w
	}
	y = ac - ad
k:
	if y == 0 {
		return 9213899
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
	T = 8709409
	if S == T {
		goto F
	}
	r = S
	s = T
	U = 3
G:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[6]))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[6]))))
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
	return 8874834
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
	C = *(*int32)(unsafe.Add(a, _consts[7]))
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
	aK = Fn12692(m, aJ, C)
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
	as = 8527647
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
	an = 8527647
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
func Fn1431(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, z, y, 0, B, A)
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
	e = *(*int32)(unsafe.Add(a, _consts[8]))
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
	f = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn9529(m, v, v)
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
		Z = 8710982
	}
M:
	b = Z
a:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	Fn9537(m, 1, 8681107, c+32)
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
	Fn11878(m, 0, 9036108, c)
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
	Fn11878(m, 0, 9036108, c+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	goto b
K:
	Z = 8705109
	goto M
y:
	b = 8780740
	goto a
x:
	b = 8800673
	goto a
F:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	b = 8493992
	goto a
J:
	b = 8896023
	goto a
I:
	b = 8891287
	goto a
C:
	b = 8414685
	goto a
H:
	b = 8839066
	goto a
G:
	b = 8839331
	goto a
E:
	b = 8869551
	goto a
B:
	b = 8758555
	goto a
A:
	b = 8494133
	goto a
z:
	b = 8459864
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
func Fn1821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn1822(m, l0, l1)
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
	x = Fn1823(m, l0, b)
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
	p = Fn7922(m, o+16, z, e, e, n)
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
	Fn11805(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l1&256 != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, _consts[10]))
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
	d = Fn9490(m, c&-8+24)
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
func Fn1830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, y, r, b, s, n, z, c, A, d, B, g, o, h, p, t int32
	var u, C, i, v, D, j, q, k, w, x, E, e, F, G int32
	var f int64
	l = 0
	y = m.G0
	r = 1024
	b = y - r
	m.G0 = b
	base.MemoryFill(m, b, l, r)
	f = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	s = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = s
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = Fn9490(m, z&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if g == d {
		e = d
		goto a
	}
	o = c + 16
	if g != 1 {
		goto c
	}
	k = d
	w = l
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n+16+w))))
	E = *(*int32)(unsafe.Add(a, uint32(b+x<<2)))
	if E == 0 {
		e = k
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(k+o))) = uint8(x)
	e = k + 1
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c)+16)) = uint8(F)
	Fn11805(m, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		m.G0 = b + 1024
		return 0
	}
b:
	return 0
c:
	h = d
	p = l
e:
	t = p + n
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	C = *(*int32)(unsafe.Add(a, uint32(b+u<<2)))
	if C != 0 {
		goto f
	}
	i = h
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t+17))))
	D = *(*int32)(unsafe.Add(a, uint32(b+v<<2)))
	if D != 0 {
		goto h
	}
	j = i
i:
	q = p + 2
	if g&-2 != q {
		h = j
		p = q
		goto e
	}
	if g&1 == 0 {
		e = j
		goto a
	}
	k = j
	w = q
	goto d
f:
	*(*uint8)(unsafe.Add(a, uint32(h+o))) = uint8(u)
	i = h + 1
	goto g
h:
	*(*uint8)(unsafe.Add(a, uint32(i+o))) = uint8(v)
	j = i + 1
	goto i
}
func Fn1937(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	P = Fn9553(m, e, c+12, A)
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
	H = 24667652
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
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	b = ab
	goto a
q:
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	b = aa
	goto a
p:
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	b = Z
	goto a
o:
	Y = *(*int32)(unsafe.Add(a, _consts[14]))
	b = Y
	goto a
n:
	X = *(*int32)(unsafe.Add(a, _consts[15]))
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
	V = *(*int32)(unsafe.Add(a, _consts[15]))
	b = V
	goto a
e:
	Fn9530(m, C, B, E, 0, D)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	goto u
h:
	o = 1
	Fn9529(m, o, o)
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
	S = *(*int32)(unsafe.Add(a, _consts[16]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	B = A
	C = 7
	D = e
	E = T + 16
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(r)+16))
	d = *(*int32)(unsafe.Add(a, _consts[16]))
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
	H = 24754052
	goto t
}
func Fn2578(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, C, c, D, l, E, n, F, g, G, H, o, p, I, q, r int32
	var s, t, J, h, K, u, L, N, O, P, Q, b, i, e, R, S int32
	var T, d, U, V, v, j, W, X, w, x, Y, k, Z, y, z, A int32
	var aa, ab, ac, ad, B, ae, af int32
	_, _ = U, ae
	f = 0
	C = m.G0
	c = C - 80
	m.G0 = c
	Fn2376(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != l {
		goto d
	}
	g = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto e
	}
	o = 1
	p = Fn9547(m, g, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto c
	}
	q = g
	r = o
	s = 9
	t = 4
f:
	Fn9530(m, s, r, 0, t, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	m.G0 = c + 80
	return
a:
	return
c:
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 24309316
	L = Fn2395(m, c+12, h+16, K, c+76)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto h
	}
	Q = m.G0
	b = Q - 240
	m.G0 = b
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = i
	e = b + 120
	base.MemoryFill(m, e, i, int32(112))
	R = Fn24779(m, c+12, e, b+232)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if T <= 0 {
		goto i
	}
j:
	Fn26834(m, R)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn26834(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 240
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	B = 4
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	ae = Fn26714(m, c+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = f
	r = f
	s = l
	t = 0
	goto f
e:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	h = H
	goto c
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Fn2381(m, O, 9174817)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	B = u
	goto k
i:
	d = b + 8
	base.MemoryFill(m, d, int32(0), int32(112))
	U = Fn26859(m, e, 8533839, d, b+232)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = b + 236
	j = b + 232
	if j != 0 {
		goto l
	}
b:
	Fn26834(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto j
l:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < W {
		goto b
	}
	if d != 0 {
		goto m
	}
	A = 1
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	goto b
m:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if w&-268435456 == -536870912 {
		goto o
	}
	y = 0
	z = 0
p:
	if v != 0 {
		goto q
	}
r:
	if z != 0 {
		goto b
	}
	A = 17
	goto n
o:
	x = w & 268435455
	if x != 0 {
		goto s
	}
	k = 24327688
t:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	y = Z
	z = k + 4
	goto p
s:
	Y = *(*int32)(unsafe.Add(a, uint32(X+20)+4))
	k = Y + x<<2
	goto t
q:
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	goto r
}
func Fn2601(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, D, c, E, k, s, F, i, t, G, u, v, H, I, d, e int32
	var l, n, w, x, y, J, z, A, g, f, h, j, K, L, N, B int32
	var O, C, P, Q, R, S, T, U, V, W, X, o, p, q, r, Y int32
	_ = Q
	b = 0
	D = m.G0
	c = D - 48
	m.G0 = c
	Fn2376(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(k) {
		goto f
	}
	if k == 0 {
		g = b
		f = b
		h = b
		goto b
	}
	i = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t != 8 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	d = I
	e = b
c:
	l = 0
	if k != 2 {
		g = d
		f = l
		h = e
		goto b
	}
	n = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w != 6 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z == 0 {
		g = d
		f = l
		h = e
		goto b
	}
	A = z
i:
	g = d
	f = A + 16
	h = e
b:
	j = Fn2564(m, g, h, 0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
	if f != 0 {
		goto k
	}
	L = Fn2387(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	B = L
l:
	Fn25605(m, c+8, B)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	C = Fn22874(m, j, c+8, c+44)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn25590(m, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if C == 0 {
		goto m
	}
	Fn2597(m, l1, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	m.G0 = c + 48
	return
a:
	return
e:
	Fn9530(m, p, q, 0, o, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
f:
	s = 0
	Fn9529(m, s, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = s
	p = 1
	q = b
	r = b
	goto e
g:
	switch t - 1 {
	case 0:
		d = b
		e = b
		goto c
	default:
	case 5:
		goto n
	}
	u = 1
	v = Fn9547(m, i, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if v != 0 {
		d = b
		e = v
		goto c
	}
	o = 35
	p = 9
	q = u
	r = i
	goto e
n:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	d = b
	e = G
	goto c
h:
	if w == 1 {
		g = d
		f = l
		h = e
		goto b
	}
	x = 2
	y = Fn9547(m, n, x)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if y != 0 {
		A = y
		goto i
	}
	o = 5
	p = 9
	q = x
	r = n
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
k:
	B = f
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.T0[T].(func(*base.Module, int32))(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn2381(m, V, 8491012)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn2663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, p, b, q, r, s, t, j, u, v, w, d, k, x, c, l int32
	var y, e, f, z, A, B, C, D, E, g, F, G, h, H, I, J int32
	var K, n, L, N, O int32
	var P, Q, o float64
	i = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn2376(m, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if s == 8 {
		goto e
	}
	j = 0
f:
	u = Fn9566(m, r, j, 8674378, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	k = d - 16
	Fn2376(m, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if c == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(e) <= 19 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d-12))) = 16
c:
	n = d - 12
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, _consts[18])) = L
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < N {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
e:
	j = l0 + 16
	goto f
g:
	l = 0
	Fn11878(m, l, 8598123, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	if e != 12 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if F == 5 {
		goto k
	}
	Q = Fn11654(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = Q
l:
	if c == 0 {
		goto d
	}
	h = Fn12170(m, c, 23917656, 23894368, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+204))
	m.T0[J].(func(*base.Module, int32, float64))(m, h, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	goto c
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z == 4 {
		goto m
	}
	C = Fn11642(m, f, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn25060(m, c, e, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn25060(m, c, e, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
k:
	P = *(*float64)(unsafe.Add(a, uint32(g)))
	o = P
	goto l
i:
	Fn2384(m, k, 8783680)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, g, A, B, o, h, C, D, p, q, E, r, F, i, G int32
	var H, I, s, J, K, L, j, k, N, O, P, Q, R, f, t, S int32
	var T, U, u, V, v, e, w, x, l, y, W, X, Y, Z, n, aa int32
	var ab, z, ac, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+24))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B == 7 {
		goto g
	}
	o = 20860192
h:
	h = A*36 + o
	if h == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+33)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	p = C
	q = D
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if E != 0 {
		goto d
	}
	r = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn3114(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		d = r
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if H == 28 {
		goto j
	}
	s = l1
k:
	J = Fn3117(m, l0, s, 20860240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = r
		goto b
	}
d:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(L)
	if q&1 != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != 0 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l1 == 0 {
		goto c
	}
	n = l1
o:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if aa == 28 {
		d = n
		goto b
	}
	Fn3072(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = Fn3071(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if z != 0 {
		n = z
		goto o
	}
c:
	d = 0
b:
	return d
f:
	p = 1
	q = 0
	goto i
g:
	o = 20859488
	goto h
a:
	return 0
j:
	I = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if I != 27 {
		goto d
	}
	s = i
	goto k
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		goto p
	}
q:
	if j != 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == N {
		goto t
	}
u:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == P {
		goto v
	}
w:
	Fn3037(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	f = l1
x:
	t = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if t == 28 {
		d = f
		goto b
	}
	if (p^-1|base.B2i32(t != 20))&1 == 0 {
		goto y
	}
z:
	Fn3072(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = Fn3071(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if u != 0 {
		f = u
		goto x
	}
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = j
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	goto s
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	goto u
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	goto w
y:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+36))
	if T == 0 {
		d = f
		goto b
	}
	goto z
m:
	e = v
A:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x != 0 {
		goto B
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Fn2969(m, Y, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if w != 0 {
		e = w
		goto A
	}
	goto n
B:
	l = x
C:
	y = *(*int32)(unsafe.Add(a, uint32(l)+40))
	Fn3034(m, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if y != 0 {
		l = y
		goto C
	}
	goto e
	goto e
}
func Fn3377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3119(m, s, t, 13)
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
	Fn3370(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = x
	goto g
h:
	Fn3371(m, l0)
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
	e = Fn3535(m, h, o)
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
func Fn3382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3119(m, H, l1, 31)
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
	Fn3119(m, t, u, 14)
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
	Fn3370(m, l0)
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
	Fn3371(m, l0)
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
func Fn3612(m *base.Module, l0 int32, l1 int32) {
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
	ao = Fn28022(m, c)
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
	Fn9530(m, J, N, 0, K, L)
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
	Q = 8512598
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
	ak = 22738196
t:
	*(*int32)(unsafe.Add(a, _consts[19])) = ak
	aN = 1
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto e
d:
	aq = *(*int32)(unsafe.Add(a, _consts[19]))
	O = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	e = Fn28022(m, O)
	a = m.M
	f = Fn9490(m, e&-8+24)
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
	Fn9529(m, D, C)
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
	G = Fn9547(m, l, 1)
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
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[21]))))
	Y = b + av
z:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[21]))))
	Z = Y + ax
y:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[21]))))
	aa = Z + az
x:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[21]))))
	ab = aa + aB
w:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+b-1))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[21]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[21]))))
	ac = aD + (ab + aF)
	if 108 < uint32(ac) {
		goto b
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(ac)+uint32(_consts[22]))))
	if ad < 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[23])))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aG = Fn28022(m, af)
	a = m.M
	if aG != b {
		goto b
	}
	aH = Fn28023(m, af, c, b)
	a = m.M
	if aH == 0 {
		z = ae
		goto h
	}
b:
	q = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn9538(m, 1, 8684265, h)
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
	s = 25488420
D:
	t = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if t == 0 {
		goto i
	}
	aI = Fn28022(m, t)
	a = m.M
	if aI != b {
		goto i
	}
	aJ = Fn28023(m, t, c, b)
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
	u = 25488416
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
	aK = Fn28022(m, x)
	a = m.M
	if aK != b {
		goto j
	}
	aL = Fn28023(m, c, x, b)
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
func Fn3677(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, w, c, n, o, x, g, y, z, p, q, A, b, h, r, s int32
	var t, B, i, j, k, l, C, D, e, f, E, F, G, H, I, J int32
	var K, u, L, N, O, P, Q, v int32
	_ = N
	d = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto g
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto h
	}
	p = 1
	q = Fn9547(m, g, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if q != 0 {
		b = q
		goto d
	}
	i = 9
	j = g
	k = p
	l = 4
e:
	Fn9530(m, i, k, 0, l, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	f = Fn3621(m, e, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	if f != 22731904 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if F&2 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G&64 != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
j:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	e = D
	goto c
g:
	o = 1
	Fn9529(m, o, 2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		i = o
		j = d
		k = d
		l = 0
		goto e
	}
a:
	return
d:
	if n == 1 {
		e = d
		goto c
	}
	h = l0 - -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if r == 6 {
		goto j
	}
	if r == 1 {
		e = d
		goto c
	}
	s = 2
	t = Fn9547(m, h, s)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto c
	}
	i = 9
	j = h
	k = s
	l = 5
	goto e
h:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	b = z
	goto d
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	J = *(*int32)(unsafe.Add(a, _consts[24]))
	K = *(*int32)(unsafe.Add(a, _consts[25]))
	u = Fn3936(m, b+16, I, f, f, J, K, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 25540280
	O = *(*int32)(unsafe.Add(a, _consts[26]))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[26])) = O + P
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	Q = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if Q&64 != 0 {
		goto k
	}
	v = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
k:
	v = 6
	goto l
}
func Fn3773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	s = int32(*(*uint16)(unsafe.Add(a, uint32((p*157+i+y)<<1)+uint32(_consts[27]))))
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
func Fn3821(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, uint32(l0&255<<2)+uint32(_consts[28])))
	if h < 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[28])))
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
	o = *(*int32)(unsafe.Add(a, uint32(l0&255<<(uint(f)%32))+uint32(_consts[28])))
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
func Fn3937(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, b, aq, c, u, ar, E, d, F, G, H, I, v, as, at, J int32
	var K, au, w, av, x, y, z, aw, e, L, N, ax, f, O, P, ay int32
	var g, Q, R, az, h, S, T, aA, i, U, V, aB, j, W, X, aC int32
	var A, Y, aD, Z, B, C, aE, k, aa, ab, aF, l, ac, ad, aG, n int32
	var ae, af, aH, o, ag, ah, aI, p, ai, aj, aJ, q, ak, al, aK, r int32
	var am, aL, an, s, t, D, ao, aM int32
	ap = m.G0
	b = ap - 48
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aq + 1
	c = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if c == 4 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l0 == -1 {
		goto g
	}
	switch c - 1 {
	case 0:
		goto b
	case 1:
		goto h
	case 2:
		goto i
	default:
		s = b
	}
a:
	D = (s - b) >> 2
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	ao = D
j:
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32))(m, b, ao, l2, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = x
e:
	m.G0 = b + 48
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if u == ar {
		goto k
	}
	w = u
l:
	av = 255
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + 1
	goto e
k:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	d = 1
	F = u - E - 16
	G = int32(uint32(F) >> (uint(d) % 32))
	if uint32(G) <= uint32(d) {
		goto m
	}
	H = G
n:
	I = H + F
	v = Fn9507(m, E, d, I, 17)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	if v == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	J = 16
	K = v + J
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = K + I
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = au - at + K - J
	goto l
m:
	H = d
	goto n
d:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	t = 1
	if c != t {
		D = t
		goto c
	}
	if x == 63 {
		D = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 63
	ao = t
	goto j
g:
	if c != 0 {
		goto b
	}
	s = b
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 120
	*(*int64)(unsafe.Add(a, uint32(b))) = 150323855398
	B = b | 12
	C = int32(uint32(l0) >> 28)
	if C != 0 {
		goto o
	}
	k = B
p:
	aa = int32(uint32(l0)>>24) & 15
	ab = aa | C
	if ab != 0 {
		goto q
	}
	l = k
r:
	ac = int32(uint32(l0)>>20) & 15
	ad = ac | ab
	if ad != 0 {
		goto s
	}
	n = l
t:
	ae = int32(uint32(l0)>>16) & 15
	af = ae | ad
	if af != 0 {
		goto u
	}
	o = n
v:
	ag = int32(uint32(l0)>>12) & 15
	ah = ag | af
	if ah != 0 {
		goto w
	}
	p = o
x:
	ai = int32(uint32(l0)>>8) & 15
	aj = ai | ah
	if aj != 0 {
		goto y
	}
	q = p
z:
	ak = int32(uint32(l0)>>4) & 15
	al = ak | aj
	if al != 0 {
		goto A
	}
	r = q
B:
	am = l0 & 15
	if am|al != 0 {
		goto C
	}
	an = 48
D:
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 59
	s = r + 8
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = 184683593813
	y = b | 8
	z = int32(uint32(l0) >> 28)
	if z != 0 {
		goto E
	}
	e = y
F:
	L = int32(uint32(l0)>>24) & 15
	N = L | z
	if N != 0 {
		goto G
	}
	f = e
H:
	O = int32(uint32(l0)>>20) & 15
	P = O | N
	if P != 0 {
		goto I
	}
	g = f
J:
	Q = int32(uint32(l0)>>16) & 15
	R = Q | P
	if R != 0 {
		goto K
	}
	h = g
L:
	S = int32(uint32(l0)>>12) & 15
	T = S | R
	if T != 0 {
		goto M
	}
	i = h
N:
	U = int32(uint32(l0)>>8) & 15
	V = U | T
	if V != 0 {
		goto O
	}
	j = i
P:
	W = int32(uint32(l0)>>4) & 15
	X = W | V
	if X != 0 {
		goto Q
	}
	A = j
R:
	Y = l0 & 15
	if Y|X != 0 {
		goto S
	}
	Z = 48
T:
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	s = A + 4
	goto a
E:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(z)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	e = y + 4
	goto F
G:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(L)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	f = e + 4
	goto H
I:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	g = f + 4
	goto J
K:
	az = int32(*(*int8)(unsafe.Add(a, uint32(Q)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	h = g + 4
	goto L
M:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(S)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	i = h + 4
	goto N
O:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(U)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	j = i + 4
	goto P
Q:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(W)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	A = j + 4
	goto R
S:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(Y)+uint32(_consts[29]))))
	Z = aD
	goto T
o:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	k = B + 4
	goto p
q:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(aa)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	l = k + 4
	goto r
s:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(ac)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	n = l + 4
	goto t
u:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(ae)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	o = n + 4
	goto v
w:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ag)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	p = o + 4
	goto x
y:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(ai)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	q = p + 4
	goto z
A:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ak)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	r = q + 4
	goto B
C:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(am)+uint32(_consts[29]))))
	an = aL
	goto D
}
func Fn3987(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if p == 8 {
		goto d
	}
	g = 0
e:
	r = Fn9566(m, o, g, 9069318, c+-16)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, c+-48)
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
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	I = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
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
	Fn4099(m, S, X, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4259(m *base.Module) int32 {
	a := m.M
	var e, b, d, u, v, g, w, x, y, z, f, c, A, B, C, D int32
	var E, h, i, j, k, l, F, G, H, I, J, n, K, L, o, p int32
	var q, r, s, N, O, P, Q, R, S int32
	var t int64
	e = m.G0
	b = e + -64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[32]))
	if d != 0 {
		goto e
	}
f:
	Fn4213(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if y != 1 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if z&1 == 0 {
		goto b
	}
	f = m.G0
	c = f + -64
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if A == 1 {
		goto g
	}
h:
	m.G0 = c - -64
	n = *(*int32)(unsafe.Add(a, _consts[36]))
	if n == -1 {
		goto c
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + -32
	K = Fn12031(m, n, 8, e+-48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != -1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[37]))
	p = *(*int32)(unsafe.Add(a, _consts[38]))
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
	N = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[39]))))
	O = *(*int32)(unsafe.Add(a, uint32(r)+20))
	P = Fn27883(m, N+24459168, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	Fn4144(m, 4, 9243329, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	S = 0
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(S)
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
	Fn9443(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	goto f
a:
	return 0
m:
	h = *(*int32)(unsafe.Add(a, _consts[37]))
	i = *(*int32)(unsafe.Add(a, _consts[38]))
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
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[39]))))
	G = *(*int32)(unsafe.Add(a, uint32(k)+20))
	H = Fn27883(m, F+24459168, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	I = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	Fn4146(m, 1, 9243252, c)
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
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f + -32
	C = *(*int32)(unsafe.Add(a, _consts[36]))
	D = Fn12031(m, C, 8, f+-48)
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
	j = 25711880
	*(*int32)(unsafe.Add(a, _consts[38])) = j
	k = j
	goto o
p:
	l = h
	goto q
i:
	q = 25711880
	*(*int32)(unsafe.Add(a, _consts[38])) = q
	r = q
	goto j
k:
	s = o
	goto l
}
func Fn4284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn4331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	g = Fn11258(m, 25546608, c, 5)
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
	f = 9156029
i:
	if l3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	s = Fn11854(m, 0, 8577725, b+16)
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
	h = *(*int32)(unsafe.Add(a, _consts[41]))
	w = Fn9574(m, b - -64, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[42]))
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9656(m, y, z, 8849590, 7, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[42]))
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9657(m, B, C, 8867211, 4, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11261(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	Fn9597(m, b+48, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn9591(m, b+48, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9651(m, h, I, 8639572, 9, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn11805(m, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn10011(m, b - -64)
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
	Fn9443(m, d)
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
	q = Fn11854(m, 0, 8571650, b+32)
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
	Fn8929(m, 0, 2, 8580673, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4454(m *base.Module, l0 int32) int32 {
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
	Fn9443(m, F)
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
	Fn11804(m, D)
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
	Fn4428(m, ac, l0, 8977052, 854)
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
func Fn4524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, k, T, U, V, W, X, b, Y, Z, p, aa, ab, ac, ad, ae int32
	var x, g, q, y, af, ag, z, ah, A, ai, B, C, l, aj, ak, D int32
	var r, c, al, am, an, ao, h, E, ap, F, aq, ar, as, at, s, G int32
	var n, au, av, H, i, t, I, aw, ax, ay, J, az, K, aA, L, N int32
	var o, aB, aC, O, u, d, aD, aE, aF, aG, v, e, j, f, aH, P int32
	var Q, R, aI, aJ, aK, w int32
	_, _ = ad, aH
	S = m.G0
	k = S - 16
	m.G0 = k
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if T&1 != 0 {
		goto k
	}
	W = Fn9498(m, 1, 52)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	b = W
l:
	Y = 123
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = Fn4525(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if p == 0 {
		goto m
	}
	x = 6
	if l1 == 0 {
		h = x
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = 1000
	y = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if af&4 != 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A+(ai|q)<<2)))
	if B == -1 {
		r = y
		goto c
	}
	C = B
o:
	l = C + A
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aj != q {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ak != 0 {
		goto e
	}
	c = l
f:
	if c == 0 {
		h = x
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if al == 4 {
		goto p
	}
	an = Fn11642(m, c, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = an
b:
	E = *(*int32)(unsafe.Add(a, _consts[43]))
	if E != 0 {
		goto q
	}
r:
	F = h | 64
s:
	aq = Fn20171(m, p, b, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn9443(m, p)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if aq != 0 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(s)+368)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+364)) = 3417
	G = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if G != 0 {
		goto u
	}
v:
	if l1 != 0 {
		goto w
	}
	e = 60000
x:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(j)+456)) = f
	aH = base.B2i32(f < e)
	if f < e {
		goto y
	}
	P = f
z:
	*(*int32)(unsafe.Add(a, uint32(j)+500)) = P
	if f < e {
		goto A
	}
	Q = 0
B:
	*(*int32)(unsafe.Add(a, uint32(j)+452)) = Q
	if f < e {
		goto C
	}
	R = 0
D:
	*(*int32)(unsafe.Add(a, uint32(j)+448)) = R
	aI = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	aK = aJ | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aK)
	w = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22763968
	m.G0 = k + 16
	return w
k:
	U = Fn9519(m, 1, 52)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		b = U
		goto l
	}
a:
	return 0
m:
	ab = *(*int32)(unsafe.Add(a, _consts[41]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	ad = Fn10008(m, ab, 0, 8567438, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = 0
	goto g
c:
	c = r
	goto f
n:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(q) < uint32(ag) {
		goto E
	}
F:
	c = 0
	goto f
E:
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[44]))))
	if ah != 0 {
		r = z + 16000
		goto c
	}
	goto F
G:
	r = y
	goto c
e:
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if D != -1 {
		C = D
		goto o
	}
	goto G
p:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	h = am
	goto b
q:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ap != 0 {
		F = h
		goto s
	}
	goto r
t:
	Fn4517(m, l0, 0, 8979637, 936)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	w = 0
	goto g
u:
	n = G
H:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(n)+152)))
	av = au&65532 | 2
	*(*uint16)(unsafe.Add(a, uint32(n)+152)) = uint16(av)
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if H != 0 {
		n = H
		goto H
	}
	goto v
w:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = 2
	I = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aw&4 != 0 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K+(aA|t)<<2)))
	if L == -1 {
		u = I
		goto d
	}
	N = L
J:
	o = N + K
	aB = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aB != t {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aC != 0 {
		goto h
	}
	d = o
i:
	if d == 0 {
		v = 60
		goto j
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aD == 4 {
		goto K
	}
	aF = Fn11642(m, d, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	v = aF
j:
	e = v * 1000
	goto x
d:
	d = u
	goto i
I:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(t) < uint32(ax) {
		goto L
	}
M:
	d = 0
	goto i
L:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	J = ay + 32
	az = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if az != 0 {
		u = J
		goto d
	}
	goto M
N:
	u = I
	goto d
h:
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if O != -1 {
		N = O
		goto J
	}
	goto N
K:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	v = aE
	goto j
y:
	P = e
	goto z
A:
	Q = j
	goto B
C:
	R = 14069
	goto D
}
func Fn4705(m *base.Module, l0 int32, l1 int32) {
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if o != 1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[47]))
	q = *(*int32)(unsafe.Add(a, _consts[48]))
	if p|q&8 == 0 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	t = Fn9561(m, s, 9289035, b)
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
	c = Fn4704(m, d, h)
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
	j = *(*int32)(unsafe.Add(a, _consts[50]))
	if j != 0 {
		e = j
		goto c
	}
	k = Fn9271(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = k
	e = k
c:
	f = Fn9269(m, c+16, 8992232, 8, 0, e)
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
	Fn9443(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	if f == 0 {
		goto k
	}
	G = Fn9256(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn9235(m, f, 3)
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
	K = *(*int32)(unsafe.Add(a, _consts[46]))
	m.T0[K].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
f:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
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
	w = Fn28030(m, d+16, 9215678)
	a = m.M
	if w != 0 {
		goto b
	}
	goto i
j:
	y = *(*int32)(unsafe.Add(a, _consts[51]))
	z = Fn11511(m, i, 8435396, y)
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
func Fn4819(m *base.Module, l0 int32) {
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
	Fn9443(m, e)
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
	o = Fn9235(m, g, 3)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		goto f
	}
a:
	return
g:
	q = Fn9235(m, h, 3)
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
	Fn9443(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto j
r:
	Fn28045(m, b)
	a = m.M
	goto c
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	H = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = H
	Fn11805(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto l
m:
	Fn28045(m, e)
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
	Fn9443(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto o
s:
	Fn28045(m, c)
	a = m.M
	goto d
p:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	if F&1 != 0 {
		goto t
	}
	Fn9443(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto q
t:
	Fn28045(m, f)
	a = m.M
	goto u
}
func Fn4952(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, s, u, 0, t, r)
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
	ag = Fn10008(m, B, B, 8492287, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
j:
	p = 1
	Fn9529(m, p, p)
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
	U = Fn10008(m, v, v, 8492287, b - -64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
r:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9573(m, d, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[52]))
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
	az = Fn10008(m, J, J, 8492287, b+16)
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
	an = Fn10008(m, C, C, 8492287, b+48)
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
	aJ = Fn10008(m, K, K, 8492287, b+32)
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
func Fn5334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn9547(m, e, l)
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
	Fn9530(m, w, v, 0, t, u)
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
	I = Fn28022(m, l1)
	a = m.M
	Fn5445(m, b+16, 2, l1, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K == 2 {
		goto k
	}
	Fn5446(m, b+16, 9068016, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn5446(m, b+16, 9110401, 3)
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
	Fn8929(m, 0, 2, 8890370, b)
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
	Fn9529(m, k, 2)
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
	D = Fn9553(m, g, b+12, p)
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
	Fn5484(m, b+16, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5481(m, b+16, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, x, b, y, l, z, g, A, B, n, o, C, p, q, D, h int32
	var i, j, k, E, e, F, r, G, H, s, I, t, J, c, u, K int32
	var L, N, O, v, P, Q, w, R, S, f int32
	d = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto f
	}
	g = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto g
	}
	n = 1
	o = Fn9547(m, g, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto d
	}
	h = g
	i = 4
	j = n
	k = 9
e:
	Fn9530(m, k, j, 0, i, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = -1
b:
	m.G0 = b + 32
	return f
h:
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	r = F + 1
	if r < 2 {
		f = -1
		goto b
	}
	Fn5445(m, b+16, r, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn5486(m, b+16, p, l1, l7)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s != 0 {
		goto i
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l5))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l6))) = S
	f = 0
	goto b
f:
	l = 2
	Fn9529(m, l, l)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		h = d
		i = d
		j = d
		k = 1
		goto e
	}
a:
	return 0
d:
	q = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 7 {
		goto h
	}
	h = q
	i = 6
	j = 2
	k = 9
	goto e
g:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	p = B
	goto d
i:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l7 != 0 {
		goto k
	}
	t = 0
l:
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = J
	u = s
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if K == 0 {
		goto c
	}
	if l4 != 0 {
		goto n
	}
	Fn5483(m, b+16, c, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	w = u - 1
	if w != 0 {
		c = c + (I<<1&8 ^ 24)
		u = w
		goto m
	}
	goto j
k:
	t = b + 14
	goto l
n:
	Fn5487(m, b+16, c, l1, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l7 == 0 {
		goto c
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l7))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if N == O {
		goto c
	}
	v = 0
	Fn8929(m, v, 2, 9288157, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = -1
	goto b
}
func Fn5625(m *base.Module, l0 int32, l1 int32) {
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
	z = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	if y == 8 {
		goto d
	}
	l = 0
e:
	A = Fn9566(m, x, l, 8702587, b)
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
	Fn5633(m, e, t)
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
	G = Fn28009(m, g+16, j+16, r)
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
func Fn5836(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn9553(m, d, b+12, j)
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
	Fn9530(m, l, n, o, o, k)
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
	Fn8929(m, q, 2, 9098236, q)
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
	Fn9529(m, 0, 1)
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
	Fn8929(m, r, 2, 8759290, r)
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
func Fn6131(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9565(m, o, 8389924, b+16)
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
	v = Fn9570(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	x = 25638380
	y = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = c
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = Fn11586(m, c, z, 1, b+36)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = y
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
	Fn11805(m, d)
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
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	if h != 0 {
		goto i
	}
j:
	i = 0
	Fn11878(m, i, 8491231, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	if s == t {
		goto b
	}
	goto j
e:
	Fn9985(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	E = *(*int32)(unsafe.Add(a, _consts[54]))
	F = Fn10008(m, E, 0, 8440476, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	J = Fn10106(m, j, I, 0)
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
	O = Fn10072(m, k, N, 0)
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
func Fn6185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, f, V, s, W, g, X, d, t, b, u, h, Y, v, Z, o int32
	var p, w, x, y, i, z, j, A, aa, B, ab, C, ac, D, ad, ae int32
	var af, E, F, G, H, ag, k, I, ah, ai, aj, ak, c, al, e, J int32
	var am, an, K, ao, ap, L, aq, q, r, N, O, P, l, Q, n, R int32
	var S, T int32
	_ = aj
	U = m.G0
	f = U - 16
	m.G0 = f
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 1 {
		goto i
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 8 {
		goto j
	}
	B = t
k:
	if B&255 == 6 {
		goto l
	}
	C = Fn9547(m, d, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if C != 0 {
		k = C
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[56]))
	if D == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn9530(m, 5, 1, ae+16, 0, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
i:
	s = 1
	Fn9529(m, s, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto b
	}
a:
	return
f:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(al-16)))
	if e == 0 {
		goto n
	}
	if e == c {
		goto o
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ap&1 != 0 {
		goto p
	}
	P = e
q:
	l = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(l == c)
	if l == c {
		n = Q
		goto d
	}
	if l != 0 {
		P = l
		goto q
	}
	n = Q
d:
	R = n
r:
	if R != 0 {
		goto s
	}
	S = 2
t:
	T = S
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	goto b
c:
	I = Fn10044(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if I != 0 {
		c = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	ai = *(*int32)(unsafe.Add(a, _consts[54]))
	aj = Fn10008(m, ai, 0, 8440695, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
g:
	G = *(*int32)(unsafe.Add(a, uint32(F-16)))
	if G != 0 {
		c = G
		goto f
	}
	H = 0
	Fn11878(m, H, 8491163, H)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E != 0 {
		F = E
		goto g
	}
	k = 0
	goto c
j:
	b = *(*int32)(unsafe.Add(a, _consts[56]))
	if b == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if h == b {
		F = u
		goto g
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Y&1 != 0 {
		goto v
	}
	y = h
w:
	i = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(i == b)
	if i == b {
		j = z
		goto e
	}
	if i != 0 {
		y = i
		goto w
	}
	j = z
e:
	A = j
x:
	if A != 0 {
		goto h
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	B = aa
	goto k
v:
	v = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if v == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+288))
	o = Z
	p = v - 1
z:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = base.B2i32(w == b)
	if w == b {
		j = x
		goto e
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto z
	}
	j = x
	goto e
y:
	A = 0
	goto x
l:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	k = ab
	goto c
m:
	Fn9530(m, 9, 1, 0, 34, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
n:
	J = *(*int32)(unsafe.Add(a, _consts[52]))
	if J != 0 {
		goto A
	}
B:
	K = 0
	Fn11878(m, K, 8491231, K)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
A:
	am = *(*int32)(unsafe.Add(a, uint32(J)+16))
	an = *(*int32)(unsafe.Add(a, _consts[54]))
	if am == an {
		goto b
	}
	goto B
o:
	T = 2
	goto u
p:
	L = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if L == 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+288))
	q = aq
	r = L - 1
D:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	O = base.B2i32(N == c)
	if N == c {
		n = O
		goto d
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto D
	}
	n = O
	goto d
C:
	R = 0
	goto r
s:
	S = 3
	goto t
}
func Fn6241(m *base.Module, l0 int32, l1 int32) {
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
	U = Fn11261(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	x = *(*int32)(unsafe.Add(a, _consts[57]))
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
	ag = Fn11310(m, A, af, b+8)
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
	Fn9528(m)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto c
	}
b:
	return
h:
	v = *(*int32)(unsafe.Add(a, _consts[52]))
	if v != 0 {
		goto r
	}
s:
	w = 0
	Fn11878(m, w, 8491231, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto c
r:
	R = *(*int32)(unsafe.Add(a, uint32(v)+16))
	S = *(*int32)(unsafe.Add(a, _consts[54]))
	if R == S {
		goto c
	}
	goto s
d:
	ai = Fn11293(m, A, f, b+8)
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
func Fn6301(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, w, b, c, h, i, x, y, z, j, A, B, k, C, D, l int32
	var E, n, F, G, o, p, d, q, H, I, J, K, r, L, N, s int32
	var t, e, u, v, O, f, P, Q int32
	var R int64
	_ = F
	g = 0
	w = m.G0
	b = w - 192
	m.G0 = b
	c = g
	h = -1
	i = g
d:
	if h != 1 {
		goto e
	}
	d = c
	q = i
f:
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
	*(*int32)(unsafe.Add(a, _consts[59])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	Fn11862(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 192
	return
a:
	N = int32(m.ExcTag)
	R = int64(m.ExcVals[0])
	m.ExcPending = 0
	if N == 0 {
		goto h
	}
	m.ExcPending = 1
i:
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		goto j
	}
k:
	z = *(*int32)(unsafe.Add(a, _consts[58]))
	if z != 2 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, _consts[60]))
	if B == 0 {
		goto m
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if D == 0 {
		goto n
	}
	n = 0
	*(*uint8)(unsafe.Add(a, _consts[61])) = uint8(n)
	F = 25638312
	G = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = b + 16
	o = b + 16
	p = b + 12
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	d = G
	q = n
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	Fn9528(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	j = 0
	Fn11878(m, j, 8776714, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	k = 0
	Fn11878(m, k, 8604912, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	l = 0
	Fn8929(m, l, 2, 8685738, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	H = *(*int32)(unsafe.Add(a, _consts[60]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, 25551652)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = d
	if J != 0 {
		goto p
	}
	r = 3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	goto b
p:
	r = 2
	goto q
h:
	s = int32(R)
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	u = b + 12
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v == 0 {
		goto c
	}
	if u == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O == u {
		goto r
	}
	f = 0
s:
	if f != 0 {
		goto t
	}
	Fn12165(m, e, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	f = v
	goto s
t:
	P = *(*int32)(unsafe.Add(a, uint32(b)+188))
	c = P
	h = f
	i = t
	goto d
}
func Fn6487(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9565(m, i, 8509706, b)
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
	c = Fn9490(m, e&-8+24)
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
	C = Fn27511(m, c+32, f, y, g, z, A)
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
	l = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6481(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, p, 2, 8749791, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, s, 3, 8747408, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(a, _consts[62]))
	v = Fn9987(m, u, 8424513, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	Fn27549(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6541(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, d, D, e, E, F, f int32
	var g, h, l, i, G, n, H, o, I, p, J, q, r, K, L, s int32
	var N, c, k, j, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var t, aa, ab, ac, ad, ae int32
	u = m.G0
	b = u - 32
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	w = Fn9565(m, v, 8580701, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A != 32 {
		goto d
	}
	d = Fn9468(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = m.G0
	f = F - 160
	m.G0 = f
	g = -32
e:
	h = g + e
	l = 32
	i = g + E
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	*(*uint8)(unsafe.Add(a, uint32(h+l))) = uint8(G)
	n = 33
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i+n))))
	*(*uint8)(unsafe.Add(a, uint32(h+n))) = uint8(H)
	o = 34
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i+o))))
	*(*uint8)(unsafe.Add(a, uint32(h+o))) = uint8(I)
	p = 35
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i+p))))
	*(*uint8)(unsafe.Add(a, uint32(h+p))) = uint8(J)
	q = g + 4
	if q != 0 {
		g = q
		goto e
	}
	r = d + 47
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	L = K & 127
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(L)
	Fn27495(m, f, e)
	a = m.M
	Fn27504(m, e, f)
	a = m.M
	s = 0
	N = m.G0
	c = N - 16
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(s)
	k = s
f:
	j = e + k
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	Q = O | P
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	T = R | S
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	W = U | V
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	Z = X | Y
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(Z)
	t = k + 4
	if 32 != t {
		k = t
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	m.G0 = f + 160
	if int32(uint32(aa-1)>>31) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(ae)
b:
	m.G0 = b + 32
	return
a:
	return
c:
	y = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6481(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
d:
	B = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, B, 1, 8749477, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	Fn9443(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ac = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, ac, 1, 8633694, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cK, c, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, ax, cX int32
	var cY, cZ, c0, c1, c2, ay, be, b, az, e, d, c3, c4, X, c5, c6 int32
	var bf, bg, c7, Y, G, Z, aA, bh, bi, c8, aB, aa, aC, aD, c9, bj int32
	var ab, bk, aE, i, j, bl, bm, da, db, bn, bo, dc, dd, bp, bq, H int32
	var de, df, br, I, ac, J, aF, ad, bs, bt, dg, aG, ae, aH, aI, dh int32
	var bu, af, bv, aJ, k, l, bw, di, bx, by, dj, dk, bz, dl, bA, bB int32
	var K, dm, dn, bC, L, ag, N, aK, ah, bD, bE, do, aL, ai, aM, aN int32
	var dp, bF, aj, bG, aO, n, o, bH, dq, bI, bJ, dr, ds, bK, dt, bL int32
	var bM, O, du, dv, bN, P, ak, Q, aP, al, bO, bP, dw, aQ, am, aR int32
	var aS, dx, bQ, an, bR, aT, p, q, bS, dy, bT, bU, dz, dA, bV, dB int32
	var bW, bX, aU, aV, bY, bZ, aW, r, ao, s, dC, dD, dE, b0, b1, b2 int32
	var t, aX, u, ap, dF, dG, dH, b3, b4, b5, v, aY, w, aq, dI, dJ int32
	var dK, b6, b7, b8, x, aZ, y, ar, dL, dM, dN, b9, ca, cb, z, a0 int32
	var A, as, dO, dP, dQ, cc, cd, ce, B, a1, C, at, dR, dS, dT, cf int32
	var cg, ch, R, ci, S, cj, dU, ck, a2, au, cl, g, h, dV, dW, f int32
	var a3, cm, D, av, a4, cn, co, cp, a5, cq, cr, cs, ct, T, U, cu int32
	var cv, a6, a7, cw, dX, a8, cx, cy, cz, a9, cA, E, F, cB, dY, cC int32
	var cD, dZ, d0, cE, d1, cF, cG, aw, ba, cH, bb, bc, cI, d2, bd, d3 int32
	var d4, d5, V, W, d6, cJ, d7 int32
	var d8, d9 int64
	_, _, _, _, _, _, _, _ = dE, dH, dK, dN, dQ, dT, dU, d4
	cK = m.G0
	c = cK - 128
	m.G0 = c
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 124
	cM = Fn9565(m, cL, 8514543, c)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == -1 {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cQ != 16 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if cT != 48 {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ax = 0
	cX = Fn27543(m, c+80, 24, cW, 48, ax, ax, ax)
	a = m.M
	if cX != 0 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	c1 = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[c1].(func(*base.Module, int32, int32, int32))(m, c - -64, c+80, c0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ay = c + 16
	be = -64
	b = c - be
	az = 0
	e = m.G0
	d = e + be
	d8 = *(*int64)(unsafe.Add(a, uint32(b)))
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(b+8))))
	if d8|(d9^4294901760) != 0 {
		goto q
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	Y = c7
	G = az
	Z = d
	aA = 1
r:
	bh = 10
	bi = base.I32_div_u_s(Y, bh)
	c8 = Y - bi*bh | 48
	*(*uint8)(unsafe.Add(a, uint32(G+(e+-4)))) = uint8(c8)
	aB = 1
	aa = G + aB
	if 9 < uint32(Y) {
		Y = bi
		G = aa
		Z = Z + aB
		aA = aA + aB
		goto r
	}
	if 2147483646 < uint32(G) {
		H = d
		goto d
	}
	if (Z+1)&3 != 0 {
		goto s
	}
	bk = aa
	aE = d
t:
	if uint32(G) < 3 {
		H = aE
		goto d
	}
	i = bk + d + 56
	j = aE
u:
	bl = 3
	bm = j + bl
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(da)
	db = int32(*(*uint8)(unsafe.Add(a, uint32(i+bl))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(db)
	bn = 1
	bo = 2
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(i+bo))))
	*(*uint8)(unsafe.Add(a, uint32(j+bn))) = uint8(dc)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(i+bn))))
	*(*uint8)(unsafe.Add(a, uint32(j+bo))) = uint8(dd)
	bp = 4
	bq = j + bp
	if bm != Z {
		i = i - bp
		j = bq
		goto u
	}
	H = bq
d:
	de = 46
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(de)
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	br = 1
	I = H + br
	ac = df
	J = 0
	aF = br
	ad = I
v:
	bs = 10
	bt = base.I32_div_u_s(ac, bs)
	dg = ac - bt*bs | 48
	*(*uint8)(unsafe.Add(a, uint32(J+(e+-4)))) = uint8(dg)
	aG = 1
	ae = J + aG
	if 9 < uint32(ac) {
		ac = bt
		J = ae
		aF = aF + aG
		ad = ad + aG
		goto v
	}
	if 2147483646 < uint32(J) {
		K = I
		goto e
	}
	if (ad-H)&3 != 0 {
		goto w
	}
	bv = ae
	aJ = I
x:
	if uint32(J) < 3 {
		K = aJ
		goto e
	}
	k = bv + d + 56
	l = aJ
y:
	bw = 3
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k+bw))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(di)
	bx = 1
	by = 2
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(k+by))))
	*(*uint8)(unsafe.Add(a, uint32(l+bx))) = uint8(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(k+bx))))
	*(*uint8)(unsafe.Add(a, uint32(l+by))) = uint8(dk)
	bz = l + bw
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(dl)
	bA = 4
	bB = l + bA
	if bz != ad {
		k = k - bA
		l = bB
		goto y
	}
	K = bB
e:
	dm = 46
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(dm)
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	bC = 1
	L = K + bC
	ag = dn
	N = 0
	aK = bC
	ah = L
z:
	bD = 10
	bE = base.I32_div_u_s(ag, bD)
	do = ag - bE*bD | 48
	*(*uint8)(unsafe.Add(a, uint32(N+(e+-4)))) = uint8(do)
	aL = 1
	ai = N + aL
	if 9 < uint32(ag) {
		ag = bE
		N = ai
		aK = aK + aL
		ah = ah + aL
		goto z
	}
	if 2147483646 < uint32(N) {
		O = L
		goto f
	}
	if (ah-K)&3 != 0 {
		goto A
	}
	bG = ai
	aO = L
B:
	if uint32(N) < 3 {
		O = aO
		goto f
	}
	n = bG + d + 56
	o = aO
C:
	bH = 3
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n+bH))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dq)
	bI = 1
	bJ = 2
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(n+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(o+bI))) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(n+bI))))
	*(*uint8)(unsafe.Add(a, uint32(o+bJ))) = uint8(ds)
	bK = o + bH
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(dt)
	bL = 4
	bM = o + bL
	if bK != ah {
		n = n - bL
		o = bM
		goto C
	}
	O = bM
f:
	du = 46
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(du)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	bN = 1
	P = O + bN
	ak = dv
	Q = 0
	aP = bN
	al = P
D:
	bO = 10
	bP = base.I32_div_u_s(ak, bO)
	dw = ak - bP*bO | 48
	*(*uint8)(unsafe.Add(a, uint32(Q+(e+-4)))) = uint8(dw)
	aQ = 1
	am = Q + aQ
	if 9 < uint32(ak) {
		ak = bP
		Q = am
		aP = aP + aQ
		al = al + aQ
		goto D
	}
	if 2147483646 < uint32(Q) {
		aU = P
		goto g
	}
	if (al-O)&3 != 0 {
		goto E
	}
	bR = am
	aT = P
F:
	if uint32(Q) < 3 {
		aU = aT
		goto g
	}
	p = bR + d + 56
	q = aT
G:
	bS = 3
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p+bS))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dy)
	bT = 1
	bU = 2
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(p+bU))))
	*(*uint8)(unsafe.Add(a, uint32(q+bT))) = uint8(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(p+bT))))
	*(*uint8)(unsafe.Add(a, uint32(q+bU))) = uint8(dA)
	bV = q + bS
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(dB)
	bW = 4
	bX = q + bW
	if al != bV {
		p = p - bW
		q = bX
		goto G
	}
	aU = bX
g:
	aV = aU - d
	if uint32(aV) < 46 {
		goto H
	}
	bd = 0
h:
	if bd == 0 {
		goto I
	}
	V = Fn28022(m, c+16)
	a = m.M
	W = Fn9490(m, V&-8+24)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	cJ = W + 16
	if V != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(V+cJ))) = uint8(d7)
b:
	m.G0 = c + 128
	return
a:
	return
m:
	cO = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6481(m, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto b
n:
	cR = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, cR, 2, 8748008, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
o:
	cU = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, cU, 1, 8433488, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
p:
	cY = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, cY, 1, 8433488, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
i:
	if bc != 0 {
		goto L
	}
M:
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+cI))) = uint8(d2)
	bd = ay
	goto h
H:
	bc = aV + 1
	cI = aV
	goto i
j:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if dC|dD != 0 {
		goto N
	}
	if ao < 0 {
		goto O
	}
	b2 = ao
P:
	t = s
	aX = aW
	u = r + 1
	ap = b2
Q:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if dF|dG != 0 {
		goto R
	}
	if ap < 0 {
		goto S
	}
	b5 = ap
T:
	v = t
	aY = aX
	w = u + 1
	aq = b5
U:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if dI|dJ != 0 {
		goto V
	}
	if aq < 0 {
		goto W
	}
	b8 = aq
X:
	x = v
	aZ = aY
	y = w + 1
	ar = b8
Y:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if dL|dM != 0 {
		goto Z
	}
	if ar < 0 {
		goto aa
	}
	cb = ar
ab:
	z = x
	a0 = aZ
	A = y + 1
	as = cb
ac:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if dO|dP != 0 {
		goto ad
	}
	if as < 0 {
		goto ae
	}
	ce = as
af:
	B = z
	a1 = a0
	C = A + 1
	at = ce
ag:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if dR|dS != 0 {
		goto ah
	}
	if at < 0 {
		goto ai
	}
	ch = at
aj:
	R = B
	ci = a1
	S = C + 1
	cj = ch
ak:
	dU = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto al
	}
	ck = ci
am:
	if uint32(R) < uint32(S) {
		goto an
	}
	a2 = R
ao:
	if uint32(a2) < 2 {
		goto ap
	}
	au = ck
aq:
	cl = au + a2
	g = d
	h = az
ar:
	if au == h {
		goto as
	}
	if h == 0 {
		f = g
		goto k
	}
	if base.B2i32(h == cl)&base.B2i32(0 <= au) != 0 {
		f = g
		goto k
	}
	dW = 58
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dW)
	f = g + 1
k:
	a3 = 1
	cm = b + h<<(uint(a3)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(cm+a3))))
	a4 = av & 15
	if uint32(a4) < 10 {
		goto at
	}
	cn = a4 + 87
au:
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cn)
	if uint32(av|D<<8) < 16 {
		T = a3
		U = f
		goto c
	}
	co = int32(uint32(av) >> 4)
	if uint32(av) < 160 {
		goto av
	}
	cp = co + 87
aw:
	*(*uint8)(unsafe.Add(a, uint32(d)+61)) = uint8(cp)
	if D == 0 {
		goto ax
	}
	a5 = D & 15
	if uint32(a5) < 10 {
		goto ay
	}
	cq = a5 + 87
az:
	*(*uint8)(unsafe.Add(a, uint32(d)+62)) = uint8(cq)
	if uint32(D) < 16 {
		goto aA
	}
	cr = 4
	cs = int32(uint32(D) >> (uint(cr) % 32))
	if uint32(D) < 160 {
		goto aB
	}
	ct = cs + 87
aC:
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(ct)
	T = cr
	U = f + 3
c:
	cu = U - f
	cv = (cu + 1) & 3
	if cv != 0 {
		goto aD
	}
	a9 = f
	cA = T
aE:
	if uint32(cu) < 3 {
		aw = a9
		ba = h
		goto l
	}
	E = a9
	F = cA + (e + -8)
aF:
	cB = 3
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(F+cB))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dY)
	cC = 1
	cD = 2
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(F+cD))))
	*(*uint8)(unsafe.Add(a, uint32(E+cC))) = uint8(dZ)
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(F+cC))))
	*(*uint8)(unsafe.Add(a, uint32(E+cD))) = uint8(d0)
	cE = E + cB
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(d1)
	cF = 4
	cG = E + cF
	if cE != U {
		E = cG
		F = F - cF
		goto aF
	}
	aw = cG
	ba = h
l:
	cH = ba + 1
	if cH < 8 {
		g = aw
		h = cH
		goto ar
	}
	bb = aw - d
	if uint32(bb) < 46 {
		bc = bb
		cI = bb
		goto i
	}
	bd = 0
	goto h
aG:
	if X != 0 {
		goto aH
	}
	bY = 2
aI:
	bZ = 0
	aW = -1
	r = bY
	ao = base.B2i32(X != bZ)
	s = bZ
	goto j
q:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = c3 | c4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c5|c6 == 0 {
		goto aG
	}
	bf = -1
	if X != 0 {
		goto aJ
	}
	bg = 0
aK:
	aW = bg
	r = az
	ao = bf
	s = base.B2i32(X == 0)
	goto j
aJ:
	bg = bf
	goto aK
s:
	aC = 0
	aD = e + -5
aL:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aD))))
	*(*uint8)(unsafe.Add(a, uint32(aC+d))) = uint8(c9)
	bj = 1
	ab = aC + bj
	if aA&3 != ab {
		aC = ab
		aD = aD - bj
		goto aL
	}
	bk = aa - ab
	aE = ab + d
	goto t
w:
	aH = 0
	aI = e + -5
aM:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aI))))
	*(*uint8)(unsafe.Add(a, uint32(aH+I))) = uint8(dh)
	bu = 1
	af = aH + bu
	if aF&3 != af {
		aH = af
		aI = aI - bu
		goto aM
	}
	bv = ae - af
	aJ = af + I
	goto x
A:
	aM = 0
	aN = e + -5
aN:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aN))))
	*(*uint8)(unsafe.Add(a, uint32(aM+L))) = uint8(dp)
	bF = 1
	aj = aM + bF
	if aK&3 != aj {
		aM = aj
		aN = aN - bF
		goto aN
	}
	bG = ai - aj
	aO = aj + L
	goto B
E:
	aR = 0
	aS = e + -5
aO:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(am+aS))))
	*(*uint8)(unsafe.Add(a, uint32(aR+P))) = uint8(dx)
	bQ = 1
	an = aR + bQ
	if aP&3 != an {
		aR = an
		aS = aS - bQ
		goto aO
	}
	bR = am - an
	aT = an + P
	goto F
aH:
	bY = 1
	goto aI
N:
	dE = base.B2i32(uint32(s) < uint32(r))
	if uint32(s) < uint32(r) {
		goto aP
	}
	b0 = s
aQ:
	if uint32(s) < uint32(r) {
		goto aR
	}
	b1 = aW
aS:
	t = b0
	aX = b1
	u = 0
	ap = -1
	goto Q
aP:
	b0 = r
	goto aQ
aR:
	b1 = ao
	goto aS
O:
	b2 = 2
	goto P
R:
	dH = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto aT
	}
	b3 = t
aU:
	if uint32(t) < uint32(u) {
		goto aV
	}
	b4 = aX
aW:
	v = b3
	aY = b4
	w = 0
	aq = -1
	goto U
aT:
	b3 = u
	goto aU
aV:
	b4 = ap
	goto aW
S:
	b5 = 3
	goto T
V:
	dK = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto aX
	}
	b6 = v
aY:
	if uint32(v) < uint32(w) {
		goto aZ
	}
	b7 = aY
a0:
	x = b6
	aZ = b7
	y = 0
	ar = -1
	goto Y
aX:
	b6 = w
	goto aY
aZ:
	b7 = aq
	goto a0
W:
	b8 = 4
	goto X
Z:
	dN = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto a1
	}
	b9 = x
a2:
	if uint32(x) < uint32(y) {
		goto a3
	}
	ca = aZ
a4:
	z = b9
	a0 = ca
	A = 0
	as = -1
	goto ac
a1:
	b9 = y
	goto a2
a3:
	ca = ar
	goto a4
aa:
	cb = 5
	goto ab
ad:
	dQ = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto a5
	}
	cc = z
a6:
	if uint32(z) < uint32(A) {
		goto a7
	}
	cd = a0
a8:
	B = cc
	a1 = cd
	C = 0
	at = -1
	goto ag
a5:
	cc = A
	goto a6
a7:
	cd = as
	goto a8
ae:
	ce = 6
	goto af
ah:
	dT = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto a9
	}
	cf = B
ba:
	if uint32(B) < uint32(C) {
		goto bb
	}
	cg = a1
bc:
	R = cf
	ci = cg
	S = 0
	cj = -1
	goto ak
a9:
	cf = C
	goto ba
bb:
	cg = at
	goto bc
ai:
	ch = 7
	goto aj
al:
	ck = cj
	goto am
an:
	a2 = S
	goto ao
ap:
	au = -1
	goto aq
as:
	dV = 14906
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dV)
	aw = g + 2
	ba = cl - 1
	goto l
at:
	cn = a4 | 48
	goto au
av:
	cp = co | 48
	goto aw
ax:
	T = 2
	U = f + 1
	goto c
ay:
	cq = a5 | 48
	goto az
aA:
	T = 3
	U = f + 2
	goto c
aB:
	ct = cs | 48
	goto aC
aD:
	a6 = f
	a7 = T
	cw = cv
bd:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(a7+(e+-5)))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(dX)
	a8 = 1
	cx = a6 + a8
	cy = a7 - a8
	cz = cw - a8
	if cz != 0 {
		a6 = cx
		a7 = cy
		cw = cz
		goto bd
	}
	a9 = cx
	cA = cy
	goto aE
L:
	base.MemoryCopy(m, ay, d, bc)
	goto M
I:
	d3 = *(*int32)(unsafe.Add(a, _consts[62]))
	d4 = Fn9987(m, d3, 8591181, 0)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto b
J:
	base.MemoryCopy(m, cJ, c+16, V)
	goto K
}
func Fn6580(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn9565(m, e, 8514543, b)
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
	p = Fn27546(m, b+144, n, o)
	a = m.M
	if p != 0 {
		goto e
	}
	Fn27541(m, b+128, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+164))
	u = *(*int32)(unsafe.Add(a, _consts[64]))
	m.T0[u].(func(*base.Module, int32, int32, int32, int32))(m, b+96, b+144, b+128, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn27542(m, b+16, 65, b+96, 32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = Fn9471(m)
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
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6481(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, k, 2, 8747514, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, q, 1, 8510929, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6581(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cK, c, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, ax, cX int32
	var cY, cZ, c0, c1, c2, ay, be, b, az, e, d, c3, c4, X, c5, c6 int32
	var bf, bg, c7, Y, G, Z, aA, bh, bi, c8, aB, aa, aC, aD, c9, bj int32
	var ab, bk, aE, i, j, bl, bm, da, db, bn, bo, dc, dd, bp, bq, H int32
	var de, df, br, I, ac, J, aF, ad, bs, bt, dg, aG, ae, aH, aI, dh int32
	var bu, af, bv, aJ, k, l, bw, di, bx, by, dj, dk, bz, dl, bA, bB int32
	var K, dm, dn, bC, L, ag, N, aK, ah, bD, bE, do, aL, ai, aM, aN int32
	var dp, bF, aj, bG, aO, n, o, bH, dq, bI, bJ, dr, ds, bK, dt, bL int32
	var bM, O, du, dv, bN, P, ak, Q, aP, al, bO, bP, dw, aQ, am, aR int32
	var aS, dx, bQ, an, bR, aT, p, q, bS, dy, bT, bU, dz, dA, bV, dB int32
	var bW, bX, aU, aV, bY, bZ, aW, r, ao, s, dC, dD, dE, b0, b1, b2 int32
	var t, aX, u, ap, dF, dG, dH, b3, b4, b5, v, aY, w, aq, dI, dJ int32
	var dK, b6, b7, b8, x, aZ, y, ar, dL, dM, dN, b9, ca, cb, z, a0 int32
	var A, as, dO, dP, dQ, cc, cd, ce, B, a1, C, at, dR, dS, dT, cf int32
	var cg, ch, R, ci, S, cj, dU, ck, a2, au, cl, g, h, dV, dW, f int32
	var a3, cm, D, av, a4, cn, co, cp, a5, cq, cr, cs, ct, T, U, cu int32
	var cv, a6, a7, cw, dX, a8, cx, cy, cz, a9, cA, E, F, cB, dY, cC int32
	var cD, dZ, d0, cE, d1, cF, cG, aw, ba, cH, bb, bc, cI, d2, bd, d3 int32
	var d4, d5, V, W, d6, cJ, d7 int32
	var d8, d9 int64
	_, _, _, _, _, _, _, _ = dE, dH, dK, dN, dQ, dT, dU, d4
	cK = m.G0
	c = cK - 128
	m.G0 = c
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 124
	cM = Fn9565(m, cL, 8514543, c)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == -1 {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cQ != 32 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if cT != 64 {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ax = 0
	cX = Fn27543(m, c+80, 32, cW, 64, ax, ax, ax)
	a = m.M
	if cX != 0 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	c1 = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[c1].(func(*base.Module, int32, int32, int32))(m, c - -64, c+80, c0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ay = c + 16
	be = -64
	b = c - be
	az = 0
	e = m.G0
	d = e + be
	d8 = *(*int64)(unsafe.Add(a, uint32(b)))
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(b+8))))
	if d8|(d9^4294901760) != 0 {
		goto q
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	Y = c7
	G = az
	Z = d
	aA = 1
r:
	bh = 10
	bi = base.I32_div_u_s(Y, bh)
	c8 = Y - bi*bh | 48
	*(*uint8)(unsafe.Add(a, uint32(G+(e+-4)))) = uint8(c8)
	aB = 1
	aa = G + aB
	if 9 < uint32(Y) {
		Y = bi
		G = aa
		Z = Z + aB
		aA = aA + aB
		goto r
	}
	if 2147483646 < uint32(G) {
		H = d
		goto d
	}
	if (Z+1)&3 != 0 {
		goto s
	}
	bk = aa
	aE = d
t:
	if uint32(G) < 3 {
		H = aE
		goto d
	}
	i = bk + d + 56
	j = aE
u:
	bl = 3
	bm = j + bl
	da = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(da)
	db = int32(*(*uint8)(unsafe.Add(a, uint32(i+bl))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(db)
	bn = 1
	bo = 2
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(i+bo))))
	*(*uint8)(unsafe.Add(a, uint32(j+bn))) = uint8(dc)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(i+bn))))
	*(*uint8)(unsafe.Add(a, uint32(j+bo))) = uint8(dd)
	bp = 4
	bq = j + bp
	if bm != Z {
		i = i - bp
		j = bq
		goto u
	}
	H = bq
d:
	de = 46
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(de)
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	br = 1
	I = H + br
	ac = df
	J = 0
	aF = br
	ad = I
v:
	bs = 10
	bt = base.I32_div_u_s(ac, bs)
	dg = ac - bt*bs | 48
	*(*uint8)(unsafe.Add(a, uint32(J+(e+-4)))) = uint8(dg)
	aG = 1
	ae = J + aG
	if 9 < uint32(ac) {
		ac = bt
		J = ae
		aF = aF + aG
		ad = ad + aG
		goto v
	}
	if 2147483646 < uint32(J) {
		K = I
		goto e
	}
	if (ad-H)&3 != 0 {
		goto w
	}
	bv = ae
	aJ = I
x:
	if uint32(J) < 3 {
		K = aJ
		goto e
	}
	k = bv + d + 56
	l = aJ
y:
	bw = 3
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k+bw))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(di)
	bx = 1
	by = 2
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(k+by))))
	*(*uint8)(unsafe.Add(a, uint32(l+bx))) = uint8(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(k+bx))))
	*(*uint8)(unsafe.Add(a, uint32(l+by))) = uint8(dk)
	bz = l + bw
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(dl)
	bA = 4
	bB = l + bA
	if bz != ad {
		k = k - bA
		l = bB
		goto y
	}
	K = bB
e:
	dm = 46
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(dm)
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	bC = 1
	L = K + bC
	ag = dn
	N = 0
	aK = bC
	ah = L
z:
	bD = 10
	bE = base.I32_div_u_s(ag, bD)
	do = ag - bE*bD | 48
	*(*uint8)(unsafe.Add(a, uint32(N+(e+-4)))) = uint8(do)
	aL = 1
	ai = N + aL
	if 9 < uint32(ag) {
		ag = bE
		N = ai
		aK = aK + aL
		ah = ah + aL
		goto z
	}
	if 2147483646 < uint32(N) {
		O = L
		goto f
	}
	if (ah-K)&3 != 0 {
		goto A
	}
	bG = ai
	aO = L
B:
	if uint32(N) < 3 {
		O = aO
		goto f
	}
	n = bG + d + 56
	o = aO
C:
	bH = 3
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n+bH))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(dq)
	bI = 1
	bJ = 2
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(n+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(o+bI))) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(n+bI))))
	*(*uint8)(unsafe.Add(a, uint32(o+bJ))) = uint8(ds)
	bK = o + bH
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(dt)
	bL = 4
	bM = o + bL
	if bK != ah {
		n = n - bL
		o = bM
		goto C
	}
	O = bM
f:
	du = 46
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(du)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	bN = 1
	P = O + bN
	ak = dv
	Q = 0
	aP = bN
	al = P
D:
	bO = 10
	bP = base.I32_div_u_s(ak, bO)
	dw = ak - bP*bO | 48
	*(*uint8)(unsafe.Add(a, uint32(Q+(e+-4)))) = uint8(dw)
	aQ = 1
	am = Q + aQ
	if 9 < uint32(ak) {
		ak = bP
		Q = am
		aP = aP + aQ
		al = al + aQ
		goto D
	}
	if 2147483646 < uint32(Q) {
		aU = P
		goto g
	}
	if (al-O)&3 != 0 {
		goto E
	}
	bR = am
	aT = P
F:
	if uint32(Q) < 3 {
		aU = aT
		goto g
	}
	p = bR + d + 56
	q = aT
G:
	bS = 3
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p+bS))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dy)
	bT = 1
	bU = 2
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(p+bU))))
	*(*uint8)(unsafe.Add(a, uint32(q+bT))) = uint8(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(p+bT))))
	*(*uint8)(unsafe.Add(a, uint32(q+bU))) = uint8(dA)
	bV = q + bS
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(dB)
	bW = 4
	bX = q + bW
	if al != bV {
		p = p - bW
		q = bX
		goto G
	}
	aU = bX
g:
	aV = aU - d
	if uint32(aV) < 46 {
		goto H
	}
	bd = 0
h:
	if bd == 0 {
		goto I
	}
	V = Fn28022(m, c+16)
	a = m.M
	W = Fn9490(m, V&-8+24)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	cJ = W + 16
	if V != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(V+cJ))) = uint8(d7)
b:
	m.G0 = c + 128
	return
a:
	return
m:
	cO = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6481(m, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto b
n:
	cR = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, cR, 2, 8747514, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
o:
	cU = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, cU, 1, 8433488, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
p:
	cY = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, cY, 1, 8433488, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto b
i:
	if bc != 0 {
		goto L
	}
M:
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+cI))) = uint8(d2)
	bd = ay
	goto h
H:
	bc = aV + 1
	cI = aV
	goto i
j:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if dC|dD != 0 {
		goto N
	}
	if ao < 0 {
		goto O
	}
	b2 = ao
P:
	t = s
	aX = aW
	u = r + 1
	ap = b2
Q:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if dF|dG != 0 {
		goto R
	}
	if ap < 0 {
		goto S
	}
	b5 = ap
T:
	v = t
	aY = aX
	w = u + 1
	aq = b5
U:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if dI|dJ != 0 {
		goto V
	}
	if aq < 0 {
		goto W
	}
	b8 = aq
X:
	x = v
	aZ = aY
	y = w + 1
	ar = b8
Y:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if dL|dM != 0 {
		goto Z
	}
	if ar < 0 {
		goto aa
	}
	cb = ar
ab:
	z = x
	a0 = aZ
	A = y + 1
	as = cb
ac:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if dO|dP != 0 {
		goto ad
	}
	if as < 0 {
		goto ae
	}
	ce = as
af:
	B = z
	a1 = a0
	C = A + 1
	at = ce
ag:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if dR|dS != 0 {
		goto ah
	}
	if at < 0 {
		goto ai
	}
	ch = at
aj:
	R = B
	ci = a1
	S = C + 1
	cj = ch
ak:
	dU = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto al
	}
	ck = ci
am:
	if uint32(R) < uint32(S) {
		goto an
	}
	a2 = R
ao:
	if uint32(a2) < 2 {
		goto ap
	}
	au = ck
aq:
	cl = au + a2
	g = d
	h = az
ar:
	if au == h {
		goto as
	}
	if h == 0 {
		f = g
		goto k
	}
	if base.B2i32(h == cl)&base.B2i32(0 <= au) != 0 {
		f = g
		goto k
	}
	dW = 58
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dW)
	f = g + 1
k:
	a3 = 1
	cm = b + h<<(uint(a3)%32)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(cm+a3))))
	a4 = av & 15
	if uint32(a4) < 10 {
		goto at
	}
	cn = a4 + 87
au:
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cn)
	if uint32(av|D<<8) < 16 {
		T = a3
		U = f
		goto c
	}
	co = int32(uint32(av) >> 4)
	if uint32(av) < 160 {
		goto av
	}
	cp = co + 87
aw:
	*(*uint8)(unsafe.Add(a, uint32(d)+61)) = uint8(cp)
	if D == 0 {
		goto ax
	}
	a5 = D & 15
	if uint32(a5) < 10 {
		goto ay
	}
	cq = a5 + 87
az:
	*(*uint8)(unsafe.Add(a, uint32(d)+62)) = uint8(cq)
	if uint32(D) < 16 {
		goto aA
	}
	cr = 4
	cs = int32(uint32(D) >> (uint(cr) % 32))
	if uint32(D) < 160 {
		goto aB
	}
	ct = cs + 87
aC:
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(ct)
	T = cr
	U = f + 3
c:
	cu = U - f
	cv = (cu + 1) & 3
	if cv != 0 {
		goto aD
	}
	a9 = f
	cA = T
aE:
	if uint32(cu) < 3 {
		aw = a9
		ba = h
		goto l
	}
	E = a9
	F = cA + (e + -8)
aF:
	cB = 3
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(F+cB))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dY)
	cC = 1
	cD = 2
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(F+cD))))
	*(*uint8)(unsafe.Add(a, uint32(E+cC))) = uint8(dZ)
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(F+cC))))
	*(*uint8)(unsafe.Add(a, uint32(E+cD))) = uint8(d0)
	cE = E + cB
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(d1)
	cF = 4
	cG = E + cF
	if cE != U {
		E = cG
		F = F - cF
		goto aF
	}
	aw = cG
	ba = h
l:
	cH = ba + 1
	if cH < 8 {
		g = aw
		h = cH
		goto ar
	}
	bb = aw - d
	if uint32(bb) < 46 {
		bc = bb
		cI = bb
		goto i
	}
	bd = 0
	goto h
aG:
	if X != 0 {
		goto aH
	}
	bY = 2
aI:
	bZ = 0
	aW = -1
	r = bY
	ao = base.B2i32(X != bZ)
	s = bZ
	goto j
q:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	X = c3 | c4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c5|c6 == 0 {
		goto aG
	}
	bf = -1
	if X != 0 {
		goto aJ
	}
	bg = 0
aK:
	aW = bg
	r = az
	ao = bf
	s = base.B2i32(X == 0)
	goto j
aJ:
	bg = bf
	goto aK
s:
	aC = 0
	aD = e + -5
aL:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aD))))
	*(*uint8)(unsafe.Add(a, uint32(aC+d))) = uint8(c9)
	bj = 1
	ab = aC + bj
	if aA&3 != ab {
		aC = ab
		aD = aD - bj
		goto aL
	}
	bk = aa - ab
	aE = ab + d
	goto t
w:
	aH = 0
	aI = e + -5
aM:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ae+aI))))
	*(*uint8)(unsafe.Add(a, uint32(aH+I))) = uint8(dh)
	bu = 1
	af = aH + bu
	if aF&3 != af {
		aH = af
		aI = aI - bu
		goto aM
	}
	bv = ae - af
	aJ = af + I
	goto x
A:
	aM = 0
	aN = e + -5
aN:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(ai+aN))))
	*(*uint8)(unsafe.Add(a, uint32(aM+L))) = uint8(dp)
	bF = 1
	aj = aM + bF
	if aK&3 != aj {
		aM = aj
		aN = aN - bF
		goto aN
	}
	bG = ai - aj
	aO = aj + L
	goto B
E:
	aR = 0
	aS = e + -5
aO:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(am+aS))))
	*(*uint8)(unsafe.Add(a, uint32(aR+P))) = uint8(dx)
	bQ = 1
	an = aR + bQ
	if aP&3 != an {
		aR = an
		aS = aS - bQ
		goto aO
	}
	bR = am - an
	aT = an + P
	goto F
aH:
	bY = 1
	goto aI
N:
	dE = base.B2i32(uint32(s) < uint32(r))
	if uint32(s) < uint32(r) {
		goto aP
	}
	b0 = s
aQ:
	if uint32(s) < uint32(r) {
		goto aR
	}
	b1 = aW
aS:
	t = b0
	aX = b1
	u = 0
	ap = -1
	goto Q
aP:
	b0 = r
	goto aQ
aR:
	b1 = ao
	goto aS
O:
	b2 = 2
	goto P
R:
	dH = base.B2i32(uint32(t) < uint32(u))
	if uint32(t) < uint32(u) {
		goto aT
	}
	b3 = t
aU:
	if uint32(t) < uint32(u) {
		goto aV
	}
	b4 = aX
aW:
	v = b3
	aY = b4
	w = 0
	aq = -1
	goto U
aT:
	b3 = u
	goto aU
aV:
	b4 = ap
	goto aW
S:
	b5 = 3
	goto T
V:
	dK = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto aX
	}
	b6 = v
aY:
	if uint32(v) < uint32(w) {
		goto aZ
	}
	b7 = aY
a0:
	x = b6
	aZ = b7
	y = 0
	ar = -1
	goto Y
aX:
	b6 = w
	goto aY
aZ:
	b7 = aq
	goto a0
W:
	b8 = 4
	goto X
Z:
	dN = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto a1
	}
	b9 = x
a2:
	if uint32(x) < uint32(y) {
		goto a3
	}
	ca = aZ
a4:
	z = b9
	a0 = ca
	A = 0
	as = -1
	goto ac
a1:
	b9 = y
	goto a2
a3:
	ca = ar
	goto a4
aa:
	cb = 5
	goto ab
ad:
	dQ = base.B2i32(uint32(z) < uint32(A))
	if uint32(z) < uint32(A) {
		goto a5
	}
	cc = z
a6:
	if uint32(z) < uint32(A) {
		goto a7
	}
	cd = a0
a8:
	B = cc
	a1 = cd
	C = 0
	at = -1
	goto ag
a5:
	cc = A
	goto a6
a7:
	cd = as
	goto a8
ae:
	ce = 6
	goto af
ah:
	dT = base.B2i32(uint32(B) < uint32(C))
	if uint32(B) < uint32(C) {
		goto a9
	}
	cf = B
ba:
	if uint32(B) < uint32(C) {
		goto bb
	}
	cg = a1
bc:
	R = cf
	ci = cg
	S = 0
	cj = -1
	goto ak
a9:
	cf = C
	goto ba
bb:
	cg = at
	goto bc
ai:
	ch = 7
	goto aj
al:
	ck = cj
	goto am
an:
	a2 = S
	goto ao
ap:
	au = -1
	goto aq
as:
	dV = 14906
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dV)
	aw = g + 2
	ba = cl - 1
	goto l
at:
	cn = a4 | 48
	goto au
av:
	cp = co | 48
	goto aw
ax:
	T = 2
	U = f + 1
	goto c
ay:
	cq = a5 | 48
	goto az
aA:
	T = 3
	U = f + 2
	goto c
aB:
	ct = cs | 48
	goto aC
aD:
	a6 = f
	a7 = T
	cw = cv
bd:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(a7+(e+-5)))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(dX)
	a8 = 1
	cx = a6 + a8
	cy = a7 - a8
	cz = cw - a8
	if cz != 0 {
		a6 = cx
		a7 = cy
		cw = cz
		goto bd
	}
	a9 = cx
	cA = cy
	goto aE
L:
	base.MemoryCopy(m, ay, d, bc)
	goto M
I:
	d3 = *(*int32)(unsafe.Add(a, _consts[62]))
	d4 = Fn9987(m, d3, 8591181, 0)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto b
J:
	base.MemoryCopy(m, cJ, c+16, V)
	goto K
}
func Fn6586(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, af, c, ag, ah, ai, aj, ak, q, al, am, e, an, C, D, r int32
	var ao, s, ap, b, aq, t, g, E, h, F, G, H, d, u, I, i int32
	var f, ar, j, as, at, J, K, au, av, aw, L, N, ax, ay, az, O int32
	var P, aA, aB, aC, v, w, k, x, Q, aD, aE, aF, y, R, aG, S int32
	var T, aH, l, aI, U, V, aJ, W, X, Y, Z, n, aK, z, o, aa int32
	var A, ab, ac, p, aL, ad, ae, aM, aN int32
	var aO int64
	B = 0
	af = m.G0
	c = af - 32
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	ah = Fn9565(m, ag, 8533332, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q <= 0 {
		goto e
	}
	e = Fn9490(m, q&2147483640+24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	D = e + 16
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	s = base.I32_wrap_i64(aO)
	ap = m.G0
	b = ap - 240
	m.G0 = b
	base.MemoryFill(m, b, C, int32(200))
	aq = 7936
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	if s != 0 {
		goto f
	}
g:
	aH = m.G0
	l = aH - 16
	m.G0 = l
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b+228))))
	if aI == 0 {
		goto h
	}
i:
	if r != 0 {
		goto j
	}
k:
	m.G0 = l + 16
	m.G0 = b + 240
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(D+aM))) = uint8(aN)
b:
	m.G0 = c + 32
	return
a:
	return
d:
	aj = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6481(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
e:
	al = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, al, 1, 9213396, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
f:
	t = B
	g = B
l:
	if t == 168 {
		goto m
	}
	h = t
n:
	F = g + ao
	G = 168 - h
	H = s - g
	if uint32(G) < uint32(H) {
		goto o
	}
	d = H
p:
	u = 0
	if d == u {
		goto c
	}
	I = d & 3
	if 4 <= uint32(d) {
		goto q
	}
	w = u
r:
	k = b + (h + w)
	x = F + w
	Q = I
s:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aF = aD ^ aE
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aF)
	y = 1
	R = Q - y
	if R != 0 {
		k = k + y
		x = x + y
		Q = R
		goto s
	}
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	S = aG + d
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = S
	T = g + d
	if uint32(T) < uint32(s) {
		t = S
		g = T
		goto l
	}
	goto g
m:
	Fn27435(m, b)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = E
	h = E
	goto n
o:
	d = G
	goto p
q:
	i = u
t:
	f = i + (b + h)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = F + i
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	at = ar ^ as
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(at)
	J = 1
	K = f + J
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j+J))))
	aw = au ^ av
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aw)
	L = 2
	N = f + L
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j+L))))
	az = ax ^ ay
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(az)
	O = 3
	P = f + O
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j+O))))
	aC = aA ^ aB
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aC)
	v = i + 4
	if d&-4 != v {
		i = v
		goto t
	}
	if I == 0 {
		goto c
	}
	w = v
	goto r
h:
	U = b + 224
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	switch V - 167 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		X = V
	}
w:
	Fn27436(m, b, b+229, X, 1)
	a = m.M
	Y = 128
x:
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(Y)
	Z = 1
	Fn27436(m, b, l+15, 167, Z)
	a = m.M
	Fn27435(m, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+228))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = 0
	goto i
v:
	Fn27435(m, b)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	X = W
	goto w
u:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+229))))
	Y = aJ ^ -128
	goto x
j:
	n = b + 224
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	z = aK
	o = 0
y:
	if z == 168 {
		goto z
	}
	A = z
A:
	ab = 168 - A
	ac = r - o
	if uint32(ab) < uint32(ac) {
		goto B
	}
	p = ac
C:
	Fn27437(m, b, D+o, A, p)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = aL + p
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	ae = o + p
	if uint32(ae) < uint32(r) {
		z = ad
		o = ae
		goto y
	}
	goto k
z:
	Fn27435(m, b)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	A = aa
	goto A
B:
	p = ab
	goto C
}
func Fn6594(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, af, c, ag, ah, ai, aj, ak, q, al, am, e, an, C, D, r int32
	var ao, s, ap, b, aq, t, g, E, h, F, G, H, d, u, I, i int32
	var f, ar, j, as, at, J, K, au, av, aw, L, N, ax, ay, az, O int32
	var P, aA, aB, aC, v, w, k, x, Q, aD, aE, aF, y, R, aG, S int32
	var T, aH, l, aI, U, V, aJ, W, X, Y, Z, n, aK, z, o, aa int32
	var A, ab, ac, p, aL, ad, ae, aM, aN int32
	var aO int64
	B = 0
	af = m.G0
	c = af - 32
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	ah = Fn9565(m, ag, 8533332, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q <= 0 {
		goto e
	}
	e = Fn9490(m, q&2147483640+24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	D = e + 16
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	s = base.I32_wrap_i64(aO)
	ap = m.G0
	b = ap - 240
	m.G0 = b
	base.MemoryFill(m, b, C, int32(200))
	aq = 7936
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	if s != 0 {
		goto f
	}
g:
	aH = m.G0
	l = aH - 16
	m.G0 = l
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b+228))))
	if aI == 0 {
		goto h
	}
i:
	if r != 0 {
		goto j
	}
k:
	m.G0 = l + 16
	m.G0 = b + 240
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(D+aM))) = uint8(aN)
b:
	m.G0 = c + 32
	return
a:
	return
d:
	aj = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6481(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
e:
	al = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, al, 1, 9213396, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
f:
	t = B
	g = B
l:
	if t == 168 {
		goto m
	}
	h = t
n:
	F = g + ao
	G = 168 - h
	H = s - g
	if uint32(G) < uint32(H) {
		goto o
	}
	d = H
p:
	u = 0
	if d == u {
		goto c
	}
	I = d & 3
	if 4 <= uint32(d) {
		goto q
	}
	w = u
r:
	k = b + (h + w)
	x = F + w
	Q = I
s:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aF = aD ^ aE
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aF)
	y = 1
	R = Q - y
	if R != 0 {
		k = k + y
		x = x + y
		Q = R
		goto s
	}
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	S = aG + d
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = S
	T = g + d
	if uint32(T) < uint32(s) {
		t = S
		g = T
		goto l
	}
	goto g
m:
	Fn27438(m, b)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = E
	h = E
	goto n
o:
	d = G
	goto p
q:
	i = u
t:
	f = i + (b + h)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = F + i
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	at = ar ^ as
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(at)
	J = 1
	K = f + J
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j+J))))
	aw = au ^ av
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aw)
	L = 2
	N = f + L
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j+L))))
	az = ax ^ ay
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(az)
	O = 3
	P = f + O
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j+O))))
	aC = aA ^ aB
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aC)
	v = i + 4
	if d&-4 != v {
		i = v
		goto t
	}
	if I == 0 {
		goto c
	}
	w = v
	goto r
h:
	U = b + 224
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	switch V - 167 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		X = V
	}
w:
	Fn27436(m, b, b+229, X, 1)
	a = m.M
	Y = 128
x:
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(Y)
	Z = 1
	Fn27436(m, b, l+15, 167, Z)
	a = m.M
	Fn27438(m, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+228))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = 0
	goto i
v:
	Fn27438(m, b)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	X = W
	goto w
u:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+229))))
	Y = aJ ^ -128
	goto x
j:
	n = b + 224
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	z = aK
	o = 0
y:
	if z == 168 {
		goto z
	}
	A = z
A:
	ab = 168 - A
	ac = r - o
	if uint32(ab) < uint32(ac) {
		goto B
	}
	p = ac
C:
	Fn27437(m, b, D+o, A, p)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = aL + p
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	ae = o + p
	if uint32(ae) < uint32(r) {
		z = ad
		o = ae
		goto y
	}
	goto k
z:
	Fn27438(m, b)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	A = aa
	goto A
B:
	p = ab
	goto C
}
func Fn6598(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, af, c, ag, ah, ai, aj, ak, q, al, am, e, an, C, D, r int32
	var ao, s, ap, b, aq, t, g, E, h, F, G, H, d, u, I, i int32
	var f, ar, j, as, at, J, K, au, av, aw, L, N, ax, ay, az, O int32
	var P, aA, aB, aC, v, w, k, x, Q, aD, aE, aF, y, R, aG, S int32
	var T, aH, l, aI, U, V, aJ, W, X, Y, Z, n, aK, z, o, aa int32
	var A, ab, ac, p, aL, ad, ae, aM, aN int32
	var aO int64
	B = 0
	af = m.G0
	c = af - 32
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	ah = Fn9565(m, ag, 8533332, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q <= 0 {
		goto e
	}
	e = Fn9490(m, q&2147483640+24)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	D = e + 16
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	s = base.I32_wrap_i64(aO)
	ap = m.G0
	b = ap - 240
	m.G0 = b
	base.MemoryFill(m, b, C, int32(200))
	aq = 7936
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	if s != 0 {
		goto f
	}
g:
	aH = m.G0
	l = aH - 16
	m.G0 = l
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b+228))))
	if aI == 0 {
		goto h
	}
i:
	if r != 0 {
		goto j
	}
k:
	m.G0 = l + 16
	m.G0 = b + 240
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(D+aM))) = uint8(aN)
b:
	m.G0 = c + 32
	return
a:
	return
d:
	aj = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6481(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
e:
	al = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9541(m, al, 1, 9213396, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
f:
	t = B
	g = B
l:
	if t == 136 {
		goto m
	}
	h = t
n:
	F = g + ao
	G = 136 - h
	H = s - g
	if uint32(G) < uint32(H) {
		goto o
	}
	d = H
p:
	u = 0
	if d == u {
		goto c
	}
	I = d & 3
	if 4 <= uint32(d) {
		goto q
	}
	w = u
r:
	k = b + (h + w)
	x = F + w
	Q = I
s:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aF = aD ^ aE
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aF)
	y = 1
	R = Q - y
	if R != 0 {
		k = k + y
		x = x + y
		Q = R
		goto s
	}
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	S = aG + d
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = S
	T = g + d
	if uint32(T) < uint32(s) {
		t = S
		g = T
		goto l
	}
	goto g
m:
	Fn27438(m, b)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = E
	h = E
	goto n
o:
	d = G
	goto p
q:
	i = u
t:
	f = i + (b + h)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = F + i
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	at = ar ^ as
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(at)
	J = 1
	K = f + J
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j+J))))
	aw = au ^ av
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aw)
	L = 2
	N = f + L
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j+L))))
	az = ax ^ ay
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(az)
	O = 3
	P = f + O
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j+O))))
	aC = aA ^ aB
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aC)
	v = i + 4
	if d&-4 != v {
		i = v
		goto t
	}
	if I == 0 {
		goto c
	}
	w = v
	goto r
h:
	U = b + 224
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	switch V - 135 {
	case 0:
		goto u
	case 1:
		goto v
	default:
		X = V
	}
w:
	Fn27436(m, b, b+229, X, 1)
	a = m.M
	Y = 128
x:
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(Y)
	Z = 1
	Fn27436(m, b, l+15, 135, Z)
	a = m.M
	Fn27438(m, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+228))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = 0
	goto i
v:
	Fn27438(m, b)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	X = W
	goto w
u:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+229))))
	Y = aJ ^ -128
	goto x
j:
	n = b + 224
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	z = aK
	o = 0
y:
	if z == 136 {
		goto z
	}
	A = z
A:
	ab = 136 - A
	ac = r - o
	if uint32(ab) < uint32(ac) {
		goto B
	}
	p = ac
C:
	Fn27437(m, b, D+o, A, p)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = aL + p
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	ae = o + p
	if uint32(ae) < uint32(r) {
		z = ad
		o = ae
		goto y
	}
	goto k
z:
	Fn27438(m, b)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	A = aa
	goto A
B:
	p = ab
	goto C
}
func Fn6666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, h, r, i, s, k, t, u, d, v, w, l, x, n, y int32
	var z, f, A, B, C, e, g, D, E, o, F, c, G, p, H, I int32
	var J, K, j, L int32
	var N int64
	q = m.G0
	b = q - 48
	m.G0 = b
	h = Fn6640(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, _consts[66]))
	k = Fn11258(m, s, l2, l3)
	a = m.M
	if k == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	d = Fn9465(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = w + l
	if l4 != 0 {
		goto e
	}
	n = l
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	z = y + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(z)
	f = 0
	Fn10039(m, u, f, f, l0, n, b+16, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	C = B - 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(C)
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		goto b
	}
	Fn11322(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(G) < 2 {
		goto g
	}
	p = Fn11286(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		j = p
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J - 1
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = K
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	Fn11805(m, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	m.G0 = b + 48
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn11878(m, 0, 8929436, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
e:
	x = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	n = 2
	goto f
g:
	j = c
	goto c
}
func Fn6686(m *base.Module, l0 int32, l1 int32) {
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
	V = Fn6640(m, z)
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
	ab = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn9528(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto c
h:
	Fn6651(m, c, z)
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
	av = Fn9575(m, l1, au, 2, b, 0)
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
func Fn6762(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn9550(m, k, j)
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
	Fn9530(m, o, p, 0, q, n)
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
	Fn9529(m, f, e)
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
	B = Fn6726(m, b-4168)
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
	Fn7464(m, D, 18, l1)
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
	Fn7464(m, I, 13, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6787(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, b, c, o, p, q, r, s, t, f, u, g, v, w, x int32
	var h, i, y, z, A, j, k, B, l, C, D, E, F, G, e, H int32
	var I int32
	d = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*int8)(unsafe.Add(a, uint32(c-4059))))
	p = int32(*(*int8)(unsafe.Add(a, uint32(c-4060))))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	r = Fn9565(m, q, 9031684, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c-4128)))
	if t == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g != 0 {
		goto e
	}
	h = p
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i != 0 {
		goto g
	}
	j = o
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k == 0 {
		goto i
	}
	F = Fn7442(m, k, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
j:
	if e == -500 {
		goto b
	}
	H = Fn6788(m, c-4168, h, j, e, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
a:
	return
d:
	f = 0
	Fn11878(m, f, 8895340, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v == 1 {
		x = int32(*(*int8)(unsafe.Add(a, uint32(g))))
		h = x
		goto f
	}
	Fn9538(m, 1, 8602337, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y == 1 {
		A = int32(*(*int8)(unsafe.Add(a, uint32(i))))
		j = A
		goto h
	}
	Fn9538(m, 2, 8602337, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c-4052))))
	if B == 1 {
		goto k
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(c-4056)))
	e = E
	goto j
k:
	l = 0
	Fn8929(m, l, 8192, 9255654, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[52]))
	if D != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6880(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn11264(m, e)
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
	N = Fn11308(m, h, f)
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
	X = Fn11310(m, h, S, g)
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
	F = Fn11544(m, l0)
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
	V = Fn11292(m, h, z, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7018(m *base.Module, l0 int32, l1 int32) {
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
	ak = Fn9565(m, aj, 9053415, b+32)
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
	Fn11878(m, H, 8923822, H)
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
	ar = *(*int32)(unsafe.Add(a, _consts[68]))
	as = Fn10008(m, ar, 0, 9231555, b)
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
	aJ = Fn28009(m, o+16, c+16, ab)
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
	aE = Fn11774(m, c)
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
	Fn11872(m, 2, 9284545, b+16)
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
func Fn7285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, B, h, e, p, d, q, f, C, r, i, s, D, j, t int32
	var E, F, u, v, k, l, n, b, w, x, G, y, z, A, H, I int32
	var J, K, L, g, N int32
	o = base.I32_div_u_s(l1+2, int32(3))
	c = Fn9493(m, o, 4, 24)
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
			C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(f)%32)))+uint32(_consts[69]))))
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(C)
			r = 1
			i = 4
			s = int32(*(*uint8)(unsafe.Add(a, uint32(e+r))))
			D = int32(*(*uint8)(unsafe.Add(a, uint32(q<<(uint(i)%32)&48|int32(uint32(s)>>(uint(i)%32)))+uint32(_consts[69]))))
			*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(D)
			j = 3
			t = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
			E = int32(*(*uint8)(unsafe.Add(a, uint32(t&63)+uint32(_consts[69]))))
			*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(E)
			F = int32(*(*uint8)(unsafe.Add(a, uint32(s<<(uint(f)%32)&60|int32(uint32(t)>>6))+uint32(_consts[69]))))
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
		G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(x)%32)))+uint32(_consts[69]))))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(G)
		y = w << 4 & 48
		if n == x {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
			A = 4
			H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(A)%32))|y)+uint32(_consts[69]))))
			*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(H)
			I = int32(*(*uint8)(unsafe.Add(a, uint32(z<<2&60)+uint32(_consts[69]))))
			*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(I)
			J = 61
			*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(J)
			g = b + A
		} else {
			K = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[69]))))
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
func Fn7314(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn9633(m, j, b+32, b+12, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
	Fn9628(m, b+12)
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
	C = Fn10037(m, b+32, b+12)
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
	Fn9529(m, 1, -1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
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
	Fn9530(m, k, 1, e, l, j)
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
	Fn9486(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7321(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9565(m, t, 9227716, b)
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
	if w == 25639048 {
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
	A = Fn9493(m, o, 16, 0)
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
	I = Fn7322(m, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
e:
	l = Fn9474(m)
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
func Fn7342(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, n, z, o, A, e, B, p, q, C, D, g, r, E, b, F int32
	var h, i, j, k, G, s, t, H, u, I, v, J, w, K, x, L int32
	var y, N, c, d, O, P, l, Q int32
	f = 0
	n = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != n {
		goto d
	}
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	g = D
f:
	r = 16
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = g + r
	F = Fn28022(m, b)
	a = m.M
	if E == F {
		goto g
	}
	h = 9
	i = e
	j = 1
	k = r
b:
	Fn9530(m, h, j, 0, k, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	return
g:
	s = 0
	t = 8629841
	H = Fn28015(m, t, b)
	a = m.M
	if H == s {
		c = t
		d = 23242624
		goto a
	}
	u = 8627573
	I = Fn28015(m, u, b)
	a = m.M
	if I == 0 {
		c = u
		d = 23242632
		goto a
	}
	v = 8630524
	J = Fn28015(m, v, b)
	a = m.M
	if J == 0 {
		c = v
		d = 23242640
		goto a
	}
	w = 8630429
	K = Fn28015(m, w, b)
	a = m.M
	if K == 0 {
		c = w
		d = 23242648
		goto a
	}
	x = 9167778
	L = Fn28015(m, x, b)
	a = m.M
	if L == 0 {
		c = x
		d = 23242656
		goto a
	}
	y = 9167771
	N = Fn28015(m, y, b)
	a = m.M
	if N != 0 {
		l = s
		goto h
	}
	c = y
	d = 23242664
a:
	*(*int32)(unsafe.Add(a, _consts[70])) = 25667120
	O = 25667108
	*(*int32)(unsafe.Add(a, _consts[71])) = c
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, _consts[72])) = P
	l = O
h:
	if l == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	return
d:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		h = n
		i = f
		j = f
		k = f
		goto b
	}
c:
	return
e:
	p = 1
	q = Fn9547(m, e, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if q != 0 {
		g = q
		goto f
	}
	h = 9
	i = e
	j = p
	k = 16
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7412(m *base.Module, l0 int32, l1 int32) {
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
	P = Fn28022(m, w)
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
	Fn9530(m, j, i, 0, h, g)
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
	b = Fn7859(m, w, v, z, z)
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
	A = Fn9051(m, s+16, b+16, c+12, 5)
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
	Fn9443(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
e:
	n = 2
	Fn9529(m, n, n)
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
	K = Fn28022(m, e+r)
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
	p = Fn9547(m, d, o)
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
	u = Fn9547(m, f, t)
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
	V = Fn12030(m, A)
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
func Fn7542(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, o, p, u, z, A, j, B, C, k, d, l, v, q, w, n int32
	var r, s, e, D, E, F, f, g, G, x, H, h, I, J, K, L int32
	var b, c, i, N, O, P, Q, y int32
	t = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o) <= 2 {
		goto f
	}
	Fn9529(m, 0, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn9530(m, 1, j, j, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
c:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if Q != 0 {
		goto g
	}
	y = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	return
b:
	if b == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if N != 0 {
		goto i
	}
	Fn11806(m, i+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	goto c
j:
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if I != 0 {
		goto k
	}
	Fn11806(m, h+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 6
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	b = d
	c = l
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if D != 0 {
		goto l
	}
	Fn11806(m, e+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = Fn28022(m, n)
	a = m.M
	g = Fn9490(m, f&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	x = g + 16
	if f != 0 {
		goto m
	}
n:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(f+x))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	b = r
	c = s
	goto b
e:
	l = *(*int32)(unsafe.Add(a, _consts[74]))
	v = *(*int32)(unsafe.Add(a, _consts[75]))
	if v != 0 {
		goto o
	}
	q = 0
p:
	if k == 0 {
		b = d
		c = l
		goto b
	}
	if q == 0 {
		goto j
	}
	w = k
	n = q
	r = d
	s = l
	goto d
q:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if C != 1 {
		goto c
	}
	k = 0
	d = t
	goto e
f:
	if o == 0 {
		goto q
	}
	if o == 2 {
		goto r
	}
	p = 0
s:
	u = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if z != 0 {
		k = u
		d = p
		goto e
	}
	w = u
	n = 9357320
	r = p
	s = t
	goto d
r:
	p = l0 - -64
	goto s
a:
	return
o:
	q = v + 16
	goto p
l:
	Fn9644(m, e, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = r
	c = s
	goto b
m:
	base.MemoryCopy(m, x, n, f)
	goto n
k:
	Fn9642(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = d
	c = l
	goto b
i:
	Fn9640(m, i, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
g:
	y = 3
	goto h
}
func Fn7545(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn9553(m, c, b+12, j)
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
	Fn9530(m, k, n, o, o, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	u = *(*int32)(unsafe.Add(a, _consts[76]))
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if C != 1 {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if D&1 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[75]))
	if p != 0 {
		goto k
	}
	e = 0
l:
	E = *(*int32)(unsafe.Add(a, _consts[74]))
	if e != 0 {
		goto m
	}
	q = 0
	Fn8929(m, q, 2, 8461653, q)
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
	Fn9529(m, 0, h)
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
	H = *(*int32)(unsafe.Add(a, _consts[78]))
	if H != 0 {
		goto o
	}
	s = d
p:
	K = 25636444
	t = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = s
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
	Fn8929(m, 0, 2, 9241803, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto n
o:
	r = 0
	Fn8929(m, r, 2, 8492893, r)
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
func Fn7707(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, v, Q, h, R, w, S, i, T, x, U, y, z, A, B int32
	var C, D, V, W, X, E, j, k, F, Y int32
	var Z, l, b, aa, n, d, ab, ac, G, H, e, o, p, I, J, K float64
	var q, r, f, L, N, g, ad, ae float64
	var c, O, P, s int64
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-3) <= 4294967293 {
		goto h
	}
	h = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 5 {
		goto i
	}
	w = 1
	l = Fn9556(m, h, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if base.F64_ne(l, l) != 0 {
		y = h
		z = w
		goto j
	}
	b = l
k:
	if u == 1 {
		goto l
	}
	i = l0 - -64
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T == 5 {
		goto m
	}
	x = 2
	n = Fn9556(m, i, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if base.F64_eq(n, n) != 0 {
		d = n
		goto d
	}
	y = i
	z = x
j:
	A = 9
	B = y
	C = z
	D = 20
n:
	Fn9530(m, A, C, 0, D, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	ad = Fn27910(m, b)
	a = m.M
	ae = Fn27910(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_div(ad, ae)
	return
e:
	Fn9538(m, 2, 9213396, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
p:
	if base.F64_eq(d, float64(10)) != 0 {
		goto q
	}
	if base.F64_eq(d, float64(1)) != 0 {
		goto r
	}
	if base.F64_le(d, float64(0)) == 0 {
		goto o
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	ac = Fn27910(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l1))) = ac
	return
d:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X == 1 {
		goto f
	}
	if base.F64_ne(d, float64(2)) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	ab = Fn27913(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l1))) = ab
	return
l:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 1 {
		goto e
	}
	goto f
h:
	v = 1
	Fn9529(m, v, 2)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		A = v
		B = t
		C = t
		D = 0
		goto n
	}
a:
	return
i:
	Z = *(*float64)(unsafe.Add(a, uint32(h)))
	b = Z
	goto k
m:
	aa = *(*float64)(unsafe.Add(a, uint32(i)))
	d = aa
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	c = base.I64_reinterpret_f64(b)
	if c <= 4503599627370495 {
		goto s
	}
	if 9218868437227405311 < uint64(c) {
		N = b
		goto g
	}
	E = -1023
	O = int64(uint64(c) >> 32)
	if O != 1072693248 {
		goto t
	}
	if base.I32_wrap_i64(c) != 0 {
		s = c
		j = E
		k = 1072693248
		goto b
	}
	g = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(l1))) = g
	return
g:
	g = N
	goto c
b:
	F = k + 614242
	G = base.F64_convert_i32_s(int32(uint32(F)>>20) + j)
	H = base.F64_mul(G, float64(0.30102999566361177))
	e = base.F64_add(base.F64_reinterpret_i64(s&4294967295|base.I64_extend_i32_u(F&1048575+1072079006)<<32), float64(-1))
	o = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	p = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(e, o)) & -4294967296)
	I = float64(0.4342944818781689)
	J = base.F64_mul(p, I)
	K = base.F64_add(H, J)
	q = base.F64_div(e, base.F64_add(e, float64(2)))
	r = base.F64_mul(q, q)
	f = base.F64_mul(r, r)
	L = base.F64_add(base.F64_mul(q, base.F64_add(o, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(r, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(e, p), o))
	N = base.F64_add(K, base.F64_add(base.F64_add(J, base.F64_sub(H, K)), base.F64_add(base.F64_mul(L, I), base.F64_add(base.F64_mul(G, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(L, p), float64(2.5082946711645275e-11))))))
	goto g
u:
	P = base.I64_reinterpret_f64(base.F64_mul(b, float64(1.8014398509481984e+16)))
	s = P
	j = -1077
	k = base.I32_wrap_i64(int64(uint64(P) >> 32))
	goto b
s:
	if base.F64_eq(b, float64(0)) != 0 {
		goto v
	}
	if 0 <= c {
		goto u
	}
	g = base.F64_div(base.F64_sub(b, b), float64(0))
	goto c
v:
	g = math.Float64frombits(uint64(0xfff0000000000000))
	goto c
t:
	s = c
	j = E
	k = base.I32_wrap_i64(O)
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l1))) = 9221120237041090560
	return
}
func Fn7755(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn9547(m, e, l)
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
	Fn9530(m, v, t, 0, u, s)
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
	x = Fn7756(m, N, O, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if x == 0 {
		goto j
	}
	y = Fn7753(m, f, 0)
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
	Fn9529(m, 2, 3)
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
	G = Fn9560(m, c, b+12, b+8, q)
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
func Fn7756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, r, ah, I, ai, aj, s, t, ak, J, u, K, j, k, al, L int32
	var am, an, N, v, O, w, g, ao, ap, b, aq, l, ar, as, at, P int32
	var au, av, x, y, aw, Q, z, R, n, o, ax, S, ay, az, T, A int32
	var U, B, h, aA, aB, e, V, aC, W, aD, X, c, aE, Y, aF, Z int32
	var aG, aH, C, D, aI, aa, E, ab, p, q, aJ, ac, aK, aL, ad, F int32
	var ae, G, i, aM, aN, f, af, aO, ag, aP, d int32
	_, _, _, _, _, _ = ah, ai, at, au, aF, aG
	H = 23081420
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
	ah = 25564048
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I == r {
		goto q
	}
	s = I
r:
	t = *(*int32)(unsafe.Add(a, _consts[79]))
	ak = *(*int32)(unsafe.Add(a, _consts[80]))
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
	an = Fn28009(m, k+16, l0+16, L)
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
	ai = Fn11774(m, l0)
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
	c = Fn9465(m)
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
	aF = 25564048
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z == Y {
		goto v
	}
	C = Z
w:
	D = *(*int32)(unsafe.Add(a, _consts[79]))
	aI = *(*int32)(unsafe.Add(a, _consts[80]))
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
	aL = Fn28009(m, q+16, c+16, ac)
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
	Fn9443(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	return f
o:
	b = Fn9464(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(l)
	ar = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = as
	at = 25564048
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P == l {
		goto B
	}
	x = P
C:
	y = *(*int32)(unsafe.Add(a, _consts[79]))
	aw = *(*int32)(unsafe.Add(a, _consts[80]))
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
	az = Fn28009(m, o+16, b+16, S)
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
	Fn9443(m, b)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		return e
	}
c:
	return 0
B:
	au = Fn11774(m, b)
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
	Fn28045(m, b)
	a = m.M
	return e
v:
	aG = Fn11774(m, c)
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
	Fn28045(m, c)
	a = m.M
	return f
}
func Fn7835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, q, i, l, e, r, g, n, s, t, b, j, o, p, c, d int32
	var f, w, x, y, z, h, A, u, B, k int32
	v = m.G0
	q = v - 256
	m.G0 = q
	i = l0 + 16
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = i + l
	if l1&1 == 0 {
		b = i
		goto b
	}
	if l == 0 {
		b = i
		goto b
	}
	r = l
	g = i
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 32 < uint32(n) {
		b = g
		goto b
	}
	if n&59 == 9 {
		goto d
	}
	switch n {
	case 0, 10, 11, 12, 32:
		goto d
	default:
		b = g
	}
b:
	if l1&2 == 0 {
		c = b
		d = e
		goto a
	}
	if b == e {
		c = b
		d = e
		goto a
	}
	j = e
g:
	o = j - 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 32 < uint32(p) {
		c = b
		d = j
		goto a
	}
	if p&59 == 9 {
		goto e
	}
	switch p {
	case 0, 10, 11, 12, 32:
		goto e
	default:
		c = b
		d = j
	}
a:
	f = d - c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == w {
		goto h
	}
	if c == d {
		goto i
	}
	h = Fn9490(m, f&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	u = h + 16
	if f != 0 {
		goto k
	}
l:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(f+u))) = uint8(B)
	k = h
c:
	m.G0 = q + 256
	return k
m:
	c = e
	d = e
	goto a
d:
	s = 1
	t = r - s
	if t != 0 {
		r = t
		g = g + s
		goto f
	}
	goto m
n:
	c = b
	d = b
	goto a
e:
	if o != b {
		j = o
		goto g
	}
	goto n
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if x&64 != 0 {
		k = l0
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	k = l0
	goto c
i:
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	k = z
	goto c
j:
	return 0
k:
	base.MemoryCopy(m, u, c, f)
	goto l
}
func Fn7873(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, c, I, h, J, K, L, t, N, u, v, O, P, d, e int32
	var f, Q, i, R, S, T, w, U, x, V, W, j, g, k, X, y int32
	var l, n, o, z, A, B, p, C, q, D, E, r, F, G, Y, s int32
	var Z int32
	H = m.G0
	b = H - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if I == 6 {
		d = l1
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	if h&65280 != 0 {
		goto f
	}
	t = h
g:
	if t&255 == 6 {
		goto h
	}
	u = b + 16
	v = Fn9559(m, u, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if v != 0 {
		d = u
		e = v
		goto b
	}
	Fn9535(m, 1, 4, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	F = b + 16
	G = l2
i:
	Fn11805(m, F)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = G
j:
	if s == b {
		goto k
	}
d:
	m.G0 = b + 32
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Q == 6 {
		j = l2
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if i&65280 != 0 {
		goto l
	}
	w = i
m:
	if w&255 == 6 {
		goto n
	}
	x = Fn9559(m, b, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if x != 0 {
		j = b
		g = x
		goto c
	}
	Fn9535(m, 2, 4, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = b
o:
	if d != b+16 {
		s = r
		goto j
	}
	F = d
	G = r
	goto i
f:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	t = L
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = b + 16
	e = N
	goto b
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(k) <= uint32(X) {
		goto p
	}
	E = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	r = j
	goto o
l:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	w = T
	goto m
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	j = b
	g = U
	goto c
p:
	y = 16
	l = 0
	if k == l {
		q = l
		goto e
	}
	n = e + y
	o = g + y
	z = k
r:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A == B {
		goto s
	}
	q = A - B
e:
	if q != 0 {
		goto t
	}
	D = 3
u:
	E = D
	goto q
s:
	p = 1
	C = z - p
	if C != 0 {
		n = n + p
		o = o + p
		z = C
		goto r
	}
	q = l
	goto e
t:
	D = 2
	goto u
k:
	Fn11805(m, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7937(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9547(m, e, o)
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
	Fn9530(m, s, q, 0, t, r)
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
	c = Fn9490(m, b&-8+24)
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
	J = Fn4977(m)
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
	L = *(*int32)(unsafe.Add(a, _consts[83]))
	v = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 0, d-16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[52]))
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
	Fn9529(m, l, l)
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
func Fn8013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, t, e, u, v, f, w, g, h, i, x, y, j, z, k int32
	var l, A, n, B, C, D, E, F, o, c, p, G, H, I, q, J int32
	var r, K, L, d int32
	s = m.G0
	b = s - 80
	m.G0 = b
	t = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if t != 0 {
		goto d
	}
	e = l1 + 8
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	f = Fn11258(m, v+44, 8723262, 4)
	a = m.M
	if f == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	h = 128
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g | h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = g & h
	x = Fn8012(m, l0, e, b+12, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		d = -1
		goto c
	}
	j = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if z == l0+8 {
		goto f
	}
	k = 2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = 0
	Fn10039(m, w, l, A, b - -64, 3, b+16, n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if C == 0 {
		goto h
	}
	D = Fn11668(m, b - -64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11805(m, b - -64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = D - 1
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9652(m, G, p, c+16, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto b
	}
	if q&128 != 0 {
		goto j
	}
	Fn9443(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = L&-129 | i
	d = o
c:
	m.G0 = b + 80
	return d
d:
	d = -1
	goto c
e:
	d = 0
	goto c
a:
	return 0
f:
	k = 1
	goto g
h:
	o = -1
	goto i
j:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn8061(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	fF = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[85])))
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
	e9 = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[85])))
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
	fn = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[85])))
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
	fs = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[85])))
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
func Fn8209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, t, u, k, l, v, e, w, h, x, y, n, z, j, A int32
	var b, f, B, C, D, i, E, F, g, G, o, p, q, r, H, I int32
	var J, c int32
	_ = u
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	switch l1 - 1 {
	case 0, 2:
		goto d
	default:
	}
	Fn3585(m, 0, l0, d+8, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, _consts[91]))
	if w != 0 {
		goto f
	}
	if e != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	c = J
a:
	m.G0 = d + 16
	return c
d:
	Fn3585(m, 25634528, l0, d+8, l2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = 25634528
		k = 0
		*(*int32)(unsafe.Add(a, _consts[86])) = k
		*(*uint16)(unsafe.Add(a, _consts[87])) = uint16(k)
		l = *(*int32)(unsafe.Add(a, _consts[88]))
		*(*int32)(unsafe.Add(a, _consts[89])) = l
		*(*int32)(unsafe.Add(a, _consts[90])) = l
		goto e
	}
b:
	return 0
f:
	h = 0
	if e == h {
		c = h
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		c = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	n = y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		c = h
		goto a
	}
	Fn9443(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = h
	goto a
g:
	j = 0
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(e+A)+16)) = uint8(j)
	b = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b == j {
		c = j
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(B) <= uint32(f) {
		goto h
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if C&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D != 1 {
		goto c
	}
	i = Fn9495(m, b, 1, f, 24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F & -513
	c = i
	goto a
h:
	c = b
	goto a
c:
	g = Fn9490(m, f&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(f) < uint32(o) {
		goto i
	}
	p = o
j:
	q = p + 1
	if q != 0 {
		goto k
	}
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 != 0 {
		c = g
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I - 1
	c = g
	goto a
i:
	p = f
	goto j
k:
	r = 16
	base.MemoryCopy(m, g+r, b+r, q)
	goto l
}
func Fn8467(m *base.Module, l0 int32) int32 {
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
	h = Fn11544(m, l0)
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
	N = Fn11293(m, h, D, b+8)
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
		L = *(*int32)(unsafe.Add(a, _consts[10]))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
		g = 6
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = Fn9490(m, d&-8+24)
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
func Fn8732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn11872(m, 2, 8427598, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = r
	goto b
}
func Fn8874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	m.T0[v].(func(*base.Module, int32, int32, int32, int32))(m, l1, 2027, 9210829, 8485616)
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
	G = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[G].(func(*base.Module, int32))(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	goto g
h:
	I = *(*int32)(unsafe.Add(a, _consts[93]))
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
func Fn8925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, c, r, s, t, u, v, g, h, f, w, i, x int32
	var d, y, z, A, e, B, j, C, D, E, F, G, H, k, I, J int32
	var K, l, L, N int32
	var n, O, P, Q int64
	_, _, _ = y, F, J
	o = m.G0
	b = o - 48
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if p != 0 {
		goto b
	}
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(q)
	c = *(*int32)(unsafe.Add(a, _consts[95]))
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
	Fn9056(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 0
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(v)
b:
	m.G0 = b + 48
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[96]))
	if l != 0 {
		goto g
	}
e:
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(N)
	goto b
d:
	g = *(*int32)(unsafe.Add(a, _consts[97]))
	if 511 <= uint32(g-1) {
		goto h
	}
	h = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	f = Fn12042(m, c+16, 268439553, b+32)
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
	y = Fn27780(m, 0, n, d+8)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	P = base.I64_div_u_s(O, n)
	if i != 0 {
		goto j
	}
k:
	m.G0 = d + 16
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	e = Fn126(m, 8876750, 13, Q, z&A&1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9356698
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	j = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + j
	C = Fn11852(m, b+36, 0, 8559571, b+j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = Fn12027(m, f, E, C)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9443(m, G)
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
	Fn9443(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	J = Fn12030(m, f)
	a = m.M
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(K)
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
	Fn28045(m, e)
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
func Fn8976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	X = Fn12033(m, i, d, j)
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
	p = Fn12017(m, l0, b+16, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if p != -1 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, _consts[37]))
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
	e = Fn28044(m, 8)
	a = m.M
	if e != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 48
	o = -1
	goto e
h:
	y = Fn12040(m, x)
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
	V = Fn12033(m, e, d, j)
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
	Fn28045(m, e)
	a = m.M
	o = V
	goto e
t:
	U = Fn12040(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	goto u
l:
	Z = *(*int32)(unsafe.Add(a, _consts[37]))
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
	Fn8975(m, b+16, ab, l1, l2, l3)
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
	ae = Fn12023(m, p, 6, J, b - -64, 4)
	a = m.M
	c = u
	f = p
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l6))) = c
	goto o
p:
	q = b - -64
	v = Fn27826(m, c)
	a = m.M
	K = Fn28022(m, v)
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
	g = Fn28022(m, w)
	a = m.M
	h = Fn9490(m, g&-8+24)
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
	w = 8590163
	goto B
C:
	base.MemoryCopy(m, P, w, g)
	goto D
}
func Fn8992(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9443(m, o)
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
	u = Fn8993(m, b, l1)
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
	Fn9443(m, g)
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
func Fn9096(m *base.Module) {
	a := m.M
	var n, b, o, g, c, h, p, q, r, s, i, e, j, d, t, u int32
	var v, w, x, y, z, A, B, C, k, D, f, E, F, G, l, H int32
	var I int32
	var J, K int64
	_, _, _ = v, B, H
	n = m.G0
	b = n - 16416
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if o&1 != 0 {
		goto g
	}
	g = 300
h:
	c = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	if c <= 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[102]))
	if h <= c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn8929(m, 0, 2, 8541707, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	m.G0 = b + 16416
	return
c:
	q = *(*int32)(unsafe.Add(a, _consts[103]))
	r = Fn9184(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = r
	i = *(*int32)(unsafe.Add(a, _consts[105]))
	if i == 0 {
		goto d
	}
	e = i
i:
	j = 0
	if e == j {
		f = j
		goto b
	}
	d = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+32, 16384)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	v = 25636464
	J = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, _consts[106])) = J + base.I64_extend_i32_u(d)
	if uint32(d) <= 16383 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, _consts[104]))
	y = Fn9245(m, x, b+32, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == d {
		f = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[104]))
	B = Fn9255(m, A, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	Fn8929(m, k, 2, 8934856, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	G = *(*int32)(unsafe.Add(a, _consts[104]))
	l = 0
	H = Fn9253(m, G, l, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
g:
	g = 408
	goto h
a:
	return
b:
	if c <= 0 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, _consts[106]))
	if K <= base.I64_extend_i32_u(c) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn8929(m, 0, 2, 8541461, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
j:
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(u)
	f = 0
	goto b
k:
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(w)
	goto l
f:
	if uint32(f) <= 16383 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[105]))
	e = F
	goto i
}
func Fn9249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ag = Fn9238(m, l0, Q)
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
	Fn9443(m, c)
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
	Y = Fn28008(m, n, 10, l)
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
	p = Fn28008(m, n, 13, l)
	a = m.M
	i = Fn28008(m, n, 10, l)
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
	X = Fn28008(m, n, 13, l)
	a = m.M
	d = X
	goto b
u:
	e = d - B + 1
	goto v
w:
	Z = *(*int32)(unsafe.Add(a, _consts[91]))
	if Z != 0 {
		j = f
		q = h
		r = c
		goto a
	}
	E = e + u + 1
	F = Fn9491(m, c, E)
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
func Fn9437(m *base.Module, l0 int32, l1 int32) {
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
	Fn9433(m, l0, l1, J)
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
func Fn9626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[108]))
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
	Q = Fn9490(m, x)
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
	Fn9837(m, n, 8556371)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[109]))
	d = m.T0[W].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 14
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	Y = *(*int32)(unsafe.Add(a, _consts[110]))
	Z = Fn11291(m, Y, d, e)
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
	Fn9443(m, d)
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
	af = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if af&1 == 0 {
		h = o
		goto b
	}
	Fn11616(m, l2, d)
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
	I = Fn9490(m, q)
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
	G = Fn9441(m, q)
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[6]))))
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
	O = Fn9441(m, x)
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
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))))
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
func Fn9881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, p, q, h, r, s, c, t, u, v, w, f, x, i, g int32
	var y, j, z, A, B, C, k, d int32
	var l, n, D, E, o float64
	e = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if b != 5 {
		goto g
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(l, l) == 0 {
		return 0
	}
g:
	switch l1 - 4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
		d = e
	case 14:
		goto l
	}
c:
	return d
a:
	d = 1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto a
e:
	B = Fn11642(m, l2, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	k = B
	goto d
k:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if j&65280 != 0 {
		goto m
	}
n:
	Fn11651(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
j:
	switch b - 5 {
	case 0, 2:
		d = e
		goto c
	case 1:
		goto o
	default:
	}
	v = Fn11655(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = v
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if x&64 != 0 {
		goto p
	}
	i = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	goto a
i:
	if b == 5 {
		goto r
	}
	E = Fn11654(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	o = E
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	goto a
h:
	if b == 5 {
		goto t
	}
	if b != 4 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = r
	goto d
l:
	p = Fn11668(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		goto u
	}
	h = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	goto a
b:
	return 0
u:
	h = 3
	goto v
t:
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(n, float64(2.147483647e+09)) != 0 {
		d = e
		goto c
	}
	if base.F64_lt(n, float64(-2.147483648e+09)) != 0 {
		d = e
		goto c
	}
	goto e
r:
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = D
	goto s
o:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		f = c
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	f = c
	goto f
p:
	i = 6
	goto q
m:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
	goto n
}
func Fn9929(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[112]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+116))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = i + 1
	u = *(*int32)(unsafe.Add(a, _consts[113]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[109]))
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
	ad = 25637644
	ae = *(*int32)(unsafe.Add(a, _consts[112]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+124))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = af + ag<<(uint(k)%32)
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(O))) = ac
	ah = *(*int32)(unsafe.Add(a, _consts[112]))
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
	*(*int32)(unsafe.Add(a, _consts[113])) = v
	U = *(*int32)(unsafe.Add(a, uint32(d)+124))
	K = Fn9491(m, U, J)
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
func Fn9938(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = 8449039
	if y == z {
		goto i
	}
	i = y
	j = z
	A = 6
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[6]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[6]))))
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
	N = Fn9680(m, ac)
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
	ai = Fn9673(m, 549, ah, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	f = ai
d:
	Q = Fn9684(m, O, f)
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
func Fn9967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ab, b, ac, ad, ae, af, C, ag, ah, ai, D, c, aj, E, ak, al int32
	var am, F, an, G, ao, H, I, f, ap, aq, J, n, o, K, ar, as int32
	var p, q, at, L, r, N, g, h, au, O, av, aw, P, s, Q, t int32
	var u, v, R, ax, ay, az, aA, aB, aC, S, aD, T, U, aE, aF, i int32
	var d, V, aG, aH, w, x, aI, W, y, X, j, k, aJ, Y, aK, aL int32
	var Z, z, aa, A, B, l, aM, aN, aO, aP, aQ, e int32
	_, _ = ar, aG
	ab = m.G0
	b = ab - 32
	m.G0 = b
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ac != 2 {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if ad&16 != 0 {
		goto f
	}
	ae = Fn9570(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		e = -1
		goto b
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if C == 0 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ag != 2 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, _consts[114]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+C)))
	D = ai + 12
q:
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	if c != 0 {
		goto r
	}
s:
	if l4 != 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	if ax == 4 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	Fn11882(m, 9035770, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = b + 32
	return e
a:
	return 0
v:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if aC&1 == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if S == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, _consts[114]))
	T = *(*int32)(unsafe.Add(a, uint32(aD+S)))
	if T != 0 {
		goto w
	}
x:
	aE = Fn9568(m, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	i = aE
i:
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V == 0 {
		goto y
	}
	w = V
z:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = *(*int32)(unsafe.Add(a, uint32(x+(aI|w)<<2)))
	if W == -1 {
		goto A
	}
	y = W + x
	X = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if X == d {
		A = y
		goto j
	}
	j = y
	k = X
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aJ != w {
		goto c
	}
	if k == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Y != aK {
		goto c
	}
	aL = Fn28009(m, k+16, d+16, Y)
	a = m.M
	if aL == 0 {
		A = j
		goto j
	}
c:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Z == -1 {
		goto C
	}
	z = Z + x
	aa = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aa != d {
		j = z
		k = aa
		goto B
	}
	A = z
j:
	B = A
k:
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aM == 11 {
		goto D
	}
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ
	e = 0
	goto b
g:
	D = l1 + 312
	goto q
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	if aj == 4 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K == 0 {
		goto F
	}
	p = K
G:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(q+(at|p)<<2)))
	if L == -1 {
		goto H
	}
	r = L + q
	N = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if N == l3 {
		t = r
		goto m
	}
	g = r
	h = N
I:
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if au != p {
		goto d
	}
	if h == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if O != av {
		goto d
	}
	aw = Fn28009(m, h+16, l3+16, O)
	a = m.M
	if aw == 0 {
		t = g
		goto m
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if P == -1 {
		goto J
	}
	s = P + q
	Q = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if Q != l3 {
		g = s
		h = Q
		goto I
	}
	t = s
m:
	u = t
n:
	v = u
K:
	if v != 0 {
		goto v
	}
	goto s
E:
	E = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ak&4 != 0 {
		goto L
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G+(ao|l2)<<2)))
	if H == -1 {
		n = E
		goto e
	}
	I = H
M:
	f = I + G
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ap != l2 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aq != 0 {
		goto o
	}
	o = f
p:
	v = o
	goto K
e:
	o = n
	goto p
L:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(l2) < uint32(al) {
		goto N
	}
O:
	o = 0
	goto p
N:
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = am + l2<<4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if an != 0 {
		n = F
		goto e
	}
	goto O
P:
	n = E
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if J != -1 {
		I = J
		goto M
	}
	goto P
F:
	ar = Fn11774(m, l3)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = as
	goto G
H:
	u = 0
	goto n
J:
	u = 0
	goto n
t:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	e = R
	goto b
u:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn11882(m, 9035725, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = -1
	goto b
h:
	i = l1 + 132
	goto i
w:
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if U != 0 {
		i = U
		goto i
	}
	goto x
y:
	aG = Fn11774(m, d)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = aH
	goto z
A:
	B = 0
	goto k
C:
	B = 0
	goto k
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aO = Fn10035(m, l, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == -1 {
		e = -1
		goto b
	}
	goto l
	goto l
}
func Fn9982(m *base.Module, l0 int32) {
	a := m.M
	var c, r, s, e, t, u, v, w, x, f, g, y, z, h, i, j int32
	var A, k, b, l, B, n, C, o, d, D, p, E, q, F, G, H int32
	var I, J, K int32
	_, _ = F, H
	if l0 != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[115]))
	if h == 0 {
		goto f
	}
	i = h
g:
	j = *(*int32)(unsafe.Add(a, _consts[116]))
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
	*(*int32)(unsafe.Add(a, _consts[117])) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = 25638744
b:
	return
j:
	Fn11874(m, 16, 8823037, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if D == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if p == 25640040 {
		goto c
	}
	if p == 25640372 {
		goto c
	}
	Fn11883(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[52]))
	if q == 0 {
		goto b
	}
	F = Fn9983(m, q, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
f:
	o = *(*int32)(unsafe.Add(a, _consts[52]))
	if o == 0 {
		goto j
	}
	d = o
	goto d
e:
	c = *(*int32)(unsafe.Add(a, _consts[52]))
	if c != 0 {
		goto k
	}
	Fn9979(m, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = l0
	f = *(*int32)(unsafe.Add(a, _consts[115]))
	if f != 0 {
		i = f
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, _consts[119]))
	if g == y {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[120]))
	if g != z {
		d = l0
		goto d
	}
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r == 25640040 {
		goto l
	}
	Fn9979(m, l0, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = l0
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
	Fn11215(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
m:
	Fn11600(m, l0)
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
	k = *(*int32)(unsafe.Add(a, _consts[115]))
	if k == 0 {
		goto b
	}
	b = k
	goto i
c:
	H = Fn9983(m, d, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn11862(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10051(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = *(*int32)(unsafe.Add(a, _consts[121]))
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
	ae = Fn11678(m, l0+I, h, H+I, h)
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
	K = Fn10043(m, l0, 0, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if K != 0 {
		b = K
		goto b
	}
	Fn10053(m, l0, l1)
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
	x = *(*int32)(unsafe.Add(a, _consts[115]))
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
	Fn10052(m, l1, 8777673, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
s:
	u = *(*int32)(unsafe.Add(a, _consts[115]))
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
	Fn10052(m, l1, 8777321, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
r:
	s = *(*int32)(unsafe.Add(a, _consts[115]))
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
	Fn10052(m, l1, 8777521, 0)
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
	Fn10052(m, l1, 8462893, 0)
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
	W = Fn11678(m, l0+D, q, C+D, q)
	a = m.M
	if W != 0 {
		X = *(*int32)(unsafe.Add(a, _consts[121]))
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		d = Y
		r = X
		goto k
	}
	e = 1
	goto d
l:
	F = 16
	aa = Fn11678(m, l0+F, d, E+F, d)
	a = m.M
	if aa != 0 {
		ab = *(*int32)(unsafe.Add(a, _consts[121]))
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
func Fn10504(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn9465(m)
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
	Fn11804(m, F)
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
	Fn9486(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, u, d, v, l, g, n, w, o, x, y, z, b, A, p, B int32
	var C, c, D, E, q, F, e, h, G, H, r, s, I, i, t, J int32
	var f, K, j int32
	var L, N int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = k + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = v - 1
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(n) <= uint32(l) {
		goto e
	}
	o = l
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)+28))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+o*20)+11)))
	if y&6 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch A {
	case 0:
		goto g
	default:
	case 10:
		goto h
	}
i:
	c = Fn9465(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	q = c
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	j = l1
c:
	return j + 28
a:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + F
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h == 0 {
		goto k
	}
	if h&65280 == 0 {
		f = e
		goto d
	}
	if h&255 == 10 {
		goto l
	}
	i = e
m:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	f = i
d:
	N = *(*int64)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = N
	j = l1
	goto c
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if w&64 == 0 {
		goto a
	}
	o = n
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto i
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	q = C
	goto j
b:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = H
	goto c
l:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = r + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if I == 0 {
		f = s
		goto d
	}
	i = s
	goto m
}
func Fn10646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, s, b, t, u, f, h, v, w, n, x, c, i, d, y, z int32
	var j, A, B, C, e, D, E, g, F, G, H, I, J, o, K, L int32
	var p, N, O, k, P, q, Q, r, R, S, T int32
	var U int64
	l = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = l0 + t
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if v == 6 {
		goto f
	}
	n = Fn11655(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = n
	i = n
g:
	d = l0 + u
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+36))
	j = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, i, 2, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if J != 15 {
		o = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
b:
	if c == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if P == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Q - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return T + 28
f:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	c = l
	i = w
	goto g
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	e = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, i, 2, b, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == e {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[52]))
	if I == 0 {
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
	goto b
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if E != 10 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F != 1 {
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(e))) = U
	Fn9486(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10832(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = 25493620
	G = *(*int32)(unsafe.Add(a, _consts[122]))
	p = G - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		goto k
	}
l:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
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
	k = Fn11333(m, 25642860, B)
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
	Fn10099(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[52]))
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
	L = Fn10127(m, l0, t)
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
	I = 25493620
	J = *(*int32)(unsafe.Add(a, _consts[122]))
	r = J - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r == 0 {
		goto r
	}
s:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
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
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
q:
	return l1 + 56
r:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
}
func Fn11026(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11021(m, j, f, l0)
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
	Fn11804(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, _consts[52]))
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
	K = 25493620
	L = *(*int32)(unsafe.Add(a, _consts[122]))
	q = L - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto l
	}
m:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if N == 1 {
		u = r
		goto d
	}
	e = r
e:
	return e
b:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	A = Fn11020(m, z, f, l0)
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
	R = Fn10127(m, l0, u)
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
	O = 25493620
	P = *(*int32)(unsafe.Add(a, _consts[122]))
	s = P - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if s == 0 {
		goto p
	}
q:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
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
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
o:
	return l1 + 56
p:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
}
func Fn11264(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, g, e, h, d int32
	f = m.G0
	c = f - 16
	m.G0 = c
	b = Fn9467(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1104
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23161624
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(b))) = 30064771073
	if uint32(l0) < 9 {
		d = 8
		goto b
	}
	if 33554433 <= uint32(l0) {
		goto c
	}
	d = int32(2) << (uint(base.I32_clz(l0-1)^31) % 32)
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	m.G0 = c + 16
	return b
a:
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	e = 0
	Fn9438(m, e, 9229820, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = e
	goto b
}
func Fn11297(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn11775(m, l1+16, G)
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
	S = Fn11295(m, l0, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	goto d
o:
	O = Fn11274(m, l0, 0)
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
	I = Fn11273(m, l0, 0)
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
func Fn11352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, l, p, q, n, r, i, c, f, g, s, t, u, v, j int32
	var h, w, x, y, z, A, k, d, B, C, D, E, F, G, H, I int32
	var J, K, e, L, N, O int32
	_, _, _, _, _, _, _, _ = p, u, z, B, D, F, H, J
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = *(*int32)(unsafe.Add(a, _consts[124]))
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
	L = *(*int32)(unsafe.Add(a, _consts[124]))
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
	d = *(*int32)(unsafe.Add(a, _consts[125]))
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
	t = *(*int32)(unsafe.Add(a, _consts[125]))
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
	y = *(*int32)(unsafe.Add(a, _consts[125]))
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
	J = m.T0[d].(func(*base.Module, int32, int32) int32)(m, 9300056, 4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
l:
	F = m.T0[d].(func(*base.Module, int32, int32) int32)(m, 9157038, 5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
o:
	D = m.T0[d].(func(*base.Module, int32, int32) int32)(m, 9156986, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
n:
	B = m.T0[d].(func(*base.Module, int32, int32) int32)(m, 9156981, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9443(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, c, G, d, H, g, k, l, I, e, n, J, K, o, p int32
	var h, L, N, O, q, r, P, i, s, t, Q, f, u, R, j, S int32
	var v, T, U, w, x, y, z, V, W, X, A, B, Y, C, Z, aa int32
	var ab, D, E, ac, ad, ae int32
	F = m.G0
	b = F - 48
	m.G0 = b
	c = Fn11392(m, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn11392(m, l0, l1)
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
	U = Fn28009(m, v+16, 8847229, s)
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
	Fn11869(m, 8192, B, A, 8873994, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	Fn9443(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9443(m, c)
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
	Fn11869(m, 64, E, D, 9036061, b)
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
	k = *(*int32)(unsafe.Add(a, _consts[126]))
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
	Fn11869(m, 64, q, r, 8839690, b+16)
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
func Fn12107(m *base.Module, l0 int32) {
	a := m.M
	var i, v, c, w, j, x, y, z, A, B, f, d, C, D, E, k int32
	var F, b, g, l, n, G, H, I, o, e, p, q, J, h, K, r int32
	var L, N, O, P, Q, R, S, T, U, V, s, W, X, t, u int32
	_, _ = S, U
	i = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch w - 6 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
f:
	m.G0 = c + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	goto f
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn9441(m, 44)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Fn11260(m, d, D, 6800, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if k != 0 {
		goto g
	}
h:
	Fn11805(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X | 64
	t = d
	u = 7
	goto c
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	y = *(*int32)(unsafe.Add(a, _consts[127]))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, j+16, x, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn11805(m, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		t = z
		u = 6
		goto c
	}
a:
	return
g:
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = F
	g = i
	l = i
	n = k
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G&4 != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = I
	e = H
	p = g
	q = b + 24
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if r&65280 != 0 {
		goto l
	}
m:
	Fn12107(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e != 0 {
		goto n
	}
	U = Fn11307(m, d, o, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	s = n - 1
	if s != 0 {
		b = q
		g = p
		l = e
		n = s
		goto i
	}
	goto h
j:
	o = g
	e = l
	p = g + 1
	q = b + 16
	goto k
l:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	goto m
n:
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, _consts[127]))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, e+16, O, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn11292(m, d, Q, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn12350(m *base.Module, l0 int32) int32 {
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
	Fn12396(m, l0, 79, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	u = *(*int32)(unsafe.Add(a, _consts[128]))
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
	Fn12401(m, l0)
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
	A = *(*int32)(unsafe.Add(a, _consts[129]))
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
	Fn12391(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return 0
	}
a:
	return 0
e:
	Fn12391(m, l0)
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
	Fn12396(m, l0, 110, 8829145)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[130]))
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
func Fn12572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, k, l, e, d, f, n, o, z, A, b, g, p, q, r int32
	var s, B, C, h, t, D, E, F, G, H, i, u, v, I, J, w int32
	var x, K, j int32
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = y
h:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = 0
	if l0 == l {
		goto i
	}
	e = 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((d-48)&255) < 10 {
		b = e
		goto a
	}
	if uint32((d&223-65)&255) < 26 {
		b = e
		goto a
	}
	if uint32(d-45) < 2 {
		b = e
		goto a
	}
	if d == 95 {
		b = e
		goto a
	}
	if d == 126 {
		b = e
		goto a
	}
	f = base.I32_extend8_s(d)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n&1 != 0 {
		goto j
	}
	if n&4 == 0 {
		goto k
	}
	if f < 33 {
		b = 1
		goto a
	}
	if f == 33 {
		b = 0
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[132]))))
	b = A
a:
	if b&255 != 0 {
		goto b
	}
	g = k - 33
	if 31 < uint32(g) {
		goto d
	}
	if int32(1)<<(uint(g)%32)&-704622615 != 0 {
		goto b
	}
	if g != 4 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((p-48)&255) < 10 {
		goto e
	}
	switch p&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto e
	default:
	}
d:
	if l0 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	j = 0
f:
	return j
b:
	if k == 37 {
		goto n
	}
	r = 1
o:
	c = c + r
	goto h
i:
	b = l
	goto a
j:
	o = (f - 91) & 255
	if 35 <= uint32(o) {
		b = 0
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[131]))))
	b = z
	goto a
k:
	b = 0
	goto a
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((q-48)&255) < 10 {
		goto b
	}
	switch q&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto b
	default:
		goto d
	}
n:
	r = 3
	goto o
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = c - h
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if D&2 != 0 {
		goto r
	}
	G = Fn12571(m, h, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	i = G
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	u = -1
	if i == 0 {
		j = u
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if v != 0 {
		goto t
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Fn12688(m, w, c-w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x
	if x == 0 {
		j = u
		goto f
	}
	goto m
p:
	B = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[B].(func(*base.Module, int32))(m, s)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto q
	}
c:
	return 0
r:
	E = Fn12688(m, h, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	i = E
	goto s
t:
	I = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[I].(func(*base.Module, int32))(m, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	goto g
	goto g
}
func Fn12665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, j, b, z, e, c, k, f, g, A, l, B, C, D int32
	var h, E, F, G, n, H, o, p, q, r, I, s, J, t, K, L int32
	var N, u, O, P, Q, v, w, i int32
	var R int64
	_, _ = D, L
	x = m.G0
	d = x - 16
	m.G0 = d
	Fn12462(m)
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
	b = Fn12660(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, _consts[133]))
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
	P = *(*int32)(unsafe.Add(a, _consts[130]))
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
	c = e<<4 + 25697680
	k = e + 1
s:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 8859 {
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
	g = Fn12666(m, l0, 0, d+12)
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
	B = Fn12655(m, b, l, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn12030(m, l)
	a = m.M
	h = B
	goto v
j:
	Fn12202(m, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto k
l:
	Fn12251(m, s)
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
	Fn12202(m, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto q
}
func Fn13132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = *(*int32)(unsafe.Add(a, _consts[128]))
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
	Fn12269(m, o, n, p, 16, 0)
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
	G = *(*int32)(unsafe.Add(a, _consts[130]))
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
	J = *(*int32)(unsafe.Add(a, _consts[128]))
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
	Fn12269(m, u, t, v, 16, 0)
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
func Fn13209(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, x, f, c, o, y, z, h, A, i, B, p, C, D, j, E int32
	var k, F, q, G, r, H, s, t, I, J, u, K, l, L, n, N int32
	var O, d, P, Q, R, S, T, U, v, V, w, W, e, X, Y, b int32
	_, _, _ = P, S, X
	g = 0
	x = m.G0
	f = x - 32
	m.G0 = f
	c = -1
	if l0 == g {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = z
f:
	if h == 0 {
		l = g
		goto c
	}
	if h == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = A
h:
	if i == 0 {
		l = g
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch B {
	case 0, 3, 4, 5:
		l = g
		goto c
	case 1:
		s = g
		goto d
	case 2:
		goto i
	case 6:
		goto j
	default:
		b = c
	}
a:
	m.G0 = f + 32
	return b
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 9349938
	e = 0
	X = Fn12280(m, e, e, e, W, e, 25, 1, 3, e, e, e, e, e, 8580673, f+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	b = c
	goto a
c:
	L = *(*int32)(unsafe.Add(a, _consts[128]))
	n = m.T0[L].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if n == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 25769803776
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = Fn12593(m, R, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = Fn12685(m, U, 9007797)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if v < 0 {
		goto l
	}
	w = v + l
m:
	b = w
	goto a
e:
	h = 0
	goto f
g:
	i = 0
	goto h
d:
	t = Fn13196(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if t < 0 {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Fn12685(m, J, 9156401)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if u < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 3
	l = t + s + u
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	j = D
o:
	if j == 0 {
		b = c
		goto a
	}
	if j == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = E
q:
	if k == 0 {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if F != 2 {
		b = c
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn12653(m, G, q, l0+28)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if r < 0 {
		b = c
		goto a
	}
	s = r
	goto d
n:
	j = 0
	goto o
p:
	k = 0
	goto q
b:
	return 0
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f))) = 9349829
	d = 0
	P = Fn12280(m, d, d, d, O, d, 25, 2, 3, d, d, d, d, d, 8580673, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	b = c
	goto a
l:
	w = -1
	goto m
}
func Fn13504(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn15811(m, r+1, 4, 8984303, 897)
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
	Fn15908(m, k, 8984303, 919)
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
func Fn13618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	T = Fn15868(m, S)
	a = m.M
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+j))))
	V = Fn15868(m, U)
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
	P = Fn28015(m, O, d)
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
func Fn13736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn15082(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if g == 0 {
		n = -1
		goto g
	}
	B = Fn15030(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	l = 0
	D = Fn15542(m, g, l, k, y, z, l3, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn15031(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn15083(m, g)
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
	L = Fn16946(m, l2, c+12, c+8, e, e)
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
	w = Fn16136(m, j)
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
func Fn13912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, i, b, u, v, w, x, j, y, k, z, l, A, B, d, C int32
	var e, D, E, n, F, G, o, H, f, p, I, J, K, L, g, q int32
	var r, N, O, P, Q, R, S, T, h, U, s, V, c int32
	t = m.G0
	i = 16
	b = t - i
	m.G0 = b
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2008)))
	if u&i == 0 {
		goto g
	}
	if l2 != 128 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if x != 0 {
		goto c
	}
	j = Fn13848(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if uint32(j) < 2 {
		c = j
		goto b
	}
c:
	k = b + 8
	if k == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	l = 1
i:
	if l == 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D != 772 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+744))
	if E == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+716))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(n)+52))
	o = G & 255
	if uint32(o) <= 14 {
		goto k
	}
	f = 0
l:
	if f == 0 {
		goto d
	}
	p = Fn15178(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p <= 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	L = *(*int32)(unsafe.Add(a, uint32(K)+744))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J + (p + L) + 15
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g&-256 != 256 {
		goto e
	}
	q = 508
	if uint32(q) <= uint32(g) {
		goto n
	}
	r = q - g
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	N = Fn15949(m, l1, 21, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto p
	}
f:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1246, 8764992)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 80, 786691, h, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = h
b:
	m.G0 = b + 16
	return c
g:
	c = 2
	goto b
a:
	return 0
h:
	l = 0
	goto i
j:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1201, 8764992)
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
	c = d
	goto b
k:
	H = *(*int32)(unsafe.Add(a, uint32(F+o<<2)+840))
	f = H
	goto l
m:
	c = 0
	goto b
e:
	c = 1
	goto b
n:
	r = 1
	goto o
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, V, int32(0), s)
	goto e
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = Fn15936(m, l1, P, b+12, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto q
	}
	goto f
	goto f
}
func Fn14284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = Fn14311(m, o, l1, l2, l3)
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	T = Fn14335(m, s, 8558373, c)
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
	O = Fn28022(m, r)
	a = m.M
	P = Fn14311(m, q, r, O, c+12)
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
	X = Fn14311(m, y, j, k, c+12)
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
func Fn14580(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, i, j, f, k, l, n, o, F, G, p, q, H, I, r, J int32
	var K, a int32
	var g, d, s, t, u, v, w, h, x, y, z, A, B, e, C, D int64
	var E int64
	b = 0
	i = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	g = base.I64_extend_i32_s(i) + 1900
	if 9999 < uint64(g) {
		a = b
		goto a
	}
	j = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if j <= 0 {
		a = b
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	d = base.I64_extend_i32_s(f) + 1
	if 12 < uint64(d) {
		a = b
		goto a
	}
	k = *(*int32)(unsafe.Add(c, uint32(l0)))
	l = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	s = int64(1) << (uint(d) % 64)
	if s&5546 != 0 {
		h = 31
		goto b
	}
	if s&2640 == 0 {
		goto c
	}
	h = 30
b:
	x = base.I64_extend_i32_s(j)
	if uint64(h) < uint64(x) {
		a = b
		goto a
	}
	if 59 < k {
		a = b
		goto a
	}
	if 59 < l {
		a = b
		goto a
	}
	if 23 < n {
		a = b
		goto a
	}
	y = base.I64_extend_i32_s(k)
	z = base.I64_extend_i32_s(l)
	A = base.I64_extend_i32_s(n)
	if y|(z|A) < 0 {
		a = b
		goto a
	}
	p = 1
	if p < f {
		goto d
	}
	B = 9
e:
	q = 2
	H = base.I32_div_u_s((base.I32_wrap_i64(B+d)*153+q)&65535, int32(5))
	e = g - base.I64_extend_i32_u(base.B2i32(f < q))
	if e < 0 {
		goto f
	}
	C = e
g:
	I = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(C)), int32(400))
	D = base.I64_extend16_s(base.I64_extend_i32_u(I))
	E = D*-400 + e
	r = base.I32_extend16_s(base.I32_wrap_i64(E))
	J = base.I32_div_s(r, int32(4))
	K = base.I32_div_s(r, int32(-100))
	*(*int64)(unsafe.Add(c, uint32(l1))) = A*3600 + z*60 + y + (x+base.I64_extend_i32_u(H)+D*146097+E*365+base.I64_extend16_s(base.I64_extend_i32_u(J))+base.I64_extend16_s(base.I64_extend_i32_u(K)))*86400 - 62162121600
	a = p
a:
	return a
c:
	if d != 2 {
		a = b
		goto a
	}
	t = 28
	o = base.I32_wrap_i64(g) & 65535
	F = base.I32_rem_u_s(o, int32(100))
	if F != 0 {
		goto h
	}
	u = t
i:
	if i&3 != 0 {
		goto j
	}
	v = u
k:
	G = base.I32_rem_u_s(o, int32(400))
	if G != 0 {
		goto l
	}
	w = 29
m:
	h = w
	goto b
h:
	u = 29
	goto i
j:
	v = t
	goto k
l:
	w = v
	goto m
d:
	B = 65533
	goto e
f:
	C = e + 65137
	goto g
}
func Fn14581(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var b, c, f, j, d, k, g, l, n, o, p int64
	var q, r, s, t, u, v, w, x, e, y, F, G, H, h, I, J int32
	var z, A, B, C, D, i, K, E int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	if 18446743758140031616 <= uint64(l0-253402300800) {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
		f = 86400
		j = base.I64_div_s(l0, f)
		d = l0 - j*f
		if d < c {
			k = d + f
		} else {
			k = d
		}
		q = base.I32_wrap_i64(k)
		r = 3600
		s = base.I32_div_u_s(q, r)
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
		t = q - s*r
		u = 65535
		v = 60
		w = base.I32_div_u_s(t&u, v)
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
		*(*int32)(unsafe.Add(a, uint32(l1))) = (t - w*v) & u
		g = d>>63 + j
		l = g + 719468
		if -719468 < g {
			n = l
		} else {
			n = g + 573372
		}
		x = base.I32_div_s(base.I32_wrap_i64(n), int32(146097))
		o = base.I64_extend_i32_s(x)*-146097 + l
		e = base.I32_wrap_i64(o)
		y = -1460
		F = base.I32_div_s(e, y)
		G = base.I32_div_s(e, int32(36524))
		H = base.I32_div_s(e, int32(-146096))
		h = F + e + G + H
		I = base.I32_div_s(h, y)
		J = base.I32_div_s(h, int32(36500))
		z = base.I32_div_s(h, int32(365))
		p = o + base.I64_extend_i32_s(I) + base.I64_extend_i32_s(J) + base.I64_extend_i32_s(z)*-365
		A = base.I32_wrap_i64(p)
		B = base.I32_div_s(A*5+2, int32(153))
		if p < 306 {
			C = 3
		} else {
			C = -9
		}
		D = B + C
		i = 1
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = D - i
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = x*400 + z + base.B2i32(D < 3) - 1900
		K = base.I32_div_s(B*153+2, int32(-5))
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = A + K + i
		E = i
	} else {
		E = 0
	}
	return E
}
func Fn14590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn14151(m, d)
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
	w = Fn14148(m, b, 0, 20)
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
	B = Fn14337(m, q, 20, 9008015, e+-32)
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
	p = Fn14150(m)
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
	y = Fn14337(m, q, 20, 9007989, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	j = b
	goto e
}
func Fn14630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, t, b, j, u, v, w, x, y, z, k, l, c, A, B, C int32
	var g, D, d, E, F, G, H, I, n, J, K, o, p, L, N, O int32
	var P, q, Q, R, S, f, h, T, U, V, W, X, e, Y, Z, aa int32
	var r int32
	var s, ab, ac int64
	_, _ = w, Z
	i = 0
	t = m.G0
	b = t - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = b + 140
	if j != 0 {
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	w = Fn16143(m, b+80, 50, v, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
	k = 0
	l = i
g:
	c = Fn15101(m, l, b+80, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	d = Fn14296(m, 23374012)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
j:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8988330, 429, 8635281)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 46, 119, n, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = d
b:
	Fn15079(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn14297(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = 0
k:
	m.G0 = b + 144
	return r
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	goto e
a:
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = z
	l = y
	goto g
h:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8988330, 423, 8635281)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 46, 149, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = g
	goto b
l:
	if c == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = 1
	p = int32(uint32(K)>>(uint(o)%32)) & o
n:
	if p == 0 {
		goto c
	}
	L = Fn15168(m, c, 9164362)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto o
	}
	O = Fn15168(m, c, 9169352)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	q = 64
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	Q = Fn14304(m, d, 120, 0, b+72)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		e = d
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		e = d
		goto b
	}
	f = b + 32
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = 8686696
	h = b + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(h))) = s
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	ab = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ac
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = Fn15094(m, U, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		e = d
		goto b
	}
c:
	Fn15079(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = d
	goto k
i:
	F = Fn14304(m, d, 111, 0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 < F {
		goto l
	}
	goto j
m:
	p = 0
	goto n
o:
	q = 32
	goto p
}
func Fn14661(m *base.Module, l0 int32) int32 {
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
	g = 9182750
	C = Fn15679(m, l0, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		b = g
		goto b
	}
	h = 9176886
	E = Fn15679(m, l0, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		b = h
		goto b
	}
	i = 9166652
	G = Fn15679(m, l0, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		b = i
		goto b
	}
	j = 9160673
	I = Fn15679(m, l0, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		b = j
		goto b
	}
	k = 9163849
	K = Fn15679(m, l0, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		b = k
		goto b
	}
	l = 8772594
	N = Fn15679(m, l0, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		b = l
		goto b
	}
	n = 8557369
	P = Fn15679(m, l0, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		b = n
		goto b
	}
	o = 8772860
	R = Fn15679(m, l0, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		b = o
		goto b
	}
	p = 8557588
	T = Fn15679(m, l0, p)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		b = p
		goto b
	}
	q = 8772716
	V = Fn15679(m, l0, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		b = q
		goto b
	}
	r = 8557476
	X = Fn15679(m, l0, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		b = r
		goto b
	}
	s = 8772548
	Z = Fn15679(m, l0, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		b = s
		goto b
	}
	t = 8557323
	ab = Fn15679(m, l0, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		b = t
		goto b
	}
	u = 8772814
	ad = Fn15679(m, l0, u)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		b = u
		goto b
	}
	v = 8557542
	af = Fn15679(m, l0, v)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		b = v
		goto b
	}
	w = 8772670
	ah = Fn15679(m, l0, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		b = w
		goto b
	}
	x = 8557430
	aj = Fn15679(m, l0, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		b = x
		goto b
	}
	al = Fn15681(m, l0, d+12)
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
	Fn15481(m, e, e, e, c+12, A)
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
func Fn14929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, K, L, j, N, p, O, P, Q, x, R, y, c, e, S, h int32
	var T, k, U, l, V, i, W, X, Y, z, Z, A, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, B, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, b, f, g, C, aB, D, q, aC int32
	var n, E, o, r, s, F, G, aD, aE, t, u, v, H, aF, aG, w int32
	var aH, aI, I, J, aJ, aK int32
	d = 0
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < d {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 != 0 {
		c = l1
		e = d
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	p = Fn14379(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p != 0 {
		c = p
		e = p
		goto c
	}
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8982627, 261, 8470611)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 16, 524291, x, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = 0
	b = y
	f = d
	g = y
b:
	if b != 0 {
		goto i
	}
d:
	Fn14383(m, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = m.G0
	m.G0 = aK + 32
	return f
h:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn14384(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = Fn14386(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = Fn14386(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = Fn14386(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = Fn14386(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn14386(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		b = c
		f = d
		g = e
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(Z)+148))
	if A != 0 {
		goto j
	}
	ah = Fn14411(m, h, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		b = c
		f = d
		g = e
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ak = Fn14411(m, k, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		b = c
		f = d
		g = e
		goto b
	}
k:
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = base.B2i32(B == 0)
	if am == 0 {
		goto l
	}
	if B == 0 {
		goto e
	}
	ao = Fn14459(m, l, h, j, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		b = c
		f = d
		g = e
		goto b
	}
	aq = Fn14458(m, i, l, h, j, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		b = c
		f = d
		g = e
		goto b
	}
	as = Fn14486(m, l, i, 2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		b = c
		f = d
		g = e
		goto b
	}
	au = Fn14459(m, i, k, j, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		b = c
		f = d
		g = e
		goto b
	}
	aw = Fn14498(m, i, 27)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		b = c
		f = d
		g = e
		goto b
	}
	ay = Fn14452(m, h, l, i, j, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		b = c
		f = d
		g = e
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aA == 0 {
		b = c
		f = d
		g = e
		goto b
	}
e:
	b = c
	f = 1
	g = e
	goto b
a:
	return 0
j:
	aa = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, h, z, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		b = c
		f = d
		g = e
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+148))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, k, ac, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto k
	}
	b = c
	f = d
	g = e
	goto b
l:
	if an == 0 {
		goto e
	}
	b = c
	f = d
	g = e
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C != 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = aB - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = *(*int32)(unsafe.Add(a, uint32(aC+D<<2)))
	if uint32(q) <= uint32(n) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = q - n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E - o
	r = 1
	s = (E - r) & 15
	if o&r == 0 {
		t = o
		u = s
		goto g
	}
	F = 1
	G = o - F
	if s != 0 {
		t = G
		u = s - F
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	t = G
	u = 15
g:
	if q == n+r {
		goto f
	}
	v = u
	H = t
n:
	if v == 0 {
		goto o
	}
	w = v - 1
p:
	if w != 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	I = 15
r:
	J = H - 2
	if J != 0 {
		v = I
		H = J
		goto n
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C - 1
	goto d
o:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	w = 15
	goto p
q:
	I = w - 1
	goto r
}
func Fn15785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, n, o, f, p, g, q, c, r, s, t, h, u, v, w, i int32
	var x, b, y, j, z, A, B, k, C, D, E, d, F, l, G, H int32
	var I, J, K, L int32
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	f = Fn15791(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = Fn15792(m, n&65535)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	c = Fn15793(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8986725, 824, 8425319)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 15, 524550, h, h)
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
	b = Fn15906(m, 112, 8986725, 831)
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
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8986725, 828, 8425319)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 15, 524550, i, i)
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
	j = Fn15919(m, l3, 8986725, 836)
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
	Fn15124(m, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, H, 8986725, 857)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15908(m, b, 8986725, 858)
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
	k = Fn15145(m, l2, B, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8986725, 843, 8425319)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 15, 524557, d, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = d
	goto i
}
func Fn16035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c = Fn14690(m, l4, l3)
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
	aQ = Fn16048(m, l1+12, l2, l3)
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
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8985304, 100, 8717272)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 14, 126, G, G)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = -1
	goto b
e:
	ar = Fn16524(m, l5, l3)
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
	aE = Fn28022(m, aD)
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
	aI = Fn28022(m, ad)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = Fn16035(m, l0, l1, b, aJ, l4, l5)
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
	au = Fn28022(m, L)
	a = m.M
	t = 9226930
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
	ax = Fn28022(m, T)
	a = m.M
	ay = Fn28022(m, b)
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
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[134]))))
	if S == 0 {
		goto M
	}
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(S)
	u = f + 1
	if e^-1+N != u {
		f = u
		goto L
	}
	v = f + 9226931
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
	aO = Fn16048(m, l0+36, l2, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = aO
	goto b
}
func Fn16288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, h, w, x, y, z, A, B, i, C, D, E, b, F, G int32
	var j, H, I, k, J, c, K, L, l, N, O, n, P, d, e, Q int32
	var R, S, f, g, T, U, o, V, W, X, p, Y, Z, aa, q, ab int32
	var ac, r, ad, ae, s, af, t, ag int32
	if l0 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = Fn16144(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 22 {
		goto e
	}
	D = Fn16280(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = Fn16282(m, l0)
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
	c = Fn16511(m)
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
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8986537, 395, 8518929)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 33, 524303, n, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8986537, 375, 8518929)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 33, 143, h, h)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8986537, 380, 8518929)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 33, 113, i, i)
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
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8986537, 390, 8518929)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 33, 142, k, k)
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
	o = Fn16900(m, l1, T, U)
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
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8986537, 410, 8518929)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 33, 128, q, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn16515(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10301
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
	Fn16515(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return 0
s:
	return c
c:
	ad = Fn16524(m, c, r)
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
	p = Fn16900(m, D, W, X)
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
func Fn16322(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn16752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(e))) = l3
	A = Fn14335(m, l2, 8558373, e)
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
	ai = Fn14312(m, l2, 9356698)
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
	Q = Fn16144(m, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn16144(m, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn14110(m, l2, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto n
	}
	W = Fn14312(m, l2, 9159778)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		goto o
	}
	d = 0
	Y = Fn17034(m, l2, Q, P, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y <= 0 {
		b = d
		goto b
	}
	aa = Fn14312(m, l2, 9296783)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa <= 0 {
		b = d
		goto b
	}
	ac = Fn14110(m, l2, p)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac <= 0 {
		b = d
		goto b
	}
	ae = Fn14312(m, l2, 9159778)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		b = d
		goto b
	}
	ag = Fn17034(m, l2, S, O, 0)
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
	F = Fn14110(m, l2, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		b = h
		goto b
	}
	H = Fn14312(m, l2, 9296783)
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
	L = Fn14110(m, l2, K)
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
func Fn16783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn16512(m, f)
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
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8978474, 75, 9046540)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 34, 524303, v, v)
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
	Fn14113(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14113(m, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn16527(m, d, 10635)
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
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 10634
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
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8978474, 82, 9046540)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	Fn15028(m, 34, 110, 8580673, c)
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
	h = Fn16138(m, p, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = Fn16138(m, I, r)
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
	j = Fn14198(m, 23561312)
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
	T = Fn16524(m, d, j)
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
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8978474, 89, 9046540)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	Fn15028(m, 34, 110, 8580673, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = h
	n = i
	goto b
s:
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8978474, 95, 9046540)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 34, 524301, t, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = h
	n = i
	goto b
}
func Fn16971(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, N, c, O, v, P, Q, R, w, b, S, T, U, x, V, W int32
	var e, X, Y, Z, y, aa, ab, ac, ad, ae, af, ag, ah, ai, k, l int32
	var n, z, A, B, o, C, p, aj, ak, al, am, D, an, ao, ap, q int32
	var r, s, E, F, G, t, H, u, h, aq, f, i, ar, as, at, j int32
	var au, I, av, J, K, aw, L, d int32
	_ = Q
	g = 0
	N = m.G0
	c = N - 128
	m.G0 = c
	if l1 == g {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = Fn16143(m, c - -64, 50, P, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	b = Fn15101(m, w, c - -64, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	e = Fn15178(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e <= 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac != e {
		h = g
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ad != e {
		h = g
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = Fn17029(m, ae, b, c, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = 0
	if e == k {
		p = k
		goto e
	}
	l = c
	n = ai
	z = e
k:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A == B {
		goto l
	}
	p = A - B
e:
	if p != 0 {
		h = g
		goto c
	}
	aj = Fn17027(m, l0, b, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = 0
	if e == q {
		u = q
		goto f
	}
	r = c
	s = ap
	E = e
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if F == G {
		goto o
	}
	u = F - G
f:
	h = base.B2i32(u == 0)
c:
	Fn15079(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = h
b:
	m.G0 = c + 128
	return d
p:
	f = 0
q:
	i = 0
	if l2 == i {
		j = i
		goto d
	}
	if f < 0 {
		j = i
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ar <= f {
		j = i
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as+f<<2)))
	j = at
d:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	I = Fn16971(m, l0, au, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if I <= 0 {
		d = I
		goto b
	}
	J = 1
	K = f + J
	if l2 == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = aw
s:
	if K < L {
		f = K
		goto q
	}
	d = J
	goto b
g:
	if l2 == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = O
u:
	if v <= 0 {
		d = 1
		goto b
	}
	goto p
t:
	v = -1
	goto u
a:
	return 0
h:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8974093, 319, 8891139)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 39, 119, x, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15079(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = -1
	goto b
i:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8974093, 325, 8891139)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 39, 107, y, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15079(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = -1
	goto b
j:
	Fn15079(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = -1
	goto b
l:
	o = 1
	C = z - o
	if C != 0 {
		l = l + o
		n = n + o
		z = C
		goto k
	}
	p = k
	goto e
m:
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8974093, 340, 8891139)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 39, 102, D, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15079(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = -1
	goto b
o:
	t = 1
	H = E - t
	if H != 0 {
		r = r + t
		s = s + t
		E = H
		goto n
	}
	u = q
	goto f
r:
	L = -1
	goto s
}
func Fn17977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[135])))
	b = Fn15905(m, 128, 8981648, 1680)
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
	f = Fn15101(m, l0, 9164362, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = Fn15101(m, l0, 9169352, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = Fn15101(m, l0, 9173226, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = Fn15101(m, l0, 9194921, l1)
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
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8981648, 1675, 8424913)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	Fn15028(m, 15, 524550, 8962406, c+16)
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
	Fn15079(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15079(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15079(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15079(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn17975(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15908(m, b, 8981648, 1779)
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
	Fn15027(m, 8981648, 1700, 8424913)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	Fn15028(m, 15, 786691, 8407944, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = j
	goto c
}
func Fn17985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, B, b, C, f, D, i, r, j, g, k, l, E, F, G, H int32
	var I, s, J, K, d, h, n, L, N, t, u, c, v, w, o, p int32
	var x, y, z, A, e int32
	var O, P, Q, R int64
	q = 0
	B = m.G0
	b = B - 224
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(D)+40))
	if i <= q {
		e = 1
		goto a
	}
	r = C
	j = q
c:
	g = r
	k = 0
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(j)
	l = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = Fn15089(m, l0, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		e = l
		goto a
	}
	H = Fn15090(m, l0, b, 34)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		e = l
		goto a
	}
	s = l
e:
	J = Fn15095(m, l0, b+48, 168)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		goto f
	}
	d = s
	h = 0
g:
	if 511 < d {
		goto h
	}
	n = b + 48 + h
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	u = N | t<<8&3840
	if uint32(u) <= 3328 {
		goto i
	}
	c = d
j:
	if uint32(c) <= 511 {
		goto k
	}
	p = c
l:
	if uint32(p) < 512 {
		s = p
		goto e
	}
h:
	x = g + 512
	y = k + 1
	if y != i {
		g = x
		k = y
		goto d
	}
	z = 1
	A = j + z
	if A != i {
		r = x
		j = A
		goto c
	}
	e = z
a:
	m.G0 = b + 224
	return e
f:
	e = 0
	goto a
b:
	return 0
i:
	*(*uint16)(unsafe.Add(a, uint32(d+g))) = uint16(u)
	c = d + 2
	goto j
k:
	v = 4
	w = L<<(uint(v)%32) | int32(uint32(t)>>(uint(v)%32))
	if uint32(w) <= 3328 {
		goto m
	}
	o = c
n:
	if uint32(h) < 165 {
		d = o
		h = h + 3
		goto g
	}
	p = o
	goto l
m:
	*(*uint16)(unsafe.Add(a, uint32(c+g))) = uint16(w)
	o = c + 2
	goto n
}
func Fn19218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, w, e, x, y, z, f, A, c, g, B, h, C, i, D, j int32
	var E, k, F, l, G, n, H, o, I, p, J, q, K, r, L, s int32
	var N, t, O, u, P, Q, R, S, v int32
	var d int64
	if l1 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	e = 0
	x = Fn15127(m, w, e, b+28, e, -1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	v = 0
d:
	return v
b:
	return 0
a:
	return 0
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	f = z + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(f)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	c = 8
	g = A + int32(uint32(f)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(g)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	h = B + int32(uint32(g)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(h)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	i = C + int32(uint32(h)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(i)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	j = D + int32(uint32(i)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(j)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	k = E + int32(uint32(j)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(k)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	l = F + int32(uint32(k)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(l)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	n = G + int32(uint32(l)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(n)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	o = H + int32(uint32(n)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(o)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	p = I + int32(uint32(o)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(p)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	q = J + int32(uint32(p)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(q)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	r = K + int32(uint32(q)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(r)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	s = L + int32(uint32(r)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(s)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	t = N + int32(uint32(s)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(t)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	u = O + int32(uint32(t)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(u)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	Q = P + int32(uint32(u)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(Q)
	R = Fn19233(m, l0, l1, l2, l5, l6, l3, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = R
	goto d
}
func Fn19265(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn15030(m)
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
	p = 8472407
k:
	q = Fn15101(m, c, D, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	Fn15079(m, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = Fn17144(m, b, l, l, G, H, 9130039, l, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto l
	}
c:
	K = Fn15031(m)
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
	O = Fn17141(m, b+4, r, N, c)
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
	S = Fn17144(m, b, e, e, Q, R, 9130039, e, c)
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
	X = Fn19214(m, n)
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
	f = Fn15178(m, n)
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
	ab = Fn19213(m, l0, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = ab
	goto d
l:
	U = Fn15033(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn17142(m, b+4, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
i:
	A = Fn15033(m)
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
func Fn19303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, x, f, y, k, z, l, n, A, o, p, i, q, g, c, B int32
	var C, D, E, b, j, r, F, s, t, G, H, I, J, K, L, N int32
	var O, P, d, u, Q, R, S, T, U, V, W, v, X, w, h int32
	e = 0
	x = m.G0
	f = x - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = Fn15312(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if l != 0 {
		goto d
	}
	i = e
e:
	if l1 != 0 {
		goto f
	}
	w = k
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	h = 1
b:
	m.G0 = f + 16
	return h
a:
	return 0
d:
	n = Fn15178(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	if o < n {
		goto h
	}
	p = o
i:
	i = p
	goto e
h:
	p = n
	goto i
f:
	if uint32(l3) < uint32(k) {
		h = e
		goto b
	}
	if l5 != i {
		goto j
	}
	q = 0
k:
	if q != 0 {
		h = e
		goto b
	}
	g = f + 12
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = m.G0
	b = E - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	if l1 == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if G != 0 {
		goto m
	}
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)+92))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l4, l5, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
o:
	if d == 0 {
		goto p
	}
	Q = Fn14806(m, d, b+4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn14404(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn14404(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15908(m, d, 8981149, 47)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	v = 1
q:
	m.G0 = b + 16
	if v <= 0 {
		h = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = X
	goto g
j:
	q = i
	goto k
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	r = Fn14806(m, b+8, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = 0
	if s < r {
		goto s
	}
	t = s
t:
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	goto c
s:
	t = r
	goto t
u:
	O = Fn15314(m, l4, l5, c, B, l0+284, C, D)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
	goto o
m:
	H = *(*int32)(unsafe.Add(a, _consts[136]))
	I = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if H == I {
		goto u
	}
	goto n
p:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	v = u
	goto q
}
func Fn19816(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn15911(m, b, 64)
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
	an = Fn17695(m, b, c)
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
	Fn17693(m, c, t, N)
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
	Fn17693(m, c, C, 1)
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
	Fn17693(m, d, x, Y)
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
	Fn17693(m, d, E, 1)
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
	Fn17693(m, e, B, aj)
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
	Fn17693(m, e, G, 1)
	a = m.M
	base.MemoryFill(m, G, int32(0), int32(68))
	B = b + A
	p = h - A
	goto r
J:
	base.MemoryCopy(m, ai, b, A)
	goto K
}
func Fn19995(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, i, j, p, q, r, f, d, k, l, s, t, u, v, g int32
	var w, e, n, h, x, b int32
	o = m.G0
	c = o - 32
	m.G0 = c
	i = 8397351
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8892582
	Fn19918(m, 21, 8599197, c+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 190102
	*(*int32)(unsafe.Add(a, uint32(c))) = 8796958
	Fn19918(m, 21, 9006668, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	b = 8796931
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
	b = 9088135
	goto a
b:
	return 0
f:
	if int32(1)<<(uint(h)%32)&21037060 != 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[137])))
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
	u = Fn19937(m, d, 1)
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
	b = 8590136
	goto a
k:
	b = 8839872
	goto a
j:
	b = 8839561
	goto a
m:
	b = 8590136
	goto a
}
func Fn20118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn20131(m, u, b, l2)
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
	f = Fn19943(m, H, base.I64_extend_i32_u(d+1))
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
	G = Fn28022(m, l2)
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
func Fn20142(m *base.Module, l0 int32, l1 int64) int32 {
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
	e = Fn20120(m, l0, l1, d+28)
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
	J = Fn19983(m, b, f)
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
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 106499
	*(*int32)(unsafe.Add(a, uint32(d))) = 8796958
	i = 21
	Fn19918(m, i, 9006668, d)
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
	Fn19997(m, b, e, k, d+16)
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
	k = 8580673
	goto j
d:
	y = *(*int32)(unsafe.Add(a, _consts[138]))
	if y != 0 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, _consts[139]))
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
	Fn19923(m, b, c)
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
	z = *(*int32)(unsafe.Add(a, _consts[140]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 25704416
	D = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = D - A
	E = 25704452
	F = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = F - 1
	goto m
}
func Fn20290(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[138]))
	if k != 0 {
		goto h
	}
i:
	t = *(*int32)(unsafe.Add(a, _consts[139]))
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
	Fn19923(m, l0, b)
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
	l = *(*int32)(unsafe.Add(a, _consts[140]))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 25704416
	q = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = q - n
	r = 25704452
	s = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = s - 1
	goto i
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if A != 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, _consts[138]))
	if C != 0 {
		goto k
	}
l:
	K = *(*int32)(unsafe.Add(a, _consts[139]))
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
	Fn19923(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
k:
	D = *(*int32)(unsafe.Add(a, _consts[140]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 25704416
	H = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = H - E
	I = 25704452
	J = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = J - 1
	goto l
}
func Fn20355(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn20362(m, y, l1, l, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 78686
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	h = 11
	Fn19918(m, h, 9006668, b)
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
	Fn19977(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 78700
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8646157
	o = 11
	Fn19918(m, o, 9006668, b+16)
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
func Fn20670(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn20562(m, l0, 8954208, b)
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
	u = Fn20115(m, l0)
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
	Fn19984(m, l0, 9003011, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
j:
	A = Fn20127(m, d, 146, l1, c, l2)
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
func Fn20897(m *base.Module, l0 int32, l1 int64) {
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
func Fn20939(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	D = Fn20109(m, A, f+8, B, C)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + p
	c = N
a:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = Fn19988(m, E, h, -1, q, -1)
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
	w = Fn19937(m, e, 1)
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
		d = 9088135
		goto b
	}
	s = 8590136
	k = g & 255
	if 28 < uint32(k) {
		d = s
		goto b
	}
	if int32(1)<<(uint(k)%32)&21037060 != 0 {
		d = s
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[137])))
	d = J
b:
	Fn20062(m, l0, d, -1, 1, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	goto k
o:
	d = 8839872
	goto b
n:
	d = 8839561
	goto b
}
func Fn21111(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, g, n, s, t, c, h, o, u, v, d, i, p, w, x int32
	var e, j, q, y, z, f, k, r, A, B int32
	l = 0
	if l0 == l {
		goto c
	}
	b = l
d:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))))
	if g == n {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[144]))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[144]))))
	if s == t {
		goto b
	}
	c = 0
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))))
	if h != o {
		goto g
	}
	if h == 0 {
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
	if g == 0 {
		goto a
	}
	goto b
i:
	d = 0
j:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))))
	if i == p {
		goto k
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[144]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[144]))))
	if w != x {
		goto l
	}
m:
	d = d + 1
	goto j
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[144]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[144]))))
	if u == v {
		goto h
	}
	goto i
l:
	e = 0
n:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[147]))))
	if j == q {
		goto o
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[144]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[144]))))
	if y != z {
		goto p
	}
q:
	e = e + 1
	goto n
k:
	if i == 0 {
		goto a
	}
	goto m
p:
	f = 0
r:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))))
	if k != r {
		goto s
	}
	if k == 0 {
		goto a
	}
t:
	f = f + 1
	goto r
o:
	if j == 0 {
		goto a
	}
	goto q
s:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[144]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[144]))))
	if A == B {
		goto t
	}
	return 0
}
func Fn21141(m *base.Module, l0 int32, l1 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[138]))
	if C != 0 {
		goto e
	}
f:
	K = *(*int32)(unsafe.Add(a, _consts[139]))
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
	D = *(*int32)(unsafe.Add(a, _consts[140]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 25704416
		H = *(*int32)(unsafe.Add(a, _consts[141]))
		*(*int32)(unsafe.Add(a, _consts[141])) = H - E
		I = 25704452
		J = *(*int32)(unsafe.Add(a, _consts[142]))
		*(*int32)(unsafe.Add(a, _consts[142])) = J - 1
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
func Fn21153(m *base.Module, l0 int32, l1 int32) {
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
func Fn21255(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = int32(*(*uint16)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[149]))))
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
	D = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[150]))))
	v = int32(*(*uint16)(unsafe.Add(b, uint32(o)+uint32(_consts[149]))))
	if uint32(D+v) <= uint32(l0) {
		a = l0
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[151]))))
	if w&(l0^v)&1 != 0 {
		a = l0
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(w&254)+uint32(_consts[152]))))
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
	g = int32(*(*uint16)(unsafe.Add(b, uint32(f<<1)+uint32(_consts[153]))))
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
	z = int32(*(*uint16)(unsafe.Add(b, uint32(c<<1)+uint32(_consts[153]))))
	if uint32(int32(uint32(z)>>3)+z&7) < uint32(a) {
		h = a
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[154]))))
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
	G = int32(*(*int8)(unsafe.Add(b, uint32(c)+uint32(_consts[154]))))
	if G < 0 {
		h = a
		goto a
	}
	goto x
e:
	B = l0 + A
	goto f
}
func Fn21290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, s, t, g, u, v, w, x, j, y, z, A, d, B, C, D int32
	var E, F, h, G, H, I, i, J, K, k, L, b, l, N, e, f int32
	var n, O int32
	var o, p, q, r int64
	_ = H
	c = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < c {
		goto e
	}
	g = 7
	u = Fn19928(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		e = c
		f = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[138]))
	if w != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[156]))
	k = m.T0[K].(func(*base.Module, int32) int32)(m, 256)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k == 0 {
		e = c
		f = g
		goto b
	}
	b = k
d:
	l = 0
	base.MemoryFill(m, b, l, int32(256))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = N + 1
	e = b
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	n = f
g:
	O = m.G0
	m.G0 = O + 32
	return n
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	x = *(*int32)(unsafe.Add(a, _consts[155]))
	j = m.T0[x].(func(*base.Module, int32) int32)(m, 256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[157]))
	if uint32(z) <= 255 {
		goto h
	}
i:
	o = *(*int64)(unsafe.Add(a, _consts[158]))
	if o <= 0 {
		goto c
	}
	p = base.I64_extend_i32_s(j)
	q = int64(*(*uint32)(unsafe.Add(a, _consts[141])))
	if o-p <= q {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = 0
c:
	A = *(*int32)(unsafe.Add(a, _consts[156]))
	d = m.T0[A].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		e = c
		f = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[140]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[141]))
	h = D + F
	*(*int32)(unsafe.Add(a, _consts[141])) = h
	G = *(*int32)(unsafe.Add(a, _consts[160]))
	if uint32(G) < uint32(h) {
		goto k
	}
l:
	H = 25704452
	I = *(*int32)(unsafe.Add(a, _consts[142]))
	i = I + 1
	*(*int32)(unsafe.Add(a, _consts[142])) = i
	J = *(*int32)(unsafe.Add(a, _consts[161]))
	if uint32(i) <= uint32(J) {
		b = d
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = i
	b = d
	goto d
h:
	*(*int32)(unsafe.Add(a, _consts[157])) = 256
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[159])) = 1
	r = *(*int64)(unsafe.Add(a, _consts[162]))
	if r == 0 {
		goto c
	}
	if q < r-p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	n = 7
	goto g
k:
	*(*int32)(unsafe.Add(a, _consts[160])) = h
	goto l
}
func Fn21399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, i, c, y, e, z, A, j, k, B, C, D, l, n, o, E int32
	var p, F, f, q, g, r, s, G, t, H, I, h, u, v, w, x int32
	var b, J int32
	d = l2
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(i)
	c = 43
	if l1 == i {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y != -1059136595 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z != -1 {
		goto d
	}
	if 17 < uint32(d) {
		b = c
		goto a
	}
	if e != 0 {
		b = c
		goto a
	}
e:
	n = int32(1) << (uint(d) % 32)
	if n&30657 == 0 {
		goto c
	}
	o = 93
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if E != 0 {
		b = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if p == 0 {
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(p)+84)))
	if F != 0 {
		b = o
		goto a
	}
c:
	if d == 5 {
		goto f
	}
g:
	if n&133695 != 0 {
		goto b
	}
	H = Fn22161(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto h
	}
	if H == 0 {
		goto b
	}
	b = 93
a:
	if l3 != 0 {
		goto i
	}
j:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	return base.B2i32(J != 0)
d:
	if e == 0 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A != 764702 {
		b = c
		goto a
	}
	j = e + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(k) < uint32(B) {
		goto k
	}
	l = 0
l:
	if 17 < uint32(d) {
		b = c
		goto a
	}
	if l == l1 {
		goto e
	}
	b = c
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(C+k<<2)))
	l = D
	goto l
b:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+24)))
	if 6 < uint32(h) {
		goto m
	}
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(l1+h<<(uint(u)%32))+26)) = uint16(d)
	v = h + u
	*(*uint16)(unsafe.Add(a, uint32(l1)+24)) = uint16(v)
	w = 0
	if d != 0 {
		goto n
	}
	x = w
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(v)
	b = w
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f == 0 {
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	if q == 0 {
		goto b
	}
	g = f + 86
	r = q
p:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if 25 < uint32((s-16384)&65535) {
		goto q
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[163]))))
	if G != 0 {
		b = 93
		goto a
	}
q:
	t = r - 1
	if t != 0 {
		g = g + 2
		r = t
		goto p
	}
	goto g
h:
	return 0
m:
	b = 93
	goto a
n:
	x = l1
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	goto j
}
func Fn21618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	h = Fn21616(m, l0, g+16, r, l3, l4, c+28)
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
	Fn21514(m, l0, 8760278, 0)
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
		d = 9087067
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	Fn21514(m, l0, 8762852, c+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = h
	goto a
m:
	d = 8397365
	goto c
l:
	d = 8882281
	goto c
k:
	d = 8882308
	goto c
j:
	d = 8870463
	goto c
i:
	d = 8618049
	goto c
n:
	Fn21514(m, l0, 8701974, 0)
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
	Fn21517(m, l0, 8540198, c)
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
func Fn21806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, h, r, d, s, i, t, c, e, u, g, v, j, w, x int32
	var y, z, A, k, B, C, D, E, l, F, G, H, I, n, o, p int32
	var J, K, b int32
	q = m.G0
	f = q - 16
	m.G0 = f
	h = 2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn22008(m, r, 8673860)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	i = Fn21540(m, l0, 8394632)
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
	e = Fn21783(m, l0, d, c, c)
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
	H = *(*int32)(unsafe.Add(a, _consts[164]))
	if H <= 0 {
		b = c
		goto a
	}
h:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+152)))
	n = I
	o = 9190973
	p = 0
i:
	J = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	Fn21526(m, l0, o, f)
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
	y = *(*int32)(unsafe.Add(a, _consts[164]))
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
	o = 8927325
	p = e
	goto i
k:
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if w <= 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, _consts[164]))
	if 0 < x {
		goto c
	}
	b = e
	goto a
l:
	b = e
	goto a
e:
	Fn21962(m, l0)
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
	G = *(*int32)(unsafe.Add(a, _consts[164]))
	if 0 < G {
		goto h
	}
	b = c
	goto a
}
func Fn22231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, j, y, k, h, b, i, z, d, e, A, l, B, n, f, g int32
	var o, C, p, q, D, r, s, t int32
	var u, v, E, w, x, F float64
	c = 8 - l2
	j = Fn22248(m, l0, int32(4)<<(uint(c)%32))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	k = int32(base.Ui32(int32(32768)) >> (uint(l2) % 32))
	u = base.F64_mul(base.F64_convert_i32_s(l3), float64(1e-05))
	h = int32(base.Ui32(int32(65536))>>(uint(l2)%32)) - 1
	v = base.F64_div(float64(1), base.F64_convert_i32_u(h))
	b = 0
b:
	i = Fn22249(m, l0, 512)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j+b<<2))) = i
	if base.B2i32(uint32(l3-95000) < 10001) == 0 {
		goto c
	}
	f = i
	g = 0
d:
	o = int32(int64(g<<(uint(c)%32)) + int64(b))
	if l2 != 0 {
		goto e
	}
	p = o
f:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(p)
	q = int32(int64((g+1)<<(uint(c)%32)) + int64(b))
	if l2 != 0 {
		goto g
	}
	r = q
h:
	*(*uint16)(unsafe.Add(a, uint32(f+2))) = uint16(r)
	s = g + 2
	if s != 256 {
		f = f + 4
		g = s
		goto d
	}
i:
	t = b + 1
	if int32(uint32(t)>>(uint(c)%32)) == 0 {
		b = t
		goto b
	}
	return
a:
	return
c:
	d = i
	e = 0
j:
	E = Fn27915(m, base.F64_mul(v, base.F64_convert_i32_u(int32(int64(e<<(uint(c)%32))+int64(b)))), u)
	a = m.M
	w = float64(65535)
	x = float64(0.5)
	A = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(E, w), x)))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	l = 2
	F = Fn27915(m, base.F64_mul(v, base.F64_convert_i32_u(int32(int64((e+1)<<(uint(c)%32))+int64(b)))), u)
	a = m.M
	B = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(F, w), x)))
	*(*uint16)(unsafe.Add(a, uint32(d+l))) = uint16(B)
	n = e + l
	if n != 256 {
		d = d + 4
		e = n
		goto j
	}
	goto i
e:
	C = base.I32_div_u_s(o*65535+k, h)
	p = C
	goto f
g:
	D = base.I32_div_u_s(q*65535+k, h)
	r = D
	goto h
}
func Fn22293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn22254(m, l0, b+12, l2)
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
	G = Fn13342(m, F, b+12, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = G
d:
	o = 0
	H = Fn22261(m, l0, o, o)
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
	Fn22242(m, l0, 8892582)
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
	A = Fn22261(m, l0, l2, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn22242(m, l0, 8737915)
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
func Fn22336(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			*(*int32)(unsafe.Add(a, uint32(C+12))) = 15033
		}
	}
	return
}
func Fn22437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			*(*int32)(unsafe.Add(a, uint32(F+12))) = 15044
		}
	}
	return
}
func Fn22447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			*(*int32)(unsafe.Add(a, uint32(F+12))) = 15055
		}
	}
	return
}
func Fn22490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, E, F, e, f, G, H, I, J, g, b, h, c, d, i, j int32
	var K, L, k, l, n, N, O, P, o, p, Q, R, q, r, s, S int32
	var T, t, u, v, U, V, W, w, x, X, Y, y, z, A, B, C int32
	var Z int32
	var aa, ab int64
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l2 == 0 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I == 0 {
		goto g
	}
h:
	Z = m.G0
	m.G0 = Z + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 40
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	m.T0[G].(func(*base.Module, int32))(m, e)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto f
	}
a:
	return
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = -1
	b = l2 + F
	h = int32(int64(J) | int64(l1&int32(int64(g<<(uint(l2)%32))^int64(g))<<(uint(24-b)%32)))
	if 8 <= b {
		goto i
	}
	B = h
	C = b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = B
	goto h
i:
	c = h
	d = b
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i + j
	K = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = L - j
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k
	if k == 0 {
		goto l
	}
m:
	q = 16711680
	if c&q != q {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r + s
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = T - s
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	U = *(*int32)(unsafe.Add(a, uint32(v)+12))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto n
	}
c:
	ab = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
b:
	y = 8
	z = d - y
	A = c << (uint(y) % 32)
	if 15 < d {
		c = A
		d = z
		goto k
	}
	B = A
	C = z
	goto j
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto o
	}
p:
	aa = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	goto m
o:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 24
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	m.T0[Q].(func(*base.Module, int32))(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 24
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	m.T0[X].(func(*base.Module, int32))(m, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn23324(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
				t = 23898336
			} else {
				t = 23898304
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
func Fn23564(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn23561(m, b+32, b, l0, l1)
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
func Fn23640(m *base.Module, l0 int32, l1 int32) {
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
	b = Fn25472(m, 40)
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
	h = Fn25472(m, l)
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
	Fn25474(m, n)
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
func Fn23650(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 23910780
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+368)))
	if Z != 0 {
		goto A
	}
b:
	ac = Fn23502(m, l0+344)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 23912744
	ae = Fn26714(m, l0+252)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 23913264
	Fn23811(m, l0+232)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26714(m, l0+36)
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
	Fn25474(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, f, l, n, o, b, p, q, g, r, s, h, t, u, v int32
	var i, w, x, y, c, d, e, z, A, B, C, D, E, F int32
	var G, H, I, J, K, L, N int64
	_, _, _ = l, t, w
	if l0 == l2 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = k
	G = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = H
	f = 28
	l = Fn26720(m, l2+f, l0+f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = o
	b = 96
	base.MemoryCopy(m, l2+b, l0+b, b)
	I = *(*int64)(unsafe.Add(a, uint32(l0)+196))
	*(*int64)(unsafe.Add(a, uint32(l2)+196)) = I
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+208)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+216)) = uint8(q)
	g = 224
	Fn23808(m, l2+g, l0+g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l2)+236)) = s
	h = 244
	t = Fn26720(m, l2+h, l0+h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l2)+332)) = v
	J = *(*int64)(unsafe.Add(a, uint32(l0)+324))
	*(*int64)(unsafe.Add(a, uint32(l2)+324)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+316))
	*(*int64)(unsafe.Add(a, uint32(l2)+316)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+308))
	*(*int64)(unsafe.Add(a, uint32(l2)+308)) = L
	i = 336
	w = Fn23494(m, l2+i, l0+i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l0 == l2 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+384))
	if 0 < y {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if c <= 0 {
		goto c
	}
	d = c << 3
	e = Fn25472(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+360)))
	if A != 0 {
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+352)) = e
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+360)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l2)+356)) = c
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	base.MemoryCopy(m, e, E, d)
b:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+400)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+400)) = uint8(F)
	N = *(*int64)(unsafe.Add(a, uint32(l0)+392))
	*(*int64)(unsafe.Add(a, uint32(l2)+392)) = N
	return
e:
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+400)) = uint8(j)
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+384)) = 7
	goto b
f:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	Fn25474(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn23705(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		t = 9357320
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
		n = 9357320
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
	e = Fn26851(m, j, o, b+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	J = Fn26852(m, e, 8507591, b+8, b+12)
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
	Fn26834(m, e)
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
	l = 9357320
z:
	o = l
	goto e
y:
	l = k
	goto z
a:
	return
g:
	f = Fn26851(m, q, u, b+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	T = Fn26852(m, f, 8507591, b+8, b+12)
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
	s = 9357320
F:
	u = s
	goto g
E:
	s = r
	goto F
A:
	Fn26834(m, f)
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
func Fn23713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	f = Fn26707(m, b+192, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if n&1 == 0 {
		goto b
	}
	o = Fn26720(m, f, l1+320)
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
	J = Fn26714(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	m.G0 = b + 256
	return
f:
	H = Fn26020(m, b+124)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 24309316
	Fn26021(m, b+124, f, 0, 1, l3)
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
	w = Fn23781(m, b+28, b+124, l2, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26722(m, c+-64, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 23912744
	A = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	N = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	B = Fn26714(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn26020(m, b+124)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn26714(m, f)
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
func Fn23973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	h = Fn12170(m, g, 24309524, 23892364, 0)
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
func Fn23974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	h = Fn12170(m, g, 24309524, 23892364, 0)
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
func Fn25073(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	L = Fn24610(m, K, l)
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
	ag = Fn24266(m, W, l2)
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
	R = Fn24610(m, O, z)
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
func Fn25139(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(q)>>4))+uint32(_consts[167]))))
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[166]))))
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
func Fn25141(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[167]))))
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[166]))))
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
func Fn26200(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if g == 17891 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	p = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	z = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, _consts[171]))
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
	if f != 17890 {
		goto i
	}
j:
	if l1 == 1 {
		goto a
	}
	goto f
i:
	v = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	l = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	w = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, _consts[175]))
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
func Fn26628(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn25472(m, 24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	c = Fn27064(m, d, 15819, 15836, 1, b+12)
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
	Fn26605(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	e = Fn25472(m, 64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	E = Fn26707(m, e, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn27083(m, G, E, 18080, b+12)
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
	Fn27068(m, i)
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
	Fn26605(m, l0)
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
	Fn27068(m, g)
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
	Fn25474(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto k
h:
	Fn25474(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto i
}
func Fn26782(m *base.Module, l0 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[176]))
	if A == 2 {
		goto b
	}
	B = Fn26563(m, 25711256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	k = 0
	c = Fn26417(m, k, 8429957, 8437077, 18134, k, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = c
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
	E = Fn26403(m, e)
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
	*(*int32)(unsafe.Add(a, _consts[179])) = int32(uint32(h) >> 24)
	w = 255
	*(*int32)(unsafe.Add(a, _consts[180])) = int32(uint32(h)>>16) & w
	*(*int32)(unsafe.Add(a, _consts[181])) = int32(uint32(h)>>8) & w
	Fn26192(m, 19, 18135)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = O
c:
	*(*int32)(unsafe.Add(a, _consts[177])) = i
	Fn26564(m, 25711256)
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
	x = *(*int32)(unsafe.Add(a, _consts[177]))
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
	F = Fn26382(m, r, r, b+p, q, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[182])) = F
	goto j
k:
	t = -1
	H = Fn26382(m, t, t, b+f, s, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = H
	goto l
m:
	v = -1
	K = Fn26382(m, v, v, b+g, u, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[184])) = K
	goto n
}
func Fn26907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = Fn28015(m, l1, B)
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
	z = Fn28015(m, l1, y)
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
func Fn27029(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn26695(m, l0, b+14, 0, 1)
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
	y = Fn26695(m, l0, b+14, 0, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>11)&30)+uint32(_consts[185]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(A)
	B = Fn26695(m, l0, b+14, 0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>7)&30)+uint32(_consts[185]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(D)
	E = Fn26695(m, l0, b+14, 0, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>3)&30)+uint32(_consts[185]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(G)
	H = Fn26695(m, l0, b+14, 0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1&15<<(uint(c)%32))+uint32(_consts[185]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(J)
	K = Fn26695(m, l0, b+14, 0, c)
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
	i = Fn26695(m, l0, b+14, 0, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>27)&30)+uint32(_consts[185]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(k)
	l = Fn26695(m, l0, b+14, 0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>23)&30)+uint32(_consts[185]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(o)
	p = Fn26695(m, l0, b+14, 0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>19)&30)+uint32(_consts[185]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(r)
	s = Fn26695(m, l0, b+14, 0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>15)&30)+uint32(_consts[185]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(u)
	v = Fn26695(m, l0, b+14, 0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn27377(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	y = Fn27978(m, k, 1, x, w)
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
	r = Fn27978(m, i, 1, q, p)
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
func Fn27512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var aX, b, ai, aY, aj, aZ, ak, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, O, P, u, v, w, x, al, Q, am, an, ao, ap, R, aq, ar int32
	var as, at, c, y, d, S, e, au, z, T, av, f, U, A, V, B int32
	var W, X, aw, ax, Y, ay, Z, aa, C, ab, az, aA, ac, D, E, aB int32
	var aC, ad, ae, af, aD, aE, aF, aG, F, ba, bb, bc, bd, be, bf, n int32
	var g, bg, G, bh, bi, bj, aH, bk, o, h, bl, H, bm, bn, bo, aI int32
	var bp, p, i, bq, I, br, bs, bt, aJ, aK, ag, aL, q, aM, aN, aO int32
	var bu, r, j, bv, J, bw, bx, by, aP, bz, ah, bA, s, k, bB, K int32
	var bC, bD, bE, aQ, bF, t, l, bG, L, bH, bI, bJ, aR, aS int32
	var aT, aU, aV, aW, N int64
	_, _ = ba, bz
	aX = m.G0
	b = aX - 96
	m.G0 = b
	ai = 12
	aY = *(*int32)(unsafe.Add(a, uint32(l4+ai)))
	aj = 8
	aZ = *(*int32)(unsafe.Add(a, uint32(l4+aj)))
	ak = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(l4+ak)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l5+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l5+24)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l5+20)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l5+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l5+ai)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l5+aj)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l5+ak)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	O = a8
	P = a9
	u = 1797285236
	v = 2036477234
	w = 857760878
	x = 1634760805
	al = a0
	Q = a4
	am = aZ
	an = a5
	ao = a6
	ap = a7
	R = a3
	aq = aY
	ar = a2
	as = a1
	at = 22
d:
	c = 7
	y = base.I32_rotl(x+R, c) ^ an
	d = 9
	S = base.I32_rotl(y+x, d) ^ am
	e = 13
	au = base.I32_rotl(S+y, e) ^ R
	z = base.I32_rotl(u+Q, c) ^ ao
	T = base.I32_rotl(z+u, d) ^ al
	av = base.I32_rotl(T+z, e) ^ Q
	f = 18
	U = base.I32_rotl(av+T, f) ^ u
	A = as ^ base.I32_rotl(O+v, c)
	V = au ^ base.I32_rotl(U+A, c)
	B = aq ^ base.I32_rotl(P+w, c)
	W = ar ^ base.I32_rotl(B+w, d)
	X = base.I32_rotl(V+U, d) ^ W
	aw = base.I32_rotl(X+V, e) ^ A
	ax = base.I32_rotl(aw+X, f) ^ U
	Y = base.I32_rotl(v+A, d) ^ ap
	ay = base.I32_rotl(A+Y, e) ^ O
	Z = base.I32_rotl(ay+Y, f) ^ v
	aa = base.I32_rotl(Z+B, c) ^ av
	C = base.I32_rotl(aa+Z, d) ^ S
	ab = base.I32_rotl(C+aa, e) ^ B
	az = base.I32_rotl(ab+C, f) ^ Z
	aA = base.I32_rotl(B+W, e) ^ P
	ac = base.I32_rotl(W+aA, f) ^ w
	D = base.I32_rotl(ac+y, c) ^ ay
	E = base.I32_rotl(D+ac, d) ^ T
	aB = base.I32_rotl(E+D, e) ^ y
	aC = base.I32_rotl(aB+E, f) ^ ac
	ad = base.I32_rotl(S+au, f) ^ x
	ae = base.I32_rotl(ad+z, c) ^ aA
	af = base.I32_rotl(ae+ad, d) ^ Y
	aD = base.I32_rotl(af+ae, e) ^ z
	aE = base.I32_rotl(aD+af, f) ^ ad
	aF = 2
	aG = at - aF
	if uint32(aF) < uint32(aG) {
		O = D
		P = ae
		u = ax
		v = az
		w = aC
		x = aE
		al = E
		Q = aa
		am = C
		an = aB
		ao = aD
		ap = af
		R = V
		aq = ab
		ar = X
		as = aw
		at = aG
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+24))) = C
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E
	*(*int32)(unsafe.Add(a, uint32(b+16))) = D
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ax
	*(*int32)(unsafe.Add(a, uint32(b+8))) = az
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aC
	F = l4 + 16
	ba = Fn27526(m, b+32, 32, F, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[186]))
	bd = m.T0[bc].(func(*base.Module, int32, int32, int64, int32) int32)(m, l2, l1, l3, b+32)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	if base.B2i32(uint32(l0) < uint32(l1))&base.B2i32(uint64(base.I64_extend_i32_u(l1-l0)) < uint64(l3)) == 0 {
		goto g
	}
h:
	aK = base.I32_wrap_i64(l3)
	if aK != 0 {
		goto i
	}
j:
	aT = 32
	if uint64(aT) <= uint64(l3) {
		goto k
	}
	aU = l3
l:
	ag = l0
	N = aU
m:
	aL = b - -64
	q = base.I32_wrap_i64(N)
	aM = 0
	aN = base.B2i32(q == aM)
	if aN == aM {
		goto n
	}
o:
	aO = b + 32
	Fn27528(m, aO, aO, N+32, F, b)
	a = m.M
	if aN == 0 {
		goto p
	}
q:
	bu = m.G0
	r = bu - 16
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b + 32
	j = 0
r:
	bv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(bv+j))) = uint8(J)
	bw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(bw+j+1))) = uint8(J)
	bx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(bx+j+2))) = uint8(J)
	by = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(by+j+3))) = uint8(J)
	aP = j + 4
	if 64 != aP {
		j = aP
		goto r
	}
	if uint64(l3) < 33 {
		goto b
	}
	bz = Fn27527(m, l0+q, ag+q, l3-N, F, 1, b)
	a = m.M
b:
	bF = m.G0
	t = bF - 16
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
	l = 0
s:
	bG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(bG+l))) = uint8(L)
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(bH+l+1))) = uint8(L)
	bI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(bI+l+2))) = uint8(L)
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(bJ+l+3))) = uint8(L)
	aR = l + 4
	if 32 != aR {
		l = aR
		goto s
	}
t:
	aS = 0
u:
	m.G0 = b + 96
	return aS
a:
	return 0
e:
	bf = m.G0
	n = bf - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	g = 0
v:
	bg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(bg+g))) = uint8(G)
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(bh+g+1))) = uint8(G)
	bi = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(bi+g+2))) = uint8(G)
	bj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(bj+g+3))) = uint8(G)
	aH = g + 4
	if 32 != aH {
		g = aH
		goto v
	}
	aS = -1
	goto u
f:
	bk = m.G0
	o = bk - 16
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	h = 0
w:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(bl+h))) = uint8(H)
	bm = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*uint8)(unsafe.Add(a, uint32(bm+h+1))) = uint8(H)
	bn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*uint8)(unsafe.Add(a, uint32(bn+h+2))) = uint8(H)
	bo = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*uint8)(unsafe.Add(a, uint32(bo+h+3))) = uint8(H)
	aI = h + 4
	if 32 != aI {
		h = aI
		goto w
	}
	bp = m.G0
	p = bp - 16
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b + 32
	i = 0
x:
	bq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(bq+i))) = uint8(I)
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(br+i+1))) = uint8(I)
	bs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(bs+i+2))) = uint8(I)
	bt = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(bt+i+3))) = uint8(I)
	aJ = i + 4
	if 64 != aJ {
		i = aJ
		goto x
	}
	goto t
y:
	ah = b + 32
	Fn27528(m, ah, ah, 32, F, b)
	a = m.M
	bA = m.G0
	s = bA - 16
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ah
	k = 0
z:
	bB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(bB+k))) = uint8(K)
	bC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(bC+k+1))) = uint8(K)
	bD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(bD+k+2))) = uint8(K)
	bE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(bE+k+3))) = uint8(K)
	aQ = k + 4
	if 64 != aQ {
		k = aQ
		goto z
	}
	goto b
c:
	if l3 == 0 {
		goto y
	}
	aV = 32
	if uint64(aV) <= uint64(l3) {
		goto A
	}
	aW = l3
B:
	ag = l1
	N = aW
	goto m
g:
	if uint32(l0) <= uint32(l1) {
		goto c
	}
	if uint64(l3) <= uint64(base.I64_extend_i32_u(l0-l1)) {
		goto c
	}
	goto h
i:
	base.MemoryCopy(m, l0, l1, aK)
	goto j
k:
	aU = aT
	goto l
A:
	aW = aV
	goto B
n:
	base.MemoryCopy(m, aL, ag, q)
	goto o
p:
	base.MemoryCopy(m, l0, aL, q)
	goto q
}
func Fn27640(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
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
	Fn27619(m, l0+8, H, 0)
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
	b = Fn28044(m, 104)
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
	e = Fn28044(m, 20)
	a = m.M
	if e == 0 {
		goto V
	}
	y = Fn28044(m, h+1)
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
	aI = Fn27746(m, e, ag)
	a = m.M
	if aI != 5 {
		goto aa
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn28045(m, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn28045(m, aK)
	a = m.M
	Fn28045(m, e)
	a = m.M
	Fn27619(m, N, 18, 0)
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
	Fn27619(m, N, 18, ad)
	a = m.M
	d = ad
	goto b
S:
	ae = 4
	goto m
V:
	ah = 0
	Fn27619(m, N, 14, ah)
	a = m.M
	d = ah
	goto b
W:
	Fn28045(m, e)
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
	Fn28045(m, aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn28045(m, aS)
	a = m.M
	Fn28045(m, D)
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
	aX = Fn28009(m, aV, aW, aD)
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
	Fn28045(m, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn28045(m, a2)
	a = m.M
	Fn28045(m, c)
	a = m.M
	goto Q
aE:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn28045(m, a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn28045(m, a5)
	a = m.M
	Fn28045(m, c)
	a = m.M
	goto aF
aG:
	Fn27603(m, w)
	a = m.M
	Fn28045(m, w)
	a = m.M
	goto aH
}
