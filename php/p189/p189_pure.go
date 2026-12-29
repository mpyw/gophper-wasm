//go:build !arm64 && !amd64

package p189

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p188"
	"unsafe"
)

func Fn96(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, i, j, k, l, n int32
	_, _ = i, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = Fn11544(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	c = Fn11286(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = Fn11300(m, c, 8809347, 13, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn208(m, l0-24, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn11300(m, c, 8817630, 8, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 16
		return c
	}
a:
	return 0
}
func Fn100(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, f, e, g, h, i, j int32
	c = l0 - 4
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	Fn329(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11604(m, l0)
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
	Fn9443(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto d
e:
	Fn28045(m, b)
	a = m.M
	goto b
a:
	return
}
func Fn312(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn28022(m, l0)
	a = m.M
	h = Fn28022(m, f)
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
func Fn316(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, x, f, c, p, d, y, z, A, B, i, j, k, l, C, n int32
	var e, q, D, E, F, G, H, I, J, K, L, r, b, N, O, s int32
	var g int32
	var t, P, u, v, o, Q, w, R int64
	_ = C
	h = 0
	x = m.G0
	f = x - 16
	m.G0 = f
	if l1 == h {
		g = h
		goto b
	}
	c = f + 8
	p = 0
	t = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	if t != 0 {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if y != 0 {
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	if P != 1 {
		r = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = int64(-9223372036854775807 - 1)
	A = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	b = A
a:
	if b == 0 {
		g = h
		goto b
	}
	if l2 != 0 {
		goto g
	}
h:
	if l4 != 0 {
		goto i
	}
j:
	s = 1
	if l3 == 0 {
		g = s
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = R
	g = s
b:
	m.G0 = f + 16
	return g
c:
	b = r
	goto a
k:
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	if l0 < u {
		goto l
	}
	i = base.I32_wrap_i64(t) - 1
	v = *(*int64)(unsafe.Add(a, uint32(d+i<<3)))
	if l0 < v {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if G != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	I = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(J+K-1))))
	r = I + L*20
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if d != 0 {
		goto k
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(c))) = int64(-9223372036854775807 - 1)
	z = Fn322(m, l1, l0, 0)
	a = m.M
	b = z
	goto a
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = int64(-9223372036854775807 - 1)
	B = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	b = B
	goto a
m:
	if 2 <= uint32(i) {
		goto o
	}
	q = p
	w = u
p:
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	D = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+q))))
	b = D + F*20
	goto a
o:
	j = p
	k = i
q:
	l = int32(uint32(j+k) >> 1)
	o = *(*int64)(unsafe.Add(a, uint32(d+l<<3)))
	C = base.B2i32(l0 < o)
	if l0 < o {
		goto r
	}
	n = k
s:
	if l0 < o {
		goto t
	}
	e = l
u:
	if 1 < uint32(n-e) {
		j = e
		k = n
		goto q
	}
	Q = *(*int64)(unsafe.Add(a, uint32(d+e<<3)))
	q = e
	w = Q
	goto p
r:
	n = l
	goto s
t:
	e = j
	goto u
n:
	H = Fn322(m, l1, l0, c)
	a = m.M
	b = H
	goto a
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	goto h
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	goto j
}
func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, j, d, k, l, f, n, g, h, i, o int32
	_ = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto a
	}
	d = l2
b:
	k = Fn11745(m, l0, d, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = d
	h = f
	i = n
d:
	if l2 != 0 {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	return l2
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = e + l2
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(j) {
		g = c
		h = b
		i = e
		goto d
	}
	d = c
	goto b
c:
	return 0
e:
	base.MemoryCopy(m, h+i+16, l1, l2)
	goto f
}
func Fn430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, c, g, h, i, j, k, l int32
	_ = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = f - 8
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+744))
	if base.B2i32(j != 0) == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+748))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	return
a:
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
d:
	return
b:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Fn9987(m, g, 8892710, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
}
func Fn448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn8927(m, 0, 2, l2, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
c:
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k != 1 {
		goto e
	}
	h = f
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9539(m, j, h, l0, l2, r)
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
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = *(*int32)(unsafe.Add(a, uint32(o+p<<2)))
	e = q
b:
	h = e
	goto f
a:
	return
}
func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, at, I, au, h, d, J, K, L, i, N, O, j, k int32
	var P, Q, l, n, R, o, p, S, q, r, T, U, V, W, X, Y int32
	var Z, aa, av, s, ab, ac, t, ad, u, v, ae, w, x, af, y, z int32
	var ag, ah, A, B, b, aw, C, D, E, F, ai, aj, ak, ax, al, G int32
	var c, H, am, an, ay, az, ao, ap, aq, ar, as, aA, aB, aC int32
	if l1 != 0 {
		goto d
	}
e:
	return
d:
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = f - 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if at&4 != 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(av+g<<2)))
	ab = 0
	ac = 16
	t = int32(uint32(s) >> (uint(ac) % 32))
	if t != 0 {
		goto h
	}
	ad = ab
i:
	if t != 0 {
		goto j
	}
	u = s
k:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto l
	}
	ae = 0
m:
	if v != 0 {
		goto n
	}
	w = u
o:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto p
	}
	af = 0
q:
	if x != 0 {
		goto r
	}
	y = w
s:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto t
	}
	ag = 0
u:
	if z != 0 {
		goto v
	}
	ah = y
w:
	A = g<<5 | base.B2i32(s != ab) | ad | ae | af | ag + base.B2i32(1 < uint32(ah))
b:
	B = base.I32_div_s(A+7, int32(8))
	b = Fn9490(m, B&-8+24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	D = b + 16
	E = Fn14403(m, l1)
	a = m.M
	F = base.I32_div_s(E+7, int32(8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai == C {
		goto x
	}
	if uint32(E+14) < 15 {
		goto a
	}
	aj = 1
	ak = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = 2
	G = ak - ax<<(uint(al)%32)
	c = ak
	H = F
	am = C
y:
	an = 31
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+c&-4)))
	ao = 255
	ap = G >> (uint(an) % 32) & int32(uint32(az)>>(uint(c<<3)%32)) & ao
	aq = ap + am
	*(*uint8)(unsafe.Add(a, uint32(H+(D-aj)))) = uint8(aq)
	ar = 1
	as = H - ar
	if as != 0 {
		G = G + ar
		c = int32(uint32(c+(aj-ai<<(uint(al)%32)))>>(uint(an)%32)) + c
		H = as
		am = base.B2i32(uint32(aq&ao) < uint32(ap))
		goto y
	}
a:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(D+B))) = uint8(aA)
	aB = Fn28022(m, l2)
	a = m.M
	Fn9581(m, l0, l2, aB, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	goto e
f:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < I {
		goto z
	}
	Z = e
A:
	if f != 0 {
		goto B
	}
	aa = 0
C:
	A = aa
	goto b
z:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = au
	d = g
	J = e
	K = I
	L = e
D:
	if d != 0 {
		goto E
	}
	i = -1
F:
	N = 0
	O = 16
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	k = int32(uint32(j) >> (uint(O) % 32))
	if k != 0 {
		goto G
	}
	P = N
H:
	Q = 0
	if k != 0 {
		goto I
	}
	l = j
J:
	n = int32(uint32(l) >> 8)
	if n != 0 {
		goto K
	}
	R = Q
L:
	if n != 0 {
		goto M
	}
	o = l
N:
	p = int32(uint32(o) >> 4)
	if p != 0 {
		goto O
	}
	S = 0
P:
	if p != 0 {
		goto Q
	}
	q = o
R:
	r = int32(uint32(q) >> 2)
	if r != 0 {
		goto S
	}
	T = 0
T:
	if r != 0 {
		goto U
	}
	U = q
V:
	if d != 0 {
		goto W
	}
	V = P | base.B2i32(j != Q) | R | S | T + base.B2i32(1 < uint32(U))
X:
	W = (i^-1)&32 + J + V
	X = 1
	Y = K - X
	if Y != 0 {
		h = h + 4
		d = d - X
		J = W
		K = Y
		L = i
		goto D
	}
	Z = W
	goto A
E:
	i = L
	goto F
G:
	P = O
	goto H
I:
	l = k
	goto J
K:
	R = 8
	goto L
M:
	o = n
	goto N
O:
	S = 4
	goto P
Q:
	q = p
	goto R
S:
	T = 2
	goto T
U:
	U = r
	goto V
W:
	V = N
	goto X
B:
	aa = Z
	goto C
g:
	A = 0
	goto b
h:
	ad = ac
	goto i
j:
	u = t
	goto k
l:
	ae = 8
	goto m
n:
	w = v
	goto o
p:
	af = 4
	goto q
r:
	y = x
	goto s
t:
	ag = 2
	goto u
v:
	ah = z
	goto w
c:
	return
x:
	if uint32(E+14) < 15 {
		goto a
	}
	if F == 0 {
		goto a
	}
	base.MemoryFill(m, D, int32(0), F)
	goto a
	goto a
}
func Fn555(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, i, j, e, k, f, l, n, g, o, c int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	e = Fn17098(m, i, j)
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
	l = Fn16218(m, l0, b+12, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto c
	}
	Fn17095(m, g)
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
func Fn618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g int32
	var h int64
	if l1 == 0 {
		b = Fn28044(m, l0)
		a = m.M
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 332
			*(*int32)(unsafe.Add(a, uint32(b))) = 333
			return b
		}
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		return c
	}
	return 0
}
func Fn702(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, c, d, g, h, i, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(b-68)))
	if c == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b-72))))
	if h == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
b:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
c:
	d = 0
	Fn11878(m, d, 8916504, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
d:
	i = Fn20170(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	return
}
func Fn730(m *base.Module, l0 int32, l1 int32) {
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
	Fn11878(m, d, 8916504, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
b:
	Fn9528(m)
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
	Fn11878(m, e, 8916344, e)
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
func Fn731(m *base.Module, l0 int32, l1 int32) {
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
	Fn11878(m, d, 8916504, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
b:
	Fn9528(m)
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
	Fn11878(m, e, 8916344, e)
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
func Fn732(m *base.Module, l0 int32, l1 int32) {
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
	Fn11878(m, d, 8916504, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
b:
	Fn9528(m)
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
	Fn11878(m, e, 8916344, e)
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
func Fn759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn20136(m, h, l1, c, i, 14065)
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
func Fn789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9565(m, d, 9069318, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	if f == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		j = *(*int32)(unsafe.Add(a, uint32(i-80)))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = j
	} else {
	}
	m.G0 = b + 16
	return
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var j, e, a, f, k, g, b, c, l, n, h, i int32
	j = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	e = l1
	a = l2
	f = 0
b:
	k = *(*int32)(unsafe.Add(d, uint32(j)))
	g = 2147483647
	if uint32(g) <= uint32(a) {
		goto c
	}
	b = a
d:
	c = Fn13381(m, k, e, b)
	d = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c < 0 {
		goto e
	}
	h = f + c
	i = a - b
	if i != 0 {
		e = e + c
		a = i
		f = h
		goto b
	}
	return h
c:
	b = g
	goto d
a:
	return 0
e:
	Fn811(m, l0, b, 8788065)
	d = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return c
}
func Fn814(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, b, g, h, i, e, j, k, l, n, o, p, c int32
	var q int64
	_ = n
	d = -2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 31153 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if h != 0 {
		goto d
	}
e:
	e = 0
	Fn13375(m, b, e, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if q != 0 {
		goto f
	}
c:
	n = Fn13384(m, b, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = p
a:
	return c
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i == 0 {
		c = d
		goto a
	}
	goto e
b:
	return 0
f:
	k = Fn13383(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto g
	}
	goto c
	goto c
}
func Fn913(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, j, k, l, f, n, c, d, g, h, i, b int32
	e = 1
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	if l0 == j {
		b = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = k + l
	if f == 0 {
		b = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = n
	d = f - 1
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = base.B2i32(g == 0)
	if g != 0 {
		b = h
		goto a
	}
	i = 1
	if d != 0 {
		c = c + i
		d = d - i
		goto b
	}
	b = h
a:
	return b
}
func Fn959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a, c, d, e, f, g, h, n, i, o, j, k, l int32
	a = 0
	if 4294962183 <= uint32(l0-2380953) {
		c = 2
		d = l0<<(uint(c)%32) + 823
		e = 65535
		f = 1461
		g = base.I32_div_u_s(d&e, f)
		h = (d - g*f) & e
		n = base.I32_div_u_s(h, int32(120))
		i = 1
		o = base.I32_rem_u_s(int32(uint32(h)>>(uint(c)%32)), int32(30))
		j = o + i
		k = g
		l = n + i
	} else {
		j = a
		k = a
		l = a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	*(*int32)(unsafe.Add(b, uint32(l2))) = l
	*(*int32)(unsafe.Add(b, uint32(l3))) = j
	return
}
func Fn1038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, h, b, c, i, e, f, j, k, l, n, g int32
	_ = l
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d == 0 {
		goto b
	}
	e = d
c:
	f = Fn9240(m, e, l0, l1*l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if 0 <= f {
		g = f
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	l = Fn9235(m, k, 3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
e:
	g = 268435456
d:
	return g
b:
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = 0
	c = Fn9269(m, h+16, 8992232, b, b, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
	if c == 0 {
		goto e
	}
	e = c
	goto c
a:
	return 0
}
func Fn1057(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, d, S, l, T, p, h, n, U, q, V, W, r, i, s int32
	var X, f, g, t, Y, o, u, v, Z, w, aa, x, y, z, j, A int32
	var k, B, C, D, E, F, G, b, c, H, I, J, K, L, N, O int32
	var P int32
	var e, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+104)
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
	Fn11602(m, l, l0)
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
	V = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn1088(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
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
	Fn11878(m, 0, 9036108, b)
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
func Fn1307(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, f, g, h, e, i, c, j, k, l, n int32
	_ = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto b
	}
	b = d
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 1 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e != 0 {
		b = e
		goto d
	}
b:
	return
g:
	Fn12516(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		goto h
	}
	Fn12477(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = Fn28015(m, g, l1)
	a = m.M
	if h == 0 {
		goto g
	}
	goto f
a:
	return
h:
	Fn12516(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn12514(m, l0, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, j, d, k, l, f, n, g, h, i, o int32
	_ = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto a
	}
	d = l2
b:
	k = Fn11745(m, l0, d, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = d
	h = f
	i = n
d:
	if l2 != 0 {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = e + l2
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(j) {
		g = c
		h = b
		i = e
		goto d
	}
	d = c
	goto b
c:
	return 0
e:
	base.MemoryCopy(m, h+i+16, l1, l2)
	goto f
}
func Fn1363(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, e, b, j, k, f, c, g, d, h, l int32
	Fn1364(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		goto b
	}
	b = e
c:
	Fn1364(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 1 {
		goto e
	}
d:
	c = b
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g != 0 {
		b = g
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == l1 {
		goto b
	}
	if d != 0 {
		c = d
		goto f
	}
	h = 0
	Fn11878(m, h, 9225340, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return
a:
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		b = f
		goto c
	}
	goto d
	goto d
}
func Fn1372(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1206(m, 11, 1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return -1
	}
h:
	return 0
g:
	Fn1511(m, c, l1, l0)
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
func Fn1453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, h, i, k, c, d, g, j, e, b, l, n int32
	f = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == f {
		c = f
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		c = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	c = k
c:
	if l1 < 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if l1 == 0 {
		b = d
		goto b
	}
	if d == 0 {
		b = d
		goto b
	}
	g = l1
	j = d
d:
	e = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(g) < 2 {
		b = e
		goto b
	}
	if e != 0 {
		g = g - 1
		j = e
		goto d
	}
	b = e
b:
	if b == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn1511(m, b, l2, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	return
e:
	return
}
func Fn1515(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, e, l, t, u, f, g, v, n, h, o, c, d, w, p int32
	var x, y, q, i, r, j, k, z, A, B, C int32
	_ = t
	s = m.G0
	b = s - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0-8)))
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
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g+(v|f)<<2)))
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
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w != f {
		goto a
	}
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p != x {
		goto a
	}
	y = Fn28009(m, d+16, l1+16, p)
	a = m.M
	if y == 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn11878(m, 0, 9033578, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
k:
	m.G0 = b + 16
	return
b:
	Fn11573(m, l0, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	goto k
f:
	t = Fn11774(m, l1)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = u
	goto g
h:
	k = 0
	goto d
j:
	k = 0
	goto d
e:
	return
}
func Fn1582(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, e, f, p, q, r, c, g, s, h, d, t, i int32
	var j, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if f == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto a
	}
	g = 1
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(g) < uint32(s-3) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if h == 0 {
		i = g
		goto e
	}
	d = h
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch t {
	case 0:
		goto g
	default:
	case 9, 10, 13, 32:
		goto h
	}
a:
	i = 0
e:
	j = i
i:
	if j != 0 {
		goto j
	}
	k = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
b:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
l:
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11878(m, 0, 9036108, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto l
	}
	goto b
g:
	j = 1
	goto i
h:
	d = d + 1
	goto f
j:
	k = 3
	goto k
}
func Fn1691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, c, d, f, g int32
	e = m.G0
	b = e - 16
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	d = c + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+364)) = d
	if c < 10 {
		goto a
	}
	if d != 11 {
		goto b
	}
	Fn8929(m, l0, l2, 8914694, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	Fn8927(m, l0, l2, l3, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
c:
	return
}
func Fn1704(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, d, h, e, i, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if uint32(d) <= uint32(c) {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8933721
	e = 0
	Fn1691(m, e, l0, 2, 8580673, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	f = e
d:
	m.G0 = b + 16
	return f
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if uint32(h) <= uint32(c-d) {
		f = 1
		goto d
	}
	goto b
c:
	return 0
}
func Fn1737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if l2 != 0 {
		goto b
	}
	if l1 != -1 {
		goto c
	}
d:
	base.MemoryFill(m, l0+8, int32(0), int32(144))
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = l3
	return
b:
	base.MemoryCopy(m, l0+8, l2, int32(144))
	goto a
c:
	b = Fn12044(m, l1, l0+8)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto e
	}
	if b != -1 {
		goto a
	}
	goto d
e:
	return
}
func Fn1747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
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
func Fn1791(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(b, _consts[11]))
	h = Fn27967(m, g, 9304262, a)
	b = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
	return 0
}
func Fn1795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	var d int32
	var e, f, g, h, c float32
	b = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if b == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch d&7 - 3 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
	}
b:
	return 0
a:
	*(*float32)(unsafe.Add(a, uint32(l0))) = c
	goto b
f:
	h = *(*float32)(unsafe.Add(a, uint32(l0)))
	c = base.F32_div(h, base.F32_convert_i64_u(b))
	goto a
e:
	g = *(*float32)(unsafe.Add(a, uint32(l0)))
	c = base.F32_mul(g, base.F32_convert_i64_u(b))
	goto a
d:
	f = *(*float32)(unsafe.Add(a, uint32(l0)))
	c = base.F32_sub(f, base.F32_convert_i64_u(b))
	goto a
c:
	e = *(*float32)(unsafe.Add(a, uint32(l0)))
	c = base.F32_add(e, base.F32_convert_i64_u(b))
	goto a
}
func Fn1796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	var d int32
	var e, f, g, h, c float64
	b = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if b == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	switch d&7 - 3 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
	}
b:
	return 0
a:
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	goto b
f:
	h = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.F64_div(h, base.F64_convert_i64_u(b))
	goto a
e:
	g = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.F64_mul(g, base.F64_convert_i64_u(b))
	goto a
d:
	f = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.F64_sub(f, base.F64_convert_i64_u(b))
	goto a
c:
	e = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.F64_add(e, base.F64_convert_i64_u(b))
	goto a
}
func Fn1819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, j, g, k, h, c, d, i, q, r, l, n, o, e, f, s int32
	var t, u, v, w, p int32
	b = -252
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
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
	q = Fn27873(m, d)
	a = m.M
	r = Fn27873(m, i)
	a = m.M
	if q == r {
		goto b
	}
	e = c
	f = d
a:
	s = Fn27873(m, f)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	u = Fn27873(m, t)
	a = m.M
	if s-u == 0 {
		goto f
	}
	p = b + 12
	if p != 0 {
		b = p
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 516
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
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, _consts[13])) = v
	if b == -84 {
		goto g
	}
	Fn11872(m, 8192, 8911969, 0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
	return 0
}
func Fn1960(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9565(m, 1, 9069318, b)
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
	k = Fn1985(m, j, 20748208, float32(16), float32(0))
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
func Fn1962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9565(m, 1, 9069318, b)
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
	k = Fn1985(m, j, 20748256, float32(1), float32(0))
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
func Fn2008(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn2062(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i, j, k, l int32
	d = m.G0
	b = d - 224
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.T0[f].(func(*base.Module, int32, int32))(m, l0, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	Fn2109(m, 4, 8571850, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn22474(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn2109(m, 3, 9319089, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn27830(m, 99)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	Fn12165(m, c, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2064(m *base.Module, l0 int32) {
	a := m.M
	var f, g, b, c, h, d, i, j, k, e, l, n, o int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 4096 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = 4096 - c
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = Fn2057(m, h, d, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == d {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[l].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = m.G0
	m.G0 = o + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn2065(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j, k, l, n int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = Fn2057(m, f, 4096, g)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h != 4096 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4096
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = m.G0
	m.G0 = n + 32
	return 1
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 37
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, e, d, h, i, f, j, k, b int32
	c = 0
	if l2 != 0 {
		goto b
	}
c:
	if l0 == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if g == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		b = c
		goto a
	}
	d = e
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = Fn28015(m, h, l1)
	a = m.M
	if i != 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = k
a:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto c
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f != 0 {
		d = f
		goto d
	}
	b = c
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	goto g
}
func Fn2273(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	var h, i, j, k int64
	Fn2274(m, l1)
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
func Fn2275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	var g, h, i, j int64
	Fn2274(m, l1)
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
func Fn2276(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f int32
	var g, h, i, j int64
	Fn2274(m, l1)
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
func Fn2367(m *base.Module, l0 int32) {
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
	Fn9443(m, e)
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
	Fn9443(m, f)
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
	Fn9443(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return
b:
	Fn28045(m, d)
	a = m.M
	goto c
d:
	Fn28045(m, e)
	a = m.M
	goto e
a:
	return
f:
	Fn28045(m, f)
	a = m.M
	goto g
h:
	Fn28045(m, c)
	a = m.M
	return
}
func Fn2544(m *base.Module, l0 int32, l1 int32) int32 {
	var h, i, c, d, e, a, j, k, f, b, g int32
	_, _ = h, k
	if l1 == 0 {
		goto a
	}
	if l1 < 0 {
		goto b
	}
	c = 1872
	d = -1
c:
	e = l1
d:
	a = m.T0[c].(func(*base.Module, int32) int32)(m, l0)
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	k = base.B2i32(a == -1)
	if a == -1 {
		goto f
	}
	f = d
g:
	b = f + e
	if a == -1 {
		goto h
	}
	if b != 0 {
		e = b
		goto d
	}
h:
	if b != 0 {
		goto i
	}
	g = a
j:
	return g
a:
	return 0
b:
	h = Fn26092(m, l0)
	i = m.ExcPending
	if i == 0 {
		c = 1871
		d = 1
		goto c
	}
e:
	return 0
f:
	f = 0
	goto g
i:
	g = -1
	goto j
}
func Fn2745(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, b, g, h, i, j, k, l, n int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20842584
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b != 0 {
		goto f
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 4294967295
	j = Fn25409(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn24939(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = m.G0
	m.G0 = n + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn26994(m, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
a:
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.T0[h].(func(*base.Module, int32))(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, g, h, e, i, f, j, k, l, b int32
	if l0 == 0 {
		goto c
	}
	c = 9
	if l1 == 0 {
		b = c
		goto b
	}
	if l2 == 0 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = Fn2947(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = Fn2980(m, d, (h*l1+3)&-4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if e != 0 {
		b = e
		goto b
	}
	f = Fn2954(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	k = Fn2955(m, f, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = k
b:
	return b
c:
	return 3
a:
	return 0
}
func Fn3005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, h, f, i, g, e int32
	if l2 == 0 {
		goto a
	}
	b = l0
	c = l1
	d = l2 - 1
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[16]))))
	if f != g {
		goto c
	}
	e = 1
	if d != 0 {
		b = b + e
		c = c + e
		d = d - e
		goto b
	}
c:
	return base.B2i32(f == g)
a:
	return 1
}
func Fn3009(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, h, i, d, e, f, j, k, l, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	h = base.B2i32(c == g)
	if c == 0 {
		a = h
		goto a
	}
	if c != g {
		a = h
		goto a
	}
	i = 1
	d = l1 + i
	e = l0 + i
b:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	k = base.B2i32(f == j)
	if f == 0 {
		a = k
		goto a
	}
	l = 1
	if f == j {
		d = d + l
		e = e + l
		goto b
	}
	a = k
a:
	return a
}
func Fn3140(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_, _, _, _, _, _, _, _ = d, g, j, n, q, t, w, y
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l0 != b {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = Fn2985(m, f, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	j = Fn2985(m, i, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	n = Fn2977(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	q = Fn2977(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	t = Fn2977(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	w = Fn2977(m, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn3537(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = Fn2989(m, c, l0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn3284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(344))
	b = g*12 + 20911452
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20911440
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(343))
	b = g*12 + 20915596
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20915584
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(345))
	b = g*12 + 20919724
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20919712
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(407))
	b = g*12 + 20923884
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20923872
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(344))
	b = g*12 + 20928780
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20928768
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(413))
	b = g*12 + 20932924
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20932912
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(368))
	b = g*12 + 20937900
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20937888
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(343))
	b = g*12 + 20942332
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20942320
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(343))
	b = g*12 + 20946460
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20946448
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(343))
	b = g*12 + 20950588
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20950576
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(343))
	b = g*12 + 20954716
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20954704
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(344))
	b = g*12 + 20958844
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20958832
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(347))
	b = g*12 + 20962988
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20962976
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(486))
	b = g*12 + 20967164
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20967152
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(380))
	b = g*12 + 20973020
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20973008
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(343))
	b = g*12 + 20977596
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20977584
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(432))
	b = g*12 + 20981820
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20981808
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(362))
	b = g*12 + 20987020
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20987008
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(373))
	b = g*12 + 20991388
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20991376
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(354))
	b = g*12 + 20995884
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 20995872
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(354))
	b = g*12 + 21000156
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 21000144
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(467))
	b = g*12 + 21004428
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 21004416
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(343))
	b = g*12 + 21010044
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 21010032
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(355))
	b = g*12 + 21014332
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 21014320
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(405))
	b = g*12 + 21018604
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 21018592
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(359))
	b = g*12 + 21023484
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 21023472
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, c, i, d, e, f int32
	if 128 <= uint32(l3) {
		goto a
	}
	d = l3
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + f
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	return f
a:
	g = base.I32_rem_u_s(l3, int32(373))
	b = g*12 + 21027804
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == l3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		b = c*12 + 21027792
		goto c
	}
	return -1
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = i
	goto b
}
func Fn3344(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, d, f, g, h, i, j, k, l, n, o int32
	_ = l
	if l0 != 0 {
		goto c
	}
d:
	return 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l0 == e {
		goto e
	}
f:
	Fn3140(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto b
	}
	d = c - 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = Fn3364(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = Fn3468(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	l = Fn3537(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	goto f
a:
	return 0
}
func Fn3600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	var e, f, g, h int64
	Fn11414(m, l1, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[18])) = d
	e = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, _consts[20])) = e
	f = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, _consts[22])) = f
	g = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, _consts[24])) = g
	h = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, _consts[26])) = h
	b = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = b
	return b
}
func Fn3711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.M
	var f, a, b, g, c, h, d, e, i int32
	f = 0
	if f < l2 {
		goto a
	}
b:
	i = -1
c:
	return i
a:
	a = l2 - 1
	b = f
d:
	g = a + b
	c = int32(uint32(g) >> 1)
	h = int32(*(*uint16)(unsafe.Add(j, uint32(l1+g&-2))))
	if l0 < h {
		goto e
	}
	if uint32(l0) <= uint32(h) {
		i = c
		goto c
	}
	d = a
	e = c + 1
f:
	if e <= d {
		a = d
		b = e
		goto d
	}
	goto b
e:
	d = c - 1
	e = b
	goto f
}
func Fn3780(m *base.Module, l0 int32) int32 {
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
func Fn3789(m *base.Module, l0 int32) int32 {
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
func Fn3805(m *base.Module, l0 int32) int32 {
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
func Fn3807(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, c, h, i, j, k, l, n, o, p, d, b, q int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if g != 0 {
		goto d
	}
e:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	b = d
a:
	q = m.G0
	m.G0 = q + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, 126, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 125, l)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o < 0 {
		b = c
		goto a
	}
	goto e
b:
	return 0
}
func Fn3931(m *base.Module, l0 int32, l1 int32) {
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
func Fn4029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, f, d, e int32
	b = Fn28022(m, 9211873)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if b != 0 {
		base.MemoryCopy(m, d, int32(9211873), b)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(e)
	return e
}
func Fn4101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, g, h, d, i, e int32
	if l2 != 0 {
		goto b
	}
	b = Fn9498(m, 1, 104)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn11466(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 22739776
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e - 8
	return b
b:
	c = 0
	Fn11878(m, c, 8871591, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn4117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	A = Fn28009(m, c+16, l1+16, o)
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
	F = Fn11558(m, l0, l1, l2, l3, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	s = F
	goto n
g:
	v = Fn11774(m, l1)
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
	r = 25638056
	goto m
}
func Fn4137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, b, g, h, c, i, j, k, l, n, o, p, q, r int32
	var s int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[d].(func(*base.Module, int32, int32, int32))(m, l1, l2&3, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if f&1 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+856))
	h = *(*int32)(unsafe.Add(a, uint32(g)+68))
	c = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+856))
	k = *(*int32)(unsafe.Add(a, uint32(j)+76))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+856))
	p = *(*int32)(unsafe.Add(a, uint32(o)+72))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn4099(m, l, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn4229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h int32
	_, _ = e, f
	d = m.G0
	b = d - 16
	m.G0 = b
	e = 25546036
	c = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = c + (l1+7)&-8
	if l1 != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	f = Fn11307(m, 25545976, base.I32_rotl(l0, int32(29)), b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn9443(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.G0 = b + 16
	return c
b:
	base.MemoryCopy(m, c, l0, l1)
	goto c
a:
	return 0
}
func Fn4240(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, i, c, e, f, g, j, h int32
	b = *(*int32)(unsafe.Add(a, _consts[30]))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d <= 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	c = i
	e = d
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(l0) < uint32(g) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(g+j) <= uint32(l0) {
		goto b
	}
	return 1
a:
	return 0
b:
	h = e - 1
	if h != 0 {
		c = c + 4
		e = h
		goto c
	}
	goto a
	goto a
}
func Fn4247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	var g, h, i, j, k int64
	c = 0
	g = *(*int64)(unsafe.Add(a, uint32(l0)+256))
	if g == 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[31]))
	if d != 0 {
		goto b
	}
