//go:build !arm64 && !amd64

package p156

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p155"
	"math"
	"unsafe"
)

func Fn241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, k, l, n, o, p, q, r, s, d, t, u, v, w int32
	var x, y, z, A, e, B, C, D, E, F, G, H, I, f, J, K int32
	var L, g, N, O, P, Q, R, S, T, U, V, h, W, X, Y, i int32
	var Z, aa int32
	_, _, _, _, _, _, _, _, _, _, _ = l, r, u, z, C, H, K, Q, T, W, Z
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
c:
	r = Fn11292(m, l1, 8450371, 5, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
e:
	z = Fn11292(m, l1, 8462463, 7, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
g:
	H = Fn11292(m, l1, 8884055, 3, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
i:
	Q = Fn11292(m, l1, 8715184, 8, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = Fn11292(m, l1, 8552038, 11, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if V != 0 {
		goto j
	}
	h = 2
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	W = Fn11292(m, l1, 8792796, 18, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if Y != 0 {
		goto l
	}
	i = 2
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	Z = Fn11292(m, l1, 8792840, 16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.G0 = b + 16
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = Fn9569(m, b, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = Fn322(m, c)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(o-8))) = p
		goto c
	}
a:
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = Fn9569(m, b, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = Fn322(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w-8))) = x
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = Fn9569(m, b, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = Fn322(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E-8))) = F
	goto g
h:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = Fn9569(m, b, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	N = Fn325(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(g-8))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(g-16))) = N
	goto i
j:
	h = 3
	goto k
l:
	i = 3
	goto m
}
func Fn401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, c, g, u, v, w, x, h, y, z, l, A, n, B, C int32
	var D, E, k, F, o, b, e, G, H, I, i, J, K, f, L, p int32
	var q, r, s, N, O, P, d int32
	_, _ = B, D
	j = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	g = Fn12606(m, 181, j, c+8, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g == 0 {
		d = j
		goto b
	}
	Fn12720(m, g, l0, l1, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn12597(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		goto e
	}
	D = Fn12596(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	d = P
b:
	m.G0 = c + 16
	return d
a:
	return 0
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		goto g
	}
h:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	B = Fn12596(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = n
	goto b
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if l != 0 {
		goto c
	}
	Fn9438(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto h
f:
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(k+F)+16)) = uint8(o)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b == o {
		d = j
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(G) <= uint32(e) {
		goto i
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 1 {
		goto d
	}
	i = Fn9490(m, b, 1, e, 24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K & -513
	d = i
	goto b
i:
	d = b
	goto b
d:
	f = Fn9485(m, e&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) < uint32(p) {
		goto j
	}
	q = p
k:
	r = q + 1
	if r != 0 {
		goto l
	}
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if N&64 != 0 {
		d = f
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O - 1
	d = f
	goto b
j:
	q = e
	goto k
l:
	s = 16
	base.MemoryCopy(m, f+s, b+s, r)
	goto m
}
func Fn422(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, f, j, k, l, n, b, o, p, q, r, c, s, t int32
	var u, v, d, w, x, y, z, e, A, B, C, D int32
	_ = k
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if f == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	switch n - 769 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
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
c:
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	k = Fn9980(m, j, 8891476, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
d:
	e = Fn9459(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(e)+19)) = D
	return
e:
	d = Fn9459(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(d)+19)) = z
	return
f:
	c = Fn9459(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = v
	return
g:
	b = Fn9459(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = r
	return
}
func Fn568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = 8702339
	q = 8449277
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	K = Fn27955(m, p)
	a = m.M
	r = Fn11250(m, J, p, K)
	a = m.M
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	N = Fn27955(m, q)
	a = m.M
	O = Fn11250(m, L, q, N)
	a = m.M
	i = O
k:
	if i == 0 {
		j = h
		goto d
	}
	P = Fn11659(m, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		j = h
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	S = Fn9569(m, b+16, R)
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
	Fn9268(m, t, 8702339, 8793440, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn11796(m, b+16)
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
	w = 8702339
	x = 8675540
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aa = Fn27955(m, w)
	a = m.M
	y = Fn11250(m, Z, w, aa)
	a = m.M
	if y == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	ac = Fn27955(m, x)
	a = m.M
	ad = Fn11250(m, ab, x, ac)
	a = m.M
	k = ad
q:
	if k == 0 {
		goto e
	}
	ae = Fn11659(m, k)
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
	B = Fn11253(m)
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
	ao = Fn17029(m, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = Fn9569(m, b+16, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(at-8))) = ao
	au = Fn11300(m, B, b+16)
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
	Fn9268(m, G, 8702339, 8675604, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn11796(m, b)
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
func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, v, b, f, w, h, d, i, x, j, y, z, k, A, l, B int32
	var e, C, D, E, p, F, G, n, H, I, q, J, K, L, r, s int32
	var N, O, o, t, u, P, Q, c int32
	g = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	f = 1
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	h = Fn15808(m, l0+24, w)
	a = m.M
	if h == 0 {
		c = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d == 0 {
		c = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if i == 0 {
		c = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if x == 0 {
		c = f
		goto b
	}
	j = 0
	y = Fn585(m, h, i+4, j, j, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		c = j
		goto b
	}
	k = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if A == k {
		c = k
		goto b
	}
	l = Fn413(m, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = Fn414(m, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = Fn586(m, l0, l+16, G, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 129 <= uint32(q) {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if r == 0 {
		goto g
	}
	o = q
	t = r
h:
	if o != 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	P = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	Fn11796(m, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = k
b:
	m.G0 = b + 32
	return c
a:
	return 0
c:
	Fn11796(m, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	goto b
d:
	Fn11796(m, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	Fn11873(m, 8392403, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = p
	goto b
e:
	Fn11796(m, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = base.B2i32(l1 != 0)
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 128
	Fn11873(m, 8541629, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn13588(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = 0
	goto b
g:
	s = Fn9468(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = s
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = O
	t = s
	goto h
i:
	base.MemoryCopy(m, t, e+16, o)
	goto j
}
func Fn597(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, l, n, o, p, f, q, g, h, r, i, s, e, t, u int32
	var c, j, v, k int32
	a = l0
a:
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch d {
	case 0:
		goto d
	default:
	case 85, 86, 87, 88, 89, 90, 94, 95, 96:
		goto e
	case 91, 92, 93, 97:
		goto f
	case 112:
		goto g
	case 117:
		k = a
		goto c
	case 119:
		goto h
	case 154, 156, 158, 160, 162:
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[13]))))
	c = a + u
	if l1 == 0 {
		a = c
		goto a
	}
	if 55 < uint32((d-29)&255) {
		a = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c-1))))
	if uint32(j) < 192 {
		a = c
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j&63)+uint32(_consts[14]))))
	a = c + v
	goto a
c:
	return k
d:
	k = 0
	goto c
b:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[13]))))
	a = t + (a + e)
	goto a
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	e = s
	goto b
f:
	h = 2
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if uint32((r-15)&255) < uint32(h) {
		goto j
	}
	i = 0
k:
	e = i
	goto b
e:
	f = 2
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if uint32((q-15)&255) < uint32(f) {
		goto l
	}
	g = 0
m:
	e = g
	goto b
h:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+6)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+5)))
	a = o + (a + p<<8)
	goto a
g:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	a = l + (a + n<<8)
	goto a
l:
	g = f
	goto m
j:
	i = h
	goto k
}
func Fn665(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, D, b, e, E, f, F, G, j, k, H, l, g, I, J, n int32
	var o, K, p, h, L, N, q, O, P, i, Q, R, r, S, T, s int32
	var t, c, U, V, W, X, Y, Z, u, v, w, x, y, z, A, B int32
	var C, aa int32
	d = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-5) <= 4294967292 {
		goto e
	}
	f = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto f
	}
	j = 1
	k = Fn9542(m, f, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		u = f
		v = j
		goto c
	}
	l = k
g:
	g = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 6 {
		goto h
	}
	n = 2
	o = Fn9542(m, g, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if o == 0 {
		u = g
		v = n
		goto c
	}
	p = o
i:
	if e == 2 {
		goto b
	}
	h = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 4 {
		goto j
	}
	q = 3
	O = Fn9548(m, h, b+12, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		s = h
		t = q
		goto k
	}
l:
	if e != 4 {
		goto b
	}
	i = l0 + 96
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Q == 4 {
		goto m
	}
	r = 4
	S = Fn9548(m, i, b+8, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	s = i
	t = r
k:
	w = s
	x = t
	y = 0
n:
	z = w
	A = x
	B = y
	C = 9
o:
	Fn9525(m, C, A, 0, B, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
e:
	Fn9524(m, 2, 4)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		z = d
		A = d
		B = 0
		C = 1
		goto o
	}
a:
	return
c:
	w = u
	x = v
	y = 4
	goto n
f:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	l = G
	goto g
h:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	p = J
	goto i
b:
	c = Fn640(m, l, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn666(m, c, p, l1, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z - 1
	goto d
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	goto l
m:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, d, l, n, o, e, c, f, g, p, q, r, s, t, u int32
	var v, w, h, x, y, z, A, B, C, i, D, E, F, G, j, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = p, r, t, v, x, z, B, D, F, H, J, L, O, Q, S, V
	_, _, _ = X, Z, ab
	Fn11404(m, 9891440, l1, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn27977(m, 18)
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
	Fn27978(m, b)
	a = m.M
	f = 0
s:
	*(*int32)(unsafe.Add(a, _consts[16])) = f
	g = 1
	p = Fn9949(m, 9060371, 18, g, g, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9949(m, 9060356, 14, 2, 1, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9949(m, 9106357, 19, 256, 1, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn9949(m, 9080526, 22, 512, 1, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 1
	x = Fn9949(m, 9007055, 19, h, h, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9949(m, 9106377, 24, 2, 1, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9949(m, 9106331, 25, 4, 1, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 1
	D = Fn9949(m, 9020783, 16, i, i, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9949(m, 9055168, 13, 0, 1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 1
	H = Fn9949(m, 9055763, 19, j, j, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9949(m, 9054725, 26, 2, 1, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9949(m, 9054698, 26, 3, 1, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9949(m, 9056660, 19, 4, 1, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9949(m, 9054778, 26, 5, 1, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9949(m, 9054752, 25, 6, 1, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[16]))
	V = Fn9952(m, 9071857, 12, U, 1, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn9949(m, 9056787, 18, 10, 1, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn9949(m, 9056764, 18, 44, 1, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn9948(m, 9020336, 16, 0, 1, l1)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		return 0
	}
a:
	return 0
m:
	o = Fn634(m, b, 9165741)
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
	l = *(*int32)(unsafe.Add(a, _consts[15]))
	n = Fn634(m, b, l)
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
func Fn855(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn9555(m, d, b+24, b+20, j)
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
	Fn9525(m, n, l, 0, o, k)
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
	N = Fn905(m, b+r, s, s+L, 0, b+28, 1)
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
	Fn9524(m, h, h)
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
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn10061(m, G+16, 8783615)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
d:
	Fn890(m, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 1, 8958312, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
j:
	J = Fn887(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	u = e
	v = J
	goto m
k:
	Fn9533(m, 1, 8922241, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn946(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, bU, b, bV, bW, bX, f, R, d, h, aq, bY, e, ar, G, as int32
	var S, at, au, av, aw, ax, ay, T, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, U, p, H, aI, aJ, aK, aL, V, W, bZ, aM, aN, aO, v, j int32
	var k, X, aP, b0, Y, Z, aa, ab, l, w, aQ, n, i, o, aR, aS int32
	var aT, aU, q, x, aV, c, aW, b1, aX, aY, b2, aZ, a0, a1, y, r int32
	var ac, a2, I, a3, a4, a5, a6, z, s, a7, a8, a9, ba, bb, bc, bd int32
	var ad, be, b3, b4, bf, bg, b5, bh, b6, bi, A, J, B, bj, bk, b7 int32
	var bl, bm, bn, bo, bp, bq, C, K, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, ae, L, bA, af, bB, ag, ah, bC, bD, b8, bE, bF, bG, ai, aj int32
	var N, ak, al, am, O, D, t, an, bH, bI, bJ, bK, E, u, bL, ao int32
	var P, F, Q, bM, bN, bO, g, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, bP, cm, cn, co, bQ, cp, cq, bR, cr, cs, ct, bS int32
	var cu, bT, cv int32
	_ = b1
	ap = 0
	bU = m.G0
	b = bU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(ap)
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 71
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 76
	bW = Fn9560(m, bV, 8715016, b+32)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	if bW == -1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = b - -64
	d = b + 60
	h = b + 56
	aq = 0
	bY = m.G0
	e = bY - 16
	m.G0 = e
	if uint32(f-324542847) <= 3970772446 {
		goto q
	}
	G = base.I32_div_u_s(f-347687, int32(6940))
	as = G*45971 + 31524
	S = 16
	at = int32(uint32(as)>>(uint(S)%32)) + G*2744
	au = 25920
	av = base.I32_div_u_s(at, au)
	aw = (av*39616+at)<<(uint(S)%32) | as&65535
	ax = base.I32_div_u_s(aw, au)
	ay = ax*-25920 + aw
	T = ax | av<<(uint(S)%32)
	az = f - 354627
	if T < az {
		goto r
	}
	p = T
	H = ay
	aI = G
s:
	aJ = f - 348071
	if p <= aJ {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	b0 = base.I32_rem_u_s(p, int32(7))
	Y = p
	Z = H
	aa = b0
	ab = aq
i:
	l = Y
	w = Z
	aQ = 1
	n = aa
	i = ab
u:
	o = f - 347997
	if w <= 19439 {
		goto v
	}
	aS = 1
	aT = l + aS
	aU = n + aS
	if aU == 7 {
		aV = aT
		goto w
	}
	q = aT
	x = aU
e:
	if 5 < uint32(x) {
		c = q
		goto j
	}
	if int32(1)<<(uint(x)%32)&41 == 0 {
		c = q
		goto j
	}
	aV = q
w:
	c = aV + 1
j:
	aW = aI * 19
	if c <= o {
		goto x
	}
	a8 = aW + i
	*(*int32)(unsafe.Add(a, uint32(R))) = a8
	if uint32(c) <= uint32(f-347820) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	ad = o - c
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 207
	be = 1
	b3 = base.I32_rem_s(a8-be, int32(19))
	if be<<(uint(b3)%32)&337060 != 0 {
		goto z
	}
	if -207 < ad {
		goto c
	}
	bg = -2
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + bg
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bh + 30
	if -30 < bh {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 - 1
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bi + 29
	if -29 < bi {
		goto c
	}
	A = 0
	J = l - 365
	B = base.I32_div_s(J+310, int32(6940))
	if 324194849 < J {
		C = A
		K = A
		goto k
	}
	bj = B*45971 + 31524
	bk = int32(uint32(bj) >> 16)
	b7 = base.I32_div_u_s(bk^2147483640, int32(2744))
	if uint32(b7) < uint32(B) {
		C = A
		K = A
		goto k
	}
	bl = bk + B*2744
	bm = 25920
	bn = base.I32_div_u_s(bl, bm)
	bo = 16
	bp = bj&65535 | (bn*39616+bl)<<(uint(bo)%32)
	bq = base.I32_div_u_s(bp, bm)
	C = bq | bn<<(uint(bo)%32)
	K = bq*-25920 + bp
k:
	br = J - 6630
	if C < br {
		goto B
	}
	L = C
	bA = B
	af = K
C:
	bB = J - 74
	if bB < L {
		ak = A
		al = L
		am = af
		goto l
	}
	ag = 0
	ah = 9901728
	bC = L
	bD = af
D:
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	bE = b8*765433 + bD
	bF = 25920
	bG = base.I32_div_s(bE, bF)
	ai = bE - bG*bF
	aj = ag + 1
	N = bC + bG
	if 16 < uint32(ag) {
		ak = aj
		al = N
		am = ai
		goto l
	}
	if N <= bB {
		ag = aj
		ah = ah + 4
		bC = N
		bD = ai
		goto D
	}
	ak = aj
	al = N
	am = ai
l:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = bA
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	*(*int32)(unsafe.Add(a, uint32(e+12))) = al
	*(*int32)(unsafe.Add(a, uint32(e+8))) = am
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = base.I32_rem_s(D, int32(7))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if an <= 19439 {
		goto E
	}
	bI = 1
	bJ = D + bI
	bK = t + bI
	if bK == 7 {
		bL = bJ
		goto F
	}
	E = bK
	u = bJ
f:
	if 5 < uint32(E) {
		ao = u
		goto m
	}
	if int32(1)<<(uint(E)%32)&41 == 0 {
		ao = u
		goto m
	}
	bL = u
F:
	ao = bL + 1
m:
	P = c
	F = ao
g:
	Q = o - F
	bM = Q - 29
	bN = P - F
	if base.B2i32(bN != 385)&base.B2i32(bN != 355) == 0 {
		goto G
	}
	if Q <= 58 {
		goto H
	}
	bO = -58
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	g = bO + Q
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
c:
	m.G0 = e + 16
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	if b9 == 0 {
		goto J
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(cf-10000) <= 4294957296 {
		goto K
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cj = Fn947(m, ch, ci, b+52)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cn = Fn947(m, bP, cm, b+48)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	bQ = 2
	cp = base.I32_rem_s(bP-1, int32(19))
	cq = *(*int32)(unsafe.Add(a, uint32(cp<<(uint(bQ)%32))+uint32(_consts[18])))
	if cq == 13 {
		goto L
	}
	bR = 9902000
M:
	cr = *(*int32)(unsafe.Add(a, uint32(cl<<(uint(bQ)%32)+bR)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	cs = Fn11845(m, 0, 8564118, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = cs
	bS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS != 0 {
		goto N
	}
n:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bT == 0 {
		goto d
	}
	Fn9438(m, bT)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
d:
	m.G0 = b + 80
	return
b:
	return
q:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = ar
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	g = aq
	goto a
r:
	aA = T
	aB = ay
	aC = G
O:
	aD = aB + 179876755
	aE = 25920
	aF = base.I32_div_s(aD, aE)
	aG = aD - aF*aE
	aH = aC + 1
	U = aA + aF
	if U < az {
		aA = U
		aB = aG
		aC = aH
		goto O
	}
	p = U
	H = aG
	aI = aH
	goto s
t:
	aK = p
	aL = H
	V = 0
	W = 9901728
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	aM = bZ*765433 + aL
	aN = 25920
	aO = base.I32_div_s(aM, aN)
	v = aM - aO*aN
	j = V + 1
	k = aK + aO
	if 16 < uint32(V) {
		goto Q
	}
	if k <= aJ {
		aK = k
		aL = v
		V = j
		W = W + 4
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	X = base.I32_rem_s(k, int32(7))
	if 18 < uint32(j) {
		Y = k
		Z = v
		aa = X
		ab = j
		goto i
	}
	aP = 0
	if int32(1)<<(uint(j)%32)&337060 == aP {
		Y = k
		Z = v
		aa = X
		ab = j
		goto i
	}
	l = k
	w = v
	aQ = aP
	n = X
	i = j
	goto u
v:
	if base.B2i32(n == 2)&aQ&base.B2i32(9924 <= w) != 0 {
		goto R
	}
	if w < 16789 {
		goto S
	}
	if int32(base.Ui32(int32(149833))>>(uint(i)%32))&base.B2i32(uint32(i) < 18)&base.B2i32(n == 1) == 0 {
		q = l
		x = n
		goto e
	}
R:
	aR = 1
	q = l + aR
	x = n + aR
	goto e
S:
	q = l
	x = n
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + i + 1
	if o < c+59 {
		goto T
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[18])))
	aZ = b2*765433 + w
	a0 = 25920
	a1 = base.I32_div_s(aZ, a0)
	y = a1 + l
	r = base.I32_rem_s(y, int32(7))
	ac = aZ - a1*a0
	if ac <= 19439 {
		goto U
	}
	a4 = 1
	a5 = y + a4
	a6 = r + a4
	if a6 == 7 {
		a7 = a5
		goto V
	}
	z = a6
	s = a5
h:
	if 5 < uint32(z) {
		P = s
		F = c
		goto g
	}
	if int32(1)<<(uint(z)%32)&41 == 0 {
		P = s
		F = c
		goto g
	}
	a7 = s
V:
	P = a7 + 1
	F = c
	goto g
T:
	b1 = base.B2i32(o < c+30)
	if o < c+30 {
		goto W
	}
	aX = 2
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if o < c+30 {
		goto Y
	}
	aY = -348026
Z:
	g = f + aY - c
	goto a
W:
	aX = 1
	goto X
Y:
	aY = -347996
	goto Z
U:
	if uint32(i) < 18 {
		goto aa
	}
	a2 = -18
ab:
	I = a2 + i
	if ac < 9924 {
		goto o
	}
	if r != 2 {
		goto o
	}
	if (int32(base.Ui32(int32(187227))>>(uint(I)%32))|base.B2i32(18 < uint32(I)))&1 != 0 {
		goto ac
	}
o:
	if ac < 16789 {
		z = r
		s = y
		goto h
	}
	if int32(base.Ui32(int32(149833))>>(uint(I)%32))&base.B2i32(uint32(I) < 18)&base.B2i32(r == 1) == 0 {
		z = r
		s = y
		goto h
	}
ac:
	a3 = 1
	z = r + a3
	s = y + a3
	goto h
aa:
	a2 = 1
	goto ab
y:
	a9 = f - 347967
	if uint32(c) < uint32(a9) {
		goto ad
	}
	ba = f - 347937
	if uint32(c) < uint32(ba) {
		goto ae
	}
	bb = f - 347908
	if uint32(c) < uint32(bb) {
		goto af
	}
	bc = f - 347878
	if uint32(c) < uint32(bc) {
		goto ag
	}
	bd = f - 347849
	if uint32(c) < uint32(bd) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	g = f - c - 347819
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(d))) = 13
	g = a9 - c
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(d))) = 12
	g = ba - c
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(d))) = 11
	g = bb - c
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	g = bc - c
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = 9
	g = bd - c
	goto a
z:
	if -207 < ad {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 - 1
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 30
	if bf <= -30 {
		bg = -1
		goto A
	}
	goto c
B:
	bs = C
	bt = B
	bu = K
ai:
	bv = bu + 179876755
	bw = 25920
	bx = base.I32_div_s(bv, bw)
	by = bv - bx*bw
	bz = bt + 1
	ae = bx + bs
	if ae < br {
		bs = ae
		bt = bz
		bu = by
		goto ai
	}
	L = ae
	bA = bz
	af = by
	goto C
E:
	if an < 9924 {
		goto p
	}
	if t != 2 {
		goto p
	}
	if (int32(base.Ui32(int32(187227))>>(uint(O)%32))|base.B2i32(18 < uint32(O)))&1 != 0 {
		goto aj
	}
p:
	if an < 16789 {
		E = t
		u = D
		goto f
	}
	if int32(base.Ui32(int32(149833))>>(uint(O)%32))&base.B2i32(uint32(O) < 18)&base.B2i32(t == 1) == 0 {
		E = t
		u = D
		goto f
	}
aj:
	bH = 1
	E = t + bH
	u = D + bH
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	g = bM
	goto a
G:
	if 59 < Q {
		bO = -59
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	g = bM
	goto a
J:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cc
	cd = Fn11845(m, 0, 8733303, b+16)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = cd
	goto d
K:
	Fn11873(m, 9247050, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	goto d
L:
	bR = 9901936
	goto M
N:
	Fn9438(m, bS)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	goto n
	goto n
}
func Fn1252(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, e, b, K, l, L, s, c, N, O, P, Q, f, t, R, S int32
	var u, T, v, U, V, n, w, W, g, h, d, x, y, i, j, z int32
	var A, X, Y, B, o, C, Z, p, D, E, q, r, F, G, k, aa int32
	var H, ab, ac, ad, I, ae, af, ag int32
	_ = af
	J = m.G0
	e = J - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if K&8 != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = s - 16
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 0 {
		goto h
	}
	if b != 0 {
		goto i
	}
	f = 0
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t == 0 {
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if S&65535 == 2 {
		goto l
	}
	u = 25533608
m:
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	v = T
n:
	U = Fn1492(m, f, b, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
	n = 0
	if c == n {
		g = n
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == 0 {
		g = n
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	g = W
c:
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if h == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+28))
	x = 0
	y = base.B2i32(d == x)
	if b == x {
		q = d
		r = y
		goto d
	}
	if d == 0 {
		q = d
		r = y
		goto d
	}
	i = d
o:
	j = f
	z = b
p:
	A = 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j+A))))
	if X == A {
		goto q
	}
r:
	D = z - 1
	if D != 0 {
		j = j + 16
		z = D
		goto p
	}
	q = i
	r = 0
d:
	F = r
	G = q
s:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	H = aa + 1
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
e:
	ab = Fn1486(m, k, h, f, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F != 0 {
		goto t
	}
	I = G + 24
u:
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	af = Fn1488(m, ad, ab, h, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
g:
	l = 0
	Fn9525(m, 10, b, l, l, l)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	return
h:
	O = *(*int32)(unsafe.Add(a, uint32(s)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	Fn11869(m, 0, 9034556, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
i:
	f = l0 + 48
	goto j
k:
	R = *(*int32)(unsafe.Add(a, _consts[19]))
	v = R
	goto n
l:
	u = 25533656
	goto m
v:
	F = 1
	G = 0
	goto s
w:
	E = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if E != 0 {
		i = E
		goto o
	}
	goto v
q:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	B = Y - 16
	o = 0
	if B == o {
		p = o
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		p = o
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	p = Z
f:
	if p == i {
		goto w
	}
	goto r
t:
	I = h + 12
	goto u
}
func Fn1402(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, b, s, t, u, f, g, l, v, w, x, e, h, i, j int32
	var y, z, A, B, c, n, C, D, d, E, F, G, o, H, I, J int32
	var K, L, k, N, O, P, p, Q, R int32
	q = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(q)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 31
	t = Fn9560(m, s, 8989366, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = f - 16
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if j == i {
		c = i
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if y != 2 {
		c = i
		goto c
	}
	switch h - 9 {
	case 0, 4:
		goto g
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = B
c:
	if c != 0 {
		goto h
	}
	n = 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(e)+32))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	d = Fn1536(m, n, e, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	switch h - 9 {
	case 0, 4:
		goto k
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P != 2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if p == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if Q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = p
d:
	Fn1506(m, d, l1, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11869(m, 0, 9034556, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	z = Fn1566(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
	goto c
h:
	n = c + 8
	goto i
j:
	if h&-5 != 9 {
		goto e
	}
	if c == 0 {
		goto e
	}
	Fn1569(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	if c != 0 {
		goto l
	}
	Fn1506(m, d, l1, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = L - 16
m:
	Fn1508(m, g, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = c
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G == 9 {
		goto n
	}
	o = 25533948
o:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	I = Fn1540(m, l1, H, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = I
	goto m
n:
	o = 25533952
	goto o
}
func Fn1513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, p, q, r, s, e, t, u, f, v, w, b, x, h, i int32
	var y, d, j, z, A, B, C, D, E, F, G, H, I, J, K, k int32
	var l, L, N, n, O, P, g int32
	var Q, R, S int64
	_ = J
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+228))
	if q != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	t = Fn11536(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = Fn11278(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		g = f
		goto b
	}
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(w)
	b = Fn9461(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(h)
	Q = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if i == h {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = y
	j = i * 24
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+20)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0-16, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 8 {
		goto d
	}
	Fn11796(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
d:
	J = Fn11285(m, f, A, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	k = 24
	l = j - k
	if l != 0 {
		d = d + k
		j = l
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if L&64 != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	n = N - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto e
	}
i:
	Fn9438(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	P = 0
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(P)
	g = f
b:
	m.G0 = c + 16
	return g
f:
	r = Fn11539(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		g = r
		goto b
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto i
}
func Fn1819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, u, c, v, f, w, x, y, z, k, A, B, e, C, D int32
	var E, h, l, n, o, d, g, p, F, G, H, I, J, K, i, q int32
	var j, L, N, r, s int32
	t = m.G0
	b = t - 256
	m.G0 = b
	Fn1817(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(1), int32(256))
	c = -65
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b+v))) = uint8(f)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	*(*uint8)(unsafe.Add(a, uint32(b+w))) = uint8(f)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	*(*uint8)(unsafe.Add(a, uint32(b+x))) = uint8(f)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(f)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint32(b+z))) = uint8(f)
	k = c + 5
	if k != 0 {
		c = k
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e = Fn9499(m, B, 3, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	h = e + 16
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n != 0 {
		goto d
	}
	j = h
e:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j - h
	Fn11796(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = e
	s = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 256
	return 0
a:
	return 0
c:
	Fn11796(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	r = E
	s = 6
	goto f
d:
	o = l + 16
	d = h
	g = o
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	if F != 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(p)
	i = d + 1
i:
	q = g + 1
	if uint32(q) < uint32(o+n) {
		d = i
		g = q
		goto g
	}
	j = i
	goto e
h:
	G = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>4))+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(K)
	i = d + 3
	goto i
}
func Fn1825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn9485(m, z&-8+24)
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
	Fn11796(m, l0)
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
func Fn2464(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, K, d, q, L, r, N, l, n, O, P, s, t, Q, u, v int32
	var w, x, R, o, y, S, z, g, h, A, i, B, T, U, C, V int32
	var W, X, Y, b, Z, aa, ab, ac, ad, ae, af, ag, D, e, ah, ai int32
	var E, j, F, k, G, aj, ak, H, al, am, an, ao, c, ap, aq, ar int32
	var as, at, au, av, aw, I, f, ax, ay, J int32
	p = 0
	K = m.G0
	d = K - 32
	m.G0 = d
	q = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != q {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto i
	}
	s = 1
	t = Fn9542(m, n, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if t != 0 {
		o = t
		goto d
	}
	u = n
	v = 9
	w = s
	x = 4
j:
	Fn9525(m, v, w, 0, x, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
k:
	m.G0 = d + 32
	return
d:
	y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn2380(m, l-8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	z = o + 16
	g = l - 56
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto l
	}
	Fn2451(m, g, 27, 8479352, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = 1
m:
	j = *(*int32)(unsafe.Add(a, uint32(l-52)))
	if j != 0 {
		goto n
	}
	Fn2451(m, g, 27, 8479301, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	J = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	goto k
h:
	r = 1
	Fn9524(m, r, r)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		u = p
		v = q
		w = p
		x = 0
		goto j
	}
a:
	return
i:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	o = P
	goto d
l:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	i = base.I32_extend8_s(y)
	B = d + 28
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if T <= A {
		goto p
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 0 < b {
		goto q
	}
r:
	E = base.B2i32(0 < b)
	goto m
p:
	U = *(*int32)(unsafe.Add(a, uint32(h)+24))
	C = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = int32(*(*int8)(unsafe.Add(a, uint32(C)+71)))
	if i <= V {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	goto f
u:
	if i != 0 {
		goto v
	}
w:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+66)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(h)+61)) = uint8(i)
	goto f
s:
	W = int32(*(*int8)(unsafe.Add(a, uint32(C)+70)))
	if W <= i {
		goto u
	}
	goto t
v:
	X = *(*int32)(unsafe.Add(a, uint32(h)+20))
	base.MemoryCopy(m, X, z, i)
	goto w
q:
	if uint32(b) <= 31 {
		goto x
	}
	if uint32(b+128) <= 8 {
		goto y
	}
	if uint32(b-65536) <= 34 {
		goto z
	}
	if uint32(b-65792) <= 32 {
		goto A
	}
	if uint32(b-66048) <= 13 {
		goto B
	}
	if uint32(b-66304) <= 21 {
		goto C
	}
	if uint32(b-66560) <= 8 {
		goto D
	}
	if b&-2 == 66816 {
		goto E
	}
	D = 9005711
F:
	e = D
b:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	Fn2451(m, g, b, 8576972, d+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto r
x:
	Z = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[30])))
	e = Z
	goto b
y:
	aa = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[31])))
	e = aa
	goto b
z:
	ab = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[32])))
	e = ab
	goto b
A:
	ac = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[33])))
	e = ac
	goto b
B:
	ad = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[34])))
	e = ad
	goto b
C:
	ae = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[35])))
	e = ae
	goto b
D:
	af = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[36])))
	e = af
	goto b
E:
	ag = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[37])))
	D = ag
	goto F
n:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	k = base.I32_extend8_s(y)
	G = d + 28
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if aj <= F {
		goto G
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 0 < c {
		goto H
	}
	if E != 0 {
		goto e
	}
	J = 3
	goto o
G:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+24))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = int32(*(*int8)(unsafe.Add(a, uint32(H)+71)))
	if k <= al {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	goto g
K:
	if k != 0 {
		goto L
	}
M:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+66)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(j)+61)) = uint8(k)
	goto g
I:
	am = int32(*(*int8)(unsafe.Add(a, uint32(H)+70)))
	if am <= k {
		goto K
	}
	goto J
L:
	an = *(*int32)(unsafe.Add(a, uint32(j)+20))
	base.MemoryCopy(m, an, z, k)
	goto M
H:
	if uint32(c) <= 31 {
		goto N
	}
	if uint32(c+128) <= 8 {
		goto O
	}
	if uint32(c-65536) <= 34 {
		goto P
	}
	if uint32(c-65792) <= 32 {
		goto Q
	}
	if uint32(c-66048) <= 13 {
		goto R
	}
	if uint32(c-66304) <= 21 {
		goto S
	}
	if uint32(c-66560) <= 8 {
		goto T
	}
	if c&-2 == 66816 {
		goto U
	}
	I = 9005711
V:
	f = I
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn2451(m, g, c, 8576972, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
N:
	ap = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[30])))
	f = ap
	goto c
O:
	aq = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[31])))
	f = aq
	goto c
P:
	ar = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[32])))
	f = ar
	goto c
Q:
	as = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[33])))
	f = as
	goto c
R:
	at = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[34])))
	f = at
	goto c
S:
	au = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[35])))
	f = au
	goto c
T:
	av = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[36])))
	f = av
	goto c
U:
	aw = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[37])))
	I = aw
	goto V
}
func Fn2564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, b, p, c, q, e, r, s, t, u, v, w, i, f, x int32
	var g, y, j, k, z, A, B, C, l, d, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R int32
	var S, T, n, U int64
	_, _, _, _, _, _, _, _ = r, t, v, A, D, J, O, Q
	h = 0
	o = m.G0
	b = o - 96
	m.G0 = b
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = Fn11253(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	t = Fn11292(m, c, 8891910, 5, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26653(m, b+16, e+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	f = base.I32_extend16_s(i)
	if i&17 != 0 {
		g = h
		goto c
	}
	if f&2 != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = x
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f < 0 {
		goto f
	}
	j = f >> 5
g:
	k = Fn2365(m, g, j, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	A = Fn11292(m, c, 8893217, 2, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = m.G0
	l = 16
	d = C - l
	m.G0 = d
	D = Fn27704(m, d)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(d)))
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + l
	n = 1000
	U = base.I64_div_s(T, n)
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	m.T0[F].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, e, base.F64_convert_i64_s(S*n+U), 0, b+8, b+4, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < H {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = Fn11292(m, c, 8480742, 9, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L + N
	O = Fn11292(m, c, 8480806, 13, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Q = Fn26647(m, b+16)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = b + 96
		return c
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	r = Fn11292(m, c, 8891910, 5, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	g = b + 22
	goto c
f:
	j = y
	goto g
}
func Fn2573(m *base.Module, l0 int32, l1 int32) {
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
	Fn2371(m, f)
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
	p = Fn9542(m, g, o)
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
	Fn9525(m, s, r, 0, t, q)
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 24307284
	L = Fn2390(m, c+12, h+16, K, c+76)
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
	R = Fn24712(m, c+12, e, b+232)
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
	Fn26767(m, R)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn26767(m, e)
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
	ae = Fn26647(m, c+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
d:
	n = 1
	Fn9524(m, n, n)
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
	Fn2376(m, O, 9173265)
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
	U = Fn26792(m, e, 8533643, d, b+232)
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
	Fn26767(m, d)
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
	k = 24325656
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
func Fn2582(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, b, n, o, p, q, j, r, s, t, f, k, u, g, l int32
	var v, w, h, x, y, z, A, B, C, D, d, E, F, G, H, I int32
	var J, e, K, L, N, O, P int32
	var Q float64
	i = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn2371(m, i)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -9
	if p == 8 {
		goto d
	}
	j = 0
e:
	r = Fn9561(m, o, j, 8389312, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	k = f - 16
	Fn2371(m, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto f
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+56))
	w = int32(*(*int8)(unsafe.Add(a, uint32(b)+55)))
	h = f - 12
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+24))
	m.T0[y].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, g, Q, w, c+-24, c+-28, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[39])) = A
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < B {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if E != 0 {
		goto h
	}
	Fn11797(m, d+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if K != 0 {
		goto j
	}
	Fn11797(m, e+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 4
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b - -64
	return
a:
	return
d:
	j = l0 + 16
	goto e
f:
	l = 0
	Fn11869(m, l, 8817516, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	Fn2379(m, k, 8480598)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9634(m, d, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9634(m, e, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, D, c, E, k, s, F, i, t, G, u, v, H, I, d, e int32
	var l, n, w, x, y, J, z, A, g, f, h, j, K, L, N, B int32
	var O, C, P, Q, R, S, T, U, V, W, X, o, p, q, r, Y int32
	_ = Q
	b = 0
	D = m.G0
	c = D - 48
	m.G0 = c
	Fn2371(m, b)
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
	j = Fn2559(m, g, h, 0, 1)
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
	L = Fn2382(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	B = L
l:
	Fn25538(m, c+8, B)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	C = Fn22807(m, j, c+8, c+44)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn25523(m, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if C == 0 {
		goto m
	}
	Fn2592(m, l1, C)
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
	Fn9525(m, p, q, 0, o, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
f:
	s = 0
	Fn9524(m, s, 2)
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
	v = Fn9542(m, i, u)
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
	y = Fn9542(m, n, x)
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
	Fn2376(m, V, 8490854)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn2658(m *base.Module, l0 int32, l1 int32) {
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
	Fn2371(m, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if s == 8 {
		goto e
	}
	j = 0
f:
	u = Fn9561(m, r, j, 8673597, b)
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
	Fn2371(m, k)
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
	*(*int32)(unsafe.Add(a, _consts[39])) = L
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
	Fn11869(m, l, 8597536, l)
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
	Q = Fn11645(m, g)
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
	h = Fn12103(m, c, 23915624, 23892336, 0)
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
	C = Fn11633(m, f, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn24993(m, c, e, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn24993(m, c, e, A)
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
	Fn2379(m, k, 8782759)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2771(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, e, f, s, c, t, u, v, w, g, d, x int32
	var y, z, A, B, C, h, i, D, E, j, F, k, G, l, H, I int32
	var n, J, K, L, N, O, P, Q int32
	var R, S, T int64
	o = m.G0
	b = o - 16
	m.G0 = b
	Fn2371(m, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto e
	}
	e = 0
	f = b + 8
	if f == e {
		d = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s <= 0 {
		goto f
	}
	g = e
g:
	d = g
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[39])) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < y {
		goto h
	}
	A = Fn26360(m, d, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < C {
		goto i
	}
	i = A
j:
	D = Fn11256(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	j = Fn26363(m, d, b+12, b+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	k = j
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = Fn2365(m, k, G, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	Fn9591(m, l1, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = Fn26363(m, d, b+12, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if n != 0 {
		k = n
		goto k
	}
d:
	Fn26359(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[39])) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N <= 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	Fn2372(m, 0, 8514880)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
e:
	Fn9523(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	c = Fn25405(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	u = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	R = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	S = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	v = Fn25316(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	g = c
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	d = 0
	goto c
h:
	Fn2372(m, 0, 8514836)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = h
	goto j
}
func Fn2819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, w, b, x, g, y, h, z, e, A, B, i, j, C, k, l int32
	var n, o, D, f, p, E, q, c, F, G, H, I, J, K, L, N int32
	var O, P, Q, r, s, R, S, t, T, u, U, V, v, W, X int32
	d = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn2371(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	g = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != g {
		goto e
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto f
	}
	i = 1
	j = Fn9542(m, e, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j != 0 {
		f = j
		goto c
	}
	k = e
	l = i
	n = 9
	o = 4
g:
	Fn9525(m, n, l, 0, o, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 4096 <= uint32(p) {
		goto h
	}
	if p != 0 {
		goto i
	}
	q = 0
j:
	c = Fn26807(m, q, b+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[39])) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < H {
		goto k
	}
	Fn26365(m, c, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[39])) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < L {
		goto l
	}
	O = Fn26360(m, c, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < Q {
		goto m
	}
	s = O
n:
	R = Fn11256(m, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	t = Fn26364(m, c, b+12, b+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if t != 0 {
		goto o
	}
d:
	Fn26359(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	h = 1
	Fn9524(m, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = d
	l = d
	n = g
	o = 0
	goto g
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	f = B
	goto c
h:
	Fn9533(m, 1, 8750366, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	q = f + 16
	goto j
k:
	Fn2372(m, 0, 8442604)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	Fn2372(m, 0, 8442630)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = r
	goto n
o:
	u = t
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9593(m, l1, u, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = Fn26364(m, c, b+12, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if v != 0 {
		u = v
		goto p
	}
	goto d
	goto d
}
func Fn3046(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = 20858528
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
	i = Fn3109(m, F)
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
	J = Fn3112(m, l0, s, 20858576)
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
	Fn3067(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = Fn3066(m, l0)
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
	o = 20857824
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
	Fn3032(m, c)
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
	Fn3067(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = Fn3066(m, l0)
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
	Fn2964(m, Y, e)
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
	Fn3029(m, l)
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
func Fn3295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, i, e, n, f, g, h, j, o, k, p, q, r, s, w, t int32
	var u, c, d, v, b int32
	if uint32(l3) <= 128 {
		goto e
	}
	if uint32(l3-65377) <= 62 {
		goto f
	}
	l = 1
	if l3 == 165 {
		goto g
	}
	if l3 == 8722 {
		goto h
	}
	if l3 == 8254 {
		goto i
	}
	i = 255
	if 65510 < uint32(l3) {
		b = i
		goto a
	}
	if uint32(l3) <= 13261 {
		goto j
	}
	if uint32(l3) < 19968 {
		b = i
		goto a
	}
	if 40865 <= uint32(l3) {
		e = l3
		goto d
	}
	f = l3
	g = 25432176
	h = -39936
c:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h+(g+f<<1)))))
	if 8835 < uint32(j) {
		goto k
	}
	o = 2
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(k+o) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	p = j & 65535
	if uint32(p) < 5828 {
		goto m
	}
	q = 193
n:
	r = 188
	s = base.I32_div_u_s(p, r)
	w = q + s
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(w)
	t = j - s*r
	if uint32(t&65535) < 63 {
		goto o
	}
	u = 65
p:
	c = o
	d = u + t
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(d)
	b = c
a:
	return base.I32_extend8_s(b)
e:
	c = 1
	d = l3
	goto b
f:
	c = 1
	d = l3 - -64
	goto b
g:
	c = l
	d = 92
	goto b
d:
	n = 255
	if uint32(e) < 63785 {
		b = n
		goto a
	}
	if e == 65510 {
		b = n
		goto a
	}
	f = e
	g = 25473984
	h = -127570
	goto c
h:
	e = 65293
	goto d
i:
	c = l
	d = 126
	goto b
j:
	if uint32(l3-167) < 939 {
		goto q
	}
	if uint32(l3) <= 8207 {
		b = i
		goto a
	}
	f = l3
	g = 25422064
	h = -16416
	goto c
q:
	f = l3
	g = 25420176
	h = -334
	goto c
k:
	return -1
l:
	return -2
m:
	q = 129
	goto n
o:
	u = 64
	goto p
}
func Fn3443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, k, d, z, e, f, g, A, l, B, n, h, C, b, i int32
	var o, j, p, q, D, r, s, E, c, F, t, u, G, H, I, v int32
	var w, J, K int32
	var L, N int64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if x == 0 {
		goto e
	}
f:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch d - 91 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto a
	case 9:
		goto c
	default:
	}
	if d == 68 {
		goto c
	}
	if d != 45 {
		goto a
	}
	if l2-l1 <= 1 {
		goto h
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if z != 45 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2595
	return l1 + 2
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	L = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = L
	goto f
a:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if I == 1 {
		goto i
	}
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, J, l1, 18)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2577
	return l1
g:
	if l2-l1 <= 6 {
		goto k
	}
	C = Fn27942(m, 9006247, l1, 7)
	a = m.M
	if base.B2i32(C == 0) == 0 {
		goto a
	}
	b = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i == b {
		c = b
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j == 1 {
		goto l
	}
	q = 0
m:
	if q == 0 {
		goto n
	}
	s = p
o:
	E = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c = E
b:
	if c&-3 != 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, G, l1, 4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2577
	return l1
c:
	if l2-l1 <= 6 {
		goto q
	}
	e = 8807541
	f = l1
	g = 6
r:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[45]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[45]))))
	if l != n {
		goto s
	}
	h = 1
	if g != 0 {
		e = e + h
		f = f + h
		g = g - h
		goto r
	}
s:
	if base.B2i32(l == n) == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2597
	return l1 + 7
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2594
	return l1 + 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2596
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 8807541
	return l1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2598
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 9006247
	return l1
l:
	q = p
	goto m
n:
	if j == 0 {
		c = b
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	r = *(*int32)(unsafe.Add(a, uint32(D+j<<2-4)))
	if r == 0 {
		c = b
		goto b
	}
	s = r
	goto o
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = F
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = l1 + 7
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	N = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2599
	return u
d:
	return 0
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto j
}
func Fn3672(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn9542(m, g, p)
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
	Fn9525(m, i, k, 0, l, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	f = Fn3616(m, e, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	if f != 22730240 {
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
	Fn9524(m, o, 2)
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
	t = Fn9542(m, h, s)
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
	J = *(*int32)(unsafe.Add(a, _consts[46]))
	K = *(*int32)(unsafe.Add(a, _consts[47]))
	u = Fn3931(m, b+16, I, f, f, J, K, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 25538248
	O = *(*int32)(unsafe.Add(a, _consts[48]))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[48])) = O + P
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
func Fn3805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, d, k, l, z, A, c, B, C, n, D, e, o, E, g, p int32
	var q, h, F, G, H, I, r, J, K, L, N, f, i, s, t, u int32
	var v, j, w, O, P, Q, R, x, S, T, U, V, b int32
	y = m.G0
	d = y - 256
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0) <= 127 {
		goto e
	}
	c = -1
	B = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 38, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 0 {
		b = c
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[49]))
	if n == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[50]))
	if D != l0 {
		goto f
	}
	g = n
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == 0 {
		goto d
	}
	q = p
	h = g + 1
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, base.I32_extend8_s(q), F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		b = c
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		q = r
		h = h + 1
		goto h
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, 59, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U < 0 {
		b = c
		goto b
	}
i:
	b = 0
b:
	m.G0 = d + 256
	return b
e:
	z = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 <= z {
		goto i
	}
	b = -1
	goto b
a:
	return 0
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, 35, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 0 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 0
	f = l0
	i = d + 256
j:
	s = 10
	t = base.I32_div_u_s(f, s)
	u = int32(*(*int8)(unsafe.Add(a, uint32(f-t*s)+uint32(_consts[51]))))
	*(*int32)(unsafe.Add(a, uint32(i-8))) = u
	v = i - 4
	if 9 < uint32(f) {
		f = t
		i = v
		goto j
	}
	j = v
	w = u
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, w, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		b = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x != 0 {
		j = j + 4
		w = x
		goto k
	}
	goto d
f:
	e = 22052796
l:
	o = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if o == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if l0 != E {
		e = e + 8
		goto l
	}
	g = o
	goto g
}
func Fn3874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, h, n, p, j, q, d, b, r, y, s, t, u, z, v, w int32
	var e, g, x, f, c, k, i, l int32
	o = base.B2i32(1 < uint32(l3))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = n & -2
	j = h + p
	if p == 0 {
		goto e
	}
	if uint32(l3) < 2 {
		f = h
		c = l2
		k = o
		goto a
	}
	q = l2 + l3<<2 - 4
	d = h
	b = l2
f:
	r = d + 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	t = y | s<<8
	switch s&252 - 216 {
	case 0:
		goto g
	default:
	case 4:
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t
h:
	e = b + 4
	g = r
d:
	x = base.B2i32(uint32(e) < uint32(q))
	if uint32(j) <= uint32(g) {
		f = g
		c = e
		k = x
		goto a
	}
	if uint32(e) < uint32(q) {
		d = g
		b = e
		goto f
	}
	f = g
	c = e
	k = x
a:
	if f != j {
		i = f
		l = c
		goto c
	}
	if n&1 == 0 {
		i = f
		l = c
		goto c
	}
	if k == 0 {
		i = f
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	i = j + 1
	l = c + 4
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + n - i
	return (l - l2) >> 2
e:
	f = h
	c = l2
	k = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto h
g:
	if uint32(j) <= uint32(r) {
		goto b
	}
	u = d + 4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	w = z | v<<8
	switch v&252 - 216 {
	case 0:
		goto b
	default:
	case 4:
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	e = b + 8
	g = u
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = t<<10&1047552 | w&1023 + 65536
	e = b + 4
	g = u
	goto d
}
func Fn3875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, h, n, p, j, q, d, b, r, y, s, t, u, z, v, w int32
	var e, g, x, f, c, k, i, l int32
	o = base.B2i32(1 < uint32(l3))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = n & -2
	j = h + p
	if p == 0 {
		goto e
	}
	if uint32(l3) < 2 {
		f = h
		c = l2
		k = o
		goto a
	}
	q = l2 + l3<<2 - 4
	d = h
	b = l2
f:
	r = d + 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	t = y | s<<8
	switch s&252 - 216 {
	case 0:
		goto g
	default:
	case 4:
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t
h:
	e = b + 4
	g = r
d:
	x = base.B2i32(uint32(e) < uint32(q))
	if uint32(j) <= uint32(g) {
		f = g
		c = e
		k = x
		goto a
	}
	if uint32(e) < uint32(q) {
		d = g
		b = e
		goto f
	}
	f = g
	c = e
	k = x
a:
	if f != j {
		i = f
		l = c
		goto c
	}
	if n&1 == 0 {
		i = f
		l = c
		goto c
	}
	if k == 0 {
		i = f
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	i = j + 1
	l = c + 4
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + n - i
	return (l - l2) >> 2
e:
	f = h
	c = l2
	k = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto h
g:
	if uint32(j) <= uint32(r) {
		goto b
	}
	u = d + 4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	w = z | v<<8
	switch v&252 - 216 {
	case 0:
		goto b
	default:
	case 4:
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	e = b + 8
	g = u
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = t<<10&1047552 | w&1023 + 65536
	e = b + 4
	g = u
	goto d
}
func Fn3932(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	v = Fn9502(m, E, d, I, 17)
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
	aw = int32(*(*int8)(unsafe.Add(a, uint32(z)+uint32(_consts[52]))))
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	e = y + 4
	goto F
G:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(L)+uint32(_consts[52]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	f = e + 4
	goto H
I:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[52]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	g = f + 4
	goto J
K:
	az = int32(*(*int8)(unsafe.Add(a, uint32(Q)+uint32(_consts[52]))))
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	h = g + 4
	goto L
M:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(S)+uint32(_consts[52]))))
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	i = h + 4
	goto N
O:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(U)+uint32(_consts[52]))))
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	j = i + 4
	goto P
Q:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(W)+uint32(_consts[52]))))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	A = j + 4
	goto R
S:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(Y)+uint32(_consts[52]))))
	Z = aD
	goto T
o:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(C)+uint32(_consts[52]))))
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	k = B + 4
	goto p
q:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(aa)+uint32(_consts[52]))))
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	l = k + 4
	goto r
s:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(ac)+uint32(_consts[52]))))
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	n = l + 4
	goto t
u:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(ae)+uint32(_consts[52]))))
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	o = n + 4
	goto v
w:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ag)+uint32(_consts[52]))))
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	p = o + 4
	goto x
y:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(ai)+uint32(_consts[52]))))
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	q = p + 4
	goto z
A:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ak)+uint32(_consts[52]))))
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	r = q + 4
	goto B
C:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(am)+uint32(_consts[52]))))
	an = aL
	goto D
}
func Fn4142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, H, r, e, I, c, s, J, t, u, K, L, f, v, N, w int32
	var g, b, O, h, i, P, j, k, l, x, y, z, n, A, o, Q int32
	var R, B, S, C, p, D, T, d, U, E, F, G int32
	q = 0
	if l2 == q {
		c = q
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if H != 1 {
		c = l3
		goto b
	}
	r = l3
d:
	e = *(*int32)(unsafe.Add(a, uint32(r)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if I != 0 {
		r = e
		goto d
	}
	c = e
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto e
	}
	u = s
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, _consts[53]))
	f = L ^ u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = base.I32_rem_u_s(f, v)
	w = K + N<<2
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g != 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v != p {
		goto i
	}
	G = 0
j:
	return G
e:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = Fn11766(m, l1+16, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	u = t
	goto f
g:
	b = g
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != f {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 != h {
		goto l
	}
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Q == 1 {
		goto n
	}
	if c != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	return b
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C != 0 {
		b = C
		goto k
	}
	goto h
l:
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != P {
		goto a
	}
	j = 0
	if i == j {
		o = j
		goto c
	}
	k = h + 16
	l = l1 + 16
	x = i
p:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y == z {
		goto q
	}
	o = y - z
c:
	if o != 0 {
		goto a
	}
	goto m
q:
	n = 1
	A = x - n
	if A != 0 {
		k = k + n
		l = l + n
		x = A
		goto p
	}
	o = j
	goto c
n:
	if c == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = l3
		return b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	return b
o:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S - B
	return b
i:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + D
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = T + p*20
	if l2 == 0 {
		goto r
	}
	E = c
	F = D
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	G = d
	goto j
r:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U + 1
	E = l3
	F = 0
	goto s
}
func Fn4169(m *base.Module, l0 int32) {
	a := m.M
	var q, e, g, r, f, b, h, s, i, t, c, j, u, k, v, d int32
	var l, w, n, x, o, y, z, A, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if q != 0 {
		goto e
	}
f:
	return
e:
	e = 8
	g = 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	f = r + e
	b = *(*int32)(unsafe.Add(a, uint32(f-8)))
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
		goto h
	}
	Fn9438(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(f-4)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	k = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto i
	}
	Fn9438(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	n = w - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto d
	}
	if l&128 != 0 {
		goto j
	}
	Fn9438(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = g + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if uint32(o) < uint32(y) {
		e = e + 16
		g = o
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	Fn9438(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = p
	goto f
h:
	Fn27978(m, b)
	a = m.M
	goto b
a:
	return
i:
	Fn27978(m, c)
	a = m.M
	goto c
j:
	Fn27978(m, d)
	a = m.M
	goto d
}
func Fn4519(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = Fn9493(m, 1, 52)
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
	p = Fn4520(m, Z)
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
	an = Fn11633(m, c, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = an
b:
	E = *(*int32)(unsafe.Add(a, _consts[54]))
	if E != 0 {
		goto q
	}
r:
	F = h | 64
s:
	aq = Fn20104(m, p, b, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn9438(m, p)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22762304
	m.G0 = k + 16
	return w
k:
	U = Fn9514(m, 1, 52)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		b = U
		goto l
	}
a:
	return 0
m:
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	ad = Fn10001(m, ab, 0, 8567167, k)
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
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[56]))))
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
	Fn4512(m, l0, 0, 8978111, 936)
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
	aF = Fn11633(m, d, 0)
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
	R = 14046
	goto D
}
func Fn4570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, D, d, E, e, p, k, b, f, F, q, G, l, n, r, s int32
	var t, g, u, h, v, H, i, w, I, x, J, K, y, z, L, N int32
	var O, P, A, Q, B, R, c, S, C, T, U, V, j, W, X int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(o) {
		goto g
	}
	if o == 0 {
		goto d
	}
	e = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 8 {
		goto h
	}
	y = p
i:
	if y&255 == 1 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[57]))
	if z == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Fn9525(m, 4, 1, N+16, 0, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
g:
	Fn9524(m, 0, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
k:
	j = *(*int32)(unsafe.Add(a, _consts[58]))
	if j == 0 {
		goto e
	}
	if j != i {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W - 1
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
e:
	Fn4563(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
d:
	P = *(*int32)(unsafe.Add(a, _consts[58]))
	A = 0
	Fn8924(m, A, 8192, 8910371, A)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, _consts[58]))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	C = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if U&-1008 != 0 {
		goto b
	}
	Fn11207(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, _consts[57]))
	if b == 0 {
		i = k
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if f == b {
		i = k
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if F&1 != 0 {
		goto n
	}
	t = f
o:
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == b)
	if g == b {
		h = u
		goto c
	}
	if g != 0 {
		t = g
		goto o
	}
	h = u
c:
	v = h
p:
	if v == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	i = H
f:
	w = i - 16
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if I != 0 {
		goto k
	}
	x = 0
	Fn11869(m, x, 8915501, x)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
q:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	y = K
	goto i
n:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+288))
	l = G
	n = q - 1
s:
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	s = base.B2i32(r == b)
	if r == b {
		h = s
		goto c
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto s
	}
	h = s
	goto c
r:
	v = 0
	goto p
j:
	Fn9525(m, 9, 1, 0, 19, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
l:
	B = 0
	Fn11869(m, B, 8479551, B)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
m:
	Fn11591(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	o = Fn9542(m, g, n)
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
	Fn9525(m, k, j, 0, i, h)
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
	Fn5440(m, b+16, r, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn5481(m, b+16, p, l1, l7)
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
	Fn9524(m, l, l)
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
	Fn5478(m, b+16, c, l1)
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
	Fn5482(m, b+16, c, l1, t)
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
	Fn8924(m, v, 2, 9286539, v)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = -1
	goto b
}
func Fn5426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, v, b, w, h, x, f, y, z, i, j, A, k, l, B, d int32
	var C, D, g, E, F, G, c, n, H, I, J, K, o, L, p, N int32
	var O, P, q, r, s, t, Q, u int32
	e = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 3 {
		goto e
	}
	f = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto f
	}
	i = 1
	j = Fn9542(m, f, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		k = j
		goto d
	}
	q = 9
	r = 4
	s = f
	t = i
g:
	Fn9525(m, q, t, 0, r, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = -1
h:
	m.G0 = b + 32
	return u
e:
	h = 3
	Fn9524(m, h, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		q = 1
		r = 0
		s = e
		t = e
		goto g
	}
a:
	return 0
d:
	l = l0 + 80
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch B - 6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	g = 0
	Fn8924(m, g, 2, 8413853, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = g
b:
	n = 8
	Fn5440(m, b+n, 3, 9052283, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn5481(m, b+8, k, l1, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn5478(m, b+8, l0 - -64, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn5479(m, b+8, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	if o&128 != 0 {
		goto k
	}
	Fn9438(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = P
	u = 0
	goto h
f:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	k = z
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn2929(m, b+24, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = G
	goto b
i:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if C&64 != 0 {
		c = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	c = d
	goto b
k:
	Fn27978(m, c)
	a = m.M
	goto c
}
func Fn6151(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, s, b, K, d, t, L, N, u, O, P, Q, R, S, v, T int32
	var w, x, U, V, e, c, y, W, X, k, l, Y, z, n, A, f int32
	var g, Z, B, aa, ab, C, o, D, p, h, q, i, ac, ad, ae, r int32
	var af, E, F, ag, ah, G, H, ai, j, aj, ak, I int32
	_, _ = W, ad
	J = m.G0
	s = 16
	b = J - s
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(K-s)))
	if d == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	Q = Fn9560(m, P, 9051863, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if S&1 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if v == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[59]))
	w = *(*int32)(unsafe.Add(a, uint32(T+v)))
	if w != 0 {
		goto i
	}
j:
	U = Fn9563(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = U
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		goto k
	}
	k = y
l:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l+(Y|k)<<2)))
	if z == -1 {
		goto m
	}
	n = z + l
	A = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if A == c {
		p = n
		goto f
	}
	f = n
	g = A
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Z != k {
		goto c
	}
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != aa {
		goto c
	}
	ab = Fn27942(m, g+16, c+16, B)
	a = m.M
	if ab == 0 {
		p = f
		goto f
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C == -1 {
		goto o
	}
	o = C + l
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if D != c {
		f = o
		g = D
		goto n
	}
	p = o
f:
	h = p
g:
	if h == 0 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, _consts[60]))
	ad = Fn9569(m, l1, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(r-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(r-16))) = q
	af = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(r-12))) = af
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = i
	F = 6
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ag&64 != 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
	G = 262
r:
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+24))
	j = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = j
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aj&64 != 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
	I = 262
t:
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = I
b:
	m.G0 = b + 16
	return
h:
	t = *(*int32)(unsafe.Add(a, _consts[61]))
	if t != 0 {
		goto u
	}
v:
	u = 0
	Fn11869(m, u, 8491073, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
u:
	L = *(*int32)(unsafe.Add(a, uint32(t)+16))
	N = *(*int32)(unsafe.Add(a, _consts[62]))
	if L == N {
		goto b
	}
	goto v
a:
	return
d:
	e = d + 132
	goto e
i:
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x != 0 {
		e = x
		goto e
	}
	goto j
k:
	W = Fn11765(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = X
	goto l
m:
	h = 0
	goto g
o:
	h = 0
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	G = F
	goto r
s:
	I = F
	goto t
}
func Fn6180(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn9542(m, d, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if C != 0 {
		k = C
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[63]))
	if D == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn9525(m, 5, 1, ae+16, 0, d)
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
	Fn9524(m, s, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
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
	I = Fn10037(m, k)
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
	ai = *(*int32)(unsafe.Add(a, _consts[62]))
	aj = Fn10001(m, ai, 0, 8440587, f)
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
	Fn11869(m, H, 8491005, H)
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
	b = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn9525(m, 9, 1, 0, 34, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
n:
	J = *(*int32)(unsafe.Add(a, _consts[61]))
	if J != 0 {
		goto A
	}
B:
	K = 0
	Fn11869(m, K, 8491073, K)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
A:
	am = *(*int32)(unsafe.Add(a, uint32(J)+16))
	an = *(*int32)(unsafe.Add(a, _consts[62]))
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
func Fn6296(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[64])) = 1
	*(*int32)(unsafe.Add(a, _consts[65])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	Fn11853(m)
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
	z = *(*int32)(unsafe.Add(a, _consts[64]))
	if z != 2 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, _consts[66]))
	if B == 0 {
		goto m
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if D == 0 {
		goto n
	}
	n = 0
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(n)
	F = 25636280
	G = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = b + 16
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
	Fn9523(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	j = 0
	Fn11869(m, j, 8775793, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	k = 0
	Fn11869(m, k, 8604325, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	l = 0
	Fn8924(m, l, 2, 8684957, l)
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
	H = *(*int32)(unsafe.Add(a, _consts[66]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, 25549620)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = d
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
	Fn12098(m, e, t)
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
func Fn6499(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, d, s, t, u, v, w, x, y, z, c, A, h, i, B, g int32
	var e, C, k, b, D, E, l, F, G, H, n, f, j, o, p, I int32
	var J, K, L int32
	var q, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac int64
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	t = Fn9560(m, s, 8580241, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != 32 {
		goto d
	}
	c = Fn9468(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 412316860416
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 80
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = m.G0
	g = B - 160
	m.G0 = g
	e = c + 16
	C = m.G0
	k = 208
	b = C - k
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	N = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn27355(m, b, i, 32)
	a = m.M
	Fn27357(m, b, e)
	a = m.M
	m.G0 = b + k
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	E = D & 248
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	l = c + 47
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	G = F&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(G)
	Fn27428(m, g, e)
	a = m.M
	H = m.G0
	n = 176
	f = H - n
	m.G0 = f
	j = f + 96
	Fn27414(m, j, g+80)
	a = m.M
	o = f + 48
	Fn27416(m, o, g, j)
	a = m.M
	Fn27416(m, f, g+40, j)
	a = m.M
	Fn27413(m, h, f)
	a = m.M
	Fn27413(m, f+144, o)
	a = m.M
	p = c + 111
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+144)))
	K = I ^ J<<7
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(K)
	m.G0 = f + n
	V = *(*int64)(unsafe.Add(a, uint32(i)))
	W = *(*int64)(unsafe.Add(a, uint32(i)+8))
	X = *(*int64)(unsafe.Add(a, uint32(i)+16))
	Y = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	Z = *(*int64)(unsafe.Add(a, uint32(h)))
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(h)+16))
	ac = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(c+72))) = ac
	*(*int64)(unsafe.Add(a, uint32(c+64))) = ab
	*(*int64)(unsafe.Add(a, uint32(c+56))) = aa
	*(*int64)(unsafe.Add(a, uint32(c+48))) = Z
	m.G0 = g + 160
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(L)
b:
	m.G0 = d + 16
	return
a:
	return
c:
	v = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn6476(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	y = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, y, 1, 8749129, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6509(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, b, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, z, i, aI int32
	var T, U, aJ, k, d, aK, c, V, aL, W, aM, X, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, A, B, n, o, p, q, Y, C, Z, aa int32
	var ab, ac, D, ad, ae, af, ag, e, r, f, E, g, ah, s, F, ai int32
	var h, G, t, H, u, I, J, aj, ak, K, al, L, N, v, O, am int32
	var an, P, w, x, ao, ap, Q, R, S, aq, ar, as, at, au, aX, aY int32
	var l, j, aZ, y, a0, a1, a2, av, a3, a4, a5, a6, a7 int32
	var a8 int64
	_ = a5
	aw = m.G0
	b = aw - 48
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	ay = Fn9560(m, ax, 8509548, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == -1 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aC != 24 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aF != 32 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = Fn9485(m, z&-8+24)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	T = 16
	U = i + T
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aK = m.G0
	c = aK - 32
	m.G0 = c
	V = 12
	aL = *(*int32)(unsafe.Add(a, uint32(k+V)))
	W = 8
	aM = *(*int32)(unsafe.Add(a, uint32(k+W)))
	X = 4
	aN = *(*int32)(unsafe.Add(a, uint32(k+X)))
	aO = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aP = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aR = *(*int32)(unsafe.Add(a, uint32(d+T)))
	aS = *(*int32)(unsafe.Add(a, uint32(d+V)))
	aT = *(*int32)(unsafe.Add(a, uint32(d+W)))
	aU = *(*int32)(unsafe.Add(a, uint32(d+X)))
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	A = aV
	B = aW
	n = 1797285236
	o = 2036477234
	p = 857760878
	q = 1634760805
	Y = aN
	C = aR
	Z = aM
	aa = aS
	ab = aT
	ac = aU
	D = aQ
	ad = aL
	ae = aP
	af = aO
	ag = 22
f:
	e = 7
	r = base.I32_rotl(q+D, e) ^ aa
	f = 9
	E = base.I32_rotl(r+q, f) ^ Z
	g = 13
	ah = base.I32_rotl(E+r, g) ^ D
	s = base.I32_rotl(n+C, e) ^ ab
	F = base.I32_rotl(s+n, f) ^ Y
	ai = base.I32_rotl(F+s, g) ^ C
	h = 18
	G = base.I32_rotl(ai+F, h) ^ n
	t = af ^ base.I32_rotl(A+o, e)
	H = ah ^ base.I32_rotl(G+t, e)
	u = ad ^ base.I32_rotl(B+p, e)
	I = ae ^ base.I32_rotl(u+p, f)
	J = base.I32_rotl(H+G, f) ^ I
	aj = base.I32_rotl(J+H, g) ^ t
	ak = base.I32_rotl(aj+J, h) ^ G
	K = base.I32_rotl(o+t, f) ^ ac
	al = base.I32_rotl(t+K, g) ^ A
	L = base.I32_rotl(al+K, h) ^ o
	N = base.I32_rotl(L+u, e) ^ ai
	v = base.I32_rotl(N+L, f) ^ E
	O = base.I32_rotl(v+N, g) ^ u
	am = base.I32_rotl(O+v, h) ^ L
	an = base.I32_rotl(u+I, g) ^ B
	P = base.I32_rotl(I+an, h) ^ p
	w = base.I32_rotl(P+r, e) ^ al
	x = base.I32_rotl(w+P, f) ^ F
	ao = base.I32_rotl(x+w, g) ^ r
	ap = base.I32_rotl(ao+x, h) ^ P
	Q = base.I32_rotl(E+ah, h) ^ q
	R = base.I32_rotl(Q+s, e) ^ an
	S = base.I32_rotl(R+Q, f) ^ K
	aq = base.I32_rotl(S+R, g) ^ s
	ar = base.I32_rotl(aq+S, h) ^ Q
	as = 2
	at = ag - as
	if uint32(as) < uint32(at) {
		A = w
		B = R
		n = ak
		o = am
		p = ap
		q = ar
		Y = x
		C = N
		Z = v
		aa = ao
		ab = aq
		ac = S
		D = H
		ad = O
		ae = J
		af = aj
		ag = at
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	*(*int32)(unsafe.Add(a, uint32(c+28))) = O
	*(*int32)(unsafe.Add(a, uint32(c+24))) = v
	*(*int32)(unsafe.Add(a, uint32(c+20))) = x
	*(*int32)(unsafe.Add(a, uint32(c+16))) = w
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ak
	*(*int32)(unsafe.Add(a, uint32(c+8))) = am
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ap
	au = 16
	aX = Fn27460(m, U, aJ, a8, k+au, 0, c)
	a = m.M
	aY = m.G0
	l = aY - au
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	j = 0
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+j))) = uint8(y)
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(a0+j+1))) = uint8(y)
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(a1+j+2))) = uint8(y)
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(a2+j+3))) = uint8(y)
	av = j + 4
	if 32 != av {
		j = av
		goto g
	}
	m.G0 = c + 32
	if aX != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(z+U))) = uint8(a7)
b:
	m.G0 = b + 48
	return
a:
	return
c:
	aA = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn6476(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
d:
	aD = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, aD, 2, 8748924, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
e:
	aG = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, aG, 3, 8746697, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
h:
	Fn9438(m, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[76]))
	a5 = Fn9980(m, a4, 8590594, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6533(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, i, b, j, k, l, n, o, p, q, r, s, g, d, c, t int32
	var h, u, v, w, x, y, z, A, B, C, D, E, F, e, G, H int32
	var I, J, K int32
	_ = I
	f = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	k = Fn9560(m, j, 8495960, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p&-7 != 1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = 2
	d = int32(uint32(s)>>(uint(g)%32))*3 + g
	c = Fn9485(m, d&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = Fn27478(m, h, d, u, v, w, b+28, b+40, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
f:
	Fn9438(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, E, 1, 8757522, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn6476(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	q = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, q, 2, 8605246, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if base.B2i32(uint32(e) <= 4294967270)&base.B2i32(uint32(e) <= uint32(d)) == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(K)
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == B+C {
		goto g
	}
	goto f
h:
	Fn9438(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[76]))
	I = Fn9980(m, H, 8424405, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6536(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn9560(m, v, 8580241, b+16)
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
	d = Fn9463(m)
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
	Fn27428(m, f, e)
	a = m.M
	Fn27437(m, e, f)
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
	y = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn6476(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
d:
	B = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, B, 1, 8748556, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	Fn9438(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ac = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, ac, 1, 8633058, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6544(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, H, I, J, K, L, N, O, P, Q, l, R, S int32
	var T, c, U, n, V, o, g, p, W, h, f, X, i, Y, Z, aa int32
	var q, r, ab, d, j, ac, ad, s, ae, af, t, ag, ah, ai, u, aj int32
	var ak, al, v, am, an, w, ao, ap, aq, ar, as, x, at, e, k, au int32
	var av, y, aw, ax, z, ay, az, aA, A, aB, aC, aD, B, aE, C, D int32
	var aF, aG, aH, aI, aJ int64
	E = m.G0
	b = E - 48
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	G = Fn9560(m, F, 8509548, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K != 32 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if O != 32 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T = m.G0
	c = T - 512
	m.G0 = c
	Fn27333(m, c+32, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = c + 32
	Fn27355(m, n, R, aF)
	a = m.M
	V = m.G0
	o = -64
	g = V + o
	m.G0 = g
	Fn27357(m, n, g)
	a = m.M
	p = c + 240
	Fn27355(m, p, g, 64)
	a = m.M
	Fn27357(m, p, c+448)
	a = m.M
	Fn27483(m, g, 64)
	a = m.M
	m.G0 = g - o
	aG = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c))) = aJ
	W = m.G0
	h = W - 16
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c + 448
	f = 0
f:
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(X+f))) = uint8(i)
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(Y+f+1))) = uint8(i)
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(Z+f+2))) = uint8(i)
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aa+f+3))) = uint8(i)
	q = f + 4
	if 64 != q {
		f = q
		goto f
	}
	r = 0
	ab = m.G0
	d = ab - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(r)
	j = r
g:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = ad + j
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = af + j
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ah = ac | (ae ^ ag)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ah)
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	u = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s+u))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	al = ai | (aj ^ ak)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(al)
	v = j + 2
	if v != 32 {
		j = v
		goto g
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(am)
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	w = 1
	ao = an - w
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ao)
	ap = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	ar = int32(uint32(ap)>>2) ^ int32(uint32(aq)>>15)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ar)
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	x = 0
	at = m.G0
	e = at - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(x)
	k = x
h:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = av + k
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = ax + k
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	az = au | (aw ^ ay)
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	A = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y+A))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z+A))))
	aD = aA | (aB ^ aC)
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(aD)
	B = k + 2
	if 32 != B {
		k = B
		goto h
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	C = 1
	m.G0 = c + 512
	if c == l {
		goto i
	}
	D = as - w
j:
	if int32(uint32(aE-C)>>31)-C|D != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 48
	return
a:
	return
c:
	I = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn6476(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
d:
	L = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, L, 3, 8746803, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	P = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, P, 1, 8746323, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
i:
	D = -1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6558(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, n, o, p, q, r, s, t, u, v, w, d, x, y int32
	var z, A, b, g, B, C, e, h, i, j, f, D, E, F, G, H int32
	_ = F
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	n = Fn9560(m, l, 8514385, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r != 32 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != 32 {
		goto f
	}
	d = Fn9463(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = m.G0
	b = A - 800
	m.G0 = b
	g = -1
	B = Fn27435(m, b+640, y)
	a = m.M
	if B != 0 {
		f = g
		goto c
	}
	C = Fn27435(m, b+480, z)
	a = m.M
	if C != 0 {
		f = g
		goto c
	}
	Fn27421(m, b, b+480)
	a = m.M
	e = b + 160
	Fn27417(m, e, b+640, b)
	a = m.M
	h = b + 280
	Fn27416(m, b+320, e, h)
	a = m.M
	i = b + 200
	j = b + 240
	Fn27416(m, b+360, i, j)
	a = m.M
	Fn27416(m, b+400, j, h)
	a = m.M
	Fn27416(m, b+440, e, i)
	a = m.M
	Fn27437(m, d+16, b+320)
	a = m.M
	f = 0
c:
	m.G0 = b + 800
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(H)
b:
	m.G0 = c + 32
	return
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn6476(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, s, 1, 8746430, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, v, 2, 8746430, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	Fn9438(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[76]))
	F = Fn9980(m, E, 8590594, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, n, o, p, q, r, s, t, u, v, w, d, x, y int32
	var z, A, b, g, B, C, e, h, i, j, f, D, E, F, G, H int32
	_ = F
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	n = Fn9560(m, l, 8514385, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r != 32 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != 32 {
		goto f
	}
	d = Fn9463(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = m.G0
	b = A - 800
	m.G0 = b
	g = -1
	B = Fn27435(m, b+640, y)
	a = m.M
	if B != 0 {
		f = g
		goto c
	}
	C = Fn27435(m, b+480, z)
	a = m.M
	if C != 0 {
		f = g
		goto c
	}
	Fn27421(m, b, b+480)
	a = m.M
	e = b + 160
	Fn27423(m, e, b+640, b)
	a = m.M
	h = b + 280
	Fn27416(m, b+320, e, h)
	a = m.M
	i = b + 200
	j = b + 240
	Fn27416(m, b+360, i, j)
	a = m.M
	Fn27416(m, b+400, j, h)
	a = m.M
	Fn27416(m, b+440, e, i)
	a = m.M
	Fn27437(m, d+16, b+320)
	a = m.M
	f = 0
c:
	m.G0 = b + 800
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(H)
b:
	m.G0 = c + 32
	return
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn6476(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, s, 1, 8746430, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, v, 2, 8746430, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	Fn9438(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[76]))
	F = Fn9980(m, E, 8590594, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6574(m *base.Module, l0 int32, l1 int32) {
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
	cM = Fn9560(m, cL, 8514385, c)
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
	cX = Fn27476(m, c+80, 24, cW, 48, ax, ax, ax)
	a = m.M
	if cX != 0 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	c1 = *(*int32)(unsafe.Add(a, _consts[78]))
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
	V = Fn27955(m, c+16)
	a = m.M
	W = Fn9485(m, V&-8+24)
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
	cO = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn6476(m, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto b
n:
	cR = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, cR, 2, 8747087, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
o:
	cU = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, cU, 1, 8433380, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
p:
	cY = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, cY, 1, 8433380, 0)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[76]))
	d4 = Fn9980(m, d3, 8590594, 0)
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
func Fn6576(m *base.Module, l0 int32, l1 int32) {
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
	cM = Fn9560(m, cL, 8514385, c)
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
	cX = Fn27476(m, c+80, 32, cW, 64, ax, ax, ax)
	a = m.M
	if cX != 0 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	c1 = *(*int32)(unsafe.Add(a, _consts[79]))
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
	V = Fn27955(m, c+16)
	a = m.M
	W = Fn9485(m, V&-8+24)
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
	cO = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn6476(m, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto b
n:
	cR = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, cR, 2, 8746593, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
o:
	cU = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, cU, 1, 8433380, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
p:
	cY = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, cY, 1, 8433380, 0)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[76]))
	d4 = Fn9980(m, d3, 8590594, 0)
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
func Fn6581(m *base.Module, l0 int32, l1 int32) {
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
	ah = Fn9560(m, ag, 8533136, c)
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
	e = Fn9485(m, q&2147483640+24)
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
	aj = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn6476(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
e:
	al = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, al, 1, 9211844, 0)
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
	Fn27368(m, b)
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
	Fn27369(m, b, b+229, X, 1)
	a = m.M
	Y = 128
x:
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(Y)
	Z = 1
	Fn27369(m, b, l+15, 167, Z)
	a = m.M
	Fn27368(m, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+228))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = 0
	goto i
v:
	Fn27368(m, b)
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
	Fn27370(m, b, D+o, A, p)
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
	Fn27368(m, b)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	A = aa
	goto A
B:
	p = ab
	goto C
}
func Fn6589(m *base.Module, l0 int32, l1 int32) {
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
	ah = Fn9560(m, ag, 8533136, c)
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
	e = Fn9485(m, q&2147483640+24)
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
	aj = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn6476(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
e:
	al = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, al, 1, 9211844, 0)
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
	Fn27371(m, b)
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
	Fn27369(m, b, b+229, X, 1)
	a = m.M
	Y = 128
x:
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(Y)
	Z = 1
	Fn27369(m, b, l+15, 167, Z)
	a = m.M
	Fn27371(m, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+228))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = 0
	goto i
v:
	Fn27371(m, b)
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
	Fn27370(m, b, D+o, A, p)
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
	Fn27371(m, b)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	A = aa
	goto A
B:
	p = ab
	goto C
}
func Fn6593(m *base.Module, l0 int32, l1 int32) {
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
	ah = Fn9560(m, ag, 8533136, c)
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
	e = Fn9485(m, q&2147483640+24)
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
	aj = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn6476(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
e:
	al = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9536(m, al, 1, 9211844, 0)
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
	Fn27371(m, b)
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
	Fn27369(m, b, b+229, X, 1)
	a = m.M
	Y = 128
x:
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(Y)
	Z = 1
	Fn27369(m, b, l+15, 135, Z)
	a = m.M
	Fn27371(m, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+228))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = 0
	goto i
v:
	Fn27371(m, b)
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
	Fn27370(m, b, D+o, A, p)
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
	Fn27371(m, b)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	A = aa
	goto A
B:
	p = ab
	goto C
}
func Fn6640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, g, q, h, r, s, t, u, i, v, w, j, x, e, y int32
	var z, A, k, B, C, D, E, F, G, H, I, J, K, L, f, N int32
	var O, c, P, Q, l, R, n, S, T, d, U, V, o, W, X, Y int32
	var Z int32
	_, _, _ = s, C, Y
	p = m.G0
	b = p - 16
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	g = l1 - 20
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	h = l2
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = Fn11432(m, l1, r, g, 8486547, 9, 0, 2, h, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1-28))))
	if u != 0 {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if w != 0 {
		goto g
	}
h:
	e = l1 - 56
	if l2 != 0 {
		goto i
	}
j:
	z = Fn6635(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(l1-40)))
	if k == B {
		goto a
	}
	C = Fn11300(m, k, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = b
	goto e
b:
	return
f:
	i = 0
	Fn11869(m, i, 8904310, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x + 1
	goto h
k:
	E = Fn6636(m, b, e, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == -1 {
		goto l
	}
	K = Fn6635(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(K)))
	N = *(*int32)(unsafe.Add(a, uint32(l1-40)))
	if f == N {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = Fn11302(m, f, X, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if y != 1 {
		goto k
	}
	goto j
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	Fn11870(m, H, l2, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	Fn11796(m, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if O != 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	l = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
n:
	Fn11286(m, f, n, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	o = V - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, h, r, i, s, k, t, u, d, v, w, l, x, n, y int32
	var z, f, A, B, C, e, g, D, E, o, F, c, G, p, H, I int32
	var J, K, j, L int32
	var N int64
	q = m.G0
	b = q - 48
	m.G0 = b
	h = Fn6635(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, _consts[80]))
	k = Fn11250(m, s, l2, l3)
	a = m.M
	if k == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	d = Fn9460(m)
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
	Fn10032(m, u, f, f, l0, n, b+16, f, f)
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
	Fn11314(m, g)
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
	p = Fn11278(m, c)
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
	Fn11796(m, b+16)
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
	Fn11869(m, 0, 8927951, b)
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
func Fn6782(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn9560(m, q, 9030132, b)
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
	F = Fn7437(m, k, 3)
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
	H = Fn6783(m, c-4168, h, j, e, l1)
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
	Fn11869(m, f, 8894106, f)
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
	Fn9533(m, 1, 8601750, 0)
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
	Fn9533(m, 2, 8601750, 0)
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
	Fn8924(m, l, 8192, 9254036, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[61]))
	if D != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn7155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, r, g, s, c, h, t, u, K, i, L, N, d, v, j int32
	var w, x, O, k, y, l, z, n, e, A, B, P, o, Q, R, C int32
	var f, p, D, E, S, q, T, F, G, H, I int32
	J = m.G0
	b = J - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r != 0 {
		k = r + 16
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if g < 0 {
			s = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(s)
			c = s - g
			h = b + 30
			for {
				t = 10
				u = base.I32_div_u_s(c, t)
				K = c - u*t | 48
				*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(K)
				i = h - 1
				if 9 < uint32(c) {
					c = u
					h = i
					continue
				}
				break
				break
			}
			L = 45
			*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(L)
			k = i
		} else {
			N = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(N)
			d = g
			v = b + 31
			for {
				j = v - 1
				w = 10
				x = base.I32_div_u_s(d, w)
				O = d - x*w | 48
				*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(O)
				if 9 < uint32(d) {
					d = x
					v = j
					continue
				}
				break
				break
			}
			k = j
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if y != 0 {
		q = y + 16
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if l < 0 {
			z = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(z)
			n = b + 18
			e = z - l
			for {
				A = 10
				B = base.I32_div_u_s(e, A)
				P = e - B*A | 48
				*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(P)
				o = n - 1
				if 9 < uint32(e) {
					n = o
					e = B
					continue
				}
				break
				break
			}
			Q = 45
			*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(Q)
			q = o
		} else {
			R = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(R)
			C = b + 19
			f = l
			for {
				p = C - 1
				D = 10
				E = base.I32_div_u_s(f, D)
				S = f - E*D | 48
				*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(S)
				if 9 < uint32(f) {
					C = p
					f = E
					continue
				}
				break
				break
			}
			q = p
		}
	}
	T = *(*int32)(unsafe.Add(a, _consts[81]))
	if T == 0 {
		*(*int32)(unsafe.Add(a, _consts[81])) = 25709480
	} else {
	}
	F = Fn27948(m, k, q)
	a = m.M
	if F == 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		I = base.B2i32(uint32(H) < uint32(G)) - base.B2i32(uint32(G) < uint32(H))
	} else {
		I = F
	}
	m.G0 = b + 32
	return I
}
func Fn7304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, t, i, u, f, v, w, j, k, x, l, n, o, p, y int32
	var q, e, z, A, B, C, D, b, r, c, E, F, G, H, d, I int32
	var s, J int32
	g = 0
	h = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != h {
		goto c
	}
	f = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto d
	}
	j = 1
	k = Fn9542(m, f, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k != 0 {
		q = k
		goto b
	}
	l = f
	n = 9
	o = j
	p = 4
e:
	Fn9525(m, n, o, 0, p, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	e = Fn11323(m, 25634036, q)
	a = m.M
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		l = g
		n = h
		o = g
		p = 0
		goto e
	}
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	q = w
	goto b
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z == 7 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r&64 != 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch c {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if r&128 == 0 {
		goto k
	}
	d = Fn9485(m, c&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(J)
	return
g:
	A = Fn11253(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn7305(m, C, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	return
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
l:
	base.MemoryCopy(m, s, b+16, c)
	goto m
}
func Fn7337(m *base.Module, l0 int32, l1 int32) {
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
	F = Fn27955(m, b)
	a = m.M
	if E == F {
		goto g
	}
	h = 9
	i = e
	j = 1
	k = r
b:
	Fn9525(m, h, j, 0, k, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	return
g:
	s = 0
	t = 8629254
	H = Fn27948(m, t, b)
	a = m.M
	if H == s {
		c = t
		d = 23240960
		goto a
	}
	u = 8626986
	I = Fn27948(m, u, b)
	a = m.M
	if I == 0 {
		c = u
		d = 23240968
		goto a
	}
	v = 8629937
	J = Fn27948(m, v, b)
	a = m.M
	if J == 0 {
		c = v
		d = 23240976
		goto a
	}
	w = 8629842
	K = Fn27948(m, w, b)
	a = m.M
	if K == 0 {
		c = w
		d = 23240984
		goto a
	}
	x = 9166226
	L = Fn27948(m, x, b)
	a = m.M
	if L == 0 {
		c = x
		d = 23240992
		goto a
	}
	y = 9166219
	N = Fn27948(m, y, b)
	a = m.M
	if N != 0 {
		l = s
		goto h
	}
	c = y
	d = 23241000
a:
	*(*int32)(unsafe.Add(a, _consts[83])) = 25665088
	O = 25665076
	*(*int32)(unsafe.Add(a, _consts[84])) = c
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, _consts[85])) = P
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
	Fn9524(m, o, o)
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
	q = Fn9542(m, e, p)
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
func Fn7537(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, o, p, u, z, A, j, B, C, k, d, l, v, q, w, n int32
	var r, s, e, D, E, F, f, g, G, x, H, h, I, J, K, L int32
	var b, c, i, N, O, P, Q, y int32
	t = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o) <= 2 {
		goto f
	}
	Fn9524(m, 0, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn9525(m, 1, j, j, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
c:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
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
	Fn11797(m, i+8)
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
	Fn11797(m, h+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 6
	L = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn11797(m, e+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = Fn27955(m, n)
	a = m.M
	g = Fn9485(m, f&-8+24)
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
	l = *(*int32)(unsafe.Add(a, _consts[87]))
	v = *(*int32)(unsafe.Add(a, _consts[88]))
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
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
	z = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if z != 0 {
		k = u
		d = p
		goto e
	}
	w = u
	n = 9355702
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
	Fn9638(m, e, n)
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
	Fn9636(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = d
	c = l
	goto b
i:
	Fn9634(m, i, c)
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
func Fn7581(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, A, b, B, C, l, D, c, E, n, F, G, H, I, J, K int32
	var e, o, p, L, N, f, q, r, O, P, Q, R, s, t, u, g int32
	var S, T, U, h, v, i, w, V, W, X, Y, Z, aa, x, j, y int32
	var ab, z, ac, k int32
	_, _, _, _ = F, H, X, Z
	d = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	B = Fn9241(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B&255 != 81 {
		goto d
	}
	c = Fn9493(m, 1, 24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 2
	F = Fn9235(m, l0, b+n, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9235(m, l0, b+4, 2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn9235(m, l0, b+6, 4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 4 {
		goto e
	}
	p = d
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	L = Fn9235(m, l0, b+10, 4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 4 {
		goto g
	}
	r = d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	O = Fn9248(m, l0, 24, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	Q = Fn9235(m, l0, b+14, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	t = 8
	if 2 <= uint32(Q) {
		goto i
	}
	u = 0
j:
	g = u & 65535
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	if g == 0 {
		goto k
	}
	h = g
l:
	if 256 < uint32(h) {
		goto b
	}
	if h == 0 {
		goto m
	}
	v = 0
	i = v
	w = v
n:
	V = Fn9241(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn9241(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn9241(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = V + 1
	if x < i {
		goto o
	}
	j = x
p:
	y = w + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(y) < uint32(ab) {
		i = j
		w = y
		goto n
	}
	z = j
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	k = c
c:
	m.G0 = b + 16
	return k
a:
	return 0
d:
	l = 0
	Fn8924(m, l, 2, 9246165, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = d
	goto c
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+6))
	o = 8
	p = int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(o)%32)) ^ base.I32_rotr(e, o)
	goto f
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+10))
	q = 8
	r = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(q)%32)) ^ base.I32_rotr(f, q)
	goto h
b:
	Fn9438(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = 0
	goto c
i:
	u = s<<(uint(t)%32) | int32(uint32(s)>>(uint(t)%32))
	goto j
k:
	S = Fn9237(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = U
	goto l
m:
	z = 0
	goto q
o:
	j = i
	goto p
}
func Fn7601(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d, f, h, k, n, p, r, t, v, x, z, B, D, F, H, J
	_, _, _, _, _, _, _, _, _, _, _, _, _ = L, O, Q, S, U, W, Y, aa, ac, ae, ai, ak, am
	c = m.G0
	b = c - 16
	m.G0 = b
	d = Fn8985(m, 9336289, 94)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8985(m, 9154777, 43)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn8985(m, 9329746, 7)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn7595(m, 9336236, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn8985(m, 9298961, 69)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn8985(m, 9299142, 41)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn8985(m, 9298779, 20)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn8985(m, 9299031, 33)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8985(m, 9299438, 104)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn8985(m, 9298930, 30)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn8985(m, 9298877, 52)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn8985(m, 9298734, 44)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn8985(m, 9298572, 93)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn8985(m, 9298800, 52)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn8985(m, 9299566, 22)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn8985(m, 9299543, 22)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn8985(m, 9299065, 32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn8985(m, 9299098, 43)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn8985(m, 9298853, 23)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn8985(m, 9299273, 62)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn8985(m, 9299336, 48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn8985(m, 9299184, 88)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn8985(m, 9299385, 20)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn8985(m, 9299406, 31)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn8985(m, 9298666, 67)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn8985(m, 8388850, 140)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn8985(m, 9299603, 341)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn7595(m, 9329677, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 9210329
	Fn7595(m, 9139659, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn8985(m, 9154587, 59)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn8985(m, 9329754, 8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn8985(m, 9336261, 27)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn7702(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn9551(m, h, w)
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
	n = Fn9551(m, i, x)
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
	Fn9525(m, A, C, 0, D, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	ad = Fn27843(m, b)
	a = m.M
	ae = Fn27843(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_div(ad, ae)
	return
e:
	Fn9533(m, 2, 9211844, 0)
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
	ac = Fn27843(m, b)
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
	ab = Fn27846(m, b)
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
	Fn9524(m, v, 2)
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
func Fn7830(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn9485(m, f&-8+24)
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
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	k = z
	goto c
j:
	return 0
k:
	base.MemoryCopy(m, u, c, f)
	goto l
}
func Fn7860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, p, q, r, c, s, t, G, d, u, v, g, h, w, x int32
	var y, z, A, H, I, b, i, j, B, k, J, K, L, N, C, O int32
	var e, P, f, D, E, l, F int32
	if l3 != 0 {
		goto c
	}
	F = l0
d:
	return F
c:
	if uint32(l2) < uint32(l3) {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[89]))))
	p = base.I32_extend8_s(o)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[90]))))
	r = base.I32_extend8_s(q)
	c = Fn27941(m, l0, r, l2)
	a = m.M
	if q != o {
		goto e
	}
	d = 0
f:
	if uint32(c) < uint32(d) {
		goto g
	}
	u = d
h:
	if c != 0 {
		goto i
	}
	v = d
j:
	if d != 0 {
		goto k
	}
	g = c
l:
	if l3 == 1 {
		goto m
	}
	if g == 0 {
		goto a
	}
	h = l0 + l2 - l3
	if uint32(h) < uint32(g) {
		goto a
	}
	w = 1
	x = l1 + w
	y = x + l3 - 2
	z = l3 - w
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[90]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[89]))))
	b = g
	i = d
	j = c
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+z))))
	if base.B2i32(B != H)&base.B2i32(B != I) != 0 {
		goto b
	}
	if uint32(y) <= uint32(x) {
		goto o
	}
	k = 1
p:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[90]))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k+b))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[90]))))
	if K != N {
		goto b
	}
	C = k + 1
	if uint32(l1+C) < uint32(y) {
		k = C
		goto p
	}
	return b
a:
	F = 0
	goto d
e:
	if c != 0 {
		goto q
	}
	s = l2
r:
	if l3 == 1 {
		goto s
	}
	t = l2
t:
	G = Fn27941(m, l0, p, t)
	a = m.M
	d = G
	goto f
q:
	s = c - l0
	goto r
s:
	t = s
	goto t
g:
	u = c
	goto h
i:
	v = u
	goto j
k:
	g = v
	goto l
m:
	return g
b:
	if b == j {
		goto u
	}
	e = j
v:
	if b == i {
		goto w
	}
	f = i
x:
	if uint32(e) < uint32(f) {
		goto y
	}
	D = f
z:
	if e != 0 {
		goto A
	}
	E = f
B:
	if f != 0 {
		goto C
	}
	l = e
D:
	if l == 0 {
		goto a
	}
	if uint32(l) <= uint32(h) {
		b = l
		i = f
		j = e
		goto n
	}
	goto a
o:
	return b
u:
	O = Fn27941(m, j+1, r, h-b)
	a = m.M
	e = O
	goto v
w:
	P = Fn27941(m, i+1, p, h-b)
	a = m.M
	f = P
	goto x
y:
	D = e
	goto z
A:
	E = D
	goto B
C:
	l = E
	goto D
}
func Fn7868(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	v = Fn9554(m, u, 1)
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
	Fn9530(m, 1, 4, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	F = b + 16
	G = l2
i:
	Fn11796(m, F)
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
	x = Fn9554(m, b, 2)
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
	Fn9530(m, 2, 4, b)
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
	Fn11796(m, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, t, e, u, v, f, w, g, h, i, x, y, j, z, k int32
	var l, A, n, B, C, D, E, F, o, c, p, G, H, I, q, J int32
	var r, K, L, d int32
	s = m.G0
	b = s - 80
	m.G0 = b
	t = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if t != 0 {
		goto d
	}
	e = l1 + 8
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	f = Fn11250(m, v+44, 8722341, 4)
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
	x = Fn8007(m, l0, e, b+12, i)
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
	Fn10032(m, w, l, A, b - -64, 3, b+16, n, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if C == 0 {
		goto h
	}
	D = Fn11659(m, b - -64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11796(m, b - -64)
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
	Fn9646(m, G, p, c+16, H)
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
	Fn9438(m, c)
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
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn8204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3580(m, 0, l0, d+8, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, _consts[97]))
	if w != 0 {
		goto f
	}
	if e != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	c = J
a:
	m.G0 = d + 16
	return c
d:
	Fn3580(m, 25632496, l0, d+8, l2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = 25632496
		k = 0
		*(*int32)(unsafe.Add(a, _consts[92])) = k
		*(*uint16)(unsafe.Add(a, _consts[93])) = uint16(k)
		l = *(*int32)(unsafe.Add(a, _consts[94]))
		*(*int32)(unsafe.Add(a, _consts[95])) = l
		*(*int32)(unsafe.Add(a, _consts[96])) = l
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
	Fn9438(m, e)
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
	i = Fn9490(m, b, 1, f, 24)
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
	g = Fn9485(m, f&-8+24)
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
func Fn8938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bq, b, c, br, W, X, Y, n, A, o, B, C, f, Z, bs, bt int32
	var aa, p, q, D, ab, E, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var F, am, G, an, ao, ap, aq, bu, ar, g, as, at, au, bv, bw, d int32
	var bx, av, aw, ax, r, H, s, I, J, h, ay, by, bz, az, t, u int32
	var K, aA, L, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, N, aL, O int32
	var aM, aN, aO, aP, bA, aQ, i, aR, aS, aT, bB, bC, e, bD, aU, aV int32
	var aW, v, P, w, Q, R, j, aX, bE, bF, aY, x, y, S, aZ, T int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, U, ba, V, bb, bc, bd int32
	var be, bG, bf, k, bg, bH, bI, bJ, l, bK, bh, bi, bL, bj, z, bM int32
	var bN, bO, bk, bl, bP, bQ, bm, bn, bR, bS, bT, bU, bV int32
	var bo, bW, bX, bp, bY int64
	_, _, _, _ = bK, bP, bR, bU
	bq = m.G0
	b = bq - 4288
	m.G0 = b
	switch l0 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	case 5:
		goto o
	}
b:
	m.G0 = b + 4288
	return
o:
	bJ = m.G0
	l = bJ - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	bo = 1000000000
	bK = Fn27713(m, 0, bo, l+8)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(l)+8))
	bX = base.I64_div_u_s(bW, bo)
	if b+4232 != 0 {
		goto p
	}
q:
	m.G0 = l + 16
	bh = b + 4240
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	if 18310926899920143615 <= uint64(bp-67908586878892801) {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[99])) = 61
	bj = 0
t:
	z = Fn27781(m, bj, b+4176)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if z != 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, _consts[100]))
	if bm != 0 {
		goto v
	}
	bn = 9225772
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	bR = Fn9111(m, b+80, 4096, 9345730, b+48)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
x:
	bT = *(*int32)(unsafe.Add(a, _consts[101]))
	bU = Fn27904(m, b+80, bT)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
n:
	e = Fn9494(m, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aU = 0
	if e == aU {
		goto y
	}
	aV = -4
	aW = aV - e
	v = aU
	P = e + 3
	w = e + 4
	Q = aV
	R = aW
z:
	j = e + v
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aX != 58 {
		goto A
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if bE != 47 {
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if bF != 47 {
		goto c
	}
	aY = j + 3
	x = P
	y = 0
B:
	S = j + y
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(S+3))))
	if aZ == 0 {
		goto d
	}
	if aZ == 64 {
		goto C
	}
	bf = 1
	x = x + bf
	y = y + bf
	goto B
m:
	d = Fn9494(m, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	av = 0
	if d == av {
		goto D
	}
	aw = -4
	ax = aw - d
	r = av
	H = d + 3
	s = d + 4
	I = aw
	J = ax
E:
	h = d + r
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ay != 58 {
		goto F
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if by != 47 {
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if bz != 47 {
		goto e
	}
	az = h + 3
	t = H
	u = 0
G:
	K = h + u
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(K+3))))
	if aA == 0 {
		goto f
	}
	if aA == 64 {
		goto H
	}
	aQ = 1
	t = t + aQ
	u = u + aQ
	goto G
l:
	c = Fn9494(m, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	W = 0
	if c == W {
		goto I
	}
	X = -4
	Y = X - c
	n = W
	A = c + 3
	o = c + 4
	B = X
	C = Y
J:
	f = c + n
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if Z != 58 {
		goto K
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if bs != 47 {
		goto g
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if bt != 47 {
		goto g
	}
	aa = f + 3
	p = A
	q = 0
L:
	D = f + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D+3))))
	if ab == 0 {
		goto h
	}
	if ab == 64 {
		goto M
	}
	ar = 1
	p = p + ar
	q = q + ar
	goto L
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = *(*int32)(unsafe.Add(a, _consts[102]))
	if at != 0 {
		goto N
	}
	au = 9355702
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	Fn8924(m, 8850515, 2, 9256586, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
I:
	as = 9355702
	goto i
g:
	g = 1
	n = n + g
	A = A + g
	o = o + g
	B = B - g
	C = C - g
	goto J
h:
	as = c
	goto i
K:
	if Z == 0 {
		goto h
	}
	goto g
M:
	if 4 <= uint32(q+3) {
		goto P
	}
	ak = 64
	al = aa
Q:
	F = D + 4
	am = ak
	G = al
R:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(am)
	an = 1
	ao = G + an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ap != 0 {
		F = F + an
		am = ap
		G = ao
		goto R
	}
	aq = ao
S:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bu)
	goto h
P:
	if uint32(p) < uint32(o) {
		goto T
	}
	E = p
U:
	ac = E + Y - n
	if 2 <= uint32(ac) {
		goto V
	}
	ad = ac
W:
	ae = ad + 1
	if ae != 0 {
		goto X
	}
Y:
	af = 2
	ag = E + C
	if uint32(af) <= uint32(ag) {
		goto Z
	}
	ah = ag
aa:
	ai = c + ah - B
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D+3))))
	if aj == 0 {
		aq = ai
		goto S
	}
	ak = aj
	al = ai
	goto Q
T:
	E = o
	goto U
V:
	ad = 2
	goto W
X:
	base.MemoryFill(m, aa, int32(46), ae)
	goto Y
Z:
	ah = af
	goto aa
N:
	au = at
	goto O
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int32)(unsafe.Add(a, _consts[102]))
	if aS != 0 {
		goto ab
	}
	aT = 9355702
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	Fn11869(m, 0, 9256640, b+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
D:
	aR = 9355702
	goto j
e:
	i = 1
	r = r + i
	H = H + i
	s = s + i
	I = I - i
	J = J - i
	goto E
f:
	aR = d
	goto j
F:
	if ay == 0 {
		goto f
	}
	goto e
H:
	if 4 <= uint32(u+3) {
		goto ad
	}
	aJ = 64
	aK = az
ae:
	N = K + 4
	aL = aJ
	O = aK
af:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aL)
	aM = 1
	aN = O + aM
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aO != 0 {
		N = N + aM
		aL = aO
		O = aN
		goto af
	}
	aP = aN
ag:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(bA)
	goto f
ad:
	if uint32(t) < uint32(s) {
		goto ah
	}
	L = t
ai:
	aB = L + ax - r
	if 2 <= uint32(aB) {
		goto aj
	}
	aC = aB
ak:
	aD = aC + 1
	if aD != 0 {
		goto al
	}
am:
	aE = 2
	aF = L + J
	if uint32(aE) <= uint32(aF) {
		goto an
	}
	aG = aF
ao:
	aH = d + aG - I
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(K+3))))
	if aI == 0 {
		aP = aH
		goto ag
	}
	aJ = aI
	aK = aH
	goto ae
ah:
	L = s
	goto ai
aj:
	aC = 2
	goto ak
al:
	base.MemoryFill(m, az, int32(46), aD)
	goto am
an:
	aG = aE
	goto ao
ab:
	aT = aS
	goto ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg
	Fn8924(m, 0, 2, 8752265, b+32)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn9438(m, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
y:
	bg = 9355702
	goto k
c:
	k = 1
	v = v + k
	P = P + k
	w = w + k
	Q = Q - k
	R = R - k
	goto z
d:
	bg = e
	goto k
A:
	if aX == 0 {
		goto d
	}
	goto c
C:
	if 4 <= uint32(y+3) {
		goto ap
	}
	a8 = 64
	a9 = aY
aq:
	U = S + 4
	ba = a8
	V = a9
ar:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ba)
	bb = 1
	bc = V + bb
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bd != 0 {
		U = U + bb
		ba = bd
		V = bc
		goto ar
	}
	be = bc
as:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(bG)
	goto d
ap:
	if uint32(x) < uint32(w) {
		goto at
	}
	T = x
au:
	a0 = T + aW - v
	if 2 <= uint32(a0) {
		goto av
	}
	a1 = a0
aw:
	a2 = a1 + 1
	if a2 != 0 {
		goto ax
	}
ay:
	a3 = 2
	a4 = T + R
	if uint32(a3) <= uint32(a4) {
		goto az
	}
	a5 = a4
aA:
	a6 = e + a5 - Q
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(S+3))))
	if a7 == 0 {
		be = a6
		goto as
	}
	a8 = a7
	a9 = a6
	goto aq
at:
	T = w
	goto au
av:
	a1 = 2
	goto aw
ax:
	base.MemoryFill(m, aY, int32(46), a2)
	goto ay
az:
	a5 = a3
	goto aA
p:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = bX
	goto q
r:
	bi = 0
	Fn27785(m, b+4272, b+4276, bi, b+4280)
	a = m.M
	bY = int64(*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))))
	bL = Fn27782(m, bp+bY, bh)
	a = m.M
	if bi <= bL {
		bj = bh
		goto t
	}
	goto s
u:
	bN = Fn27955(m, z)
	a = m.M
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(bN+z-1))) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	bk = *(*int32)(unsafe.Add(a, _consts[100]))
	if bk != 0 {
		goto aB
	}
	bl = 9225772
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	bP = Fn9111(m, b+80, 4096, 9345709, b - -64)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto x
aB:
	bl = bk
	goto aC
v:
	bn = bm
	goto w
}
func Fn9091(m *base.Module) {
	a := m.M
	var n, b, o, g, c, h, p, q, r, s, i, e, j, d, t, u int32
	var v, w, x, y, z, A, B, C, k, D, f, E, F, G, l, H int32
	var I int32
	var J, K int64
	_, _, _ = v, B, H
	n = m.G0
	b = n - 16416
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if o&1 != 0 {
		goto g
	}
	g = 300
h:
	c = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	if c <= 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[106]))
	if h <= c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn8924(m, 0, 2, 8541511, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	m.G0 = b + 16416
	return
c:
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	r = Fn9179(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = r
	i = *(*int32)(unsafe.Add(a, _consts[109]))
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
	v = 25634432
	J = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, _consts[110])) = J + base.I64_extend_i32_u(d)
	if uint32(d) <= 16383 {
		goto k
	}
l:
	x = *(*int32)(unsafe.Add(a, _consts[108]))
	y = Fn9240(m, x, b+32, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == d {
		f = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[108]))
	B = Fn9250(m, A, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	Fn8924(m, k, 2, 8933371, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	G = *(*int32)(unsafe.Add(a, _consts[108]))
	l = 0
	H = Fn9248(m, G, l, l)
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
	K = *(*int64)(unsafe.Add(a, _consts[110]))
	if K <= base.I64_extend_i32_u(c) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn8924(m, 0, 2, 8541265, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
j:
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(u)
	f = 0
	goto b
k:
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(w)
	goto l
f:
	if uint32(f) <= 16383 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[109]))
	e = F
	goto i
}
func Fn9299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, h, o, p, d, e, q, i, r, c, s, t, u, v, w int32
	var x, y, j, z, g, A, B, C, D, E, k, F, G, l, H, f int32
	n = m.G0
	b = n - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9297(m, h, l4, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if p == 0 {
		goto d
	}
	d = Fn27955(m, l1)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto e
	}
f:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	c = Fn9460(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 8386112020011577973
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = Fn10034(m, u, c, b - -64, 2, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	g = -1
	Fn11796(m, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if v == -1 {
		goto g
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if k != 7 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9291(m, F, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
i:
	Fn11796(m, b - -64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = l
b:
	m.G0 = b + 80
	return f
a:
	return 0
d:
	f = -1
	goto b
e:
	base.MemoryCopy(m, i, l1, d)
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 16
	Fn9215(m, l0, l4, 8, 2, 1, 39, 9288868, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = g
	goto b
h:
	if k != 0 {
		l = g
		goto i
	}
	f = g
	goto b
}
func Fn9304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, g, n, o, d, e, p, h, q, c, r, s, t, u, v int32
	var w, x, y, z, i, A, B, C, D, E, F, j, f, G, k int32
	l = m.G0
	b = l - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9297(m, g, l3, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if o == 0 {
		goto d
	}
	d = Fn27955(m, l1)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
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
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	c = Fn9459(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	u = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = Fn10034(m, v, c, b - -64, 2, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	i = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	Fn11796(m, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if w == -1 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if j&254 != 2 {
		f = 0
		goto c
	}
	f = base.B2i32(j == 3)
c:
	Fn11796(m, b - -64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = f
h:
	m.G0 = b + 80
	return k
a:
	return 0
d:
	k = 0
	goto h
e:
	base.MemoryCopy(m, h, l1, d)
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 16
	Fn9215(m, l0, l3, 8, 2, 1, 39, 9288901, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	goto c
}
func Fn9875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = Fn11633(m, l2, 0)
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
	Fn11642(m, l0)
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
	v = Fn11646(m, l2)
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
	E = Fn11645(m, l2)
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
	p = Fn11659(m, l2)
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
func Fn9898(m *base.Module) {
	a := m.M
	var ac, b, e, ad, h, ae, y, z, A, af, B, C, g, ag, d, D int32
	var ah, E, c, F, G, H, i, j, I, ai, J, aj, K, k, L, l int32
	var ak, n, N, O, o, p, P, al, Q, am, R, q, S, r, an, T int32
	var U, V, s, t, W, ao, X, ap, Y, u, Z, v, aa, aq, ar, as int32
	var ab, at, w, x, au int32
	var f int64
	ac = m.G0
	b = ac - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[114]))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ad != 0 {
		goto i
	}
	Fn11865(m, 64, 8652414, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h&8192 == 0 {
		w = e
		x = h
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f = *(*int64)(unsafe.Add(a, uint32(ae-16)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	y = base.I32_wrap_i64(int64(uint64(f) >> 32))
	if y&256 != 0 {
		w = e
		x = h
		goto b
	}
	if y&4194304 != 0 {
		goto j
	}
	B = b + 16
	C = b + 24
k:
	g = B
l:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	if ag&1 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, _consts[115]))
	E = *(*int32)(unsafe.Add(a, uint32(ah)+256))
	c = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if D == c {
		goto m
	}
	n = D
n:
	if n == 8 {
		goto o
	}
	T = n
p:
	if T != 9 {
		goto d
	}
	U = d + 16
	V = 8587310
	if U == V {
		goto q
	}
	s = U
	t = V
	W = 9
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[90]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[90]))))
	if X == Y {
		goto s
	}
	v = X - Y
e:
	if v == 0 {
		goto c
	}
d:
	aa = g + 8
	if uint32(aa) < uint32(C) {
		g = aa
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	aq = Fn9847(m, b+8, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	Fn11865(m, 64, 8682886, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = x | 16777216
	m.G0 = b + 32
	return
j:
	z = base.I32_wrap_i64(f)
	A = z + 4
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	B = A
	C = A + af<<3
	goto k
c:
	ab = *(*int32)(unsafe.Add(a, _consts[114]))
	at = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	w = ab
	x = at
	goto b
m:
	F = 16
	G = d + F
	H = E + F
	if G == H {
		goto t
	}
	if c == 0 {
		goto f
	}
	i = G
	j = H
	I = c
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[90]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[90]))))
	if J == K {
		goto v
	}
	l = J - K
g:
	if l == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = ak
	goto n
t:
	l = 0
	goto g
f:
	l = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto g
v:
	k = 1
	L = I - k
	if L != 0 {
		i = i + k
		j = j + k
		I = L
		goto u
	}
	goto f
o:
	N = d + 16
	O = 8586475
	if N == O {
		goto w
	}
	o = N
	p = O
	P = 8
x:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[90]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[90]))))
	if Q == R {
		goto y
	}
	r = Q - R
h:
	if r == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = an
	goto p
w:
	r = 0
	goto h
z:
	r = 0
	goto h
y:
	q = 1
	S = P - q
	if S != 0 {
		o = o + q
		p = p + q
		P = S
		goto x
	}
	goto z
q:
	v = 0
	goto e
A:
	v = 0
	goto e
s:
	u = 1
	Z = W - u
	if Z != 0 {
		s = s + u
		t = t + u
		W = Z
		goto r
	}
	goto A
a:
	return
}
func Fn9919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, i, g, j, k, l, n, d, o, p, q, r, s, t, e int32
	var u, v, w, x, y, f, z, A, B, C, D, E, F, b, G int32
	var H, I, J, K, L, N int64
	_, _ = v, A
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(i) < uint32(c) {
		goto d
	}
	Fn9876(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch g - 512 {
	case 0:
		goto e
	case 1, 2:
		goto f
	case 3:
		goto g
	case 4:
		goto c
	case 5:
		goto h
	default:
	}
	switch g - 256 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
c:
	C = *(*int32)(unsafe.Add(a, _consts[117]))
	D = Fn9913(m, l0, l1, l2, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn9905(m, C, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	b = D
a:
	m.G0 = c + 32
	return b
h:
	x = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= x {
		goto c
	}
	Fn9926(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	f = 0
	switch l2 {
	case 0, 3:
		b = f
		goto a
	default:
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 1 {
		b = f
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = N
	A = Fn9860(m, l0, 31, c+8, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = f
	goto a
j:
	s = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= s {
		goto c
	}
	Fn9925(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = 0
	switch l2 {
	case 0, 3:
		b = e
		goto a
	default:
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u != 1 {
		b = e
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	v = Fn9860(m, l0, 31, c+8, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = e
	goto a
g:
	q = Fn9912(m, l0, l1, l2, l3, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
	goto a
f:
	d = Fn9911(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if l3 == 0 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p | 1
	b = d
	goto a
e:
	l = Fn9909(m, l0, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = l
	goto a
i:
	j = Fn9924(m, l0, l1, l2, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		b = j
		goto a
	}
b:
	return 0
}
func Fn9961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ae = Fn9565(m, l1)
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
	ah = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn11873(m, 9034218, b+16)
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
	aD = *(*int32)(unsafe.Add(a, _consts[59]))
	T = *(*int32)(unsafe.Add(a, uint32(aD+S)))
	if T != 0 {
		goto w
	}
x:
	aE = Fn9563(m, l1)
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
	aL = Fn27942(m, k+16, d+16, Y)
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
	aw = Fn27942(m, h+16, l3+16, O)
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
	ar = Fn11765(m, l3)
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
	Fn11873(m, 9034173, b)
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
	aG = Fn11765(m, d)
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
	aO = Fn10028(m, l, aN)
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
func Fn9993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, K, f, p, L, b, g, q, r, N, O, c, s, P, h, t int32
	var i, Q, j, R, S, u, T, v, w, x, U, V, d, k, y, l int32
	var W, n, X, Y, z, Z, e, A, B, C, D, o, aa, ab, ac, E int32
	var ad, F, G, ae, af, ag, H, I int32
	_, _, _ = R, X, ab
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if J != 7 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if p != 0 {
		goto c
	}
d:
	return
b:
	Fn11863(m, 2, 8413887, 0)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return
	}
a:
	return
c:
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = L
	g = 1
	q = 0
	r = p
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N&4 != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = O
	s = b + 24
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if P != 0 {
		goto h
	}
	H = g
i:
	I = r - 1
	if I != 0 {
		b = s
		g = H
		q = c
		r = I
		goto e
	}
	goto d
f:
	c = q
	s = b + 16
	goto g
h:
	if g&1 == 0 {
		goto j
	}
k:
	if c != 0 {
		goto l
	}
m:
	Fn9994(m, b, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = 0
	goto i
j:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = t + 2
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(i) < uint32(Q) {
		v = h
		w = i
		x = t
		goto o
	}
	j = i
p:
	R = Fn11736(m, l1, j, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = u
	w = j
	x = T
o:
	U = 8236
	*(*uint16)(unsafe.Add(a, uint32(v+x)+16)) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = w
	goto k
n:
	j = 2
	goto p
l:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != 0 {
		goto q
	}
	n = d
r:
	X = Fn11736(m, l1, n, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)+12))
	e = n
	A = z
	B = Z
s:
	if d != 0 {
		goto t
	}
u:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = e
	o = e + 2
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aa) <= uint32(o) {
		goto v
	}
	F = D
	G = e
w:
	ae = 8250
	*(*uint16)(unsafe.Add(a, uint32(G+F)+16)) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = o
	goto m
q:
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = y + d
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(l) < uint32(W) {
		e = l
		A = k
		B = y
		goto s
	}
	n = l
	goto r
t:
	C = 16
	base.MemoryCopy(m, A+B+C, c+C, d)
	goto u
v:
	ab = Fn11736(m, l1, o, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = E
	G = ad
	goto w
}
func Fn10034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, b, s, f, g, t, u, h, v, d, w, x, e, y, z, c int32
	var A, i, j, B, C, D, k, l, E, n, o, F, p, G, H, I int32
	var q int32
	r = m.G0
	b = r - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s&64 != 0 {
		goto f
	}
	f = 262
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	g = 0
	t = Fn9626(m, b+40, l0, 2, g, b+20, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if v&4 == 0 {
		c = h
		goto b
	}
	d = Fn9469(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, d, x, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 != 0 {
		c = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	c = d
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l3
	if l2 != 0 {
		goto i
	}
	j = b + 128
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	B = Fn10030(m, b+80, b+60)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != -1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[61]))
	if D != 0 {
		goto c
	}
	k = 9355702
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto k
	}
	n = k
	o = k
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	p = 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F + p
	Fn11865(m, p, 8558668, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = 6
	goto g
d:
	m.G0 = b + 144
	return q
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	q = -1
	goto d
i:
	j = l2
	goto j
c:
	if l2 == 0 {
		goto m
	}
e:
	Fn9622(m, b+20)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	goto d
k:
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = E + 16
	o = 9158084
	goto l
m:
	Fn11796(m, b+128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn10498(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn9460(m)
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
	Fn10091(m, l0)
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
func Fn10638(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn11646(m, h)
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
	Fn9438(m, c)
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
	Fn11795(m, R)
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
	I = *(*int32)(unsafe.Add(a, _consts[61]))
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
	Fn9481(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, d, I, h, o, p, q, r, J, e, K, L, N, O, P, s int32
	var t, Q, u, v, R, S, T, w, b, U, V, x, i, y, W, z int32
	var X, Y, Z, aa, c, A, ab, f, ac, B, C, j, k, D, l, E int32
	var F, n, ad, ae, af, ag, ah, ai, aj, G, ak, g int32
	H = m.G0
	d = H - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + I
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if o == 8 {
		x = h
		goto e
	}
	if o == 10 {
		goto i
	}
	e = h
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L != 0 {
		goto f
	}
	Fn10091(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[61]))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = P
c:
	m.G0 = d + 32
	return g
e:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	W = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if z == 0 {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(y)+196))
	if c == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A&1 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == ac {
		goto d
	}
	if A&4 == 0 {
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11573(m, c, ad, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ag
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = 8
	r = p + q
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if J == q {
		x = r
		goto e
	}
	e = r
	goto j
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if s == 10 {
		goto n
	}
	u = e
	v = s
o:
	switch v&255 - 2 {
	case 0:
		goto p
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
	case 6:
		goto v
	case 7:
		goto w
	case 8, 9, 13, 15:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	case 12:
		goto A
	case 14:
		goto B
	case 16:
		goto C
	case 17:
		goto D
	default:
		w = 8710061
	}
E:
	b = w
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11871(m, 8679079, d)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = V
		goto c
	}
b:
	return 0
C:
	w = 8704188
	goto E
q:
	b = 8779819
	goto a
p:
	b = 8799752
	goto a
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b = 8493834
	goto a
B:
	b = 8894789
	goto a
A:
	b = 8890053
	goto a
u:
	b = 8414624
	goto a
z:
	b = 8837936
	goto a
y:
	b = 8838188
	goto a
w:
	b = 8868385
	goto a
t:
	b = 8757634
	goto a
s:
	b = 8493975
	goto a
r:
	b = 8459706
	goto a
v:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b = T + 16
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	v = Q
	goto o
k:
	X = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	Fn11869(m, 0, 9033107, d+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aa
	goto c
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = m.T0[z].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	G = l0 + ah
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ak + 28
	goto c
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B != 0 {
		goto F
	}
	C = c
G:
	j = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if j != 0 {
		goto H
	}
I:
	if f == 0 {
		goto J
	}
	l = f
K:
	E = base.B2i32(j == l)
	if E == 0 {
		goto L
	}
g:
	n = E
h:
	if n != 0 {
		goto d
	}
	goto m
F:
	C = B
	goto G
H:
	k = j
M:
	if f == k {
		goto N
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if D != 0 {
		k = D
		goto M
	}
	goto I
N:
	n = 1
	goto h
J:
	n = 0
	goto h
L:
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if F != 0 {
		l = F
		goto K
	}
	goto g
	goto g
}
func Fn10821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, f, F, G, g, o, H, b, h, p, I, q, i, r, c int32
	var d, J, s, K, L, t, j, u, k, e, v, N, O, l, P, Q int32
	var R, S, w, x, T, U, y, z, V, W, X, Y, A, Z, aa, B int32
	var C, ab, ac, ad, ae, n int32
	_, _ = T, Z
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(D+E)))
	if f != 0 {
		goto h
	}
i:
	g = -1
	o = *(*int32)(unsafe.Add(a, _consts[118]))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(H)))
	h = *(*int32)(unsafe.Add(a, uint32(o)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h+(p|I)<<2)))
	if q == g {
		goto j
	}
	i = q + h
	r = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if r == b {
		k = i
		goto c
	}
	c = i
	d = r
k:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if J != p {
		goto a
	}
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != K {
		goto a
	}
	L = Fn27942(m, d+16, b+16, s)
	a = m.M
	if L == 0 {
		k = c
		goto c
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == -1 {
		goto l
	}
	j = t + h
	u = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if u != b {
		c = j
		d = u
		goto k
	}
	k = j
c:
	e = k
d:
	if e == 0 {
		l = g
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v == 0 {
		l = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = v
	l = 0
e:
	if l == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, _consts[118]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(P+Q))) = S<<(uint(w)%32) | w
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x != 34 {
		goto n
	}
	return l1 + 56
b:
	return n
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A != 34 {
		goto o
	}
	Z = 25491588
	aa = *(*int32)(unsafe.Add(a, _consts[119]))
	B = aa - 1
	*(*int32)(unsafe.Add(a, _consts[119])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto p
	}
q:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if ab != 1 {
		n = C
		goto b
	}
	ac = Fn10119(m, l0, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto g
	}
	return ac
h:
	if f&1 == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[118]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if G == int32(uint32(f)>>1) {
		goto m
	}
	goto i
j:
	e = 0
	goto d
l:
	e = 0
	goto d
n:
	if x != 18 {
		Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 2
		return l1 + 28
	}
	T = 25491588
	U = *(*int32)(unsafe.Add(a, _consts[119]))
	y = U - 1
	*(*int32)(unsafe.Add(a, _consts[119])) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if y == 0 {
		goto r
	}
s:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if V != 1 {
		n = z
		goto b
	}
	W = Fn10119(m, l0, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto g
	}
	return W
r:
	*(*int32)(unsafe.Add(a, _consts[119])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
g:
	return 0
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ae)+8)) = 3
	n = l1 + 28
	goto b
o:
	if A != 18 {
		goto t
	}
	return l1 + 56
p:
	*(*int32)(unsafe.Add(a, _consts[119])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
}
func Fn10974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, e, j, k, C, D, E, l, F, n, o, p, q, G, b, r int32
	var c, s, H, I, J, t, K, f, L, N, O, P, Q, g, R, S int32
	var h, T, U, u, v, w, V, i, x, W, d, X, y, z, A, Y int32
	var Z int64
	B = m.G0
	e = B - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = j & -4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if C != 1 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch D {
	case 0:
		goto h
	case 1:
		goto c
	default:
	}
a:
	p = e + 12
	q = Fn10095(m, p, k, 1, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	b = q
	r = p
j:
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	s = j & 3
	if s == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if H&33554431 == 0 {
		goto d
	}
	Fn10096(m, 0, b, c, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if J&28 == 0 {
		h = b
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[121]))
	if t == 0 {
		goto k
	}
	f = t
l:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f == L {
		goto m
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if N&8 == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	Q = Fn11543(m, P, f)
	a = m.M
	g = Q
f:
	if g != 0 {
		h = b
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if R == 8 {
		goto o
	}
	Fn10064(m, c, 8405026)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
i:
	h = 25636024
e:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T))) = h
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = U
	A = 12
p:
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = A
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return Y + 28
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u&65280 == 0 {
		d = b
		goto g
	}
	if u&255 == 10 {
		goto q
	}
	i = b
r:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	d = i
g:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0+y))) = Z
	z = y
	A = X
	goto p
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = F + k
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == 0 {
		goto a
	}
	b = o
	r = n + 8
	goto j
h:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = 1
	if uint32(l) < uint32(E&15-l) {
		goto a
	}
	goto c
b:
	return 0
k:
	K = Fn10026(m)
	a = m.M
	f = K
	goto l
m:
	g = 1
	goto f
n:
	g = 0
	goto f
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = v + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if V == 0 {
		d = w
		goto g
	}
	i = w
	goto r
}
func Fn11261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, q, r, s, t, u, v, w, i, x, y, z, A, d, B, C int32
	var j, e, D, k, E, F, G, H, I, b, J, l, K, L, N, O int32
	var g, n, o, h, p int32
	var c int64
	if l1 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if D&128 != 0 {
		goto e
	}
	if e == 8 {
		goto f
	}
	l = e << 5
	if l2 != 0 {
		goto g
	}
	N = Fn9485(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
h:
	if g != 0 {
		n = g
		goto c
	}
	return -1
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if q&128 != 0 {
		goto i
	}
	if f == 8 {
		goto j
	}
	i = f<<4 | 8
	if l2 != 0 {
		goto k
	}
	z = Fn9485(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	if d == 0 {
		goto l
	}
	B = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = d - C<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(j-8))) = -1
	return 0
i:
	r = Fn9436(m, f<<4|8)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		d = r
		goto b
	}
a:
	return 0
j:
	if l2 != 0 {
		goto m
	}
	v = Fn9469(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto b
m:
	t = Fn9497(m, 136)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto b
k:
	x = Fn9497(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
	goto b
l:
	return -1
c:
	o = 0 - e<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	h = e << 3
	p = n + h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	if h != 0 {
		goto n
	}
o:
	return 0
e:
	k = Fn9436(m, e<<5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		n = k
		goto c
	}
	return -1
f:
	if l2 != 0 {
		goto p
	}
	H = Fn9472(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	b = H
q:
	if b == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	J = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(J)
	c = -1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - -64
	return 0
p:
	F = Fn9497(m, 256)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = F
	goto q
r:
	return -1
g:
	K = Fn9497(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto h
n:
	base.MemoryFill(m, p+o<<2, int32(255), h)
	goto o
}
func Fn11362(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, c, f, o, p, A, B, C, D, E, q, r, F, g, s int32
	var G, h, i, H, t, u, I, J, v, j, k, w, K, L, l, x int32
	var N, O, P, d, y, n, e, Q, R, S int32
	z = m.G0
	b = z - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	o = (c + f) << 2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A == 1 {
		goto e
	}
	D = Fn9486(m, p, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = D
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = q
	if f != 0 {
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J | 262144
	v = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if uint32(c) < uint32(v) {
		goto i
	}
j:
	m.G0 = b + 16
	return
e:
	B = Fn9492(m, p, o)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		q = B
		goto f
	}
a:
	return
g:
	r = f
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	g = r - 1
	s = *(*int32)(unsafe.Add(a, uint32(F+g<<2)))
	if c == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	h = G
	i = c
l:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if s != H {
		goto m
	}
	if i != 0 {
		goto n
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = u + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(I+u<<2))) = s
n:
	if g != 0 {
		r = g
		goto k
	}
	goto h
m:
	t = i - 1
	if t != 0 {
		h = h + 4
		i = t
		goto l
	}
	goto c
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n&2 != 0 {
		goto p
	}
	if n&1 != 0 {
		goto q
	}
	if n&268435456 != 0 {
		goto r
	}
	e = 8514335
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11865(m, 16, 9036103, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	j = c << 2
	k = v
	w = c
s:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if K&1 != 0 {
		d = k
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	l = *(*int32)(unsafe.Add(a, uint32(L+j)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+252))
	if x == 0 {
		d = k
		goto d
	}
	N = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	d = P
d:
	y = w + 1
	if uint32(y) < uint32(d) {
		j = j + 4
		k = d
		w = y
		goto s
	}
	goto j
p:
	e = 8477524
	goto b
q:
	e = 8875169
	goto b
r:
	e = 8692568
	goto b
}
func Fn11535(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, d, x, b, y, z, A, n, i, j, o, B, k, C, g, D int32
	var p, E, q, e, F, r, G, s, c, t, H, f, I, J, K, L int32
	var N, O, P, Q, u, R, v, S, T, U, V, W, h, w int32
	var X int64
	l = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = Fn11256(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if z == 0 {
		goto b
	}
	Fn11264(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n <= 0 {
		goto b
	}
	i = n
	j = l
	o = l
d:
	B = *(*int32)(unsafe.Add(a, uint32(d)+184))
	k = *(*int32)(unsafe.Add(a, uint32(B+j)))
	if k == 0 {
		h = i
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	g = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch D {
	case 0:
		h = i
		goto c
	default:
		e = g
	case 10:
		goto e
	}
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if F != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 1
	c = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int64)(unsafe.Add(a, uint32(e)))
	t = s * 24
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = t + H
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(f))) = X
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K & -17
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 == 0 {
		goto j
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(c)+12))
		Q = Fn11766(m, c+16, P)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = (u | R) << 2
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(v+S)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(U+v))) = t
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h = W
c:
	w = o + 1
	if w < h {
		i = h
		j = j + 4
		o = w
		goto d
	}
b:
	return b
a:
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if E == 1 {
		goto l
	}
	q = g
m:
	e = q
	goto f
l:
	q = p + 8
	goto m
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	goto h
j:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
	goto k
}
func Fn11560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, i, f, j, q, d, r, s, k, t, u, v, l, c, n int32
	var w, x, g, h, o, y, z, A, B, C, D, E, e int32
	var F, G int64
	p = m.G0
	b = p - 32
	m.G0 = b
	i = -1
	switch l2 - 6 {
	case 0:
		goto g
	default:
		e = i
	case 12:
		goto h
	}
b:
	m.G0 = b + 32
	return e
d:
	e = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if j == 0 {
		e = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	d = 0
	Fn10032(m, j, l0, f, b+16, d, d, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = s - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	if k == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u&-1008 != 0 {
		goto e
	}
	Fn11207(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if l == 6 {
		goto c
	}
	if l != 10 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n - 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if o&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = G
	goto d
a:
	return 0
i:
	Fn11591(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
j:
	Fn11796(m, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[61]))
	if C == 0 {
		goto l
	}
f:
	e = -1
	goto b
k:
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn9481(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
l:
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	Fn11869(m, 0, 8782596, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn11929(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, P, b, f, r, s, t, u, i, Q, R, S, T, U, V, W int32
	var X, v, c, w, j, x, Y, y, Z, aa, z, ab, g, ac, ad, A int32
	var ae, d, B, af, ag, ah, k, l, h, ai, aj, C, D, E, ak, F int32
	var al, G, H, n, I, J, e, am, an, ao, ap, aq, ar, as, at, au int32
	var K, L, o, N, O, av, p, aw, ax int32
	var ay int64
	_, _, _, _, _ = S, W, Y, ap, aq
	q = 0
	P = m.G0
	b = P - 4336
	m.G0 = b
	f = q
	r = q
	s = -1
g:
	if s != 1 {
		goto h
	}
	c = f
	w = r
i:
	j = 0
	if w != 0 {
		g = j
		goto c
	}
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(x)
	Y = 25634444
	y = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = y | x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = c
	Z = Fn8943(m, b+4292, b+4112)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = y
	if Z == 0 {
		g = j
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))))
	if z == 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = c
	Fn11796(m, b+4112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = base.B2i32(z == 2)
c:
	*(*int32)(unsafe.Add(a, _consts[65])) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = c
	Fn11761(m, b+4292)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ad == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = c
	A = 0
	ae = m.G0
	d = ae - 160
	m.G0 = d
	B = Fn27732(m, b+16, d+156, 25709128, 25709132, 1)
	a = m.M
	if B == -1 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[126]))
	ag = Fn27730(m, B, af, d+8, 0)
	a = m.M
	if ag == -1 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ah&61440 != 16384 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+156))
	l = Fn27955(m, k)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[126]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ai != 46 {
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if aj != 0 {
		goto e
	}
	C = 1
	D = l + C
	G = D
	H = D
	n = A
	I = C
	J = 0
l:
	e = Fn27977(m, G+J+1)
	a = m.M
	if e == 0 {
		goto m
	}
	am = 47
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(am)
	an = Fn27949(m, e+1, k)
	a = m.M
	if n != 0 {
		goto n
	}
o:
	if I == 0 {
		goto p
	}
q:
	aq = 25525180
	ar = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = e
	as = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if as != 0 {
		goto r
	}
s:
	at = 1
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(at)
b:
	m.G0 = d + 160
j:
	m.G0 = b + 4336
	return g
a:
	au = int32(m.ExcTag)
	ay = int64(m.ExcVals[0])
	m.ExcPending = 0
	if au == 0 {
		goto t
	}
	m.ExcPending = 1
u:
	return 0
h:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = f
	u = b + 16
	i = *(*int32)(unsafe.Add(a, _consts[127]))
	if u == t {
		goto v
	}
	R = Fn27955(m, i)
	a = m.M
	if 4095 < uint32(R+1) {
		goto w
	}
	S = Fn27949(m, u, i)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = f
	T = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	Fn11754(m, b+4292, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = uint8(V)
	W = 25636280
	X = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = b + 4128
	v = b + 12
	if v == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = v
	c = X
	w = 0
	goto i
v:
	Q = Fn27951(m, i)
	a = m.M
	if Q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 48
	goto d
w:
	*(*int32)(unsafe.Add(a, _consts[99])) = 68
	goto d
x:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[99])) = 54
	goto b
e:
	E = l + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	F = base.B2i32(ak != 0)
	al = Fn27955(m, h)
	a = m.M
	G = E + F
	H = E
	n = F
	I = A
	J = al
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[99])) = 48
	goto b
n:
	ao = 47
	*(*uint8)(unsafe.Add(a, uint32(e+H))) = uint8(ao)
	goto o
p:
	ap = Fn27949(m, an+l+n, h)
	a = m.M
	goto q
r:
	Fn27978(m, ar)
	a = m.M
	goto s
t:
	K = int32(ay)
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	N = b + 12
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if O == 0 {
		goto f
	}
	if N == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if av == N {
		goto y
	}
	p = 0
z:
	if p != 0 {
		goto A
	}
	Fn12098(m, o, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	p = O
	goto z
A:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	f = aw
	r = L
	s = p
	goto g
}
func Fn12230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, r, s, t, u, v, e, w, x, f, y, z, g, A, B int32
	var C, D, h, i, j, k, E, F, l, G, H, I, b, J, n, K int32
	var O, P, Q, R, S, T, L, o, p, N, U, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	if l1 == 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = base.I32_rotl(r, int32(15))
	t = r ^ 15104
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 0 {
		goto e
	}
	g = t
	A = s
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = g * 81
	D = 7
	h = 5
	i = base.I32_rotl(C+base.I32_rotl(A+g*9, D)*h, D) * h
	j = i ^ C + base.I32_rotl(i, int32(14))
	k = j ^ i + base.I32_rotl(j, int32(26))
	E = k ^ j + base.I32_rotl(k, h)
	F = E ^ k + base.I32_rotl(E, int32(24))
	l = q - 1
	G = F & l
	H = B + G*20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		d = c
		goto a
	}
	b = H
	J = I
	n = 0
g:
	if J != F|-2147483648 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		goto c
	}
	if l1 != K {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q == 0 {
		goto d
	}
c:
	R = Fn27948(m, K, l1)
	a = m.M
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == 0 {
		goto d
	}
b:
	L = n + (G + 1)
	if L&l != 0 {
		goto h
	}
	o = B
i:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		d = c
		goto a
	}
	N = n + 1
	if uint32(N) <= uint32((L-p)&l) {
		b = o
		J = p
		n = N
		goto g
	}
	d = c
a:
	return d
e:
	v = u
	e = l1 + 1
	w = t
	x = s
j:
	f = (w + v&255) * 9
	y = base.I32_rotl(f+x, int32(7)) * 5
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if z != 0 {
		v = z
		e = e + 1
		w = f
		x = y
		goto j
	}
	g = f
	A = y
	goto f
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = U
	goto a
d:
	goto k
h:
	o = b + 20
	goto i
}
func Fn12648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, G, e, f, H, v, c, w, g, x, y, j, z, A, I, k int32
	var B, l, J, n, C, h, i, o, p, q, D, K, E, r, s, t int32
	var F, L, u, N, b int32
	d = 0
	G = m.G0
	e = G - 16
	m.G0 = e
	if l0 == d {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 0 {
		goto h
	}
	c = 9355702
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != 0 {
		goto j
	}
	g = 9355702
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if x == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z != 0 {
		A = z
		goto b
	}
	b = d
a:
	m.G0 = e + 16
	return b
g:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	Fn12644(m, f, f, 115, f, 9303953, e)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		b = d
		goto a
	}
	return 0
h:
	c = v
	goto i
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = J
m:
	if n <= k {
		b = l
		goto a
	}
	C = n
n:
	h = C - 1
	i = *(*int32)(unsafe.Add(a, uint32(B+h<<2)))
	if i == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if g == o {
		goto e
	}
	if o == 0 {
		goto d
	}
	p = o
	q = g
o:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if D != K {
		goto p
	}
	E = 1
	if D != 0 {
		p = p + E
		q = q + E
		goto o
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if r == c {
		goto q
	}
	if r == 0 {
		goto f
	}
	s = r
	t = c
r:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if F != L {
		goto s
	}
	u = 1
	if F != 0 {
		s = s + u
		t = t + u
		goto r
	}
	b = u
	goto a
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = I
	B = A
	l = 0
	goto c
t:
	if y != 0 {
		A = j
		goto b
	}
	k = d
	B = j
	l = 1
	goto c
j:
	g = w
	goto k
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 0 {
		goto t
	}
	b = base.B2i32(y == 0)
	goto a
u:
	b = l
	goto a
p:
	if k < h {
		C = h
		goto n
	}
	goto u
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	b = base.B2i32(N == 0)
	goto a
d:
	if x != 0 {
		n = h
		goto m
	}
	if i == 0 {
		goto f
	}
	goto e
q:
	b = 1
	goto a
s:
	b = 0
	goto a
}
func Fn12861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, b, o, p, g, h, e, q, r, s, i, t, u, v, w int32
	var x, y, z, j, k, f, A, B, C, l, D, E, c int32
	d = 0
	n = m.G0
	b = n - 208
	m.G0 = b
	base.MemoryFill(m, b+8, d, int32(116))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch o - 2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2, 7:
		goto h
	default:
		c = d
	}
a:
	m.G0 = b + 208
	return c
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch z - 4 {
	case 0, 5:
		goto i
	default:
		c = d
		goto a
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = Fn12861(m, w, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		c = d
		goto a
	}
	goto c
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(v != 3)
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == 3 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto k
	}
	h = 9355701
l:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
d:
	r = Fn12899(m, b+8, l1, b+148)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		c = d
		goto a
	}
	t = Fn12861(m, i, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto c
	}
	c = d
	goto a
j:
	c = 1
	goto a
k:
	h = g
	goto l
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if q != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 124
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto d
b:
	return 0
i:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto n
	}
	k = 9355701
o:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 124
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 9355701
e:
	B = Fn12899(m, b+8, l0, b+148)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if l == 0 {
		c = d
		goto a
	}
	D = Fn12861(m, l, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = D
	goto a
n:
	k = j
	goto o
p:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto e
q:
	c = 1
	goto a
}
func Fn12915(m *base.Module, l0 int32) {
	a := m.M
	var y, z, c, j, A, B, d, k, C, D, l, b, n, o, E, p int32
	var F, e, q, G, H, f, r, I, J, K, L, g, s, N, O, P int32
	var Q, t, h, u, R, S, v, i, w, T, U, x, V, W, X, Y int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto e
	}
	if l0 != 0 {
		goto f
	}
g:
	Y = m.G0
	m.G0 = Y + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	d = j
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[C].(func(*base.Module, int32))(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto h
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if g != 0 {
		goto k
	}
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if t != 0 {
		goto m
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if v != 0 {
		goto o
	}
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if x != 0 {
		goto q
	}
c:
	W = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[W].(func(*base.Module, int32))(m, l0)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto g
	}
a:
	return
i:
	b = l
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if o != 0 {
		goto s
	}
t:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p != 0 {
		goto u
	}
v:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[G].(func(*base.Module, int32))(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	f = q
w:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[I].(func(*base.Module, int32))(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r != 0 {
		f = r
		goto w
	}
d:
	K = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n != 0 {
		b = n
		goto r
	}
	goto j
s:
	Fn13094(m, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto t
u:
	Fn12801(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto v
k:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		goto x
	}
y:
	P = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[P].(func(*base.Module, int32))(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto l
x:
	N = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[N].(func(*base.Module, int32))(m, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto y
m:
	h = t
z:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[R].(func(*base.Module, int32))(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if u != 0 {
		h = u
		goto z
	}
	goto n
o:
	i = v
A:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[T].(func(*base.Module, int32))(m, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w != 0 {
		i = w
		goto A
	}
	goto p
q:
	Fn12801(m, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13142(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 9348320
	e = 0
	X = Fn12213(m, e, e, e, W, e, 25, 1, 3, e, e, e, e, e, 8580213, f+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	b = c
	goto a
c:
	L = *(*int32)(unsafe.Add(a, _consts[134]))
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
	S = Fn12526(m, R, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = Fn12618(m, U, 9006245)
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
	t = Fn13129(m, l0)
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
	u = Fn12618(m, J, 9154849)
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
	r = Fn12586(m, G, q, l0+28)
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 9348211
	d = 0
	P = Fn12213(m, d, d, d, O, d, 25, 2, 3, d, d, d, d, d, 8580213, f)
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
func Fn13220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, t, b, u, v, w, x, y, z, d, A, i, B, C, j, k int32
	var l, D, n, o, p, q, e, f, E, F, g, G, r, H, s, I int32
	var c, J, K, L, N, O int32
	h = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	if l0 == h {
		goto b
	}
	switch l1 {
	case 0:
		goto e
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8503715
	Fn13163(m, l0, 12, 9313814, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d <= 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	switch B - 1 {
	case 0, 8:
		goto h
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8813760
	Fn13163(m, l0, 11, 9313814, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = Fn13214(m, l0, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn13167(m, l0, x)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto d
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8591548
	Fn13163(m, l0, 23, 9313814, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	j = 1
	k = d - j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != j {
		goto i
	}
	n = h
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = l + k<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	e = 9355702
	f = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if f == q {
		c = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E == 0 {
		c = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch G - 1 {
	case 0, 1, 6:
		goto k
	default:
		c = e
	case 17:
		goto l
	}
c:
	J = Fn13194(m, l0, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn13167(m, l0, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, N, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(l+d<<2-8)))
	n = D
	goto j
l:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = I
	goto c
k:
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if H == 32 {
		goto m
	}
	s = r
n:
	c = s
	goto c
m:
	s = 9355702
	goto n
}
func Fn13488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, d, p, h, q, r, s, t, i, u, v, w, x, y, e int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, f, O int32
	var P, Q, g, R, j, k, l, n, b int32
	o = m.G0
	c = o - 32
	m.G0 = c
	d = -1
	if l0 == 0 {
		b = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		b = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q = base.B2i32(h == 1)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = q
	if h == 1 {
		b = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if r == 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if v&2 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	switch w - 1 {
	case 0, 7:
		goto f
	default:
	}
	A = Fn13935(m, l0, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		b = d
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2017)))
	if C&1 == 0 {
		goto c
	}
	D = Fn14208(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	H = Fn13485(m, l0, c+12, 9063)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	Fn13490(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = H
b:
	m.G0 = c + 32
	return b
d:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8987124, 2429, 8716725)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 20, 276, i, i)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = d
		goto b
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	b = 0
	goto b
f:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8987124, 2441, 8716725)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 20, 786689, e, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = e
	goto b
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+48))
	f = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if P != 1 {
		b = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Q != 0 {
		b = f
		goto b
	}
	g = Fn14951(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if g != 0 {
		goto g
	}
	n = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = n
	b = f
	goto b
g:
	j = 2
	if g&-8388608 == 16777216 {
		goto i
	}
	k = 1
j:
	if g < 0 {
		goto k
	}
	l = k
l:
	n = l
	goto h
i:
	k = j
	goto j
k:
	l = j
	goto l
}
func Fn13512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, d, u, v, g, w, x, b, e, h, y, i, z, A, j int32
	var k, B, C, l, D, E, F, G, H, I, f, J, n, o, K, L int32
	var N, O, P, Q, R, S, p, q, T, U, c, V, W, X int32
	var r, Y, Z int64
	_ = V
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	u = *(*int32)(unsafe.Add(a, uint32(d)+584))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+664))
	if v != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if g == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+620))
	if w != 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1952)))
	if x&1 != 0 {
		goto b
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = e & l1
	if h == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if y != 0 {
		goto h
	}
i:
	if e&512 != 0 {
		f = b
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(k)+116))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+40)))
	if C&8 != 0 {
		goto c
	}
	if g == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l < 772 {
		goto c
	}
	if l == 65536 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	if D != 0 {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F != 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2009)))
	if G&64 == 0 {
		f = b
		goto f
	}
c:
	Fn13595(m, b, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	f = I
f:
	J = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if J == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	o = *(*int32)(unsafe.Add(a, uint32(n)+800))
	*(*int32)(unsafe.Add(a, uint32(n)+800)) = o + 1
	if base.B2i32(0 < o) == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	O = *(*int32)(unsafe.Add(a, uint32(N)+56))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, K, L)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	if P != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13588(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
a:
	if e&128 != 0 {
		goto b
	}
	if l1 != h {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	if l1&1 != 0 {
		goto l
	}
	q = 88
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p+q))))
	if T != 255 {
		goto b
	}
	U = m.G0
	c = U - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	r = 1000000000
	V = Fn27713(m, 0, r, c+8)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Z = base.I64_div_u_s(Y, r)
	m.G0 = c + 16
	Fn13607(m, p, Z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
b:
	X = m.G0
	m.G0 = X + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(i)+116))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+40)))
	if A&8 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j < 772 {
		goto a
	}
	if j == 65536 {
		goto a
	}
	goto i
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2011)))
	if E&1 == 0 {
		goto c
	}
	goto k
d:
	return
l:
	q = 76
	goto m
}
func Fn13640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, y, z, b, k, A, B, l, i, C, D, E, n, F, G, H int32
	var I, o, J, K, p, q, L, N, O, g, P, Q, R, r, d, S int32
	var T, U, j, s, V, W, c, t, X, u, Y, Z, aa, v, ab, w int32
	var h, ac, ad, x, e int32
	f = 0
	if l1 != -1 {
		g = l1
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if y != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, uint32(q)+20))
	O = base.I32_div_s(L-N, int32(20))
	g = O
