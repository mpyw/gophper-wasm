//go:build !arm64 && !amd64

package p149

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p148"
	"unsafe"
)

func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, E, F, G, n, o, H, p, q, r, s, d, h int32
	var I, J, K, L, l, e, N, t, u, O, P, Q, R, S, c, T int32
	var f, U, V, W, X, Y, Z, g, i, aa, ab, j, ac, ad, ae, af int32
	var k, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, v, ar, w, as int32
	var x, y, z, A, at, au, av, aw int32
	_, _ = am, av
	B = m.G0
	b = B - 48
	m.G0 = b
	if l1 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = F
	o = G
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	if l2 == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = Fn16528(m, H)
	a = m.M
	q = 0
	if q < p {
		goto h
	}
	r = q
i:
	s = r
j:
	if 0 < s {
		goto k
	}
l:
	if l1 != 0 {
		goto m
	}
c:
	m.G0 = b + 48
	return
e:
	C = Fn11261(m)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		n = 775
		o = C
		goto f
	}
a:
	return
g:
	s = 0
	goto j
h:
	r = p
	goto i
k:
	d = 0
n:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if l2 == h {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = Fn16528(m, I)
	a = m.M
	if d < 0 {
		l = h
		goto d
	}
	if J <= d {
		l = h
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = Fn16529(m, K, d)
	a = m.M
	l = L
d:
	e = l
p:
	if e == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	t = N
r:
	u = Fn16144(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l3 != 0 {
		goto s
	}
	R = Fn16137(m, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
t:
	if e == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = T
v:
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U != 12 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Z
	i = Y
x:
	if g != -1 {
		goto y
	}
	Fn446(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v != 0 {
		goto z
	}
A:
	w = d + 1
	if l2 == 0 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = Fn16528(m, as)
	a = m.M
	y = 0
	if y < x {
		goto C
	}
	z = y
D:
	A = z
E:
	if w < A {
		d = w
		goto n
	}
	goto l
o:
	e = 0
	goto p
q:
	t = 0
	goto r
s:
	P = Fn16136(m, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
	goto t
u:
	f = 0
	goto v
w:
	V = Fn14128(m, b+12, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = V
	i = X
	goto x
y:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ab = Fn28022(m, c)
	a = m.M
	j = Fn11258(m, aa, c, ab)
	a = m.M
	if j != 0 {
		goto F
	}
	ao = Fn28022(m, c)
	a = m.M
	Fn9583(m, b+32, c, ao, i, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
F:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch ac - 6 {
	case 0:
	case 1:
		goto G
	default:
		goto b
	}
	ae = Fn11261(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ag&64 == 0 {
		goto H
	}
I:
	Fn9596(m, b+16, k)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9598(m, b+16, i, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = Fn28022(m, c)
	a = m.M
	am = Fn11300(m, ak, c, al, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
G:
	Fn9598(m, j, i, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
H:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	goto I
z:
	Fn15908(m, v, 8980921, 99)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto A
B:
	A = 0
	goto E
C:
	z = x
	goto D
m:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = Fn28022(m, l1)
	a = m.M
	av = Fn11300(m, at, l1, au, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var R, h, y, n, c, o, d, p, S, T, q, z, A, B, i, j int32
	var U, V, W, C, X, D, e, Y, Z, r, aa, f, g, ab, E, ac int32
	var F, b, ad, ae, af, ag, s, ah, G, ai, aj, t, k, H, I, ak int32
	var u, al, am, an, J, ao, v, K, ap, aq, L, ar, N, w, x, O int32
	var as, at, l, P, au, av, Q int32
	_, _, _ = aj, aq, au
	R = m.G0
	h = R - 16
	m.G0 = h
	y = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if y != 0 {
		goto g
	}
	B = l1
h:
	i = B
	j = 0
c:
	U = Fn27873(m, j)
	a = m.M
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	W = Fn27873(m, V)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch C - 114 {
	case 0, 5:
		goto i
	case 1, 2, 3, 4:
		goto j
	default:
	}
	if C == 0 {
		goto b
	}
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if X != 0 {
		goto b
	}
i:
	if U-W != 0 {
		goto k
	}
	D = 17
l:
	e = l1 + D
	Y = Fn8912(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	r = Fn12196(m, e, -1, l2, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if l4 == 0 {
		goto d
	}
	if r == 0 {
		goto d
	}
	f = Fn28022(m, e)
	a = m.M
	g = Fn9490(m, f&-8+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	E = g + 16
	if f != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(f+E))) = uint8(ac)
o:
	L = Fn9462(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	N = 0
	w = L
	x = r
p:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	O = Fn9233(m, 9901184, w, 0, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if O != 0 {
		Q = O
		goto q
	}
	Fn12198(m, x)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = N
e:
	if l == 0 {
		goto b
	}
	P = l
r:
	au = Fn9235(m, P, 3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	Q = 0
q:
	m.G0 = h + 16
	return Q
g:
	n = 9215665
	c = l1
	o = 16
	d = y
s:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p == 0 {
		i = c
		j = d
		goto c
	}
	if o == 0 {
		i = c
		j = d
		goto c
	}
	if d != p {
		goto t
	}
u:
	q = 1
	z = c + q
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + q
		c = z
		o = o - q
		d = A
		goto s
	}
	B = z
	goto h
t:
	S = Fn27873(m, d)
	a = m.M
	T = Fn27873(m, p)
	a = m.M
	if S != T {
		i = c
		j = d
		goto c
	}
	goto u
k:
	D = 0
	goto l
a:
	return 0
d:
	if r != 0 {
		goto o
	}
	F = 0
	b = Fn9269(m, e, l2, l3|32, l4, F)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if b != 0 {
		goto v
	}
	if l4 == 0 {
		goto b
	}
w:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if am != 119 {
		l = b
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l4)))
	J = 16
	ao = m.G0
	v = ao - J
	m.G0 = v
	K = Fn27799(m, an+J, v+12, 25711556, 25711560, 1)
	a = m.M
	if K == -1 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = Fn27795(m, K, ap)
	a = m.M
y:
	m.G0 = v + 16
	l = b
	goto e
m:
	base.MemoryCopy(m, E, e, f)
	goto n
v:
	ae = Fn9143(m, b, 1, h+12, 8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto z
	}
	k = F
A:
	if k != 0 {
		goto B
	}
	H = l4
C:
	if H != 0 {
		goto w
	}
	if k == 0 {
		P = b
		goto r
	}
	I = Fn9462(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = u
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
	N = b
	w = I
	x = k
	goto p
z:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = Fn12043(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if s == -1 {
		t = 0
		goto f
	}
	G = Fn12197(m, s, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if G != 0 {
		t = G
		goto f
	}
	aj = Fn12030(m, s)
	a = m.M
	t = 0
f:
	k = t
	goto A
B:
	H = 0
	goto C
x:
	*(*int32)(unsafe.Add(a, _consts[2])) = 44
	goto y
}
func Fn1148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, b, B, C, D, h, l, n, E, F, G, H, e, o, p int32
	var I, q, J, r, K, i, s, t, j, L, k, u, N, O, d, P int32
	var Q, v, w, R, S, T, U, V, x, f, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, y, z, A, af, ag, ah int32
	g = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -20
	C = Fn9565(m, B, 8496130, c+-48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = h - 16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p != 0 {
		goto g
	}
	q = e
h:
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	r = Fn1555(m, o+16, c+-24, c+-28, q, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	if r != 0 {
		f = e
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i == 0 {
		goto i
	}
	s = 1
	t = 0
	j = Fn12324(m, i, -1, t)
	a = m.M
	if j == t {
		k = s
		goto d
	}
	if i == j {
		k = s
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	k = base.B2i32(L&255 != 0)
d:
	u = k
j:
	if u == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 5
	f = e
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[X].(func(*base.Module, int32))(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[aa].(func(*base.Module, int32))(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac != 0 {
		goto l
	}
	Fn1511(m, f, l1, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
f:
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	Fn11878(m, 0, 9036108, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = I
	goto h
i:
	u = -1
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = Fn12496(m, H, 0, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v == 0 {
		f = d
		goto c
	}
	w = Fn12547(m, d, v+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if w != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = Fn1557(m, d, S+16, c+-12, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = U
o:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = x
	f = d
	goto c
m:
	Fn1206(m, 11, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
n:
	x = w
	goto o
l:
	Fn12477(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if y != 0 {
		goto p
	}
e:
	A = 9909848
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	Fn1206(m, ae, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z != 0 {
		A = z
		goto q
	}
	goto e
	goto e
}
func Fn1746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, e, f, h, u, b, v, T, p, d, w, x, y, g, i, z int32
	var j, A, U, V, B, k, C, D, q, E, F, G, H, I, J, K int32
	var L, N, O, P, r, l, n, Q, s, t, R, S, c int32
	o = 0
	if l2 != 0 {
		goto e
	}
f:
	if l1 == 0 {
		goto g
	}
	e = o
	f = o
	h = o
h:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0+e))))
	b = u & 255
	if 0 <= u {
		goto i
	}
	d = -1
	if b&64 == 0 {
		c = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))))
	if w == 241 {
		c = d
		goto a
	}
	x = b & 32
	if x == 0 {
		goto j
	}
	if b&16 == 0 {
		goto k
	}
	if b&8 == 0 {
		goto l
	}
	y = 4
	if b&y == 0 {
		g = y
		i = 3
		goto b
	}
	if b&2 != 0 {
		c = d
		goto a
	}
	g = 5
	i = 1
b:
	z = e + 1
	if uint32(l1) <= uint32(z) {
		s = f
		t = h
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+z))))
	A = int32(uint32(w)>>3) & 30
	U = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[5]))))
	if uint32(j) < uint32(U) {
		c = d
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[6]))))
	if uint32(V) < uint32(j) {
		c = d
		goto a
	}
	if 0 <= base.I32_extend8_s(j) {
		c = d
		goto a
	}
	if j&64 != 0 {
		c = d
		goto a
	}
	B = j&63 | b&i<<6
	if x != 0 {
		goto m
	}
	H = B
n:
	I = e + g
	J = 1
	if l2 == 0 {
		r = I
		l = f
		n = J
		goto d
	}
	K = H
	L = I
	N = f
	O = J
o:
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(l2+P<<2))) = K
	r = L
	l = N
	n = O
d:
	Q = r + 1
	if uint32(Q) < uint32(l1) {
		e = Q
		f = l
		h = n
		goto h
	}
	s = l
	t = n
c:
	if t != 0 {
		goto p
	}
	R = 1
q:
	if s != 0 {
		goto r
	}
	S = R
s:
	c = S
a:
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto f
g:
	return 1
i:
	v = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))))
	if T != v {
		goto t
	}
	p = f
u:
	if l2 != 0 {
		K = b
		L = e
		N = p
		O = h
		goto o
	}
	r = e
	l = p
	n = h
	goto d
t:
	p = v
	goto u
j:
	g = 1
	i = 31
	goto b
k:
	g = 2
	i = 15
	goto b
l:
	g = 3
	i = 7
	goto b
m:
	k = e + 2
	C = B
	D = g - 1
v:
	if uint32(l1) <= uint32(k) {
		s = f
		t = h
		goto c
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0+k))))
	if 0 <= q {
		c = d
		goto a
	}
	if q&64 != 0 {
		c = d
		goto a
	}
	E = q&63 | C<<6
	F = 1
	G = D - F
	if G != 0 {
		k = k + F
		C = E
		D = G
		goto v
	}
	H = E
	goto n
p:
	R = 2
	goto q
r:
	S = 0
	goto s
}
func Fn1954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, d, ag, ah, ai, aj, ak, b, al, B, C, am, D, an, o, E int32
	var j, k, f, ao, ap, p, l, aq, ar, as, at, F, g, G, H, c int32
	var I, au, h, q, r, av, J, s, i, K, t, u, aw, L, e, v int32
	var w, n, x, ax, ay, N, az, O, aA, P, aB, Q, R, S, T, U int32
	var V, y, W, X, z, Y, Z, aa, aC, ab, A, ac, ad, ae int32
	af = m.G0
	d = af - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	ah = Fn9565(m, 1, 9069318, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != -1 {
		goto c
	}
d:
	m.G0 = d + 16
	return
a:
	return
c:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(ak-8)))
	if b != 0 {
		goto e
	}
	ad = 0
f:
	if ad == 1 {
		goto g
	}
	ae = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto d
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B < C {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = al
	ad = 1
	goto f
i:
	am = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if am != 0 {
		goto k
	}
	D = 1343
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = an
	E = C
	j = 0
m:
	if 0 < o {
		goto n
	}
	ab = o
	A = E
o:
	ac = j + 1
	if ac < A {
		o = ab
		E = A
		j = ac
		goto m
	}
	goto j
k:
	D = 1342
	goto l
n:
	k = 0
p:
	f = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, b, k, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if ap != 0 {
		goto q
	}
	l = f << 2
	aq = *(*int32)(unsafe.Add(a, uint32(b+6200+l)))
	ar = *(*int32)(unsafe.Add(a, uint32(l+(b+2064))))
	as = *(*int32)(unsafe.Add(a, uint32(l+(b+1040))))
	at = *(*int32)(unsafe.Add(a, uint32(l+(b+16))))
	F = ar
	g = aq
	G = as
	H = at
r:
	c = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(F), float64(0.114)), base.F64_add(base.F64_mul(base.F64_convert_i32_s(H), float64(0.299)), base.F64_mul(base.F64_convert_i32_s(G), float64(0.587)))))
	I = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if au == I {
		goto s
	}
	t = c<<8 + c<<16 + c + g<<24
t:
	if t == -1 {
		goto u
	}
	Y = t
v:
	Fn2120(m, b, k, j, Y)
	a = m.M
	Z = k + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z < aa {
		k = Z
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = aa
	A = aC
	goto o
q:
	p = 255
	F = f & p
	g = int32(uint32(f)>>24) & 127
	G = int32(uint32(f)>>8) & p
	H = int32(uint32(f)>>16) & p
	goto r
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < h {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 1
	s = h
y:
	i = b + s<<2
	*(*int32)(unsafe.Add(a, uint32(i+1040))) = c
	*(*int32)(unsafe.Add(a, uint32(i+16))) = c
	*(*int32)(unsafe.Add(a, uint32(i+2064))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11]))) = g
	*(*int32)(unsafe.Add(a, uint32(i+3088))) = 0
	K = s
z:
	t = K
	goto t
w:
	q = b + 3088
	r = I
A:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if av != 0 {
		goto B
	}
	J = r + 1
	if h != J {
		q = q + 4
		r = J
		goto A
	}
	if h == 256 {
		K = -1
		goto z
	}
	goto x
B:
	s = r
	goto y
u:
	u = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if aw == u {
		goto C
	}
	z = c<<8 + c<<16 + c + g<<24
b:
	Y = z
	goto v
D:
	e = b + 6200
	v = 1
	w = -1
	n = u
	x = u
E:
	ax = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if ax == 0 {
		goto F
	}
	V = v
	y = w
	W = n
G:
	X = x + 1
	if L != X {
		e = e + 4
		v = V
		w = y
		n = W
		x = X
		goto E
	}
	z = y
	goto b
C:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < L {
		goto D
	}
	z = -1
	goto b
F:
	ay = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	N = ay - c
	az = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	O = az - c
	aA = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	P = aA - c
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = aB - g
	R = N*N + O*O + P*P + Q*Q
	S = v | base.B2i32(R < n)
	if S != 0 {
		goto H
	}
	T = n
I:
	if S != 0 {
		goto J
	}
	U = w
K:
	V = 0
	y = U
	W = T
	goto G
H:
	T = R
	goto I
J:
	U = x
	goto K