c:
	e = Fn4246(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	if e == -1 {
		b = -1
		goto a
	}
	j = *(*int64)(unsafe.Add(a, _consts[32]))
	k = int64(*(*uint32)(unsafe.Add(a, _consts[31])))
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = j + k
	b = 0
a:
	return b
b:
	h = *(*int64)(unsafe.Add(a, uint32(l0)+312))
	i = *(*int64)(unsafe.Add(a, _consts[32]))
	if i <= h {
		b = c
		goto a
	}
	goto c
d:
	return 0
}
func Fn4328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = Fn11258(m, 25637252, 8640482, 3)
	a = m.M
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	i = Fn11298(m, 25546244, h, g, b)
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
	Fn11874(m, 1, 8516113, 0)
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
	k = *(*int32)(unsafe.Add(a, uint32(c-16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
a:
	m.G0 = b + 16
	return
b:
	Fn9528(m)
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
	Fn11878(m, 0, 8895041, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn4387(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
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
	Fn11878(m, 0, 8895041, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn4564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, i, j int32
	b = *(*int32)(unsafe.Add(a, _consts[33]))
	if b != 0 {
		goto c
	}
d:
	Fn11320(m, 25546740)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn11320(m, 25546784)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11325(m, 25638516, 3459)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	c = d - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&-1008 != 0 {
		goto b
	}
	Fn11215(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	goto d
e:
	Fn11600(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto b
	}
a:
	return 0
}
func Fn4785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, k, c, l, d, n, o, e, p, q, f, g int32
	_ = n
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	c = *(*int32)(unsafe.Add(a, uint32(b-k)))
	if c == 0 {
		goto b
	}
	e = c + 200
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = base.B2i32(q != 0)
d:
	if f != 0 {
		goto e
	}
	g = 2
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	return
a:
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
g:
	return
b:
	l = *(*int32)(unsafe.Add(a, _consts[34]))
	d = 0
	n = Fn10008(m, l, d, 8490653, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	return
c:
	f = 1
	goto d
e:
	g = 3
	goto f
}
func Fn4964(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, d, b, g, e int64
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 8
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	d = c ^ f
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d ^ b
	g = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	e = b ^ g
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_rotl(e, int64(45))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = d ^ b<<17
	*(*int64)(unsafe.Add(a, uint32(l1))) = c ^ e
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_rotl(b*5, int64(7)) * 9
	return
}
func Fn4990(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, f, T, k, U, o, g, l, V, p, W, X, q, h, r int32
	var Y, d, e, s, Z, n, t, u, aa, v, ab, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, P, ac, ad, Q int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9490(m, (R-int32(uint32(S^-1)>>30)&1)<<4+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	k = f + 8
	Fn11602(m, k, l0)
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
	W = *(*int32)(unsafe.Add(a, _consts[9]))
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
	P = *(*int32)(unsafe.Add(a, _consts[35]))
	if P != 0 {
		goto i
	}
	Q = 0
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f))) = 22790000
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
	ac = Fn9498(m, 1, P)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Q = ac
	goto j
}
func Fn4991(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, f, T, k, U, o, g, l, V, p, W, X, q, h, r int32
	var Y, d, e, s, Z, n, t, u, aa, v, ab, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, P, ac, ad, Q int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9490(m, (R-int32(uint32(S^-1)>>30)&1)<<4+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	k = f + 8
	Fn11602(m, k, l0)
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
	W = *(*int32)(unsafe.Add(a, _consts[9]))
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
	P = *(*int32)(unsafe.Add(a, _consts[36]))
	if P != 0 {
		goto i
	}
	Q = 0
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f))) = 22790020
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
	ac = Fn9498(m, 1, P)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Q = ac
	goto j
}
func Fn4992(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, f, T, k, U, o, g, l, V, p, W, X, q, h, r int32
	var Y, d, e, s, Z, n, t, u, aa, v, ab, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, P, ac, ad, Q int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9490(m, (R-int32(uint32(S^-1)>>30)&1)<<4+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	k = f + 8
	Fn11602(m, k, l0)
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
	W = *(*int32)(unsafe.Add(a, _consts[9]))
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
	P = *(*int32)(unsafe.Add(a, _consts[37]))
	if P != 0 {
		goto i
	}
	Q = 0
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f))) = 22790080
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
	ac = Fn9498(m, 1, P)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Q = ac
	goto j
}
func Fn4993(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, f, T, k, U, o, g, l, V, p, W, X, q, h, r int32
	var Y, d, e, s, Z, n, t, u, aa, v, ab, w, x, y, i, z int32
	var j, A, B, C, D, E, F, b, c, G, H, I, J, K, L, N int32
	var O, P, ac, ad, Q int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an int64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn9490(m, (R-int32(uint32(S^-1)>>30)&1)<<4+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	k = f + 8
	Fn11602(m, k, l0)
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
	W = *(*int32)(unsafe.Add(a, _consts[9]))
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
	P = *(*int32)(unsafe.Add(a, _consts[38]))
	if P != 0 {
		goto i
	}
	Q = 0
j:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f))) = 22790040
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
	ac = Fn9498(m, 1, P)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Q = ac
	goto j
}
func Fn5008(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p int32
	_ = o
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = Fn11261(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	i = Fn11544(m, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn11286(m, i)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn11308(m, n, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto c
	}
a:
	return
}
func Fn5329(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, s, t, j, b, k, c, l, G, H, n, u, v, w, f, g int32
	var I, J, K, x, y, z, o, d, p, e, q, L, N, r, A, B int32
	var C, h, i, O, P, Q, D, E int32
	F = Fn28022(m, l0)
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
	y = 9108259
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 0 {
		goto i
	}
	C = y
j:
	h = C
	i = 0
a:
	O = Fn27873(m, i)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Q = Fn27873(m, P)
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
	s = 9115919
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t != 0 {
		goto m
	}
	w = s
n:
	f = w
	g = 0
b:
	I = Fn27873(m, g)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	K = Fn27873(m, J)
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
	G = Fn27873(m, c)
	a = m.M
	H = Fn27873(m, l)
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
	L = Fn27873(m, e)
	a = m.M
	N = Fn27873(m, q)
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
func Fn5550(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = 0
	if l0 == c {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	switch d {
	case 0:
		goto g
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		b = c
		goto e
	default:
	}
a:
	b = -1
e:
	return b
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if i != 0 {
		goto h
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	return 0
c:
	g = Fn5447(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 2
	goto d
g:
	e = Fn5453(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
	goto c
b:
	return 0
h:
	j = Fn5454(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		b = -1
		goto e
	}
	goto f
	goto f
}
func Fn5822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, b, d, g, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = f - 1328
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d&64 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	e = g - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	if d&128 != 0 {
		goto d
	}
	Fn9443(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto c
d:
	Fn28045(m, b)
	a = m.M
	goto a
e:
	return
}
func Fn5951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h int64
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[39])))
	if d != 58 {
		goto b
	}
	if b != 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[40])))
	Fn9591(m, l2+81952, f)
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
	Fn9593(m, l2+81952, 0)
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
	h = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(h)
	return
}
func Fn5954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	var i int64
	b = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[39])))
	if b == 58 {
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if d != 1 {
		goto d
	}
	Fn9593(m, l2+81952, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f)+120)))
	if g != 1 {
		goto f
	}
	Fn9593(m, l2+81952, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return
b:
	i = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[40])))
	if i != 0 {
		goto e
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn6006(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, R, S, j, T, k, U, p, f, l, V, q, W, X, r, g int32
	var s, Y, d, e, t, Z, n, u, v, aa, w, ab, x, y, z, h int32
	var A, i, B, C, D, E, F, G, b, c, H, I, J, K, L, N int32
	var O, P, Q int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	o = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = Fn9498(m, o, (R-int32(uint32(S^-1)>>30)&o)<<4+56)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	k = j + 8
	Fn11602(m, k, l0)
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
	W = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Q = 25551260
	base.MemoryCopy(m, Q, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[41])) = 4549
	*(*int32)(unsafe.Add(a, _consts[42])) = 8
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
func Fn6016(m *base.Module, l0 int32, l1 int32) {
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
	if l&4194304 != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
e:
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	if i == j {
		goto e
	}
	goto h
c:
	e = 3
	goto d
}
func Fn6024(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	if i == j {
		goto e
	}
	goto h
c:
	e = 3
	goto d
}
func Fn6037(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, h, i, d, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if b == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
d:
	return
b:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
e:
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto f
	}
a:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, _consts[44]))
	if h == i {
		goto d
	}
	goto a
	goto a
}
func Fn6046(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
d:
	return
b:
	h = *(*int32)(unsafe.Add(a, _consts[44]))
	i = Fn9987(m, h, 8587858, 0)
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
func Fn6057(m *base.Module, l0 int32, l1 int32) {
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
	if n&33554431 != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
e:
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	if i == j {
		goto e
	}
	goto h
c:
	e = 3
	goto d
}
func Fn6061(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	if i == j {
		goto e
	}
	goto h
c:
	e = 3
	goto d
}
func Fn6063(m *base.Module, l0 int32, l1 int32) {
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
	if n&100663296 != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
e:
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	if i == j {
		goto e
	}
	goto h
c:
	e = 3
	goto d
}
func Fn6064(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	if i == j {
		goto e
	}
	goto h
c:
	e = 2
	goto d
}
func Fn6066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, h, i, d, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if b == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
d:
	return
b:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
e:
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto f
	}
a:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, _consts[44]))
	if h == i {
		goto d
	}
	goto a
	goto a
}
func Fn6072(m *base.Module, l0 int32, l1 int32) {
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
	if n&134217728 != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
e:
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	if i == j {
		goto e
	}
	goto h
c:
	e = 3
	goto d
}
func Fn6073(m *base.Module, l0 int32, l1 int32) {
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
	if n&268435456 != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
e:
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	if i == j {
		goto e
	}
	goto h
c:
	e = 3
	goto d
}
func Fn6093(m *base.Module, l0 int32, l1 int32) {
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
	if l&16777216 != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
e:
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	if i == j {
		goto e
	}
	goto h
c:
	e = 3
	goto d
}
func Fn6105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, h, i, d, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if b == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k & 119
d:
	return
b:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
e:
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto f
	}
a:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, _consts[44]))
	if h == i {
		goto d
	}
	goto a
	goto a
}
func Fn6115(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l&33554431 != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
e:
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	if i == j {
		goto e
	}
	goto h
c:
	e = 3
	goto d
}
func Fn6120(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, h, i, d, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if b == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k & 39
d:
	return
b:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
e:
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto f
	}
a:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, _consts[44]))
	if h == i {
		goto d
	}
	goto a
	goto a
}
func Fn6143(m *base.Module, l0 int32, l1 int32) {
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
	Fn6031(m, l0, l1, k, 0, b, 1, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	return
b:
	d = *(*int32)(unsafe.Add(a, _consts[43]))
	if d != 0 {
		goto f
	}
g:
	e = 0
	Fn11878(m, e, 8491231, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = *(*int32)(unsafe.Add(a, _consts[44]))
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
func Fn6161(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l&268435456 != 0 {
		goto c
	}
	e = 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
e:
	return
a:
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	if i == j {
		goto e
	}
	goto h
c:
	e = 3
	goto d
}
func Fn6165(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, h, i, d, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if b == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k & 65632
d:
	return
b:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
e:
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto f
	}
a:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, _consts[44]))
	if h == i {
		goto d
	}
	goto a
	goto a
}
func Fn6197(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, _consts[44]))
	if j == k {
		goto e
	}
	goto h
c:
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = n&1 | 2
	goto d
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[44]))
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
func Fn6199(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, _consts[44]))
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
func Fn6200(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[44]))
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
func Fn6201(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[44]))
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
func Fn6202(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[44]))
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
func Fn6205(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = *(*int32)(unsafe.Add(a, _consts[44]))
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
func Fn6208(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[44]))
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
func Fn6227(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[44]))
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
func Fn6231(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto g
	}
h:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, _consts[44]))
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
func Fn6264(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, h, i, d, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if b == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
d:
	return
b:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
e:
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[43]))
	if c != 0 {
		goto f
	}
a:
	d = 0
	Fn11878(m, d, 8491231, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, _consts[44]))
	if h == i {
		goto d
	}
	goto a
	goto a
}
func Fn6265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, w, c, i, x, y, j, z, k, d, l, A, b, n, B int32
	var e, C, D, o, f, g, p, E, q, F, r, s, h, t int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if c == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l != 0 {
		goto e
	}
f:
	h = 0
b:
	if h != 0 {
		goto g
	}
	t = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
i:
	return
c:
	Fn9528(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return
	}
j:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[43]))
	if i != 0 {
		goto k
	}
l:
	j = 0
	Fn11878(m, j, 8491231, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto j
	}
	return
k:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	y = *(*int32)(unsafe.Add(a, _consts[44]))
	if x == y {
		goto i
	}
	goto l
e:
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b = A
	n = l << 4
m:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if B == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == d {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+20))
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if C != D {
		goto a
	}
	o = 1
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == g {
		h = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if p != E {
		goto a
	}
	q = 16
	F = Fn28009(m, f+q, g+q, p)
	a = m.M
	if F == 0 {
		h = o
		goto b
	}
a:
	r = 16
	s = n - r
	if s != 0 {
		b = b + r
		n = s
		goto m
	}
	goto f
g:
	t = 3
	goto h
}
func Fn6361(m *base.Module) {
	a := m.M
	var f, b, c, g, h, i, j, k, d, l, e, n, o, p int32
	_, _, _ = g, j, n
	f = m.G0
	b = f - 544
	m.G0 = b
	c = 1
	g = Fn9100(m, 9026533, 38, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b))) = i * 60
	j = Fn9116(m, b+16, 513, 8952479, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = b + 16
	l = Fn28022(m, d)
	a = m.M
	e = 1
	n = Fn9100(m, d, l, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn6360(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = b + 544
		return
	}
a:
	return
}
func Fn6381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[46])) = h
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
	Fn8929(m, w, 2, 9212533, w)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return -1
	}
m:
	return 0
k:
	y = 0
	Fn8929(m, y, 2, 9273776, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto m
	}
	return -1
}
func Fn6468(m *base.Module, l0 int32) {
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
	Fn11878(m, f, 8895068, f)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11805(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	return
f:
	Fn11805(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	n = Fn6406(m, b, l, 1)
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
func Fn6469(m *base.Module, l0 int32) {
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
	Fn11878(m, e, 8895068, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
b:
	Fn11805(m, b+32)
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
	n = Fn6406(m, b, g, 1)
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
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))))
	l = *(*int32)(unsafe.Add(a, uint32(c+k)))
	g = l
	goto h
}
func Fn6475(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, S, T, g, U, p, h, V, q, i, n, W, r, X, Y, s int32
	var j, t, Z, e, f, u, aa, o, v, w, ab, x, ac, y, z, A int32
	var k, B, l, C, D, E, F, G, H, b, c, I, J, K, L, N int32
	var O, P, Q, ad, R int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(d)+24))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = Fn9490(m, (S-int32(uint32(T^-1)>>30)&1)<<4+304)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	p = 256
	base.MemoryFill(m, g, int32(0), p)
	h = g + p
	Fn11602(m, h, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = q
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i == q {
		goto a
	}
	n = g + 288
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if W&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if r == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+r)))
	s = Y
d:
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	t = j + i<<4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z != 1 {
		goto e
	}
	A = i & 3
	if A != 0 {
		goto f
	}
	G = n
	H = j
g:
	if uint32((i-1)&268435455) < 3 {
		goto a
	}
	b = G
	c = H
h:
	ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	I = 24
	ai = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ai
	J = 16
	aj = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = aj
	K = 40
	ak = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = ak
	L = 32
	al = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = al
	N = 48
	am = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = am
	O = 56
	an = *(*int64)(unsafe.Add(a, uint32(c+O)))
	*(*int64)(unsafe.Add(a, uint32(b+O))) = an
	P = -64
	Q = c - P
	if Q != t {
		b = b - P
		c = Q
		goto h
	}
a:
	Fn11608(m, h, l0)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		R = 256
		base.MemoryCopy(m, g, l0-R, R)
		return h
	}
b:
	return 0
c:
	s = d + 32
	goto d
e:
	e = n
	f = j