c:
	if uint32(g) <= 8 {
		d = g
		goto a
	}
	return 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(S)+116))
	U = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if U&2|d == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(j)+960))
	if s == 0 {
		e = f
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+968))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[137]))))
	c = V
	t = s
g:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c+8))))
	if W != X {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if Y == 0 {
		e = f
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if Z == 0 {
		h = c
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	v = aa & 255
	if uint32(v) <= 14 {
		goto i
	}
	w = 0
j:
	if w == 0 {
		e = f
		goto b
	}
	h = c
d:
	ac = Fn13641(m, l0, 327691, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto k
	}
	if ac != 0 {
		goto l
	}
	x = 0
m:
	e = x
b:
	return e
n:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+124))
	if R != 0 {
		goto o
	}
	r = 5
p:
	d = r
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if z == 0 {
		goto q
	}
	b = 0
r:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(k)+992))
	if uint32(b) < uint32(A+9) {
		goto s
	}
	l = 0
t:
	i = l
u:
	if i != 0 {
		goto v
	}
w:
	n = b + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if uint32(n) < uint32(F) {
		b = n
		goto r
	}
	return 0
q:
	return 0
x:
	switch b - 4 {
	case 0:
		goto y
	case 1:
		goto n
	default:
		g = b
		goto c
	}
s:
	if !(9 <= uint32(b)) {
		l = b<<3 + 23312672
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+220))
	i = B + b<<3 - 72
	goto u
v:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if D&E != 0 {
		goto x
	}
	goto w
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if H == 32 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	o = *(*int32)(unsafe.Add(a, uint32(I)+20))
	J = *(*int32)(unsafe.Add(a, uint32(o)+124))
	if J != 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if K != 0 {
		goto B
	}
	p = 4
C:
	d = p
	goto a
z:
	d = 4
	goto a
A:
	d = 6
	goto a
B:
	p = 5
	goto C
o:
	r = 6
	goto p
f:
	h = 23324020
	goto d
h:
	u = t - 1
	if u != 0 {
		c = c + 60
		t = u
		goto g
	}
	e = f
	goto b
i:
	ab = *(*int32)(unsafe.Add(a, uint32(j+v<<2)+840))
	w = ab
	goto j
k:
	return 0
l:
	x = h
	goto m
}
func Fn13728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, f, k, l, g, c, u, h, b, v, n, w, x, y, z int32
	var d, o, p, A, B, C, q, D, E, F, G, r, i, H, I, J int32
	var K, e, L, N, O, j, P int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 21 {
		goto g
	}
	n = f
h:
	if 16385 <= uint32(n) {
		goto i
	}
	z = m.G0
	d = z - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = o - 21
	if 3 <= uint32(p) {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	if q != 0 {
		goto k
	}
	r = p
l:
	i = 1
	if uint32(i) < uint32(r) {
		e = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H != 0 {
		e = i
		goto b
	}
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1060, 8877467)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn13731(m, l0, 10, 271)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = d + 16
	j = base.B2i32(e != 0)
c:
	P = m.G0
	m.G0 = P + 32
	return j
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8982545, 289, 8877500)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn13731(m, l0, 10, 443)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	goto c
g:
	if k != 23 {
		goto d
	}
	if f == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = f - 1
	if g == 0 {
		b = g
		goto e
	}
	c = g
m:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+l))))
	if u != 0 {
		b = c
		goto e
	}
	h = c - 1
	if h != 0 {
		c = h
		goto m
	}
	b = h
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v
	n = b
	goto h
i:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8982545, 302, 8877500)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn13731(m, l0, 22, 146)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		j = 0
		goto c
	}
a:
	return 0
j:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1043, 8877467)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn13731(m, l0, 10, 443)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	goto b
k:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(o)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, D, 257, d+15, 1, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = G - 21
	goto l
}
func Fn13845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = Fn13781(m, l0, l1)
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
	p = Fn15111(m, f)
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
	N = Fn15882(m, l1, 21, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto p
	}
f:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1246, 8764071)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 80, 786691, h, h)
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
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1201, 8764071)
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
	Q = Fn15869(m, l1, P, b+12, 2)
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
func Fn14513(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14514(m *base.Module, l0 int64, l1 int32) int32 {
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
func Fn14563(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn16076(m, b+80, 50, v, 0)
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
	c = Fn15034(m, l, b+80, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	d = Fn14229(m, 23371980)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
j:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8986778, 429, 8634645)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 46, 119, n, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = d
b:
	Fn15012(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn14230(m, e)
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
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8986778, 423, 8634645)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 46, 149, g, g)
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
	L = Fn15101(m, c, 9162810)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto o
	}
	O = Fn15101(m, c, 9167800)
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
	Q = Fn14237(m, d, 120, 0, b+72)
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 8685915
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
	V = Fn15027(m, U, b+32)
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
	Fn15012(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = d
	goto k
i:
	F = Fn14237(m, d, 111, 0, c)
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
func Fn14689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, o, p, au, O, av, q, i, P, Q, R, r, S, T, s, t int32
	var U, V, u, v, W, w, x, X, y, z, Y, Z, aa, ab, ac, ad int32
	var ae, af, aw, A, ag, ah, B, ai, C, D, aj, E, F, ak, G, H int32
	var al, am, c, b, ax, ay, az, aA, an, I, aB, J, K, j, ao, L int32
	var e, k, l, f, N, ap, aq, g, aC, d, ar, n, aD, aE, as, aF int32
	var aG, aH, at, aI int32
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	p = o - 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if au&4 != 0 {
		goto e
	}
	if o == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(aw+p<<2)))
	ag = 0
	ah = 16
	B = int32(uint32(A) >> (uint(ah) % 32))
	if B != 0 {
		goto g
	}
	ai = ag
h:
	if B != 0 {
		goto i
	}
	C = A
j:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto k
	}
	aj = 0
l:
	if D != 0 {
		goto m
	}
	E = C
n:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto o
	}
	ak = 0
p:
	if F != 0 {
		goto q
	}
	G = E
r:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto s
	}
	al = 0
t:
	if H != 0 {
		goto u
	}
	am = G
v:
	c = p<<5 | base.B2i32(A != ag) | ai | aj | ak | al + base.B2i32(1 < uint32(am))
c:
	b = Fn15743(m, c+1, 4, 8980684, 467)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if b == 0 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ay <= 0 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	an = aA & 1
y:
	if an == 0 {
		n = h
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if I <= 0 {
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	J = 0
	K = I
	j = I << 5
A:
	ao = K - 1
	L = *(*int32)(unsafe.Add(a, uint32(aB+ao<<2)))
	if L != 0 {
		goto B
	}
	g = J
C:
	if 1 < K {
		J = g
		K = ao
		j = j - 32
		goto A
	}
	if g <= 0 {
		d = g
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 661 < aC {
		n = 0
		goto b
	}
	d = g
d:
	if c < d {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+d<<2))) = -1
	ar = d + 1
	if ar != 0 {
		goto E
	}
	n = ar
b:
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8980684, 472, 8701892)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	as = 0
	Fn14961(m, 3, 106, as, as)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	at = n
F:
	Fn15841(m, b, 8980684, 478)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return at
e:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 0 < O {
		goto G
	}
	ae = h
H:
	if o != 0 {
		goto I
	}
	af = 0
J:
	c = af
	goto c
G:
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = av
	i = p
	P = h
	Q = O
	R = h
K:
	if i != 0 {
		goto L
	}
	r = -1
M:
	S = 0
	T = 16
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	t = int32(uint32(s) >> (uint(T) % 32))
	if t != 0 {
		goto N
	}
	U = S
O:
	V = 0
	if t != 0 {
		goto P
	}
	u = s
Q:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto R
	}
	W = V
S:
	if v != 0 {
		goto T
	}
	w = u
U:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto V
	}
	X = 0
W:
	if x != 0 {
		goto X
	}
	y = w
Y:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto Z
	}
	Y = 0
aa:
	if z != 0 {
		goto ab
	}
	Z = y
ac:
	if i != 0 {
		goto ad
	}
	aa = U | base.B2i32(s != V) | W | X | Y + base.B2i32(1 < uint32(Z))
ae:
	ab = (r^-1)&32 + P + aa
	ac = 1
	ad = Q - ac
	if ad != 0 {
		q = q + 4
		i = i - ac
		P = ab
		Q = ad
		R = r
		goto K
	}
	ae = ab
	goto H
L:
	r = R
	goto M
N:
	U = T
	goto O
P:
	u = t
	goto Q
R:
	W = 8
	goto S
T:
	w = v
	goto U
V:
	X = 4
	goto W
X:
	y = x
	goto Y
Z:
	Y = 2
	goto aa
ab:
	Z = z
	goto ac
ad:
	aa = S
	goto ae
I:
	af = ae
	goto J
f:
	c = 0
	goto c
g:
	ai = ah
	goto h
i:
	C = B
	goto j
k:
	aj = 8
	goto l
m:
	E = D
	goto n
o:
	ak = 4
	goto p
q:
	G = F
	goto r
s:
	al = 2
	goto t
u:
	am = H
	goto v
a:
	return 0
w:
	return 0