g:
	ae = 3
	goto h
}
func Fn2285(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, S, T, U, V, W, X, r, Y, j, Z, e, s, f, aa, k int32
	var t, l, u, v, g, ab, w, ac, x, y, z, A, B, n, b, c int32
	var d, C, ad, o, D, E, h, F, G, ae, H, af, I, J, K, L int32
	var N, i, O, P, Q, p, R int32
	q = l1 + 24
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if S != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		r = base.I32_rotl(T, int32(7)) + base.I32_rotl(U, int32(1)) + base.I32_rotl(V, int32(12)) + base.I32_rotl(W, int32(18))
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		r = X + 374761393
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = r + Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	e = Z & 15
	if uint32(e) < 4 {
		b = e
		c = j
		d = q
	} else {
		s = 4
		f = e - s
		if f&s == 0 {
			aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
			k = base.I32_rotl(aa*-1028477379+j, int32(17)) * 668265263
			t = f
			l = l1 + 28
		} else {
			k = j
			t = e
			l = q
		}
		if uint32(f) < 4 {
			b = f
			c = k
			d = l
		} else {
			u = t
			v = k
			g = l
			for {
				ab = *(*int32)(unsafe.Add(a, uint32(g+4)))
				w = -1028477379
				ac = *(*int32)(unsafe.Add(a, uint32(g)))
				x = 17
				y = 668265263
				z = base.I32_rotl(ab*w+base.I32_rotl(ac*w+v, x)*y, x) * y
				A = 8
				B = g + A
				n = u - A
				if 3 < uint32(n) {
					u = n
					v = z
					g = B
					continue
				}
				break
				break
			}
			b = n
			c = z
			d = B
		}
	}
	if b == 0 {
		i = c
	} else {
		if b&1 == 0 {
			o = c
			D = b
			E = d
		} else {
			C = 1
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			o = base.I32_rotl(ad*374761393+c, int32(11)) * -1640531535
			D = b - C
			E = d + C
		}
		if b == 1 {
			i = o
		} else {
			h = E
			F = o
			G = D
			for {
				ae = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
				H = 374761393
				af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
				I = 11
				J = -1640531535
				K = base.I32_rotl(ae*H+base.I32_rotl(af*H+F, I)*J, I) * J
				L = 2
				N = G - L
				if N != 0 {
					h = h + L
					F = K
					G = N
					continue
				}
				break
				break
			}
			i = K
		}
	}
	O = (int32(uint32(i)>>15) ^ i) * -2048144777
	P = (int32(uint32(O)>>13) ^ O) * -1028477379
	Q = 16
	p = int32(uint32(P)>>(uint(Q)%32)) ^ P
	R = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((p^base.I32_rotr(p, Q))&-16711936)>>(uint(R)%32)) ^ base.I32_rotr(p, R)
	return
}
func Fn2425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, p, b, q, r, s, t, i, u, v, w, e, g, x, h, y int32
	var z, A, j, B, C, D, k, E, l, F, G, H, I, J, K, n int32
	var f, L, N, O, c, P, Q, R, S, o, T, U, V, W int32
	d = 0
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	Fn2376(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 40
	if s == 8 {
		goto c
	}
	i = 0
d:
	u = Fn9566(m, r, i, 8556841, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	g = e - 16
	Fn2376(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = e - 8
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k = e - 12
	Fn2368(m, b+36, b+32, C, D, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < l {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = 0
	f = Fn24992(m, I, J, K, n, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	c = Fn9490(m, f&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = Fn24992(m, Q, R, S, c+16, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9443(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if o == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o - 1
b:
	m.G0 = b + 48
	return
a:
	return
c:
	i = l0 + 16
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(e-12)))
	*(*int32)(unsafe.Add(a, _consts[13])) = z
	Fn2384(m, g, 8895340)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn11878(m, j, 8895340, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, _consts[13])) = l
	Fn2384(m, g, 9174386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9443(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9443(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	Fn9443(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, z, l, A, B, C, D, E, n int64
	var b, F, G, H, I, J, K, o, L, N, O, P, Q, R, p, q int32
	var S, r, T, s, U, V, W, X, Y, h, t, i, u, d, Z, aa int32
	var ab, ac, ad, ae, j, v, w, e, f, g, x, af, ag, ah, ai, y int32
	c = base.I64_extend_i32_s(l1)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if k < c {
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	H = m.T0[G].(func(*base.Module, int32, int64, int32) int32)(m, b, c, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	f = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = f
	if f != -1 {
		goto g
	}
	y = -1
h:
	return y
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = 1
	q = R - p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(S+q<<(uint(p)%32)))))
	if r&63488 != 55296 {
		e = r
		goto c
	}
	Fn26986(m, b, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s <= 0 {
		goto i
	}
	h = s
j:
	t = 1
	i = h - t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(u+i<<(uint(t)%32)))))
	if d&64512 != 56320 {
		e = d
		goto c
	}
	if h <= 1 {
		goto k
	}
	j = i
	v = u
l:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v+j<<1-2))))
	if w&64512 != 55296 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j - 1
	e = d + w<<10 - 56613888
c:
	f = e
	goto d
m:
	l = c - k
	A = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	if l <= A {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = *(*int32)(unsafe.Add(a, uint32(J)+44))
	o = m.T0[K].(func(*base.Module, int32, int64) int32)(m, b, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	P = m.T0[O].(func(*base.Module, int32, int64, int32) int32)(m, b, c, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	f = -1
	goto d
e:
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if c <= z {
		goto m
	}
	goto f
a:
	return 0
n:
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(l)
	goto b
i:
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	W = m.T0[V].(func(*base.Module, int32, int64, int32) int32)(m, b, B, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		f = -1
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h = Y
	goto j
k:
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ab = m.T0[aa].(func(*base.Module, int32, int64, int32) int32)(m, b, C, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		e = d
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = ae
	v = ad
	goto l
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	x = *(*int32)(unsafe.Add(a, uint32(g)+40))
	af = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if x <= af {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	E = m.T0[ah].(func(*base.Module, int32) int64)(m, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = E
p:
	y = base.I32_wrap_i64(n)
	goto h
o:
	D = *(*int64)(unsafe.Add(a, uint32(g)+32))
	n = D + base.I64_extend_i32_u(x)
	goto p
}
func Fn2863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, z, b, A, f, i, j, B, d, k, C, l, D, E, F, g int32
	var G, H, n, I, J, o, p, q, r, s, t, u, K, L, N, O int32
	var P, v, Q, w, h, R, c, S, x, T, y, U, V, W, X, Y int32
	var Z, aa int32
	_ = U
	e = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	Fn2376(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto f
	}
	d = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k != 6 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
d:
	if i == 1 {
		goto b
	}
	g = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto h
	}
	n = 2
	I = Fn9553(m, g, b+12, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	o = g
	p = n
	q = 0
i:
	r = 9
	s = q
	t = o
	u = p
j:
	Fn9530(m, r, u, 0, s, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
a:
	return
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = Fn2855(m, b+28, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = 0
	h = Fn26565(m, v, Q, w, w, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = Fn9490(m, h&-8+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = 16
	U = Fn26565(m, v, T, c+y, h+1, b+y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W <= 0 {
		goto e
	}
	Fn9443(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[13])) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z <= 0 {
		goto e
	}
	Fn2377(m, 0, 8826866)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
f:
	j = 1
	Fn9529(m, j, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = j
	s = 0
	t = e
	u = e
	goto j
g:
	if k == 4 {
		goto l
	}
	l = 1
	D = Fn9560(m, d, b+24, b+20, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto d
	}
	o = d
	p = l
	q = 28
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	goto d
h:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto c
}
func Fn3093(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var P, j, p, w, x, k, l, h, Q, y, z, i, R, q, A, B int32
	var f, C, e, d, r, D, E, n, F, s, G, H, g, I, o, J int32
	var K, L, N, t, u, v, a, O, b int32
	P = m.G0
	j = P - 16
	m.G0 = j
	*(*int32)(unsafe.Add(c, uint32(j)+12)) = l0
	if uint32(l1) <= uint32(l0) {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	w = base.I32_extend8_s(p)
	if 0 <= w {
		goto h
	}
	f = 1
	C = j + 12
	e = *(*int32)(unsafe.Add(c, uint32(C)))
	d = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if uint32(d) <= 223 {
		goto i
	}
	if uint32(d) <= 239 {
		goto j
	}
	g = 2097151
	if 244 < uint32(d) {
		a = g
		goto b
	}
	I = e + 3
	if uint32(l1) <= uint32(I) {
		a = g
		goto b
	}
	o = int32(*(*int8)(unsafe.Add(c, uint32(e)+1)))
	switch d - 240 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	}
	if -65 < o {
		a = g
		goto b
	}
e:
	J = int32(*(*int8)(unsafe.Add(c, uint32(e)+2)))
	if -65 < J {
		a = g
		goto b
	}
	K = int32(*(*int8)(unsafe.Add(c, uint32(I))))
	if -65 < K {
		a = g
		goto b
	}
	L = 6
	N = 63
	t = K
	u = 4
	v = (d<<(uint(L)%32)&448|o&N)<<12 | J&N<<(uint(L)%32)
f:
	*(*int32)(unsafe.Add(c, uint32(C))) = u + e
	a = v | t&63
b:
	if a == 2097151 {
		b = f
		goto a
	}
	if uint32(a) <= 12271 {
		goto m
	}
	if uint32(a) < 12289 {
		goto c
	}
	if uint32(a) <= 64975 {
		goto n
	}
	if uint32(a) < 65008 {
		goto c
	}
	if uint32(a) < 65534 {
		b = f
		goto a
	}
	if uint32(a-65536) < 1048576 {
		b = f
		goto a
	}
c:
	O = a - 8204
	if 53 <= uint32(O) {
		goto o
	}
	b = base.I32_wrap_i64(int64(base.Ui64(int64(6755399441055747)) >> (uint(base.I64_extend_i32_u(O)) % 64)))
a:
	m.G0 = j + 16
	return b & 1
g:
	b = 0
	goto a
h:
	if p != 92 {
		goto p
	}
	q = 1
	A = l0 + q
	if uint32(l1) <= uint32(A) {
		b = q
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(c, uint32(A))))
	if 14 <= uint32(B) {
		b = q
		goto a
	}
	b = int32(base.Ui32(int32(3071)) >> (uint(B) % 32))
	goto a
p:
	if p != 45 {
		i = w
		goto d
	}
	x = l0 + 1
	if uint32(l1) <= uint32(x) {
		goto q
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(x))))
	l = base.I32_extend8_s(k)
	if l < 0 {
		i = l
		goto d
	}
	if l == 45 {
		goto r
	}
	h = 1
	Q = int32(*(*uint8)(unsafe.Add(c, uint32(k)+uint32(_consts[14]))))
	if Q == h {
		b = h
		goto a
	}
	if k == 0 {
		b = h
		goto a
	}
	if k != 92 {
		i = l
		goto d
	}
	y = l0 + 2
	if uint32(l1) <= uint32(y) {
		b = h
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(c, uint32(y))))
	if 13 < uint32(z) {
		b = h
		goto a
	}
	if int32(1)<<(uint(z)%32)&13312 == 0 {
		b = h
		goto a
	}
	i = 92
d:
	R = int32(*(*uint8)(unsafe.Add(c, uint32(i&255)+uint32(_consts[14]))))
	b = base.B2i32(i == 0) | base.B2i32(R == 1)
	goto a
q:
	b = 0
	goto a
r:
	b = 1
	goto a
i:
	r = 2097151
	if uint32(d) < 194 {
		a = r
		goto b
	}
	D = e + 1
	if uint32(l1) <= uint32(D) {
		a = r
		goto b
	}
	E = int32(*(*int8)(unsafe.Add(c, uint32(D))))
	if -65 < E {
		a = r
		goto b
	}
	t = E
	u = 2
	v = d << 6 & 1984
	goto f
j:
	n = 2097151
	F = e + 2
	if uint32(l1) <= uint32(F) {
		a = n
		goto b
	}
	s = int32(*(*int8)(unsafe.Add(c, uint32(e)+1)))
	if d == 224 {
		goto s
	}
	if -65 < s {
		a = n
		goto b
	}
t:
	G = int32(*(*int8)(unsafe.Add(c, uint32(F))))
	if -65 < G {
		a = n
		goto b
	}
	H = 6
	t = G
	u = 3
	v = (d<<(uint(H)%32)&960 | s&63) << (uint(H) % 32)
	goto f
s:
	if 224 <= uint32((s - -64)&255) {
		goto t
	}
	a = n
	goto b
l:
	if o <= -113 {
		goto e
	}
	a = g
	goto b
k:
	if 208 <= uint32((o - -64)&255) {
		goto e
	}
	a = g
	goto b
m:
	if uint32(a) <= 8191 {
		goto u
	}
	if uint32(a) < 8304 {
		goto c
	}
	if 4294964624 <= uint32(a-11264) {
		goto c
	}
	b = f
	goto a
u:
	if 894 < uint32(a) {
		b = f
		goto a
	}
	if 645 <= uint32(a-248) {
		goto c
	}
	b = f
	goto a
n:
	if 4294960896 <= uint32(a-63744) {
		goto c
	}
	b = f
	goto a
o:
	b = 0
	goto a
}
func Fn3517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, h, C, o, D, p, q, r, s, E, F, G, H, I, e int32
	var i, j, k, J, t, u, v, d, l, K, w, L, n, N, O, x int32
	var P, Q, R, S, T, U, y, V, z, A, W, X, c int32
	var f, Y, Z, aa, ab, ac, ad, g int64
	B = m.G0
	b = B - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if C&1 != 0 {
		goto h
	}
	switch h - 97 {
	case 0, 42:
		goto i
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40:
		goto c
	case 4:
		goto j
	case 18, 27, 41:
		goto d
	default:
	}
	switch h - 2 {
	case 0:
		goto k
	case 1, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24:
		goto c
	case 2, 22, 25:
		goto d
	case 3:
		goto l
	default:
	}
	if h == 173 {
		goto d
	}
c:
	y = 0
	Fn3472(m, l0, l1, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A - 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	c = y
a:
	m.G0 = b + 48
	return c
h:
	if h != 139 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s - 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	c = 1
	goto a
o:
	Fn3472(m, l0, l1, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = 1
	goto a
m:
	if h != 32 {
		goto o
	}
	o = 0
	Fn3472(m, l0, l1, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q - 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	c = o
	goto a
b:
	return 0
d:
	W = Fn3518(m, l0, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	c = W
	goto a
k:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(i) <= uint32(e) {
		d = e
		l = e
		goto e
	}
	j = e
	k = e
q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = J - 9
	if 23 < uint32(t) {
		d = j
		l = k
		goto e
	}
	if int32(1)<<(uint(t)%32)&8388627 == 0 {
		d = j
		l = k
		goto e
	}
	u = 1
	v = j + u
	if v != i {
		j = v
		k = k + u
		goto q
	}
	d = i
	l = i
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = K + (l - e)
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if d != i {
		goto r
	}
s:
	n = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = n
	if n == 0 {
		goto u
	}
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Q == 0 {
		goto w
	}
x:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+144)) = 3
	c = 1
	goto a
i:
	Fn3472(m, l0, l1, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	c = 1
	goto a
j:
	G = Fn3510(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = G
	goto a
l:
	Fn3472(m, l0, l1, 16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = 1
	goto a
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L != d {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
		goto s
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	n = 0
	goto t
g:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if T != U {
		goto c
	}
	c = 1
	goto a
u:
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == O {
		goto g
	}
	x = Fn3479(m, l0, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = x
	if x == 0 {
		goto g
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto x
	goto f
}
func Fn3614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, ab, n, ac, ad, q, ae, F, af, ag, c, d, f, o, G, H int32
	var r, ah, ai, p, b, aj, I, J, s, t, K, ak, L, al, N, u int32
	var O, v, w, am, x, y, P, an, Q, z, A, ao, R, B, S, T int32
	var U, C, D, E, ap, V, aq, ar, as, W, at, g, h, i, au, av int32
	var X, aw, j, e, k, Y, Z, ax, aa int32
	l = 0
	ab = m.G0
	n = ab - 16
	m.G0 = n
	ac = *(*int32)(unsafe.Add(a, _consts[15]))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = Fn9498(m, ac+ad, 4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F != 0 {
		goto h
	}
	Z = l
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	aa = l
j:
	m.G0 = n + 16
	return aa
a:
	return 0
b:
	Fn9443(m, q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	aa = -1
	goto j
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = q
	d = l
	f = ag
	o = l
	G = F
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if H != 6 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	p = ai
	b = 0
m:
	aj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aj != 4 {
		goto d
	}
	I = p + 16
	J = 8632298
	if I == J {
		goto n
	}
	s = I
	t = J
	K = 4
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[16]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[16]))))
	if L == N {
		goto p
	}
	v = L - N
e:
	if v != 0 {
		goto d
	}
	if o&1 != 0 {
		C = c
		D = d
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	if w == 0 {
		C = c
		D = d
		goto f
	}
	am = *(*int32)(unsafe.Add(a, _consts[17]))
	x = c
	y = am
	P = w
q:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	Q = *(*int32)(unsafe.Add(a, _consts[18]))
	if Q == 0 {
		goto r
	}
	z = Q
	A = 25488420
s:
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if ao == an {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if R != 0 {
		z = R
		A = A + 4
		goto s
	}
	B = 0
g:
	*(*int32)(unsafe.Add(a, uint32(x))) = B
	S = 4
	T = x + S
	U = P - 1
	if U != 0 {
		x = T
		y = y + S
		P = U
		goto q
	}
	C = T
	D = d + w
f:
	g = C
	h = D
	i = 1
u:
	if b == 0 {
		j = g
		e = h
		k = i
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if au&64 != 0 {
		j = g
		e = h
		k = i
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	X = av - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		j = g
		e = h
		k = i
		goto c
	}
	Fn9443(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	j = g
	e = h
	k = i
c:
	Y = G - 1
	if Y != 0 {
		c = j
		d = e
		f = f + (af<<1&8 ^ 24)
		o = k
		G = Y
		goto k
	}
	Z = e
	goto i
l:
	if H == 0 {
		j = c
		e = d
		k = o
		goto c
	}
	r = Fn11650(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if r != 0 {
		p = r
		b = r
		goto m
	}
	goto b
d:
	E = p + 16
	ap = Fn28022(m, E)
	a = m.M
	V = Fn3940(m, E, ap)
	a = m.M
	if V == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	g = c + 4
	h = d + 1
	i = o
	goto u
n:
	v = 0
	goto e
w:
	v = 0
	goto e
p:
	u = 1
	O = K - u
	if O != 0 {
		s = s + u
		t = t + u
		K = O
		goto o
	}
	goto w
r:
	B = 0
	goto g
t:
	B = z
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	Fn9538(m, l3, 9280561, n)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ar&64 != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	W = as - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, G, c, f, H, g, I, J, o, p, K, q, h, L, N, r int32
	var s, O, t, i, P, Q, u, R, S, j, v, w, x, T, U, d int32
	var y, V, W, e, X, z, Y, Z, aa, A, B, k, l, n, C, D int32
	var E, F, ab int32
	b = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto h
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto i
	}
	o = 1
	p = Fn9547(m, g, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		A = g
		B = o
		goto e
	}
	q = p
j:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto k
	}
	r = 2
	s = Fn9547(m, h, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s == 0 {
		A = h
		B = r
		goto e
	}
	t = s
l:
	if f == 2 {
		d = b
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto m
	}
	u = 3
	R = Fn9553(m, i, c+12, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto f
	}
	k = i
	l = u
	n = 0
g:
	C = k
	D = l
	E = n
	F = 9
n:
	Fn9530(m, F, D, 0, E, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
h:
	Fn9529(m, 2, 4)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		C = b
		D = b
		E = 0
		F = 1
		goto n
	}
a:
	return
e:
	k = A
	l = B
	n = 4
	goto g
i:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	q = J
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	t = N
	goto l
b:
	y = Fn3621(m, d, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = Fn3624(m, q, t, y, W, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(e) <= 4294967279 {
		goto o
	}
	if e == -1 {
		goto c
	}
	switch e + 16 {
	case 0:
		goto p
	default:
	case 12:
		goto q
	}
	Fn11882(m, 8590150, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	if f != 4 {
		d = b
		goto b
	}
	j = l0 + 96
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if v != 6 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	d = U
	goto b
m:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	goto f
r:
	if v == 1 {
		d = b
		goto b
	}
	w = 4
	x = Fn9547(m, j, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto b
	}
	k = j
	l = w
	n = 5
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto d
p:
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
q:
	z = 0
	Fn8929(m, z, 2, 8590739, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3625(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, G, c, f, H, g, I, J, o, p, K, q, h, L, N, r int32
	var s, O, t, i, P, Q, u, R, S, j, v, w, x, T, U, d int32
	var y, V, W, e, X, z, Y, Z, aa, A, B, k, l, n, C, D int32
	var E, F, ab int32
	b = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto h
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto i
	}
	o = 1
	p = Fn9547(m, g, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		A = g
		B = o
		goto e
	}
	q = p
j:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto k
	}
	r = 2
	s = Fn9547(m, h, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s == 0 {
		A = h
		B = r
		goto e
	}
	t = s
l:
	if f == 2 {
		d = b
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto m
	}
	u = 3
	R = Fn9553(m, i, c+12, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto f
	}
	k = i
	l = u
	n = 0
g:
	C = k
	D = l
	E = n
	F = 9
n:
	Fn9530(m, F, D, 0, E, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
h:
	Fn9529(m, 2, 4)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		C = b
		D = b
		E = 0
		F = 1
		goto n
	}
a:
	return
e:
	k = A
	l = B
	n = 4
	goto g
i:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	q = J
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	t = N
	goto l
b:
	y = Fn3621(m, d, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = Fn3624(m, q, t, y, W, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(e) <= 4294967279 {
		goto o
	}
	if e == -1 {
		goto c
	}
	switch e + 16 {
	case 0:
		goto p
	default:
	case 12:
		goto q
	}
	Fn11882(m, 8590150, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	if f != 4 {
		d = b
		goto b
	}
	j = l0 + 96
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if v != 6 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	d = U
	goto b
m:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	goto f
r:
	if v == 1 {
		d = b
		goto b
	}
	w = 4
	x = Fn9547(m, j, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto b
	}
	k = j
	l = w
	n = 5
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto d
p:
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
q:
	z = 0
	Fn8929(m, z, 2, 8590739, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3626(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, G, c, f, H, g, I, J, o, p, K, q, h, L, N, r int32
	var s, O, t, i, P, Q, u, R, S, j, v, w, x, T, U, d int32
	var y, V, W, e, X, z, Y, Z, aa, A, B, k, l, n, C, D int32
	var E, F, ab int32
	b = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto h
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto i
	}
	o = 1
	p = Fn9547(m, g, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		A = g
		B = o
		goto e
	}
	q = p
j:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto k
	}
	r = 2
	s = Fn9547(m, h, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s == 0 {
		A = h
		B = r
		goto e
	}
	t = s
l:
	if f == 2 {
		d = b
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto m
	}
	u = 3
	R = Fn9553(m, i, c+12, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto f
	}
	k = i
	l = u
	n = 0
g:
	C = k
	D = l
	E = n
	F = 9
n:
	Fn9530(m, F, D, 0, E, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
h:
	Fn9529(m, 2, 4)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		C = b
		D = b
		E = 0
		F = 1
		goto n
	}
a:
	return
e:
	k = A
	l = B
	n = 4
	goto g
i:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	q = J
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	t = N
	goto l
b:
	y = Fn3621(m, d, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = Fn3627(m, 0, q, t, W, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(e) <= 4294967279 {
		goto o
	}
	if e == -1 {
		goto c
	}
	switch e + 16 {
	case 0:
		goto p
	default:
	case 12:
		goto q
	}
	Fn11882(m, 8590150, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	if f != 4 {
		d = b
		goto b
	}
	j = l0 + 96
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if v != 6 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	d = U
	goto b
m:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	goto f
r:
	if v == 1 {
		d = b
		goto b
	}
	w = 4
	x = Fn9547(m, j, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto b
	}
	k = j
	l = w
	n = 5
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto d
p:
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
q:
	z = 0
	Fn8929(m, z, 2, 8590739, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, G, c, f, H, g, I, J, o, p, K, q, h, L, N, r int32
	var s, O, t, i, P, Q, u, R, S, j, v, w, x, T, U, d int32
	var y, V, W, e, X, z, Y, Z, aa, A, B, k, l, n, C, D int32
	var E, F, ab int32
	b = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto h
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto i
	}
	o = 1
	p = Fn9547(m, g, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		A = g
		B = o
		goto e
	}
	q = p
j:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto k
	}
	r = 2
	s = Fn9547(m, h, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s == 0 {
		A = h
		B = r
		goto e
	}
	t = s
l:
	if f == 2 {
		d = b
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto m
	}
	u = 3
	R = Fn9553(m, i, c+12, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto f
	}
	k = i
	l = u
	n = 0
g:
	C = k
	D = l
	E = n
	F = 9
n:
	Fn9530(m, F, D, 0, E, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
h:
	Fn9529(m, 2, 4)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		C = b
		D = b
		E = 0
		F = 1
		goto n
	}
a:
	return
e:
	k = A
	l = B
	n = 4
	goto g
i:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	q = J
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	t = N
	goto l
b:
	y = Fn3621(m, d, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = Fn3627(m, 1, q, t, W, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(e) <= 4294967279 {
		goto o
	}
	if e == -1 {
		goto c
	}
	switch e + 16 {
	case 0:
		goto p
	default:
	case 12:
		goto q
	}
	Fn11882(m, 8590150, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	if f != 4 {
		d = b
		goto b
	}
	j = l0 + 96
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if v != 6 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	d = U
	goto b
m:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	goto f
r:
	if v == 1 {
		d = b
		goto b
	}
	w = 4
	x = Fn9547(m, j, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto b
	}
	k = j
	l = w
	n = 5
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto d
p:
	Fn9538(m, 3, 9237430, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
q:
	z = 0
	Fn8929(m, z, 2, 8590739, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, y, z, A, B, b, d, C, D, k, l, n, E, F, G, H int32
	var o, p, I, q, J, r, K, L, N, O, e, s, P, c, t, Q int32
	var u, R, S, f, h, T, U, V, W, v, X, w, Y, x, Z, i int32
	var g, aa int32
	j = 0
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < j {
		goto i
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A == 10 {
		goto j
	}
	b = l0
k:
	d = m.G0
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(d) <= uint32(C) {
		goto l
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch k - 6 {
	case 0:
		goto m
	case 1, 2:
		goto n
	default:
		i = j
	}
c:
	m.G0 = d
	g = i
a:
	aa = m.G0
	m.G0 = aa + 32
	return g
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = B + 8
	goto k
d:
	i = 1
	goto c
l:
	Fn10096(m)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto d
	}
e:
	return 0
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if H != 0 {
		goto o
	}
	q = k
p:
	switch q&255 - 7 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if X == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Y & -33
	m.G0 = d
	g = 0
	goto a
m:
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = l << 2
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1+n))) = E + 16
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l + 1
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(l2+n))) = G
	m.G0 = d
	g = 0
	goto a
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Z & -33
	goto d
f:
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = P
	t = s
u:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Q&4 != 0 {
		goto v
	}
	u = c + 24
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R != 12 {
		f = c
		h = u
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	f = S
	h = u
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if T == 0 {
		goto h
	}
	U = Fn3662(m, f, l1, l2, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	if U == 0 {
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if W != 0 {
		goto t
	}
h:
	v = t - 1
	if v != 0 {
		c = h
		t = v
		goto u
	}
	goto b
r:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(r)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+56))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	e = N
	goto f
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	e = J
	goto f
o:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p&32 != 0 {
		i = 1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p | 32
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	q = I
	goto p
v:
	f = c
	h = c + 16
	goto g
s:
	m.G0 = d
	g = 0
	goto a
}
func Fn3827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22726416
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2851, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22726608
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2852, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22726800
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2853, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22726992
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2854, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22727184
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2855, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22727376
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2856, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22727568
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2857, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22727760
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2858, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22727952
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2859, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22728144
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2860, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22728336
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2861, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22728528
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2862, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22728720
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2863, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 128 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22728912
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 131 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2864, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 128 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22729232
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 131 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2866, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 128 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22729488
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 131 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2867, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 128 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22729744
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 131 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2868, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 128 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22730000
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 131 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2869, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 128 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22730256
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 131 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3937(m, b, 2870, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9507(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3999(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, p, q, r, g, s, t, u, e, f, v, w, x, y int32
	var z, A, B, c, h, C, D, E, i, F, G, H, I, J, K, L int32
	var N, j, O, P, Q, R, S, k, T, U, V, W, X, l, Y, Z int32
	var aa, ab, ac, n, ad, ae, af, ag, ah int32
	d = 0
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 84
	if q == 8 {
		goto d
	}
	g = d
e:
	s = Fn9566(m, p, g, 9288694, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(y) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(i)+856))
	I = *(*int32)(unsafe.Add(a, uint32(H)+208))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, 0, F, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 96
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11878(m, 0, 8916315, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if L&1 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+856))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+856))
	U = *(*int32)(unsafe.Add(a, uint32(T)+76))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+856))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn4099(m, V, aa, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, U, e, h, j, B, k, V, C, l, n, o, D, E, F, p int32
	var G, q, W, X, c, Y, r, s, Z, H, t, u, v, I, J, K int32
	var w, L, x, y, aa, ab, N, ac, b, O, ad, ae, P, af, z, ag int32
	var ah, ai, Q, aj, ak, al, R, am, f, i, an, ao, ap, S, aq, T int32
	var ar, d int32
	var as, at, au, g, av, aw int64
	A = 0
	U = m.G0
	e = U - 48
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h != 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	X = *(*int32)(unsafe.Add(a, _consts[22]))
	c = m.T0[X].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == c {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == Z {
		goto k
	}
l:
	y = -1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		d = y
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	N = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		d = y
		goto a
	}
	Fn9443(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	d = y
a:
	m.G0 = e + 48
	return d
d:
	as = *(*int64)(unsafe.Add(a, uint32(l0)+256))
	if as == 0 {
		goto m
	}
	z = 0
	at = Fn4244(m, l1, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l0)+256))
	if at == au {
		goto n
	}
	if b != 0 {
		goto o
	}
p:
	f = e + 8
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(f))) = g
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if an&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	S = 0
	av = Fn4244(m, e+8, S)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+256))
	if av != aw {
		goto s
	}
	T = S
t:
	Fn11770(m, e+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	d = T
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == h {
		b = A
		goto d
	}
	B = -1
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if k != V {
		d = B
		goto a
	}
	C = 16
	l = 0
	if k == l {
		q = l
		goto e
	}
	n = j + C
	o = h + C
	D = k
u:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if E == F {
		goto v
	}
	q = E - F
e:
	if q == 0 {
		b = A
		goto d
	}
	d = B
	goto a
v:
	p = 1
	G = D - p
	if G != 0 {
		n = n + p
		o = o + p
		D = G
		goto u
	}
	q = l
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	b = c
	goto d
b:
	return 0
k:
	H = 16
	t = 0
	if s == t {
		x = t
		goto f
	}
	u = r + H
	v = c + H
	I = s
w:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if J == K {
		goto x
	}
	x = J - K
f:
	if x == 0 {
		goto c
	}
	goto l
x:
	w = 1
	L = I - w
	if L != 0 {
		u = u + w
		v = v + w
		I = L
		goto w
	}
	x = t
	goto f
m:
	O = -1
	if b == 0 {
		d = O
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ad&64 != 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	P = ae - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto g
	}
	Fn9443(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	d = O
	goto a
n:
	if b == 0 {
		d = z
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ah&64 != 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = ai - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	d = z
	goto a
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ak&64 != 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	R = al - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto i
	}
	Fn9443(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto p
q:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
	goto r
s:
	T = -1
	goto t
}
func Fn4286(m *base.Module, l0 int32) {
	a := m.M
	var i, y, e, j, z, d, A, B, k, C, l, D, n, o, E, p int32
	var F, f, q, G, r, g, b, H, I, s, J, t, K, L, h, c int32
	var N, O, u, P, v, Q, w, x int32
	var R, S, T, U, V, W, X, Y, Z int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if i != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		e = y
		j = i * 24
		for {
			z = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
			if z == 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(e)))
				A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
				if A&16 == 0 {
				} else {
					B = *(*int32)(unsafe.Add(a, uint32(d)+84))
					k = Fn11333(m, 25545976, base.I32_rotl(B, int32(29)))
					a = m.M
					if k == 0 {
						l = 0
					} else {
						C = *(*int32)(unsafe.Add(a, uint32(k)))
						l = C
					}
					R = *(*int64)(unsafe.Add(a, uint32(d)+48))
					S = *(*int64)(unsafe.Add(a, uint32(d)+12))
					D = *(*int32)(unsafe.Add(a, uint32(d)+76))
					T = *(*int64)(unsafe.Add(a, uint32(d)+4))
					base.MemoryCopy(m, d, l, int32(156))
					*(*int64)(unsafe.Add(a, uint32(d)+4)) = T
					*(*int32)(unsafe.Add(a, uint32(d)+76)) = D
					*(*int64)(unsafe.Add(a, uint32(d)+12)) = S
					*(*int64)(unsafe.Add(a, uint32(d)+48)) = R
				}
			}
			n = 24
			o = j - n
			if o != 0 {
				e = e + n
				j = o
				continue
			}
			break
			break
		}
	} else {
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if E == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		if p == 0 {
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			f = F
			q = p * 24
			for {
				G = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
				if G == 0 {
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(f)))
					g = *(*int32)(unsafe.Add(a, uint32(r)+36))
					if g == 0 {
					} else {
						b = *(*int32)(unsafe.Add(a, uint32(g)))
						if b == 0 {
							h = g
						} else {
							H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
							if H&16 == 0 {
								h = g
							} else {
								I = *(*int32)(unsafe.Add(a, uint32(b)+84))
								s = Fn11333(m, 25545976, base.I32_rotl(I, int32(29)))
								a = m.M
								if s == 0 {
									t = 0
								} else {
									J = *(*int32)(unsafe.Add(a, uint32(s)))
									t = J
								}
								U = *(*int64)(unsafe.Add(a, uint32(b)+48))
								V = *(*int64)(unsafe.Add(a, uint32(b)+12))
								K = *(*int32)(unsafe.Add(a, uint32(b)+76))
								W = *(*int64)(unsafe.Add(a, uint32(b)+4))
								base.MemoryCopy(m, b, t, int32(156))
								*(*int64)(unsafe.Add(a, uint32(b)+4)) = W
								*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
								*(*int64)(unsafe.Add(a, uint32(b)+12)) = V
								*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
								L = *(*int32)(unsafe.Add(a, uint32(r)+36))
								h = L
							}
						}
						c = *(*int32)(unsafe.Add(a, uint32(h)+4))
						if c == 0 {
						} else {
							N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
							if N&16 == 0 {
							} else {
								O = *(*int32)(unsafe.Add(a, uint32(c)+84))
								u = Fn11333(m, 25545976, base.I32_rotl(O, int32(29)))
								a = m.M
								if u == 0 {
									v = 0
								} else {
									P = *(*int32)(unsafe.Add(a, uint32(u)))
									v = P
								}
								X = *(*int64)(unsafe.Add(a, uint32(c)+48))
								Y = *(*int64)(unsafe.Add(a, uint32(c)+12))
								Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
								Z = *(*int64)(unsafe.Add(a, uint32(c)+4))
								base.MemoryCopy(m, c, v, int32(156))
								*(*int64)(unsafe.Add(a, uint32(c)+4)) = Z
								*(*int32)(unsafe.Add(a, uint32(c)+76)) = Q
								*(*int64)(unsafe.Add(a, uint32(c)+12)) = Y
								*(*int64)(unsafe.Add(a, uint32(c)+48)) = X
							}
						}
					}
				}
				w = 24
				x = q - w
				if x != 0 {
					f = f + w
					q = x
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn4514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, c, f, C, n, D, g, E, o, p, q, F, h, G, H, i int32
	var I, J, j, K, L, r, N, O, P, s, e, Q, k, t, u, R int32
	var v, w, S, T, U, x, b, V, y, W, z, X, Y, A, B, l int32
	d = m.G0
	c = d + -64
	m.G0 = c
	f = Fn9490(m, l1&-8+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = f + 16
	if l1 != 0 {
		goto f
	}
g:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+n))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	g = Fn9490(m, l3&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	o = g + 16
	if l3 != 0 {
		goto h
	}
i:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+o))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if F&4 == p {
		j = q
		goto d
	}
	h = Fn9474(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, h, H, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if I&64 != 0 {
		j = h
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	j = h
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 0
	Fn10039(m, j, K, L, d+-48, 2, d+-32, r, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn11805(m, d+-32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn11805(m, d+-16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch s {
	case 0:
		l = s
		goto e
	default:
	case 4:
		goto j
	}
	e = Fn10026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	k = d + -48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if t == 10 {
		goto k
	}
	v = k
	w = t
l:
	switch w&255 - 2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8, 9, 13, 15:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 12:
		goto x
	case 14:
		goto y
	case 16:
		goto z
	case 17:
		goto A
	default:
		x = 8710982
	}
B:
	b = x
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 16
	Fn11880(m, 8921262, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y&64 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	z = W - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	if y&128 != 0 {
		goto C
	}
	Fn9443(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
c:
	Fn11805(m, d+-48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	l = -1
e:
	m.G0 = c - -64
	return l
b:
	return 0
f:
	base.MemoryCopy(m, n, l2, l1)
	goto g
h:
	base.MemoryCopy(m, o, l4, l3)
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = 0
	l = base.B2i32(B < A) - base.B2i32(A < B)
	goto e
z:
	x = 8705109
	goto B
n:
	b = 8780740
	goto a
m:
	b = 8800673
	goto a
u:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	b = 8493992
	goto a
y:
	b = 8896023
	goto a
x:
	b = 8891287
	goto a
r:
	b = 8414685
	goto a
w:
	b = 8839066
	goto a
v:
	b = 8839331
	goto a
t:
	b = 8869551
	goto a
q:
	b = 8758555
	goto a
p:
	b = 8494133
	goto a
o:
	b = 8459864
	goto a
s:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	b = U + 16
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	v = u + 8
	w = R
	goto l
C:
	Fn28045(m, e)
	a = m.M
	goto c
}
func Fn4664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, c, r, H, g, I, h, b, J, K, i, L, s, N, l, n int32
	var t, u, v, j, w, k, x, O, o, P, Q, p, R, S, y, T int32
	var U, z, A, B, C, V, W, d, D, X, Y, Z, E, q, e, f int32
	var aa, F, ab, ac int32
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-3) <= 4294967293 {
		goto f
	}
	h = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[23]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 8 {
		goto g
	}
	o = b
h:
	if o == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	z = 1
	A = h
	B = 3
	C = Q + 16
j:
	Fn9530(m, B, z, C, 0, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	Fn9529(m, 1, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	return
c:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(W-12)))
	if d == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch Y - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	Fn9538(m, 2, 9096211, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
d:
	if r == 1 {
		goto c
	}
	p = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto n
	}
	y = 2
	T = Fn9553(m, p, c+12, y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto c
	}
	z = y
	A = p
	B = 9
	C = 0
	goto j
g:
	if b == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if i == b {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if L&1 != 0 {
		goto o
	}
	v = i
p:
	j = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(j == b)
	if j == b {
		k = w
		goto e
	}
	if j != 0 {
		v = j
		goto p
	}
	k = w
e:
	x = k
q:
	if x != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[23]))
	o = O
	goto h
o:
	s = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if s == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+288))
	l = N
	n = s - 1
s:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = base.B2i32(t == b)
	if t == b {
		k = u
		goto e
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto s
	}
	k = u
	goto e
r:
	x = 0
	goto q
i:
	Fn9530(m, 9, 1, 0, 18, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
n:
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	goto c
k:
	D = 0
	Fn11878(m, D, 8916769, D)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	if d != 0 {
		goto t
	}
	q = 0
u:
	e = Fn28022(m, q)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	F = f + 16
	if e != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(e+F))) = uint8(ab)
	goto b
l:
	if d == 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	E = Z
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto b
x:
	E = 7
	goto y
t:
	q = d + 32
	goto u
v:
	base.MemoryCopy(m, F, q, e)
	goto w
}
func Fn4781(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, x, y, z, j, A, B, f, k, C, l, D, E, d, g int32
	var F, n, o, h, G, H, p, I, q, J, K, L, r, N, e, O int32
	var i, P, s, t, Q, R, S, T, U, V, u, W, X, Y, Z, aa int32
	var v, ab, ac, ad, ae, af int32
	var w, ag, ah int64
	_, _, _, _, _, _, _ = D, J, O, Q, U, Z, ac
	c = m.G0
	b = c + -64
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -8
	y = Fn9565(m, x, 9067644, c+-16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(j)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	f = j - B
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	n = base.B2i32(F == 47)
	o = g - n
	if uint32(o) < 5 {
		goto c
	}
	h = d + 16 + n
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if G^1634234414|(H^114) != 0 {
		goto c
	}
	if o == 5 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if p == 92 {
		goto d
	}
	if p != 47 {
		goto c
	}
d:
	I = *(*int32)(unsafe.Add(a, _consts[24]))
	q = 0
	J = Fn10008(m, I, q, 8396595, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
e:
	C = *(*int32)(unsafe.Add(a, _consts[24]))
	l = 0
	D = Fn10008(m, C, l, 8490653, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	r = 16
	N = m.G0
	e = N - r
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	w = 1000000000
	O = Fn27780(m, 0, w, e+8)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ah = base.I64_div_u_s(ag, w)
	m.G0 = e + 16
	i = Fn4891(m, L, d+r, g, 8994876, 2, c+-4, base.I32_wrap_i64(ah))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if u != W {
		goto g
	}
h:
	Fn4821(m, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = Fn4823(m, Y, c+-4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	ab = *(*int32)(unsafe.Add(a, _consts[25]))
	ac = Fn10008(m, ab, 0, 8580673, c+-32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9443(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	U = Fn10008(m, s, 0, 8909598, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Q = Fn10008(m, s, 0, 8575845, c+-48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9443(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	goto h
}
func Fn5332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, c, b, y, o, z, A, B, C, j, k, D, E, p, F, q int32
	var r, e, G, H, s, I, J, K, l, t, L, N, f, u, d, O int32
	var P, v, Q, R, w, S, T, U, V, h, x, W, X, Y, Z, i int32
	var n int64
	g = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -8
	o = -1
	z = Fn9565(m, y, 8994933, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		i = o
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if j == 0 {
		i = o
		goto d
	}
	k = 9101113
	D = Fn28022(m, k)
	a = m.M
	switch D - 6 {
	case 0:
		goto h
	case 1, 2, 4, 6, 9:
		goto i
	case 3:
		r = 34
		goto e
	case 5:
		goto j
	case 7, 10:
		goto k
	case 8:
		goto l
	default:
	}
	e = 2
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5327(m, c+-32, G, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	Fn5445(m, c+-48, j+s+1, 9101113, 5)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn5481(m, c+-48, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(K)))
	t = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if t != 0 {
		goto m
	}
	if s&1 == 0 {
		goto f
	}
n:
	Fn5446(m, c+-48, 9050932, 10)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	i = 0
d:
	m.G0 = b - -64
	return i
a:
	return 0
e:
	e = r
	goto b
j:
	F = Fn28023(m, k, 9108259, 11)
	a = m.M
	if F != 0 {
		goto o
	}
	q = 31
p:
	r = q
	goto e
i:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e = 16
	goto b
k:
	e = 18
	goto b
h:
	E = Fn28023(m, k, 9115919, 6)
	a = m.M
	if E != 0 {
		goto q
	}
	p = 30
r:
	e = p
	goto b
q:
	p = 66
	goto r
o:
	q = 16
	goto p
m:
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f = N
	u = t
	d = g
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	switch O {
	case 0:
		h = d
		goto c
	default:
		v = f
	case 10:
		goto t
	}
u:
	Fn5487(m, c+-48, v, l1, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l4 == 0 {
		goto g
	}
	if d == 0 {
		goto g
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	if d == R {
		h = d
		goto c
	}
	w = 0
	Fn8929(m, w, 2, 9288122, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = -1
	goto d
v:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if W&1 != 0 {
		goto n
	}
	goto f
c:
	x = u - 1
	if x != 0 {
		f = f + (L<<1&8 ^ 24)
		u = x
		d = h
		goto s
	}
	goto v
t:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	v = P + 8
	goto u
g:
	if l4 == 0 {
		h = d
		goto c
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	h = V
	goto c
}
func Fn5663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5354(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5934(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5685(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5375(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5376(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5355(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5934(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5698(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5345(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5707(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5378(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5954(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4229
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5383(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5936(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4236
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5379(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5726(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5380(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5954(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4229
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5358(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5730(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5359(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5936(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4236
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5362(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5937(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4228
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5742(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5385(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5399(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5749(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5356(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5751(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5357(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5763(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5421(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5764(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5373(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5765(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5367(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5782(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5369(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5954(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4229
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5371(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5937(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4228
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5365(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5937(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4228
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5315(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5792(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5337(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a5, c, a6, k, a7, a8, a9, ba, d, bb, bc, bd, be, g, b, C int32
	var s, bf, ac, h, ad, e, bg, ae, af, t, ag, D, E, bh, bi, ah int32
	var u, ai, bj, F, aj, ak, al, am, G, bk, an, bl, ao, v, ap, H int32
	var I, bm, bn, aq, w, ar, bo, J, as, at, au, av, K, bp, aw, bq int32
	var ax, ay, L, az, N, O, br, aA, x, aB, aC, P, bs, bt, Q, aD int32
	var aE, R, bu, aF, bv, f, aG, aH, bw, aI, bx, by, bz, l, n, bA int32
	var bB, bC, aJ, bD, aK, bE, aL, aM, y, bF, bG, aN, S, i, o, T int32
	var aO, bH, bI, bJ, aP, bK, aQ, bL, aR, aS, z, bM, bN, aT, U, j int32
	var bO, bP, bQ, aU, aV, bR, V, W, aW, X, bS, aX, Y, aY, Z, p int32
	var q, aa, bT, bU, aZ, a0, a1, A, B, bV, bW, bX, a2, a3, ab, bY int32
	var bZ, b0, a4, b1, r int32
	a5 = m.G0
	c = a5 - 16
	m.G0 = c
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch a6 - 4 {
	case 0, 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
c:
	a4 = 0
	Fn8929(m, a4, 2, 8414611, a4)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	r = 65535
d:
	m.G0 = c + 16
	return base.I32_extend16_s(r)
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bA&4 != 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+(bE|n)<<2)))
	if aL == -1 {
		S = n
		goto f
	}
	aM = aL
w:
	y = aM + aK
	bF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bF != n {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if bG != 0 {
		goto l
	}
	i = y
m:
	if i == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = 1
	aO = 0
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bH&4 != 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+(bL|T)<<2)))
	if aR == -1 {
		U = aO
		goto g
	}
	aS = aR
y:
	z = aS + aQ
	bM = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bM != T {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if bN != 0 {
		goto n
	}
	j = z
o:
	if j == 0 {
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bO != 6 {
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bP != 4 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = 16
	aV = bQ + aU
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	V = l0 + aU
	W = 0
z:
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if aW == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(aW)))
	if X == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if bS != bR {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	if aY == Y {
		A = aV
		B = Y
		goto i
	}
	Z = aX + 17
	p = aV
	q = aY
A:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aa == 0 {
		goto B
	}
	if q == aa {
		goto p
	}
	bT = Fn27873(m, q)
	a = m.M
	bU = Fn27873(m, aa)
	a = m.M
	if bT == bU {
		goto p
	}
	A = p
	B = q
i:
	bV = Fn27873(m, B)
	a = m.M
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bX = Fn27873(m, bW)
	a = m.M
	if bV-bX == 0 {
		a3 = W
		goto C
	}
h:
	a2 = W + 1
	if a2 != 16384 {
		V = V + 4
		W = a2
		goto z
	}
	a3 = 65535
C:
	ab = base.I32_extend16_s(a3)
	if 0 <= ab {
		r = ab
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 16
	Fn8929(m, 0, 2, 8953731, c)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	r = ab
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 16
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = Fn5478(m, bc, c+8, c+12)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = 0
	if b <= C {
		h = C
		goto q
	}
	s = C
D:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g+s))))
	if bf == 123 {
		h = s
		goto q
	}
	ac = s + 1
	if b != ac {
		s = ac
		goto D
	}
E:
	if b <= 0 {
		goto F
	}
	af = 0
	if b != 1 {
		goto G
	}
	am = g
	G = af
H:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = 8
	bl = int32(*(*uint16)(unsafe.Add(a, uint32((bk^int32(uint32(G&65280)>>(uint(an)%32)))<<1)+uint32(_consts[26]))))
	f = bl ^ G<<(uint(an)%32)
a:
	aG = f & 16383
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aH&64 != 0 {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = bw - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto k
	}
	if aH&128 != 0 {
		goto I
	}
	Fn9443(m, d)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
k:
	if bd == 0 {
		r = aG
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn9443(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	r = aG
	goto d
s:
	a9 = Fn11655(m, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	d = a9
	goto j
t:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a7&64 != 0 {
		d = k
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a8 + 1
	d = k
	goto j
b:
	return 0
J:
	if e <= 0 {
		goto K
	}
	ax = g + h
	ay = 0
	if e != 1 {
		goto L
	}
	aE = ax
	R = ay
M:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+1)))
	aF = 8
	bv = int32(*(*uint16)(unsafe.Add(a, uint32((bu^int32(uint32(R&65280)>>(uint(aF)%32)))<<1)+uint32(_consts[26]))))
	f = bv ^ R<<(uint(aF)%32)
	goto a
e:
	if b <= 0 {
		goto N
	}
	ao = 0
	if b != 1 {
		goto O
	}
	av = g
	K = ao
P:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aw = 8
	bq = int32(*(*uint16)(unsafe.Add(a, uint32((bp^int32(uint32(K&65280)>>(uint(aw)%32)))<<1)+uint32(_consts[26]))))
	f = bq ^ K<<(uint(aw)%32)
	goto a
Q:
	if h^-1+b == e {
		goto e
	}
	if e != 0 {
		goto J
	}
	goto e
q:
	if b == h {
		goto E
	}
	ad = h + 1
	if b <= ad {
		goto e
	}
	e = 0
R:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e+(g+ad)))))
	if bg == 125 {
		goto Q
	}
	ae = e + 1
	if h^-1+b != ae {
		e = ae
		goto R
	}
	goto e
F:
	f = 0
	goto a
G:
	t = g
	ag = b & 2147483646
	D = af
S:
	E = 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(t+E))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ah = 65280
	u = 8
	ai = int32(*(*uint16)(unsafe.Add(a, uint32((bi^int32(uint32(D&ah)>>(uint(u)%32)))<<(uint(E)%32))+uint32(_consts[26]))))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32((bh^int32(uint32((ai^D<<(uint(u)%32))&ah)>>(uint(u)%32)))<<(uint(E)%32))+uint32(_consts[26]))))
	F = bj ^ ai<<(uint(u)%32)
	aj = 2
	ak = t + aj
	al = ag - aj
	if al != 0 {
		t = ak
		ag = al
		D = F
		goto S
	}
	if b&1 == 0 {
		f = F
		goto a
	}
	am = ak
	G = F
	goto H
N:
	f = 0
	goto a
O:
	v = g
	ap = b & 2147483646
	H = ao
T:
	I = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(v+I))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aq = 65280
	w = 8
	ar = int32(*(*uint16)(unsafe.Add(a, uint32((bn^int32(uint32(H&aq)>>(uint(w)%32)))<<(uint(I)%32))+uint32(_consts[26]))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32((bm^int32(uint32((ar^H<<(uint(w)%32))&aq)>>(uint(w)%32)))<<(uint(I)%32))+uint32(_consts[26]))))
	J = bo ^ ar<<(uint(w)%32)
	as = 2
	at = v + as
	au = ap - as
	if au != 0 {
		v = at
		ap = au
		H = J
		goto T
	}
	if b&1 == 0 {
		f = J
		goto a
	}
	av = at
	K = J
	goto P
K:
	f = 0
	goto a
L:
	L = ax
	az = e & 2147483646
	N = ay
U:
	O = 1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(L+O))))
	aA = 65280
	x = 8
	aB = int32(*(*uint16)(unsafe.Add(a, uint32((br^int32(uint32(N&aA)>>(uint(x)%32)))<<(uint(O)%32))+uint32(_consts[26]))))
	aC = 2
	P = L + aC
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((aB^N<<(uint(x)%32))&aA)>>(uint(x)%32))^bs)<<(uint(O)%32))+uint32(_consts[26]))))
	Q = bt ^ aB<<(uint(x)%32)
	aD = az - aC
	if aD != 0 {
		L = P
		az = aD
		N = Q
		goto U
	}
	if e&1 == 0 {
		f = Q
		goto a
	}
	aE = P
	R = Q
	goto M
I:
	Fn28045(m, d)
	a = m.M
	goto k
f:
	i = S
	goto m
v:
	bB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(n) < uint32(bB) {
		goto V
	}
W:
	i = 0
	goto m
V:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aJ = bC + 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if bD != 0 {
		S = aJ
		goto f
	}
	goto W
X:
	S = n
	goto f
l:
	aN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aN != -1 {
		aM = aN
		goto w
	}
	goto X
g:
	j = U
	goto o
x:
	bI = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(T) < uint32(bI) {
		goto Y
	}
Z:
	j = 0
	goto o
Y:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aP = bJ + 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if bK != 0 {
		U = aP
		goto g
	}
	goto Z
aa:
	U = aO
	goto g
n:
	aT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aT != -1 {
		aS = aT
		goto y
	}
	goto aa
r:
	A = a0
	B = Y
	goto i
B:
	A = p
	B = q
	goto i
p:
	aZ = 1
	a0 = p + aZ
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if a1 != 0 {
		Z = Z + aZ
		p = a0
		q = a1
		goto A
	}
	goto r
	goto r
}
func Fn5864(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5388(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5873(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5396(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5879(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5425(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5431(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5892(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5413(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5893(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5405(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5933(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4243
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5894(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5415(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5970(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4261
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5347(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5897(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5417(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5898(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5418(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5975(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4262
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5904(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5412(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5969(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4265
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5905(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5419(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5909(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5404(m, l0, p, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5954(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4229
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn6045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, w, x, y, b, z, A, B, C, c, h, D, j, d, E, F int32
	var k, l, G, H, I, i, n, e, o, J, K, p, q, L, f, N int32
	var O, r, P, Q, R, s, t, g, S, T, u int32
	_, _, _ = B, H, Q
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x-32)))
	b = *(*int32)(unsafe.Add(a, uint32(y)+192))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if z&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[27]))
	Q = Fn9574(m, l1, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(s-16))) = b
	*(*int64)(unsafe.Add(a, uint32(s-12))) = 4294967296
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = g
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if S&64 != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
	u = 262
f:
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = u
	return
b:
	Fn9528(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
c:
	A = *(*int32)(unsafe.Add(a, _consts[27]))
	B = Fn9574(m, l1, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = b - 48
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(c-16))) = b
	*(*int64)(unsafe.Add(a, uint32(c-12))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(c-32))) = h
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = k
	return
g:
	k = 6
	goto h
d:
	G = *(*int32)(unsafe.Add(a, _consts[28]))
	H = Fn9574(m, l1, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(i-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(i-16))) = b
	*(*int32)(unsafe.Add(a, uint32(i-12))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = e
	o = 6
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if J&64 != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
	p = 262
j:
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = f
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if N&64 != 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	r = 262
l:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = r
	return
i:
	p = o
	goto j
k:
	r = o
	goto l
e:
	u = 6
	goto f
}
func Fn6111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, c, w, x, h, j, k, y, z, l, A, n, B, o, C, D int32
	var p, E, F, i, G, H, b, d, I, J, K, e, L, N, f, O int32
	var q, r, s, t, P, Q, R, g, S, u int32
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if j == 0 {
		goto f
	}
	n = h + 32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	switch B {
	case 0:
		goto g
	default:
		p = n
	case 10:
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn6112(m, c+8, E, j, 9357320)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[31]))
	g = R
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if S&64 != 0 {
		goto k
	}
	u = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
b:
	m.G0 = c + 16
	return
e:
	Fn9528(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	return
f:
	k = *(*int32)(unsafe.Add(a, _consts[29]))
	if k != 0 {
		goto m
	}
n:
	l = 0
	Fn11878(m, l, 8491231, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	z = *(*int32)(unsafe.Add(a, _consts[30]))
	if y == z {
		goto b
	}
	goto n
h:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	p = D + 8
	goto i
g:
	o = 0
	Fn11878(m, o, 8656979, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(i+G)+16)) = uint8(H)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(I) <= uint32(d) {
		goto o
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if J&64 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K != 1 {
		goto d
	}
	e = Fn9495(m, b, 1, d, 24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N & -513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = e
	goto c
o:
	g = b
	goto c
d:
	f = Fn9490(m, d&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(q) {
		goto p
	}
	r = q
q:
	s = r + 1
	if s != 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if P&64 == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = f
	goto c
p:
	r = d
	goto q
r:
	t = 16
	base.MemoryCopy(m, f+t, b+t, s)
	goto s
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q - 1
	goto u
k:
	u = 6
	goto l
}
func Fn6244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, l, n, E, F, o, G, f, H, I, J, c int32
	var K, g, L, N, p, h, q, r, O, i, s, t, P, e, d, Q int32
	var j, k, u, v, w, x, R, S, y, T, U, z, V int32
	_ = R
	A = m.G0
	b = A - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if l == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if f == 0 {
		goto e
	}
	H = Fn11261(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J == 0 {
		goto b
	}
	c = f
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	g = (K - 1) & 255
	if 2 < uint32(g) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[32])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))))
	p = L
	h = N
h:
	q = c + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		goto i
	}
	i = h
j:
	s = c + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		goto k
	}
	e = i
l:
	d = Fn9490(m, e&-8+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	if k != 0 {
		goto m
	}
	u = 9357320
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if k != 0 {
		goto o
	}
	v = 9357320
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if j != 0 {
		goto q
	}
	w = 9357320
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if j != 0 {
		goto s
	}
	x = 9357320
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	R = Fn9116(m, d+16, e+1, 8558669, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	T = Fn28022(m, y)
	a = m.M
	Fn9581(m, l1, y, T, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = c + 16
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if V != 0 {
		c = z
		goto f
	}
b:
	m.G0 = b + 32
	return
c:
	Fn9528(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[29]))
	if n != 0 {
		goto u
	}
v:
	o = 0
	Fn11878(m, o, 8491231, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
u:
	E = *(*int32)(unsafe.Add(a, uint32(n)+16))
	F = *(*int32)(unsafe.Add(a, _consts[30]))
	if E == F {
		goto b
	}
	goto v
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
g:
	p = 8593832
	h = 5
	goto h
i:
	O = Fn28022(m, r)
	a = m.M
	i = O + h + 1
	goto j
k:
	P = Fn28022(m, t)
	a = m.M
	e = P + i + 1
	goto l
m:
	u = k
	goto n
o:
	v = 9300121
	goto p
q:
	w = j
	goto r
s:
	x = 9300121
	goto t
}
func Fn6516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, k, z, e int32
	var a8, A, B, C, D, a9, l, f, ba, c, E, bb, F, bc, G, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, H, n, I, J, K, L, N int32
	var o, p, q, O, P, Q, R, S, T, U, V, g, W, X, h, Y int32
	var Z, i, aa, ab, j, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, r, s, az, aA int32
	var aB, aC, aD, aE, aF, aG, t, u, aH, aI, aJ, aK, aL, aM, aN, v int32
	var w, aO, aP, aQ, aR, aS, aT, x, y, aU, aV, bn, bo, aW, bp, bq int32
	var br, bs, bt, bu int32
	var bv int64
	_ = br
	d = m.G0
	b = d + -64
	m.G0 = b
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	aY = Fn9565(m, aX, 8509706, d+-48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == -1 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a2 != 24 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a5 != 32 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = k&-8 + 24
	if uint32(z) < uint32(k) {
		goto g
	}
	e = Fn9490(m, z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	A = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	B = 16
	C = e + B
	D = C + k
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(A)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ba = m.G0
	c = ba - 32
	m.G0 = c
	E = 12
	bb = *(*int32)(unsafe.Add(a, uint32(l+E)))
	F = 8
	bc = *(*int32)(unsafe.Add(a, uint32(l+F)))
	G = 4
	bd = *(*int32)(unsafe.Add(a, uint32(l+G)))
	be = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(f+24)))
	bg = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(f+B)))
	bi = *(*int32)(unsafe.Add(a, uint32(f+E)))
	bj = *(*int32)(unsafe.Add(a, uint32(f+F)))
	bk = *(*int32)(unsafe.Add(a, uint32(f+G)))
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	H = bl
	n = bm
	I = 857760878
	J = 1634760805
	K = 2036477234
	L = bb
	N = bd
	o = bi
	p = bj
	q = bk
	O = be
	P = bf
	Q = bh
	R = 1797285236
	S = bc
	T = bg
	U = 10
h:
	V = n + J
	g = 16
	W = base.I32_rotl(H^V, g)
	X = W + Q
	h = 12
	Y = base.I32_rotl(X^n, h)
	Z = Y + V
	i = 8
	aa = base.I32_rotl(Z^W, i)
	ab = aa + X
	j = 7
	ac = base.I32_rotl(ab^Y, j)
	ad = o + R
	ae = base.I32_rotl(L^ad, g)
	af = ae + O
	ag = base.I32_rotl(af^o, h)
	ah = ag + ad
	ai = ac + ah
	aj = K + p
	ak = base.I32_rotl(S^aj, g)
	al = ak + P
	am = base.I32_rotl(al^p, h)
	an = am + aj
	ao = base.I32_rotl(an^ak, i)
	ap = base.I32_rotl(ai^ao, g)
	aq = I + q
	ar = base.I32_rotl(N^aq, g)
	as = ar + T
	at = base.I32_rotl(as^q, h)
	au = at + aq
	av = base.I32_rotl(au^ar, i)
	aw = av + as
	ax = ap + aw
	ay = base.I32_rotl(ax^ac, h)
	r = ay + ai
	s = base.I32_rotl(r^ap, i)
	az = s + ax
	aA = base.I32_rotl(ae^ah, i)
	aB = aA + af
	aC = base.I32_rotl(aB^ag, j)
	aD = aC + an
	aE = base.I32_rotl(aD^av, g)
	aF = aE + ab
	aG = base.I32_rotl(aF^aC, h)
	t = aG + aD
	u = base.I32_rotl(t^aE, i)
	aH = u + aF
	aI = al + ao
	aJ = base.I32_rotl(aI^am, j)
	aK = aJ + au
	aL = base.I32_rotl(aK^aa, g)
	aM = aL + aB
	aN = base.I32_rotl(aM^aJ, h)
	v = aN + aK
	w = base.I32_rotl(v^aL, i)
	aO = w + aM
	aP = base.I32_rotl(at^aw, j)
	aQ = aP + Z
	aR = base.I32_rotl(aQ^aA, g)
	aS = aR + aI
	aT = base.I32_rotl(aS^aP, h)
	x = aT + aQ
	y = base.I32_rotl(x^aR, i)
	aU = y + aS
	aV = U - 1
	if aV != 0 {
		H = w
		n = base.I32_rotl(az^ay, j)
		I = v
		J = x
		K = t
		L = y
		N = u
		o = base.I32_rotl(aH^aG, j)
		p = base.I32_rotl(aO^aN, j)
		q = base.I32_rotl(aU^aT, j)
		O = aO
		P = aU
		Q = aH
		R = r
		S = s
		T = az
		U = aV
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(c+28))) = y
	*(*int32)(unsafe.Add(a, uint32(c+24))) = s
	*(*int32)(unsafe.Add(a, uint32(c+20))) = u
	*(*int32)(unsafe.Add(a, uint32(c+16))) = w
	*(*int32)(unsafe.Add(a, uint32(c+12))) = r
	*(*int32)(unsafe.Add(a, uint32(c+8))) = t
	*(*int32)(unsafe.Add(a, uint32(c+4))) = v
	bn = Fn27516(m, C, a9, bv, l+16, 0, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.G0 = c + 32
	if bn != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bt)
b:
	m.G0 = b - -64
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn11874(m, 1, 9232184, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	a0 = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn6481(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
e:
	a3 = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn9541(m, a3, 2, 8749896, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
f:
	a6 = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn9541(m, a6, 3, 8748254, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
i:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aW&64 != 0 {
		goto c
	}
	if aW&128 != 0 {
		goto j
	}
	Fn9443(m, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
c:
	bq = *(*int32)(unsafe.Add(a, _consts[34]))
	br = Fn9987(m, bq, 8591181, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
j:
	Fn28045(m, e)
	a = m.M
	goto c
}
func Fn6519(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, h, i, j, k, l, n, o, p, q, e, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, f, E, F, G, d, H, g int32
	var I, J, K, L, N, O, P, Q, R, S int32
	var T, U int64
	_ = P
	c = m.G0
	b = c + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	i = Fn9565(m, h, 8711172, c+-32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n <= 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if e <= 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch u + 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		f = e
	}
h:
	if uint32(f) <= 8191 {
		goto i
	}
	d = Fn9474(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 545460846592
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	U = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = Fn27475(m, g, I, T, U, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto j
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+143)) = uint8(R)
	S = Fn28022(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
b:
	m.G0 = b - -64
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn6481(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	Fn9538(m, 2, 9213396, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn6481(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	Fn9538(m, 3, 9213396, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn6481(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	Fn11872(m, 2, 8878012, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = D
	goto h
f:
	Fn9538(m, 1, 8541982, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn6481(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	Fn9538(m, 2, 8956932, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn6481(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	Fn9538(m, 3, 8956932, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn6481(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	Fn9443(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[34]))
	P = Fn9987(m, O, 8591181, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, q, r, s, t, u, g, v, h, w, i, x, y int32
	var z, j, k, A, B, C, l, n, D, o, E, F, G, H, I, f int32
	var J, K, L, p, N int32
	d = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*int8)(unsafe.Add(a, uint32(e-4059))))
	r = int32(*(*int8)(unsafe.Add(a, uint32(e-4060))))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(c+-44))) = c + -24
	*(*int32)(unsafe.Add(a, uint32(c+-40))) = c + -28
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -8
	t = Fn9565(m, s, 9040094, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	g = e - 4128
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if i != 0 {
		goto d
	}
	j = r
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k != 0 {
		goto f
	}
	l = q
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if n == 0 {
		goto h
	}
	H = Fn7442(m, n, 4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
i:
	if f == -500 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = Fn7444(m, J, K, j, l, f, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
b:
	m.G0 = b - -64
	return
a:
	return
c:
	h = 0
	Fn11878(m, h, 8895340, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 1 {
		z = int32(*(*int8)(unsafe.Add(a, uint32(i))))
		j = z
		goto e
	}
	Fn9538(m, 2, 8602337, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 1 {
		C = int32(*(*int8)(unsafe.Add(a, uint32(k))))
		l = C
		goto g
	}
	Fn9538(m, 3, 8602337, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e-4052))))
	if D == 1 {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(e-4056)))
	f = G
	goto i
k:
	o = 0
	Fn8929(m, o, 8192, 9255654, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[29]))
	if F != 0 {
		goto b
	}
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6895(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, j, k, l, z, A, e, n, B, C, D, h, E, o, f int32
	var F, p, g, G, H, I, J, q, i, b, c, r, K, L, s, t int32
	var u, v, N, O, w, d, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto b
	}
	j = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(k) < uint32(l+j) {
		goto c
	}
	h = l
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = E | 2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	if h == 0 {
		goto e
	}
	f = h
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 1
	g = int32(uint32(f-p) >> (uint(p) % 32))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F+g*G, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= I {
		r = f
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = q + i*g
	c = q + f*i
	if i == 32 {
		goto h
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = V
i:
	if g != 0 {
		f = g
		goto f
	}
	r = 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = r
	t = L
	u = K + 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	v = t & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	N = *(*int32)(unsafe.Add(a, _consts[29]))
	if N != 0 {
		goto k
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = O + w*s
	if w == 32 {
		goto m
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ab
n:
	P = m.G0
	m.G0 = P + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = A * k
	n = Fn9495(m, z, 2, e, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if e != 0 {
		goto o
	}
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C << 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = D
	goto d
a:
	return
o:
	base.MemoryFill(m, n+e, int32(0), e)
	goto p
e:
	s = 0
	t = o
	u = j
	goto j
h:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v | 1
	goto l
m:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = Z
	goto n
}
func Fn7221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, L, d, w, x, N, j, y, O, k, P, z, A, Q, R, l int32
	var n, o, p, S, T, B, U, V, W, X, Y, q, C, Z, c, D int32
	var E, i, aa, ab, ac, F, g, G, H, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, e, am, r, an, ao, ap, I, aq, b, ar, f, s, as, t int32
	var at, J, au, u, v, K int32
	h = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto i
	}
	j = l0 + 48
	y = 9
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O != 7 {
		goto j
	}
	if w == 1 {
		goto d
	}
	k = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto k
	}
	A = 2
	Q = Fn9553(m, k, d+12, A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto l
	}
	l = k
	n = A
	o = y
	p = 0
e:
	Fn9530(m, o, n, 0, p, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
d:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	X = Fn11264(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if C == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c = Z
	D = 0
	E = C
	i = h
m:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aa&4 != 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = ac
	g = ab
	G = i
	H = c + 24
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ad != 0 {
		goto p
	}
q:
	K = E - 1
	if K != 0 {
		c = H
		D = g
		E = K
		i = G
		goto m
	}
	goto b
f:
	if uint32(B) < 2 {
		goto d
	}
	Fn9538(m, 2, 9060692, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
l:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = T
	goto f
i:
	x = 1
	Fn9529(m, x, 2)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		l = h
		n = h
		o = x
		p = 0
		goto e
	}
a:
	return
j:
	l = j
	n = 1
	o = y
	p = 6
	goto e
k:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	B = z
	goto f
n:
	F = i
	g = D
	G = i + 1
	H = c + 16
	goto o
p:
	if g == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah == 1 {
		goto s
	}
	ak = Fn11712(m, g, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = ak
t:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn11293(m, am, e, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ao&64 != 0 {
		b = r
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	I = ap - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		b = r
		goto c
	}
	Fn9443(m, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	b = r
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ar == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if as != 10 {
		goto u
	}
	if s != 1 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if J&65280 == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	u = au
	v = t
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = u + 1
g:
	goto q
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = Fn11307(m, ae, F, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = af
	goto c
s:
	ai = Fn11713(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = ai
	goto t
u:
	u = s
	v = f
	goto h
v:
	u = s
	v = f
	goto h
}
func Fn7422(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, H, b, p, I, q, J, K, g, L, N, O, P, r, s, t int32
	var u, h, v, Q, R, w, x, S, i, c, j, y, z, A, T, U int32
	var B, C, D, k, l, n, o, V, E, W, d, F, e, X, G, Y int32
	var Z int32
	f = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p&-2 != 2 {
		goto i
	}
	q = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 9 {
		goto j
	}
k:
	r = 1
	s = *(*int32)(unsafe.Add(a, _consts[29]))
	if s != 0 {
		goto l
	}
	t = 9
m:
	if s != 0 {
		goto n
	}
	u = 14
o:
	k = t
	l = q
	n = u
	o = r
d:
	Fn9530(m, k, o, 0, n, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
p:
	Fn9213(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	G = Fn9245(m, v, i+16, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn9216(m, v)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if G < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
c:
	if e != 0 {
		goto p
	}
	goto e
f:
	if d <= 0 {
		goto e
	}
	if uint32(d) < uint32(c) {
		goto r
	}
	F = c
s:
	e = F
	goto c
t:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = W
	goto f
u:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	d = E
	goto f
i:
	Fn9529(m, 2, 3)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		k = 1
		l = f
		n = 0
		o = f
		goto d
	}
a:
	return
g:
	h = l0 - -64
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 6 {
		goto v
	}
	w = 2
	x = Fn9547(m, h, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x != 0 {
		i = x
		goto h
	}
	B = h
	C = 4
	D = w
w:
	k = 9
	l = B
	n = C
	o = D
	goto d
j:
	K = *(*int32)(unsafe.Add(a, _consts[35]))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if K == L {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[36]))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if N == O {
		goto g
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto k
l:
	t = r
	goto m
n:
	u = 0
	goto o
h:
	c = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if p == 2 {
		e = c
		goto c
	}
	j = l0 + 80
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if y == 4 {
		goto u
	}
	z = 1
	if y == z {
		goto x
	}
	A = 3
	T = Fn9553(m, j, b+12, A)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto t
	}
	B = j
	C = z
	D = A
	goto w
v:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	i = R
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	e = c
	goto c
r:
	F = d
	goto s
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn7449(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, ac, b, F, ad, h, ae, G, H, af, I, ag, i, J, K, ah int32
	var L, N, j, ai, O, P, aj, Q, ak, k, R, al, S, T, u, am int32
	var an, U, ao, ap, l, n, o, v, w, x, y, aq, ar, as, z, A int32
	var p, c, at, d, V, q, B, r, C, W, X, e, s, au, Y, D int32
	var E, av, t, Z, aw, aa, ax, f, ab int32
	g = 0
	ac = m.G0
	b = ac - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F&-2 != 2 {
		goto m
	}
	h = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae != 6 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I != 0 {
		i = I
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, 12))
	L = 0
	N = ag
o:
	j = l0 - -64
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ai != 6 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q != 0 {
		k = Q
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, 12))
	S = ak
	T = 0
q:
	if F == 2 {
		goto c
	}
	u = l0 + 80
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if am == 4 {
		goto r
	}
	U = 3
	ao = Fn9553(m, u, b+28, U)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto c
	}
	l = u
	n = 0
	o = U
d:
	v = l
	w = n
	x = o
	y = 9
h:
	Fn9530(m, y, x, 0, w, v)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return
c:
	if 4096 <= uint32(S) {
		goto s
	}
	if 4096 <= uint32(N) {
		goto t
	}
	z = 16
	A = L + z
	p = T + z
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	at = m.G0
	d = at - z
	m.G0 = d
	V = c & 8
	if c&1 != 0 {
		goto u
	}
	if V == 0 {
		goto i
	}
	t = 0
v:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p+t))))
	if Z != 47 {
		goto w
	}
	aw = Fn27942(m, A, -1, p, t, c)
	a = m.M
	if aw != 0 {
		goto j
	}
	f = 0
b:
	m.G0 = d + 16
	if f != 0 {
		goto x
	}
	ab = 3
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	goto e
m:
	Fn9529(m, 2, 3)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		v = g
		w = g
		x = g
		y = 1
		goto h
	}
a:
	return
f:
	J = 16
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ah = Fn28022(m, i+J)
	a = m.M
	if K == ah {
		L = i
		N = K
		goto o
	}
	l = h
	n = J
	o = 1
	goto d
n:
	G = 1
	H = Fn9547(m, h, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if H != 0 {
		i = H
		goto f
	}
	l = h
	n = 16
	o = G
	goto d
g:
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = Fn28022(m, k+16)
	a = m.M
	if R == al {
		S = R
		T = k
		goto q
	}
	v = j
	w = 16
	x = 2
	y = 9
	goto h
p:
	O = 2
	P = Fn9547(m, j, O)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if P == 0 {
		l = j
		n = 16
		o = O
		goto d
	}
	k = P
	goto g
r:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4096
	Fn8929(m, 0, 2, 8518394, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4096
	Fn8929(m, 0, 2, 8518334, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
u:
	q = A
	B = p
z:
	r = 0
A:
	C = B + r
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if W != 0 {
		goto B
	}
	X = 0
C:
	if X != 0 {
		goto D
	}
	e = q
E:
	s = Fn27941(m, e, -1, d+12, c)
	a = m.M
	if s == 0 {
		goto k
	}
	if s == 47 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = e + au
	goto E
B:
	X = base.B2i32(W != 47)
	goto C
D:
	r = r + 1
	goto A
F:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if s == Y {
		goto l
	}
	D = 0
	if base.B2i32(V == D)|base.B2i32(Y == D) == D {
		goto l
	}
	f = 1
	goto b
k:
	goto F
l:
	E = Fn27942(m, q, e-q, B, r, c)
	a = m.M
	if s == 0 {
		f = E
		goto b
	}
	if E != 0 {
		f = E
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = e + av
	B = C + 1
	goto z
i:
	aa = -1
	ax = Fn27942(m, A, aa, p, aa, c)
	a = m.M
	f = ax
	goto b
j:
	t = t + 1
	goto v
w:
	if Z == 0 {
		goto i
	}
	goto j
x:
	ab = 2
	goto y
}
func Fn7634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r, s, t, d, u, v, w int32
	var x, y, z, e, A, B, C, D, E, F, f, G, H, I, J, K int32
	var L, g, N, O, P, Q, R, S, h, T, U, V, W, X, Y, i int32
	var Z, aa, ab, ac, ad int32
	_, _, _, _, _, _, _ = r, x, D, J, Q, W, ac
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn11261(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if l0&1 != 0 {
		goto c
	}
d:
	if l0&2 != 0 {
		goto e
	}
f:
	if l0&4 != 0 {
		goto g
	}
h:
	if l0&8 != 0 {
		goto i
	}
j:
	if l0&16 != 0 {
		goto k
	}
l:
	if l0&32 != 0 {
		goto m
	}
n:
	if l0&64 != 0 {
		goto o
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[37]))
	c = Fn9978(m, n, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn11308(m, q, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	d = Fn9978(m, t, 2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Fn11308(m, w, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	z = *(*int32)(unsafe.Add(a, _consts[37]))
	e = Fn9978(m, z, 3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = Fn11308(m, C, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	F = *(*int32)(unsafe.Add(a, _consts[37]))
	f = Fn9978(m, F, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = Fn11308(m, I, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
k:
	L = *(*int32)(unsafe.Add(a, _consts[37]))
	g = Fn9978(m, L, 5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = Fn11308(m, P, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto l
m:
	S = *(*int32)(unsafe.Add(a, _consts[37]))
	h = Fn9978(m, S, 6)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = Fn11308(m, V, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	Y = *(*int32)(unsafe.Add(a, _consts[37]))
	i = Fn9978(m, Y, 7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = Fn11308(m, ab, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7844(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, g, y, k, z, A, B, o, C, p, D, E, h, c, l int32
	var i, q, j, d, r, n, s, t, u, F, e, G, H, I, J, f int32
	var K, v, w, L int32
	x = m.G0
	b = x - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 6 {
		h = l1
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if k&65280 != 0 {
		goto g
	}
	o = k
h:
	if o&255 == 6 {
		goto i
	}
	p = Fn9559(m, b, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p != 0 {
		h = b
		c = p
		goto b
	}
	Fn9535(m, 1, 4, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	w = b
j:
	Fn11805(m, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
k:
	m.G0 = b + 16
	return
b:
	l = c + 16
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = l + i
	if i != 0 {
		goto l
	}
	u = l
m:
	if q-u == i {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[31]))
	f = F
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K&64 != 0 {
		goto n
	}
	v = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	if h != b {
		goto k
	}
	w = h
	goto j
g:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	o = B
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	h = b
	c = C
	goto b
a:
	return
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		f = c
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	f = c
	goto c
e:
	if j == 0 {
		goto d
	}
	e = Fn9490(m, d&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if d != 0 {
		goto p
	}
q:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d+16))) = uint8(H)
	f = e
	goto c
l:
	j = 0
	d = i
r:
	r = j + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 32 < uint32(n) {
		goto e
	}
	if n&59 == 9 {
		goto f
	}
	switch n {
	case 0, 10, 11, 12, 32:
		goto f
	default:
		goto e
	}
s:
	u = q
	goto m
f:
	s = 1
	t = d - s
	if t != 0 {
		j = j + s
		d = t
		goto r
	}
	goto s
p:
	base.MemoryCopy(m, e+16, r, d)
	goto q
n:
	v = 6
	goto o
}
func Fn7863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, c, j, V, r, W, X, Y, y, Z, z, A, aa, ab, k, g int32
	var ac, B, ad, ae, af, ag, l, f, d, ah, b, ai, s, C, n, t int32
	var D, E, aj, u, F, ak, G, al, o, am, H, an, I, J, ao, ap int32
	var h, i, v, K, p, w, L, N, aq, x, O, ar, P, as, q, at int32
	var Q, au, R, S, av, aw, e, ax, ay, T, az int32
	U = m.G0
	c = U - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V == 6 {
		k = l1
		g = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	if r&65280 != 0 {
		goto g
	}
	y = r
h:
	if y&255 == 6 {
		goto i
	}
	z = c + 16
	A = Fn9559(m, z, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if A != 0 {
		k = z
		g = A
		goto d
	}
	Fn9535(m, 1, 4, c+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	T = c + 16
j:
	Fn11805(m, T)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
k:
	m.G0 = c + 32
	return
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ac == 4 {
		goto l
	}
	ad = Fn9554(m, l2, c+12, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = ag
n:
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = Fn9490(m, f&-8+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	b = d + 16
	if f != 0 {
		goto o
	}
p:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(ai)
	if l == 1 {
		goto q
	}
	if l <= 0 {
		goto r
	}
	i = f
	v = l - 1
s:
	K = 0
	if i == K {
		goto t
	}
	p = b + i
	w = K
u:
	L = w + (p - 1)
	if uint32(L) < uint32(b) {
		goto v
	}
	N = w - 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aq == 47 {
		w = N
		goto u
	}
	x = N
w:
	O = x + (p - 1)
	if uint32(O) < uint32(b) {
		goto x
	}
	P = x - 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if as != 47 {
		x = P
		goto w
	}
	q = P
y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q+p))))
	if at != 47 {
		goto z
	}
	Q = q - 1
	if uint32(b) <= uint32(p+Q) {
		q = Q
		goto y
	}
	au = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(au)
	e = 1
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	if uint32(i) <= uint32(e) {
		goto e
	}
	if v != 0 {
		i = e
		v = v - 1
		goto s
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
f:
	if k != c+16 {
		goto k
	}
	T = k
	goto j
g:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	y = Y
	goto h
i:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = c + 16
	g = Z
	goto d
a:
	return
l:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	l = B
	goto n
m:
	Fn9535(m, 2, 0, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
o:
	base.MemoryCopy(m, b, g+16, f)
	goto p
r:
	Fn9538(m, 2, 9207156, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
q:
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = 0
	if s == C {
		goto A
	}
	n = b + s
	t = C
B:
	D = t + (n - 1)
	if uint32(D) < uint32(b) {
		goto C
	}
	E = t - 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj == 47 {
		t = E
		goto B
	}
	u = E
D:
	F = u + (n - 1)
	if uint32(F) < uint32(b) {
		goto E
	}
	G = u - 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if al != 47 {
		u = G
		goto D
	}
	o = G
F:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o+n))))
	if am != 47 {
		goto G
	}
	H = o - 1
	if uint32(b) <= uint32(n+H) {
		o = H
		goto F
	}
	an = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(an)
	h = 1
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	goto e
A:
	h = 0
	goto c
C:
	ap = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ap)
	h = 1
	goto c
E:
	ak = 46
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ak)
	h = 1
	goto c
G:
	I = s + o
	J = 1
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(I+b+J))) = uint8(ao)
	h = I + J
	goto c
t:
	e = 0
	goto b
v:
	aw = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aw)
	e = 1
	goto b
x:
	ar = 46
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ar)
	e = 1
	goto b
z:
	R = i + q
	S = 1
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(R+b+S))) = uint8(av)
	e = R + S
	goto b
}
func Fn7882(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, u, K, k, L, N, v, w, O, l, n, P, Q, x, y, R int32
	var z, A, B, C, D, E, S, g, h, T, o, p, i, U, F, c int32
	var b, d, V, G, W, e, f, X, H, Y, I, J, q, r, s, t int32
	var Z int32
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u&-2 != 2 {
		goto f
	}
	k = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto g
	}
	v = 1
	w = Fn9547(m, k, v)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w == 0 {
		I = k
		J = v
		goto d
	}
	l = w
h:
	n = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 6 {
		goto i
	}
	x = 2
	y = Fn9547(m, n, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if y == 0 {
		I = n
		J = x
		goto d
	}
	z = y
j:
	if u == 2 {
		g = 0
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if A == 3 {
		g = 1
		goto b
	}
	B = 2
	if A != B {
		goto k
	}
	g = 0
b:
	h = l + 16
	T = int32(*(*int8)(unsafe.Add(a, uint32(z)+16)))
	o = *(*int32)(unsafe.Add(a, uint32(l)+12))
	p = 0
	if o == p {
		c = p
		goto e
	}
	i = o
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i+(h-1)))))
	if T&255 != U {
		goto m
	}
	c = h + i - 1
e:
	if c == 0 {
		goto n
	}
	b = c - h
	if g != 0 {
		goto o
	}
	e = o - b
	f = Fn9490(m, e&-8+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	H = f + 16
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+H))) = uint8(Y)
	return
c:
	Fn9530(m, t, r, 0, s, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
f:
	Fn9529(m, 2, 3)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		q = j
		r = j
		s = j
		t = 1
		goto c
	}
a:
	return
d:
	q = I
	r = J
	s = 4
	t = 9
	goto c
g:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	l = N
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	z = Q
	goto j
r:
	g = base.B2i32(E != 0)
	goto b
k:
	C = 3
	D = l0 + 80
	E = Fn9550(m, D, C)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if E != 2 {
		goto r
	}
	q = D
	r = C
	s = B
	t = 9
	goto c
m:
	F = i - 1
	if F != 0 {
		i = F
		goto l
	}
	c = p
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
o:
	d = Fn9490(m, b&-8+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	G = d + 16
	if b != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b+G))) = uint8(W)
	return
s:
	base.MemoryCopy(m, G, h, b)
	goto t
p:
	base.MemoryCopy(m, H, c, e)
	goto q
}
func Fn8419(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, l, B, C, D, E, e, n, F, h, o, p int32
	var i, G, j, q, H, I, J, k, K, L, d, N, r, O, s, P int32
	var t, Q, R, f, S, g, T, u, U, v, V, c, w int32
	x = m.G0
	b = x - 96
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	A = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 72
	if z == 8 {
		goto e
	}
	l = 0
f:
	B = Fn9566(m, y, l, 8580682, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == -1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	e = *(*int32)(unsafe.Add(a, uint32(E-8)))
	if e == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if h == 0 {
		goto h
	}
	o = 1
	p = 0
	i = Fn12324(m, h, -1, p)
	a = m.M
	if i == p {
		j = o
		goto d
	}
	if h == i {
		j = o
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = base.B2i32(G&255 != 0)
d:
	q = j
i:
	if q != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = -1
	if e == 0 {
		c = d
		goto a
	}
	if k == 0 {
		c = d
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N == 0 {
		c = d
		goto a
	}
	r = Fn13207(m, e, J, k, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if r < 0 {
		c = d
		goto a
	}
	s = Fn13202(m, e, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if s < 0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	f = R
l:
	if f == 0 {
		c = d
		goto a
	}
	if f == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = S
n:
	if g == 0 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if T != 2 {
		c = d
		goto a
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	v = Fn12653(m, U, u, e+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if v < 0 {
		c = d
		goto a
	}
	c = r + s + v
a:
	if c == -1 {
		goto o
	}
	w = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
c:
	m.G0 = b + 96
	return
e:
	l = l0 + 16
	goto f
b:
	return
g:
	n = 0
	Fn11878(m, n, 8490611, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto c
h:
	q = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8827387
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	Fn9538(m, 3, 8684177, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto c
k:
	f = 0
	goto l
m:
	g = 0
	goto n
o:
	w = 2
	goto p
}
func Fn8425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, y, b, z, A, B, k, C, D, E, F, c, l, G, g, n int32
	var o, h, H, i, p, I, J, q, f, r, s, K, L, N, O, e int32
	var P, t, Q, u, R, v, S, d, w, x int32
	j = 0
	y = m.G0
	b = y - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	B = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 72
	if A == 8 {
		goto e
	}
	k = j
f:
	C = Fn9566(m, z, k, 9288483, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	c = *(*int32)(unsafe.Add(a, uint32(F-8)))
	if c == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if g == 0 {
		goto h
	}
	n = 1
	o = 0
	h = Fn12324(m, g, -1, o)
	a = m.M
	if h == o {
		i = n
		goto d
	}
	if g == h {
		i = n
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = base.B2i32(H&255 != 0)
d:
	p = i
i:
	if p != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto k
	}
	e = -1
	if c == 0 {
		d = e
		goto b
	}
	if f == 0 {
		d = e
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if P == 0 {
		d = e
		goto b
	}
	t = Fn13206(m, c, r, f, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if t < 0 {
		d = e
		goto b
	}
	u = Fn13202(m, c, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if u == -1 {
		d = e
		goto b
	}
	v = Fn13192(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if v == -1 {
		d = e
		goto b
	}
	d = t + u + v
b:
	w = d
l:
	if w == -1 {
		goto m
	}
	x = 3
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
c:
	m.G0 = b + 96
	return
e:
	k = l0 + 16
	goto f
a:
	return
g:
	l = 0
	Fn11878(m, l, 8490611, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
h:
	p = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826148
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	Fn9538(m, 3, 8684177, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
k:
	K = Fn13206(m, c, r, f, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto o
	}
	N = Fn13192(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = N
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
m:
	x = 2
	goto n
}
func Fn9097(m *base.Module) {
	a := m.M
	var e, o, f, b, g, p, h, i, j, q, r, s, t, u, k, v int32
	var w, x, y, z, l, A, B, n, C, D int32
	var c, d int64
	_, _, _, _ = o, q, A, C
	e = 0
	o = 25636416
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(e)
	*(*int32)(unsafe.Add(a, _consts[40])) = 7181
	*(*int32)(unsafe.Add(a, _consts[41])) = 8
	*(*int32)(unsafe.Add(a, _consts[42])) = e
	*(*int64)(unsafe.Add(a, _consts[43])) = 0
	f = 1
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(f)
	c = 0
	*(*int64)(unsafe.Add(a, _consts[45])) = c
	*(*int64)(unsafe.Add(a, _consts[46])) = c
	b = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = b
	*(*int32)(unsafe.Add(a, _consts[48])) = b
	*(*int64)(unsafe.Add(a, _consts[49])) = c
	*(*int32)(unsafe.Add(a, _consts[50])) = 1000
	*(*int32)(unsafe.Add(a, _consts[51])) = b
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(b)
	*(*int64)(unsafe.Add(a, _consts[53])) = c
	*(*uint16)(unsafe.Add(a, _consts[54])) = uint16(b)
	*(*int64)(unsafe.Add(a, _consts[55])) = c
	*(*int32)(unsafe.Add(a, _consts[56])) = b
	g = *(*int32)(unsafe.Add(a, _consts[57]))
	if g != 0 {
		goto d
	}
e:
	h = 0
f:
	d = 0
	*(*int64)(unsafe.Add(a, _consts[58])) = d
	i = 0
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(i)
	*(*int32)(unsafe.Add(a, _consts[60])) = i
	*(*uint8)(unsafe.Add(a, _consts[61])) = uint8(h)
	*(*int64)(unsafe.Add(a, _consts[62])) = d
	*(*int64)(unsafe.Add(a, _consts[63])) = d
	*(*int64)(unsafe.Add(a, _consts[64])) = d
	*(*int64)(unsafe.Add(a, _consts[65])) = d
	j = *(*int32)(unsafe.Add(a, _consts[66]))
	if j != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, _consts[67]))
	if s != 0 {
		goto i
	}
j:
	l = *(*int32)(unsafe.Add(a, _consts[68]))
	if l != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, _consts[69]))
	if n != 0 {
		goto m
	}
c:
	return
d:
	p = Fn28015(m, g, 9126666)
	a = m.M
	if p == 0 {
		h = f
		goto f
	}
	goto e
g:
	q = m.T0[j].(func(*base.Module) int32)(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto h
	}
a:
	return
i:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if t != 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[71]))
	if u == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[57]))
	if k == 0 {
		goto b
	}
	v = Fn28015(m, k, 9020521)
	a = m.M
	if v != 0 {
		goto b
	}
	Fn9095(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
n:
	x = *(*int32)(unsafe.Add(a, _consts[72]))
	y = m.T0[x].(func(*base.Module) int32)(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = y
	goto j
b:
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	goto n
k:
	A = m.T0[l].(func(*base.Module) int32)(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto l
m:
	C = m.T0[n].(func(*base.Module) int32)(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, h, f, n, i, o, j, c, p, q, r, s, t, u, v int32
	var w, k, x, y, z, A, B, C, D, E, F, e, G, H, I, l int32
	var J, g int32
	var K int64
	d = m.G0
	b = d + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Fn9490(m, l2&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	i = f + 16
	if l2 != 0 {
		goto e
	}
f:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+i))) = uint8(o)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j | 128
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	c = Fn9465(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(q)
	K = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	r = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = Fn10041(m, s, c, d+-16, 1, d+-32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	Fn11805(m, d+-32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if t == -1 {
		goto g
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = D&-129 | j&128
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	switch E {
	case 0, 2:
		g = -1
		goto b
	default:
	}
	Fn11641(m, d+-16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if e <= 0 {
		g = e
		goto b
	}
	if uint32(e) <= uint32(l2) {
		g = e
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e - l2
	l = 0
	Fn9221(m, l0, l, 2, l, 77, 9229153, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = l2
b:
	m.G0 = b - -64
	return g
a:
	return 0
e:
	base.MemoryCopy(m, i, l1, l2)
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 16
	Fn9221(m, l0, 0, 2, 1, 39, 9290760, d+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, f, i, j, k, c, p, q, r, s, t, u, v, w, l int32
	var x, d, y, z, A, B, C, D, E, F, g, G, H, I, J, n int32
	var K, L, N, O, P, Q, R, e, S, h, T int32
	var U int64
	o = m.G0
	b = o - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = i | 128
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	j = 3
	if (l1-j)&-3 != 0 {
		goto e
	}
	k = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	c = Fn9465(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	U = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	r = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = r
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = Fn10041(m, s, c, b - -64, 1, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	l = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = -1
	if t == d {
		goto g
	}
	C = Fn11668(m, b - -64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[35]))
	F = *(*int32)(unsafe.Add(a, _consts[36]))
	g = Fn11512(m, b - -64, 8702188, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	if l0 == g {
		goto i
	}
	Q = Fn9143(m, g, l1, l2, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
b:
	Fn11805(m, b - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = e
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = T&-129 | i&128
	m.G0 = b + 80
	return h
e:
	k = 0
	goto f
a:
	return 0
g:
	if l2 == 0 {
		h = d
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 16
	Fn9221(m, l0, 0, 2, 1, 39, 9290414, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = d
	goto d
h:
	if l2 == 0 {
		e = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + n
	Fn9221(m, l0, 0, 2, 1, 77, 8869367, b+n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = d
	goto b
i:
	if l2 == 0 {
		e = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 16
	Fn9221(m, l0, 0, 2, 1, 77, 8770815, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = d
	goto b
}
func Fn9318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, f, e, l, d, n, o, p, i, g, q, r, s, j, t, u int32
	var v, w, x, h, k, y, z, A, B, C, D, E, b int32
	var F, G, H, I, J int64
	c = 0
	f = m.G0
	e = f + -64
	m.G0 = e
	l = Fn28008(m, l0, c, l1)
	a = m.M
	if l != 0 {
		goto e
	}
	if uint32(l1) < 2 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p != 91 {
		goto c
	}
	i = l0 + 1
	g = Fn28008(m, i, 93, l1-2)
	a = m.M
	if g != 0 {
		goto f
	}
g:
	if l3 == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	r = Fn11854(m, 0, 9275626, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	b = c
a:
	m.G0 = e - -64
	return b
e:
	d = Fn9469(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 171798691840
		*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
		o = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(o)
		*(*int32)(unsafe.Add(a, uint32(l4))) = d
		F = *(*int64)(unsafe.Add(a, _consts[79]))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = F
		G = *(*int64)(unsafe.Add(a, _consts[80]))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = G
		H = *(*int64)(unsafe.Add(a, _consts[81]))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = H
		I = *(*int64)(unsafe.Add(a, _consts[82]))
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = I
		J = *(*int64)(unsafe.Add(a, _consts[83]))
		*(*int64)(unsafe.Add(a, uint32(d)+48)) = J
		b = c
		goto a
	}
b:
	return 0
c:
	if l1 == 0 {
		goto d
	}
	h = Fn28008(m, l0, 58, l1-1)
	a = m.M
	if h == 0 {
		goto d
	}
	k = Fn28007(m, h+1, 0, 10)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 65536 <= uint32(k) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	B = Fn9500(m, l0, h-l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	b = B
	goto a
i:
	j = Fn28007(m, g+2, 0, 10)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if 65536 <= uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	w = Fn9500(m, i, g+(l0^-1))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = w
	goto a
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if q == 58 {
		goto i
	}
	goto g
j:
	if l3 == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	u = Fn11854(m, 0, 9275560, f+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	b = c
	goto a
d:
	if l3 == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l0
	D = Fn11854(m, 0, 9275597, f+-32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
	b = c
	goto a
h:
	if l3 == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l0
	z = Fn11854(m, 0, 9275560, f+-16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = z
	b = c
	goto a
}
func Fn9425(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, t, f, g, u, v, w, h, x, y, i, j, k int32
	var z, A, B, C, D, E, F, G, l, n, H, o, I, p, q, J int32
	var r, K, L, N, s, O int32
	var P int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c != 0 {
		goto d
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O | 33554432
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	e = d + c*28
	b = d
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b+25))))
	if t == 1 {
		goto g
	}
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b+26))))
	if w == 1 {
		goto i
	}
j:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	switch i - 16 {
	case 0, 1, 2, 3, 4, 5, 32, 98, 99, 106, 107, 122, 132, 138:
		goto k
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 100, 101, 102, 103, 104, 105, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 123, 124, 125, 126, 127, 128, 129, 130, 131, 133, 134, 135, 136, 137:
		goto a
	default:
	}
	j = i - 180
	if 16 < uint32(j) {
		goto a
	}
	if int32(1)<<(uint(j)%32)&82433 == 0 {
		goto a
	}
k:
	k = b + 27
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if z&2 == 0 {
		goto a
	}
	if uint32(e) <= uint32(b+28) {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b+52))))
	switch A - 43 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[84]))))
	o = *(*int32)(unsafe.Add(a, _consts[85]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o+n<<2)+2)))
	if I&128 == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if uint32(q) <= uint32(p) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(p)
	P = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(P, int64(32))
b:
	J = *(*int32)(unsafe.Add(a, _consts[86]))
	r = 2
	K = *(*int32)(unsafe.Add(a, uint32(o+H<<(uint(r)%32))))
	L = Fn10913(m, K, b)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(J+L<<(uint(r)%32))))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	s = b + 28
	if uint32(s) < uint32(e) {
		b = s
		goto f
	}
	goto e
g:
	f = 4
	g = b + f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + v<<(uint(f)%32)
	goto h
i:
	h = b + 8
	x = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x + y<<4
	goto j
c:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(l)
	goto a
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+53))))
	if E != 2 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+32)))
	G = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if F != G {
		goto a
	}
	l = 34
	goto c
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+53))))
	if B != 2 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+32)))
	D = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if C != D {
		goto a
	}
	l = 18
	goto c
}
func Fn10344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, D, d, j, k, E, l, n, F, f, G, H, g, I int32
	var J, K, L, N, O, b, o, P, Q, p, R, S, T, q, U, V int32
	var c, r, s, t, W, h, u, X, e, Y, v, w, x, Z, i, aa int32
	var y, ab, z, ac, ad, ae, af int32
	var ag int64
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + D
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != 8 {
		goto j
	}
	l = d
k:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G == 6 {
		goto l
	}
	g = Fn11650(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if g != 0 {
		b = g
		o = g
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if J&6 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = K
	x = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = x
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if aa == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ab - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = m.G0
	m.G0 = af + 32
	return ae + 56
i:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r&65280 == 0 {
		e = c
		goto g
	}
	if r&255 == 10 {
		goto n
	}
	h = c
o:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
	e = h
g:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+v))) = ag
	w = v
	x = Y
	goto m
d:
	P = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	p = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, o, C, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	q = T - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V == 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	c = p
	goto f
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10322(m, d, l0+L, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O == 0 {
		goto b
	}
	c = 25638056
	goto f
j:
	if j != 10 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if E != 8 {
		goto h
	}
	l = k + 8
	goto k
l:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	b = 0
	o = H
	goto d
a:
	return 0
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = s + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if W == 0 {
		e = t
		goto g
	}
	h = t
	goto o
}
func Fn10594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, g, o, U, h, v, w, x, V, y, b, e, z, W, X, Y int32
	var Z, aa, ab, ac, A, ad, B, ae, d, p, C, af, D, q, E, i int32
	var j, ag, F, ah, ai, G, r, H, s, k, aj, f, ak, al, am, I int32
	var an, J, ao, K, L, l, ap, aq, N, t, ar, c, O, P, Q, as int32
	var u, R, at, n, au, S, av, aw int32
	var ax int64
	T = m.G0
	g = T - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + U
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if v != 7 {
		goto k
	}
	y = h
l:
	b = *(*int32)(unsafe.Add(a, uint32(y)))
	e = o
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 4 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	f = W
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ak&4 != 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+(ao|f)<<2)))
	if K != -1 {
		goto q
	}
r:
	t = 0
s:
	if t != 0 {
		c = t
		goto a
	}
d:
	Fn10088(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	c = 25638056
a:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O&65280 == 0 {
		n = c
		goto e
	}
	if O&255 == 10 {
		goto t
	}
	u = c
u:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
	n = u
e:
	ax = *(*int64)(unsafe.Add(a, uint32(n)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(S))) = ax
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	return aw + 28
f:
	c = 25638056
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(p+(C|af)<<2)))
	if D == -1 {
		goto w
	}
	q = D + p
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E == d {
		s = q
		goto h
	}
	i = q
	j = E
x:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ag != C {
		goto c
	}
	if j == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F != ah {
		goto c
	}
	ai = Fn28009(m, j+16, d+16, F)
	a = m.M
	if ai == 0 {
		s = i
		goto h
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if G == -1 {
		goto y
	}
	r = G + p
	H = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if H != d {
		i = r
		j = H
		goto x
	}
	s = r
h:
	k = s
i:
	if k != 0 {
		c = k
		goto a
	}
	Fn10090(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto f
j:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ad == 1 {
		goto z
	}
	B = 0
A:
	Fn10591(m, A, o+B, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto v
k:
	if v != 10 {
		A = h
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	x = w + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if V != 7 {
		A = x
		goto j
	}
	y = x
	goto l
B:
	Z = Fn10097(m, b, e, g+8, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	switch Z - 4 {
	case 0:
		goto C
	default:
		goto f
	case 2:
		goto D
	}
E:
	goto B
F:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	e = Y + 8
	goto m
G:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	d = X
	goto g
n:
	switch z - 6 {
	case 0:
		goto G
	default:
		goto E
	case 4:
		goto F
	}
C:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f = ac
	goto o
D:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = ab
	goto g
b:
	return 0
z:
	B = 16
	goto A
w:
	k = 0
	goto i
y:
	k = 0
	goto i
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(al) <= uint32(f) {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = am + f<<4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if an == 0 {
		goto d
	}
	c = I
	goto a
q:
	L = K
H:
	l = L + J
	ap = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ap != f {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aq == 0 {
		t = l
		goto s
	}
I:
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N != -1 {
		L = N
		goto H
	}
	goto r
t:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = P + 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if as == 0 {
		n = Q
		goto e
	}
	u = Q
	goto u
}
func Fn10650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, g, l, n, w, x, f, y, b, o, p, z, q, h int32
	var A, B, C, D, r, E, d, j, F, G, k, H, I, J, e, K int32
	var L, i, N, O, P, Q, R, s, S, T, t, U, V int32
	var W int64
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + v
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if w == 0 {
		goto f
	}
	f = n
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + y
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o != 8 {
		goto h
	}
	q = g
i:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A != 6 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	j = B
k:
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+36))
	k = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if R != 15 {
		s = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
b:
	if d == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	t = T - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return V + 28
f:
	Fn10105(m, l, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = 25638056
		goto g
	}
a:
	return 0
j:
	r = Fn11655(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = r
	j = r
	goto k
d:
	Fn10322(m, g, f, l1, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto c
m:
	Fn10099(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
h:
	switch o {
	case 0:
		goto m
	default:
		goto d
	case 10:
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if z != 8 {
		goto d
	}
	q = p + 8
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	e = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, j, 2, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == e {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, _consts[29]))
	if Q == 0 {
		s = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N != 1 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(e))) = W
	Fn9486(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, I, e, J, c, b, t, K, L, N, O, P, Q, R, S, T int32
	var U, V, l, W, X, u, Y, Z, aa, v, w, f, ab, x, ac, n int32
	var o, y, z, A, g, B, h, C, ad, p, i, j, ae, D, af, ag int32
	var E, F, G, q, ah, r, ai, aj, d, H, ak, al, am, k int32
	s = 0
	I = m.G0
	e = I - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	b = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if b == s {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if N != 8 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P == Q {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if R&4 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	Fn11878(m, 0, 9253225, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = U
c:
	m.G0 = e + 16
	return k
h:
	t = 0
	Fn11878(m, t, 8584271, t)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = L
		goto c
	}
a:
	return 0
b:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if V != 2 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l&1 != 0 {
		goto i
	}
	u = l
j:
	if u != 0 {
		goto e
	}
	Fn10117(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Z&16 != 0 {
		p = c
		i = s
		goto f
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aa != 8 {
		goto g
	}
	v = 776
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if c == f {
		goto k
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ab&1 != 0 {
		goto l
	}
	A = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(g == c)
	if g == c {
		h = B
		goto d
	}
	if g != 0 {
		A = g
		goto m
	}
	h = B
d:
	C = h
n:
	if C == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = ad
	i = v
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = j + ae + 3
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if af != 1 {
		goto o
	}
	G = D
p:
	q = G << 4
	ah = *(*int32)(unsafe.Add(a, _consts[87]))
	r = *(*int32)(unsafe.Add(a, _consts[88]))
	if uint32(ah-r) < uint32(q) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = r + q
	d = r
	H = i
r:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ak
	k = l1 + 28
	goto c
i:
	W = *(*int32)(unsafe.Add(a, _consts[89]))
	X = *(*int32)(unsafe.Add(a, uint32(W+l)))
	u = X
	goto j
g:
	Fn10092(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = am
	goto c
k:
	p = w
	i = v
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if x == 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+288))
	n = ac
	o = x - 1
t:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = base.B2i32(y == c)
	if y == c {
		h = z
		goto d
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto t
	}
	h = z
	goto d
s:
	C = 0
	goto n
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(E) < uint32(j) {
		goto u
	}
	F = j
v:
	G = ag + D - F
	goto p
u:
	F = E
	goto v
q:
	ai = Fn10060(m, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = ai
	H = i | 262144
	goto r
}
func Fn11329(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, z, e, g, b, A, p, B, C, D, j, E, F, k, q, r int32
	var G, H, c, l, f, s, I, t, J, d, n, K, L, N, u, o int32
	var v, w, O, P, x, y, h int32
	var Q int64
	i = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = Fn9467(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1104
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -8589934572
	*(*int64)(unsafe.Add(a, uint32(b))) = 30064771073
	if 9 <= uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8
	C = Fn9474(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = C
e:
	*(*int64)(unsafe.Add(a, uint32(k))) = -1
	q = k + 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r != 0 {
		goto f
	}
	x = 0
	y = i
	h = i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h - y + x
	m.G0 = e + 16
	return b
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	E = Fn9490(m, j<<4|8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = E
	goto e
h:
	j = int32(2) << (uint(base.I32_clz(g-1)^31) % 32)
	goto b
d:
	if uint32(g) < 33554433 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	p = 0
	Fn9438(m, p, 9229820, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = p
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = H
	l = i
	f = q
	s = r
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	switch I {
	case 0:
		o = l
		v = f
		goto j
	default:
	case 10:
		goto k
	}
	d = c
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if K != 0 {
		goto l
	}
	u = n
m:
	Q = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	o = l + 1
	v = f + 16
j:
	w = s - 1
	if w != 0 {
		c = c + (G<<1&8 ^ 24)
		l = o
		f = v
		s = w
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = P
	y = O
	h = o
	goto g
k:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if J != 1 {
		d = c
		goto c
	}
	d = t + 8
	goto c
l:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	u = N
	goto m
}
func Fn12007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, p, q, r, c, j, h, i, v, b, w, k, x, y, s int32
	var l, z, d, A, n, t, f int32
	var g, u int64
	o = 33
	if l1&o == o {
		goto f
	}
	e = l1
g:
	if e&1327360 != 0 {
		goto b
	}
	p = 3
	q = e & p
	if q == p {
		goto b
	}
	if q == 0 {
		goto b
	}
	if e&16 == 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	f = -1
a:
	return f
h:
	if l0 == 0 {
		goto i
	}
	r = l0 + 24
	if uint32(r) < uint32(l0) {
		goto j
	}
	c = Fn28044(m, r)
	a = m.M
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	j = c + 24
	if e&32 == 0 {
		goto l
	}
	if l0 == 0 {
		goto c
	}
	base.MemoryFill(m, j, int32(0), l0)
c:
	f = j
	goto a
f:
	e = l1&-4 | 2
	goto g
i:
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	f = -1
	goto a
j:
	*(*int32)(unsafe.Add(a, _consts[2])) = 48
	f = -1
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[2])) = 48
	f = -1
	goto a
l:
	h = l0
	i = j
	g = 0
m:
	v = m.G0
	b = v - 48
	m.G0 = b
	if g < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	w = m.Wasi_snapshot_preview1.Fd_pread(m, int32(-1), b+40, int32(1), g, b+36)
	a = m.M
	k = w & 65535
	if k != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = z
d:
	m.G0 = b + 48
	if d < 0 {
		goto p
	}
	if d == 0 {
		goto c
	}
	n = h - d
	t = d + i
	u = g + base.I64_extend_i32_u(d)
q:
	if n != 0 {
		h = n
		i = t
		g = u
		goto m
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	d = -1
	goto d
o:
	if k != 76 {
		l = k
		goto e
	}
	x = Fn27781(m, -1, b+8)
	a = m.M
	if x != 0 {
		l = 76
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if y&2 != 0 {
		goto r
	}
	s = 8
s:
	l = s
e:
	*(*int32)(unsafe.Add(a, _consts[2])) = l
	d = -1
	goto d
r:
	s = 70
	goto s
p:
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if A == 27 {
		n = h
		t = i
		u = g
		goto q
	}
	Fn28045(m, c)
	a = m.M
	f = -1
	goto a
}
func Fn12014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, f, y, z, A, l, n, B, C, D, E, o, p, F, G int32
	var q, d, r, g, h, s, e, H, t, i, u, I, J, v, j, K int32
	var w, L, N, O, P, k, c int32
	x = m.G0
	b = x - 4160
	m.G0 = b
	if l0 == 0 {
		goto e
	}
	f = -1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch y - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 5
	c = f
a:
	m.G0 = b + 4160
	return c
e:
	*(*int32)(unsafe.Add(a, _consts[2])) = 21
	c = -1
	goto a
h:
	q = 2
	d = l0 + q
	r = l1 - q
	if uint32(r) <= uint32(l1) {
		goto i
	}
	g = 0
j:
	if 108 <= uint32(g) {
		goto k
	}
	h = g
l:
	s = Fn28008(m, d, 0, h)
	a = m.M
	if s != 0 {
		goto m
	}
	e = h
n:
	if e <= 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H == 47 {
		goto c
	}
	t = b - -64
	i = *(*int32)(unsafe.Add(a, _consts[90]))
	if t == 0 {
		goto o
	}
	I = Fn28022(m, i)
	a = m.M
	if 4096 < uint32(I+1) {
		goto p
	}
	J = Fn28016(m, t, i)
	a = m.M
	v = J
q:
	j = v
d:
	if j == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	if K == 47 {
		goto s
	}
	w = b - -64
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	L = Fn27984(m, l2, 160, 8557917, b+48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	k = L
u:
	if uint32(k) < 160 {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 37
r:
	c = -1
	goto a
g:
	if 32 <= uint32(l1) {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	c = f
	goto a
f:
	if 16 <= uint32(l1) {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[2])) = 28
	c = f
	goto a
z:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	n = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = (l<<(uint(n)%32) | int32(uint32(l)>>(uint(n)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b))) = b - -64
	B = Fn27984(m, l2, 160, 8431240, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = B
	goto a
x:
	z = Fn27833(m, 1, l0+4, b - -64, 46)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto z
	}
	goto y
b:
	return 0
A:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	p = 8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = (o<<(uint(p)%32) | int32(uint32(o)>>(uint(p)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	F = Fn27984(m, l2, 160, 8431264, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = F
	goto a
v:
	D = Fn27833(m, 2, l0+8, b - -64, 46)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto A
	}
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	O = Fn27984(m, l2, 160, 8558284, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	k = O
	goto u
i:
	g = r
	goto j
k:
	h = 108
	goto l
m:
	e = s - d
	goto n
o:
	u = Fn28018(m, i)
	a = m.M
	if u != 0 {
		v = u
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 48
	j = 0
	goto d
p:
	*(*int32)(unsafe.Add(a, _consts[2])) = 68
	j = 0
	goto d
s:
	w = 9357320
	goto t
}
func Fn12570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, g, j, h, d, k, r, s, E, F, b, l, t, u, v, w int32
	var x, y, f, n, z, i, e, o, A, B, G, H, c, p, C, D int32
	q = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l0 == q {
		goto i
	}
	h = 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((d-48)&255) < 10 {
		b = h
		goto a
	}
	if uint32((d&223-65)&255) < 26 {
		b = h
		goto a
	}
	if uint32(d-45) < 2 {
		b = h
		goto a
	}
	if d == 95 {
		b = h
		goto a
	}
	if d == 126 {
		b = h
		goto a
	}
	k = base.I32_extend8_s(d)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r&1 != 0 {
		goto j
	}
	if r&4 == 0 {
		goto k
	}
	if k < 33 {
		b = 1
		goto a
	}
	if k == 33 {
		b = 0
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[91]))))
	b = F
a:
	if b&255 != 0 {
		goto c
	}
	l = j - 33
	if 31 < uint32(l) {
		goto d
	}
	if int32(1)<<(uint(l)%32)&-1778380823 != 0 {
		goto c
	}
	if l != 4 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((t-48)&255) < 10 {
		goto g
	}
	switch t&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto g
	default:
	}
d:
	return l3 ^ 1
c:
	v = l2 & 255
	if j == v {
		goto d
	}
	w = g
	x = j
l:
	if x == 37 {
		goto m
	}
	y = 1
n:
	f = w + y
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = 0
	if l0 == z {
		goto o
	}
	i = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((e-48)&255) < 10 {
		c = i
		goto b
	}
	if uint32((e&223-65)&255) < 26 {
		c = i
		goto b
	}
	if uint32(e-45) < 2 {
		c = i
		goto b
	}
	if e == 95 {
		c = i
		goto b
	}
	if e == 126 {
		c = i
		goto b
	}
	o = base.I32_extend8_s(e)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A&1 != 0 {
		goto p
	}
	if A&4 == 0 {
		goto q
	}
	if o < 33 {
		c = 1
		goto b
	}
	if o == 33 {
		c = 0
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[91]))))
	c = H
b:
	if c&255 != 0 {
		goto e
	}
	p = n - 33
	if 31 < uint32(p) {
		goto f
	}
	if int32(1)<<(uint(p)%32)&-1778380823 != 0 {
		goto e
	}
	if p != 4 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((C-48)&255) < 10 {
		goto h
	}
	switch C&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto h
	default:
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return 0
i:
	b = q
	goto a
j:
	s = (k - 91) & 255
	if 35 <= uint32(s) {
		b = 0
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[92]))))
	b = E
	goto a
k:
	b = 0
	goto a
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32((u-48)&255) < 10 {
		goto c
	}
	switch u&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto c
	default:
		goto d
	}
m:
	y = 3
	goto n
e:
	if v != n {
		w = f
		x = n
		goto l
	}
	goto f
o:
	c = z
	goto b
p:
	B = (o - 91) & 255
	if 35 <= uint32(B) {
		c = 0
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[92]))))
	c = G
	goto b
q:
	c = 0
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((D-48)&255) < 10 {
		goto e
	}
	switch D&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto e
	default:
		goto f
	}
}
func Fn12649(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bt, b, bu, am, an, h, bv, bw, B, c, bx, by, bz, bA, ao, bB int32
	var bC, bD, i, bE, ap, j, k, l, bF, n, bG, aq, ar, as, at, C int32
	var au, av, aw, D, ax, ay, az, aA, o, E, aB, F, aC, aD, aE, G int32
	var aF, aG, H, I, J, aH, aI, K, L, N, aJ, bH, bI, bJ, d, aK int32
	var p, q, r, bK, s, bL, aL, aM, aN, aO, O, aP, aQ, aR, P, aS int32
	var aT, aU, aV, t, Q, aW, R, aX, aY, aZ, S, a0, a1, T, U, V int32
	var a2, a3, W, X, Y, a4, bM, bN, bO, e, Z, aa, bP, u, v, w int32
	var bQ, x, bR, a5, a6, a7, a8, ab, a9, ba, bb, ac, bc, bd, be, bf int32
	var y, ad, bg, ae, bh, bi, bj, af, bk, bl, ag, ah, ai, bm, bn, aj int32
	var ak, al, bo, bS, bT, bU, g, f, bV, bW, bX, bp, bq, z, bY, bZ int32
	var b0, br, bs, A, b1, b2 int32
	_, _, _ = bv, bY, b1
	bt = m.G0
	b = bt - 48
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bu != 10 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if am == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = Fn12467(m, am, b+44)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if c == 0 {
		goto l
	}
	if B == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if ap != 0 {
		goto m
	}
n:
	aK = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if aK == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = 0
	bK = m.G0
	s = bK - 16
	m.G0 = s
	if p == r {
		e = r
		goto c
	}
	if c == 0 {
		e = r
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bL == 0 {
		e = r
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aM = base.I32_rotl(aL, int32(15))
	aN = aL ^ 15104
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aO != 0 {
		goto o
	}
	aU = aM
	aV = aN
p:
	t = aV * 9
	Q = base.I32_rotl(aU+t, int32(7)) * 5
	if q == 0 {
		T = Q
		U = t
		goto h
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aW == 0 {
		T = Q
		U = t
		goto h
	}
	R = q + 1
	aX = aW
	aY = Q
	aZ = t
q:
	S = (aZ + aX&255) * 9
	a0 = base.I32_rotl(S+aY, int32(7)) * 5
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a1 != 0 {
		R = R + 1
		aX = a1
		aY = a0
		aZ = S
		goto q
	}
	T = a0
	U = S
h:
	V = 0
	a2 = U * 9
	a3 = 5
	W = base.I32_rotl(T+a2, int32(7)) * a3
	X = W ^ a2 + base.I32_rotl(W, int32(14))
	Y = X ^ W + base.I32_rotl(X, int32(26))
	a4 = Y ^ X + base.I32_rotl(Y, a3)
	bM = Fn12292(m, p, c, q, V, a4^Y+base.I32_rotl(a4, int32(24)), s+12)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bN == V {
		e = V
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	e = bO
c:
	m.G0 = s + 16
	if e != 0 {
		f = e
		goto d
	}
g:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aa == Z {
		f = Z
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bP != 14 {
		f = Z
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = 0
	bQ = m.G0
	x = bQ - 16
	m.G0 = x
	if u == w {
		g = w
		goto e
	}
	if c == 0 {
		g = w
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bR == 0 {
		g = w
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a6 = base.I32_rotl(a5, int32(15))
	a7 = a5 ^ 15104
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a8 != 0 {
		goto r
	}
	be = a6
	bf = a7
s:
	y = bf * 9
	ad = base.I32_rotl(be+y, int32(7)) * 5
	if v == 0 {
		ag = ad
		ah = y
		goto i
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bg == 0 {
		ag = ad
		ah = y
		goto i
	}
	ae = v + 1
	bh = bg
	bi = ad
	bj = y
t:
	af = (bj + bh&255) * 9
	bk = base.I32_rotl(af+bi, int32(7)) * 5
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bl != 0 {
		ae = ae + 1
		bh = bl
		bi = bk
		bj = af
		goto t
	}
	ag = bk
	ah = af
i:
	ai = 0
	bm = ah * 9
	bn = 5
	aj = base.I32_rotl(ag+bm, int32(7)) * bn
	ak = aj ^ bm + base.I32_rotl(aj, int32(14))
	al = ak ^ aj + base.I32_rotl(ak, int32(26))
	bo = al ^ ak + base.I32_rotl(al, bn)
	bS = Fn12292(m, u, c, v, ai, bo^al+base.I32_rotl(bo, int32(24)), x+12)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bT == ai {
		g = ai
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	g = bU
e:
	m.G0 = x + 16
	f = g
d:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	m.T0[bW].(func(*base.Module, int32))(m, bV)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	if f == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if b0 != 1 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	b1 = Fn12600(m, l1, A, 510, 2, br, bs, A, A, 9311374, b+32)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
a:
	m.G0 = b + 48
	return
k:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	h = 0
	bv = Fn12600(m, l1, h, 1, 2, an, h, h, h, 9315630, b)
	a = m.M
	bw = m.ExcPending
	if bw == 0 {
		goto a
	}
b:
	return
l:
	if l1 != 0 {
		goto v
	}
	i = 0
	Fn12269(m, i, i, i, 23, i)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	goto a
v:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if by&2 != 0 {
		goto w
	}
	ao = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn12269(m, ao, bB, bC, 23, ao)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	goto a
w:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn12391(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	goto a
m:
	j = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = 0
	bF = m.G0
	n = bF - 16
	m.G0 = n
	if j == l {
		d = l
		goto f
	}
	if c == 0 {
		d = l
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bG == 0 {
		d = l
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ar = base.I32_rotl(aq, int32(15))
	as = aq ^ 15104
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at != 0 {
		goto x
	}
	az = ar
	aA = as
y:
	o = aA * 9
	E = base.I32_rotl(az+o, int32(7)) * 5
	if k == 0 {
		H = E
		I = o
		goto j
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aB == 0 {
		H = E
		I = o
		goto j
	}
	F = k + 1
	aC = aB
	aD = E
	aE = o
z:
	G = (aE + aC&255) * 9
	aF = base.I32_rotl(G+aD, int32(7)) * 5
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aG != 0 {
		F = F + 1
		aC = aG
		aD = aF
		aE = G
		goto z
	}
	H = aF
	I = G
j:
	J = 0
	aH = I * 9
	aI = 5
	K = base.I32_rotl(H+aH, int32(7)) * aI
	L = K ^ aH + base.I32_rotl(K, int32(14))
	N = L ^ K + base.I32_rotl(L, int32(26))
	aJ = N ^ L + base.I32_rotl(N, aI)
	bH = Fn12292(m, j, c, k, J, aJ^N+base.I32_rotl(aJ, int32(24)), n+12)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bI == J {
		d = J
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	d = bJ
f:
	m.G0 = n + 16
	if d != 0 {
		f = d
		goto d
	}
	goto n
x:
	C = c + 1
	au = at
	av = ar
	aw = as
A:
	D = (aw + au&255) * 9
	ax = base.I32_rotl(D+av, int32(7)) * 5
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ay != 0 {
		C = C + 1
		au = ay
		av = ax
		aw = D
		goto A
	}
	az = ax
	aA = D
	goto y
o:
	O = c + 1
	aP = aO
	aQ = aM
	aR = aN
B:
	P = (aR + aP&255) * 9
	aS = base.I32_rotl(P+aQ, int32(7)) * 5
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aT != 0 {
		O = O + 1
		aP = aT
		aQ = aS
		aR = P
		goto B
	}
	aU = aS
	aV = P
	goto p
r:
	ab = c + 1
	a9 = a8
	ba = a6
	bb = a7
C:
	ac = (bb + a9&255) * 9
	bc = base.I32_rotl(ac+ba, int32(7)) * 5
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bd != 0 {
		ab = ab + 1
		a9 = bd
		ba = bc
		bb = ac
		goto C
	}
	be = bc
	bf = ac
	goto s
u:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	bY = Fn12600(m, l1, z, 534, 2, bp, bq, z, z, 9311069, b+16)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aV, aW, W, r, s, X, aX, Y, b, aY, aZ, Z, aa, a0, a1, ab int32
	var t, u, ac, a2, ad, c, ae, v, w, af, a3, ag, d, a4, ah, x int32
	var y, ai, a5, aj, e, ak, z, A, al, a6, am, f, an, B, C, ao int32
	var a7, ap, g, aq, D, E, ar, a8, as, h, at, F, G, au, a9, av int32
	var i, aw, H, I, ax, ba, ay, j, bb, bc, az, aA, bd, be, aB, J int32
	var K, aC, bf, aD, k, aE, L, N, aF, bg, aG, l, aH, O, P, aI int32
	var bh, aJ, n, bi, bj, aK, o, aL, bk, Q, aM, R, S, aN, bl, aO int32
	var p, bm, T, aP, U, V, aQ, bn, aR, q, aS, bo, bp, aT, aU, bq int32
	var br int32
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if aV&67117056 != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[93]))
	if aW == 0 {
		goto a
	}
	W = 8709582
	if l1 == W {
		goto t
	}
	if l1 == 0 {
		goto u
	}
	r = l1
	s = W
v:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if X != aX {
		goto w
	}
	Y = 1
	if X != 0 {
		r = r + Y
		s = s + Y
		goto v
	}
	b = 1
d:
	if b != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < aY {
		goto e
	}
	Fn12748(m, l0, 8709582)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	if aa == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aa].(func(*base.Module, int32, int32, int32))(m, a0, 8709582, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
e:
	ab = 8411944
	if l1 == ab {
		goto x
	}
	if l1 == 0 {
		goto y
	}
	t = l1
	u = ab
z:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ac != a2 {
		goto A
	}
	ad = 1
	if ac != 0 {
		t = t + ad
		u = u + ad
		goto z
	}
	c = 1
f:
	if c != 0 {
		goto a
	}
	ae = 8949749
	if l1 == ae {
		goto B
	}
	if l1 == 0 {
		goto C
	}
	v = l1
	w = ae
D:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if af != a3 {
		goto E
	}
	ag = 1
	if af != 0 {
		v = v + ag
		w = w + ag
		goto D
	}
	d = 1
g:
	if d != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 1 < a4 {
		goto s
	}
	ah = 8453792
	if l1 == ah {
		goto F
	}
	if l1 == 0 {
		goto G
	}
	x = l1
	y = ah
H:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ai != a5 {
		goto I
	}
	aj = 1
	if ai != 0 {
		x = x + aj
		y = y + aj
		goto H
	}
	e = 1
h:
	if e != 0 {
		goto c
	}
	ak = 8829745
	if l1 == ak {
		goto J
	}
	if l1 == 0 {
		goto K
	}
	z = l1
	A = ak
L:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if al != a6 {
		goto M
	}
	am = 1
	if al != 0 {
		z = z + am
		A = A + am
		goto L
	}
	f = 1
i:
	if f != 0 {
		goto c
	}
	an = 8995615
	if l1 == an {
		goto N
	}
	if l1 == 0 {
		goto O
	}
	B = l1
	C = an
P:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ao != a7 {
		goto Q
	}
	ap = 1
	if ao != 0 {
		B = B + ap
		C = C + ap
		goto P
	}
	g = 1
j:
	if g != 0 {
		goto c
	}
	aq = 8722385
	if l1 == aq {
		goto R
	}
	if l1 == 0 {
		goto S
	}
	D = l1
	E = aq
T:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ar != a8 {
		goto U
	}
	as = 1
	if ar != 0 {
		D = D + as
		E = E + as
		goto T
	}
	h = 1
k:
	if h != 0 {
		goto c
	}
	at = 8830037
	if l1 == at {
		goto V
	}
	if l1 == 0 {
		goto W
	}
	F = l1
	G = at
X:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if au != a9 {
		goto Y
	}
	av = 1
	if au != 0 {
		F = F + av
		G = G + av
		goto X
	}
	i = 1
l:
	if i != 0 {
		goto c
	}
	aw = 8802520
	if l1 == aw {
		goto Z
	}
	if l1 == 0 {
		goto aa
	}
	H = l1
	I = aw
ab:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ax != ba {
		goto ac
	}
	ay = 1
	if ax != 0 {
		H = H + ay
		I = I + ay
		goto ab
	}
	j = 1
m:
	if j == 0 {
		goto s
	}
c:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 2 < bb {
		goto a
	}
	Fn12748(m, l0, 8949749)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if az == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)+56))
	if aA == 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aA].(func(*base.Module, int32, int32, int32))(m, bd, 8949749, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	return
a:
	return
t:
	b = 1
	goto d
u:
	b = 0
	goto d
w:
	b = 0
	goto d
b:
	return
x:
	c = 1
	goto f
y:
	c = 0
	goto f
A:
	c = 0
	goto f
B:
	d = 1
	goto g
C:
	d = 0
	goto g
E:
	d = 0
	goto g
s:
	aB = 8546768
	if l1 == aB {
		goto ad
	}
	if l1 == 0 {
		goto ae
	}
	J = l1
	K = aB
af:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aC != bf {
		goto ag
	}
	aD = 1
	if aC != 0 {
		J = J + aD
		K = K + aD
		goto af
	}
	k = 1
n:
	if k != 0 {
		goto a
	}
	aE = 8823176
	if l1 == aE {
		goto ah
	}
	if l1 == 0 {
		goto ai
	}
	L = l1
	N = aE
aj:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aF != bg {
		goto ak
	}
	aG = 1
	if aF != 0 {
		L = L + aG
		N = N + aG
		goto aj
	}
	l = 1
o:
	if l != 0 {
		goto a
	}
	aH = 8481218
	if l1 == aH {
		goto al
	}
	if l1 == 0 {
		goto am
	}
	O = l1
	P = aH
an:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aI != bh {
		goto ao
	}
	aJ = 1
	if aI != 0 {
		O = O + aJ
		P = P + aJ
		goto an
	}
	n = 1
p:
	if n != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 9 < bi {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < bj {
		goto ap
	}
aq:
	Fn12748(m, l0, 8411944)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aT == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+56))
	if aU == 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aU].(func(*base.Module, int32, int32, int32))(m, bq, 8411944, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	goto a
F:
	e = 1
	goto h
G:
	e = 0
	goto h
I:
	e = 0
	goto h
J:
	f = 1
	goto i
K:
	f = 0
	goto i
M:
	f = 0
	goto i
N:
	g = 1
	goto j
O:
	g = 0
	goto j
Q:
	g = 0
	goto j
R:
	h = 1
	goto k
S:
	h = 0
	goto k
U:
	h = 0
	goto k
V:
	i = 1
	goto l
W:
	i = 0
	goto l
Y:
	i = 0
	goto l
Z:
	j = 1
	goto m
aa:
	j = 0
	goto m
ac:
	j = 0
	goto m
ad:
	k = 1
	goto n
ae:
	k = 0
	goto n
ag:
	k = 0
	goto n
ah:
	l = 1
	goto o
ai:
	l = 0
	goto o
ak:
	l = 0
	goto o
al:
	n = 1
	goto p
am:
	n = 0
	goto p
ao:
	n = 0
	goto p
ap:
	aK = 0
	o = aK
	aL = aK
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	Q = *(*int32)(unsafe.Add(a, uint32(bk+o)))
	aM = 8411944
	if Q == aM {
		goto as
	}
	if Q == 0 {
		goto at
	}
	R = Q
	S = aM
au:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aN != bl {
		goto av
	}
	aO = 1
	if aN != 0 {
		R = R + aO
		S = S + aO
		goto au
	}
	p = 1
q:
	if p != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	T = *(*int32)(unsafe.Add(a, uint32(bm+o)))
	aP = 8949749
	if T == aP {
		goto aw
	}
	if T == 0 {
		goto ax
	}
	U = T
	V = aP
ay:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aQ != bn {
		goto az
	}
	aR = 1
	if aQ != 0 {
		U = U + aR
		V = V + aR
		goto ay
	}
	q = 1
r:
	if q != 0 {
		goto a
	}
	aS = aL + 1
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if aS < bo {
		o = o + 4
		aL = aS
		goto ar
	}
	goto aq
as:
	p = 1
	goto q
at:
	p = 0
	goto q
av:
	p = 0
	goto q
aw:
	q = 1
	goto r
ax:
	q = 0
	goto r
az:
	q = 0
	goto r
}
func Fn14015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, r, s, h, t, u, i, j, v, w, x, y, k, z, A, B int32
	var C, D, E, l, F, G, H, I, e, J, K, L, N, O, n, P int32
	var Q, R, c, o, p, S, q, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, f, ad, b, d, ae int32
	g = 0
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < g {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(h)+116))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+40)))
	if u&8 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i < 772 {
		goto c
	}
	if i == 65536 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2624))
	if j == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+2628))
	B = Fn15952(m, l1, j, A, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8976964, 4241, 8794166)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	Fn13998(m, l0, 80, 786691, l, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
d:
	ae = m.G0
	m.G0 = ae + 32
	return d
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if G != 2 {
		goto i
	}
	e = 0
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2280)))
	switch J {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8976964, 4261, 8794166)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 80, 786691, n, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = 0
	goto d
h:
	v = Fn15949(m, l1, 0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8976964, 4237, 8794166)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	Fn13998(m, l0, 80, 786691, k, k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		d = 0
		goto d
	}
a:
	return 0
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	e = I
	goto j
b:
	d = b
	goto d
e:
	c = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)+116))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p)+40)))
	if S&8 != 0 {
		b = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if q < 772 {
		b = c
		goto b
	}
	if q == 65536 {
		b = c
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if T&32 != 0 {
		b = c
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if U != 0 {
		goto m
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if W == 0 {
		goto o
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, l0, 146)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		b = c
		goto b
	}
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8976964, 4281, 8794166)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, -1, 109, f, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = f
	goto b
k:
	Q = Fn14054(m, l0, l1, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		b = g
		goto b
	}
	goto e
l:
	K = Fn14053(m, l0, l1, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto e
	}
	d = 0
	goto d
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if V != 0 {
		b = c
		goto b
	}
	goto n
o:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if X&16 == 0 {
		b = c
		goto b
	}
	goto f
	goto f
}
func Fn14762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, I, J, K, b, i, L, N, O, y, p, P, q, r, j, z int32
	var s, Q, e, k, l, R, f, S, t, A, B, g, T, h, C, U int32
	var V, D, W, X, Y, Z, aa, ab, ac, ad, ae, n, u, af, ag, E int32
	var v, F, ah, ai, aj, ak, al, am, an, ao, ap, o, w, aq, ar, G int32
	var x, H, as, c int32
	d = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	J = Fn14411(m, I, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		c = d
		goto b
	}
	b = l0 + 44
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if L <= 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	y = O & 1
f:
	if y != 0 {
		goto g
	}
h:
	C = 0
i:
	if C&-3 != 4 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Y = Fn14752(m, X, l2, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		c = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ac = base.I32_div_s(ab+31, int32(32))
	ad = Fn14412(m, aa, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	u = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if u < af {
		goto k
	}
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aj = Fn14752(m, ai, l3, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		c = d
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	an = base.I32_div_s(am+31, int32(32))
	ao = Fn14412(m, al, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		c = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	w = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if w < aq {
		goto m
	}
d:
	c = 1
b:
	return c
a:
	return 0
c:
	if h < 6 {
		goto n
	}
o:
	C = h + 1
	goto i
e:
	y = 0
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if p <= 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	q = 0
	r = p
	j = p << 5
q:
	z = r - 1
	s = P + z<<2
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if Q != 0 {
		goto r
	}
	g = q
s:
	if 1 < r {
		q = g
		r = z
		j = j - 32
		goto q
	}
	if g <= 0 {
		h = g
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T <= 661 {
		h = g
		goto c
	}
	goto h
p:
	h = 0
	goto c
r:
	e = q
	k = -2147483648
	l = 32
t:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R&k != 0 {
		goto u
	}
	f = e
v:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if S&int32(uint32(k)>>1) != 0 {
		goto w
	}
	t = f
x:
	A = 2
	B = l - A
	if B != 0 {
		e = t
		k = int32(uint32(k) >> (uint(A) % 32))
		l = B
		goto t
	}
	g = t
	goto s
u:
	if e < 6 {
		goto y
	}
z:
	f = e + 1
	goto v
y:
	*(*int32)(unsafe.Add(a, uint32(b+e<<2))) = j + l - 33
	goto z
w:
	if f < 6 {
		goto A
	}
B:
	t = f + 1
	goto x
A:
	*(*int32)(unsafe.Add(a, uint32(b+f<<2))) = j + l - 34
	goto B
n:
	*(*int32)(unsafe.Add(a, uint32(b+h<<2))) = -1
	goto o
j:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8982648, 110, 8775626)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 16, 131, D, D)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
k:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	E = u
	v = ag + u<<2
C:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	F = E + 1
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if F < ah {
		E = F
		v = v + 4
		goto C
	}
	goto l
m:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	G = w
	x = ar + w<<2
D:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	H = G + 1
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if H < as {
		G = H
		x = x + 4
		goto D
	}
	goto d
	goto d
}
func Fn15432(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, k, e, l, n, t, Q, R, S, T, U int64
	var f, o, p, g, c, V, h, u, v, q, w, x, y, z, d, A int32
	var B, r, C, D, E, b, F, i, G, H, I, J, s, K, L, j int32
	var N, O int32
	P = int64(*(*uint16)(unsafe.Add(a, uint32(l1))))
	f = 1
	o = base.I32_div_u_s(int32(446), (l2+f)&65535)
	*(*int64)(unsafe.Add(a, uint32(l0+o<<3)+16)) = 4294967295
	p = int32(2) << (uint(l2) % 32)
	k = P
	g = o + f
	c = f
b:
	if uint32(c) <= 27 {
		goto c
	}
	e = k
d:
	if e&65535 != 0 {
		goto e
	}
	t = e
	d = g
f:
	A = c + 1
	if A != 30 {
		k = int64(uint64(t) >> 16)
		g = d
		c = A
		goto b
	}
	B = o - d
	r = B + 2
	if r == 0 {
		goto a
	}
	C = 3
	D = r & C
	E = 0
	if uint32(C) <= uint32(B+1) {
		goto g
	}
	K = E
h:
	L = 3
	j = l0 + K<<(uint(L)%32)
	N = D
i:
	U = *(*int64)(unsafe.Add(a, uint32(j+(d<<(uint(L)%32)+8))))
	*(*int64)(unsafe.Add(a, uint32(j))) = U
	O = N - 1
	if O != 0 {
		j = j + 8
		N = O
		goto i
	}
a:
	return
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1+c<<1&-4)))
	e = k + base.I64_extend_i32_u(int32(uint32(V)>>(uint(c<<4)%32))<<16)
	goto d
e:
	h = l0 + g<<3
	l = e
	u = g
j:
	v = base.I32_wrap_i64(l)
	q = base.I32_ctz(v)
	*(*int32)(unsafe.Add(a, uint32(h))) = c<<4 - 16 + q
	w = int32(uint32(v) >> (uint(q) % 32))
	if w&p != 0 {
		goto k
	}
	x = 0
l:
	y = w&(p-f) - x
	*(*int32)(unsafe.Add(a, uint32(h+4))) = y
	z = u - 1
	n = l - base.I64_extend_i32_s(y<<(uint(q)%32))
	if n&65535 != 0 {
		h = h - 8
		l = n
		u = z
		goto j
	}
	t = n
	d = z
	goto f
k:
	x = p
	goto l
g:
	b = l0
	F = E
m:
	i = b + d<<3
	G = 8
	Q = *(*int64)(unsafe.Add(a, uint32(i+G)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	H = 16
	R = *(*int64)(unsafe.Add(a, uint32(i+H)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = R
	I = 24
	S = *(*int64)(unsafe.Add(a, uint32(i+I)))
	*(*int64)(unsafe.Add(a, uint32(b+H))) = S
	J = 32
	T = *(*int64)(unsafe.Add(a, uint32(i+J)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = T
	s = F + 4
	if r&-4 != s {
		b = b + J
		F = s
		goto m
	}
	if D == 0 {
		goto a
	}
	K = s
	goto h
}
func Fn16034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, i, j, k, f, l, d, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, e, A, B, C, D, E, F, G, b, g int32
	h = m.G0
	c = h - 32
	m.G0 = c
	if l1 == 0 {
		goto f
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if f != 49 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if l != 0 {
		goto d
	}
	b = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = 1
g:
	m.G0 = c + 32
	return g
e:
	g = 0
	goto g
f:
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	Fn15027(m, 8985304, 280, 8752307)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	Fn15028(m, 15, 105, 8784182, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto e
	}
c:
	return 0
d:
	d = 1
	n = Fn28015(m, l1, 8537989)
	a = m.M
	if n == 0 {
		b = d
		goto a
	}
	o = Fn28015(m, l1, 9046899)
	a = m.M
	if o == 0 {
		b = d
		goto a
	}
	p = Fn28015(m, l1, 8780740)
	a = m.M
	if p == 0 {
		b = d
		goto a
	}
	q = Fn28015(m, l1, 9104459)
	a = m.M
	if q == 0 {
		b = d
		goto a
	}
	switch f - 78 {
	case 0:
		goto h
	case 1:
		goto i
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31:
		goto b
	case 32:
		goto j
	case 33:
		goto k
	default:
	}
	if f != 48 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if z == 0 {
		b = 0
		goto a
	}
b:
	e = 0
	A = Fn28015(m, l1, 8800673)
	a = m.M
	if A == e {
		b = e
		goto a
	}
	B = Fn28015(m, l1, 9107552)
	a = m.M
	if B == 0 {
		b = e
		goto a
	}
	C = Fn28015(m, l1, 8771463)
	a = m.M
	if C == 0 {
		b = e
		goto a
	}
	D = Fn28015(m, l1, 9101095)
	a = m.M
	if D == 0 {
		b = e
		goto a
	}
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	Fn15027(m, 8985304, 302, 8752307)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	Fn15028(m, 15, 105, 8784182, c+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto e
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if x != 79 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if y != 0 {
		goto b
	}
	b = 0
	goto a
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if v != 111 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if w != 0 {
		goto b
	}
	b = 0
	goto a
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if t != 78 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if u != 0 {
		goto b
	}
	b = d
	goto a
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if r != 110 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if s == 0 {
		b = d
		goto a
	}
	goto b
	goto b
}
func Fn16681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, G, d, g, r, H, s, I, t, u, J, K, L, h, v, i int32
	var j, w, N, O, P, e, k, x, Q, y, R, z, A, S, T, U int32
	var l, B, V, n, o, C, W, X, p, q, D, E, Y, Z, aa, f int32
	var F, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch G {
	case 0:
		goto f
	case 1:
		goto g
	default:
		c = b
	}
a:
	return c
b:
	F = l3 - f
	if F != 0 {
		goto h
	}
i:
	c = 1
	goto a
c:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		f = D
		goto b
	}
	E = l2 + D - 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	Z = Y | int32(base.Ui32(int32(255))>>(uint(8-q)%32))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	f = aa
	goto b
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(l3) < uint32(k) {
		c = b
		goto a
	}
	x = 0
	if k == x {
		l = x
		goto d
	}
	if k != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = R & 7
	if z == 0 {
		l = y
		goto d
	}
	A = l1 + y - 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	T = S & (int32(-1) << (uint(z) % 32))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	l = U
d:
	B = l3 - l
	if B != 0 {
		goto l
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(V)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(l3) < uint32(o) {
		c = b
		goto a
	}
	C = 0
	if o == C {
		f = C
		goto b
	}
	if o != 0 {
		goto n
	}
o:
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = n
	q = X & 7
	goto c
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(l3) < uint32(g) {
		c = b
		goto a
	}
	r = 0
	if g == r {
		h = r
		goto e
	}
	if g != 0 {
		goto p
	}
q:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = I & 7
	if t == 0 {
		h = s
		goto e
	}
	u = l1 + s - 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	K = J & (int32(-1) << (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	h = L
e:
	v = l3 - h
	if v != 0 {
		goto r
	}
s:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(l3) < uint32(j) {
		c = b
		goto a
	}
	w = 0
	if j == w {
		f = w
		goto b
	}
	if j != 0 {
		goto t
	}
u:
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = i
	q = O & 7
	goto c
p:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	base.MemoryCopy(m, l1, H, g)
	goto q
r:
	base.MemoryFill(m, l1+h, int32(0), v)
	goto s
t:
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	base.MemoryCopy(m, l2, N, j)
	goto u
j:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	base.MemoryCopy(m, l1, Q, k)
	goto k
l:
	base.MemoryFill(m, l1+l, int32(0), B)
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(n)+8))
	base.MemoryCopy(m, l2, W, o)
	goto o
h:
	base.MemoryFill(m, l2+f, int32(255), F)
	goto i
}
func Fn18191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, r, g, s, t, u, h, v, i, w, c, x, y, z, A, B int32
	var C, d, D, E, F, G, j, H, k, I, e, J, K, L, N, l int32
	var O, P, f, Q, R, S, T, n, U, V, b, W, X, Y, Z, o int32
	var aa, ab, ac, ad, ae, af, p, ag int32
	_, _, _, _ = D, Q, X, ac
	if l3 != 0 {
		goto d
	}
	if l4&1 != 0 {
		goto e
	}
	if l4&2 != 0 {
		goto f
	}
	if l4&132 != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1527, 8865070)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 57, 524550, p, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1527, 8865070)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 524550, g, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
e:
	if l2 == 0 {
		goto h
	}
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn17133(m, w, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		d = i
		goto b
	}
	if l5 != 0 {
		goto i
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn16201(m, 11837, l0, 9012212, c, l2, A, 10269, l0+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = base.B2i32(0 < B)
b:
	D = Fn14297(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return d
h:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 786690, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
i:
	y = Fn16019(m, l0+16, l5, l6)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = i
		goto b
	}
	goto j
f:
	if l2 == 0 {
		goto k
	}
	k = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn17133(m, I, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		f = k
		goto c
	}
	if l5 != 0 {
		goto l
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = 0
	O = Fn16201(m, 11838, l0, 9012876, e, l2, N, l, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = base.B2i32(0 < O)
c:
	Q = Fn14297(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return f
k:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 786690, j, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
l:
	K = Fn16019(m, l0+16, l5, l6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		f = k
		goto c
	}
	goto m
g:
	if l2 == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, V, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 0
	aa = Fn16201(m, 11839, l0, 9041746, b, l2, Z, o, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn14297(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return base.B2i32(0 < aa)
n:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 57, 786690, n, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
o:
	X = Fn14297(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
}
func Fn18418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, r, g, s, t, u, h, v, i, w, c, x, y, z, A, B int32
	var C, d, D, E, F, G, j, H, k, I, e, J, K, L, N, l int32
	var O, P, f, Q, R, S, T, n, U, V, b, W, X, Y, Z, o int32
	var aa, ab, ac, ad, ae, af, p, ag int32
	_, _, _, _ = D, Q, X, ac
	if l3 != 0 {
		goto d
	}
	if l4&1 != 0 {
		goto e
	}
	if l4&2 != 0 {
		goto f
	}
	if l4&132 != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1736, 8865263)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 57, 524550, p, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1736, 8865263)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 524550, g, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
e:
	if l2 == 0 {
		goto h
	}
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn17133(m, w, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		d = i
		goto b
	}
	if l5 != 0 {
		goto i
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn16201(m, 11837, l0, 9012212, c, l2, A, 10269, l0+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = base.B2i32(0 < B)
b:
	D = Fn14297(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return d
h:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 786690, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
i:
	y = Fn16019(m, l0+16, l5, l6)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = i
		goto b
	}
	goto j
f:
	if l2 == 0 {
		goto k
	}
	k = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn17133(m, I, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		f = k
		goto c
	}
	if l5 != 0 {
		goto l
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = 0
	O = Fn16201(m, 11838, l0, 9012876, e, l2, N, l, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = base.B2i32(0 < O)
c:
	Q = Fn14297(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return f
k:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 786690, j, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
l:
	K = Fn16019(m, l0+16, l5, l6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		f = k
		goto c
	}
	goto m
g:
	if l2 == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, V, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 0
	aa = Fn16201(m, 11839, l0, 9041746, b, l2, Z, o, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn14297(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return base.B2i32(0 < aa)
n:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 57, 786690, n, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
o:
	X = Fn14297(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
}
func Fn19811(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, e, b, c, j, p, q, f, Q, g, R, h, S, T, U, r int32
	var k, i, s, d, t, V, u, v, w, W, x, y, l, X, z, A int32
	var B, Y, C, D, E, n, Z, F, G, H, aa, I, o, ab, J, K int32
	var L, ac, N, O int32
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(P)
	e = l0 + 2
	b = 4
	for {
		c = l0 + b
		j = 3
		p = b + j
		*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(p)
		q = 4
		f = 2
		Q = b + f
		*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(Q)
		g = 1
		R = b + g
		*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(R)
		*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(b)
		h = b - q
		S = h + j
		*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(S)
		T = h + f
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
		U = h + g
		*(*uint8)(unsafe.Add(a, uint32(c-g))) = uint8(U)
		*(*uint8)(unsafe.Add(a, uint32(c-f))) = uint8(h)
		if p != 255 {
			b = b + 8
			continue
		}
		break
		break
	}
	r = 0
	k = r
	i = 5
	s = r
	for {
		d = l0 + i
		t = d - 3
		V = int32(*(*uint8)(unsafe.Add(a, uint32(l2+k))))
		u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
		v = V + (s + u)
		w = e + v&255
		W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
		*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(W)
		*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(u)
		x = d - 2
		y = k + 1
		if l1 != y {
			l = y
		} else {
			l = 0
		}
		X = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l))))
		z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
		A = X + (v + z)
		B = e + A&255
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
		*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Y)
		*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(z)
		C = 1
		D = d - C
		E = l + C
		if l1 != E {
			n = E
		} else {
			n = 0
		}
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
		F = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
		G = Z + (A + F)
		H = e + G&255
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
		*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aa)
		*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(F)
		I = n + 1
		if l1 != I {
			o = I
		} else {
			o = 0
		}
		ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2+o))))
		J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		K = (ab + (J + G)) & 255
		L = e + K
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ac)
		*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(J)
		N = o + 1
		if l1 != N {
			O = N
		} else {
			O = 0
		}
		if uint32(i-5) < 252 {
			k = O
			i = i + 4
			s = K
			continue
		}
		break
		break
	}
	return
}
func Fn20516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, o, p, q, h, r, s, t, d, u, v, w, x, y, e, z int32
	var A, B, f, C, D, E, F, g, G, H, I, J, K, b int32
	var i, j, k, l, c int64
	_ = A
	if l0 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[94]))
	if p != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[95]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
h:
	if g != 0 {
		b = g
		goto b
	}
d:
	if l1 != 0 {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
l:
	if l3 != 0 {
		goto m
	}
n:
	if l4 != 0 {
		goto o
	}
p:
	if l5 != 0 {
		goto q
	}
e:
	return 0
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(base.B2i32(l3 != 0))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	return b
f:
	n = Fn19943(m, l0, 48)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = n
		goto h
	}
a:
	return 0
g:
	q = *(*int32)(unsafe.Add(a, _consts[96]))
	h = m.T0[q].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(s) <= 47 {
		goto r
	}
s:
	i = *(*int64)(unsafe.Add(a, _consts[98]))
	if i <= 0 {
		goto c
	}
	j = base.I64_extend_i32_s(h)
	k = int64(*(*uint32)(unsafe.Add(a, _consts[99])))
	if i-j <= k {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
c:
	t = *(*int32)(unsafe.Add(a, _consts[95]))
	d = m.T0[t].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[101]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[99]))
	e = w + y
	*(*int32)(unsafe.Add(a, _consts[99])) = e
	z = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(z) < uint32(e) {
		goto u
	}
v:
	A = 25704452
	B = *(*int32)(unsafe.Add(a, _consts[103]))
	f = B + 1
	*(*int32)(unsafe.Add(a, _consts[103])) = f
	C = *(*int32)(unsafe.Add(a, _consts[104]))
	if uint32(f) <= uint32(C) {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = f
	b = d
	goto b
r:
	*(*int32)(unsafe.Add(a, _consts[97])) = 48
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[100])) = 1
	l = *(*int64)(unsafe.Add(a, _consts[105]))
	if l == 0 {
		goto c
	}
	if k < l-j {
		goto c
	}
	goto d
u:
	*(*int32)(unsafe.Add(a, _consts[102])) = e
	goto v
i:
	Fn20133(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
k:
	Fn19924(m, l0, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	Fn20133(m, l0, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto n
o:
	Fn19924(m, l0, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
q:
	Fn20479(m, l0, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn20926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, o, d, h, i, p, q, r, s, f, j, k, t, u, v, w int32
	var g, x, y, z, l, b, A, n, B, C, D, c, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	_, _, _ = C, Q, S
	e = 0
	o = m.G0
	d = o - 32
	m.G0 = d
	if l2 == e {
		f = e
		goto c
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	i = 514
	if h&i != i {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	if p != 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = q
c:
	if l3 == 0 {
		g = e
		goto d
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+16)))
	k = 514
	if j&k != k {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if t != 1 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g = u
d:
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	z = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if y != 0 {
		goto i
	}
	l = 9357320
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	b = Fn20114(m, x, 8571328, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = Fn19988(m, B, b, -1, n, -1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(E) <= uint32(b) {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(F) <= uint32(b) {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(H) {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
b:
	m.G0 = d + 32
	return
e:
	if h&1 != 0 {
		f = 0
		goto c
	}
	r = Fn19937(m, l2, 1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		f = r
		goto c
	}
a:
	return
f:
	if j&1 != 0 {
		g = e
		goto d
	}
	v = Fn19937(m, l3, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = v
	goto d
i:
	l = 9300121
	goto j
g:
	L = *(*int32)(unsafe.Add(a, _consts[94]))
	if L != 0 {
		goto l
	}
m:
	U = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[U].(func(*base.Module, int32))(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if J == 0 {
		goto g
	}
	Fn19923(m, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto b
l:
	N = *(*int32)(unsafe.Add(a, _consts[101]))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 25704416
	R = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = R - O
	S = 25704452
	T = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = T - 1
	goto m
}
func Fn20968(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, W, X, Y, Z, aa, ab, c, ac, ad, p, q, ae, af, r int32
	var s, f, t, ag, ah, ai, u, v, aj, w, x, ak, y, al, am, an int32
	var ao, ap, z, A, aq, ar, as, B, k, C, D, E, F, l, n, G int32
	var H, d, I, at, h, au, J, av, aw, ax, ay, az, g, i, K, aA int32
	var o, aB, aC, aD, aE, aF, aG, aH, L, aI, N, O, P, Q, R, aJ int32
	var S, aK, aL, aM, aN int32
	var e, T, U, aO, aP int64
	var aQ, V float64
	j = m.G0
	b = j + -64
	m.G0 = b
	W = Fn20964(m, l0, l1, l2, j+-48)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto c
	}
d:
	m.G0 = b - -64
	return
b:
	return
c:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	if Y != 0 {
		goto e
	}
	c = j + -48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if ad == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(q-10000) < 4294952583 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = q
	s = ae
	f = af
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if t&1 == 0 {
		goto i
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	ag = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(ag)
j:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+58)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	B = as & -2
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(B)
	aO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aP = base.I64_rem_s(aO+43200000, int64(86400000))
	k = base.I32_wrap_i64(aP)
	C = base.I32_div_s(k, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	D = 60000
	E = base.I32_div_s(k, D)
	F = base.I32_rem_s(base.I32_extend16_s(E), int32(60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_div(base.F64_convert_i32_s(k-E*D), float64(1000))
	l = C
	n = F
	G = B
k:
	H = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(H)
	d = 10
	I = base.I32_div_s(n, d)
	at = base.I32_rem_s(I, d)
	h = 48
	au = at + h
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(au)
	J = base.I32_div_s(l, d)
	av = base.I32_rem_s(J, d)
	aw = av + h
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aw)
	ax = n - I*d + h
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ax)
	ay = l - J*d + h
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ay)
	V = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if G&4 != 0 {
		goto l
	}
	L = base.I32_trunc_sat_f64_s(V)
	aI = base.I32_div_s(L, int32(10))
	N = L
	O = 0
	P = 8
	Q = aI
m:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(O)
	R = 10
	aJ = base.I32_rem_s(N, R)
	S = 48
	aK = aJ + S
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aK)
	aL = base.I32_rem_s(Q, R)
	aM = aL + S
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aM)
	Fn20062(m, l0, b, P, 1, -1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto d
e:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = ab
	n = aa
	G = Z
	goto k
a:
	goto j
i:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ah)
	ai = base.B2i32(f < 3)
	if f < 3 {
		goto n
	}
	u = f
o:
	v = 306001
	aj = base.I32_div_s(u*v+v, int32(10000))
	w = r - ai
	x = 100
	ak = base.I32_div_u_s(w*36525+172251900, x)
	y = (w + 4800) & 65535
	al = base.I32_div_u_s(y, x)
	am = base.I32_div_u_s(y, int32(400))
	T = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(s+aj+ak-al+am+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if an == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+32))
	U = base.I64_extend_i32_s(ao*60000+ap*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(aQ, float64(1000)), float64(0.5))) + T)
	*(*int64)(unsafe.Add(a, uint32(c))) = U
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if z == 0 {
		goto a
	}
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	aq = t&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(c))) = U - base.I64_extend_i32_s(z*60000)
	goto a
f:
	p = 1
	r = 2000
	s = p
	f = p
	goto h
n:
	u = f + 12
	goto o
l:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(az)
	g = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(V, float64(1000)), float64(0.5)))
	i = 10
	K = base.I32_div_s(g, i)
	aA = base.I32_rem_s(K, i)
	o = 48
	aB = aA + o
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aB)
	aC = base.I32_div_s(g, int32(100))
	aD = base.I32_rem_s(aC, i)
	aE = aD + o
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aE)
	aF = g - K*i + o
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aF)
	aG = base.I32_div_s(g, int32(1000))
	aH = base.I32_div_s(g, int32(10000))
	N = aG
	O = 46
	P = 12
	Q = aH
	goto m
}
func Fn21119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, f, u, i, v, j, w, x, y, z, A, c int32
	var B, d, k, l, g, C, n, D, E, F, h, G, H, o, p, I int32
	var J, K, L, N, O, P, Q, R, S, T, U int32
	var e int64
	_, _ = P, R
	q = m.G0
	b = q - 112
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	s = Fn19928(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
c:
	m.G0 = b + 112
	return
h:
	B = Fn28022(m, c)
	a = m.M
	d = B + 1
	if d == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = k + d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l) <= uint32(g) {
		goto i
	}
	if g != 0 {
		goto j
	}
	n = 64
k:
	e = base.I64_extend_i32_s(n)
l:
	if uint64(e) < uint64(base.I64_extend_i32_u(l)) {
		e = e << 1
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = Fn19928(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto e
	}
	h = Fn19932(m, D, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(e)
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = h
	p = H
m:
	if d != 0 {
		goto n
	}
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I + d
d:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J - 1
	K = *(*int32)(unsafe.Add(a, _consts[94]))
	if K != 0 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[T].(func(*base.Module, int32))(m, c)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto c
	}
a:
	return
f:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19933(m, b+8, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(i+v))) = uint8(j)
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w == j {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if x&4 != 0 {
		goto b
	}
	y = Fn19946(m, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
r:
	if c != 0 {
		goto h
	}
	goto g
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = A
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto d
i:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = C
	p = k
	goto m
j:
	n = g
	goto k
n:
	base.MemoryCopy(m, o+p, c, d)
	goto o
p:
	L = *(*int32)(unsafe.Add(a, _consts[101]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 25704416
	Q = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, _consts[99])) = Q - N
	R = 25704452
	S = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = S - 1
	goto q
}
func Fn21282(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) {
	a := m.M
	var r, c, h, i, j, s, k, t, b, u, v, w, d, x, y, z int32
	var A, B, l, C, D, n, E, e, F, o, G, f, H, I, J, K int32
	var L, g, N int32
	var O, p, P, q int64
	r = m.G0
	c = r - 96
	m.G0 = c
	h = l1 << 2
	i = l0 + h
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j == 0 {
		goto g
	}
	b = j
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if u != 0 {
		goto c
	}
	v = Fn20092(m, b, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if x&144 != 0 {
		goto i
	}
	z = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(d))) = l2
d:
	A = Fn19972(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	switch A - 100 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
b:
	if b == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < P {
		goto m
	}
n:
	o = Fn19982(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(H)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	I = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	if o == f {
		goto o
	}
e:
	K = Fn19983(m, e, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
c:
	m.G0 = c + 96
	return
g:
	O = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = O
	s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	k = Fn21278(m, l0, s, c+80)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(i+24))) = k
		b = k
		goto h
	}
a:
	return
i:
	Fn19987(m, d, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
j:
	p = Fn19973(m, b, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p == l3 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = l3
	*(*int64)(unsafe.Add(a, uint32(c+56))) = l2
	if l1 != 0 {
		goto p
	}
	n = 8462755
q:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l2
	Fn21279(m, l0, 9240306, c+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
k:
	if l1 != 0 {
		goto r
	}
	l = 8462755
s:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int64)(unsafe.Add(a, uint32(c))) = l2
	Fn21279(m, l0, 8838012, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
r:
	l = 8890740
	goto s
p:
	n = 8890740
	goto q
l:
	g = 0
	goto f
m:
	Fn19981(m, e, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto n
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if J == 0 {
		g = 0
		goto f
	}
	goto e
	goto e
}
func Fn21589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, b, u, v, w, x, i, y, z, A, j, f, B, g, e, k int32
	var l, n, C, o, D, E, p, F, G, H, I, J, K, L, N, q int32
	var O, P, Q, R, r, s, h, S, T, U, V, W, c, d, X, Y int32
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if u != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2052))
	if w != 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1684)))
	i = 1
	y = x | i
	*(*uint8)(unsafe.Add(a, uint32(l0)+1684)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1700)))
	A = z | i
	*(*uint8)(unsafe.Add(a, uint32(l0)+1700)) = uint8(A)
	j = 0
	c = j
	d = j
a:
	X = *(*int32)(unsafe.Add(a, _consts[108]))
	m.T0[X].(func(*base.Module, int32))(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	m.G0 = b + 16
	return d
d:
	if l5 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	f = Fn21687(m, 8560022, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if f != 0 {
		g = f
		e = f
		goto e
	}
	c = 0
	d = 27
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	if v != 0 {
		goto d
	}
	goto j
e:
	k = l0 + 1688
	l = l0 + 1672
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+1676))
	if C != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1676)) = n
f:
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if o == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+1692))
	if D != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1692)) = o
g:
	if l6 == 0 {
		goto l
	}
m:
	p = Fn21590(m, l0, l1, k, l2, g, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if p == 0 {
		goto h
	}
	c = e
	d = p
	goto a
k:
	g = l4
	e = 0
	goto e
b:
	return 0
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2052))
	if I == 0 {
		goto n
	}
o:
	O = Fn21590(m, l0, l1, l, l2, g, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1684)))
	s = Q
	h = O
p:
	if s&3 != 2 {
		goto q
	}
	switch l3 {
	case 0, 5:
		goto c
	default:
	}
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	U = T | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(U)
	c = e
	d = h
	goto a
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1700)))
	H = G | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1700)) = uint8(H)
	goto h
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	if E&2 == 0 {
		goto s
	}
	goto m
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1684)))
	r = R | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1684)) = uint8(r)
	s = r
	h = 0
	goto p
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1031)))
	if J&64 != 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+1536))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	N = Fn21756(m, K, L)
	a = m.M
	q = N
v:
	if q == 0 {
		goto t
	}
	goto o
u:
	q = 1
	goto v
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	W = V & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(W)
	c = e
	d = h
	goto a
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1700)))
	if S&3 != 2 {
		goto c
	}
	switch l3 {
	case 0, 5:
		goto c
	default:
		goto r
	}
}
func Fn22025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, g, h, i, d, r, s, j, t, u, v, w, x, e, y int32
	var z, k, A, B, C, D, l, n, f, E, o, F, G, H, I, p int32
	var b int32
	var J, K int64
	q = m.G0
	c = q - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if g == 0 {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if J != 0 {
		goto d
	}
	h = l1 - -64
	K = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+196)))
	i = l1 + 128
	d = Fn22026(m, l0, h, g, K, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if d != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	e = Fn22027(m, h, l0, l1+200, x, i, c+44)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if e != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	if l != n {
		goto g
	}
	p = 0
	base.MemoryFill(m, l1+192, p, int32(136))
	b = p
a:
	m.G0 = c + 48
	return b
c:
	b = 0
	goto a
d:
	b = 81
	goto a
b:
	return 0
e:
	if l0 == 0 {
		b = d
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if s&8 == 0 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if j != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[109]))
	if v <= 0 {
		b = d
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	Fn21528(m, l0, 8962889, c+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = d
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if t <= 0 {
		b = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[109]))
	if 0 < u {
		goto i
	}
	b = d
	goto a
f:
	if l0 == 0 {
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
		goto j
	}
	C = *(*int32)(unsafe.Add(a, _consts[109]))
	if C <= 0 {
		b = e
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	Fn21528(m, l0, 8962848, c+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = e
	goto a
j:
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if A <= 0 {
		b = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[109]))
	if 0 < B {
		goto k
	}
	b = e
	goto a
g:
	f = 55
	if l0 == 0 {
		b = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if E&8 == 0 {
		b = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if o != 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, _consts[109]))
	if H <= 0 {
		b = f
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	Fn21528(m, l0, 9227367, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	b = f
	goto a
l:
	F = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if F <= 0 {
		b = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[109]))
	if 0 < G {
		goto m
	}
	b = f
	goto a
}
func Fn22322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, p, q, r, s, t, u, v, w, x, y, c, f, j, b, e int32
	var z, A, B, C, D, g, h, E, F, G, H, k, I, J, K, l int32
	var d, n, L, N, O, P, Q, R, S, T, o, U, V, W int32
	i = 0
	if l0 != 0 {
		goto f
	}
g:
	return
h:
	Fn22232(m, l0, 8832633)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if p&4 == 0 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if q != 3 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	if r < s {
		goto c
	}
	Fn22236(m, l0, 8787129)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	if l1 != 0 {
		goto i
	}
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = T | 8
	o = 0
	Fn22325(m, l0, 1229278788, o, o)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l0)+216))
		*(*int32)(unsafe.Add(a, uint32(l0)+216)) = V | 16
		goto g
	}
a:
	return
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if u&2 == 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if v&2 != 0 {
		goto d
	}
	Fn22334(m, l0, l1+100)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if 0 < x {
		goto k
	}
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if N&1 == 0 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if O&64 != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	Fn22330(m, l0, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	Fn22321(m, l0, l1, 8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	c = i
	f = y
	j = i
m:
	b = c + f
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < e {
		goto n
	}
	if 0 <= e {
		goto o
	}
	if e != -1 {
		d = f
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	J = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn22331(m, l0, I, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(l+c))) = -3
	d = l
b:
	n = j + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if n < L {
		c = c + 28
		f = d
		j = n
		goto m
	}
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	A = *(*int32)(unsafe.Add(a, uint32(b+20)))
	B = *(*int32)(unsafe.Add(a, uint32(b+24)))
	C = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn22333(m, l0, e, z, A, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	h = g + c
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != -1 {
		*(*int32)(unsafe.Add(a, uint32(h))) = -2
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -3
	d = g
	goto b
o:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn22332(m, l0, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(k+c))) = -2
	d = k
	goto b
}
func Fn22463(m *base.Module, l0 int32) {
	a := m.M
	var b, D, E, F, G, H, I, i, n, o, J, K, L, p, q, N int32
	var j, O, r, P, Q, R, S, k, e, s, c, t, u, T, U, v int32
	var V, W, f, w, x, l, y, X, Y, d, z, Z, aa, A, ab, ac int32
	var B, ad, g, ae, af, ag, C, h, ah, ai int32
	b = 0
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < b {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if G != 0 {
		j = b
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if H <= 0 {
		j = b
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = I + 16
	n = b
	o = b
g:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	K = Fn22465(m, l0, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = K + n
	q = o + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q < N {
		i = i + 84
		n = p
		o = q
		goto g
	}
	j = base.B2i32(p != 0)
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if O == 0 {
		goto h
	}
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if ac != 0 {
		goto j
	}
	B = 201
k:
	Fn22466(m, l0, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
l:
	ai = m.G0
	m.G0 = ai + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	Fn22466(m, l0, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto l
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if ae != 0 {
		h = r
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if ag != 0 {
		h = 195
		goto b
	}
	if g != 0 {
		goto m
	}
	C = 193
n:
	h = C
	goto b
h:
	r = 194
	P = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if P != 0 {
		h = r
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if R != 0 {
		g = b
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if S != 8 {
		g = b
		goto c
	}
	k = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e <= 0 {
		d = k
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e == 1 {
		goto o
	}
	c = s
	t = k
	u = e & 2147483646
p:
	T = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if T <= 1 {
		goto q
	}
r:
	v = 0
s:
	V = *(*int32)(unsafe.Add(a, uint32(c+104)))
	if V <= 1 {
		goto t
	}
u:
	f = 0
v:
	w = c + 168
	x = u - 2
	if x != 0 {
		c = w
		t = f
		u = x
		goto p
	}
	if e&1 == 0 {
		d = f
		goto d
	}
	l = w
	y = f
w:
	X = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if X <= 1 {
		goto x
	}
y:
	d = 0
d:
	if d&j == 0 {
		g = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 75
	Z = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.T0[Z].(func(*base.Module, int32, int32))(m, l0, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if ab == A {
		g = A
		goto c
	}
	goto i
o:
	l = s
	y = k
	goto w
q:
	U = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if U < 2 {
		v = t
		goto s
	}
	goto r
t:
	W = *(*int32)(unsafe.Add(a, uint32(c+108)))
	if W < 2 {
		f = v
		goto v
	}
	goto u
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if Y < 2 {
		d = y
		goto d
	}
	goto y
j:
	B = 202
	goto k
m:
	C = 192
	goto n
}
func Fn22591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, H, t, g, h, i, u, v, j, c, b, w, k, x, f, l int32
	var y, n, z, o, p, A, q, B, C, r, d, D, s, I, E, F int32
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
	I = 65535
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(s)
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(d+E))) = uint16(s)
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
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	x = 6
	f = 65535
	*(*uint16)(unsafe.Add(a, uint32(b+x))) = uint16(f)
	l = 4
	*(*uint16)(unsafe.Add(a, uint32(b+l))) = uint16(k)
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(k)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(c+y))))
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(n)
	z = 8
	*(*uint16)(unsafe.Add(a, uint32(b+z))) = uint16(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c+l))))
	*(*uint16)(unsafe.Add(a, uint32(b+22))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+20))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+18))) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b+16))) = uint16(o)
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(b+28))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(p)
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
func Fn23535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, c, b, t, u, f, g, v, L, w, h, x, i, y, N int32
	var O, z, P, j, A, d, k, B, C, D, l, n, E, Q, F, e int32
	var G, H, o, R, S, T, p, I, J, K, q int32
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	c = r
	b = r
g:
	if c != 0 {
		goto h
	}
	f = 0
i:
	g = s + 16 + f<<4
	v = f
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	w = 1
	h = v + w
	switch L - w {
	case 0:
		goto c
	default:
		g = g + 16
		v = h
		goto j
	case 4:
		goto k
	}
b:
	return q
l:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = K
	q = K
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(s+c<<4)+12))
	if c < t {
		goto m
	}
	u = c
n:
	f = u
	goto i
m:
	u = t
	goto n
d:
	goto l
o:
	c = h
	b = b + 1
	goto g
c:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	i = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if i == x {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if b <= O {
		A = i
		goto q
	}
	z = Fn25473(m, i, b<<2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = b
	j = z
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = j
	A = j
q:
	d = 0
	k = A
s:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if d != 0 {
		goto t
	}
	l = 0
u:
	n = B + l<<4 + 16
	E = l
v:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	F = 1
	e = E + F
	switch Q - F {
	case 0:
		q = k
		goto b
	default:
		n = n + 16
		E = e
		goto v
	case 4:
		goto w
	}
k:
	if -2 < h-1 {
		goto o
	}
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = b
	y = Fn25472(m, b<<2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if y != 0 {
		j = y
		goto r
	}
	goto d
a:
	return 0
t:
	C = *(*int32)(unsafe.Add(a, uint32(B+d<<4)+12))
	if d < C {
		goto x
	}
	D = d
y:
	l = D
	goto u
x:
	D = C
	goto y
w:
	if e-1 < -1 {
		q = k
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if H == G {
		p = G
		goto e
	}
	o = Fn26443(m, H, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if o != 0 {
		goto z
	}
f:
	p = 0
e:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(J+I<<2))) = p
	d = e
	k = J
	goto s
z:
	S = Fn12170(m, o, 23897672, 23907780, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		p = o
		goto e
	}
	goto f
	goto f
}
func Fn23560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, x, b, d, l, c, h, n, y, i, j, z, o, A, B, p int32
	var q, C, r, s, D, E, t, u, e, F, G, v, H, I, J, K int32
	var L, N, O, P, Q, R, k, w, g int32
	var S, T int64
	_ = O
	f = 0
	x = m.G0
	b = x - 96
	m.G0 = b
	d = f
	l = f
	c = f
	h = f
	n = f
f:
	if d != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if r < 0 {
		goto h
	}
	s = r >> 5
i:
	if s <= 0 {
		g = c
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	S = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn23561(m, b+16, b, l0, l5)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < D {
		g = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e == -15 {
		goto j
	}
	v = l2 + c
	if e < 0 {
		goto k
	}
	Q = Fn23279(m, l1, v, t, l4, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	k = Q
d:
	w = k + c
	if 0 <= u {
		d = u
		l = e
		c = w
		h = E
		n = t
		goto f
	}
	g = w
b:
	m.G0 = b + 96
	return g
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	switch h {
	case 0:
	default:
		goto a
	case 2:
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if p < 0 {
		goto m
	}
	q = p >> 5
n:
	if d < q {
		goto a
	}
	g = c
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if i < 0 {
		goto o
	}
	j = i >> 5
p:
	if uint32(j) <= uint32(d) {
		goto a
	}
	if d != j-1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i&2 != 0 {
		goto q
	}
	o = z
r:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+o))))
	if A != 39 {
		goto a
	}
	g = c
	goto b
o:
	j = y
	goto p
q:
	o = l0 + 6
	goto r
m:
	q = B
	goto n
h:
	s = C
	goto i
j:
	F = Fn23279(m, l1, l2+c, 65533, 39, l5)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		k = F
		goto d
	}
c:
	return 0
k:
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, b+16, l3, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if uint32(e) < 4294967281 {
		goto e
	}
	if int32(base.Ui32(int32(32737))>>(uint(e+15)%32))&1 == 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[110]))))
	L = Fn23281(m, l1, v, b+16, K, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = Fn26714(m, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	k = L
	goto d
}
func Fn24307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, h, x, y, z, e, A, B, C, D, l, n, i, E, o int32
	var F, G, p, H, q, r, f, b, s, t, g, j, I, J, K, L int32
	var N, O, k, u, v, P, Q, R, w, S, T, U int32
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23929628
	d = m.G0
	c = d + -64
	m.G0 = c
	if l0 == l1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto f
	}
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	if l < n {
		goto b
	}
	i = l0 + 12
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 0 {
		goto c
	}
	o = Fn25472(m, 212)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = Fn24308(m, o, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	q = *(*int32)(unsafe.Add(a, uint32(p)+208))
	if q <= 0 {
		goto c
	}
	r = q
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = r
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto b
	}
	b = d + -56
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	t = d + -44
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	g = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if 4 <= g {
		goto j
	}
	k = g
	u = t
k:
	v = k * 12
	if v != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
n:
	Fn24164(m, d+-4, d+-56, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if S == w {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn25474(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	return l0
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, h)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto e
	}
a:
	return 0
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A != 0 {
		goto o
	}
p:
	Fn24939(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
o:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn25474(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto p
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	r = 7
	goto i
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	goto n
j:
	j = Fn25472(m, g*12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if j == 0 {
		goto q
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J != 0 {
		goto r
	}
s:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	O = *(*int32)(unsafe.Add(a, uint32(f)+48))
	k = O
	u = j
	goto k
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn25474(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto s
l:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, u, P, v)
	goto m
}
func Fn24325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, af, b, ag, B, ah, ai, p, aj, ak, al, am, an, C, ao, c int32
	var D, E, ap, q, aq, ar, r, as, at, au, av, aw, F, ax, d, s int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, t int32
	var aM, u, aN, G, H, I, J, aO, K, i, L, N, aP, O, aQ, P int32
	var v, aR, w, Q, aS, R, aT, S, l, aU, aV, aW, aX, aY, f, aZ int32
	var x, a0, y, a1, T, U, V, W, a2, X, j, Y, Z, a3, aa, a4 int32
	var ab, z, a5, A, ac, a6, ad, a7, ae, n, a8, o, a9, ba, bb, g int32
	var bc, bd, be, h int32
	k = 0
	af = m.G0
	b = af - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l0 == l1 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < ag {
		h = k
		goto b
	}
	B = Fn25472(m, 136)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if B == 0 {
		h = k
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = Fn24323(m, B, ai, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak <= 0 {
		c = p
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.T0[am].(func(*base.Module, int32))(m, p)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ao <= C {
		c = C
		goto i
	}
	h = k
b:
	m.G0 = b + 16
	return h
m:
	h = 1
	goto b
a:
	return 0
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 0 < D {
		goto n
	}
	E = Fn25472(m, 136)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if E == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = Fn24323(m, E, ar, b+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if at <= 0 {
		d = r
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.T0[av].(func(*base.Module, int32))(m, r)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax <= F {
		d = F
		goto j
	}
	g = 0
c:
	if c == 0 {
		h = g
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.T0[bd].(func(*base.Module, int32))(m, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	h = g
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	g = 0
	goto c
o:
	q = 0
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q < aq {
		g = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	g = q
	goto c
j:
	s = 0
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, b+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, d, b+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aA != aE {
		o = s
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+32))
	m.T0[aH].(func(*base.Module, int32, int32))(m, c, b+12)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	e = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, b+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if e != 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+32))
	m.T0[aV].(func(*base.Module, int32, int32))(m, d, b+12)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
r:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	f = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, d, b+12)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if f != 0 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = base.B2i32(a8 <= 0)
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.T0[ba].(func(*base.Module, int32))(m, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	g = o
	goto c
q:
	t = 0
	aM = m.G0
	u = aM - 16
	m.G0 = u
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if G < t {
		goto t
	}
	H = G >> 5
u:
	I = 23929682
	J = 0
	aO = Fn26728(m, e, t, H, I, J, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = I
	if aO == J {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K == 0 {
		l = t
		goto e
	}
	i = K
v:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	if L&1 != 0 {
		goto w
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if O&1 != 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	P = base.I32_extend16_s(L)
	if P < 0 {
		goto x
	}
	v = P >> 5
y:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = base.I32_extend16_s(O)
	if w < 0 {
		goto z
	}
	Q = w >> 5
A:
	if v != Q {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if w&2 != 0 {
		goto B
	}
	R = aS
C:
	aT = Fn26726(m, i+4, R, v)
	a = m.M
	if aT != 0 {
		goto k
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if S != 0 {
		i = S
		goto v
	}
	l = 0
e:
	m.G0 = u + 16
	if l != 0 {
		goto p
	}
	o = s
	goto d
t:
	H = aN
	goto u
k:
	l = 1
	goto e
w:
	N = 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aP&N != 0 {
		l = N
		goto e
	}
	goto f
x:
	v = aQ
	goto y
z:
	Q = aR
	goto A
B:
	R = e + 6
	goto C
s:
	x = 0
	a0 = m.G0
	y = a0 - 16
	m.G0 = y
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if T < x {
		goto D
	}
	U = T >> 5
E:
	V = 23929682
	W = 0
	a2 = Fn26728(m, f, x, U, V, W, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = V
	if a2 == W {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X == 0 {
		n = x
		goto g
	}
	j = X
F:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(j)+8)))
	if Y&1 != 0 {
		goto G
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if aa&1 != 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ab = base.I32_extend16_s(Y)
	if ab < 0 {
		goto H
	}
	z = ab >> 5
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = base.I32_extend16_s(aa)
	if A < 0 {
		goto J
	}
	ac = A >> 5
K:
	if z != ac {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if A&2 != 0 {
		goto L
	}
	ad = a6
M:
	a7 = Fn26726(m, j+4, ad, z)
	a = m.M
	if a7 != 0 {
		goto l
	}
h:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if ae != 0 {
		j = ae
		goto F
	}
	n = 0
g:
	m.G0 = y + 16
	if n != 0 {
		goto r
	}
	o = s
	goto d
D:
	U = a1
	goto E
l:
	n = 1
	goto g
G:
	Z = 1
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a3&Z != 0 {
		n = Z
		goto g
	}
	goto h
H:
	z = a4
	goto I
J:
	ac = a5
	goto K
L:
	ad = f + 6
	goto M
}
func Fn24484(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, f, l, c, g, d, B, b, C, n, o, D, E, F, G, H int32
	var I, J, K, L, h, p, N, O, P, q, Q, R, r, S, i, e int32
	var s, t, j, u, v, T, w, U, V, W, X, Y, k, x, Z, aa int32
	var ab, ac, y, z int32
	var ad, ae, af int64
	_, _, _, _, _, _ = D, G, J, Q, W, ab
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	f = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if f == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto c
	}
	c = l
	g = f + 4
d:
	d = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if n < d {
		goto e
	}
	o = n >> 5
f:
	D = Fn26753(m, l0, c+4, d, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(F)
	G = Fn26695(m, l0, b+6, 0, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(I)
	J = Fn26695(m, l0, b+8, 0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if L != 0 {
		goto g
	}
h:
	i = d
i:
	e = *(*int32)(unsafe.Add(a, uint32(c+80+i<<2)))
	if e == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(ad+4) <= 2 {
		goto j
	}
	Fn24281(m, e, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aa)
	ab = Fn26695(m, l0, b+14, 0, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	y = i + 1
	if y != 6 {
		i = y
		goto i
	}
	m.G0 = b + 16
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z != 0 {
		c = z
		g = g + 4
		goto d
	}
c:
	return
e:
	o = C
	goto f
a:
	return
g:
	h = 0
	p = d
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)+68))
	O = *(*int32)(unsafe.Add(a, uint32(N+h)))
	Fn24281(m, O, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(q)
	Q = Fn26695(m, l0, b+q, 0, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = p + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(r) < uint32(S) {
		h = h + 4
		p = r
		goto k
	}
	goto h
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if s == 0 {
		goto b
	}
	t = 0
	j = t
	u = t
	v = s
l:
	T = *(*int32)(unsafe.Add(a, uint32(c)+108))
	w = *(*int32)(unsafe.Add(a, uint32(T+j)))
	ae = *(*int64)(unsafe.Add(a, uint32(w)))
	af = *(*int64)(unsafe.Add(a, uint32(e)))
	if ae == af {
		goto m
	}
	k = v
n:
	x = u + 1
	if uint32(x) < uint32(k) {
		j = j + 4
		u = x
		v = k
		goto l
	}
	goto b
m:
	Fn24281(m, w, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(V)
	W = Fn26695(m, l0, b+12, 0, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+112))
	k = Y
	goto n
}
func Fn25309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, j, C, D, f, E, F, k, l, c, G, s, H, I, J int32
	var d, g, K, L, h, N, O, i, n, P, Q, t, R, o, u, S int32
	var v, T, w, U, x, y, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var z, e, p, q, A, r, af, ag, ah, ai, aj int32
	_, _, _, _ = O, Y, aa, ai
	B = m.G0
	b = B - 144
	m.G0 = b
	j = Fn26578(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	f = Fn25472(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 23947764
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c = b + 76
	G = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	s = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if s == 0 {
		goto f
	}
	I = 104
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if l < k {
		goto h
	}
	A = l
	r = k
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = A
	af = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = r
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ag + (r - af)
	Fn25474(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn26714(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	return
a:
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = D
	goto b
e:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = F
	goto b
f:
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(H)
	goto g
h:
	d = l
	g = k
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+40))
	h = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	O = base.B2i32(uint32(h) < 65536)
	if uint32(h) < 65536 {
		goto k
	}
	i = 2
l:
	n = Fn26565(m, h, 2, f, j, b+68)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if n <= 0 {
		e = g
		p = i
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 < Q {
		e = g
		p = i
		goto c
	}
	if uint32(h) < 65536 {
		goto m
	}
	t = -2
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if o < 0 {
		goto o
	}
	u = o >> 5
p:
	if 4 <= uint32(u) {
		goto q
	}
r:
	v = Fn26705(m, b+4, f, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if x < w {
		goto s
	}
	y = x >> 5
t:
	V = Fn26753(m, c, v, w, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 125
	*(*uint16)(unsafe.Add(a, uint32(b)+142)) = uint16(X)
	Y = Fn26695(m, V, b+142, 0, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn26714(m, v)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	m.T0[ad].(func(*base.Module, int32, int32, int32, int32))(m, l1, d, d+i, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	z = n + 4
	e = z + (g + t)
	p = z
c:
	q = d + p
	if q < e {
		d = q
		g = e
		goto j
	}
	A = q
	r = e
	goto i
k:
	i = 1
	goto l
m:
	t = -1
	goto n
o:
	u = R
	goto p
q:
	S = o&31 | 96
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(S)
	goto r
s:
	y = U
	goto t
}
func Fn25533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, s, t, u, v, w, x, d, e, f, y, z, A, B int32
	var C, D, E, F, g, h, i, G, H, I, J, K, L, j, b, N int32
	var k, O, P, c, Q, l, R, n, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p <= 0 {
		goto i
	}
	o = 0
j:
	return o
i:
	switch l0 - 2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I <= 0 {
		goto p
	}
	n = 0
q:
	o = n
	goto j
o:
	G = Fn25691(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return G
n:
	A = *(*int32)(unsafe.Add(a, _consts[111]))
	if A == 2 {
		goto b
	}
	B = Fn26563(m, 25708156)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	Fn25527(m, 8969432, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[112])) = E
	Fn26564(m, 25708156)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, _consts[113]))
	if h != 0 {
		goto r
	}
	i = 0
s:
	return i
m:
	y = Fn25689(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
l:
	s = *(*int32)(unsafe.Add(a, _consts[111]))
	if s == 2 {
		goto d
	}
	t = Fn26563(m, 25708156)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	Fn25527(m, 8969432, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[112])) = w
	Fn26564(m, 25708156)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	e = *(*int32)(unsafe.Add(a, _consts[113]))
	if e != 0 {
		goto t
	}
	f = 0
u:
	return f
k:
	q = Fn25690(m, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return q
	}
a:
	return 0
d:
	d = *(*int32)(unsafe.Add(a, _consts[112]))
	if d <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
t:
	f = e + 16
	goto u
b:
	g = *(*int32)(unsafe.Add(a, _consts[112]))
	if g <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto c
r:
	i = h + 4
	goto s
p:
	J = *(*int32)(unsafe.Add(a, _consts[114]))
	if J == 2 {
		goto f
	}
	K = Fn26563(m, 25708476)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < j {
		c = j
		goto g
	}
	b = Fn25472(m, 4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if b == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 23970600
	Fn26192(m, 15, 17567)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = P
g:
	*(*int32)(unsafe.Add(a, _consts[116])) = c
	Fn26564(m, 25708476)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	R = *(*int32)(unsafe.Add(a, _consts[115]))
	n = R
	goto q
f:
	l = *(*int32)(unsafe.Add(a, _consts[116]))
	if l <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto h
v:
	k = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, _consts[115])) = 0
	c = k
	goto g
}
func Fn25654(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aL, aM, aN, S, x, aO, T, c, aP, U, y, aQ, V, d, z, W int32
	var aR, A, X, Y, Z, B, aa, e, aS, ab, ac, f, g, ad, C, aT int32
	var ae, h, aU, af, D, aV, ag, i, E, ah, aW, F, ai, aj, ak, G int32
	var al, j, aX, am, an, k, l, ao, n, ap, H, aq, ar, as, o, b int32
	var at, p, aY, au, I, aZ, av, q, J, aw, a0, K, ax, ay, az, L int32
	var aA, r, a1, aB, aC, s, N, t, u, O, a2, P, aD, a3, aE, aF int32
	var a4, aG, v, w, Q, a5, R, aH, a6, aI, aJ, a7, aK int32
	_ = aM
	if l0 == 0 {
		goto g
	}
	aM = Fn26720(m, l1, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	S = 64
	x = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if T < x {
		goto h
	}
	c = T >> 5
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if U&2 != 0 {
		goto j
	}
	y = aP
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = base.I32_extend16_s(U)
	if V < 0 {
		goto l
	}
	d = V >> 5
m:
	if x < d {
		goto n
	}
	z = d
o:
	W = 0
	aR = m.G0
	A = aR - 16
	m.G0 = A
	*(*uint16)(unsafe.Add(a, uint32(A)+14)) = uint16(S)
	X = d - z
	if c < X {
		goto p
	}
	Y = X
q:
	Z = 0
	if Z <= c {
		goto r
	}
	B = Z
s:
	if B <= 0 {
		f = W
		goto b
	}
	aa = B << 1
	e = y + z<<1
t:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if S == aS {
		goto u
	}
	ab = 2
	ac = aa - ab
	if ac != 0 {
		aa = ac
		e = e + ab
		goto t
	}
	f = W
b:
	m.G0 = A + 16
	if f != 0 {
		goto v
	}
	g = -1
w:
	ad = 46
	C = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ae < C {
		goto x
	}
	h = ae >> 5
y:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if af&2 != 0 {
		goto z
	}
	D = aU
A:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = base.I32_extend16_s(af)
	if ag < 0 {
		goto B
	}
	i = ag >> 5
C:
	if C < i {
		goto D
	}
	E = i
E:
	ah = 0
	aW = m.G0
	F = aW - 16
	m.G0 = F
	*(*uint16)(unsafe.Add(a, uint32(F)+14)) = uint16(ad)
	ai = i - E
	if h < ai {
		goto F
	}
	aj = ai
G:
	ak = 0
	if ak <= h {
		goto H
	}
	G = ak
I:
	if G <= 0 {
		k = ah
		goto c
	}
	al = G << 1
	j = D + E<<1
J:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if ad == aX {
		goto K
	}
	am = 2
	an = al - am
	if an != 0 {
		al = an
		j = j + am
		goto J
	}
	k = ah
c:
	m.G0 = F + 16
	if k != 0 {
		goto L
	}
	l = -1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if l < g {
		goto N
	}
	ap = g
O:
	if l < 0 {
		goto P
	}
	H = ap
Q:
	if 0 <= H {
		goto R
	}
	aq = n >> 5
	if n < 0 {
		goto S
	}
	ar = aq
T:
	as = aq
	o = ar
U:
	b = 0
	at = 95
	if n < b {
		goto V
	}
	p = as
W:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if au&2 != 0 {
		goto X
	}
	I = aY
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = base.I32_extend16_s(au)
	if av < 0 {
		goto Z
	}
	q = av >> 5
aa:
	if b < q {
		goto ab
	}
	J = q
ac:
	aw = 0
	a0 = m.G0
	K = a0 - 16
	m.G0 = K
	*(*uint16)(unsafe.Add(a, uint32(K)+14)) = uint16(at)
	ax = q - J
	if p < ax {
		goto ad
	}
	ay = ax
ae:
	az = 0
	if az <= p {
		goto af
	}
	L = az
ag:
	if L <= 0 {
		s = aw
		goto d
	}
	aA = L << 1
	r = I + J<<1
ah:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if at == a1 {
		goto ai
	}
	aB = 2
	aC = aA - aB
	if aC != 0 {
		aA = aC
		r = r + aB
		goto ah
	}
	s = aw
d:
	m.G0 = K + 16
	if s != 0 {
		goto aj
	}
	N = -1
ak:
	if N < 0 {
		goto al
	}
	t = N
am:
	if 0 < t {
		goto an
	}
	v = b
ao:
	if v < o {
		goto ap
	}
aq:
	return
g:
	Fn26696(m, l1)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		return
	}
a:
	return
h:
	c = aO
	goto i
j:
	y = l1 + 6
	goto k
l:
	d = aQ
	goto m
n:
	z = x
	goto o
p:
	Y = c
	goto q
r:
	B = Y
	goto s
u:
	f = e
	goto b
v:
	g = (f - y) >> 1
	goto w
x:
	h = aT
	goto y
z:
	D = l1 + 6
	goto A
B:
	i = aV
	goto C
D:
	E = C
	goto E
F:
	aj = h
	goto G
H:
	G = aj
	goto I
K:
	k = j
	goto c
L:
	l = (k - D) >> 1
	goto M
N:
	ap = l
	goto O
P:
	H = g
	goto Q
R:
	as = n >> 5
	o = H
	goto U
S:
	ar = ao
	goto T
V:
	p = ao
	goto W
X:
	I = l1 + 6
	goto Y
Z:
	q = aZ
	goto aa
ab:
	J = b
	goto ac
ad:
	ay = p
	goto ae
af:
	L = ay
	goto ag
ai:
	s = r
	goto d
aj:
	N = (s - I) >> 1
	goto ak
al:
	t = o
	goto am
an:
	u = b
	O = 0
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if P < 0 {
		goto as
	}
	aD = P >> 5
at:
	if uint32(aD) <= uint32(u) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if P&2 != 0 {
		goto au
	}
	aE = a3
av:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE+O))))
	if 25 < uint32((aF-65)&65535) {
		goto e
	}
	Fn26749(m, l1, u, (aF|32)&65535)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
e:
	aG = u + 1
	if t != aG {
		u = aG
		O = O + 2
		goto ar
	}
	v = t
	goto ao
as:
	aD = a2
	goto at
au:
	aE = l1 + 6
	goto av
ap:
	w = v
	Q = v << 1
aw:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if R < 0 {
		goto ax
	}
	aH = R >> 5
ay:
	if uint32(aH) <= uint32(w) {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if R&2 != 0 {
		goto az
	}
	aI = a6
aA:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+Q))))
	if 25 < uint32((aJ-97)&65535) {
		goto f
	}
	Fn26749(m, l1, w, (aJ-32)&65535)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
f:
	aK = w + 1
	if o != aK {
		w = aK
		Q = Q + 2
		goto aw
	}
	goto aq
ax:
	aH = a5
	goto ay
az:
	aI = l1 + 6
	goto aA
}
func Fn25756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var F, c, d, G, k, r, H, I, s, t, e, h, J, K, l, L int32
	var u, N, v, w, p, x, y, O, q, z, A, P, B, Q, C, R int32
	var D, S, n, i, b, o, T, j, f, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, E, g int32
	F = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < F {
		goto h
	}
	if uint32(l2) <= uint32(l1) {
		g = l1
		goto a
	}
	c = l1
d:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if l3 != 0 {
		goto i
	}
j:
	k = c + 2
	if d&63488 != 55296 {
		goto k
	}
	if d&1024 != 0 {
		goto b
	}
	if l2 == k {
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if s&64512 != 56320 {
		goto b
	}
	t = c + 4
	e = d<<10 + s - 56613888
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if J <= e {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+22)))
	if L != 0 {
		goto m
	}
	u = 2040
n:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l+e>>14<<1+u))))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l+int32(uint32(e)>>8)&62+N<<1))))
	w = v & 65535
	p = int32(uint32(e) >> 4)
	x = p & 31
	if 0 <= v {
		goto o
	}
	q = 1
	z = 2
	A = l + w&32767<<(uint(q)%32) + p&24<<(uint(q)%32) + int32(uint32(x)>>(uint(z)%32))&6
	P = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	B = p & 7 << (uint(q) % 32)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(A+B)+2)))
	C = P<<(uint(B+z)%32)&196608 | Q
p:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = R
	i = e
	b = t
	o = C + e&15
c:
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(T+o<<1))))
	if l3 != 0 {
		goto q
	}
	Z = Fn25755(m, l0, i, j&65535, l5, l6)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	if Z != 0 {
		goto f
	}
	return 0
h:
	return 0
a:
	return g
r:
	g = b
	goto a
i:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if uint32(d) < uint32(G) {
		g = c
		goto a
	}
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H+int32(uint32(d)>>5)&2046))))
	n = r
	i = d
	b = k
	o = I + d&63
	goto c
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(a, uint32(D)+12))
	n = D
	i = d
	b = k
	o = S - 1
	goto c
l:
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = h
	i = e
	b = t
	o = K - 2
	goto c
m:
	u = 128
	goto n
o:
	y = 1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l+x<<(uint(y)%32)+w<<(uint(y)%32)))))
	C = O
	goto p
f:
	if uint32(b) < uint32(l2) {
		c = b
		goto d
	}
	goto r
s:
	if j&1 == 0 {
		goto f
	}
	if l4 == 0 {
		goto t
	}
	if f == 1 {
		goto u
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(f) < uint32(ab) {
		goto g
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(ac) <= uint32(f) {
		goto g
	}
	E = base.B2i32(uint32(j&6) < 3)
v:
	if E != 0 {
		goto w
	}
	if uint32(b) < uint32(l2) {
		c = b
		goto d
	}
	g = b
	goto a
q:
	f = j & 65535
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(f) < uint32(U) {
		g = c
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(V) <= uint32(f) {
		goto x
	}
y:
	X = Fn25755(m, l0, i, f, l5, l6)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	if X != 0 {
		goto s
	}
	return 0
x:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(f) < uint32(W) {
		g = c
		goto a
	}
	goto y
e:
	return 0
t:
	return b
u:
	return b
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad+j&65534))))
	E = base.B2i32(uint32(ae) < 512)
	goto v
w:
	return b
}
func Fn25766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, e, f, n, P, o, p, Q, q, R, S, T, r, U, s int32
	var t, V, u, v, W, w, x, c, X, Y, y, z, A, h, Z, aa int32
	var g, ab, B, ac, C, D, i, E, F, ad, j, G, H, ae, I, af int32
	var J, K, ag, L, ah, ai, aj, ak, al, d, am, an, N, ao, O, ap int32
	var aq, k int32
	l = 1
	if l1 == l2 {
		k = l
		goto c
	}
	b = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	e = b & 255
	if 0 <= b {
		d = e
		goto b
	}
	f = l1 + 1
	if f == l2 {
		goto a
	}
	if 4294967264 <= uint32(b) {
		goto d
	}
	if uint32(b) < 4294967234 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	L = (ag ^ -128) & 255
	if 63 < uint32(L) {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai+e&31<<1))))
	d = aj + L
b:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(an+d<<1))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(N) < uint32(ao) {
		k = l
		goto c
	}
	O = N & 65535
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	k = base.B2i32(uint32(ap) <= uint32(O)) & base.B2i32(uint32(O) < uint32(aq))
c:
	return k
a:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	d = al - 1
	goto b
d:
	if uint32(b) <= 4294967279 {
		goto e
	}
	if 4294967284 < uint32(b) {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(r)>>4))+uint32(_consts[118]))))
	s = e - 240
	if int32(uint32(U)>>(uint(s)%32))&1 == 0 {
		goto a
	}
	t = l1 + 2
	if t == l2 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = V ^ -128
	if 63 < uint32(u&255) {
		goto a
	}
	v = l1 + 3
	if v == l2 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = W ^ -128
	if 63 < uint32(w&255) {
		goto a
	}
	x = r&63 | s<<6
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if uint32(X) <= uint32(x) {
		goto f
	}
	y = 255
	z = w & y
	A = x << 12
	h = u&y<<6 | z | A
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z <= h {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if ab != 0 {
		goto h
	}
	B = 2040
i:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(g+A>>14<<1+B))))
	C = int32(*(*int16)(unsafe.Add(a, uint32(g+int32(uint32(h)>>8)&62+ac<<1))))
	D = C & 65535
	i = int32(uint32(h) >> 4)
	E = i & 31
	if 0 <= C {
		goto j
	}
	j = 1
	G = 2
	H = g + D&32767<<(uint(j)%32) + i&24<<(uint(j)%32) + int32(uint32(E)>>(uint(G)%32))&6
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	I = i & 7 << (uint(j) % 32)
	af = int32(*(*uint16)(unsafe.Add(a, uint32(H+I)+2)))
	J = ae<<(uint(I+G)%32)&196608 | af
k:
	K = J + z&15
l:
	d = K
	goto b
e:
	n = e & 15
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[117]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if int32(uint32(P)>>(uint(int32(uint32(o)>>5))%32))&1 == 0 {
		goto a
	}
	p = l1 + 2
	if p == l2 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = (Q ^ -128) & 255
	if 63 < uint32(q) {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S+n<<7+o&63<<1))))
	d = T + q
	goto b
f:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Y - 2
	goto b
g:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = aa - 2
	goto l
h:
	B = 128
	goto i
j:
	F = 1
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(g+E<<(uint(F)%32)+D<<(uint(F)%32)))))
	J = ad
	goto k
}
func Fn26407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, d, b, n, L, e, w, x, o, N, f, y, z, p, A, B int32
	var q, g, r, h, C, i, O, j, D, E, k, F, G, s, H, t int32
	var I, P, u, v, c, Q, R, J, K int32
	l = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = P
b:
	return u
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	c = *(*int32)(unsafe.Add(a, uint32(n+v<<3)+4))
	if c != 0 {
		goto e
	}
	K = 0
f:
	return K
d:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto g
	}
	n = d + 8
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	e = 0
h:
	w = e + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+L))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e+l1))))
	if o == 0 {
		goto i
	}
	if o == x {
		e = w
		goto h
	}
i:
	if o == x {
		v = l
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+b<<3)))
	f = 0
j:
	y = f + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f+N))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f+l1))))
	if p == 0 {
		goto k
	}
	if p == z {
		f = y
		goto j
	}
k:
	A = b - 1
	if p != z {
		goto l
	}
	if 0 < b {
		v = A
		goto a
	}
	return 0
g:
	return 0
l:
	if b < 3 {
		u = l
		goto b
	}
	B = 1
	q = B
	g = y - B
	r = A
	h = w - 1
m:
	if h < g {
		goto n
	}
	C = g
o:
	i = int32(uint32(q+r) >> 1)
	O = *(*int32)(unsafe.Add(a, uint32(n+i<<3)))
	j = C
p:
	D = j + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j+O))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j+l1))))
	if k == 0 {
		goto q
	}
	if k == E&255 {
		j = D
		goto p
	}