i:
	u = 4
	aa = *(*int32)(unsafe.Add(a, uint32(f+u)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = w
	*(*int32)(unsafe.Add(a, uint32(e+u))) = aa
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if w&65280 != 0 {
		goto j
	}
k:
	x = 12
	ac = *(*int32)(unsafe.Add(a, uint32(f+x)))
	*(*int32)(unsafe.Add(a, uint32(e+x))) = ac
	y = 16
	z = f + y
	if z != t {
		e = e + y
		f = z
		goto i
	}
	goto a
j:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	goto k
f:
	k = n
	B = A
	l = j
l:
	ae = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = af
	C = 16
	D = k + C
	E = l + C
	F = B - 1
	if F != 0 {
		k = D
		B = F
		l = E
		goto l
	}
	G = D
	H = E
	goto g
}
func Fn6493(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l int32
	_ = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
	b = Fn9471(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	f = Fn27405(m, b+48, b+16)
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
	Fn9528(m)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
c:
	Fn9443(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[48]))
	j = Fn9987(m, i, 8591181, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
}
func Fn6566(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, r, c, s, f, d, t, u, g, b, h, i, j, k, l, e int32
	var n, o, p, v int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	c = Fn9468(m)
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
	Fn27541(m, d, 64)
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
	Fn27479(m, h, d)
	a = m.M
	i = b + 800
	Fn27479(m, i, f+-32)
	a = m.M
	j = b + 320
	Fn27506(m, j, h)
	a = m.M
	k = b + 160
	Fn27506(m, k, i)
	a = m.M
	l = b + 640
	Fn27488(m, l, k)
	a = m.M
	e = b + 480
	Fn27484(m, e, j, l)
	a = m.M
	n = b + 600
	Fn27483(m, b, e, n)
	a = m.M
	o = b + 520
	p = b + 560
	Fn27483(m, b+40, o, p)
	a = m.M
	Fn27483(m, b+80, p, n)
	a = m.M
	Fn27483(m, b+120, e, o)
	a = m.M
	Fn27504(m, c+16, b)
	a = m.M
	m.G0 = b + g
	m.G0 = d - -64
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(v)
	return
b:
	Fn9528(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
}
func Fn6665(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	e = Fn9565(m, d, 8702610, a)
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
	Fn6666(m, l1, h-56, 8446493, 5, a+8)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6667(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i int32
	c = m.G0
	a = c - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	e = Fn9565(m, d, 8702610, a)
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
	Fn6666(m, l1, h-56, 8446443, 5, a+8)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, i, j, k, l, n, o, p, b, q int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if d&1 != 0 {
		goto b
	}
	c = l0 - 56
	switch l1 - 1 {
	case 0:
		goto c
	default:
	case 2, 3:
		goto d
	}
	g = Fn11595(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	e = Fn11595(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
d:
	o = Fn6640(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
	return b
c:
	i = Fn6640(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	l = Fn11286(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
}
func Fn6696(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if e&2 == 0 {
		goto a
	}
	f = Fn11592(m, l0, l1, 2, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h&64 != 0 {
		goto c
	}
	c = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn6650(m, 1, l0, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
e:
	m.G0 = b + 16
	return
a:
	Fn11573(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto e
	}
b:
	return
c:
	c = 6
	goto d
}
func Fn6754(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g, h, i, j, k int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(c-4136)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9565(m, f, 9291315, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != -1 {
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn6729(m, i, c-4168, 0, j, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6764(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		Fn9528(m)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return
		}
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(e-4124)))
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		if f&64 != 0 {
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
			return
		}
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	h = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return
}
func Fn6784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, c, i int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9565(m, f, 8720096, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == -1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e-4092))) = c
a:
	m.G0 = b + 16
	return
b:
	return
c:
	Fn9538(m, 1, 9212670, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, c, i int32
	if l2 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn9498(m, 1, 96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f - 4168
	Fn11466(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 22871040
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	return b
b:
	d = 0
	Fn11878(m, d, 8871591, d)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
}
func Fn6831(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, d, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = Fn9565(m, g, 8720096, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	if h != -1 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if c < 0 {
			e = 2
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			k = *(*int32)(unsafe.Add(a, uint32(j-24)))
			l = *(*int32)(unsafe.Add(a, uint32(k)+8))
			if c < l {
				d = 3
			} else {
				d = 2
			}
			e = d
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	} else {
	}
	m.G0 = b + 16
	return
}
func Fn6884(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c, i, h, j, k int32
	d = l0 - 12
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b != 0 {
		goto b
	}
c:
	Fn11604(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
b:
	e = l0 - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if f != 0 {
		goto d
	}
e:
	Fn9443(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
d:
	c = f << 4
f:
	Fn11805(m, c+(b-16))
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	h = c - 16
	if h != 0 {
		c = h
		goto f
	}
	goto e
a:
	return
}
func Fn6944(m *base.Module, l0 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[50]))
	g = Fn9987(m, f, 9224305, 0)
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
	Fn6903(m, d, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	goto a
	goto a
}
func Fn6968(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
g:
	return
b:
	d = 0
	Fn11878(m, d, 8923822, d)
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
func Fn6993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, g, d, h, b, i, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if g == -1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c-28)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if i&64 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	return
a:
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
d:
	return
b:
	d = 0
	Fn11878(m, d, 8923822, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, d, j, k int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9565(m, f, 8720096, b)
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
	Fn11878(m, d, 8923822, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6999(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, d, j, k int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9565(m, f, 8720096, b)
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
	Fn11878(m, d, 8923822, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7029(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	return
e:
	c = 0
	Fn11878(m, c, 8923822, c)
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
func Fn7053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn9470(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn11466(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 22878352
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	return b
b:
	d = 0
	Fn11878(m, d, 8871591, d)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
c:
	e = 0
	Fn11878(m, e, 8895399, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
}
func Fn7065(m *base.Module, l0 int32, l1 int32) {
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
func Fn7229(m *base.Module, l0 int32, l1 int32) {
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
func Fn7294(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, l, e, n, c, o, f, p, g, q, h, d, i, r int32
	var s, t int32
	Fn7601(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b))) = 8447306
	Fn7603(m, 2, b)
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
	o = *(*int32)(unsafe.Add(a, _consts[51]))
	f = Fn11258(m, o, 8738717, 13)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8713797
	Fn7603(m, 2, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = c + 16
	Fn7604(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9033(m, l0)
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
	q = *(*int32)(unsafe.Add(a, _consts[49]))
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
func Fn7361(m *base.Module, l0 int32) {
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
	Fn9443(m, c)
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
	Fn9443(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
a:
	Fn9443(m, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
c:
	return
}
func Fn7485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c = Fn9150(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = 22921840
	ag = 22921904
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
	e = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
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
func Fn7487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c = Fn9150(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = 22921968
	ag = 22922000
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
	e = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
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
func Fn7489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c = Fn9150(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = 22922000
	ag = 22921968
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
	e = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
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
func Fn7565(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, f, b, h, i, c, g, d int32
	a = Fn28030(m, l0, l1)
	e = m.M
	f = base.B2i32(a != 0)
	if l0 == a {
		d = f
		goto a
	}
	if a == 0 {
		d = f
		goto a
	}
	b = a
d:
	h = int32(*(*uint8)(unsafe.Add(e, uint32(b-1))))
	if h != 10 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(b-2))))
	if i != 13 {
		goto b
	}
	return 1
a:
	return d
c:
	d = g
	goto a
b:
	c = Fn28030(m, b+1, l1)
	e = m.M
	g = base.B2i32(c != 0)
	if l0 == c {
		d = g
		goto a
	}
	if c != 0 {
		b = c
		goto d
	}
	goto c
	goto c
}
func Fn7598(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, c, d, h, i, j, k, l, n int32
	_ = l
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if f&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	c = 262
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = *(*int32)(unsafe.Add(a, uint32(h)+56))
	j = m.T0[i].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn11300(m, j, 8829164, 27, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = b + 16
	return
b:
	c = 6
	goto c
a:
	return
}
func Fn7656(m *base.Module, l0 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[56]))
	j = *(*int32)(unsafe.Add(a, _consts[57]))
	e = Fn11509(m, h, 0, i, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e == 0 {
		c = -1
		goto a
	}
	l = Fn9143(m, e, 536870917, b+12, 1)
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
func Fn8000(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f int32
	c = m.G0
	a = c - 32
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 19
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	e = Fn9565(m, d, 8990925, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	if e != -1 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	} else {
	}
	m.G0 = a + 32
	return
}
func Fn8030(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, i, j, c, f, k, g, h, d, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if j&8 != 0 {
		goto e
	}
	if 0 < b {
		goto f
	}
a:
	return
b:
	d = 0
	Fn9530(m, h, b, d, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	return
d:
	e = 1
	Fn9529(m, e, -1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		h = e
		goto b
	}
c:
	return
e:
	h = 10
	goto b
f:
	c = l0 + 48
	f = b
g:
	Fn8029(m, c, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	g = f - 1
	if g != 0 {
		c = c + 16
		f = g
		goto g
	}
	goto a
	goto a
}
func Fn8032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, i, j, c, f, k, g, h, d, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if j&8 != 0 {
		goto e
	}
	if 0 < b {
		goto f
	}
a:
	return
b:
	d = 0
	Fn9530(m, h, b, d, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	return
d:
	e = 1
	Fn9529(m, e, -1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		h = e
		goto b
	}
c:
	return
e:
	h = 10
	goto b
f:
	c = l0 + 48
	f = b
g:
	Fn8031(m, c, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	g = f - 1
	if g != 0 {
		c = c + 16
		f = g
		goto g
	}
	goto a
	goto a
}
func Fn8083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, c, d int32
	var l int64
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if e != 0 {
		goto b
	}
	d = 0
c:
	return d
b:
	if l0 == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g != 0 {
		goto e
	}
	Fn11806(m, b+8)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
f:
	k = *(*int32)(unsafe.Add(a, _consts[43]))
	if k != 0 {
		goto g
	}
	c = 0
h:
	d = c
	goto c
d:
	Fn11805(m, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
e:
	Fn9637(m, b, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto f
g:
	c = -1
	goto h
}
func Fn8199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn9490(m, b&-8+24)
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
func Fn8340(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9565(m, d, 9069318, b)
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
func Fn8471(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, d, S, l, T, p, g, n, U, q, V, W, r, h, s int32
	var X, e, f, t, Y, o, u, v, Z, w, aa, x, y, z, i, A int32
	var j, B, C, D, E, F, G, b, c, H, I, J, K, L, N, O int32
	var P int32
	var k, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25635256
	l = d + 32
	Fn11602(m, l, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == p {
		goto a
	}
	n = d + 64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if U&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
	W = *(*int32)(unsafe.Add(a, uint32(V+q)))
	r = W
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	s = h + g<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X != 1 {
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
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -1
	return l
b:
	return 0
c:
	r = l0 + 32
	goto d
e:
	e = n
	f = h
i:
	t = 4
	Y = *(*int32)(unsafe.Add(a, uint32(f+t)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = v
	*(*int32)(unsafe.Add(a, uint32(e+t))) = Y
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if v&65280 != 0 {
		goto j
	}
k:
	w = 12
	aa = *(*int32)(unsafe.Add(a, uint32(f+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = aa
	x = 16
	y = f + x
	if y != s {
		e = e + x
		f = y
		goto i
	}
	goto a
j:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	goto k
f:
	i = n
	A = z
	j = h
l:
	ab = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ac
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
func Fn8487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	e = Fn9565(m, d, 8623239, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, _consts[59]))
	j = Fn11510(m, h, 8395300, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11507(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn8580(m *base.Module, l0 int32) {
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
	Fn9443(m, e)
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
func Fn8594(m *base.Module, l0 int32) int32 {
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
	Fn8929(m, c, 2, 8916977, c)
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
func Fn8600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, i, j, k, l int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	j = *(*int32)(unsafe.Add(a, uint32(i)+180))
	k = m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, 25, b+12, 4, 0, l0+692, f, g, h, j, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	m.G0 = b + 16
	return k
}
func Fn8654(m *base.Module, l0 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[i].(func(*base.Module, int32))(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto e
}
func Fn8669(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, b, h, i, d, j, e, k, f, l, n int32
	_ = h
	c = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	h = Fn11852(m, b+12, c, 8559903, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = Fn28022(m, d)
	a = m.M
	e = Fn11258(m, 25635320, d, j)
	a = m.M
	if e != 0 {
		goto b
	}
	f = 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, l)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 16
		return f
	}
a:
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	f = k
	goto c
}
func Fn8694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, g, a, h, i int32
	c = l1
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*int32)(unsafe.Add(b, _consts[61]))
		g = *(*int32)(unsafe.Add(b, _consts[62]))
		a = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, 1, f<<2+88, c)
		b = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		if a != 0 {
			*(*int32)(unsafe.Add(b, uint32(a))) = l0
			*(*uint8)(unsafe.Add(b, uint32(a)+4)) = uint8(c)
			base.MemoryCopy(m, a+8, int32(25493016), int32(80))
		} else {
		}
		i = m.G0
		m.G0 = i + 32
		return a
	}
}
func Fn8726(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, b, h, i, j, k, l, n, o int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	if l0 != 0 {
		goto c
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+64))
	m.T0[f].(func(*base.Module, int32))(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto e
	}
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	l = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[l].(func(*base.Module, int32, int32))(m, l0, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto d
	}
a:
	return
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	i = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[i].(func(*base.Module, int32, int32))(m, b, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn8734(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[63]))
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
func Fn8818(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, f, k, l, c, d, g, n, o, e, h, p int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto a
	}
	k = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	h = k
e:
	p = m.G0
	m.G0 = p + 32
	return h
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == c {
		e = c
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		e = c
		goto c
	}
	n = m.T0[g].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = n
c:
	h = e
	goto e
b:
	return 0
}
func Fn8914(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, d, h, b, c, i, f, j, k, g int32
	e = 0
	d = Fn11816(m, l0, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	g = e
c:
	return g
a:
	return 0
b:
	b = Fn28022(m, d)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	if b != 0 {
		goto d
	}
e:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(j)
	Fn9443(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = c
	goto c
d:
	base.MemoryCopy(m, f, d, b)
	goto e
}
func Fn8977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, b, n, B, C, aa, D, E, F, ab, ac, o, G, p, ad, H int32
	var I, J, q, K, L, N, c, d, f, O, ae, r, g, h, s, P int32
	var t, Q, R, u, i, j, v, S, T, U, w, k, x, V, y, W int32
	var X, z, e, l, Y, A int32
	Z = m.G0
	b = Z - 1024
	m.G0 = b
	if l1 == 0 {
		goto e
	}
	o = Fn27826(m, l0)
	a = m.M
	G = Fn28022(m, o)
	a = m.M
	if uint32(l2) <= uint32(G) {
		goto f
	}
	H = G + 1
	if H != 0 {
		goto g
	}
h:
	I = 0
i:
	J = I
j:
	if J == 0 {
		A = l1
		goto b
	}
	q = 8590163
	if (l1^q)&3 != 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(K)
	if K == 0 {
		goto m
	}
	L = 1
	N = l2 - L
	c = N
	d = l1 + L
	f = 8590164
	O = base.B2i32(N != 0)
n:
	if O == 0 {
		z = d
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ae == 0 {
		goto o
	}
	if uint32(c) < 4 {
		i = c
		j = d
		v = f
		goto d
	}
	r = c
	g = d
	h = f
p:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	P = -2139062144
	if (16843008-s|s)&P != P {
		S = r
		T = g
		U = h
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	t = 4
	Q = g + t
	R = h + t
	u = r - t
	if 3 < uint32(u) {
		r = u
		g = Q
		h = R
		goto p
	}
	i = u
	j = Q
	v = R
d:
	if i == 0 {
		z = j
		goto c
	}
	S = i
	T = j
	U = v
q:
	w = S
	k = T
	x = U
r:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(V)
	if V == 0 {
		goto s
	}
	y = 1
	W = k + y
	X = w - y
	if X != 0 {
		w = X
		k = W
		x = x + y
		goto r
	}
	z = W
c:
	e = 0
	l = z
a:
	if e != 0 {
		goto t
	}
u:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+(l2-base.B2i32(l2 != Y))))) = uint8(Y)
	A = l1
b:
	m.G0 = b + 1024
	return A
e:
	n = Fn27826(m, l0)
	a = m.M
	B = Fn28022(m, n)
	a = m.M
	if 1024 <= uint32(B) {
		goto v
	}
	D = B + 1
	if D != 0 {
		goto w
	}
x:
	E = 0
y:
	if E != 0 {
		goto z
	}
	F = b
A:
	ab = Fn9499(m, F)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto B
	}
	A = ab
	goto b
v:
	C = 1023
	base.MemoryCopy(m, b, n, C)
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b+C))) = uint8(aa)
	E = 68
	goto y
w:
	base.MemoryCopy(m, b, n, D)
	goto x
z:
	F = 8590163
	goto A
B:
	return 0
f:
	if l2 == 0 {
		I = 68
		goto i
	}
	p = l2 - 1
	if p != 0 {
		goto C
	}
D:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+p))) = uint8(ad)
	J = 68
	goto j
C:
	base.MemoryCopy(m, l1, o, p)
	goto D
g:
	base.MemoryCopy(m, l1, o, H)
	goto h
k:
	i = l2
	j = l1
	v = q
	goto d
l:
	c = l2
	d = l1
	f = q
	O = base.B2i32(l2 != 0)
	goto n
m:
	e = l2
	l = l1
	goto a
o:
	e = c
	l = d
	goto a
s:
	e = w
	l = k
	goto a
t:
	base.MemoryFill(m, l, int32(0), e)
	goto u
}
func Fn8978(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, g, h, i int32
	var d, j int64
	b = Fn9465(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(f)
	j = int64(*(*int32)(unsafe.Add(a, _consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	c = Fn9233(m, 23128292, b, 0, 9227529)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = i | 16
	return c
a:
	return 0
b:
	Fn9443(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return c
}
func Fn9113(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var d, e, f, a, g, i int32
	var b, h int64
	if l2 == 88 {
		d = 23127248
	} else {
		d = 23127216
	}
	e = -1
	b = l0
	f = 0
	for {
		a = f - 1
		g = a + l3
		i = int32(*(*uint8)(unsafe.Add(c, uint32(d+base.I32_wrap_i64(b)&int32(int64(e<<(uint(l1)%32))^int64(e))))))
		*(*uint8)(unsafe.Add(c, uint32(g))) = uint8(i)
		h = int64(uint64(b) >> (uint(base.I64_extend_i32_u(l1)) % 64))
		if h != 0 {
			b = h
			f = a
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(c, uint32(l4))) = 0 - a
	return g
}
func Fn9139(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, c, k, l, d, n, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = Fn11257(m, g+44, 8583174, 17)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = 0
	Fn10039(m, h, l0+8, j, b, c, c, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if l == 4 {
		goto b
	}
	Fn11805(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = -1
c:
	m.G0 = b + 16
	return e
a:
	return 0
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = d | d>>31
	goto c
}
func Fn9151(m *base.Module, l0 int32) {
	a := m.M
	var c, e, d, f, b, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	b = d
a:
	if b == 0 {
		goto c
	}
	h = b
d:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	b = e
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto e
	}
	h = g
	goto d
}
func Fn9172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c int32
	var d, g int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryFill(m, l1, int32(0), int32(144))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = 0
	d = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 12
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	g = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = g
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f&1 != 0 {
		c = 33060
	} else {
		c = 33206
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	return 0
}
func Fn9197(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn12044(m, i, b+24)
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
	p = Fn27949(m, c)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if p == 0 {
		d = g
		goto a
	}
	Fn27950(m, c)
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
	*(*int32)(unsafe.Add(a, _consts[66])) = 8
	h = -1
	goto l
g:
	return 0
h:
	j = 0
	goto i
}
func Fn9266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, b, f, c, i, j, g, k, l, n, d int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	base.MemoryFill(m, l2, e, int32(144))
	f = -1
	c = Fn9264(m, l0, b+12, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		d = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g == 0 {
		d = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, k, l1, l2, l3)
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
func Fn9282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn9243(m, l0, 8, 0, a+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	Fn9221(m, l0, 8632463, 2, 1, 56, 8632423, 0)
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
func Fn9283(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn9243(m, l0, c, 0, a+c)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	Fn9221(m, l0, 8632463, 2, 1, 56, 8632423, 0)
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
func Fn9357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, d, f, g, h, i int32
	var j, k int64
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if b != e {
		goto b
	}
	switch b - 5 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	h = Fn11691(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return h ^ 1
b:
	return 1
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == d {
		goto e
	}
	f = Fn11348(m, c, d, 7279, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return base.B2i32(f != 0)
c:
	j = *(*int64)(unsafe.Add(a, uint32(l0)))
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(j != k)
e:
	return 0
a:
	return 0
}
func Fn9388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, c, d, i, j, k, l, n, o, g, p, q, r, s, e, a int32
	var t, u, h, f, v, w int32
	if l0&7 != 0 {
		b = l0&1073741688 | 1073741952
	} else {
		b = l0 & 1073741823
	}
	if b&192 != 0 {
		c = b | 1073741824
	} else {
		c = b
	}
	if c&768 != 0 {
		d = c | -1073741824
	} else {
		d = c
	}
	if d&128 != 0 {
		i = 0
		if l2&1023 == i {
			h = l2
			f = i
		} else {
			j = l2<<1&2 | l2
			if l0&538968071 != 0 {
				k = 6291456
			} else {
				k = 4194304
			}
			if l0&12582912 != 0 {
				l = k
			} else {
				l = 6291456
			}
			if l3 == 0 {
				h = j
				f = l
			} else {
				if l1&572 != 0 {
					if l0&538968071 != 0 {
						n = 6291456
					} else {
						n = 4194304
					}
					if l0&12582912 != 0 {
						o = n
					} else {
						o = 6291456
					}
					g = o
				} else {
					g = 0
				}
				if l1&64 == 0 {
					e = g
				} else {
					p = g | 8388608
					if l3 == 1 {
						e = p
					} else {
						if l0&7 != 0 {
							q = 10485760
						} else {
							q = p
						}
						if l0&538968064 != 0 {
							r = 6291456
						} else {
							r = 4194304
						}
						if l0&12582912 != 0 {
							s = r
						} else {
							s = 6291456
						}
						e = q | s
					}
				}
				if l1&3 != 0 {
					a = e | 8388608
				} else {
					a = e
				}
				if a&8388608 != 0 {
					t = a | 4194304
				} else {
					t = a
				}
				if l0&2097152 != 0 {
					u = t
				} else {
					u = a
				}
				h = j
				f = u
			}
		}
		if f&14680064 != 0 {
			v = h << 10 & 1046528
		} else {
			v = 0
		}
		w = f | v | d
	} else {
		w = d
	}
	return w
}
func Fn9406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, g, d, h, e, f, i, j int32
	var k int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	c = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	d = Fn9491(m, g, c<<4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = d
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = b << 4
	f = d + e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	j = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(j+e)+12)) = 0
	return b
}
func Fn9424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, l, e, n int32
	f = *(*int32)(unsafe.Add(a, _consts[67]))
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
func Fn9551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, e, f, i, j, k, l, n, g, b int32
	c = *(*int32)(unsafe.Add(a, _consts[3]))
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
	k = Fn11668(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[43]))
	if n != 0 {
		goto f
	}
	g = k
g:
	b = g
b:
	return b
d:
	i = Fn9549(m, 8705109, l1)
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
func Fn9560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, c, d, i, j, k, e, l, f, g int32
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	b = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto a
	}
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i < d {
		g = d
		goto c
	}
a:
	j = Fn9552(m, l0, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		goto d
	}
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = 1
c:
	return g
b:
	return 0
d:
	e = Fn9548(m, l0, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
		f = e
		goto e
	}
	return 0
}
func Fn9624(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, f, g, h, c, i, o, d, e, j, p, k, q, l int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	if l1 != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	f = l1
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 4
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, _consts[68]))
	if h == c {
		goto d
	}
e:
	Fn11375(m, l0, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
g:
	l = f - 1
	if l != 0 {
		f = l
		goto c
	}
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if i == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	d = o
	e = i - 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	p = base.B2i32(j == c)
	if j == c {
		goto j
	}
	if e != 0 {
		d = d + 4
		e = e - 1
		goto i
	}
j:
	k = p
k:
	if k != 0 {
		goto g
	}
	goto e
h:
	k = 0
	goto k
f:
	return
}
func Fn9632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, e, b, f, h, g, d, i, j, k, l int32
	c = 0
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	if e == c {
		d = c
		goto a
	}
	b = e
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h == 1 {
		goto b
	}
	d = b
a:
	i = Fn9564(m, l0, l1, d, l2, l4, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if l3 != 0 {
		goto e
	}
f:
	return i
g:
	d = c
	goto a
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g != 0 {
		b = g
		goto d
	}
	goto g
c:
	return 0
e:
	k = Fn9629(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	goto f
}
func Fn9643(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, e, c, j, f, g, k, d, l, n int32
	_ = l
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i&64 != 0 {
		e = 6
	} else {
		e = 262
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	c = 0
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	f = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if f == c {
		d = c
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(f)+12))
		if g == 0 {
			d = c
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(g)+4))
			d = int32(uint32(k) >> 31)
		}
	}
	l = Fn9636(m, l0, b, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	m.G0 = b + 16
	return
}
func Fn9734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, h, b, g, d, c, i, j, k, e int32
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	if l1 != 1 {
		e = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if g&2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = g | 2048
	e = f
b:
	m.G0 = b + 16
	return e
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if d&2 != 0 {
		goto d
	}
	if d&1 != 0 {
		goto e
	}
	if d&268435456 != 0 {
		goto f
	}
	c = 8514011
a:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	j = Fn11854(m, 0, 9034854, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto g
	}
	e = j
	goto b
d:
	c = 8477100
	goto a
e:
	c = 8876096
	goto a
f:
	c = 8691348
	goto a
g:
	return 0
}
func Fn9789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, g, c, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		Fn9528(m)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return
		}
		return
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if f == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, _consts[70]))
		g = *(*int32)(unsafe.Add(a, _consts[71]))
		c = *(*int32)(unsafe.Add(a, _consts[69]))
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
func Fn9792(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, b, g, c, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		Fn9528(m)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return
		}
		return
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if f == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, _consts[73]))
		g = *(*int32)(unsafe.Add(a, _consts[74]))
		c = *(*int32)(unsafe.Add(a, _consts[72]))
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
func Fn9821(m *base.Module, l0 int32, l1 int32) {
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
	Fn11878(m, e, 8804524, e)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	return
b:
	Fn9528(m)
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
func Fn9839(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, c, h, i int32
	d = 0
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(d)
	Fn9840(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[76]))
	if b != 0 {
		goto c
	}
d:
	Fn11320(m, 25637796)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		base.MemoryCopy(m, int32(25637772), l0, int32(68))
		return
	}
a:
	return
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if f&64 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	c = g - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
	goto d
}
func Fn9842(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, d, f int32
	b = *(*int32)(unsafe.Add(a, _consts[77]))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c&64 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	d = e - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	if c&128 != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, _consts[77])) = l0
	return
b:
	Fn28045(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[77])) = l0
	return
c:
	return
}
func Fn9985(m *base.Module) {
	a := m.M
	var b, c, f, d, g, h, i, e, j int32
	b = *(*int32)(unsafe.Add(a, _consts[43]))
	if b == 0 {
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = c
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
	Fn11215(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	if e == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
a:
	return
c:
	Fn11600(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
d:
	return
}
func Fn10008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, b, g, h, i, d, j, e, k int32
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	b = Fn11853(m, 0, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn9988(m, l0, b, l1)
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
	Fn9443(m, b)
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
	Fn28045(m, b)
	a = m.M
	goto b
}
func Fn10030(m *base.Module) int32 {
	a := m.M
	var f, c, g, d, e, j, h, k, b, i int32
	f = *(*int32)(unsafe.Add(a, _consts[79]))
	if f != 0 {
		b = f
		goto a
	}
	c = 0
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if g == c {
		b = c
		goto a
	}
	d = g
b:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if h != 0 {
		d = h
		goto b
	}
	b = c
a:
	if b != 0 {
		goto e
	}
	i = 9007246
f:
	return i
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)+104))
	b = k
	goto a
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j != 1 {
		goto g
	}
	goto d
e:
	i = b + 16
	goto f
}
func Fn10042(m *base.Module, l0 int32) int32 {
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
	i = *(*int32)(unsafe.Add(c, uint32(int32(uint32(e)>>3)&28)+uint32(_consts[80])))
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
func Fn10095(m *base.Module, l0 int32) {
	b := m.M
	var d, a, e, c, f int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	Fn11872(m, 2, 9243495, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn10108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, c, f, g, b, h, d, i, j, k int32
	_ = f
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	f = Fn10107(m, l0, l1, l2, l3, c+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	d = h - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&-1008 != 0 {
		goto a
	}
	Fn11215(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
b:
	return
c:
	Fn11804(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10153(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn11664(m, l0+l, d, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	return p + 28
b:
	Fn10105(m, b, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = 25638056
		goto c
	}
a:
	return 0
d:
	Fn10105(m, e, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 25638056
	goto e
}
func Fn10162(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn10161(m, l0, l1, c, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
	return 0
}
func Fn10163(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn10161(m, l0, l1, c, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
	return 0
}
func Fn10167(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn10166(m, l0, l1, c, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
	return 0
}
func Fn10168(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn10166(m, l0, l1, c, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
	return 0
}
func Fn10180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, i, j, d, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + e
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 4 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		d = l0 + j
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(d))) = h | i
		return l1 + 28
	}
a:
	k = Fn10179(m, l0, l1, c, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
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
		*(*int32)(unsafe.Add(a, uint32(d))) = i | j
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
func Fn10184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, i, j, d, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + e
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 4 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		d = l0 + j
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(d))) = h & i
		return l1 + 28
	}
a:
	k = Fn10183(m, l0, l1, c, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
	return 0
}
func Fn10185(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn10183(m, l0, l1, c, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
	return 0
}
func Fn10188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, i, j, d, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + e
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 4 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		d = l0 + j
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(d))) = h ^ i
		return l1 + 28
	}
a:
	k = Fn10187(m, l0, l1, c, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
	return 0
}
func Fn10189(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn10187(m, l0, l1, c, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
	return 0
}
func Fn10198(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn11662(m, l0+l, d, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	return p + 28
b:
	Fn10105(m, b, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = 25638056
		goto c
	}
a:
	return 0
d:
	Fn10105(m, e, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 25638056
	goto e
}
func Fn10210(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn11667(m, l0+l, d, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	return p + 28
b:
	Fn10105(m, b, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = 25638056
		goto c
	}
a:
	return 0
d:
	Fn10105(m, e, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 25638056
	goto e
}
func Fn10414(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10397(m, l0+f, e, b, l1, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	return l + 56
a:
	Fn10105(m, c, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		e = 25638056
		goto b
	}
e:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto d
}
func Fn10490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, f, e, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		f = *(*int32)(unsafe.Add(a, uint32(c)+4))
		e = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		if e&65280 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
		}
	}
	h = Fn10491(m, l0, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	return h
}
func Fn10598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, j, c, k, d, l, n, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9523(m, e, l0+f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+h)+8)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + i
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
	Fn11804(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	return o + 28
a:
	return 0
}
func Fn10809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, k, c, l, d, n, o, p int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn10061(m, g, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if k == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	d = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	return p
b:
	return 0
}
func Fn10814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, b, h, i, d, e, j, k, l, f, n int32
	var o int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = c + g
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = 1
	if int32(uint32(i)>>(uint(d<<(uint(e)%32)+6)%32))&e != 0 {
		j = Fn10809(m, l0, l1, d, b)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		return j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + l
	o = *(*int64)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	return l1 + 28
}
func Fn10977(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn11684(m, l0+l, d, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	return p + 28
b:
	Fn10105(m, b, l0)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = 25638056
		goto c
	}
a:
	return 0
d:
	Fn10105(m, e, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	g = 25638056
	goto e
}
func Fn11083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, c, j, d, e, f int32
	var g int64
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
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
func Fn11084(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11088(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 25493620
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10127(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11089(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 25493620
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10127(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11094(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = 25493620
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10127(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11095(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = 25493620
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10127(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11114(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 25493620
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10127(m, l0, c)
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
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if h <= f {
		goto a
	}
	i = 25493620
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10127(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11117(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 25493620
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10127(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11118(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 25493620
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10127(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11123(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = 25493620
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10127(m, l0, c)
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
	g = 25493620
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10127(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11126(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = 25493620
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10127(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11127(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = 25493620
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10127(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11132(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 25493620
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10127(m, l0, c)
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
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	_ = i
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if h < f {
		goto a
	}
	i = 25493620
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10127(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11135(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 25493620
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10127(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11136(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 25493620
	j = *(*int32)(unsafe.Add(a, _consts[81]))
	b = j - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if k == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	l = Fn10127(m, l0, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto e
	}
	return 0
}
func Fn11141(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = 25493620
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10127(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11142(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = 25493620
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10127(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11144(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = 25493620
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10127(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11145(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = 25493620
	h = *(*int32)(unsafe.Add(a, _consts[81]))
	b = h - 1
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
c:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if i == 1 {
		goto d
	}
	d = c
e:
	return d
a:
	return l1 + 56
b:
	*(*int32)(unsafe.Add(a, _consts[81])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto c
d:
	j = Fn10127(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = j
		goto e
	}
	return 0
}
func Fn11158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = d + 1
	if e < d {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = 4746794007248502784
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
	}
	return l1 + 28
}
func Fn11160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + f
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = d - 1
	if d <= e {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
		*(*int64)(unsafe.Add(a, uint32(b))) = -4476578029604175872
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e
	}
	return l1 + 28
}
func Fn11175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, b, h, i, d, e, j, k, f, l int32
	var n int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = c + g
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = 1
	if int32(uint32(i)>>(uint(d<<(uint(e)%32)+6)%32))&e != 0 {
		j = Fn10809(m, l0, l1, d, b)
		a = m.M
		k = m.ExcPending
		if k != 0 {
			return 0
		}
		return j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int64)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	return l1 + 28
}
func Fn11270(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, i, j, k, c, l, n, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if e&128 != 0 {
		goto c
	}
	if b == 8 {
		goto d
	}
	j = Fn9490(m, b<<4|8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
b:
	l = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = c - n<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(d-8))) = -1
	return
c:
	f = Fn9441(m, b<<4|8)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
a:
	return
d:
	h = Fn9474(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = h
	goto b
}
func Fn11343(m *base.Module, l0 int32, l1 int32) {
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
func Fn11464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, i, j int32
	if l2 != 0 {
		goto b
	}
	b = Fn9471(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn11466(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23164656
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	return b
b:
	d = 0
	Fn11878(m, d, 8871591, d)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
}
func Fn11545(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, d, b, k, l, n, o, p, q, c, r, e, f, g, s, t int32
	var h, u, v, w, i int32
	_ = u
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if d == 2075 {
		goto b
	}
	f = l0
	g = d
c:
	s = m.T0[g].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if h != 0 {
		goto e
	}
	u = Fn11542(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = w
f:
	return i
b:
	b = l0
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k&-1073741824 != 1073741824 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if l&64 != 0 {
		goto h
	}
	c = b
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if e == 2075 {
		b = c
		goto g
	}
	f = c
	g = e
	goto c
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = Fn11333(m, 25638692, n)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	c = q
	goto i
a:
	return 0
e:
	i = h
	goto f
}
func Fn11692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, c, d, j, e, f, g, k, l, n int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h == 10 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		b = i + 8
	} else {
		b = l0
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if c == 10 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
		e = d + 8
		f = j
	} else {
		e = l1
		f = c
	}
	g = f & 255
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != k {
		return 1
	}
	if uint32(g) < 4 {
		return 0
	}
	l = Fn11691(m, b, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	return l ^ 1
}
func Fn11787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, e, c, d, f int32
	a = Fn9493(m, 1, l1, l3&-8+24)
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
func Fn11799(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = l0 - 4
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(1) << (uint(c) % 32)
	if 8 <= c {
		Fn28045(m, b)
		a = m.M
	} else {
		d = c << 2
		e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = b
	}
	f = *(*int32)(unsafe.Add(a, _consts[84]))
	if f == l0 {
		*(*int32)(unsafe.Add(a, _consts[84])) = 0
	} else {
	}
	return
}
func Fn11838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, e, h, c, i, f, j, k, l, n int32
	_ = l
	g = m.G0
	b = g - 16
	m.G0 = b
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	e = Fn11261(m)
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
	j = *(*int32)(unsafe.Add(a, _consts[85]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = Fn11293(m, e, k, b)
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
func Fn11840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, d, h, c, i, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn9470(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn11466(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23227744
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
	j = Fn11282(m, e-48, 0)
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
func Fn11841(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, h, d, i, e, j int32
	var c int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9490(m, (f-int32(uint32(g^-1)>>30)&1)<<4+96)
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
	Fn11602(m, d, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = 0
	Fn11260(m, b, e, 1104, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return d
	}
a:
	return 0
}
func Fn11862(m *base.Module) {
	a := m.M
	var d, e, c, b, f, g int32
	d = *(*int32)(unsafe.Add(a, _consts[86]))
	if d == 0 {
		goto b
	}
	c = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(c)
	b = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = b
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[90])) = b
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(c)
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	f = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn12165(m, f, -1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn27830(m, -1)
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
func Fn11896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, b, g, c, h, i, d, j, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn11427(m, l1, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c <= -2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = c
	e = 0
c:
	m.G0 = b + 16
	return e
a:
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	d = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn11872(m, 2, 8955106, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = d
	goto c
}
func Fn12016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, f, g, h, l, c, b, i, n, o, p, j, d, e int32
	if l0 < 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[93]))
	if k <= l0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, _consts[94]))
	if f == 0 {
		goto g
	}
	g = f + l0*20
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= h {
		c = h
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l != 1 {
		c = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = 8
	c = -1
b:
	b = c
a:
	if b < 0 {
		e = -1
		goto c
	}
	i = 57
	n = *(*int32)(unsafe.Add(a, _consts[95]))
	if n <= b {
		d = i
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[96]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+b*12))))
	if p != 1 {
		d = i
		goto d
	}
	j = m.Gophper.Sock_listen(m, b, l1)
	a = m.M
	if j == 0 {
		e = 0
		goto c
	}
	d = j
d:
	*(*int32)(unsafe.Add(a, _consts[66])) = d
	e = -1
c:
	return e
e:
	b = l0
	goto a
f:
	b = l0
	goto a
g:
	b = l0
	goto a
}
func Fn12040(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, d, e, g, b int32
	if l0 < 0 {
		return l0
	}
	f = *(*int32)(unsafe.Add(a, _consts[93]))
	if f <= l0 {
		return l0
	}
	c = *(*int32)(unsafe.Add(a, _consts[94]))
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
			*(*int32)(unsafe.Add(a, _consts[66])) = 8
			b = -1
		}
	}
	return b
}
func Fn12054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, f, a, c, g, e int32
	d = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	c = m.Gophper.Proc_wait(m, l0, l2&1, a+12)
	b = m.M
	if c < d {
		*(*int32)(unsafe.Add(b, _consts[66])) = 0 - c
		e = -1
	} else {
		if l1 == 0 {
		} else {
			if c == 0 {
			} else {
				g = *(*int32)(unsafe.Add(b, uint32(a)+12))
				*(*int32)(unsafe.Add(b, uint32(l1))) = g
			}
		}
		e = c
	}
	m.G0 = a + 16
	return e
}
func Fn12055(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, g, a, e, c, h, f int32
	d = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	e = -1
	c = m.Gophper.Proc_wait(m, e, d, a+12)
	b = m.M
	if c < d {
		*(*int32)(unsafe.Add(b, _consts[66])) = 0 - c
		f = e
	} else {
		if l0 == 0 {
		} else {
			if c == 0 {
			} else {
				h = *(*int32)(unsafe.Add(b, uint32(a)+12))
				*(*int32)(unsafe.Add(b, uint32(l0))) = h
			}
		}
		f = c
	}
	m.G0 = a + 16
	return f
}
func Fn12082(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b, c, d int32
	if uint32(l1) <= uint32(l0) {
		goto a
	}
	a = l0
b:
	b = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	if b == 0 {
		goto c
	}
	if 192 <= uint32(b) {
		goto d
	}
	if l1-a <= b {
		goto a
	}
	d = a + b + 1
	if uint32(d) < uint32(l1) {
		a = d
		goto b
	}
a:
	return -1
c:
	return a - l0 + 1
d:
	if uint32(l1) <= uint32(a+1) {
		goto e
	}
	c = a - l0 + 2
f:
	return c
e:
	c = -1
	goto f
}
func Fn12137(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var r, b, c, h, s, t, u, i, v, j, w, k, l, d, x, y int32
	var n, f, e, o, g, p, q, z, A, B int32
	_ = A
	r = *(*int32)(unsafe.Add(a, _consts[97]))
	if r != base.I32_wrap_i64(int64(uint64(l0)>>32)) {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[98]))
	if b == 0 {
		goto a
	}
	c = base.I32_wrap_i64(l0)
	h = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s&4 != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j+(w|c)<<2)))
	if k == -1 {
		f = h
		goto b
	}
	l = k
f:
	d = l + j
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x != c {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if y != 0 {
		goto c
	}
	e = d
d:
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(o)+16))
	p = g - l1
	if uint32(p) <= uint32(g) {
		goto g
	}
	q = 0
h:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = q
	if uint32(l1) < uint32(g) {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[98]))
	A = Fn11319(m, z, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto i
	}
a:
	return
b:
	e = f
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(c) < uint32(t) {
		goto j
	}
k:
	e = 0
	goto d
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = u + c<<4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if v != 0 {
		f = i
		goto b
	}
	goto k
l:
	f = h
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != -1 {
		l = n
		goto f
	}
	goto l
g:
	q = p
	goto h
i:
	return
}
func Fn12142(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, d, S, l, T, p, h, n, U, q, V, W, r, i, s int32
	var X, e, f, t, Y, o, u, v, Z, w, aa, x, y, z, j, A int32
	var k, B, C, D, E, F, G, b, c, H, I, J, K, L, N, O int32
	var P int32
	var g, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9490(m, (Q-int32(uint32(R^-1)>>30)&1)<<4+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	l = d + 48
	Fn11602(m, l, l0)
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
	n = d + 80
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if U&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if q == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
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
	e = n
	f = i
i:
	t = 4
	Y = *(*int32)(unsafe.Add(a, uint32(f+t)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	u = 8
	v = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = v
	*(*int32)(unsafe.Add(a, uint32(e+t))) = Y
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if v&65280 != 0 {
		goto j
	}
k:
	w = 12
	aa = *(*int32)(unsafe.Add(a, uint32(f+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = aa
	x = 16
	y = f + x
	if y != s {
		e = e + x
		f = y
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
func Fn12161(m *base.Module) int64 {
	a := m.M
	var i, d, b, j, c, k, e, l, n int32
	var f, g, h, o, p, q int64
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	j = m.G0
	c = j - d
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[99]))
	e = Fn27780(m, k, 1, c+8)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, _consts[66])) = e
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		f = *(*int64)(unsafe.Add(a, uint32(c)+8))
		g = 1000000000
		h = base.I64_div_u_s(f, g)
		*(*int64)(unsafe.Add(a, uint32(b))) = h
		o = f - h*g
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(o)
	}
	m.G0 = c + 16
	p = *(*int64)(unsafe.Add(a, _consts[100]))
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, _consts[101]))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 16
	return base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(q-p), float64(1e+09)), base.F64_convert_i32_s(l)), base.F64_convert_i32_s(n)))
}
func Fn12235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, j, f, L, N, O, P, Q, R, n, S, T, o, U, V, p int32
	var W, X, Y, Z, q, r, s, t, aa, ab, u, ac, ad, ae, b, af int32
	var v, ag, aH, aI, aJ, aK, aL, aM, ah, w, x, ai, aN, c, aO, aj int32
	var k, g, ak, al, am, an, ao, ap, y, aq, ar, z, as, at, A, au int32
	var av, aw, ax, B, C, D, E, ay, az, F, aA, aB, aC, d, aD, G int32
	var aE, aP, aQ, aR, aS, aT, aU, aF, H, I, aG, aV, e, h, aW, aX int32
	var aY, aZ, a0, a1, i, l, J int32
	if l0 == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if K == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if j == 0 {
		goto j
	}
	f = 0
	if j == f {
		c = f
		goto a
	}
	if l1 == 0 {
		c = f
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if L == 0 {
		c = f
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+16))
	O = base.I32_rotl(N, int32(15))
	P = N ^ 15104
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Q != 0 {
		goto n
	}
	p = P
	W = O
o:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = p * 81
	Z = 7
	q = 5
	r = base.I32_rotl(Y+base.I32_rotl(W+p*9, Z)*q, Z) * q
	s = r ^ Y + base.I32_rotl(r, int32(14))
	t = s ^ r + base.I32_rotl(s, int32(26))
	aa = t ^ s + base.I32_rotl(t, q)
	ab = aa ^ t + base.I32_rotl(aa, int32(24))
	u = L - 1
	ac = ab & u
	ad = X + ac*20
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 0 {
		c = f
		goto a
	}
	b = ad
	af = ae
	v = 0
p:
	if af != ab|-2147483648 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aH == 0 {
		goto g
	}
	if l1 != ag {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aI != 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aJ == 0 {
		goto k
	}
g:
	aK = Fn28015(m, ag, l1)
	a = m.M
	if aK != 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aM == 0 {
		goto k
	}
f:
	ah = v + (ac + 1)
	if ah&u != 0 {
		goto q
	}
	w = X
r:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		c = f
		goto a
	}
	ai = v + 1
	if uint32(ai) <= uint32((ah-x)&u) {
		b = w
		af = x
		v = ai
		goto p
	}
	c = f
a:
	if c != 0 {
		J = c
		goto l
	}
j:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aO == 1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aj == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	if k == 0 {
		goto d
	}
	g = 0
	if k == g {
		e = g
		goto b
	}
	if l1 == 0 {
		e = g
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ak == 0 {
		e = g
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	am = base.I32_rotl(al, int32(15))
	an = al ^ 15104
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ao != 0 {
		goto s
	}
	A = an
	au = am
t:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = A * 81
	ax = 7
	B = 5
	C = base.I32_rotl(aw+base.I32_rotl(au+A*9, ax)*B, ax) * B
	D = C ^ aw + base.I32_rotl(C, int32(14))
	E = D ^ C + base.I32_rotl(D, int32(26))
	ay = E ^ D + base.I32_rotl(E, B)
	az = ay ^ E + base.I32_rotl(ay, int32(24))
	F = ak - 1
	aA = az & F
	aB = av + aA*20
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		e = g
		goto b
	}
	d = aB
	aD = aC
	G = 0
u:
	if aD != az|-2147483648 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aP == 0 {
		goto i
	}
	if l1 != aE {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aQ != 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aR == 0 {
		goto m
	}
i:
	aS = Fn28015(m, aE, l1)
	a = m.M
	if aS != 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT != 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aU == 0 {
		goto m
	}
h:
	aF = G + (aA + 1)
	if aF&F != 0 {
		goto v
	}
	H = av
w:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		e = g
		goto b
	}
	aG = G + 1
	if uint32(aG) <= uint32((aF-I)&F) {
		d = H
		aD = I
		G = aG
		goto u
	}
	e = g
b:
	if e != 0 {
		J = e
		goto l
	}
d:
	h = 0
	if l1 == h {
		i = h
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch aW - 97 {
	case 0:
		goto x
	default:
		i = h
	case 6:
		goto y
	case 11:
		goto z
	case 16:
		goto A
	}
c:
	l = i
e:
	J = l
l:
	return J
n:
	R = Q
	n = l1 + 1
	S = P
	T = O
B:
	o = (S + R&255) * 9
	U = base.I32_rotl(o+T, int32(7)) * 5
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if V != 0 {
		R = V
		n = n + 1
		S = o
		T = U
		goto B
	}
	p = o
	W = U
	goto o
C:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = aN
	goto a
k:
	goto C
q:
	w = b + 20
	goto r
s:
	ap = ao
	y = l1 + 1
	aq = an
	ar = am
D:
	z = (aq + ap&255) * 9
	as = base.I32_rotl(z+ar, int32(7)) * 5
	at = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if at != 0 {
		ap = at
		y = y + 1
		aq = z
		ar = as
		goto D
	}
	A = z
	au = as
	goto t
E:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = aV
	goto b
m:
	goto E
v:
	H = d + 20
	goto w
A:
	a1 = Fn12692(m, l1, 8454078)
	a = m.M
	if a1 == 0 {
		i = h
		goto c
	}
	i = 25498320
	goto c
x:
	aZ = Fn12692(m, l1, 8628297)
	a = m.M
	if aZ != 0 {
		goto F
	}
	a0 = Fn12692(m, l1, 8523330)
	a = m.M
	if a0 == 0 {
		i = h
		goto c
	}
	l = 25498240
	goto e
y:
	aY = Fn12692(m, l1, 8479061)
	a = m.M
	if aY == 0 {
		i = h
		goto c
	}
	l = 25498080
	goto e
z:
	aX = Fn12692(m, l1, 8473308)
	a = m.M
	if aX == 0 {
		i = h
		goto c
	}
	l = 25498000
	goto e
F:
	l = 25498160
	goto e
}
func Fn12313(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, g, j, h, i, k, d int32
	b = 0
	if l0 == b {
		d = b
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		if c <= 0 {
			d = b
		} else {
			e = 1
			f = c - e
			*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
			g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			if c != e {
				j = *(*int32)(unsafe.Add(a, uint32(g+c<<2-8)))
				h = j
			} else {
				h = b
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
			i = g + f<<2
			k = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = 0
			d = k
		}
	}
	return d
}
func Fn12315(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, g, f int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if b <= 0 {
		} else {
			c = 1
			d = b - c
			*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
			e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
			if b != c {
				g = *(*int32)(unsafe.Add(a, uint32(e+b<<2-8)))
				f = g
			} else {
				f = 0
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
			*(*int32)(unsafe.Add(a, uint32(e+d<<2))) = 0
		}
	}
	return
}
func Fn12440(m *base.Module, l0 int32, l1 int32) int32 {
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
	aM = Fn28015(m, ag, l1)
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
	aT = Fn28015(m, aG, l1)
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
func Fn12577(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[102]))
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
func Fn12587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, e, b, g, h, i, j, k, l, n, o, p, q, r, d int32
	c = 0
	if l0 == c {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = f
d:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == g {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, h, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		e = b
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == l {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r
a:
	return d
c:
	return 0
b:
	return 0
}
func Fn12604(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, b, i, j, c, k, l, d, n, o, p int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	Fn12516(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn12602(m, f, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d != 0 {
		goto i
	}
b:
	o = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[o].(func(*base.Module, int32))(m, l0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto d
	}
a:
	return
e:
	i = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[i].(func(*base.Module, int32))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto f
g:
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto h
i:
	Fn12868(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12626(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, c, h, i, d, j, k, l, n, o int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = g
e:
	if b != 0 {
		goto f
	}
g:
	o = m.G0
	m.G0 = o + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = 0
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto j
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto g
h:
	h = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto i
	}
b:
	return
j:
	j = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[j].(func(*base.Module, int32))(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var g, l, d, e, a, b, n, h, o, i, j, k, f int32
	g = 0
	if l2 <= g {
		goto b
	}
	l = *(*int32)(unsafe.Add(c, uint32(l0)))
	d = l1
	e = l2
	a = g
c:
	b = Fn12026(m, l, d, e)
	c = m.M
	if b < 0 {
		goto d
	}
	if b == 0 {
		f = a
		goto a
	}
	j = b + a
	k = e - b
	if 0 < k {
		d = b + d
		e = k
		a = j
		goto c
	}
	f = j
a:
	return f
b:
	return 0
d:
	if 0 < a {
		f = a
		goto a
	}
	n = *(*int32)(unsafe.Add(c, _consts[66]))
	h = n - 2
	if uint32(h) <= 73 {
		goto e
	}
	i = 1500
f:
	return 0 - i
e:
	o = int32(*(*uint16)(unsafe.Add(c, uint32(h<<1)+uint32(_consts[104]))))
	i = o
	goto f
}
func Fn12688(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, e, f, g, b, h, i, c, j int32
	a = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < a {
		goto b
	}
	if l0 == 0 {
		c = a
		goto a
	}
	if l1 < 0 {
		c = a
		goto a
	}
	g = *(*int32)(unsafe.Add(d, _consts[105]))
	b = m.T0[g].(func(*base.Module, int32) int32)(m, l1+1)
	d = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if b == 0 {
		c = a
		goto a
	}
	if l1 != 0 {
		goto d
	}
e:
	i = 0
	*(*uint8)(unsafe.Add(d, uint32(l1+b))) = uint8(i)
	c = b
a:
	j = m.G0
	m.G0 = j + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
d:
	base.MemoryCopy(m, b, l0, l1)
	goto e
}
func Fn12694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	f = Fn12272(m, a, a, a, l0, l1, 21, l2, 2, a, a, l3, a, a, a, a, l4, l5)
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
	Fn12269(m, c, c, c, 21, c)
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
func Fn12754(m *base.Module, l0 int32, l1 int32) {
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
		*(*int32)(unsafe.Add(a, uint32(e)+72)) = 8834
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
func Fn12824(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, c, d, g, h, i, j, f, k, l, n, a int32
	e = -1
	if l0 == 0 {
		a = e
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
		if c == 0 {
			a = e
		} else {
			d = 0
			g = *(*int32)(unsafe.Add(b, uint32(c)+4))
			if g != 1 {
				a = d
			} else {
				h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
				if h != 0 {
					a = d
				} else {
					i = *(*int32)(unsafe.Add(b, uint32(c)+12))
					if i != 0 {
						a = d
					} else {
						j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
						if j == 2 {
							a = d
						} else {
							f = 1
							k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
							if k != 0 {
								a = f
							} else {
								l = *(*int32)(unsafe.Add(b, uint32(l0)+164))
								if 0 < l {
									a = f
								} else {
									n = int32(*(*uint16)(unsafe.Add(b, uint32(c)+58)))
									a = n & 1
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
func Fn12863(m *base.Module) int32 {
	b := m.M
	var f, a, g, c, h, i, d, e int32
	f = *(*int32)(unsafe.Add(b, _consts[105]))
	a = m.T0[f].(func(*base.Module, int32) int32)(m, 88)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	e = 0
c:
	return e
a:
	return 0
b:
	base.MemoryFill(m, a, int32(0), int32(88))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = -1
	c = Fn12849(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	if c != 0 {
		d = 0
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
		*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
		*(*int32)(unsafe.Add(b, uint32(c))) = 1
		*(*int32)(unsafe.Add(b, uint32(a)+80)) = d
		e = a
		goto c
	}
	Fn12853(m, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
}
func Fn12894(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[103]))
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
	Fn12894(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto e
	}
a:
	return
f:
	Fn12894(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto g
h:
	Fn12287(m, d, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto i
j:
	Fn12287(m, e, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13001(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn13164(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
	return g
a:
	return b
c:
	i = Fn13163(m, l1)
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
func Fn13031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, d, i, j, k, l, n, o, p, q int32
	c = Fn12523(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	b = c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = Fn12225(m, h, b, -1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[j].(func(*base.Module, int32))(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
b:
	return d
a:
	return 0
c:
	f = Fn12689(m, 9357320)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = f
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, n, o, p, 16, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, c, d, g, h, b, i, j int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto d
	}
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[d].(func(*base.Module, int32, int32, int32, int32))(m, g, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if b == 0 {
		goto a
	}
	Fn13066(m, b, l1, b, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = m.G0
	m.G0 = j + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn13121(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, b, h, i, j, k, l, d, e, f, n int32
	c = 0
	g = *(*int32)(unsafe.Add(a, _consts[105]))
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	return b
a:
	return 0
b:
	if l0 != 0 {
		goto c
	}
	d = c
	e = c
	f = c
d:
	Fn12269(m, e, d, f, 16, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = l
	e = k
	f = j
	goto d
}
func Fn13187(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, c, h, i, d, j, k, l, n, o int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = g
e:
	if b != 0 {
		goto f
	}
g:
	o = m.G0
	m.G0 = o + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = 0
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto j
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto g
h:
	h = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[h].(func(*base.Module, int32))(m, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto i
	}
b:
	return
j:
	j = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[j].(func(*base.Module, int32))(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn13233(m *base.Module, l0 int32) int32 {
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
func Fn13269(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13439(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, g, h, d, i, e, j, k, l, c int32
	f = m.G0
	a = f + -64
	m.G0 = a
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = g | h<<8 | 50331648
	d = Fn13601(m, a, 25498704, 9)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d != 0 {
		c = d
		goto b
	}
	e = Fn13601(m, a, 25499280, 167)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	k = Fn13601(m, a, 25509968, 2)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	m.G0 = a - -64
	return c
a:
	return 0
}
func Fn13529(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, c, h, i, d, j, k, l, n int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
b:
	Fn15026(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn15027(m, 8988676, 686, 8425383)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 20, 195, b, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return 0
	}
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8988676, 690, 8425383)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 20, 228, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
}
func Fn13604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b, i, j int32
	c = l0 + 260
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if d != 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if e != 1 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2424))
	if f == 1 {
		goto b
	}
	g = Fn28015(m, l1, 9029329)
	a = m.M
	if g == 0 {
		goto b
	}
	h = Fn28015(m, l1, 9029307)
	a = m.M
	if h != 0 {
		b = c
		goto a
	}
b:
	b = l0 + 2540
a:
	i = Fn13603(m, l1, l0, b, 32, l2, l3)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return i
	}
	return 0
}
func Fn13608(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn15653(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn13489(m, l0, 262151, f, 0, l1)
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
	Fn15665(m, o)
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
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8988676, 7788, 8406021)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 20, 394, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn13756(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, i, j, e, k, f, g, h, l, n, o, c, p int32
	d = 0
	if l0 == d {
		goto c
	}
	b = Fn15661(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l0 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = base.B2i32(3 < j)
e:
	if e == 0 {
		goto f
	}
	g = 28
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = h + 1
	if base.B2i32(0 < h) == 0 {
		c = d
		goto b
	}
	l = Fn15670(m, b, g, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = 1
		goto b
	}
	Fn15243(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
b:
	if c != 0 {
		goto h
	}
	Fn15665(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
c:
	return 0
a:
	return 0
d:
	e = 0
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		goto i
	}
	f = 28
j:
	g = f
	goto g
i:
	f = 920
	goto j
h:
	return b
}
func Fn13775(m *base.Module, l0 int32) int32 {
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
func Fn13832(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var e, d, a, b int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)+2440))
	switch e - 240 {
	case 0:
		a = 8617332
		b = 9092692
	case 1:
		a = 8411895
		b = 9131085
	default:
		d = 8641315
		a = d
		b = d
	}
	if l1 != 0 {
		*(*int32)(unsafe.Add(c, uint32(l1))) = b
	} else {
	}
	if l2 != 0 {
		*(*int32)(unsafe.Add(c, uint32(l2))) = a
	} else {
	}
	return
}
func Fn13865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, h, c, e, i, j, f, k, l, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if d|l2 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	h = *(*int32)(unsafe.Add(a, uint32(g)+760))
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2236)) = 0
b:
	c = 1
	if d == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+116))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	if j&8 != 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f < 772 {
		b = c
		goto a
	}
	if f == 65536 {
		b = c
		goto a
	}
	k = Fn14093(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	b = k
a:
	return b
c:
	return 0
}
func Fn13875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, g, h, f, i, j, k, d, l, b int32
	c = 1
	if l2 != 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+116))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if h&8 != 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f < 772 {
		b = c
		goto a
	}
	if f == 65536 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if i != 0 {
		b = c
		goto a
	}
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	Fn15027(m, 8978550, 1611, 8536936)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = 0
	Fn13998(m, l0, 109, 112, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn13971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	g = Fn15949(m, l1, 35, 2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
b:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8979220, 1748, 8484936)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 80, 786691, b, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = b
g:
	return c
c:
	e = Fn13717(m, l0)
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
	i = Fn15949(m, l1, 0, 2)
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
func Fn13983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, b, o int32
	var p int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if c == 0 {
		goto c
	}
	d = Fn15949(m, l1, 41, 2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn15938(m, l1, 2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	p = int64(*(*int32)(unsafe.Add(a, uint32(l0)+2256)))
	h = Fn15949(m, l1, p, 2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	j = Fn15939(m, l1)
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
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2282, 8720453)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 80, 786691, b, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
}
func Fn13997(m *base.Module, l0 int32, l1 int32) {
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
	Fn13457(m, l0, 2, l1)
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
func Fn14031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, j, k, l, c, n, d int32
	var o int64
	e = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f != 256 {
		d = e
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+266)))
	h = g + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+266)) = uint16(h)
	o = int64(*(*uint16)(unsafe.Add(a, uint32(b)+264)))
	i = Fn15949(m, l1, o, 2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != 0 {
		d = e
		goto b
	}
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8978793, 1015, 8971939)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn13998(m, l0, 80, 786691, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = c
b:
	return d
a:
	return 0
}
func Fn14036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, j, k, b, f, g, l, n, e, h, d int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l2 == 257 {
		goto b
	}
	j = Fn15939(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if j != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = c + 16
	return d
b:
	b = 0
	f = c + 12
	if f == b {
		e = b
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g == 0 {
		e = b
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = l - n
	e = 1
c:
	if e == 0 {
		d = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h < 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = h
	d = 1
	goto a
d:
	return 0
}
func Fn14089(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	switch c - 22 {
	case 0:
		goto a
	default:
		a = 0
	case 8, 9:
		goto b
	case 10:
		goto c
	case 11:
		goto d
	case 12:
		goto e
	case 13, 26:
		goto f
	case 14:
		goto g
	}
h:
	return a
g:
	a = 64
	goto h
f:
	return 1
e:
	return 514
d:
	return 65539
c:
	return 2048
b:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+2028))
	return d
a:
	return 131396
}
func Fn14135(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn14196(m, b+12, d, d)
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
func Fn14154(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, i int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto c
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if d&16 != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15911(m, b, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c&16 == 0 {
		goto e
	}
d:
	if c&128 != 0 {
		goto b
	}
	Fn15908(m, l0, 8989020, 369)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	return
a:
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15908(m, g, 8989020, 367)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn14306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, c, j, d, k, l, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l2 < 0 {
		goto b
	}
	d = Fn14307(m, l0, l1, l2, b+12)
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
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8988591, 323, 8949221)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 32, 524550, c, c)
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
func Fn14364(m *base.Module, l0 int32) int32 {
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
	Fn14500(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, h, 8981483, 153)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	Fn15908(m, b, 8981483, 154)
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
func Fn14406(m *base.Module, l0 int32) {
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
	Fn15908(m, c, 8988612, 209)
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
	Fn15908(m, l0, 8988612, 231)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15915(m, c, d<<2, 8988612, 205)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto b
	}
c:
	return
}
func Fn14427(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, i, f, e, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < b {
		goto a
	}
	g = b
b:
	if g == 0 {
		goto c
	}
d:
	return
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = b
	d = h + b<<2 - 4
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 0 {
		e = c
		goto f
	}
	f = 1
	if f < c {
		c = c - f
		d = d - 4
		goto e
	}
	e = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	g = e
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto d
}
func Fn14466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn14384(m, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = Fn14386(m, l4)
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
	E = Fn14481(m, c, l1, l2, l4)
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
	G = Fn14467(m, l0, c, l3)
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
	C = Fn14491(m, c, l1, l4)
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
func Fn14546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, h, a, d, i, e, j, k, l, f, n, g int32
	c = 0
	h = m.G0
	a = h - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	if l1 != 0 {
		goto b
	}
	g = c
c:
	m.G0 = a + 16
	return g
b:
	d = Fn14545(m, l1, a+12)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if 0 <= d {
		goto d
	}
	f = c
e:
	Fn14500(m, e)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		g = f
		goto c
	}
a:
	return 0
d:
	j = *(*int32)(unsafe.Add(b, uint32(e)+4))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = j
	k = Fn14178(m, l2, a+8, d, l0, l3, l4)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = k
	goto e
}
func Fn14547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, i, a, d, j, e, k, f, l, n, g, o, h int32
	c = 0
	i = m.G0
	a = i - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	if l1 != 0 {
		goto b
	}
	h = c
c:
	m.G0 = a + 16
	return h
b:
	d = Fn14545(m, l1, a+12)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if 0 <= d {
		goto d
	}
	g = c
e:
	Fn14500(m, e)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		h = g
		goto c
	}
a:
	return 0
d:
	k = *(*int32)(unsafe.Add(b, uint32(e)+4))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = k
	f = 0
	l = Fn14178(m, l2, a+8, d, l0, f, f)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = l
	goto e
}
func Fn14578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, i, j, k, c int32
	d = 0
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 9044332
	f = Fn14335(m, l0, 9344686, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 0 {
		c = d
		goto b
	}
	h = Fn14564(m, l0, l1, l2, l3, 23349020)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 9044332
	j = Fn14335(m, l0, 9344706, a)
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
func Fn14579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, g, h, i, j, k, b, l, n, d, o, e, p, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn16144(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn14628(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn16144(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	b = 0
c:
	if c == 22 {
		goto d
	}
	d = 0
e:
	if b == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	e = o
g:
	if b != 0 {
	}
h:
	p = Fn14565(m, l0, l1, l2, l3, c, j, d, 23349020, e)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return p
	}
a:
	return 0
b:
	b = l1 + 8
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = n
	goto e
f:
	e = 0
	goto g
	goto h
}
func Fn14591(m *base.Module, l0 int32, l1 int32) int32 {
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
		l = Fn27780(m, 0, i, c+e)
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
		n = Fn14581(m, r, l1)
		a = m.M
		if n != 0 {
			g = l1
		} else {
			g = 0
		}
		h = base.B2i32(g != 0)
	} else {
		o = Fn14589(m, l1, l0)
		a = m.M
		h = o
	}
	m.G0 = d + 16
	return h
}
func Fn14648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b, f, g, h, c, i, d, j, k, l, n, e, o, p, q int32
	b = Fn15081(m, l5, 0, l7, l8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = 0
	j = Fn15544(m, b, d, l6, l5)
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
	Fn15712(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15083(m, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return e
	}
a:
	return 0
b:
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8981171, 131, 8419822)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 13, 524294, c, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
c:
	l = Fn14649(m, l0, l1, l2, l3, l4, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = l
	goto d
}
func Fn14686(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn14335(m, l1, 9328115, b)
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
	g = Fn14335(m, l1, 9309911, b+16)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
b:
	return
}
func Fn14706(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h int32
	Fn14711(m, 8654021, 9602, 9603)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn14711(m, 8653981, 9608, 9609)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn14711(m, 8653994, 9814, 0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn14711(m, 8769937, 9616, 9617)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn14711(m, 8520720, 10142, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14711(m, 8695354, 10346, 10347)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = 1
		*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(h)
		return
	}
a:
	return
}
func Fn14846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, i, j, b, f, k, g, l, n, d, o, c int32
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn14861(m, h)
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
	k = Fn14419(m, f, l1, b, 0, 1)
	a = m.M
	g = k
e:
	if g != -1 {
		c = b
		goto b
	}
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8974425, 945, 8488139)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 16, 100, d, d)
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
func Fn14865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, d, b, g, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15908(m, e, 8988868, 560)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = 1
	if l1 == 0 {
		c = d
		goto b
	}
	if l2 == 0 {
		c = d
		goto b
	}
	b = Fn15905(m, l2, 8988868, 567)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	if b == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l2
	c = l2
b:
	return c
a:
	return 0
c:
	return 0
d:
	base.MemoryCopy(m, b, l1, l2)
	goto e
}
func Fn14893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, d, g, c, h, f, i, j, e int32
	a = 0
	d = Fn14891(m, l0, l1, l2, a, a, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if d == 0 {
		e = a
		goto b
	}
	c = Fn15905(m, d, 8978072, 147)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		e = a
		goto b
	}
	f = Fn14891(m, l0, l1, l2, c, d, l4)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	e = f
b:
	return e
a:
	return 0
c:
	Fn15908(m, c, 8978072, 151)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
}
func Fn14897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, b, i, j, c, k, l, n, d, o int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	b = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if b == 0 {
		goto c
	}
	l = m.T0[b].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
d:
	o = m.G0
	m.G0 = o + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8982367, 55, 8766212)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 16, 170, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = 0
		goto d
	}
a:
	return 0
}
func Fn14948(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, c, d, h, i, e, f int32
	b = Fn15906(m, 32, 8985400, 55)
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
	c = 4096
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	d = Fn15906(m, c, 8985400, 60)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = e
		goto c
	}
	Fn15908(m, b, 8985400, 62)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
}
func Fn14968(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, i, j, d, k, l, n int32
	b = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < b {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	n = m.G0
	m.G0 = n + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto e
	}
	d = b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	Fn14980(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Fn15908(m, l0, 8988405, 324)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.T0[h].(func(*base.Module, int32))(m, g)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = j
		goto f
	}
a:
	return
}
func Fn14985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8983969, 494, 8617730)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 60, 786690, g, g)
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
	j = Fn15854(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn15853(m, j, l1)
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
func Fn14989(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, g, b, h, i, j, k int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	k = m.G0
	m.G0 = k + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto e
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto g
	}
h:
	Fn16527(m, b, 9747)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn16016(m, l0+28)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15908(m, l0, 8983969, 673)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.T0[c].(func(*base.Module, int32))(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto f
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9746
	goto h
}
func Fn15025(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, i, j, d, e, f, g, k int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = Fn15014(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(c)+576))
		if l0 != 0 {
			d = 0
		} else {
			d = -1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		e = d ^ -1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
		f = 2
		g = c + j<<(uint(f)%32)
		k = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = k | e&f
	} else {
	}
	m.G0 = b + 16
	return
}
func Fn15068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, h, d, e, i, j, k, l, n, g, o, p, q, c int32
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = h
e:
	if f == 0 {
		c = b
		goto a
	}
	if d == 0 {
		c = b
		goto a
	}
	e = Fn14306(m, d, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto b
	}
	if e <= 0 {
		goto b
	}
	k = Fn15090(m, f, l1, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if 0 < k {
		goto b
	}
	return -1
a:
	return c
d:
	d = 0
	goto e
c:
	return 0
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n & -16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = p | q&15
	c = e
	goto a
}
func Fn15173(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, a, f, g, h, i, j, c int32
	var d int64
	e = m.G0
	a = e - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+12)) = -4294967292
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 2
	*(*int32)(unsafe.Add(b, uint32(a))) = 8686689
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 0
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	h = Fn15489(m, f, g, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+44))
	m.G0 = a + 48
	if h == 1 {
		c = j
	} else {
		c = 0
	}
	return c
}
func Fn15184(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(b, uint32(a))) = 8507867
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 0
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = e
	g = Fn15130(m, l0, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		goto b
	}
	return
}
func Fn15197(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, i, j, d, k, l, n int32
	b = 0
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < b {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	n = m.G0
	m.G0 = n + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto e
	}
	d = b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	Fn15202(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Fn15908(m, l0, 8988370, 292)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.T0[h].(func(*base.Module, int32))(m, g)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = j
		goto f
	}
a:
	return
}
func Fn15218(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, b, h, c, i, j, k, l int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if f == g {
		goto d
	}
e:
	l = m.G0
	m.G0 = l + 32
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if b == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	c = h
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.T0[j].(func(*base.Module, int32))(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	goto c
f:
	c = 0
	goto g
h:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto e
}
func Fn15274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, o, h, p, q, b, r, s, e, i, j, k, l, c, f, t int32
	var u, v, w, x, y, n, d, z, A, B, C, D, E int32
	switch l0 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	case 5:
		goto g
	}
h:
	return 1
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r & -61441
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s | 0
	e = 0
	if b == e {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == i {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = e
	f = e
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	u = Fn14425(m, j, t)
	a = m.M
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	w = Fn14425(m, k, v)
	a = m.M
	if w != 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	y = Fn14425(m, l, x)
	a = m.M
	if y != 0 {
		goto b
	}
	d = f*28 + 23447360
c:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		goto k
	}
l:
	B = Fn2078(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	C = Fn15172(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D + 1
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
	goto h
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn15243(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return 2
e:
	g = Fn15242(m, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if g != 0 {
		goto m
	}
	h = 0
n:
	return h
d:
	return 0
m:
	h = 2
	goto n
j:
	d = c + 23447360
	goto c
o:
	d = 0
	goto c
b:
	n = c + 28
	if n != 392 {
		c = n
		f = f + 1
		goto i
	}
	goto o
k:
	A = Fn12870(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	goto l
}
func Fn15296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, h, b, i, e, f, j, k, l, n, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		b = d
		goto a
	}
	c = Fn15242(m, 0)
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
	j = Fn15766(m, b+e, f+e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		goto c
	}
	if i != 23383644 {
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
func Fn15435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, f, c, g, d, h, i, j, k, l, n, e, b, o, p int32
	a = Fn15082(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	c = Fn15101(m, l0, 9169352, l4)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	d = 0
	h = Fn15089(m, a, c)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		b = d
		goto b
	}
	j = Fn15090(m, a, l3, 57)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		b = d
		goto b
	}
	l = Fn15093(m, a, l1, l2)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	e = 0
f:
	b = e
b:
	Fn15083(m, a)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15079(m, c)
	p = m.ExcPending
	if p == 0 {
		return b
	}
a:
	return 0
c:
	return 0
d:
	b = 0
	goto b
e:
	e = -1
	goto f
}
func Fn15480(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if r&1 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = Fn28022(m, h)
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
	u = Fn15868(m, t)
	a = m.M
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0+c))))
	w = Fn15868(m, v)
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
	q = Fn28022(m, l0)
	a = m.M
	b = q
	goto d
f:
	n = 0
	goto h
}
func Fn15515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, g, h, i, j, e, k, d, l, n int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	if l1 == 0 {
		d = c
		goto b
	}
	b = Fn15661(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		d = c
		goto b
	}
	g = Fn15657(m, b, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8988284, 65, 8405967)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 6, 786691, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = b
b:
	Fn15665(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	Fn15514(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return b
	}
a:
	return 0
}
func Fn15557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, b, h, i, c, j, k, l, n, d, o int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if b == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
d:
	o = m.G0
	m.G0 = o + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8988887, 119, 8474976)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 524294, 524556, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		d = 0
		goto d
	}
a:
	return 0
}
func Fn15568(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, c, n, o, p, q, r int32
	var s, t, u, v, w int32
	_ = v
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn16136(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn16123(m, b, 1, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn16137(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn16123(m, i, 1, l0)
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
	o = Fn16136(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn16123(m, o, 32769, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = Fn16137(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn16123(m, t, 32769, b)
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
func Fn15616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, e, g, h, i, j, k, l, n, o, p, d, q, r, s int32
	var t, b int32
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	e = Fn15676(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != 116 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	n = Fn15672(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = p
d:
	if d == 0 {
		b = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r != 2 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = d
	s = Fn15590(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = s
b:
	return b
a:
	return 0
c:
	if e != 28 {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	i = Fn15674(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d = k
	goto d
}
func Fn15617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, e, g, h, i, j, k, l, n, o, p, d, q, r, s int32
	var t, b int32
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	e = Fn15676(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e != 116 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	n = Fn15672(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d = p
d:
	if d == 0 {
		b = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r != 2 {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = d
	s = Fn15590(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = s
b:
	return b
a:
	return 0
c:
	if e != 28 {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	i = Fn15674(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = k
	goto d
}
func Fn15652(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, h, i, b, j, k, c, l, g int32
	if l0 != 0 {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8988551, 70, 8507752)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 6, 166, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = c
e:
	return g
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		b = d
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if f == 0 {
		b = d
		goto b
	}
	h = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = h
b:
	if 0 < b {
		g = b
		goto e
	}
	goto d
a:
	return 0
}
func Fn15663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, e, l, b, c, d, n, f, o, p, g, h, q, r, i int32
	var s, t, u, v, w, x, y, z, A int32
	_, _, _, _ = j, t, w, z
	j = Fn15030(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = Fn28022(m, l0)
	a = m.M
	if e == -1 {
		goto c
	}
	b = e
d:
	c = 56
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n&1 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = Fn28022(m, f)
	a = m.M
	if o != b {
		goto b
	}
	p = Fn15932(m, f, l0, b)
	a = m.M
	if p == 0 {
		h = d
		goto f
	}
b:
	g = c - 4
	if g != -4 {
		c = g
		goto e
	}
	h = 0
f:
	if h == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == 0 {
		goto i
	}
j:
	z = Fn15031(m)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
c:
	l = Fn28022(m, l0)
	a = m.M
	b = l
	goto d
g:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8988551, 1534, 8808957)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 156, i, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn15031(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	w = Fn15031(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l0
	goto j
}
func Fn15690(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, h, i, b, j, k, c, l, g int32
	if l0 != 0 {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8988551, 1784, 8773336)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 6, 167, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = c
e:
	return g
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		b = d
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if f == 0 {
		b = d
		goto b
	}
	h = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = h
b:
	if 0 < b {
		g = b
		goto e
	}
	goto d
a:
	return 0
}
func Fn15758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, e, c, f, d, g int32
	if l1 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == b {
		goto b
	}
	Fn14406(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
b:
	if l2 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 == c {
		goto c
	}
	Fn14406(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
c:
	if l3 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l3 == d {
		goto d
	}
	Fn14406(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
d:
	return
a:
	return
}
func Fn15761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn15922(m, l1, l2, 8978697, 92)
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
	return 1
d:
	if l1 == b {
		goto c
	}
	Fn15908(m, b, 8978697, 88)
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
func Fn15807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, d, b, h, e, c, f, i, j int32
	if l0 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = g - 1
	if d < 0 {
		goto a
	}
	b = d
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(h+b<<2)))
	if e != 0 {
		goto c
	}
d:
	if 0 < b {
		b = b - 1
		goto b
	}
a:
	return
c:
	c = e
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, i, l3, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto f
	}
	if f != 0 {
		c = f
		goto e
	}
	goto d
f:
	return
}
func Fn15822(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, i, j, k, l, n, o, d, p, e, a, q, f, g, h int32
	if l0 != 0 {
		goto c
	}
	c = 0
	i = Fn16111(m, 25698644, 10089)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == 0 {
		a = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[112]))
	if k == 0 {
		a = c
		goto a
	}
	l = Fn16111(m, 25698652, 10090)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		a = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[113]))
	if o == 0 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[114]))
	if uint32(d) <= 255 {
		goto d
	}
	e = 0
e:
	a = e
a:
	q = int32(*(*uint8)(unsafe.Add(b, _consts[111])))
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
	p = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[115])))
	e = p
	goto e
f:
	f = 25698476
	goto g
h:
	g = a
	goto i
}
func Fn15828(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, h, i, j, k, l, n, d, o, e, a, p, f, g int32
	c = 0
	if l0 == c {
		goto c
	}
	h = Fn16111(m, 25698644, 10089)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	if h == 0 {
		a = c
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[112]))
	if j == 0 {
		a = c
		goto a
	}
	k = Fn16111(m, 25698652, 10090)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		a = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[113]))
	if n == 0 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[114]))
	if uint32(d) <= 255 {
		goto d
	}
	e = 0
e:
	a = e
a:
	p = int32(*(*uint8)(unsafe.Add(b, _consts[111])))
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
	o = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[115])))
	e = o
	goto e
f:
	f = 25698476
	goto g
h:
	g = a
	goto i
}
func Fn15837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, b, k, l, n, o, p, q, r, c int32
	var s int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	b = m.T0[j].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b
	if b != 0 {
		goto a
	}
	c = 0
d:
	s = m.G0
	m.G0 = s + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l, n)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto d
	}
c:
	return 0
}
func Fn15958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, d, g, h, c, i, j, k, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	if l1 != 0 {
		goto b
	}
	d = 0
c:
	if d == 0 {
		goto d
	}
	j = Fn15959(m, l0, l1, b+12, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j
e:
	m.G0 = b + 16
	return e
b:
	d = l0
	goto c
d:
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8987332, 125, 8459158)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 15, 786690, c, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		e = c
		goto e
	}
a:
	return 0
}
func Fn15963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, ab, z, ac, ad, c, d, e, ae, A, af, f, b, B, C, D int32
	var g, E, F, h, i, G, H, j, k, I, l, n, J, o, p, K int32
	var L, N, O, P, Q, R, S, ag, q, T, U, r, V, s, t, W int32
	var u, v, X, w, x, Y, Z, y, ah, ai, aj, ak, al int32
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(ad != 0) == 0 {
		goto b
	}
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = d - 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ae&4 != 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(ag+e<<2)))
	T = 0
	U = 16
	r = int32(uint32(q) >> (uint(U) % 32))
	if r != 0 {
		goto g
	}
	V = T
h:
	if r != 0 {
		goto i
	}
	s = q
j:
	t = int32(uint32(s) >> 8)
	if t != 0 {
		goto k
	}
	W = 0
l:
	if t != 0 {
		goto m
	}
	u = s
n:
	v = int32(uint32(u) >> 4)
	if v != 0 {
		goto o
	}
	X = 0
p:
	if v != 0 {
		goto q
	}
	w = u
r:
	x = int32(uint32(w) >> 2)
	if x != 0 {
		goto s
	}
	Y = 0
t:
	if x != 0 {
		goto u
	}
	Z = w
v:
	y = e<<5 | base.B2i32(q != T) | V | W | X | Y + base.B2i32(1 < uint32(Z))
c:
	ah = base.I32_div_s(y+7, int32(8))
	ai = Fn15962(m, l0, 8426841, l1, ah, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return ai
d:
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8987332, 312, 8938162)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 15, 786690, z, z)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		return 0
	}
a:
	return 0
b:
	ak = Fn15962(m, l0, 8426841, l1, l2, 2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return ak
e:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < A {
		goto w
	}
	R = c
x:
	if d != 0 {
		goto y
	}
	S = 0
z:
	y = S
	goto c
w:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = af
	b = e
	B = c
	C = A
	D = c
A:
	if b != 0 {
		goto B
	}
	g = -1
C:
	E = 0
	F = 16
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = int32(uint32(h) >> (uint(F) % 32))
	if i != 0 {
		goto D
	}
	G = E
E:
	H = 0
	if i != 0 {
		goto F
	}
	j = h
G:
	k = int32(uint32(j) >> 8)
	if k != 0 {
		goto H
	}
	I = H
I:
	if k != 0 {
		goto J
	}
	l = j
K:
	n = int32(uint32(l) >> 4)
	if n != 0 {
		goto L
	}
	J = 0
M:
	if n != 0 {
		goto N
	}
	o = l
O:
	p = int32(uint32(o) >> 2)
	if p != 0 {
		goto P
	}
	K = 0
Q:
	if p != 0 {
		goto R
	}
	L = o
S:
	if b != 0 {
		goto T
	}
	N = G | base.B2i32(h != H) | I | J | K + base.B2i32(1 < uint32(L))
U:
	O = (g^-1)&32 + B + N
	P = 1
	Q = C - P
	if Q != 0 {
		f = f + 4
		b = b - P
		B = O
		C = Q
		D = g
		goto A
	}
	R = O
	goto x
B:
	g = D
	goto C
D:
	G = F
	goto E
F:
	j = i
	goto G
H:
	I = 8
	goto I
J:
	l = k
	goto K
L:
	J = 4
	goto M
N:
	o = n
	goto O
P:
	K = 2
	goto Q
R:
	L = p
	goto S
T:
	N = E
	goto U
y:
	S = R
	goto z
f:
	y = 0
	goto c
g:
	V = U
	goto h
i:
	s = r
	goto j
k:
	W = 8
	goto l
m:
	u = t
	goto n
o:
	X = 4
	goto p
q:
	w = v
	goto r
s:
	Y = 2
	goto t
u:
	Z = x
	goto v
}
func Fn16028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, e, h, i, j, k, c, l, n, o, p, q, d, r int32
	b = 0
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < b {
		goto d
	}
	e = Fn15829(m, l1, 18)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e == 0 {
		d = b
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+24))
	j = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn16044(m, l1, j, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		d = b
		goto b
	}
	Fn16042(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if o&1 != 0 {
		goto e
	}
c:
	d = 1
b:
	r = m.G0
	m.G0 = r + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	p = Fn16051(m, c, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		d = b
		goto b
	}
	goto c
	goto c
}
func Fn16078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, d, f, g, h, b, i, j, k, l, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = Fn16364(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	b = Fn15905(m, l2, 8987513, 111)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		c = 0
		goto b
	}
	j = Fn16344(m, d, b, l2, 0, l4, l5)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	c = l2
b:
	return c
a:
	return 0
c:
	g = Fn16349(m, l1, l2, l3, l4, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = g
	goto b
d:
	Fn15908(m, b, 8987513, 115)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn16098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, u, v, o, w, k, b, c, x, h, p, q, i, d int32
	var y, e, f int32
	var j, z, r, l, n int64
	if l1 == 1 {
		goto e
	}
	s = Fn15822(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	j = base.I64_extend_i32_u(s)
f:
	g = 0
	u = Fn16111(m, 25699572, 10207)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	if 8 < uint32(l0) {
		f = g
		goto a
	}
	if u == 0 {
		f = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(o) <= 255 {
		goto g
	}
	k = 0
h:
	if k == 0 {
		f = g
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(k+l0<<2)))
	if b == 0 {
		f = g
		goto a
	}
	c = 0
	if b == c {
		e = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x == 0 {
		e = c
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(z) < uint64(j) {
		e = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h == 0 {
		d = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p < 2 {
		d = h
		goto c
	}
	r = base.I64_extend_i32_u(p)
	q = h
	l = r
	n = r<<2 - 4
i:
	i = *(*int32)(unsafe.Add(a, uint32(q+base.I32_wrap_i64(int64(uint64(j)>>(uint(n)%64)))&15<<2)))
	if i == 0 {
		d = i
		goto c
	}
	if 2 < uint64(l) {
		q = i
		l = l - 1
		n = n - 4
		goto i
	}
	d = i
c:
	if d == 0 {
		e = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(j)&15<<2)))
	e = y
b:
	f = e
a:
	return f
e:
	j = 0
	goto f
d:
	return 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(o<<3)+uint32(_consts[115])))
	k = w
	goto h
}
func Fn16135(m *base.Module) {
	a := m.M
	var d, g, e, b, h, i, j, f, c int32
	d = Fn16108(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = d
	e = 0
	if d == e {
		c = e
		goto b
	}
	b = Fn15799(m, 10227, 10228)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[119])) = b
	if b != 0 {
		c = 1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[117]))
	Fn16110(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = f
	c = f
b:
	*(*int32)(unsafe.Add(a, _consts[118])) = c
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10232
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10231
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 10229
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10230
	goto d
}
func Fn16252(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d, f, g, h int32
	a = Fn14200(m, 23543288, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = 0
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	if l1 == c {
		goto c
	}
	d = Fn15919(m, l1, 8990300, 102)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	if d != 0 {
		goto d
	}
	Fn15908(m, 0, 8990300, 115)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn14193(m, a, 23543288)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		return 0
	}
a:
	return 0
b:
	return 0
c:
	return a
d:
	return a
}
func Fn16283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, h, b, d, i, e, j, f, k, l int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = Fn16144(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	b = 0
c:
	if c == 22 {
		goto d
	}
	e = 0
e:
	if b == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	f = j
g:
	if b != 0 {
	}
h:
	k = Fn14565(m, l0, l1, l2, l3^1024, c, 0, e, 23543288, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
b:
	b = l1 + 24
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(d)+4))
		e = i
		goto e
	}
	return 0
f:
	f = 0
	goto g
	goto h
}
func Fn16334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, j, k, l, n, g, o, h, e, f, b, p, q, r, c int32
	d = Fn15829(m, l1, 3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k == 1) == 0 {
		goto d
	}
	if l0 != 0 {
		goto e
	}
	h = 24
f:
	e = *(*int32)(unsafe.Add(a, uint32(d+h)))
	f = l2 - 1
	b = 0
	if e == b {
		c = b
		goto b
	}
	if f < 0 {
		c = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p <= f {
		c = b
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q+f<<2)))
	c = r
b:
	return c
a:
	return 0
c:
	return 0
d:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8984734, 228, 8581346)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 15, 786703, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
e:
	h = 20
	goto f
}
func Fn16396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, b, c, h, i, j, k, l, n, o, p, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn16144(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 912 {
		goto d
	}
	l = Fn14312(m, l0, 9356698)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 < l {
		goto b
	}
	return 0
c:
	return d
b:
	if l2 == 0 {
		goto e
	}
	o = Fn16599(m, l0, l2, l3)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		d = o
		goto c
	}
a:
	return 0
d:
	b = 0
	c = Fn16428(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn16397(m, l0, b, c, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn16413(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if i == 0 {
		d = b
		goto c
	}
	goto b
e:
	return 1
}
func Fn16419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, h, e, i, j, f, k, l, n, g, b int32
	c = 1
	switch l0 {
	case 0:
		goto c
	default:
		b = c
	case 2:
		goto d
	case 5:
		goto e
	}
b:
	return b
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if k != 1 {
		b = c
		goto b
	}
	l = Fn16470(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 1 {
		goto f
	}
	g = 0
g:
	b = g
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn16445(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return 2
c:
	d = Fn16444(m, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if d != 0 {
		goto h
	}
	e = 0
i:
	return e
a:
	return 0
h:
	e = 2
	goto i
f:
	g = 2
	goto g
}
func Fn16449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn14404(m, d)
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
	Fn14404(m, i)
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
func Fn16475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var c, d, a, e, f, g, b, h int32
	if l1 < l3 {
		goto b
	}
	if l3 < l1 {
		goto c
	}
	if l3 != 0 {
		goto d
	}
e:
	return 1
b:
	Fn15026(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8986436, 24, 8817944)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	a = 0
	Fn15028(m, 4, 110, a, a)
	e = m.ExcPending
	if e == 0 {
		return 0
	}
a:
	return 0
c:
	Fn15026(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8986436, 29, 8817944)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 4, 122, b, b)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
d:
	base.MemoryCopy(m, l0, l2, l3)
	goto e
}
func Fn16560(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if b&1 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, c, 8988715, 53)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 3 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15908(m, f, 8988715, 56)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15908(m, h, 8988715, 57)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15908(m, j, 8988715, 58)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	Fn15908(m, l0, 8988715, 68)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn16566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, g, a, h, f, i, j, d int32
	var e int64
	c = 0
	g = m.G0
	a = g - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+36)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+28)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 5
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	f = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if f == c {
		d = c
		goto a
	}
	i = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l2, a+12)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if 0 < i {
		d = c
		goto a
	}
	d = -1
a:
	m.G0 = a + 48
	return d
b:
	return 0
}
func Fn16660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, l, n, h, c, e, o, p, q, f, r, s, i, t int32
	var j, u, v, k, w int32
	g = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn17055(m, l1)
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
	Fn17054(m, d)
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
	u = Fn17053(m, d, 0)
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
	r = Fn17021(m, d, f, base.B2i32(c == 0))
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
func Fn16666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn14109(m, b, 80, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = Fn16853(m, 0, b, b+92)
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
func Fn16858(m *base.Module, l0 int32, l1 int32) int32 {
	var a, g, b, h, c, d, i, j, e, k, f, l int32
	if l1 == 0 {
		goto b
	}
	a = Fn14102(m, l1, 0)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if a == 0 {
		goto c
	}
	b = Fn16857(m, a)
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
	Fn15026(m)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8982278, c, 9061378)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 34, d, e, e)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
d:
	Fn14406(m, a)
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
func Fn16880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, q, g, j, r, h, b, c, s, t, u, d, k, i, v, l int32
	var w, x, y, n, o, p, e int32
	f = Fn16134(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if f == 0 {
		goto d
	}
	g = -1
	if l0 == 0 {
		e = g
		goto a
	}
	j = l2 | l2>>31 + 1
	if l0 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = r
f:
	if h <= j {
		e = g
		goto a
	}
	b = j
g:
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	if b < 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s <= b {
		d = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t+b<<2)))
	d = u
b:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(k)+12))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = i - v
	if l != 0 {
		goto h
	}
	if i == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+16))
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = Fn28009(m, w, x, i)
	a = m.M
	n = y
j:
	o = n
k:
	if o != 0 {
		goto l
	}
	e = b
a:
	return e
c:
	return 0
d:
	return -2
e:
	h = -1
	goto f
h:
	n = l
	goto j
i:
	o = 0
	goto k
l:
	p = b + 1
	if p < h {
		b = p
		goto g
	}
	e = g
	goto a
}
func Fn16881(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8976496, 59, 8581000)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 11, 786690, d, d)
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
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8976496, 63, 8581000)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 11, 524550, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn16930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, i, j, c, k, e int32
	if l1 == 0 {
		goto b
	}
	b = Fn15906(m, 8, 8976329, 637)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = Fn16931(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		e = d
		goto c
	}
b:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8976329, 588, 8449489)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 11, 524299, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = c
c:
	return e
a:
	return 0
}
func Fn16932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, c, j, d int32
	if l1 == 0 {
		goto b
	}
	b = Fn15906(m, 8, 8976329, 637)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f = Fn16931(m, l0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		d = 1
		goto c
	}
b:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8976329, 597, 8703928)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 11, 524299, c, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = c
c:
	return d
a:
	return 0
}
func Fn17002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, k, l, d int32
	e = m.G0
	b = e - 16
	m.G0 = b
	c = Fn17016(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = Fn17010(m, j, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
c:
	m.G0 = b + 16
	return d
a:
	return 0
b:
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8974116, 3284, 8472126)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn15028(m, 11, 121, 8560547, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	goto c
}
func Fn17020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, r, h, k, c, s, i, b, d, t, u, v, e, l, j, w int32
	var n, x, y, z, o, p, q, f int32
	g = Fn16134(m, l1)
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
	z = Fn28009(m, x, y, j)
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
func Fn17098(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, d, e, i, j, c int32
	a = Fn14200(m, 23567732, l0, l1)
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
	Fn15908(m, g, 8989387, 144)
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
	e = Fn15919(m, l1, 8989387, 147)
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
	Fn14193(m, a, 23567732)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, i, j, d, b, k, f, l, n, o, p, e, g, q int32
	_ = o
	c = 0
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < c {
		goto d
	}
	if l0 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = j
f:
	if d == 0 {
		e = c
		goto a
	}
	b = Fn14296(m, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if b == 0 {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[120]))
	if f != 0 {
		goto g
	}
c:
	o = Fn14297(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = 0
h:
	q = m.G0
	m.G0 = q + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = e
	goto h
e:
	d = 0
	goto f
b:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	e = b
	goto a
g:
	l = m.T0[f].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto i
	}
	goto c
	goto c
}
func Fn17141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, i, b, j int32
	if l2 != 0 {
		goto b
	}
	c = 0
c:
	if l1 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != 4 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15079(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = Fn15101(m, l3, g, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	return base.B2i32(b != 0)
b:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if d == 4 {
		e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		c = e
		goto c
	}
	return 0
d:
	return 1
e:
	return 0
a:
	return 0
}
func Fn17209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, l, i, j, b, n, d, o, p, q, e, r, f, s int32
	var t, u, v, k, w int32
	if l1 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto b
	}
	c = l1
	h = g
e:
	l = Fn28015(m, 8852657, h)
	a = m.M
	if l == 0 {
		goto f
	}
	i = c + 20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		c = i
		h = j
		goto e
	}
b:
	b = 0
g:
	if b != 0 {
		goto h
	}
i:
	s = Fn17607(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
c:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8966327, 88, 8529413)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 104, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
f:
	b = c
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n != 4 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = Fn15931(m, d, 9202804)
	a = m.M
	if o == 0 {
		e = 23628384
		goto d
	}
	p = Fn15931(m, d, 9191634)
	a = m.M
	if p == 0 {
		e = 23628392
		goto d
	}
	q = Fn15931(m, d, 9187523)
	a = m.M
	if q != 0 {
		f = -1
		goto j
	}
	e = 23628400
d:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	f = r
j:
	if f < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	goto i
a:
	return 0
}
func Fn17329(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	b = l0 + 16
	if b != 0 {
		goto b
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn15124(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn15124(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15126(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn15554(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15565(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Fn15911(m, b, 16)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15911(m, l0+32, 16)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = 8589934591
		goto c
	}
a:
	return
}
func Fn17342(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, d, h, i int32
	if l0 == 0 {
		goto b
	}
	a = Fn15922(m, l0, 384, 8980091, 78)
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
	d = Fn15922(m, c, g, 8980091, 82)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = d
	if d != 0 {
		goto e
	}
	Fn15908(m, a, 8980091, 84)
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
func Fn17447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, l, i, j, b, n, d, o, p, q, e, r, f, s int32
	var t, u, v, k, w int32
	if l1 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto b
	}
	c = l1
	h = g
e:
	l = Fn28015(m, 8852657, h)
	a = m.M
	if l == 0 {
		goto f
	}
	i = c + 20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		c = i
		h = j
		goto e
	}
b:
	b = 0
g:
	if b != 0 {
		goto h
	}
i:
	s = Fn17607(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
c:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8966380, 85, 8529440)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 104, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
f:
	b = c
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n != 4 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = Fn15931(m, d, 9202804)
	a = m.M
	if o == 0 {
		e = 23628384
		goto d
	}
	p = Fn15931(m, d, 9191634)
	a = m.M
	if p == 0 {
		e = 23628392
		goto d
	}
	q = Fn15931(m, d, 9187523)
	a = m.M
	if q != 0 {
		f = -1
		goto j
	}
	e = 23628400
d:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	f = r
j:
	if f < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	goto i
a:
	return 0
}
func Fn17456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	b = Fn17605(m, l0, l1, l2, l3, l4, 0)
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
	n = Fn17457(m, l0, l5)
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
func Fn17458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	b = Fn17608(m, l0, l1, l2, l3, l4, 0)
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
	n = Fn17457(m, l0, l5)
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
func Fn17461(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, d, h, i int32
	if l0 == 0 {
		goto b
	}
	a = Fn15922(m, l0, 248, 8990433, 83)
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
	d = Fn15922(m, c, g, 8990433, 86)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = d
	if d != 0 {
		goto e
	}
	Fn15908(m, a, 8990433, 88)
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
func Fn17467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn17472(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, e, c, f, g, d, h, i int32
	if l0 == 0 {
		goto b
	}
	a = Fn15922(m, l0, 704, 8989628, 70)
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
	d = Fn15922(m, c, g, 8989628, 73)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = d
	if d != 0 {
		goto e
	}
	Fn15908(m, a, 8989628, 75)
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
func Fn17478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, i, j, k, l, c, n int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(l3) < uint32(l5) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l4, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = base.B2i32(k != 0)
d:
	n = m.G0
	m.G0 = n + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8989628, 295, 8607760)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 106, b, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = 0
		goto d
	}
a:
	return 0
}
func Fn17499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn17535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, ak, Q, s, t, h, R, S, T, l, o, u, U, al, am, v int32
	var ay, w, d, b, az, i, aA, e, aB, aC, V, x, y, p, an, aD int32
	var z, aE, aF, aG, aH, W, A, aI, B, aJ, aK, aL, aM, X, Y, aN int32
	var C, aO, aP, aQ, aR, Z, ao, ap, aq, D, ar, aa, E, F, j, ab int32
	var ac, ad, n, q, G, ae, as, at, H, aS, I, f, c, aT, k, aU int32
	var g, aV, aW, af, J, K, r, au, aX, L, aY, aZ, a0, a1, ag, N int32
	var a2, O, a3, a4, a5, a6, ah, ai, a7, P, a8, a9, ba, bb, aj, av int32
	var aw int32
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	ak = l0 + 128
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = 16
	t = -16711936
	h = 8
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = 0
	o = int32(uint32((Q^base.I32_rotr(Q, s))&t)>>(uint(h)%32)) ^ base.I32_rotr(Q, h) ^ -1301273892
	u = int32(uint32((R^base.I32_rotr(R, s))&t)>>(uint(h)%32)) ^ base.I32_rotr(R, h) ^ 1736282519
	U = int32(uint32((S^base.I32_rotr(S, s))&t)>>(uint(h)%32)) ^ base.I32_rotr(S, h) ^ 1453994832
	al = int32(uint32((T^base.I32_rotr(T, s))&t)>>(uint(h)%32)) ^ base.I32_rotr(T, h) ^ -1548633402
	am = -4
	for {
		v = l + ak
		ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
		w = o ^ ay ^ u ^ U
		d = 16
		b = 255
		az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(d)%32))&b)+uint32(_consts[122]))))
		i = 24
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(i)%32)))+uint32(_consts[122]))))
		e = 8
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(e)%32))&b)+uint32(_consts[122]))))
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(w&b)+uint32(_consts[122]))))
		V = az<<(uint(d)%32) | aA<<(uint(i)%32) | aB<<(uint(e)%32) | aC
		x = 13
		y = 23
		p = al ^ base.I32_rotl(V, x) ^ base.I32_rotl(V, y) ^ V
		*(*int32)(unsafe.Add(a, uint32(v))) = p
		an = 4
		aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
		z = o ^ aD ^ u ^ p
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(d)%32))&b)+uint32(_consts[122]))))
		aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(i)%32)))+uint32(_consts[122]))))
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(e)%32))&b)+uint32(_consts[122]))))
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(z&b)+uint32(_consts[122]))))
		W = aE<<(uint(d)%32) | aF<<(uint(i)%32) | aG<<(uint(e)%32) | aH
		A = base.I32_rotl(W, x) ^ base.I32_rotl(W, y) ^ U ^ W
		*(*int32)(unsafe.Add(a, uint32(v+an))) = A
		aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
		B = o ^ aI ^ p ^ A
		aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(d)%32))&b)+uint32(_consts[122]))))
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(i)%32)))+uint32(_consts[122]))))
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(e)%32))&b)+uint32(_consts[122]))))
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(B&b)+uint32(_consts[122]))))
		X = aJ<<(uint(d)%32) | aK<<(uint(i)%32) | aL<<(uint(e)%32) | aM
		Y = base.I32_rotl(X, x) ^ base.I32_rotl(X, y) ^ u ^ X
		*(*int32)(unsafe.Add(a, uint32(v+e))) = Y
		aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
		C = p ^ aN ^ A ^ Y
		aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(d)%32))&b)+uint32(_consts[122]))))
		aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(i)%32)))+uint32(_consts[122]))))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(e)%32))&b)+uint32(_consts[122]))))
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(C&b)+uint32(_consts[122]))))
		Z = aO<<(uint(d)%32) | aP<<(uint(i)%32) | aQ<<(uint(e)%32) | aR
		ao = base.I32_rotl(Z, x) ^ base.I32_rotl(Z, y) ^ o ^ Z
		*(*int32)(unsafe.Add(a, uint32(v+12))) = ao
		ap = am + an
		if uint32(ap) < 28 {
			l = l + d
			o = ao
			u = Y
			U = A
			al = p
			am = ap
			continue
		}
		break
		break
	}
	if ax&2 != 0 {
		aq = 11270
	} else {
		aq = 11278
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = aq
	D = l1 + int32(uint32(l2)>>1)
	ar = l0 + 256
	aa = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = 16
	F = -16711936
	j = 8
	ab = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	n = 0
	q = int32(uint32((aa^base.I32_rotr(aa, E))&F)>>(uint(j)%32)) ^ base.I32_rotr(aa, j) ^ -1301273892
	G = int32(uint32((ab^base.I32_rotr(ab, E))&F)>>(uint(j)%32)) ^ base.I32_rotr(ab, j) ^ 1736282519
	ae = int32(uint32((ac^base.I32_rotr(ac, E))&F)>>(uint(j)%32)) ^ base.I32_rotr(ac, j) ^ 1453994832
	as = int32(uint32((ad^base.I32_rotr(ad, E))&F)>>(uint(j)%32)) ^ base.I32_rotr(ad, j) ^ -1548633402
	at = -4
	for {
		H = n + ar
		aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
		I = q ^ aS ^ G ^ ae
		f = 16
		c = 255
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(f)%32))&c)+uint32(_consts[122]))))
		k = 24
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(k)%32)))+uint32(_consts[122]))))
		g = 8
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(g)%32))&c)+uint32(_consts[122]))))
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(I&c)+uint32(_consts[122]))))
		af = aT<<(uint(f)%32) | aU<<(uint(k)%32) | aV<<(uint(g)%32) | aW
		J = 13
		K = 23
		r = as ^ base.I32_rotl(af, J) ^ base.I32_rotl(af, K) ^ af
		*(*int32)(unsafe.Add(a, uint32(H))) = r
		au = 4
		aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
		L = q ^ aX ^ G ^ r
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(f)%32))&c)+uint32(_consts[122]))))
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(k)%32)))+uint32(_consts[122]))))
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>(uint(g)%32))&c)+uint32(_consts[122]))))
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(L&c)+uint32(_consts[122]))))
		ag = aY<<(uint(f)%32) | aZ<<(uint(k)%32) | a0<<(uint(g)%32) | a1
		N = base.I32_rotl(ag, J) ^ base.I32_rotl(ag, K) ^ ae ^ ag
		*(*int32)(unsafe.Add(a, uint32(H+au))) = N
		a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
		O = q ^ a2 ^ r ^ N
		a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(f)%32))&c)+uint32(_consts[122]))))
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(k)%32)))+uint32(_consts[122]))))
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(g)%32))&c)+uint32(_consts[122]))))
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(O&c)+uint32(_consts[122]))))
		ah = a3<<(uint(f)%32) | a4<<(uint(k)%32) | a5<<(uint(g)%32) | a6
		ai = base.I32_rotl(ah, J) ^ base.I32_rotl(ah, K) ^ G ^ ah
		*(*int32)(unsafe.Add(a, uint32(H+g))) = ai
		a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
		P = r ^ a7 ^ N ^ ai
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(f)%32))&c)+uint32(_consts[122]))))
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(k)%32)))+uint32(_consts[122]))))
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(g)%32))&c)+uint32(_consts[122]))))
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(P&c)+uint32(_consts[122]))))
		aj = a8<<(uint(f)%32) | a9<<(uint(k)%32) | ba<<(uint(g)%32) | bb
		av = base.I32_rotl(aj, J) ^ base.I32_rotl(aj, K) ^ q ^ aj
		*(*int32)(unsafe.Add(a, uint32(H+12))) = av
		aw = at + au
		if uint32(aw) < 28 {
			n = n + f
			q = av
			G = ai
			ae = N
			as = r
			at = aw
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = 11270
	*(*int64)(unsafe.Add(a, uint32(l0)+404)) = 0
	return 1
}
func Fn17595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	h = Fn17593(m, l0, l1, l2, l3, l4, l5)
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
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8980335, f, 8792732)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, g, b, b)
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
func Fn17679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, c, g, h, i, j, k, l, d, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l3 == 0 {
		goto c
	}
	g = Fn17678(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn15092(m, i, l1, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = base.B2i32(j != 0)
	e = l
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	m.G0 = b + 16
	return d
c:
	d = 1
	e = c
	goto b
a:
	return 0
d:
	d = 0
	e = c
	goto b
}
func Fn17731(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn17959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	g = Fn17788(m, b, l1, c)
	a = m.M
	h = Fn17788(m, b, 23649248, 128-c)
	a = m.M
	i = Fn17788(m, b, l2, 22)
	a = m.M
	j = Fn17788(m, b, l3, c)
	a = m.M
	k = Fn17788(m, b, l4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	l = Fn17786(m, l5, b)
	a = m.M
	return 1
}
func Fn17960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	g = Fn17788(m, b, l1, c)
	a = m.M
	h = Fn17788(m, b, 23649248, 128-c)
	a = m.M
	i = Fn17788(m, b, l2, 22)
	a = m.M
	j = Fn17788(m, b, l3, l4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+144))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = n
	o = Fn17786(m, l5, b)
	a = m.M
	return 1
}
func Fn18150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, c, l, d, n, o, p, q, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn18537(m, g, l1, b+12, b+8)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l
d:
	n = Fn18147(m, j, k, l3, l4, d, l0+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, p, 8983500, 95)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = n