E:
	aG = Fn14686(m, l0, l1, l2, b, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	at = aG
	goto F
x:
	an = 0
	goto y
z:
	d = 0
	goto d
B:
	e = J
	k = -2147483648
	l = 32
af:
	if k&L != 0 {
		goto ag
	}
	f = e
ah:
	if L&int32(uint32(k)>>1) != 0 {
		goto ai
	}
	N = f
aj:
	ap = 2
	aq = l - ap
	if aq != 0 {
		e = N
		k = int32(uint32(k) >> (uint(ap) % 32))
		l = aq
		goto af
	}
	g = N
	goto C
ag:
	if e <= c {
		goto ak
	}
al:
	f = e + 1
	goto ah
ak:
	*(*int32)(unsafe.Add(a, uint32(b+e<<2))) = j + l - 33
	goto al
ai:
	if f <= c {
		goto am
	}
an:
	N = f + 1
	goto aj
am:
	*(*int32)(unsafe.Add(a, uint32(b+f<<2))) = j + l - 34
	goto an
D:
	n = d + 1
	goto b
}
func Fn14862(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn14312(m, N)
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
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8981101, 261, 8470453)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 16, 524291, x, x)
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
	Fn14316(m, g)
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
	Fn14317(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = Fn14319(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = Fn14319(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = Fn14319(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = Fn14319(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn14319(m, c)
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
	ah = Fn14344(m, h, z)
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
	ak = Fn14344(m, k, aj)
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
	ao = Fn14392(m, l, h, j, c)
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
	aq = Fn14391(m, i, l, h, j, c)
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
	as = Fn14419(m, l, i, 2)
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
	au = Fn14392(m, i, k, j, c)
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
	aw = Fn14431(m, i, 27)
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
	ay = Fn14385(m, h, l, i, j, c)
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
func Fn14937(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, ag, ah, g, J, ai, aj, t, K, ak, al, am, an, ao, u, e int32
	var i, ap, aq, ar, j, as, at, au, v, av, aw, d, ax, ay, az, aA int32
	var aB, L, N, k, w, aC, x, aD, O, P, aE, Q, aF, l, y, aG int32
	var z, aH, R, S, aI, T, aJ, aK, n, A, aL, B, aM, U, V, aN int32
	var W, C, aO, D, o, p, X, Y, q, E, F, c, b, h, r, Z int32
	var aP, aa, ab, aQ, aR, ac, aS, aT, aU, aV, aW, aX, s, ad, ae, G int32
	var H, I, f, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8 int64
	af = m.G0
	m.G0 = af - 32
	ag = m.G0
	if ag < 0 {
		goto o
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if ah != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	J = Fn14915(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if J == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J)+108))
	t = aj
q:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if K != 0 {
		goto r
	}
s:
	if g == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	u = ao
u:
	if u <= 0 {
		goto b
	}
	e = 0
v:
	i = 0
	if g == i {
		j = i
		goto e
	}
	if e < 0 {
		j = i
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap <= e {
		j = i
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+e<<2)))
	j = ar
e:
	as = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as == at {
		goto w
	}
x:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if a5 != 0 {
		goto b
	}
	if e != u-1 {
		e = e + 1
		goto v
	}
b:
	a6 = m.G0
	m.G0 = a6 + 32
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
p:
	t = 0
	goto q
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	am = m.T0[K].(func(*base.Module, int32, int32) int32)(m, t, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto s
t:
	u = -1
	goto u
w:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = m.T0[au].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if v == 0 {
		goto y
	}
	d = Fn14900(m, l0, v)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if d == 0 {
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aB)))
	if L == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto f
	}
	k = N
	w = L
A:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	x = Fn15801(m, aC)
	a = m.M
	aD = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	O = Fn15801(m, aD)
	a = m.M
	if x != O {
		Q = O
		goto B
	}
	P = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aE != 0 {
		k = k + P
		w = w + P
		goto A
	}
	Q = x
B:
	if x-Q == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = aF
	y = 9060949
C:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	z = Fn15801(m, aG)
	a = m.M
	aH = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	R = Fn15801(m, aH)
	a = m.M
	if z != R {
		T = R
		goto D
	}
	S = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aI != 0 {
		l = l + S
		y = y + S
		goto C
	}
	T = z
D:
	if z-T != 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	n = aK
	A = 9076920
E:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	B = Fn15801(m, aL)
	a = m.M
	aM = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	U = Fn15801(m, aM)
	a = m.M
	if B != U {
		W = U
		goto F
	}
	V = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aN != 0 {
		n = n + V
		A = A + V
		goto E
	}
	W = B
F:
	if B-W != 0 {
		goto g
	}
f:
	C = Fn14916(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if D == 0 {
		goto j
	}
	if C == 0 {
		goto j
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(D)))
	if p <= o {
		goto G
	}
	X = o
	Y = o
	q = o
H:
	E = C + 8 + q*24
	F = X
	c = Y
I:
	b = D + F*24
	h = F
J:
	r = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if r == 2 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP <= q {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if ab < aa {
		G = h
		H = c
		goto l
	}
	if aa != ab {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aQ == aR {
		goto L
	}
	ac = 1
M:
	if ac == r {
		goto N
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if aS&1 != 0 {
		ae = c
		goto m
	}
	f = -1
c:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	if f < 0 {
		goto g
	}
j:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = Fn14903(m, aY, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto O
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a3 + 1
	goto b
y:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(aw)
	goto b
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.T0[ay].(func(*base.Module, int32))(m, v)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(aA)
	goto b
g:
	Fn14901(m, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto x
G:
	f = 0
	goto c
P:
	f = I
	goto c
h:
	goto P
l:
	if G < p {
		X = G
		Y = H
		q = q + 1
		goto H
	}
	I = H
	goto h
Q:
	G = h + 1
	H = ae
	goto l
K:
	Z = h + 1
	if Z < p {
		b = b + 24
		h = Z
		goto J
	}
	I = c
	goto h
m:
	goto Q
k:
	aT = *(*int32)(unsafe.Add(a, uint32(b+12)))
	switch aT {
	case 0:
		goto R
	default:
	case 2:
		goto S
	}
n:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if aX&1 != 0 {
		s = c
		goto i
	}
	f = -1
	goto c
L:
	a7 = *(*int64)(unsafe.Add(a, uint32(b+24)))
	a8 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	ac = base.B2i32(a7 != a8)
	goto M
N:
	ae = c + 1
	goto m
i:
	ad = h + 1
	if ad < p {
		F = ad
		c = s
		goto I
	}
	I = s
	goto h
d:
	s = c + 1
	goto i
R:
	switch r {
	case 0:
		goto T
	case 1:
		goto U
	default:
		goto d
	}
S:
	if r == 1 {
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if aU&1 != 0 {
		s = c
		goto i
	}
	f = -1
	goto c
T:
	aW = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if aW != 2 {
		goto n
	}
	goto d
U:
	aV = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if aV != 2 {
		goto d
	}
	goto n
O:
	Fn14901(m, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(a2)
	goto b
}
func Fn15269(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, F, c, t, u, G, H, I, J, K, r, v, L, s, N, O int32
	var n, o, P, p, Q, R, S, w, T, U, e, V, x, y, d, W int32
	var X, Y, z, l, Z, q, aa, ab, ac, ad, ae, af, ag, ah, A, B int32
	var f, g, h, i, j, k, ai, aj, C, ak, al, am, an, D, E, ao int32
	var ap int32
	b = 0
	F = m.G0
	c = F - 32
	m.G0 = c
	t = c + 28
	u = c + 8
	if t != 0 {
		goto d
	}
e:
	if u != 0 {
		goto f
	}
g:
	r = c + 16
	v = c + 12
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if s == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if v == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(v))) = O
c:
	n = 104
	o = 184
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = Fn14142(m, c+28, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if p == 0 {
		f = b
		g = n
		h = o
		i = b
		j = b
		k = b
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if R == 258 {
		f = b
		g = n
		h = o
		i = b
		j = b
		k = b
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S != 16 {
		f = b
		g = n
		h = o
		i = b
		j = b
		k = b
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	e = Fn15263(m, 0, c+24, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	x = 109
	y = 156
	d = Fn14341(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if d == 0 {
		f = e
		g = x
		h = y
		i = d
		j = b
		k = b
		goto b
	}
	X = Fn14035(m, p, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		f = e
		g = x
		h = y
		i = d
		j = b
		k = b
		goto b
	}
	z = 524291
	l = Fn14340(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	q = Fn14313(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if q == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad | 4
	ae = Fn14330(m, l, ac, d, ab, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto l
	}
	ag = Fn15258(m, e, l, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto m
	}
	A = 786691
	B = 177
n:
	f = e
	g = A
	h = B
	i = d
	j = l
	k = q
b:
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8985691, h, 9160510)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 10, g, C, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14339(m, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14339(m, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15255(m, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = k
	E = b
o:
	Fn14316(m, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14087(m, p)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.G0 = c + 32
	return E
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = J
	goto e
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	goto c
a:
	return 0
i:
	f = 0
	g = n
	h = o
	i = b
	j = b
	k = b
	goto b
j:
	f = e
	g = z
	h = 161
	i = d
	j = 0
	k = b
	goto b
k:
	f = e
	g = z
	h = 165
	i = d
	j = l
	k = b
	goto b
l:
	A = 109
	B = 173
	goto n
m:
	D = q
	E = e
	goto o
}
func Fn15529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, E, F, p, q, G, H, r, I, J, s, t, u, K, g int32
	var v, h, L, w, i, N, d, c, O, P, Q, j, x, y, e, R int32
	var f, k, S, l, T, z, A, U, B, V, C, n, b int32
	o = Fn15524(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if o <= 0 {
		b = o
		goto a
	}
	if l0 == 1 {
		goto f
	}
	r = Fn15524(m, l0, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if r <= 0 {
		b = r
		goto a
	}
	if l0 != 8 {
		d = l3
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if J != 1 {
		d = l3
		goto c
	}
g:
	s = -2
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if t == 0 {
		b = s
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u != K {
		goto h
	}
	w = l3
	i = t
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = i
	N = Fn27955(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = N
	d = w
c:
	c = Fn15523(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if c <= 0 {
		b = c
		goto a
	}
	switch l0 - 2 {
	case 0:
		goto j
	default:
		b = c
	case 5:
		goto k
	}
a:
	return b
b:
	return 0
f:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if E != 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if F == -2 {
		goto m
	}
	p = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	q = Fn15524(m, 1, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if q <= 0 {
		b = q
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if H == 2 {
		goto g
	}
	d = l3
	goto c
l:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 50
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 40
	p = 1
	goto n
h:
	g = l3
o:
	v = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if v == 0 {
		b = s
		goto a
	}
	h = g + 8
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if u != L {
		g = h
		goto o
	}
	w = h
	i = v
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = -2
	b = c
	goto a
d:
	j = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = j
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x == 0 {
		n = j
		goto e
	}
	y = x
	e = d
q:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	f = R
	k = y
r:
	S = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	l = Fn15801(m, S)
	a = m.M
	T = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	z = Fn15801(m, T)
	a = m.M
	if l != z {
		B = z
		goto s
	}
	A = 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if U != 0 {
		f = f + A
		k = k + A
		goto r
	}
	B = l
s:
	if l-B == 0 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if C != 0 {
		y = C
		e = e + 8
		goto q
	}
	n = j
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	return n
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Q != 1 {
		b = c
		goto a
	}
	goto d
k:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch P - 1 {
	case 0:
		goto p
	case 1:
		goto d
	default:
		b = c
		goto a
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = V
	n = 1
	goto e
}
func Fn15540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, n, T, aE, v, aF, w, aG, aH, h, aI, U, b, x, V, y int32
	var W, z, X, A, Y, B, Z, aa, C, ab, D, ac, c, d, f, i int32
	var aJ, E, o, p, F, ad, G, ae, af, H, q, r, I, ag, ah, ai int32
	var J, s, K, aj, L, ak, al, N, e, g, aK, am, aL, j, aM, an int32
	var ao, t, aN, aO, aP, O, aQ, u, k, P, ap, aq, ar, aR, as, at int32
	var au, av, aw, Q, ax, ay, az, aA, aS, aB, R, aC, S, aT, l int32
	_ = aG
	aD = m.G0
	n = aD - 16
	m.G0 = n
	T = Fn15524(m, l0, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	if T <= 0 {
		l = T
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l0 == 1 {
		goto k
	}
	if l0 != 8 {
		goto c
	}
	if v != 1 {
		goto c
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(w) <= 4294967292 {
		goto m
	}
	h = l2 + 40
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[138]))))
	U = 3
	b = *(*int32)(unsafe.Add(a, uint32(aI<<(uint(U)%32))+uint32(_consts[139])))
	x = 49
	if (h^b)&U != 0 {
		goto n
	}
	if b&3 == 0 {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(V)
	if V == 0 {
		goto p
	}
	y = l2 + 41
	W = 48
	z = b + 1
	if z&3 == 0 {
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(X)
	if X == 0 {
		e = W
		g = y
		goto a
	}
	A = l2 + 42
	Y = 47
	B = b + 2
	if B&3 == 0 {
		goto r
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Z)
	if Z == 0 {
		e = Y
		g = A
		goto a
	}
	aa = 3
	C = l2 + 43
	ab = 46
	D = b + aa
	if D&aa == 0 {
		goto s
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ac)
	if ac == 0 {
		e = ab
		g = C
		goto a
	}
	c = 45
	d = l2 + 44
	f = b + 4
	i = 1
d:
	if i == 0 {
		N = d
		goto f
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aJ == 0 {
		goto t
	}
	if uint32(c) < 4 {
		q = c
		r = d
		I = f
		goto g
	}
	E = c
	o = d
	p = f
u:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = -2139062144
	if (16843008-F|F)&ad != ad {
		ag = E
		ah = o
		ai = p
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	G = 4
	ae = o + G
	af = p + G
	H = E - G
	if 3 < uint32(H) {
		E = H
		o = ae
		p = af
		goto u
	}
	q = H
	r = ae
	I = af
g:
	if q == 0 {
		N = r
		goto f
	}
	ag = q
	ah = r
	ai = I
v:
	J = ag
	s = ah
	K = ai
w:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aj)
	if aj == 0 {
		goto x
	}
	L = 1
	ak = s + L
	al = J - L
	if al != 0 {
		J = al
		s = ak
		K = K + L
		goto w
	}
	N = ak
f:
	e = 0
	g = N
a:
	if e != 0 {
		goto y
	}
z:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+89)) = uint8(aK)
A:
	am = l2 + 40
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = am
	aL = Fn27955(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aL
c:
	j = Fn15523(m, l0, l1, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	if j <= 0 {
		l = j
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if base.B2i32(l0 == 7)&base.B2i32(an == 2) == 0 {
		goto B
	}
C:
	ao = 0
	t = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aN = Fn27948(m, t, 8445505)
	a = m.M
	if aN == ao {
		O = ao
		goto h
	}
	aO = Fn27948(m, t, 8421285)
	a = m.M
	if aO == 0 {
		O = 1
		goto h
	}
	aP = Fn27948(m, t, 8631711)
	a = m.M
	if aP != 0 {
		goto D
	}
	O = 2
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[140])))
	S = aQ
E:
	if l0 == 2 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = S
G:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	l = j
b:
	m.G0 = n + 16
	return l
e:
	return 0
k:
	if v == 1 {
		goto H
	}
	if v == 2 {
		goto l
	}
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 50
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 40
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	aG = Fn14270(m, l2+40, 50, 8961680, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	goto A
n:
	q = x
	r = h
	I = b
	goto g
o:
	c = x
	d = h
	f = b
	i = 1
	goto d
p:
	e = x
	g = h
	goto a
q:
	c = W
	d = y
	f = z
	i = 1
	goto d
r:
	c = Y
	d = A
	f = B
	i = 1
	goto d
s:
	c = ab
	d = C
	f = D
	i = 1
	goto d
t:
	e = c
	g = d
	goto a
x:
	e = J
	g = s
	goto a
y:
	base.MemoryFill(m, g, int32(0), e)
	goto z
B:
	if l0 != 2 {
		l = j
		goto b
	}
	if an != 1 {
		l = j
		goto b
	}
	goto C
D:
	u = t
i:
	k = u + 1
	P = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	ap = P & 255
	if ap == 32 {
		u = k
		goto i
	}
	if 4294967290 < uint32(P-14) {
		u = k
		goto i
	}
	aq = 1
	switch ap - 43 {
	case 0:
		ar = aq
		goto j
	default:
	case 2:
		goto I
	}
	as = k - 1
	at = P
	au = aq
J:
	av = 0
	aw = at - 48
	if uint32(aw) <= 9 {
		goto K
	}
	R = av
L:
	if au != 0 {
		goto M
	}
	aC = R
N:
	S = aC
	goto E
j:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	as = k
	at = aR
	au = ar
	goto J
I:
	ar = 0
	goto j
K:
	Q = as + 1
	ax = aw
	ay = av
O:
	az = 10
	aA = ay*az - ax
	aS = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aB = aS - 48
	if uint32(aB) < uint32(az) {
		Q = Q + 1
		ax = aB
		ay = aA
		goto O
	}
	R = aA
	goto L
M:
	aC = 0 - R
	goto N
F:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(aT))) = S
	goto G
}
func Fn15603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, g, h, i, j, k, c, e, l, s, t, b, u, n, v int32
	var w, x, o, y, z, A, p, B, C, D, q, E, F, G, H, f int32
	d = Fn15421(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if l2 == 0 {
		c = l1
		goto b
	}
	if d == 1172 {
		goto d
	}
	if d == 408 {
		goto d
	}
	c = l1
b:
	e = 0
	if l0 == e {
		f = e
		goto e
	}
	l = 0
	s = Fn15589(m, l0, c, l, -1, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b <= 407 {
		goto h
	}
	if b == 408 {
		goto i
	}
	if b == 1172 {
		goto a
	}
	if b != 912 {
		goto f
	}
j:
	if l2 != 0 {
		goto k
	}
	n = 0
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	w = n | v&254
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(w)
a:
	f = base.B2i32(l2 != 0)
e:
	return f
c:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g == 0 {
		c = l1
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if d == 408 {
		goto m
	}
n:
	if h != 1172 {
		goto o
	}
	j = l1
p:
	if d == 1172 {
		goto q
	}
	k = l1
r:
	c = k
	goto b
m:
	i = 1172
	if h == i {
		c = i
		goto b
	}
	goto n
o:
	j = 408
	goto p
q:
	k = j
	goto r
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	H = G & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(H)
	goto a
s:
	if l2 != 0 {
		goto t
	}
	q = 0
u:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	F = q | E&254
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(F)
	goto a
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	C = p | B&254
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(C)
	goto a
v:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	p = base.B2i32(A != 23381776)
	goto g
i:
	if l2 != 0 {
		goto w
	}
	o = 0
x:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	z = o | y&254
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(z)
	goto a
h:
	if b == 6 {
		goto j
	}
	if b == 28 {
		goto s
	}
	if b != 116 {
		goto f
	}
	if l2 != 0 {
		goto v
	}
	p = 0
	goto g
k:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	n = base.B2i32(u != 23545544)
	goto l
w:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = base.B2i32(x != 23370136)
	goto x
t:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	q = base.B2i32(D != 25508248)
	goto u
}
func Fn16091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, o, d, p, q, r, c, s, t, u, v, w, i, x, y, z int32
	var A, B, C, j, h, D, k, E, l, F, G, n, H, I, J, K int32
	var L, N, O, P, Q, f, g, R, e int32
	b = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	if l0 == b {
		e = b
		goto b
	}
	if l2 == 0 {
		e = b
		goto b
	}
	p = Fn16044(m, 25699284, 10214)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		e = b
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[141]))
	if r == 0 {
		e = b
		goto b
	}
	c = Fn15838(m, 12, 8983894, 158)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	t = *(*int32)(unsafe.Add(a, _consts[142]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u == 1) == 0 {
		goto d
	}
	z = Fn16087(m, l0, d+12, d+8, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[143]))
	if j == 0 {
		goto f
	}
	k = j
g:
	E = *(*int32)(unsafe.Add(a, _consts[144]))
	if E != 0 {
		goto h
	}
	l = Fn16092(m, 10217)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = l
	if l == 0 {
		f = b
		g = c
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[143]))
	n = G
i:
	H = Fn16457(m, n, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, _consts[144]))
	K = Fn16457(m, J, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, _consts[143]))
	Fn16464(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[144]))
	Fn16464(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 1
	g = 0
c:
	Fn15841(m, g, 8983894, 204)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = f
b:
	m.G0 = d + 16
	return e
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8983894, 165, 8892036)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 8, 786704, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15841(m, c, 8983894, 166)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = b
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = base.B2i32(B == l1) & base.B2i32(C == l2)
	g = c
	goto c
f:
	h = Fn16092(m, 10216)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = h
	if h == 0 {
		f = b
		g = c
		goto c
	}
	k = h
	goto g
h:
	n = k
	goto i
j:
	f = b
	g = c
	goto c
k:
	f = b
	g = 0
	goto c
}
func Fn16277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, y, z, A, l, B, C, D, E, b, n, o, F, G, H, I int32
	var J, i, p, q, K, c, L, N, O, P, r, j, d, Q, s, e int32
	var R, S, T, U, t, f, g, V, W, u, X, h, Y, v, Z, aa int32
	var w, ab int32
	var x int64
	k = 0
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < k {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(A)+56))
	if l == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = m.T0[l].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	w = 0
g:
	ab = m.G0
	m.G0 = ab + 32
	return w
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	E = m.G0
	b = E - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8443725
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = x
	n = 215
	o = 562
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+80))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, F, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		f = n
		g = o
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if i == 0 {
		f = n
		g = o
		goto b
	}
	if l2 == 0 {
		goto h
	}
	p = 214
	q = 569
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l2) < uint32(i) {
		goto i
	}
	c = i
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+40))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, K, l1, c, l3, 0, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		f = p
		g = q
		goto b
	}
	r = l2 - c
	if r == 0 {
		goto k
	}
	j = l1 + c
	d = r
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(d) < uint32(s) {
		goto m
	}
	e = s
n:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+40))
	T = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, Q, j, e, l3, 0, l4, l5)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		f = p
		g = q
		goto b
	}
	t = d - e
	if t != 0 {
		j = j + e
		d = t
		goto l
	}
	h = 1
c:
	m.G0 = b + 48
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(Y)+60))
	if v != 0 {
		goto o
	}
e:
	w = h
	goto g
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8985716, g, 8929219)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 6, f, u, u)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = k
	goto c
h:
	h = 1
	goto c
i:
	c = l2
	goto j
k:
	h = 1
	goto c
m:
	e = d
	goto n
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[v].(func(*base.Module, int32))(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn16904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Q = Fn16076(m, c - -64, 50, P, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	b = Fn15034(m, w, c - -64, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	e = Fn15111(m, b)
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
	af = Fn16962(m, ae, b, c, 0)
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
	aj = Fn16960(m, l0, b, c)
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
	Fn15012(m, b)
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
	I = Fn16904(m, l0, au, 0)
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
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8972567, 319, 8889905)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 39, 119, x, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15012(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = -1
	goto b
i:
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8972567, 325, 8889905)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 39, 107, y, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15012(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = -1
	goto b
j:
	Fn15012(m, b)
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
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8972567, 340, 8889905)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 39, 102, D, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn15012(m, b)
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
func Fn17897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var f, e, c, k, d, t, u, v, w, x, b, g, h, y, l, i int32
	var n, z, A, B, C, D, E, F, G, H, I, J, K, o, L, p int32
	var q, r, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var j, ab, ac, s int32
	f = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if l3 == f {
		goto c
	}
	p = 1
	q = l2 << (uint(p) % 32)
	r = l3 - p
	N = Fn17897(m, l0, l1, q, r, l4, l5, e+-32, 32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		j = f
		goto b
	}
	P = Fn17897(m, l0, l1, q|1, r, l4, l5, c, 32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		j = f
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.T0[R].(func(*base.Module, int32, int32))(m, l5, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.T0[T].(func(*base.Module, int32, int32))(m, l5, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.T0[V].(func(*base.Module, int32, int32))(m, l5, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+152))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, e+-32, c, l6, l7)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = Z
b:
	Fn15844(m, e+-32, 32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15844(m, c, 32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = j
d:
	m.G0 = c - -64
	return s
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.T0[t].(func(*base.Module, int32, int32))(m, l5, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.T0[v].(func(*base.Module, int32, int32))(m, l5, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = m.G0
	b = x - 2176
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+148))
	y = *(*int32)(unsafe.Add(a, uint32(g)+144))
	l = *(*int32)(unsafe.Add(a, uint32(y)+12))
	i = (l<<1 + 3) * l
	n = *(*int32)(unsafe.Add(a, uint32(g)+152))
	z = *(*int32)(unsafe.Add(a, uint32(n)+32))
	A = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5, b+32, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto e
	}
	o = 0
f:
	Fn15844(m, b+32, i)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 2176
		s = base.B2i32(o != 0)
		goto d
	}
a:
	return 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(h)+40))
	m.T0[C].(func(*base.Module, int32, int32))(m, b, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.T0[E].(func(*base.Module, int32, int32))(m, b, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.T0[G].(func(*base.Module, int32, int32))(m, b, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+28))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, b, b+32, i, l6, l7)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = J
	goto f
}
func Fn17918(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = Fn15022(m, l0, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		e = l
		goto a
	}
	H = Fn15023(m, l0, b, 34)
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
	J = Fn15028(m, l0, b+48, 168)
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
func Fn18647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, n, e, g, o, d, p, h, q, r, s, t, u, i, k, f int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, l, J int32
	var K, c, L, N, O, j int32
	b = 0
	n = m.G0
	e = n - 80
	m.G0 = e
	if 1073741824 < uint32(l2) {
		j = b
		goto c
	}
	if 1073741824 < uint32(l4) {
		j = b
		goto c
	}
	if uint32(l7-1073741825) < 3221225472 {
		j = b
		goto c
	}
	g = Fn15111(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g <= 0 {
		j = b
		goto c
	}
	d = Fn15015(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = Fn15015(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	if h == 0 {
		goto f
	}
	r = Fn15021(m, h, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 16777216
	t = Fn15030(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	i = 2
	k = l6
	f = l7
i:
	if l5 == 0 {
		goto j
	}
	z = Fn15023(m, d, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	B = Fn15023(m, d, e+76, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	c = b
b:
	Fn15016(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15016(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15844(m, e, 64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = c
c:
	m.G0 = e + 80
	return j
a:
	return 0
e:
	c = b
	goto b
f:
	c = b
	goto b
g:
	c = b
	goto b
h:
	c = b
	goto b
l:
	c = b
	goto b
d:
	D = Fn15023(m, d, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto m
	}
	if uint32(g) <= uint32(f) {
		goto n
	}
	H = Fn15025(m, d, e, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		c = b
		goto b
	}
	if f != 0 {
		goto o
	}
p:
	c = 1
	goto b
j:
	v = Fn15023(m, d, e+76, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto q
	}
	x = Fn15023(m, d, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	c = b
	goto b
q:
	c = b
	goto b
k:
	c = b
	goto b
m:
	c = b
	goto b
r:
	l = 8
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(l)%32)) ^ base.I32_rotr(i, l)
	J = Fn15030(m, d, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		i = i + 1
		k = k + g
		f = f - g
		goto i
	}
	goto l
n:
	F = Fn15025(m, d, k, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		c = b
		goto b
	}
	if f != g {
		goto r
	}
	c = 1
	goto b
o:
	base.MemoryCopy(m, k, e, f)
	goto p
}
func Fn18688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, z, b, r, s, f, g, h, k, l, i, A, B, C, t, D int32
	var E, F, n, c, e, o, u, v, p, G, H, w, I, J, K, L int32
	var N, O, P, x, Q, y, R, q, d int32
	j = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	if l0 == j {
		goto d
	}
	r = 1
	if l1 == 0 {
		d = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		d = r
		goto a
	}
	f = l1
	g = 0
	h = s
	k = j
	l = j
	i = j
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch A - 105 {
	case 0:
		goto i
	default:
		n = g
		c = k
		e = l
		o = i
	case 6:
		goto j
	}
c:
	u = f + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		f = u
		g = n
		h = v
		k = c
		l = e
		i = o
		goto h
	}
	if c != 0 {
		goto k
	}
l:
	if e == 0 {
		d = 1
		goto a
	}
	x = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q != 4 {
		d = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y == 0 {
		goto m
	}
	R = Fn15864(m, y, 9076997)
	a = m.M
	q = base.B2i32(R == 0)
n:
	if q == 0 {
		d = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	d = 1
a:
	m.G0 = b + 16
	return d
d:
	d = 0
	goto a
e:
	n = g
	c = k
	e = l
	o = i
	goto c
f:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn14960(m, 8965373, t, 8611212)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto d
j:
	C = Fn27948(m, 8660037, h+1)
	a = m.M
	if C != 0 {
		goto e
	}
	if i == 0 {
		n = g
		c = k
		e = f
		o = f
		goto c
	}
	t = 55
	goto f
i:
	B = Fn27948(m, 8819177, h+1)
	a = m.M
	if B != 0 {
		goto e
	}
	if g == 0 {
		n = f
		c = f
		e = l
		o = i
		goto c
	}
	t = 44
	goto f
b:
	return 0
k:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == p {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 0 {
		goto g
	}
	w = 0
	I = Fn15926(m, c, b+12, w, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		d = w
		goto a
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15843(m, K, L, 8980145, 306)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = P
	goto l
m:
	q = 0
	goto n
}
func Fn18702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, z, b, r, s, f, g, h, k, l, i, A, B, C, t, D int32
	var E, F, n, c, e, o, u, v, p, G, H, w, I, J, K, L int32
	var N, O, P, x, Q, y, R, q, d int32
	j = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	if l0 == j {
		goto d
	}
	r = 1
	if l1 == 0 {
		d = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		d = r
		goto a
	}
	f = l1
	g = 0
	h = s
	k = j
	l = j
	i = j
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch A - 105 {
	case 0:
		goto i
	default:
		n = g
		c = k
		e = l
		o = i
	case 6:
		goto j
	}
c:
	u = f + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		f = u
		g = n
		h = v
		k = c
		l = e
		i = o
		goto h
	}
	if c != 0 {
		goto k
	}
l:
	if e == 0 {
		d = 1
		goto a
	}
	x = 0
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q != 4 {
		d = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y == 0 {
		goto m
	}
	R = Fn15864(m, y, 9076997)
	a = m.M
	q = base.B2i32(R == 0)
n:
	if q == 0 {
		d = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	d = 1
a:
	m.G0 = b + 16
	return d
d:
	d = 0
	goto a
e:
	n = g
	c = k
	e = l
	o = i
	goto c
f:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn14960(m, 8965286, t, 8611182)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto d
j:
	C = Fn27948(m, 8660037, h+1)
	a = m.M
	if C != 0 {
		goto e
	}
	if i == 0 {
		n = g
		c = k
		e = f
		o = f
		goto c
	}
	t = 55
	goto f
i:
	B = Fn27948(m, 8819177, h+1)
	a = m.M
	if B != 0 {
		goto e
	}
	if g == 0 {
		n = f
		c = f
		e = l
		o = i
		goto c
	}
	t = 44
	goto f
b:
	return 0
k:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == p {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 0 {
		goto g
	}
	w = 0
	I = Fn15926(m, c, b+12, w, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		d = w
		goto a
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15843(m, K, L, 8980018, 262)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = P
	goto l
m:
	q = 0
	goto n
}
func Fn18961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, p, b, f, q, k, r, l, s, t, u, v, w, n, x, y int32
	var o, z, A, B, e, g, C, D, h, E, F, G, i, H, I, J int32
	var j, K, L, N, O, P, c int32
	d = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	if l1&3 == d {
		c = d
		goto b
	}
	if l0 == 0 {
		c = d
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q != 0 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	t = *(*int32)(unsafe.Add(a, uint32(k)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l)+8))
	v = Fn18962(m, l2, b+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n != 0 {
		goto f
	}
g:
	if l1&1 == 0 {
		e = d
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o == 0 {
		e = d
		goto c
	}
	z = Fn15943(m, o, b+16, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 1 {
		c = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = B
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g|e == 0 {
		goto h
	}
	if g == 0 {
		goto d
	}
	if g == t+u {
		goto d
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8975754, 453, 8994331)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 105, i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 32
	return c
a:
	return 0
f:
	x = Fn15943(m, n, b+20, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 1 {
		c = d
		goto b
	}
	goto g
h:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8975754, 443, 8994331)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 128, h, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = h
	goto b
d:
	if e == 0 {
		goto e
	}
	if e == r+s {
		goto e
	}
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8975754, 457, 8994331)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 105, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = j
	goto b
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = Fn18951(m, l0, L, g, N, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
	goto b
}
func Fn18980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, R, o, d, p, S, q, r, e, s, T, U, V, W, X, t int32
	var Y, u, f, v, Z, w, x, g, aa, ab, y, h, z, ac, A, B int32
	var i, ad, ae, C, j, D, af, E, F, k, G, ag, ah, H, ai, aj int32
	var I, ak, J, l, K, al, L, N, n, O, am, an, P, ao, ap, Q int32
	var aq, ar, as, at, au, b int32
	c = 1
	if l1 == 0 {
		b = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R == 0 {
		b = c
		goto b
	}
	if l1 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		goto e
	}
	d = l1
	p = o
m:
	S = Fn27948(m, 8507795, p)
	a = m.M
	if S == 0 {
		goto n
	}
	q = d + 20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		d = q
		p = r
		goto m
	}
e:
	e = 0
o:
	if e == 0 {
		goto f
	}
	s = l0 + 12
	T = Fn15912(m, e, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 511 < uint32(V) {
		goto f
	}
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8975985, 576, 8530798)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 57, 171, t, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
b:
	return b
f:
	if l1 == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto g
	}
	f = l1
	v = u
q:
	Z = Fn27948(m, 8546516, v)
	a = m.M
	if Z == 0 {
		goto r
	}
	w = f + 20
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		f = w
		v = x
		goto q
	}
g:
	g = 0
s:
	if g == 0 {
		goto h
	}
	aa = Fn15912(m, g, l0+20)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	return 0
n:
	e = d
	goto o
a:
	return 0
p:
	return 0
h:
	if l1 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == 0 {
		goto i
	}
	h = l1
	z = y
t:
	ac = Fn27948(m, 8875596, z)
	a = m.M
	if ac == 0 {
		goto u
	}
	A = h + 20
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		h = A
		z = B
		goto t
	}
i:
	i = 0
v:
	if i == 0 {
		goto j
	}
	ad = Fn15921(m, i, l0+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto j
	}
	return 0
r:
	g = f
	goto s
j:
	if l1 == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		goto k
	}
	j = l1
	D = C
w:
	af = Fn27948(m, 9004381, D)
	a = m.M
	if af == 0 {
		goto x
	}
	E = j + 20
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		j = E
		D = F
		goto w
	}
k:
	k = 0
y:
	if k == 0 {
		goto c
	}
	G = l0 + 56
	ag = Fn15912(m, k, G)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		goto c
	}
	if H&-7 == 1 {
		goto c
	}
	Fn14959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn14960(m, 8975985, 591, 8530798)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = 0
	Fn14961(m, 57, 115, I, I)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return 0
u:
	i = h
	goto v
c:
	if l1 == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		goto l
	}
	l = l1
	K = J
A:
	al = Fn27948(m, 8993300, K)
	a = m.M
	if al == 0 {
		goto B
	}
	L = l + 20
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		l = L
		K = N
		goto A
	}
l:
	n = 0
C:
	if n == 0 {
		goto d
	}
	O = l0 + 60
	am = Fn15912(m, n, O)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto d
	}
	if P&-7 == 1 {
		goto d
	}
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8975985, 600, 8530798)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 57, 115, Q, Q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return 0
x:
	k = j
	goto y
z:
	return 0
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar != 4096 {
		b = c
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = Fn16359(m, l0+24, l0+44, l1, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b = base.B2i32(at != 0)
	goto b
B:
	n = l
	goto C
D:
	return 0
}
func Fn19137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, c, y, j, k, z, l, n, o, p, A, B, q, C, D, E int32
	var d, F, G, H, I, J, K, L, e, N, r, f, s, O, P, Q int32
	var g, R, S, t, h, T, u, v, w, U, V, W, i, X, b int32
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C == 0 {
		goto e
	}
	G = Fn19139(m, l0, c+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(J) < uint32(I) {
		goto g
	}
	r = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == r {
		g = r
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s == 0 {
		g = f
		goto c
	}
	O = m.T0[s].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = Q
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l2 <= 0 {
		goto i
	}
	t = l2
j:
	h = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, l1, t, l3, l4, l5, c+12, 4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if v == 0 {
		b = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if w == 0 {
		b = h
		goto b
	}
	m.T0[w].(func(*base.Module, int32))(m, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = h
b:
	m.G0 = c + 16
	return b
d:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == j {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z
l:
	n = *(*int32)(unsafe.Add(a, _consts[145]))
	if n == 0 {
		goto m
	}
	p = n
n:
	A = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, l1, l2, l3, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = A
o:
	b = q
	goto b
k:
	l = 0
	goto l
m:
	o = *(*int32)(unsafe.Add(a, _consts[146]))
	if o == 0 {
		q = j
		goto o
	}
	p = o
	goto n
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8983602, 208, 8400462)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 187, d, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = d
	goto b
f:
	b = 0
	goto b
g:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8983602, 218, 8400462)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 194, e, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = e
	goto b
h:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8983602, 70, 8462575)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 182, i, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	b = i
	goto b
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = S
	goto j
}
func Fn19151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	x = Fn15060(m, w, e, b+28, e, -1)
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
	R = Fn19166(m, l0, l1, l2, l5, l6, l3, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = R
	goto d
}
func Fn19236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, x, f, y, k, z, l, n, A, o, p, i, q, g, c, B int32
	var C, D, E, b, j, r, F, s, t, G, H, I, J, K, L, N int32
	var O, P, d, u, Q, R, S, T, U, V, W, v, X, w, h int32
	e = 0
	x = m.G0
	f = x - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = Fn15245(m, y)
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
	n = Fn15111(m, l)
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
	Q = Fn14739(m, d, b+4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn14337(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn14337(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15841(m, d, 8979623, 47)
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
	r = Fn14739(m, b+8, 0)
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
	O = Fn15247(m, l4, l5, c, B, l0+284, C, D)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
	goto o
m:
	H = *(*int32)(unsafe.Add(a, _consts[147]))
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
func Fn19306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, z, j, q, r, c, g, h, i, k, l, A, B, C, s, D int32
	var E, F, n, o, d, e, t, u, G, H, v, I, J, K, w, p int32
	var x, L, N, O, P, Q, y, b int32
	f = 0
	z = m.G0
	j = z - 16
	m.G0 = j
	if l0 == f {
		b = f
		goto a
	}
	q = 1
	if l1 == 0 {
		b = q
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		b = q
		goto a
	}
	c = l1
	g = 0
	h = r
	i = f
	k = f
	l = f
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch A - 110 {
	case 0:
		goto h
	default:
		n = g
		o = i
		d = k
		e = l
	case 5:
		goto i
	}
c:
	t = c + 20
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		c = t
		g = n
		h = u
		i = o
		k = d
		l = e
		goto g
	}
	if d == 0 {
		goto d
	}
	G = Fn15912(m, d, l0+360)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		goto d
	}
	b = 0
a:
	m.G0 = j + 16
	return b
e:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn14960(m, 8966085, s, 8611705)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	Fn14961(m, 57, 252, 8908320, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	b = 0
	goto a
j:
	if g == 0 {
		n = c
		o = i
		d = k
		e = c
		goto c
	}
	s = 441
	goto e
f:
	n = g
	o = i
	d = k
	e = l
	goto c
i:
	C = Fn27948(m, 8803431, h+1)
	a = m.M
	if C == 0 {
		goto j
	}
	goto f
h:
	B = Fn27948(m, 8808750, h+1)
	a = m.M
	if B != 0 {
		goto f
	}
	if i == 0 {
		n = g
		o = c
		d = c
		e = l
		goto c
	}
	s = 430
	goto e
b:
	return 0
d:
	v = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I != 32768 {
		b = v
		goto a
	}
	if e == 0 {
		b = v
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	Fn15841(m, J, 8983363, 966)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+344)) = 0
	w = 0
	p = l0 + 344
	x = l0 + 348
	L = Fn15926(m, e, p, w, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		b = w
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if O != 0 {
		b = 1
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn15841(m, P, 8983363, 974)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	b = y
	goto a
}
func Fn19610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, b, u, e, v, h, i, c, w, x, y, z, A, j, B, C int32
	var D, E, F, G, H, I, J, K, L, k, N, O, P, Q, l, R int32
	var n, f, o, d, S, T, U, V, p, W, g, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, q, am, r, an, ao, s int32
	_, _, _, _, _, _, _, _, _ = C, H, J, P, X, aa, af, ah, aj
	t = m.G0
	b = t - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn17066(m, u, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = 0
	if e == i {
		g = i
		goto d
	}
	c = Fn14432(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8981801, 176, 8864972)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 9, 524295, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = c
d:
	X = Fn14230(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14433(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 0
i:
	m.G0 = b + 32
	return s
a:
	return 0
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if am != 0 {
		goto j
	}
	r = 9132780
k:
	an = Fn19607(m, l0, 2, 8990862, r, q, l3, l4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = an
	goto i
f:
	Fn14433(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	q = 0
	goto e
b:
	aj = Fn14230(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
l:
	aa = Fn14963(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = Fn14239(m, e, ac+16, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn14964(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn14230(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d != ad {
		goto f
	}
	q = c
	goto e
m:
	C = Fn14963(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = Fn14239(m, e, E, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn14964(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if F != 16 {
		goto b
	}
	J = Fn14963(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	k = 16
	N = Fn18048(m, b+28, k, b+20, b+24, b+k, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn14964(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if N <= 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = int32(uint32(l+7) >> 3)
	if R != 0 {
		goto n
	}
	if n != 0 {
		goto o
	}
	o = 4
	d = int32(uint32(l+15)>>(uint(o)%32))*5 + f<<1 + o
c:
	if 102400 < uint32(d) {
		goto b
	}
	S = Fn14434(m, c, d+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto l
	}
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8981801, 201, 8864972)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 9, 524295, p, p)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = c
	goto d
g:
	x = Fn14434(m, c, 16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto m
	}
	goto h
n:
	if n == 0 {
		d = f<<1 - -64
		goto c
	}
	d = f*3 + 44
	goto c
o:
	d = f + 4
	goto c
j:
	r = 9132865
	goto k
}
func Fn20083(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, j, k, e, l, n, f, o, p, q, r, s, t, u, v int32
	var g, w, c, h, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, i, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 - 206 {
	case 0, 35, 36, 48, 50:
		goto c
	default:
	case 12, 13, 42, 44, 64, 75, 77, 80, 87, 91, 108:
		goto d
	case 17, 27, 28, 40, 43, 45, 49, 51, 58, 65, 74, 76, 107:
		goto e
	case 34, 41, 53, 54, 59:
		goto f
	case 37:
		goto g
	case 47, 103:
		goto h
	case 60, 67:
		goto i
	case 70, 104, 105, 106, 109:
		goto j
	case 83, 88:
		goto k
	case 85:
		goto l
	case 111, 112, 113:
		goto m
	}
b:
	return
m:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn19857(m, K, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn19858(m, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn19855(m, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn20321(m, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn19858(m, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return
h:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	c = g
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn20321(m, w, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto n
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn20323(m, t, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn20319(m, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn20066(m, o, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn19857(m, l, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn20320(m, j, d, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn20274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, e, c, s, F, G, i, b, H, t, u, v, j, k, I, d int32
	var w, J, x, K, y, z, f, L, A, g, l, n, o, N, B int32
	var p, C, O, P, Q, q, h, r, D int64
	E = m.G0
	e = E - 16
	m.G0 = e
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	c = 2
d:
	if c < l1 {
		c = c << 1
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[148]))
	if s != 0 {
		goto e
	}
f:
	i = c*60 + 16
	b = Fn19863(m, base.I64_extend_i32_u(i))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	n = 7
	o = t
	r = p
c:
	Fn20231(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	B = n
	D = r
i:
	*(*int64)(unsafe.Add(a, uint32(l2))) = D
	m.G0 = e + 16
	return B
g:
	if i != 0 {
		goto j
	}
k:
	u = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u + c*56
	if l1 <= v {
		g = 0
		l = 1
		h = p
		goto b
	}
	j = 0
	C = p
	k = 1
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = I + j
	w = Fn20336(m, l0, d, l0+48, C)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if w == 0 {
		goto m
	}
	z = w
n:
	Q = *(*int64)(unsafe.Add(a, uint32(d+8)))
	n = z
	o = b
	r = Q
	goto c
e:
	F = m.T0[s].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
	goto f
a:
	return 0
j:
	base.MemoryFill(m, b, int32(0), i)
	goto k
b:
	if l != 0 {
		B = g
		D = h
		goto i
	}
	n = g
	o = b
	r = h
	goto c
o:
	g = f
	l = A
	h = q
	goto b
p:
	f = Fn20335(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(y)))
	A = base.B2i32(f == 0)
	if l1 <= k {
		g = f
		l = A
		h = q
		goto b
	}
	if f == 0 {
		j = j + 56
		C = q
		k = k + 1
		goto l
	}
	goto o
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	x = Fn20337(m, d, e+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	y = d + 8
	O = *(*int64)(unsafe.Add(a, uint32(e)+8))
	P = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(y))) = O + P
	if x == 0 {
		goto p
	}
	z = x
	goto n
}
func Fn20294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, d, b, x, y, e, z, A, B, c, o, C, p, D, E, f int32
	var F, i, G, q, H, I, r, j, J, K, L, N, O, X, P, k int32
	var g, Q, Y, Z, aa, l, s, t, u, v, R, S, T, w, U, n int32
	var ab, ac, ad, ae, af, ag, ah, h int32
	var V int64
	W = m.G0
	d = W - 32
	m.G0 = d
	b = l1 + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	y = x & 127
	e = base.I32_extend8_s(x)
g:
	if e <= 11 {
		goto h
	}
	if e&1 == 0 {
		goto d
	}
	g = int32(uint32(e-12) >> 1)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l0 < g+Q {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l < g {
		goto j
	}
	s = g
k:
	t = 0
	if s == t {
		n = t
		goto e
	}
	u = l1 + Q
	v = aa
	R = s
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if S == T {
		goto m
	}
	n = S - T
e:
	if 0 < n {
		goto d
	}
	if n < 0 {
		goto b
	}
	if g == l {
		goto n
	}
	if g <= l {
		goto b
	}
d:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l2)+25)))
	h = ag
c:
	m.G0 = d + 32
	return h
b:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(l2)+24)))
	h = ah
	goto c
h:
	if 0 <= e {
		goto b
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	A = z & 255
	if 0 <= z {
		k = A | y<<7
		goto f
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	if 0 <= B {
		goto o
	}
	c = d + 24
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	C = base.I32_extend8_s(o)
	if 0 <= C {
		goto p
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if 0 <= p {
		goto q
	}
	D = p & 255
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	f = (E&127 | o<<14) & 2080895
	if 0 <= E {
		goto r
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	i = (F&127 | D<<14) & 2080895
	if 0 <= F {
		goto s
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	q = G | f<<14
	H = base.I32_extend8_s(G)
	if 0 <= H {
		goto t
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	r = I&255 | i<<14
	j = i | f<<7
	if 0 <= I {
		goto u
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	K = J&255 | q<<14
	if 0 <= J {
		goto v
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	N = L&255 | r<<14
	O = K & 2080895
	if 0 <= L {
		goto w
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	P = 15
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(N<<8&532709120|(X|O<<(uint(P)%32))) | base.I64_extend_i32_u(int32(uint32(H)>>3)&P|j<<4)<<32
a:
	V = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if 4294967296 <= uint64(V) {
		goto b
	}
	k = base.I32_wrap_i64(V)
f:
	if 11 < k {
		e = k
		goto g
	}
	goto b
o:
	k = A<<7&16256 | y<<14 | B
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(o)
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(p)&255 | base.I64_extend_i32_u(C)&127<<7
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(f | D<<7&16256)
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(i | f<<7)
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(q|i<<7) | base.I64_extend_i32_u(int32(uint32(f)>>18))<<32
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(r|q<<7&266354560) | base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(K&-266354561|r<<7&266354560) | base.I64_extend_i32_u(int32(uint32(j)>>11))<<32
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(N&-266354561|O<<7) | base.I64_extend_i32_u(int32(uint32(j)>>4))<<32
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 92971
	*(*int32)(unsafe.Add(a, uint32(d))) = 8645452
	Fn19851(m, 11, 9005116, d)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = 11
		*(*uint8)(unsafe.Add(a, uint32(l2)+23)) = uint8(Z)
		h = 0
		goto c
	}
x:
	return 0
j:
	s = l
	goto k
m:
	w = 1
	U = R - w
	if U != 0 {
		u = u + w
		v = v + w
		R = U
		goto l
	}
	n = t
	goto e
n:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if !(2 <= uint32(ab)) {
		ae = 1
		*(*uint8)(unsafe.Add(a, uint32(l2)+26)) = uint8(ae)
		af = int32(*(*int8)(unsafe.Add(a, uint32(l2)+22)))
		h = af
		goto c
	}
	ac = Fn20265(m, l0, l1, l2, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto x
	}
	h = ac
	goto c
}
func Fn20511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, c, d, k, l, n, o, e, p, q, r, s, f int32
	var t, u, v, w, g, x, y, z, A int32
	h = m.G0
	b = h - 160
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j+l1<<4)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	d = Fn19882(m, 24, b+128, 8949475, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Fn20055(m, l, d, c)
	a = m.M
	if n != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	e = Fn19882(m, 24, d, 8949475, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn20055(m, q, e, c)
	a = m.M
	if r != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	f = Fn19882(m, 24, e, 8949475, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = Fn20055(m, u, f, c)
	a = m.M
	if v != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	g = Fn19882(m, 24, f, 8949475, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = Fn20055(m, y, g, c)
	a = m.M
	if z != 0 {
		goto i
	}
b:
	m.G0 = b + 160
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	Fn20495(m, l0, 9062568, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Fn20495(m, l0, 9062568, b - -64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn20495(m, l0, 9062568, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn20495(m, l0, 9062568, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, b, h, i, t, l, j, u, n, v, w, x, y, z, A int32
	var B, o, g, C, D, E, p, F, G, H, I, J, c, k, q, K int32
	var L, e, N, O, f int32
	var r int64
	s = m.G0
	d = s - 32
	m.G0 = d
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if b == 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if o&4097 == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if o&1 != 0 {
		goto g
	}
	if r&268435456 == 0 {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+404))
	if D != 0 {
		c = b
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+200))
	if E != 0 {
		c = b
		goto a
	}
	p = 8930021
	F = *(*int32)(unsafe.Add(a, uint32(g)+384))
	if F <= 0 {
		e = p
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+408))
	if G == 0 {
		c = b
		goto a
	}
	e = p
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	Fn19917(m, l0, e, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	f = 1
c:
	m.G0 = d + 32
	return f
a:
	k = 0
	if c&255 != 2 {
		f = k
		goto c
	}
	q = 8425361
	if l2 == 0 {
		e = q
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if K == 0 {
		f = k
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if L != 0 {
		f = k
		goto c
	}
	e = q
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	Fn19917(m, l0, 9280708, d+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	c = J
	goto a
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != t {
		goto i
	}
	n = h
j:
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if x == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if y != 0 {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if z&32 != 0 {
		goto e
	}
	f = 0
	goto c
i:
	l = h
l:
	j = *(*int32)(unsafe.Add(a, uint32(l)+24))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u != i {
		l = j
		goto l
	}
	n = j
	goto j
k:
	e = 8930021
	goto b
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if uint32(int32(uint32(B)>>7)&1) < uint32(A) {
		goto h
	}
	f = 0
	goto c
g:
	if r&268435457 == 1 {
		c = b
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if C != 0 {
		c = b
		goto a
	}
	e = 8930021
	goto b
d:
	return 0
}
func Fn20796(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, n, o, p, q, b, g, r, s, t, u, v, w, x, h int32
	var y, i, j, z, A, d, k, B, C, D, E, F, G, H, e, l int32
	var I, J, K, L int32
	var N, O, P, Q, R int64
	_, _ = D, K
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	if 0 <= n {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = q
e:
	if b == 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	N = int64(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if int64(1)<<(uint(N)%64)&-6148914691236517206 != 0 {
		goto f
	}
	if g&65535 != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	l = e & -4097
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(l)
	if e&18 == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if I&32 != 0 {
		goto a
	}
	J = l | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(J)
	K = Fn19993(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
a:
	return
d:
	o = Fn20016(m, l0, 40)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = o
		goto e
	}
b:
	return
f:
	if g&65535 == 0 {
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+104))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(v+w*20-4)))
	h = Fn20247(m, b, c, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	i = 0
	if t != 0 {
		goto h
	}
	j = base.B2i32(h <= i)
i:
	if j == 0 {
		goto j
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	return
h:
	j = base.B2i32(i <= h)
	goto i
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if z&144 != 0 {
		goto k
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	O = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	k = d & -4097
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(k)
	if d&18 == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if B&32 != 0 {
		goto a
	}
	C = k | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(C)
	D = Fn19993(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return
k:
	Fn19922(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn20898(m *base.Module, l0 int32) {
	a := m.M
	var s, t, d, e, u, v, f, g, c, h, w, x, y, i, j, z int32
	var k, l, A, n, B, C, D, E, F, o, p, G int32
	var b, q, r int64
	var H float64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if t == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(e-10000) < 4294952583 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = e
	g = u
	c = v
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if h&1 == 0 {
		goto e
	}
c:
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(w)
	return
a:
	return
e:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(x)
	y = base.B2i32(c < 3)
	if c < 3 {
		goto f
	}
	i = c
g:
	j = 306001
	z = base.I32_div_s(i*j+j, int32(10000))
	k = f - y
	l = 100
	A = base.I32_div_u_s(k*36525+172251900, l)
	n = (k + 4800) & 65535
	B = base.I32_div_u_s(n, l)
	C = base.I32_div_u_s(n, int32(400))
	q = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(g+z+A-B+C+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*float64)(unsafe.Add(a, uint32(l0)+32))
	r = base.I64_extend_i32_s(E*60000+F*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(H, float64(1000)), float64(0.5))) + q)
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		goto a
	}
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+41)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p
	G = h&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(l0))) = r - base.I64_extend_i32_s(o*60000)
	goto a
b:
	d = 1
	f = 2000
	g = d
	c = d
	goto d
f:
	i = c + 12
	goto g
}
func Fn21044(m *base.Module, l0 int32) int32 {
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
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))))
	if g == n {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[150]))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[150]))))
	if s == t {
		goto b
	}
	c = 0
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))))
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[152]))))
	if i == p {
		goto k
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[150]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[150]))))
	if w != x {
		goto l
	}
m:
	d = d + 1
	goto j
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[150]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[150]))))
	if u == v {
		goto h
	}
	goto i
l:
	e = 0
n:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[153]))))
	if j == q {
		goto o
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[150]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[150]))))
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[154]))))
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[150]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[150]))))
	if A == B {
		goto t
	}
	return 0
}
func Fn21223(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn19861(m)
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
	w = *(*int32)(unsafe.Add(a, _consts[155]))
	if w != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[157]))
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
	x = *(*int32)(unsafe.Add(a, _consts[156]))
	j = m.T0[x].(func(*base.Module, int32) int32)(m, 256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[158]))
	if uint32(z) <= 255 {
		goto h
	}
i:
	o = *(*int64)(unsafe.Add(a, _consts[159]))
	if o <= 0 {
		goto c
	}
	p = base.I64_extend_i32_s(j)
	q = int64(*(*uint32)(unsafe.Add(a, _consts[160])))
	if o-p <= q {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[161])) = 0
c:
	A = *(*int32)(unsafe.Add(a, _consts[157]))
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
	C = *(*int32)(unsafe.Add(a, _consts[162]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[160]))
	h = D + F
	*(*int32)(unsafe.Add(a, _consts[160])) = h
	G = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(G) < uint32(h) {
		goto k
	}
l:
	H = 25702052
	I = *(*int32)(unsafe.Add(a, _consts[164]))
	i = I + 1
	*(*int32)(unsafe.Add(a, _consts[164])) = i
	J = *(*int32)(unsafe.Add(a, _consts[165]))
	if uint32(i) <= uint32(J) {
		b = d
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = i
	b = d
	goto d
h:
	*(*int32)(unsafe.Add(a, _consts[158])) = 256
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[161])) = 1
	r = *(*int64)(unsafe.Add(a, _consts[166]))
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
	*(*int32)(unsafe.Add(a, _consts[163])) = h
	goto l
}
func Fn21227(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, s, t, d, u, v, w, x, y, z, b, A, f, B, c int32
	var g, C, n, D, h, E, F, G, H, I, i, J, o, K, j, L int32
	var N, O, P, Q, e int32
	var p, R, q, S, r int64
	_ = H
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	s = Fn20025(m, l, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)+100))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if u&144 != 0 {
		goto e
	}
	w = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(d))) = l1
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	y = Fn19905(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if y == 100 {
		goto f
	}
	if b == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < S {
		goto h
	}
i:
	o = Fn19915(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(L)
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	N = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	if o == j {
		goto j
	}
d:
	P = Fn19916(m, i, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = P
b:
	return e
a:
	return 0
e:
	Fn19920(m, d, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
f:
	p = Fn19906(m, b, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l3 != 0 {
		goto k
	}
l:
	f = Fn21229(m, l0, p, 0, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c == 0 {
		e = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int64)(unsafe.Add(a, uint32(c)+136))
	if 0 < R {
		goto m
	}
n:
	n = Fn19915(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(E)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	F = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	if n == h {
		goto o
	}
p:
	H = Fn19916(m, g, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return f
k:
	*(*int64)(unsafe.Add(a, uint32(l3))) = p
	goto l
m:
	Fn19914(m, g, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto n
o:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if G == 0 {
		e = f
		goto b
	}
	goto p
g:
	return 0
h:
	Fn19914(m, i, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto i
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if O == 0 {
		e = 0
		goto b
	}
	goto d
	goto d
}
func Fn21332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = Fn22094(m, l1)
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
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[167]))))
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
func Fn22163(m *base.Module, l0 int32) {
	a := m.M
	var D, E, h, i, b, j, k, c, l, F, G, H, n, I, o, J int32
	var K, L, N, O, p, q, d, r, s, e, t, P, Q, R, u, S int32
	var v, T, w, x, f, y, z, g, A, U, V, W, B, X, C, Y int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	Fn22180(m, l0, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+544)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if h != 0 {
		goto b
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	Fn22180(m, l0, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	Fn22180(m, l0, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+556)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	if p != 0 {
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if w != 0 {
		goto f
	}
g:
	return
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if i != -23 {
		goto h
	}
	o = h
i:
	Fn22180(m, l0, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = 0
	goto c
h:
	b = 1
	j = b << (uint(8-i) % 32)
	if j <= b {
		goto j
	}
	k = j
k:
	c = 0
	l = k
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	G = *(*int32)(unsafe.Add(a, uint32(F+c)))
	Fn22180(m, l0, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = l - 1
	if n != 0 {
		c = c + 4
		l = n
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	o = I
	goto i
j:
	k = b
	goto k
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if q != -23 {
		goto m
	}
	v = p
n:
	Fn22180(m, l0, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 0
	goto e
m:
	d = 1
	r = d << (uint(8-q) % 32)
	if r <= d {
		goto o
	}
	s = r
p:
	e = 0
	t = s
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	Q = *(*int32)(unsafe.Add(a, uint32(P+e)))
	Fn22180(m, l0, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = t - 1
	if u != 0 {
		e = e + 4
		t = u
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	v = S
	goto n
o:
	s = d
	goto p
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	if x != -23 {
		goto r
	}
	C = w
s:
	Fn22180(m, l0, C)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+564)) = 0
	goto g
r:
	f = 1
	y = f << (uint(8-x) % 32)
	if y <= f {
		goto t
	}
	z = y
u:
	g = 0
	A = z
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	V = *(*int32)(unsafe.Add(a, uint32(U+g)))
	Fn22180(m, l0, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = A - 1
	if B != 0 {
		g = g + 4
		A = B
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	C = X
	goto s
t:
	z = f
	goto u
}
func Fn22164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, j, y, k, h, b, i, z, d, e, A, l, B, n, f, g int32
	var o, C, p, q, D, r, s, t int32
	var u, v, E, w, x, F float64
	c = 8 - l2
	j = Fn22181(m, l0, int32(4)<<(uint(c)%32))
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
	i = Fn22182(m, l0, 512)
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
	E = Fn27848(m, base.F64_mul(v, base.F64_convert_i32_u(int32(int64(e<<(uint(c)%32))+int64(b)))), u)
	a = m.M
	w = float64(65535)
	x = float64(0.5)
	A = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(E, w), x)))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(A)
	l = 2
	F = Fn27848(m, base.F64_mul(v, base.F64_convert_i32_u(int32(int64((e+1)<<(uint(c)%32))+int64(b)))), u)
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
func Fn22230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, i, j, w, x, k, l, n, y, z, A, d, B, h, C int32
	var D, f, E, c, F, o, p, G, q, H, I, g, J, K, r, s int32
	var t, L, N, O, P, u, Q, R, S, e int32
	_, _, _ = w, y, Q
	v = m.G0
	b = v - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	switch i {
	case 0:
		goto c
	case 1:
		goto f
	default:
	}
	k = 1
	l = i - k
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = l
	if l != k {
		goto c
	}
	n = 0
	y = Fn22194(m, l0, l2, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn22175(m, l0, 8842927)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = n
b:
	m.G0 = b + 32
	return e
c:
	d = l2 + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(B) < uint32(d) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if h != 0 {
		goto g
	}
h:
	f = Fn22183(m, l0, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = f
	c = f
k:
	Fn22187(m, l0, c, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	p = 768
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if G&32 != 0 {
		goto l
	}
	q = base.B2i32(o&2048 == 0)
m:
	if q == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	I = Fn13275(m, H, c, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = I
e:
	g = 0
	J = Fn22194(m, l0, g, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		e = g
		goto b
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+c))) = uint8(r)
	s = Fn27955(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	t = c + s + base.B2i32(l2 != s)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	L = Fn27955(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = Fn22238(m, l0, l1, b+4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto n
	}
	Fn22175(m, l0, 8397341)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = g
	goto b
f:
	j = 0
	w = Fn22194(m, l0, l2, j)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		e = j
		goto b
	}
a:
	return 0
d:
	u = 0
	Q = Fn22194(m, l0, l2, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn22175(m, l0, 8397341)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = u
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(d) <= uint32(C) {
		c = h
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22180(m, l0, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	base.MemoryFill(m, f, int32(0), d)
	goto j
l:
	q = base.B2i32(o&p != p)
	goto m
n:
	e = 3
	goto b
}
func Fn22423(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn22476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, R, S, T, j, k, l, n, o, p, q, r, b, U, z, V int32
	var W, X, c, s, t, u, v, d, A, e, f, g, w, B, Y, h int32
	var C, Z, D, E, aa, i, ab, ac, ad, x, F, G, H, I, J, K int32
	var L, N, O, ae, P, af, ag, ah, y int32
	if 0 < l4 {
		Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		S = *(*int32)(unsafe.Add(a, uint32(l1)))
		T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		j = l2
		k = l3
		l = l4
		n = T
		for {
			o = j << 2
			p = *(*int32)(unsafe.Add(a, uint32(Q+o)))
			q = *(*int32)(unsafe.Add(a, uint32(o+R)))
			r = *(*int32)(unsafe.Add(a, uint32(o+S)))
			b = *(*int32)(unsafe.Add(a, uint32(k)))
			if b&3 != 0 {
				U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
				z = 3
				V = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
				W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
				X = U<<(uint(z)%32)&2016 | V<<8&63488 | int32(uint32(W)>>(uint(z)%32))
				*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(X)
				c = 1
				s = q + c
				t = p + c
				u = r + c
				v = b + 2
				d = n - c
			} else {
				s = q
				t = p
				u = r
				v = b
				d = n
			}
			A = int32(uint32(d) >> 1)
			if A != 0 {
				e = s
				f = t
				g = u
				w = v
				B = A
				for {
					Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
					h = 3
					C = 2016
					Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
					D = 8
					E = 63488
					aa = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
					i = 1
					ab = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
					ac = int32(*(*uint8)(unsafe.Add(a, uint32(e+i))))
					ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
					*(*int32)(unsafe.Add(a, uint32(w))) = Y<<(uint(h)%32)&C | Z<<(uint(D)%32)&E | int32(uint32(aa)>>(uint(h)%32)) | (ab<<(uint(D)%32)&E|ac<<(uint(h)%32)&C|int32(uint32(ad)>>(uint(h)%32)))<<16
					x = 2
					F = f + x
					G = e + x
					H = g + x
					I = w + 4
					J = B - i
					if J != 0 {
						e = G
						f = F
						g = H
						w = I
						B = J
						continue
					}
					break
					break
				}
				K = G
				L = F
				N = H
				O = I
			} else {
				K = s
				L = t
				N = u
				O = v
			}
			if d&1 != 0 {
				ae = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
				P = 3
				af = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
				ag = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
				ah = ae<<(uint(P)%32)&2016 | af<<8&63488 | int32(uint32(ag)>>(uint(P)%32))
				*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(ah)
			} else {
			}
			y = 1
			if uint32(y) < uint32(l) {
				j = j + y
				k = k + 4
				l = l - y
				n = d
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, P, Q, R, S, i, j, k, c, l, n, d, T, o, y, U int32
	var z, p, q, e, A, f, r, g, B, V, C, s, h, D, t, E int32
	var F, W, u, G, H, I, J, K, L, N, v, X, w, O, Y, x int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		P = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		Q = *(*int32)(unsafe.Add(a, uint32(P&3<<2)+uint32(_consts[168])))
		R = *(*int32)(unsafe.Add(a, uint32(l1)))
		S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		i = l2
		j = l3
		k = l4
		c = Q
		l = S
		for {
			n = *(*int32)(unsafe.Add(a, uint32(R+i<<2)))
			d = *(*int32)(unsafe.Add(a, uint32(j)))
			if d&3 != 0 {
				T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
				o = int32(*(*uint8)(unsafe.Add(a, uint32(T+(b+c&255)))))
				y = 3
				U = o<<(uint(y)%32)&2016 | int32(uint32(o)>>(uint(y)%32)) | o<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(U)
				z = 1
				p = n + z
				q = d + 2
				e = l - z
			} else {
				p = n
				q = d
				e = l
			}
			A = int32(uint32(e) >> 1)
			if A != 0 {
				f = p
				r = q
				g = c
				B = A
				for {
					V = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
					C = 255
					s = int32(*(*uint8)(unsafe.Add(a, uint32(V+(b+g&C)))))
					h = 3
					D = 2016
					t = 8
					E = 63488
					F = 1
					W = int32(*(*uint8)(unsafe.Add(a, uint32(f+F))))
					u = int32(*(*uint8)(unsafe.Add(a, uint32(W+(b+int32(uint32(g)>>(uint(t)%32))&C)))))
					G = 16
					*(*int32)(unsafe.Add(a, uint32(r))) = s<<(uint(h)%32)&D | int32(uint32(s)>>(uint(h)%32)) | s<<(uint(t)%32)&E | (u<<(uint(t)%32)&E|u<<(uint(h)%32)&D|int32(uint32(u)>>(uint(h)%32)))<<(uint(G)%32)
					H = f + 2
					I = r + 4
					J = base.I32_rotl(g, G)
					K = B - F
					if K != 0 {
						f = H
						r = I
						g = J
						B = K
						continue
					}
					break
					break
				}
				L = H
				N = I
				v = J
			} else {
				L = p
				N = q
				v = c
			}
			if e&1 != 0 {
				X = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
				w = int32(*(*uint8)(unsafe.Add(a, uint32(X+(b+v&255)))))
				O = 3
				Y = w<<(uint(O)%32)&2016 | int32(uint32(w)>>(uint(O)%32)) | w<<8&63488
				*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(Y)
			} else {
			}
			x = 1
			if uint32(x) < uint32(k) {
				i = i + x
				j = j + 4
				k = k - x
				c = v
				l = e
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, R, S, T, h, i, j, k, l, n, o, p, b, U, A, V int32
	var W, X, q, r, s, t, u, c, B, d, e, f, v, C, Y, g int32
	var D, Z, w, E, aa, x, ab, ac, ad, y, F, G, H, I, J, K int32
	var L, N, O, ae, P, af, ag, ah, z int32
	if 0 < l4 {
		Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		S = *(*int32)(unsafe.Add(a, uint32(l1)))
		T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		h = l2
		i = l3
		j = l4
		k = T
		for {
			l = h << 2
			n = *(*int32)(unsafe.Add(a, uint32(Q+l)))
			o = *(*int32)(unsafe.Add(a, uint32(l+R)))
			p = *(*int32)(unsafe.Add(a, uint32(l+S)))
			b = *(*int32)(unsafe.Add(a, uint32(i)))
			if b&3 != 0 {
				U = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
				A = 3
				V = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
				W = int32(*(*int16)(unsafe.Add(a, uint32(n))))
				X = U<<(uint(A)%32)&2016 | V<<8&63488 | int32(uint32(W)>>(uint(A)%32))
				*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(X)
				q = 2
				r = o + q
				s = n + q
				t = p + q
				u = b + 4
				c = k - 1
			} else {
				r = o
				s = n
				t = p
				u = b
				c = k
			}
			B = int32(uint32(c) >> 1)
			if B != 0 {
				d = r
				e = s
				f = t
				v = u
				C = B
				for {
					Y = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
					g = 3
					D = 2016
					Z = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
					w = 8
					E = 63488
					aa = int32(*(*int16)(unsafe.Add(a, uint32(e))))
					x = 2
					ab = int32(*(*uint16)(unsafe.Add(a, uint32(d+x))))
					ac = int32(*(*uint16)(unsafe.Add(a, uint32(f+x))))
					ad = int32(*(*int16)(unsafe.Add(a, uint32(e+x))))
					*(*int32)(unsafe.Add(a, uint32(v))) = Y<<(uint(g)%32)&D | Z<<(uint(w)%32)&E | int32(uint32(aa)>>(uint(g)%32)) | (ab<<(uint(g)%32)&D|ac<<(uint(w)%32)&E|int32(uint32(ad)>>(uint(g)%32)))<<16
					y = 4
					F = e + y
					G = d + y
					H = f + y
					I = v + w
					J = C - 1
					if J != 0 {
						d = G
						e = F
						f = H
						v = I
						C = J
						continue
					}
					break
					break
				}
				K = G
				L = F
				N = H
				O = I
			} else {
				K = r
				L = s
				N = t
				O = u
			}
			if c&1 != 0 {
				ae = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
				P = 3
				af = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
				ag = int32(*(*int16)(unsafe.Add(a, uint32(L))))
				ah = ae<<(uint(P)%32)&2016 | af<<8&63488 | int32(uint32(ag)>>(uint(P)%32))
				*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(ah)
			} else {
			}
			z = 1
			if uint32(z) < uint32(j) {
				h = h + z
				i = i + 4
				j = j - z
				k = c
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, R, S, T, h, i, j, k, l, n, o, p, b, U, A, V int32
	var W, X, q, r, s, t, u, c, B, d, e, f, v, C, Y, g int32
	var D, Z, w, E, aa, x, ab, ac, ad, y, F, G, H, I, J, K int32
	var L, N, O, ae, P, af, ag, ah, z int32
	if 0 < l4 {
		Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		S = *(*int32)(unsafe.Add(a, uint32(l1)))
		T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		h = l2
		i = l3
		j = l4
		k = T
		for {
			l = h << 2
			n = *(*int32)(unsafe.Add(a, uint32(Q+l)))
			o = *(*int32)(unsafe.Add(a, uint32(l+R)))
			p = *(*int32)(unsafe.Add(a, uint32(l+S)))
			b = *(*int32)(unsafe.Add(a, uint32(i)))
			if b&3 != 0 {
				U = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
				A = 3
				V = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
				W = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
				X = U<<(uint(A)%32)&2016 | V<<8&63488 | int32(uint32(W)>>(uint(A)%32))
				*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(X)
				q = 2
				r = o + q
				s = n + q
				t = p + q
				u = b + 4
				c = k - 1
			} else {
				r = o
				s = n
				t = p
				u = b
				c = k
			}
			B = int32(uint32(c) >> 1)
			if B != 0 {
				d = r
				e = s
				f = t
				v = u
				C = B
				for {
					Y = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
					g = 3
					D = 2016
					Z = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
					w = 8
					E = 63488
					aa = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
					x = 2
					ab = int32(*(*uint16)(unsafe.Add(a, uint32(d+x))))
					ac = int32(*(*uint16)(unsafe.Add(a, uint32(f+x))))
					ad = int32(*(*uint16)(unsafe.Add(a, uint32(e+x))))
					*(*int32)(unsafe.Add(a, uint32(v))) = Y<<(uint(g)%32)&D | Z<<(uint(w)%32)&E | int32(uint32(aa)>>(uint(g)%32)) | (ab<<(uint(g)%32)&D|ac<<(uint(w)%32)&E|int32(uint32(ad)>>(uint(g)%32)))<<16
					y = 4
					F = e + y
					G = d + y
					H = f + y
					I = v + w
					J = C - 1
					if J != 0 {
						d = G
						e = F
						f = H
						v = I
						C = J
						continue
					}
					break
					break
				}
				K = G
				L = F
				N = H
				O = I
			} else {
				K = r
				L = s
				N = t
				O = u
			}
			if c&1 != 0 {
				ae = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
				P = 3
				af = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
				ag = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
				ah = ae<<(uint(P)%32)&2016 | af<<8&63488 | int32(uint32(ag)>>(uint(P)%32))
				*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(ah)
			} else {
			}
			z = 1
			if uint32(z) < uint32(j) {
				h = h + z
				i = i + 4
				j = j - z
				k = c
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, e, p, f, J, K, L, g, h, i, N, O, P, q, Q int32
	var R, c, j, k, r, d, S, s, l, T, U, V, W, X, Y, Z int32
	var aa, ab, t, u, v, w, x, y, z, A, n, B, C, D, E, F int32
	var G, H, I int32
	o = 0
	if l3 <= o {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if p != 0 {
		goto b
	}
	x = l3 & 7
	if 8 <= uint32(l3) {
		goto c
	}
	C = e
d:
	D = x
	E = C
e:
	F = 1
	G = (E + F) & 15
	H = D - F
	if H != 0 {
		D = H
		E = G
		goto e
	}
	I = G
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
a:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = e
	h = o
g:
	i = g << 6
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = h << 2
	Q = *(*int32)(unsafe.Add(a, uint32(l2+q)))
	R = *(*int32)(unsafe.Add(a, uint32(q+l1)))
	c = R
	j = Q
	k = 0
	r = p
h:
	d = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c+d))))
	s = 2
	l = k << (uint(s) % 32)
	T = *(*int32)(unsafe.Add(a, uint32(O+i+l)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(S+(K+T)))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	W = *(*int32)(unsafe.Add(a, uint32(l+(P+i))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(V+(L+W)))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+s))))
	Z = *(*int32)(unsafe.Add(a, uint32(l+(i+N))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y+(J+Z)))))
	ab = U + X + aa
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ab)
	t = r - d
	if t != 0 {
		c = c + 3
		j = j + d
		k = (k + d) & 15
		r = t
		goto h
	}
	u = 1
	v = (g + u) & 15
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	w = h + u
	if w != l3 {
		g = v
		h = w
		goto g
	}
	goto a
c:
	y = e & 15
	z = l3 & 2147483640
i:
	A = 8
	n = y ^ A
	B = z - A
	if B != 0 {
		y = n
		z = B
		goto i
	}
	if x == 0 {
		I = n
		goto f
	}
	C = n
	goto d
}
func Fn22830(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, F, b, G, H, I, J, p, q, K, L, N, O, P, r, Q int32
	var s, d, c, f, t, g, h, i, j, u, k, v, l, w, x, y int32
	var z, e, A, B, C, D, R, E, n, S, T, U int32
	o = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+136))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = o - I
	q = l1 + p
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q
	if base.B2i32(p < 0)^base.B2i32(q < l1) == 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
a:
	return
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if L&8 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = K
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if r == 127 {
		goto f
	}
	n = r
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(n)
	S = n + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	U = T & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(U)
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+128))
	m.T0[O].(func(*base.Module, int32, int32))(m, l0, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
f:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(Q)
	s = o
h:
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	c = 0
	f = 127
	t = -1
i:
	g = l0 + c
	h = int32(*(*int8)(unsafe.Add(a, uint32(g+102))))
	i = int32(*(*int8)(unsafe.Add(a, uint32(g+101))))
	j = int32(*(*int8)(unsafe.Add(a, uint32(g+100))))
	u = base.B2i32(d < j) & base.B2i32(j < f)
	if u != 0 {
		goto j
	}
	k = f
k:
	v = base.B2i32(d < i) & base.B2i32(i < k)
	if v != 0 {
		goto l
	}
	l = k
m:
	w = base.B2i32(d < h) & base.B2i32(h < l)
	if w != 0 {
		goto n
	}
	x = l
o:
	if u != 0 {
		goto p
	}
	y = t
q:
	if v != 0 {
		goto r
	}
	z = y
s:
	if w != 0 {
		goto t
	}
	e = z
u:
	A = c + 3
	if A != 24 {
		c = A
		f = x
		t = e
		goto i
	}
	if e < 0 {
		E = d
		goto v
	}
	B = 1
	C = d + B
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(e+(l0+100)))) = uint8(C)
	D = s + B
	if D != 24 {
		s = D
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	E = R
v:
	n = E + 1
	goto g
j:
	k = j
	goto k
l:
	l = i
	goto m
n:
	x = h
	goto o
p:
	y = c
	goto q
r:
	z = c + 1
	goto s
t:
	e = c + 2
	goto u
}
func Fn23134(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, q, r, j, e, D, k, l, E, s, F, G, H, f, t, d int32
	var u, b, I, n, g, J, v, K, w, c, L, o, x, N, y, O int32
	var P, Q, z, R, A, B, S, T, U, V, W, X, i, C, p int32
	_, _, _, _, _ = G, P, S, U, W
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if q&1 != 0 {
		goto f
	}
	r = q & 30
g:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(r)
	j = l0 + 4
	e = j + h<<6
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if k < 0 {
		goto h
	}
	l = k >> 5
i:
	if l == 0 {
		f = h
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if k&2 != 0 {
		goto j
	}
	s = E
k:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if F != 39 {
		f = h
		goto c
	}
	G = Fn26686(m, l1, e, 0, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = h + 1
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+3204))
	if t <= f {
		p = f
		goto d
	}
	d = f
	u = t
l:
	b = j + d<<6
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < 0 {
		goto m
	}
	g = n >> 5
n:
	if g == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n&2 != 0 {
		goto o
	}
	v = J
p:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if K != 39 {
		goto e
	}
	w = d + 1
	if u <= w {
		goto b
	}
	c = j + w<<6
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if o < 0 {
		goto q
	}
	x = o >> 5
r:
	if x == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o&2 != 0 {
		goto s
	}
	y = N
t:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if O != 39 {
		goto b
	}
	P = Fn26686(m, l1, b, 0, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 0
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if A < z {
		goto u
	}
	B = A >> 5
v:
	S = Fn26686(m, l1, c, z, B)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = d + 2
w:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+3204))
	if i < C {
		d = i
		u = C
		goto l
	}
	p = i
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	return
f:
	r = 2
	goto g
h:
	l = D
	goto i
j:
	s = e + 6
	goto k
a:
	return
b:
	W = Fn26686(m, l1, b, 0, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = d
	goto d
e:
	U = Fn26686(m, l1, b, 0, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = d + 1
	goto w
m:
	g = I
	goto n
o:
	v = b + 6
	goto p
q:
	x = L
	goto r
s:
	y = c + 6
	goto t
u:
	B = R
	goto v
}
func Fn23370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, b, q, i, r, j, c, d, e, k, s, f, g, h, t, l int32
	var n, u, o, v int32
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < p {
		o = -1
		goto e
	}
	if base.B2i32(4294967264 < uint32(l3-32))&base.B2i32(4294967284 <= uint32(l2-13)) == 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q < 2 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(i+b<<2-4)))
	if r != -2147483391 {
		goto a
	}
	if b <= 0 {
		goto a
	}
	j = 0
	c = i
	d = j
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto f
	}
	if base.B2i32(-32769 < l1) == 0 {
		goto i
	}
	if 32767 < l1 {
		goto b
	}
	if e <= l2<<8|l1<<16|l3 {
		goto b
	}
f:
	k = d - 1
	if j-b != k {
		c = c + 4
		d = k
		goto h
	}
a:
	if 0 < b {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return u
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return v - d
e:
	return o
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	return -1
i:
	if e != -2147483391 {
		goto f
	}
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = s + b<<2 - 4
	g = b + 1
l:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto c
	}
	if base.B2i32(-32769 < l1) == 0 {
		goto m
	}
	if 32767 < l1 {
		goto d
	}
	if l2<<8|l1<<16|l3 < h {
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = t + g - 2
	goto e
c:
	l = 1
	n = g - l
	if uint32(l) < uint32(n) {
		f = f - 4
		g = n
		goto l
	}
	goto k
m:
	if h != -2147483391 {
		goto c
	}
	goto d
	goto d
}
func Fn23591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	l = Fn26653(m, l2+f, l0+f)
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
	Fn23741(m, l2+g, l0+g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l2)+236)) = s
	h = 244
	t = Fn26653(m, l2+h, l0+h)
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
	w = Fn23427(m, l2+i, l0+i)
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
	e = Fn25405(m, d)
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
	Fn25407(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn23600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, F, G, h, l, n, o, H, i, c, p, e, q, r, s, t int32
	var I, J, f, u, g, v, w, x, y, z, b, A, K, L, B, N int32
	var C, O, P, D, E, j, Q, R, d int32
	k = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn24872(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == -1 {
		d = k
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l <= 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[169]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = H
	c = k
	p = l
f:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = 0
	if base.B2i32(q < r)&base.B2i32(r < o) != 0 {
		b = c
		goto b
	}
	s = 0
	if base.B2i32(o < s)&base.B2i32(s < q) != 0 {
		b = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t != h {
		b = c
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n+t<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(n+h<<2)))
	if I != J {
		b = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = base.B2i32(uint32(f+51) < 4294967288)
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = base.B2i32(uint32(g+59) < 8)
	if u|v != 0 {
		goto g
	}
	w = c
h:
	if uint32(f+51) < 4294967288 {
		goto i
	}
	x = f*3 + 180
j:
	if uint32(g+59) < 8 {
		goto k
	}
	y = g - 30
l:
	if u&v|base.B2i32(x != y) != 0 {
		goto m
	}
	z = w
n:
	b = z
b:
	A = p - 1
	if A != 0 {
		i = i + 4
		c = b
		p = A
		goto f
	}
	if b == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K + L
	return 0
c:
	return 0
a:
	return d
d:
	B = 0
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B < N {
		d = B
		goto a
	}
	C = l0 + 4
	O = Fn23433(m, C, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O != 0 {
		goto e
	}
	if 0 < D {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return 0
g:
	w = e
	goto h
i:
	x = f - 30
	goto j
k:
	y = g*3 + 180
	goto l
m:
	z = c
	goto n
e:
	E = 0
	if E < D {
		d = E
		goto a
	}
	j = 1
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q < 2 {
		d = j
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R != 0 {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d = j
	goto a
}
func Fn24075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, F, b, J, K, L, v, w, N, O, P, Q, R, S, T int32
	var G, U, x, V, y, W, e, z, X, f, g, A, Y, h, i, j int32
	var B, Z, k, l, n, C, aa, o, p, q, D, ab, r, s, t, E int32
	var ac, u, d, c, ad int32
	var ae, af float64
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < 0 {
		goto j
	}
	F = 1
	if l0 == l1 {
		d = F
		goto b
	}
	b = Fn12103(m, l1, 23938628, 23919884, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto i
	}
	if b == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == L {
		d = F
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if w == 0 {
		goto l
	}
	if v == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, w, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto i
	}
	if P == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if R == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if S != T {
		goto o
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l0)+104))
	af = *(*float64)(unsafe.Add(a, uint32(b)+104))
	if base.F64_eq(ae, af) != 0 {
		goto c
	}
	c = 0
a:
	ad = m.G0
	m.G0 = ad + 32
	return c
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = d
	goto a
i:
	return 0
k:
	c = 0
	goto a
c:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+88)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	if G != U {
		goto p
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	if x != V {
		goto q
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+70)))
	if y != W {
		goto r
	}
	e = 0
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b)+72)))
	if z != X {
		d = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f|g == 0 {
		h = 1
		goto d
	}
	A = 0
	if base.B2i32(f != A)^base.B2i32(g != A) != 0 {
		h = A
		goto d
	}
	if f == g {
		h = 1
		goto d
	}
	Y = Fn27942(m, f, g, base.I32_extend16_s(x)<<3)
	a = m.M
	h = base.B2i32(Y == 0)
d:
	if h == 0 {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i|j == 0 {
		k = 1
		goto e
	}
	B = 0
	if base.B2i32(i != B)^base.B2i32(j != B) != 0 {
		k = B
		goto e
	}
	if i == j {
		k = 1
		goto e
	}
	Z = Fn27942(m, i, j, base.I32_extend16_s(y)<<2)
	a = m.M
	k = base.B2i32(Z == 0)
e:
	if k == 0 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l|n == 0 {
		o = 1
		goto f
	}
	C = 0
	if base.B2i32(l != C)^base.B2i32(n != C) != 0 {
		o = C
		goto f
	}
	if l == n {
		o = 1
		goto f
	}
	aa = Fn27942(m, l, n, base.I32_extend16_s(z)<<3)
	a = m.M
	o = base.B2i32(aa == 0)
f:
	if o == 0 {
		d = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if p|q == 0 {
		r = 1
		goto g
	}
	D = 0
	if base.B2i32(p != D)^base.B2i32(q != D) != 0 {
		r = D
		goto g
	}
	if p == q {
		r = 1
		goto g
	}
	ab = Fn27942(m, p, q, base.I32_extend16_s(G)<<3)
	a = m.M
	r = base.B2i32(ab == 0)
g:
	if r == 0 {
		d = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s|t == 0 {
		u = 1
		goto h
	}
	E = 0
	if base.B2i32(s != E)^base.B2i32(t != E) != 0 {
		u = E
		goto h
	}
	if s == t {
		u = 1
		goto h
	}
	ac = Fn27942(m, s, t, base.I32_extend16_s(x+y+z))
	a = m.M
	u = base.B2i32(ac == 0)
h:
	d = u
	goto b
l:
	if v == 0 {
		goto c
	}
	c = 0
	goto a
m:
	c = 0
	goto a
n:
	c = 0
	goto a
o:
	c = 0
	goto a
p:
	c = 0
	goto a
q:
	c = 0
	goto a
r:
	c = 0
	goto a
}
func Fn24571(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var d, s, b, t, u, v, w, x, y, z, A, B, C, g, h, i int32
	var j, D, E, F, G, H, I, k, l, J, K, L, N, n, O, o int32
	var p, P, Q, R, S, c int32
	var q, e, f, T, r float64
	d = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if t == d {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn26494(m, 25704324)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if v != 0 {
		goto g
	}
	Fn24572(m, l0, b+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = *(*int32)(unsafe.Add(a, _consts[170]))
	Fn27779(m, z)
	a = m.M
	if 0 < y {
		c = d
		goto b
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	q = *(*float64)(unsafe.Add(a, uint32(A)+8))
	if base.F64_lt(l1, q) == 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Fn24917(m, l3, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	g = l0 + 132
	h = l0 + 128
	i = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	D = *(*int32)(unsafe.Add(a, uint32(j)+68))
	E = *(*int32)(unsafe.Add(a, uint32(j)+72))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+36))
	H = m.T0[G].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, i, l1, D, E, l2, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	J = *(*int32)(unsafe.Add(a, uint32(l)+68))
	K = *(*int32)(unsafe.Add(a, uint32(l)+72))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+36))
	n = m.T0[N].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, k, l1, J, K, l2, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if H != 0 {
		goto k
	}
	if n != 0 {
		goto l
	}
	c = 0
b:
	m.G0 = b + 32
	return c
a:
	return 0
g:
	w = *(*int32)(unsafe.Add(a, _consts[170]))
	Fn27779(m, w)
	a = m.M
	goto h
i:
	if l2 == 0 {
		goto c
	}
	if base.F64_ne(l1, q) != 0 {
		goto c
	}
	goto j
d:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn24918(m, l3, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn24919(m, l3, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = 1
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = r
	o = h
	p = g
	goto d
l:
	T = *(*float64)(unsafe.Add(a, uint32(b)+8))
	r = T
	goto e
m:
	if base.F64_gt(e, f) != 0 {
		r = f
		goto e
	}
	c = 0
	goto b
k:
	e = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if n != 0 {
		goto n
	}
f:
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = e
	o = g
	p = h
	goto d
n:
	f = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_lt(e, f) == 0 {
		goto m
	}
	goto f
	goto f
}
func Fn24647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, Y, g, Z, z, A, aa, q, B, C, D, r, s, E, ab, F int32
	var c, t, ac, G, H, h, e, ad, u, ae, I, i, af, J, v, ag int32
	var K, j, w, L, N, ah, k, O, P, Q, l, ai, R, n, aj, S int32
	var T, f, o, ak, x, U, al, V, am, b, d, an, ao, W, ap, y int32
	var X int32
	_ = an
	p = 0
	Y = m.G0
	g = Y - 16
	m.G0 = g
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if p < Z {
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if z&1 != 0 {
		goto d
	}
	A = z & 30
e:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(A)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q < 0 {
		goto f
	}
	B = q >> 5
g:
	if B <= 0 {
		goto b
	}
	C = 6
	D = q
	r = 1
	s = p
	E = p
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D&2 != 0 {
		goto i
	}
	F = ab
j:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(F+s))))
	if r&1 != 0 {
		goto k
	}
	t = c
l:
	ac = base.B2i32(c == 39)
	G = r ^ 1
	H = ac & G
	if c == 39 {
		b = H
		d = t
		goto a
	}
	if G&1 != 0 {
		b = H
		d = t
		goto a
	}
	h = 1
	e = c & 65535
	if 127 < uint32(e) {
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))))
	if ad == 0 {
		goto n
	}
	u = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if I < u {
		goto o
	}
	i = I >> 5
p:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if J&2 != 0 {
		goto q
	}
	v = af
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = base.I32_extend16_s(J)
	if K < 0 {
		goto s
	}
	j = K >> 5
t:
	if u < j {
		goto u
	}
	w = j
v:
	L = v + w<<1
	N = 0
	ah = m.G0
	k = ah - 16
	m.G0 = k
	*(*uint16)(unsafe.Add(a, uint32(k)+14)) = uint16(e)
	O = j - w
	if i < O {
		goto w
	}
	P = O
x:
	Q = 0
	if Q <= i {
		goto y
	}
	l = Q
z:
	if l <= 0 {
		f = N
		goto c
	}
	if e&63488 == 55296 {
		goto A
	}
	R = l << 1
	n = L
B:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if e == aj {
		goto C
	}
	S = 2
	T = R - S
	if T != 0 {
		R = T
		n = n + S
		goto B
	}
	f = N
c:
	m.G0 = k + 16
	if f != 0 {
		goto D
	}
	o = -1
E:
	if o == -1 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if x < 0 {
		goto G
	}
	U = x >> 5
H:
	if uint32(U) <= uint32(o) {
		b = h
		d = 65535
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if x&2 != 0 {
		goto I
	}
	V = al
J:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1+V))))
	b = h
	d = am
a:
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(d)
	an = Fn26628(m, l1, g+14, 0, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto K
	}
	W = E + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if y < 0 {
		goto L
	}
	X = y >> 5
M:
	if W < X {
		D = y
		r = b
		s = s + 2
		E = W
		goto h
	}
	if b != 0 {
		goto b
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
b:
	m.G0 = g + 16
	return
d:
	A = 2
	goto e
f:
	B = aa
	goto g
i:
	F = l0 + C
	goto j
k:
	t = 39
	goto l
m:
	b = h
	d = c
	goto a
n:
	b = h
	d = c
	goto a
o:
	i = ae
	goto p
q:
	v = l2 + 6
	goto r
s:
	j = ag
	goto t
u:
	w = u
	goto v
w:
	P = i
	goto x
y:
	l = P
	goto z
A:
	ai = Fn26890(m, L, l, k+14, 1)
	a = m.M
	f = ai
	goto c
C:
	f = n
	goto c
D:
	o = (f - v) >> 1
	goto E
G:
	U = ak
	goto H
I:
	V = l3 + C
	goto J
K:
	return
L:
	X = ap
	goto M
}
func Fn25081(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, e, h, c, d, f, i, n, z, o, p, A, q, j, B, r int32
	var s, t, u, v, w, g, C, x, b, y, D, k int32
	l = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e+h))))
	if uint32(c) < 204 {
		k = l
		goto b
	}
	if c != 234 {
		goto c
	}
d:
	d = 65533
	f = h + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if f == i {
		b = d
		goto a
	}
	if 224 <= uint32(c) {
		goto e
	}
	w = f
	g = c & 31
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(w+e))))
	x = C ^ -128
	if 63 < uint32(x&255) {
		b = d
		goto a
	}
	if 1023 < uint32(g) {
		goto g
	}
	if uint32(g) < 12 {
		goto h
	}
	b = x&255 | g<<6
a:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>5))+uint32(_consts[172]))))
	if y == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[173])))
	k = int32(uint32(D)>>(uint(b)%32)) & 1