q:
	F = D - 1
	G = E & 255
	if uint32(k) < uint32(G) {
		goto r
	}
	if G == k {
		goto s
	}
	s = i + 1
	H = g
	t = r
	I = F
t:
	if s < t {
		q = s
		g = H
		r = t
		h = I
		goto m
	}
	u = l
	goto b
n:
	C = h
	goto o
r:
	s = q
	H = F
	t = i
	I = h
	goto t
s:
	v = i
	goto a
e:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if Q == 218 {
		goto u
	}
c:
	J = c + 8
v:
	K = J
	goto f
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if R == 39 {
		J = c
		goto v
	}
	goto c
	goto c
}
func Fn26717(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, H, b, s, t, u, v, i, j, w, I, J, k, x, K, y int32
	var l, n, L, z, N, c, f, O, A, d, P, e, g, Q, o, p int32
	var B, h, C, D, q, R, S, E, F, G, T, U, V int32
	r = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if s&1 != 0 {
		goto f
	}
	u = s
g:
	v = 29
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i <= v {
		goto h
	}
	j = i + 1
i:
	if j < -1 {
		l = u
		n = r
		goto a
	}
	w = 0
	I = Fn26702(m, l0, j, -1, 1, w, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if I == 0 {
		goto j
	}
	x = k&15 | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(x)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k&2 != 0 {
		goto k
	}
	y = K
l:
	l = x
	n = y
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l&2 != 0 {
		goto m
	}
	z = L
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn26977(m, n, z, b+12, N, i, 65533, b+8)
	a = m.M
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f < -1 {
		q = c
		goto c
	}
	if c&16 == 0 {
		q = c
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = c & 2
	if A != 0 {
		goto o
	}
	d = O
p:
	if f == -1 {
		goto q
	}
	if f < d {
		goto r
	}
	B = d
s:
	h = B
t:
	if h <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	C = c | -32
v:
	D = C & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(D)
	q = D
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < R {
		goto w
	}
x:
	m.G0 = b + 16
	return
f:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(t)
	u = t
	goto g
h:
	j = v
	goto i
b:
	return
j:
	l = k
	n = r
	goto a
k:
	y = l0 + 6
	goto l
m:
	z = 29
	goto n
o:
	d = 29
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto y
	}
	e = P
z:
	if d <= 0 {
		p = e
		goto d
	}
	g = e
A:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if Q == 0 {
		p = g
		goto d
	}
	o = g + 2
	if uint32(o) < uint32(e+d<<1) {
		g = o
		goto A
	}
	p = o
d:
	h = (p - e) >> 1
	goto t
y:
	e = l0 + 6
	goto z
r:
	B = f
	goto s
u:
	C = c&31 | h<<5
	goto v
w:
	if q&4 == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = S - 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F - G
	if F != G {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, T-4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
e:
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto x
}