e:
	m.G0 = b + 16
	return e
a:
	return 0
b:
	e = 1
	goto e
c:
	d = 0
	goto d
}
func Fn18290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, i, j, e, k, l, n, b, o, f, g, p, c int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if h != 0 {
		goto c
	}
	d = 0
d:
	if d == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b = n << 2
	if l1 == 0 {
		c = b
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if o != 0 {
		goto f
	}
	f = 0
g:
	g = Fn15922(m, f, b, 8974017, 1063)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if g != 0 {
		c = b
		goto b
	}
	c = 0
b:
	return c
c:
	d = l0
	goto d
e:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1057, 8617531)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 786690, e, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
f:
	f = l0
	goto g
}
func Fn18665(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i int32
	var b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn17138(m, l0+4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15908(m, e, 8985924, 156)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15910(m, g, h, 8985924, 157)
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
func Fn18727(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n int32
	var b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15554(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15554(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15910(m, h, i, 8985262, 156)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15910(m, k, l, 8985262, 157)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
a:
	return
}
func Fn18740(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, b, e, k, f, l, n, o, g, p, q, h, i, r, s int32
	var d int32
	c = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	e = b + 4
	if e == c {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	f = 1
d:
	if f == 0 {
		d = c
		goto a
	}
	l = Fn15939(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		d = c
		goto a
	}
	if b == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	g = 1
f:
	if g == 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == q {
		goto g
	}
	r = Fn15949(m, l0, 48, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		d = c
		goto a
	}
h:
	d = 1
a:
	m.G0 = b + 16
	return d
c:
	f = 0
	goto d
b:
	return 0
e:
	g = 0
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 2
	i = 1
j:
	if i != 0 {
		goto h
	}
	d = c
	goto a
i:
	i = 0
	goto j
}
func Fn18754(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var k, l, e, f, n, g, h, a, o, c, i, p, j, d int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	Fn14824(m, k)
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
		a = 23376224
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
	i = Fn15790(m, c)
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
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = 9101737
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
	a = 23376336
	goto a
f:
	a = 23376328
	goto a
r:
	a = 23376320
	goto a
e:
	a = 23376312
	goto a
q:
	a = 23376304
	goto a
o:
	a = 23376296
	goto a
m:
	a = 23376288
	goto a
k:
	a = 23376280
	goto a
i:
	a = 23376272
	goto a
h:
	a = 23376264
	goto a
p:
	a = 23376256
	goto a
n:
	a = 23376248
	goto a
l:
	a = 23376240
	goto a
j:
	a = 23376232
	goto a
s:
	return 0
}
func Fn18768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, b, c, i, d, j, k, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15439(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if h != 0 {
		goto b
	}
	b = 9160650
c:
	c = Fn15790(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 9101737
	d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = d + 1
	if 0 < d {
		goto e
	}
	e = 0
f:
	return e
a:
	return 0
b:
	b = 9163828
	goto c
d:
	return -2
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = Fn18769(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j
	goto f
}
func Fn18949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j, k, l int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = d
c:
	b = Fn15906(m, 24, 8977227, 390)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	return 0
b:
	c = 0
	goto c
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	f = Fn18950(m, b, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15915(m, h, i, 8977227, 532)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn17135(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15908(m, b, 8977227, 534)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
f:
	return b
}
func Fn18959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j, k, l int32
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = d
c:
	b = Fn15906(m, 24, 8977227, 390)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	return 0
b:
	c = 0
	goto c
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	f = Fn18960(m, b, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15915(m, h, i, 8977227, 532)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn17135(m, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15908(m, b, 8977227, 534)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
f:
	return b
}
func Fn19056(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn19145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, b, i, j, k, l, d, n, e, o, p, c, q, r, f int32
	g = Fn19146(m, l0, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	f = 0
c:
	return f
a:
	return 0
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != 0 {
		goto d
	}
	c = 0
	q = Fn15137(m, b, c, c, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
	goto c
d:
	i = Fn15174(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != l2 {
		goto e
	}
	e = 0
	o = Fn15137(m, b, e, l1, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return base.B2i32(o != 0)
e:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8975633, 113, 8405538)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 105, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
}
func Fn19222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	h = Fn19223(m, l5, d)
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
	k = Fn19224(m, l0, d)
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
	n = Fn19200(m, l0, l1, l2, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = n
	goto f
}
func Fn19238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, c, h, i, f, j, g, k, l, b, n, o, p, d int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15083(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	f = Fn15082(m)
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
	k = Fn19251(m, l0, g, 255, l1, l2, l3, l4, l5, l6)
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
	o = Fn19251(m, l0, c+127, b, g, n, b, b, b, b)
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
func Fn19240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, c, d, g, h, i, f, b, j, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	c = e + 127
	d = e + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	h = Fn19251(m, l0, c, 1, d, g, l1, l2, l3, l4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if f != 0 {
		goto c
	}
d:
	b = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	k = Fn19251(m, l0, c, b, d, j, b, b, b, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
b:
	return 0
c:
	base.MemoryCopy(m, d, c, f)
	goto d
}
func Fn19242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	h = Fn19243(m, l5, d)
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
	k = Fn19244(m, l0, d)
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
	n = Fn19200(m, l0, l1, l2, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = n
	goto f
}
func Fn19263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	h = Fn19264(m, l5, d)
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
	k = Fn19265(m, l0, d)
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
	n = Fn19200(m, l0, l1, l2, l3, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = n
	goto f
}
func Fn19298(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, f, c, g, h, d, i, j int32
	a = Fn15906(m, 352, 8985062, 142)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
c:
	return 0
a:
	return 0
b:
	if l0 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = f
e:
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+16)))
	h = g | 2
	*(*uint8)(unsafe.Add(b, uint32(a)+16)) = uint8(h)
	if l1 == 0 {
		goto f
	}
	d = Fn15919(m, l1, 8985062, 149)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	if d != 0 {
		goto g
	}
	Fn15908(m, a, 8985062, 150)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
d:
	c = 0
	goto e
f:
	return a
g:
	return a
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
	h = Fn15092(m, e, a+16, a+12)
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
func Fn19365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, f, g, h, c, d, i, j int32
	a = Fn15906(m, 364, 8984915, 176)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
c:
	return 0
a:
	return 0
b:
	f = int32(*(*uint8)(unsafe.Add(b, uint32(a)+16)))
	g = f | 2
	*(*uint8)(unsafe.Add(b, uint32(a)+16)) = uint8(g)
	if l0 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = h
e:
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	if l1 == 0 {
		goto f
	}
	d = Fn15919(m, l1, 8984915, 186)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	if d != 0 {
		goto g
	}
	Fn15908(m, a, 8984915, 187)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
d:
	c = 0
	goto e
f:
	return a
g:
	return a
}
func Fn19395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k = Fn19370(m, l0, l1, l2, l3, a+16, f)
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
	h = Fn15092(m, e, a+16, a+12)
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
func Fn19490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	if l1 == 0 {
		goto b
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b == 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn15027(m, 8984963, 215, 8473679)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn15028(m, 57, 122, 8526010, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = 0
	if l2 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto c
	}
	g = Fn19491(m, l0, l3)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	i = Fn19483(m, l0, l2, l3, 16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return i
}
func Fn19519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn15090(m, e, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
a:
	return c
c:
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn15027(m, 8984821, 847, 8792959)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	f = 0
	Fn15028(m, 57, 240, f, f)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
b:
	return 0
}
func Fn19636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, c, d, g, h int32
	b = Fn15906(m, 344, 8985108, 124)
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
	d = Fn15919(m, l1, 8985108, 130)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d != 0 {
		goto b
	}
	Fn15908(m, b, 8985108, 131)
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
func Fn19637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, h, d, i, e, j, k, l, n, c int32
	b = 0
	if l0 == b {
		c = b
		goto b
	}
	if l1 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e + 1
	if base.B2i32(0 < e) == 0 {
		c = b
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14824(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
d:
	l = Fn19638(m, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	return c
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8985108, 149, 8474684)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 114, d, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
a:
	return 0
}
func Fn19867(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i int32
	var b int64
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	Fn17138(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15908(m, d, 8990345, 120)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15910(m, f, g, 8990345, 121)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	Fn15908(m, l0, 8990345, 131)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
}
func Fn19868(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i int32
	var b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn17138(m, l0+4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15908(m, e, 8990345, 120)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15910(m, g, h, 8990345, 121)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = b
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
func Fn19894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn19949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, a, c, e, f, g int32
	d = m.G0
	a = d - 32
	m.G0 = a
	if 0 < l0 {
		goto a
	}
b:
	m.G0 = a + 32
	return l1
a:
	*(*int64)(unsafe.Add(b, uint32(a)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l0
	c = 0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(c)
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l3
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	Fn19933(m, a+8, l2, l3)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(a)+24))
		g = 0
		*(*uint8)(unsafe.Add(b, uint32(l1+f))) = uint8(g)
		goto b
	}
	return 0
}
func Fn19951(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[126]))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[126]))))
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
func Fn20017(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20023(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, k, l, n, o, p, q, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if e&4 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(f) < uint32(g) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if h == 0 {
		goto c
	}
	i = Fn20013(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return i
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if uint32(l) < uint32(k) {
		goto e
	}
	p = Fn20015(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
f:
	return d
c:
	return 0
a:
	return 0
d:
	d = c
	goto f
e:
	n = Fn20014(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return n
}
func Fn20127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, c, h, i, b, d int32
	e = l1
a:
	f = Fn20117(m, l0)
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
func Fn20235(m *base.Module, l0 int32) int32 {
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
func Fn20288(m *base.Module, l0 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[127]))
	if c != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[131]))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	goto b
c:
	d = *(*int32)(unsafe.Add(a, _consts[128]))
	e = m.T0[d].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		g = 25704416
		h = *(*int32)(unsafe.Add(a, _consts[129]))
		*(*int32)(unsafe.Add(a, _consts[129])) = h - e
		i = 25704452
		j = *(*int32)(unsafe.Add(a, _consts[130]))
		*(*int32)(unsafe.Add(a, _consts[130])) = j - 1
		goto d
	}
e:
	return
}
func Fn20420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, f, g, h, i, b, d int32
	e = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f <= c {
		g = Fn20127(m, l0, e, l2, l3, 0)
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
func Fn20421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, c, f, g, h, i, b, d int32
	e = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if f <= c {
		g = Fn20127(m, l0, e, l2, l3, l4)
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
func Fn20501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, j, c int32
	if l1 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g <= b {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	c = l1 + b<<4
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l2
	return l1
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn20509(m, d, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
c:
	return 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = Fn20575(m, h, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	return i
}
func Fn20553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, g, f, h, i, j, b, d int32
	e = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g <= c {
		f = 0
		h = Fn20127(m, l0, e, l2, f, f)
		a = m.M
		i = m.ExcPending
		if i != 0 {
			return 0
		}
		return h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = j + c*20
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(d)
	return c
}
func Fn20603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	h = Fn20000(m, g, l2, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+108))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	k = Fn20544(m, c, 190, d, j, 0, h, -7)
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
func Fn20635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, d, h, e, i, j, k, l, b, n int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if c != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i <= l2 {
		b = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+l2<<4+8)))
	k = Fn20153(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	b = k
a:
	n = m.G0
	m.G0 = n + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = Fn20635(m, l0, c, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d != 0 {
		b = d
		goto a
	}
	goto e
b:
	return 0
}
func Fn20668(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn20127(m, b, 161, l1, l2, 0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
	return
}
func Fn20708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, c, h, d, i, j int32
	var k float64
	var l int64
	_, _ = f, i
	e = m.G0
	b = e - 16
	m.G0 = b
	if l1 != 0 {
		goto b
	}
c:
	m.G0 = b + 16
	return
b:
	f = Fn20188(m, l1, b+8)
	a = m.M
	if l2 != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn19943(m, g, 8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	d = 0
	i = Fn20544(m, l0, 154, d, l3, d, c, -13)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
d:
	k = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_neg(k)
	goto e
a:
	return
f:
	l = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	goto g
}
func Fn20843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, g, b, e, h, f, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d <= 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = c + 16
	e = d
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != h {
		goto c
	}
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j | 536870912
a:
	return 0
c:
	f = e - 1
	if f != 0 {
		b = b + 48
		e = f
		goto b
	}
	goto a
	goto a
}
func Fn20883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, f, i, c, j, k, l int32
	var g, d, e int64
	h = m.G0
	b = h - 16
	m.G0 = b
	f = 8
	Fn19950(m, f, b+f)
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
	Fn19987(m, c, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20947(m *base.Module, l0 int32) {
	a := m.M
	var d, f, g, h, i, b, c, j, k, l int32
	var e int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	if 0 <= f {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = i
c:
	if b != 0 {
		goto d
	}
e:
	return
b:
	g = Fn20083(m, l0, 24)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = g
		goto c
	}
f:
	return
d:
	e = *(*int64)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if j&144 != 0 {
		goto g
	}
	l = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(l)
	*(*int64)(unsafe.Add(a, uint32(c))) = e
a:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto e
g:
	Fn19987(m, c, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn20963(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, x, y, f, g, z, A, h, i, d, j, B, C int32
	var D, k, l, E, n, o, F, p, G, H, I, J, K, q, r, L int32
	var e, N, O, P int32
	var c, s, t, Q int64
	var R float64
	u = m.G0
	b = u - 48
	m.G0 = b
	v = Fn20964(m, l0, l1, l2, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		goto d
	}
e:
	m.G0 = b + 48
	return
b:
	return
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if y == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(g-10000) < 4294952583 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = g
	i = z
	d = A
h:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if j&1 == 0 {
		goto i
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	B = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(B)
j:
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if N&144 != 0 {
		goto k
	}
c:
	P = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(P)
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_div(base.F64_convert_i64_s(Q), float64(8.64e+07))
	goto e
a:
	goto j
i:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(C)
	D = base.B2i32(d < 3)
	if d < 3 {
		goto l
	}
	k = d
m:
	l = 306001
	E = base.I32_div_s(k*l+l, int32(10000))
	n = h - D
	o = 100
	F = base.I32_div_u_s(n*36525+172251900, o)
	p = (n + 4800) & 65535
	G = base.I32_div_u_s(p, o)
	H = base.I32_div_u_s(p, int32(400))
	s = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(i+E+F-G+H+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	if I == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*float64)(unsafe.Add(a, uint32(b)+32))
	t = base.I64_extend_i32_s(J*60000+K*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(R, float64(1000)), float64(0.5))) + s)
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q == 0 {
		goto a
	}
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+41)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	L = j&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(b))) = t - base.I64_extend_i32_s(q*60000)
	goto a
f:
	f = 1
	h = 2000
	i = f
	d = f
	goto h
l:
	k = d + 12
	goto m
k:
	Fn19989(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn20995(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn20984(m, b, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn20469(m, b, d, d)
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
func Fn21010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, e, c, h, f int32
	var i int64
	g = m.G0
	b = g - 16
	m.G0 = b
	d = 8
	e = l0 - d
	c = Fn28047(m, e, l1+d)
	a = m.M
	if c != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(i)
	Fn19918(m, 7, 8540349, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	f = 0
c:
	m.G0 = b + 16
	return f
a:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_s(l1)
	f = c + 8
	goto c
b:
	return 0
}
func Fn21110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, b, g, h, i, d, j, k, l, n, o, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if c != 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 < j {
		goto d
	}
	e = 0
e:
	return e
b:
	b = c
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != l0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i | 32
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		b = d
		goto f
	}
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = Fn21104(m, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		e = n
		goto e
	}
	return 0
}
func Fn21233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, g, h, e, i, f, j, k, b int32
	c = 25
	if l1 < 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		g = *(*int32)(unsafe.Add(a, uint32(d)+16))
		if g <= l1 {
			b = c
		} else {
			if l2 < 0 {
				b = c
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(d)+20))
				e = *(*int32)(unsafe.Add(a, uint32(h+l1<<2)))
				i = *(*int32)(unsafe.Add(a, uint32(e)+16))
				if i <= l2 {
					b = c
				} else {
					f = e + l2*24
					j = *(*int32)(unsafe.Add(a, uint32(f)+24))
					*(*int32)(unsafe.Add(a, uint32(l3))) = j
					k = *(*int32)(unsafe.Add(a, uint32(f)+32))
					*(*int32)(unsafe.Add(a, uint32(l4))) = k
					b = 0
				}
			}
		}
	}
	return b
}
func Fn21385(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn21390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, h, e, f, i, j, k, l, n, c int32
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	if 1 < uint32(l1) {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(h+l1<<2)+192))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if e == f {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+52))
	k = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, l0, 7, b+12, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = base.B2i32(n != 0)
a:
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn21395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, c, k, l, n, o, p, d, f, g, h, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if c != 0 {
		goto a
	}
	d = e
	f = 1
b:
	m.G0 = b + 16
	g = 1
	if d < 0 {
		goto c
	}
	h = d
d:
	if f != 0 {
		goto e
	}
	i = h
f:
	return i
a:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+52))
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, l0, 1, b+12, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = p
		f = base.B2i32(n != 0)
		goto b
	}
	return 0
c:
	h = g
	goto d
e:
	i = g
	goto f
}
func Fn21472(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, f, g, c, h, d, e, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if f&32 == 0 {
		goto a
	}
	Fn21473(m, b+56, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto d
	}
	e = 0
e:
	Fn21473(m, e, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
b:
	return
c:
	Fn21473(m, c+368, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return
d:
	e = d + 368
	goto e
}
func Fn21504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, e, b, i, j, f, k, l, c, n, o, p, q, d, r int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = base.B2i32(uint32(j) <= uint32(i))
d:
	if f == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = 56
a:
	r = m.G0
	m.G0 = r + 32
	return d
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 1
	goto d
e:
	k = Fn21346(m, e, l2, l3, l4)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		d = k
		goto a
	}
g:
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+36))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, l1, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	d = p
	goto a
}
func Fn21534(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, f, e, g, h, i, j, k, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto b
	}
c:
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if d != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[j].(func(*base.Module, int32))(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
d:
	c = d
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[g].(func(*base.Module, int32))(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto f
	}
	goto e
a:
	return
}
func Fn21559(m *base.Module, l0 int32) {
	a := m.M
	var b, d, c, f, e, g, h, i, j, k, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto b
	}
c:
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[j].(func(*base.Module, int32))(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto c
d:
	c = d
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[g].(func(*base.Module, int32))(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto f
	}
	goto e
a:
	return
}
func Fn21574(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return
c:
	f = Fn13360(m, l1+16408)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[133])))
	if c != 0 {
		goto e
	}
	Fn21514(m, l0, 9223157, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	goto d
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn21514(m, l0, 8573592, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, p, q, b, c, d, j, k, l, r, A, B, C, s, n int32
	var o, e, t, f, g, h, D, E, F, u, i, v, G, w, x int32
	y = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if y != 0 {
		goto e
	}
f:
	p = 488
g:
	q = *(*int32)(unsafe.Add(a, uint32(p+l0)))
	if q != 0 {
		goto h
	}
i:
	x = 0
j:
	return x
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if z&16 != 0 {
		p = 712
		goto g
	}
	goto f
h:
	b = q
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l3 == 0 {
		goto l
	}
	if d == 0 {
		goto m
	}
	j = c + 1
	k = l2
	l = l3
	r = d
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[134]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[134]))))
	if A != C {
		goto o
	}
	s = 1
	n = k + s
	o = l - s
	e = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if e == 0 {
		f = n
		g = e
		h = o
		goto a
	}
	t = 1
	if l != t {
		j = j + t
		k = n
		l = o
		r = e
		goto n
	}
	f = n
	g = e
	h = o