b:
	return k
c:
	if uint32((c+28)&255) < 10 {
		k = l
		goto b
	}
	goto d
e:
	if uint32(c) <= 239 {
		goto j
	}
	if 244 < uint32(c) {
		b = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	A = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(p)>>4))+uint32(_consts[174]))))
	q = c - 240
	if int32(uint32(A)>>(uint(q)%32))&1 == 0 {
		b = d
		goto a
	}
	j = h + 2
	if j == i {
		b = d
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j+e))))
	r = B ^ -128
	if 63 < uint32(r&255) {
		b = d
		goto a
	}
	s = r
	t = j
	u = p&63 | q<<6
k:
	v = t + 1
	if v == i {
		b = d
		goto a
	}
	w = v
	g = s&255 | u<<6
	goto f
j:
	n = c & 15
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[175]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	if int32(uint32(z)>>(uint(int32(uint32(o)>>5))%32))&1 == 0 {
		b = d
		goto a
	}
	s = o & 63
	t = f
	u = n
	goto k
g:
	b = int32(uint32(g)>>4) + 55232
	goto a
h:
	return 0
i:
	return 0
}
func Fn25319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, K, c, L, N, d, O, o, p, P, Q, R, i, S, e, T int32
	var U, q, r, s, t, u, v, w, V, x, f, j, W, y, g, z int32
	var A, X, Y, Z, B, C, D, E, h, aa, ab, F, k, G, ac, ad int32
	var l, b, ae, af, H, I, J, ag int32
	_ = aa
	n = 0
	if l2 == n {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c < L {
		goto g
	}
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
a:
	return 0
f:
	return 0
g:
	N = m.G0
	d = N - 16
	m.G0 = d
	Fn26494(m, 25705588)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	p = *(*int32)(unsafe.Add(a, _consts[176]))
	if p == o {
		goto h
	}
	i = p
i:
	S = m.G0
	e = S - 16
	m.G0 = e
	if 0 <= c {
		goto j
	}
k:
	q = 0
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	r = q + 1
m:
	s = *(*int32)(unsafe.Add(a, uint32(i)+140))
	t = e + 12
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = u + 1
	w = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if w <= v {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	x = 12
	f = V + u*x + x
	j = v
o:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= W {
		goto p
	}
	y = j + 1
	if y < w {
		f = f + 12
		j = y
		goto o
	}
	g = 0
c:
	if g != 0 {
		goto q
	}
	A = 25705504
	X = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	if X != 0 {
		l = A
		goto d
	}
	Y = 2
	*(*uint16)(unsafe.Add(a, _consts[178])) = uint16(Y)
	*(*int32)(unsafe.Add(a, _consts[179])) = 24307284
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	if Z != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[181]))
	if B == 0 {
		goto r
	}
	D = B
s:
	E = *(*int32)(unsafe.Add(a, _consts[182]))
	if E == 32 {
		goto t
	}
	F = D
	k = E
u:
	*(*int32)(unsafe.Add(a, _consts[182])) = k + 1
	G = F + k<<2
	*(*int32)(unsafe.Add(a, uint32(G+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 17302
e:
	ac = 1
	*(*uint8)(unsafe.Add(a, _consts[177])) = uint8(ac)
	l = A
d:
	m.G0 = e + 16
	b = l
v:
	ae = *(*int32)(unsafe.Add(a, _consts[183]))
	Fn27779(m, ae)
	a = m.M
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c + 1
	if l1 != 0 {
		goto w
	}
x:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if J&17 != 0 {
		goto a
	}
	if J&2 != 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	return ag
b:
	return 0
h:
	P = Fn25309(m, d+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		b = n
		goto v
	}
	R = *(*int32)(unsafe.Add(a, _consts[176]))
	i = R
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(i)+140))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if c < U {
		q = c
		goto l
	}
	goto k
z:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l = ad
	goto d
n:
	g = 0
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	g = f
	goto c
q:
	z = r - 1
	if 0 < z {
		r = z
		goto m
	}
	goto z
r:
	C = 25709212
	*(*int32)(unsafe.Add(a, _consts[181])) = C
	D = C
	goto s
t:
	h = Fn27979(m, 260, 1)
	a = m.M
	if h == 0 {
		goto e
	}
	aa = 25709200
	ab = *(*int32)(unsafe.Add(a, _consts[181]))
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	*(*int32)(unsafe.Add(a, _consts[181])) = h
	F = h
	k = 0
	goto u
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if H < 0 {
		goto A
	}
	I = H >> 5
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto x
A:
	I = af
	goto B
y:
	return b + 6
}
func Fn25401(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var v, w, x, f, y, z, A, B, C, D, c, E, F, G, g, H int32
	var h, i, I, J, K, L, N, O, P, Q, j, R, S, T, U, V int32
	var k, l, n, d, e, o, p, W, q, X, r, s, t int32
	var b, u int64
	if l1 < 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
e:
	b = l1
	c = 0
f:
	if b == 0 {
		goto g
	}
	u = base.I64_div_s(b, int64(10))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = Fn25396(m, l0, E+2, 0, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto h
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N <= 0 {
		b = u
		c = c - 1
		goto f
	}
a:
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = k + c
	n = k - 1
	if n <= l {
		goto a
	}
	d = l
	e = n
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = o + d
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = o + e
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(W)
	r = 1
	s = d + r
	t = e - r
	if s < t {
		d = s
		e = t
		goto j
	}
	goto a
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	P = Fn25396(m, l0, O+2, 0, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = 48
	*(*uint8)(unsafe.Add(a, uint32(j+R))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(T+U))) = uint8(V)
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	w = Fn25396(m, l0, v+2, 0, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto k
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D <= 0 {
		goto e
	}
	goto a
b:
	return
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 45
	*(*uint8)(unsafe.Add(a, uint32(f+y))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(A+B))) = uint8(C)
	goto l
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = base.I32_wrap_i64(b - u*10)
	i = base.I32_extend8_s(h) >> 7
	I = h ^ i - i + 48
	*(*uint8)(unsafe.Add(a, uint32(g+H))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(J+K))) = uint8(L)
	goto i
}
func Fn25631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, b, D, E, q, F, k, f, G, r, H, I, s, J, t, l int32
	var K, L, N, u, v, O, P, Q, w, c, R, g, h, S, x, d int32
	var T, e, i, U, n, o, y, j, z, V, W, X, A, p, Y, Z int32
	var aa, ab int32
	var B int64
	_, _ = Y, aa
	C = m.G0
	b = C - 112
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < D {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if E&1 != 0 {
		goto f
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if q&17 != 0 {
		goto c
	}
	if l1 == l2 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	k = base.I32_extend16_s(q)
	if k&2 != 0 {
		goto g
	}
	f = F
h:
	if f != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
b:
	m.G0 = b + 112
	return l1
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 24307284
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = B
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(s)
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k < s {
		goto j
	}
	t = k >> 5
k:
	if r < 0 {
		goto l
	}
	l = r >> 5
m:
	K = Fn25670(m, b+12, t+l, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto n
	}
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w != 0 {
		goto p
	}
q:
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < W {
		goto r
	}
s:
	aa = Fn26647(m, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
g:
	f = l2 + 6
	goto h
j:
	t = J
	goto k
l:
	l = G
	goto m
a:
	return 0
n:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if u < 0 {
		goto t
	}
	v = u >> 5
u:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+76))
	m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, f, f+v<<1, l3, b+48, b+12, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
t:
	v = N
	goto u
p:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = (R - w) >> 1
	if g < -1 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if h&16 == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = h & 2
	if x != 0 {
		goto v
	}
	d = S
w:
	if g == -1 {
		goto x
	}
	if g < d {
		goto y
	}
	y = d
z:
	j = y
A:
	if j <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	z = h | -32
C:
	V = z & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(V)
d:
	goto q
v:
	d = 29
	goto w
x:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x != 0 {
		goto D
	}
	e = T
E:
	if d <= 0 {
		o = e
		goto e
	}
	i = e
F:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if U == 0 {
		o = i
		goto e
	}
	n = i + 2
	if uint32(n) < uint32(e+d<<1) {
		i = n
		goto F
	}
	o = n
e:
	j = (o - e) >> 1
	goto A
D:
	e = c + 6
	goto E
y:
	y = g
	goto z
B:
	z = h&31 | j<<5
	goto C
r:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A = int32(*(*int16)(unsafe.Add(a, uint32(b)+52)))
	if A < 0 {
		goto G
	}
	p = A >> 5
H:
	Y = Fn26684(m, l1, l-p, 2147483647, b+48, 0, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto s
G:
	p = X
	goto H
}
func Fn25858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, l, E, F, G, r, s, t, d, u, n, H, I, J, b, K int32
	var e, f, v, o, L, N, O, c, P, Q, R, S, T, U, w, V int32
	var x, W, y, g, h, z, X, Y, i, Z, aa, j, A, ab, ac, B int32
	var C, ad, p, ae, k, q int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+112))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	r = G + 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = l - 1
	if s < t {
		goto g
	}
