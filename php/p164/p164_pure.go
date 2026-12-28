//go:build !arm64 && !amd64

package p164

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p163"
	"math"
	"unsafe"
)

func Fn207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, d, o, p, q, c, r, s, t, u, e int32
	var f, v, w, x, y, g, z, A, B, C, h, D int32
	var E, F int64
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if k == 8 {
		goto c
	}
	d = 0
d:
	o = Fn9561(m, j, d, 9066408, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == -1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if r == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c-20)))
	switch x - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
a:
	m.G0 = b + 32
	return
c:
	d = l0 + 16
	goto d
b:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn146(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn146(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(c-16)))
	h = 4
	D = *(*int32)(unsafe.Add(a, uint32(c-h)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + D*3600
	goto a
g:
	F = *(*int64)(unsafe.Add(a, uint32(c-16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(F)
	goto a
i:
	E = *(*int64)(unsafe.Add(a, uint32(f)+176))
	y = *(*int32)(unsafe.Add(a, uint32(c-16)))
	g = Fn310(m, E, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	Fn328(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, j, k, u, d, v, l, w, x, y, e, n, z, o, f int32
	var A, p, B, C, D, c, E, q, g, h, i, r, F, G, s, H int32
	t = m.G0
	b = t - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto e
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto f
	}
	w = Fn9548(m, d, b+12, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		o = 9
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = y
h:
	if 0 <= e {
		goto i
	}
	n = 1
	Fn9533(m, n, 9211118, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = n
g:
	g = d
	h = o
	i = 1
b:
	r = 0
	Fn9525(m, h, i, r, r, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
d:
	Fn260(m, l1, e, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
j:
	if uint32(c) < 1000000000 {
		s = c
		goto d
	}
	Fn9533(m, 2, 9209245, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
e:
	k = 1
	Fn9524(m, k, 2)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		g = 0
		h = k
		i = 0
		goto b
	}
a:
	return
i:
	if j == 1 {
		goto k
	}
	f = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto l
	}
	B = Fn9548(m, f, b+8, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		q = 9
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = D
n:
	if 0 <= c {
		goto j
	}
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 1
m:
	g = f
	h = q
	i = 2
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = l
	goto h
k:
	s = 0
	goto d
l:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	c = p
	goto n
}
func Fn309(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var w, d, O, g, P, b, x, Q, R, S, l, y, h, z, T, U int32
	var A, i, V, W, n, o, p, q, X, r, e, B, Y, Z, aa, ab int32
	var j, ac, c, C, ad, ae, af, ag, ah, s, D, f, E, ai, aj, F int32
	var k, ak, al, am, an, G int32
	var H, t, I, ao, ap, J, K, u, aq, L, ar, v, N, as, at int64
	_ = X
	w = 0
	H = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if H != 0 {
		goto d
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if O != 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	if ap != 1 {
		G = 0
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	return V
c:
	return G
g:
	J = *(*int64)(unsafe.Add(a, uint32(d)))
	if l1 < J {
		goto h
	}
	n = base.I32_wrap_i64(H) - 1
	K = *(*int64)(unsafe.Add(a, uint32(d+n<<3)))
	if l1 < K {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ab != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = K
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(al+am-1))))
	G = ak + an*20
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d != 0 {
		goto g
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	g = 0
	P = m.G0
	b = P - 336
	m.G0 = b
	base.MemoryFill(m, b+8, g, int32(104))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if Q == g {
		goto k
	}
	Fn340(m, b+112, l1)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	I = 1
	l = b + 8
	Fn315(m, l0, t-I, l)
	a = m.M
	Fn315(m, l0, t, l)
	a = m.M
	Fn315(m, l0, t+I, l)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(y) < 2 {
		i = g
		goto a
	}
	h = b - -64
	z = y - 1
l:
	ao = *(*int64)(unsafe.Add(a, uint32(h-40)))
	if l1 < ao {
		goto m
	}
	A = z - 1
	if A != 0 {
		h = h + 8
		z = A
		goto l
	}
	i = g
a:
	m.G0 = b + 336
	return i
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	S = *(*int32)(unsafe.Add(a, uint32(x)+40))
	i = R + S*20
	goto a
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	i = T + U*20
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	return W
i:
	if 2 <= uint32(n) {
		goto n
	}
	B = w
	L = J
o:
	*(*int64)(unsafe.Add(a, uint32(l2))) = L
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+B))))
	return Y + aa*20
n:
	o = w
	p = n
p:
	q = int32(uint32(o+p) >> 1)
	u = *(*int64)(unsafe.Add(a, uint32(d+q<<3)))
	X = base.B2i32(l1 < u)
	if l1 < u {
		goto q
	}
	r = p
r:
	if l1 < u {
		goto s
	}
	e = q
t:
	if 1 < uint32(r-e) {
		o = e
		p = r
		goto p
	}
	aq = *(*int64)(unsafe.Add(a, uint32(d+e<<3)))
	B = e
	L = aq
	goto o
q:
	r = q
	goto r
s:
	e = o
	goto t
j:
	j = 0
	ac = m.G0
	c = ac - 336
	m.G0 = c
	base.MemoryFill(m, c+8, j, int32(104))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ad = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if ad == j {
		goto u
	}
	Fn340(m, c+112, l1)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(c)+112))
	N = 1
	s = c + 8
	Fn315(m, l0, v-N, s)
	a = m.M
	Fn315(m, l0, v, s)
	a = m.M
	Fn315(m, l0, v+N, s)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(D) < 2 {
		k = j
		goto b
	}
	f = c - -64
	E = D - 1
v:
	as = *(*int64)(unsafe.Add(a, uint32(f-40)))
	if l1 < as {
		goto w
	}
	F = E - 1
	if F != 0 {
		f = f + 8
		E = F
		goto v
	}
	k = j
b:
	m.G0 = c + 336
	return k
u:
	if l2 != 0 {
		goto x
	}
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(C)+40))
	k = ag + ah*20
	goto b
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ar = *(*int64)(unsafe.Add(a, uint32(ae+af<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ar
	goto y
w:
	if l2 != 0 {
		goto z
	}
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	k = ai + aj*20
	goto b
z:
	at = *(*int64)(unsafe.Add(a, uint32(f-48)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = at
	goto A
}
func Fn519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, A, c, B, C, f, D, E, F, G, H, b, I, J, K, L int32
	var n, e, N, O, o, k, p, l, P, q, r, s, t, u, v, Q int32
	var j, w, R, S, T, U, x, V, y, z, W, X, Y, g, h, i int32
	var Z, aa, ab int32
	_, _ = R, Z
	d = 0
	A = m.G0
	c = A - 4144
	m.G0 = c
	B = Fn442(m, l0, l1, c+48, l2, d, d, d, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		g = d
		h = d
		i = d
		goto b
	}
	f = Fn14281(m, c+48, 8622652)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	b = Fn16124(m, f, 0, G, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	if b == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	n = L
h:
	e = Fn16445(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e != 0 {
		goto i
	}
j:
	if e != 0 {
		goto k
	}
	Fn441(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = b
	h = d
	i = f
b:
	Z = Fn14230(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn16448(m, g)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		m.G0 = c + 4144
		return h
	}
a:
	return 0
e:
	Fn441(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 48
	Fn8924(m, 0, 2, 8579220, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = d
	h = d
	i = 0
	goto b
f:
	Fn441(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 48
	Fn8924(m, 0, 2, 8579247, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	h = d
	i = f
	goto b
g:
	n = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 302
	goto j
k:
	if b == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	o = O
m:
	if o != 0 {
		goto c
	}
n:
	if e == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	y = V
p:
	if y != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 48
	z = 0
	Fn8924(m, z, 2, 8579192, c+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn16448(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = b
	h = z
	i = f
	goto b
l:
	o = -1
	goto m
c:
	k = 0
	if b == k {
		j = k
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 0 {
		j = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	q = 1
	r = p - q
	if r != 0 {
		goto r
	}
	u = q
	v = k
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u | base.B2i32(Q != 0)
	j = P
d:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if w != 0 {
		goto t
	}
u:
	Fn14184(m, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	x = U
w:
	if x != 0 {
		goto c
	}
	goto n
r:
	s = r << 2
	if s != 0 {
		goto x
	}
y:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = base.B2i32(t < 3)
	v = t - 1
	goto s
x:
	base.MemoryCopy(m, l, l+4, s)
	goto y
t:
	R = Fn16457(m, e, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto u
v:
	x = -1
	goto w
o:
	y = -1
	goto p
q:
	g = b
	h = e
	i = f
	goto b
}
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, n, b, o, g, j, h, p, k, q, r, s, e, t, f, u int32
	var v, w, x, i, y, z, A, B, C, D, E, l, F, G, c int32
	d = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	g = Fn15808(m, l0+24, o)
	a = m.M
	if g == 0 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if j == 0 {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+100))
	if h == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if p == 0 {
		c = d
		goto b
	}
	k = 0
	q = Fn585(m, g, h+4, k, k, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if s == 1 {
		c = d
		goto b
	}
	e = Fn413(m, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = Fn414(m, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	if f == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(l3) <= uint32(i) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(l5) < uint32(A) {
		goto f
	}
	if i != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+D))) = uint8(E)
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn11796(m, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
b:
	m.G0 = b + 48
	return c
a:
	return 0
c:
	Fn11796(m, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = d
	goto b
d:
	Fn11796(m, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11873(m, 8392403, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = d
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	Fn11873(m, 8540189, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = d
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	Fn11873(m, 8540314, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = d
	goto b
g:
	base.MemoryCopy(m, l2, f+16, i)
	goto h
i:
	base.MemoryCopy(m, l4, e+16, l)
	goto j
}
func Fn625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, l, n, o, e, f, b, p, q, r, s, t, g, u, v int32
	var h, w, x, y, z, d, A, B, C, i, j, D, E, F int32
	var G int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k == 118 {
		l = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
		e = l
	} else {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
		o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
		e = n | o<<8
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if f == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 80
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r - s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(t)>>(uint(g)%32)) + g
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	h = 8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u | v<<(uint(h)%32)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w | x<<(uint(h)%32)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y == 118 {
		z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
		i = d
		j = d
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
		A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = A | B<<8
		C = *(*int32)(unsafe.Add(a, uint32(l2)))
		i = c + 10
		j = C - 11
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	G = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = -1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	E = m.T0[f].(func(*base.Module, int32, int32) int32)(m, b, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = G
	return E
}
func Fn874(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, J, b, o, K, p, L, q, N, r, s, t, u, O, v, P int32
	var c, w, Q, R, g, h, S, x, i, y, e, f, T, z, U, V int32
	var A, j, B, k, d, W, C, D, E, F, X, Y, Z, aa, l, G int32
	var ab, ac, H, ad, ae, af, I, ag, ah, ai int32
	_, _ = Q, ag
	n = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	o = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != o {
		goto h
	}
	q = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 7 {
		goto i
	}
	r = q
	s = 9
	t = 6
	u = 1
j:
	Fn9525(m, s, u, 0, t, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	c = *(*int32)(unsafe.Add(a, uint32(P)+92))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == 0 {
		goto k
	}
	g = w
l:
	h = *(*int32)(unsafe.Add(a, uint32(v)+16))
	S = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(h+(S|g)<<2)))
	if x == -1 {
		goto m
	}
	i = x + h
	y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if y == c {
		k = i
		goto e
	}
	e = i
	f = y
n:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if T != g {
		goto c
	}
	if f == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != U {
		goto c
	}
	V = Fn27942(m, f+16, c+16, z)
	a = m.M
	if V == 0 {
		k = e
		goto e
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == -1 {
		goto o
	}
	j = A + h
	B = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if B != c {
		e = j
		f = B
		goto n
	}
	k = j
e:
	d = k
f:
	if d == 0 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W != 6 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = E - 8
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if X != 0 {
		goto p
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	G = C + 16
	ab = Fn905(m, b+12, G, G+D, l, b+8, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto q
	}
g:
	Fn890(m, b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	I = 0
	ag = Fn10001(m, I, I, 8492129, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
h:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		r = n
		s = o
		t = n
		u = 0
		goto j
	}
a:
	return
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	*(*int32)(unsafe.Add(a, uint32(E-12))) = H
	goto b
k:
	Q = Fn11765(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = R
	goto l
m:
	d = 0
	goto f
o:
	d = 0
	goto f
p:
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Fn10061(m, Z+16, 8783615)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 <= H {
		goto r
	}
	goto g
	goto g
}
func Fn878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, f, H, o, p, q, g, e, r, i, j, s, I, J, k, t int32
	var u, v, l, w, b, c, K, d, L, x, N, O, y, P, Q, z int32
	var R, S, A, T, U, B, V, W, C, X, Y, D, Z, aa, E, F int32
	var G, n int32
	if uint32(l1+4) <= uint32(l2) {
		h = l0
		f = l1
		for {
			H = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(h))) = H ^ 808464432
			o = 4
			p = f + o
			q = h + o
			if uint32(f+8) <= uint32(l2) {
				h = q
				f = p
				continue
			}
			break
			break
		}
		g = q
		e = p
	} else {
		g = l0
		e = l1
	}
	if uint32(l2) <= uint32(e) {
		n = g
	} else {
		r = (l2 - e) & 7
		if r == 0 {
			l = g
			w = e
		} else {
			i = g
			j = e
			s = r
			for {
				I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
				J = I ^ 48
				*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(J)
				k = 1
				t = j + k
				u = i + k
				v = s - k
				if v != 0 {
					i = u
					j = t
					s = v
					continue
				}
				break
				break
			}
			l = u
			w = t
		}
		if 4294967288 < uint32(e-l2) {
			n = l
		} else {
			b = l
			c = w
			for {
				K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				d = 48
				L = K ^ d
				*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
				x = 1
				N = int32(*(*uint8)(unsafe.Add(a, uint32(c+x))))
				O = N ^ d
				*(*uint8)(unsafe.Add(a, uint32(b+x))) = uint8(O)
				y = 2
				P = int32(*(*uint8)(unsafe.Add(a, uint32(c+y))))
				Q = P ^ d
				*(*uint8)(unsafe.Add(a, uint32(b+y))) = uint8(Q)
				z = 3
				R = int32(*(*uint8)(unsafe.Add(a, uint32(c+z))))
				S = R ^ d
				*(*uint8)(unsafe.Add(a, uint32(b+z))) = uint8(S)
				A = 4
				T = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
				U = T ^ d
				*(*uint8)(unsafe.Add(a, uint32(b+A))) = uint8(U)
				B = 5
				V = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
				W = V ^ d
				*(*uint8)(unsafe.Add(a, uint32(b+B))) = uint8(W)
				C = 6
				X = int32(*(*uint8)(unsafe.Add(a, uint32(c+C))))
				Y = X ^ d
				*(*uint8)(unsafe.Add(a, uint32(b+C))) = uint8(Y)
				D = 7
				Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+D))))
				aa = Z ^ d
				*(*uint8)(unsafe.Add(a, uint32(b+D))) = uint8(aa)
				E = 8
				F = b + E
				G = c + E
				if G != l2 {
					b = F
					c = G
					continue
				}
				break
				break
			}
			n = F
		}
	}
	return n
}
func Fn1018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, e, o, c, p, f, q, g, r, s, t, u, h, i int32
	var v, j, w, x, d, y, z, k int32
	l = m.G0
	b = l - 80
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if n == 0 {
		goto c
	}
	e = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = o + e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 504
	c = Fn9485(m, l3&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = c + 16
	if l3 != 0 {
		goto d
	}
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+f))) = uint8(q)
	g = 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn1036(m, l0, l0+160, b, g, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s == 0 {
		d = e
		goto b
	}
	Fn981(m, l0, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u == 4 {
		goto f
	}
	j = 0
	Fn11869(m, j, 9092576, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = e
b:
	Fn11796(m, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn11796(m, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = d
g:
	m.G0 = b + 80
	return k
c:
	k = 1
	goto g
a:
	return 0
d:
	base.MemoryCopy(m, f, l2, l3)
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(h) < 2 {
		d = h
		goto b
	}
	i = 0
	Fn11869(m, i, 9092576, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 1
	goto b
}
func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, d, A, B, o, p, C, D, E, e, F, q, r, G, H int32
	var I, f, J, g, s, t, h, i, c, K, u, L, N, O, j, P int32
	var Q, v, k, w, l, x, n, y, R int32
	var S int64
	z = m.G0
	b = z - 16
	m.G0 = b
	d = 25637248
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, _consts[9])) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if B == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	if o != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	if r == G {
		goto e
	}
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = J + 16
a:
	g = l0 - 52
	s = b + 12
	if s != 0 {
		goto g
	}
	t = g + 24
h:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	if h != 0 {
		goto i
	}
	i = 0
j:
	if i != 0 {
		goto k
	}
l:
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (R - y) >> 4
	m.G0 = b + 16
	return 0
c:
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	if p == C {
		goto m
	}
	e = p
n:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = F + 16
	goto d
m:
	Fn11217(m, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, _consts[9]))
		e = E
		goto n
	}
b:
	return 0
e:
	Fn11217(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	f = I
	goto f
g:
	t = s
	goto h
i:
	i = h + 8
	goto j
k:
	c = i
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if K != 0 {
		goto p
	}
q:
	v = b + 12
	if v != 0 {
		goto r
	}
	k = g + 24
s:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w == 0 {
		goto t
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto u
	}
	x = 0
v:
	n = x
w:
	if n != 0 {
		c = n
		goto o
	}
	goto l
p:
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	if u == L {
		goto x
	}
	j = u
y:
	S = *(*int64)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(j))) = S
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = Q + 16
	goto q
x:
	Fn11217(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	j = O
	goto y
r:
	k = v
	goto s
t:
	n = 0
	goto w
u:
	x = l + 8
	goto v
}
func Fn1074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, y, d, z, A, j, k, B, l, e, C, D, n, o, E int32
	var p, f, F, G, q, r, H, g, h, s, t, u, v, I, b, J int32
	var K, L, N, O, P, w, x, Q, R int32
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i&-2 != 2 {
		goto d
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	j = 1
	k = Fn9542(m, d, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k == 0 {
		g = d
		h = j
		goto c
	}
	l = k
f:
	e = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 6 {
		goto g
	}
	n = 2
	o = Fn9542(m, e, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o == 0 {
		g = e
		h = n
		goto c
	}
	p = o
h:
	if i == 2 {
		b = c
		goto b
	}
	f = l0 + 80
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if F == 6 {
		goto i
	}
	q = 3
	r = Fn9542(m, f, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r != 0 {
		b = r
		goto b
	}
	g = f
	h = q
c:
	s = g
	t = 4
	u = h
	v = 9
j:
	Fn9525(m, v, u, 0, t, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
b:
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9650(m, J, K, 8998211, 4, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9650(m, N, O, 8822391, 8, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	if b != 0 {
		goto k
	}
	Fn9651(m, x, w, 8820839, 4, 8700277)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
d:
	Fn9524(m, 2, 3)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		s = 0
		t = c
		u = c
		v = 1
		goto j
	}
a:
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	l = A
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	p = D
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	b = G
	goto b
k:
	Fn9650(m, x, w, 8820839, 4, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
}
func Fn1150(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, d, r, s, t, u, c, e, v, w, x, f, g, h int32
	var i, j, k, y, z, A, B, C, D, E, F, l, n, o, G, H int32
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2&1 != 0 {
		goto d
	}
	d = 25533608
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	s = Fn9560(m, q, 9067766, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	e = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if int32(1)<<(uint(g)%32)&30272 != 0 {
		goto g
	}
	h = 0
h:
	if h == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if l != 0 {
		goto j
	}
c:
	o = 9908232
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	Fn1201(m, 9, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
d:
	d = 25533656
	goto e
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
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
	h = base.B2i32(uint32(g) <= 14)
	goto h
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i - 16
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = Fn1147(m, f, j, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11869(m, 0, 9034556, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
m:
	if l2&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
	Fn1201(m, 11, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n != 0 {
		o = n
		goto k
	}
	goto c
	goto c
}
func Fn1248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, u, v, w, e, h, x, y, z, A, i, j, B, C, D int32
	var d, E, F, k, l, n, G, H, f, o, I, p, J, K, q, r int32
	var s, L, g, t int32
	c = m.G0
	b = c + -64
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	v = Fn9560(m, u, 8993276, c+-32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if h == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	j = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if j == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != F {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e-12)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+40))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	if I == 1 {
		goto g
	}
	if o != 2 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn12556(m, J, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 0
h:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = q
c:
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = 2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if L == s {
		goto i
	}
	g = 3
j:
	if uint32(g) < uint32(r) {
		goto k
	}
	t = g
l:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
b:
	m.G0 = b - -64
	return
a:
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn11869(m, 0, 9034556, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(i)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	Fn11869(m, 0, 9034556, c+-48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if k != 0 {
		goto m
	}
n:
	n = 9908232
o:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	Fn1201(m, 8, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
m:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		n = l
		goto o
	}
	goto n
g:
	p = 2
	if o != p {
		q = p
		goto h
	}
	goto c
i:
	g = s
	goto j
k:
	t = r
	goto l
}
func Fn1406(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, c, A, k, B, d, C, e, l, b, D, f, E, n, F, i int32
	var j, o, p, q, g, r, h, s, G, t, u, H, I, J, v, w int32
	var K, L, N, x, y, O, P, Q, R, S int32
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 1 {
		goto e
	}
	e = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l == 8 {
		goto f
	}
	t = l
g:
	if t&255 != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 32
	return
e:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v-16)))
	if w == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(x-16)))
	if y == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if R == S {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	b = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if f == b {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if E&1 != 0 {
		goto l
	}
	q = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(g == b)
	if g == b {
		h = r
		goto d
	}
	if g != 0 {
		q = g
		goto m
	}
	h = r
d:
	s = h
n:
	if s != 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	t = G
	goto g
l:
	n = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if n == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = F
	j = n - 1
p:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	p = base.B2i32(o == b)
	if o == b {
		h = p
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	h = p
	goto d
o:
	s = 0
	goto n
h:
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	if u == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn9525(m, 4, 1, I+16, 0, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
q:
	Fn9525(m, 9, 1, 0, 19, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
i:
	K = *(*int32)(unsafe.Add(a, uint32(v)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	Fn11869(m, 0, 9034556, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
j:
	O = *(*int32)(unsafe.Add(a, uint32(x)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	Fn11869(m, 0, 9034556, c+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
}
func Fn1515(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, O, P, b, Q, g, d, R, v, S, n, o, w, x, y, h int32
	var z, i, A, j, e, T, B, U, p, q, C, D, E, k, F, l int32
	var G, H, I, f, r, s, t, V, W, X, Y, Z, c, J, aa, u int32
	var ab, K, ac, ad, ae, af, ag, ah, ai, aj, L, ak, al int32
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn1535(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	if g == d {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if R&1 != 0 {
		goto i
	}
	y = g
j:
	h = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(h == d)
	if h == d {
		i = z
		goto d
	}
	if h != 0 {
		y = h
		goto j
	}
	i = z
d:
	A = i
k:
	if A != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	if j == e {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if T&1 != 0 {
		goto l
	}
	E = j
m:
	k = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(k == e)
	if k == e {
		l = F
		goto e
	}
	if k != 0 {
		E = k
		goto m
	}
	l = F
e:
	G = l
n:
	if G == 0 {
		goto b
	}
c:
	H = l0 - 16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	if f == 0 {
		goto b
	}
	r = 0
	s = l0 - 12
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == r {
		c = r
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if V != 2 {
		c = r
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch W - 9 {
	case 0, 4:
		goto o
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c = Z
f:
	if c != 0 {
		goto p
	}
	J = 0
q:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+32))
	u = Fn1536(m, J, f, aa, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if u == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if K == ac {
		goto r
	}
s:
	Fn394(m, b, K)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn392(m, b, u, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ag == ah {
		goto g
	}
	Fn1508(m, H, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
g:
	if c == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = c
b:
	L = b + 16
	Fn11599(m, L, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = m.G0
	m.G0 = al + 32
	return L
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
i:
	v = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if v == 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+288))
	n = S
	o = v - 1
u:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = base.B2i32(w == d)
	if w == d {
		i = x
		goto d
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto u
	}
	i = x
	goto d
t:
	A = 0
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if B == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+288))
	p = U
	q = B - 1
w:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	D = base.B2i32(C == e)
	if C == e {
		l = D
		goto e
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto w
	}
	l = D
	goto e
v:
	G = 0
	goto n
o:
	X = Fn1566(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
	goto f
p:
	J = c + 8
	goto q
r:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	goto s
}
func Fn1525(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, C, b, D, j, d, E, k, e, l, n, o, h, p, q, r int32
	var s, t, u, F, v, f, G, w, H, x, I, J, K, y, L, c int32
	var N, g, z, O, A, P, Q, R, B, S, T, U, V int32
	i = l0 - 16
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn1528(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = l0 - 24
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if l != 0 {
		goto e
	}
f:
	o = e + 32
	s = 0
	t = o
	u = o
g:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 0
	f = *(*int32)(unsafe.Add(a, uint32(e)+36))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = Fn12404(m, v, G, v)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x != 0 {
		goto h
	}
	y = 8527451
i:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c = Fn12429(m, F, 0, y, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	g = b - 16
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if z == O {
		goto j
	}
k:
	Fn394(m, g, z)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn392(m, g, c, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	B = 12
	S = *(*int32)(unsafe.Add(a, uint32(l0-B)))
	T = *(*int32)(unsafe.Add(a, uint32(b-B)))
	if S == T {
		goto b
	}
	Fn1508(m, i, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	Fn11599(m, b, l0)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		return b
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b-24))) = d
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E + 1
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	p = 32
	q = e + p
	if h != 0 {
		goto m
	}
	r = q
n:
	s = h
	t = q
	u = r
	goto g
e:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto l
	}
	goto f
m:
	r = h + p
	goto n
h:
	I = Fn12622(m, x)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = I
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = K
	goto i
j:
	A = 12
	P = *(*int32)(unsafe.Add(a, uint32(l0-A)))
	*(*int32)(unsafe.Add(a, uint32(b-A))) = P
	goto k
}
func Fn1585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, c, f, af, ag, ah, ai, aj, b, ak, al, p, k, am, an, q int32
	var r, ao, I, ap, s, t, aq, J, u, K, L, d, g, ar, N, as int32
	var v, w, at, O, au, x, y, av, P, e, Q, aw, ax, z, A, ay int32
	var R, B, C, az, S, h, T, U, aA, l, i, aB, V, aC, D, E int32
	var aD, W, aE, F, G, aF, X, n, aG, Y, Z, aH, o, aI, aJ, aa int32
	var H, aK, aL, ab, aM, ac, aN, aO, aP, ad, aQ, j int32
	_ = aA
	ae = m.G0
	c = ae - 32
	m.G0 = c
	f = Fn1582(m, l1, c+23)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if ag == 1 {
		goto l
	}
	b = l0 - 72
	if l2 != 0 {
		goto m
	}
	Fn1584(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ad = 0
	if f < ad {
		j = ad
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	j = base.B2i32(uint32(f) < uint32(aQ))
c:
	m.G0 = c + 32
	return j
a:
	return 0
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Fn11870(m, ai, l1, 3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = 0
	goto c
m:
	Fn1584(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if f < 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	if uint32(al) <= uint32(f) {
		goto g
	}
	p = c + 28
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if am&4 != 0 {
		goto n
	}
	if k != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
h:
	if f != 0 {
		goto p
	}
q:
	aA = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = aB & 4
	if V != 0 {
		goto r
	}
	if uint32(l) <= uint32(i) {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = i
	G = aE + i*24 + 8
s:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aF != 0 {
		n = F
		goto i
	}
	X = F + 1
	if l != X {
		F = X
		G = G + 24
		goto s
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aI&64 != 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
	aa = 262
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
v:
	H = Fn11659(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aL == 0 {
		j = H
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aM - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		j = H
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	j = H
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto v
f:
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	goto h
j:
	u = k
	goto f
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = 0
	t = ap + 8
w:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aq != 0 {
		u = s
		goto f
	}
	J = s + 1
	if k != J {
		s = J
		t = t + 24
		goto w
	}
	goto j
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = 0
	r = an + 8
y:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ao != 0 {
		u = q
		goto f
	}
	I = q + 1
	if k != I {
		q = I
		r = r + 16
		goto y
	}
	goto j
n:
	if k != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto h
p:
	K = f + 1
z:
	L = c + 28
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = ar & 4
	if N != 0 {
		goto A
	}
	if uint32(d) <= uint32(g) {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = g
	y = au + g*24 + 8
B:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if av != 0 {
		e = x
		goto k
	}
	P = x + 1
	if d != P {
		x = P
		y = y + 24
		goto B
	}
d:
	T = 1
	U = K - T
	if uint32(T) < uint32(U) {
		K = U
		goto z
	}
	goto q
k:
	if uint32(d) <= uint32(e) {
		goto d
	}
	Q = d - 1
	if N != 0 {
		goto C
	}
	if e == Q {
		h = d
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = ax + e*24 + 32
	C = e + 1
D:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if az == 0 {
		goto E
	}
	h = C
e:
	*(*int32)(unsafe.Add(a, uint32(L))) = h
	goto d
A:
	if uint32(d) <= uint32(g) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = g
	w = as + g<<4 + 8
F:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if at != 0 {
		e = v
		goto k
	}
	O = v + 1
	if d != O {
		v = O
		w = w + 16
		goto F
	}
	goto d
G:
	z = aw + e<<4 + 24
	A = e + 1
H:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ay == 0 {
		goto I
	}
	h = A
	goto e
C:
	if e == Q {
		h = d
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto G
I:
	R = A + 1
	if R != d {
		z = z + 16
		A = R
		goto H
	}
	h = d
	goto e
E:
	S = C + 1
	if S != d {
		B = B + 24
		C = S
		goto D
	}
	h = d
	goto e
i:
	if uint32(l) <= uint32(n) {
		goto b
	}
	if V != 0 {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = aG + n*24
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if Z != 0 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, 0)) = aH
L:
	goto b
r:
	if uint32(l) <= uint32(i) {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = i
	E = aC + i<<4 + 8
M:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aD != 0 {
		n = D
		goto i
	}
	W = D + 1
	if l != W {
		D = W
		E = E + 16
		goto M
	}
	goto b
J:
	*(*int32)(unsafe.Add(a, 0)) = n
	goto L
K:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = Z
	goto b
t:
	aa = 6
	goto u
}
func Fn1672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, u, k, v, l, g, n, w, o, d, x, p, e, y int32
	var h, q, r, z, A, s, B, t, i, C int32
	var j float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if w != 8 {
		goto d
	}
	p = l
e:
	e = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if e == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y != 1 {
		p = e
		goto e
	}
	i = e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1122
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = i
	return l1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if u != 0 {
		goto g
	}
	k = 1124
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	return v
g:
	k = 1133
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(n)+28))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = base.F64_div(base.F64_sub(base.F64_convert_i32_u(f), base.F64_convert_i32_s(z)), base.F64_convert_i32_s(q))
	if base.F64_ge(j, float64(0)) == 0 {
		goto a
	}
	if base.F64_ne(base.F64_sub(j, base.F64_trunc(j)), float64(0)) != 0 {
		goto a
	}
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if A != 0 {
		goto k
	}
	s = 1123
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	return g
d:
	o = l
m:
	d = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if d == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x != 1 {
		o = d
		goto m
	}
	i = d
	goto f
a:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if B != 0 {
		goto n
	}
	t = 1124
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	return g
i:
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r < 0 {
		goto a
	}
	if r == f {
		goto j
	}
	goto a
k:
	s = 1132
	goto l
n:
	t = 1133
	goto o
}
func Fn1785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64) int32 {
	a := m.M
	var j, c, e, k, l, n, o, h, f, p, q, r, s, d int32
	var i, t, u, b, g int64
	_, _ = n, r
	j = m.G0
	c = j - 32
	m.G0 = c
	i = 4294967295
	if base.B2i32(18446744067267100673 < uint64(l4-i))&base.B2i32(18446744067267100674 <= uint64(l3-i)) == 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l4 == 0 {
		b = l3
		goto a
	}
	switch h&7 - 1 {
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
	default:
	}
	b = l3 & l4
a:
	f = 1
	g = b ^ base.I64_extend_i32_s(base.I32_extend8_s(h<<(uint(f)%32))>>7)
	if 4294967295 <= g {
		goto k
	}
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(g)
	d = 0
b:
	m.G0 = c + 32
	return d
c:
	e = 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if k&e == 0 {
		d = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int64)(unsafe.Add(a, uint32(c))) = l3
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	n = Fn27900(m, l, 9322315, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		d = e
		goto b
	}
l:
	return 0
j:
	u = base.I64_rem_s(l3, l4)
	b = u
	goto a
i:
	t = base.I64_div_s(l3, l4)
	b = t
	goto a
h:
	b = l3 * l4
	goto a
g:
	b = l3 - l4
	goto a
f:
	b = l3 + l4
	goto a
e:
	b = l3 ^ l4
	goto a
d:
	b = l3 | l4
	goto a
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if p&1 == 0 {
		d = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	r = Fn27900(m, q, 9322294, c+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto l
	}
	d = f
	goto b
}
func Fn1926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, A, d, B, c, b, C, D, e, E, o, F, h, i, p, q int32
	var r, f, s, g, t, G, j, H, u, I, J, v, w, x, K, L int32
	var N, O, P, Q, k, R, y, l, S, z int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto f
	}
	c = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[15]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto g
	}
	j = b
h:
	if j != 0 {
		goto i
	}
	Fn9525(m, 9, 1, 0, 18, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
f:
	Fn9524(m, 1, 2)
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
		return
	}
a:
	return
b:
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	if S != 0 {
		goto j
	}
	z = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	return
c:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(R-8)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16]))) = k
	l = y
	goto b
l:
	k = 0
	goto c
m:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(P-8)))
	l = Q
	goto b
i:
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn9525(m, 3, 1, N+16, 0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
d:
	u = 1
	if n == u {
		goto n
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if v == 3 {
		k = u
		goto c
	}
	switch v - 1 {
	case 0:
		goto m
	case 1:
		goto l
	default:
	}
	w = l0 - -64
	x = Fn9545(m, w, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if x == 2 {
		goto o
	}
	k = base.B2i32(x != 0)
	goto c
g:
	if b == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if e == b {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if E&1 != 0 {
		goto p
	}
	r = e
q:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto e
	}
	if f != 0 {
		r = f
		goto q
	}
	g = s
e:
	t = g
r:
	if t != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[15]))
	j = G
	goto h
p:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+288))
	h = F
	i = o - 1
t:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto e
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto t
	}
	g = q
	goto e
s:
	t = 0
	goto r
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(I-8)))
	l = J
	goto b
o:
	Fn9525(m, 9, 2, 0, 3, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
j:
	z = 3
	goto k
}
func Fn1962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bb, d, bc, Z, bd, g, be, h, c, bf, bg, i, bh, aa, bi, B int32
	var C, ab, ac, ad, j, ae, k, af, bj, D, bk, bl, bm, E, bn, ag int32
	var bo, bp, ah, bq, br, ai, bs, b, aj, l, bt, bu, bv, ak, n, F int32
	var al, am, o, p, an, bw, bx, ao, ap, aq, ar, by, G, as, at, bz int32
	var au, q, H, bA, av, r, I, aw, bB, bC, J, ax, ay, bD, K, az int32
	var aA, aB, s, bE, bF, bG, aC, t, L, aD, aE, u, v, aF, bH, bI int32
	var aG, aH, aI, aJ, bJ, N, aK, aL, bK, aM, w, O, bL, aN, x, P int32
	var aO, bM, bN, Q, aP, aQ, bO, R, aR, aS, bP, aT, y, bQ, bR, aU int32
	var S, T, z, U, aV, bS, bT, aW, e, aX, aY, bU, bV, bW, bX, aZ int32
	var a0, bY, V, a1, a2, bZ, b0, a3, W, A, a4, f, a5, X, b1, a6 int32
	var b2, b3, b4, b5, b6, b7, b8, a7, a8, b9, Y, a9, ba, ca int32
	bb = m.G0
	d = bb - 16
	m.G0 = d
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bc != 2 {
		goto i
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[15]))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bf == 8 {
		goto j
	}
	D = c
k:
	if D == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn9525(m, 3, 1, bl+16, 0, h)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
i:
	Z = 2
	Fn9524(m, Z, Z)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		goto b
	}
a:
	return
c:
	E = l0 - -64
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bn == 4 {
		goto m
	}
	bo = Fn9548(m, E, d+12, 2)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = br
o:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	b = *(*int32)(unsafe.Add(a, uint32(bs-8)))
	switch ai - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	Fn9533(m, 2, 9089345, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
j:
	if c == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if i == c {
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bh&1 != 0 {
		goto s
	}
	ad = i
t:
	j = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = base.B2i32(j == c)
	if j == c {
		k = ae
		goto d
	}
	if j != 0 {
		ad = j
		goto t
	}
	k = ae
d:
	af = k
u:
	if af != 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, _consts[15]))
	D = bj
	goto k
s:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if aa == 0 {
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)+288))
	B = bi
	C = aa - 1
w:
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	ac = base.B2i32(ab == c)
	if ab == c {
		k = ac
		goto d
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto w
	}
	k = ac
	goto d
v:
	af = 0
	goto u
l:
	Fn9525(m, 9, 1, 0, 18, h)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
m:
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	ai = ag
	goto o
n:
	ah = 0
	Fn9525(m, 9, 2, ah, ah, E)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
q:
	aT = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if bQ != 0 {
		goto x
	}
	if y < 2 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = y
	W = b0
	A = aT
y:
	if 0 < W {
		goto z
	}
	Y = a3
	a9 = W
A:
	ba = A + 1
	ca = base.I32_div_s(Y, int32(2))
	if ba < ca {
		a3 = Y
		W = a9
		A = ba
		goto y
	}
f:
	goto e
r:
	aB = 0
	Fn2094(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if bE != 0 {
		goto B
	}
	if s <= 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = s
	w = bK
	O = aB
C:
	if 2 <= w {
		goto D
	}
	R = aM
	aR = w
E:
	aS = O + 1
	if aS < R {
		aM = R
		w = aR
		O = aS
		goto C
	}
g:
	goto e
p:
	aj = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if bt != 0 {
		goto F
	}
	if l <= 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = l
	q = bz
	H = aj
G:
	if 2 <= q {
		goto H
	}
	K = au
	az = q
I:
	aA = H + 1
	if aA < K {
		au = K
		q = az
		H = aA
		goto G
	}
h:
	goto e
F:
	if l <= 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	ak = l
	n = bu
	F = aj
J:
	if 2 <= n {
		goto K
	}
	G = ak
	as = n
L:
	at = F + 1
	if at < G {
		ak = G
		n = as
		F = at
		goto J
	}
	goto h
K:
	al = 2
	am = *(*int32)(unsafe.Add(a, uint32(bv+F<<(uint(al)%32))))
	o = am
	p = am + n<<(uint(al)%32) - 4
	an = 0
M:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bx
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	ao = 4
	ap = 1
	aq = an + ap
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aq < ar>>(uint(ap)%32) {
		o = o + ao
		p = p - ao
		an = aq
		goto M
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = by
	as = ar
	goto L
H:
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(bA+H<<2)))
	r = av + q - 1
	I = 0
N:
	aw = I + av
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bB)
	J = 1
	ax = I + J
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ax < ay>>(uint(J)%32) {
		r = r - J
		I = ax
		goto N
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = bD
	az = ay
	goto I
B:
	if s <= 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	aC = s
	t = bF
	L = aB
O:
	if 2 <= t {
		goto P
	}
	N = aC
	aK = t
Q:
	aL = L + 1
	if aL < N {
		aC = N
		t = aK
		L = aL
		goto O
	}
	goto g
P:
	aD = 2
	aE = *(*int32)(unsafe.Add(a, uint32(bG+L<<(uint(aD)%32))))
	u = aE
	v = aE + t<<(uint(aD)%32) - 4
	aF = 0
R:
	bH = *(*int32)(unsafe.Add(a, uint32(u)))
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bI
	*(*int32)(unsafe.Add(a, uint32(v))) = bH
	aG = 4
	aH = 1
	aI = aF + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aI < aJ>>(uint(aH)%32) {
		u = u + aG
		v = v - aG
		aF = aI
		goto R
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = bJ
	aK = aJ
	goto Q
D:
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(bL+O<<2)))
	x = aN + w - 1
	P = 0
S:
	aO = P + aN
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bM)
	Q = 1
	aP = P + Q
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aP < aQ>>(uint(Q)%32) {
		x = x - Q
		P = aP
		goto S
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = bO
	aR = aQ
	goto E
x:
	if y < 2 {
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	S = y
	T = bR
	z = aT
T:
	if 0 < T {
		goto U
	}
	V = S
	a1 = T
V:
	a2 = z + 1
	bZ = base.I32_div_s(V, int32(2))
	if a2 < bZ {
		S = V
		T = a1
		z = a2
		goto T
	}
	goto f
U:
	U = 2
	aV = aU + (z^-1)<<(uint(U)%32)
	bS = *(*int32)(unsafe.Add(a, uint32(aV+S<<(uint(U)%32))))
	bT = *(*int32)(unsafe.Add(a, uint32(aU+z<<(uint(U)%32))))
	aW = 0
	e = aW
	aX = aW
W:
	aY = e + bT
	bU = *(*int32)(unsafe.Add(a, uint32(aY)))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(aV+bV<<2)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+e)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bX
	*(*int32)(unsafe.Add(a, uint32(e+bS))) = bU
	aZ = aX + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aZ < a0 {
		e = e + 4
		aX = aZ
		goto W
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = bY
	a1 = a0
	goto V
z:
	a4 = (A ^ -1) << 2
	f = 0
X:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	X = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(a5+A<<(uint(X)%32))))
	a6 = b1 + f
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(a5+b3<<(uint(X)%32)+a4)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+f))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(b6+b7<<(uint(X)%32)+a4)))
	*(*uint8)(unsafe.Add(a, uint32(b8+f))) = uint8(b2)
	a7 = f + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a7 < a8 {
		f = a7
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = b9
	a9 = a8
	goto A
}
func Fn1981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, p, c, q, r, i, s, j, t, u, v, w, x, y, z, A int32
	var B, C, k, D, f, d, e, E, F, G, H, I, J, K, L, l int32
	var g, n, o, b int32
	h = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	if l2 != 0 {
		goto e
	}
	y = Fn2047(m, l1+12, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		b = h
		goto a
	}
	A = Fn2048(m, l1+4112, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		b = h
		goto a
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	if C != 0 {
		b = 1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[19])))
	if 0 <= k {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[19]))) = -1
i:
	f = -1024
j:
	d = 0
	e = l1 + f
	E = Fn2047(m, e+1040, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		b = d
		goto a
	}
	G = Fn2047(m, e+2064, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		b = d
		goto a
	}
	I = Fn2047(m, e+3088, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		b = d
		goto a
	}
	if l2 != 0 {
		goto k
	}
d:
	l = f + 4
	if l != 0 {
		f = l
		goto j
	}
	g = 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n <= 0 {
		b = g
		goto a
	}
	o = n << 2
	if o == 0 {
		b = g
		goto a
	}
	base.MemoryFill(m, l1+3088, int32(0), o)
	b = g
a:
	m.G0 = c + 16
	return b
e:
	q = Fn2047(m, c+12, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[17])))
	if i != s {
		goto c
	}
	if i == 0 {
		goto l
	}
m:
	w = Fn2050(m, l1+4112, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto f
	}
c:
	b = 0
	goto a
b:
	return 0
l:
	j = l1 + 12
	t = Fn2048(m, j, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 256 < v {
		goto c
	}
	goto m
g:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k < D {
		goto i
	}
	goto h
k:
	K = Fn2047(m, e+7224, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		b = d
		goto a
	}
	goto d
	goto d
}
func Fn2112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, w, e, p, b, c, i, j, f, x, y, z, q, A, r, B int32
	var s, C, t, l, d, g, k, u, n, h, v int32
	o = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if w != o {
		return l2<<8 + l1<<16 + l3 + l4<<24
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < e {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	n = e
e:
	h = l0 + n<<2
	*(*int32)(unsafe.Add(a, uint32(h+1040))) = l2
	*(*int32)(unsafe.Add(a, uint32(h+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(h+2064))) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))) = l4
	*(*int32)(unsafe.Add(a, uint32(h+3088))) = 0
	return n
b:
	return v
c:
	p = -1
	b = l0 + 6200
	c = o
	i = p
	j = p
	f = 260100
f:
	x = *(*int32)(unsafe.Add(a, uint32(b-3112)))
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if c == y {
		d = i
		g = j
		k = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b-5160)))
	q = z - l2
	A = *(*int32)(unsafe.Add(a, uint32(b-6184)))
	r = A - l1
	B = *(*int32)(unsafe.Add(a, uint32(b-4136)))
	s = B - l3
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	t = C - l4
	l = q*q + r*r + s*s + t*t
	if f <= l {
		d = i
		g = j
		k = f
		goto a
	}
	if l != 0 {
		d = i
		g = c
		k = l
		goto a
	}
	v = c
	goto b
h:
	if d != -1 {
		n = d
		goto e
	}
	if e == 256 {
		v = g
		goto b
	}
	goto d
a:
	u = c + 1
	if e != u {
		b = b + 4
		c = u
		i = d
		j = g
		f = k
		goto f
	}
	goto h
g:
	d = c
	g = j
	k = f
	goto a
}
func Fn2474(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, v, e, w, x, y, i, f, j, z, A, g int32
	var k, l, n, B, C, D, E, F, o, G, h, b, H, I, J, K int32
	var L, N, O, P, p, d, Q, R, S, T, q int32
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	Fn2371(m, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = m.G0
	e = v - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	w = Fn26186(m, e+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	m.G0 = e + 16
	if w != 0 {
		goto f
	}
	i = 0
g:
	f = i & 65535
	j = Fn11256(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	Fn11262(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	g = 0
h:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	l = g & 65535
	n = c + 12
	B = Fn26186(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		h = k
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(l) < uint32(D-1) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 8
	h = 0
d:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < b {
		goto j
	}
	Fn9592(m, l1, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = g + 1
	if uint32(q&65535) < uint32(f) {
		g = q
		goto h
	}
c:
	m.G0 = c + 16
	return
e:
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
f:
	i = y - 1
	goto g
i:
	E = *(*int32)(unsafe.Add(a, _consts[22]))
	F = *(*int32)(unsafe.Add(a, _consts[23]))
	o = 1
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F+l<<(uint(o)%32)))))
	h = E + G<<(uint(o)%32)
	goto d
j:
	if uint32(b) <= 31 {
		goto k
	}
	if uint32(b+128) <= 8 {
		goto l
	}
	if uint32(b-65536) <= 34 {
		goto m
	}
	if uint32(b-65792) <= 32 {
		goto n
	}
	if uint32(b-66048) <= 13 {
		goto o
	}
	if uint32(b-66304) <= 21 {
		goto p
	}
	if uint32(b-66560) <= 8 {
		goto q
	}
	if b&-2 == 66816 {
		goto r
	}
	p = 9005711
s:
	d = p
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn2451(m, 0, b, 8576972, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
k:
	H = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[24])))
	d = H
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[25])))
	d = I
	goto b
m:
	J = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
	d = J
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[27])))
	d = K
	goto b
o:
	L = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[28])))
	d = L
	goto b
p:
	N = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[29])))
	d = N
	goto b
q:
	O = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[30])))
	d = O
	goto b
r:
	P = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[31])))
	p = P
	goto s
}
func Fn2481(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, e, h, r, s, t, f, i, j, c, u, g, k int32
	var v, w, d, l, x, y, n, z int32
	o = m.G0
	b = o - 32
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch p - 1 {
	case 0:
		goto a
	default:
	case 3:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	}
	Fn2451(m, l2, 1, 8601377, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if k == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = w
	l = k
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if x != 0 {
		goto h
	}
c:
	n = l - 1
	if n != 0 {
		d = d + (v<<1&8 ^ 24)
		l = n
		goto g
	}
	goto a
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = t - f
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if i < c {
		goto i
	}
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c + f
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = q - e
	if !(h <= 0) {
		s = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = e + 1
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(s)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	Fn2451(m, l2, 15, 8839044, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn2451(m, l2, 15, 8839044, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
j:
	base.MemoryCopy(m, f, j+16, c)
	goto k
h:
	Fn2481(m, d, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn2488(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, b, p, q, r, s, h, t, u, v, f, i, w, j, k int32
	var x, y, g, l, z, A, B, C, c, d, D, n, E int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2371(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if r == 8 {
		goto c
	}
	h = 0
d:
	t = Fn9561(m, q, h, 8701677, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	i = f - 32
	Fn2371(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f-24)))
	if j == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = f - 28
	l = Fn24949(m, j, y, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[33])) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < B {
		goto f
	}
	c = Fn27955(m, l)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	n = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(E)
b:
	m.G0 = b + 32
	return
a:
	return
c:
	h = l0 + 16
	goto d
e:
	k = 0
	Fn11869(m, k, 8597651, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	Fn2379(m, i, 8841072)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	base.MemoryCopy(m, n, l, c)
	goto h
}
func Fn2522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, A, b, i, B, j, C, e, D, E, k, l, F, n, o, p int32
	var q, G, f, r, c, s, g, t, u, H, v, h, I, w, J, x int32
	var K, L, N, y, O, z, P int32
	d = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	i = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != i {
		goto f
	}
	e = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto g
	}
	k = 1
	l = Fn9542(m, e, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l != 0 {
		f = l
		goto c
	}
	n = e
	o = k
	p = 9
	q = 4
h:
	Fn9525(m, p, o, 0, q, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	r = f + 16
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = 0
	if c == s {
		goto i
	}
	g = s
j:
	t = r + g
	u = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if u < 0 {
		goto d
	}
	if u == 13 {
		goto k
	}
l:
	v = g + 1
	if c != v {
		g = v
		goto j
	}
	h = c
e:
	if 0 <= h {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn2363(m, b+12, b+8, r, c, b+4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < w {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = Fn2543(m, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z != 0 {
		goto o
	}
p:
	if 0 <= y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	j = 1
	Fn9524(m, j, j)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		n = d
		o = d
		p = i
		q = 0
		goto h
	}
a:
	return
g:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	f = E
	goto c
i:
	h = c
	goto e
d:
	h = -1
	goto e
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if H == 10 {
		goto d
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[33])) = w
	Fn2372(m, 0, 9173030)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
r:
	Fn9438(m, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto s
o:
	Fn9438(m, z)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto b
}
func Fn2580(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, p, b, q, r, s, t, h, u, v, w, c, i, x, j, k int32
	var y, z, A, B, l, d, C, e, D, n, f, E, F, G, H, I int32
	var o, J, K int32
	_, _ = A, J
	g = 0
	p = m.G0
	b = p - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	Fn2371(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	if s == 8 {
		goto d
	}
	h = 0
e:
	u = Fn9561(m, r, h, 9067766, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	i = c - 16
	Fn2371(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if j == 0 {
		goto f
	}
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	A = Fn26653(m, b+12, j+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	d = base.I32_extend16_s(l)
	if l&17 != 0 {
		e = 0
		goto c
	}
	if d&2 != 0 {
		e = b + 18
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = C
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d < 0 {
		goto g
	}
	n = d >> 5
h:
	f = c - 12
	E = Fn2365(m, e, n, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[33])) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < H {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	o = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	J = Fn26647(m, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
d:
	h = l0 + 16
	goto e
f:
	k = 0
	Fn11869(m, k, 8817516, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	n = D
	goto h
i:
	Fn2379(m, i, 9164013)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 2
	goto j
}
func Fn2664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, b, p, q, r, s, h, t, u, v, f, i, w, j, k int32
	var x, y, g, l, z, A, B, C, c, d, D, n, E int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2371(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if r == 8 {
		goto c
	}
	h = 0
d:
	t = Fn9561(m, q, h, 8701677, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	i = f - 16
	Fn2371(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if j == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = f - 12
	l = Fn24949(m, j, y, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[33])) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < B {
		goto f
	}
	c = Fn27955(m, l)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	n = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(E)
b:
	m.G0 = b + 32
	return
a:
	return
c:
	h = l0 + 16
	goto d
e:
	k = 0
	Fn11869(m, k, 8597536, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	Fn2379(m, i, 8841072)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	base.MemoryCopy(m, n, l, c)
	goto h
}
func Fn2996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, p, f, y, g, z, A, h, i, q, r, s, b, c, d, B int32
	var C, t, D, E, u, F, G, v, H, I, j, k, l, n, w, J int32
	var K, o, x, L, N int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(-2-l3) < uint32(e) {
		goto a
	}
	p = l3 + e + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if uint32(y) < uint32(p) {
		goto c
	}
	h = e
	i = f
d:
	q = h + i
	if l3 == 0 {
		goto b
	}
	r = l3 & 3
	s = 0
	if 4 <= uint32(l3) {
		goto e
	}
	k = s
f:
	l = l2 + k
	n = i + (k + h)
	w = r
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(K)
	o = 1
	x = w - o
	if x != 0 {
		l = l + o
		n = n + o
		w = x
		goto g
	}
b:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+q))) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N + l3
a:
	return
c:
	g = Fn2983(m, l1, f, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = A
	i = g
	goto d
h:
	return
e:
	b = s
i:
	c = b + q
	d = l2 + b
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	t = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d+t))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(E)
	u = 2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+u))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(c+u))) = uint8(G)
	v = 3
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d+v))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(c+v))) = uint8(I)
	j = b + 4
	if l3&-4 != j {
		b = j
		goto i
	}
	if r == 0 {
		goto b
	}
	k = j
	goto f
}
func Fn3041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, q, r, g, s, t, u, v, h, w, x, y, c, z, d, f int32
	var i, A, j, e, B, C, D, E, k, F, l, n, G, H, I, J int32
	var K, o, p, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+51)))
	if r == 1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if u != 10 {
		c = l1
		goto b
	}
	Fn3067(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = Fn3066(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		c = h
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+52))
	return base.B2i32(y != 0)
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+24))
	A = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(A) < uint32(i) {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if j != 20 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3110(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(p)+51)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l2
	return 1
d:
	g = Fn3046(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto b
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	goto f
h:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B != 1 {
		l = e - 12
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		G = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = G
		H = *(*int32)(unsafe.Add(a, uint32(e-8)))
		*(*int32)(unsafe.Add(a, uint32(n)+16)) = H
		return 1
	}
	if j != 28 {
		goto i
	}
	k = e
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k - 12
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 2106
	return 1
i:
	C = Fn3046(m, l0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = E
	goto j
}
func Fn3605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, d, g, h, i, x, e, j, k, l, y, n, o, p, q, z int32
	var r, s, f, A, t, B, C, D, u, b, c, E, v, F int32
	w = m.G0
	d = w - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		goto b
	}
	e = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j == 6 {
		goto f
	}
	k = 1
	if j == k {
		goto b
	}
	l = Fn9542(m, e, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		s = l
		goto d
	}
	n = 9
	o = 5
	p = e
	q = k
g:
	Fn9525(m, n, q, 0, o, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
b:
	D = *(*int32)(unsafe.Add(a, _consts[37]))
	u = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b = Fn27955(m, u)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = c + 16
	if b != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(b+v))) = uint8(F)
	goto c
d:
	f = s + 16
	A = Fn27955(m, f)
	a = m.M
	t = Fn3935(m, f, A)
	a = m.M
	if t == 0 {
		goto j
	}
	C = 1
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(C)
	*(*int32)(unsafe.Add(a, _consts[37])) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
f:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == 0 {
		goto b
	}
	s = r
	goto d
e:
	h = 1
	i = 0
	Fn9524(m, i, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		n = h
		o = i
		p = 0
		q = 0
		goto g
	}
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Fn9533(m, 1, 8683484, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
h:
	base.MemoryCopy(m, v, u, b)
	goto i
}
func Fn3666(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, C, e, j, D, k, l, E, F, c, d, n, h, o, p int32
	var q, G, r, s, t, u, v, w, x, H, I, f, i, J, K, L int32
	var y, N, O, z, P, Q, A, R, S, B int32
	b = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto f
	}
	if g == 0 {
		goto g
	}
	e = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j != 6 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	c = b
	d = F
c:
	n = 0
	if g != 2 {
		f = n
		goto b
	}
	h = l0 - -64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if o == 6 {
		goto i
	}
	if o == 1 {
		f = n
		goto b
	}
	p = 2
	q = Fn9542(m, h, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q != 0 {
		f = q
		goto b
	}
	r = h
	s = p
	t = 5
j:
	u = r
	v = t
	w = s
	x = 9
k:
	Fn9525(m, x, w, 0, v, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
d:
	return
e:
	A = 0
	Fn8924(m, A, 8192, 8909201, A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[39]))
	if S != 0 {
		goto l
	}
	B = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto d
g:
	P = Fn3616(m, 0, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	goto e
b:
	i = Fn3616(m, f, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	if c != 0 {
		goto n
	}
	if d == 0 {
		goto e
	}
	N = Fn3668(m, d, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto o
	}
	z = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	return
i:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	f = I
	goto b
f:
	Fn9524(m, 0, 2)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		u = b
		v = 0
		w = b
		x = 1
		goto k
	}
a:
	return
h:
	switch j - 1 {
	case 0:
		c = b
		d = b
		goto c
	default:
	case 6:
		goto q
	}
	k = 1
	l = Fn9542(m, e, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		c = b
		d = l
		goto c
	}
	r = e
	s = k
	t = 27
	goto j
q:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	c = D
	d = b
	goto c
n:
	K = Fn3667(m, c, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto r
	}
	y = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	return
r:
	y = 3
	goto s
o:
	z = 3
	goto p
l:
	B = 2
	goto m
}
func Fn3788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, l, b, c, n, o, p, i, q, r, s, t, j, d, e int32
	var f, u, v, w, x, y, z, g, A int32
	_, _, _ = s, u, y
	h = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < h {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if b != 0 {
		goto h
	}
	if l0 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
c:
	g = 0
d:
	A = m.G0
	m.G0 = A + 32
	return g
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2767
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	u = Fn3789(m, d, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2768
	if l0 != 0 {
		goto c
	}
	if e != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, 0, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	g = 0
	goto d
f:
	d = j
	e = 1
	f = 0
	goto a
h:
	if uint32(b-65377) <= 62 {
		goto j
	}
	i = b
k:
	d = i
	e = h
	f = l0
	goto a
j:
	c = b - 65376
	if 62 < uint32(l0-65377) {
		goto b
	}
	if l0 == 65438 {
		goto l
	}
	if l0 != 65439 {
		goto b
	}
	if !(4 < uint32(b-65418)) {
		o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
		j = o + 12290
		goto f
	}
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	i = p | 12288
	goto k
l:
	if base.B2i32(4 < uint32(b-65418))&base.B2i32(15 <= uint32(b-65398)) == 0 {
		goto m
	}
	if c != 19 {
		goto b
	}
	d = 12532
	e = 1
	f = 0
	goto a
m:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	j = n + 12289
	goto f
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, 0, q)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		g = 0
		goto d
	}
e:
	return 0
}
func Fn3907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, g, q, j, b, k, h, r, l, i, c, e, s, o, t, d int32
	var f, u, p, v, w, x, y, z, A, B int32
	n = l0 + l1
	if l1 == 0 {
		b = n
		goto a
	}
	g = n
d:
	q = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if -65 < q {
		b = g
		goto a
	}
	j = g - 1
	if uint32(l0) < uint32(j) {
		g = j
		goto d
	}
	b = j
a:
	k = l2 + b
	if uint32(k) < uint32(l3) {
		goto e
	}
	d = l3 - b
	if 2 <= uint32(d) {
		goto f
	}
	if l3 == b {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[41])))
	return y
h:
	if i == b {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[41])))
	return B
e:
	if l2 == 0 {
		i = k
		goto b
	}
	h = k
j:
	r = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -65 < r {
		i = h
		goto b
	}
	l = h - 1
	if uint32(b) < uint32(l) {
		h = l
		goto j
	}
	i = l
b:
	c = i - b
	if uint32(c) < 2 {
		goto h
	}
	e = Fn9488(m, c, 1, 24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if c != 0 {
		goto k
	}
l:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(t)
	return e
c:
	return 0
k:
	base.MemoryCopy(m, o, b, c)
	goto l
f:
	f = Fn9488(m, d, 1, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	p = f + 16
	if d != 0 {
		goto m
	}
n:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(v)
	return f
m:
	base.MemoryCopy(m, p, b, d)
	goto n
g:
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	return w
i:
	z = *(*int32)(unsafe.Add(a, _consts[42]))
	return z
}
func Fn3961(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, n, o, p, c, d, q, r, e, f, s, t, g, h, u, v int32
	var i, j, w, x, k, l, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if n&64 == 0 {
		goto b
	}
c:
	Fn9597(m, l0, 8826753, 4, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c != 0 {
		goto d
	}
	d = 9355702
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	Fn9599(m, l0, 8822961, 7, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e != 0 {
		goto f
	}
	f = 9355702
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	Fn9599(m, l0, 8837524, 5, f, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g != 0 {
		goto h
	}
	h = 9355702
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	Fn9599(m, l0, 8836650, 8, h, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i != 0 {
		goto j
	}
	j = 9355702
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	Fn9599(m, l0, 8770918, 3, j, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k != 0 {
		goto l
	}
	l = 9355702
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Fn9599(m, l0, 8992615, 2, l, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9598(m, l0, 8745694, 7, 8770918)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9595(m, l0, 8735016, 10, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn9595(m, l0, 8737098, 6, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	Fn9595(m, l0, 8593813, 9, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	Fn9595(m, l0, 8537363, 5, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Fn9595(m, l0, 8814154, 4, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	Fn9595(m, l0, 8532859, 8, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	goto c
a:
	return
d:
	d = c
	goto e
f:
	f = e
	goto g
h:
	h = g
	goto i
j:
	j = i
	goto k
l:
	l = k
	goto m
}
func Fn3963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, l, n, o, g, p, q, h, r, i, s, t, e, f, u int32
	var v, w, x, y, z, A, d, B, C, D, E, j, F, G, H, k int32
	var I, J, K int32
	c = m.G0
	b = c + -64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -8
	if n == 8 {
		goto c
	}
	g = 0
d:
	p = Fn9561(m, l, g, 8719011, c+-32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h < 0 {
		goto e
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
	B = *(*int32)(unsafe.Add(a, uint32(d)+60))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= h {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = *(*int32)(unsafe.Add(a, uint32(d)+84))
	k = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k == 0 {
		goto i
	}
	Fn9571(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn3961(m, l1, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if r == 8 {
		goto j
	}
	i = 2
k:
	Fn9533(m, i, 9211118, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
j:
	i = 1
	goto k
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if E == 8 {
		goto l
	}
	j = 2
m:
	Fn9533(m, j, 8481998, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
l:
	j = 1
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3984(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, f, q, r, s, d, e, t, u, v, w, x int32
	var y, z, c, g, A, B, C, D, E, h, F, G, H, I, i, J int32
	var K, L, N, j, O, P, Q, R, k, S, T, U, V, W int32
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if o == 8 {
		goto d
	}
	f = 0
e:
	q = Fn9561(m, n, f, 9067766, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(w) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+28))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 48
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11869(m, 0, 8914978, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if E&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+108))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+116))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+108))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+112))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn4094(m, L, Q, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4256(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, d, h, i, j, k, l, b, n, o, p, q, r, s, e int32
	var t, u, f, v, w, x, y int32
	_ = x
	base.MemoryFill(m, int32(25543728), int32(0), int32(304))
	c = Fn9436(m, 32792)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 140737488355328
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	*(*int32)(unsafe.Add(a, _consts[46])) = c
	d = Fn11249(m, 25635220, 8842793, 12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+84))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	Fn11404(m, 22750592, i, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if l != 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[48]))
	n = Fn27948(m, b, 8728803)
	a = m.M
	if n == 0 {
		goto b
	}
	o = Fn27948(m, b, 8595974)
	a = m.M
	if o == 0 {
		goto b
	}
	p = Fn27948(m, b, 8729589)
	a = m.M
	if p == 0 {
		goto b
	}
	q = Fn27948(m, b, 8729580)
	a = m.M
	if q != 0 {
		goto c
	}
b:
	Fn11863(m, 2, 8899727, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if s != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[48]))
	t = Fn27948(m, e, 8728803)
	a = m.M
	if t != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[50])) = 9088367
	f = 0
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(f)
	Fn11515(m, 25639772, f, 3182)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return 0
	}
a:
	return 0
d:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if w != 0 {
		goto g
	}
h:
	return 0
e:
	u = Fn27948(m, e, 8766484)
	a = m.M
	if u != 0 {
		goto d
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	x = 25646808
	y = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[54])) = y
	*(*int32)(unsafe.Add(a, _consts[53])) = 3183
	goto h
}
func Fn4308(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, d, h, c, i, j, k, b, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	if l0 <= 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	e = Fn11253(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if g == 10 {
		goto c
	}
	c = l2
d:
	Fn11797(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	b = c
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9572(m, b, 8633544, 5, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn9572(m, b, 8633510, 5, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9572(m, b, 8866045, 4, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	switch l0 - 4 {
	case 0, 3, 4, 7:
		goto f
	default:
	case 6, 8:
		goto g
	case 13:
		goto h
	case 25:
		goto i
	}
b:
	return
a:
	return
j:
	j = Fn9640(m, d, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	b = d + 8
	goto e
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h != 0 {
		goto j
	}
	c = d + 8
	goto d
i:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Fn9572(m, b, 8884746, 4, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn9572(m, b, 8619185, 4, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn9572(m, b, 8890049, 3, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn9572(m, b, 8889756, 3, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn9572(m, b, 8498113, 6, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn9572(m, b, 8890049, 3, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn9572(m, b, 8889756, 3, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
}
func Fn4608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, B, o, C, d, D, e, b, E, F, f, G, p, H, i int32
	var j, q, r, s, g, t, h, u, I, k, J, K, L, l, N, O int32
	var P, Q, v, R, w, n, x, S, y, T, z, U int32
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 2 {
		goto f
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[55]))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 8 {
		goto g
	}
	k = b
h:
	if k == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9525(m, 3, 1, K+16, 0, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	o = 2
	Fn9524(m, o, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	return
c:
	l = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 4 {
		goto j
	}
	P = Fn9548(m, l, c+12, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
	v = 0
	Fn9525(m, 9, 2, v, v, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	if b == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if f == b {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if G&1 != 0 {
		goto k
	}
	s = f
l:
	g = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(g == b)
	if g == b {
		h = t
		goto d
	}
	if g != 0 {
		s = g
		goto l
	}
	h = t
d:
	u = h
m:
	if u != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	k = I
	goto h
k:
	p = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if p == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = H
	j = p - 1
o:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = base.B2i32(q == b)
	if q == b {
		h = r
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto o
	}
	h = r
	goto d
n:
	u = 0
	goto m
i:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(w-12)))
	if n == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= y {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	goto e
p:
	x = 0
	Fn11869(m, x, 8915411, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(w-8))) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
q:
	if n == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	z = T
u:
	if y < z {
		goto s
	}
	goto r
t:
	z = 0
	goto u
}
func Fn4783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, d, u, v, w, e, h, x, i, y int32
	var z, A, j, B, C, f, k, D, l, E, g, F, n, G, H, c int32
	_ = B
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	p = Fn8035(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	Fn8030(m, b, l1, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8037(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = -1
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	if u != 0 {
		c = d
		goto a
	}
	Fn4812(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[56]))
	if w != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if n&65280 != 0 {
		goto e
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	return 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h&64 != 0 {
		c = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	i = x - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i != 0 {
		c = d
		goto a
	}
	if h&128 != 0 {
		goto g
	}
	Fn9438(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = d
	goto a
g:
	Fn27978(m, e)
	a = m.M
	c = d
	goto a
d:
	A = *(*int32)(unsafe.Add(a, _consts[57]))
	j = 0
	B = Fn10001(m, A, j, 9255549, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if k&64 != 0 {
		c = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	l = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l != 0 {
		c = d
		goto a
	}
	if k&128 != 0 {
		goto h
	}
	Fn9438(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = d
	goto a
h:
	Fn27978(m, f)
	a = m.M
	c = d
	goto a
e:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
	goto f
}
func Fn4829(m *base.Module) {
	a := m.M
	var o, b, d, p, q, r, s, e, t, f, u, v, w, g, x, h int32
	var y, c, i, z, j, A, B, C, D, k, l, n int32
	o = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if o == 0 {
		goto b
	}
c:
	return
b:
	*(*int64)(unsafe.Add(a, _consts[59])) = 0
	b = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = b
	d = 25635220
	p = Fn11250(m, d, 9188239, 3)
	a = m.M
	*(*uint8)(unsafe.Add(a, _consts[61])) = uint8(base.B2i32(p != b))
	q = Fn11250(m, d, 8991601, 4)
	a = m.M
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(r)
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(base.B2i32(q != b))
	*(*uint16)(unsafe.Add(a, _consts[63])) = uint16(b)
	Fn11252(m, 25545332, 5, 3680, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn11252(m, 25545288, 5, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn11252(m, 25545380, 5, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if v == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	n = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = n
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(n)
	goto c
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, _consts[68]))
	g = Fn9493(m, w, 12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[69]))
	if h != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[70])) = g
	goto e
f:
	y = *(*int32)(unsafe.Add(a, _consts[71]))
	c = y
	i = h * 24
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if z != 0 {
		goto i
	}
j:
	k = 24
	l = i - k
	if l != 0 {
		c = c + k
		i = l
		goto h
	}
	goto g
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+60))
	B = Fn9493(m, A, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+224))
	*(*int32)(unsafe.Add(a, uint32(g+D*12)+8)) = B
	goto j
}
func Fn4837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, A, c, q, j, r, k, l, B, s, C, d, D, E, g, F int32
	var n, G, H, I, J, K, L, N, O, t, u, P, Q, R, h, e int32
	var S, T, v, w, o, U, i, V, f, W, X, x, y, z, Y, b int32
	_ = Q
	p = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	q = *(*int32)(unsafe.Add(a, _consts[72]))
	if q != 0 {
		d = q
		goto c
	}
	j = 0
	r = *(*int32)(unsafe.Add(a, _consts[73]))
	if r == j {
		d = j
		goto c
	}
	k = r
d:
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if s != 0 {
		k = s
		goto d
	}
	d = j
c:
	if d == 0 {
		goto g
	}
	g = d + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = 0
	G = Fn4827(m, g, F, l0, n, 8, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		b = p
		goto a
	}
	I = Fn9954(m, 9004884, 24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		goto h
	}
	N = Fn8907(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		b = -1
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	u = Fn9264(m, g, 8990680, 26, c+12, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if u == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		goto j
	}
	o = d
k:
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	i = Fn4831(m, u, o+16, U, l0, 0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		b = i
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if W&64 != 0 {
		b = i
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	x = X - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		b = i
		goto a
	}
	y = f
	z = i
l:
	Fn9438(m, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	b = z
a:
	m.G0 = c + 16
	return b
m:
	C = *(*int32)(unsafe.Add(a, uint32(l)+104))
	d = C
	goto c
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if B != 1 {
		goto m
	}
	goto f
g:
	D = Fn9494(m, 8644750)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = D
		b = -1
		goto a
	}
b:
	return 0
h:
	K = Fn9494(m, 8620860)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	b = -1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Q = Fn11843(m, l1, 0, 9278974, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	h = -1
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		b = h
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		b = h
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	v = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v == 0 {
		y = e
		z = h
		goto l
	}
	b = h
	goto a
j:
	o = w
	goto k
}
func Fn4915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, c, q, g, r, e, s, d, t, u, v, w, x, h, i, y int32
	var j, k, z, A, B, l, b, C, D, n, o, E, F, f, G, H int32
	var I int32
	_ = H
	p = m.G0
	c = p - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 1 {
		goto f
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch t - 4 {
	case 0:
		goto g
	default:
	case 5:
		goto h
	}
	w = Fn9548(m, d, c+28, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto i
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if h == 10 {
		goto j
	}
	j = d
	k = h
k:
	switch k&255 - 2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	case 8, 9, 13, 15:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 14:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	default:
		l = 8710061
	}
A:
	b = l
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	Fn8924(m, 0, 2, 8681033, c+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 4 {
		goto B
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	f = n
d:
	if 0 <= f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	Fn8924(m, 0, 2, 8958235, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, _consts[74])) = 8
c:
	m.G0 = c + 32
	return
f:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto c
	}
b:
	return
e:
	H = 25709124
	*(*int32)(unsafe.Add(a, _consts[75])) = 59
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	I = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[74])) = I
	goto c
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = F
	goto d
B:
	o = Fn11633(m, d, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	f = o
	goto d
h:
	u = Fn4916(m, d, c+28)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
y:
	l = 8704188
	goto A
m:
	b = 8779819
	goto a
l:
	b = 8799752
	goto a
t:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	b = 8493834
	goto a
x:
	b = 8894789
	goto a
w:
	b = 8890053
	goto a
q:
	b = 8414624
	goto a
v:
	b = 8837936
	goto a
u:
	b = 8838188
	goto a
s:
	b = 8868385
	goto a
p:
	b = 8757634
	goto a
o:
	b = 8493975
	goto a
n:
	b = 8459706
	goto a
r:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b = B + 16
	goto a
j:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	k = y
	goto k
}
func Fn5012(m *base.Module, l0 int32) {
	a := m.M
	var i, b, j, c, d, k, l, n, o, e, p, q, f, r, s, t int32
	var g, h, u, v, w, x, y, z, A, B, C, D int32
	_, _, _, _, _, _, _ = k, n, p, r, u, w, A
	i = m.G0
	b = i - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	switch j - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = t + 16
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	w = Fn11843(m, b+76, 0, 8413212, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, _consts[76]))
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = Fn9980(m, y, z, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9438(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = b + 80
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if e != 0 {
		goto f
	}
	f = 0
	r = Fn11843(m, b+76, f, 8793195, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if d != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	n = Fn11843(m, b+76, 0, 8889193, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d + 16
	k = Fn11843(m, b+76, 0, 9264408, b+48)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e + 16
	p = Fn11843(m, b+76, 0, 9263810, b - -64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	u = Fn11843(m, b+76, 0, 8413163, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, w, b, x, l, y, f, z, A, n, o, B, p, q, C, g int32
	var h, i, j, D, d, r, E, F, G, s, H, t, I, e, u, J int32
	var K, v, L, N, k int32
	c = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto f
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto g
	}
	n = 1
	o = Fn9542(m, f, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto b
	}
	g = f
	h = 4
	i = n
	j = 9
c:
	Fn9525(m, j, i, 0, h, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = -1
d:
	m.G0 = b + 16
	return k
h:
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r == 0 {
		k = -1
		goto d
	}
	E = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b, r+1, l2, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn5481(m, b, p, l1, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if s != 0 {
		goto i
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l5))) = N
	k = 0
	goto d
f:
	l = 2
	Fn9524(m, l, l)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		g = c
		h = c
		i = c
		j = 1
		goto c
	}
a:
	return 0
b:
	q = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 7 {
		goto h
	}
	g = q
	h = 6
	i = 2
	j = 9
	goto c
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	p = A
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l3 != 0 {
		goto k
	}
	t = 0
l:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = I
	u = s
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if J != 0 {
		goto n
	}
e:
	v = u - 1
	if v != 0 {
		e = e + (H<<1&8 ^ 24)
		u = v
		goto m
	}
	goto j
k:
	t = l1
	goto l
n:
	Fn5478(m, b, e, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, c, f, T, n, U, g, o, p, h, i, q, r, V, s int32
	var t, u, v, w, x, y, d, e, z, A, W, B, C, X, D, E int32
	var Y, F, G, Z, H, I, j, aa, ab, ac, J, ad, K, L, ae, af int32
	var k, N, ag, O, P, Q, ah, ai, aj, ak, R, al, am, an, l int32
	var ao, ap, aq, ar, as int64
	S = m.G0
	b = S - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	f = Fn9485(m, c<<4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	U = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(U) < uint32(c) {
		j = -1
		goto b
	}
	g = 0
	if c == g {
		j = g
		goto b
	}
	o = n + 48
	p = c & 3
	if p == 0 {
		goto f
	}
	h = f
	i = o
	q = p
g:
	ao = *(*int64)(unsafe.Add(a, uint32(i)))
	r = 8
	V = *(*int32)(unsafe.Add(a, uint32(i+r)))
	*(*int32)(unsafe.Add(a, uint32(h+r))) = V
	*(*int64)(unsafe.Add(a, uint32(h))) = ao
	s = 16
	t = i + s
	u = h + s
	v = q - 1
	if v != 0 {
		h = u
		i = t
		q = v
		goto g
	}
	w = u
	x = t
	y = c & -4
h:
	if uint32(c) < 4 {
		j = g
		goto b
	}
	d = w
	e = x
	z = y
i:
	ap = *(*int64)(unsafe.Add(a, uint32(e)))
	A = 8
	W = *(*int32)(unsafe.Add(a, uint32(e+A)))
	*(*int32)(unsafe.Add(a, uint32(d+A))) = W
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	B = 16
	aq = *(*int64)(unsafe.Add(a, uint32(e+B)))
	C = 24
	X = *(*int32)(unsafe.Add(a, uint32(e+C)))
	*(*int32)(unsafe.Add(a, uint32(d+C))) = X
	*(*int64)(unsafe.Add(a, uint32(d+B))) = aq
	D = 32
	ar = *(*int64)(unsafe.Add(a, uint32(e+D)))
	E = 40
	Y = *(*int32)(unsafe.Add(a, uint32(e+E)))
	*(*int32)(unsafe.Add(a, uint32(d+E))) = Y
	*(*int64)(unsafe.Add(a, uint32(d+D))) = ar
	F = 48
	as = *(*int64)(unsafe.Add(a, uint32(e+F)))
	G = 56
	Z = *(*int32)(unsafe.Add(a, uint32(e+G)))
	*(*int32)(unsafe.Add(a, uint32(d+G))) = Z
	*(*int64)(unsafe.Add(a, uint32(d+F))) = as
	H = -64
	I = z - 4
	if I != 0 {
		d = d - H
		e = e - H
		z = I
		goto i
	}
	j = g
b:
	if j == -1 {
		goto c
	}
	if c < 3 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa == 6 {
		goto j
	}
c:
	Fn9438(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = -1
d:
	m.G0 = b + 32
	return l
j:
	if l4 != 0 {
		goto k
	}
	J = 0
l:
	Fn5440(m, b+16, c, 9063836, 5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	K = 16
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn5441(m, b+K, L+K, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = f + 16
	N = c - 1
m:
	Fn5482(m, b+16, k, l1, J)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if l4 != 0 {
		goto n
	}
o:
	R = N - 1
	if R != 0 {
		k = k + 16
		N = R
		goto m
	}
	Fn9438(m, f)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		am = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(l2))) = am
		an = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(l3))) = an
		l = 0
		goto d
	}
a:
	return 0
f:
	w = f
	x = o
	y = c
	goto h
k:
	ac = 65535
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(ac)
	J = b + 14
	goto l
n:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	if P == 65535 {
		goto e
	}
	if O == P {
		goto e
	}
	Q = 0
	Fn8924(m, Q, 2, 9286742, Q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = -1
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(O)
	goto o
}
func Fn5363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, k, a, d, l, n, o, e, f, g, h, p, q, r, s, t int32
	var i, j int32
	c = 0
	k = m.G0
	a = k - 96
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = c
	d = -1
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = d
	*(*uint8)(unsafe.Add(b, uint32(a)+79)) = uint8(c)
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a - -64))) = a + 79
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = a + 92
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 88
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = a + 84
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = a + 80
	n = Fn9560(m, l, 8991419, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto b
	}
	j = d
c:
	m.G0 = a + 96
	return j
a:
	return 0
b:
	e = *(*int32)(unsafe.Add(b, uint32(a)+80))
	f = *(*int32)(unsafe.Add(b, uint32(a)+84))
	g = *(*int32)(unsafe.Add(b, uint32(a)+88))
	h = *(*int32)(unsafe.Add(b, uint32(a)+92))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+79)))
	if p == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = h
	s = Fn5471(m, l1, l4, l2, 9022547, 8935960, a+32)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = s
e:
	*(*int32)(unsafe.Add(b, uint32(l3))) = i
	j = 0
	goto c
d:
	*(*int32)(unsafe.Add(b, uint32(a+20))) = 3
	*(*int32)(unsafe.Add(b, uint32(a+16))) = 9026838
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = h
	q = Fn5471(m, l1, l4, l2, 9022547, 8554054, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = q
	goto e
}
func Fn5403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var i, a, c, j, k, l, d, n, e, o, p, q, r, s, t, u int32
	var v, w, x, y, f, z, A, g, B, C, D, h int32
	i = m.G0
	a = i - 80
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 0
	c = -1
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 52
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a + 40
	*(*int32)(unsafe.Add(b, uint32(a+24))) = a + 36
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 60
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 48
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 44
	k = Fn9560(m, j, 8701587, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
	h = c
c:
	m.G0 = a + 80
	return h
a:
	return 0
b:
	if l3 != 0 {
		goto d
	}
	d = 4
e:
	n = *(*int32)(unsafe.Add(b, uint32(a)+36))
	if n < 0 {
		goto f
	}
	e = d
g:
	o = Fn27955(m, l2)
	b = m.M
	Fn5440(m, a - -64, e, l2, o)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(a)+60))
	r = *(*int32)(unsafe.Add(b, uint32(a)+48))
	Fn5480(m, a - -64, q, r, l1, l6)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(a)+56))
	u = *(*int32)(unsafe.Add(b, uint32(a)+44))
	Fn5441(m, a - -64, t, u)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(a)+52))
	x = *(*int32)(unsafe.Add(b, uint32(a)+40))
	Fn5441(m, a - -64, w, x)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+36))
	if 0 <= f {
		goto h
	}
i:
	C = *(*int32)(unsafe.Add(b, uint32(a)+64))
	*(*int32)(unsafe.Add(b, uint32(l4))) = C
	D = *(*int32)(unsafe.Add(b, uint32(a)+68))
	*(*int32)(unsafe.Add(b, uint32(l5))) = D
	h = 0
	goto c
d:
	d = 5
	goto e
f:
	e = 3
	goto g
h:
	if l3 != 0 {
		goto j
	}
	g = f
k:
	Fn5476(m, a - -64, g)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	Fn5441(m, a - -64, 9022587, 5)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(a)+36))
	g = A
	goto k
}
func Fn5405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, c, n, o, p, q, e, f, g, r, h, i, s, j, t int32
	var u, v, w, x, y, z, A, B, C, D, k, E, F, d int32
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	c = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	o = Fn9560(m, n, 8709042, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if f <= 0 {
		d = c
		goto b
	}
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g <= r {
		goto c
	}
	h = g
d:
	i = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i <= s {
		goto e
	}
	j = i
f:
	Fn5440(m, b+32, f<<1+h+j|1, 9125081, 5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 <= u {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 <= y {
		goto i
	}
j:
	C = Fn5406(m, b+32, e, l1, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	d = 0
b:
	m.G0 = b + 48
	return d
a:
	return 0
c:
	h = 2
	goto d
e:
	j = 2
	goto f
g:
	Fn5441(m, b+32, 9022587, 5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5476(m, b+32, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
i:
	Fn5441(m, b+32, 9086251, 5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5476(m, b+32, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto j
k:
	Fn9438(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = c
	goto b
}
func Fn5424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, u, b, j, v, e, w, x, k, l, y, n, o, p, q, r int32
	var s, z, f, g, h, i, A, c, B, C, D, E, F, G, t int32
	d = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto e
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto f
	}
	k = 1
	l = Fn9542(m, e, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto c
	}
	f = e
	g = k
	h = 4
	i = 9
d:
	Fn9525(m, i, g, 0, h, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	t = -1
g:
	m.G0 = b + 16
	return t
b:
	Fn5440(m, b, c|2, 9044147, 6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn5481(m, b, n, l1, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn5478(m, b, l0 - -64, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	t = 0
	goto g
j:
	c = base.B2i32(s != 0)
	goto b
k:
	c = 0
	goto b
e:
	Fn9524(m, 2, 3)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		f = d
		g = d
		h = d
		i = 1
		goto d
	}
a:
	return 0
c:
	if j == 2 {
		c = 0
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if o == 3 {
		c = 1
		goto b
	}
	p = 2
	if o == p {
		goto k
	}
	q = 3
	r = l0 + 80
	s = Fn9545(m, r, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if s != 2 {
		goto j
	}
	f = r
	g = q
	h = p
	i = 9
	goto d
f:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	n = x
	goto c
h:
	Fn5441(m, b, 9049380, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
	goto i
}
func Fn5593(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, k, y, z, l, A, B, e, f, n, o, C int32
	var g, h, p, i, q, D, E, F, r, c, d, G, H, s, I, j int32
	var J, t, K int32
	u = m.G0
	b = u - 32
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if w == 8 {
		goto c
	}
	k = 0
d:
	y = Fn9561(m, v, k, 9041271, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if y == -1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if A == 8 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 32
	return
c:
	k = l0 + 16
	goto d
e:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if n < o {
		goto j
	}
k:
	c = 0
l:
	if c == 0 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 10 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if t&65280 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	e = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if e != 0 {
		goto i
	}
	goto h
j:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = C
	h = n
	p = o
o:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i != f {
		goto p
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = F - h
	goto l
b:
	r = p - 1
	if r != 0 {
		g = g + 4
		h = h - 16
		p = r
		goto o
	}
	goto k
p:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if q != D {
		goto b
	}
	E = Fn27942(m, f+16, i+16, q)
	a = m.M
	if E != 0 {
		goto b
	}
	goto q
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if s&65280 == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	goto a
}
func Fn5920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, b, f, o, g, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, c, h, C, i, D, e, E, F, G, d, j, H, k int32
	var I, J int32
	var K int64
	_ = E
	Fn5921(m, l0, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(n)+108))
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto f
	}
	Fn9438(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn5437(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9438(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn11312(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	Fn11312(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn9438(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h&64 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	i = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	if h&128 != 0 {
		goto g
	}
	Fn9438(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80])))
	if e == 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if K != 0 {
		goto h
	}
	d = e
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	k = H - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	if j&128 != 0 {
		goto j
	}
	Fn9438(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	if l1 != 0 {
		goto k
	}
e:
	return
a:
	return
f:
	Fn27978(m, b)
	a = m.M
	goto b
g:
	Fn27978(m, c)
	a = m.M
	goto c
h:
	E = Fn11308(m, 25636484, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80])))
	d = G
	goto i
j:
	Fn27978(m, d)
	a = m.M
	goto d
k:
	Fn9438(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, S, T, U, V, k, q, r, s, W, c, t, X, Y int32
	var Z, g, aa, ab, d, e, ac, u, ad, ae, v, af, ag, ah, l, w int32
	var h, n, x, y, z, o, f, ai, A, B, aj, i, C, D, ak, E int32
	var F, al, G, H, p, I, J, j, K, L, am, N, O, P int32
	_ = Y
	Q = m.G0
	b = Q - 16
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	S = Fn9560(m, R, 8389964, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if q == 10 {
		goto d
	}
	c = k
	t = q
e:
	if t&255 != 6 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aa != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = Fn9485(m, d&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = e + 16
	if d != 0 {
		goto i
	}
j:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ae != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	l = ah
m:
	w = l + 16
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = 0
	if h == n {
		goto b
	}
	x = h & 3
	y = 1
	if 4 <= uint32(h) {
		goto n
	}
	I = y
	J = n
o:
	j = w + J
	K = I
	L = x
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	N = K + am
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(N)
	O = 1
	P = L - O
	if P != 0 {
		j = j + O
		K = int32(uint32(N) >> 8)
		L = P
		goto p
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	U = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn6476(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = r + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	c = s
	t = W
	goto e
f:
	X = *(*int32)(unsafe.Add(a, _consts[82]))
	Y = Fn9980(m, X, 8916714, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
g:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ab) < 2 {
		l = g
		goto m
	}
	goto h
i:
	base.MemoryCopy(m, u, g+16, d)
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = af - 1
	goto l
n:
	z = y
	o = n
q:
	f = w + o
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	A = z + ai
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(A)
	B = f + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	i = 8
	C = aj + int32(uint32(A)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	D = f + 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	E = ak + int32(uint32(C)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	F = f + 3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = al + int32(uint32(E)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
	H = int32(uint32(G) >> (uint(i) % 32))
	p = o + 4
	if h&-4 != p {
		z = H
		o = p
		goto q
	}
	if x == 0 {
		goto b
	}
	I = H
	J = p
	goto o
}
func Fn6547(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s, e, t, u, v, w, x, c, y, z int32
	var A, d, B, f, C, g, D, h, i, E, j, F, k, G, l int32
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	p = Fn9560(m, o, 8514385, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != t {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = m.G0
	c = x - 16
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(z)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(A)
	if e != 0 {
		goto f
	}
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G + (l + l) - 1
c:
	m.G0 = b + 32
	return
a:
	return
d:
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn6476(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
e:
	u = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn9536(m, u, 1, 8736703, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
f:
	d = e - 1
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(C+d))))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(D+d))))
	i = 8
	E = B | f&int32(uint32(g-h)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(E)
	j = 1
	F = f & int32(uint32(g^h-j)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(F)
	k = d - j
	if k != -1 {
		d = k
		goto g
	}
	goto b
	goto b
}
func Fn6591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, S, T, l, U, V, c, t, W, u int32
	var v, f, X, n, g, w, h, x, y, z, d, o, A, i, e, Y int32
	var j, Z, aa, B, C, ab, ac, ad, D, E, ae, af, ag, F, G, ah int32
	var ai, aj, p, q, k, r, H, ak, al, am, s, I, an, J, K, ao int32
	var ap, aq int32
	var ar int64
	_ = ap
	L = m.G0
	b = L - 32
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	P = Fn9560(m, N, 8556645, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	l = base.I32_wrap_i64(ar)
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	c = V - 256
	t = c + 228
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if W != 0 {
		goto e
	}
	v = 0
f:
	if l != 0 {
		goto g
	}
h:
	if v == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[82]))
	ap = Fn9980(m, ao, 8590594, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	R = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn6476(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	Fn27371(m, c)
	a = m.M
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c+224))) = u
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	v = -1
	goto f
g:
	f = c + 224
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	n = X
	g = 0
i:
	if n == 168 {
		goto j
	}
	h = n
k:
	x = g + T
	y = 168 - h
	z = l - g
	if uint32(y) < uint32(z) {
		goto l
	}
	d = z
m:
	o = 0
	if d == o {
		goto c
	}
	A = d & 3
	if 4 <= uint32(d) {
		goto n
	}
	q = o
o:
	k = c + (h + q)
	r = x + q
	H = A
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	am = ak ^ al
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(am)
	s = 1
	I = H - s
	if I != 0 {
		k = k + s
		r = r + s
		H = I
		goto p
	}
c:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	J = an + d
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	K = g + d
	if uint32(K) < uint32(l) {
		n = J
		g = K
		goto i
	}
	goto h
j:
	Fn27371(m, c)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	h = w
	goto k
l:
	d = y
	goto m
n:
	i = o
q:
	e = i + (c + h)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = x + i
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aa = Y ^ Z
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aa)
	B = 1
	C = e + B
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+B))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ad)
	D = 2
	E = e + D
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j+D))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ag)
	F = 3
	G = e + F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j+F))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aj)
	p = i + 4
	if d&-4 != p {
		i = p
		goto q
	}
	if A == 0 {
		goto c
	}
	q = p
	goto o
}
func Fn6595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, S, T, l, U, V, c, t, W, u int32
	var v, f, X, n, g, w, h, x, y, z, d, o, A, i, e, Y int32
	var j, Z, aa, B, C, ab, ac, ad, D, E, ae, af, ag, F, G, ah int32
	var ai, aj, p, q, k, r, H, ak, al, am, s, I, an, J, K, ao int32
	var ap, aq int32
	var ar int64
	_ = ap
	L = m.G0
	b = L - 32
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	P = Fn9560(m, N, 8556645, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	l = base.I32_wrap_i64(ar)
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	c = V - 256
	t = c + 228
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if W != 0 {
		goto e
	}
	v = 0
f:
	if l != 0 {
		goto g
	}
h:
	if v == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[82]))
	ap = Fn9980(m, ao, 8590594, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	R = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn6476(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	Fn27371(m, c)
	a = m.M
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c+224))) = u
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	v = -1
	goto f
g:
	f = c + 224
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	n = X
	g = 0
i:
	if n == 136 {
		goto j
	}
	h = n
k:
	x = g + T
	y = 136 - h
	z = l - g
	if uint32(y) < uint32(z) {
		goto l
	}
	d = z
m:
	o = 0
	if d == o {
		goto c
	}
	A = d & 3
	if 4 <= uint32(d) {
		goto n
	}
	q = o
o:
	k = c + (h + q)
	r = x + q
	H = A
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	am = ak ^ al
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(am)
	s = 1
	I = H - s
	if I != 0 {
		k = k + s
		r = r + s
		H = I
		goto p
	}
c:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	J = an + d
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	K = g + d
	if uint32(K) < uint32(l) {
		n = J
		g = K
		goto i
	}
	goto h
j:
	Fn27371(m, c)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	h = w
	goto k
l:
	d = y
	goto m
n:
	i = o
q:
	e = i + (c + h)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = x + i
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aa = Y ^ Z
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aa)
	B = 1
	C = e + B
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+B))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ad)
	D = 2
	E = e + D
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j+D))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ag)
	F = 3
	G = e + F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j+F))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aj)
	p = i + 4
	if d&-4 != p {
		i = p
		goto q
	}
	if A == 0 {
		goto c
	}
	q = p
	goto o
}
func Fn6616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, u, d, v, w, f, g, h, i, j, x, k int32
	var y, z, A, l, B, C, n, e, D, c, E, F, o, G, H, p int32
	_ = G
	q = m.G0
	b = q - 48
	m.G0 = b
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	t = Fn9560(m, s, 8989332, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch v - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	Fn9530(m, 1, 34, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	B = Fn11253(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n == 0 {
		goto b
	}
	e = n
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	o = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	G = Fn11283(m, D, c, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p != 0 {
		e = p
		goto f
	}
	goto b
e:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	l = A
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if h != 0 {
		goto i
	}
	i = 128
j:
	j = Fn10036(m, f, g, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j != 0 {
		l = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if h != 0 {
		goto k
	}
	k = 9355702
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	Fn8924(m, 0, 2, 8558225, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	i = g
	goto j
k:
	k = 8935716
	goto l
g:
	o = 6
	goto h
}
func Fn6622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, c, g, r, s, h, t, u, d, i, v, w int32
	var f, j, x, y, k, e, z, A, B, l int32
	var C int64
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	p = Fn9560(m, o, 9289563, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != -1 {
		goto c
	}
d:
	m.G0 = b + 16
	return
a:
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[85]))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = c
	j = w
g:
	if j&64 == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if y&64 != 0 {
		goto j
	}
	k = 262
k:
	l = k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto d
f:
	e = Fn9460(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	C = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = C
	B = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(B)
	l = 262
	goto l
e:
	if c == 0 {
		d = g
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		d = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		d = g
		goto b
	}
	Fn9438(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = u
b:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[85])) = d
	f = d
	j = i
	goto g
m:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	goto n
h:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	goto i
j:
	k = 6
	goto k
}
func Fn6684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, e, f, g, h, p, q, r, i, j, k, s, l, t, u, n int32
	var v, w, b, x, y, d, z, A, B, C, D, E, c int32
	var F int64
	o = m.G0
	e = o - 16
	m.G0 = e
	f = l0 - 56
	g = l0 - 24
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto d
	}
	if l2 != 3 {
		j = h
		goto e
	}
f:
	q = Fn6634(m, 1, l0, l1, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		c = 25636024
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto c
	}
	j = i
e:
	if l1 == 0 {
		goto g
	}
	k = l1
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = 0
	Fn10032(m, j, l0, s, l3, 1, k, l, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if u != 0 {
		goto i
	}
	n = 25636024
j:
	c = n
a:
	m.G0 = e + 16
	return c
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = Fn6638(m, f, C, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = D
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = Fn6638(m, f, w, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if 5 < uint32(l2) {
		c = b
		goto a
	}
	if int32(1)<<(uint(l2)%32)&38 == 0 {
		c = b
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y == 10 {
		c = b
		goto a
	}
	if b == 25636024 {
		c = b
		goto a
	}
	d = Fn9460(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	c = b
	goto a
d:
	if l2 != 3 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if p != 0 {
		goto f
	}
	goto c
b:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	k = e
	goto h
i:
	n = l3
	goto j
}
func Fn7033(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, c, t, h, u, i, d, j, v, w, x int32
	var y, e, z, A, B, C, D, E, k, F, G, H, I, J, f, K int32
	var L, N, O, l, P, Q, R, S, n, T, U, V, g, W, X, Y int32
	var Z, aa, ab int32
	_ = W
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	r = Fn9560(m, p, 9067766, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if t == -1 {
		goto e
	}
	i = c - 40
	d = c - 24
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+64))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c-96)))
	if e != 0 {
		goto f
	}
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn6641(m, i, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+64))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	m.T0[G].(func(*base.Module, int32))(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(c-96)))
	if f != 0 {
		goto i
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(l)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto k
	}
d:
	g = c - 120
l:
	W = Fn7034(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if Y != aa {
		goto l
	}
	Fn7035(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
e:
	h = 0
	Fn11869(m, h, 8922423, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn6641(m, i, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto h
f:
	z = *(*int32)(unsafe.Add(a, uint32(e)+64))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	goto g
i:
	K = *(*int32)(unsafe.Add(a, uint32(f)+64))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	goto j
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(n)+64))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.T0[U].(func(*base.Module, int32))(m, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7088(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, c, t, u, v, h, w, i, x, y, d, e, j int32
	var z, f, g, A, B, C, k, D, l, E, n, F, G, o, p, H int32
	var I, J, K, L, N, O, P, Q, R int32
	_, _, _, _ = B, F, I, Q
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = Fn11253(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	v = *(*int32)(unsafe.Add(a, uint32(c-40)))
	h = Fn11256(m, v<<1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int32)(unsafe.Add(a, uint32(c-44)))
	if i != 0 {
		goto c
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = Fn11300(m, H, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn11536(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn11343(m, K, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = Fn11300(m, P, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return
b:
	Fn9523(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto e
	}
a:
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(c-56)))
	y = *(*int32)(unsafe.Add(a, uint32(c-48)))
	d = y
	e = h
	j = i
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if z != 0 {
		goto g
	}
	o = e
h:
	p = j - 1
	if p != 0 {
		d = d + (x<<1&8 ^ 24)
		e = o
		j = p
		goto f
	}
	goto d
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	B = Fn11300(m, e, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = f + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if D != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = Fn11300(m, n, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = n
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E + 1
	goto j
}
func Fn7416(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, z, c, o, d, A, p, e, B, f, C, D, q, r, E, s int32
	var g, F, t, u, v, w, h, i, j, k, G, H, I, J, l, K int32
	var L, x, n, N, O, y, P, Q, R, S int32
	b = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	o = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(d) <= uint32(o) {
		goto e
	}
	p = l0 + 48
	e = 9
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != e {
		goto f
	}
	f = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 6 {
		goto g
	}
	q = 2
	r = Fn9542(m, f, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r != 0 {
		s = r
		goto c
	}
	u = q
	v = e
	w = 4
h:
	h = u
	i = f
	j = v
	k = w
d:
	Fn9525(m, j, h, 0, k, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
i:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, _consts[89]))
	J = *(*int32)(unsafe.Add(a, _consts[90]))
	l = Fn11501(m, H, 8834811, I, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	Fn9208(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = 0
	n = Fn9244(m, l, x, x, c+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn9211(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if n == 0 {
		goto j
	}
	if g != 0 {
		goto k
	}
	y = 0
l:
	P = Fn7769(m, n, s+16, g, y, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn9438(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if P != -3 {
		goto b
	}
	Fn9517(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	Fn9524(m, 2, -1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		h = 0
		i = b
		j = 1
		k = b
		goto d
	}
a:
	return
f:
	h = o
	i = p
	j = e
	k = 14
	goto d
c:
	g = d - 2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if F&8 == 0 {
		goto i
	}
	if g != 0 {
		goto m
	}
	t = 2
n:
	u = t
	v = 10
	w = b
	goto h
g:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	s = D
	goto c
m:
	t = d
	goto n
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	y = l0 + 80
	goto l
}
func Fn7552(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, B, c, e, l, C, f, D, E, n, o, F, p, g, G, H int32
	var q, I, J, h, r, s, t, K, i, j, k, u, v, w, x, L int32
	var N, d, O, y, z, P, Q, A int32
	b = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-4) <= 4294967292 {
		goto f
	}
	f = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto g
	}
	n = 1
	o = Fn9542(m, f, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto c
	}
	i = f
	j = n
	k = 4
d:
	u = 9
	v = i
	w = k
	x = j
h:
	Fn9525(m, u, x, 0, w, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	return
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto j
	}
	y = 0
k:
	z = Fn7544(m, p, 1, O, y)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	Q = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if Q&64 != 0 {
		goto l
	}
	A = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	goto i
n:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	d = N
	goto b
f:
	l = 1
	Fn9524(m, l, 3)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		u = l
		v = b
		w = b
		x = b
		goto h
	}
a:
	return
c:
	if e == 1 {
		d = b
		goto b
	}
	g = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto o
	}
	q = 2
	I = Fn9548(m, g, c+12, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto e
	}
	i = g
	j = q
	k = 0
	goto d
g:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	p = E
	goto c
e:
	if e != 3 {
		d = b
		goto b
	}
	h = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r == 6 {
		goto n
	}
	if r == 1 {
		d = b
		goto b
	}
	s = 3
	t = Fn9542(m, h, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto b
	}
	i = h
	j = s
	k = 5
	goto d
o:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	goto e
j:
	y = d + 16
	goto k
l:
	A = 6
	goto m
}
func Fn7576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, F, b, u, G, H, l, v, I, e, h, c, J, d, K, L int32
	var N, O, w, n, P, x, i, Q, y, j, k, R, S, o, z, T int32
	var A, B, U, C, D, V, p, q, r, E, s, t, W, f int32
	g = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	if l1 != 0 {
		goto f
	}
g:
	u = 0
	G = Fn9248(m, l0, u, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		f = g
		goto b
	}
	l = 0
	v = Fn9244(m, l0, l, l, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if v == 0 {
		f = g
		goto b
	}
	e = v
	h = g
	c = g
h:
	J = *(*int32)(unsafe.Add(a, _consts[91]))
	if J != 0 {
		C = h
		D = c
		goto c
	}
	d = Fn9494(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	L = Fn27919(m, e, 8954480, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 2 {
		j = h
		k = c
		goto d
	}
	O = Fn27955(m, d)
	a = m.M
	w = Fn27943(m, d, 95, O+1)
	a = m.M
	if w != 0 {
		goto i
	}
	n = d
j:
	P = Fn27948(m, 8737465, n)
	a = m.M
	if P == 0 {
		goto k
	}
	i = h
l:
	Q = Fn27948(m, 8478678, n)
	a = m.M
	if Q != 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		A = y
		B = i
		goto e
	}
	j = 0
	k = y
d:
	Fn9438(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 0
	z = Fn9244(m, l0, o, o, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if z != 0 {
		e = z
		h = j
		c = k
		goto h
	}
	p = j
	q = k
n:
	r = 0
	E = base.B2i32(p == r) | base.B2i32(q == r)
	if E != 0 {
		goto o
	}
	s = 16
p:
	if l1 == 0 {
		f = s
		goto b
	}
	if E != 0 {
		f = s
		goto b
	}
	t = Fn9493(m, 1, 24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	f = 16
b:
	m.G0 = b + 16
	return f
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto g
a:
	return 0
c:
	Fn9438(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = C
	q = D
	goto n
q:
	Fn9438(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	C = B
	D = A
	goto c
e:
	goto q
i:
	n = w + 1
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
		A = c
		B = x
		goto e
	}
	i = x
	goto l
m:
	j = i
	k = c
	goto d
o:
	s = r
	goto p
}
func Fn7594(m *base.Module, l0 int32) {
	a := m.M
	var k, b, l, n, o, e, p, c, q, f, g, d, r, s, h, t int32
	var u, v, w, x, y, z, A, B, i, C, D, E, F, G, H, I int32
	var J, j, K, L, N int32
	_, _ = A, H
	k = m.G0
	b = k - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l == 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, _consts[92]))
	if o == 0 {
		goto f
	}
	Fn7596(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	Fn7597(m, 1, b - -64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[92]))
	if z != 0 {
		goto c
	}
	A = Fn8985(m, 9329696, 9)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i != 0 {
		goto g
	}
	Fn7596(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8671076
	Fn7598(m, 2, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[92]))
	if G == 0 {
		goto h
	}
i:
	Fn9028(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, _consts[92]))
	if K == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn7595(m, 9313814, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if n == 0 {
		goto j
	}
	goto e
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = Fn27955(m, e)
	a = m.M
	c = Fn7984(m, e, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = c + 16
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto l
	}
m:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn7595(m, 9336077, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto c
	}
a:
	return
l:
	d = f
n:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(s)
	h = d + 1
	if uint32(h) < uint32(f+g) {
		d = h
		goto n
	}
	goto m
g:
	m.T0[i].(func(*base.Module, int32))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	H = Fn8985(m, 9329696, 9)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn7595(m, 9328670, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, l, n, o, p, q, r, s, b, t, e, u, v, w, c int32
	var x, f, y, d, z, g, A int32
	var h, i float64
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if j != 5 {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(h, h) != 0 {
		goto c
	}
	Fn9533(m, 2, 9074704, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if l != 5 {
		goto d
	}
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(i, i) != 0 {
		goto d
	}
	Fn9533(m, 3, 9074704, 0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
d:
	o = Fn11676(m, l3, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto e
	}
	r = Fn11676(m, l3, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto f
	}
	v = Fn11676(m, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if g&65280 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
b:
	return
e:
	Fn9533(m, 2, 9227401, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
f:
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if e&65280 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if f&65280 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	return
}
func Fn7813(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, k, z, l, n, A, B, c, C, D, E, F, o, p int32
	var q, r, d, e, G, s, t, H, I, f, g, h, i, J, K, j int32
	var L, u, N, O, P, Q, v, R, w int32
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto e
	}
	n = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 9 {
		goto f
	}
g:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[56]))
	if p != 0 {
		goto h
	}
	q = 9
i:
	if p != 0 {
		goto j
	}
	r = 14
k:
	f = o
	g = q
	h = n
	i = r
b:
	Fn9525(m, g, f, 0, i, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn9208(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if j == 0 {
		goto m
	}
	P = Fn9238(m, e, 3, 2, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = P
n:
	Fn9211(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if v != 0 {
		goto o
	}
	w = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto l
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = K
	goto c
e:
	k = 2
	Fn9524(m, k, k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		l = 0
		f = l
		g = 1
		h = 0
		i = l
		goto b
	}
a:
	return
d:
	d = l0 - -64
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto r
	}
	t = 2
	H = Fn9548(m, d, b+12, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto q
	}
	f = t
	g = 9
	h = d
	i = 0
	goto b
f:
	B = *(*int32)(unsafe.Add(a, _consts[89]))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B == C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[90]))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D == E {
		goto d
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto g
h:
	q = o
	goto i
j:
	r = 0
	goto k
r:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	j = s
	goto c
m:
	u = 0
	N = Fn9238(m, e, 3, u, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = N
	goto n
o:
	w = -1
	goto p
}
func Fn7814(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, i, y, j, k, z, A, c, B, C, D, E, l, n int32
	var o, p, d, q, F, r, s, G, H, e, f, g, h, I, J, t int32
	var K, L, N, u, O, P, v int32
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto f
	}
	k = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 9 {
		goto g
	}
h:
	l = 1
	n = *(*int32)(unsafe.Add(a, _consts[56]))
	if n != 0 {
		goto i
	}
	o = 9
j:
	if n != 0 {
		goto k
	}
	p = 14
l:
	e = l
	f = o
	g = k
	h = p
b:
	Fn9525(m, f, e, 0, h, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
d:
	if t <= 0 {
		goto m
	}
	Fn9208(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = Fn9238(m, q, 5, N, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9211(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if u <= 0 {
		goto n
	}
	v = u
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto c
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = J
	goto d
f:
	i = 2
	Fn9524(m, i, i)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		j = 0
		e = j
		f = 1
		g = 0
		h = j
		goto b
	}
a:
	return
e:
	d = l0 - -64
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto q
	}
	s = 2
	G = Fn9548(m, d, b+12, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto p
	}
	e = s
	f = 9
	g = d
	h = 0
	goto b
g:
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == B {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[90]))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == D {
		goto e
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	o = l
	goto j
k:
	p = 0
	goto l
q:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	t = r
	goto d
m:
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
n:
	v = -1
	goto o
}
func Fn7815(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, k, A, l, n, B, C, c, D, E, F, G, o, p int32
	var q, r, d, e, H, s, t, I, J, f, g, h, i, K, L, j int32
	var N, u, O, P, v, Q, R, w, S, x int32
	y = m.G0
	b = y - 16
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto e
	}
	n = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 9 {
		goto f
	}
g:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[56]))
	if p != 0 {
		goto h
	}
	q = 9
i:
	if p != 0 {
		goto j
	}
	r = 14
k:
	f = o
	g = q
	h = n
	i = r
b:
	Fn9525(m, g, f, 0, i, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn9208(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if j == 0 {
		goto m
	}
	v = 2
	Q = Fn9238(m, e, v, v, b+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = Q
n:
	Fn9211(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if w != 0 {
		goto o
	}
	x = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto l
q:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = L
	goto c
e:
	k = 2
	Fn9524(m, k, k)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		l = 0
		f = l
		g = 1
		h = 0
		i = l
		goto b
	}
a:
	return
d:
	d = l0 - -64
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto r
	}
	t = 2
	I = Fn9548(m, d, b+12, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto q
	}
	f = t
	g = 9
	h = d
	i = 0
	goto b
f:
	C = *(*int32)(unsafe.Add(a, _consts[89]))
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[90]))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == F {
		goto d
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	q = o
	goto i
j:
	r = 0
	goto k
r:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	j = s
	goto c
m:
	u = 0
	O = Fn9238(m, e, 2, u, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = O
	goto n
o:
	x = -1
	goto p
}
func Fn7909(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, G, b, i, H, j, k, I, J, l, n, o, c, p, K int32
	var q, r, L, N, s, t, u, d, v, O, w, x, P, Q, y, z int32
	var A, B, R, e, f, C, D, E, F, S int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-5) <= 4294967293 {
		goto d
	}
	b = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i != 6 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	l = J
f:
	n = l
	o = 0
g:
	c = l0 - -64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if p != 6 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	s = N
i:
	t = s
	u = 0
j:
	d = l0 + 80
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if v != 6 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	y = Q
l:
	z = y
	A = 0
m:
	if h != 3 {
		goto n
	}
	B = 0
o:
	Fn7910(m, l1, o, n, u, t, A, z, B, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
c:
	Fn9525(m, F, E, 0, C, D)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
d:
	Fn9524(m, 3, 4)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		C = 0
		D = g
		E = g
		F = 1
		goto c
	}
a:
	return
b:
	C = 26
	D = e
	E = f
	F = 9
	goto c
e:
	if i == 7 {
		goto p
	}
	j = 1
	k = Fn9542(m, b, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k != 0 {
		l = k
		goto f
	}
	e = b
	f = j
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	n = 0
	o = H
	goto g
h:
	if p == 7 {
		goto q
	}
	q = 2
	r = Fn9542(m, c, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r == 0 {
		e = c
		f = q
		goto b
	}
	s = r
	goto i
q:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 0
	u = K
	goto j
k:
	if v == 7 {
		goto r
	}
	w = 3
	x = Fn9542(m, d, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if x == 0 {
		e = d
		f = w
		goto b
	}
	y = x
	goto l
r:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	z = 0
	A = O
	goto m
n:
	B = l0 + 96
	goto o
}
func Fn7958(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, E, l, F, n, G, o, p, q, r, H, b, s, I, f int32
	var J, t, g, h, d, u, K, v, w, x, y, L, c, e, z, N int32
	var A, O, P, B, C, D, i int32
	j = 0
	k = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != k {
		goto c
	}
	n = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 7 {
		goto d
	}
	o = n
	p = 9
	q = 6
	r = 1
e:
	Fn9525(m, p, r, 0, q, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if I&4 != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = L + 20
	e = 0
	z = y * 24
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c-12))))
	if N != 0 {
		goto i
	}
	B = e
j:
	C = 24
	D = z - C
	if D != 0 {
		c = c + C
		e = B
		z = D
		goto h
	}
a:
	i = 3
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	return
c:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		o = j
		p = k
		q = j
		r = 0
		goto e
	}
f:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f == s {
		goto a
	}
	if f == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = 0
	g = J + 8
	h = t
	d = t
	u = f << 4
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if K != 0 {
		goto m
	}
	v = d
n:
	w = 16
	x = u - w
	if x != 0 {
		g = g + w
		h = h + 1
		d = v
		u = x
		goto l
	}
	goto a
m:
	if h != d {
		goto k
	}
	v = d + 1
	goto n
i:
	A = 2
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O != 0 {
		i = A
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c-4)))
	if P != e {
		i = A
		goto b
	}
	B = e + 1
	goto j
}
func Fn8132(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, E, n, F, g, o, p, q, G, r, s, t, u, H, v int32
	var w, I, J, c, d, K, x, e, f, L, h, N, y, i, O, z int32
	var A, b, P, Q, R, B, C, S, T, j, U, D, V int32
	_ = Q
	k = 0
	l = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != l {
		goto g
	}
	g = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o == 6 {
		goto h
	}
	p = 1
	if o == p {
		goto d
	}
	q = Fn9542(m, g, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q != 0 {
		c = q
		goto e
	}
	r = 9
	s = g
	t = p
	u = 5
i:
	Fn9525(m, r, t, 0, u, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
c:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if D&65280 == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	goto c
e:
	d = 0
	K = m.G0
	x = 16
	e = K - x
	m.G0 = e
	f = c + x
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = f + L
	if f == d {
		b = d
		goto b
	}
	if uint32(h) <= uint32(f) {
		b = d
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch N - 65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto j
	default:
		b = d
	}
b:
	if b != 1 {
		goto k
	}
	B = d
l:
	m.G0 = e + 16
	if B == -1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(C)+16))
	Fn9650(m, S, C, 8821979, 6, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(w)+16))
	Fn9646(m, I, w, 8821979, 6)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
h:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v != 0 {
		c = v
		goto e
	}
	goto d
g:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		r = l
		s = k
		t = k
		u = 0
		goto i
	}
a:
	return
j:
	y = c + 17
	if uint32(h) <= uint32(y) {
		b = 1
		goto b
	}
	i = y
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch O - 43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto n
	default:
		b = 0
		goto b
	}
o:
	b = z
	goto b
n:
	z = 1
	A = i + z
	if A != h {
		i = A
		goto m
	}
	goto o
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8821979
	P = *(*int32)(unsafe.Add(a, _consts[94]))
	Q = Fn10001(m, P, 0, 8921822, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	B = -1
	goto l
}
func Fn8133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, G, o, H, i, p, q, r, I, s, t, u, v, J, w int32
	var x, K, L, d, y, N, z, e, f, O, g, b, j, P, Q, R int32
	var A, B, C, c, h, S, T, U, D, E, V, W, k, X, F, Y int32
	_ = T
	l = 0
	n = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != n {
		goto i
	}
	i = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 6 {
		goto j
	}
	q = 1
	if p == q {
		goto e
	}
	r = Fn9542(m, i, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r != 0 {
		d = r
		goto f
	}
	s = 9
	t = i
	u = q
	v = 5
k:
	Fn9525(m, s, u, 0, v, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
c:
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if F&65280 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	goto c
f:
	y = 0
	N = m.G0
	z = 16
	e = N - z
	m.G0 = e
	f = d + z
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = f + O
	if f == y {
		goto l
	}
	if g == 0 {
		goto m
	}
	if uint32(g) <= uint32(f) {
		c = 1
		goto b
	}
	b = f
n:
	j = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch P - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		A = b
		goto h
	default:
		c = j
	case 4:
		goto o
	}
b:
	h = c
d:
	if h != 1 {
		goto p
	}
	D = y
q:
	m.G0 = e + 16
	if D == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)+16))
	Fn9650(m, V, E, 8635404, 8, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Fn9646(m, K, x, 8635404, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		d = w
		goto f
	}
	goto e
i:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		s = n
		t = l
		u = l
		v = 0
		goto k
	}
a:
	return
l:
	h = 0
	goto d
m:
	h = 0
	goto d
r:
	c = B
	goto b
h:
	B = 1
	C = A + B
	if uint32(C) < uint32(g) {
		b = C
		goto n
	}
	goto r
o:
	if g-b < 3 {
		goto s
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Q - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto t
	default:
		c = j
		goto b
	}
s:
	h = 0
	goto d
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch R - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		A = b + 2
		goto h
	default:
		c = j
		goto b
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8635404
	S = *(*int32)(unsafe.Add(a, _consts[94]))
	T = Fn10001(m, S, 0, 8921822, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = -1
	goto q
}
func Fn8137(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, G, o, H, i, p, q, r, I, s, t, u, v, J, w int32
	var x, K, L, d, y, N, z, e, f, O, g, b, j, P, Q, R int32
	var A, B, C, c, h, S, T, U, D, E, V, W, k, X, F, Y int32
	_ = T
	l = 0
	n = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != n {
		goto i
	}
	i = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 6 {
		goto j
	}
	q = 1
	if p == q {
		goto e
	}
	r = Fn9542(m, i, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r != 0 {
		d = r
		goto f
	}
	s = 9
	t = i
	u = q
	v = 5
k:
	Fn9525(m, s, u, 0, v, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
c:
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if F&65280 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	goto c
f:
	y = 0
	N = m.G0
	z = 16
	e = N - z
	m.G0 = e
	f = d + z
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = f + O
	if f == y {
		goto l
	}
	if g == 0 {
		goto m
	}
	if uint32(g) <= uint32(f) {
		c = 1
		goto b
	}
	b = f
n:
	j = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch P - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		A = b
		goto h
	default:
		c = j
	case 4:
		goto o
	}
b:
	h = c
d:
	if h == 0 {
		goto p
	}
	D = y
q:
	m.G0 = e + 16
	if D == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)+16))
	Fn9650(m, V, E, 8399427, 5, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Fn9646(m, K, x, 8399427, 5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		d = w
		goto f
	}
	goto e
i:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		s = n
		t = l
		u = l
		v = 0
		goto k
	}
a:
	return
l:
	h = 0
	goto d
m:
	h = 0
	goto d
r:
	c = B
	goto b
h:
	B = 1
	C = A + B
	if uint32(C) < uint32(g) {
		b = C
		goto n
	}
	goto r
o:
	if g-b < 3 {
		goto s
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Q - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto t
	default:
		c = j
		goto b
	}
s:
	h = 0
	goto d
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch R - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		A = b + 2
		goto h
	default:
		c = j
		goto b
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8399427
	S = *(*int32)(unsafe.Add(a, _consts[94]))
	T = Fn10001(m, S, 0, 8921822, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = -1
	goto q
}
func Fn8138(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, G, o, H, i, p, q, r, I, s, t, u, v, J, w int32
	var x, K, L, d, y, N, z, e, f, O, g, b, j, P, Q, R int32
	var A, B, C, c, h, S, T, U, D, E, V, W, k, X, F, Y int32
	_ = T
	l = 0
	n = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != n {
		goto i
	}
	i = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 6 {
		goto j
	}
	q = 1
	if p == q {
		goto e
	}
	r = Fn9542(m, i, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r != 0 {
		d = r
		goto f
	}
	s = 9
	t = i
	u = q
	v = 5
k:
	Fn9525(m, s, u, 0, v, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
c:
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if F&65280 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	goto c
f:
	y = 0
	N = m.G0
	z = 16
	e = N - z
	m.G0 = e
	f = d + z
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = f + O
	if f == y {
		goto l
	}
	if g == 0 {
		goto m
	}
	if uint32(g) <= uint32(f) {
		c = 1
		goto b
	}
	b = f
n:
	j = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch P - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		A = b
		goto h
	default:
		c = j
	case 4:
		goto o
	}
b:
	h = c
d:
	if h == 0 {
		goto p
	}
	D = y
q:
	m.G0 = e + 16
	if D == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(E)+16))
	Fn9650(m, V, E, 8466476, 8, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Fn9646(m, K, x, 8466476, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
j:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		d = w
		goto f
	}
	goto e
i:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		s = n
		t = l
		u = l
		v = 0
		goto k
	}
a:
	return
l:
	h = 0
	goto d
m:
	h = 0
	goto d
r:
	c = B
	goto b
h:
	B = 1
	C = A + B
	if uint32(C) < uint32(g) {
		b = C
		goto n
	}
	goto r
o:
	if g-b < 3 {
		goto s
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Q - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto t
	default:
		c = j
		goto b
	}
s:
	h = 0
	goto d
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch R - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		A = b + 2
		goto h
	default:
		c = j
		goto b
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8466476
	S = *(*int32)(unsafe.Add(a, _consts[94]))
	T = Fn10001(m, S, 0, 8921822, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	D = -1
	goto q
}
func Fn8178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, i, p, q, d, r, s, t, u, v, w, x, y, j, e, f int32
	var g, h, b, c, z, k, l, A, n int32
	if l1 != 0 {
		goto f
	}
	e = l0
g:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 0 {
		goto b
	}
	h = Fn27941(m, f, 58, g-f)
	a = m.M
	if h == 0 {
		goto c
	}
	b = g + (h ^ -1)
	if b <= 0 {
		goto c
	}
	c = Fn9485(m, b&2147483640+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(l)
	return l
d:
	return n
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if o == 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if y != 0 {
		goto l
	}
	j = 0
m:
	e = l0 + j
	goto g
j:
	i = l0 + 168
	Fn8253(m, l0, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if q == 0 {
		goto e
	}
	d = l0 + 84
	r = Fn8239(m, d, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		n = -1
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = Fn8257(m, d, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	Fn8267(m, d, 23095016)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		base.MemoryFill(m, d, int32(0), int32(84))
		return -1
	}
a:
	return 0
e:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(x)
	goto k
l:
	j = 84
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	n = 0
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	return 0
h:
	base.MemoryCopy(m, k, h+1, b)
	goto i
}
func Fn8179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, h, p, q, f, r, s, t, u, v, w, x, y, i, b, c int32
	var g, z, A, j, B, C, d, e, D, k, l, n int32
	if l1 != 0 {
		goto d
	}
	b = l0
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if z == 0 {
		goto f
	}
g:
	j = 1
	B = Fn11779(m, 9006304, j, c, g-c, 9006167, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
h:
	n = 0
i:
	return n
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if o == 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if y != 0 {
		goto l
	}
	i = 0
m:
	b = l0 + i
	goto e
j:
	h = l0 + 168
	Fn8253(m, l0, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if q == 0 {
		goto c
	}
	f = l0 + 84
	r = Fn8239(m, f, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		n = -1
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = Fn8257(m, f, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	Fn8267(m, f, 23095016)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		base.MemoryFill(m, f, int32(0), int32(84))
		return -1
	}
a:
	return 0
c:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(x)
	goto k
l:
	i = 84
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	goto h
n:
	d = g - c
	e = Fn9485(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(l)
	return l
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if A == 0 {
		goto n
	}
	goto g
o:
	base.MemoryCopy(m, k, c, d)
	goto p
}
func Fn8260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, c int32
	if uint32(l2) <= uint32(l1) {
		goto b
	}
	b = l2 - l1
	if b <= 1 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	switch h - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto d
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, o, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1 + c
	return 0
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, d, l3)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
		return 0
	}
a:
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, f, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	return 0
d:
	if b == 2 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	switch k - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto f
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, l, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1 + 2
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, i, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	return 0
f:
	return l1 + 3
}
func Fn8404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, f, i, q, r, g, j, k, s, l, t, d, b, u, e, c int32
	var v, w, n, o, p, x int32
	h = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i != 0 {
		goto d
	}
	g = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == g {
		goto e
	}
	k = m.T0[j].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if k != -1 {
		d = k
		b = g
		goto a
	}
	l = 0
	Fn11869(m, l, 8479587, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return -1
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch u - 5 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto f
	case 1:
		goto g
	case 13:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	return 0
c:
	d = 0
	b = h
	goto a
d:
	q = m.T0[i].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = 0
		b = q
		goto a
	}
b:
	return 0
e:
	d = 0
	b = g
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	x = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	return 0
f:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if d != 0 {
		goto j
	}
	p = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p
	return 0
g:
	if b == 0 {
		goto i
	}
	e = Fn27955(m, b)
	a = m.M
	c = Fn9499(m, e, 1, 24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	n = c + 16
	if e != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(o)
	return o
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	return 0
m:
	base.MemoryCopy(m, n, b, e)
	goto n
j:
	p = 3
	goto k
}
func Fn8423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, w, x, y, k, z, A, B, C, d, l, D, f, n, o int32
	var g, E, h, p, q, F, r, i, j, G, s, H, t, u, I, e int32
	var v int32
	c = m.G0
	b = c + -64
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	y = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-28))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -12
	if x == 8 {
		goto e
	}
	k = 0
f:
	z = Fn9561(m, w, k, 8514384, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	d = *(*int32)(unsafe.Add(a, uint32(C-8)))
	if d == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if f == 0 {
		goto h
	}
	n = 1
	o = 0
	g = Fn12257(m, f, -1, o)
	a = m.M
	if g == o {
		h = n
		goto d
	}
	if f == g {
		h = n
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = base.B2i32(E&255 != 0)
d:
	p = h
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = -1
	j = Fn13141(m, d, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j == -1 {
		e = i
		goto c
	}
	if r != 0 {
		goto k
	}
	t = j
l:
	u = Fn13126(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if u == -1 {
		e = i
		goto c
	}
	e = u + t
c:
	if e == -1 {
		goto m
	}
	v = 3
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
b:
	m.G0 = b - -64
	return
e:
	k = l0 + 16
	goto f
a:
	return
g:
	l = 0
	Fn11869(m, l, 8490453, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	p = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = 8485563
	Fn9533(m, 2, 8683396, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	s = Fn13135(m, d, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if s == -1 {
		e = i
		goto c
	}
	t = s + j
	goto l
m:
	v = 2
	goto n
}
func Fn8464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, b, j, t, H, I, k, l, J, u, n, v, e, f, K, w int32
	var L, N, x, o, y, p, g, z, q, A, B, O, P, r, C, Q int32
	var R, h, s, S, c, d, T, D, U, V, i, E, W, X, F int32
	_ = H
	G = m.G0
	b = G - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if j == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto h
	}
	k = t
i:
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l+(J|k)<<2)))
	if u == -1 {
		goto j
	}
	n = u + l
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if v == l1 {
		p = n
		goto e
	}
	e = n
	f = v
k:
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if K != k {
		goto a
	}
	if f == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != L {
		goto a
	}
	N = Fn27942(m, f+16, l1+16, w)
	a = m.M
	if N == 0 {
		p = e
		goto e
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == -1 {
		goto l
	}
	o = x + l
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != l1 {
		e = o
		f = y
		goto k
	}
	p = o
e:
	g = p
f:
	if g == 0 {
		goto d
	}
	z = l0 - 32
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if B != 0 {
		goto m
	}
	r = 0
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C == r {
		goto n
	}
	Q = m.T0[C].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	h = r
	s = Q
g:
	S = *(*int32)(unsafe.Add(a, uint32(q)+8))
	switch S - 4 {
	case 0:
		goto o
	default:
		i = 1
	case 2:
		goto p
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = i
	if l4 != 0 {
		goto q
	}
	E = 25636024
r:
	F = E
s:
	m.G0 = b + 16
	return F
d:
	W = Fn11550(m, l0, l1, l2, l3, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	F = W
	goto s
h:
	H = Fn11765(m, l1)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = I
	goto i
j:
	g = 0
	goto f
l:
	g = 0
	goto f
m:
	O = m.T0[B].(func(*base.Module, int32, int32) int32)(m, z, b+12)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		h = O
		s = A
		goto g
	}
b:
	return 0
n:
	h = r
	s = 0
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	i = 4
	goto c
p:
	if h == 0 {
		V = *(*int32)(unsafe.Add(a, _consts[42]))
		*(*int32)(unsafe.Add(a, uint32(l4))) = V
		i = 6
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn9485(m, c&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	D = d + 16
	if c != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(c+D))) = uint8(U)
	i = 262
	goto c
t:
	base.MemoryCopy(m, D, h, c)
	goto u
q:
	E = l4
	goto r
}
func Fn8499(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, g, j, k, h, l, y, c, d, z, n, o, A int32
	var p, q, i, B, C, r, D, e, f, E, s, t, u, F int32
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(g-32)))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto b
	}
	h = k + 8
	l = Fn27556(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = Fn27955(m, l)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	n = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(o)
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn27978(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
c:
	m.G0 = b + 16
	return
d:
	Fn9523(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto c
	}
a:
	return
b:
	p = b + 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	q = 4
	i = b + q
	B = *(*int32)(unsafe.Add(a, uint32(g-8)))
	C = *(*int32)(unsafe.Add(a, uint32(g-q)))
	if i != 0 {
		goto g
	}
h:
	r = Fn27556(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = Fn27955(m, r)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	s = f + 16
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(t)
	u = b + 4
	F = *(*int32)(unsafe.Add(a, uint32(u)+8))
	Fn27978(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	goto c
e:
	base.MemoryCopy(m, n, l, c)
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	goto h
i:
	base.MemoryCopy(m, s, r, e)
	goto j
}
func Fn8679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, l, b, n, o, e, p, q, r, f, h, g, i, j, s, t int32
	var u, v, w, x, y, z, A, B, C, k, D, E, F, G, H, I int32
	var J, K, d int32
	_, _, _, _, _ = s, v, x, A, J
	c = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if n&2 == c {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		d = c
		goto a
	}
	e = l0 + 20
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) <= uint32(p) {
		d = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if r&1 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto c
	}
	g = f + 4
	i = h
e:
	if l3 != i {
		goto f
	}
	s = Fn11746(m, e, 23116476)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if u&2 == 0 {
		d = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	v = Fn11746(m, l0+36, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = c
a:
	m.G0 = b + 32
	return d
c:
	x = Fn11746(m, e, b+28)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if z&2 != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if C != 0 {
		goto i
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, H-1, 0, 8559851, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	d = 1
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j != 0 {
		g = g + 4
		i = j
		goto e
	}
	goto c
b:
	return 0
g:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	A = Fn11746(m, l0+36, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = Fn27955(m, k)
	a = m.M
	E = Fn11250(m, l0+52, k, D)
	a = m.M
	if E == 0 {
		d = c
		goto a
	}
	goto d
	goto d
}
func Fn8970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, f, q, r, g, s, h, i, t, u, j, v, k, l, w int32
	var x, n, y, z, c, d, A, o, B, e int32
	p = m.G0
	b = p - 288
	m.G0 = b
	if l3 != 0 {
		goto d
	}
e:
	if l2 == 0 {
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch r - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
b:
	m.G0 = b + 288
	return
d:
	f = Fn9485(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if l1 != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	goto e
a:
	return
i:
	base.MemoryCopy(m, f, l0, l1)
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto b
h:
	n = l0 + 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if y != 0 {
		goto k
	}
	c = l1 - 2
l:
	d = Fn9485(m, c&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto m
	}
n:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(B)
	e = d
	goto c
g:
	j = Fn27766(m, 2, l0+8, b+32, 256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	l = 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = (k<<(uint(l)%32) | int32(uint32(k)>>(uint(l)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	w = Fn11845(m, 0, 8952229, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto c
f:
	g = Fn27766(m, 1, l0+4, b+32, 256)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	i = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = (h<<(uint(i)%32) | int32(uint32(h)>>(uint(i)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	t = Fn11845(m, 0, 8952218, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto c
k:
	z = Fn27955(m, n)
	a = m.M
	c = z
	goto l
m:
	base.MemoryCopy(m, o, n, c)
	goto n
}
func Fn9084(m *base.Module, l0 int32) {
	a := m.M
	var f, g, y, n, o, z, p, d, h, q, r, s, A, i, t, j int32
	var b, c, B, u, v, w, C, k, D, l, E, x, e, F, G, H int32
	f = 0
d:
	g = f + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	if y == 32 {
		f = g
		goto d
	}
	if g == 1 {
		goto b
	}
	n = 1
	o = l0 + g - n
	z = Fn27955(m, o)
	a = m.M
	p = z + n
	if p == 0 {
		goto b
	}
	base.MemoryCopy(m, l0, o, p)
b:
	d = l0
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch h - 32 {
	case 0, 14:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a
	default:
	}
	if h != 91 {
		goto g
	}
	q = 0
h:
	if q != 0 {
		goto a
	}
	r = 91
	s = Fn27947(m, l0, r)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if A == r {
		goto i
	}
	i = 0
j:
	if i != 0 {
		goto k
	}
l:
	return
a:
	d = d + 1
	goto e
f:
	H = 95
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	goto a
g:
	q = h
	goto h
i:
	i = s
	goto j
k:
	t = i
m:
	j = t + 1
	b = 0
n:
	c = b + j
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	u = B - 9
	if 23 < uint32(u) {
		goto c
	}
	if int32(1)<<(uint(u)%32)&8388627 == 0 {
		goto c
	}
	b = b + 1
	goto n
o:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(G)
	goto l
p:
	v = 93
	w = Fn27947(m, c, v)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if C == v {
		goto q
	}
	k = 0
r:
	if k != 0 {
		goto s
	}
	D = Fn27955(m, c)
	a = m.M
	l = D + j + b
t:
	if b != 0 {
		goto u
	}
	e = l
v:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F == 91 {
		t = e
		goto m
	}
	goto o
c:
	goto p
q:
	k = w
	goto r
s:
	l = k + 1
	goto t
u:
	E = Fn27955(m, c)
	a = m.M
	x = E + 1
	if x != 0 {
		goto w
	}
x:
	e = l - b
	goto v
w:
	base.MemoryCopy(m, j, c, x)
	goto x
}
func Fn9239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, c, n, v, w, x, y, z, A, B, d, C, i, D, j int32
	var e, f, o, E, F, b, G, p, H, q, r, k, I, s, l, g int32
	var h, J, K, L, N, O int32
	_ = z
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if n == 0 {
		d = c
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if v&1 != 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if w == x {
		d = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	z = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, y, 0, l0+104)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = B
b:
	if d == 23126556 {
		goto f
	}
	i = l2
g:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if l2 == 0 {
		goto h
	}
	j = l1
	e = l2
	f = 0
i:
	if uint32(i) < uint32(e) {
		goto j
	}
	o = e
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	b = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if b <= 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = H + b
	q = b + f
	r = e - b
	if r != 0 {
		j = j + b
		e = r
		f = q
		goto i
	}
	k = q
d:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if (I^D)&8 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if s == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if l == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	if g == 0 {
		goto a
	}
	h = 0
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	K = *(*int32)(unsafe.Add(a, uint32(g)+20))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l, 8, h, h, h, J, K, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
a:
	O = m.G0
	m.G0 = O + 32
	return k
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	i = C
	goto g
h:
	k = 0
	goto d
j:
	o = i
	goto k
l:
	if f != 0 {
		goto m
	}
	p = b
n:
	k = p
	goto d
m:
	p = f
	goto n
}
func Fn9314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, w, c, j, k, l, n, x, y, o, z, A, B, d, C, D int32
	var E, F, g, p, G, H, I, J, h, q, K, r, s, t, L, N int32
	var u, O, P, Q, e, R, S, T, U, i, v, V, W, X, Y, b int32
	f = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if j == f {
		b = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if k == 0 {
		b = f
		goto a
	}
	l = 8484530
	n = 8767776
	x = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = Fn27955(m, l)
	a = m.M
	o = Fn11250(m, x, l, y)
	a = m.M
	if o == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = Fn27955(m, n)
	a = m.M
	B = Fn11250(m, z, n, A)
	a = m.M
	d = B
d:
	if d != 0 {
		goto e
	}
f:
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if q != 0 {
		goto g
	}
	r = h
h:
	s = 8484530
	t = 8767795
	L = *(*int32)(unsafe.Add(a, uint32(r)+8))
	N = Fn27955(m, s)
	a = m.M
	u = Fn11250(m, L, s, N)
	a = m.M
	if u == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = Fn27955(m, t)
	a = m.M
	Q = Fn11250(m, O, t, P)
	a = m.M
	e = Q
j:
	if e == 0 {
		b = h
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if R == 4 {
		goto k
	}
	T = Fn11633(m, e, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	i = T
l:
	if i <= 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = i
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y | 64
	b = h
a:
	m.G0 = c + 32
	return b
c:
	d = 0
	goto d
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C == 4 {
		goto n
	}
	E = Fn11633(m, d, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	g = E
o:
	if g <= 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J | 32
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	g = D
	goto o
b:
	return 0
p:
	p = -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if G&4 == 0 {
		b = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2147483647
	H = Fn11845(m, 0, 8957804, c+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = H
	b = p
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = K
	goto h
i:
	e = 0
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	i = S
	goto l
m:
	v = -1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if V&4 == 0 {
		b = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	W = Fn11845(m, 0, 8957854, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = W
	b = v
	goto a
}
func Fn9350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, o, ad, aZ, i, j, a0, a1, a2, ae, a3, af, a4, ag, ah, p int32
	var a5, a6, ai, A, B, k, C, aj, a7, a8, a9, ak, ba, al, bb, am int32
	var an, q, bc, bd, ao, D, E, l, r, ap, be, bf, bg, aq, bh, ar int32
	var bi, as, at, s, bj, bk, au, F, G, d, n, av, bl, bm, bn, aw int32
	var bo, ax, bp, ay, az, t, bq, br, aA, H, I, e, b, J, u, bs int32
	var K, L, g, aB, N, aC, O, aD, P, aE, aF, aG, Q, bt, aH, R int32
	var aI, aJ, v, bu, f, w, aK, bv, bw, bx, aL, by, aM, bz, aN, aO int32
	var x, bA, bB, aP, S, T, aQ, bC, bD, U, V, bE, aR, W, aS, y int32
	var z, bF, aT, bG, bH, aU, X, aV, Y, Z, h, aa int32
	var c, aW, ab, aX, bI, ac float64
	_ = bC
	aY = m.G0
	o = aY - 16
	m.G0 = o
	ad = -1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch aZ - 2 {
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
	default:
		aa = ad
	}
j:
	m.G0 = o + 16
	return aa
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	aa = 0
	goto j
B:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	if 57 < J {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J <= 47 {
		goto C
	}
D:
	K = b + 16
	L = o + 12
	g = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	N = base.B2i32(aB == 45)
	aC = K + N
	O = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	if base.B2i32(O == 48)&base.B2i32(2 <= uint32(u)) != 0 {
		f = g
		goto b
	}
	aD = u - N
	if 10 < aD {
		f = g
		goto b
	}
	if base.B2i32(aD == 10)&base.B2i32(51 <= O) != 0 {
		f = g
		goto b
	}
	P = O - 48
	*(*int32)(unsafe.Add(a, uint32(L))) = P
	if aB == 45 {
		goto E
	}
	aE = 1
F:
	if u != aE {
		goto G
	}
	v = P
H:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bu == 45 {
		goto I
	}
	if v < 0 {
		f = g
		goto b
	}
J:
	f = 1
b:
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aK = 0
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bv&4 != 0 {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+(bz|w)<<2)))
	if aN == -1 {
		S = aK
		goto d
	}
	aO = aN
L:
	x = aO + aM
	bA = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bA != w {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if bB != 0 {
		goto k
	}
	T = x
l:
	h = T
	goto a
A:
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto M
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto N
	}
	d = base.I32_trunc_sat_f64_s(c)
	ac = c
m:
	if base.F64_ne(ac, base.F64_convert_i32_s(d)) != 0 {
		aa = ad
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bl&4 != 0 {
		goto O
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+(bp|d)<<2)))
	if ay == -1 {
		H = av
		goto e
	}
	az = ay
P:
	t = az + ax
	bq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bq != d {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if br != 0 {
		goto n
	}
	I = t
o:
	h = I
	goto a
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if be&4 != 0 {
		goto Q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ar+(bi|r)<<2)))
	if as == -1 {
		F = ap
		goto f
	}
	at = as
R:
	s = at + ar
	bj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bj != r {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bk != 0 {
		goto p
	}
	G = s
q:
	h = G
	goto a
y:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = 1
	aj = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a7&4 != 0 {
		goto S
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al+(bb|C)<<2)))
	if am == -1 {
		D = aj
		goto g
	}
	an = am
T:
	q = an + al
	bc = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bc != C {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bd != 0 {
		goto r
	}
	E = q
s:
	h = E
	goto a
x:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a0&4 != 0 {
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af+(a4|j)<<2)))
	if ag == -1 {
		A = j
		goto h
	}
	ah = ag
V:
	p = ah + af
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a5 != j {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if a6 != 0 {
		goto t
	}
	B = p
u:
	h = B
	goto a
h:
	B = A
	goto u
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(j) < uint32(a1) {
		goto W
	}
X:
	B = 0
	goto u
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ae = a2 + 0
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if a3 != 0 {
		A = ae
		goto h
	}
	goto X
Y:
	A = j
	goto h
t:
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ai != -1 {
		ah = ai
		goto V
	}
	goto Y
g:
	E = D
	goto s
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(C) < uint32(a8) {
		goto Z
	}
aa:
	E = 0
	goto s
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ak = a9 + 16
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if ba != 0 {
		D = ak
		goto g
	}
	goto aa
ab:
	D = aj
	goto g
r:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ao != -1 {
		an = ao
		goto T
	}
	goto ab
f:
	G = F
	goto q
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(r) < uint32(bf) {
		goto ac
	}
ad:
	G = 0
	goto q
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aq = bg + r<<4
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+8)))
	if bh != 0 {
		F = aq
		goto f
	}
	goto ad
ae:
	F = ap
	goto f
p:
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if au != -1 {
		at = au
		goto R
	}
	goto ae
M:
	d = 0
	ac = c
	goto m
N:
	aW = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), aW)), c)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto af
	}
	aX = ab
ag:
	bI = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = base.I32_trunc_sat_f64_u(aX)
	ac = bI
	goto m
af:
	aX = base.F64_add(base.F64_ceil(ab), aW)
	goto ag
e:
	I = H
	goto o
O:
	bm = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(d) < uint32(bm) {
		goto ah
	}
ai:
	I = 0
	goto o
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aw = bn + d<<4
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if bo != 0 {
		H = aw
		goto e
	}
	goto ai
aj:
	H = av
	goto e
n:
	aA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aA != -1 {
		az = aA
		goto P
	}
	goto aj
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aQ == 0 {
		goto ak
	}
	U = aQ
al:
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(V+(bE|U)<<2)))
	if aR == -1 {
		goto am
	}
	W = aR + V
	aS = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aS == b {
		Y = W
		goto v
	}
	y = W
	z = aS
an:
	bF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bF != U {
		goto i
	}
	if z == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aT != bG {
		goto i
	}
	bH = Fn27942(m, z+16, b+16, aT)
	a = m.M
	if bH == 0 {
		Y = y
		goto v
	}
i:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aU == -1 {
		goto ao
	}
	X = aU + V
	aV = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aV != b {
		y = X
		z = aV
		goto an
	}
	Y = X
v:
	Z = Y
w:
	h = Z
	goto a
C:
	if J != 45 {
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if uint32((bs-58)&255) < 246 {
		goto c
	}
	goto D
E:
	aE = 2
	goto F
G:
	aF = N ^ -1 + u
	aG = P
	Q = aC + 1
ap:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aH = (bt - 48) & 255
	if 9 < uint32(aH) {
		f = g
		goto b
	}
	R = aG*10 + aH
	*(*int32)(unsafe.Add(a, uint32(L))) = R
	aI = 1
	aJ = aF - aI
	if aJ != 0 {
		aF = aJ
		aG = R
		Q = Q + aI
		goto ap
	}
	v = R
	goto H
I:
	if v-1 < 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0 - v
	goto J
d:
	T = S
	goto l
K:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(w) < uint32(bw) {
		goto aq
	}
ar:
	T = 0
	goto l
aq:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = bx + w<<4
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if by != 0 {
		S = aL
		goto d
	}
	goto ar
as:
	S = aK
	goto d
k:
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aP != -1 {
		aO = aP
		goto L
	}
	goto as
ak:
	bC = Fn11765(m, b)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = bD
	goto al
am:
	Z = 0
	goto w
ao:
	Z = 0
	goto w
}
func Fn9485(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, b, w, x, y, z, k, d, f, l, g, n, o, A, h int32
	var p, q, r, e, i, B, s, C, j, t, D, E, F, G, H, I int32
	var J, c, K int32
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[96]))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 0 {
		goto d
	}
	k = 8
	if uint32(l0) <= uint32(k) {
		goto e
	}
	d = l0
f:
	if uint32(l0) <= 3072 {
		goto g
	}
	if uint32(l0) <= 2093056 {
		goto h
	}
	H = Fn9449(m, b, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
b:
	K = m.G0
	m.G0 = K + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+208))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto b
	}
a:
	return 0
e:
	d = k
	goto f
i:
	Fn9435(m, 8903246)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = d - 1
	if uint32(l0) <= 64 {
		goto j
	}
	l = base.I32_clz(f)
	g = int32(uint32(f)>>(uint(29-l)%32)) - l<<2 + 104
k:
	n = g << 2
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = o + A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(h) < uint32(p) {
		goto l
	}
	q = h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = b + n + 20
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if e != 0 {
		goto n
	}
	D = Fn9447(m, b, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto b
j:
	g = int32(uint32(f) >> 3)
	goto k
l:
	q = p
	goto m
n:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	c = e
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = e + o - 4
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	j = B ^ (C ^ s)
	t = 8
	if i != int32(uint32((j^base.I32_rotr(j, int32(16)))&-16711936)>>(uint(t)%32))^base.I32_rotr(j, t) {
		goto i
	}
	goto p
h:
	F = Fn9448(m, b, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto b
}
func Fn9616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, b, k, l, n, o, p, e, q, g, r, s, t, u, h int32
	var v, w, x, y, z, d, A, B, C, D, E, F, i, G, f, H int32
	var I, J, K int32
	var L, N int64
	_, _ = s, C
	j = m.G0
	c = j - 16
	m.G0 = c
	b = Fn9436(m, 332)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, b, l0, int32(332))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	Fn9856(m, b, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11879(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 | q | 397320
	g = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if g != 0 {
		goto e
	}
	h = e
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+76)))
	x = Fn11703(m, v, base.B2i32(w == 1))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[99]))
	d = m.T0[z].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	C = Fn11285(m, B, d, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	i = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	Fn27978(m, d)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if G == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if H == 10 {
		goto g
	}
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if I&2 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn11367(m, b, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return b
a:
	return 0
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	s = Fn9603(m, b, g, b+44, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[98]))
	h = u
	goto f
g:
	L = *(*int64)(unsafe.Add(a, uint32(f)+16))
	N = int64(*(*uint16)(unsafe.Add(a, uint32(f+24))))
	if L^7089061012371043411|(N^25964) == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn9624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, K, L, t, e, N, O, i, P, Q, u, f, v, R, w int32
	var c, x, y, S, z, A, d, B, C, T, U, V, j, k, l, W int32
	var D, n, o, p, E, F, G, q, H, r, X, Y, I, Z, J, aa int32
	var g, s int32
	b = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto d
	}
	e = b
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i != 0 {
		goto f
	}
	f = 0
g:
	v = 1
	if e != 0 {
		goto h
	}
	c = N
	x = v
	y = b
i:
	if f != 0 {
		goto j
	}
	A = v
	d = O
	B = b
k:
	if c == d {
		s = 1
		goto b
	}
	if (B|y)&x&A&1 == 0 {
		g = b
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C != T {
		g = b
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if U != V {
		g = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != k {
		goto l
	}
m:
	if C == 2 {
		goto n
	}
	if e != 0 {
		goto o
	}
	I = c + 56
p:
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if f != 0 {
		goto q
	}
	J = d + 56
r:
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	g = base.B2i32(Z == aa)
a:
	s = g
b:
	return s
d:
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, _consts[102]))
	if K == L {
		goto s
	}
	t = 0
t:
	e = t
	goto e
s:
	t = h
	goto t
f:
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Q = *(*int32)(unsafe.Add(a, _consts[102]))
	if P == Q {
		goto u
	}
	u = 0
v:
	f = u
	goto g
u:
	u = i
	goto v
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	w = int32(uint32(R) >> 7)
	c = e + 48
	x = w
	y = w
	goto i
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	z = int32(uint32(S) >> 7)
	A = z
	d = f + 48
	B = z
	goto k
l:
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != W {
		g = b
		goto a
	}
	D = 16
	n = 0
	if l == n {
		r = n
		goto c
	}
	o = j + D
	p = k + D
	E = l
w:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if F == G {
		goto x
	}
	r = F - G
c:
	if r != 0 {
		g = b
		goto a
	}
	goto m
x:
	q = 1
	H = E - q
	if H != 0 {
		o = o + q
		p = p + q
		E = H
		goto w
	}
	r = n
	goto c
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+68))
	s = base.B2i32(X == Y)
	goto b
o:
	I = e + 212
	goto p
q:
	J = f + 212
	goto r
}
func Fn9717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, t, b, j, u, c, v, k, w, d, e, f, l, n, o, g int32
	var p, h, q, r, s int32
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = t
	j = i << 4
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if u == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if w != l2 {
		goto a
	}
	d = 0
	if l2 == d {
		h = d
		goto c
	}
	e = k + 16
	f = l1
	l = l2
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n == o {
		goto f
	}
	h = n - o
c:
	if h == 0 {
		s = c
		goto g
	}
a:
	q = 16
	r = j - q
	if r != 0 {
		b = b + q
		j = r
		goto d
	}
b:
	s = 0
g:
	return s
f:
	g = 1
	p = l - g
	if p != 0 {
		e = e + g
		f = f + g
		l = p
		goto e
	}
	h = d
	goto c
}
func Fn9731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, Y, c, A, Z, b, B, aa, ab, ac, ad, ae, af, ag, ah, j int32
	var k, ai, aj, ak, al, am, an, l, n, o, ao, C, p, q, r, D int32
	var E, F, s, G, t, ap, aq, ar, as, d, u, at, au, H, g, av int32
	var aw, v, ax, ay, I, h, J, az, K, e, L, N, aA, O, P, f int32
	var Q, R, aB, aC, aD, w, x, S, aE, T, aF, aG, aH, U, aI, V int32
	var aJ, i, y, W, X int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z != 0 {
		goto f
	}
g:
	return 0
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = Y
	A = z * 24
h:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if Z == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B == 0 {
		goto i
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ab != ac {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ad != ae {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af != ag {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B != ah {
		goto k
	}
	return c
a:
	W = 24
	X = A - W
	if X != 0 {
		c = c + W
		A = X
		goto h
	}
	goto g
k:
	d = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u != 0 {
		goto l
	}
	g = d
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if v != 0 {
		goto n
	}
	h = 0
o:
	J = 1
	if g != 0 {
		goto p
	}
	e = av
	L = J
	N = d
q:
	if h != 0 {
		goto r
	}
	P = J
	f = aw
	Q = d
s:
	if e == f {
		y = 1
		goto c
	}
	if (Q|N)&L&P&1 == 0 {
		i = d
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if R != aB {
		i = d
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aC != aD {
		i = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w != x {
		goto t
	}
u:
	if R == 2 {
		goto v
	}
	if g != 0 {
		goto w
	}
	U = e + 56
x:
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if h != 0 {
		goto y
	}
	V = f + 56
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	i = base.B2i32(aI == aJ)
b:
	y = i
c:
	if y == 0 {
		goto a
	}
	return c
A:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	if ai&4 == 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if aj&4 == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ak != al {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if am != an {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if l == n {
		goto B
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o != ao {
		goto a
	}
	C = 16
	p = 0
	if o == p {
		t = p
		goto e
	}
	q = l + C
	r = n + C
	D = o
C:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if E == F {
		goto D
	}
	t = E - F
e:
	if t != 0 {
		goto a
	}
	return c
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aa == 0 {
		goto A
	}
	goto j
d:
	if j != k {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ap != aq {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ar != as {
		goto a
	}
	return c
B:
	return c
D:
	s = 1
	G = D - s
	if G != 0 {
		q = q + s
		r = r + s
		D = G
		goto C
	}
	t = p
	goto e
l:
	at = *(*int32)(unsafe.Add(a, uint32(u)+16))
	au = *(*int32)(unsafe.Add(a, _consts[102]))
	if at == au {
		goto E
	}
	H = 0
F:
	g = H
	goto m
E:
	H = u
	goto F
n:
	ax = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ay = *(*int32)(unsafe.Add(a, _consts[102]))
	if ax == ay {
		goto G
	}
	I = 0
H:
	h = I
	goto o
G:
	I = v
	goto H
p:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+54)))
	K = int32(uint32(az) >> 7)
	e = g + 48
	L = K
	N = K
	goto q
r:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+54)))
	O = int32(uint32(aA) >> 7)
	P = O
	f = h + 48
	Q = O
	goto s
t:
	S = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if S != aE {
		i = d
		goto b
	}
	T = 16
	aF = Fn27942(m, w+T, x+T, S)
	a = m.M
	if aF != 0 {
		i = d
		goto b
	}
	goto u
v:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+68))
	y = base.B2i32(aG == aH)
	goto c
w:
	U = g + 212
	goto x
y:
	V = h + 212
	goto z
}
func Fn9856(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, d, i, j, k, c, e, l int32
	var f, b int64
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 17592186044417
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if h&4 != 0 {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	d = base.B2i32(g == 1)
	Fn11252(m, l0+88, 8, 0, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn11252(m, l0+132, 8, 0, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn11252(m, l0+44, 8, 3166, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 23221520
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+304)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	if l1 == c {
		goto b
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+188)) = b
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+196)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+212)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+220)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+228)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+244)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+252)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+260)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+268)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+276)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+284)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+292)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != 1 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = 0
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1073745920
	goto d
a:
	return
}
func Fn9899(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, d, z, q, A, B, r, C, D, E, e, f, F, s, g int32
	var h, i, t, u, v, j, w, k, c, l, n, G, H, x, I, y int32
	var b, J, K, L, N, O, P, Q int32
	o = *(*int32)(unsafe.Add(a, _consts[104]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+76))
	if p == 0 {
		goto d
	}
	r = p
e:
	C = Fn11285(m, r, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	e = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if l0 == e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == F {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	l = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l + 1
	n = *(*int32)(unsafe.Add(a, _consts[105]))
	if uint32(l) < uint32(n) {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = n << 2
	H = *(*int32)(unsafe.Add(a, uint32(c)+68))
	x = Fn9486(m, H, n*112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = x
	y = x
i:
	b = y + l*28
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2231
	J = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	K = Fn9895(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	N = *(*int32)(unsafe.Add(a, _consts[104]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+76))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C - P | l2
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if d != 0 {
		goto j
	}
k:
	q = Fn11253(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = q
	r = q
	goto e
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z | 16384
	goto k
a:
	return
b:
	Fn11865(m, 64, 8840052, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = 16
	g = 0
	if f == g {
		k = g
		goto c
	}
	h = l0 + s
	i = e + s
	t = f
l:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if u == v {
		goto m
	}
	k = u - v
c:
	if k == 0 {
		goto b
	}
	goto g
m:
	j = 1
	w = t - j
	if w != 0 {
		h = h + j
		i = i + j
		t = w
		goto l
	}
	k = g
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(c)+68))
	y = G
	goto i
}
func Fn10075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, z, b, A, k, l, B, d, n, C, g, D, o, E, F, p int32
	var q, e, G, r, s, H, I, J, K, L, N, O, t, u, P, Q int32
	var R, h, i, S, T, U, V, v, W, X, Y, j, Z, aa, w, x int32
	var ab, ac, y, ad, f int32
	c = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	if l0 == c {
		f = c
		goto b
	}
	k = 10
	if l0 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = B
	n = l << 4
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if C == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if D != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if E != k {
		goto c
	}
	F = Fn27942(m, o+16, 8912993, k)
	a = m.M
	if F == 0 {
		e = g
		goto f
	}
c:
	p = 16
	q = n - p
	if q != 0 {
		d = d + p
		n = q
		goto e
	}
d:
	e = 0
f:
	if e == 0 {
		f = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if G == 0 {
		f = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[42]))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	H = *(*int32)(unsafe.Add(a, _consts[107]))
	I = Fn9719(m, b+16, H, e, l1, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto g
	}
	y = -1
h:
	Fn11796(m, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = y
b:
	m.G0 = b + 32
	return f
a:
	return 0
g:
	K = *(*int32)(unsafe.Add(a, _consts[107]))
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+112))
	t = 0
	u = Fn9653(m, K, L, O, t, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if Q == 6 {
		goto i
	}
	h = r
j:
	i = 0
	S = *(*int32)(unsafe.Add(a, _consts[107]))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+340))
	v = Fn9653(m, S, T, V, i, i)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if X == 6 {
		goto k
	}
	j = r
l:
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if aa != 0 {
		goto m
	}
	w = 9355702
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if Z != 0 {
		goto o
	}
	x = 9355702
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	ab = Fn11845(m, 0, 9030146, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	y = i
	goto h
i:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	h = R
	goto j
k:
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	j = Y
	goto l
m:
	w = 9298037
	goto n
o:
	x = 9293029
	goto p
}
func Fn10229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, c, o, p, y, z, A, q, B, C, d, e, D, E int32
	var f, F, r, g, h, i, s, t, u, j, v, k, G, H, I, J int32
	var K, L int32
	var N, O, P, Q, l, n float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if z != A {
		goto a
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 3
	return l1 + 28
c:
	J = Fn10216(m, l0, l1, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	return J
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 2
	return l1 + 28
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto b
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if D <= 57 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != F {
		goto a
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto f
	}
	h = d + r
	i = e + r
	s = f
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto m
	}
	k = t - u
f:
	if k == 0 {
		goto b
	}
	goto a
d:
	if base.F64_eq(n, l) != 0 {
		goto b
	}
	goto a
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto o
	}
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	Q = *(*float64)(unsafe.Add(a, uint32(b)))
	l = P
	n = Q
	goto d
g:
	switch o - 5 {
	case 0:
		goto n
	case 1:
		goto i
	default:
		goto c
	}
h:
	if p != 5 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(y)
	n = N
	goto d
o:
	if q != 4 {
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	l = O
	n = base.F64_convert_i32_s(B)
	goto d
p:
	G = Fn11707(m, d, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	if G != 0 {
		goto b
	}
	goto a
j:
	E = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if E < 58 {
		goto p
	}
	goto k
m:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto l
	}
	k = g
	goto f
e:
	return 0
}
func Fn10246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, c, o, p, y, z, A, q, B, C, d, e, D, E int32
	var f, F, r, g, h, i, s, t, u, j, v, k, G, H, I, J int32
	var K, L int32
	var N, O, P, Q, l, n float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if z == A {
		goto a
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 3
	return l1 + 28
c:
	J = Fn10233(m, l0, l1, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	return J
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 2
	return l1 + 28
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if D <= 57 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != F {
		goto b
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto f
	}
	h = d + r
	i = e + r
	s = f
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto m
	}
	k = t - u
f:
	if k != 0 {
		goto b
	}
	goto a
d:
	if base.F64_ne(n, l) != 0 {
		goto b
	}
	goto a
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto o
	}
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	Q = *(*float64)(unsafe.Add(a, uint32(b)))
	l = P
	n = Q
	goto d
g:
	switch o - 5 {
	case 0:
		goto n
	case 1:
		goto i
	default:
		goto c
	}
h:
	if p != 5 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(y)
	n = N
	goto d
o:
	if q != 4 {
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	l = O
	n = base.F64_convert_i32_s(B)
	goto d
p:
	G = Fn11707(m, d, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	if G == 0 {
		goto b
	}
	goto a
j:
	E = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if E < 58 {
		goto p
	}
	goto k
m:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto l
	}
	k = g
	goto f
e:
	return 0
}
func Fn10348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, k, l, w, x, d, y, e, n, o, z, f, p, g, q int32
	var A, B, b, C, D, E, F, c, G, h, H, I, i, r, J, K int32
	var j, L, s, N, t, O, P, Q, R int32
	_ = E
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + k
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if w == 0 {
		goto f
	}
	d = l
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 12 {
		goto h
	}
	f = e
	p = n
i:
	if p&255 != 10 {
		b = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	q = g + 8
	A = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if A == 0 {
		b = q
		goto b
	}
	Fn10346(m, g, d, l1, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = q
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + I
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if r&65280 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
c:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if L == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	t = N - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = m.G0
	m.G0 = R + 32
	return Q + 28
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10097(m, k, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		d = 25636024
		goto g
	}
a:
	return 0
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[108])))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, b, b, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = b
	goto j
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	f = o
	p = z
	goto i
}
func Fn10830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, e, d, s, t, c, u, g, h, i, v, w, x, y, j, k int32
	var z, l, n, A, B, C, o, b, D, E, F, G, H, I, J, p int32
	var q, K, L, N, f int32
	var O int64
	_ = I
	r = m.G0
	e = r - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 7 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 10 {
		goto e
	}
	l = d
	n = j
f:
	switch n&255 - 2 {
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
	case 7:
		goto n
	case 8, 9, 13, 15:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 14:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	default:
		o = 8710061
	}
v:
	b = o
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn11863(m, 2, 8678870, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+12)) = -1
	G = *(*int32)(unsafe.Add(a, _consts[56]))
	if G != 0 {
		goto w
	}
	I = 25491588
	J = *(*int32)(unsafe.Add(a, _consts[109]))
	p = J - 1
	*(*int32)(unsafe.Add(a, _consts[109])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto x
	}
y:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if K != 1 {
		f = q
		goto c
	}
	L = Fn10119(m, l0, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = L
c:
	m.G0 = e + 16
	return f
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = Fn9460(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = O
	h = l0 + t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	i = Fn11278(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	w = Fn11274(m, i, 0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+y)+12)) = w
		f = l1 + 28
		goto c
	}
b:
	return 0
t:
	o = 8704188
	goto v
h:
	b = 8779819
	goto a
g:
	b = 8799752
	goto a
o:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b = 8493834
	goto a
s:
	b = 8894789
	goto a
r:
	b = 8890053
	goto a
l:
	b = 8414624
	goto a
q:
	b = 8837936
	goto a
p:
	b = 8838188
	goto a
n:
	b = 8868385
	goto a
k:
	b = 8757634
	goto a
j:
	b = 8493975
	goto a
i:
	b = 8459706
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b = C + 16
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	n = z
	goto f
w:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = H
	goto c
x:
	*(*int32)(unsafe.Add(a, _consts[109])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto y
}
func Fn11192(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, g, l, n, o, c, p, q, r, s, t, h, i, u, v int32
	var j, w, f, x, y, z, A, d, B int32
	var e int64
	k = m.G0
	b = k - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g) <= 1 {
		goto c
	}
	Fn9524(m, 0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[111]))
	if l != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if p == 2 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn11869(m, r, 8933685, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	n = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn11869(m, n, 8434147, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)+184))
	h = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = h
	i = *(*int32)(unsafe.Add(a, _consts[113]))
	if i != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[113])) = c
	u = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = u
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	v = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
k:
	Fn11188(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if q == 0 {
		goto g
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = h
	goto i
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if j&65280 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	Fn11188(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, O, P, Q, R, S, T, U, V, e, t, u int32
	var v, h, c, w, d, W, i, x, X, j, y, Y, k, z, Z, l int32
	var A, aa, n, B, ab, C, D, ac, E, o, F, ad, ae, af, ag, ah int32
	var ai, aj, G, H, ak, I, al, am, J, an, ao, ap, aq, f, K, ar int32
	var L, g, as, at, au, N, av, aw, ax int32
	var ay int64
	_, _ = ae, ai
	p = 5381
	if 8 <= uint32(l2) {
		goto i
	}
	c = l1
	w = l2
	d = p
j:
	switch w - 1 {
	case 0:
		C = c
		D = d
		goto b
	case 1:
		n = c
		B = d
		goto c
	case 2:
		l = c
		A = d
		goto d
	case 3:
		k = c
		z = d
		goto e
	case 4:
		j = c
		y = d
		goto f
	case 5:
		i = c
		x = d
		goto g
	case 6:
		goto k
	default:
		E = d
	}
l:
	o = E | -2147483648
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F&12 != 0 {
		goto m
	}
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ag) < uint32(ah) {
		goto h
	}
	ai = Fn11287(m, l0, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G + H
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ak + H
	I = l2&-8 + 24
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = am & 128
	if J != 0 {
		goto o
	}
	ap = Fn9485(m, I)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = ap
p:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J | 22
	K = f + 16
	if l2 != 0 {
		goto q
	}
r:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+K))) = uint8(ar)
	L = G * 24
	g = al + L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as & -17
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = ay
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = (au | o) << 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(N+av)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ax+N))) = L
	return
i:
	b = l1
	q = l2
	r = p
s:
	s = 7
	O = int32(*(*int8)(unsafe.Add(a, uint32(b+s))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	t = O + (P+(Q+(R+(S+(T+(U+(V+r*e)*e)*e)*e)*e)*e)*e)*e
	u = 8
	v = b + u
	h = q - u
	if uint32(s) < uint32(h) {
		b = v
		q = h
		r = t
		goto s
	}
	c = v
	w = h
	d = t
	goto j
b:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	E = ac + D*33
	goto l
c:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	C = n + 1
	D = ab + B*33
	goto b
d:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	B = aa + A*33
	goto c
e:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	A = Z + z*33
	goto d
f:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	z = Y + y*33
	goto e
g:
	X = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	y = X + x*33
	goto f
k:
	W = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	i = c + 1
	x = W + d*33
	goto g
m:
	if F&8 != 0 {
		goto t
	}
	ae = Fn11266(m, l0, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
t:
	Fn11264(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		goto h
	}
a:
	return
o:
	an = Fn9436(m, I)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = an
	goto p
q:
	base.MemoryCopy(m, K, l1, l2)
	goto r
}
func Fn11434(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, p, q, r, h, s, e, t, b, i, u, v, j, k, f int32
	var w, x, y, z, A, B, C, D, E, F, c, G, H, l int32
	var g, I, n float64
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q = *(*int32)(unsafe.Add(a, uint32(p)+244))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = 0
	Fn10032(m, r, h, s, d, e, e, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = d
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i != 10 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	b = H + 8
	goto f
d:
	m.G0 = d + 16
	return l
e:
	l = -1
	goto d
b:
	return 0
h:
	l = c - 1
	goto d
g:
	switch i - 3 {
	case 0:
		goto c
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
a:
	Fn11796(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto h
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c = base.B2i32(F != 0)
	goto a
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+72))
	if B == 3283 {
		goto p
	}
	C = Fn11660(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	c = C
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+24))
	c = base.B2i32(y != 0)
	goto a
c:
	c = 1
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto c
	}
	f = 0
	if k == f {
		c = f
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if w == 48 {
		c = f
		goto a
	}
	goto c
j:
	g = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(g, g) != 0 {
		goto q
	}
	n = g
r:
	if base.F64_ne(n, float64(0)) != 0 {
		goto c
	}
	goto o
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(u != 0)
	goto a
q:
	Fn11636(m, 18)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)))
	n = I
	goto r
p:
	c = 1
	goto a
}
func Fn11467(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b, l, n, o, p int64
	var q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int32
	_, _, _, _, _, _ = q, r, s, u, v, z
	c = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	f = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = f
	q = 25640724
	g = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
	*(*int64)(unsafe.Add(a, _consts[121])) = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = 4
	h = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = h
	r = 25640760
	i = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = i
	*(*int32)(unsafe.Add(a, _consts[124])) = 0
	*(*int64)(unsafe.Add(a, _consts[125])) = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = 8
	s = 25640756
	t = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = t
	u = 25640748
	j = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = j
	v = 25640740
	k = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = k
	w = 0
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(w)
	b = 0
	*(*int64)(unsafe.Add(a, _consts[127])) = b
	*(*int64)(unsafe.Add(a, _consts[128])) = b
	l = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = l
	n = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = n
	o = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = o
	x = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = x
	y = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	z = 25635604
	p = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = 0
	A = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = base.I64_rotl(p, int64(32))
	B = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = B
	C = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = C
	D = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = D
	E = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = E
	return
}
func Fn11783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, z, A, B, f, o, p, g, C, h, d, D, q, r, s, t int32
	var i, j, b, k, c, E, F, u, v, G, e, l, w, x, H, y int32
	n = l1 & 3
	if n != 0 {
		goto e
	}
	f = l0
f:
	o = int32(uint32(l1) >> 2)
	if o == 0 {
		y = f
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[140]))
	if p == 0 {
		goto g
	}
	q = p
	r = 1
h:
	s = f
	t = o
	i = q
	j = r
c:
	if j == 0 {
		goto i
	}
	b = s
	k = t
	c = i
j:
	if k&1 != 0 {
		goto k
	}
	e = b
l:
	l = int32(uint32(k) >> 1)
	if l == 0 {
		y = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w != 0 {
		b = e
		k = l
		c = w
		goto j
	}
	x = Fn11784(m, c, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	s = e
	t = l
	i = x
	j = 0
	goto c
e:
	z = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[141])))
	A = Fn11781(m, l0, z, 0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		f = A
		goto f
	}
a:
	return 0
b:
	return y
g:
	g = *(*int32)(unsafe.Add(a, _consts[142]))
	if g != 0 {
		goto m
	}
	h = Fn27977(m, 28)
	a = m.M
	if h == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 8589934593
	d = h
o:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 625
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[140])) = d
	q = d
	r = 0
	goto h
n:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[142])) = C
	d = g
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	j = 1
	goto c
k:
	E = Fn11784(m, b, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 8 <= u {
		goto p
	}
	v = u << 2
	G = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[143]))) = b
d:
	e = E
	goto l
p:
	Fn27978(m, b)
	a = m.M
	goto d
}
func Fn11819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, c, k, B, n, o, C, p, q, r, D, d, i, g, s, E int32
	var F, G, t, H, u, I, v, w, j, J, K, x, l, f, y, L int32
	var N, O, b, P, h, Q, R, S, T, U, z, V, e int32
	var W int64
	A = m.G0
	c = A - 32
	m.G0 = c
	if l1 == 0 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n == 10 {
		goto g
	}
	p = l1
	q = n
h:
	if q&255 != 8 {
		goto i
	}
	d = l0 - 48
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	g = int32(uint32(i) >> 3)
	s = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if E&4 != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u+(I|g)<<2)))
	if v == -1 {
		l = s
		goto c
	}
	w = v
k:
	j = w + u
	J = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if J != g {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if K != 0 {
		goto d
	}
	f = j
e:
	y = 1
	if uint32(l2-y) <= uint32(y) {
		goto l
	}
	if f != 0 {
		e = f
		goto a
	}
	if l2 == 3 {
		e = 0
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	z = 0
	Fn11869(m, z, 8631186, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	e = z
a:
	m.G0 = c + 32
	return e
f:
	k = 0
	Fn11869(m, k, 8631161, k)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		e = k
		goto a
	}
b:
	return 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = C
	goto h
i:
	r = 0
	Fn11871(m, 8491377, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	e = r
	goto a
c:
	f = l
	goto e
j:
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(g) < uint32(F) {
		goto m
	}
n:
	f = 0
	goto e
m:
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = G + g<<4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if H != 0 {
		l = t
		goto c
	}
	goto n
o:
	l = s
	goto c
d:
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if x != -1 {
		w = x
		goto k
	}
	goto o
l:
	if f == 0 {
		goto p
	}
	b = f
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if P == 10 {
		e = b
		goto a
	}
	h = Fn9460(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149697
	W = *(*int64)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	e = b
	goto a
p:
	Fn11809(m, i, d|1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	N = Fn11299(m, d, g, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = N
	goto q
}
func Fn11844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, r, s, h, t, i, j, k, b, d, u, v, w, g, x int32
	var y, e, z, l, n, o, p, A, B, f int32
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	r = *(*int32)(unsafe.Add(a, _consts[144]))
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, c+8, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l0 == 0 {
		j = i
		goto c
	}
	if uint32(i) <= uint32(l0) {
		j = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	j = l0
c:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(j+h)+16)) = uint8(k)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b == k {
		f = k
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(u) <= uint32(d) {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if v&64 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 1 {
		goto d
	}
	g = Fn9490(m, b, 1, d, 24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y & -513
	f = g
a:
	m.G0 = c + 16
	return f
b:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, _consts[42]))
	f = t
	goto a
f:
	f = b
	goto a
d:
	e = Fn9485(m, d&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(l) {
		goto g
	}
	n = l
h:
	o = n + 1
	if o != 0 {
		goto i
	}
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 != 0 {
		f = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B - 1
	f = e
	goto a
g:
	n = d
	goto h
i:
	p = 16
	base.MemoryCopy(m, e+p, b+p, o)
	goto j
}
func Fn12015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, d, t, i, j, k, u, f, b, v, w, l, x, n, o, p int32
	var y, q, g, z, c, A, r, B, h, e int32
	s = m.G0
	d = s - 176
	m.G0 = d
	if l0 < 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[145]))
	if t <= l0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[146]))
	if i == 0 {
		goto h
	}
	j = i + l0*20
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= k {
		f = k
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if u != 1 {
		f = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 8
	f = -1
c:
	b = f
a:
	if b < 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, _consts[147]))
	if v <= b {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[148]))
	l = w + b*12
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	n = 2147483647
	if uint32(n) <= uint32(l2) {
		goto j
	}
	o = l2
k:
	p = l3 & 1
	if l3&64 == 0 {
		goto l
	}
m:
	q = p | 2
n:
	g = m.Gophper.Sock_recv(m, b, l1, o, q, d+16, int32(159), d+12)
	a = m.M
	if 0 <= g {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 0 - g
	e = -1
b:
	m.G0 = d + 176
	return e
f:
	b = l0
	goto a
g:
	b = l0
	goto a
h:
	b = l0
	goto a
i:
	e = -1
	goto b
d:
	z = m.G0
	c = z - 16
	m.G0 = c
	if 4 <= uint32(l3) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	A = m.Wasi_snapshot_preview1.Sock_recv(m, b, c+8, int32(1), l3, c+4, c+2)
	a = m.M
	r = A & 65535
	if r != 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = B
e:
	m.G0 = c + 16
	e = h
	goto b
j:
	o = n
	goto k
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if y != 1 {
		q = p
		goto n
	}
	goto m
o:
	e = g
	goto b
p:
	*(*int32)(unsafe.Add(a, _consts[75])) = 58
	h = -1
	goto e
q:
	*(*int32)(unsafe.Add(a, _consts[75])) = r
	h = -1
	goto e
}
func Fn12232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, af, g, ag, A, B, C, D, i, E, F, G, j, H, I, J int32
	var K, h, k, L, l, N, O, P, n, Q, R, o, p, c, S, T int32
	var q, r, s, U, V, W, X, ah, t, Y, u, Z, v, aa, b, ab int32
	var ai, aj, ak, al, w, am, an, ac, d, x, ad, y, z, ae, ao, ap int32
	var e int32
	f = 0
	af = m.G0
	g = af - 16
	m.G0 = g
	if l0 == f {
		e = f
		goto a
	}
	if l1 == 0 {
		e = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag == 0 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = base.I32_rotl(A, int32(15))
	C = A ^ 15104
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D != 0 {
		goto i
	}
	J = B
	K = C
j:
	h = K * 9
	k = base.I32_rotl(J+h, int32(7)) * 5
	if l2 == 0 {
		o = k
		p = h
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if L == 0 {
		o = k
		p = h
		goto d
	}
	l = l2 + 1
	N = L
	O = k
	P = h
k:
	n = (P + N&255) * 9
	Q = base.I32_rotl(n+O, int32(7)) * 5
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if R != 0 {
		l = l + 1
		N = R
		O = Q
		P = n
		goto k
	}
	o = Q
	p = n
d:
	c = 0
	S = p * 9
	T = 5
	q = base.I32_rotl(o+S, int32(7)) * T
	r = q ^ S + base.I32_rotl(q, int32(14))
	s = r ^ q + base.I32_rotl(r, int32(26))
	U = s ^ r + base.I32_rotl(s, T)
	V = U ^ s + base.I32_rotl(U, int32(24))
	W = g + 12
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = ah - 1
	Y = t & V
	u = X + Y*20
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if Z == c {
		goto l
	}
	v = 0
	aa = Z
	b = u
m:
	if aa != V|-2147483648 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ai == 0 {
		goto c
	}
	if l1 != ab {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj != l2 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak == c {
		goto e
	}
c:
	al = Fn27948(m, ab, l1)
	a = m.M
	if al != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l2 == 0 {
		goto f
	}
	if w == 0 {
		goto f
	}
	am = Fn27948(m, w, l2)
	a = m.M
	if am == 0 {
		goto g
	}
b:
	ac = v + (Y + 1)
	if ac&t != 0 {
		goto n
	}
	d = X
o:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x == 0 {
		y = d
		z = c
		goto h
	}
	ad = v + 1
	if uint32(ad) <= uint32((ac-x)&t) {
		v = ad
		aa = x
		b = d
		goto m
	}
	y = d
	z = c
h:
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	ae = y
p:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ao == 0 {
		e = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	e = ap
a:
	m.G0 = g + 16
	return e
i:
	i = l1 + 1
	E = D
	F = B
	G = C
q:
	j = (G + E&255) * 9
	H = base.I32_rotl(j+F, int32(7)) * 5
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I != 0 {
		i = i + 1
		E = I
		F = H
		G = j
		goto q
	}
	J = H
	K = j
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	ae = u
	goto p
e:
	y = b
	z = 1
	goto h
g:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c|an != 0 {
		goto b
	}
	goto e
f:
	if l2|w != 0 {
		goto b
	}
	goto g
n:
	d = b + 20
	goto o
}
func Fn12280(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, g, h, i, j, k, l, n, d, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, e, F, G, H, I int32
	var J, K, L, f, N, O, P, Q, R, S, T int32
	_, _, _ = q, s, z
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 118 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if h != 101 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if i != 114 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if j != 115 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if k != 105 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if l != 111 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if n != 110 {
		goto b
	}
	d = 7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + d
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if p == 0 {
		goto c
	}
d:
	s = Fn12249(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w != 61 {
		goto e
	}
	Fn12334(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn12249(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch D - 34 {
	case 0:
		goto f
	default:
	case 5:
		goto g
	}
	Fn12329(m, l0, 33, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	return 0
c:
	q = Fn12331(m, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto d
	}
a:
	return 0
e:
	Fn12329(m, l0, 75, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
g:
	Fn12334(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = Fn12282(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q != 39 {
		goto h
	}
	Fn12334(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return f
f:
	Fn12334(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = Fn12282(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if I != 34 {
		goto i
	}
	Fn12334(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return e
i:
	Fn12329(m, l0, 34, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return e
h:
	Fn12329(m, l0, 34, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return f
}
func Fn12769(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, D, E, e, F, f, G, s, c, H, n, t, o, p, u, I int32
	var v, g, J, h, w, q, r, x, K, y, i, z, A, L, N, O int32
	var P, Q, R, d, j, S, B, T, C, U, k, V, W, X, l, Y int32
	b = 0
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < b {
		goto j
	}
	if l0 == 0 {
		l = b
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e == 0 {
		l = b
		goto c
	}
	if e == 0 {
		d = b
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F == 18 {
		d = b
		goto b
	}
	f = e
k:
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G != 1 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if s == 0 {
		goto f
	}
	c = s
l:
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if H == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = 8764604
	if n == t {
		goto m
	}
	if n == 0 {
		goto n
	}
	o = n
	p = t
o:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if u != I {
		goto p
	}
	v = 1
	if u != 0 {
		o = o + v
		p = p + v
		goto o
	}
	g = 1
d:
	if g == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if h == 8873668 {
		goto h
	}
	w = 8873668
	if h == w {
		goto q
	}
	if h == 0 {
		goto r
	}
	q = h
	r = w
s:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if x != K {
		goto t
	}
	y = 1
	if x != 0 {
		q = q + y
		r = r + y
		goto s
	}
	i = 1
e:
	if i != 0 {
		goto h
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z != 0 {
		c = z
		goto l
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if A != 0 {
		f = A
		goto k
	}
	d = b
b:
	j = d
u:
	if j == 0 {
		l = b
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	B = Fn12158(m, S, j, -1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if B == 0 {
		goto v
	}
w:
	W = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[W].(func(*base.Module, int32))(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = B
c:
	Y = m.G0
	m.G0 = Y + 32
	return l
j:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch L - 2 {
	case 0:
		goto y
	default:
		d = b
		goto b
	case 14:
		goto z
	}
h:
	goto x
m:
	g = 1
	goto d
n:
	g = 0
	goto d
p:
	g = 0
	goto d
q:
	i = 1
	goto e
r:
	i = 0
	goto e
t:
	i = 0
	goto e
z:
	P = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Q = Fn12622(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
	goto b
y:
	N = Fn12456(m, c)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		j = N
		goto u
	}
a:
	return 0
v:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if C != 0 {
		goto A
	}
	k = 0
	Fn12202(m, k, k, k, 1, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto w
A:
	Fn12324(m, C)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn12839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, w, x, e, y, b, k, l, n, c, f, d, o, g, p, z int32
	var q, h, A, B, i, r, C, s, D, E, t, u, v, F int32
	j = 0
	if l1 == j {
		goto c
	}
	w = Fn27955(m, l1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[150]))
	e = m.T0[x].(func(*base.Module, int32) int32)(m, w+1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	i = 0
	if l0 != 0 {
		goto e
	}
	t = i
	u = j
	v = i
f:
	Fn12202(m, u, t, v, 19, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
c:
	return 0
a:
	return 0
d:
	b = l1
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	l = k - 9
	if int32(1)<<(uint(l)%32)&8388627 != 0 {
		goto h
	}
	n = 0
i:
	if n != 0 {
		goto j
	}
	c = k
	f = b
	d = e
k:
	switch c & 255 {
	case 0:
		goto b
	default:
	case 9, 10, 13, 32:
		goto l
	}
	q = c
	h = f + 1
m:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	c = A
	f = h
	d = d + 1
	goto k
h:
	n = base.B2i32(uint32(l) <= 23)
	goto i
j:
	b = b + 1
	goto g
n:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
	return e
b:
	goto n
o:
	q = 32
	h = g
	goto m
l:
	o = c
	g = f
p:
	switch o & 255 {
	case 0:
		goto b
	default:
		goto o
	case 9, 10, 13, 32:
	}
	p = g + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	o = z
	g = p
	goto p
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto q
	}
	s = i
r:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = s
	u = r
	v = E
	goto f
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = C
	goto r
}
func Fn12932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, n, c, A, d, o, e, p, q, r, f, g, h, s, B, t int32
	var b, C, u, D, E, i, v, w, x, j, F, G, H, I, J, K int32
	var L, k, N, O, y, P, Q, l int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if z != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if x != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if k != 0 {
		goto g
	}
h:
	Fn12927(m, l0, 8874046, 8839089)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
c:
	return l
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if n < 0 {
		l = 0
		goto c
	}
	c = n
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(a, uint32(A+c<<2)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if 0 < o {
		goto j
	}
k:
	w = 0
	if w < c {
		c = c - 1
		goto i
	}
	l = w
	goto c
j:
	e = 4
	p = o
	q = 0
l:
	r = *(*int32)(unsafe.Add(a, uint32(d)+64))
	f = *(*int32)(unsafe.Add(a, uint32(r+e-4)))
	if l1 == 0 {
		goto m
	}
	if l1 == f {
		goto n
	}
	if l1 == 0 {
		goto o
	}
	if f == 0 {
		goto p
	}
	g = l1
	h = f
q:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s != B {
		goto r
	}
	t = 1
	if s != 0 {
		g = g + t
		h = h + t
		goto q
	}
	b = 1
b:
	if b == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+64))
	u = C
t:
	D = *(*int32)(unsafe.Add(a, uint32(e+u)))
	return D
d:
	v = q + 2
	if v < i<<1 {
		e = e + 8
		p = i
		q = v
		goto l
	}
	goto k
s:
	E = *(*int32)(unsafe.Add(a, uint32(d)+68))
	i = E
	goto d
m:
	if f == 0 {
		u = r
		goto t
	}
	i = p
	goto d
n:
	b = 1
	goto b
o:
	b = 0
	goto b
p:
	b = 0
	goto b
r:
	b = 0
	goto b
f:
	j = Fn12754(m, x, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	H = Fn12158(m, G, j, -1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[J].(func(*base.Module, int32))(m, j)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return H
	}
a:
	return 0
u:
	return 0
v:
	y = Fn12479(m, k, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if y == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)+8))
	l = Q
	goto c
g:
	N = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if N != 0 {
		goto v
	}
	goto h
w:
	return 0
}
func Fn12983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, c, k, l, n, o, b, p, q, r, s, t, u, d int32
	var g, v, w, x, y, e, f, z int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 4 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if c&536870912 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c | 536870912
	if c&64 != 0 {
		goto g
	}
	if c&128 != 0 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if b == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 1 {
		d = b
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	if r&32 != 0 {
		d = b
		goto e
	}
	s = Fn12983(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == -1 {
		e = -1
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	d = u
e:
	g = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if g&256 != 0 {
		goto j
	}
	if g&64 != 0 {
		goto k
	}
	if g&128 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = y | 128
a:
	e = 0
c:
	f = e
d:
	z = m.G0
	m.G0 = z + 32
	return f
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k != 0 {
		e = 0
		goto c
	}
	Fn12927(m, l0, 8819027, 8921315)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		f = -1
		goto d
	}
b:
	return 0
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if n != 0 {
		e = 0
		goto c
	}
	Fn12927(m, l0, 8819027, 8921251)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = -1
	goto d
i:
	Fn12927(m, l0, 8819027, 8921351)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = -1
	goto d
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = v | 256
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = x | 64
	goto a
}
func Fn13139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, q, f, d, r, s, t, u, v, w, h, i, x, j, y, z int32
	var A, B, e, C, D, b, E, F, k, G, H, I, J, K, l, n int32
	var L, N, O, P, Q, R, S, o, T, U, p, V, W, X, c int32
	_, _ = E, W
	g = 0
	q = m.G0
	f = q - 16
	m.G0 = f
	d = -1
	if l0 == g {
		c = d
		goto b
	}
	if l2 == 0 {
		c = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		c = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if s == 0 {
		c = d
		goto b
	}
	if l1 != 0 {
		goto c
	}
	h = g
d:
	i = Fn12636(m, h, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = Fn13137(m, l0, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[z].(func(*base.Module, int32))(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j < 0 {
		c = d
		goto b
	}
	if l3 != 0 {
		goto e
	}
f:
	c = j
b:
	m.G0 = f + 16
	return c
c:
	t = Fn12622(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn12636(m, t, 9158226)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		h = v
		goto d
	}
a:
	return 0
e:
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	e = m.T0[B].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	k = Fn12622(m, 8527451)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l1 != 0 {
		goto h
	}
	l = k
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	n = Fn12622(m, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	if n == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	p = U
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = Fn12526(m, V, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f))) = 9348038
	b = 0
	E = Fn12213(m, b, b, b, D, b, 25, 2, 3, b, b, b, b, b, 8580213, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = d
	goto b
h:
	H = Fn12636(m, k, 9158226)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn12636(m, H, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = J
	goto i
j:
	Fn13122(m, l0, 2, 9348038)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[P].(func(*base.Module, int32))(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[R].(func(*base.Module, int32))(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = d
	goto b
k:
	p = 0
	goto l
}
func Fn13167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, p, q, r, i, b, s, j, k, l, n, f, t, u, g, v int32
	var d, w, x, y, z, e, A, B, C, D, E, o, h int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i < b {
		goto f
	}
	if b <= 0 {
		goto g
	}
	if 999999 < uint32(b) {
		goto h
	}
	j = 1000000
	k = 1
	l = int32(uint32(b+k) >> (uint(k) % 32))
	if uint32(j-l) < uint32(b) {
		goto i
	}
	n = l + b
j:
	f = n
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, _consts[151]))
	g = m.T0[u].(func(*base.Module, int32, int32) int32)(m, t, f<<2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto m
	}
n:
	Fn13165(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+132))
	q = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Fn12202(m, p, 0, q, 12, c+136)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(h<<2+o))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = s
	h = i
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = g
	h = E
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto o
	}
d:
	Fn13165(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
g:
	f = 10
	goto k
i:
	n = j
	goto j
m:
	w = *(*int32)(unsafe.Add(a, uint32(d)+132))
	x = *(*int32)(unsafe.Add(a, uint32(d)+128))
	Fn12202(m, w, 0, x, 12, d+136)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto n
o:
	A = *(*int32)(unsafe.Add(a, uint32(e)+132))
	B = *(*int32)(unsafe.Add(a, uint32(e)+128))
	Fn12202(m, A, 0, B, 12, e+136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, f, h, i, s, t, k, u, v, g, w, l, x, y, z, n int32
	var A, c, e, B, C, o, D, p, E, q, F, G, d, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, j, X, b int32
	r = m.G0
	f = r - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2036))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(i)+116))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+40)))
	if t&8 == 0 {
		goto h
	}
	g = 2
	if h == 256 {
		b = g
		goto b
	}
	if 65277 < h {
		b = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 131071 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == 256 {
		b = g
		goto b
	}
	if 65277 < l {
		b = g
		goto b
	}
f:
	if l2 != 128 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if x != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if y == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if z != 0 {
		goto e
	}
	n = Fn13781(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if uint32(n) < 2 {
		b = n
		goto b
	}
e:
	c = f + 12
	e = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+18)))
	switch B&3 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if C != 1 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if o == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	D = *(*int32)(unsafe.Add(a, uint32(e)+48))
	d = D
c:
	H = Fn15882(m, l1, 13, 2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto d
	}
	J = Fn15871(m, l1, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	L = Fn15871(m, l1, 2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	P = Fn13658(m, l0, l1, O, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	R = Fn15872(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto d
	}
	T = Fn15872(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		b = 1
		goto b
	}
d:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8975409, 458, 8536688)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 80, 786691, j, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	b = j
b:
	m.G0 = f + 16
	return b
h:
	k = 2
	if h < 771 {
		b = k
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == 65536 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 771 <= v {
		goto f
	}
	b = k
	goto b
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23321670
	d = 1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23321668
	d = 1
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23321668
	d = 2
	goto c
g:
	p = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if p == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		F = *(*int32)(unsafe.Add(a, uint32(q)+972))
		*(*int32)(unsafe.Add(a, uint32(c))) = F
		G = *(*int32)(unsafe.Add(a, uint32(q)+964))
		d = G
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	E = *(*int32)(unsafe.Add(a, uint32(e)+40))
	d = E
	goto c
}
func Fn13894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, b, i, e, q, j, d, r, k, l, s, t, f, u, v, g int32
	var n, w, x, o, y, z, A, B, C, D, h, E, c int32
	p = m.G0
	b = p - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) < 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	d = q<<8 | j
	if i-2 != d {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	l = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if d == k {
		goto c
	}
	if j&1 == 0 {
		goto e
	}
c:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1221, 8521855)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 50, 110, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = f
b:
	m.G0 = b + 16
	return c
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if v != 0 {
		goto f
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2168))
	Fn15841(m, y, 8977694, 1226)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2164)) = 0
	A = Fn13659(m, b+4, l0+2168, l0+2164)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		c = 1
		goto b
	}
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1239, 8521855)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 80, 786691, h, h)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = h
		goto b
	}
a:
	return 0
f:
	g = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(n)+116))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+40)))
	if x&8 != 0 {
		c = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o < 772 {
		c = g
		goto b
	}
	if o == 65536 {
		c = g
		goto b
	}
	goto d
	goto d
}
func Fn13903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, L, b, N, d, e, O, P, z, A, Q, R, S, T, n, U int32
	var V, g, W, o, h, B, X, i, p, C, D, Y, j, E, Z, F int32
	var k, q, aa, ab, ac, G, r, s, ad, t, H, ae, I, u, af, ag int32
	var ah, f, ai, aj, ak, v, al, am, an, ao, ap, aq, ar, as, w, J int32
	var at, K, au, av, aw, ax, c, ay, az, x, aA, l int32
	y = 0
	L = m.G0
	b = L - 16
	m.G0 = b
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	if N == y {
		goto i
	}
	d = b + 12
	e = b + 8
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O)+18)))
	switch P&3 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if z == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	S = *(*int32)(unsafe.Add(a, uint32(l0)+2156))
	*(*int32)(unsafe.Add(a, uint32(e))) = S
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T == 0 {
		goto n
	}
	n = 0
	if l0 == n {
		g = n
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != 0 {
		g = n
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = V
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W != 0 {
		goto o
	}
p:
	K = 1730
	au = Fn15872(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		c = K
		goto b
	}
	aw = Fn15872(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		c = K
		goto b
	}
	l = 1
e:
	m.G0 = b + 16
	return l
i:
	l = 2
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23321594
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23321592
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23321592
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)+400))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(A)+396))
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	goto c
b:
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8977694, c, 8521887)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	x = 0
	Fn13931(m, l0, 80, 786691, x, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = x
	goto e
n:
	c = 1692
	goto b
o:
	o = 0
	h = 1
	B = y
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(X+o))))
	p = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+980))
	if D == p {
		k = p
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)+976))
	j = Y
	E = D
r:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(j+16))))
	if i != Z {
		goto s
	}
	k = j
h:
	if k == 0 {
		goto t
	}
	q = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+116))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	G = k + ac&8
	r = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if r < q {
		f = q
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if s < 0 {
		f = q
		goto d
	}
	if s != 0 {
		goto u
	}
	t = 1
v:
	if r != 0 {
		goto w
	}
	u = t
x:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+116))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+40)))
	if ah&8 != 0 {
		f = u
		goto d
	}
	f = u
d:
	if f == 0 {
		w = h
		goto f
	}
	ai = Fn13628(m, l0, i, 131076)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		w = h
		goto f
	}
	if h != 0 {
		goto y
	}
z:
	ar = Fn15882(m, l1, base.I64_extend_i32_u(i), 2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		w = 0
		goto f
	}
	c = 1723
	goto b
f:
	J = B + 1
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(J) < uint32(at) {
		o = o + 2
		h = w
		B = J
		goto q
	}
	goto p
s:
	F = E - 1
	if F != 0 {
		j = j + 40
		E = F
		goto r
	}
	k = p
	goto h
t:
	f = 0
	goto d
u:
	ad = Fn13973(m, l0, g, s)
	a = m.M
	t = base.B2i32(ad <= 0)
	goto v
w:
	H = 0
	ae = Fn13973(m, l0, g, r)
	a = m.M
	if H <= ae {
		goto A
	}
	I = H
B:
	u = I
	goto x
A:
	I = t
	goto B
a:
	return 0
y:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	if i == ak {
		goto C
	}
	v = 1716
	al = Fn15882(m, l1, 10, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		c = v
		goto b
	}
	an = Fn15871(m, l1, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		c = v
		goto b
	}
	ap = Fn15871(m, l1, 2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		c = v
		goto b
	}
	goto z
C:
	l = 2
	goto e
}
func Fn14210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, G, H, I, l, f, p, h, c, J, K, L, N, v, n int32
	var i, e, w, x, q, O, y, r, j, z, s, P, A, B, t, Q int32
	var R, k, S, C, T, U, V, D, u, o, E, W, X, Y, F, d int32
	g = 0
	if l1 == g {
		d = g
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		d = g
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if G == 0 {
		d = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H & -16
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = l1
	f = l2
	p = g
	h = I
d:
	if h != 0 {
		goto e
	}
	n = l
	i = f
	e = p
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x < i {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = Fn14239(m, w, R, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if k <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	l = n
	f = i
	p = e
	h = k
	goto d
a:
	return d
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	W = *(*int32)(unsafe.Add(a, uint32(E)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = X | Y&15
	if 0 <= u {
		d = o
		goto a
	}
	if 0 < o {
		goto j
	}
	F = u
k:
	return F
e:
	if h < f {
		goto l
	}
	c = f
m:
	if c != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + c
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N - c
	v = p + c
	if f <= h {
		d = v
		goto a
	}
	n = l + c
	i = f - c
	e = v
	goto f
l:
	c = h
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, l, J+K, c)
	goto o
c:
	goto i
g:
	q = Fn14239(m, w, n, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if q <= 0 {
		u = q
		o = e
		goto c
	}
	y = n
	r = i
	j = q
	z = e
p:
	s = j + z
	if r == j {
		d = s
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	A = y + j
	B = r - j
	t = Fn14239(m, P, A, B)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if 0 < t {
		y = A
		r = B
		j = t
		z = s
		goto p
	}
	u = t
	o = s
	goto c
b:
	return 0
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	T = *(*int32)(unsafe.Add(a, uint32(C)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = U | V&15
	if 0 <= k {
		d = e
		goto a
	}
	if 0 < e {
		goto q
	}
	D = k
r:
	d = D
	goto a
q:
	D = e
	goto r
j:
	F = o
	goto k
}
func Fn14247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, d, q, r, i, s, j, t, u, k, v, w, b, e, l, x int32
	var y, f, z, g, A, B, C, D, n, E, F, o, G, H, h, c int32
	p = m.G0
	d = p - 16
	m.G0 = d
	if l1 == 0 {
		goto e
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	if l0 == j {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8987039, 633, 8818183)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 32, 120, n, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = d + 16
	return c
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8987039, 619, 8818183)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 32, 786690, i, i)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = -1
		goto b
	}
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8987039, 629, 8818183)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 32, 786690, k, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = -1
	goto b
c:
	c = h - l1
	goto b
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if F&128 != 0 {
		h = b
		goto c
	}
	o = 0
	G = Fn14237(m, l0, 2, o, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = f
		goto b
	}
	h = b
	goto c
g:
	b = l1
	e = 1024
i:
	l = Fn14240(m, l0, b, 1, d+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < l {
		goto j
	}
	f = l
k:
	if f <= 0 {
		goto l
	}
	g = b + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if A != 10 {
		goto m
	}
d:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(B)
	h = g
	goto c
j:
	f = y
	goto k
l:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
	goto h
m:
	if 2 < e {
		b = g
		e = e - 1
		goto i
	}
	goto d
	goto d
}
func Fn14251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, j, k, l, t, u, n, v, d, o, e, w, x, y, z int32
	var f, A, B, C, p, q, g, D, h, r, i, E, F, G, H, c int32
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	j = -2
	if l0 == 0 {
		c = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto c
	}
	if l1 != 14 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if l != 0 {
		goto d
	}
c:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8987039, 715, 8702780)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 32, 121, n, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = j
b:
	m.G0 = b + 16
	return c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
g:
	e = 0
	w = m.T0[d].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 6, b+12, e, 14, e, 1, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
h:
	if f <= 0 {
		c = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+44))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = B
	q = C
i:
	g = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, 14, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto j
	}
	if h == 0 {
		goto k
	}
l:
	i = 0
	E = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 134, b+12, i, 14, i, g, i)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		c = E
		goto b
	}
a:
	return 0
f:
	y = m.T0[o].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 6, b+12, 14, 0, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto h
e:
	if d != 0 {
		goto g
	}
	p = l
	q = l2
	goto i
k:
	G = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 134, b+12, 14, 0, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G
	goto b
j:
	if h != 0 {
		goto l
	}
	c = g
	goto b
}
func Fn14293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, k, l, n, o, g, p, d, q, w, e, x, r, h, y, s int32
	var c, i, b, z, A, B, C, t, D, f, j, E, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(v+int32(uint32(k^-1)>>7)&4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k & -16
	n = 2147483647
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(n) <= uint32(o) {
		goto b
	}
	g = o
c:
	p = l2 - 1
	if g < p {
		goto d
	}
	d = p
e:
	if d <= 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = 0
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+w))))
	if x != 10 {
		goto h
	}
	h = e + 1
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(y+int32(uint32(s^-1)>>7)&4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s & -16
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(h) < uint32(i) {
		goto j
	}
	b = i
k:
	if l1 == 0 {
		goto a
	}
	if b <= 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A - b
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B - b
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + b
	j = b
n:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+j))) = uint8(E)
	u = j
o:
	return u
b:
	g = n
	goto c
d:
	d = g
	goto e
f:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(q)
	return q
h:
	r = e + 1
	if d != r {
		e = r
		goto g
	}
	h = d
	goto i
j:
	b = h
	goto k
a:
	if i == 0 {
		goto p
	}
	f = b
q:
	if f <= 0 {
		u = f
		goto o
	}
	j = f
	goto n
l:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, l1, z, b)
	goto m
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if t != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D | 9
		f = t
		goto q
	}
	return 0
}
func Fn14418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, k, f, b, I, J, K, g, h, i, l, n, c, L, o, p int32
	var q, r, s, t, j, u, v, d, e, w, x, y, z, A, B, C int32
	var D, E, F, N, G int32
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if H == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l0 != l1 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 1
	i = b - h
	l = 2
	n = i << (uint(l) % 32)
	c = *(*int32)(unsafe.Add(a, uint32(n+f)))
	*(*int32)(unsafe.Add(a, uint32(g+n))) = int32(uint32(c) >> (uint(h) % 32))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = L - base.B2i32(c == h)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	if l <= b {
		goto d
	}
	G = o
e:
	if G == 0 {
		goto f
	}
g:
	return 1
a:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	return 1
b:
	I = Fn14345(m, l0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto h
	}
	if I == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	goto c
h:
	return 0
i:
	return 0
d:
	if i&1 != 0 {
		goto j
	}
	t = c
	j = i
k:
	if b != 2 {
		goto l
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = N
	goto e
j:
	p = 2
	q = b - p
	r = q << (uint(p) % 32)
	s = *(*int32)(unsafe.Add(a, uint32(r+f)))
	*(*int32)(unsafe.Add(a, uint32(g+r))) = c<<31 | int32(uint32(s)>>1)
	t = s
	j = q
	goto k
l:
	u = 2
	v = j<<(uint(u)%32) - 8
	d = f + v
	e = v + g
	w = t
	x = j + u
n:
	y = 4
	z = 31
	A = *(*int32)(unsafe.Add(a, uint32(d+y)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(e+y))) = w<<(uint(z)%32) | int32(uint32(A)>>(uint(B)%32))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A<<(uint(z)%32) | int32(uint32(C)>>(uint(B)%32))
	D = 8
	E = 2
	F = x - E
	if E < F {
		d = d - D
		e = e - D
		w = C
		x = F
		goto n
	}
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto g
}
func Fn14859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, aV, aW, o, p, q, aX, X, aY, r, h, Y, Z, aa, s, ab int32
	var ac, t, u, ad, ae, v, w, af, x, y, ag, z, A, ah, ai, aj int32
	var ak, al, am, an, ao, aZ, B, ap, aq, C, ar, D, E, as, F, G int32
	var at, H, I, au, av, J, a0, a1, a2, aw, a3, a4, ax, a5, a6, K int32
	var a7, b, ay, a8, d, a9, ba, bb, bc, bd, be, bf, az, bg, aA, bh int32
	var bi, bj, bk, bl, bm, bn, bo, aB, aC, bp, bq, br, bs, f, aD, aE int32
	var L, i, bt, g, aF, aG, aH, bu, bv, N, O, aI, aJ, aK, aL, aM int32
	var j, k, e, aN, bw, aO, P, bx, l, aP, n, Q, R, aQ, aR, by int32
	var bz, S, T, U, aS, bA, bB, V, bC, bD, aT, aU, bE, W, bF int32
	c = 0
	aV = m.G0
	m.G0 = aV - 32
	aW = m.G0
	if aW < c {
		goto l
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = p - 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aX&4 != 0 {
		goto m
	}
	if p == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(aZ+q<<2)))
	ap = 0
	aq = 16
	C = int32(uint32(B) >> (uint(aq) % 32))
	if C != 0 {
		goto o
	}
	ar = ap
p:
	if C != 0 {
		goto q
	}
	D = B
r:
	E = int32(uint32(D) >> 8)
	if E != 0 {
		goto s
	}
	as = 0
t:
	if E != 0 {
		goto u
	}
	F = D
v:
	G = int32(uint32(F) >> 4)
	if G != 0 {
		goto w
	}
	at = 0
x:
	if G != 0 {
		goto y
	}
	H = F
z:
	I = int32(uint32(H) >> 2)
	if I != 0 {
		goto A
	}
	au = 0
B:
	if I != 0 {
		goto C
	}
	av = H
D:
	J = q<<5 | base.B2i32(B != ap) | ar | as | at | au + base.B2i32(1 < uint32(av))
e:
	if 3 <= J {
		goto E
	}
F:
	Fn14959(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn14960(m, 8981101, 151, 8774670)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ax = 0
	Fn14961(m, 16, 103, ax, ax)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	W = 0
f:
	bF = m.G0
	m.G0 = bF + 32
	return W
l:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if l4 != 0 {
		b = l4
		ay = c
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	K = Fn14312(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if K != 0 {
		b = K
		ay = K
		goto g
	}
	W = 0
	goto f
m:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < X {
		goto H
	}
	an = o
I:
	if p != 0 {
		goto J
	}
	ao = 0
K:
	J = ao
	goto e
H:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = aY
	h = q
	Y = o
	Z = X
	aa = o
L:
	if h != 0 {
		goto M
	}
	s = -1
N:
	ab = 0
	ac = 16
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	u = int32(uint32(t) >> (uint(ac) % 32))
	if u != 0 {
		goto O
	}
	ad = ab
P:
	ae = 0
	if u != 0 {
		goto Q
	}
	v = t
R:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto S
	}
	af = ae
T:
	if w != 0 {
		goto U
	}
	x = v
V:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto W
	}
	ag = 0
X:
	if y != 0 {
		goto Y
	}
	z = x
Z:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto aa
	}
	ah = 0
ab:
	if A != 0 {
		goto ac
	}
	ai = z
ad:
	if h != 0 {
		goto ae
	}
	aj = ad | base.B2i32(t != ae) | af | ag | ah + base.B2i32(1 < uint32(ai))
af:
	ak = (s^-1)&32 + Y + aj
	al = 1
	am = Z - al
	if am != 0 {
		r = r + 4
		h = h - al
		Y = ak
		Z = am
		aa = s
		goto L
	}
	an = ak
	goto I
M:
	s = aa
	goto N
O:
	ad = ac
	goto P
Q:
	v = u
	goto R
S:
	af = 8
	goto T
U:
	x = w
	goto V
W:
	ag = 4
	goto X
Y:
	z = y
	goto Z
aa:
	ah = 2
	goto ab
ac:
	ai = A
	goto ad
ae:
	aj = ab
	goto af
J:
	ao = an
	goto K
n:
	J = 0
	goto e
o:
	ar = aq
	goto p
q:
	D = C
	goto r
s:
	as = 8
	goto t
u:
	F = E
	goto v
w:
	at = 4
	goto x
y:
	H = G
	goto z
A:
	au = 2
	goto B
C:
	av = I
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a0 <= 0 {
		goto ag
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aw = a2 & 1
ah:
	if aw != 0 {
		goto G
	}
	goto F
ag:
	aw = 0
	goto ah
a:
	return 0
g:
	Fn14317(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = Fn14319(m, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bb = Fn14344(m, ba, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		e = c
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = 0
	be = Fn14384(m, d, l2, l1, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		e = c
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(bg)+144))
	if aA != 0 {
		goto ai
	}
	bj = Fn14344(m, az, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		e = c
		goto b
	}
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bm = Fn14384(m, bl, l3, l1, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		e = c
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(bo)+144))
	if aB != 0 {
		goto ak
	}
al:
	br = Fn14429(m, d, 3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		e = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f != 0 {
		goto am
	}
	aD = 0
an:
	if aD == 0 {
		goto ao
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L != 0 {
		goto ap
	}
	i = 1
aq:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if L != bt {
		j = i
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aF < g {
		j = i
		goto c
	}
	if L != 0 {
		goto ar
	}
	aG = -1
as:
	if g < aF {
		goto h
	}
	if g <= 0 {
		goto at
	}
	aH = g<<2 - 4
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	N = aH + bu
	O = bv + aH
	aI = g + 1
au:
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(aK) < uint32(aJ) {
		j = i
		goto c
	}
	if uint32(aJ) < uint32(aK) {
		goto h
	}
	aL = 4
	aM = aI - 1
	if 2 <= aM {
		N = N - aL
		O = O - aL
		aI = aM
		goto au
	}
	k = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = base.B2i32(k == 0)
	e = 1
b:
	if b != 0 {
		goto av
	}
i:
	Fn14316(m, ay)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	W = e
	goto f
ai:
	bh = m.T0[aA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, az, d, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto aj
	}
	e = c
	goto b
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bp = m.T0[aB].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, aC, aC, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		e = c
		goto b
	}
	goto al
am:
	aD = d
	goto an
ao:
	if d != 0 {
		goto aw
	}
	aE = base.B2i32(f != 0)
ax:
	k = aE
	goto d
aw:
	aE = -1
	goto ax
ap:
	i = -1
	goto aq
c:
	k = j
	goto d
ar:
	aG = 1
	goto as
h:
	j = aG
	goto c
at:
	k = 0
	goto d
av:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aN != 0 {
		goto ay
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aO = bw - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(bx+aO<<2)))
	if uint32(P) <= uint32(l) {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = P - l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP - n
	Q = 1
	R = (aP - Q) & 15
	if n&Q == 0 {
		S = n
		T = R
		goto k
	}
	aQ = 1
	aR = n - aQ
	if R != 0 {
		S = aR
		T = R - aQ
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	S = aR
	T = 15
k:
	if P == l+Q {
		goto j
	}
	U = T
	aS = S
az:
	if U == 0 {
		goto aA
	}
	V = U - 1
aB:
	if V != 0 {
		goto aC
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	aT = 15
aD:
	aU = aS - 2
	if aU != 0 {
		U = aT
		aS = aU
		goto az
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	goto i
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN - 1
	goto i
aA:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	V = 15
	goto aB
aC:
	aT = V - 1
	goto aD
}
func Fn15133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, n, e, o, p, q, h, r, s, i, d, f, g, t int32
	var u, v, w, x, j, y, z, A, B, c int32
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	l = Fn14268(m, l0, 9313814, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= 0 {
		goto d
	}
	if l3 == 0 {
		goto c
	}
	e = 0
	o = Fn14268(m, l0, 9298438, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o <= 0 {
		c = e
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l3-1 != 0 {
		goto e
	}
	h = 9355702
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = Fn14268(m, l0, 8558181, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		c = e
		goto b
	}
	if l3 == 1 {
		goto c
	}
	i = 1
	d = 0
g:
	f = d + 1
	if f&15 == 0 {
		goto h
	}
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+(l2+i)))))
	if d == l3-2 {
		goto j
	}
	j = 9158226
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = Fn14268(m, l0, 8558181, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 < y {
		goto l
	}
	c = 0
b:
	m.G0 = b + 48
	return c
a:
	return 0
d:
	c = 0
	goto b
c:
	A = Fn14268(m, l0, 9355080, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = base.B2i32(0 < A)
	goto b
e:
	h = 9158226
	goto f
h:
	g = 0
	t = Fn14268(m, l0, 9355080, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		c = g
		goto b
	}
	v = Fn14268(m, l0, 9298438, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		c = g
		goto b
	}
	goto i
j:
	j = 9355702
	goto k
l:
	if l3-i == f {
		goto c
	}
	d = f
	goto g
}
func Fn15134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, f, h, b, q, g, r, s, t, u, v, i, w, x, y int32
	var z, A, j, B, C, k, D, E, F, l, G, H, n, I, J, o int32
	var p, K, L, e int32
	d = m.G0
	c = d + -64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = Fn15132(m, l0, 9298356, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = Fn15132(m, l0, 9298368, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k != 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l != -1 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if n != -1 {
		goto p
	}
e:
	o = 1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		e = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	K = Fn14268(m, l0, 9325782, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if 0 < K {
		e = o
		goto d
	}
c:
	e = 0
d:
	m.G0 = c - -64
	return e
g:
	switch f - 1126 {
	case 0:
		h = 23445328
		goto f
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto u
	case 86:
		goto v
	case 87:
		goto w
	case 88:
		goto x
	case 89:
		goto y
	case 90:
		goto z
	case 91:
		goto A
	default:
	}
	switch f - 1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
u:
	b = 0
a:
	if b == 0 {
		goto E
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	g = q
F:
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	r = Fn14268(m, l0, 9312835, d+-16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r <= 0 {
		goto c
	}
	e = 1
	goto d
f:
	b = h
	goto a
D:
	h = 23445692
	goto f
C:
	b = 23445664
	goto a
B:
	b = 23445636
	goto a
A:
	b = 23445608
	goto a
z:
	b = 23445580
	goto a
y:
	b = 23445552
	goto a
x:
	b = 23445524
	goto a
w:
	b = 23445496
	goto a
v:
	b = 23445468
	goto a
t:
	b = 23445440
	goto a
s:
	b = 23445412
	goto a
r:
	b = 23445384
	goto a
q:
	b = 23445356
	goto a
E:
	g = 0
	goto F
b:
	return 0
h:
	w = Fn15132(m, l0, 9298350, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto c
	}
	goto i
j:
	B = Fn15132(m, l0, 9298362, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto c
	}
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	E = Fn15133(m, l0, 9158058, k, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto c
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	G = Fn14268(m, l0, 9325722, d+-32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G <= 0 {
		goto c
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	I = Fn14268(m, l0, 9325734, d+-48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I <= 0 {
		goto c
	}
	goto e
	goto e
}
func Fn15216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, y, b, l, n, o, z, A, B, f, p, C, g, D, E, F int32
	var q, G, r, H, I, J, K, L, c, s, t, u, N, d, O, v int32
	var P, h, i, j, k, Q, R, w, S, T, U, V, W, X, Y, Z int32
	var x int32
	_ = Y
	e = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	l = b + 28
	n = b + 8
	if l != 0 {
		goto d
	}
e:
	if n != 0 {
		goto f
	}
g:
	f = b + 16
	p = b + 12
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if g == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if p == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(p))) = E
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F != 16 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 23381612 {
		goto j
	}
	K = Fn15203(m, 0, b+24, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
k:
	s = 104
	if c != 0 {
		goto l
	}
	t = s
	u = 86
m:
	h = u
	i = 0
	j = t
	k = e
c:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8982155, h, 8865079)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 5, j, w, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14084(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15176(m, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = e
n:
	m.G0 = b + 32
	return x
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = A
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto b
o:
	Fn14084(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = Fn15603(m, l0, X, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = 1
	goto n
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = Fn14142(m, b+28, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	v = Fn14035(m, d, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = v
	if v != 0 {
		goto o
	}
	h = 97
	i = c
	j = 109
	k = d
	goto c
i:
	t = 105
	u = 77
	goto m
j:
	I = Fn15205(m, 0, b+24, r)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		c = I
		goto k
	}
a:
	return 0
p:
	h = 91
	i = c
	j = s
	k = e
	goto c
}
func Fn15377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, i, j, k, c, d, l, n, o, p, q, r, s, t, u int32
	var v, e, w, x, f, y, z, g int32
	var A, B, C, D, E, F, G, H int64
	b = Fn15839(m, 84, 8985596, 105)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	g = 0
f:
	return g
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	A = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	k = j & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto g
	}
c:
	if l1&2 == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n&1 == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(o)
	B = *(*int64)(unsafe.Add(a, uint32(l0)+57))
	*(*int64)(unsafe.Add(a, uint32(b)+57)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)+49))
	*(*int64)(unsafe.Add(a, uint32(b)+49)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+41))
	*(*int64)(unsafe.Add(a, uint32(b)+41)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+33))
	*(*int64)(unsafe.Add(a, uint32(b)+33)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+25))
	*(*int64)(unsafe.Add(a, uint32(b)+25)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+17))
	*(*int64)(unsafe.Add(a, uint32(b)+17)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)+9))
	*(*int64)(unsafe.Add(a, uint32(b)+9)) = H
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	q = p | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(q)
d:
	if l1&1 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto b
	}
	s = Fn15373(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto h
	}
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8985596, 133, 8624748)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 16, 524304, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
i:
	Fn15372(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
b:
	g = b
	goto f
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	base.MemoryCopy(m, y, z, f)
	goto b
g:
	d = Fn15852(m, c, 8985596, 119)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn15589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, h, q, r, s, t, u, v, w, x, d, e, f, y, i int32
	var z, A, j, k, l, B, C, b, D, E, n, F, g, G, H, c int32
	if l1 == 0 {
		goto d
	}
	if l4 == 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8986999, 1495, 8808036)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 6, 786691, h, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
d:
	if l0 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto g
	}
h:
	Fn15593(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		c = 1
		goto c
	}
b:
	if l2 != 0 {
		goto j
	}
	l = 0
	if l1 == l {
		b = l
		goto e
	}
	B = Fn15412(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = B
e:
	if l4|b == 0 {
		goto k
	}
	g = 1
	if l0 == 0 {
		c = g
		goto c
	}
	if l4 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if b != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	c = g
c:
	return c
a:
	return 0
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if s == 0 {
		goto i
	}
	goto h
j:
	if l3 == -1 {
		goto o
	}
	d = l3
p:
	e = 56
q:
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if y&1 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = Fn27955(m, i)
	a = m.M
	if z != d {
		goto f
	}
	A = Fn15865(m, i, l2, d)
	a = m.M
	if A == 0 {
		k = f
		goto r
	}
f:
	j = e - 4
	if j != -4 {
		e = j
		goto q
	}
	k = 0
r:
	b = k
	goto e
o:
	x = Fn27955(m, l2)
	a = m.M
	d = x
	goto p
k:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8986999, 1534, 8808036)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 6, 156, n, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
l:
	G = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = G + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l4
	goto m
n:
	if l1 != 0 {
		c = g
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	return 1
}
func Fn15624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, A, b, n, o, e, h, B, C, D, p, E, q, f, g, F int32
	var G, H, i, r, s, I, t, J, K, j, k, u, l, v, L, w int32
	var N, O, x, P, y, Q, R, d int32
	var z, S, T int64
	c = 0
	A = m.G0
	b = A - 2128
	m.G0 = b
	if l1 == c {
		d = c
		goto a
	}
	if l2 == 0 {
		d = c
		goto a
	}
	n = b + 32
	o = 2048
	base.MemoryFill(m, n, int32(0), o)
	e = b + 2080
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	h = b + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = z
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = B
	S = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+2108)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+2100)) = T
	C = Fn15617(m, l0, b+2080)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		i = 0
		r = c
		goto c
	}
	p = b + 2080
	if p == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = base.B2i32(E != -1)
f:
	if q == 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+2096))
	if f == 0 {
		d = c
		goto a
	}
	g = Fn15839(m, f, 8986999, 2166)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if g == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2092)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2088)) = g
	G = Fn15617(m, l0, b+2080)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		i = g
		r = f
		goto c
	}
	k = g
	u = f
	l = 0
g:
	v = b + 2080
	if v == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = base.B2i32(L != -1)
i:
	if w != 0 {
		goto j
	}
	Fn15841(m, k, 8986999, 2184)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	d = l
a:
	m.G0 = b + 2128
	return d
k:
	x = b + 2080
	if x == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = base.B2i32(P != -1)
m:
	if y != 0 {
		goto n
	}
d:
	d = j
	goto a
c:
	s = b + 2080
	if s == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)+16))
	t = base.B2i32(I != -1)
p:
	if t != 0 {
		goto q
	}
	j = c
r:
	if i == 0 {
		goto k
	}
	k = i
	u = r
	l = j
	goto g
b:
	return 0
e:
	q = 0
	goto f
o:
	t = 0
	goto p
q:
	J = Fn15921(m, b+2080, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	j = J
	goto r
h:
	w = 0
	goto i
j:
	Fn15843(m, k, u, 8986999, 2182)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	d = l
	goto a
l:
	y = 0
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+2092))
	Fn15844(m, b+32, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn15749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, x, o, p, q, r, i, j, f, s, k, t, u, y int32
	var z, l, v, g, h, n, w, A, B, C, c int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == b {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	o = 1
	p = e - o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + o
	if x != 2 {
		c = b
		goto a
	}
	if p == 0 {
		c = b
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	r = 2
	i = e - r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	j = d + r
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	f = q & 255
	if 0 <= q {
		goto d
	}
	switch f - 129 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = b
	}
a:
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	if g == 0 {
		c = b
		goto a
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if w < 0 {
		c = b
		goto a
	}
	if g == 1 {
		goto c
	}
	if w != 0 {
		goto c
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	if 0 <= A {
		c = b
		goto a
	}
c:
	B = Fn14349(m, h, g, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	c = base.B2i32(B != 0)
	goto a
d:
	if uint32(i) < uint32(f) {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + j
	g = f
	h = j
	n = i - f
	goto b
f:
	if uint32(e) < 4 {
		c = b
		goto a
	}
	u = e - 4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	l = y | z<<8
	if uint32(u) < uint32(l) {
		c = b
		goto a
	}
	v = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + l
	g = l
	h = v
	n = u - l
	goto b
e:
	if i == 0 {
		c = b
		goto a
	}
	s = e - 3
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(s) < uint32(k) {
		c = b
		goto a
	}
	t = d + 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + k
	g = k
	h = t
	n = s - k
	goto b
g:
	return 0
}
func Fn16337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, p, b, q, r, s, h, t, u, v, w, x, i, j, y, z int32
	var k, A, B, g, C, l, D, c, E, F, G, n, e, f, H, o int32
	d = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn16077(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 912 {
		goto e
	}
	o = d
f:
	m.G0 = b + 16
	return o
a:
	return 0
e:
	h = Fn16361(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	u = Fn16362(m, h, b, b+4, b+8, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		f = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w < 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == 1 {
		goto h
	}
	i = 604
	j = 139
i:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8982197, i, 8699498)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 4, j, k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = d
b:
	Fn16346(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = f
	goto f
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	g = Fn15111(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g <= 0 {
		f = d
		goto b
	}
	l = 2
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(l) < uint32(c-672) {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if c != F {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G == g {
		n = l
		goto j
	}
d:
	n = 0
j:
	if c != 4 {
		goto k
	}
	e = 39
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 912
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	f = 1
	goto b
g:
	i = 596
	j = 150
	goto i
l:
	e = g << 2
	goto c
k:
	if c == 64 {
		e = c
		goto c
	}
	if c != 114 {
		goto l
	}
	e = 68
	goto c
}
func Fn16532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, u, b, c, k, v, w, x, y, l, z, A, n, o, p, g int32
	var h, i, j, q, r, B, C, D, E, F, G, s, H, I, f, t int32
	var J, K, e int32
	_ = y
	d = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c <= d {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = Fn14249(m, l0, l2, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		e = d
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = base.B2i32(c == 1)
	if c == 1 {
		goto d
	}
	l = 9158226
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	z = Fn14268(m, l0, 8558181, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z <= 0 {
		e = d
		goto b
	}
	if c == 1 {
		goto c
	}
	n = 0
	if n < c {
		goto f
	}
	o = n
g:
	p = 1
	g = -1
	h = p
	i = k + 1
	j = c - 2
	q = o - p
h:
	r = 24
	B = base.I32_div_u_s(h, r)
	if g+B*r == 0 {
		goto i
	}
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j != 0 {
		goto k
	}
	s = 9355702
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = Fn14268(m, l0, 8558181, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		e = d
		goto b
	}
	f = 1
	t = q - f
	if t != 0 {
		g = g - f
		h = h + f
		i = i + f
		j = j - f
		q = t
		goto h
	}
c:
	J = Fn14242(m, l0, 9355080, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = base.B2i32(J == 1)
b:
	m.G0 = b + 32
	return e
a:
	return 0
d:
	l = 9355702
	goto e
f:
	o = c
	goto g
i:
	C = Fn14242(m, l0, 9355080, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= 0 {
		e = d
		goto b
	}
	E = Fn14249(m, l0, l2, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		e = d
		goto b
	}
	goto j
k:
	s = 9158226
	goto l
}
func Fn16578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, r, s, j, e, f, t, u, v, g, c, k, h, w, l int32
	var x, y, z, A, B, C, D, E, F, d, G, H, I, n, o, J int32
	var p, i, K int32
	b = Fn16796(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if b == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto b
	}
	if b == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	j = s
h:
	if j <= 0 {
		i = 1
		goto e
	}
	e = 0
i:
	f = 0
	if b == f {
		g = f
		goto d
	}
	if e < 0 {
		g = f
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t <= e {
		g = f
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u+e<<2)))
	g = v
d:
	c = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto j
	}
	l = k
k:
	x = Fn27948(m, 8913073, c)
	a = m.M
	if x == 0 {
		d = 23553376
		goto a
	}
	y = Fn27948(m, 8799791, c)
	a = m.M
	if y == 0 {
		d = 23553388
		goto a
	}
	z = Fn27948(m, 8799831, c)
	a = m.M
	if z == 0 {
		d = 23553400
		goto a
	}
	A = Fn27948(m, 8932483, c)
	a = m.M
	if A == 0 {
		d = 23553412
		goto a
	}
	B = Fn27948(m, 8934502, c)
	a = m.M
	if B == 0 {
		d = 23553424
		goto a
	}
	C = Fn27948(m, 8660002, c)
	a = m.M
	if C == 0 {
		d = 23553436
		goto a
	}
	D = Fn27948(m, 8885290, c)
	a = m.M
	if D == 0 {
		d = 23553448
		goto a
	}
	E = Fn27948(m, 8641127, c)
	a = m.M
	if E == 0 {
		d = 23553460
		goto a
	}
	F = Fn27948(m, 8799844, c)
	a = m.M
	if F != 0 {
		goto b
	}
	d = 23553472
a:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = Fn14107(m, l, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if H == 0 {
		goto b
	}
	n = 1
	o = e + n
	if b == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	p = J
m:
	if o < p {
		e = o
		goto i
	}
	i = n
e:
	Fn16460(m, b, 9587)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return i
	}
c:
	return 0
f:
	return 0
b:
	i = 0
	goto e
g:
	j = -1
	goto h
j:
	h = Fn14086(m, 3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h == 0 {
		goto b
	}
	l = h
	goto k
l:
	p = -1
	goto m
}
func Fn16787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, s, x, n, b, o, y, t, z, q, e, c, A, r, B int32
	var p, C, D, E, u, F, v, G, H, g, h, i, I, J, j, k int32
	var l, K, L, N, w int32
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l0 == d {
		b = d
		goto d
	}
	s = Fn15852(m, l0, 8980752, 47)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if s != 0 {
		b = s
		goto d
	}
	n = 0
	if f == n {
		g = n
		h = d
		i = n
		goto b
	}
	j = n
	k = d
	l = n
c:
	Fn15841(m, j, 8980752, 74)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15841(m, l, 8980752, 75)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15841(m, k, 8980752, 76)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = 0
g:
	return w
b:
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn16448(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	j = g
	k = h
	l = i
	goto c
d:
	if l1 == 0 {
		e = d
		goto e
	}
	o = 0
	y = Fn27941(m, l1, o, l2)
	a = m.M
	if y != 0 {
		goto h
	}
	t = Fn15853(m, l1, l2, 8980752, 53)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto e
	}
	q = 0
	if f == q {
		g = o
		h = q
		i = b
		goto b
	}
	j = o
	k = q
	l = b
	goto c
a:
	return 0
e:
	c = Fn15838(m, 12, 8980752, 57)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	if f != 0 {
		goto j
	}
	p = Fn16444(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if p != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	if p != 0 {
		v = p
		goto f
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8980752, 60, 8780234)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 34, 524303, u, u)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = c
	h = e
	i = b
	goto b
h:
	if f == 0 {
		g = o
		h = d
		i = b
		goto b
	}
	j = o
	k = d
	l = b
	goto c
i:
	r = 0
	if f == r {
		g = r
		h = e
		i = b
		goto b
	}
	j = r
	k = e
	l = b
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	G = Fn16457(m, v, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		w = 1
		goto g
	}
	if f != 0 {
		j = c
		k = e
		l = b
		goto c
	}
	g = c
	h = e
	i = b
	goto b
j:
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = B
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 10672
	goto l
}
func Fn17265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, b, c, g, h, e, d, i, z, A, B, C, D, E, F, G int32
	var j, H, k, l, n, o, p, q, f, r, s, I, t, J, u, K int32
	var L, v, w, N, x int32
	var O, P, Q, R int64
	y = m.G0
	b = y - 32
	m.G0 = b
	if l4&7 != 0 {
		goto a
	}
	if uint32(l4+2147483639) <= 2147483662 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	c = l4 - 8
	if c != 0 {
		goto c
	}
d:
	if c == 0 {
		goto a
	}
	g = int32(uint32(c)>>3) * 6
	h = 0
e:
	e = l2 + l4 - 16
	d = g
	i = 0
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	A = z ^ d
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(A)
	if 256 <= uint32(d) {
		goto g
	}
h:
	P = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	j = b + 16
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, j, j, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	k = 8
	l = d - 1
	n = i + k
	if uint32(n) < uint32(c) {
		e = e - k
		d = l
		i = n
		goto f
	}
	o = h + 1
	if o != 6 {
		g = l
		h = o
		goto e
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	if l1 != 0 {
		goto i
	}
	p = 23607832
j:
	q = 0
	f = q
	r = q
k:
	s = b + 8 + f
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = p + f
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s+u))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	v = r | (I ^ J) | (K ^ L)
	w = f + 2
	if 8 != w {
		f = w
		r = v
		goto k
	}
	if v == 0 {
		x = c
		goto l
	}
	Fn15844(m, l2, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
a:
	x = 0
l:
	m.G0 = b + 32
	return x
c:
	base.MemoryCopy(m, l2, l3+8, c)
	goto d
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	C = B ^ int32(uint32(d)>>8)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	E = D ^ int32(uint32(d)>>16)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	G = F ^ int32(uint32(d)>>24)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(G)
	goto h
b:
	return 0
i:
	p = l1
	goto j
}
func Fn17791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, ag, k, r, s, ah, t, ai, aj, u, l, v, f, g, w int32
	var n, x, y, z, A, B, C, D, E, F, G, H, I, o, J, K int32
	var L, N, O, P, h, Q, R, S, T, U, V, W, X, d, ak, Y int32
	var Z, aa, ab, i, e, p, q, ac, ad, j, ae, af int32
	var al int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if ag != 3 {
		goto b
	}
	if c == 0 {
		goto c
	}
	if uint32(l2) < uint32(c) {
		goto d
	}
	d = c
e:
	if d != 0 {
		goto f
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	Y = l1 + d
	Z = l2 - d
	aa = ak - d
	ab = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = aa
	i = Y
	e = Z
	p = ab
i:
	if e == 0 {
		goto a
	}
	if uint32(e) < uint32(b) {
		goto j
	}
	q = base.I32_rem_u_s(e, b)
	ac = e - q
	Fn17783(m, l0, i, ac, b, p)
	a = m.M
	if q == 0 {
		goto a
	}
	ad = i + ac
	j = q
	ae = 1
k:
	af = l0 + 200
	Fn17783(m, l0, af, b, b, ae)
	a = m.M
	if j != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = b - j
a:
	return 1
b:
	k = l0 + 200
	r = k + c
	s = b - c
	if s != 0 {
		goto n
	}
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ah)
	t = k + b - 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aj = ai | 128
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aj)
	if uint32(b) <= uint32(b) {
		goto p
	}
q:
	Y = l1
	Z = l2
	aa = 0
	ab = 0
	goto h
n:
	base.MemoryFill(m, r, int32(0), s)
	goto o
p:
	u = int32(uint32(b) >> 3)
	l = k
	v = b
r:
	if u != 0 {
		goto s
	}
	W = l
t:
	Fn17781(m, l0)
	a = m.M
	X = v - b
	if uint32(b) <= uint32(X) {
		l = W
		v = X
		goto r
	}
	goto q
s:
	f = l
	g = l0
	w = u
u:
	al = *(*int64)(unsafe.Add(a, uint32(g)))
	n = 4
	x = *(*int32)(unsafe.Add(a, uint32(f+n)))
	y = -1431655766
	z = 3
	A = -858993460
	B = 5
	C = -252645136
	D = x & y * z & A * B & C
	E = 17
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = 16
	H = 1431655765
	I = x & H
	o = 1
	J = 858993459
	K = (int32(uint32(I)>>(uint(o)%32)) | I) & J
	L = 2
	N = 252645135
	O = (int32(uint32(K)>>(uint(L)%32)) | K) & N
	P = (int32(uint32(O)>>(uint(n)%32)) | O) & 16711935
	h = 8
	Q = F & H
	R = (int32(uint32(Q)>>(uint(o)%32)) | Q) & J
	S = (int32(uint32(R)>>(uint(L)%32)) | R) & N
	T = int32(uint32(S)>>(uint(n)%32)) | S
	*(*int64)(unsafe.Add(a, uint32(g))) = al ^ (base.I64_extend_i32_u(D*E&-16777216|int32(uint32(F&y*z&A*B&C*E&-16711936*257)>>(uint(G)%32))|D*4352&16711680)<<32 | base.I64_extend_i32_u((int32(uint32(P)>>(uint(h)%32))|P)<<(uint(G)%32)|(T&255|int32(uint32(T)>>(uint(h)%32))&65280)))
	U = f + h
	V = w - o
	if V != 0 {
		f = U
		g = g + h
		w = V
		goto u
	}
	W = U
	goto t
c:
	i = l1
	e = l2
	p = 1
	goto i
d:
	d = l2
	goto e
f:
	base.MemoryCopy(m, l1, l0+b-c+200, d)
	goto g
j:
	ad = i
	j = e
	ae = p
	goto k
l:
	base.MemoryCopy(m, ad, af, j)
	goto m
}
func Fn18033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, s, b, j, t, k, e, u, l, n, v, w, x, y, z, g int32
	var A, o, B, C, D, E, F, G, H, I, J, K, L, p, N, O int32
	var c, P, Q, h, R, S, i, T, U, q, f, V, W, X, r int32
	d = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == d {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = t
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = Fn14101(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto b
	}
	l = b + 28
	n = b + 24
	if l != 0 {
		goto f
	}
g:
	if n != 0 {
		goto h
	}
i:
	g = b + 16
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if o == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C != -1 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = Fn16077(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	N = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if K != N {
		f = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	c = Fn17899(m, k, l2+4, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		f = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+144))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if h == S<<2 {
		goto l
	}
	q = 0
m:
	if q != 0 {
		goto n
	}
	f = c
b:
	Fn14103(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn17900(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = d
o:
	m.G0 = b + 32
	return r
d:
	k = 0
	goto e
n:
	Fn14103(m, e)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		r = c
		goto o
	}
a:
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = y
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	goto c
k:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8973054, 659, 9161288)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	Fn14961(m, 57, 249, 8408541, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = d
	goto b
l:
	if h != 0 {
		goto p
	}
q:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = i
	T = *(*int32)(unsafe.Add(a, uint32(c)+144))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = c + U<<(uint(i)%32)
	q = i
	goto m
p:
	base.MemoryCopy(m, c, Q, h)
	goto q
}
func Fn18133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var o, b, h, p, q, r, s, t, u, i, j, d, v, w, x, y int32
	var z, A, B, C, D, E, k, l, f, F, G, H, g, n, I, J int32
	var K, e, L, c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	h = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	p = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if p != 0 {
		goto d
	}
	if l4 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	B = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, A, b+4, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = D
	l = E
g:
	f = Fn18391(m, l1, l2, l, k, l5, l6)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	g = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	switch I - 6 {
	case 0:
		goto i
	default:
		e = g
	case 10:
		goto j
	}
c:
	Fn14103(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = e
b:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	if l4 != 0 {
		goto k
	}
	i = h
	j = 0
l:
	d = Fn18390(m, l1, l2, j, i, l5, l6)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	x = Fn16963(m, l0, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn16143(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = x
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	r = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, q, b+12, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = t
	j = u
	goto l
a:
	return 0
n:
	c = 0
	goto b
m:
	Fn16143(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	goto b
e:
	k = -1
	l = 0
	goto g
f:
	c = 0
	goto b
h:
	G = Fn14481(m, 10245, l0, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
	goto c
j:
	Fn14084(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = g
	goto c
i:
	Fn14046(m, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = g
	goto c
}
func Fn19104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, r, d, h, e, i, s, t, c, j, b, u, v, k, w, l int32
	var n, x, o, y, z, p, q, A, B, C, D, E, F, f, G int32
	g = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = d + 8
	i = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = t << 3
f:
	if c == 0 {
		b = i
		goto b
	}
	if uint32(c) < 256 {
		b = i
		goto b
	}
	if uint32(c) < 65536 {
		b = 2
		goto b
	}
	if uint32(c) < 16777216 {
		goto g
	}
	j = 4
h:
	b = j
b:
	if 4 <= uint32(b) {
		goto i
	}
	l = b - 1
	*(*uint8)(unsafe.Add(a, uint32(e+l))) = uint8(c)
	if l == 0 {
		goto c
	}
	n = b - 2
	x = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(x)
	if n == 0 {
		goto c
	}
	o = b - 3
	y = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(y)
	if o == 0 {
		goto c
	}
	z = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b+e-4))) = uint8(z)
c:
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(b)
	p = 1
	*(*int32)(unsafe.Add(a, uint32(d+12))) = b + p
	q = p
j:
	if q == 0 {
		f = g
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = Fn15023(m, h, d+8, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		f = g
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = Fn15026(m, h, l1, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = base.B2i32(E != 0)
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	m.G0 = d + 16
	return f
e:
	c = 0
	goto f
g:
	j = 3
	goto h
i:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8985313, 54, 8855317)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 202, k, k)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		q = 0
		goto j
	}
a:
	return 0
}
func Fn19153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, u, d, v, c, e, w, f, x, g, y, h, z, i, A, j int32
	var B, k, C, l, D, n, E, o, F, p, G, q, H, r, I, s int32
	var J, K, t, L, N int32
	if l1 == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	d = u + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(d)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	c = 8
	e = v + int32(uint32(d)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(e)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	f = w + int32(uint32(e)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(f)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	g = x + int32(uint32(f)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(g)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	h = y + int32(uint32(g)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(h)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	i = z + int32(uint32(h)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(i)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	j = A + int32(uint32(i)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(j)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	k = B + int32(uint32(j)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(k)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	l = C + int32(uint32(k)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(l)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	n = D + int32(uint32(l)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(n)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	o = E + int32(uint32(n)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(o)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	p = F + int32(uint32(o)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(p)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	q = G + int32(uint32(p)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(q)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	r = H + int32(uint32(q)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(r)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	s = I + int32(uint32(r)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(s)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	K = J + int32(uint32(s)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(K)
	t = 0
	L = Fn19166(m, l0, l1, l2, l3, l4, t, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		return 0
	}
	return L
}
func Fn19612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, c, o, d, p, e, b, q, r, s, t, u, h, v, w, x int32
	var y, z, A, i, B, C, D, E, j, F, G, H, I, J, K, L int32
	var N, O, k, P, f, g, Q, R, S, T, U, l int32
	_, _ = G, Q
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn17066(m, o, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if d == e {
		f = e
		g = e
		goto b
	}
	b = Fn14432(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8981801, 327, 8864942)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 9, 524295, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = b
	g = d
b:
	Q = Fn14230(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14433(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = 0
e:
	m.G0 = c + 16
	return l
a:
	return 0
f:
	T = Fn19607(m, l0, 5, 8425646, 9009679, b, l3, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = T
	goto e
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = Fn14241(m, d, w, 2048, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == 0 {
		goto i
	}
	G = Fn14230(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = Fn14434(m, b, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J == L {
		goto f
	}
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8981801, 346, 8864942)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 9, 524295, k, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = b
	g = e
	goto b
c:
	r = Fn14434(m, b, 2048)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto g
	}
	goto d
h:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8981801, 333, 8864942)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 32, 524320, i, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = b
	g = d
	goto b
i:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8981801, 338, 8864942)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 9, 524556, j, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = b
	g = d
	goto b
}
func Fn19972(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, d, b, v, h, e, i, w, j, k, x, y, z, A, B, l int32
	var C, D, E, f, c, F, G, H, n, o, g, p, q, I, J, r int32
	var s, t, K, L, N, O, P, Q, R int32
	var S int64
	_ = x
	u = m.G0
	d = u - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if l1 == 0 {
		goto d
	}
	j = l1
	k = l2
e:
	x = Fn19973(m, l0, j, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if z == 2 {
		goto f
	}
g:
	Fn19967(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = d + 16
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		goto b
	}
	e = 0
	i = Fn19968(m, h, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
	k = e
	goto e
a:
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn19970(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(l)+220))
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, 1, d+12, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b
	H = 100
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	o = n
i:
	g = *(*int32)(unsafe.Add(a, uint32(o)+28))
	p = 8
	q = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(p)%32)) ^ base.I32_rotr(g, p)
	if q != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+28))
	r = J
k:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+72))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	Fn19910(m, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+228))
	S = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if S != 0 {
		goto c
	}
	Fn19974(m, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn19966(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto g
h:
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	o = G
	goto i
j:
	r = q
	goto k
}
func Fn19995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d int64
	var b, k, l, n, o, p, q, r, s, e, t, u, v, w, g, f int32
	var h, x, y, z, A, c, i, B, j, C, D, E, F, G int32
	_, _, _ = u, y, F
	d = base.I64_extend_i32_s(l2)
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch l3 - 1 {
	case 0:
		goto e
	default:
	case 15:
		goto f
	}
	r = Fn19921(m, b, l1, d, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
b:
	switch e {
	case 0:
		goto g
	default:
	case 18:
		goto h
	}
	Fn19997(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
f:
	n = Fn19996(m, b, l1, d, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	q = p | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(q)
	e = n
	goto b
e:
	k = Fn19996(m, b, l1, d, l4)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		e = k
		goto b
	}
a:
	return
g:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if f&2 == 0 {
		goto i
	}
	h = g & 255
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if h == x {
		c = f
		goto c
	}
	y = Fn19998(m, b, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	c = A
c:
	if c&18 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c&1024 != 0 {
		goto j
	}
	j = i
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+120))
	if j <= D {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = Fn19921(m, E, 8765921, -1, 1, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Fn19921(m, t, 8765921, -1, 1, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(g)
	c = f
	goto c
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	j = B + i
	goto k
}
func Fn20069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, c, k, r, b, l, d, n, o, s, t, u, e, v, w, x int32
	var y, z, f, A, h, B, i, C, g, p, D, E, F, j int32
	var G int64
	_ = x
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = 1
	if l2|l3 < 0 {
		f = l
		goto b
	}
	G = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	if G < base.I64_extend_i32_u(l3)+base.I64_extend_i32_u(l2) {
		f = l
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto g
	}
h:
	f = 4
b:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	Fn19925(m, b, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = f
c:
	if g == 0 {
		goto i
	}
d:
	E = Fn19916(m, b, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = E
e:
	m.G0 = c + 16
	return j
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 106384
	*(*int32)(unsafe.Add(a, uint32(c))) = 8796037
	k = 21
	Fn19851(m, k, 9005116, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = k
		goto e
	}
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	if e == 0 {
		goto k
	}
	i = e
l:
	Fn19925(m, b, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = i
	goto c
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	s = *(*int32)(unsafe.Add(a, uint32(o)+4))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = m.T0[l4].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, u+l3, l2, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e != 4 {
		goto j
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+151)))
	if w != 0 {
		goto m
	}
n:
	Fn19854(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto h
m:
	x = Fn19915(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	g = h
	goto c
k:
	h = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if B == h {
		goto o
	}
	i = h
	goto l
i:
	p = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if D == p {
		j = p
		goto e
	}
	goto d
	goto d
}
func Fn20119(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, o, p, h, q, r, s, c, t, u, v, w, x, f, y, z int32
	var A, g, B, C, i, D, b, d int32
	var j, k, l, n int64
	_ = z
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[153]))
	if o != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[157]))
	i = m.T0[C].(func(*base.Module, int32) int32)(m, 512)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if i == 0 {
		d = e
		goto b
	}
	b = i
d:
	base.MemoryFill(m, b, int32(0), int32(512))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	d = b
b:
	return d
e:
	p = *(*int32)(unsafe.Add(a, _consts[154]))
	h = m.T0[p].(func(*base.Module, int32) int32)(m, 512)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[155]))
	if uint32(r) <= 511 {
		goto f
	}
g:
	j = *(*int64)(unsafe.Add(a, _consts[156]))
	if j <= 0 {
		goto c
	}
	k = base.I64_extend_i32_s(h)
	l = int64(*(*uint32)(unsafe.Add(a, _consts[158])))
	if j-k <= l {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = 0
c:
	s = *(*int32)(unsafe.Add(a, _consts[157]))
	c = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[160]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[158]))
	f = v + x
	*(*int32)(unsafe.Add(a, _consts[158])) = f
	y = *(*int32)(unsafe.Add(a, _consts[161]))
	if uint32(y) < uint32(f) {
		goto i
	}
j:
	z = 25702052
	A = *(*int32)(unsafe.Add(a, _consts[162]))
	g = A + 1
	*(*int32)(unsafe.Add(a, _consts[162])) = g
	B = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(g) <= uint32(B) {
		b = c
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[163])) = g
	b = c
	goto d
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, _consts[155])) = 512
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[159])) = 1
	n = *(*int64)(unsafe.Add(a, _consts[164]))
	if n == 0 {
		goto c
	}
	if l < n-k {
		goto c
	}
	d = e
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[161])) = f
	goto j
}
func Fn20360(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, i, j, k, l, n, o, p, q, r, s int32
	var c, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O int32
	_, _, _, _, _, _, _ = g, n, p, x, z, H, J
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = Fn19911(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[153]))
	if D != 0 {
		goto g
	}
h:
	L = *(*int32)(unsafe.Add(a, _consts[165]))
	m.T0[L].(func(*base.Module, int32))(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = m.G0
	m.G0 = O + 32
	return 0
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	i = *(*int32)(unsafe.Add(a, _consts[153]))
	if i != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, _consts[165]))
	m.T0[r].(func(*base.Module, int32))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
i:
	j = *(*int32)(unsafe.Add(a, _consts[160]))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 25702016
	o = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = o - k
	p = 25702052
	q = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = q - 1
	goto j
e:
	t = *(*int32)(unsafe.Add(a, _consts[153]))
	if t != 0 {
		goto k
	}
l:
	B = *(*int32)(unsafe.Add(a, _consts[165]))
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
k:
	u = *(*int32)(unsafe.Add(a, _consts[160]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25702016
	y = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = y - v
	z = 25702052
	A = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = A - 1
	goto l
g:
	E = *(*int32)(unsafe.Add(a, _consts[160]))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 25702016
	I = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = I - F
	J = 25702052
	K = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = K - 1
	goto h
}
func Fn20451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, v, i, b, w, j, x, c, k, y, z, l, n, e, A, o int32
	var f, g, h, p, q, B, r, s, t, C int32
	var d int64
	u = l1
	if l2 != 0 {
		goto b
	}
	i = 0
c:
	b = Fn19876(m, l0, base.I64_extend_i32_u(i+52))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if b != 0 {
		goto e
	}
f:
	return b
b:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = v + 1
	goto c
d:
	return 0
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	x = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(x)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	if i == j {
		goto a
	}
	c = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k != 0 {
		goto g
	}
	l = j
h:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l+c))) = uint8(n)
	if l3 == n {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[166]))))
	if 0 <= A {
		goto a
	}
	if e == 34 {
		goto i
	}
	o = 67108864
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if e == 91 {
		goto k
	}
	f = e
l:
	g = 1
	h = c
m:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g+c))))
	if f == p {
		goto n
	}
	r = p
	s = g
o:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(r)
	t = 1
	g = s + t
	h = h + t
	goto m
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	goto f
g:
	if k != 0 {
		goto p
	}
q:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = z
	goto h
p:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	base.MemoryCopy(m, c, y, k)
	goto q
i:
	o = 67108992
	goto j
k:
	f = 93
	goto l
r:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(C)
	goto a
n:
	q = g + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+q))))
	if B != f {
		goto r
	}
	r = f
	s = q
	goto o
}
func Fn20616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, e, f, q, g, r, j, k, s, t, u, v, c, h int32
	var w, x, y, z, A, B, l, C, D, E, i, F, n, G, H, I int32
	var d int32
	_, _ = u, G
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = p + l2*12
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if g == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r < f {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g+f<<4-8)))
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+84)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	u = Fn20087(m, k, j, s, t, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if w != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	l = A + B*20
	*(*int32)(unsafe.Add(a, uint32(l-4))) = c
	C = 245
	*(*uint8)(unsafe.Add(a, uint32(l-19))) = uint8(C)
a:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if D != 69 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if E == 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if F <= i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = i + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = I + i*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = 89
c:
	m.G0 = b + 16
	return
b:
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+528))
	if x == 0 {
		goto f
	}
	Fn20223(m, h, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
f:
	Fn19980(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
e:
	n = 0
	G = Fn20060(m, l0, 89, l3, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn20954(m *base.Module, l0 int32) {
	a := m.M
	var g, h, c, i, j, b, k, l, n, o, p, q, d, r, s, e int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var f, J, K int32
	_, _, _, _, _, _ = n, p, r, x, D, F
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if i != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[167]))
	if uint32(b) < uint32(k) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(l) <= uint32(b) {
		goto b
	}
	n = 25702472
	o = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, _consts[169])) = b
	p = 25702020
	q = *(*int32)(unsafe.Add(a, _consts[170]))
	d = 1
	*(*int32)(unsafe.Add(a, _consts[170])) = q - d
	r = 25702476
	s = *(*int32)(unsafe.Add(a, _consts[171]))
	e = s + d
	*(*int32)(unsafe.Add(a, _consts[171])) = e
	t = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, _consts[173])) = base.B2i32(e < t)
a:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J - 1
	K = m.G0
	m.G0 = K + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0
	goto a
b:
	u = *(*int32)(unsafe.Add(a, _consts[160]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = 25702024
	y = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, _consts[174])) = y - v
	z = *(*int32)(unsafe.Add(a, _consts[153]))
	if z != 0 {
		goto f
	}
g:
	H = *(*int32)(unsafe.Add(a, _consts[165]))
	m.T0[H].(func(*base.Module, int32))(m, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto a
	}
c:
	return
f:
	A = *(*int32)(unsafe.Add(a, _consts[160]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = 25702016
	E = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = E - B
	F = 25702052
	G = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = G - 1
	goto g
}
func Fn21045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, p, q, c, r, e, s, h, t, i, j, u, d, v, w int32
	var k, f, g, l, x, y, n, z int32
	_ = x
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = l4
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = Fn21012(m, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	e = c & 255
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s != 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	if e == 11 {
		goto f
	}
	switch c - 100 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if c == 516 {
		d = 9086583
		goto a
	}
	j = 8589549
	if 28 < uint32(e) {
		d = j
		goto a
	}
	if int32(1)<<(uint(e)%32)&21037060 != 0 {
		d = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[175])))
	d = u
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	v = Fn19881(m, 8571005, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = v
	f = c
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if l != 0 {
		goto i
	}
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = n
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+160)) = n
	m.G0 = b + 32
	return f
b:
	return 0
c:
	if e != 11 {
		goto j
	}
	k = 0
k:
	f = k
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	h = Fn19881(m, 8562193, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	if h != 0 {
		goto l
	}
	i = 7
m:
	f = i
	goto d
l:
	i = 0
	goto m
h:
	d = 8838729
	goto a
g:
	d = 8838418
	goto a
j:
	k = c
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 0
	x = Fn20067(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn21092(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var u, R, S, d, v, T, U, e, w, V int64
	var ax, x, W, ay, az, aA, b, X, aB, aC, aD, j, k, y, o, aE int32
	var z, A, aF, aG, Y, Z, h, B, p, aa, aH, ab, ac, aI, aJ, aK int32
	var ad, q, ae, af, C, D, ag, aL, E, ah, F, f, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, ai, G, aU, aj, ak, aV, c, al, aW, aX, aY, l int32
	var n, H, r, aZ, I, J, a0, a1, am, an, i, K, s, ao, a2, ap int32
	var aq, a3, a4, a5, ar, t, as, at, L, N, au, a6, O, av, P, g int32
	var a7, a8, a9, ba, bb, bc, bd, be, aw, Q, bf int32
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	if u <= l2 {
		goto c
	}
d:
	return
c:
	R = 9223372032559808512
	S = l2 & R
	if S == u&R {
		goto e
	}
	x = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W + x
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(W+ay))) = uint8(x)
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = az + aA
	d = l2 >> 32
	if uint64(d) <= 127 {
		goto f
	}
	if uint64(d) <= 16383 {
		goto g
	}
	if uint64(d) <= 72057594037927935 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(d)
	F = base.I32_wrap_i64(d)
	f = 128
	aM = int32(uint32(F)>>8) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aM)
	aN = int32(uint32(F)>>15) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aN)
	aO = int32(uint32(F)>>22) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aO)
	aP = base.I32_wrap_i64(int64(uint64(d)>>29)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aP)
	aQ = base.I32_wrap_i64(int64(uint64(d)>>36)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aQ)
	aR = base.I32_wrap_i64(int64(uint64(d)>>43)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aR)
	aS = base.I32_wrap_i64(int64(uint64(d)>>50)) | f
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aS)
	aT = base.I32_wrap_i64(int64(uint64(d)>>57)) | f
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aT)
	ai = 9
i:
	G = ai
a:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = aU + G
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	ak = aj
	U = S
j:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aV + ak
	e = l2 - U + 2
	if uint64(e) <= 127 {
		goto k
	}
	if uint64(e) <= 16383 {
		goto l
	}
	if uint64(e) <= 72057594037927935 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e)
	P = base.I32_wrap_i64(e)
	g = 128
	a7 = int32(uint32(P)>>8) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(a7)
	a8 = int32(uint32(P)>>15) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(a8)
	a9 = int32(uint32(P)>>22) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(a9)
	ba = base.I32_wrap_i64(int64(uint64(e)>>29)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ba)
	bb = base.I32_wrap_i64(int64(uint64(e)>>36)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bb)
	bc = base.I32_wrap_i64(int64(uint64(e)>>43)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bc)
	bd = base.I32_wrap_i64(int64(uint64(e)>>50)) | g
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bd)
	be = base.I32_wrap_i64(int64(uint64(e)>>57)) | g
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(be)
	aw = 9
n:
	Q = aw
b:
	*(*int64)(unsafe.Add(a, uint32(l1))) = l2
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bf + Q
	goto d
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = ax
	U = u
	goto j
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	G = x
	goto a
g:
	X = base.I32_wrap_i64(d)
	aB = X & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aB)
	aC = int32(uint32(X)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	G = 2
	goto a
h:
	aD = m.G0
	j = aD - 16
	v = d
	k = 1
	y = j + 3
	o = 0
o:
	aE = base.I32_wrap_i64(v) | 128
	*(*uint8)(unsafe.Add(a, uint32(o+(j+6)))) = uint8(aE)
	z = 1
	A = o + z
	T = int64(uint64(v) >> 7)
	if T != 0 {
		v = T
		k = k + z
		y = y + z
		o = A
		goto o
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	aG = aF & 127
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(aG)
	Y = k & 3
	Z = 0
	if 4 <= uint32(k) {
		goto p
	}
	ae = o
	af = Z
q:
	C = b + af
	D = j + 6 + ae
	ag = Y
r:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aL)
	E = 1
	ah = ag - E
	if ah != 0 {
		C = C + E
		D = D - E
		ag = ah
		goto r
	}
s:
	ai = A
	goto i
p:
	h = y
	B = Z
t:
	p = b + B
	aa = 3
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h+aa))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aH)
	ab = 1
	ac = 2
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h+ac))))
	*(*uint8)(unsafe.Add(a, uint32(p+ab))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+ab))))
	*(*uint8)(unsafe.Add(a, uint32(p+ac))) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(p+aa))) = uint8(aK)
	ad = 4
	q = B + ad
	if k&-4 != q {
		h = h - ad
		B = q
		goto t
	}
	if Y == 0 {
		goto s
	}
	ae = q ^ -1 + A
	af = q
	goto q
k:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	Q = 1
	goto b
l:
	al = base.I32_wrap_i64(e)
	aW = al & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aW)
	aX = int32(uint32(al)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aX)
	Q = 2
	goto b
m:
	aY = m.G0
	l = aY - 16
	w = e
	n = 1
	H = l + 3
	r = 0
u:
	aZ = base.I32_wrap_i64(w) | 128
	*(*uint8)(unsafe.Add(a, uint32(r+(l+6)))) = uint8(aZ)
	I = 1
	J = r + I
	V = int64(uint64(w) >> 7)
	if V != 0 {
		w = V
		n = n + I
		H = H + I
		r = J
		goto u
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	a1 = a0 & 127
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(a1)
	am = n & 3
	an = 0
	if 4 <= uint32(n) {
		goto v
	}
	as = r
	at = an
w:
	L = c + at
	N = l + 6 + as
	au = am
x:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(a6)
	O = 1
	av = au - O
	if av != 0 {
		L = L + O
		N = N - O
		au = av
		goto x
	}
y:
	aw = J
	goto n
v:
	i = H
	K = an
z:
	s = c + K
	ao = 3
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+ao))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a2)
	ap = 1
	aq = 2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+aq))))
	*(*uint8)(unsafe.Add(a, uint32(s+ap))) = uint8(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+ap))))
	*(*uint8)(unsafe.Add(a, uint32(s+aq))) = uint8(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(s+ao))) = uint8(a5)
	ar = 4
	t = K + ar
	if n&-4 != t {
		i = i - ar
		K = t
		goto z
	}
	if am == 0 {
		goto y
	}
	as = t ^ -1 + J
	at = t
	goto w
}
func Fn21114(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, B, q, b, C, D, h, an, E, F, G, H, ao, ap, d, i int32
	var aq, I, j, ar, k, as, r, s, t, at, au, J, K, av, aw, L int32
	var u, N, O, e, ax, P, ay, az, aA, Q, c, aB, R, S, l, aC int32
	var T, U, V, W, aD, aE, f, n, aF, X, o, aG, p, aH, v, w int32
	var x, aI, aJ, Y, Z, aK, aL, aa, y, ab, ac, g, ad, aM, aN, aO int32
	var ae, af, ag, aP, aQ, z, ah, ai, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1 int32
	var aj, ak, al, am, a2 int64
	A = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if 2 <= A {
		goto i
	}
j:
	ag = l1 + 80
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+4)))
	z = ag + aQ*104
	a2 = *(*int64)(unsafe.Add(a, uint32(z)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = a2
	ah = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(base.B2i32(ah == ai))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if aR == ai {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aS != 0 {
		goto b
	}
	if ah == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)+96))
	if aT == 0 {
		goto k
	}
b:
	aU = Fn21090(m, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto l
	}
k:
	Fn21077(m, l0, l1, 0, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	return
i:
	B = l1 + 80
	q = A
m:
	b = q - 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	D = 2
	h = C + b<<(uint(D)%32)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	E = base.I32_div_s(an, D)
	if E <= b {
		goto n
	}
	H = C + b<<3
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	d = ao
	i = ap
o:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aq)
	I = l1 + 80
	j = I + i*104
	ar = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ar != 0 {
		goto p
	}
	O = d
q:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(O)
	e = 0
d:
	if e == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ax == 0 {
		goto r
	}
s:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	Q = base.I32_div_s(aA+e, int32(2))
	if Q < b {
		goto c
	}
	c = Q
t:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aB != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	S = 2
	l = R + c<<(uint(S)%32)
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	T = base.I32_div_s(aC, S)
	if T <= c {
		goto u
	}
	W = R + c<<3
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(W)+4)))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	f = aD
	n = aE
v:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(aF)
	X = l1 + 80
	o = X + n*104
	aG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aG != 0 {
		goto w
	}
	ac = f
x:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ac)
	g = 0
e:
	if g != 0 {
		goto y
	}
	ae = c
z:
	af = base.I32_div_s(ae, int32(2))
	if b <= af {
		c = af
		goto t
	}
c:
	if 2 < q {
		q = b
		goto m
	}
	goto j
n:
	F = 1
	G = (b - E) << (uint(F) % 32)
	d = G | F
	i = G
	goto o
p:
	k = I + d*104
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if as == 0 {
		goto A
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+76))
	s = *(*int32)(unsafe.Add(a, uint32(k)+76))
	if r < s {
		goto B
	}
	t = s
C:
	if 0 < t {
		goto D
	}
E:
	K = r - s
	if K != 0 {
		u = K
		goto f
	}
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(av)
	aj = *(*int64)(unsafe.Add(a, uint32(j)+88))
	ak = *(*int64)(unsafe.Add(a, uint32(k)+88))
	if aj == ak {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if aw == base.B2i32(ak < aj) {
		goto G
	}
	L = 1
H:
	u = L
f:
	if u < 0 {
		goto I
	}
	N = d
J:
	O = N
	goto q
A:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(i)
	e = 0
	goto d
B:
	t = r
	goto C
D:
	at = *(*int32)(unsafe.Add(a, uint32(j)+72))
	au = *(*int32)(unsafe.Add(a, uint32(k)+72))
	J = Fn27942(m, at, au, t)
	a = m.M
	if J != 0 {
		u = J
		goto f
	}
	goto E
F:
	e = d
	goto d
G:
	L = -1
	goto H
I:
	N = i
	goto J
r:
	P = B + e*104
	ay = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.T0[ay].(func(*base.Module, int32, int32, int32))(m, l0, P, 0)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		goto s
	}
a:
	return
u:
	U = 1
	V = (c - T) << (uint(U) % 32)
	f = V | U
	n = V
	goto v
w:
	p = X + f*104
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aH == 0 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+76))
	w = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if v < w {
		goto L
	}
	x = w
M:
	if 0 < x {
		goto N
	}
O:
	Z = v - w
	if Z != 0 {
		y = Z
		goto g
	}
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(aK)
	al = *(*int64)(unsafe.Add(a, uint32(o)+88))
	am = *(*int64)(unsafe.Add(a, uint32(p)+88))
	if al == am {
		goto P
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if aL == base.B2i32(am < al) {
		goto Q
	}
	aa = 1
R:
	y = aa
g:
	if y < 0 {
		goto S
	}
	ab = f
T:
	ac = ab
	goto x
K:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(n)
	g = 0
	goto e
L:
	x = v
	goto M
N:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+72))
	Y = Fn27942(m, aI, aJ, x)
	a = m.M
	if Y != 0 {
		y = Y
		goto g
	}
	goto O
P:
	g = f
	goto e
Q:
	aa = -1
	goto R
S:
	ab = n
	goto T
y:
	ad = B + g*104
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+36))
	m.T0[aM].(func(*base.Module, int32, int32, int32))(m, l0, ad, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ae = aO + g
	goto z
l:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aX == 0 {
		goto U
	}
h:
	return
U:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[a0].(func(*base.Module, int32, int32))(m, l1, ag+aZ*104)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn21345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, c, b, h, i, j, d, k, l, n, o, p, q, r, s, f int32
	var t, e, u, v, w int32
	var x, y int64
	g = m.G0
	c = g - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 - 256 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto a
	case 3:
		goto d
	default:
	}
	if l2 != 4 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if q&1 == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if r != 0 {
		goto a
	}
	base.MemoryCopy(m, l1+2088, b+84, int32(98))
a:
	m.G0 = c + 16
	return 0
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if s&1 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+237)))
	if f&32 != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	if t&254 == 4 {
		goto e
	}
	e = b + 200
f:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	Fn21701(m, l1, 5, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+237)))
	w = v | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+237)) = uint8(w)
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	goto a
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(h+i<<2+216))) = j
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+178)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+130)) = uint8(d)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+237)))
	l = k | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+237)) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if n&1 == d {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, l1+2088, p+84, int32(98))
	goto a
e:
	if f&1 == 0 {
		goto a
	}
	e = b + 216
	goto f
g:
	return 0
}
func Fn21770(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var b, d, s, t, h, i, j, k, e, c, l, f, n, g, o, p int64
	var u, q, r, v int64
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 1000000
	b = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = t
	if uint64(l2-9223372036854776) < 18437520701672696842 {
		goto a
	}
	if b == 0 {
		goto a
	}
	if 100 <= uint64(l2) {
		goto b
	}
	k = 1
c:
	e = l2 - k
	c = base.I64_div_s(e*1000, b)
	if c < 2 {
		goto a
	}
	if uint64(c) <= 999 {
		goto d
	}
	l = 1000
	f = base.I64_div_u_s(c, l)
	n = c - f*l
	g = base.I64_div_u_s(n, f)
	if uint64(n) < uint64(f) {
		goto a
	}
	o = b * g
	if uint64(o+999) < 1999 {
		goto a
	}
	p = 1000
	u = base.I64_div_s(o, p)
	q = u + b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g*p + 1000000
	if d == 0 {
		goto a
	}
	r = d * g
	if uint64(r+999) < 1999 {
		goto a
	}
	v = base.I64_div_s(r, int64(1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v + d
a:
	return
b:
	h = 4096
	i = base.I64_div_u_s(l2, int64(100))
	if uint64(h) <= uint64(i) {
		goto e
	}
	j = i
f:
	k = j
	goto c
e:
	j = h
	goto f
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c * 1000
	return
}
func Fn21845(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var u, O, k, v, l, w, x int64
	var P, b, n, f, Q, o, y, z, c, g, p, R, A, B, C, D int32
	var S, T, U, V, E, q, i, W, X, Y, Z, r, F, G, d, h int32
	var s, aa, H, I, J, K, ab, ac, L, ad, t, j, ae, af, ag, ah int32
	var N, ai, e int32
	u = 0
	P = m.G0
	b = P - 4128
	m.G0 = b
	n = 26
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int64)(unsafe.Add(a, uint32(f)+32))
	if O != u {
		e = n
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if Q == 0 {
		goto g
	}
	o = b + 16
	y = 0
	z = 16402
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(y)
	if l0 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	if g == 0 {
		goto i
	}
	p = g << 1
j:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(p+(c+84)))))
	if z == R {
		goto c
	}
	A = p - 2
	if A != 0 {
		p = A
		goto j
	}
	if 14 < uint32(g) {
		goto c
	}
	B = g
k:
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(c+B<<(uint(C)%32))+86)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	D = g + C
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(D)
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	U = m.T0[T].(func(*base.Module, int32, int64, int32) int32)(m, S, l2, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	E = b + 16
	q = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if q == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	if i == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W != 764702 {
		goto d
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(i)+84)))
	if uint32(X) < uint32(q) {
		goto d
	}
	Y = q - 1
	*(*uint16)(unsafe.Add(a, uint32(i)+84)) = uint16(Y)
d:
	switch U {
	case 0:
		goto h
	default:
	case 2:
		goto g
	}
	Fn21447(m, l0, 8700604, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = n
a:
	m.G0 = b + 4128
	return e
h:
	N = 0
	w = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if w <= 0 {
		e = N
		goto a
	}
	x = w - l2
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x
	if 0 < x {
		e = N
		goto a
	}
	Fn21447(m, l0, 8935340, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	e = 18
	goto a
g:
	k = u
l:
	v = l2 - k
	if v <= 4096 {
		goto m
	}
	r = 4096
n:
	F = 0
	G = 16388
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = uint16(F)
	if l0 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto e
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	if h == 0 {
		goto o
	}
	s = h << 1
p:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(s+(d+84)))))
	if G == aa {
		goto e
	}
	H = s - 2
	if H != 0 {
		s = H
		goto p
	}
	if 14 < uint32(h) {
		goto e
	}
	I = h
q:
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(d+I<<(uint(J)%32))+86)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = d
	K = h + J
	*(*uint16)(unsafe.Add(a, uint32(d)+84)) = uint16(K)
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = uint16(K)
e:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	L = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+16, 1, r, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	l = k + base.I64_extend_i32_u(L)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))))
	if t == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	if j == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if ae != 764702 {
		goto f
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(j)+84)))
	if uint32(af) < uint32(t) {
		goto f
	}
	ag = t - 1
	*(*uint16)(unsafe.Add(a, uint32(j)+84)) = uint16(ag)
f:
	if uint32(r) <= uint32(L-1) {
		goto r
	}
	if l < l2 {
		k = l
		goto l
	}
	goto h
i:
	B = y
	goto k
b:
	return 0
m:
	r = base.I32_wrap_i64(v)
	goto n
o:
	I = F
	goto q
r:
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	Fn21447(m, l0, 8436850, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	e = n
	goto a
}
func Fn22179(m *base.Module, l0 int32) {
	a := m.M
	var j, y, b, k, l, z, A, d, c, n, o, p, q, e, B, r int32
	var s, f, t, C, D, u, v, g, w, x, E, h, F, i int32
	var G int64
	j = 0
	y = m.G0
	b = y - 864
	m.G0 = b
	if l0 != 0 {
		goto d
	}
e:
	m.G0 = b + 864
	return
d:
	k = 856
	base.MemoryCopy(m, b+8, l0, k)
	base.MemoryFill(m, l0, int32(0), k)
	l = *(*int32)(unsafe.Add(a, uint32(b)+768))
	if l != 0 {
		goto f
	}
	Fn27978(m, l0)
	a = m.M
g:
	A = m.G0
	d = A - 192
	m.G0 = d
	c = b + 8
	n = b + 176
	o = -1
	p = j
	q = j
h:
	if o != 1 {
		goto i
	}
	f = p
	t = q
j:
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+180))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 14845
	*(*int32)(unsafe.Add(a, uint32(n))) = d + 16
	Fn22180(m, c, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto k
	}
a:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = i
l:
	m.G0 = d + 192
	goto e
f:
	m.T0[l].(func(*base.Module, int32, int32))(m, b+8, l0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto g
	}
b:
	return
i:
	if c == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if e == 0 {
		goto a
	}
	if c == e {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if B == 0 {
		goto a
	}
	r = d + 16
	s = d + 12
	if s != 0 {
		*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(r))) = s
		f = e
		t = 0
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	D = int32(m.ExcTag)
	G = int64(m.ExcVals[0])
	m.ExcPending = 0
	if D != 0 {
		m.ExcPending = 1
		goto b
	}
	u = int32(G)
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	w = d + 12
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x == 0 {
		goto c
	}
	if w == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if E == w {
		goto m
	}
	h = 0
n:
	if h == 0 {
		goto o
	}
	o = h
	p = f
	q = v
	goto h
c:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h = x
	goto n
o:
	Fn12098(m, g, v)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, i, c, j, k, l, f, n, o, g, p, q, r, s, t, h int32
	var u, d, e, v, w, x, y, z int32
	b = l3
	i = m.G0
	c = i - 768
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if j == 3 {
		goto e
	}
	if 256 < uint32(b) {
		goto f
	}
g:
	if b != 0 {
		goto h
	}
	f = 1
i:
	if f != 0 {
		goto j
	}
k:
	Fn22165(m, l0, 8786393)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 768
	return
f:
	Fn22167(m, l0, 8736634)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	if 0 <= b {
		goto l
	}
m:
	Fn22165(m, l0, 8736634)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if b <= int32(1)<<(uint(k)%32) {
		goto g
	}
	goto m
a:
	return
c:
	Fn22150(m, l0, l1, 4096, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	Fn22180(m, l0, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn22181(m, l0, 768)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = s
	h = Fn22181(m, l0, 768)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+424)) = uint16(b)
	if b == 0 {
		goto d
	}
	d = b * 3
	e = 0
	v = base.B2i32(d == e)
	if v == e {
		goto n
	}
o:
	if d == e {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	base.MemoryCopy(m, w, c, d)
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = x | 4096
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y | 8
	goto b
p:
	g = b * 3
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, c, l2, g)
	goto c
h:
	f = l2
	goto i
j:
	if b != 0 {
		goto p
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+744)))
	if n&1 != 0 {
		goto c
	}
	goto k
n:
	base.MemoryCopy(m, h, c, d)
	goto o
}
func Fn22279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var B, t, e, C, u, v, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	h = l1
	i = l3
	j = l4
b:
	k = i << 2
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + 4
		i = i + x
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	t = c + o
	e = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(C)
	u = c + n
	v = 2
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+v))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	*(*uint8)(unsafe.Add(a, uint32(t+e))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint8)(unsafe.Add(a, uint32(u+e))) = uint8(G)
	w = b + 6
	l = c + v
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var B, t, e, C, u, v, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	h = l1
	i = l3
	j = l4
b:
	k = i << 2
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + 4
		i = i + x
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	t = c + o
	e = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(C)
	u = c + n
	v = 2
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+v))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint8)(unsafe.Add(a, uint32(t+e))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	*(*uint8)(unsafe.Add(a, uint32(u+e))) = uint8(G)
	w = b + 8
	l = c + v
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var t, B, u, e, C, v, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	h = l1
	i = l3
	j = l4
b:
	k = i << 2
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + 4
		i = i + x
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	t = 2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	u = c + o
	e = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(C)
	v = c + n
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	*(*uint8)(unsafe.Add(a, uint32(u+e))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint8)(unsafe.Add(a, uint32(v+e))) = uint8(G)
	w = b + 6
	l = c + t
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var t, B, u, e, C, v, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	h = l1
	i = l3
	j = l4
b:
	k = i << 2
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + 4
		i = i + x
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	t = 2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	u = c + o
	e = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(C)
	v = c + n
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint8)(unsafe.Add(a, uint32(u+e))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	*(*uint8)(unsafe.Add(a, uint32(v+e))) = uint8(G)
	w = b + 8
	l = c + t
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var B, t, u, C, v, e, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	h = l1
	i = l3
	j = l4
b:
	k = i << 2
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + 4
		i = i + x
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	t = c + o
	u = 2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(C)
	v = c + n
	e = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	*(*uint8)(unsafe.Add(a, uint32(t+e))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint8)(unsafe.Add(a, uint32(v+e))) = uint8(G)
	w = b + 8
	l = c + u
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var e, B, t, u, C, v, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	h = l1
	i = l3
	j = l4
b:
	k = i << 2
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f+p))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+o))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + 4
		i = i + x
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	e = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(B)
	t = c + o
	u = 2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(C)
	v = c + n
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	*(*uint8)(unsafe.Add(a, uint32(t+e))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	*(*uint8)(unsafe.Add(a, uint32(v+e))) = uint8(G)
	w = b + 8
	l = c + u
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, l, G, f, n, o, g, p, q, r, s, t, u, v, b int32
	var c, d, w, x, y, e, z, A, B, C, h, D, H, E, i, I int32
	var F, J, K, L int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	l = j - k
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	G = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	f = l5 - 1
	if f == 0 {
	} else {
		if f&1 != 0 {
			n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
			g = 1
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n - (o + l>>(uint(g)%32))
			p = l2 + g
			q = l3 + g
			r = l4 + 4
			s = o
			t = l5 - 2
			u = n
		} else {
			p = l2
			q = l3
			r = l4
			s = k
			t = f
			u = j
		}
		if l5 == 2 {
		} else {
			v = 2
			b = p + v
			c = q + v
			d = r + 8
			w = s
			x = t
			y = u
			for {
				e = 1
				z = int32(*(*uint8)(unsafe.Add(a, uint32(b-e))))
				A = int32(*(*uint8)(unsafe.Add(a, uint32(c-e))))
				*(*int32)(unsafe.Add(a, uint32(d-4))) = z - ((y-w)>>(uint(e)%32) + A)
				B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				*(*int32)(unsafe.Add(a, uint32(d))) = B - ((z-A)>>(uint(e)%32) + C)
				h = 2
				D = x - h
				if D != 0 {
					b = b + h
					c = c + h
					d = d + 8
					w = C
					x = D
					y = B
					continue
				}
				break
				break
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if H == 0 {
	} else {
		E = G + l1<<2
		i = E + 52
		I = *(*int32)(unsafe.Add(a, uint32(i)))
		F = I - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = F
		if F != 0 {
		} else {
			J = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			K = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			L = base.I32_div_u_s(J, K)
			*(*int32)(unsafe.Add(a, uint32(i))) = L
			*(*int32)(unsafe.Add(a, uint32(E+12))) = 15010
		}
	}
	return
}
func Fn22373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, l, H, e, n, o, f, p, q, r, s, t, u, v, b int32
	var c, d, w, x, y, g, h, z, A, B, C, D, E, I, F, i int32
	var J, G, K, L, N int32
	j = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l3))))
	l = j - k
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	H = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	e = l5 - 1
	if e == 0 {
	} else {
		if e&1 != 0 {
			n = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
			o = int32(*(*int16)(unsafe.Add(a, uint32(l3)+2)))
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n - (o + l>>1)
			f = 2
			p = l2 + f
			q = l3 + f
			r = l4 + 4
			s = o
			t = l5 - f
			u = n
		} else {
			p = l2
			q = l3
			r = l4
			s = k
			t = e
			u = j
		}
		if l5 == 2 {
		} else {
			v = 4
			b = p + v
			c = q + v
			d = r + 8
			w = s
			x = t
			y = u
			for {
				g = 4
				h = 2
				z = int32(*(*int16)(unsafe.Add(a, uint32(b-h))))
				A = 1
				B = int32(*(*int16)(unsafe.Add(a, uint32(c-h))))
				*(*int32)(unsafe.Add(a, uint32(d-g))) = z - ((y-w)>>(uint(A)%32) + B)
				C = int32(*(*int16)(unsafe.Add(a, uint32(b))))
				D = int32(*(*int16)(unsafe.Add(a, uint32(c))))
				*(*int32)(unsafe.Add(a, uint32(d))) = C - ((z-B)>>(uint(A)%32) + D)
				E = x - h
				if E != 0 {
					b = b + g
					c = c + g
					d = d + 8
					w = D
					x = E
					y = C
					continue
				}
				break
				break
			}
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if I == 0 {
	} else {
		F = H + l1<<2
		i = F + 52
		J = *(*int32)(unsafe.Add(a, uint32(i)))
		G = J - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = G
		if G != 0 {
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			L = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			N = base.I32_div_u_s(K, L)
			*(*int32)(unsafe.Add(a, uint32(i))) = N
			*(*int32)(unsafe.Add(a, uint32(F+12))) = 15021
		}
	}
	return
}
func Fn22383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, k, l, H, e, n, o, f, p, q, r, s, t, u, v, b int32
	var c, d, w, x, y, g, h, z, A, B, C, D, E, I, F, i int32
	var J, G, K, L, N int32
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	l = j - k
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	H = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	e = l5 - 1
	if e == 0 {
	} else {
		if e&1 != 0 {
			n = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
			o = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+2)))
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n - (o + l>>1)
			f = 2
			p = l2 + f
			q = l3 + f
			r = l4 + 4
			s = o
			t = l5 - f
			u = n
		} else {
			p = l2
			q = l3
			r = l4
			s = k
			t = e
			u = j
		}
		if l5 == 2 {
		} else {
			v = 4
			b = p + v
			c = q + v
			d = r + 8
			w = s
			x = t
			y = u
			for {
				g = 4
				h = 2
				z = int32(*(*uint16)(unsafe.Add(a, uint32(b-h))))
				A = 1
				B = int32(*(*uint16)(unsafe.Add(a, uint32(c-h))))
				*(*int32)(unsafe.Add(a, uint32(d-g))) = z - ((y-w)>>(uint(A)%32) + B)
				C = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
				D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
				*(*int32)(unsafe.Add(a, uint32(d))) = C - ((z-B)>>(uint(A)%32) + D)
				E = x - h
				if E != 0 {
					b = b + g
					c = c + g
					d = d + 8
					w = D
					x = E
					y = C
					continue
				}
				break
				break
			}
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if I == 0 {
	} else {
		F = H + l1<<2
		i = F + 52
		J = *(*int32)(unsafe.Add(a, uint32(i)))
		G = J - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = G
		if G != 0 {
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			L = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			N = base.I32_div_u_s(K, L)
			*(*int32)(unsafe.Add(a, uint32(i))) = N
			*(*int32)(unsafe.Add(a, uint32(F+12))) = 15032
		}
	}
	return
}
func Fn22414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, t, u, b, c, i, j, A, k, l, n, B, d, v, w, e int32
	var f, o, p, C, q, r, s, D, g, x, y, z int32
	h = 0
	if h < l2 {
		t = 32
		if t <= l2 {
			u = t
		} else {
			u = l2
		}
		b = l4
		c = h
		i = l1
		j = h
		for {
			A = *(*int32)(unsafe.Add(a, uint32(i)))
			k = int32(*(*int16)(unsafe.Add(a, uint32(l0+A<<1))))
			if k == 0 {
				d = c
			} else {
				l = k >> 31
				n = int32(uint32(k^l-l) >> (uint(l3) % 32))
				if n == 0 {
					d = c
				} else {
					*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(n)
					B = n ^ l
					*(*uint16)(unsafe.Add(a, uint32(b+128))) = uint16(B)
					d = int32(int64(c) | int64(int32(1)<<(uint(j)%32)))
				}
			}
			v = j + 1
			if u != v {
				b = b + 2
				c = d
				i = i + 4
				j = v
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l5))) = d
		w = 0
		if 33 <= l2 {
			e = l4 + 192
			f = w
			o = l1 + 128
			p = 0
			for {
				C = *(*int32)(unsafe.Add(a, uint32(o)))
				q = int32(*(*int16)(unsafe.Add(a, uint32(l0+C<<1))))
				if q == 0 {
					g = f
				} else {
					r = q >> 31
					s = int32(uint32(q^r-r) >> (uint(l3) % 32))
					if s == 0 {
						g = f
					} else {
						D = s ^ r
						*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
						*(*uint16)(unsafe.Add(a, uint32(e-128))) = uint16(s)
						g = int32(int64(f) | int64(int32(1)<<(uint(p)%32)))
					}
				}
				x = p + 1
				if l2-32 != x {
					e = e + 2
					f = g
					o = o + 4
					p = x
					continue
				}
				break
				break
			}
			y = g
		} else {
			y = w
		}
		*(*int32)(unsafe.Add(a, uint32(l5)+4)) = y
		return
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = z
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = z
	return
}
func Fn22440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Z, aa, g, ab, d, j, t, u, v, w, k, l, ac, ad, x, y int32
	var z, A, B, C, D, e, E, f, F, h, ae, af, G, ag, ah, H int32
	var ai, aj, I, ak, al, J, K, L, N, am, O, P, n, i, o, p int32
	var Q, an, q, c, r, R, S, T, U, V, b, W, s, X, Y int32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g <= 0 {
	} else {
		d = ab << 1
		j = 0
		t = l2 + j
		u = l3 + j
		v = g & 3
		if v == j {
			B = g
			C = u
			D = t
		} else {
			w = v
			k = u
			l = t
			for {
				if d != 0 {
					ac = *(*int32)(unsafe.Add(a, uint32(k)))
					ad = *(*int32)(unsafe.Add(a, uint32(l)))
					base.MemoryCopy(m, ac, ad, d)
				} else {
				}
				x = 4
				y = k + x
				z = l + x
				A = w - 1
				if A != 0 {
					w = A
					k = y
					l = z
					continue
				}
				break
				break
			}
			B = g & -4
			C = y
			D = z
		}
		if uint32(g) < 4 {
		} else {
			e = C
			E = B + 4
			f = D
			for {
				F = 0
				h = base.B2i32(d == F)
				if h == F {
					ae = *(*int32)(unsafe.Add(a, uint32(e)))
					af = *(*int32)(unsafe.Add(a, uint32(f)))
					base.MemoryCopy(m, ae, af, d)
				} else {
				}
				if h == 0 {
					G = 4
					ag = *(*int32)(unsafe.Add(a, uint32(e+G)))
					ah = *(*int32)(unsafe.Add(a, uint32(f+G)))
					base.MemoryCopy(m, ag, ah, d)
				} else {
				}
				if h == 0 {
					H = 8
					ai = *(*int32)(unsafe.Add(a, uint32(e+H)))
					aj = *(*int32)(unsafe.Add(a, uint32(f+H)))
					base.MemoryCopy(m, ai, aj, d)
				} else {
				}
				if h == 0 {
					I = 12
					ak = *(*int32)(unsafe.Add(a, uint32(e+I)))
					al = *(*int32)(unsafe.Add(a, uint32(f+I)))
					base.MemoryCopy(m, ak, al, d)
				} else {
				}
				J = 16
				K = 4
				L = E - K
				if K < L {
					e = e + J
					E = L
					f = f + J
					continue
				}
				break
				break
			}
		}
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if N <= 0 {
	} else {
		am = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		if aa != 0 {
			O = 0
		} else {
			O = 3
		}
		P = am << (uint(O) % 32)
		n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		i = P - n
		if i <= 0 {
		} else {
			o = i & 7
			p = 0
			for {
				Q = 2
				an = *(*int32)(unsafe.Add(a, uint32(l3+p<<(uint(Q)%32))))
				q = an + n<<1
				c = int32(*(*uint16)(unsafe.Add(a, uint32(q-Q))))
				if o != 0 {
					r = q
					R = o
					for {
						*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(c)
						S = r + 2
						T = R - 1
						if T != 0 {
							r = S
							R = T
							continue
						}
						break
						break
					}
					U = S
					V = i - o
				} else {
					U = q
					V = i
				}
				if base.B2i32(4294967288 < uint32(n-P)) == 0 {
					b = U
					W = V + 8
					for {
						*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(c)
						s = 8
						*(*uint16)(unsafe.Add(a, uint32(b+s))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
						*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(c)
						X = W - s
						if s < X {
							b = b + 16
							W = X
							continue
						}
						break
						break
					}
				} else {
				}
				Y = p + 1
				if Y != N {
					p = Y
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var B, e, t, C, u, v, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto a
	}
	h = l2
	i = l3
	j = l4
b:
	k = h << 2
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+p))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f+o))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+n))))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + x
		i = i + 4
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = c + p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(B)
	e = 1
	t = c + o
	C = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(C)
	u = 2
	v = c + n
	D = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(b+u))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s+e))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t+e))))
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(v+e))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(G)
	w = b + 6
	l = c + u
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, i, j, k, y, n, z, o, A, p, q, r, c, b, s int32
	var t, B, e, u, C, v, D, E, F, G, w, l, f, g, H, I int32
	var J, x int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto a
	}
	h = l2
	i = l3
	j = l4
b:
	k = h << 2
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k+y)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(A+k)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = 0
	if d != 1 {
		goto c
	}
	f = r
	g = q
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+p))))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f+o))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+n))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(J)
e:
	x = 1
	if 2 <= j {
		h = h + x
		i = i + 4
		j = j - x
		goto b
	}
a:
	return
c:
	c = r
	b = q
f:
	s = 2
	t = c + p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(b+s))) = uint8(B)
	e = 1
	u = c + o
	C = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(C)
	v = c + n
	D = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(t+e))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u+e))))
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(v+e))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(G)
	w = b + 6
	l = c + s
	if d&-2 != l {
		c = l
		b = w
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	f = l
	g = w
	goto d
}
func Fn22728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, c, x, f, g, h, i, o, j, p, k, d, y, z, A, B int32
	var C, D, E, q, r, s, b, e, t, l, F, G, u, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, v, w int32
	n = 0
	if l3 <= n {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if c == 0 {
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l0)+460))
			f = *(*int32)(unsafe.Add(a, uint32(x)+28))
			g = *(*int32)(unsafe.Add(a, uint32(f)+8))
			h = *(*int32)(unsafe.Add(a, uint32(f)+4))
			i = *(*int32)(unsafe.Add(a, uint32(f)))
			o = 1
			j = n
			for {
				p = j << 2
				k = *(*int32)(unsafe.Add(a, uint32(l2+p)))
				d = *(*int32)(unsafe.Add(a, uint32(p+l1)))
				if c&o != 0 {
					y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
					z = int32(*(*uint8)(unsafe.Add(a, uint32(g+y))))
					A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
					B = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
					C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					D = int32(*(*uint8)(unsafe.Add(a, uint32(i+C))))
					E = z + (B + D)
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(E)
					q = d + 3
					r = k + 1
					s = c - o
				} else {
					q = d
					r = k
					s = c
				}
				if c != 1 {
					b = q
					e = r
					t = s
					for {
						l = 2
						F = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
						G = int32(*(*uint8)(unsafe.Add(a, uint32(g+F))))
						u = 1
						H = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
						I = int32(*(*uint8)(unsafe.Add(a, uint32(h+H))))
						J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
						K = int32(*(*uint8)(unsafe.Add(a, uint32(i+J))))
						L = G + (I + K)
						*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(L)
						N = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
						O = int32(*(*uint8)(unsafe.Add(a, uint32(g+N))))
						P = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
						Q = int32(*(*uint8)(unsafe.Add(a, uint32(h+P))))
						R = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
						S = int32(*(*uint8)(unsafe.Add(a, uint32(i+R))))
						T = O + (Q + S)
						*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(T)
						v = t - l
						if v != 0 {
							b = b + 6
							e = e + l
							t = v
							continue
						}
						break
						break
					}
				} else {
				}
				w = j + 1
				if w != l3 {
					j = w
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22810(m *base.Module, l0 int32) int32 {
	a := m.M
	var aP, aQ, N, O, b, u, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var P, a1, a2, Q, R, c, v, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, S, bd, be, T, U, d, w, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, V, bp, bq, W, X, e, x, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, Y, bB, bC, Z, aa, f, y, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, ab, bN, bO, ac, ad, g, z, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, ae, bZ, b0, af, ag, h, A, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, ah, cb, cc, ai, aj, i, B, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, ak, cn, co, al, am, j, C, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, an, cz, cA, ao, ap, k, D, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, aq, cL, cM, ar, as, l, E int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, at, cX, cY, au, av, n int32
	var F, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, aw, c9, da, ax, ay int32
	var o, G, db, dc, dd, de, df, dg, dh, di, dj, dk, az, dl, dm, aA int32
	var aB, p, H, dn, do, dp, dq, dr, ds, dt, du, dv, dw, aC, dx, dy int32
	var aD, aE, q, I, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, aF, dJ int32
	var dK, aG, aH, r, J, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, aI int32
	var dV, dW, aJ, aK, s, K, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var aL, d7, d8, aM, aN, t, L, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, aO, ej int32
	if l0 == 0 {
		goto s
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[178])))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aQ != 0 {
		goto t
	}
	aY = aP
u:
	if aY&255 != 0 {
		goto v
	}
	aZ = 0
w:
	a0 = aZ
x:
	P = a0
a:
	if P == 0 {
		goto y
	}
	if l0 == 0 {
		goto z
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a2 != 0 {
		goto A
	}
	ba = a1
B:
	if ba&255 != 0 {
		goto C
	}
	bb = 0
D:
	bc = bb
E:
	S = bc
b:
	if S == 0 {
		goto F
	}
	if l0 == 0 {
		goto G
	}
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[180])))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if be != 0 {
		goto H
	}
	bm = bd
I:
	if bm&255 != 0 {
		goto J
	}
	bn = 0
K:
	bo = bn
L:
	V = bo
c:
	if V == 0 {
		goto M
	}
	if l0 == 0 {
		goto N
	}
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[181])))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bq != 0 {
		goto O
	}
	by = bp
P:
	if by&255 != 0 {
		goto Q
	}
	bz = 0
R:
	bA = bz
S:
	Y = bA
d:
	if Y == 0 {
		goto T
	}
	if l0 == 0 {
		goto U
	}
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bC != 0 {
		goto V
	}
	bK = bB
W:
	if bK&255 != 0 {
		goto X
	}
	bL = 0
Y:
	bM = bL
Z:
	ab = bM
e:
	if ab == 0 {
		goto aa
	}
	if l0 == 0 {
		goto ab
	}
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[183])))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bO != 0 {
		goto ac
	}
	bW = bN
ad:
	if bW&255 != 0 {
		goto ae
	}
	bX = 0
af:
	bY = bX
ag:
	ae = bY
f:
	if ae == 0 {
		goto ah
	}
	if l0 == 0 {
		goto ai
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b0 != 0 {
		goto aj
	}
	b8 = bZ
ak:
	if b8&255 != 0 {
		goto al
	}
	b9 = 0
am:
	ca = b9
an:
	ah = ca
g:
	if ah == 0 {
		goto ao
	}
	if l0 == 0 {
		goto ap
	}
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[185])))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cc != 0 {
		goto aq
	}
	ck = cb
ar:
	if ck&255 != 0 {
		goto as
	}
	cl = 0
at:
	cm = cl
au:
	ak = cm
h:
	if ak == 0 {
		goto av
	}
	if l0 == 0 {
		goto aw
	}
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[186])))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if co != 0 {
		goto ax
	}
	cw = cn
ay:
	if cw&255 != 0 {
		goto az
	}
	cx = 0
aA:
	cy = cx
aB:
	an = cy
i:
	if an == 0 {
		goto aC
	}
	if l0 == 0 {
		goto aD
	}
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cA != 0 {
		goto aE
	}
	cI = cz
aF:
	if cI&255 != 0 {
		goto aG
	}
	cJ = 0
aH:
	cK = cJ
aI:
	aq = cK
j:
	if aq == 0 {
		goto aJ
	}
	if l0 == 0 {
		goto aK
	}
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cM != 0 {
		goto aL
	}
	cU = cL
aM:
	if cU&255 != 0 {
		goto aN
	}
	cV = 0
aO:
	cW = cV
aP:
	at = cW
k:
	if at == 0 {
		goto aQ
	}
	if l0 == 0 {
		goto aR
	}
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cY != 0 {
		goto aS
	}
	c6 = cX
aT:
	if c6&255 != 0 {
		goto aU
	}
	c7 = 0
aV:
	c8 = c7
aW:
	aw = c8
l:
	if aw == 0 {
		goto aX
	}
	if l0 == 0 {
		goto aY
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if da != 0 {
		goto aZ
	}
	di = c9
a0:
	if di&255 != 0 {
		goto a1
	}
	dj = 0
a2:
	dk = dj
a3:
	az = dk
m:
	if az == 0 {
		goto a4
	}
	if l0 == 0 {
		goto a5
	}
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[191])))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dm != 0 {
		goto a6
	}
	du = dl
a7:
	if du&255 != 0 {
		goto a8
	}
	dv = 0
a9:
	dw = dv
ba:
	aC = dw
n:
	if aC == 0 {
		goto bb
	}
	if l0 == 0 {
		goto bc
	}
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[192])))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dy != 0 {
		goto bd
	}
	dG = dx
be:
	if dG&255 != 0 {
		goto bf
	}
	dH = 0
bg:
	dI = dH
bh:
	aF = dI
o:
	if aF == 0 {
		goto bi
	}
	if l0 == 0 {
		goto bj
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, _consts[193])))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dK != 0 {
		goto bk
	}
	dS = dJ
bl:
	if dS&255 != 0 {
		goto bm
	}
	dT = 0
bn:
	dU = dT
bo:
	aI = dU
p:
	if aI == 0 {
		goto bp
	}
	if l0 == 0 {
		goto bq
	}
	dV = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dW != 0 {
		goto br
	}
	d4 = dV
bs:
	if d4&255 != 0 {
		goto bt
	}
	d5 = 0
bu:
	d6 = d5
bv:
	aL = d6
q:
	if aL == 0 {
		goto bw
	}
	if l0 == 0 {
		goto bx
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d8 != 0 {
		goto by
	}
	eg = d7
bz:
	if eg&255 != 0 {
		goto bA
	}
	eh = 0
bB:
	ei = eh
bC:
	aO = ei
r:
	if aO != 0 {
		goto bD
	}
	ej = 17
bE:
	return ej
s:
	P = -1
	goto a
t:
	N = l0 + 1
	O = 23886637
	b = aP
	u = aQ
bF:
	if b&255 == 0 {
		goto bG
	}
	if uint32((u-65)&255) < 26 {
		goto bH
	}
	aR = u
bI:
	aS = 255
	if uint32((b-65)&aS) < 26 {
		goto bJ
	}
	aT = b
bK:
	aU = aR&aS - aT&255
	if aU != 0 {
		a0 = aU
		goto x
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aX = 1
	if aW != 0 {
		N = N + aX
		O = O + aX
		b = aV
		u = aW
		goto bF
	}
	aY = aV
	goto u
bG:
	P = 1
	goto a
bH:
	aR = u | 32
	goto bI
bJ:
	aT = b | 32
	goto bK
v:
	aZ = -1
	goto w
y:
	return 0
z:
	S = -1
	goto b
A:
	Q = l0 + 1
	R = 8799977
	c = a1
	v = a2
bL:
	if c&255 == 0 {
		goto bM
	}
	if uint32((v-65)&255) < 26 {
		goto bN
	}
	a3 = v
bO:
	a4 = 255
	if uint32((c-65)&a4) < 26 {
		goto bP
	}
	a5 = c
bQ:
	a6 = a3&a4 - a5&255
	if a6 != 0 {
		bc = a6
		goto E
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	a9 = 1
	if a8 != 0 {
		Q = Q + a9
		R = R + a9
		c = a7
		v = a8
		goto bL
	}
	ba = a7
	goto B
bM:
	S = 1
	goto b
bN:
	a3 = v | 32
	goto bO
bP:
	a5 = c | 32
	goto bQ
C:
	bb = -1
	goto D
F:
	return 1
G:
	V = -1
	goto c
H:
	T = l0 + 1
	U = 8443276
	d = bd
	w = be
bR:
	if d&255 == 0 {
		goto bS
	}
	if uint32((w-65)&255) < 26 {
		goto bT
	}
	bf = w
bU:
	bg = 255
	if uint32((d-65)&bg) < 26 {
		goto bV
	}
	bh = d
bW:
	bi = bf&bg - bh&255
	if bi != 0 {
		bo = bi
		goto L
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bl = 1
	if bk != 0 {
		T = T + bl
		U = U + bl
		d = bj
		w = bk
		goto bR
	}
	bm = bj
	goto I
bS:
	V = 1
	goto c
bT:
	bf = w | 32
	goto bU
bV:
	bh = d | 32
	goto bW
J:
	bn = -1
	goto K
M:
	return 2
N:
	Y = -1
	goto d
O:
	W = l0 + 1
	X = 8962805
	e = bp
	x = bq
bX:
	if e&255 == 0 {
		goto bY
	}
	if uint32((x-65)&255) < 26 {
		goto bZ
	}
	br = x
b0:
	bs = 255
	if uint32((e-65)&bs) < 26 {
		goto b1
	}
	bt = e
b2:
	bu = br&bs - bt&255
	if bu != 0 {
		bA = bu
		goto S
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bx = 1
	if bw != 0 {
		W = W + bx
		X = X + bx
		e = bv
		x = bw
		goto bX
	}
	by = bv
	goto P
bY:
	Y = 1
	goto d
bZ:
	br = x | 32
	goto b0
b1:
	bt = e | 32
	goto b2
Q:
	bz = -1
	goto R
T:
	return 3
U:
	ab = -1
	goto e
V:
	Z = l0 + 1
	aa = 8688197
	f = bB
	y = bC
b3:
	if f&255 == 0 {
		goto b4
	}
	if uint32((y-65)&255) < 26 {
		goto b5
	}
	bD = y
b6:
	bE = 255
	if uint32((f-65)&bE) < 26 {
		goto b7
	}
	bF = f
b8:
	bG = bD&bE - bF&255
	if bG != 0 {
		bM = bG
		goto Z
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bJ = 1
	if bI != 0 {
		Z = Z + bJ
		aa = aa + bJ
		f = bH
		y = bI
		goto b3
	}
	bK = bH
	goto W
b4:
	ab = 1
	goto e
b5:
	bD = y | 32
	goto b6
b7:
	bF = f | 32
	goto b8
X:
	bL = -1
	goto Y
aa:
	return 4
ab:
	ae = -1
	goto f
ac:
	ac = l0 + 1
	ad = 8712427
	g = bN
	z = bO
b9:
	if g&255 == 0 {
		goto ca
	}
	if uint32((z-65)&255) < 26 {
		goto cb
	}
	bP = z
cc:
	bQ = 255
	if uint32((g-65)&bQ) < 26 {
		goto cd
	}
	bR = g
ce:
	bS = bP&bQ - bR&255
	if bS != 0 {
		bY = bS
		goto ag
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bV = 1
	if bU != 0 {
		ac = ac + bV
		ad = ad + bV
		g = bT
		z = bU
		goto b9
	}
	bW = bT
	goto ad
ca:
	ae = 1
	goto f
cb:
	bP = z | 32
	goto cc
cd:
	bR = g | 32
	goto ce
ae:
	bX = -1
	goto af
ah:
	return 5
ai:
	ah = -1
	goto g
aj:
	af = l0 + 1
	ag = 8968689
	h = bZ
	A = b0
cf:
	if h&255 == 0 {
		goto cg
	}
	if uint32((A-65)&255) < 26 {
		goto ch
	}
	b1 = A
ci:
	b2 = 255
	if uint32((h-65)&b2) < 26 {
		goto cj
	}
	b3 = h
ck:
	b4 = b1&b2 - b3&255
	if b4 != 0 {
		ca = b4
		goto an
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	b7 = 1
	if b6 != 0 {
		af = af + b7
		ag = ag + b7
		h = b5
		A = b6
		goto cf
	}
	b8 = b5
	goto ak
cg:
	ah = 1
	goto g
ch:
	b1 = A | 32
	goto ci
cj:
	b3 = h | 32
	goto ck
al:
	b9 = -1
	goto am
ao:
	return 6
ap:
	ak = -1
	goto h
aq:
	ai = l0 + 1
	aj = 8424775
	i = cb
	B = cc
cl:
	if i&255 == 0 {
		goto cm
	}
	if uint32((B-65)&255) < 26 {
		goto cn
	}
	cd = B
co:
	ce = 255
	if uint32((i-65)&ce) < 26 {
		goto cp
	}
	cf = i
cq:
	cg = cd&ce - cf&255
	if cg != 0 {
		cm = cg
		goto au
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	cj = 1
	if ci != 0 {
		ai = ai + cj
		aj = aj + cj
		i = ch
		B = ci
		goto cl
	}
	ck = ch
	goto ar
cm:
	ak = 1
	goto h
cn:
	cd = B | 32
	goto co
cp:
	cf = i | 32
	goto cq
as:
	cl = -1
	goto at
av:
	return 7
aw:
	an = -1
	goto i
ax:
	al = l0 + 1
	am = 8799919
	j = cn
	C = co
cr:
	if j&255 == 0 {
		goto cs
	}
	if uint32((C-65)&255) < 26 {
		goto ct
	}
	cp = C
cu:
	cq = 255
	if uint32((j-65)&cq) < 26 {
		goto cv
	}
	cr = j
cw:
	cs = cp&cq - cr&255
	if cs != 0 {
		cy = cs
		goto aB
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cv = 1
	if cu != 0 {
		al = al + cv
		am = am + cv
		j = ct
		C = cu
		goto cr
	}
	cw = ct
	goto ay
cs:
	an = 1
	goto i
ct:
	cp = C | 32
	goto cu
cv:
	cr = j | 32
	goto cw
az:
	cx = -1
	goto aA
aC:
	return 8
aD:
	aq = -1
	goto j
aE:
	ao = l0 + 1
	ap = 8688328
	k = cz
	D = cA
cx:
	if k&255 == 0 {
		goto cy
	}
	if uint32((D-65)&255) < 26 {
		goto cz
	}
	cB = D
cA:
	cC = 255
	if uint32((k-65)&cC) < 26 {
		goto cB
	}
	cD = k
cC:
	cE = cB&cC - cD&255
	if cE != 0 {
		cK = cE
		goto aI
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cH = 1
	if cG != 0 {
		ao = ao + cH
		ap = ap + cH
		k = cF
		D = cG
		goto cx
	}
	cI = cF
	goto aF
cy:
	aq = 1
	goto j
cz:
	cB = D | 32
	goto cA
cB:
	cD = k | 32
	goto cC
aG:
	cJ = -1
	goto aH
aJ:
	return 9
aK:
	at = -1
	goto k
aL:
	ar = l0 + 1
	as = 8967936
	l = cL
	E = cM
cD:
	if l&255 == 0 {
		goto cE
	}
	if uint32((E-65)&255) < 26 {
		goto cF
	}
	cN = E
cG:
	cO = 255
	if uint32((l-65)&cO) < 26 {
		goto cH
	}
	cP = l
cI:
	cQ = cN&cO - cP&255
	if cQ != 0 {
		cW = cQ
		goto aP
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	cT = 1
	if cS != 0 {
		ar = ar + cT
		as = as + cT
		l = cR
		E = cS
		goto cD
	}
	cU = cR
	goto aM
cE:
	at = 1
	goto k
cF:
	cN = E | 32
	goto cG
cH:
	cP = l | 32
	goto cI
aN:
	cV = -1
	goto aO
aQ:
	return 10
aR:
	aw = -1
	goto l
aS:
	au = l0 + 1
	av = 8968541
	n = cX
	F = cY
cJ:
	if n&255 == 0 {
		goto cK
	}
	if uint32((F-65)&255) < 26 {
		goto cL
	}
	cZ = F
cM:
	c0 = 255
	if uint32((n-65)&c0) < 26 {
		goto cN
	}
	c1 = n
cO:
	c2 = cZ&c0 - c1&255
	if c2 != 0 {
		c8 = c2
		goto aW
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	c5 = 1
	if c4 != 0 {
		au = au + c5
		av = av + c5
		n = c3
		F = c4
		goto cJ
	}
	c6 = c3
	goto aT
cK:
	aw = 1
	goto l
cL:
	cZ = F | 32
	goto cM
cN:
	c1 = n | 32
	goto cO
aU:
	c7 = -1
	goto aV
aX:
	return 11
aY:
	az = -1
	goto m
aZ:
	ax = l0 + 1
	ay = 8698514
	o = c9
	G = da
cP:
	if o&255 == 0 {
		goto cQ
	}
	if uint32((G-65)&255) < 26 {
		goto cR
	}
	db = G
cS:
	dc = 255
	if uint32((o-65)&dc) < 26 {
		goto cT
	}
	dd = o
cU:
	de = db&dc - dd&255
	if de != 0 {
		dk = de
		goto a3
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	dh = 1
	if dg != 0 {
		ax = ax + dh
		ay = ay + dh
		o = df
		G = dg
		goto cP
	}
	di = df
	goto a0
cQ:
	az = 1
	goto m
cR:
	db = G | 32
	goto cS
cT:
	dd = o | 32
	goto cU
a1:
	dj = -1
	goto a2
a4:
	return 12
a5:
	aC = -1
	goto n
a6:
	aA = l0 + 1
	aB = 9203848
	p = dl
	H = dm
cV:
	if p&255 == 0 {
		goto cW
	}
	if uint32((H-65)&255) < 26 {
		goto cX
	}
	dn = H
cY:
	do = 255
	if uint32((p-65)&do) < 26 {
		goto cZ
	}
	dp = p
c0:
	dq = dn&do - dp&255
	if dq != 0 {
		dw = dq
		goto ba
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	dt = 1
	if ds != 0 {
		aA = aA + dt
		aB = aB + dt
		p = dr
		H = ds
		goto cV
	}
	du = dr
	goto a7
cW:
	aC = 1
	goto n
cX:
	dn = H | 32
	goto cY
cZ:
	dp = p | 32
	goto c0
a8:
	dv = -1
	goto a9
bb:
	return 13
bc:
	aF = -1
	goto o
bd:
	aD = l0 + 1
	aE = 8729575
	q = dx
	I = dy
c1:
	if q&255 == 0 {
		goto c2
	}
	if uint32((I-65)&255) < 26 {
		goto c3
	}
	dz = I
c4:
	dA = 255
	if uint32((q-65)&dA) < 26 {
		goto c5
	}
	dB = q
c6:
	dC = dz&dA - dB&255
	if dC != 0 {
		dI = dC
		goto bh
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	dF = 1
	if dE != 0 {
		aD = aD + dF
		aE = aE + dF
		q = dD
		I = dE
		goto c1
	}
	dG = dD
	goto be
c2:
	aF = 1
	goto o
c3:
	dz = I | 32
	goto c4
c5:
	dB = q | 32
	goto c6
bf:
	dH = -1
	goto bg
bi:
	return 14
bj:
	aI = -1
	goto p
bk:
	aG = l0 + 1
	aH = 9000468
	r = dJ
	J = dK
c7:
	if r&255 == 0 {
		goto c8
	}
	if uint32((J-65)&255) < 26 {
		goto c9
	}
	dL = J
da:
	dM = 255
	if uint32((r-65)&dM) < 26 {
		goto db
	}
	dN = r
dc:
	dO = dL&dM - dN&255
	if dO != 0 {
		dU = dO
		goto bo
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	dR = 1
	if dQ != 0 {
		aG = aG + dR
		aH = aH + dR
		r = dP
		J = dQ
		goto c7
	}
	dS = dP
	goto bl
c8:
	aI = 1
	goto p
c9:
	dL = J | 32
	goto da
db:
	dN = r | 32
	goto dc
bm:
	dT = -1
	goto bn
bp:
	return 15
bq:
	aL = -1
	goto q
br:
	aJ = l0 + 1
	aK = 9002253
	s = dV
	K = dW
dd:
	if s&255 == 0 {
		goto de
	}
	if uint32((K-65)&255) < 26 {
		goto df
	}
	dX = K
dg:
	dY = 255
	if uint32((s-65)&dY) < 26 {
		goto dh
	}
	dZ = s
di:
	d0 = dX&dY - dZ&255
	if d0 != 0 {
		d6 = d0
		goto bv
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	d3 = 1
	if d2 != 0 {
		aJ = aJ + d3
		aK = aK + d3
		s = d1
		K = d2
		goto dd
	}
	d4 = d1
	goto bs
de:
	aL = 1
	goto q
df:
	dX = K | 32
	goto dg
dh:
	dZ = s | 32
	goto di
bt:
	d5 = -1
	goto bu
bw:
	return 16
bx:
	aO = -1
	goto r
by:
	aM = l0 + 1
	aN = 9000068
	t = d7
	L = d8
dj:
	if t&255 == 0 {
		goto dk
	}
	if uint32((L-65)&255) < 26 {
		goto dl
	}
	d9 = L
dm:
	ea = 255
	if uint32((t-65)&ea) < 26 {
		goto dn
	}
	eb = t
do:
	ec = d9&ea - eb&255
	if ec != 0 {
		ei = ec
		goto bC
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	ef = 1
	if ee != 0 {
		aM = aM + ef
		aN = aN + ef
		t = ed
		L = ee
		goto dj
	}
	eg = ed
	goto bz
dk:
	aO = 1
	goto r
dl:
	d9 = L | 32
	goto dm
dn:
	eb = t | 32
	goto do
bA:
	eh = -1
	goto bB
bD:
	ej = -1
	goto bE
}
func Fn23032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var X, b, Y, Z, aa, ab, g, D, ac, E, h, F, u, ad, ae, o int32
	var af, G, v, ag, ah, i, p, H, w, I, ai, J, aj, ak, K, L int32
	var N, al, j, x, am, an, O, ao, ap, aq, ar, as, at, au, c, d int32
	var av, q, aw, ax, ay, az, aA, f, r, P, aB, aC, aD, aE, aF, Q int32
	var k, e, y, aG, R, l, S, z, aH, aI, s, aJ, A, aK, aL, n int32
	var t, T, B, U, aM, V, aN, aO, W, C int32
	_ = aD
	X = m.G0
	b = X - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+44))
	m.T0[Z].(func(*base.Module, int32, int32, int32))(m, b+76, l2, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ab {
		goto b
	}
	g = b + 76
	D = 0
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ac <= D {
		L = D
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if E != 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = 0
	v = *(*int32)(unsafe.Add(a, uint32(af+G)))
	if G <= v {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	i = o
	p = ah + v&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = p
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if H != 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+0)))
	K = ak
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = K
	L = 1
k:
	if L == 0 {
		goto b
	}
	N = 0
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = 0
	x = 23891568
q:
	if int32(1)<<(uint(j)%32)&134030132 != 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	an = Fn27948(m, al, am)
	a = m.M
	if an != 0 {
		goto g
	}
	O = j + (l0 + 8)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ao != 0 {
		goto d
	}
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+108, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	c = b + 12
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	av = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	q = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if q == 0 {
		goto r
	}
	if d < -1 {
		goto e
	}
	if 0&base.B2i32(d == -1) != 0 {
		goto e
	}
	if d == -1 {
		goto s
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(q+d<<1))))
	if ax != 0 {
		goto e
	}
	f = d
	r = 8
h:
	if f <= 1023 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	P = r | -32
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 1
i:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn23033(m, aq, j, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn26647(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aF <= 0 {
		goto d
	}
b:
	m.G0 = b + 112
	return
a:
	return
l:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(E+0))))
	if !(u < F) {
		ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
		i = h
		p = ae + u - F
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	p = ad + u
	goto c
m:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i = o
	p = ag + v
	goto c
n:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(H+0))))
	I = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if I <= w {
		goto v
	}
	J = w
w:
	K = J | 1610612736
	goto o
v:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+28))
	J = ai + (w - I)
	goto w
x:
	k = b + 76
	e = N + 1
	y = 0
	if e < y {
		C = y
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aG <= e {
		C = y
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R != 0 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aJ+e<<2)))
	if 0 <= A {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	n = s
	t = aL + A&2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = t
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if T != 0 {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+e<<2)))
	W = aO
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = W
	C = 1
j:
	if C != 0 {
		N = e
		goto p
	}
	goto b
d:
	goto x
g:
	Q = j + 1
	if Q != 29 {
		j = Q
		x = x + 4
		goto q
	}
	goto d
r:
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aw)
	goto i
s:
	if d != -1 {
		f = d
		r = 8
		goto h
	}
	az = Fn26892(m, q)
	a = m.M
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = az
	r = aA
	goto h
e:
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ay)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto i
t:
	P = r&31 | f<<5
	goto u
y:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l)+20))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(R+e<<1))))
	if !(z < S) {
		aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
		n = l
		t = aI + z - S
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = l
	t = aH + z
	goto f
z:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	n = s
	t = aK + A
	goto f
A:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(T+e<<1))))
	U = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if U <= B {
		goto C
	}
	V = B
D:
	W = V | 1610612736
	goto B
C:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+28))
	V = aM + (B - U)
	goto D
}
func Fn23071(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, c, q, j, r, s, t, k, b, u, g, d, h, f, v, l int32
	var w, x, y, z, n, A, i, B, o, C, D, E, F, G, H, I int32
	var e int64
	_, _, _, _ = u, D, F, H
	p = m.G0
	c = p - 400
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < q {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j == 0 {
		goto e
	}
	if l3 != 0 {
		goto c
	}
	if 4294967294 < uint64(l1+2147483647) {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[196]))))
	if s&1 == 0 {
		goto c
	}
	Fn23063(m, l0, base.I32_wrap_i64(l1), base.I32_wrap_i64(int64(uint64(l1)>>63)), l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 400
	return l2
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Fn26629(m, l2)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return 0
c:
	k = 8
	b = c + k
	*(*int32)(unsafe.Add(a, uint32(b))) = 23895680
	u = Fn23205(m, c+12)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c + 160
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23911364
	d = c + 296
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23908372
	f = c + 360
	v = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(v)
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9355702
	Fn23546(m, d, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23587(m, x+752, b, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l3 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < z {
		goto d
	}
	n = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = Fn23241(m, c+376, l3, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n < 0 {
		goto f
	}
	o = n >> 5
g:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	Fn23232(m, b, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn23242(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 24307336
	F = Fn23228(m, b, c+376, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn23760(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
f:
	o = A
	goto g
}
func Fn23259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	a := m.M
	var l, n, g, o, K, p, L, q, r, c, s, N, t, O, u, v int64
	var P, w, Q, x, y, h, R, e int64
	var S, b, T, i, z, U, A, V, f, B, W, j, d, C, D, X int32
	var E, F, G, Y, Z, k, H, I, J int32
	l = 0
	S = m.G0
	b = S - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < T {
		e = l
		goto a
	}
	if 12 <= uint32(l2) {
		goto c
	}
	j = l1
d:
	n = base.I64_extend_i32_s(j)
	g = n - 1
	o = 4
	if 0 <= g {
		goto e
	}
	p = 1
	L = base.I64_div_s(g+p, o)
	q = L - p
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	D = base.B2i32(C <= d)
	*(*uint8)(unsafe.Add(a, uint32(l0)+248)) = uint8(D)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+249)))
	if X != 0 {
		goto g
	}
	F = D
h:
	G = j & 3
	r = q + n*365 + 1721058
	if F == 0 {
		goto i
	}
	if G != 0 {
		k = 0
		goto b
	}
	Y = base.I32_rem_s(d, int32(100))
	if Y != 0 {
		k = 1
		goto b
	}
	Z = base.I32_rem_s(d, int32(400))
	k = base.B2i32(Z == 0)
b:
	c = base.I64_extend_i32_s(d) - 1
	s = 400
	if 0 <= c {
		goto j
	}
	t = 1
	O = base.I64_div_s(c+t, s)
	u = O - t
k:
	v = 100
	if 0 <= c {
		goto l
	}
	w = 1
	Q = base.I64_div_s(c+w, v)
	x = Q - w
m:
	y = 32
	H = k
	h = ((u-x)<<(uint(y)%64)+8589934592)>>(uint(y)%64) + r
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == 0 {
		e = h
		goto a
	}
	if H != 0 {
		goto o
	}
	J = 23896304
p:
	R = int64(*(*int16)(unsafe.Add(a, uint32(I<<1+J))))
	e = h + R
a:
	m.G0 = b + 16
	return e
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = l
	goto a
c:
	i = 12
	z = b + 8
	if 0 <= l2 {
		goto r
	}
	A = 1
	V = base.I32_div_s(l2+A, i)
	f = V - A
s:
	if z != 0 {
		goto t
	}
u:
	B = f + l1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = B
	if base.B2i32(l1 < 0)^base.B2i32(B < f) != 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = W
	goto d
r:
	U = base.I32_div_s(l2, i)
	f = U
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(z))) = l2 - i*f
	goto u
e:
	K = base.I64_div_s(g, o)
	q = K
	goto f
g:
	E = base.B2i32(d < C)
	*(*uint8)(unsafe.Add(a, uint32(l0)+248)) = uint8(E)
	F = E
	goto h
i:
	H = base.B2i32(G == 0)
	h = r
	goto n
j:
	N = base.I64_div_s(c, s)
	u = N
	goto k
l:
	P = base.I64_div_s(c, v)
	x = P
	goto m
o:
	J = 23896272
	goto p
}
func Fn23305(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, b int32
	var s int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c <= 0 {
		goto b
	}
c:
	return
a:
	Fn22825(m, l0, 2, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	return
b:
	d = Fn27955(m, l1)
	a = m.M
	if 1 < uint32(d-3) {
		goto e
	}
	e = Fn27948(m, l1, 9203843)
	a = m.M
	if e == 0 {
		goto f
	}
	f = Fn27948(m, l1, 9194616)
	a = m.M
	if f == 0 {
		goto g
	}
	g = Fn27948(m, l1, 9187183)
	a = m.M
	if g == 0 {
		goto h
	}
	h = Fn27948(m, l1, 9182263)
	a = m.M
	if h == 0 {
		goto i
	}
	i = Fn27948(m, l1, 9176355)
	a = m.M
	if i == 0 {
		goto j
	}
	j = Fn27948(m, l1, 9084625)
	a = m.M
	if j == 0 {
		goto k
	}
	k = Fn27948(m, l1, 9173532)
	a = m.M
	if k == 0 {
		goto l
	}
	l = Fn27948(m, l1, 9165737)
	a = m.M
	if l == 0 {
		goto m
	}
	n = Fn27948(m, l1, 9163355)
	a = m.M
	if n == 0 {
		goto n
	}
	o = Fn27948(m, l1, 9159220)
	a = m.M
	if o == 0 {
		goto o
	}
	p = Fn27948(m, l1, 9208464)
	a = m.M
	if p == 0 {
		goto p
	}
	q = Fn27948(m, l1, 9203361)
	a = m.M
	if q == 0 {
		goto q
	}
	r = Fn27948(m, l1, 9192205)
	a = m.M
	if r == 0 {
		b = 12
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
f:
	b = 0
	goto a
g:
	b = 1
	goto a
h:
	b = 2
	goto a
i:
	b = 3
	goto a
j:
	b = 4
	goto a
k:
	b = 5
	goto a
l:
	b = 6
	goto a
m:
	b = 7
	goto a
n:
	b = 8
	goto a
o:
	b = 9
	goto a
p:
	b = 10
	goto a
q:
	b = 11
	goto a
d:
	return
}
func Fn23569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, v, w, x, y, z, A, B, C, j, c, f, D, k, l, E int32
	var d, n, g, h, F, G, e, o, p, q, r, s, H, b int32
	var t, I, u int64
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
		goto f
	}
	j = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		b = j
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if 0 <= f+D {
		goto d
	}
	b = 0
a:
	return b & 1
c:
	return 0
e:
	b = i
	goto a
f:
	b = i
	goto a
d:
	k = f + c - 1
	if k < 18 {
		b = j
		goto a
	}
	l = 0
	if k != 18 {
		b = l
		goto a
	}
	if 0 < c {
		goto g
	}
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	b = H
	goto a
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	d = 18 - f
	n = l
	g = 72 - f<<2
	h = 23908576
	t = base.I64_extend_i32_u(c)
i:
	if E&1 != 0 {
		goto j
	}
	if 15 < uint32(d) {
		e = 0
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	e = base.I32_wrap_i64(int64(uint64(I)>>(uint(base.I64_extend_i32_u(g))%64))) & 15
b:
	o = base.I32_extend8_s(e)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = base.I32_extend8_s(p)
	r = base.B2i32(o < q) | base.B2i32(o <= q)&n
	if e&255 != p {
		b = r
		goto a
	}
	s = 1
	u = t - 1
	if u != 0 {
		d = d - s
		n = r
		g = g - 4
		h = h + s
		t = u
		goto i
	}
	goto h
j:
	if uint32(c) <= uint32(d) {
		e = 0
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+d))))
	e = G
	goto b
}
func Fn23677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, f, w, x, y, z, A, B int32
	var i, j, C, D, E, F, G, H, I, J, K, L, N, O, P, k int32
	var c, d, g, Q, R, S, T, U, e, h, l, V, W, X, Y, Z int32
	var aa int32
	var n int64
	_, _ = X, Z
	o = m.G0
	b = o - 128
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch p - 100 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	case 12:
		goto l
	}
b:
	v = Fn24665(m, l1, l4)
	a = m.M
	f = v
c:
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < w {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+f<<6)+4)))
	if y&1 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+44))
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, b+96, l2, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if C == i {
		goto f
	}
	D = Fn23678(m, l0, b+96, j, b+72, l2, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = Fn27948(m, F, 8597303)
	a = m.M
	if G == 0 {
		goto f
	}
	H = Fn23678(m, l0, b+96, 8597303, b+72, l2, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto g
	}
f:
	J = Fn23678(m, l0, b+96, 9005075, b+72, l2, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+124, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	k = 8
	c = b + k
	d = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	g = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if g == 0 {
		goto m
	}
	if d < -1 {
		goto e
	}
	if 0&base.B2i32(d == -1) != 0 {
		goto e
	}
	if d == -1 {
		goto n
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(g+d<<1))))
	if R != 0 {
		goto e
	}
	e = d
	h = 8
h:
	if e <= 1023 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = h | -32
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 1
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = Fn26655(m, W+f<<6, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn26647(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.G0 = b + 128
	return
l:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if s != 101 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if t != 114 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if u != 0 {
		goto b
	}
	f = 9
	goto c
k:
	r = Fn27948(m, l1+1, 8615097)
	a = m.M
	if r != 0 {
		goto b
	}
	f = 10
	goto c
j:
	q = Fn27948(m, l1+1, 8699847)
	a = m.M
	if q != 0 {
		goto b
	}
	f = 8
	goto c
a:
	return
m:
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Q)
	goto i
n:
	if d != -1 {
		e = d
		h = 8
		goto h
	}
	T = Fn26892(m, g)
	a = m.M
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	e = T
	h = U
	goto h
e:
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto i
o:
	l = h&31 | e<<5
	goto p
}
func Fn24104(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var K, L, t, u, v, h, i, j, w, N, k, b, c, l, O, P int32
	var Q, R, n, o, S, T, U, V, x, y, z, A, p, B, f, C int32
	var D, W, X, e int32
	var d, g, E, q, r, F, G, H, I, J, s, Y, Z, aa int64
	_ = N
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if K != 0 {
		goto d
	}
	if l1 < 0 {
		goto e
	}
	d = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 0 < u {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	e = X
a:
	return e
d:
	L = Fn24105(m, l0, base.F64_convert_i64_s(l1))
	a = m.M
	return L
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t != 0 {
		e = t
		goto a
	}
	d = 0 - l1
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = 0
	i = u
h:
	j = int32(uint32(h+i) >> 1)
	w = *(*int32)(unsafe.Add(a, uint32(v+j<<2)))
	g = *(*int64)(unsafe.Add(a, uint32(w)))
	if g == d {
		e = w
		goto a
	}
	N = base.B2i32(d < g)
	if d < g {
		goto i
	}
	k = j + 1
j:
	if d < g {
		goto k
	}
	b = i
l:
	if k < b {
		h = k
		i = b
		goto h
	}
	if b == 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(v+b<<2-4)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if l != 0 {
		goto n
	}
o:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if o == n {
		f = n
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+56))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U == 0 {
		f = n
		goto b
	}
p:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if y == x {
		goto q
	}
	E = base.I64_extend_i32_u(y)
	if z&1 != 0 {
		goto r
	}
	q = 1
s:
	A = int32(uint32(z) >> 1)
	if A != 0 {
		goto t
	}
	J = q
u:
	s = J
v:
	Y = base.I64_rem_s(d, s)
	if Y != 0 {
		f = x
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	aa = base.I64_rem_s(Z, s)
	f = base.B2i32(aa != 0)
b:
	if f == 0 {
		e = c
		goto a
	}
	if b == 1 {
		goto w
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if D == C {
		e = C
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(D+b<<2-8)))
	return W
i:
	k = h
	goto j
k:
	b = j
	goto l
m:
	return 0
n:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+56))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto p
	}
	goto o
c:
	return 0
q:
	s = 0
	goto v
r:
	q = E
	goto s
t:
	p = A
	r = E
	F = q
x:
	G = r * r
	if p&1 != 0 {
		goto y
	}
	H = 1
z:
	I = H * F
	B = int32(uint32(p)>>1) & 32767
	if B != 0 {
		p = B
		r = G
		F = I
		goto x
	}
	J = I
	goto u
y:
	H = G
	goto z
w:
	return 0
}
func Fn24120(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, c, s, t, u, v, w, x, y, z, A, f, B, i, C, D int32
	var E, F, g, G, H, d, I, J, K, L, N, h, O, j, k, P int32
	var Q, R, S int32
	var b, l, e, n float64
	var o, p, q int64
	_, _, _ = K, P, R
	r = m.G0
	c = r + -64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < s {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	b = m.T0[u].(func(*base.Module, int32, float64) float64)(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if base.F64_eq(base.F64_abs(b), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_eq(base.F64_floor(b), b) != 0 {
		goto f
	}
	if f == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24106(m, f, b, l2, E+l3, l4, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	return
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = Fn24107(m, w, math.Float64frombits(uint64(0x7ff0000000000000)))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24217(m, x, b, l2, z+l3, l4, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto b
	}
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(d))) = 23895588
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+32))
	K = m.T0[J].(func(*base.Module, int32, float64, int32, int32) int32)(m, g, b, c, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = d + 16
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if j < h {
		goto g
	}
	k = j >> 5
h:
	P = Fn26684(m, l2, N+l3, h, c, h, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn26647(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
f:
	if f == 0 {
		goto c
	}
	B = Fn25718(m, b)
	a = m.M
	if B != 0 {
		goto i
	}
	l = float64(-1.8014398509481984e+16)
	if base.F64_lt(b, l) != 0 {
		e = l
		goto d
	}
	if base.F64_gt(b, float64(1.8014398509481984e+16)) == 0 {
		e = b
		goto d
	}
	e = float64(1.8014398509481984e+16)
d:
	i = base.F64_lt(e, float64(0))
	if i != 0 {
		goto j
	}
	n = e
k:
	o = base.I64_trunc_sat_f64_s(base.F64_floor(n))
	if i != 0 {
		goto l
	}
	p = o
m:
	q = p
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24103(m, f, q, l2, C+l3, l4, l5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	q = 0
	goto n
j:
	n = base.F64_neg(e)
	goto k
l:
	p = 0 - o
	goto m
g:
	k = O
	goto h
}
func Fn24681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, as, at, C, au, D, v, E, f, w, F, G, H, o, av, x int32
	var I, aw, J, ax, b, K, p, L, N, ay, O, az, c, aA, P, aB int32
	var aC, aD, i, j, Q, R, d, q, S, T, U, aE, V, aF, aG, y int32
	var W, X, Y, aH, Z, aI, aJ, r, g, aK, aa, aL, aM, aN, k, l int32
	var ab, ac, e, s, ad, ae, af, aO, ag, aP, aQ, z, ah, ai, aj, aR int32
	var ak, aS, aT, t, h, al, aU, aV, am, an, ao, ap, A, aW, aq, B int32
	var ar, u int32
	n = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = as - at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if D < n {
		goto m
	}
	v = D >> 5
n:
	if C < v {
		goto o
	}
	E = v
p:
	if E <= 0 {
		u = n
		goto g
	}
	f = n
	w = n
q:
	F = 65535
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = f + G
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if x < 0 {
		goto r
	}
	I = x >> 5
s:
	if uint32(H) < uint32(I) {
		goto t
	}
	b = F
u:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	L = p >> 5
	if p < 0 {
		goto v
	}
	N = L
w:
	if uint32(f) < uint32(N) {
		goto x
	}
	c = F
y:
	if l2 == 0 {
		goto h
	}
	if c == b {
		goto h
	}
	if uint32(b) <= 55295 {
		goto z
	}
	if uint32(b) <= 65535 {
		goto A
	}
	if 1114111 < uint32(b) {
		i = 3596
		goto c
	}
	if 919551 < uint32(b) {
		i = 13540
		goto c
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[197]))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aC<<1)+uint32(_consts[198]))))
	i = b&31 + aD<<2
c:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[198]))))
	if j&8 == 0 {
		goto B
	}
	Q = int32(uint32(j)>>3) & 8190
	R = int32(*(*int16)(unsafe.Add(a, uint32(Q)+uint32(_consts[199]))))
	if 0 <= R {
		goto i
	}
	if b == 73 {
		goto C
	}
	if b != 304 {
		goto i
	}
	g = 105
a:
	if uint32(c) <= 55295 {
		goto D
	}
	if uint32(c) <= 65535 {
		goto E
	}
	if 1114111 < uint32(c) {
		k = 3596
		goto d
	}
	if 919551 < uint32(c) {
		k = 13540
		goto d
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[197]))))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aM<<1)+uint32(_consts[198]))))
	k = c&31 + aN<<2
d:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[198]))))
	if l&8 == 0 {
		goto F
	}
	ab = int32(uint32(l)>>3) & 8190
	ac = int32(*(*int16)(unsafe.Add(a, uint32(ab)+uint32(_consts[199]))))
	if 0 <= ac {
		goto j
	}
	if c == 73 {
		goto G
	}
	if c != 304 {
		goto j
	}
	h = 105
b:
	if g != h {
		u = f
		goto g
	}
	al = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = al
	an = aU
	ao = al >> 5
	ap = aV
H:
	A = f + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = aW - ap
	if am < 0 {
		goto I
	}
	B = ao
J:
	if aq < B {
		goto K
	}
	ar = B
L:
	if A < ar {
		f = A
		w = w + 2
		goto q
	}
	u = A
g:
	return u
m:
	v = au
	goto n
o:
	E = C
	goto p
r:
	I = av
	goto s
t:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if x&2 != 0 {
		goto M
	}
	J = aw
N:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1+J))))
	b = ax
	goto u
M:
	J = o + 6
	goto N
v:
	N = K
	goto w
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if p&2 != 0 {
		goto O
	}
	O = ay
P:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(O+w))))
	c = az
	goto y
O:
	O = l1 + 6
	goto P
h:
	if c != b {
		u = f
		goto g
	}
	am = p
	an = K
	ao = L
	ap = G
	goto H
e:
	g = r
	goto a
z:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[198]))))
	i = b&31 + aA<<2
	goto c
A:
	if uint32(b) < 56320 {
		goto Q
	}
	P = 0
R:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+P)+uint32(_consts[198]))))
	i = b&31 + aB<<2
	goto c
Q:
	P = 640
	goto R
B:
	if j&2 == 0 {
		r = b
		goto e
	}
	g = b + base.I32_extend16_s(j)>>7
	goto a
i:
	d = R & 65535
	if d&512 != 0 {
		r = b
		goto e
	}
	q = Q + 24075186
	if d&16 != 0 {
		goto S
	}
	S = 0
T:
	if S == 0 {
		goto U
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[200]))))
	U = 0
	if d&256 == U {
		goto V
	}
	V = q + T<<2
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(V)+2)))
	y = aF<<16 | aG
W:
	if d&1024 != 0 {
		goto X
	}
	W = y
Y:
	g = W + b
	goto a
C:
	g = 305
	goto a
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(X)%32))^int64(int32(-1)))&d)+uint32(_consts[200]))))
	if d&256 == 0 {
		goto Z
	}
	Z = q + Y<<2
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	r = aI<<16 | aJ
	goto e
aa:
	if d&1 == 0 {
		r = b
		goto e
	}
	X = 0
	goto k
S:
	S = j & 2
	goto T
U:
	if d&2 == 0 {
		goto aa
	}
	X = 1
	goto k
V:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(q+T<<1))))
	y = aE
	goto W
X:
	W = U - y
	goto Y
Z:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(q+Y<<1))))
	g = aH
	goto a
f:
	h = t
	goto b
D:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[198]))))
	k = c&31 + aK<<2
	goto d
E:
	if uint32(c) < 56320 {
		goto ab
	}
	aa = 0
ac:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aa)+uint32(_consts[198]))))
	k = c&31 + aL<<2
	goto d
ab:
	aa = 640
	goto ac
F:
	if l&2 == 0 {
		t = c
		goto f
	}
	h = c + base.I32_extend16_s(l)>>7
	goto b
j:
	e = ac & 65535
	if e&512 != 0 {
		t = c
		goto f
	}
	s = ab + 24075186
	if e&16 != 0 {
		goto ad
	}
	ad = 0
ae:
	if ad == 0 {
		goto af
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[200]))))
	af = 0
	if e&256 == af {
		goto ag
	}
	ag = s + ae<<2
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+2)))
	z = aP<<16 | aQ
ah:
	if e&1024 != 0 {
		goto ai
	}
	ah = z
aj:
	h = ah + c
	goto b
G:
	h = 305
	goto b
l:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(ai)%32))^int64(int32(-1)))&e)+uint32(_consts[200]))))
	if e&256 == 0 {
		goto ak
	}
	ak = s + aj<<2
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+2)))
	t = aS<<16 | aT
	goto f
al:
	if e&1 == 0 {
		t = c
		goto f
	}
	ai = 0
	goto l
ad:
	ad = l & 2
	goto ae
af:
	if e&2 == 0 {
		goto al
	}
	ai = 1
	goto l
ag:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(s+ae<<1))))
	z = aO
	goto ah
ai:
	ah = af - z
	goto aj
ak:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(s+aj<<1))))
	h = aR
	goto b
I:
	B = an
	goto J
K:
	ar = aq
	goto L
}
func Fn25015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, f, u, v, b, g, c, h, d, e, i, j, k, l, n, o int32
	var w, p, q, x, y, z, A, B, r, s, C int32
	*(*int32)(unsafe.Add(a, uint32(l0)+1556)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+1048))
	f = t + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+1536)) = l0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u)+10)))
	if v == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g <= 0 {
		goto b
	}
	c = b
	h = f
d:
	d = 8
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32((e-12593)&65535) < 30 {
		goto e
	}
	i = 3
f:
	if uint32((e-4352)&65535) < 95 {
		goto g
	}
	j = i
h:
	if uint32((e-12645)&65535) < 34 {
		goto i
	}
	k = j
j:
	l = h + k
	n = c + 2
	if uint32(n) < uint32(b+g<<1) {
		c = n
		h = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1540)) = l
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+1544)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)+3120))
	*(*int32)(unsafe.Add(a, uint32(l0)+1552)) = o
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < w {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+3124))
	if p == 0 {
		goto k
	}
	Fn24998(m, p, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	if r < 97 {
		goto c
	}
	s = Fn25405(m, r<<4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1536)) = s
	if s != 0 {
		goto c
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
c:
	return l0
e:
	i = d
	goto f
g:
	j = d
	goto h
i:
	k = d
	goto j
k:
	q = Fn25405(m, 288)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if q != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+3124)) = 0
	goto m
a:
	return 0
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+3120))
	z = Fn24997(m, q, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+3124)) = z
	goto l
}
func Fn25359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, l, t, B, C, J, i, u, v, w, am, K, L, N, O int32
	var j, P, D, E, x, an, F, G, Q, H, b, k, ao, g, ap, aq int32
	var ar, R, S, T, as, U, y, z, d, e, V, W, X, c, at, Y int32
	var Z, f, au, av, aw, aa, ab, ac, ax, n, o, I, ad, ae, A, af int32
	var h, ag, ay, ah, ai, aj, ak, p, al, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto h
	}
	s = r + 1
	l = int32(uint32(l1)>>23)&256 + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= B {
		goto i
	}
	if 16 <= uint32(t) {
		goto j
	}
	E = t
	x = s
k:
	if E != 0 {
		goto l
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	F = an
	G = x + 1
m:
	Q = F + 1
	if 5 <= F {
		goto n
	}
	V = Q
	W = G
o:
	X = V + 1
	c = W
p:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at == l {
		goto q
	}
	ae = c + 2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(A) < 162 {
		h = ae
		goto e
	}
	if uint32(A) <= 215 {
		h = c + 3
		goto e
	}
	if uint32(A) <= 251 {
		h = c + 4
		goto e
	}
	af = 1
	h = ae + int32(uint32(A)>>(uint(af)%32))&af + 3
e:
	ag = X - 1
	if 2 < ag {
		X = ag
		c = h
		goto p
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ay == l {
		goto r
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = aj
s:
	p = ak
c:
	return p
h:
	return 0
b:
	return q
f:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	q = al
	goto b
i:
	if t != l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B - C
	if B != 0 {
		q = C
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32(J) < 32 {
		q = C
		goto b
	}
	return J&1 ^ 3
j:
	i = t
	u = r
	v = s
t:
	w = i & 255
	if uint32(w) <= 31 {
		goto u
	}
	if i&1 != 0 {
		goto f
	}
	if uint32(w) < 162 {
		j = v
		goto g
	}
	if uint32(w) <= 215 {
		j = u + 2
		goto g
	}
	if uint32(w) <= 251 {
		j = u + 3
		goto g
	}
	O = 1
	j = v + int32(uint32(i)>>(uint(O)%32))&O + 3
g:
	P = j + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 16 <= uint32(D) {
		i = D
		u = j
		v = P
		goto t
	}
	E = D
	x = P
	goto k
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if l != am {
		goto f
	}
	K = u + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i - 17
	L = 1
	if i&255 != 16 {
		q = L
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32(N) < 32 {
		q = L
		goto b
	}
	return N&1 ^ 3
l:
	F = E
	G = x
	goto m
n:
	H = Q
	b = G
v:
	k = int32(uint32(H) >> 1)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l < ao {
		goto w
	}
	U = b + 2
	y = H - k
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(z) < 192 {
		d = y
		e = U
		goto a
	}
	if uint32(z) <= 239 {
		d = y
		e = b + 3
		goto a
	}
	if uint32(z) <= 253 {
		d = y
		e = b + 4
		goto a
	}
	d = y
	e = U + z&1 + 3
a:
	if 5 < d {
		H = d
		b = e
		goto v
	}
	V = d
	W = e
	goto o
w:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(g) < 192 {
		goto x
	}
	if uint32(g) <= 239 {
		goto y
	}
	if uint32(g) <= 253 {
		goto z
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if g == 254 {
		d = k
		e = b + 5 + (S<<8 | T<<16 | R)
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	d = k
	e = b + 6 + (as | (S<<16 | T<<24 | R<<8))
	goto a
x:
	d = k
	e = b + 2 + g
	goto a
y:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	d = k
	e = ap | g<<8 + b - 49149
	goto a
z:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	d = k
	e = aq | (g<<16 | ar<<8) + b - 15728636
	goto a
q:
	Y = 1
	Z = c + Y
	f = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if f&Y != 0 {
		goto A
	}
	if uint32(f) <= 161 {
		goto B
	}
	if uint32(f) <= 215 {
		goto C
	}
	if uint32(f) <= 251 {
		goto D
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if f == 252 {
		goto E
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	n = ax | (ab<<16 | ac<<24 | aa<<8)
	o = c + 6
d:
	I = n + o
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if uint32(ad) < 32 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	p = ad&1 ^ 3
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	p = 2
	goto c
B:
	n = int32(uint32(f)>>1) - 16
	o = c + 2
	goto d
C:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	n = au + f<<7 - 20736
	o = c + 3
	goto d
D:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	n = av | (f<<15 + aw<<8) - 7077888
	o = c + 4
	goto d
E:
	n = ab<<8 | ac<<16 | aa
	o = c + 5
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	p = 1
	goto c
r:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if uint32(ai) < 32 {
		ak = ah
		goto s
	}
	p = ai&1 ^ 3
	goto c
}
func Fn25641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, C, n, D, o, p, E, F, G, c, j, H, I, d, J, q int32
	var K, r, s, k, t, u, L, l, v, w, N, x, O, y, P, e int32
	var f, Q, g, z, R, S, A, T, B, U, V, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if l1 < C {
		i = 1
		goto a
	}
	if uint32(l1) <= 65535 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l1) <= 1114111 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = j
	f = P - 1
b:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e+f<<1))))
	g = Q
f:
	z = g & 65535
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	if uint32(z) < uint32(R) {
		i = 1
		goto a
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(S) <= uint32(z) {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	B = T + g&65534
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if U&128 == 0 {
		h = 1
		goto c
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(B-2))))
	h = base.B2i32(uint32(V) < 256)
c:
	i = h
a:
	return i
d:
	n = 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(l1)>>8)))))
	if o == 0 {
		h = n
		goto c
	}
	if int32(1)<<(uint(int32(uint32(l1)>>5)&7)%32)&o == 0 {
		h = n
		goto c
	}
	if l1&64512 == 55296 {
		g = 1
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E+int32(uint32(l1)>>5)&134217726))))
	G = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = G
	f = F + l1&63
	goto b
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H <= l1 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if J != 0 {
		goto i
	}
	q = 2040
j:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d+l1>>14<<1+q))))
	r = int32(*(*int16)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>8)&62+K<<1))))
	s = r & 65535
	k = int32(uint32(l1) >> 4)
	t = k & 31
	if 0 <= r {
		goto k
	}
	l = 1
	v = 2
	w = d + s&32767<<(uint(l)%32) + k&24<<(uint(l)%32) + int32(uint32(t)>>(uint(v)%32))&6
	N = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	x = k & 7 << (uint(l) % 32)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(w+x)+2)))
	y = N<<(uint(x+v)%32)&196608 | O
l:
	e = j
	f = y + l1&15
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = j
	f = I - 2
	goto b
i:
	q = 128
	goto j
k:
	u = 1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+t<<(uint(u)%32)+s<<(uint(u)%32)))))
	y = L
	goto l
g:
	A = g & 65535
	i = base.B2i32(uint32(A) < 64513) | base.B2i32(A == 65024)
	goto a
}
func Fn25773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, u, b, v, w, k, x, e, y, z, A, B, C, D, E, F int32
	var G, l, f, n, g, h, H, I, J, c, K, L, N, O, o, p int32
	var P, Q, d, R, i, S, T, U, q, V, r, s, W, t int32
	j = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	Fn26494(m, 25706248)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w != 0 {
		goto b
	}
	k = Fn25405(m, 24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	e = Fn26855(m, k, 15796, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z <= 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = *(*int32)(unsafe.Add(a, _consts[201]))
	Fn27779(m, D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E <= 0 {
		goto g
	}
	t = j
h:
	m.G0 = b + 16
	return t
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto b
g:
	Fn26494(m, 25706280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if 0 < l {
		goto i
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	d = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if S != 0 {
		goto k
	}
	Fn27004(m, i, d, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	q = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V <= q {
		goto l
	}
	r = q
m:
	s = r
n:
	W = *(*int32)(unsafe.Add(a, _consts[202]))
	Fn27779(m, W)
	a = m.M
	t = s
	goto h
i:
	f = l + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = f - 2
	h = 0
	if g < h {
		c = h
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if H <= g {
		c = h
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I+g<<2)))
	c = J
d:
	if c != 0 {
		goto p
	}
q:
	o = 1
	p = f - o
	if uint32(o) < uint32(p) {
		f = p
		goto o
	}
	goto j
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, c, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		s = c
		goto n
	}
	goto q
k:
	Fn27005(m, i, d, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
l:
	r = d
	goto m
}
func Fn25807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, y, z, c, A, d, e, o, b, p, g, B, h, j, C, D int32
	var q, E, F, r, G, H, s, I, k, t, u, l, n, v, J, K int32
	var w, x, i int32
	f = 0
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < y {
		i = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	c = *(*int32)(unsafe.Add(a, uint32(z)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	d = *(*int32)(unsafe.Add(a, uint32(c+A<<2)))
	if l2 < d {
		goto b
	}
	e = d
c:
	if e <= 0 {
		i = d
		goto a
	}
	o = e & 3
	if 4 <= uint32(e) {
		goto d
	}
	t = f
e:
	u = t << 2
	l = l1 + u
	n = u + c + 4
	v = o
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	K = *(*int32)(unsafe.Add(a, uint32(n+J<<2)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	w = 4
	x = v - 1
	if x != 0 {
		l = l + w
		n = n + w
		v = x
		goto f
	}
	i = d
a:
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	e = l2
	goto c
d:
	b = 0
	p = f
g:
	g = l1 + b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	h = 2
	j = 4
	C = *(*int32)(unsafe.Add(a, uint32(c+(b+B<<(uint(h)%32))+j)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	q = 8
	E = *(*int32)(unsafe.Add(a, uint32(c+(b+D<<(uint(h)%32))+q)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	r = 12
	G = *(*int32)(unsafe.Add(a, uint32(c+(b+F<<(uint(h)%32))+r)))
	*(*int32)(unsafe.Add(a, uint32(g+q))) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	s = 16
	I = *(*int32)(unsafe.Add(a, uint32(c+(b+H<<(uint(h)%32))+s)))
	*(*int32)(unsafe.Add(a, uint32(g+r))) = I
	k = p + j
	if e&2147483644 != k {
		b = b + s
		p = k
		goto g
	}
	if o == 0 {
		i = d
		goto a
	}
	t = k
	goto e
}
func Fn26073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, b, T, q, aE, r, U, aF, V, aG, i, s, aH, c, aI, W int32
	var t, j, X, Y, u, Z, aa, ab, v, ac, w, x, aJ, aK, y, aL int32
	var z, ad, aM, ae, aN, k, A, aO, d, aP, af, B, l, ag, ah, C int32
	var ai, aj, ak, D, al, E, F, aQ, aR, G, am, n, H, aS, o, aT int32
	var I, J, aU, f, an, K, ao, aV, L, p, N, ap, aq, ar, e, aW int32
	var as, O, aX, g, aY, P, Q, at, au, R, av, S, aw, ax, ay, az int32
	var aA, h, aB, aC, aZ, a0, a1, a2 int32
	_, _, _, _ = aJ, aQ, aZ, a1
	aD = m.G0
	b = aD - 128
	m.G0 = b
	T = 65535
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if r < 0 {
		goto e
	}
	U = r >> 5
f:
	if uint32(q) < uint32(U) {
		goto g
	}
	i = T
h:
	s = q + 1
	aH = m.G0
	c = aH - 16
	m.G0 = c
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	t = base.I32_extend16_s(W)
	if t < 0 {
		goto i
	}
	j = t >> 5
j:
	if s < j {
		goto k
	}
	X = j
l:
	Y = 0
	if Y <= s {
		goto m
	}
	u = Y
n:
	if W&17 == 0 {
		goto o
	}
p:
	w = -2
	x = l0 + 6
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + u<<1
	aJ = Fn26636(m, b - -64, 0, c+12, w)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	m.G0 = c + 16
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if z < 0 {
		goto q
	}
	ad = z >> 5
r:
	if uint32(y) < uint32(ad) {
		goto s
	}
	k = T
t:
	A = y + 1
	aO = m.G0
	d = aO - 16
	m.G0 = d
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	B = base.I32_extend16_s(af)
	if B < 0 {
		goto u
	}
	l = B >> 5
v:
	if A < l {
		goto w
	}
	ag = l
x:
	ah = 0
	if ah <= A {
		goto y
	}
	C = ah
z:
	if af&17 == 0 {
		goto A
	}
B:
	E = -2
	F = l0 + 6
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F + C<<1
	aQ = Fn26636(m, b, 0, d+12, E)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	m.G0 = d + 16
	G = int32(*(*int16)(unsafe.Add(a, uint32(b)+68)))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if am&1 != 0 {
		goto C
	}
	n = b - -64
	H = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G < H {
		goto D
	}
	o = G >> 5
E:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = base.I32_extend16_s(am)
	if I&2 != 0 {
		goto F
	}
	J = aT
G:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I < 0 {
		goto H
	}
	f = I >> 5
I:
	an = 0
	if an < f {
		goto J
	}
	K = an
K:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if ao&1 != 0 {
		h = 255
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	L = base.I32_extend16_s(ao)
	if L < 0 {
		goto L
	}
	p = L >> 5
M:
	if H < p {
		goto N
	}
	N = p
O:
	ap = p - N
	if o < ap {
		goto P
	}
	aq = ap
Q:
	ar = 0
	if ar <= o {
		goto R
	}
	e = ar
S:
	if J == 0 {
		goto T
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	as = f & (f >> 31) << 1
	O = J + as
	if K < 0 {
		goto U
	}
	g = K
V:
	aY = base.B2i32(e < g)
	P = base.B2i32(g < e) - aY
	if e < g {
		goto W
	}
	Q = g
X:
	if Q <= 0 {
		h = P
		goto a
	}
	if L&2 != 0 {
		goto Y
	}
	at = aW
Z:
	au = N<<1 + at
	if au == O {
		h = P
		goto a
	}
	R = au
	av = Q + 1
	S = O
aa:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if aw == ax {
		goto ab
	}
	h = int32(uint32(aw-ax)>>15) | 1
a:
	aB = base.I32_extend8_s(h)
ac:
	aC = aB
ad:
	aZ = Fn26647(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	a1 = Fn26647(m, b - -64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	m.G0 = b + 128
	return aC
e:
	U = aE
	goto f
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r&2 != 0 {
		goto ae
	}
	V = aF
af:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1+V))))
	i = aG
	goto h
ae:
	V = l0 + 6
	goto af
i:
	j = aI
	goto j
k:
	X = s
	goto l
m:
	u = X
	goto n
o:
	Z = j - u
	if i < Z {
		goto ag
	}
	aa = Z
ah:
	ab = 0
	if ab <= i {
		goto ai
	}
	v = ab
aj:
	if t&2 != 0 {
		goto ak
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac != 0 {
		w = v
		x = ac
		goto b
	}
	goto p
ag:
	aa = i
	goto ah
ai:
	v = aa
	goto aj
ak:
	w = v
	x = l0 + 6
	goto b
q:
	ad = aL
	goto r
s:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z&2 != 0 {
		goto al
	}
	ae = aM
am:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1+ae))))
	k = aN
	goto t
al:
	ae = l0 + 6
	goto am
u:
	l = aP
	goto v
w:
	ag = A
	goto x
y:
	C = ag
	goto z
A:
	ai = l - C
	if k < ai {
		goto an
	}
	aj = ai
ao:
	ak = 0
	if ak <= k {
		goto ap
	}
	D = ak
aq:
	if B&2 != 0 {
		goto ar
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 0 {
		E = D
		F = al
		goto c
	}
	goto B
an:
	aj = k
	goto ao
ap:
	D = aj
	goto aq
ar:
	E = D
	F = l0 + 6
	goto c
C:
	aC = (G ^ -1) & 1
	goto ad
D:
	o = aS
	goto E
F:
	J = b + 6
	goto G
H:
	f = aU
	goto I
J:
	K = f
	goto K
L:
	p = aV
	goto M
N:
	N = H
	goto O
P:
	aq = o
	goto Q
R:
	e = aq
	goto S
T:
	aB = base.I32_extend8_s(base.B2i32(e != 0))
	goto ac
U:
	aX = Fn26892(m, O+as)
	a = m.M
	g = aX
	goto V
W:
	Q = e
	goto X
Y:
	at = n + 6
	goto Z
ab:
	ay = 2
	az = 1
	aA = av - az
	if az < aA {
		R = R + ay
		av = aA
		S = S + ay
		goto aa
	}
	h = P
	goto a
d:
	return 0
}
func Fn26128(m *base.Module, l0 int32) {
	a := m.M
	var e, k, b, f, d, l, n, o, g, c, p, q, r, s, t, h int32
	var u, i, v, j, w, x, y, z int32
	var A, B, C, D, E, F int64
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if l0 == e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 17867 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 17868 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	h = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if h != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != l0+108 {
		goto j
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if w != 0 {
		goto l
	}
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if y != 0 {
		goto b
	}
	Fn25407(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	A = *(*int64)(unsafe.Add(a, _consts[203]))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, _consts[204]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	B = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[f].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, n, b, d, d, 4, b+28)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto e
	}
a:
	return
f:
	D = *(*int64)(unsafe.Add(a, _consts[207]))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	p = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	E = *(*int64)(unsafe.Add(a, _consts[209]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, _consts[210]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, q, b, c, c, c, 4, b+28)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	m.T0[h].(func(*base.Module, int32))(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
j:
	Fn25407(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto k
l:
	Fn26157(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, k, c, v, h, d, w, x, D, l, n, E, y, o, g int32
	var i, p, z, q, F, A, G, r, s, b, e, f, B, C, j, H int32
	t = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u == t {
		j = l0
		goto b
	}
	k = l1
	c = u
	v = t
	h = l0
h:
	d = k + 1
	if base.I32_extend8_s(c) < 0 {
		goto d
	}
	w = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c&255)+uint32(_consts[211]))))
	switch x {
	case 0:
		goto d
	case 1:
		goto i
	case 2:
		b = d
		e = c
		f = w
		goto a
	default:
	}
	b = d
	e = x
	f = 0
a:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(e)
	B = h + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if C != 0 {
		k = b
		c = C
		v = f
		h = B
		goto h
	}
	j = B
b:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(H)
	return l0
c:
	b = g
	e = i
	f = s
	goto a
j:
	s = 1
	goto c
e:
	if o&255 == 0 {
		j = h
		goto b
	}
	g = k + 2
	i = o
k:
	if base.I32_extend8_s(i) < 0 {
		goto f
	}
	p = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i&255)+uint32(_consts[211]))))
	switch z {
	case 0:
		goto f
	case 1:
		goto l
	case 2:
		goto j
	default:
		b = g
		e = z
		f = p
		goto a
	}
i:
	if v&255 != 0 {
		b = d
		e = c
		f = w
		goto a
	}
	l = 0
	n = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if n < l {
		b = d
		e = c
		f = l
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[211]))))
	y = 1
	if uint32(y) < uint32((E-y)&255) {
		b = d
		e = c
		f = l
		goto a
	}
	o = n
	goto e
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	o = D
	goto e
m:
	j = h
	goto b
g:
	if r&255 != 0 {
		g = g + 1
		i = r
		goto k
	}
	goto m
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	r = G
	goto g
l:
	q = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if q < 0 {
		s = p
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[211]))))
	A = 1
	if uint32((F-A)&255) <= uint32(A) {
		r = q
		goto g
	}
	s = p
	goto c
}
func Fn26341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, c, o, b, f, p, q, g, r, s, d, t, u, v, w, x int32
	var y, h, e, z, i, A, B, j, C, D, k, E int32
	var F, G, l int64
	_, _ = w, A
	n = l5
	c = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c
	f = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+88)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l0 + 33
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l0 + 89
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = l0 + 145
	if l1 != 0 {
		goto b
	}
	p = Fn25725(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if l2 != 0 {
		goto d
	}
e:
	y = Fn27955(m, l3)
	a = m.M
	h = Fn27943(m, l3, 47, y+1)
	a = m.M
	if h != 0 {
		goto f
	}
	e = l3
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	z = Fn27955(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	if e != l3 {
		goto h
	}
	j = l0
i:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	if l4 != 0 {
		goto j
	}
	k = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	E = Fn27955(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	G = *(*int64)(unsafe.Add(a, uint32(b)))
	l = G
k:
	*(*uint8)(unsafe.Add(a, uint32(l0)+192)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = l
	m.G0 = b + 16
	return l0
b:
	g = l1
	goto c
a:
	return 0
d:
	r = Fn25400(m, l0+136, 47, l6)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = b + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	if l2 == 0 {
		goto l
	}
	t = Fn27955(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
m:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = Fn25397(m, r, u, v, l6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto m
f:
	e = h + 1
	goto g
h:
	i = l0 + 24
	A = Fn25397(m, i, l3, e-l3, l6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = i
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	if l4 == 0 {
		goto n
	}
	D = Fn27955(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
o:
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	l = F
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto o
}
func Fn26520(m *base.Module, l0 int32) {
	a := m.M
	var K, L, N, O, o, P, p, q, r, s, e, c, t, u, v, w int32
	var x, Q, y, f, l, R, z, g, A, B, C, D, S, E, h, n int32
	var T, F, i, d, j, G, U, V, W, X, Y, Z, b, aa, ab, ac int32
	var H, ad, ae, af, ag, ah, I, k, J, ai int32
	var aj int64
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = base.I32_div_s(o*P, int32(100))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q < p {
		goto h
	}
	r = q
i:
	s = O - (o + r)
	if s <= 0 {
		goto a
	}
	e = l0 + 8
	c = s
	t = 10
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = v + 1
	x = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if x <= w {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	y = 12
	f = Q + v*y + y
	l = w
l:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= R {
		goto m
	}
	z = l + 1
	if z < x {
		f = f + 12
		l = z
		goto l
	}
	g = 0
d:
	if g == 0 {
		goto n
	}
	d = g
o:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if U == 0 {
		goto p
	}
q:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if W != 0 {
		goto r
	}
	b = j
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn26387(m, aa, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = ac - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	if H != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad - 1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
b:
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj + 1
	I = c - 1
	if I == 0 {
		goto a
	}
	k = I
c:
	J = t - 1
	if J != 0 {
		c = k
		t = J
		goto j
	}
a:
	ai = m.G0
	m.G0 = ai + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = p
	goto i
k:
	g = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	g = f
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = B + 1
	D = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if D <= C {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	E = 12
	h = S + B*E + E
	n = C
v:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 <= T {
		goto w
	}
	F = n + 1
	if F < D {
		h = h + 12
		n = F
		goto v
	}
	i = 0
f:
	if i == 0 {
		goto a
	}
	d = i
	goto o
u:
	i = 0
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	i = h
	goto f
p:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == V {
		k = c
		goto c
	}
	goto q
r:
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if X != 1 {
		k = c
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if Y != 0 {
		k = c
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = Z
	goto s
e:
	return
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.T0[ag].(func(*base.Module, int32))(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn26627(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, j, e, A, k, f, l, B, n, o, p, q, C, D int32
	var E, g, c, F, r, s, t, G, H, h, I, i, d, J, u, v int32
	var w, K, L, x, N, O, P, Q int32
	_, _, _ = C, N, P
	y = m.G0
	b = y - 80
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if j < 0 {
		goto b
	}
	e = j >> 5
c:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if k < 0 {
		goto d
	}
	f = k >> 5
e:
	l = e + f
	*(*int32)(unsafe.Add(a, uint32(b+76))) = l
	if base.B2i32(f < 0)^base.B2i32(l < e) != 0 {
		goto f
	}
	n = 2147483647
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o != n {
		goto g
	}
	q = n
h:
	C = Fn26631(m, b+12, q, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if g < 0 {
		goto i
	}
	c = g >> 5
j:
	if c != 0 {
		goto k
	}
	h = b + 12
l:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if i < 0 {
		goto m
	}
	d = i >> 5
n:
	if d != 0 {
		goto o
	}
	x = h
p:
	N = Fn26640(m, l0, x)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn26647(m, b+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
q:
	m.G0 = b + 80
	return
b:
	e = z
	goto c
d:
	f = A
	goto e
f:
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(B)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	goto q
g:
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	q = p
	goto h
a:
	return
i:
	c = E
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g&2 != 0 {
		goto r
	}
	r = F
s:
	s = 0
	if s < c {
		goto t
	}
	t = s
u:
	G = Fn26628(m, b+12, r, c&(c>>31), t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto l
r:
	r = l1 + 6
	goto s
t:
	t = c
	goto u
m:
	d = I
	goto n
o:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if i&2 != 0 {
		goto v
	}
	u = J
w:
	v = 0
	if v < d {
		goto x
	}
	w = v
y:
	K = Fn26628(m, h, u, d&(d>>31), w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	x = K
	goto p
v:
	u = l2 + 6
	goto w
x:
	w = d
	goto y
}
func Fn26799(m *base.Module) int32 {
	a := m.M
	var H, c, I, J, K, p, q, r, s, t, L, u, d, i, N, v int32
	var e, j, w, b, O, P, Q, R, k, S, x, T, l, U, y, f int32
	var z, V, W, n, A, B, C, D, E, X, F, g, o, Y, G, h int32
	var Z, aa, ab int32
	H = m.G0
	c = H - 16
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, _consts[212]))
	if I != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[213])) = 0
	m.G0 = c + 16
	return 1
f:
	Fn26494(m, 25708868)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[212]))
	if K == 0 {
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	p = *(*int32)(unsafe.Add(a, _consts[212]))
	q = c + 12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = r + 1
	t = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if t <= s {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	u = 12
	d = L + r*u + u
	i = s
j:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= N {
		goto k
	}
	v = i + 1
	if v < t {
		d = d + 12
		i = v
		goto j
	}
	e = 0
c:
	if e == 0 {
		goto b
	}
	j = e
	w = 0
l:
	b = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto m
	}
	n = w
n:
	A = *(*int32)(unsafe.Add(a, _consts[212]))
	B = c + 12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = C + 1
	E = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if E <= D {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	F = 12
	g = X + C*F + F
	o = D
p:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= Y {
		goto q
	}
	G = o + 1
	if G < E {
		g = g + 12
		o = G
		goto p
	}
	h = 0
d:
	if h != 0 {
		j = h
		w = n
		goto l
	}
	if n&255 != 0 {
		goto h
	}
b:
	Z = *(*int32)(unsafe.Add(a, _consts[214]))
	Fn27779(m, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[212]))
	Fn26371(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		*(*int32)(unsafe.Add(a, _consts[212])) = 0
		goto g
	}
a:
	return 0
i:
	e = 0
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	e = d
	goto c
m:
	P = *(*int32)(unsafe.Add(a, _consts[212]))
	Fn26387(m, P, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn26819(m, b+20)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto e
	}
	if k == b+60 {
		goto e
	}
	Fn25407(m, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x != 0 {
		goto r
	}
s:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l != 0 {
		goto t
	}
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != 0 {
		goto v
	}
w:
	Fn25407(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = 1
	goto n
r:
	Fn25407(m, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto s
t:
	U = *(*int32)(unsafe.Add(a, uint32(l)+64))
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = U - 1
	goto u
v:
	f = y
x:
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z != 0 {
		f = z
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = V - 1
	goto w
o:
	h = 0
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	h = g
	goto d
}
func Fn26830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, C, l, b, D, E, n, o, p, q, r, F, G, s, t, u int32
	var v, H, I, w, x, y, j, k, z, c, d, e, f, g, h int32
	var A, B int64
	i = 0
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < C {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l & 268435455
	switch int32(uint32(l)>>28) - 2 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	case 3:
		goto f
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	return
b:
	c = 0
	d = c
	e = c
	f = c
	g = c
	h = i
	goto a
g:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	w = 2
	x = I + b<<(uint(w)%32)
	y = x + w
	j = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	k = 1
	z = 0
	d = z
	e = j
	f = z
	g = y + j<<(uint(k)%32) + (j^-1)&k<<(uint(k)%32)
	h = y
	goto a
e:
	if b == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	s = 2
	t = G + b<<(uint(s)%32)
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	d = u
	e = v
	f = 0
	g = u + v<<(uint(s)%32)
	h = i
	goto a
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	n = 1
	o = E + b<<(uint(n)%32)
	p = o + 2
	q = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	r = 0
	d = r
	e = q
	f = p + q<<(uint(n)%32)
	g = r
	h = p
	goto a
d:
	if b != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn26944(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, I, i, J, b, K, t, e, c, d, u, L, j, v, N, w int32
	var x, O, P, y, k, l, z, Q, n, A, R, B, C, S, T, D int32
	var o, p, U, V, W, E, q, f, X, r, F, s int32
	var h, G, H int64
	_ = U
	g = 0
	I = m.G0
	i = I - 16
	m.G0 = i
	J = *(*int32)(unsafe.Add(a, uint32(l5)))
	if g < J {
		s = g
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l3 != 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
b:
	if l2 < l1 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if t < 0 {
		goto g
	}
	e = t >> 5
h:
	h = base.I64_extend_i32_s(e)
	if l2 < h {
		goto i
	}
	G = h
j:
	if 0 <= l2 {
		goto k
	}
	c = 0
l:
	if l1 < h {
		goto m
	}
	H = h
n:
	if 0 <= l1 {
		goto o
	}
	d = 0
p:
	if d < e {
		goto q
	}
	l = d
r:
	if c < e {
		goto s
	}
	p = c
t:
	U = Fn26644(m, b, l, p-l, l3, 0, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	q = base.I32_extend16_s(E)
	if q < 0 {
		goto v
	}
	f = q >> 5
w:
	if E&17 != 0 {
		r = g
		goto c
	}
	if q&2 != 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = X
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(f)
	F = f - e
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F + p
	s = F
a:
	m.G0 = i + 16
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8
	s = g
	goto a
g:
	e = K
	goto h
i:
	G = l2
	goto j
k:
	c = base.I32_wrap_i64(G)
	goto l
m:
	H = l1
	goto n
o:
	d = base.I32_wrap_i64(H)
	goto p
q:
	u = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if j < u {
		goto y
	}
	v = j >> 5
z:
	if uint32(d) < uint32(v) {
		goto A
	}
	y = u
B:
	k = y
d:
	l = k
	goto r
y:
	v = L
	goto z
A:
	if d <= 0 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j&2 != 0 {
		goto D
	}
	w = N
E:
	x = d<<1 + w
	O = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if O&-1024 != 56320 {
		goto F
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(x-2))))
	y = d - base.B2i32(P&64512 == 55296)
	goto B
C:
	k = d
	goto d
D:
	w = b + 6
	goto E
F:
	k = d
	goto d
s:
	z = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n < z {
		goto G
	}
	A = n >> 5
H:
	if uint32(c) < uint32(A) {
		goto I
	}
	D = z
J:
	o = D
e:
	p = o
	goto t
G:
	A = Q
	goto H
I:
	if c <= 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n&2 != 0 {
		goto L
	}
	B = R
M:
	C = c<<1 + B
	S = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if S&-1024 != 56320 {
		goto N
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(C-2))))
	D = c - base.B2i32(T&64512 == 55296)
	goto J
K:
	o = c
	goto e
L:
	B = b + 6
	goto M
N:
	o = c
	goto e
u:
	return 0
v:
	f = W
	goto w
x:
	r = b + 6
	goto c
}
func Fn27169(m *base.Module, l0 int32) int32 {
	a := m.M
	var aS, q, B, aT, aU, g, U, V, r, W, l, aV, X, aW, C, Y int32
	var aX, D, b, Z, aY, aZ, a0, aa, ab, s, ac, n, a1, ad, a2, E int32
	var ae, a3, a4, c, af, a5, a6, h, a7, ag, ah, F, ai, aj, G, ak int32
	var al, am, H, an, e, i, t, ao, ap, aq, I, ar, as, J, u, at int32
	var K, v, w, L, au, av, aw, ax, o, p, d, a8, ay, az, N, aA int32
	var aB, O, aC, aD, aE, P, aF, f, j, x, aG, aH, aI, Q, aJ, aK int32
	var R, y, aL, S, z, A, T, aM, aN, aO, aP, a9, aQ, k, aR int32
	aS = m.G0
	q = aS - 16
	m.G0 = q
	B = -1
	aT = Fn27152(m, q+12, 4, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		k = B
		goto b
	}
	g = l0 + 740
	U = -1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if V <= r {
		C = U
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	l = 0
l:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l+(W+r)))))
	if aV != 0 {
		goto m
	}
	Fn27189(m, g)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	Fn27194(m, g, W+aW, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = l + r + 1
	C = 0
g:
	if C != 0 {
		k = B
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = Fn27955(m, Y)
	a = m.M
	D = aX + 1
	b = Fn27977(m, D)
	a = m.M
	if b == 0 {
		goto h
	}
	if D == 0 {
		goto h
	}
	base.MemoryCopy(m, b, Y, D)
h:
	if b == 0 {
		goto n
	}
	aa = -1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if ab <= s {
		E = aa
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	n = 0
o:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(n+(ac+s)))))
	if a1 != 0 {
		goto p
	}
	Fn27189(m, g)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	Fn27194(m, g, ac+a2, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = n + s + 1
	E = 0
i:
	if E != 0 {
		goto q
	}
	ae = Fn27955(m, b)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = Fn27955(m, a3)
	a = m.M
	c = Fn27977(m, ae+a4+18)
	a = m.M
	if c == 0 {
		goto r
	}
	h = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if (b^h)&3 != 0 {
		goto s
	}
	if b&3 == 0 {
		e = b
		i = h
		goto e
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ag)
	if ag == 0 {
		goto c
	}
	ah = c + 17
	F = b + 1
	if F&3 == 0 {
		goto t
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai == 0 {
		goto c
	}
	aj = c + 18
	G = b + 2
	if G&3 == 0 {
		goto u
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ak)
	if ak == 0 {
		goto c
	}
	al = 3
	am = c + 19
	H = b + al
	if H&al == 0 {
		goto v
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	if an == 0 {
		goto c
	}
	e = b + 4
	i = c + 20
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = -2139062144
	if (16843008-t|t)&ao != ao {
		K = e
		v = t
		w = i
		goto j
	}
	ap = e
	aq = t
	I = i
w:
	*(*int32)(unsafe.Add(a, uint32(I))) = aq
	ar = 4
	as = I + ar
	J = ap + ar
	u = *(*int32)(unsafe.Add(a, uint32(J)))
	at = -2139062144
	if (16843008-u|u)&at == at {
		ap = J
		aq = u
		I = as
		goto w
	}
	K = J
	v = u
	w = as
j:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
	if v&255 == 0 {
		goto c
	}
	L = K + 1
	au = w
x:
	av = 1
	aw = au + av
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(ax)
	if ax != 0 {
		L = L + av
		au = aw
		goto x
	}
c:
	o = h + ae
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	if (d^p)&3 != 0 {
		goto y
	}
	if d&3 == 0 {
		f = d
		j = p
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ay)
	if ay == 0 {
		goto d
	}
	az = o + 2
	N = d + 1
	if N&3 == 0 {
		goto z
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(aA)
	if aA == 0 {
		goto d
	}
	aR = 3
	aB = o + aR
	O = d + 2
	if O&aR == 0 {
		goto A
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aC)
	if aC == 0 {
		goto d
	}
	aD = 3
	aE = o + 4
	P = d + aD
	if P&aD == 0 {
		goto B
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(aF)
	if aF == 0 {
		goto d
	}
	f = d + 4
	j = o + 5
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = -2139062144
	if (16843008-x|x)&aG != aG {
		S = f
		z = x
		A = j
		goto k
	}
	aH = f
	aI = x
	Q = j
C:
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI
	aJ = 4
	aK = Q + aJ
	R = aH + aJ
	y = *(*int32)(unsafe.Add(a, uint32(R)))
	aL = -2139062144
	if (16843008-y|y)&aL == aL {
		aH = R
		aI = y
		Q = aK
		goto C
	}
	S = R
	z = y
	A = aK
k:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(z)
	if z&255 == 0 {
		goto d
	}
	T = S + 1
	aM = A
D:
	aN = 1
	aO = aM + aN
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aP)
	if aP != 0 {
		T = T + aN
		aM = aO
		goto D
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if aQ != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = c
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = c
	Fn27978(m, b)
	a = m.M
	k = 0
b:
	m.G0 = q + 16
	return k
a:
	return 0
m:
	X = l + 1
	if V-r != X {
		l = X
		goto l
	}
	C = U
	goto g
n:
	Z = 0
	Fn27161(m, l0, 8397341, Z)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn27081(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 2
	Fn27042(m, l0, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	k = Z
	goto b
p:
	ad = n + 1
	if ab-s != ad {
		n = ad
		goto o
	}
	E = aa
	goto i
q:
	Fn27978(m, b)
	a = m.M
	k = B
	goto b
r:
	Fn27978(m, b)
	a = m.M
	af = 0
	Fn27161(m, l0, 8397341, af)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn27173(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	k = af
	goto b
s:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K = b
	v = a7
	w = h
	goto j
t:
	e = F
	i = ah
	goto e
u:
	e = G
	i = aj
	goto e
v:
	e = H
	i = am
	goto e
y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	S = d
	z = a8
	A = p
	goto k
z:
	f = N
	j = az
	goto f
A:
	f = O
	j = aB
	goto f
B:
	f = P
	j = aE
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = c
	goto F
}
func Fn27232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, j, c, k, d, v, f, b, w, x, y, z, A, B, C, h int32
	var g, l, n, D, E, o, F, G, p, q, r, s, t, u, H, i int32
	e = Fn27955(m, l0)
	a = m.M
	j = e + l2
	c = Fn27977(m, j+1)
	a = m.M
	if c == 0 {
		goto d
	}
	if e != 0 {
		goto e
	}
f:
	if l2 != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3499117
	k = l3 + 3
	d = 0
	v = m.G0
	f = v - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	b = Fn27291(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	x = Fn27292(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		goto b
	}
	z = Fn27293(m, b, c, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto b
	}
	B = Fn27294(m, b, f, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 0 {
		goto b
	}
	h = d
	g = k
j:
	l = 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f+h))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[215]))))
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[215]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(E)
	o = h + l
	if o != 16 {
		h = o
		g = g + 2
		goto j
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(F)
	Fn27295(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 1
c:
	m.G0 = f + 16
	Fn27978(m, c)
	a = m.M
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8397341
	return 0
e:
	base.MemoryCopy(m, c, l0, e)
	goto f
g:
	base.MemoryCopy(m, e+c, l1, l2)
	goto h
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8397341
	i = d
	goto c
b:
	if b == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == 1 {
		goto m
	}
	r = 8511821
n:
	if q == 2 {
		goto o
	}
	s = r
p:
	t = s
q:
	u = t
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	Fn27295(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = d
	goto c
k:
	u = 8397341
	goto r
l:
	t = p
	goto q
m:
	r = 8711214
	goto n
o:
	s = 8805110
	goto p
}
func Fn27605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, d, o, C, i, D, E, F, G, p, H, e, I, f, J int32
	var q, K, c, r, L, j, N, O, P, Q, s int32
	var R, t, u, k, g, S, v, w, T, x, U, V, W, X, Y, Z int64
	var y, z, l, h, aa, A, B, ab int64
	_ = I
	n = 0
	b = Fn27606(m, n, 0, l1)
	a = m.M
	if b == n {
		goto a
	}
	d = Fn27977(m, 56)
	a = m.M
	if d == 0 {
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
	H = m.G0
	e = H - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	x = 1000000000
	I = Fn27713(m, p, x, e+8)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	V = base.I64_div_u_s(U, x)
	m.G0 = e + 16
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V
	f = d + 24
	if l0 != 0 {
		goto d
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	q = Fn27634(m, 18395, d, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if q != 0 {
		s = q
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if c != 0 {
		goto h
	}
i:
	Fn27978(m, d)
	a = m.M
a:
	s = 0
g:
	return s
c:
	if l1 != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if o == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = 0
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if uint64(u) < uint64(t) {
		goto m
	}
	k = u
n:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	g = k
o:
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(g) < uint64(S) {
		goto p
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27978(m, F)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, G)
	a = m.M
	Fn27978(m, b)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 14
	goto k
l:
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	g = R
	goto o
m:
	k = t
	goto n
p:
	i = base.I32_wrap_i64(g) << 4
	v = g
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D+i)))
	Fn27978(m, E)
	a = m.M
	w = v + 1
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(w) < uint64(T) {
		i = i + 16
		v = w
		goto r
	}
	goto q
d:
	W = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = Y
	goto e
f:
	return 0
h:
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = 0
	y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if uint64(z) < uint64(y) {
		goto t
	}
	l = z
u:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	h = l
v:
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(h) < uint64(aa) {
		goto w
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn27978(m, P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn27978(m, Q)
	a = m.M
	Fn27978(m, c)
	a = m.M
	goto i
s:
	Z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	h = Z
	goto v
t:
	l = y
	goto u
w:
	A = h
	j = base.I32_wrap_i64(h) << 4
x:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N+j)))
	Fn27978(m, O)
	a = m.M
	B = A + 1
	ab = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(B) < uint64(ab) {
		A = B
		j = j + 16
		goto x
	}
	goto b
	goto b
}
func Fn27645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var C, b, c, d, e, f, D, g, h, E, F, i, j, k, G, l int32
	var H, I, n, o, J, K, p, L, N, q, r, O, P, s, t, u int32
	var Q, v, R, S, w, x, T, U, y, z int32
	var A, B int64
	C = m.G0
	b = C - 16
	m.G0 = b
	if l3 != 0 {
		c = l2
		A = l3
		d = l1
		for {
			e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			if l1 != 0 {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				D = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(e)
				g = b + 14
				if g == 0 {
					i = 0
				} else {
					h = D ^ -1 ^ -1
					E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
					F = *(*int32)(unsafe.Add(a, uint32((E^h)&255<<2)+uint32(_consts[216])))
					i = F ^ int32(uint32(h)>>8) ^ -1
				}
				j = -1
				k = i ^ j
				*(*int32)(unsafe.Add(a, uint32(l0))) = k
				G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				l = (G+k&255)*134775813 + 1
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
				H = int32(uint32(l) >> 24)
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(H)
				I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				n = b + 14
				if n == 0 {
					p = 0
				} else {
					o = I ^ j ^ -1
					J = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
					K = *(*int32)(unsafe.Add(a, uint32((J^o)&255<<2)+uint32(_consts[216])))
					p = K ^ int32(uint32(o)>>8) ^ -1
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p ^ -1
				L = e ^ int32(uint32((f|2)*(f&65533^3))>>8)
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(L)
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
				N = *(*int32)(unsafe.Add(a, uint32(l0)))
				q = b + 15
				if q == 0 {
					s = 0
				} else {
					r = N ^ -1 ^ -1
					O = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
					P = *(*int32)(unsafe.Add(a, uint32((O^r)&255<<2)+uint32(_consts[216])))
					s = P ^ int32(uint32(r)>>8) ^ -1
				}
				t = -1
				u = s ^ t
				*(*int32)(unsafe.Add(a, uint32(l0))) = u
				Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				v = (Q+u&255)*134775813 + 1
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
				R = int32(uint32(v) >> 24)
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(R)
				S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				w = b + 15
				if w == 0 {
					y = 0
				} else {
					x = S ^ t ^ -1
					T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
					U = *(*int32)(unsafe.Add(a, uint32((T^x)&255<<2)+uint32(_consts[216])))
					y = U ^ int32(uint32(x)>>8) ^ -1
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y ^ -1
			}
			z = 1
			B = A - 1
			if B != 0 {
				c = c + z
				A = B
				d = d + z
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
func Fn27877(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, z, c, A, B, k, b, l, n, o, C, p, D, e, f, q int32
	var r, E, s, F, G, H, t, I, J, K, u, v, L, d, w, x int32
	var N, O, g, y, h, i int32
	_, _ = F, J
	j = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	B = Fn27941(m, 8993536, A, 4)
	a = m.M
	if B == j {
		goto e
	}
	k = 0
	b = Fn27977(m, 1160)
	a = m.M
	if b == k {
		i = k
		goto b
	}
	l = 0
	base.MemoryFill(m, b, l, int32(128))
	n = 43
	o = Fn27947(m, l1, n)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if C == n {
		goto f
	}
	p = l
g:
	if p == 0 {
		goto h
	}
	f = j
i:
	q = 101
	r = Fn27947(m, l1, q)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if E == q {
		goto j
	}
	s = 0
k:
	if s != 0 {
		goto l
	}
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if H == 97 {
		goto n
	}
	v = f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 136
	if v&8 != 0 {
		goto c
	}
	L = m.G0
	d = L - 32
	m.G0 = d
	w = Fn27714(m, l0, d+8)
	a = m.M
	if w != 0 {
		g = w
		goto a
	}
	x = 59
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N != 2 {
		g = x
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if O&36 != 0 {
		g = x
		goto a
	}
	y = 1
p:
	m.G0 = d + 32
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 10
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 18427
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 18428
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 18429
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18430
	h = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	if h != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, _consts[217])) = b
	i = b
b:
	m.G0 = c + 32
	return i
e:
	*(*int32)(unsafe.Add(a, _consts[75])) = 28
	i = 0
	goto b
f:
	p = o
	goto g
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D == 114 {
		goto s
	}
	e = 4
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = e
	goto i
s:
	e = 8
	goto t
j:
	s = r
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	F = Fn12022(m, l0, 2, c+16)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto m
	}
d:
	return 0
n:
	t = Fn12022(m, l0, 3, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if t&1 == 0 {
		goto u
	}
v:
	u = f | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = u
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = t | 1
	J = Fn12022(m, l0, 4, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	goto v
a:
	*(*int32)(unsafe.Add(a, _consts[75])) = g
	y = 0
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = b
	goto r
}