a:
	if h == 0 {
		goto p
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[134]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[134]))))
	i = base.B2i32(D == F)
b:
	if i != 0 {
		goto q
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w != 0 {
		b = w
		goto k
	}
	goto i
c:
	u = 0
	i = base.B2i32(c|l2 == u) & base.B2i32(l3 != u)
	goto b
l:
	f = l2
	g = d
	h = l3
	goto a
m:
	f = l2
	g = d
	h = l3
	goto a
o:
	i = 0
	goto b
p:
	i = 1
	goto b
q:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(v+l3))))
	if G&254 == 58 {
		x = v
		goto j
	}
	goto d
	goto d
}
func Fn21655(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, h, a, i, d, e, f int32
	var g int64
	c = 0
	if l0 == c {
		return 0
	}
	h = *(*int32)(unsafe.Add(b, _consts[135]))
	a = m.T0[h].(func(*base.Module, int32) int32)(m, 368)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		return 0
	}
	if a != 0 {
		base.MemoryFill(m, a, int32(0), int32(368))
		g = 0
		*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
		*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
		d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if d != 0 {
			e = d
		} else {
			e = l0
		}
		*(*int32)(unsafe.Add(b, uint32(e)+4)) = a
		*(*int32)(unsafe.Add(b, uint32(a)+360)) = 1
		*(*int32)(unsafe.Add(b, uint32(a))) = l0
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = a
		f = a
	} else {
		f = c
	}
	return f
}
func Fn21725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, c, i, l, n, d, j, o, p, q, r, s int32
	var k, t, u, v, w int32
	var x int64
	_ = o
	if 11 < uint32(l1) {
		goto a
	}
	e = l0 + 1868
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if 11 < uint32(b) {
		goto c
	}
	f = l0 + 1856
	if l1 != b {
		goto d
	}
	i = e
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(l)
c:
	n = Fn21944(m, l0)
	a = m.M
	if n == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(uint32(j) <= 11)&base.B2i32(j == b) == 0 {
		goto f
	}