h:
	q = 0
b:
	return q
g:
	d = s
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = 0
	if d < n {
		b = n
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if H <= d {
		b = n
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I+d<<2)))
	b = J
c:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = K + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	if e < l {
		goto j
	}
	k = e
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if k < t {
		d = k
		goto i
	}
	goto h
j:
	f = e
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 0
	if f < o {
		c = o
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if L <= f {
		c = o
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+f<<2)))
	c = O
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P != Q {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != S {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T != U {
		goto a
	}
	if r <= 0 {
		q = 1
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = 0
	g = y
	h = y
m:
	z = 0
	if g < W {
		goto n
	}
	i = z
o:
	if g < V {
		goto p
	}
	j = z
q:
	if i == j {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A != i {
		goto r
	}
f:
	if j == A {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j != ac {
		goto a
	}
e:
	B = 1
	C = g + B
	if r != C {
		g = C
		h = h + 4
		goto m
	}
	q = B
	goto b
s:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = ae + 1
	goto k
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = ad + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	if p < l {
		f = p
		goto l
	}
	goto s
n:
	X = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X+h)))
	i = Y
	goto o
p:
	Z = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+h)))
	j = aa
	goto q
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i != ab {
		goto a
	}
	goto f
	goto f
}
func Fn25860(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, aC, d, b, aD, C, aE, aF, Q, R, S, T, aG, i, aH, j int32
	var U, aI, k, aJ, aK, aL, aM, aN, aO, V, aP, W, aQ, X, l, n int32
	var Y, aR, aS, o, aT, aU, p, Z, aV, aW, aa, ab, aX, D, aY, q int32
	var E, ac, r, ad, aZ, ae, f, a0, a1, a2, e, a3, a4, F, a5, a6 int32
	var a7, G, a8, a9, ba, H, bb, bc, bd, be, bf, af, bg, bh, bi, ag int32
	var h, ah, I, bj, bk, bl, J, ai, g, K, s, bm, bn, bo, t, aj int32
	var bp, bq, ak, al, am, an, c, br, L, bs, bt, ao, ap, aq, ar, bu int32
	var u, bv, v, as, bw, w, bx, by, bz, bA, bB, bC, at, bD, au, bE int32
	var av, x, y, aw, bF, bG, z, bH, bI, A, ax, bJ, bK, ay, az, bL int32
	var N, bM, B, O, aA int32
	var aB int64
	P = 0
	aC = m.G0
	d = aC - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 3
	b = d + 24
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+112))
	Q = Fn25843(m, aF)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = C - 1
	if R < S {
		goto l
	}
m:
	E = 0
d:
	if E != 0 {
		goto n
	}
	aA = P
o:
	m.G0 = d + 32
	return aA
l:
	T = R
p:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = Fn27009(m, aG, T)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	j = aH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j < C {
		goto q
	}
	q = j
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q < S {
		T = q
		goto p
	}
	goto m
q:
	U = j
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = Fn27009(m, aI, U)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aJ != aK {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aL != aM {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aN != aO {
		goto a
	}
	if Q <= 0 {
		E = 1
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = 0
	l = X
	n = X
t:
	Y = 0
	if l < aQ {
		goto u
	}
	o = Y
v:
	if l < aP {
		goto w
	}
	p = Y
x:
	if o == p {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z != o {
		goto y
	}
z:
	if p == Z {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p != aW {
		goto a
	}
e:
	aa = 1
	ab = l + aa
	if Q != ab {
		l = ab
		n = n + 4
		goto t
	}
	E = aa
	goto d
A:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	q = aY + 1
	goto r
a:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = aX + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if D < C {
		U = D
		goto s
	}
	goto A
u:
	aR = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+n)))
	o = aS
	goto v
w:
	aT = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+n)))
	p = aU
	goto x
y:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o != aV {
		goto a
	}
	goto z
n:
	ac = P
B:
	aB = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aB
	r = 0
	ad = d + 8
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if f < r {
		e = r
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if a0 <= f {
		e = r
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+f<<2)))
	e = a2
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn27010(m, a3, f)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if e != 0 {
		goto C
	}
D:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+112))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+24))
	ag = bi + 3
	if 0 < af {
		goto E
	}
F:
	am = 1
	an = ac + am
	c = d + 24
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(br)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+112))
	ao = Fn25843(m, bt)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = L - am
	if ap < aq {
		goto G
	}
H:
	O = 0
g:
	if O != 0 {
		ac = an
		goto B
	}
	aA = an
	goto o
b:
	return 0
C:
	F = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if F != 0 {
		goto I
	}
J:
	G = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if G != 0 {
		goto K
	}
L:
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H != 0 {
		goto M
	}
N:
	Fn24872(m, e)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	goto D
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	m.T0[a6].(func(*base.Module, int32))(m, F)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto J
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.T0[a9].(func(*base.Module, int32))(m, G)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	goto L
M:
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.T0[bc].(func(*base.Module, int32))(m, H)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	goto N
E:
	h = r
O:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = 0
	if h < I {
		J = I
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if bj <= h {
		J = I
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+h<<2)))
	J = bl
h:
	if base.B2i32(ag <= 0) == 0 {
		goto P
	}
Q:
	al = h + 1
	if al != af {
		h = al
		goto O
	}
	goto F
P:
	ai = 0
	g = ai
	K = ai
R:
	s = *(*int32)(unsafe.Add(a, uint32(J)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if g < bm {
		goto S
	}
	t = 0
T:
	if t == f {
		goto U
	}
	aj = t - base.B2i32(f < t)
V:
	if g < 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bp <= g {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(bq+g<<2))) = aj
i:
	ak = g + 1
	if ag != ak {
		g = ak
		K = K + 4
		goto R
	}
	goto Q
S:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+K)))
	t = bo
	goto T
U:
	aj = aZ
	goto V
G:
	ar = ap
W:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = Fn27009(m, bu, ar)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	v = bv + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	if v < L {
		goto X
	}
	B = v
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B < aq {
		ar = B
		goto W
	}
	goto H
X:
	as = v
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = Fn27009(m, bw, as)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	by = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bx != by {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bz != bA {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bB != bC {
		goto c
	}
	if ao <= 0 {
		O = 1
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = 0
	x = av
	y = av
aa:
	aw = 0
	if x < bE {
		goto ab
	}
	z = aw
ac:
	if x < bD {
		goto ad
	}
	A = aw
ae:
	if z == A {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax != z {
		goto af
	}
k:
	if A == ax {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != bK {
		goto c
	}
j:
	ay = 1
	az = x + ay
	if ao != az {
		x = az
		y = y + 4
		goto aa
	}
	O = ay
	goto g
ag:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	B = bM + 1
	goto Y
c:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = bL + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	if N < L {
		as = N
		goto Z
	}
	goto ag
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(au)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+y)))
	z = bG
	goto ac
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(at)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+y)))
	A = bI
	goto ae
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z != bJ {
		goto c
	}
	goto k
	goto k
}
func Fn26002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, o, g, B, C, c, h, i, D, p, d, q, r, E, s, j int32
	var F, G, e, k, l, H, t, f, u, v, I, w, n, x, J, K int32
	var y, z, A, L int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+500)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+492)) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if o != 0 {
		goto c
	}
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	s = C
e:
	*(*uint8)(unsafe.Add(a, uint32(l1)+504)) = uint8(s)
	if o != 0 {
		goto f
	}
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	w = G
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+496)) = 0
	n = w & 1
	*(*int32)(unsafe.Add(a, uint32(l1)+508)) = n
	*(*uint8)(unsafe.Add(a, uint32(l1)+505)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(l1)+506)) = uint8(n)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if x != 0 {
		goto i
	}
	y = l1 + 4
	z = 20
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+488)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+484)) = y
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	L = base.B2i32(A == 1) | base.B2i32(A == 6)
	*(*uint8)(unsafe.Add(a, uint32(l1)+2528)) = uint8(L)
	return
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if c <= 0 {
		goto l
	}
	h = g
	i = b
m:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < D {
		d = i
		goto a
	}
	p = i + 1
	if c != p {
		h = h + 8
		i = p
		goto m
	}
	d = c
a:
	q = c - 1
	if d < q {
		goto n
	}
	r = q
o:
	E = *(*int32)(unsafe.Add(a, uint32(g+r<<3)+4))
	s = E
	goto e
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B <= 0 {
		goto k
	}
	goto d
l:
	d = b
	goto a
n:
	r = d
	goto o
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if e <= 0 {
		goto q
	}
	k = j
	l = 0
r:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < H {
		f = l
		goto b
	}
	t = l + 1
	if e != t {
		k = k + 8
		l = t
		goto r
	}
	f = e
b:
	u = e - 1
	if f < u {
		goto s
	}
	v = u
t:
	I = *(*int32)(unsafe.Add(a, uint32(j+v<<3)+4))
	w = I
	goto h
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if F <= 0 {
		goto p
	}
	goto g
q:
	f = 0
	goto b
s:
	v = f
	goto t
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = base.I32_div_u_s(J, int32(24))
	y = x
	z = K
	goto j
}
func Fn26029(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, h, o, p, q, c, d, e, i, b, j, r, s, t, u, k int32
	var v, w, f, l, g int32
	if uint32(l0) <= 55295 {
		goto d
	}
	if uint32(l0) <= 65535 {
		goto e
	}
	if 1114111 < uint32(l0) {
		c = 3596
		goto a
	}
	if 919551 < uint32(l0) {
		c = 13540
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[185]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+p<<1)+uint32(_consts[184]))))
	c = l0&31 + q<<2
a:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[184]))))
	if d&8 == 0 {
		goto f
	}
	e = int32(uint32(d)>>3) & 8190
	i = e + 24075186
	b = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[186]))))
	if d&2 == 0 {
		goto b
	}
	if b&16 == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b&15)+uint32(_consts[187]))))
	if b&256 != 0 {
		goto g
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(i+j<<1))))
	f = r
h:
	if b&1024 != 0 {
		goto i
	}
	l = f
j:
	g = l + l0
c:
	return g
d:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[184]))))
	c = l0&31 + n<<2
	goto a
e:
	if uint32(l0) < 56320 {
		goto k
	}
	h = 0
l:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+h)+uint32(_consts[184]))))
	c = l0&31 + o<<2
	goto a
k:
	h = 640
	goto l
f:
	if d&2 == 0 {
		g = l0
		goto c
	}
	return l0 + base.I32_extend16_s(d)>>7
g:
	k = i + j<<2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	f = v<<16 | w
	goto h
b:
	if b&1 == 0 {
		g = l0
		goto c
	}
	if b&256 != 0 {
		t = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[188]))))
		u = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[189]))))
		return t<<16 | u
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[188]))))
	return s
i:
	l = 0 - f
	goto j
}
func Fn26070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, c, w, x, b, y, z, d, i, e, A, j, k, B, l, C int32
	var n, D, f, E, o, g, F, p, q, r, G, H, s, I, t, u int32
	var J, K, L, N, h int32
	_, _ = G, J
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < w {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 < x {
		h = 30
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if b != y {
		goto e
	}
	if b != 0 {
		goto f
	}
	d = 1024
g:
	if 536870911 < uint32(d) {
		goto h
	}
	i = d << 3
i:
	e = Fn25405(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if j <= 0 {
		goto d
	}
	k = j << 3
	if k == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	base.MemoryCopy(m, e, B, k)
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = n + 1
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < D {
		goto a
	}
	f = e + n<<3
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if o < 0 {
		goto n
	}
	g = o >> 5
o:
	if 65535 < g {
		h = 8
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if p < 0 {
		goto p
	}
	q = p >> 5
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(g)
	r = l0 + 8
	G = Fn26628(m, r, c+14, 0, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	s = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if t < s {
		goto r
	}
	u = t >> 5
s:
	J = Fn26686(m, r, l1, s, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < L {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if N&1 == 0 {
		goto a
	}
j:
	h = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
a:
	m.G0 = c + 16
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = z + b<<3
	goto m
f:
	d = b << 2
	goto g
h:
	i = -1
	goto i
b:
	return
k:
	Fn24872(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto l
n:
	g = E
	goto o
p:
	q = F
	goto q
r:
	u = I
	goto s
}
func Fn26594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, N, d, r, s, O, P, Q, f, t, R, S, u, T, U, v int32
	var V, g, w, b, n, W, X, x, Y, y, e, Z, aa, z, h, o int32
	var ab, ac, A, ad, B, i, p, C, ae, af, ag, q, D, E, F, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, G, ar, j, H, as, at, I int32
	var au, av, J, aw, k, K, c, ax, ay, L int32
	_, _ = af, ai
	l = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N <= l {
		goto h
	}
	L = 0
i:
	return L
h:
	if uint32(l0-4096) <= 26 {
		goto j
	}
	j = 0
	if l0 < j {
		k = j
		goto d
	}
	if uint32(l0) <= 75 {
		goto k
	}
	if uint32(l0) < 4096 {
		k = j
		goto d
	}
	if uint32(l0) <= 4122 {
		goto l
	}
	if uint32(l0) <= 16383 {
		goto m
	}
	if 16397 < uint32(l0) {
		goto n
	}
	J = l0 - 16384
	if 13 <= uint32(J) {
		k = j
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[190]))))
	k = aw
d:
	c = k
b:
	ax = Fn26595(m, c, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	L = ax
	goto i
j:
	d = l0 * 12
	r = d + 25707808
	s = d + 25658900
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	if O == 2 {
		goto g
	}
	P = Fn26496(m, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto g
	}
	f = 0
	if l0 < f {
		g = f
		goto e
	}
	if uint32(l0) <= 75 {
		goto o
	}
	if uint32(l0) < 4096 {
		g = f
		goto e
	}
	if uint32(l0) <= 4122 {
		goto p
	}
	if uint32(l0) <= 16383 {
		goto q
	}
	if 16397 < uint32(l0) {
		goto r
	}
	v = l0 - 16384
	if 13 <= uint32(v) {
		g = f
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[190]))))
	g = V
e:
	b = g
c:
	n = Fn26595(m, b, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < X {
		goto f
	}
	x = Fn25405(m, 152)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if x == 0 {
		goto s
	}
	y = 0
	e = Fn26529(m, x, y, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	z = base.I32_div_s(aa, int32(2))
	if 0 < z {
		goto t
	}
u:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if ah&1 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	al = Fn26540(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn24872(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(r-48904))) = ao
	Fn26497(m, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	return aq
g:
	G = *(*int32)(unsafe.Add(a, uint32(r-48904)))
	if 0 < G {
		goto w
	}
x:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	return ar
a:
	return 0
r:
	if l0&2147483646 == 28672 {
		goto y
	}
	w = 0
z:
	b = w
	goto c
o:
	t = l0 * 12
	R = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193])))
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194])))
		b = S
		goto c
	}
	b = 2
	goto c
p:
	u = l0 * 20
	T = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[195])))
	if T == 0 {
		U = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196])))
		b = U
		goto c
	}
	b = 2
	goto c
q:
	b = base.B2i32(l0&12287 == 8192)
	goto c
y:
	w = 2
	goto z
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto f
t:
	h = l
	o = l
A:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+h<<3+4)))
	A = ac - 1
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B = *(*int32)(unsafe.Add(a, uint32(ad+h<<3)))
	if B <= A {
		goto B
	}
	E = o
C:
	F = h + 1
	if F != z {
		h = F
		o = E
		goto A
	}
	goto u
B:
	i = B
	p = o
D:
	C = Fn26712(m, i, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if p != C {
		goto E
	}
	q = p
F:
	D = i + 1
	if A+1 != D {
		i = D
		p = q
		goto D
	}
	E = q
	goto C
E:
	af = Fn26533(m, e, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = C
	goto F
v:
	ai = Fn26575(m, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192]))) = e
	Fn26125(m, 16, 18077)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	goto x
n:
	if l0&2147483646 == 28672 {
		goto G
	}
	K = 0
H:
	c = K
	goto b
k:
	H = l0 * 12
	as = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[193])))
	if as == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[194])))
		c = at
		goto b
	}
	c = 2
	goto b
l:
	I = l0 * 20
	au = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[195])))
	if au == 0 {
		av = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[196])))
		c = av
		goto b
	}
	c = 2
	goto b
m:
	c = base.B2i32(l0&12287 == 8192)
	goto b
G:
	K = 2
	goto H
}
func Fn27271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, c, b, h, k, g, e, f, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, d, l, n, o, p, q, r int32
	var I int32
	i = 0
	if l2 <= i {
		goto c
	}
	c = l0
	b = l1
	h = i
	k = l2 + 1
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != 0 {
		goto e
	}
	q = b
	r = h
f:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(I)
	return r
c:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	return j
e:
	e = int32(uint32(g) >> 16)
	f = e & 255
	if uint32(f-129) <= 12 {
		goto g
	}
	if uint32(f-144) <= 9 {
		goto h
	}
	if uint32(f-160) <= 63 {
		goto i
	}
	if g&15728640 == 14680064 {
		goto j
	}
	if uint32(f-240) <= 4 {
		goto k
	}
	if uint32(f) < 245 {
		goto b
	}
	if f == 255 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(e)
	E = 157
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = int32(uint32(F) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(H)
	d = 4
a:
	l = d + b
	n = d + h
	o = 1
	p = k - o
	if o < p {
		c = c + 4
		b = l
		h = n
		k = p
		goto d
	}
	q = l
	r = n
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(s)
	d = 2
	goto a
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(v)
	d = 3
	goto a
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(e)
	w = 154
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(x)
	d = 3
	goto a
j:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(e)
	y = 155
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(z)
	d = 3
	goto a
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(e)
	A = 156
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = int32(uint32(B) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(D)
	d = 4
	goto a
b:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
	d = 1
	goto a
}
func Fn27379(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ak, D, al, b, am, u, v, E, an, F, k, ao, w, l, G, x int32
	var H, I, n, ap, J, K, f, L, aq, o, ar, N, O, as, P, Q int32
	var R, S, p, at, y, q, T, z, U, V, r, au, W, X, A, B int32
	var e, Y, Z, aa, c, d, av, ab, aw, ac, ax, ad, ae, ay, af, az int32
	var C, aA, ag, aB, aC, ah, aD, i, g, aE, s, aF, aG, aH, ai, aI int32
	var j, h, aJ, t, aK, aL, aM, aj int32
	var aN, aO, aP, aQ int64
	ak = l2
	D = 0
	al = m.G0
	b = al - 432
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ak)
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	Fn2143(m, b+48)
	a = m.M
	am = 7936
	*(*uint16)(unsafe.Add(a, uint32(b+276))) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(b+272))) = D
	u = b + 48
	v = base.I32_wrap_i64(int64(33))
	E = b + 276
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if an != 0 {
		goto a
	}
b:
	if v != 0 {
		goto c
	}
d:
	f = b + 48
	L = 128
	aq = m.G0
	o = aq - 16
	m.G0 = o
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+276))))
	if ar == 0 {
		goto e
	}
f:
	p = b + 272
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	y = at
	q = 0
g:
	if y == 136 {
		goto h
	}
	z = y
i:
	U = 136 - z
	V = L - q
	if uint32(U) < uint32(V) {
		goto j
	}
	r = V
k:
	Fn27370(m, f, b+304+q, z, r)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	W = au + r
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	X = q + r
	if uint32(X) < uint32(L) {
		y = W
		q = X
		goto g
	}
	m.G0 = o + 16
	A = b + 304
	B = D
l:
	e = l0 + B
	Y = 14
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	aa = 1431655765
	c = int32(uint32(Z)>>1)&aa + Z&aa
	d = 3
	av = int32(uint32(c)>>28)&d - int32(uint32(c)>>30)
	*(*uint16)(unsafe.Add(a, uint32(e+Y))) = uint16(av)
	ab = 12
	aw = int32(uint32(c)>>24)&d - int32(uint32(c)>>26)&d
	*(*uint16)(unsafe.Add(a, uint32(e+ab))) = uint16(aw)
	ac = 10
	ax = int32(uint32(c)>>20)&d - int32(uint32(c)>>22)&d
	*(*uint16)(unsafe.Add(a, uint32(e+ac))) = uint16(ax)
	ad = 8
	ae = 16
	ay = int32(uint32(c)>>(uint(ae)%32))&d - int32(uint32(c)>>18)&d
	*(*uint16)(unsafe.Add(a, uint32(e+ad))) = uint16(ay)
	af = 6
	az = int32(uint32(c)>>(uint(ab)%32))&d - int32(uint32(c)>>(uint(Y)%32))&d
	*(*uint16)(unsafe.Add(a, uint32(e+af))) = uint16(az)
	C = 4
	aA = int32(uint32(c)>>(uint(ad)%32))&d - int32(uint32(c)>>(uint(ac)%32))&d
	*(*uint16)(unsafe.Add(a, uint32(e+C))) = uint16(aA)
	ag = 2
	aB = int32(uint32(c)>>(uint(C)%32))&d - int32(uint32(c)>>(uint(af)%32))&d
	*(*uint16)(unsafe.Add(a, uint32(e+ag))) = uint16(aB)
	aC = c&d - int32(uint32(c)>>(uint(ag)%32))&d
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aC)
	ah = B + ae
	if ah != 512 {
		A = A + C
		B = ah
		goto l
	}
	aD = m.G0
	i = aD - 16
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b + 48
	g = 0
m:
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+g))) = uint8(s)
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aF+g+1))) = uint8(s)
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aG+g+2))) = uint8(s)
	aH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aH+g+3))) = uint8(s)
	ai = g + 4
	if 256 != ai {
		g = ai
		goto m
	}
	aI = m.G0
	j = aI - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b + 304
	h = 0
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ+h))) = uint8(t)
	aK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(aK+h+1))) = uint8(t)
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(aL+h+2))) = uint8(t)
	aM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(aM+h+3))) = uint8(t)
	aj = h + 4
	if 128 != aj {
		h = aj
		goto n
	}
	m.G0 = b + 432
	return
a:
	Fn27368(m, u)
	a = m.M
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b+272))) = F
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(F)
	goto b
c:
	k = b + 272
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	w = ao
	l = 0
o:
	if w == 136 {
		goto p
	}
	x = w
q:
	H = 136 - x
	I = v - l
	if uint32(H) < uint32(I) {
		goto r
	}
	n = I
s:
	Fn27369(m, u, b+l, x, n)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	J = ap + n
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = n + l
	if uint32(K) < uint32(v) {
		w = J
		l = K
		goto o
	}
	goto d
p:
	Fn27368(m, u)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	x = G
	goto q
r:
	n = H
	goto s
e:
	N = b + 272
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	switch O - 135 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		Q = O
	}
v:
	Fn27369(m, f, b+277, Q, 1)
	a = m.M
	R = 128
w:
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(R)
	S = 1
	Fn27369(m, f, o+15, 135, S)
	a = m.M
	Fn27368(m, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+276))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b+272))) = 0
	goto f
u:
	Fn27368(m, f)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = P
	Q = P
	goto v
t:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+277))))
	R = as ^ -128
	goto w
h:
	Fn27368(m, f)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	z = T
	goto i
j:
	r = U
	goto k
}
func Fn27445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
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
	ba = Fn27459(m, b+32, 32, F, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[197]))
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
	Fn27461(m, aO, aO, N+32, F, b)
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
	bz = Fn27460(m, l0+q, ag+q, l3-N, F, 1, b)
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
	Fn27461(m, ah, ah, 32, F, b)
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
func Fn27649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var I, e, t, o, b, u, c, J, p, h, v, w, i, j, K, L int32
	var N, O, x, P, Q, y, R, k, S, T, U, V, f, W, q, r int32
	var d, z, X, A, B, C, Y, D, Z, aa, ab, ac, ad, ae, s, af int32
	var l, ag, ah, E, ai, F, aj, ak, n, al, am, an, g int32
	var ao, G, ap, aq, H int64
	_ = W
	I = m.G0
	e = I + -64
	m.G0 = e
	if l2 != 1 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	if l4 != 0 {
		goto j
	}
c:
	t = 0
	o = l0 + 8
	if o != 0 {
		goto k
	}
l:
	g = t
a:
	m.G0 = e - -64
	return g
j:
	b = l0 + 8
	if l3&1 == 0 {
		goto m
	}
	c = Fn27977(m, 40)
	a = m.M
	if c == 0 {
		goto n
	}
	J = Fn27955(m, l4)
	a = m.M
	p = J + 1
	h = Fn27977(m, p)
	a = m.M
	if h == 0 {
		goto d
	}
	if p == 0 {
		goto d
	}
	base.MemoryCopy(m, h, l4, p)
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto o
	}
	if b != 0 {
		goto p
	}
q:
	Fn27978(m, c)
	a = m.M
r:
	v = 0
	if b != 0 {
		goto s
	}
t:
	g = v
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(o))) = 18
	goto l
m:
	u = 0
	if b != 0 {
		goto u
	}
v:
	g = u
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = 24
	goto v
o:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	i = c + 28
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	j = c + 22
	K = Fn27637(m, l1, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if 0 < K {
		goto e
	}
	N = Fn27656(m, l1, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N < 0 {
		goto w
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if U&16 != 0 {
		goto x
	}
	V = m.G0
	f = V - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	G = 1000000000
	W = Fn27713(m, 0, G, f+8)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aq = base.I64_div_u_s(ap, G)
	m.G0 = f + 16
	H = aq
y:
	q = m.G0
	r = q + -64
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+56)) = H
	d = Fn27786(m, q+-8, q+-56)
	a = m.M
	if d == 0 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if A <= 79 {
		goto A
	}
	C = A
B:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = 5
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = Y<<(uint(D)%32) + Z<<11 + int32(uint32(aa)>>1)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = ac + (C<<9 + ad<<(uint(D)%32)) + 24608
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(ae)
	s = 0
f:
	m.G0 = r - -64
	if 0 <= s {
		goto e
	}
	if c != 0 {
		goto C
	}
g:
	g = 0
	goto a
n:
	if b != 0 {
		goto D
	}
E:
	goto r
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 14
	goto E
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 14
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = 14
	goto t
h:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn27978(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	Fn27978(m, c)
	a = m.M
	goto g
e:
	F = Fn27640(m, l0, l1, 18415, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if F != 0 {
		g = F
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn27978(m, ak)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n != 0 {
		goto F
	}
G:
	goto h
b:
	return 0
w:
	if l1 == 0 {
		goto H
	}
	x = Fn27625(m, l1)
	a = m.M
	if b == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = Q
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
i:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn27978(m, R)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k != 0 {
		goto J
	}
K:
	goto h
H:
	if b == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 18
	y = 0
	goto I
J:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if S == 1 {
		goto L
	}
M:
	Fn27978(m, k)
	a = m.M
	goto K
L:
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn27978(m, T)
	a = m.M
	goto M
x:
	ao = *(*int64)(unsafe.Add(a, uint32(e)+40))
	H = ao
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = 2162688
	z = -1
	if b == 0 {
		s = z
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn27552(m, b, 18, X)
	a = m.M
	s = z
	goto f
A:
	B = 80
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	C = B
	goto B
C:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn27978(m, af)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l != 0 {
		goto N
	}
O:
	E = c + 28
	ai = *(*int32)(unsafe.Add(a, uint32(E)+8))
	Fn27978(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	Fn27978(m, c)
	a = m.M
	goto g
N:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ag == 1 {
		goto P
	}
Q:
	Fn27978(m, l)
	a = m.M
	goto O
P:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn27978(m, ah)
	a = m.M
	goto Q
F:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if al == 1 {
		goto R
	}
S:
	Fn27978(m, n)
	a = m.M
	goto G
R:
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn27978(m, am)
	a = m.M
	goto S
}
func Fn27693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, C, d, o, i, p, j, D, E, f, q, F, G, r, H, s int32
	var k, e, b, t, I, l, h, u, v, w, x, J, y, z, K, A int32
	var L, N, O, c int32
	var B, n, P, Q int64
	g = l2
	C = m.G0
	d = C + -64
	m.G0 = d
	if l1 == 0 {
		goto c
	}
	if uint32((g-260)&65535) < 65533 {
		goto c
	}
	if l4 != 0 {
		goto g
	}
c:
	o = 0
	i = l0 + 8
	if i != 0 {
		goto h
	}
i:
	c = o
a:
	m.G0 = d - -64
	return c
g:
	if l3&1 != 0 {
		goto j
	}
	D = Fn27656(m, l1, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H&8 != 0 {
		goto l
	}
m:
	s = 0
	k = l0 + 8
	if k != 0 {
		goto n
	}
o:
	c = s
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i))) = 18
	goto i
j:
	p = 0
	j = l0 + 8
	if j != 0 {
		goto p
	}
q:
	c = p
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j))) = 24
	goto q
d:
	c = 0
	goto a
b:
	return 0
k:
	f = l0 + 8
	if l1 == 0 {
		goto r
	}
	q = Fn27625(m, l1)
	a = m.M
	if f == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	G = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = G
s:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
e:
	goto d
r:
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 18
	r = 0
	goto s
t:
	e = l0 + 8
	b = Fn27977(m, 40)
	a = m.M
	if b == 0 {
		goto u
	}
	I = Fn27955(m, l4)
	a = m.M
	l = I + 1
	h = Fn27977(m, l)
	a = m.M
	if h == 0 {
		goto f
	}
	if l == 0 {
		goto f
	}
	base.MemoryCopy(m, h, l4, l)
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h == 0 {
		goto v
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(g)
	w = b + 28
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	Q = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q - n
	x = Fn27640(m, l0, l1, 18424, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if x != 0 {
		c = x
		goto a
	}
	if b != 0 {
		goto w
	}
x:
	goto d
l:
	if g == 258 {
		goto y
	}
	B = 28
z:
	if g == 257 {
		goto A
	}
	n = B
B:
	P = *(*int64)(unsafe.Add(a, uint32(d)+32))
	if uint64(n) <= uint64(P) {
		goto t
	}
	goto m
y:
	B = 24
	goto z
A:
	n = 20
	goto B
n:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k))) = 28
	goto o
u:
	t = 0
	if e != 0 {
		goto C
	}
D:
	c = t
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = 14
	goto D
v:
	u = 0
	if e != 0 {
		goto E
	}
F:
	Fn27978(m, b)
	a = m.M
	c = u
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = 14
	goto F
w:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = Fn27955(m, y)
	a = m.M
	if z != 0 {
		goto G
	}
H:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27978(m, K)
	a = m.M
	A = b + 28
	L = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Fn27978(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn27692(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn27978(m, b)
	a = m.M
	goto x
G:
	base.MemoryFill(m, y, int32(0), z)
	goto H
}
func Fn27825(m *base.Module, l0 float64, l1 float64) float64 {
	j := m.M
	var A, B, r, C int64
	var s, D, h, k, E, F, p, l, q, i, n, G int32
	var e, a, t, b, H, I, Q, R, J, K, u, v, S, f, g, c float64
	var w, d, L, N, T, U, O, P, x, y, o, V, z float64
	if base.F64_eq(l1, l1)&base.F64_eq(l0, l0) == 0 {
		goto h
	}
	A = base.I64_reinterpret_f64(l1)
	s = base.I32_wrap_i64(int64(uint64(A) >> 32))
	D = base.I32_wrap_i64(A)
	if s-1072693248|D == 0 {
		goto i
	}
	F = int32(uint32(s)>>30) & 2
	r = base.I64_reinterpret_f64(l0)
	p = F | base.I32_wrap_i64(int64(uint64(r)>>63))
	l = base.I32_wrap_i64(int64(uint64(r)>>32)) & 2147483647
	if l|base.I32_wrap_i64(r) == 0 {
		goto j
	}
	q = s & 2147483647
	if q|D == 0 {
		goto k
	}
	if q != 2146435072 {
		goto l
	}
	if l != 2146435072 {
		goto m
	}
	S = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[200])))
	return S
h:
	return base.F64_add(l0, l1)
i:
	B = base.I64_reinterpret_f64(l0)
	h = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if 1141899264 <= uint32(h) {
		goto n
	}
	if uint32(h) <= 1071382527 {
		goto o
	}
	e = base.F64_abs(l0)
	if uint32(h) <= 1072889855 {
		goto p
	}
	if uint32(h) <= 1073971199 {
		goto q
	}
	a = base.F64_div(float64(-1), e)
	k = 3
a:
	t = base.F64_mul(a, a)
	b = base.F64_mul(t, t)
	H = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	I = base.F64_mul(t, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(h) <= 1071382527 {
		goto r
	}
	E = k << 3
	Q = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[198])))
	R = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[199])))
	J = base.F64_sub(Q, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(H, I)), R), a))
	if B < 0 {
		goto s
	}
	K = J
t:
	u = K
d:
	v = u
e:
	return v
n:
	if base.F64_ne(l0, l0) != 0 {
		u = l0
		goto d
	}
	v = base.F64_copysign(float64(1.5707963267948966), l0)
	goto e
o:
	if 1044381696 <= uint32(h) {
		a = l0
		k = -1
		goto a
	}
	u = l0
	goto d
p:
	if !(uint32(h) <= 1072037887) {
		a = base.F64_div(base.F64_add(e, float64(-1)), base.F64_add(e, float64(1)))
		k = 1
		goto a
	}
	a = base.F64_div(base.F64_add(base.F64_add(e, e), float64(-1)), base.F64_add(e, float64(2)))
	k = 0
	goto a
q:
	a = base.F64_div(base.F64_add(e, float64(-1.5)), base.F64_add(base.F64_mul(e, float64(1.5)), float64(1)))
	k = 2
	goto a
r:
	v = base.F64_sub(a, base.F64_mul(a, base.F64_add(H, I)))
	goto e
s:
	K = base.F64_neg(J)
	goto t
c:
	return z
m:
	V = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[201])))
	z = V
	goto c
l:
	if base.B2i32(l != 2146435072)&base.B2i32(uint32(l) <= uint32(q+67108864)) == 0 {
		goto u
	}
	if F != 0 {
		goto v
	}
w:
	f = base.F64_abs(base.F64_div(l0, l1))
	C = base.I64_reinterpret_f64(f)
	i = base.I32_wrap_i64(int64(uint64(C)>>32)) & 2147483647
	if 1141899264 <= uint32(i) {
		goto x
	}
	if uint32(i) <= 1071382527 {
		goto y
	}
	g = base.F64_abs(f)
	if uint32(i) <= 1072889855 {
		goto z
	}
	if uint32(i) <= 1073971199 {
		goto A
	}
	c = base.F64_div(float64(-1), g)
	n = 3
b:
	w = base.F64_mul(c, c)
	d = base.F64_mul(w, w)
	L = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	N = base.F64_mul(w, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(i) <= 1071382527 {
		goto B
	}
	G = n << 3
	T = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[198])))
	U = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[199])))
	O = base.F64_sub(T, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(L, N)), U), c))
	if C < 0 {
		goto C
	}
	P = O
D:
	x = P
f:
	y = x
g:
	o = y
E:
	switch p - 1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	default:
		z = o
		goto c
	}
I:
	return float64(-3.141592653589793)
J:
	return float64(3.141592653589793)
j:
	switch p - 2 {
	case 0:
		goto J
	case 1:
		goto I
	default:
		z = l0
		goto c
	}
k:
	return base.F64_copysign(float64(1.5707963267948966), l0)
u:
	return base.F64_copysign(float64(1.5707963267948966), l0)
v:
	if uint32(l+67108864) < uint32(q) {
		o = float64(0)
		goto E
	}
	goto w
x:
	if base.F64_ne(f, f) != 0 {
		x = f
		goto f
	}
	y = base.F64_copysign(float64(1.5707963267948966), f)
	goto g
y:
	if 1044381696 <= uint32(i) {
		c = f
		n = -1
		goto b
	}
	x = f
	goto f
z:
	if !(uint32(i) <= 1072037887) {
		c = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
		n = 1
		goto b
	}
	c = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	n = 0
	goto b
A:
	c = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	n = 2
	goto b
B:
	y = base.F64_sub(c, base.F64_mul(c, base.F64_add(L, N)))
	goto g
C:
	P = base.F64_neg(O)
	goto D
H:
	return base.F64_add(base.F64_add(o, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
G:
	return base.F64_sub(float64(3.141592653589793), base.F64_add(o, float64(-1.2246467991473532e-16)))
F:
	return base.F64_neg(o)
}