g:
	q = Fn21944(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	x = *(*int64)(unsafe.Add(a, uint32(l0+r<<3)+1760))
	Fn21947(m, d+208, l0, x)
	a = m.M
a:
	if l0 == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if s&8 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[136]))
	if v <= 0 {
		goto b
	}
i:
	Fn21520(m, l0, l1, 8920093, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto j
	}
b:
	return
d:
	g = b
k:
	h = g + f
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 12 <= uint32(c) {
		goto c
	}
	if l1 != c {
		g = c
		goto k
	}
	i = h
	goto e
f:
	o = Fn21948(m, d+208, l0)
	a = m.M
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1868)))
	if 11 < uint32(p) {
		goto a
	}
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if t <= 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[136]))
	if 0 < u {
		goto i
	}
	goto b
j:
	return
}
func Fn21755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == l1 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		goto c
	}
d:
	e = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[e].(func(*base.Module, int32))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if l1 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = g + 1
a:
	return
c:
	d = c - 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d != 0 {
		goto b
	}
	goto d
e:
	return
}
func Fn21779(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, b, i, j, k, l int32
	_ = i
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[f].(func(*base.Module, int32))(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b != -1 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[j].(func(*base.Module, int32))(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = m.G0
	m.G0 = l + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	i = Fn12030(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = -1
	goto d
}
func Fn21781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l int32
	_ = k
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	b = Fn21540(m, l0, 8394652)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, _consts[132]))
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
	k = Fn12030(m, c)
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
func Fn21953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, j, k, l, f, g, h, i, n int32
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d != 0 {
		goto b
	}
	i = l1
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	return base.B2i32(n == 0)
a:
	return base.B2i32(l0|l1 == 0)
b:
	b = l0 + 1
	c = l1
	e = d
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[134]))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[134]))))
	if j != l {
		goto e
	}
	f = 1
	g = c + f
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h != 0 {
		b = b + f
		c = g
		e = h
		goto d
	}
	i = g
	goto c
e:
	return 0
}
func Fn22104(m *base.Module, l0 int32, l1 int32) {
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
	Fn13533(m, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
		goto c
	}
a:
	return
d:
	Fn13530(m, e)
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
	Fn14327(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto g
}
func Fn22151(m *base.Module, l0 int32, l1 int32) {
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
func Fn22185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn22186(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn22452(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15064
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
func Fn22454(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15066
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
func Fn22456(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15068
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
func Fn22777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	b = 1
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	j = *(*int32)(unsafe.Add(a, uint32(i)+124))
	if j == 8 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if k == 12 {
			c = 16
		} else {
			c = 1
		}
		d = c
	} else {
		d = b
	}
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(h*(d*l)+4)>>2)&32766)+uint32(_consts[137]))))
	*(*uint16)(unsafe.Add(a, uint32(f+l4<<(uint(b)%32)))) = uint16(n)
	return
}
func Fn22935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, k, l, d int32
	var n, o int64
	e = m.G0
	b = e - 16
	m.G0 = b
	c = l2 + 1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	if 0^base.B2i32(c < l2) != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+160))
	n = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1, f, 1, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+160))
	o = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int64)(m, l0, l1, l2, 1, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = base.I32_wrap_i64(n - o)
c:
	m.G0 = b + 16
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	d = 0
	goto c
a:
	return 0
}
func Fn22947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn25592(m, b+12)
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
	d = Fn25472(m, 256)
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
	r = Fn25590(m, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = d
		goto d
	}
a:
	return 0
e:
	p = Fn23316(m, d, c, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22964(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var d int32
	var q, r, s, t, e, f, g, h, i, j, c, b, u, v, k, l float64
	var n, w, o, p, x float64
	d = l1 + 16
	q = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		r = *(*float64)(unsafe.Add(a, uint32(l1)+8))
		if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(r)&9223372036854775807)) == 0 {
			s = *(*float64)(unsafe.Add(a, uint32(l1)+8))
			f = s
		} else {
			t = *(*float64)(unsafe.Add(a, uint32(l1)))
			e = base.F64_div(base.F64_add(t, float64(2.1086676e+14)), float64(8.64e+07))
			*(*float64)(unsafe.Add(a, uint32(l1)+8)) = e
			f = e
		}
		g = base.F64_mul(base.F64_add(f, float64(-2.4478915e+06)), float64(0.017202791632524146))
		h = float64(6.283185307179586)
		i = float64(-6.283185307179586)
		j = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(g, h)), i), g), float64(4.87650757829735)), float64(-4.935239984568769))
		c = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(j, h)), i), j)
		*(*float64)(unsafe.Add(a, uint32(l1+24))) = c
		b = c
		for {
			u = Fn27897(m, b)
			a = m.M
			v = Fn27919(m, b)
			a = m.M
			k = float64(-0.016713)
			l = base.F64_sub(base.F64_add(base.F64_mul(v, k), b), c)
			n = base.F64_sub(b, base.F64_div(l, base.F64_add(base.F64_mul(u, k), float64(1))))
			if base.F64_gt(base.F64_abs(l), float64(1e-05)) != 0 {
				b = n
				continue
			}
			break
			break
		}
		w = Fn27922(m, base.F64_mul(n, float64(0.5)))
		a = m.M
		o = Fn27891(m, base.F64_mul(w, float64(1.016855026112798)))
		a = m.M
		p = base.F64_add(base.F64_add(o, o), float64(4.935239984568769))
		*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(p, float64(6.283185307179586))), float64(-6.283185307179586)), p)
	} else {
	}
	x = *(*float64)(unsafe.Add(a, uint32(d)))
	return x
}
func Fn22996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, P, u, Q, R, v, S, T, w, f, g, x, y, b, e, h int32
	var i, c, z, A, j, B, k, l, n, C, o, p, D, E, F, G int32
	var q, H, d, r, I, J, K, L, s, U, V, W, X, Y, t, N int32
	var Z int32
	O = m.G0
	m.G0 = O - 32
	P = m.G0
	if P < 0 {
		goto c
	}
	u = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u < Q {
		t = u
		goto a
	}
	R = 23886656
	v = *(*int32)(unsafe.Add(a, _consts[138]))
	if v == -1 {
		goto d
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(l0)+104)))
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0)+105)))
	w = v
	f = 23886660
	g = 0
e:
	x = R + g*384
	y = 0
	b = w
	e = 24
	h = f
	i = y
	c = y
f:
	z = base.B2i32(31 < b) << 2
	A = *(*int32)(unsafe.Add(a, uint32(z+(x+i<<5))))
	if A == -1 {
		goto g
	}
	j = 0
	B = A
	k = z + h
h:
	l = int32(*(*int8)(unsafe.Add(a, uint32(B+(l0+100)))))
	if l == 0 {
		d = e
		r = c
		goto b
	}
	if l < j {
		goto i
	}
	n = l
j:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if C != -1 {
		j = n
		B = C
		k = k + 4
		goto h
	}
	o = n
k:
	if o <= c {
		d = e
		r = c
		goto b
	}
	if b < 32 {
		goto l
	}
	p = b & 31
	D = base.B2i32(p != 5) | base.B2i32(base.I32_extend8_s(S) < base.I32_extend8_s(T))
	if D != 0 {
		goto m
	}
	E = e
n:
	if D != 0 {
		goto o
	}
	F = 5
p:
	G = F
	q = E
q:
	if G == q {
		goto r
	}
	H = c
s:
	d = q
	r = H
b:
	I = i + 1
	J = *(*int32)(unsafe.Add(a, uint32(x+I<<5)))
	if J != -1 {
		b = J
		e = d
		h = h + 32
		i = I
		c = r
		goto f
	}
	K = g + 1
	L = *(*int32)(unsafe.Add(a, uint32(K*384)+uint32(_consts[138])))
	if L != -1 {
		goto t
	}
u:
	s = d
v:
	if s != 23 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+140))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto x
	}
	t = X
a:
	N = t
y:
	Z = m.G0
	m.G0 = Z + 32
	return N
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = 24
	goto v
g:
	o = 0
	goto k
i:
	n = j
	goto j
l:
	G = b
	q = b
	goto q
m:
	E = p
	goto n
o:
	F = p
	goto p
r:
	H = o
	goto s
t:
	if d == 24 {
		w = L
		f = f + 384
		g = K
		goto e
	}
	goto u
w:
	if s != 2 {
		t = l1
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = U
	goto y
x:
	return 0
}
func Fn23027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, c, e, f, g, h, i, j, k int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = Fn25472(m, 20)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn23509(m, l0, l1, 0, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23892348
	m.G0 = b + 16
	return l0
a:
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = Fn23032(m, c, b+12, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn23509(m, l0, l1, g, l3)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	goto c
}
func Fn23035(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, s, b, t, l, c, n, d, e, o, f, u, p, g, v, q int32
	var i, r, h, j, w, x int32
	var y int64
	k = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	t = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(t)
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23892412
	l = l0 + 12
	c = 0
a:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))))
	*(*uint16)(unsafe.Add(a, uint32(l+c))) = uint16(n)
	if n != 0 {
		c = c + 2
		goto a
	}
	d = l
	e = b + 28
	o = 6
b:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(f) <= 127 {
		goto c
	}
d:
	p = 0
e:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if uint32(g) <= 127 {
		goto f
	}
g:
	q = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(q)
	i = 2
	r = o - i
	if i < r {
		d = d + 4
		e = e + i
		o = r
		goto b
	}
	h = b + 20
	j = b + 28
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	if j == 0 {
		goto i
	}
	w = Fn28022(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
j:
	y = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn23507(m, l0, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto k
	}
	m.G0 = b + 32
	return l0
c:
	u = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&8188)+uint32(_consts[140])))
	if int32(uint32(u)>>(uint(f)%32))&1 != 0 {
		p = f
		goto e
	}
	goto d
f:
	v = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[140])))
	if int32(uint32(v)>>(uint(g)%32))&1 != 0 {
		q = g
		goto h
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	goto j
k:
	return 0
}
func Fn23145(m *base.Module, l0 int32, l1 int32) {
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
	Fn23113(m, l0, b+12)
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
func Fn23148(m *base.Module, l0 int32, l1 int32) {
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
	Fn23113(m, l0, b+12)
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
func Fn23160(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, c, h, i, j, d, k, e, f, l int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+728)))
	if h == 0 {
		goto b
	}
c:
	j = Fn26544(m, l1, 2000000000)
	a = m.M
	d = Fn26543(m, 0, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d < k {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+732)) = l1
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+728)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn23113(m, l0, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
a:
	m.G0 = b + 16
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+732))
	if l1 == i {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	goto e
f:
	return
}
func Fn23163(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, d, i, j, e, k, c, f, g, l, n, o int32
	_ = n
	h = m.G0
	b = h - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if d != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23894406
	j = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	e = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if e == 0 {
		goto c
	}
	c = Fn26959(m, e)
	a = m.M
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if c <= 1023 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	g = f | -32
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
g:
	m.G0 = b + 16
	return
h:
	n = Fn26707(m, l0, d+380)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto i
	}
	goto g
a:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+384)))
	if i&1 == 0 {
		goto h
	}
	goto b
c:
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(k)
	goto f
d:
	g = f&31 | c<<5
	goto e
i:
	return
}
func Fn23182(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p int32
	_ = o
	c = m.G0
	b = c + -64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < d {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+156))
	h = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn23886(m, b, l1, h, 0, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+284))
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, l0, b, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26714(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
a:
	return
}
func Fn23183(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, d, g int32
	e = m.G0
	c = e - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l1 == f {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d < 0 {
		goto b
	}
	if d <= l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn23113(m, l0, c+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	return
c:
	return
}
func Fn23184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, d, g int32
	e = m.G0
	c = e - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l1 == f {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if d < 0 {
		goto b
	}
	if l1 <= d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn23113(m, l0, c+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	return
c:
	return
}
func Fn23186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, d, g int32
	e = m.G0
	c = e - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if l1 == f {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d < 0 {
		goto b
	}
	if l1 <= d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn23113(m, l0, c+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	return
c:
	return
}
func Fn23261(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	var k float64
	var l int64
	_ = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch e - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	case 4:
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 27
	return
b:
	c = Fn23600(m, l1, b)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
e:
	l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Fn23613(m, l1, l)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn23631(m, l1, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return
c:
	k = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Fn23633(m, l1, k)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn23638(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return
}
func Fn23281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, c, b, g, d, h, i, j, k, l, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if c < 0 {
		goto b
	}
	b = c >> 5
c:
	switch b {
	case 0:
		e = b
		goto d
	case 1:
		goto e
	default:
	}
	k = Fn23282(m, l0, l1, l2, 0, b, l3, l4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = k
d:
	return e
e:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if c&2 != 0 {
		goto f
	}
	d = g
g:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	i = Fn23279(m, l0, l1, h, l3, l4)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return i
b:
	b = f
	goto c
f:
	d = l2 + 6
	goto g
a:
	return 0
}
func Fn23289(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn23308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g int32
	_ = f
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23897888
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	if l1 == b {
		goto a
	}
	if 0 < d {
		goto a
	}
	c = Fn25472(m, 20)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if c != 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
a:
	return l0
b:
	return 0
d:
	f = Fn27087(m, c, l0+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn23328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var b, g, c, d, h, i, e, a int32
	b = 0
	g = *(*int32)(unsafe.Add(f, uint32(l2)))
	if b < g {
		a = b
		goto a
	}
	c = l1 & 3
	d = *(*int32)(unsafe.Add(f, uint32(l0)+244))
	if l1 < d {
		goto c
	}
	if c != 0 {
		goto c
	}
	h = base.I32_rem_s(l1, int32(400))
	i = base.I32_rem_s(l1, int32(100))
	if i != 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	a = 365
a:
	return a
b:
	a = 366
	goto a
c:
	e = 365
	if c != 0 {
		a = e
		goto a
	}
	if d <= l1 {
		a = e
		goto a
	}
	goto b
	goto b
}
func Fn23330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var b, c, f, g, d, a, h int32
	b = l2 & 3
	c = *(*int32)(unsafe.Add(e, uint32(l0)+244))
	if l2 < c {
		goto c
	}
	if b != 0 {
		goto c
	}
	f = base.I32_rem_s(l2, int32(400))
	g = base.I32_rem_s(l2, int32(100))
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	a = 23898372
b:
	h = int32(*(*int8)(unsafe.Add(e, uint32(a+l1))))
	return h
a:
	a = 23898360
	goto b
c:
	d = 23898372
	if b != 0 {
		a = d
		goto b
	}
	if c <= l2 {
		a = d
		goto b
	}
	goto a
	goto a
}
func Fn23351(m *base.Module, l0 float64, l1 int32) int32 {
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
				D = Fn25788(m, r, 719162, b+12)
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
func Fn23421(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	i := m.M
	var b, a, c, f, d, g, e, h int64
	if uint32(l1-1601) <= 4294966994 {
		b = base.I64_extend_i32_s(l1)
		a = b*11 + 3
		c = 30
		if 0 <= a {
			f = base.I64_div_s(a, c)
			e = f
		} else {
			d = 1
			g = base.I64_div_s(a+d, c)
			e = g - d
		}
		return b*354 + e - 354
	}
	h = int64(*(*int8)(unsafe.Add(i, uint32(l1)+uint32(_consts[141]))))
	return h + base.I64_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(l1-1300), float64(354.3672)), float64(460322.05)), float64(0.5)))
}
func Fn23469(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h, i, j, k, l, n, o int32
	_, _ = i, k
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23904516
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
	i = Fn26020(m, b+72)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn26020(m, b+4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn24939(m, b)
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
func Fn23504(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, c, j int32
	b = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	if b == -1 {
		return 9357320
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(d)+52))
		if e != 0 {
			f = e
		} else {
			f = 9357320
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
			i = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[142])))
			c = i + h
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[143])))
	return j
}
func Fn23614(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn23656(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	_, _, _ = e, g, j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23910780
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+360)))
	if b != 0 {
		goto b
	}
c:
	e = Fn23502(m, l0+336)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 23912744
	g = Fn26714(m, l0+244)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 23913264
	Fn23811(m, l0+224)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26714(m, l0+28)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return l0
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	Fn25474(m, c)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto c
	}
a:
	return 0
}
func Fn23657(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	_, _, _ = e, g, j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23910780
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+360)))
	if b != 0 {
		goto b
	}
c:
	e = Fn23502(m, l0+336)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 23912744
	g = Fn26714(m, l0+244)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 23913264
	Fn23811(m, l0+224)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn26714(m, l0+28)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn28045(m, l0)
	a = m.M
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	Fn25474(m, c)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto c
	}
a:
	return
}
func Fn23675(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h, i, j, k int32
	var c int64
	_ = j
	d = m.G0
	a = d - 112
	m.G0 = a
	c = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn23669(m, a+24, a+8, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn23670(m, l0, a+24, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+60)))
	if g != 0 {
		goto c
	}
b:
	j = Fn23438(m, a+36)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 112
		return
	}
a:
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(a)+52))
	Fn25474(m, h)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn23795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, W, x, d, e, k, X, y, Y, z, A, B, Z, C, D int32
	var aa, E, ab, F, l, n, G, o, p, ac, ad, ae, af, i, H, I int32
	var q, J, f, g, r, ag, K, ah, L, N, O, ai, P, Q, aj, R int32
	var ak, S, s, t, T, u, v, al, am, an, ao, j, U, V, w, ap int32
	var aq, ar, as, h int32
	c = 0
	b = Fn12170(m, l1, 23912696, 23912852, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	if b == 0 {
		h = c
		goto a
	}
	x = 4
	d = l0 + x
	e = b + x
	k = *(*int32)(unsafe.Add(a, uint32(d)+128))
	X = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if k != X {
		goto b
	}
	if k <= 0 {
		q = 1
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+124))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if z != 0 {
		goto g
	}
	A = b + 8
h:
	B = *(*int32)(unsafe.Add(a, uint32(d)+124))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C != 0 {
		goto i
	}
	D = l0 + 8
j:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if z != 0 {
		goto k
	}
	E = b + 88
l:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if C != 0 {
		goto m
	}
	F = l0 + 88
n:
	l = F + B
	n = E + y
	G = k
	o = y<<1 + A
	p = B<<1 + D
o:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if ac != ad {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ae != af {
		goto b
	}
	i = 1
	H = 2
	I = G - i
	if I != 0 {
		l = l + i
		n = n + i
		G = I
		o = o + H
		p = p + H
		goto o
	}
	q = i
d:
	if q == 0 {
		h = c
		goto a
	}
	J = 136
	f = l0 + J
	g = b + J
	r = *(*int32)(unsafe.Add(a, uint32(f)+128))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if r != ag {
		goto c
	}
	if r <= 0 {
		w = 1
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+124))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if L != 0 {
		goto p
	}
	N = b + 140
q:
	O = *(*int32)(unsafe.Add(a, uint32(f)+124))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if P != 0 {
		goto r
	}
	Q = l0 + 140
s:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if L != 0 {
		goto t
	}
	R = b + 220
u:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if P != 0 {
		goto v
	}
	S = l0 + 220
w:
	s = S + O
	t = R + K
	T = r
	u = K<<1 + N
	v = O<<1 + Q
x:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if al != am {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if an != ao {
		goto c
	}
	j = 1
	U = 2
	V = T - j
	if V != 0 {
		s = s + j
		t = t + j
		T = V
		u = u + U
		v = v + U
		goto x
	}
	w = j
e:
	if w == 0 {
		h = c
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	if ap != aq {
		h = c
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+269)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+269)))
	h = base.B2i32(ar == as)
a:
	return h
f:
	return 0
b:
	q = 0
	goto d
g:
	A = Y
	goto h
i:
	D = Z
	goto j
k:
	E = aa
	goto l
m:
	F = ab
	goto n
c:
	w = 0
	goto e
p:
	N = ah
	goto q
r:
	Q = ai
	goto s
t:
	R = aj
	goto u
v:
	S = ak
	goto w
}
func Fn23807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return l0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = Fn25472(m, 88)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto d
a:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn23954(m, c, i, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23847(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, c, i, j, b, d, k, f, l, n, o, g, p, q, r int32
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch j {
	case 0, 3:
		goto e
	case 1, 4:
		goto f
	case 2:
		f = e
		goto c
	case 5, 6:
		goto g
	case 7, 8:
		goto h
	default:
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	g = l0 + 264
	Fn23887(m, i, 1, f, l, n, o, 0, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	q = Fn23562(m, g, l0+8, c+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.G0 = c + 16
	return q
c:
	goto i
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+b))))
	f = k
	goto c
h:
	if 4 <= uint32(b) {
		goto a
	}
	d = 23914464
	goto b
g:
	if 4 <= uint32(b) {
		goto a
	}
	d = 23914460
	goto b
f:
	if 4 <= uint32(b) {
		goto a
	}
	d = 23914456
	goto b
e:
	if 4 <= uint32(b) {
		goto a
	}
	d = 23914452
	goto b
d:
	return 0
}
func Fn23848(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, c, i, j, b, d, k, f, l, n, o, g, p, q, r int32
	e = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	switch j {
	case 0, 3:
		goto e
	case 1, 4:
		goto f
	case 2:
		f = e
		goto c
	case 5, 6:
		goto g
	case 7, 8:
		goto h
	default:
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	g = l0 + 260
	Fn23887(m, i, 1, f, l, n, o, 0, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	q = Fn23562(m, g, l0+4, c+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.G0 = c + 16
	return q
c:
	goto i
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+b))))
	f = k
	goto c
h:
	if 4 <= uint32(b) {
		goto a
	}
	d = 23914464
	goto b
g:
	if 4 <= uint32(b) {
		goto a
	}
	d = 23914460
	goto b
f:
	if 4 <= uint32(b) {
		goto a
	}
	d = 23914456
	goto b
e:
	if 4 <= uint32(b) {
		goto a
	}
	d = 23914452
	goto b
d:
	return 0
}
func Fn23864(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_, _, _, _, _, _, _, _ = b, d, f, h, j, l, o, q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23914156
	b = Fn23778(m, l0+144)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn23778(m, l0+124)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn23778(m, l0+104)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn23778(m, l0+84)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn23778(m, l0 - -64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn23778(m, l0+44)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn23778(m, l0+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn23778(m, l0+4)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
a:
	return 0
}
func Fn23865(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s int32
	_, _, _, _, _, _, _, _ = b, d, f, h, j, l, o, q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23914156
	b = Fn23778(m, l0+144)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn23778(m, l0+124)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn23778(m, l0+104)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn23778(m, l0+84)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn23778(m, l0 - -64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn23778(m, l0+44)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn23778(m, l0+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn23778(m, l0+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn24939(m, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
}
func Fn23888(m *base.Module, l0 int32, l1 int32) int32 {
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
	a = 23914464
	goto b
f:
	if 4 <= uint32(l1) {
		goto a
	}
	a = 23914460
	goto b
e:
	if 4 <= uint32(l1) {
		goto a
	}
	a = 23914456
	goto b
d:
	if 4 <= uint32(l1) {
		goto a
	}
	a = 23914452
	goto b
}
func Fn24005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, b, f, g, h, i, j, d, k, l, n, o, p, q, r int32
	var s, t int32
	_, _ = o, s
	e = m.G0
	c = e - 48
	m.G0 = c
	b = Fn12170(m, l1, 24042984, 24043204, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+40))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = Fn25592(m, c+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+48))
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn23987(m, d, i, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn25590(m, d)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = c + 48
		return q
	}
a:
	return 0
}
func Fn24016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, c, k, l, n, d, o, b, e, p, q, r, f int32
	var s int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+28))
	c = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+32))
	d = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != d {
		goto d
	}
b:
	s = m.G0
	m.G0 = s + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	b = c
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	m.T0[q].(func(*base.Module, int32, int32))(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = b + 4
	if f != d {
		b = f
		goto e
	}
	goto b
	goto b
}
func Fn24079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, d, g, h, i, j, k int32
	_ = j
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23919564
	b = Fn26027(m, 13)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	c = l0 + 4
	d = l1 + 196
	g = Fn26619(m, b, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	j = Fn26720(m, c, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23919876
	return l0
a:
	return 0
c:
	Fn26696(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, d, g, h, i, j, k int32
	_ = j
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23919564
	b = Fn26027(m, 14)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	c = l0 + 4
	d = l1 + 772
	g = Fn26619(m, b, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	j = Fn26720(m, c, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23919920
	return l0
a:
	return 0
c:
	Fn26696(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24104(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	_, _, _, _ = f, h, j, l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = 0
	if b != 0 {
		goto b
	}
c:
	p = Fn2557(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return p
b:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1488)))
	if c != 0 {
		goto d
	}
e:
	f = Fn23650(m, b+1016)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn26020(m, b+948)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn23650(m, b+472)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn23650(m, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn24939(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+1480))
	Fn25474(m, d)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto e
	}
a:
	return 0
}
func Fn24175(m *base.Module, l0 float64) int64 {
	var b, a, c float64
	var d int32
	var e, f, g int64
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l0)&9223372036854775807) {
		g = 0
	} else {
		b = float64(-1.8014398509481984e+16)
		if base.F64_lt(l0, b) != 0 {
			a = b
		} else {
			if base.F64_gt(l0, float64(1.8014398509481984e+16)) == 0 {
				a = l0
			} else {
				a = float64(1.8014398509481984e+16)
			}
		}
		d = base.F64_lt(a, float64(0))
		if d != 0 {
			c = base.F64_neg(a)
		} else {
			c = a
		}
		e = base.I64_trunc_sat_f64_s(base.F64_floor(c))
		if d != 0 {
			f = 0 - e
		} else {
			f = e
		}
		g = f
	}
	return g
}
func Fn24292(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o, p, q int32
	_, _, _ = h, j, l
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23929404
	b = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if b != 0 {
		goto c
	}
d:
	h = Fn24302(m, l0+224)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn25669(m, l0+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn25590(m, l0+76)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn23265(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = m.G0
	m.G0 = q + 32
	return o
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	return 0
}
func Fn24309(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, b, i, j, k, l, n int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23929628
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto f
	}
g:
	n = m.G0
	m.G0 = n + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[g].(func(*base.Module, int32))(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto e
	}
a:
	return 0
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i != 0 {
		goto h
	}
b:
	Fn24939(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24328(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23929704
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto f
	}
a:
	Fn24939(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = m.G0
	m.G0 = n + 32
	return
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
b:
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn24331(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23929720
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto f
	}
a:
	Fn24939(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = m.G0
	m.G0 = n + 32
	return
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
b:
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn24354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	b = d & -61441
	switch l1 + 1 {
	case 0:
		goto c
	case 1, 2, 3, 4, 16:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b | l2&61440
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b | l1<<12
	return
}
func Fn24442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn24443(m, l0, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = l0 + 264
	Fn27045(m, h, l1, l2, d, e)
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
	k = Fn26597(m, j+84, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn26694(m, b, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn24447(m, l0, b, c, l3, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26714(m, b)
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
	i = Fn24447(m, l0, l2, e, l3, e)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		f = i
		goto e
	}
a:
	return 0
}
func Fn24456(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j, k, l, n, o int32
	_, _, _ = h, j, l
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23934772
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b != 0 {
		goto c
	}
d:
	h = Fn27098(m, l0+472)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn27089(m, l0+452)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn26607(m, l0+44)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = m.G0
	m.G0 = o + 32
	return l0
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[f].(func(*base.Module, int32))(m, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto d
	}
a:
	return 0
}
func Fn24471(m *base.Module, l0 int32, l1 int64) int64 {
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
func Fn24539(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n, o int32
	_ = l
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23935624
	b = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if c != 0 {
		goto f
	}
a:
	l = Fn26714(m, l0+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = m.G0
	m.G0 = o + 32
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
b:
	return 0
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn24562(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, g, h, i, j, k, d, l, n int32
	e = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < c {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f <= b {
		goto b
	}
	d = b
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(e)
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 1
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c - 1
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+24))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	if i == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = k
	goto c
e:
	return
}
func Fn24568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, d, h, e, i int32
	var j int64
	_ = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23933168
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23936248
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = j
	f = Fn25595(m, l0+20, l1+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i + 1
	return l0
}
func Fn24710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	G = Fn26940(m, n+l1<<1, t-l1, p, v, w, c+8, c+4, c+12)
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
func Fn24816(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, b, j, e, k, d, f, g, l, n, o, p, q, r, s int32
	var h int32
	_ = o
	i = m.G0
	c = i - 80
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	r = Fn25398(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
c:
	m.G0 = c + 80
	return h
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23941184
	b = c + 16
	j = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		goto d
	}
	d = Fn26959(m, e)
	a = m.M
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if d <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	g = f | -32
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 1
g:
	l = Fn24764(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn26714(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	h = l
	goto c
d:
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	goto g
e:
	g = f&31 | d<<5
	goto f
a:
	return 0
}
func Fn24818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, c, d, i, j, k, l, e, n, o, p, q, r int32
	var s int32
	_, _ = p, r
	f = m.G0
	b = f - 128
	m.G0 = b
	g = Fn24879(m, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
d:
	m.G0 = b + 128
	return l3
a:
	return 0
c:
	c = b - -64
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	if c == d {
		goto e
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 32
f:
	k = Fn24880(m, l1, l2, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto g
	}
b:
	r = Fn26714(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(i)
	goto f
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, b, l0+112, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24903(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, f, d, g, h, i, j, k int32
	_, _ = h, j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23941960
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
	h = Fn24882(m, l0+56)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn25590(m, l0+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return l0
b:
	Fn26834(m, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		goto c
	}
a:
	return 0
d:
	Fn26438(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto e
f:
	Fn26438(m, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto g
}
func Fn24924(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, i, c, e, j, k, f, l, n, g, o int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23942120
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
	return l0
b:
	Fn25474(m, d)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto c
	}
a:
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < i {
		goto f
	}
	g = b
g:
	Fn25474(m, g)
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
	Fn25474(m, j)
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
func Fn24925(m *base.Module, l0 int32) {
	a := m.M
	var d, h, b, i, c, e, j, k, f, l, n, g, o, p int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23942120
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
	Fn24939(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return
b:
	Fn25474(m, d)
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
	Fn25474(m, g)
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
	Fn25474(m, j)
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
func Fn24967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, b, e, f, c, g int32
	_ = e
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23942868
	e = Fn26707(m, l0+4, l1)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23943028
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn24968(m, l0, l4, l5, b+12)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 16
		return l0
	}
a:
	return 0
}
func Fn25029(m *base.Module, l0 int32) int32 {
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
func Fn25040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = 9357320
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
func Fn25077(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, e, f, g, h, b, i int32
	if l0 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < d {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 <= l1 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	b = c
d:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967295
a:
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+3120))
	Fn25073(m, f, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = h
	goto d
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l1 <= e {
		goto e
	}
	goto c
f:
	return
}
func Fn25084(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, d, e, a, f, b int32
	if l1 <= 0 {
		return -1
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)))
	d = 1
	e = g + l1<<(uint(d)%32)
	a = int32(*(*uint16)(unsafe.Add(c, uint32(e-2))))
	if l1 == d {
		b = a
	} else {
		if a&64512 != 56320 {
			b = a
		} else {
			f = int32(*(*uint16)(unsafe.Add(c, uint32(e-4))))
			if f&64512 != 55296 {
				b = a
			} else {
				b = a + f<<10 - 56613888
			}
		}
	}
	return b
}
func Fn25089(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn25101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn25116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, e, h, i, f, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if b == g {
		*(*int32)(unsafe.Add(a, uint32(l1))) = -1
		return 192
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	d = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = b + d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 4
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(c)>>(uint(f)%32))&4094))))
	k = *(*int32)(unsafe.Add(a, uint32(h+j<<(uint(f)%32)+c&31<<(uint(d)%32))))
	return k
}
func Fn25142(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var w, i, l, a, f, x, j, g, d, n, o, y, k, e, p, q int32
	var z, r, s, A, h, b, t, u, v int32
	if l1 <= 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(c, uint32(l0)+380))
	i = w
	l = l1 + 1
e:
	if i <= 0 {
		goto c
	}
	a = i - 1
	*(*int32)(unsafe.Add(c, uint32(l0)+380)) = a
	f = *(*int32)(unsafe.Add(c, uint32(l0)+376))
	x = int32(*(*int8)(unsafe.Add(c, uint32(f+a))))
	if x <= -65 {
		goto f
	}
	t = a
g:
	u = 1
	v = l - u
	if u < v {
		i = t
		l = v
		goto e
	}
c:
	return
f:
	if a <= 0 {
		b = a
		goto a
	}
	j = int32(*(*int8)(unsafe.Add(c, uint32(f+a))))
	if -65 < j {
		b = a
		goto a
	}
	g = a - 1
	d = int32(*(*uint8)(unsafe.Add(c, uint32(f+g))))
	if uint32((d+62)&255) <= 50 {
		goto h
	}
	if g <= 0 {
		b = a
		goto a
	}
	if -65 < base.I32_extend8_s(d) {
		b = a
		goto a
	}
	k = a - 2
	e = int32(*(*uint8)(unsafe.Add(c, uint32(f+k))))
	if uint32((e+32)&255) <= 20 {
		goto i
	}
	if k <= 0 {
		b = a
		goto a
	}
	if -65 < base.I32_extend8_s(e) {
		b = a
		goto a
	}
	p = a - 3
	q = int32(*(*uint8)(unsafe.Add(c, uint32(f+p))))
	if 4 < uint32((q+16)&255) {
		b = a
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(e)>>4))+uint32(_consts[144]))))
	if int32(uint32(z)>>(uint(q&7)%32))&1 != 0 {
		h = p
		goto b
	}
	b = a
a:
	*(*int32)(unsafe.Add(c, uint32(l0)+380)) = b
	t = b
	goto g
b:
	b = h
	goto a
h:
	if uint32(d) < 224 {
		h = g
		goto b
	}
	if uint32(d) <= 239 {
		goto j
	}
	n = int32(uint32(j&240)>>4) + 24330649
	o = d & 7
k:
	y = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if int32(uint32(y)>>(uint(o)%32))&1 != 0 {
		h = g
		goto b
	}
	b = a
	goto a
j:
	n = d&15 + 9211293
	o = int32(uint32(j&224) >> 5)
	goto k
d:
	A = int32(*(*uint8)(unsafe.Add(c, uint32(r))))
	if int32(uint32(A)>>(uint(s)%32))&1 == 0 {
		b = a
		goto a
	}
	h = k
	goto b
l:
	r = int32(uint32(d)>>4) + 24330649
	s = e & 7
	goto d
i:
	if 239 < uint32(e) {
		goto l
	}
	r = e&15 + 9211293
	s = int32(uint32(d) >> 5)
	goto d
}
func Fn25184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, b, j, k, l, n, o int32
	c = m.G0
	m.G0 = c - 32
	d = m.G0
	if d < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn27072(m, e, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g <= 0 {
		goto c
	}
d:
	o = m.G0
	m.G0 = o + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if k < b {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25474(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = b
	goto f
}
func Fn25197(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, i, j int32
	_ = f
	b = Fn25472(m, 84)
	a = m.M
	d = m.ExcPending
	if d != 0 {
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
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23945708
	*(*int32)(unsafe.Add(a, uint32(b))) = 23945660
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24309316
	c = 8
	f = Fn26720(m, b+c, l0+c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+76)))
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(j)
	goto c
}
func Fn25232(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h, i, j, k int32
	var l int64
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	b = Fn25472(m, 20)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	k = m.G0
	m.G0 = k + 32
	return b
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23946076
	*(*int32)(unsafe.Add(a, uint32(b))) = 23946024
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	l = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = l
	goto d
}
func Fn25243(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23946212
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23946164
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto c
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto e
	}
a:
	l = m.G0
	m.G0 = l + 32
	return l0
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.T0[g].(func(*base.Module, int32))(m, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto d
	}
f:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	goto a
	goto a
}
func Fn25244(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, d, b, g, h, i, c, j, k, l, n int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23946212
	d = l0 - 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 23946164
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
func Fn25245(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, c, i, j, k, l, n int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23946212
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23946164
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto f
	}
a:
	Fn24939(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = m.G0
	m.G0 = n + 32
	return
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
b:
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.T0[j].(func(*base.Module, int32))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn25248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, d, o, p, q, r int32
	var s int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, l1, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l2+l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = m.G0
	m.G0 = s + 32
	return q - l2
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn25249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, k, l, n, d, o, p, q, r int32
	var s int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, l1, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, l1, l2, l2+l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = m.G0
	m.G0 = s + 32
	return q - l2
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn25294(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, e, j, b, k, f, l, d, g, h, n, o, p, q, r int32
	_ = p
	i = m.G0
	c = i - 80
	m.G0 = c
	e = Fn25472(m, 76)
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23946972
	b = c + 16
	k = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f == 0 {
		goto d
	}
	d = Fn26959(m, f)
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
	n = Fn25360(m, e, b, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26714(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n))) = 23947000
	goto c
d:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	goto g
e:
	h = g&31 | d<<5
	goto f
}
func Fn25317(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, i, j, c, k, l, n, o, p, q int32
	_ = f
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23948024
	f = Fn26714(m, l0+84)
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
	o = Fn25361(m, l0)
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
a:
	return 0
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
func Fn25318(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, b, h, i, j, c, k, l, n, o, p, q, r int32
	_ = f
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23948024
	f = Fn26714(m, l0+84)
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
	o = Fn25361(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn24939(m, o)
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
func Fn25324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, e, j, b, k, f, l, d, g, h, n, o, p, q, r int32
	_ = p
	i = m.G0
	c = i - 80
	m.G0 = c
	e = Fn25472(m, 76)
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23948144
	b = c + 16
	k = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f == 0 {
		goto d
	}
	d = Fn26959(m, f)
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
	n = Fn25360(m, e, b, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26714(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n))) = 23948200
	goto c
d:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	goto g
e:
	h = g&31 | d<<5
	goto f
}
func Fn25326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, c, l, n, o int32
	_ = n
	d = m.G0
	b = d + -64
	m.G0 = b
	e = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.T0[i].(func(*base.Module, int32, int32, int32, int32))(m, l1, f, g, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l + (c - k)
	n = Fn26714(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b - -64
		return
	}
a:
	return
}
func Fn25383(m *base.Module) int32 {
	a := m.M
	var f, b, g, c, h, i, j, d, k, l, e, n int32
	f = m.G0
	b = f - 16
	m.G0 = b
	Fn26561(m, 25707988)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = *(*int32)(unsafe.Add(a, _consts[145]))
	if c != 0 {
		goto b
	}
	h = Fn25376(m, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		e = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	d = j
d:
	k = *(*int32)(unsafe.Add(a, uint32(d)+140))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	e = l
c:
	n = *(*int32)(unsafe.Add(a, _consts[146]))
	Fn27846(m, n)
	a = m.M
	m.G0 = b + 16
	return e
a:
	return 0
b:
	d = c
	goto d
}
func Fn25419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, f, b, e, g, h, i, j, c int32
	d = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	if base.B2i32(l1 <= l4)&base.B2i32(d < l1) == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn25469(m, g, l1, l2, l5, b+12)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j <= 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4
	c = l3
a:
	m.G0 = b + 16
	return c
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	c = e
	goto a
c:
	return 0
}
func Fn25440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, i, j, b, c, d, e, f, g, k int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	b = h + l1<<3
	c = l1 - 1
	for {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		e = 1
		f = c + e
		g = d >> 31
		k = int32(*(*int8)(unsafe.Add(a, uint32(j+(d^g-g)+l2+e))))
		if base.I32_extend8_s(l3) == k {
			b = b + 8
			c = f
			continue
		}
		break
		break
	}
	return f
}
func Fn25465(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, a, g, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if c <= 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = c - 1
b:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a+f))))
	if l1&255 != g {
		goto c
	}
	e = a
d:
	return e
a:
	return -1
c:
	d = 1
	if 2 <= a+d {
		a = a - d
		goto b
	}
	e = -1
	goto d
}
func Fn25471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	D = Fn25463(m, l0, l2+C+1, 0, l3)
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
	B = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d)>>3)&8188)+uint32(_consts[140])))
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
	H = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&8188)+uint32(_consts[140])))
	if int32(uint32(H)>>(uint(e)%32))&1 != 0 {
		p = e
		goto w
	}
	goto v
p:
	I = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&8188)+uint32(_consts[140])))
	if int32(uint32(I)>>(uint(h)%32))&1 != 0 {
		v = h
		goto r
	}
	goto q
s:
	J = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&8188)+uint32(_consts[140])))
	if int32(uint32(J)>>(uint(i)%32))&1 != 0 {
		w = i
		goto t
	}
	goto d
	goto d
}
func Fn25540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, g, c, h, i, j, k, l, f, n, o, p, q, r, s int32
	var d int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = Fn28015(m, g, h)
	a = m.M
	if i != 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = Fn28015(m, j, k)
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
	q = Fn28015(m, o, p)
	a = m.M
	if q != 0 {
		d = e
		goto a
	}
	goto b
	goto b
}
func Fn25595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, b, c, f, g int32
	var h, i, j, k int64
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23952332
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
	Fn25581(m, b, c)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
	return 0
}
func Fn25597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, c, f, g int32
	var h, i, j, k int64
	if l0 == l1 {
		goto a
	}
	b = l0 + 4
	Fn25588(m, b)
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
	Fn25581(m, b, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	return
}
func Fn25632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c <= 0 {
		goto d
	}
	if l1 == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h != 0 {
		goto e
	}
c:
	Fn24939(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if l1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
f:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d != 0 {
		goto h
	}
i:
	Fn24939(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto g
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, e)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto i
	}
a:
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn25474(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, p, d, e, f, g, b, q, h, r, i, j int32
	var s, t, u, v int32
	_, _ = s, u
	k = m.G0
	c = k + -64
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if l == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch o {
	case 0:
		f = 9357320
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c - -64
	return l1
e:
	Fn26696(m, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto c
	}
a:
	return 0
d:
	b = Fn26705(m, c, g, -1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if i < h {
		goto h
	}
	j = i >> 5
i:
	s = Fn26753(m, l1, b, h, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26714(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
b:
	g = f
	goto d
f:
	f = l0 + 19
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if d != 0 {
		goto j
	}
	e = 9357320
k:
	g = e
	goto d
j:
	e = d
	goto k
h:
	j = r
	goto i
}
func Fn25684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn26716(m, b+16, b)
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
	n = Fn26714(m, b+16)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = base.B2i32(k != 0)
		goto c
	}
a:
	return 0
}
func Fn25751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < d {
		goto a
	}
	b = l0 + 44
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 2 {
		goto c
	}
	f = Fn26563(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	Fn25749(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i
	Fn26564(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	return base.B2i32(k <= 0)
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto a
b:
	return 0
}
func Fn25820(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, c, k, l, n, o, p, q int32
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24039824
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
	o = Fn25794(m, l0)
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
	Fn26438(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn26834(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn24939(m, b)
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
func Fn25923(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, c, g, h, i, j, k, d, l int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto b
	}
	if l2 == 0 {
		goto a
	}
	b = l2
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < g {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if h != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25923(m, l0, l1, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		b = d
		goto c
	}
a:
	l = m.G0
	m.G0 = l + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn27071(m, l1, b, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
e:
	return
}
func Fn25932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, c, b, f, g, h, i, j, d, k, l int32
	_ = g
	e = m.G0
	c = 112
	b = e - c
	m.G0 = b
	base.MemoryFill(m, b, int32(0), c)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = Fn26859(m, f, l2, b, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24042648
	if b != 0 {
		goto c
	}
	d = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k <= 0 {
		goto e
	}
b:
	m.G0 = b + 112
	return
a:
	return
c:
	i = Fn26835(m, 0, b, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
	goto d
e:
	Fn26834(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25940(m *base.Module, l0 int32) {
	a := m.M
	var g, n, B, o, b, C, p, h, D, q, c, i, r, E, j, s int32
	var t, u, k, v, d, F, w, x, e, l, y, z, A, f, G, H int32
	_ = G
	g = 0
	n = 47
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if o < g {
		goto b
	}
	b = o >> 5
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if p&2 != 0 {
		goto d
	}
	h = C
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = base.I32_extend16_s(p)
	if q < 0 {
		goto f
	}
	c = q >> 5
g:
	if g < c {
		goto h
	}
	i = c
i:
	r = 0
	E = m.G0
	j = E - 16
	m.G0 = j
	*(*uint16)(unsafe.Add(a, uint32(j)+14)) = uint16(n)
	s = c - i
	if b < s {
		goto j
	}
	t = s
k:
	u = 0
	if u <= b {
		goto l
	}
	k = u
m:
	if k <= 0 {
		e = r
		goto a
	}
	v = k << 1
	d = h + i<<1
n:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if n == F {
		goto o
	}
	w = 2
	x = v - w
	if x != 0 {
		v = x
		d = d + w
		goto n
	}
	e = r
a:
	m.G0 = j + 16
	if e != 0 {
		goto p
	}
	l = -1
q:
	if 0 <= l {
		goto r
	}
s:
	return
b:
	b = B
	goto c
d:
	h = l0 + 6
	goto e
f:
	c = D
	goto g
h:
	i = g
	goto i
j:
	t = b
	goto k
l:
	k = t
	goto m
o:
	e = d
	goto a
p:
	l = (e - h) >> 1
	goto q
r:
	y = l + 1
	if y == 2147483647 {
		goto t
	}
	f = 0
	G = Fn26711(m, l0, f, y, f, f, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto u
	}
	goto s
t:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if z&1 != 0 {
		goto v
	}
	A = z & 30
w:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(A)
	return
v:
	A = 2
	goto w
u:
	return
}
func Fn26028(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, b, c, i, j, k, d int32
	_ = f
	e = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if e != 0 {
		goto c
	}
d:
	b = -100
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	if c != 0 {
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = 0
	d = b + 4
	if d != 0 {
		b = d
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = 0
	return 1
c:
	f = Fn26607(m, 25708920)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		h = 0
		*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(h)
		goto d
	}
b:
	return 0
f:
	i = Fn26607(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	Fn24939(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn26057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b int32
	c = 0
	if l0 == l1 {
		return 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 4
	f = *(*int32)(unsafe.Add(a, uint32(e-d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h-d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g != j {
		b = c
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		if k != l {
			b = c
		} else {
			n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
			o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
			if n != o {
				b = c
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
				if p != q {
					b = c
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
					s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
					b = base.B2i32(r == s)
				}
			}
		}
	}
	return b
}
func Fn26058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, i, j, k, l, c, n, o, d, p, e, q int32
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto b
	}
	e = l1
c:
	q = m.G0
	m.G0 = q + 32
	return e
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, b, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, k-1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
		e = d
		goto c
	}
d:
	return 0
}
func Fn26065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn25473(m, e, l3)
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
	f = Fn25472(m, l3)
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
func Fn26204(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, f, b, k, l, c, g, n, o, d, e, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = int32(*(*int8)(unsafe.Add(a, uint32(j)+69)))
	if f == 2 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
		if k == 1 {
			e = 0
		} else {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
			if l == 12 {
				e = 9
			} else {
				c = 2
				g = *(*int32)(unsafe.Add(a, uint32(b)+12))
				n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+70)))
				if n != c {
					d = c
				} else {
					o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+71)))
					if o != 2 {
						d = c
					} else {
						d = 1
					}
				}
				e = d
			}
		}
		h = e
	} else {
		h = f
	}
	return h
}
func Fn26222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, i, j, k, l, a int32
	c = 0
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l3))))
	if uint32(d) < 20 {
		a = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+4)))
		if e != 0 {
			a = c
		} else {
			f = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+5)))
			if f != 0 {
				a = c
			} else {
				g = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+6)))
				if g != 2 {
					a = c
				} else {
					h = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+8)))
					if h != 99 {
						a = c
					} else {
						i = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+9)))
						if i != 110 {
							a = c
						} else {
							j = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+10)))
							if j != 118 {
								a = c
							} else {
								k = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+11)))
								if k != 116 {
									a = c
								} else {
									l = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+12)))
									a = base.B2i32(l == 6)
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
func Fn26249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn26268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, d, e, b, f, i, g, j int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h <= c {
		goto a
	}
	d = l1 + 260
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, d, e, int32(84))
	b = c
b:
	f = *(*int32)(unsafe.Add(a, uint32(e+b)))
	if f != 0 {
		goto c
	}
d:
	g = b + 4
	if g != 80 {
		b = g
		goto b
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	return l1
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 344
	return 0
c:
	Fn26225(m, f)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto d
	}
	return 0
}
func Fn26328(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, c, d, b, e int32
	if 2 <= l1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto c
	}
d:
	if l1 == 1 {
		goto a
	}
	b = c
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 0
	if b == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(e)
a:
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = f
	goto e
c:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(d)
	goto d
}
func Fn26331(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		Fn26235(m, n, b+12, c-b-11, l0+16, o, l0+24, l1, l2)
		a = m.M
	} else {
	}
	m.G0 = b + 16
	return
}
func Fn26439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, i, g, b, c, j, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = d + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f <= e {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 12
	b = i + d*g + g
	c = e
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 <= j {
		goto c
	}
	h = c + 1
	if h < f {
		b = b + 12
		c = h
		goto b
	}
	return 0
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return b
}
func Fn26459(m *base.Module, l0 int32) int32 {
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
func Fn26560(m *base.Module) int32 {
	a := m.M
	var e, q, r, d, b, g, h, c, i, j, k, l, n, f, o, p int32
	e = *(*int32)(unsafe.Add(a, _consts[150]))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(e)+12))
		if r == 0 {
		} else {
			d = e + 12
			for {
				b = *(*int32)(unsafe.Add(a, uint32(d)))
				if b == b {
					g = b | -2147483648
				} else {
					g = b
				}
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				if b != b {
					continue
				}
				break
				break
			}
			h = e + 8
			for {
				c = *(*int32)(unsafe.Add(a, uint32(h)))
				if c == c {
					i = c + 1
				} else {
					i = c
				}
				*(*int32)(unsafe.Add(a, uint32(h))) = i
				if c != c {
					continue
				}
				break
				break
			}
			j = *(*int32)(unsafe.Add(a, uint32(d)))
			if j&2147483647 == 0 {
			} else {
				k = j
				for {
					Fn27839(m, d, k)
					a = m.M
					l = *(*int32)(unsafe.Add(a, uint32(d)))
					if l&2147483647 != 0 {
						k = l
						continue
					}
					break
					break
				}
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, _consts[151]))
	if n != 0 {
		f = n
		for {
			o = *(*int32)(unsafe.Add(a, uint32(f)+28))
			*(*int64)(unsafe.Add(a, uint32(f)+24)) = 0
			if o != 0 {
				f = o
				continue
			}
			break
			break
		}
	} else {
	}
	p = 0
	*(*int32)(unsafe.Add(a, _consts[152])) = p
	*(*int32)(unsafe.Add(a, _consts[151])) = p
	return 1
}
func Fn26634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, i, j, d, u, e, f, v, g, k, b, l, n, o, c, h int32
	var w, x, p, q, y, r, s int32
	_ = w
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if i < 0 {
		goto b
	}
	j = i >> 5
c:
	if 0 < j {
		goto d
	}
e:
	return
b:
	j = t
	goto c
d:
	d = 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if e < 0 {
		goto g
	}
	f = e >> 5
h:
	if uint32(f) <= uint32(d) {
		c = 65535
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&2 != 0 {
		goto i
	}
	g = v
j:
	k = g + d<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if b&63488 != 55296 {
		c = b
		goto a
	}
	if b&1024 == 0 {
		goto k
	}
	if d <= 0 {
		c = b
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(k-2))))
	if o&64512 != 55296 {
		c = b
		goto a
	}
	c = b + o<<10 - 56613888
a:
	h = c
l:
	w = Fn26600(m, l0, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto m
	}
	if uint32(h) < 65536 {
		goto n
	}
	p = 2
o:
	q = p + d
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if r < 0 {
		goto p
	}
	s = r >> 5
q:
	if q < s {
		d = q
		goto f
	}
	goto e
g:
	f = u
	goto h
i:
	g = l1 + 6
	goto j
k:
	l = d + 1
	if l == f {
		c = b
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(g+l<<1))))
	if n&64512 != 56320 {
		c = b
		goto a
	}
	h = b<<10 + n - 56613888
	goto l
m:
	return
n:
	p = 1
	goto o
p:
	s = y
	goto q
}
func Fn26725(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn26695(m, l0, a+12, 0, d)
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
func Fn26753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var o, d, e, p, f, a, g, h, c, i, j, k, l, q, r, n int32
	if l3 != 0 {
		goto a
	}
	n = l0
b:
	return n
a:
	o = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	d = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+4)))
	if d&2 != 0 {
		goto c
	}
	e = o
d:
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = base.I32_extend16_s(d)
	if f < 0 {
		goto e
	}
	a = f >> 5
f:
	if l2 < a {
		goto g
	}
	g = a
h:
	h = 0
	if h <= l2 {
		goto i
	}
	c = h
j:
	i = a - c
	if l3 < i {
		goto k
	}
	j = i
l:
	k = 0
	if k <= l3 {
		goto m
	}
	l = k
n:
	q = Fn26695(m, l0, e, c, l)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto o
	}
	n = q
	goto b
c:
	e = l1 + 6
	goto d
e:
	a = p
	goto f
g:
	g = l2
	goto h
i:
	c = g
	goto j
k:
	j = l3
	goto l
m:
	l = j
	goto n
o:
	return 0
}
func Fn26828(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, f, g, h, i, j, a int32
	d = 0
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	f = Fn26782(m, c+12)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if f == 0 {
		a = d
	} else {
		switch l1 - 4118 {
		case 0:
			h = *(*int32)(unsafe.Add(b, _consts[153]))
			a = h
		case 1:
			i = *(*int32)(unsafe.Add(b, _consts[154]))
			a = i
		case 2:
			j = *(*int32)(unsafe.Add(b, _consts[155]))
			a = j
		default:
			a = d
		}
	}
	m.G0 = c + 16
	return a
}
func Fn26992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn27028(m *base.Module, l0 int32) int32 {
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
func Fn27030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[156]))))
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
func Fn27074(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn27078(m *base.Module, l0 int32) int32 {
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
func Fn27088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d int64
	var b, c, e, f int32
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24331768
	if l1 <= 0 {
		b = 8
	} else {
		b = l1
	}
	if 536870912 <= uint32(b) {
		c = 0
	} else {
		c = b
	}
	e = Fn25472(m, c<<2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 7
		return l0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	return l0
}
func Fn27164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, i, j, k, d, b, l, n, f, g, o, c int32
	e = 0
	h = Fn27165(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		c = e
		goto b
	}
	j = Fn27151(m, l0, l1, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = e
		goto b
	}
	d = 0
c:
	b = Fn27163(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	Fn27143(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if int32(1)<<(uint(f)%32)&280 != 0 {
		goto e
	}
	g = 0
f:
	if g != 0 {
		c = b
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if o != 1 {
		d = b
		goto c
	}
	c = b
b:
	return c
a:
	return 0
d:
	return d
e:
	g = base.B2i32(uint32(f) <= 8)
	goto f
}
func Fn27168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, h, i, j, k, d, b, l, n, f, g, o, c int32
	e = 0
	h = Fn27165(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		c = e
		goto b
	}
	j = Fn27157(m, l0, l1, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = e
		goto b
	}
	d = 0
c:
	b = Fn27163(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	Fn27143(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if int32(1)<<(uint(f)%32)&280 != 0 {
		goto e
	}
	g = 0
f:
	if g != 0 {
		c = b
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if o != 1 {
		d = b
		goto c
	}
	c = b
b:
	return c
a:
	return 0
d:
	return d
e:
	g = base.B2i32(uint32(f) <= 8)
	goto f
}
func Fn27171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, i, j, k, d, b, l, n, f, g, o, c int32
	e = 0
	h = Fn27165(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		c = e
		goto b
	}
	j = Fn27170(m, l0, 83, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = e
		goto b
	}
	d = 0
c:
	b = Fn27163(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	Fn27143(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if int32(1)<<(uint(f)%32)&280 != 0 {
		goto e
	}
	g = 0
f:
	if g != 0 {
		c = b
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if o != 1 {
		d = b
		goto c
	}
	c = b
b:
	return c
a:
	return 0
d:
	return d
e:
	g = base.B2i32(uint32(f) <= 8)
	goto f
}
func Fn27172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, i, j, k, d, b, l, n, f, g, o, c int32
	e = 0
	h = Fn27165(m, l0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		c = e
		goto b
	}
	j = Fn27170(m, l0, 80, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = e
		goto b
	}
	d = 0
c:
	b = Fn27163(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	Fn27143(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if int32(1)<<(uint(f)%32)&280 != 0 {
		goto e
	}
	g = 0
f:
	if g != 0 {
		c = b
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if o != 1 {
		d = b
		goto c
	}
	c = b
b:
	return c
a:
	return 0
d:
	return d
e:
	g = base.B2i32(uint32(f) <= 8)
	goto f
}
func Fn27223(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn28047(m, C, b)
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
	t = Fn28047(m, E, c)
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
	Fn27260(m, l1+724, 9315853)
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
	w = Fn28047(m, F, d)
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
	y = Fn28047(m, H, e)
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
	Fn27260(m, l1+724, 9315853)
	a = m.M
	z = -1
	goto i
j:
	return -1
}
func Fn27256(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, g, f int32
	if l0 != 0 {
		goto a
	}
b:
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 24332176 {
		goto c
	}
	e = 256
	b = Fn28044(m, e)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24332176
	f = 0
	goto e
}
func Fn27305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, c, d, e, f, g, h, q, r int32
	b = Fn27358(m, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	j = Fn27359(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 0 {
		goto b
	}
	l = Fn27360(m, b, l0, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		goto b
	}
	o = Fn27361(m, b, l3, l2)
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
	e = 8511979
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
	Fn27362(m, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return -1
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8397351
	return -1
d:
	Fn27362(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
e:
	h = 8397351
	goto l
f:
	g = c
	goto k
g:
	e = 8712135
	goto h
i:
	f = 8806031
	goto j
}
func Fn27314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, b, g, h, d, i, j int32
	e = 0
	if l2 <= e {
		goto a
	}
	c = l0
	b = e
b:
	g = l1 + b
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(h)
	d = b + 1
	if l2 != d {
		c = c + 4
		b = d
		goto b
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+d))) = uint8(i)
	return l2
a:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(f)
	return f
c:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
	return b
}
func Fn27335(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27372(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A int32
	a = Fn16355(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 1 {
		goto b
	}
	Fn16351(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn16355(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 1 {
		goto b
	}
	Fn16351(m)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn16355(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 1 {
		goto b
	}
	Fn16351(m)
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = Fn16355(m)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 1 {
		goto b
	}
	Fn16351(m)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn16355(m)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 1 {
		goto b
	}
	Fn16351(m)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn16355(m)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 1 {
		goto b
	}
	Fn16351(m)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn16355(m)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 1 {
		goto b
	}
	Fn16351(m)
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn16355(m)
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 1 {
		goto b
	}
	Fn16351(m)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = Fn16362(m, l0, l1)
	A = m.ExcPending
	if A == 0 {
		return base.B2i32(z == 1)
	}
a:
	return 0
}
func Fn27373(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, d, n, g, o, h, c, i, p, q, j, k, l int32
	e = 0
	b = e
	f = e
	for {
		d = l0 + b
		n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		g = l1 + b
		o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		h = n - (f + o)
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(h)
		c = 1
		i = d + c
		p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		q = int32(*(*uint8)(unsafe.Add(a, uint32(g+c))))
		j = 8
		k = p - (q + int32(uint32(h)>>(uint(j)%32))&c)
		*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(k)
		l = b + 2
		if l != 64 {
			b = l
			f = int32(uint32(k)>>(uint(j)%32)) & c
			continue
		}
		break
		break
	}
	return
}
func Fn27577(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, e, f, i, b int32
	var c, g, j int64
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h != 1 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if 18446744073709551613 < uint64(c) {
		goto a
	}
	g = c + 2
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(g) <= uint64(j) {
		goto c
	}
a:
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	b = d
b:
	return b & 65535
c:
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == e {
		b = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(c)))))
	b = i
	goto b
}
func Fn27586(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, d int32
	var b, c, g int64
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e != 1 {
		goto a
	}
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	c = b + base.I64_extend_i32_u(l2)
	if uint64(c) < uint64(b) {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(c) <= uint64(g) {
		goto b
	}
a:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	if l2 != 0 {
		goto d
	}
e:
	return
c:
	return
d:
	base.MemoryCopy(m, d+base.I32_wrap_i64(b), l1, l2)
	goto e
}
func Fn27587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, d, e, i int32
	var b, f, j int64
	c = l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g != 1 {
		goto a
	}
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if 18446744073709551613 < uint64(b) {
		goto a
	}
	f = b + 2
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(f) <= uint64(j) {
		goto b
	}
a:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
		e = d + base.I32_wrap_i64(b)
		i = int32(uint32(c) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(i)
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
		return
	}
	return
}
func Fn27679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, h, d, e, f int32
	b = Fn28044(m, 76)
	a = m.M
	if b == 0 {
		g = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn27686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, e, f int32
	b = Fn28044(m, 76)
	a = m.M
	if b == 0 {
		g = *(*int32)(unsafe.Add(a, _consts[66]))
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
func Fn27721(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var d int32
	var e, f, g, b, c int64
	if uint64(l3) < 16 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch d {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
a:
	if l4 != 0 {
		goto g
	}
c:
	c = -1
h:
	return c
b:
	if b < 0 {
		goto a
	}
	if uint64(b) <= uint64(l1) {
		c = b
		goto h
	}
	goto a
d:
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	b = g
	goto b
f:
	f = *(*int64)(unsafe.Add(a, uint32(l2)))
	b = f + l1
	goto b
e:
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	b = e + l0
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 18
	goto c
}
func Fn27725(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, g, b, h, c, i int32
	var e, j, d int64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f != 0 {
		d = -1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h&192 == 0 {
		goto c
	}
	j = Fn27676(m, l0, 0, 0, 7)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto d
	}
	d = j
a:
	return d
b:
	b = l0 + 12
	if b != 0 {
		goto e
	}
f:
	return -1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 18
	goto f
c:
	e = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if 0 <= e {
		d = e
		goto a
	}
	c = l0 + 12
	if c != 0 {
		goto g
	}
h:
	return -1
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 61
	*(*int32)(unsafe.Add(a, uint32(c))) = 30
	goto h
d:
	return 0
}
func Fn27745(m *base.Module, l0 int32) {
	a := m.M
	var c, f, b, d, g, e, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto b
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d&1 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != -2 {
		goto a
	}
	e = d & -2
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
a:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(h)
	return
b:
	Fn27700(m, c)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		goto c
	}
	return
d:
	Fn27603(m, b)
	a = m.M
	Fn28045(m, b)
	a = m.M
	goto e
}
func Fn27771(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, g, h int32
	var c, d, e int64
	_ = g
	f = m.G0
	a = f - 16
	m.G0 = a
	if l0 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = 0
		g = Fn27780(m, 0, 1000, a+8)
		b = m.M
		c = *(*int64)(unsafe.Add(b, uint32(a)+8))
		d = 1000000000
		e = base.I64_div_u_s(c, d)
		*(*int64)(unsafe.Add(b, uint32(l0))) = e
		h = base.I32_div_u_s(base.I32_wrap_i64(c-e*d), int32(1000))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = base.I64_extend_i32_u(h)
	} else {
	}
	m.G0 = a + 16
	return 0
}
func Fn27937(m *base.Module, l0 int32) int32 {
	var b, c, a int32
	if uint32(l0) <= 254 {
		return base.B2i32(32 < uint32((l0+1)&127))
	}
	b = 1
	if uint32(l0-57344) < 8185 {
		a = b
	} else {
		if uint32(l0) < 8232 {
			a = b
		} else {
			if uint32(l0-8234) < 47062 {
				a = b
			} else {
				c = 65534
				a = base.B2i32(l0&c != c) & base.B2i32(uint32(l0-65532) < 1048580)
			}
		}
	}
	return a
}
func Fn27989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, i, b, f, g, j, h, c, k, l, n, d int32
	e = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	f = -1
	g = Fn27990(m, e, e, l1, l2)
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
	c = Fn28044(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c == 0 {
		d = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = Fn27990(m, c, h, l1, k)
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
func Fn28004(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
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
	i = Fn28003(m, a, l2, 1, -1)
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
	return i
}
func Fn28006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn28003(m, a, l2, 1, 4294967295)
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
func Fn28007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn28003(m, a, l2, 1, 2147483648)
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
func Fn28032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, d, N, e, i, O, j, k, A, P, B, C, D, l, n, Q int32
	var o, E, p, q, F, R, r, b, S, G, T, c, s, U, V, t int32
	var u, H, W, I, J, K, v, w, X, x, L, f, y, Y, Z int32
	var g, h int64
	if l0 != 0 {
		d = l0
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z != 0 {
		d = z
		goto b
	}
	return 0
b:
	N = m.G0
	e = N - 32
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i == 0 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if O != 0 {
		goto f
	}
	q = 0
g:
	F = q + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d+q))))
	if R == i {
		q = F
		goto g
	}
	r = F - 1
c:
	b = r + d
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if S == 0 {
		goto h
	}
	T = m.G0
	c = T - 32
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s != 0 {
		goto i
	}
j:
	V = Fn28014(m, b, base.I32_extend8_s(s))
	a = m.M
	f = V
a:
	m.G0 = c + 32
	y = f - b + b
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if Y != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return b
e:
	r = 0
	goto c
f:
	j = l1 + 1
	k = i
l:
	A = e + int32(uint32(k)>>3)&28
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = int32(int64(P) | int64(B<<(uint(k)%32)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if C != 0 {
		j = j + B
		k = C
		goto l
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D == 0 {
		p = d
		goto d
	}
	l = d
	n = D
m:
	Q = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(n)>>3)&28)))
	if int32(uint32(Q)>>(uint(n)%32))&1 == 0 {
		p = l
		goto d
	}
	o = l + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if E != 0 {
		l = o
		n = E
		goto m
	}
	p = o
d:
	r = p - d
	goto c
h:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	return G
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	t = l1 + 1
	u = s
o:
	H = c + int32(uint32(u)>>3)&28
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = int32(int64(W) | int64(I<<(uint(u)%32)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if J != 0 {
		t = t + I
		u = J
		goto o
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if K == 0 {
		f = b
		goto a
	}
	v = b
	w = K
p:
	X = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(w)>>3)&28)))
	if int32(uint32(X)>>(uint(w)%32))&1 != 0 {
		f = v
		goto a
	}
	x = v + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if L != 0 {
		v = x
		w = L
		goto p
	}
	f = x
	goto a
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if U != 0 {
		goto n
	}
	goto j
k:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + 1
	return b
}
func Fn28041(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.M
	var e, a, c, d, f, g, h, i int32
	var j float64
	e = m.G0
	a = e - 128
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	c = -1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = base.I64_extend_i32_s(l0 - l0)
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = c
	d = 1
	j = Fn28039(m, a, d, d)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return float64(0)
	}
	if l1 != 0 {
		g = *(*int32)(unsafe.Add(b, uint32(a)+104))
		h = *(*int32)(unsafe.Add(b, uint32(a)+4))
		i = *(*int32)(unsafe.Add(b, uint32(a)+40))
		*(*int32)(unsafe.Add(b, uint32(l1))) = g + (l0 + (h - i))
	} else {
	}
	m.G0 = a + 128
	return j
}
func Fn28046(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var c, d, e, a, b, h int32
	var f int64
	c = 0
	if l0 == c {
		a = c
	} else {
		f = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
		d = base.I32_wrap_i64(f)
		if uint32(l0|l1) < 65536 {
			a = d
		} else {
			if base.I32_wrap_i64(int64(uint64(f)>>32)) != 0 {
				e = -1
			} else {
				e = d
			}
			a = e
		}
	}
	b = Fn28044(m, a)
	g = m.M
	if b == 0 {
	} else {
		h = int32(*(*uint8)(unsafe.Add(g, uint32(b-4))))
		if h&3 == 0 {
		} else {
			if a == 0 {
			} else {
				base.MemoryFill(m, b, int32(0), a)
			}
		}
	}
	return b
}
