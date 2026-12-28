//go:build !arm64 && !amd64

package p143

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p142"
	"unsafe"
)

func Fn628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var i, a, c, y, g, z, A, j, B, k, C, h, l, D, n, E int32
	var o, F, p, G, d, e, q, r, H, s, t, u, I, v, w, f int32
	var x int32
	if l4 != 0 {
		goto d
	}
	p = l0 - 1
	G = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	d = p
	e = G
b:
	if l1 == 2 {
		goto e
	}
	t = 1
	switch e - 10 {
	case 0:
		goto f
	case 1, 2, 3:
		f = t
		goto a
	default:
	}
	if uint32(e-8232) < 2 {
		goto g
	}
	if e == 133 {
		goto h
	}
	return 0
d:
	i = l0
i:
	a = i - 1
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if c&192 == 128 {
		i = a
		goto i
	}
	if uint32(c) < 192 {
		d = a
		e = c
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	g = y & 63
	if c&32 == 0 {
		goto j
	}
	if c&16 == 0 {
		goto k
	}
	if c&8 == 0 {
		goto l
	}
	k = 4
	C = int32(*(*uint8)(unsafe.Add(b, uint32(a+k))))
	h = 63
	l = C & h
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	n = D & h
	E = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	o = E & h
	if c&k == 0 {
		goto m
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a+5))))
	d = a
	e = F&63 | (c<<30&1073741824 | g<<24 | o<<18 | n<<12 | l<<6)
	goto b
j:
	d = a
	e = c<<6&1984 | g
	goto b
k:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	d = a
	e = z&63 | (c<<12&61440 | g<<6)
	goto b
l:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	j = 63
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	d = a
	e = A&j | (c<<18&1835008 | g<<12 | B&j<<6)
	goto b
m:
	d = a
	e = c<<24&50331648 | g<<18 | o<<12 | n<<6 | l
	goto b
c:
	return x
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = f
	x = 1
	goto c
e:
	q = 1
	switch e - 10 {
	case 0:
	default:
		x = 0
		goto c
	case 3:
		f = q
		goto a
	}
	if uint32(d) <= uint32(l2) {
		f = q
		goto a
	}
	r = 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d-r))))
	if H == 13 {
		goto n
	}
	s = r
o:
	f = s
	goto a
n:
	s = 2
	goto o
g:
	f = 3
	goto a
h:
	if l4 != 0 {
		goto p
	}
	w = 1
q:
	f = w
	goto a
f:
	if uint32(d) <= uint32(l2) {
		f = t
		goto a
	}
	u = 1
	I = int32(*(*uint8)(unsafe.Add(b, uint32(d-u))))
	if I == 13 {
		goto r
	}
	v = u
s:
	f = v
	goto a
r:
	v = 2
	goto s
p:
	w = 2
	goto q
}
func Fn1177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, ao, b, ap, aq, ar, as, at, w, K, au, av, aw, i, ax, e int32
	var L, j, ay, x, N, y, z, az, aA, O, aB, P, Q, R, S, T int32
	var U, k, aC, A, V, B, C, aD, aE, W, aF, X, Y, Z, aa, ab int32
	var ac, l, n, t, aG, u, aH, aI, aJ, D, v, aK, aL, ad, f, aM int32
	var o, p, E, ae, q, r, F, af, ag, G, H, aN, s, ah, aO, aP int32
	var c, ai, aj, ak, al, aQ, aR, g, am, I, aS, an, aT, aU, aV, aW int32
	var J, aX, aY, aZ, a0, a1, a2, h int32
	d = 0
	ao = m.G0
	b = ao - 32
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	aq = Fn9560(m, ap, 8631466, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == -1 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if as == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if K == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	ax = m.G0
	e = ax - 32
	m.G0 = e
	if i == 0 {
		c = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L == 0 {
		c = d
		goto b
	}
	j = L
k:
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ay == 1 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if T != 0 {
		j = T
		goto k
	}
	c = d
b:
	m.G0 = e + 32
	ai = *(*int32)(unsafe.Add(a, uint32(w-12)))
	if ai != 0 {
		goto n
	}
o:
	ak = 9908232
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	aR = m.G0
	g = aR - 16
	m.G0 = g
	am = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am
	I = -1
	if al == am {
		h = I
		goto d
	}
	if i == 0 {
		h = I
		goto d
	}
	Fn12395(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if c != 0 {
		goto q
	}
	an = 9080330
r:
	aT = Fn12179(m, an, 1, g+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		h = I
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+36))
	J = Fn12604(m, al, aV, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if J == 0 {
		goto s
	}
	Fn12698(m, J, i, 0, aQ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn12596(m, J)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = a1
d:
	m.G0 = g + 16
	if h == -1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
c:
	m.G0 = b + 32
	return
a:
	return
i:
	Fn9538(m, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
j:
	au = *(*int32)(unsafe.Add(a, uint32(w)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	Fn11869(m, 0, 9034556, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
u:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if U == 0 {
		c = d
		goto b
	}
	k = U
v:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aC == 1 {
		goto w
	}
x:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ab != 0 {
		k = ab
		goto v
	}
	c = d
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = 8708661
	if x != N {
		goto y
	}
z:
	R = 0
A:
	S = R
B:
	if S == 0 {
		goto u
	}
	goto m
y:
	if x == 0 {
		goto C
	}
	y = x
	z = N
D:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[0]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[0]))))
	P = aA - aB
	if P != 0 {
		R = P
		goto A
	}
	Q = 1
	if O != 0 {
		y = y + Q
		z = z + Q
		goto D
	}
	goto z
C:
	S = -1
	goto B
E:
	ac = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ac == 0 {
		c = d
		goto b
	}
	l = ac
F:
	n = e + 12
	t = 0
	aG = m.G0
	u = aG - 16
	m.G0 = u
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aH != 1 {
		s = t
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = Fn12628(m, aI, 8994063)
	a = m.M
	if aJ != 0 {
		s = t
		goto e
	}
	D = Fn12696(m, l, u+12)
	a = m.M
	if D == 0 {
		s = t
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if v == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aK != 3 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aL != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if ad != 0 {
		f = ad
		goto G
	}
f:
	f = 9355702
G:
	aM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aM == 0 {
		goto H
	}
	aN = Fn12694(m, f, e+20)
	a = m.M
	if aN == 0 {
		s = t
		goto e
	}
I:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	s = 1
e:
	m.G0 = u + 16
	if s == 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = aO + aP
	goto b
w:
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	V = 8948223
	if A != V {
		goto K
	}
L:
	Z = 0
M:
	aa = Z
N:
	if aa == 0 {
		goto E
	}
	goto x
K:
	if A == 0 {
		goto O
	}
	B = A
	C = V
P:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[0]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[0]))))
	X = aE - aF
	if X != 0 {
		Z = X
		goto M
	}
	Y = 1
	if W != 0 {
		B = B + Y
		C = C + Y
		goto P
	}
	goto L
O:
	aa = -1
	goto N
H:
	o = Fn27955(m, f)
	a = m.M
	if o == 0 {
		goto Q
	}
	p = 0
R:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p+f))))
	if E != 32 {
		goto S
	}
T:
	ae = p + 1
	if o != ae {
		p = ae
		goto R
	}
	q = o
g:
	r = o
U:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r+(f-1)))))
	if F != 32 {
		goto V
	}
W:
	af = r - 1
	if af != 0 {
		r = af
		goto U
	}
	ag = q
X:
	G = ag
	H = 0
h:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = G
	goto I
Q:
	ag = 0
	goto X
S:
	if E == 11 {
		q = p
		goto g
	}
	if uint32((E-14)&255) < 251 {
		q = p
		goto g
	}
	goto T
V:
	if F == 11 {
		G = q
		H = r
		goto h
	}
	if uint32((F-14)&255) < 251 {
		G = q
		H = r
		goto h
	}
	goto W
J:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ah != 0 {
		l = ah
		goto F
	}
	c = d
	goto b
n:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj != 0 {
		ak = aj
		goto p
	}
	goto o
q:
	an = c
	goto r
s:
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn12184(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	h = 0
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn1190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, W, c, A, X, n, Y, o, B, p, Z, C, aa, D, s, E int32
	var t, b, ab, u, ac, ad, ae, g, F, af, G, ag, ah, H, ai, h int32
	var i, I, aj, J, ak, al, K, am, e, v, L, w, an, x, ao, ap int32
	var N, aq, O, P, Q, ar, as, at, R, y, q, au, d, f, av, aw int32
	var ax, k, ay, az, j, aA, S, T, U, V, aB, aC, l, z int32
	_, _, _ = ad, ao, as
	r = 0
	W = m.G0
	c = W - 16
	m.G0 = c
	if l0 == r {
		n = r
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		n = r
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	n = X
f:
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if o == 0 {
		goto d
	}
	if o == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if B != 0 {
		goto k
	}
l:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+44))
	D = aa
m:
	s = D
n:
	if s == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if E == 0 {
		goto d
	}
	t = E
o:
	b = Fn12595(m, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if b != 0 {
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if R != 0 {
		t = R
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		goto d
	}
	q = 0
	au = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*uint8)(unsafe.Add(a, uint32(y+au)+16)) = uint8(q)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == q {
		l = q
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(av) <= uint32(f) {
		goto r
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aw&64 != 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax != 1 {
		goto g
	}
	k = Fn9490(m, d, 1, f, 24)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = az & -513
	l = k
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	z = q
h:
	m.G0 = c + 16
	return z
i:
	Fn1201(m, 11, 1)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		z = -1
		goto h
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	z = 0
	goto h
j:
	s = 0
	goto n
k:
	p = B
s:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if Z == 14 {
		D = p
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if C != 0 {
		p = C
		goto s
	}
	goto l
p:
	u = 0
	Fn12720(m, b, u, t, u, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn12597(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = 0
	if b == g {
		h = g
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F == 0 {
		h = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af != 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah != 0 {
		h = g
		goto b
	}
	H = F
u:
	ai = Fn12139(m, H)
	a = m.M
	h = ai
b:
	i = 0
	if b == i {
		e = i
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if I == 0 {
		e = i
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aj != 0 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al != 0 {
		e = i
		goto c
	}
	K = I
w:
	am = Fn12142(m, K)
	a = m.M
	e = am
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 0 {
		goto x
	}
	x = e
y:
	ao = Fn11736(m, c+8, x, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = x
	P = N
	Q = aq
z:
	if e != 0 {
		goto A
	}
B:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = O
	as = Fn12596(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto q
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G == 0 {
		h = g
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag != 0 {
		h = g
		goto b
	}
	H = G
	goto u
v:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if J == 0 {
		e = i
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak != 0 {
		e = i
		goto c
	}
	K = J
	goto w
x:
	L = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = L + e
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) < uint32(an) {
		O = w
		P = v
		Q = L
		goto z
	}
	x = w
	goto y
A:
	base.MemoryCopy(m, P+Q+16, h, e)
	goto B
r:
	l = d
	goto e
g:
	j = Fn9485(m, f&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(S) {
		goto C
	}
	T = S
D:
	U = T + 1
	if U != 0 {
		goto E
	}
F:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aB&64 != 0 {
		l = j
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC - 1
	l = j
	goto e
C:
	T = f
	goto D
E:
	V = 16
	base.MemoryCopy(m, j+V, d+V, U)
	goto F
}
func Fn1206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, b, A, B, C, D, E, l, n, o, F, G, H, I, e int32
	var p, g, J, q, c, K, L, N, r, O, P, s, Q, h, t, u int32
	var v, w, R, S, T, U, x, V, W, X, Y, Z, aa, ab, y, i int32
	var ac, j, ad, z, ae, af, ag, ah, ai, aj, ak, al, k, am, an, ao int32
	var ap, aq, ar, as, at, au int32
	_, _, _ = ag, ai, ak
	f = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	D = Fn9560(m, B, 9289594, d+-48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l != 0 {
		goto d
	}
	e = f
e:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	g = Fn1566(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	q = 0
g:
	c = Fn12416(m, 9210684)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 0 {
		k = 11
		goto c
	}
	L = Fn12622(m, 9164328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = L
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if O != 0 {
		goto h
	}
	i = f
i:
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	j = Fn1540(m, l1, ac, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 9927344
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+24)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = g
	if e != 0 {
		goto j
	}
k:
	if i == 0 {
		goto b
	}
	ak = Fn12447(m, c, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if o != 0 {
		I = *(*int32)(unsafe.Add(a, uint32(o)))
		e = I
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	Fn11869(m, 0, 9034556, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	q = g + 8
	goto g
c:
	Fn1201(m, k, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	m.T0[ao].(func(*base.Module, int32))(m, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	m.T0[ar].(func(*base.Module, int32))(m, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn12417(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn1569(m, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = Fn1549(m, P, r, d+-16, d+-20)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s != 0 {
		k = s
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h == 0 {
		goto l
	}
	t = Fn27955(m, h)
	a = m.M
	u = 0
	if u < t {
		goto m
	}
	v = u
n:
	w = v
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = Fn1345(m, q, h, w, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	x = Fn12429(m, c, S, U, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if x == 0 {
		k = 11
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+48))
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	m.T0[X].(func(*base.Module, int32))(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	m.T0[aa].(func(*base.Module, int32))(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	i = x
	goto i
l:
	w = 0
	goto o
m:
	v = t
	goto n
j:
	ag = Fn1147(m, e, j, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn12447(m, c, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	goto k
}
func Fn1575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, J, b, v, K, i, L, o, p, N, j, e, O, q, k, w int32
	var r, P, s, Q, R, x, S, y, z, A, B, t, C, l, u, T int32
	var c, d, U, V, W, g, X, Y, h, Z, D, E, F, G, aa, ab int32
	var ac, f, ad, H, I int32
	_ = Q
	n = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	if l0 == n {
		i = n
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
		i = n
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	i = K
c:
	if i == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = i
f:
	p = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if p != 0 {
		goto g
	}
h:
	j = o
	e = 0
i:
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(O-3) <= 1 {
		goto j
	}
	l = e
k:
	if l != 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	f = ac
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad&64 != 0 {
		goto m
	}
	H = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	I = 0
o:
	m.G0 = b + 16
	return I
e:
	Fn1201(m, 11, 1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		I = -1
		goto o
	}
b:
	return 0
g:
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(N-3) < 2 {
		o = p
		goto f
	}
	goto h
j:
	q = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if q != 0 {
		goto p
	}
	t = e
q:
	C = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if C != 0 {
		j = C
		e = t
		goto i
	}
	l = t
	goto k
p:
	k = Fn27955(m, q)
	a = m.M
	if e != 0 {
		goto r
	}
	s = k
s:
	Q = Fn11736(m, b+8, s, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = x
	z = s
	A = S
t:
	if k != 0 {
		goto u
	}
v:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = z
	t = B
	goto q
r:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = w + k
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(r) < uint32(P) {
		y = e
		z = r
		A = w
		goto t
	}
	s = r
	goto s
u:
	base.MemoryCopy(m, y+A+16, q, k)
	goto v
l:
	u = 0
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(l+T)+16)) = uint8(u)
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == u {
		f = u
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(U) <= uint32(d) {
		goto w
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 1 {
		goto d
	}
	g = Fn9490(m, c, 1, d, 24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y & -513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = g
	goto a
w:
	f = c
	goto a
d:
	h = Fn9485(m, d&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(D) {
		goto x
	}
	E = D
y:
	F = E + 1
	if F != 0 {
		goto z
	}
A:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = h
	goto a
x:
	E = d
	goto y
z:
	G = 16
	base.MemoryCopy(m, h+G, c+G, F)
	goto A
B:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab - 1
	goto C
m:
	H = 6
	goto n
}
func Fn1713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, c, v, w, x, l, y, z, n, A, o, B, C, D, E int32
	var b, p, F, G, q, r, s, H, i, I, J, t, K, L, N, O int32
	var e, P, Q, R, j, S, T, k, U, f, g, V, u, W int32
	h = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if w == 8 {
		goto g
	}
	l = h
h:
	y = Fn9561(m, v, l, 9287396, d+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 4 {
		goto i
	}
j:
	o = 0
	Fn8924(m, o, 8192, 9253749, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	if C != 0 {
		goto b
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	b = *(*int32)(unsafe.Add(a, uint32(E-8)))
	if b == 0 {
		goto k
	}
	if b == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = G
m:
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if r != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(c)+56))
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	i = 0
	if b == i {
		e = i
		goto c
	}
	I = Fn1750(m, b, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		e = i
		goto c
	}
	t = 0
	K = Fn1749(m, b, t, t, s+16, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		e = i
		goto c
	}
	N = Fn1751(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if P != 0 {
		goto p
	}
q:
	if e == 0 {
		goto r
	}
	f = Fn27955(m, e)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	u = g + 16
	if f != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(f+u))) = uint8(W)
b:
	m.G0 = c - -64
	return
g:
	l = l0 + 16
	goto h
a:
	return
i:
	if n != 3 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if A != 8 {
		goto d
	}
	goto j
k:
	p = 0
	Fn11869(m, p, 8490925, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
l:
	q = -1
	goto m
n:
	if b == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
u:
	goto o
p:
	if b == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
v:
	goto q
r:
	if b == 0 {
		goto w
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if Q&1 == 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = R
e:
	if b == 0 {
		goto y
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if S&1 == 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = T
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	Fn8924(m, 0, 2, 8561717, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	j = 28
	goto e
x:
	j = 0
	goto e
y:
	k = 8684992
	goto f
z:
	k = 0
	goto f
s:
	base.MemoryCopy(m, u, e, f)
	goto t
}
func Fn1731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, b, d, w, L, N, O, l, g, e, x, n, y, z, o, A int32
	var p, B, q, C, r, D, s, P, E, F, f, c, t, Q, R, S int32
	var u, T, U, G, V, W, X, h, H, j, Y, Z, i, k, aa, ab int32
	var ac, ad, ae, I, af, ag, J, v int32
	K = m.G0
	b = K - 608
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if w != 0 {
		goto i
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if O != 45 {
		goto j
	}
	E = b + 96
	F = b + 608
	f = d + 32
	c = E
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if t == 0 {
		j = c
		goto c
	}
	if 95 <= uint32((t-32)&255) {
		goto l
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(t)
	h = c + 1
n:
	if uint32(F-1) <= uint32(h) {
		j = h
		goto c
	}
	H = f + 1
	if uint32(H) < uint32(d+160) {
		f = H
		c = h
		goto k
	}
	j = h
c:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	Fn1771(m, 8550135, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	v = -1
f:
	m.G0 = b + 608
	return v
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	Fn1771(m, 8958528, b+80)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto d
	}
a:
	return 0
b:
	k = Fn27939(m, i, b+96, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 256 <= uint32(k) {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	switch ad {
	case 0, 9, 10, 11, 12, 13, 32:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	Fn1771(m, 9259658, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(J)
	goto d
j:
	l = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if 0 < l {
		goto q
	}
	r = l
	D = l2
r:
	if r == 0 {
		i = D
		goto b
	}
	s = r
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_extend8_s(s)
	Fn1771(m, 9267177, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
q:
	g = l
	e = l2 + 1
s:
	x = g & 255
	if uint32(x-9) < 5 {
		goto h
	}
	n = x - 32
	if 15 < uint32(n) {
		s = g
		goto g
	}
	if n == 0 {
		goto h
	}
	if int32(1)<<(uint(n)%32)&44032 == 0 {
		s = g
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(g)
	y = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if y <= 0 {
		i = e
		goto b
	}
	z = y
	o = e
t:
	A = z & 255
	if base.B2i32(5 <= uint32(A-9))&base.B2i32(A != 32) != 0 {
		i = o
		goto b
	}
	p = o + 1
	B = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 < B {
		z = B
		o = p
		goto t
	}
	i = p
	goto b
u:
	r = q
	D = C - 1
	goto r
h:
	q = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	C = e + 1
	if 0 < q {
		g = q
		e = C
		goto s
	}
	goto u
v:
	if uint32(F-4) <= uint32(c) {
		j = c
		goto c
	}
	R = 92
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	u = 48
	T = int32(uint32(S)>>6) | u
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	G = 7
	V = int32(uint32(U)>>3)&G | u
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	X = W&G | u
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(X)
	h = c + 4
	goto n
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Q&256 == 0 {
		goto v
	}
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	Fn1771(m, 9259145, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
p:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(k)
	I = 0
	if k != 0 {
		v = I
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if af != 47 {
		v = I
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 47
	Fn1771(m, 8431494, b - -64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var w, b, l, x, y, n, g, o, c, d, p, h, e, z, q, A int32
	var f, B, r, C, s, D, i, E, F, j, G, H, k, I, J, t int32
	var K, L, N, O, P, Q, u, R, S, v, T, U, V, W int32
	var X int64
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	l = Fn11256(m, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Fn11262(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = b + 16
	if 0 < l3 {
		goto f
	}
g:
	q = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	A = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	f = Fn9460(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if D&4 == r {
		k = s
		goto c
	}
	i = Fn9469(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	base.MemoryCopy(m, i, F, int32(156))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if G&64 != 0 {
		k = i
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	k = i
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = 0
	Fn10032(m, k, I, J, b - -64, 4, b, t, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if L != 0 {
		goto h
	}
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	switch P - 4 {
	case 0:
		goto j
	default:
	case 6:
		goto k
	}
d:
	Fn11796(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn11796(m, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn11796(m, b+48)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
f:
	g = 0
l:
	o = 1
	c = g + o
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2+g<<(uint(o)%32)))))
	if d&64512 != 55296 {
		h = d
		e = c
		goto b
	}
	if l3 == c {
		h = d
		e = c
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l2+c<<1))))
	if p&64512 != 56320 {
		h = d
		e = c
		goto b
	}
	h = d<<10 + p - 56613888
	e = g + 2
b:
	Fn9586(m, n, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e < l3 {
		g = e
		goto l
	}
	goto g
h:
	Fn2481(m, b - -64, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn11796(m, b - -64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l6))) = v
	goto d
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if R != 4 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = S
	goto e
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v = Q
	goto e
}
func Fn2575(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, v, b, w, i, j, x, e, y, z, k, l, A, n, o, p int32
	var q, B, f, C, D, r, E, F, G, H, I, J, K, L, N, O int32
	var s, g, P, h, Q, t, R, S, T, U, V, d, W, X, Y, Z int32
	var u, aa, ab, ac, ad int32
	_, _, _ = J, aa, ac
	c = 0
	v = m.G0
	b = v - 144
	m.G0 = b
	Fn2371(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto f
	}
	k = 1
	l = Fn9542(m, e, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l != 0 {
		f = l
		goto c
	}
	n = 9
	o = 4
	p = e
	q = k
g:
	Fn9525(m, n, q, 0, o, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	m.G0 = b + 144
	return
a:
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(D)
	r = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	E = Fn2390(m, b+76, f+16, C, b+140)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto i
	}
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	J = Fn24719(m, b+76, b+12, b+11, b+140)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, _consts[7])) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 0 < N {
		goto j
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	g = base.I32_extend16_s(s)
	if s&17 != 0 {
		h = 0
		goto d
	}
	if g&2 != 0 {
		h = b + 18
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = P
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g < 0 {
		goto k
	}
	t = g >> 5
l:
	R = Fn2365(m, h, t, b+140)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, _consts[7])) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 0 < U {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	if i == 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if W != 0 {
		goto n
	}
	Fn11797(m, d+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if Z != 0 {
		goto o
	}
	u = 2
p:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
b:
	aa = Fn26647(m, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
q:
	ac = Fn26647(m, b+76)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto h
e:
	j = 1
	Fn9524(m, j, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = j
	o = c
	p = c
	q = c
	goto g
f:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	f = z
	goto c
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn2376(m, G, 9173265)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto q
j:
	Fn2372(m, 0, 9121183)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	t = Q
	goto l
m:
	Fn2372(m, 0, 9173265)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	Fn9633(m, d, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
o:
	u = 3
	goto p
}
func Fn2780(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, z, o, A, f, B, p, q, C, D, g, r, s, E, h int32
	var i, j, k, F, t, G, e, d, H, u, I, b, J, K, L, N int32
	var O, P, Q, v, R, S, T, w, c, U, V, W, X, Y, Z, aa int32
	var x, y, ab int32
	var ac, ad, ae, af int64
	_, _ = N, X
	l = 0
	n = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != n {
		goto e
	}
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	g = D
g:
	r = 16
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = Fn27955(m, g+r)
	a = m.M
	if s == E {
		goto h
	}
	h = 1
	i = 9
	j = f
	k = r
c:
	Fn9525(m, i, h, 0, k, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
h:
	if s == 0 {
		goto i
	}
	c = Fn9461(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+35)) = uint8(V)
	ae = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+31)) = W
	X = Fn11407(m, c, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aa - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto b
	}
	y = c
j:
	Fn9438(m, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
e:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		h = 0
		i = n
		j = l
		k = l
		goto c
	}
a:
	return
f:
	p = 1
	q = Fn9542(m, f, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q != 0 {
		g = q
		goto g
	}
	h = p
	i = 9
	j = f
	k = 16
	goto c
i:
	t = Fn25518(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = Fn27955(m, t)
	a = m.M
	d = Fn9485(m, e&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = d + 16
	if e != 0 {
		goto k
	}
l:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(I)
	b = Fn9461(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(K)
	ac = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+31)) = L
	N = Fn11407(m, b, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if P&64 != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	v = Q - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto d
	}
	Fn9438(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	w = T - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w == 0 {
		y = d
		goto j
	}
	goto b
k:
	base.MemoryCopy(m, u, t, e)
	goto l
}
func Fn3142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, g, T, U, V, v, h, W, w, X, x, y, Y, z, i int32
	var Z, A, aa, B, C, ab, l, D, d, E, j, ac, c, ad, e, ae int32
	var af, ag, ah, F, ai, aj, G, H, n, I, J, ak, al, K, L, q int32
	var am, an, o, ao, p, r, N, O, f, P, k, ap, Q, aq, R, S int32
	var ar, s, t int32
	var as int64
	u = 0
	as = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = as
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g == T {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	if uint32(b) < 198 {
		l = b
		goto a
	}
	if b != 198 {
		goto j
	}
	z = 0
k:
	if 197 < uint32(b) {
		goto l
	}
	i = b*40 + 21188640
m:
	if i == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+92))
	A = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if 17 <= uint32(A) {
		goto o
	}
	B = i
p:
	C = Fn3534(m, Z, 0, B, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if C != 0 {
		l = C
		goto a
	}
	return 2
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = V
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	D = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(d) < uint32(D) {
		N = d
		goto f
	}
	if d != 8 {
		goto q
	}
	E = 0
r:
	if 7 < uint32(d) {
		goto s
	}
	j = d*40 + 21183792
t:
	if j == 0 {
		s = D
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+104))
	c = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if 17 <= uint32(c) {
		goto u
	}
	e = j
v:
	if e == 0 {
		p = u
		goto e
	}
	if c == 0 {
		p = u
		goto e
	}
	ae = 21182960
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+c-1))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[11]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[11]))))
	ai = *(*int32)(unsafe.Add(a, _consts[12]))
	aj = base.I32_rem_u_s(ag*(F*F)+c, ai)
	G = aj << 4
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[13])))
	if H == 0 {
		goto g
	}
	n = G + 21182976
	I = H
w:
	J = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c == J {
		goto x
	}
	if uint32(c) < uint32(J) {
		goto g
	}
y:
	al = *(*int32)(unsafe.Add(a, uint32(n)+12))
	K = al << 4
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	if L != 0 {
		n = ae + K
		I = L
		goto w
	}
g:
	q = 0
z:
	if q != 0 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, _consts[15]))
	o = Fn2973(m, ac, an, e, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if uint32(o) < 9 {
		p = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = o
	p = o
e:
	r = p
B:
	if r != 0 {
		N = r
		goto f
	}
	return 2
i:
	if uint32(b) < 37 {
		l = b
		goto a
	}
	if b != 37 {
		goto C
	}
	v = 0
D:
	if 36 < uint32(b) {
		goto E
	}
	h = b*40 + 20860576
F:
	if h == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+96))
	w = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if 17 <= uint32(w) {
		goto H
	}
	x = h
I:
	y = Fn3123(m, W, x, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if y != 0 {
		l = y
		goto a
	}
	return 2
C:
	v = b
	goto D
E:
	h = v
	goto F
G:
	return 8
H:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	x = X
	goto I
b:
	return 0
j:
	z = b
	goto k
l:
	i = z
	goto m
n:
	return 8
o:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	B = aa
	goto p
d:
	return s
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	O = 8
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) < uint32(O) {
		t = f
		goto c
	}
	if f != 8 {
		goto J
	}
	P = 0
K:
	if 7 < uint32(f) {
		goto L
	}
	k = f*40 + 21184112
M:
	if k == 0 {
		s = O
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if 17 <= uint32(Q) {
		goto N
	}
	R = k
O:
	S = Fn3528(m, ap, R, Q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if S != 0 {
		t = S
		goto c
	}
	s = 1
	goto d
q:
	E = d
	goto r
s:
	j = E
	goto t
u:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	e = ad
	goto v
x:
	ak = Fn3001(m, I, e, c)
	a = m.M
	if ak == 0 {
		goto y
	}
	q = n
	goto z
A:
	am = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = am
	goto B
J:
	P = f
	goto K
L:
	k = P
	goto M
N:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	R = aq
	goto O
}
func Fn3234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, e, v, w, c, d, f, n, x, g, o, y, z, A int32
	var B, h, p, C, q, r, s, D, t, E, u, i, F, G, H, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(k) < uint32(l2) {
		goto d
	}
e:
	return 0
d:
	l = k
f:
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(b) <= 127 {
		goto g
	}
	if 194727 < uint32(b) {
		goto a
	}
	if uint32(b) <= 65517 {
		goto h
	}
	if uint32(b) < 131210 {
		goto a
	}
	if uint32(b) < 172369 {
		goto i
	}
	if uint32(b) < 194708 {
		goto a
	}
	if b == 194727 {
		goto a
	}
	c = 25249536
	d = -389416
b:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d+(c+b<<1)))))
	if f != 65535 {
		goto j
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(x) < uint32(g+o) {
		goto l
	}
	if g != 0 {
		goto m
	}
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z + A
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = H + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if uint32(j) < uint32(l2) {
		l = j
		goto f
	}
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != v {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
		w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(w+e))) = uint8(b)
		goto c
	}
	return 15
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(B) < uint32(h+2) {
		goto o
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + p
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 65535
	r = 157
	s = base.I32_div_u_s(f&q, r)
	D = s - 127
	*(*uint8)(unsafe.Add(a, uint32(C+h))) = uint8(D)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + p
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = t + E
	i = f - s*r
	if uint32(i&q) <= 62 {
		goto p
	}
	G = i + 98
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(G)
	goto c
h:
	if uint32(b-167) < 939 {
		goto q
	}
	if uint32(b) < 8211 {
		goto a
	}
	if uint32(b) < 40882 {
		goto r
	}
	if uint32(b) <= 64011 {
		goto a
	}
	c = 25164192
	d = -128024
	goto b
q:
	c = 25096960
	d = -334
	goto b
r:
	c = 25098848
	d = -16422
	goto b
i:
	c = 25167216
	d = -262420
	goto b
k:
	return 1
l:
	return 15
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, y+o, n, g)
	goto n
o:
	return 15
p:
	F = i | 64
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(F)
	goto c
}
func Fn3394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, r, s, t, h, u, v, w, i, x, y, b, z, A, B int32
	var C, D, E, F, g, G, j, H, I, k, J, l, n, K, L, o int32
	var N, O, c, P, Q, R, S, T, d, U int32
	var e, f int64
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch r {
	case 0:
		goto d
	default:
	case 9, 10, 12, 13, 32:
		goto e
	case 62:
		goto f
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, S, l1, 41)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2533
	d = l1
b:
	U = m.G0
	m.G0 = U + 32
	return d
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if C != 1 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, D, E, 14)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int32)(unsafe.Add(a, uint32(g)+44))
	j = G | 4
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = j
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if H&16 != 0 {
		goto h
	}
	Fn3365(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(a, uint32(k)+44))
	l = k
	n = J
i:
	if n&1 != 0 {
		goto j
	}
	o = l
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto l
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = R
	d = l2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if s&16 == 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if u&1 != 0 {
		goto o
	}
	i = h
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	if b == 0 {
		goto q
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
	d = l1 + 1
	goto b
e:
	d = l1 + 1
	goto b
m:
	Fn3365(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto n
	}
a:
	return 0
o:
	Fn3366(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = w
	goto p
q:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto b
	}
	d = l2
	goto b
h:
	l = g
	n = j
	goto i
j:
	Fn3366(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = L
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Q == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		d = l2
		goto b
	}
	d = l2
	goto b
}
func Fn3455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, q, r, s, h, i, t, e, E, u, F, j, v, w, f int32
	var x, y, G, H, I, k, J, K, L, z, N, O, l, P, Q, b int32
	var R, A, n, o, B, g, S, p, T, c, U int32
	var d int64
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q != 62 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	if x == y {
		b = f
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if G&16 == 0 {
		goto f
	}
	k = f
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	if J&1 != 0 {
		goto h
	}
	z = k
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, z, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	if l != 0 {
		b = l
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Q != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
a:
	U = m.G0
	m.G0 = U + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(A) < uint32(n+2) {
		goto n
	}
	p = n
o:
	T = 23901
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2588
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p + 2
	c = l1
	goto a
e:
	r = 93
	if q != r {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(s) < uint32(h+1) {
		goto p
	}
	j = h
	v = r
q:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(v)
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j + w
	c = l1 + w
	goto a
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = s - i + 4097
	e = Fn3530(m, i, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e + t
	u = e + (h - i)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = u
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = u
	v = F
	goto q
b:
	return 0
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = R
	c = l1 + 1
	goto a
f:
	Fn3365(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = I
	goto g
h:
	Fn3366(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = L
	goto i
j:
	c = l2
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = A - o + 4098
	g = Fn3530(m, o, B)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g + B
	p = g + (n - o)
	goto o
}
func Fn3508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aX, i, Y, j, aY, k, Z, l, aa, ab, aZ, ac, ad, a0, n int32
	var ae, af, ag, o, a1, ah, p, a2, a3, ai, aj, ak, a4, a5, al, a6 int32
	var a7, a8, c, q, a9, r, s, am, ba, bb, an, d, t, bc, u, v int32
	var bd, w, ao, ap, aq, ar, x, be, y, as, z, at, au, bf, av, aw int32
	var bg, A, ax, ay, az, B, bh, aA, C, bi, bj, aB, aC, aD, bk, bl int32
	var aE, bm, bn, bo, e, D, bp, E, F, aF, bq, br, aG, f, G, bs int32
	var H, I, bt, J, aH, K, bu, L, aI, N, aJ, aK, bv, aL, aM, bw int32
	var O, aN, aO, aP, P, bx, aQ, Q, by, bz, aR, aS, aT, bA, bB, aU int32
	var bC, bD, bE, g, R, bF, S, T, aV, bG, bH, aW, h, U, bI, V int32
	var W, bJ, X, bK, bL, bM int32
	_, _, _ = a3, bj, bz
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aX&1 != 0 {
		goto x
	}
	ao = b - 179
	if int32(1)<<(uint(ao)%32)&1251 != 0 {
		goto y
	}
	ap = 0
z:
	if ap == 0 {
		goto A
	}
B:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if x == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	y = be + x<<2 - 4
	as = x
C:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	at = *(*int32)(unsafe.Add(a, uint32(z)+12))
	au = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if base.B2i32(35 == au)&base.B2i32(at == 2) != 0 {
		aw = z
		goto D
	}
	bf = Fn3350(m, au, at, 64)
	a = m.M
	if bf != 0 {
		goto g
	}
	av = as - 1
	if av != 0 {
		y = y - 4
		as = av
		goto C
	}
g:
	aw = 0
D:
	if aw == 0 {
		goto E
	}
	A = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if ay == A {
		goto b
	}
	az = ay
	B = ax
F:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	aA = *(*int32)(unsafe.Add(a, uint32(bh+az<<2-4)))
	C = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	switch C - 113 {
	case 0, 29, 30, 32, 41, 42, 43, 44:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 31, 33, 34, 35, 36, 37, 38, 39, 40:
		goto b
	default:
	}
	switch C - 44 {
	case 0, 9:
		goto h
	default:
	}
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(aD)))
	bl = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(bk+bl<<2-4)))
	bm = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bm == 35 {
		goto G
	}
H:
	Fn3467(m, l0, l1, 22)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
I:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	E = bp + D<<2 - 4
	F = D
J:
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	bq = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bq != 35 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if br != 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F - 1
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if G != 0 {
		goto K
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	return 0
f:
	Fn3467(m, l0, l1, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	return 1
c:
	bK = Fn3505(m, l0, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	return bK
l:
	switch b - 31 {
	case 0, 9, 10:
		goto f
	case 1, 2, 3, 5, 6, 7, 8:
		goto c
	case 4:
		goto L
	default:
	}
	if b == 101 {
		goto f
	}
	goto c
x:
	i = b - 178
	if 11 < uint32(i) {
		goto l
	}
	if int32(1)<<(uint(i)%32)&2502 != 0 {
		goto f
	}
	if i != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if j == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	k = aY + j<<2 - 4
	Z = j
M:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if base.B2i32(35 == ab)&base.B2i32(aa == 2) != 0 {
		ad = l
		goto N
	}
	aZ = Fn3350(m, ab, aa, 64)
	a = m.M
	if aZ != 0 {
		goto m
	}
	ac = Z - 1
	if ac != 0 {
		k = k - 4
		Z = ac
		goto M
	}
m:
	ad = 0
N:
	if ad == 0 {
		goto O
	}
	n = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if af == n {
		goto d
	}
	ag = af
	o = ae
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(a1+ag<<2-4)))
	p = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	switch p - 113 {
	case 0, 29, 30, 32, 41, 42, 43, 44:
		goto n
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 31, 33, 34, 35, 36, 37, 38, 39, 40:
		goto d
	default:
	}
	switch p - 44 {
	case 0, 9:
		goto n
	default:
	}
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = *(*int32)(unsafe.Add(a, uint32(a4+a5<<2-4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if a6 == 35 {
		goto Q
	}
R:
	Fn3467(m, l0, l1, 22)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
S:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = a9 + q<<2 - 4
	s = q
T:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	ba = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if ba != 35 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if bb != 2 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s - 1
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t != 0 {
		goto U
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	return 0
O:
	Fn3467(m, l0, l1, 25)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		return 1
	}
a:
	return 0
n:
	if n == p {
		goto V
	}
W:
	a3 = Fn2952(m, o)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj != 0 {
		ag = aj
		o = ai
		goto P
	}
	goto d
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if a2 == n {
		goto d
	}
	goto W
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if a7 == 2 {
		goto S
	}
	goto R
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto o
p:
	an = s - 1
	if an != 0 {
		r = r - 4
		s = an
		goto T
	}
	goto X
U:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	u = bc + t<<2 - 4
	v = t
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if bd != 25538056 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v - 1
	goto q
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	goto q
Z:
	w = v - 1
	if w != 0 {
		u = u - 4
		v = w
		goto Y
	}
	goto aa
y:
	ap = base.B2i32(uint32(ao) <= 10)
	goto z
A:
	aq = b - 35
	if 6 < uint32(aq) {
		goto c
	}
	if int32(1)<<(uint(aq)%32)&97 == 0 {
		goto c
	}
	goto B
E:
	Fn3467(m, l0, l1, 25)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	return 1
h:
	if A == C {
		goto ab
	}
ac:
	bj = Fn2952(m, B)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if aC != 0 {
		az = aC
		B = aB
		goto F
	}
	goto b
ab:
	bi = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if bi == A {
		goto b
	}
	goto ac
G:
	bn = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if bn == 2 {
		goto I
	}
	goto H
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto i
j:
	aG = F - 1
	if aG != 0 {
		E = E - 4
		F = aG
		goto J
	}
	goto ad
K:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	H = bs + G<<2 - 4
	I = G
ae:
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if bt != 25538056 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I - 1
	goto k
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	goto k
af:
	J = I - 1
	if J != 0 {
		H = H - 4
		I = J
		goto ae
	}
	goto ag
L:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if K == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aH)))
	L = bu + K<<2 - 4
	aI = K
ah:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if base.B2i32(35 == aK)&base.B2i32(aJ == 2) != 0 {
		aM = N
		goto ai
	}
	bv = Fn3350(m, aK, aJ, 64)
	a = m.M
	if bv != 0 {
		goto r
	}
	aL = aI - 1
	if aL != 0 {
		L = L - 4
		aI = aL
		goto ah
	}
r:
	aM = 0
ai:
	if aM == 0 {
		goto aj
	}
	O = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if aO == O {
		goto e
	}
	aP = aO
	P = aN
ak:
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	aQ = *(*int32)(unsafe.Add(a, uint32(bx+aP<<2-4)))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	switch Q - 113 {
	case 0, 29, 30, 32, 41, 42, 43, 44:
		goto s
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 31, 33, 34, 35, 36, 37, 38, 39, 40:
		goto e
	default:
	}
	switch Q - 44 {
	case 0, 9:
		goto s
	default:
	}
e:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(aT)))
	bB = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(bA+bB<<2-4)))
	bC = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if bC == 35 {
		goto al
	}
am:
	Fn3467(m, l0, l1, 22)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
an:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if R == 0 {
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	S = bF + R<<2 - 4
	T = R
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	bG = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if bG != 35 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if bH != 2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T - 1
t:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if U != 0 {
		goto ap
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	return 1
aj:
	Fn3467(m, l0, l1, 25)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	return 1
s:
	if O == Q {
		goto aq
	}
ar:
	bz = Fn2952(m, P)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if aS != 0 {
		aP = aS
		P = aR
		goto ak
	}
	goto e
aq:
	by = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if by == O {
		goto e
	}
	goto ar
al:
	bD = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if bD == 2 {
		goto an
	}
	goto am
as:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	goto t
u:
	aW = T - 1
	if aW != 0 {
		S = S - 4
		T = aW
		goto ao
	}
	goto as
ap:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	V = bI + U<<2 - 4
	W = U
at:
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if bJ != 25538056 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W - 1
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	goto v
au:
	X = W - 1
	if X != 0 {
		V = V - 4
		W = X
		goto at
	}
	goto w
	goto w
}
func Fn3814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, e, c, s, t, u, v, w, k, x, y, z, A, B, C int32
	var D, E, F, f, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, l, n, g, U, V, h, o, W, X, Y, Z, i, p, aa, ab int32
	var ac, ad, ae, af, ag, ah, d, b, j, ai int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if e&255 == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	switch c {
	case 0:
		goto h
	default:
	case 10:
		goto i
	}
	if l0 == 10 {
		goto d
	}
	if c != 13 {
		goto d
	}
i:
	k = -1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 13, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		b = k
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, 10, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		b = k
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = F & -65281
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
j:
	b = 0
b:
	j = b
e:
	ai = m.G0
	m.G0 = ai + 32
	return j
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	d = e | 1
	goto c
d:
	if c == 13 {
		goto j
	}
	if 18177 <= uint32(e&63488) {
		goto k
	}
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(c != 61)&base.B2i32(4294967168 < uint32(c-128)) == 0 {
		goto m
	}
	af = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = ah + 256
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 0, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u < 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = w & -65281
	goto c
a:
	return 0
o:
	j = -1
	goto e
k:
	f = -1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, 61, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I < 0 {
		b = f
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, 13, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 0 {
		b = f
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, 10, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		b = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = T & -65281
	goto l
m:
	g = -1
	U = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 61, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U < 0 {
		b = g
		goto b
	}
	h = int32(uint32(c)>>4) & 15
	if uint32(h) < 10 {
		goto p
	}
	o = h + 55
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, o, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		b = g
		goto b
	}
	i = c & 15
	if uint32(i) < 10 {
		goto r
	}
	p = i + 55
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, p, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 0 {
		b = g
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = ae + 768
	goto c
p:
	o = h | 48
	goto q
r:
	p = i | 48
	goto s
n:
	j = -1
	goto e
}
func Fn3877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, D, E, p, q, h, r, i, b, F, s, j, G, t, u, c int32
	var f, H, v, I, J, K, L, w, x, k, y, l, d, N, z, n int32
	var A, O, o, e, g, P, B, Q, R, S, T int32
	if base.B2i32(1 < l3-l0)&base.B2i32(2 <= uint32(l2)) == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	p = D | E<<8
	if p == 65534 {
		goto c
	}
	w = 2
	if uint32(l1) <= uint32(w) {
		goto d
	}
	x = l1
e:
	if p == 65279 {
		goto f
	}
	k = l1
g:
	y = l3 - (l0 + k)
	if uint32(l2) < uint32(y) {
		goto h
	}
	l = y
i:
	if 2 <= uint32(l) {
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	return N
b:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	return C
c:
	q = 2
	if uint32(l1) <= uint32(q) {
		goto l
	}
	h = l1
m:
	r = l3 - (l0 + h)
	if uint32(l2) < uint32(r) {
		goto n
	}
	i = r
o:
	if 2 <= uint32(i) {
		goto p
	}
q:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	return F
r:
	s = b + i&-2
	if uint32(l3) < uint32(s) {
		goto s
	}
	j = s
t:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if G&252 == 216 {
		goto u
	}
	t = 0
v:
	u = j + t
	c = u - b
	if 2 <= uint32(c) {
		goto w
	}
	if b == u {
		goto x
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	L = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[16])))
	return L
l:
	h = q
	goto m
n:
	i = l2
	goto o
p:
	b = l0 + h&-2
	if 1 < l3-b {
		goto r
	}
	goto q
s:
	j = l3
	goto t
u:
	t = -2
	goto v
w:
	f = Fn9488(m, c, 1, 24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = f + 16
	if c != 0 {
		goto y
	}
z:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(v+c))) = uint8(I)
	return f
a:
	return 0
y:
	base.MemoryCopy(m, v, b, c)
	goto z
x:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	return J
A:
	z = d + l&-2
	if uint32(l3) < uint32(z) {
		goto B
	}
	n = z
C:
	A = n - 2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if O&252 == 216 {
		goto D
	}
	o = n
E:
	e = o - d
	if 2 <= uint32(e) {
		goto F
	}
	if d == o {
		goto G
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	T = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[16])))
	return T
d:
	x = w
	goto e
f:
	k = x
	goto g
h:
	l = l2
	goto i
j:
	d = l0 + k&-2
	if 1 < l3-d {
		goto A
	}
	goto k
B:
	n = l3
	goto C
D:
	o = A
	goto E
F:
	g = Fn9488(m, e, 1, 24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if e != 0 {
		goto H
	}
I:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(B+e))) = uint8(Q)
	return g
H:
	base.MemoryCopy(m, B, d, e)
	goto I
G:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	return R
}
func Fn4010(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, u, v, w, g, x, y, z, e, f, A, B, C, D, E int32
	var F, G, d, h, i, H, j, I, k, J, l, K, L, n, N, o int32
	var p, O, P, Q, R, S, q, T, U, V, W, r, X, Y, Z, aa int32
	var s, ab, ac, ad, ae, t, af, ag, ah, ai, aj int32
	c = m.G0
	b = c + -64
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c + -8
	if v == 8 {
		goto e
	}
	g = 0
f:
	x = Fn9561(m, u, g, 8712297, c+-32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(D) <= 1 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch h {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L == 8 {
		goto k
	}
	n = 2
l:
	Fn9533(m, n, 9107316, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
e:
	g = l0 + 16
	goto f
a:
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn11869(m, 0, 8914978, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+124))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, p, h, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
n:
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(i)
	o = c + -12
	goto c
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 2 <= uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	o = c + -12
	goto c
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(i) < 2 {
		goto n
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H == 8 {
		goto p
	}
	j = 3
q:
	Fn9533(m, j, 9089920, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
p:
	j = 2
	goto q
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if J == 8 {
		goto r
	}
	l = 3
s:
	Fn9533(m, l, 9107398, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
r:
	l = 2
	goto s
k:
	n = 1
	goto l
m:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if S&1 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(q)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+108))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+116))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+108))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+112))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn4094(m, Z, ad, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4131(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, v, w, d, e, x, y, z, A, B, C, D int32
	var c, g, E, F, G, H, I, h, i, J, K, j, L, k, N, l int32
	var O, P, Q, R, S, n, T, U, V, W, X, o, Y, Z, aa, ab int32
	var ac, p, ad, ae, af, ag, ah, ai, q, aj, ak, al, am, an, f, ao int32
	var ap int32
	r = m.G0
	b = r - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	t = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	u = Fn9560(m, s, 8701677, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(A) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch H {
	case 0:
		h = 28
		goto c
	case 1:
		goto i
	default:
	}
	Fn9533(m, 2, 9025167, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn11869(m, 0, 8914978, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+856))
	K = *(*int32)(unsafe.Add(a, uint32(J+h)))
	j = m.T0[K].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[18]))
	if j == 0 {
		goto j
	}
	if k&4 != 0 {
		goto k
	}
d:
	f = Fn9493(m, 1, 12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ap-8))) = f
	goto b
i:
	h = 24
	goto c
j:
	if k&1 == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l)+856))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(n)+856))
	U = *(*int32)(unsafe.Add(a, uint32(T)+76))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+856))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+856))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn4094(m, V, aa, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+856))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+136))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn4095(m, 8399337, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, H, d, g, I, J, i, K, v, L, j, h, k, l, N, n int32
	var o, p, w, x, y, q, z, r, A, s, O, c, B, P, Q, C int32
	var D, t, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, b, ad int32
	var E, ae, F, af, ag, e int32
	var u, ah, G float64
	f = 0
	H = m.G0
	d = H - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	I = Fn11694(m, l1, d+28, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if I == 4 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if v <= 0 {
		e = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+28))
	j = L
	h = f
h:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == l1 {
		s = h
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == N {
		goto i
	}
j:
	A = h + 1
	if v != A {
		j = j + 12
		h = A
		goto h
	}
	e = 0
b:
	m.G0 = d + 32
	return e
e:
	Fn4368(m, g, d+8, s, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if l2 != 0 {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	b = base.B2i32(ac != 1)
a:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ad == 0 {
		e = b
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ae - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		e = b
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn11795(m, af)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		e = b
		goto b
	}
c:
	return 0
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if i < 0 {
		e = f
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if K <= i {
		e = f
		goto b
	}
	s = i
	goto e
i:
	n = 0
	if l == n {
		r = n
		goto f
	}
	o = k + 16
	p = l1 + 16
	w = l
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if x == y {
		goto m
	}
	r = x - y
f:
	if r == 0 {
		s = h
		goto e
	}
	goto j
m:
	q = 1
	z = w - q
	if z != 0 {
		o = o + q
		p = p + q
		w = z
		goto l
	}
	r = n
	goto f
k:
	c = d + 8
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B == 10 {
		ab = *(*int32)(unsafe.Add(a, uint32(c)))
		c = ab + 8
		goto n
	}
	switch B - 3 {
	case 0:
		goto d
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	default:
	}
u:
	b = 0
	goto a
t:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	b = base.B2i32(aa != 0)
	goto a
s:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if W == 3283 {
		goto v
	}
	X = Fn11660(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	b = X
	goto a
r:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+24))
	b = base.B2i32(T != 0)
	goto a
d:
	b = 1
	goto a
q:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if 1 < uint32(D) {
		goto d
	}
	t = 0
	if D == t {
		b = t
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if R == 48 {
		b = t
		goto a
	}
	goto d
p:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(u, u) != 0 {
		goto w
	}
	G = u
x:
	if base.F64_ne(G, float64(0)) != 0 {
		goto d
	}
	goto u
o:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	b = base.B2i32(P != 0)
	goto a
w:
	Fn11636(m, 18)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	ah = *(*float64)(unsafe.Add(a, uint32(c)))
	G = ah
	goto x
v:
	b = 1
	goto a
}
func Fn4699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, ak, j, I, r, J, s, t, al, K, am, f, L, N, O, P int32
	var u, g, v, h, w, an, ao, x, Q, R, S, k, l, ap, aq, ar int32
	var T, c, as, U, at, y, V, au, av, aw, W, X, ax, ay, az, Y int32
	var z, A, aA, b, aB, aC, aD, aE, Z, aF, aG, B, C, aH, aa, D int32
	var ab, n, o, aI, ac, aJ, aK, ad, E, ae, F, G, aL, aM, af, aN int32
	var aO, aP, ag, H, ah, aQ, aR, aS, aT, aU, aV, aW, p, aX, aY, ai int32
	var aZ, i, a0, a1, aj, q, a2, d int32
	_ = aF
	e = 0
	ak = m.G0
	j = ak - 16
	m.G0 = j
	I = *(*int32)(unsafe.Add(a, _consts[20]))
	if I != 0 {
		f = I
		goto e
	}
	r = 0
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	if J == r {
		f = r
		goto e
	}
	s = J
l:
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto m
	}
n:
	K = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if K != 0 {
		s = K
		goto l
	}
	f = r
e:
	if f == 0 {
		d = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(L) < 7 {
		d = e
		goto a
	}
	N = f + 16
	O = 9214035
	P = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if P != 0 {
		goto o
	}
	S = O
p:
	k = S
	l = 0
f:
	ap = Fn27806(m, l)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ar = Fn27806(m, aq)
	a = m.M
	if ap-ar != 0 {
		d = e
		goto a
	}
	T = 0
	c = Fn4836(m, N, L, T, 2, T)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto a
	}
	U = c + 16
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = 0
	V = Fn4877(m, U, at, y, y, y)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if V == 0 {
		goto q
	}
	if l1 != 0 {
		goto r
	}
	A = V + 36
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn4834(m, l0+16, aA, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aC == 47 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == 0 {
		goto t
	}
	B = Z
u:
	C = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(C+(aH|B)<<2)))
	if aa == -1 {
		goto v
	}
	D = aa + C
	ab = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ab == b {
		F = D
		goto h
	}
	n = D
	o = ab
w:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aI != B {
		goto g
	}
	if o == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac != aJ {
		goto g
	}
	aK = Fn27942(m, o+16, b+16, ac)
	a = m.M
	if aK == 0 {
		F = n
		goto h
	}
g:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ad == -1 {
		goto x
	}
	E = ad + C
	ae = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ae != b {
		n = E
		o = ae
		goto w
	}
	F = E
h:
	G = F
i:
	if G != 0 {
		goto j
	}
y:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aL&64 != 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	af = aM - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto k
	}
	Fn9438(m, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
k:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aO&64 != 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = aP - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	H = 0
	if ag == H {
		q = H
		goto c
	}
	d = H
a:
	m.G0 = j + 16
	return d
A:
	am = *(*int32)(unsafe.Add(a, uint32(t)+104))
	f = am
	goto e
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if al != 1 {
		goto A
	}
	goto n
o:
	u = f + 17
	g = O
	v = 6
	h = P
B:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if w == 0 {
		k = g
		l = h
		goto f
	}
	if v == 0 {
		k = g
		l = h
		goto f
	}
	if h != w {
		goto C
	}
D:
	x = 1
	Q = g + x
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if R != 0 {
		u = u + x
		g = Q
		v = v - x
		h = R
		goto B
	}
	S = Q
	goto p
C:
	an = Fn27806(m, h)
	a = m.M
	ao = Fn27806(m, w)
	a = m.M
	if an != ao {
		k = g
		l = h
		goto f
	}
	goto D
b:
	return 0
c:
	Fn9438(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	d = q
	goto a
q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 != 0 {
		d = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	W = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W == 0 {
		q = e
		goto c
	}
	d = e
	goto a
d:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a0&64 != 0 {
		d = i
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = i
		goto a
	}
	q = i
	goto c
r:
	X = Fn4876(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if X != 0 {
		i = X
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&64 != 0 {
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = az - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	z = 0
	if Y == z {
		q = z
		goto c
	}
	d = z
	goto a
E:
	d = 0
	goto a
j:
	ah = b + 16
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aQ == 47 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	aV = Fn11845(m, 4096, 9030753, j)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	p = aV
G:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aX&64 != 0 {
		i = p
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = aY - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		i = p
		goto d
	}
	Fn9438(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	i = p
	goto d
s:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = Fn11250(m, A, b+17, aD-1)
	a = m.M
	if aE == 0 {
		goto y
	}
	goto j
t:
	aF = Fn11765(m, b)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = aG
	goto u
v:
	G = 0
	goto i
x:
	G = 0
	goto i
z:
	d = 0
	goto a
F:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = Fn11779(m, 9214035, 7, U, aR, ah, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	p = aT
	goto G
}
func Fn4742(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s, d, t, u, c, e, v, f, w, x int32
	var g, y, z, h, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, i, O, P, j, Q, R, S, T, U, V, W, X, Y, k, Z int32
	var aa, ab, ac, l, ad, ae, af, ag, ah, ai, aj int32
	_, _, _, _, _, _, _ = w, A, H, U, ab, ae, ai
	n = m.G0
	b = n - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 84
	r = Fn9560(m, p, 9289583, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	c = d - u
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto e
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e)+228)))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if y != 1 {
		goto c
	}
	if g&128 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[25]))
	h = 0
	A = Fn10001(m, z, h, 8402212, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, _consts[23]))
	f = 0
	w = Fn10001(m, v, f, 8490495, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
c:
	if g&256 == 0 {
		goto d
	}
	C = Fn4880(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != -1 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int32)(unsafe.Add(a, _consts[26]))
	H = Fn10001(m, G, 0, 8787063, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
d:
	J = Fn11253(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	j = Fn9183(m, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	if j == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	X = Fn7041(m, W, 3601, b+60)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto g
	}
	ai = Fn9230(m, k, 3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
f:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, _consts[26]))
	U = Fn10001(m, T, 0, 8831226, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
g:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Z)+184)) = k
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = Fn4818(m, aa, b+88)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	ad = *(*int32)(unsafe.Add(a, _consts[26]))
	ae = Fn10001(m, ad, 0, 8580213, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9438(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var n, a, f, o, d, p, q, g, r, h, s, i, t, u, j, k int32
	var e, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, l, O, P, c int32
	n = m.G0
	a = n - 96
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = 0
	f = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+51)) = uint8(f)
	*(*uint8)(unsafe.Add(b, uint32(a)+50)) = uint8(f)
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 76
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a+24))) = a + 51
	*(*int32)(unsafe.Add(b, uint32(a+28))) = a + 52
	*(*int32)(unsafe.Add(b, uint32(a+32))) = a + 50
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 60
	d = -1
	p = Fn9560(m, o, 9287655, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		c = d
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a)+51)))
	if g == 0 {
		goto d
	}
e:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(a)+50)))
	if h != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(a)+52))
	if 0 <= s {
		goto c
	}
f:
	i = 0
	Fn8924(m, i, 2, 9218698, i)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = d
b:
	m.G0 = a + 96
	return c
a:
	return 0
c:
	u = *(*int32)(unsafe.Add(b, uint32(a)+76))
	j = *(*int32)(unsafe.Add(b, uint32(u)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+24))
	if k <= 0 {
		c = d
		goto b
	}
	e = 1
	Fn5440(m, a+80, g<<(uint(e)%32)^6+(h<<(uint(e)%32)^2)+k<<(uint(e)%32), 9063332, 10)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn5441(m, a+80, 9063347, 5)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(a)+72))
	y = *(*int32)(unsafe.Add(b, uint32(a)+64))
	Fn5441(m, a+80, x, y)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(a)+68))
	B = *(*int32)(unsafe.Add(b, uint32(a)+60))
	Fn5441(m, a+80, A, B)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(a)+51)))
	if D == 0 {
		goto g
	}
h:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(a)+50)))
	if H == 0 {
		goto i
	}
j:
	L = Fn5406(m, a+80, j, l1, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+80))
	if L < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = l
	P = *(*int32)(unsafe.Add(b, uint32(a)+84))
	*(*int32)(unsafe.Add(b, uint32(l3))) = P
	c = 0
	goto b
d:
	r = *(*int32)(unsafe.Add(b, uint32(a)+56))
	if r < 0 {
		goto f
	}
	goto e
g:
	Fn5441(m, a+80, 9022587, 5)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(a)+56))
	Fn5476(m, a+80, F)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	Fn5441(m, a+80, 9086251, 5)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(a)+52))
	Fn5476(m, a+80, J)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
k:
	Fn9438(m, l)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn5575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, i, j, q, D, n, r, s, k, t, o, d, E, F, G int32
	var H, I, l, J, u, e, v, K, p, L, f, w, x, c, N, y int32
	var O, P, z, Q, A, R, S, T, U, g, V, B, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, h int32
	C = m.G0
	b = C - 16
	m.G0 = b
	i = -1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j == 0 {
		h = i
		goto b
	}
	q = l1 + 16
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	s = base.I32_rem_u_s(D, r)
	k = 0
	t = n
	o = r
f:
	d = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(s) < uint32(k) {
		l = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(E+k) <= uint32(s) {
		l = o
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = Fn5545(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	l = I
e:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = J + k
	if uint32(u) < uint32(l) {
		k = u
		t = d
		o = l
		goto f
	}
h:
	v = 0
	Fn8924(m, v, 2, 8838658, v)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = i
b:
	m.G0 = b + 16
	return h
i:
	p = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if p == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+12))
	f = L
	w = p + 16
k:
	x = f + j
	c = Fn9485(m, x&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	y = c + 16
	if f != 0 {
		goto l
	}
m:
	if j != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	O = Fn5471(m, e, 0, b+12, 9037432, 9051863, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&64 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	A = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	if z&128 != 0 {
		goto p
	}
	Fn9438(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn5446(m, e, S, O)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto q
	}
r:
	B = 0
	Fn8924(m, B, 2, 8596023, B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = i
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto i
	}
	goto h
a:
	return 0
j:
	f = 17
	w = 22812912
	goto k
l:
	base.MemoryCopy(m, y, w, f)
	goto m
n:
	base.MemoryCopy(m, f+y, q, j)
	goto o
p:
	Fn27978(m, c)
	a = m.M
	goto c
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ab != 2 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ac != 58 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ad != 49 {
		goto d
	}
	Fn9438(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = 0
	goto b
q:
	g = Fn5458(m, e, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if g != 0 {
		goto s
	}
	goto r
d:
	Fn9438(m, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = i
	goto b
}
func Fn6033(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, c, v, w, j, b, o, x, y, p, z, A, B, q, C, D int32
	var E, f, g, F, k, G, h, H, I, l, J, K, L, N, O, d int32
	var e, P, Q, n, R, r, i, S, T, s, U, V, W, t int32
	_, _ = N, V
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if b == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = A + int32(uint32(B)>>14)&1
	if q == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = Fn11253(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	f = C
	g = 0
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if F&4 != 0 {
		goto g
	}
	l = b
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j-24))))
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	N = Fn9569(m, c, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = Fn9458(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(base.B2i32(uint32(g) < uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 4
	*(*int32)(unsafe.Add(a, uint32(d-16))) = e
	Q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(d-12))) = Q
	if J != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if S&64 != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	s = 262
l:
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = s
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = Fn11301(m, U, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = g + 1
	if q != t {
		f = f + 20
		g = t
		goto f
	}
b:
	m.G0 = c + 16
	return
c:
	Fn9523(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	if o != 0 {
		goto m
	}
n:
	p = 0
	Fn11869(m, p, 8491073, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = *(*int32)(unsafe.Add(a, _consts[28]))
	if x == y {
		goto b
	}
	goto n
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
g:
	k = Fn9469(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.MemoryCopy(m, k, b, int32(156))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if H&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	l = k
	goto h
o:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	goto p
i:
	n = *(*int32)(unsafe.Add(a, uint32(j-32)))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(d-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(d-32))) = n
	goto j
k:
	s = 6
	goto l
}
func Fn6051(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, f, aa, ab, ac, g, s, ad, ae, t, af, u, ag, d, v, w int32
	var x, c, y, z, A, i, j, B, ah, C, ai, D, k, E, l, aj int32
	var ak, b, F, G, al, H, I, J, n, o, K, am, L, an, N, p int32
	var O, q, P, ao, ap, aq, ar, as, Q, at, R, au, av, aw, S, ax int32
	var T, ay, az, U, aA, V, aB, aC, e, aD, W, aE, aF, aG, r, X int32
	var h, aH, aI, Y int32
	_, _, _, _, _ = aq, au, ay, aB, aF
	Z = m.G0
	f = Z - 16
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(ac-16)))
	if g == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u)+11)))
	if ag&1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, _consts[29]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+260))
	c = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if v == c {
		goto j
	}
	b = v
	F = w
k:
	G = *(*int32)(unsafe.Add(a, uint32(F)+264))
	al = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if al == b {
		goto l
	}
m:
	P = Fn10037(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if P != 0 {
		e = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	ap = *(*int32)(unsafe.Add(a, _consts[28]))
	aq = Fn10001(m, ap, 0, 8440587, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
a:
	m.G0 = f + 16
	return
h:
	Fn9523(m)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		goto a
	}
b:
	return
i:
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if s != 0 {
		goto n
	}
o:
	t = 0
	Fn11869(m, t, 8491073, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
n:
	ad = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ae = *(*int32)(unsafe.Add(a, _consts[28]))
	if ad == ae {
		goto a
	}
	goto o
c:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aD&268435456 != 0 {
		goto p
	}
	W = 25549336
q:
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	aF = Fn9569(m, l1, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(r-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(r-16))) = e
	*(*int32)(unsafe.Add(a, uint32(r-12))) = e
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = h
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aH&64 != 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
	Y = 262
s:
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = Y
	goto a
t:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if S == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if U != 0 {
		e = U
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, _consts[28]))
	V = 0
	aB = Fn10001(m, aA, V, 8462914, V)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto a
v:
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if Q != 0 {
		e = Q
		goto c
	}
	at = *(*int32)(unsafe.Add(a, _consts[28]))
	R = 0
	au = Fn10001(m, at, R, 8618686, R)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
j:
	y = 16
	z = d + y
	A = x + y
	if z == A {
		goto w
	}
	if c == 0 {
		goto d
	}
	i = z
	j = A
	B = c
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[30]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[30]))))
	if C == D {
		goto y
	}
	l = C - D
e:
	if l == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, _consts[29]))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = ak
	F = aj
	goto k
w:
	l = 0
	goto e
d:
	l = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto e
y:
	k = 1
	E = B - k
	if E != 0 {
		i = i + k
		j = j + k
		B = E
		goto x
	}
	goto d
l:
	H = 16
	I = d + H
	J = G + H
	if I == J {
		goto z
	}
	if b == 0 {
		goto f
	}
	n = I
	o = J
	K = b
A:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[30]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[30]))))
	if L == N {
		goto B
	}
	q = L - N
g:
	if q == 0 {
		goto t
	}
	goto m
z:
	q = 0
	goto g
f:
	q = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto g
B:
	p = 1
	O = K - p
	if O != 0 {
		n = n + p
		o = o + p
		K = O
		goto A
	}
	goto f
u:
	ax = *(*int32)(unsafe.Add(a, _consts[28]))
	T = 0
	ay = Fn10001(m, ax, T, 8618619, T)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
p:
	W = 25549332
	goto q
r:
	Y = 6
	goto s
}
func Fn6148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, z, A, B, d, h, C, D, i, E, F, j int32
	var G, k, l, H, I, e, J, K, L, n, N, f, o, O, p, c int32
	var P, Q, R, S, T, U, g, V, q, r, s, W, X, Y, Z, aa int32
	var t, u int32
	_ = Z
	v = m.G0
	b = v - 32
	m.G0 = b
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 27
	y = Fn9560(m, x, 9287642, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if A == 1 {
		goto g
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(B-16)))
	if d == 0 {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if F&1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if j == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	k = *(*int32)(unsafe.Add(a, uint32(G+j)))
	if k != 0 {
		goto j
	}
k:
	H = Fn9563(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
d:
	J = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if J == 0 {
		goto l
	}
	K = Fn11253(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if n == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = N
	o = n * 24
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if O == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+20)))
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if P == 11 {
		goto n
	}
o:
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T&U == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if q&65280 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r&15 != 8 {
		goto p
	}
	s = 0
q:
	if s == 0 {
		goto r
	}
	Fn11800(m, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = Fn11284(m, Y, p, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	t = 24
	u = o - t
	if u != 0 {
		f = f + t
		o = u
		goto m
	}
b:
	m.G0 = b + 32
	return
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 7
	goto h
i:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 0 {
		goto s
	}
t:
	i = 0
	Fn11869(m, i, 8491073, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
s:
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	D = *(*int32)(unsafe.Add(a, _consts[28]))
	if C == D {
		goto b
	}
	goto t
c:
	e = d + 132
	goto d
j:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		e = l
		goto d
	}
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
n:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	R = Fn9564(m, c, p, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	goto o
p:
	s = r & 128
	goto q
r:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	goto f
}
func Fn6178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, f, ak, al, am, c, F, an, ao, G, ap, aq, ar, as, H, I int32
	var J, e, o, at, K, p, au, b, av, aw, q, L, N, ax, d, O int32
	var ay, az, r, s, aA, P, t, Q, j, k, aB, R, aC, aD, S, u int32
	var T, v, w, U, V, W, aE, aF, x, y, aG, X, z, Y, l, n int32
	var aH, Z, aI, aJ, aa, A, ab, B, C, ac, aK, aL, g, aM, aN, ad int32
	var aO, h, aP, aQ, aR, ae, af, i, aS, aT, D, aU, aV, aW, aX, ag int32
	var aY, aZ, a0, E, ah, ai int32
	_, _, _ = ay, aE, aU
	aj = m.G0
	f = aj - 16
	m.G0 = f
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ak != 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(am-16)))
	if c == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if aq == 0 {
		goto m
	}
	ar = Fn11253(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	H = *(*int32)(unsafe.Add(a, uint32(c)+296))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto b
	}
	J = H
	e = I
	o = 0
n:
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if at != 0 {
		goto o
	}
	E = J
p:
	ah = o + 1
	ai = *(*int32)(unsafe.Add(a, uint32(E+ah<<2)))
	if ai != 0 {
		J = E
		e = ai
		o = ah
		goto n
	}
b:
	m.G0 = f + 16
	return
k:
	Fn9523(m)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		goto b
	}
a:
	return
l:
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	if F != 0 {
		goto q
	}
r:
	G = 0
	Fn11869(m, G, 8491073, G)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
q:
	an = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ao = *(*int32)(unsafe.Add(a, _consts[28]))
	if an == ao {
		goto b
	}
	goto r
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K != 0 {
		h = K
		goto c
	}
	p = 0
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	b = Fn11703(m, au, p)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if aw == 0 {
		g = p
		goto f
	}
	q = 4
	L = p
s:
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+292))
	d = *(*int32)(unsafe.Add(a, uint32(ax+q)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O == 0 {
		goto t
	}
	r = O
u:
	s = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = *(*int32)(unsafe.Add(a, uint32(s+(aA|r)<<2)))
	if P == -1 {
		goto v
	}
	t = P + s
	Q = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if Q == d {
		v = t
		goto g
	}
	j = t
	k = Q
w:
	aB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aB != r {
		goto d
	}
	if k == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R != aC {
		goto d
	}
	aD = Fn27942(m, k+16, d+16, R)
	a = m.M
	if aD == 0 {
		v = j
		goto g
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if S == -1 {
		goto x
	}
	u = S + s
	T = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if T != d {
		j = u
		k = T
		goto w
	}
	v = u
g:
	w = v
h:
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = U + 44
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W == 0 {
		goto y
	}
	x = W
z:
	y = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = *(*int32)(unsafe.Add(a, uint32(y+(aG|x)<<2)))
	if X == -1 {
		goto A
	}
	z = X + y
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y == b {
		B = z
		goto i
	}
	l = z
	n = Y
B:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aH != x {
		goto e
	}
	if n == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z != aI {
		goto e
	}
	aJ = Fn27942(m, n+16, b+16, Z)
	a = m.M
	if aJ == 0 {
		B = l
		goto i
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aa == -1 {
		goto C
	}
	A = aa + y
	ab = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ab != b {
		l = A
		n = ab
		goto B
	}
	B = A
i:
	C = B
j:
	if C != 0 {
		goto D
	}
	ac = L + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if uint32(ac) < uint32(aK) {
		q = q + 8
		L = ac
		goto s
	}
	g = 0
f:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aM&64 != 0 {
		h = g
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = aN - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		h = g
		goto c
	}
	Fn9438(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	h = g
c:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = aQ + aR
	af = ae + 2
	i = Fn9485(m, af&-8+24)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	D = 16
	*(*int32)(unsafe.Add(a, uint32(f))) = h + D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aT + D
	aU = Fn9111(m, i+D, ae+3, 8561776, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+296))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+o<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	Fn9576(m, l1, ag+16, aY, i)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+296))
	E = a0
	goto p
D:
	aL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g = aL
	goto f
t:
	ay = Fn11765(m, d)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = az
	goto u
v:
	w = 0
	goto h
x:
	w = 0
	goto h
y:
	aE = Fn11765(m, b)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = aF
	goto z
A:
	C = 0
	goto j
C:
	C = 0
	goto j
}
func Fn6265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, N, O, c, s, P, Q, t, R, S, u, T, v int32
	var w, U, V, e, d, x, W, X, l, n, Y, y, o, z, f, g int32
	var Z, A, aa, ab, B, p, C, q, h, ac, ad, ae, af, ag, i, ah int32
	var ai, aj, ak, al, am, j, an, D, ao, ap, aq, r, ar, E, F, as int32
	var at, G, H, au, k, av, aw, I int32
	_, _, _, _ = W, af, al, ap
	J = m.G0
	b = J - 48
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	L = Fn9560(m, K, 9051863, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(O-16)))
	if c == 0 {
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if S&1 == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if u == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[31]))
	v = *(*int32)(unsafe.Add(a, uint32(T+u)))
	if v != 0 {
		goto i
	}
j:
	U = Fn9563(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = U
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x == 0 {
		goto k
	}
	l = x
l:
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(n+(Y|l)<<2)))
	if y == -1 {
		goto m
	}
	o = y + n
	z = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if z == d {
		q = o
		goto f
	}
	f = o
	g = z
n:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Z != l {
		goto c
	}
	if g == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A != aa {
		goto c
	}
	ab = Fn27942(m, g+16, d+16, A)
	a = m.M
	if ab == 0 {
		q = f
		goto f
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B == -1 {
		goto o
	}
	p = B + n
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C != d {
		f = p
		g = C
		goto n
	}
	q = p
f:
	h = q
g:
	if h == 0 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if ah&64 == 0 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	an = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if an != 0 {
		goto r
	}
	D = 25549544
s:
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	ap = Fn9569(m, l1, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(r-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(r-16))) = i
	ar = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(r-12))) = ar
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = j
	F = 6
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if as&64 != 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = at + 1
	G = 262
u:
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(i)+24))
	k = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = k
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if av&64 != 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aw + 1
	I = 262
w:
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = I
b:
	m.G0 = b + 48
	return
a:
	return
h:
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if s != 0 {
		goto x
	}
y:
	t = 0
	Fn11869(m, t, 8491073, t)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
x:
	P = *(*int32)(unsafe.Add(a, uint32(s)+16))
	Q = *(*int32)(unsafe.Add(a, _consts[28]))
	if P == Q {
		goto b
	}
	goto y
d:
	e = c + 132
	goto e
i:
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w != 0 {
		e = w
		goto e
	}
	goto j
k:
	W = Fn11765(m, d)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = X
	goto l
m:
	h = 0
	goto g
o:
	h = 0
	goto g
p:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[28]))
	af = Fn10001(m, ae, 0, 8440339, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
q:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	ak = *(*int32)(unsafe.Add(a, _consts[28]))
	al = Fn10001(m, ak, 0, 8800971, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
r:
	D = 25549548
	goto s
t:
	G = F
	goto u
v:
	I = F
	goto w
}
func Fn6286(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, A, i, k, B, C, l, D, E, j, n, F, g int32
	var o, G, h, H, p, c, d, I, q, J, K, L, N, r, s, t int32
	var e, f, O, u, P, v, w, Q, R, S, T int32
	_, _ = L, S
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(A-16)))
	if i == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = int32(uint32(E) >> 8)
	if j == 8388607 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	if n != 0 {
		goto g
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[28]))
	S = Fn10001(m, R, 0, 9032370, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
d:
	Fn9523(m)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto a
	}
b:
	return
e:
	k = *(*int32)(unsafe.Add(a, _consts[6]))
	if k != 0 {
		goto i
	}
j:
	l = 0
	Fn11869(m, l, 8491073, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(k)+16))
	C = *(*int32)(unsafe.Add(a, _consts[28]))
	if B == C {
		goto a
	}
	goto j
f:
	if l2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	F = *(*int32)(unsafe.Add(a, _consts[34]))
	g = F
	o = n * 24
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if G == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if H != j {
		goto c
	}
	if l2 != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, _consts[35]))
	L = Fn9569(m, l1, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(r-16))) = h
	*(*int64)(unsafe.Add(a, uint32(r-12))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	e = Fn27955(m, t)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = f + 16
	if e != 0 {
		goto m
	}
n:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = f
	goto a
c:
	v = 24
	w = o - v
	if w != 0 {
		g = g + v
		o = w
		goto k
	}
	goto h
l:
	p = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c = Fn27955(m, p)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	q = d + 16
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(J)
	goto a
o:
	base.MemoryCopy(m, q, p, c)
	goto p
m:
	base.MemoryCopy(m, u, t, e)
	goto n
}
func Fn6312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, k, w, x, y, i, g, d, l, z, n, o, c, A, B int32
	var C, p, D, E, F, G, h, H, e, I, q, J, K, L, N, j int32
	var O, P, Q, R, r, S, s, T, t, U, u, V, f, W, X, Y int32
	_ = O
	v = m.G0
	b = v - 32
	m.G0 = b
	k = Fn8012(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	x = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if x == 1 {
		goto f
	}
g:
	if l1 == 0 {
		goto h
	}
	i = l0 + l1
	g = l0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	d = 0
j:
	l = g + d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z == 124 {
		goto k
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + n
	o = d + n
	if uint32(g+o) < uint32(i) {
		d = o
		goto j
	}
	f = -1
b:
	Fn6310(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn8013(m, X)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = b + 32
		return f
	}
a:
	return 0
f:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(y)
	goto g
h:
	f = 0
	goto b
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto m
	}
	t = -1
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	u = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		f = t
		goto b
	}
	Fn9438(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = t
	goto b
n:
	f = 0
	goto b
k:
	c = Fn9485(m, d&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	if d != 0 {
		goto o
	}
p:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 1
	p = Fn8017(m, b+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8018(m, p, b+28, i, b+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	G = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if G != 10 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[38]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if H != 7 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(I) < 2 {
		goto q
	}
	q = Fn11278(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if K&64 != 0 {
		j = q
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L - 1
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = N
d:
	O = Fn11285(m, j, c, b+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	r = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto e
	}
	Fn9438(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(s) < uint32(i) {
		g = s
		goto i
	}
	goto n
o:
	base.MemoryCopy(m, c+16, g, d)
	goto p
q:
	j = e
	goto d
m:
	f = -1
	goto b
}
func Fn6504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, z, A, l, B, C, D, g, c int32
	var E, d, F, G, H, n, e, f, o, h, p, q, i, I, J, K int32
	var L, N, O, P, Q, r, R int32
	var j, S, k int64
	_, _, _ = C, K, P
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	u = Fn9560(m, t, 8514385, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y != 64 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(l+89) <= 64 {
		goto f
	}
	g = l - -64
	c = Fn9485(m, g&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = b + 32
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H = m.G0
	n = 16
	e = H - n
	m.G0 = e
	f = c + n
	o = f - -64
	h = base.I32_wrap_i64(j)
	if h != 0 {
		goto g
	}
h:
	p = 0
	Fn27447(m, f, e+8, o, j, G)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if S != 64 {
		goto i
	}
	if d == 0 {
		i = p
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = j - -64
	i = p
c:
	m.G0 = e + 16
	if i != 0 {
		goto j
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if base.B2i32(uint64(k) <= 4294967270)&base.B2i32(uint64(k) <= uint64(base.I64_extend_i32_u(g))) == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	r = base.I32_wrap_i64(k)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(R)
b:
	m.G0 = b + 48
	return
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn6476(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	z = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn9536(m, z, 2, 8747444, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	B = *(*int32)(unsafe.Add(a, _consts[39]))
	C = Fn9980(m, B, 8424405, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	base.MemoryCopy(m, o, F, h)
	goto h
i:
	if d != 0 {
		goto l
	}
m:
	q = h - -64
	if q != 0 {
		goto n
	}
o:
	i = -1
	goto c
l:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto m
n:
	base.MemoryFill(m, f, int32(0), q)
	goto o
j:
	Fn9438(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[39]))
	K = Fn9980(m, J, 8590594, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
k:
	Fn9438(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[39]))
	P = Fn9980(m, O, 8424405, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6728(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, o, z, p, A, e, q, B, r, f, C, s, b, g, D, t int32
	var E, F, G, j, u, k, H, n, v, l, d, w, I, x, J, h int32
	var i, K, y, L int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	p = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	if o&128 != 0 {
		goto g
	}
	Fn9438(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(e) < 2 {
		goto d
	}
	q = l1 + 16
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q+e-1))))
	if B != 47 {
		goto d
	}
	r = 1
	if uint32(e-r) < 2 {
		b = r
		goto e
	}
	f = e
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f+(l1+14)))))
	if C != 47 {
		goto i
	}
	s = 2
	if uint32(s) <= uint32(f-s) {
		f = f - 1
		goto h
	}
	b = 1
e:
	g = Fn9485(m, b&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	t = g + 16
	if b != 0 {
		goto j
	}
k:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b+t))) = uint8(E)
	j = b
	u = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	if uint32(j) < 2 {
		goto m
	}
	k = j
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k+(l1+15)))))
	if H == 47 {
		goto o
	}
	n = 1
	v = k - n
	if uint32(n) < uint32(v) {
		k = v
		goto n
	}
	l = n
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&64 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	x = I - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto c
	}
	if w&128 != 0 {
		goto p
	}
	Fn9438(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
c:
	h = l - base.B2i32(l != 0)
	i = Fn9485(m, h&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	y = i + 16
	if h != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(h+y))) = uint8(L)
	return
g:
	Fn27978(m, c)
	a = m.M
	goto a
b:
	return
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if F&64 == 0 {
		goto s
	}
t:
	j = e
	u = l1
	goto l
i:
	b = f - 1
	goto e
j:
	base.MemoryCopy(m, t, q, b)
	goto k
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G + 1
	goto t
m:
	l = j
	goto f
o:
	l = k
	goto f
p:
	Fn27978(m, d)
	a = m.M
	goto c
q:
	base.MemoryCopy(m, y, l1+16, h)
	goto r
}
func Fn7117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, ah, c, z, A, ai, q, aj, B, C, ak, al, D, E, F, G int32
	var am, an, r, ao, H, g, ap, I, aq, J, ar, K, d, as, at, au int32
	var av, aw, ax, ay, h, f, az, L, aA, s, t, N, O, P, j, Q int32
	var k, R, aB, S, T, aC, e, U, aD, aE, u, v, aF, V, w, W int32
	var l, n, aG, X, aH, aI, Y, x, Z, y, o, aJ, aa, aK, p, aL int32
	var aM, aN, aO, aP, aQ, ab, ac, ad, aR, ae, af, aS, aT, aU, ag, b int32
	var aV int32
	_ = aD
	i = 0
	ah = m.G0
	c = ah - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-3) <= 4294967293 {
		goto j
	}
	if z == 1 {
		H = i
		goto f
	}
	q = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 4 {
		goto k
	}
	C = 2
	ak = Fn9548(m, q, c+28, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 0 {
		goto l
	}
	D = 9
	E = q
	F = C
m:
	G = 0
	Fn9525(m, D, F, G, G, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
c:
	m.G0 = c + 32
	return
f:
	g = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ap - 7 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ac == 10 {
		goto q
	}
	ae = g
	af = ac
r:
	switch af&255 - 2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8, 9, 13, 15:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 14:
		goto E
	case 16:
		goto F
	case 17:
		goto G
	default:
		ag = 8710061
	}
H:
	b = ag
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn9532(m, 1, 8677412, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto c
g:
	if uint32(r) < 2 {
		H = r
		goto f
	}
	Fn9533(m, 2, 9102543, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto c
l:
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = an
	goto g
j:
	A = 1
	Fn9524(m, A, 2)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		D = A
		E = i
		F = 0
		goto m
	}
b:
	return
k:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	r = B
	goto g
o:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+76))
	if at != 0 {
		goto I
	}
J:
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = *(*int32)(unsafe.Add(a, _consts[40]))
	if h != f {
		goto K
	}
	S = h
L:
	T = S + 44
	aC = *(*int32)(unsafe.Add(a, _consts[29]))
	e = *(*int32)(unsafe.Add(a, uint32(aC)+304))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U == 0 {
		goto M
	}
	u = U
N:
	v = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(T)+12))
	V = *(*int32)(unsafe.Add(a, uint32(v+(aF|u)<<2)))
	if V == -1 {
		goto O
	}
	w = V + v
	W = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if W == e {
		y = w
		goto h
	}
	l = w
	n = W
P:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aG != u {
		goto d
	}
	if n == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != aH {
		goto d
	}
	aI = Fn27942(m, n+16, e+16, X)
	a = m.M
	if aI == 0 {
		y = l
		goto h
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Y == -1 {
		goto Q
	}
	x = Y + v
	Z = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Z != e {
		l = x
		n = Z
		goto P
	}
	y = x
h:
	o = y
i:
	if o != 0 {
		goto R
	}
	aa = i
S:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = 0
	Fn10032(m, aa, d, aK, c+8, p, p, p, p)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	switch aM {
	case 0:
		goto c
	default:
	case 4:
		goto T
	}
	aO = Fn11633(m, c+8, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	Fn11796(m, c+8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	ab = aO
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	goto c
n:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if H == 0 {
		goto V
	}
	J = Fn7116(m, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if J < 0 {
		goto c
	}
	K = J
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto c
V:
	aq = *(*int32)(unsafe.Add(a, uint32(I)+24))
	K = aq
	goto W
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	av = *(*int32)(unsafe.Add(a, uint32(au)+76))
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	if ay != 0 {
		goto c
	}
	goto J
K:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if az&1 != 0 {
		goto X
	}
	P = h
Y:
	j = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(j == f)
	if j == f {
		k = Q
		goto e
	}
	if j != 0 {
		P = j
		goto Y
	}
	k = Q
e:
	R = k
Z:
	if R == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = aB
	goto L
X:
	L = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if L == 0 {
		goto aa
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+288))
	s = aA
	t = L - 1
ab:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = base.B2i32(N == f)
	if N == f {
		k = O
		goto e
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto ab
	}
	k = O
	goto e
aa:
	R = 0
	goto Z
M:
	aD = Fn11765(m, e)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = aE
	goto N
O:
	o = 0
	goto i
Q:
	o = 0
	goto i
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = aJ
	goto S
T:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = aN
	goto U
F:
	ag = 8704188
	goto H
t:
	b = 8779819
	goto a
s:
	b = 8799752
	goto a
A:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b = 8493834
	goto a
E:
	b = 8894789
	goto a
D:
	b = 8890053
	goto a
x:
	b = 8414624
	goto a
C:
	b = 8837936
	goto a
B:
	b = 8838188
	goto a
z:
	b = 8868385
	goto a
w:
	b = 8757634
	goto a
v:
	b = 8493975
	goto a
u:
	b = 8459706
	goto a
y:
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	b = aU + 16
	goto a
q:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	ae = ad + 8
	af = aR
	goto r
}
func Fn7187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, V, g, W, w, X, Y, Z, aa, ab, ac, h, n, x, ad, ae int32
	var f, y, z, A, af, i, B, ag, ah, ai, aj, ak, C, al, c, d int32
	var D, o, j, am, p, q, e, E, r, F, s, G, t, H, I, J int32
	var u, an, K, v, L, N, k, ao, b, ap, aq, ar, as, at, au, av int32
	var O, aw, P, ax, Q, ay, az, aA, R, S, T, U, aB int32
	_, _, _ = ai, aq, as
	l = 0
	V = m.G0
	g = V - 16
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 2 {
		goto g
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y != 7 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ab = Fn11256(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	h = l0 - -64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != 0 {
		goto i
	}
j:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if ax == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+24))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + aA
e:
	m.G0 = g + 16
	return
f:
	Fn9525(m, S, T, 0, U, R)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
g:
	w = 2
	Fn9524(m, w, w)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		R = l
		S = 1
		T = l
		U = l
		goto f
	}
a:
	return
h:
	R = l0 + 48
	S = 9
	T = 1
	U = 6
	goto f
i:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	f = ae
	y = x
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	switch z {
	case 0:
		goto c
	default:
		i = f
		B = z
	case 10:
		goto l
	}
m:
	switch B&255 - 4 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	C = Fn11646(m, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = C
	d = C
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < o {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o <= 47 {
		goto q
	}
r:
	p = d + 16
	q = g + 12
	e = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(E == 45)
	F = p + r
	s = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		b = e
		goto b
	}
	G = j - r
	if 10 < G {
		b = e
		goto b
	}
	if base.B2i32(G == 10)&base.B2i32(51 <= s) != 0 {
		b = e
		goto b
	}
	t = s - 48
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if E == 45 {
		goto s
	}
	H = 1
t:
	if j != H {
		goto u
	}
	k = t
v:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ao == 45 {
		goto w
	}
	if k < 0 {
		b = e
		goto b
	}
x:
	b = 1
b:
	if b == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = Fn11296(m, D, ap, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
y:
	if c == 0 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	O = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	P = y - 1
	if P != 0 {
		f = f + (ad<<1&8 ^ 24)
		y = P
		goto k
	}
	goto j
l:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	i = A + 8
	B = af
	goto m
o:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	c = 0
	d = ak
	goto p
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = Fn11296(m, ag, ah, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
d:
	as = Fn11283(m, D, d, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto y
q:
	if o != 45 {
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((am-58)&255) < 246 {
		goto d
	}
	goto r
s:
	H = 2
	goto t
u:
	I = r ^ -1 + j
	J = t
	u = F + 1
z:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	K = (an - 48) & 255
	if 9 < uint32(K) {
		b = e
		goto b
	}
	v = J*10 + K
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	L = 1
	N = I - L
	if N != 0 {
		I = N
		J = v
		u = u + L
		goto z
	}
	k = v
	goto v
w:
	if k-1 < 0 {
		b = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - k
	goto x
}
func Fn7263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, A, b, B, l, C, n, c, o, g, D, E, F, f, p, q int32
	var r, G, H, s, t, I, J, K, L, N, O, P, Q, R, u, v int32
	var w, x, S, i, y, T, h, U, j, z, V, k, W, d int32
	var X int64
	_ = L
	e = 0
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if B == e {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		d = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = e
	c = C
	o = l
	g = e
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if D&4 != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = E
	p = F
	q = g
	r = c + 24
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G == 0 {
		goto b
	}
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if H&64 != 0 {
		goto j
	}
	s = 262
k:
	t = s
l:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	L = Fn10030(m, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	switch O {
	case 0:
		d = -1
		goto a
	default:
	case 2:
		goto m
	case 3:
		goto n
	}
	P = Fn11659(m, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	Fn11796(m, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if l5 == P {
		goto b
	}
d:
	if l4 != 0 {
		goto o
	}
p:
	j = 1
	if l3 == 0 {
		d = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = V
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	if z&65280 == 0 {
		d = j
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	d = j
a:
	m.G0 = b + 48
	return d
q:
	d = 0
	goto a
g:
	f = n
	p = g
	q = g + 1
	r = c + 16
	goto h
b:
	u = o - 1
	if u != 0 {
		n = f
		c = r
		o = u
		g = q
		goto f
	}
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	t = 4
	goto l
j:
	s = 6
	goto k
c:
	return 0
n:
	if l5 == 0 {
		goto d
	}
	goto b
m:
	if l5 != 0 {
		goto d
	}
	goto b
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v&65280 == 0 {
		goto r
	}
	if v&255 == 10 {
		goto s
	}
	i = b
t:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
	h = i
e:
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l4))) = X
	goto p
r:
	h = b
	goto e
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = w + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if S == 0 {
		h = x
		goto e
	}
	i = x
	goto t
}
func Fn7511(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, P, x, Q, o, R, S, y, z, T, p, A, U, q, r, s int32
	var t, V, B, W, d, e, X, b, Y, f, C, Z, D, E, F, g int32
	var c, G, H, aa, I, ab, h, u, J, ac, ad, ae, v, af, i, K int32
	var L, j, k, ag, N, ah, l, w, ai, aj, ak, O int32
	var al, am int64
	n = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 2 {
		goto e
	}
	o = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto f
	}
	y = 1
	z = Fn9542(m, o, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if z != 0 {
		p = z
		goto c
	}
	q = 4
	r = o
	s = y
	t = 9
d:
	Fn9525(m, t, s, 0, q, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
g:
	B = 16
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b = Fn9488(m, X, B, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if f == 0 {
		l = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f != 1 {
		goto h
	}
	j = d
	k = C
i:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ag == 0 {
		l = j
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(k)))
	N = b + j<<4
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(N))) = am
	l = j + 1
b:
	w = Fn7509(m, p+B, W, b, l, -1)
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
	if w != 0 {
		goto j
	}
k:
	return
e:
	x = 2
	Fn9524(m, x, x)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		q = n
		r = n
		s = n
		t = 1
		goto d
	}
a:
	return
c:
	A = l0 - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U == 7 {
		goto g
	}
	q = 6
	r = A
	s = 2
	t = 9
	goto d
f:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	p = S
	goto c
h:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = 1
	E = Z << (uint(D) % 32) & 8
	F = E ^ 24
	g = d
	c = C
	G = f & -2
l:
	H = c + 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aa != 0 {
		goto m
	}
	h = g
n:
	u = c + (0 - E)
	J = u + 32
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ac != 0 {
		goto o
	}
	i = h
p:
	K = c + F + F
	L = G - 2
	if L != 0 {
		g = i
		c = K
		G = L
		goto l
	}
	if f&D == 0 {
		l = i
		goto b
	}
	j = i
	k = K
	goto i
m:
	al = *(*int64)(unsafe.Add(a, uint32(c)))
	I = b + g<<4
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(I))) = al
	h = g + 1
	goto n
o:
	ad = *(*int32)(unsafe.Add(a, uint32(u+24)))
	ae = *(*int32)(unsafe.Add(a, uint32(u+28)))
	v = b + h<<4
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	i = h + 1
	goto p
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	ak = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ak&64 != 0 {
		goto q
	}
	O = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto k
q:
	O = 6
	goto r
}
func Fn8203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, b, C, l, D, E, c, F, G, n, H, o, i, I, p, q int32
	var r, s, t, J, j, d, u, f, g, K, L, v, N, O, P, Q int32
	var R, w, h, S, k, T, e, x, y, z, U, A, V, W, X, Y int32
	var Z, aa, ab, ac int32
	var ad int64
	B = m.G0
	b = B - 48
	m.G0 = b
	Fn3554(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	D = Fn3557(m, 25632212, l, l2, l0, l1, l, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[41]))
	if D == 0 {
		i = c
		goto d
	}
	if c != 0 {
		goto e
	}
	o = 0
f:
	i = o
d:
	I = *(*int32)(unsafe.Add(a, _consts[42]))
	if I == 0 {
		goto g
	}
h:
	Fn9513(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return i
a:
	return 0
e:
	Fn3558(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+84))
	n = Fn2984(m, G, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = n
	o = n
	goto f
g:
	p = l4 | base.B2i32(i != 0)
	if p != 0 {
		goto i
	}
	q = 1
j:
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[43]))
	if r != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23159960
	e = 0
m:
	if p == 0 {
		goto n
	}
o:
	if l3 != 0 {
		goto p
	}
	Fn11796(m, b+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
i:
	q = l3
	goto j
q:
	Fn11796(m, b+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
r:
	t = Fn11256(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[43]))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u == j {
		k = j
		goto c
	}
	f = 0
	g = j
s:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = K + L*f
	N = *(*int32)(unsafe.Add(a, uint32(v)+8))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	P = Fn8188(m, t, N, O, b+44)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g != 0 {
		goto t
	}
	w = R
u:
	if P != 0 {
		goto v
	}
	h = g
w:
	S = *(*int32)(unsafe.Add(a, _consts[42]))
	if S != 0 {
		k = h
		goto c
	}
	if f != u-1 {
		f = f + 1
		g = h
		goto s
	}
	k = h
c:
	if d != 0 {
		goto x
	}
y:
	T = *(*int32)(unsafe.Add(a, _consts[42]))
	if T != 0 {
		goto q
	}
	e = k
	goto m
k:
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s != 0 {
		goto r
	}
	goto l
t:
	w = g
	goto u
v:
	h = w
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto y
n:
	if e != 0 {
		goto z
	}
	x = 9355702
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if e != 0 {
		goto B
	}
	y = 9355702
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if e != 0 {
		goto D
	}
	z = 9355702
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	U = *(*int32)(unsafe.Add(a, _consts[44]))
	A = Fn10001(m, U, 0, 8558566, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(A)+16))
	Fn9645(m, W, A, 8515591, 6, b+24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto o
z:
	x = 9258761
	goto A
B:
	y = e
	goto C
D:
	z = 9258561
	goto E
p:
	Fn11796(m, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Z
	ad = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ad
	goto b
}
func Fn9082(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, p, I, J, q, r, K, k, L, s, l, g, h, N int32
	var e, O, t, u, P, v, w, n, x, Q, R, i, S, T, y, U int32
	var z, V, c, A, f, B, W, X, Y, C, Z, D, E, F, G, H int32
	var o int32
	var aa, ab int64
	_ = U
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = Fn27941(m, b, 10, j)
	a = m.M
	if d != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < q {
		goto i
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b+q))) = uint8(r)
	G = b
	H = r
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	o = G
a:
	return o
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 0 {
		e = h
		goto c
	}
	if l == h {
		e = h
		goto c
	}
	if g != 0 {
		goto k
	}
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = N
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	O = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if O&1 != 0 {
		goto m
	}
	t = 300
n:
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[46])))
	if 0 < u {
		goto o
	}
p:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = P - v
	if w <= 0 {
		c = e
		goto d
	}
	n = w
	x = v
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, _consts[47]))
	i = m.T0[R].(func(*base.Module, int32, int32) int32)(m, Q+x, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto r
	}
	if 0 < i {
		goto s
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = V
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = Fn27941(m, c, 10, A)
	a = m.M
	if f != 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A < D {
		o = 0
		goto a
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(D+c))) = uint8(E)
	F = E
v:
	G = c
	H = F
	goto j
e:
	k = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = L + (b - k)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	if b != 0 {
		o = b
		goto a
	}
	l = k
	g = s
	goto b
f:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	goto e
h:
	if d-b <= 0 {
		goto f
	}
	p = d - 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if I != 13 {
		goto f
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(J)
	goto e
i:
	l = b
	g = j
	goto b
k:
	base.MemoryCopy(m, h, l, g)
	goto l
m:
	t = 408
	goto n
o:
	aa = *(*int64)(unsafe.Add(a, _consts[48]))
	if base.I64_extend_i32_u(u) < aa {
		c = e
		goto d
	}
	goto p
r:
	return 0
s:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = T + i
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	U = 25634432
	ab = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, _consts[48])) = ab + base.I64_extend_i32_u(i)
	z = n - i
	if 0 < z {
		n = z
		x = y
		goto q
	}
	goto t
u:
	if f-c <= 0 {
		goto g
	}
	B = f - 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if W != 13 {
		goto g
	}
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(X)
w:
	C = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = Z + (c - C)
	goto v
g:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(Y)
	goto w
}
func Fn9288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, h, j, k, c, o, p, q, r, s, t, u, v, l, w int32
	var g, x, y, z, A, B, d, C, i, D, E, F, G, H, I, n int32
	var J, K, L, N, O, P, Q, e, R, S int32
	var T, U int64
	f = m.G0
	b = f + -64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j | 128
	k = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	c = Fn9460(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(p)
	T = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T
	q = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = q
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = Fn10034(m, r, c, f+-16, 2, f+-48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	l = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	g = -1
	switch s + 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		e = g
	}
b:
	Fn11796(m, f+-16)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = S&-129 | j&128
		m.G0 = b - -64
		return e
	}
a:
	return 0
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if y == 0 {
		e = g
		goto b
	}
	z = Fn11659(m, f+-16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = g
		goto b
	}
	Fn11796(m, f+-16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	d = Fn9460(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(i)
	U = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U
	D = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = D
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = Fn10034(m, E, d, f+-16, i, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto d
	}
	Fn9438(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	switch F + 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		e = g
		goto b
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = x | 1
	e = g
	goto b
g:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 16
	Fn9216(m, l0, 0, 2, 1, 39, 9289039, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = g
	goto b
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if K != 4 {
		e = g
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
	e = 0
	goto b
}
func Fn9377(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, b, c, ae, af, h, r, i, s, t, u, v, j, w, x, y int32
	var z, A, B, C, D, E, k, d, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, g, l, S, T, ag, U, ah, V, W, n, X, e int32
	var o, Y, ai, Z, p, aa, aj, ab, q, ac, f int32
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ad != 0 {
		b = -1073741696
	} else {
		b = -2147483520
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ae == 0 {
		return b | 536870912
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if af&4 != 0 {
		h = b | 2097152
		r = *(*int32)(unsafe.Add(a, uint32(c)+20))
		if r == 0 {
			f = h
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+16))
			s = 4
			t = r << (uint(s) % 32)
			u = t - 16
			v = (int32(uint32(u)>>(uint(s)%32)) + 1) & 3
			if v == 0 {
				E = i
				k = h
			} else {
				j = i
				w = v << 4
				x = h
				for {
					y = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
					if y != 0 {
						z = int32(1024) << (uint(y) % 32)
					} else {
						z = 0
					}
					A = z | x
					B = 16
					C = j + B
					D = w - B
					if D != 0 {
						j = C
						w = D
						x = A
						continue
					}
					break
					break
				}
				E = C
				k = A
			}
			if uint32(u) < 48 {
				f = k
			} else {
				d = E
				F = k
				for {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(d+56))))
					if G != 0 {
						H = int32(1024) << (uint(G) % 32)
					} else {
						H = 0
					}
					I = int32(*(*uint8)(unsafe.Add(a, uint32(d+40))))
					if I != 0 {
						J = int32(1024) << (uint(I) % 32)
					} else {
						J = 0
					}
					K = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
					if K != 0 {
						L = int32(1024) << (uint(K) % 32)
					} else {
						L = 0
					}
					N = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
					if N != 0 {
						O = int32(1024) << (uint(N) % 32)
					} else {
						O = 0
					}
					P = H | (J | (L | (O | F)))
					Q = d - -64
					if Q != i+t {
						d = Q
						F = P
						continue
					}
					break
					break
				}
				f = P
			}
		}
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(c)+20))
		if R == 0 {
			f = b
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)+16))
			l = 24
			S = R * l
			T = S - l
			ag = base.I32_div_u_s(T, l)
			if ag&1 != 0 {
				n = b
				X = g
			} else {
				U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
				if U != 0 {
					ah = *(*int32)(unsafe.Add(a, uint32(g)+20))
					if ah != 0 {
						V = 8388608
					} else {
						V = 4194304
					}
					W = int32(int64(int32(1024)<<(uint(U)%32))|int64(V)) | b
				} else {
					W = b
				}
				n = W
				X = g + 24
			}
			if uint32(T) < 24 {
				f = n
			} else {
				e = X
				o = n
				for {
					Y = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
					if Y != 0 {
						ai = *(*int32)(unsafe.Add(a, uint32(e+20)))
						if ai != 0 {
							Z = 8388608
						} else {
							Z = 4194304
						}
						p = int32(int64(int32(1024)<<(uint(Y)%32))|int64(Z)) | o
					} else {
						p = o
					}
					aa = int32(*(*uint8)(unsafe.Add(a, uint32(e+32))))
					if aa != 0 {
						aj = *(*int32)(unsafe.Add(a, uint32(e+44)))
						if aj != 0 {
							ab = 8388608
						} else {
							ab = 4194304
						}
						q = int32(int64(int32(1024)<<(uint(aa)%32))|int64(ab)) | p
					} else {
						q = p
					}
					ac = e + 48
					if ac != g+S {
						e = ac
						o = q
						continue
					}
					break
					break
				}
				f = q
			}
		}
	}
	return f
}
func Fn9720(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, K, b, e, l, n, o, p, L, N, O, u, P, v, w, Q int32
	var x, h, y, k, z, q, R, r, S, T, A, U, B, C, D, E int32
	var i, F, s, V, c, d, W, X, Y, j, Z, aa, f, ab, G, H int32
	var I, J, ac, ad, ae, g int32
	_, _ = N, S
	t = 0
	K = m.G0
	b = K - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	e = t
	l = t
	n = 23136240
e:
	if int32(uint32(l0)>>(uint(l)%32))&1 != 0 {
		goto f
	}
	i = e
g:
	F = l + 1
	if F != 7 {
		e = i
		l = F
		n = n + 4
		goto e
	}
	if i != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	g = ae
a:
	m.G0 = b + 16
	return g
f:
	if e == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o == 0 {
		h = e
		goto c
	}
	p = o + 2
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(L) <= uint32(p) {
		goto j
	}
	v = e
	w = o
k:
	Q = 8236
	*(*uint16)(unsafe.Add(a, uint32(v+w)+16)) = uint16(Q)
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = p
	h = x
c:
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	k = Fn27955(m, y)
	a = m.M
	if h != 0 {
		goto l
	}
	r = k
m:
	S = Fn11736(m, b+8, r, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = A
	C = r
	D = U
n:
	if k != 0 {
		goto o
	}
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	i = E
	goto g
i:
	h = 0
	goto c
j:
	N = Fn11736(m, b+8, p, 0)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		P = *(*int32)(unsafe.Add(a, uint32(u)+12))
		v = u
		w = P
		goto k
	}
b:
	return 0
l:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = z + k
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(q) < uint32(R) {
		B = h
		C = q
		D = z
		goto n
	}
	r = q
	goto m
o:
	base.MemoryCopy(m, B+D+16, y, k)
	goto p
h:
	s = 0
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(i+V)+16)) = uint8(s)
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == s {
		g = s
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(W) <= uint32(d) {
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y != 1 {
		goto d
	}
	j = Fn9490(m, c, 1, d, 24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aa & -513
	g = j
	goto a
q:
	g = c
	goto a
d:
	f = Fn9485(m, d&-8+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(G) {
		goto r
	}
	H = G
s:
	I = H + 1
	if I != 0 {
		goto t
	}
u:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 != 0 {
		g = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad - 1
	g = f
	goto a
r:
	H = d
	goto s
t:
	J = 16
	base.MemoryCopy(m, f+J, c+J, I)
	goto u
}
func Fn9750(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, b, t, u, S, T, k, v, w, x, y, U, V, W, l, n int32
	var d, z, A, X, e, o, B, Y, C, p, D, g, h, Z, E, aa int32
	var ab, F, q, G, r, i, H, c, ac, I, J, ad, K, ae, af, L int32
	var ag, ah, ai, aj, ak, al, am, f, an, ao, ap, N, aq, ar, as, at int32
	var au, j, O, P, s, Q, av int32
	R = m.G0
	b = R - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(t) {
		goto i
	}
	if t == 0 {
		goto j
	}
	k = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v != 4 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	l = y
	n = 0
e:
	d = *(*int32)(unsafe.Add(a, _consts[53]))
	if n != 0 {
		j = d
		goto c
	}
	if l == d {
		j = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[54]))
	if z == 0 {
		goto l
	}
	c = z
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if ac == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == an {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ao&64 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	N = ap - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto b
	}
	Fn9438(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = Fn11639(m, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[53])) = au
	j = d
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	O = j
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
p:
	m.G0 = b + 32
	return
f:
	Fn9525(m, P, s, 0, s, Q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto p
i:
	u = 1
	Fn9524(m, 0, u)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		P = u
		s = 0
		Q = 0
		goto f
	}
a:
	return
j:
	T = *(*int32)(unsafe.Add(a, _consts[53]))
	j = T
	goto c
q:
	U = Fn9548(m, k, b+12, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		P = 9
		s = w
		Q = k
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = W
	n = 0
	goto e
k:
	w = 1
	if v != w {
		goto q
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	l = x
	n = 1
	goto e
l:
	A = *(*int32)(unsafe.Add(a, _consts[55]))
	X = *(*int32)(unsafe.Add(a, _consts[29]))
	e = *(*int32)(unsafe.Add(a, uint32(X)+80))
	o = *(*int32)(unsafe.Add(a, uint32(A)+16))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o+(B|Y)<<2)))
	if C == -1 {
		goto r
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == e {
		r = p
		goto g
	}
	g = p
	h = D
s:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Z != B {
		goto d
	}
	if h == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E != aa {
		goto d
	}
	ab = Fn27942(m, h+16, e+16, E)
	a = m.M
	if ab == 0 {
		r = g
		goto g
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == -1 {
		goto t
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != e {
		g = q
		h = G
		goto s
	}
	r = q
g:
	i = r
h:
	if i == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[54])) = H
	c = H
	goto m
r:
	i = 0
	goto h
t:
	i = 0
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	O = d
	goto o
n:
	I = *(*int32)(unsafe.Add(a, _consts[56]))
	if I == 0 {
		goto v
	}
	L = I
w:
	ag = *(*int32)(unsafe.Add(a, _consts[29]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	ai = Fn11283(m, L, ah, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(am)
	goto b
v:
	J = Fn9462(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = J
	K = 0
	Fn11252(m, J, 8, K, K)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[56]))
	L = af
	goto w
}
func Fn9766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, W, d, X, u, Y, h, Z, aa, v, w, ab, x, y, z, A int32
	var ac, b, ad, ae, B, af, ag, ah, ai, e, i, aj, C, D, ak, al int32
	var E, j, F, am, an, c, ao, ap, G, aq, ar, as, H, I, k, l int32
	var J, at, K, au, L, n, N, o, O, p, f, av, aw, P, ax, ay int32
	var az, aA, Q, R, q, r, S, aB, T, aC, U, s, V, t int32
	g = 0
	W = m.G0
	d = W - 16
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != 2 {
		goto l
	}
	h = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 6 {
		goto m
	}
	v = 2
	w = Fn9542(m, h, v)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if w != 0 {
		b = w
		goto d
	}
	x = h
	y = 4
	z = v
	A = 9
n:
	Fn9525(m, A, z, 0, y, x)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ad - 6 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	Fn9530(m, 1, 34, l0+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
l:
	u = 2
	Fn9524(m, u, u)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		x = g
		y = g
		z = g
		A = 1
		goto n
	}
a:
	return
m:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	b = aa
	goto d
e:
	i = Fn11251(m, e+44, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i != 0 {
		goto q
	}
	if C == 8 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, _consts[57]))
	if e != az {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aA != 8 {
		goto c
	}
	Q = b + 16
	R = 8841448
	if Q == R {
		goto s
	}
	q = Q
	r = R
	S = 8
t:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[30]))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[30]))))
	if T == U {
		goto u
	}
	t = T - U
f:
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	e = ai
	goto e
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	B = Fn10037(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if B != 0 {
		e = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	D = 3
	if C == 8 {
		j = D
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ak&4 == 0 {
		j = D
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if al == e {
		goto v
	}
	E = 2
w:
	j = E
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto b
v:
	E = 3
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	am = *(*int32)(unsafe.Add(a, uint32(F)+20))
	an = *(*int32)(unsafe.Add(a, uint32(am)+60))
	c = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, d+12, b, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ap&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	G = 2
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, _consts[57]))
	if aq != ar {
		p = G
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if as != 8 {
		p = G
		goto h
	}
	H = b + 16
	I = 8841448
	if H == I {
		goto x
	}
	k = H
	l = I
	J = 8
y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[30]))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[30]))))
	if K == L {
		goto z
	}
	o = K - L
i:
	if o != 0 {
		goto A
	}
	O = 3
B:
	p = O
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if av&64 != 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	P = aw - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto j
	}
	Fn9438(m, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	Fn11569(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
x:
	o = 0
	goto i
C:
	o = 0
	goto i
z:
	n = 1
	N = J - n
	if N != 0 {
		k = k + n
		l = l + n
		J = N
		goto y
	}
	goto C
A:
	O = 2
	goto B
s:
	t = 0
	goto f
k:
	t = 0
	goto f
u:
	s = 1
	V = S - s
	if V != 0 {
		q = q + s
		r = r + s
		S = V
		goto t
	}
	goto k
	goto k
}
func Fn9829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, c, h, u, G, H, I, i, J, j, k, K, v, l, n int32
	var o, w, x, y, p, z, q, L, r, N, O, P, Q, d, A, s int32
	var B, R, S, f, T, U, C, V, g, W, X, t, Y, e, D, Z int32
	var E, aa int32
	var ab, ac int64
	F = m.G0
	b = F - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h&4194304 != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&262144 != 0 {
		goto g
	}
	d = c
	A = h
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A&776 != 0 {
		goto i
	}
	C = 0
	Fn9808(m, l0, d, B, s, C, 1, C)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = W | 8388608
	X = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if X != 0 {
		goto d
	}
	t = g
j:
	Y = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Y | 16
d:
	if d != b+4 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&64 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	E = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	if D&128 != 0 {
		goto k
	}
	Fn9438(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
a:
	m.G0 = b + 96
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = c - 48
	goto a
g:
	if h&776 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, _consts[57]))
	if H != I {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, _consts[29]))
	j = *(*int32)(unsafe.Add(a, uint32(J)+100))
	if i != j {
		goto l
	}
m:
	Fn11569(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto a
c:
	base.MemoryFill(m, b+4, int32(0), int32(92))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 7391
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u & 22544
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(O)
	ab = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	Fn11569(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = b + 4
	A = Q
	goto h
l:
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != K {
		goto c
	}
	v = 16
	l = 0
	if k == l {
		q = l
		goto e
	}
	n = i + v
	o = j + v
	w = k
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if x == y {
		goto o
	}
	q = x - y
e:
	if q != 0 {
		goto c
	}
	goto m
o:
	p = 1
	z = w - p
	if z != 0 {
		n = n + p
		o = o + p
		w = z
		goto n
	}
	q = l
	goto e
b:
	return
i:
	R = *(*int32)(unsafe.Add(a, uint32(s)+16))
	Fn9808(m, l0, d, B, R, s, 1, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = T | 8388608
	U = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if U == 0 {
		t = f
		goto j
	}
	goto d
k:
	Fn27978(m, e)
	a = m.M
	goto a
}
func Fn9870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, G, s, H, d, e, I, t, J, b, K, L, N, O, i, P int32
	var Q, R, S, T, U, u, V, W, j, k, X, v, l, w, f, g int32
	var Y, x, Z, aa, y, n, z, o, h, ab, A, ac, c, ad, ae, af int32
	var ag, B, ah, C, p, q, ai, aj, D, ak, al, am, r, an, ao, ap int32
	var aq, ar, as, E int32
	_ = V
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if G == 92 {
		goto i
	}
	b = l0 + 16
	switch l1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if l4 == 0 {
		goto c
	}
	if l3 != 0 {
		goto l
	}
	A = Fn11251(m, l4, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	c = A
m:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		E = c
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
	return c
i:
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(s)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = H - s
	e = Fn9485(m, d&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto n
	}
o:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(J)
	return e
a:
	return 0
n:
	base.MemoryCopy(m, t, l0+17, d)
	goto o
f:
	return E
b:
	E = l0
	goto f
k:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(O)
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	if i != 0 {
		goto p
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if T&64 != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
	goto b
j:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if L&64 != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + 1
	goto b
p:
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = Fn11779(m, i+16, P, 9006225, 1, b, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return R
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn27941(m, b, 92, ag)
	a = m.M
	if B == 0 {
		goto d
	}
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ah)
	C = *(*int32)(unsafe.Add(a, _consts[59]))
	if C == 0 {
		goto d
	}
	p = B - b
	q = Fn11249(m, C, b, p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = Fn11779(m, q+16, aj, 9006225, D, p+b+D, ak+(p^-1))
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return al
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		goto q
	}
	j = u
r:
	k = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	v = *(*int32)(unsafe.Add(a, uint32(k+(X|j)<<2)))
	if v == -1 {
		goto s
	}
	l = v + k
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w == l0 {
		o = l
		goto g
	}
	f = l
	g = w
t:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Y != j {
		goto e
	}
	if g == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != Z {
		goto e
	}
	aa = Fn27942(m, g+16, l0+16, x)
	a = m.M
	if aa == 0 {
		o = f
		goto g
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y == -1 {
		goto u
	}
	n = y + k
	z = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if z != l0 {
		f = n
		g = z
		goto t
	}
	o = n
g:
	h = o
h:
	if h == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	c = ab
	goto m
q:
	V = Fn11765(m, l0)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = W
	goto r
s:
	h = 0
	goto h
u:
	h = 0
	goto h
d:
	r = *(*int32)(unsafe.Add(a, _consts[58]))
	if r != 0 {
		goto v
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ar&64 != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = as + 1
	goto b
v:
	an = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = Fn11779(m, r+16, an, 9006225, 1, b, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return ap
}
func Fn10315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, b, g, y, z, o, A, h, B, C, D, E, F, i, G, p int32
	var q, r, H, j, s, I, d, t, J, u, f, v, K, L, N, O int32
	var P, Q, R, k, S, T, U, V, W, X, Y, l, Z, aa, ab, ac int32
	var ad, w, ae, n, af, c, ag, ah, ai, e int32
	var aj int64
	x = m.G0
	b = x - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g&7296 == 0 {
		goto b
	}
	if g&128 == 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if y&2 != 0 {
		goto e
	}
	Fn10060(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 25636024
c:
	m.G0 = b + 32
	return e
b:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p&65280 == 0 {
		d = l2
		goto f
	}
	if p&255 == 10 {
		goto j
	}
	j = l2
k:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	d = j
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = u & 255
	if int32(uint32(f)>>(uint(v)%32))&1 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if f&29360128 == 0 {
		k = f
		goto g
	}
	if v != 8 {
		k = f
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(t)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	P = Fn10066(m, O, b+8, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = R
g:
	S = Fn10057(m, k, b+16, int32(uint32(L)>>31), 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	Fn10067(m, l0, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = 25636024
	goto c
e:
	if l4 == 0 {
		goto b
	}
	if g&7168 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[60]))
	if o == 0 {
		goto l
	}
	h = o
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == B {
		goto n
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if C&8 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	F = Fn11543(m, E, h)
	a = m.M
	i = F
h:
	if i != 0 {
		goto b
	}
	Fn10064(m, l0, 8405037)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		e = 25636024
		goto c
	}
a:
	return 0
l:
	A = Fn10026(m)
	a = m.M
	h = A
	goto m
n:
	i = 1
	goto h
o:
	i = 0
	goto h
j:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = q + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if H == 0 {
		d = r
		goto f
	}
	j = r
	goto k
d:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = W & -3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if X == 0 {
		c = l1
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Y == 10 {
		goto p
	}
	n = l1
q:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	c = n
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	e = c
	goto c
p:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if Z != 0 {
		goto r
	}
	w = l + 8
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if ae == 0 {
		c = w
		goto i
	}
	n = w
	goto q
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ac = Fn10099(m, l1, b+16, 2, int32(uint32(ab)>>31), l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = ac
	goto c
}
func Fn10338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, d, k, l, H, I, e, n, o, J, p, q, K, g int32
	var L, N, h, O, P, Q, R, S, T, b, r, U, V, s, W, X int32
	var t, Y, Z, aa, u, ab, ac, c, v, w, x, ad, i, y, ae, f int32
	var af, z, A, B, ag, j, ah, C, ai, D, aj, ak, al, am int32
	var an int64
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + G
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + k
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if H == 0 {
		goto j
	}
	e = l
k:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n != 8 {
		goto l
	}
	p = d
m:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if L == 6 {
		goto n
	}
	h = Fn11641(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h != 0 {
		b = h
		r = h
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = 0
	B = Q
o:
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = A
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ah == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ai - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = m.G0
	m.G0 = am + 32
	return al + 56
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10097(m, k, l0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		e = 25636024
		goto k
	}
a:
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&65280 == 0 {
		f = c
		goto g
	}
	if v&255 == 10 {
		goto p
	}
	i = c
q:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ae + 1
	f = i
g:
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+z))) = an
	A = af
	B = z
	goto o
d:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if U == 10 {
		goto r
	}
	s = e
s:
	W = *(*int32)(unsafe.Add(a, uint32(q)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	t = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, r, s, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	u = aa - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto b
	}
	if t == 0 {
		goto b
	}
	c = t
	goto f
h:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10314(m, d, l0+R, l1, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T == 0 {
		goto b
	}
	c = 25636024
	goto f
l:
	if n != 10 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if J != 8 {
		goto h
	}
	p = o + 8
	goto m
n:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	b = 0
	r = N
	goto d
r:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	s = V + 8
	goto s
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = w + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if ad == 0 {
		f = x
		goto g
	}
	i = x
	goto q
}
func Fn10369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, w, x, e, y, p, q, z, A, b, g, r, B, C, h, D int32
	var E, f, F, G, H, I, i, s, J, K, c, j, L, N, O, P int32
	var Q, R, d, S, k, T, U, l, t, V, W, X, Y, n, Z, u int32
	var aa, v, ab, ac, ad, ae int32
	_ = Q
	o = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto h
	}
	switch p - 1 {
	case 0:
		goto i
	default:
		b = o
	case 7:
		goto j
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(y)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	h = B + C
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+36))
	f = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, r, 2, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f != 0 {
		goto k
	}
	Fn10366(m, g, r, h, b, l1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if X&6 == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if Z == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = m.G0
	m.G0 = ae + 32
	return ad + 56
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b = l0 + e
	goto c
j:
	q = l0 + e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if z != 0 {
		b = q
		goto c
	}
	Fn10097(m, e, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = 25636024
	goto c
i:
	b = e
	goto c
a:
	return 0
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch G - 10 {
	case 0:
		goto l
	default:
		c = f
	case 5:
		goto m
	}
n:
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if j == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if L&33554431 == 0 {
		goto e
	}
	Fn10365(m, j, c, b, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = c
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + U
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if t&65280 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	goto b
l:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	s = i + 8
	J = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if J == 0 {
		c = s
		goto n
	}
	Fn10346(m, i, b, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = s
	goto f
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 1
	goto b
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[61])))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, c, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = c
	goto f
}
func Fn10379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, e, z, c, A, h, B, C, b, n, D, E, F, f, G, H int32
	var o, I, i, p, J, K, g, L, j, N, O, k, q, P, d, Q int32
	var r, R, s, S, t, T, u, v, U, V, l, W, w, X, x, Y int32
	var Z, aa int32
	var ab int64
	y = m.G0
	e = y - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if B == 12 {
		goto g
	}
	b = h
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if D == 1 {
		goto i
	}
	if n&255 == 10 {
		goto c
	}
	f = Fn9460(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	ab = *(*int64)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	i = f
	p = 2
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if J != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	g = c
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + O
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	if q&65280 == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
e:
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = Q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s == 26 {
		goto n
	}
	u = d
	v = s
o:
	if v&-1008 != 0 {
		goto b
	}
	Fn11207(m, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if W == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	x = X - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return aa + 28
g:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	b = C
	goto h
c:
	if b == c {
		g = c
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	i = o
	p = I + 1
	goto j
i:
	if n&255 == 10 {
		goto c
	}
	E = Fn10377(m, c, b, e+12, l0)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		g = E
		goto d
	}
a:
	return 0
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	goto l
m:
	Fn11795(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if S&2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = t
	v = T
	goto o
}
func Fn10438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, g, r, s, t, u, v, w, x, y, h, i, z, b, j int32
	var A, k, l, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, d, R, S, T, U, n, V, o, W, X, e int32
	var f, Y, p float64
	_, _ = x, T
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 3 {
		goto g
	}
	if uint32(g) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = c
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	b = J + 8
	goto i
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 3
	return l1 + 28
d:
	return e
e:
	W = Fn10119(m, l0, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	e = W
	goto d
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 2
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10091(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	if v != 0 {
		w = *(*int32)(unsafe.Add(a, uint32(l0)))
		return w
	}
k:
	x = 25491588
	y = *(*int32)(unsafe.Add(a, _consts[62]))
	h = y - 1
	*(*int32)(unsafe.Add(a, _consts[62])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto l
	}
m:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if z == 1 {
		o = i
		goto e
	}
	e = i
	goto d
c:
	return 0
l:
	*(*int32)(unsafe.Add(a, _consts[62])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
f:
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	if R != 0 {
		goto n
	}
	T = 25491588
	U = *(*int32)(unsafe.Add(a, _consts[62]))
	n = U - 1
	*(*int32)(unsafe.Add(a, _consts[62])) = n
	if n == 0 {
		goto o
	}
p:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if V != 1 {
		e = d
		goto d
	}
	o = d
	goto e
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 3
	d = l1 + 28
	goto f
b:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 2
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = P
	goto f
q:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N != 0 {
		goto a
	}
	goto b
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if L == 0 {
		goto b
	}
	goto a
j:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto q
	case 2:
		goto s
	case 3:
		goto t
	case 4:
	case 5:
		goto u
	case 6:
		goto v
	default:
		goto b
	}
	goto r
v:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I != 0 {
		goto a
	}
	goto b
u:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if E == 3283 {
		goto a
	}
	F = Fn11660(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 0 {
		goto a
	}
	goto b
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if B != 48 {
		goto a
	}
	goto b
s:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto w
	}
	p = f
x:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
w:
	Fn11636(m, 18)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)))
	p = Y
	goto x
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	return S
o:
	*(*int32)(unsafe.Add(a, _consts[62])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, w, c, x, y, z, b, h, o, p, A, q, f, i, B, C int32
	var D, r, E, d, j, F, G, k, H, I, J, e, K, L, g, N int32
	var O, P, Q, R, s, S, T, t, U, V, l, W, u, X, v, Y int32
	var Z, aa int32
	var ab int64
	n = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + z
	h = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if o != 8 {
		goto f
	}
	q = h
g:
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	i = l0 + y
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if B != 6 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	d = n
	j = C
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+36))
	k = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, j, 5, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		goto j
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch R {
	case 0:
		goto k
	default:
		s = k
	case 15:
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = s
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
	Fn9438(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if W == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	v = X - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return aa + 28
h:
	r = Fn11646(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = r
	j = r
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
n:
	Fn10091(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
f:
	switch o {
	case 0:
		goto n
	default:
		goto d
	case 10:
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if A != 8 {
		goto d
	}
	q = p + 8
	goto g
a:
	return 0
j:
	I = *(*int32)(unsafe.Add(a, uint32(f)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	e = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, j, 5, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == e {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	if Q == 0 {
		s = e
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L != 10 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if N != 1 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(e))) = ab
	Fn9481(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
}
func Fn10908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, d, b, i, w, j, k, e, x, y, z, A, B, C, D, E int32
	var F, G, H, I, c, J, K, f, L, l, N, n, O, P, Q, R int32
	var S, o, T, U, V, p, q, W, X, Y, Z, g, aa, r, ab, s int32
	var ac, ad, t int32
	var h, ae, u float64
	var af int64
	_ = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	b = d
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i != 10 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	b = H + 8
	goto f
a:
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	if J != 0 {
		goto h
	}
	if c != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aa == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	s = ab - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11795(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
d:
	t = l1 + 28
j:
	return t
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(I != 0)
	goto a
g:
	switch i - 3 {
	case 0:
		goto c
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	default:
	}
q:
	c = 0
	goto a
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c = base.B2i32(G != 0)
	goto a
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if C == 3283 {
		goto r
	}
	D = Fn11660(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = D
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	c = base.B2i32(z != 0)
	goto a
c:
	c = 1
	goto a
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto c
	}
	e = 0
	if k == e {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if x == 48 {
		c = e
		goto a
	}
	goto c
l:
	h = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(h, h) != 0 {
		goto s
	}
	u = h
t:
	if base.F64_ne(u, float64(0)) != 0 {
		goto c
	}
	goto q
s:
	Fn11636(m, 18)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		ae = *(*float64)(unsafe.Add(a, uint32(b)))
		u = ae
		goto t
	}
b:
	return 0
r:
	c = 1
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if L == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	n = N - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	return R
i:
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + S
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(o))) = af
	U = 25491588
	V = *(*int32)(unsafe.Add(a, _consts[62]))
	p = V - 1
	*(*int32)(unsafe.Add(a, _consts[62])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto u
	}
v:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if W != 1 {
		t = q
		goto j
	}
	X = Fn10119(m, l0, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	return X
u:
	*(*int32)(unsafe.Add(a, _consts[62])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto v
}
func Fn10909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, w, x, n, e, y, d, b, o, z, p, q, f, A int32
	var B, C, D, E, F, G, H, I, J, K, L, c, N, O, P, g int32
	var Q, R, h, r, S, T, U, s, t, V, W, X, u int32
	var i, Y, v float64
	_ = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + j
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if l == 0 {
		goto d
	}
	n = l
	e = k
e:
	if n&255 == 10 {
		goto f
	}
	d = e
g:
	b = d
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o != 10 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	b = K + 8
	goto h
d:
	Fn10097(m, j, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
		n = x
		e = 25636024
		goto e
	}
c:
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	d = y + 8
	goto g
a:
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	if N != 0 {
		goto j
	}
	if c != 0 {
		goto k
	}
	u = l1 + 28
l:
	return u
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(L != 0)
	goto a
i:
	switch o - 3 {
	case 0:
		goto b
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
	default:
	}
s:
	c = 0
	goto a
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	c = base.B2i32(J != 0)
	goto a
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+72))
	if F == 3283 {
		goto t
	}
	G = Fn11660(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	c = G
	goto a
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	c = base.B2i32(C != 0)
	goto a
b:
	c = 1
	goto a
o:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 1 < uint32(q) {
		goto b
	}
	f = 0
	if q == f {
		c = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if A == 48 {
		c = f
		goto a
	}
	goto b
n:
	i = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(i, i) != 0 {
		goto u
	}
	v = i
v:
	if base.F64_ne(v, float64(0)) != 0 {
		goto b
	}
	goto s
u:
	Fn11636(m, 18)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)))
	v = Y
	goto v
t:
	c = 1
	goto a
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	return P
k:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + R
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if r&65280 != 0 {
		goto w
	}
x:
	T = 25491588
	U = *(*int32)(unsafe.Add(a, _consts[62]))
	s = U - 1
	*(*int32)(unsafe.Add(a, _consts[62])) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto y
	}
z:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if V != 1 {
		u = t
		goto l
	}
	W = Fn10119(m, l0, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	return W
w:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[62])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto z
}
func Fn11233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, p, G, e, H, b, I, J, K, L, N, O, P, q, r, c int32
	var s, t, u, j, Q, R, S, f, g, T, k, U, v, V, W, w int32
	var x, d, y, z, A, l, X, Y, Z, h, aa, n, B, C, D, ab int32
	var o, E, ac, i, ad int32
	var ae int64
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 1 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if J == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if K != 0 {
		goto b
	}
	Fn11227(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	O = N | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(O)
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if P == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if q == 0 {
		f = b
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if r == 0 {
		goto i
	}
	j = r
j:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if Q != 0 {
		f = j
		goto e
	}
	R = Fn11226(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = R
e:
	g = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if g == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if T&1 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if v&65280 == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
c:
	Fn11227(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		h = b
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if x == 0 {
		goto k
	}
	l = x
l:
	X = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if X != 0 {
		h = l
		goto f
	}
	Y = Fn11226(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = Y
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aa == 0 {
		goto d
	}
	n = h + 56
	B = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if B&65280 == 0 {
		i = n
		goto g
	}
	if B&255 == 10 {
		goto m
	}
	o = n
n:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	i = o
g:
	ae = *(*int64)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l1))) = ae
d:
	return
h:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return
	}
a:
	return
i:
	c = q
o:
	s = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if s != 0 {
		c = s
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if t != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	j = c
	goto j
p:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(t)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = u
	goto q
k:
	d = w
r:
	y = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if y != 0 {
		d = y
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if z != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	l = d
	goto l
s:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(z)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = A
	goto t
m:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	D = C + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(C)+17)))
	if ab == 0 {
		i = D
		goto g
	}
	o = D
	goto n
}
func Fn11293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, z, A, B, af, ag, ah, ai, aj, ak, al, am, e, C, D int32
	var E, k, c, F, d, an, l, G, ao, n, H, ap, o, I, aq, p int32
	var J, ar, q, K, as, L, N, at, O, i, P, au, Q, av, R, S int32
	var g, aw, r, ax, s, t, u, T, U, V, v, W, w, X, ay, az int32
	var j, Y, aA, aB, aC, aD, aE, aF, aG, aH, x, Z, aI, aa, ab, aJ int32
	var aK, ac, aL, aM, aN, aO, f, h, ad, aP, aQ, aR, aS, ae, aT, aU int32
	var aV int32
	var aW, aX int64
	_, _ = aC, aG
	y = 5381
	if 8 <= uint32(l2) {
		goto l
	}
	c = l1
	F = l2
	d = y
m:
	switch F - 1 {
	case 0:
		L = c
		N = d
		goto c
	case 1:
		q = c
		K = d
		goto d
	case 2:
		p = c
		J = d
		goto e
	case 3:
		o = c
		I = d
		goto f
	case 4:
		n = c
		H = d
		goto g
	case 5:
		l = c
		G = d
		goto h
	case 6:
		goto n
	default:
		O = d
	}
o:
	i = O | -2147483648
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P&12 != 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q+(av|i)<<2)))
	if R == -1 {
		goto i
	}
	S = R
q:
	g = S + Q
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aw != i {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if r == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ax != l2 {
		goto b
	}
	s = 0
	if l2 == s {
		w = s
		goto j
	}
	t = r + 16
	u = l1
	T = l2
r:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if U == V {
		goto s
	}
	w = U - V
j:
	if w == 0 {
		goto t
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if X != -1 {
		S = X
		goto q
	}
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aE) < uint32(aF) {
		goto k
	}
	aG = Fn11287(m, l0, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x + Z
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aI + Z
	aa = 24
	ab = l2&-8 + aa
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = aK & 128
	if ac != 0 {
		goto u
	}
	aN = Fn9485(m, ab)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	f = aN
v:
	h = x*aa + aJ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ac | 22
	ad = f + 16
	if l2 != 0 {
		goto w
	}
x:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+ad))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ & -17
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	aX = *(*int64)(unsafe.Add(a, uint32(l3)))
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(h))) = aX
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = (aS | i) << 2
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ae+aT)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aV+ae))) = x * 24
	return h
l:
	b = l1
	z = l2
	A = y
y:
	B = 7
	af = int32(*(*int8)(unsafe.Add(a, uint32(b+B))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	C = af + (ag+(ah+(ai+(aj+(ak+(al+(am+A*e)*e)*e)*e)*e)*e)*e)*e
	D = 8
	E = b + D
	k = z - D
	if uint32(B) < uint32(k) {
		b = E
		z = k
		A = C
		goto y
	}
	c = E
	F = k
	d = C
	goto m
c:
	at = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	O = at + N*33
	goto o
d:
	as = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	L = q + 1
	N = as + K*33
	goto c
e:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = p + 1
	K = ar + J*33
	goto d
f:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	J = aq + I*33
	goto e
g:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	I = ap + H*33
	goto f
h:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	H = ao + G*33
	goto g
n:
	an = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	l = c + 1
	G = an + d*33
	goto h
z:
	aC = Fn11266(m, l0, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto i
p:
	if P&8 == 0 {
		goto z
	}
	Fn11264(m, l0)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		goto k
	}
a:
	return 0
t:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ay == 12 {
		goto A
	}
	j = g
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Y != 0 {
		goto C
	}
D:
	aW = *(*int64)(unsafe.Add(a, uint32(l3)))
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(j))) = aW
	return j
s:
	v = 1
	W = T - v
	if W != 0 {
		t = t + v
		u = u + v
		T = W
		goto r
	}
	w = s
	goto j
A:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	j = az
	goto B
C:
	m.T0[Y].(func(*base.Module, int32))(m, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto D
u:
	aL = Fn9436(m, ab)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = aL
	goto v
w:
	base.MemoryCopy(m, ad, l1, l2)
	goto x
}
func Fn11361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, i, j, q, C, r, k, s, f, g, D, t, E, F, u int32
	var l, v, n, c, o, w, G, H, I, J, K, L, N, O, p, P int32
	var h, Q, R, d, x, y, S, e, T, U, V, W, X, Y, Z, z int32
	var aa, A, ab, ac, ad, ae, af, ag int32
	_ = af
	B = m.G0
	b = B - 16
	m.G0 = b
	i = l2 + 44
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = *(*int32)(unsafe.Add(a, uint32(j+(q|C)<<2)))
	if r == -1 {
		goto g
	}
	k = r + j
	s = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if s == l0 {
		n = k
		goto e
	}
	f = k
	g = s
h:
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if D != q {
		goto a
	}
	if g == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != E {
		goto a
	}
	F = Fn27942(m, g+16, l0+16, t)
	a = m.M
	if F == 0 {
		n = f
		goto e
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u == -1 {
		goto i
	}
	l = u + j
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v != l0 {
		f = l
		g = v
		goto h
	}
	n = l
e:
	c = n
f:
	if c != 0 {
		goto j
	}
	if l3 == 0 {
		goto k
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = K | 16
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if L == 1 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if p != 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		d = l1
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Q&64 != 0 {
		d = l1
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	d = l1
b:
	if l3 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	af = Fn11284(m, i, l0, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return
g:
	c = 0
	goto f
i:
	c = 0
	goto f
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == o {
		goto r
	}
	w = 0
s:
	if w != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn11365(m, o, G, l1, H, l2, c, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	goto d
r:
	w = l3
	goto s
c:
	return
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if J&64 == 0 {
		goto m
	}
	goto l
n:
	N = Fn11366(m, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	d = N
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
	goto p
q:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = x + 1
	y = x * 24
	S = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	e = y + S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if T&64 != 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = U & -17
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if V&64 == 0 {
		goto u
	}
v:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X == 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		Z = Fn11766(m, l0+16, Y)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	A = (z | aa) << 2
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(A+ab)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(ad+A))) = y
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = ae + 1
	goto d
u:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = W + 1
	goto v
}
func Fn11408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, f, e, s, t, N, O, k, l, P, u, n, v, g, h, Q int32
	var w, R, S, x, o, y, p, i, b, q, z, r, A, T, B, U int32
	var C, V, W, X, Y, Z, aa, ab, d, ac, ad, D, ae, af, ag, ah int32
	var ai, aj, E, ak, F, al, am, j, G, an, H, I, ao, J, K, ap int32
	var c int32
	_, _ = N, aa
	L = m.G0
	f = L - 16
	m.G0 = f
	e = -1
	s = *(*int32)(unsafe.Add(a, _consts[55]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto i
	}
	k = t
j:
	l = *(*int32)(unsafe.Add(a, uint32(s)+16))
	P = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l+(P|k)<<2)))
	if u == -1 {
		goto k
	}
	n = u + l
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if v == l0 {
		p = n
		goto e
	}
	g = n
	h = v
l:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Q != k {
		goto d
	}
	if h == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w != R {
		goto d
	}
	S = Fn27942(m, h+16, l0+16, w)
	a = m.M
	if S == 0 {
		p = g
		goto e
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == -1 {
		goto m
	}
	o = x + l
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != l0 {
		g = o
		h = y
		goto l
	}
	p = o
e:
	i = p
f:
	if i == 0 {
		c = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if l2 != 4 {
		r = q
		goto g
	}
	if l3 != 4 {
		r = q
		goto g
	}
	z = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(z)
	r = z
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	if l2&r&255 == 0 {
		c = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[56]))
	if T == 0 {
		goto n
	}
o:
	if A&1 == 0 {
		goto p
	}
q:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ac&64 == 0 {
		goto r
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D != 0 {
		goto t
	}
u:
	if A&1 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aj == d {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E&64 != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	F = ak - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto b
	}
	if E&128 != 0 {
		goto v
	}
	Fn9438(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == am {
		goto w
	}
	j = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if G&64 != 0 {
		c = j
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = an - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if H != 0 {
		c = j
		goto a
	}
	if G&128 == 0 {
		K = j
		goto h
	}
	Fn27978(m, l1)
	a = m.M
	c = j
a:
	m.G0 = f + 16
	return c
i:
	N = Fn11765(m, l0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = O
	goto j
k:
	i = 0
	goto f
m:
	i = 0
	goto f
n:
	B = Fn9462(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = B
	C = 0
	Fn11252(m, B, 8, C, C)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto o
	}
c:
	return 0
p:
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(q)
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[56]))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	aa = Fn11283(m, Y, Z, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	goto q
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + 1
	goto s
h:
	Fn9438(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	c = K
	goto a
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I&64 != 0 {
		c = e
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = ao - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	if J != 0 {
		c = e
		goto a
	}
	if I&128 == 0 {
		K = e
		goto h
	}
	Fn27978(m, l1)
	a = m.M
	c = e
	goto a
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, l1, ae, af, ag, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah != 0 {
		goto x
	}
	goto u
v:
	Fn27978(m, d)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	c = 0
	goto a
}
func Fn11577(m *base.Module, l0 int32) {
	a := m.M
	var B, C, D, c, E, F, n, o, G, H, f, I, J, K, L, N int32
	var O, P, Q, p, b, q, R, g, r, S, T, h, U, V, s, i int32
	var W, X, t, j, Y, Z, u, k, aa, ab, v, ac, d, l, ad, ae int32
	var w, e, x, y, z, af, ag, A, ah, ai int32
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c&1 != 0 {
		goto e
	}
	n = c
f:
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto g
	}
	f = c
h:
	if f&1 != 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = Fn9485(m, N<<4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = O
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q == 0 {
		goto a
	}
	p = 0
	b = p
	q = p
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = R + b
	r = g + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if S == 12 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g+4)))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l&1 != 0 {
		goto m
	}
	w = l
n:
	e = w + b
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = x
	*(*int32)(unsafe.Add(a, uint32(e+4))) = ac
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if x&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y&15 != 8 {
		goto o
	}
	z = 0
p:
	if z == 0 {
		goto q
	}
	Fn11800(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
c:
	A = q + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A) < uint32(ah) {
		b = b + 16
		q = A
		goto k
	}
a:
	ai = m.G0
	m.G0 = ai + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = *(*int32)(unsafe.Add(a, _consts[31]))
	F = *(*int32)(unsafe.Add(a, uint32(E+c)))
	n = F
	goto f
g:
	Fn11577(m, o)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		f = H
		goto h
	}
b:
	return
i:
	I = *(*int32)(unsafe.Add(a, _consts[31]))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = Fn9485(m, J<<4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(I+f))) = K
	goto j
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if h&1 != 0 {
		goto r
	}
	s = h
s:
	i = s + b
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if W == 12 {
		goto t
	}
	t = i
u:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j&1 != 0 {
		goto v
	}
	u = j
w:
	*(*int32)(unsafe.Add(a, uint32(u+b))) = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k&1 != 0 {
		goto x
	}
	v = k
y:
	*(*int32)(unsafe.Add(a, uint32(v+b+8))) = 12
	goto c
r:
	U = *(*int32)(unsafe.Add(a, _consts[31]))
	V = *(*int32)(unsafe.Add(a, uint32(U+h)))
	s = V
	goto s
t:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	t = X
	goto u
v:
	Y = *(*int32)(unsafe.Add(a, _consts[31]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+j)))
	u = Z
	goto w
x:
	aa = *(*int32)(unsafe.Add(a, _consts[31]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+k)))
	v = ab
	goto y
m:
	ad = *(*int32)(unsafe.Add(a, _consts[31]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+l)))
	w = ae
	goto n
o:
	z = y & 128
	goto p
q:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
	goto c
}
func Fn11666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, e, h, k, l, n, c, o, D, E, p, F, G, H, I, J int32
	var K, q, i, L, d, r, j, s, t, u, f, v, N, O, w, P int32
	var Q, R, S, T, U, x, y, V, g, W, z, X, Y, Z, A, aa int32
	var ab, B, ac, b, ad int32
	_ = aa
	C = m.G0
	e = C - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 4 {
		i = l1
		goto c
	}
	if h == 10 {
		goto k
	}
	c = l1
	o = h
l:
	if o != 8 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	p = *(*int32)(unsafe.Add(a, uint32(E)+92))
	if p == 0 {
		goto d
	}
	F = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, 6, l0, c, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		b = 0
		goto b
	}
d:
	H = Fn11631(m, c, e+15)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if J != 1 {
		d = c
		r = H
		goto e
	}
	Fn11650(m, 9155401, c, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = -1
	if l0 == c {
		b = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = q
b:
	m.G0 = e + 16
	return b
f:
	Fn11865(m, 1, 8617710, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if j == 4 {
		y = l2
		goto g
	}
	if j == 10 {
		goto m
	}
	f = l2
	v = j
n:
	if v != 8 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	w = *(*int32)(unsafe.Add(a, uint32(O)+92))
	if w == 0 {
		goto h
	}
	P = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, 6, l0, d, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		b = 0
		goto b
	}
h:
	R = Fn11631(m, f, e+14)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if T != 1 {
		g = R
		goto i
	}
	Fn11650(m, 9155401, d, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	x = -1
	if l0 == d {
		b = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = x
	goto b
c:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	d = i
	r = L
	goto e
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = k + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if n == 4 {
		i = l
		goto c
	}
	c = l
	o = n
	goto l
a:
	return 0
i:
	if 32 <= uint32(g) {
		goto o
	}
	if l0 == d {
		goto p
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = r << (uint(g) % 32)
	b = 0
	goto b
g:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	g = V
	goto i
m:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = s + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if u == 4 {
		y = t
		goto g
	}
	f = t
	v = u
	goto n
o:
	if 0 < g {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, _consts[21]))
	if X == 0 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if Y&1 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[66]))
	A = 0
	aa = Fn10001(m, Z, A, 8617710, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = -1
	if l0 == d {
		b = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = B
	goto b
q:
	if l0 == d {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	b = z
	goto b
r:
	Fn11796(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto s
p:
	Fn11796(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn11667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, e, h, l, n, o, c, p, C, D, q, E, F, G, H, I int32
	var J, r, i, K, d, j, k, s, t, u, f, v, L, N, w, O int32
	var P, Q, R, S, T, x, y, U, g, V, W, X, Y, z, Z, aa int32
	var A, ab, b, ac int32
	_ = Z
	B = m.G0
	e = B - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 4 {
		i = l1
		goto c
	}
	if h == 10 {
		goto k
	}
	c = l1
	p = h
l:
	if p != 8 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	q = *(*int32)(unsafe.Add(a, uint32(D)+92))
	if q == 0 {
		goto d
	}
	E = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, 7, l0, c, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		b = 0
		goto b
	}
d:
	G = Fn11631(m, c, e+15)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if I != 1 {
		d = c
		j = G
		goto e
	}
	Fn11650(m, 9154505, c, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = -1
	if l0 == c {
		b = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = r
b:
	m.G0 = e + 16
	return b
f:
	Fn11865(m, 1, 8617710, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if k == 4 {
		y = l2
		goto g
	}
	if k == 10 {
		goto m
	}
	f = l2
	v = k
n:
	if v != 8 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	w = *(*int32)(unsafe.Add(a, uint32(N)+92))
	if w == 0 {
		goto h
	}
	O = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, 7, l0, d, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		b = 0
		goto b
	}
h:
	Q = Fn11631(m, f, e+14)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if S != 1 {
		g = Q
		goto i
	}
	Fn11650(m, 9154505, d, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = -1
	if l0 == d {
		b = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = x
	goto b
c:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	d = i
	j = K
	goto e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if o == 4 {
		i = n
		goto c
	}
	c = n
	p = o
	goto l
a:
	return 0
i:
	if 32 <= uint32(g) {
		goto o
	}
	if l0 == d {
		goto p
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = j >> (uint(g) % 32)
q:
	b = 0
	goto b
g:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	g = U
	goto i
m:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = s + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if u == 4 {
		y = t
		goto g
	}
	f = t
	v = u
	goto n
o:
	if 0 < g {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, _consts[21]))
	if W == 0 {
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if X&1 != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, _consts[66]))
	z = 0
	Z = Fn10001(m, Y, z, 8617710, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = -1
	if l0 == d {
		b = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = A
	goto b
r:
	if l0 == d {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = j >> 31
	goto q
s:
	Fn11796(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto t
p:
	Fn11796(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn12048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, e, w, x, l, n, y, g, c, o, p, i, q, r, z int32
	var s, A, B, h, C, D, d, t, j, E, F, G, k, u, H, I int32
	var J, f int32
	_, _, _, _ = C, D, F, I
	v = m.G0
	b = v - 48
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch e - 114 {
	case 0, 5:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 28
	f = 0
a:
	m.G0 = b + 48
	return f
d:
	w = Fn12041(m, b+36)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		f = 0
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	y = base.B2i32(e == 114)
	if e == 114 {
		goto e
	}
	g = n
f:
	if g < 0 {
		goto c
	}
	c = Fn27977(m, 192)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	o = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 34359738369
	i = c
	q = o
g:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8988939
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8740388
	z = *(*int32)(unsafe.Add(a, _consts[68]))
	s = Fn12044(m, b+20, 8740366, r, b+24, b+4, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if q != 0 {
		goto h
	}
i:
	if e == 114 {
		goto j
	}
	h = l
k:
	Fn27978(m, i)
	a = m.M
	C = Fn12021(m, g)
	a = m.M
	if s != 0 {
		goto l
	}
	d = Fn27977(m, 12)
	a = m.M
	if d != 0 {
		goto m
	}
n:
	Fn27978(m, d)
	a = m.M
	F = Fn12021(m, h)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	u = m.Gophper.Proc_wait(m, G, k, b+44)
	a = m.M
	if u < k {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[67])) = 48
	f = 0
	goto a
b:
	return 0
c:
	p = 0
	i = p
	q = p
	goto g
e:
	g = l
	goto f
h:
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn27978(m, B)
	a = m.M
	goto i
j:
	h = n
	goto k
l:
	D = Fn12021(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[67])) = s
	f = 0
	goto a
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	I = 25665100
	J = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, _consts[69])) = d
	f = j
	goto a
m:
	if e == 114 {
		goto r
	}
	t = 8425703
s:
	j = Fn27877(m, h, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if j != 0 {
		goto q
	}
	goto n
r:
	t = 8622652
	goto s
o:
	*(*int32)(unsafe.Add(a, _consts[67])) = 0 - u
	goto p
}
func Fn12072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, y, z, d, f, g, A, j, B, ad, C, D, ae, af, h int32
	var o, E, i, k, F, p, q, r, G, ag, s, H, I, J, t, u int32
	var K, b, c, L, ah, N, ai, O, aj, P, ak, Q, al, R, am, S int32
	var an, T, ao, v, U, V, W, w, x, X, Y, Z, aa, e, ab, ac int32
	l = -1
	if l1 == l2 {
		e = l
		goto a
	}
	if l4 <= 0 {
		e = l
		goto a
	}
	n = l1 - l0
	if n <= 0 {
		e = l
		goto a
	}
	y = 254
	if y <= l4 {
		goto c
	}
	z = l4
d:
	d = l2
	f = l3
	g = -1
	A = 0
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 64 <= uint32(j) {
		goto f
	}
	if j == 0 {
		goto g
	}
	if f != l3 {
		goto h
	}
	h = l3
	o = j
i:
	E = -1
	i = o & 255
	k = d + 1
	if l1-k <= i {
		e = E
		goto a
	}
	if l3+z-h <= i {
		e = E
		goto a
	}
	F = o & 255
	if F == 0 {
		w = k
		x = h
		goto b
	}
	p = i & 7
	if p != 0 {
		goto j
	}
	t = k
	u = h
	K = i
k:
	if uint32(F) < 8 {
		w = t
		x = u
		goto b
	}
	b = t
	c = u
	L = K
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	N = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	*(*uint8)(unsafe.Add(a, uint32(c+N))) = uint8(ai)
	O = 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+O))))
	*(*uint8)(unsafe.Add(a, uint32(c+O))) = uint8(aj)
	P = 3
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+P))))
	*(*uint8)(unsafe.Add(a, uint32(c+P))) = uint8(ak)
	Q = 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	*(*uint8)(unsafe.Add(a, uint32(c+Q))) = uint8(al)
	R = 5
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+R))))
	*(*uint8)(unsafe.Add(a, uint32(c+R))) = uint8(am)
	S = 6
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b+S))))
	*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(an)
	T = 7
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(ao)
	v = 8
	U = c + v
	V = b + v
	W = L - v
	if W != 0 {
		b = V
		c = U
		L = W
		goto l
	}
	w = V
	x = U
b:
	X = w
	Y = x
	Z = g
m:
	aa = A + 2
	if aa < n {
		d = X
		f = Y
		g = Z
		A = aa
		goto e
	}
	e = -1
a:
	return e
g:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ab)
	if g < ab {
		goto n
	}
	ac = g
o:
	return ac
c:
	z = y
	goto d
f:
	B = -1
	if d+1 == l1 {
		e = B
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C = ad | j&63<<8
	if n <= C {
		e = B
		goto a
	}
	if g < 0 {
		goto p
	}
	D = g
q:
	X = l0 + C
	Y = f
	Z = D
	goto m
p:
	D = d - l2 + 2
	goto q
h:
	ae = 46
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = f + 1
	o = af
	goto i
j:
	q = k
	r = h
	G = p
r:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ag)
	s = 1
	H = r + s
	I = q + s
	J = G - s
	if J != 0 {
		q = I
		r = H
		G = J
		goto r
	}
	t = I
	u = H
	K = i - p
	goto k
n:
	ac = d - l2 + 1
	goto o
}
func Fn12271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, t, a2, a3, a4, a5, c, Y, a6, Z, u, a7, aa, ab, ac, v int32
	var w, ad, a8, d, ae, h, i, j, a9, k, ba, af, ag, ah, ai, x int32
	var aj, ak, al, y, am, an, ao, ap, l, z, aq, A, ar, as, at, B int32
	var au, av, C, D, E, aw, ax, F, G, H, ay, bb, bc, bd, e, az int32
	var n, be, o, p, bf, q, bg, aA, aB, aC, aD, I, aE, aF, aG, J int32
	var aH, aI, aJ, aK, r, K, aL, L, aM, aN, aO, N, aP, aQ, O, P int32
	var Q, aR, aS, R, S, T, aT, bh, bi, bj, f, aU, bk, bl, aV, U int32
	var s, bm, bn, V, bo, bp, g, aW, bq, br, bs, aX, bt, W, bu, aY int32
	var bv, aZ, bw, bx, by, b, bz, a0, bA, bB, a1, bC int32
	X = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == X {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if a2 != 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if a3 == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+72))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if a4 != a5 {
		goto g
	}
	b = X
a:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(bz)+68))
	if a0 != 0 {
		goto p
	}
h:
	if b == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	bC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if bC != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = -2
b:
	return
g:
	c = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if Y == 0 {
		b = c
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	switch a6 + 2 {
	case 0, 3:
		b = c
		goto a
	default:
	}
	if l2 <= 0 {
		goto i
	}
	if l3 != 0 {
		goto i
	}
	Z = l2
	u = l1
q:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aa = a7 - 9
	if 23 < uint32(aa) {
		goto j
	}
	if int32(1)<<(uint(aa)%32)&8388627 == 0 {
		goto j
	}
	ab = 1
	ac = Z - ab
	if ac != 0 {
		Z = ac
		u = u + ab
		goto q
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if v == 0 {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if ad != 0 {
		goto r
	}
	d = 0
s:
	ae = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if ae != 0 {
		goto t
	}
u:
	az = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if az == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(az)+40))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = *(*int32)(unsafe.Add(a, uint32(be)+8))
	p = 0
	bf = m.G0
	q = bf - 16
	m.G0 = q
	if n == p {
		f = p
		goto c
	}
	if o == 0 {
		f = p
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bg == 0 {
		f = p
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aB = base.I32_rotl(aA, int32(15))
	aC = aA ^ 15104
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aD != 0 {
		goto v
	}
	aJ = aB
	aK = aC
w:
	r = aK * 9
	K = base.I32_rotl(aJ+r, int32(7)) * 5
	if d == 0 {
		O = K
		P = r
		goto k
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aL == 0 {
		O = K
		P = r
		goto k
	}
	L = d + 1
	aM = aL
	aN = K
	aO = r
x:
	N = (aO + aM&255) * 9
	aP = base.I32_rotl(N+aN, int32(7)) * 5
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aQ != 0 {
		L = L + 1
		aM = aQ
		aN = aP
		aO = N
		goto x
	}
	O = aP
	P = N
k:
	Q = 0
	aR = P * 9
	aS = 5
	R = base.I32_rotl(O+aR, int32(7)) * aS
	S = R ^ aR + base.I32_rotl(R, int32(14))
	T = S ^ R + base.I32_rotl(S, int32(26))
	aT = T ^ S + base.I32_rotl(T, aS)
	bh = Fn12225(m, n, o, d, Q, aT^T+base.I32_rotl(aT, int32(24)), q+12)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bi == Q {
		f = Q
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	f = bj
c:
	m.G0 = q + 16
	if f == 0 {
		goto f
	}
	aU = f
y:
	bk = *(*int32)(unsafe.Add(a, uint32(aU)+36))
	switch bk - 2 {
	case 0, 1:
		b = c
		goto a
	case 2:
		goto d
	default:
	}
f:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aV = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if base.B2i32(U != 60)&base.B2i32(U != 13) != 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if U != 60 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bm != 0 {
		goto l
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	if bn == 47 {
		b = c
		goto a
	}
l:
	V = 0
	if s == V {
		g = V
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bo == 18 {
		g = V
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s)+16))
	g = bp
m:
	if g == 0 {
		goto z
	}
	if g == 0 {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = base.B2i32(bs == 3)
B:
	if aX != 0 {
		b = c
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if W == 0 {
		goto d
	}
	if W == 0 {
		goto C
	}
	bu = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aY = base.B2i32(bu == 3)
D:
	if aY != 0 {
		b = c
		goto a
	}
d:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aZ == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if bw == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aZ].(func(*base.Module, int32, int32, int32))(m, bx, l1, l2)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto n
	}
	return
j:
	b = c
	goto a
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	d = a8
	goto s
t:
	h = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	i = *(*int32)(unsafe.Add(a, uint32(v)+8))
	j = 0
	a9 = m.G0
	k = a9 - 16
	m.G0 = k
	if h == j {
		e = j
		goto e
	}
	if i == 0 {
		e = j
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ba == 0 {
		e = j
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = base.I32_rotl(af, int32(15))
	ah = af ^ 15104
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ai != 0 {
		goto E
	}
	ao = ag
	ap = ah
F:
	l = ap * 9
	z = base.I32_rotl(ao+l, int32(7)) * 5
	if d == 0 {
		C = z
		D = l
		goto o
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aq == 0 {
		C = z
		D = l
		goto o
	}
	A = d + 1
	ar = aq
	as = z
	at = l
G:
	B = (at + ar&255) * 9
	au = base.I32_rotl(B+as, int32(7)) * 5
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if av != 0 {
		A = A + 1
		ar = av
		as = au
		at = B
		goto G
	}
	C = au
	D = B
o:
	E = 0
	aw = D * 9
	ax = 5
	F = base.I32_rotl(C+aw, int32(7)) * ax
	G = F ^ aw + base.I32_rotl(F, int32(14))
	H = G ^ F + base.I32_rotl(G, int32(26))
	ay = H ^ G + base.I32_rotl(H, ax)
	bb = Fn12225(m, h, i, d, E, ay^H+base.I32_rotl(ay, int32(24)), k+12)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bc == E {
		e = E
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	e = bd
e:
	m.G0 = k + 16
	if e != 0 {
		aU = e
		goto y
	}
	goto u
E:
	x = i + 1
	aj = ai
	ak = ag
	al = ah
H:
	y = (al + aj&255) * 9
	am = base.I32_rotl(y+ak, int32(7)) * 5
	an = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if an != 0 {
		x = x + 1
		aj = an
		ak = am
		al = y
		goto H
	}
	ao = am
	ap = y
	goto F
v:
	I = o + 1
	aE = aD
	aF = aB
	aG = aC
I:
	J = (aG + aE&255) * 9
	aH = base.I32_rotl(J+aF, int32(7)) * 5
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aI != 0 {
		I = I + 1
		aE = aI
		aF = aH
		aG = J
		goto I
	}
	aJ = aH
	aK = J
	goto w
z:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if bq == 1 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(aW)+40))
	if br == 0 {
		goto d
	}
	b = c
	goto a
A:
	aX = 0
	goto B
C:
	aY = 0
	goto D
n:
	return
p:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[a0].(func(*base.Module, int32, int32, int32))(m, bA, l1, l2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto n
	}
	goto h
	goto h
}
func Fn13125(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, G, H, f, I, J, K, g, L, N, c, O, n, P, Q int32
	var h, R, i, S, o, T, p, U, V, W, q, r, X, Y, Z, s int32
	var aa, ab, ac, t, u, v, w, x, y, j, z, A, ad, ae, af, ag int32
	var B, d, ah, C, ai, aj, ak, D, al, am, E, an, k, ao, ap, aq int32
	var ar, F, as, at, b int32
	e = 0
	if l0 == e {
		b = -1
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	f = H
i:
	if f == 0 {
		goto j
	}
	if f == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = K
l:
	if g == 0 {
		goto m
	}
	c = -1
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch O - 1 {
	case 0:
		q = e
		goto e
	case 1:
		goto n
	case 2:
		goto o
	default:
		b = c
	}
b:
	return b
h:
	f = 0
	goto i
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12522(m, I)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		return -1
	}
a:
	return 0
k:
	g = 0
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12522(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return -1
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao != 0 {
		goto p
	}
	F = k
q:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12525(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	b = F
	goto b
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ac == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = u
	w = -1
s:
	x = w + 1
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if y != u {
		v = y
		w = x
		goto s
	}
	j = x
t:
	if j <= 0 {
		goto u
	}
	if j == 1 {
		goto v
	}
	z = j - 1
	A = z
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	af = Fn12618(m, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto x
	}
	B = A - 1
	if B != 0 {
		A = B
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	d = z
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = Fn12618(m, ah, 9212657)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C < 0 {
		b = c
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	D = Fn12618(m, aj, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if D < 0 {
		b = c
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn12618(m, am, 9154849)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if E < 0 {
		b = c
		goto b
	}
	k = C + d + D + E
	goto f
e:
	r = Fn13129(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if r < 0 {
		b = c
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y != 0 {
		goto y
	}
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = Fn12618(m, Z, 9154644)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if s < 0 {
		b = c
		goto b
	}
	k = r + q + s
	goto f
n:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	h = Q
B:
	if h == 0 {
		goto d
	}
	if h == 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = R
D:
	if i == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if S != 2 {
		goto d
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn12586(m, T, o, l0+28)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= p {
		q = p
		goto e
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12522(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	return -1
A:
	h = 0
	goto B
C:
	i = 0
	goto D
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	goto z
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	d = e
	goto c
r:
	j = -1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	d = -1
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	d = e
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	d = -1
	goto c
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = Fn12618(m, ap, 9355080)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = aq + k
	goto q
}
func Fn13591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, e, s, t, u, v, w, x, y, z, f, A, B, n, o int32
	var p, q, g, h, C, D, E, F, i, G, d, H, I, J, j, K int32
	var L, N, O, P, k, Q, R, S, l, T, b int32
	r = m.G0
	c = r - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(e-769) < 4 {
		goto c
	}
	switch e - 65277 {
	case 0, 2:
		goto c
	case 1:
		goto d
	default:
	}
	if e != 256 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+584)) = 32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2132))
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u == 1) == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	w = *(*int32)(unsafe.Add(a, uint32(v)+604))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	if n == 0 {
		goto h
	}
	q = n
i:
	g = l1 + 588
	h = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if h != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	C = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto m
	}
n:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8976840, 419, 8892438)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 80, 303, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = j
b:
	m.G0 = c + 16
	return b
d:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8976840, 364, 8892438)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = 0
	Fn13931(m, l0, 80, 259, l, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = l
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+584)) = 0
	b = 1
	goto b
f:
	b = 0
	goto b
g:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8976840, 394, 8892438)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 80, 277, f, f)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		b = f
		goto b
	}
a:
	return 0
h:
	o = *(*int32)(unsafe.Add(a, uint32(B)+280))
	if o != 0 {
		goto o
	}
	p = 9110
p:
	q = p
	goto i
o:
	p = o
	goto p
j:
	base.MemoryFill(m, g, int32(0), h)
	goto k
l:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8976840, 409, 8892438)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 80, 301, i, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = i
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+584)) = d
	L = Fn13469(m, l0, g, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto r
	}
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8976840, 426, 8892438)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	Fn13931(m, l0, 80, 302, k, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = k
	goto b
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if uint32(d) <= uint32(H) {
		goto q
	}
	goto n
r:
	b = 1
	goto b
}
func Fn13755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, z, b, o, p, q, A, B, g, d, e, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, r, h, s, U int32
	var V, i, W, X, Y, Z, aa, j, ab, k, t, u, v, l, ac, ad int32
	var ae, af, n, w, ag, ah, x, ai, aj, ak, al, am, an, y, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, c int32
	f = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = b + 12
	if p == f {
		g = f
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if q == 0 {
		g = f
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(p))) = A - B
	g = 1
f:
	if g == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e-l1+80) < uint32(d) {
		goto c
	}
	if uint32(d) < uint32(e) {
		goto c
	}
	if uint32(d) <= uint32(e) {
		goto g
	}
	C = Fn15867(m, l3, d-e, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto g
	}
c:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1656, 8472188)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 16
	return c
g:
	if l1 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	if H == 0 {
		goto d
	}
	I = Fn15867(m, l3, l1, b+4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
k:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1664, 8472188)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		c = 0
		goto b
	}
a:
	return 0
d:
	r = b + 8
	h = 0
	if r == h {
		i = h
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if s == 0 {
		i = h
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	V = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(r))) = U - V
	i = 1
h:
	if i != 0 {
		goto l
	}
m:
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1673, 8472188)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = 0
	goto b
n:
	T = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = T + l1
	goto d
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l4, K, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto n
	}
	goto k
o:
	if o != 0 {
		goto p
	}
	j = 5
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	if ab == 0 {
		goto e
	}
	k = 0
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if t == k {
		goto r
	}
	l = t
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if ac&1 != 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = l + af
i:
	w = n
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o != 0 {
		goto v
	}
	x = -5
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	m.T0[aj].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 1, ag, 256, w-ah+x, j, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if al != 772 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2476))
	if am == 0 {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(an)
	y = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, y, ao, 257, b+3, y, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	as = Fn15880(m, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = ax + j
	c = 1
	goto b
l:
	W = Fn15872(m, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto o
	}
	goto m
p:
	j = 13
	goto q
r:
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u == 0 {
		n = k
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		n = k
		goto i
	}
	l = v
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = l + ad - ae
	goto u
v:
	x = -13
	goto w
x:
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14960(m, 8979225, 1693, 8472188)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn13777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, bt, bu, b, ar, as, P, c, Q, l, at, R, au, av, w, x int32
	var aw, ax, bv, ay, az, S, d, T, n, aA, U, aB, aC, y, z, aD int32
	var aE, bw, aF, aG, V, e, W, o, aH, X, aI, aJ, A, B, aK, aL int32
	var bx, aM, aN, Y, f, Z, p, aO, aa, aP, aQ, C, D, aR, aS, by int32
	var aT, aU, ab, g, ac, q, aV, ad, aW, aX, E, F, aY, aZ, bz, a0 int32
	var a1, ae, h, af, r, a2, ag, a3, a4, G, H, a5, a6, bA, a7, a8 int32
	var ah, i, ai, s, a9, aj, ba, bb, I, J, bc, bd, bB, be, bf, ak int32
	var j, al, t, bg, am, bh, bi, K, L, bj, bk, bC, bD, bE, bF, bl int32
	var bm, an, k, ao, u, bn, ap, bo, bp, N, O, bq, br, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, aq, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, bs int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 772 {
		goto c
	}
	if v == 65536 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq == v {
		goto c
	}
	if (v^aq)&65280 == 0 {
		goto n
	}
o:
	Fn14959(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn14960(m, 8982243, 100, 8615978)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn13731(m, l0, 70, 267)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	return 0
c:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 16385 <= uint32(bW) {
		goto p
	}
	bs = 1
q:
	return bs
m:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bt&-256 == 768 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if bu != 0 {
		goto r
	}
	Fn14959(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn14960(m, 8982243, 71, 8615978)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn13731(m, l0, 70, 267)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	return 0
r:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+2444))
	ar = 9293758
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as == 0 {
		goto s
	}
	P = b + 1
	c = ar
	Q = 3
	l = as
t:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l != at {
		w = c
		x = l
		goto d
	}
	if at == 0 {
		w = c
		x = l
		goto d
	}
	if Q == 0 {
		w = c
		x = l
		goto d
	}
	R = 1
	au = c + R
	av = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if av != 0 {
		P = P + R
		c = au
		Q = Q - R
		l = av
		goto t
	}
	w = au
	x = 0
d:
	aw = w
	ax = x
u:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if ax-bv == 0 {
		goto b
	}
	ay = 9293683
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az == 0 {
		goto v
	}
	S = b + 1
	d = ay
	T = 4
	n = az
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != aA {
		y = d
		z = n
		goto e
	}
	if aA == 0 {
		y = d
		z = n
		goto e
	}
	if T == 0 {
		y = d
		z = n
		goto e
	}
	U = 1
	aB = d + U
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aC != 0 {
		S = S + U
		d = aB
		T = T - U
		n = aC
		goto w
	}
	y = aB
	z = 0
e:
	aD = y
	aE = z
x:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aE-bw == 0 {
		goto b
	}
	aF = 9294953
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aG == 0 {
		goto y
	}
	V = b + 1
	e = aF
	W = 4
	o = aG
z:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != aH {
		A = e
		B = o
		goto f
	}
	if aH == 0 {
		A = e
		B = o
		goto f
	}
	if W == 0 {
		A = e
		B = o
		goto f
	}
	X = 1
	aI = e + X
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aJ != 0 {
		V = V + X
		e = aI
		W = W - X
		o = aJ
		goto z
	}
	A = aI
	B = 0
f:
	aK = A
	aL = B
A:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if aL-bx == 0 {
		goto b
	}
	aM = 9092454
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aN == 0 {
		goto B
	}
	Y = b + 1
	f = aM
	Z = 4
	p = aN
C:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if p != aO {
		C = f
		D = p
		goto g
	}
	if aO == 0 {
		C = f
		D = p
		goto g
	}
	if Z == 0 {
		C = f
		D = p
		goto g
	}
	aa = 1
	aP = f + aa
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aQ != 0 {
		Y = Y + aa
		f = aP
		Z = Z - aa
		p = aQ
		goto C
	}
	C = aP
	D = 0
g:
	aR = C
	aS = D
D:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if aS-by == 0 {
		goto b
	}
	aT = 9066683
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aU == 0 {
		goto E
	}
	ab = b + 1
	g = aT
	ac = 4
	q = aU
F:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q != aV {
		E = g
		F = q
		goto h
	}
	if aV == 0 {
		E = g
		F = q
		goto h
	}
	if ac == 0 {
		E = g
		F = q
		goto h
	}
	ad = 1
	aW = g + ad
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aX != 0 {
		ab = ab + ad
		g = aW
		ac = ac - ad
		q = aX
		goto F
	}
	E = aW
	F = 0
h:
	aY = E
	aZ = F
G:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if aZ-bz == 0 {
		goto b
	}
	a0 = 9027989
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a1 == 0 {
		goto H
	}
	ae = b + 1
	h = a0
	af = 4
	r = a1
I:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != a2 {
		G = h
		H = r
		goto i
	}
	if a2 == 0 {
		G = h
		H = r
		goto i
	}
	if af == 0 {
		G = h
		H = r
		goto i
	}
	ag = 1
	a3 = h + ag
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a4 != 0 {
		ae = ae + ag
		h = a3
		af = af - ag
		r = a4
		goto I
	}
	G = a3
	H = 0
i:
	a5 = G
	a6 = H
J:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if a6-bA == 0 {
		goto b
	}
	a7 = 9116569
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a8 == 0 {
		goto K
	}
	ah = b + 1
	i = a7
	ai = 4
	s = a8
L:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s != a9 {
		I = i
		J = s
		goto j
	}
	if a9 == 0 {
		I = i
		J = s
		goto j
	}
	if ai == 0 {
		I = i
		J = s
		goto j
	}
	aj = 1
	ba = i + aj
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bb != 0 {
		ah = ah + aj
		i = ba
		ai = ai - aj
		s = bb
		goto L
	}
	I = ba
	J = 0
j:
	bc = I
	bd = J
M:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if bd-bB == 0 {
		goto b
	}
	be = 9293671
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bf == 0 {
		goto N
	}
	ak = b + 1
	j = be
	al = 3
	t = bf
O:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t != bg {
		K = j
		L = t
		goto k
	}
	if bg == 0 {
		K = j
		L = t
		goto k
	}
	if al == 0 {
		K = j
		L = t
		goto k
	}
	am = 1
	bh = j + am
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bi != 0 {
		ak = ak + am
		j = bh
		al = al - am
		t = bi
		goto O
	}
	K = bh
	L = 0
k:
	bj = K
	bk = L
P:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if bk-bC != 0 {
		goto Q
	}
b:
	Fn14959(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn14960(m, 8982243, 57, 8615978)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn13731(m, l0, -1, 156)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	return 0
Q:
	bl = 9108853
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bm == 0 {
		goto R
	}
	an = b + 1
	k = bl
	ao = 4
	u = bm
S:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u != bn {
		N = k
		O = u
		goto l
	}
	if bn == 0 {
		N = k
		O = u
		goto l
	}
	if ao == 0 {
		N = k
		O = u
		goto l
	}
	ap = 1
	bo = k + ap
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bp != 0 {
		an = an + ap
		k = bo
		ao = ao - ap
		u = bp
		goto S
	}
	N = bo
	O = 0
l:
	bq = N
	br = O
T:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	Fn14959(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if br-bG == 0 {
		goto U
	}
	Fn14960(m, 8982243, 67, 8615978)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn13731(m, l0, -1, 267)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	return 0
s:
	aw = ar
	ax = 0
	goto u
v:
	aD = ay
	aE = 0
	goto x
y:
	aK = aF
	aL = 0
	goto A
B:
	aR = aM
	aS = 0
	goto D
E:
	aY = aT
	aZ = 0
	goto G
H:
	a5 = a0
	a6 = 0
	goto J
K:
	bc = a7
	bd = 0
	goto M
N:
	bj = be
	bk = 0
	goto P
a:
	return 0
R:
	bq = bl
	br = 0
	goto T
U:
	Fn14960(m, 8982243, 61, 8615978)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn13731(m, l0, -1, 155)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	return 0
n:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bP != 21 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq & 65535
		goto o
	}
	Fn14959(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn14960(m, 8982243, 93, 8615978)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn13731(m, l0, -1, 267)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	return 0
p:
	Fn14959(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14960(m, 8982243, 110, 8615978)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn13731(m, l0, 22, 146)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	bs = 0
	goto q
}
func Fn13965(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, O, c, P, Q, R, j, k, S, g, u, v, T, U, w, l int32
	var x, V, d, W, X, Y, y, z, e, A, B, C, D, n, Z, aa int32
	var o, ab, E, b, ac, ad, p, F, ae, af, ag, G, f, ah, ai, aj int32
	var H, ak, I, al, J, am, an, ao, ap, aq, K, ar, as, at, q, au int32
	var av, aw, L, r, s, t, ax, h, N int32
	var ay, az, aA, aB int64
	_, _ = ao, av
	i = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+276))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	j = c + 12
	if j == i {
		g = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		g = i
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	g = k
b:
	if g != 0 {
		goto d
	}
e:
	N = 1
f:
	m.G0 = c + 16
	return N
d:
	u = g
g:
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(v)+8)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+20))
	w = (T<<1 - U) & 65535
	l = 8
	x = c + l
	V = m.G0
	d = V - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(w)
	W = int32(uint32(w) >> (uint(l) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+276))
	y = d + l
	z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if z == 0 {
		goto h
	}
	e = z
i:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == A {
		C = A
		goto j
	}
	ay = *(*int64)(unsafe.Add(a, uint32(e)))
	az = *(*int64)(unsafe.Add(a, uint32(y)))
	if ay != az {
		e = B
		goto i
	}
	C = e
j:
	aA = *(*int64)(unsafe.Add(a, uint32(e)))
	aB = *(*int64)(unsafe.Add(a, uint32(y)))
	if aA == aB {
		goto k
	}
	D = C
l:
	n = D
m:
	if n == 0 {
		goto n
	}
	E = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = E
	b = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ad != 0 {
		goto o
	}
	p = 12
p:
	F = ac + p
	if F != 0 {
		goto q
	}
r:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = G
	f = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(f)+288)) = uint8(ah)
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	*(*uint16)(unsafe.Add(a, uint32(f)+296)) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+304)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+300)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+292)) = H
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+2724)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+372)) = 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+2732)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = p + H
	am = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	an = *(*int32)(unsafe.Add(a, uint32(I)+44))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, J, am)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aq != 0 {
		goto s
	}
	K = 22
t:
	ar = Fn13961(m, l0, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2732)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+2724)) = ak
	at = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(at)+372)) = q
	au = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	av = Fn14237(m, au, 11, q, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	L = ar
u:
	m.G0 = d + 16
	if L <= 0 {
		N = -1
		goto f
	}
	r = c + 12
	s = 0
	if r == s {
		h = s
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if t == 0 {
		h = s
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	h = t
c:
	if h != 0 {
		u = h
		goto g
	}
	goto e
h:
	n = 0
	goto m
k:
	D = e
	goto l
n:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8977267, 1205, 8847169)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = 0
	Fn13931(m, l0, 80, 786691, o, o)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		L = o
		goto u
	}
a:
	return 0
o:
	p = E
	goto p
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, af, ag, F)
	goto r
s:
	K = 20
	goto t
}
func Fn13998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, d, b, A, B, C, o, D, p, q, i, E, F, e, r, j int32
	var f, s, G, H, g, I, J, k, K, t, h, L, N, O, l, P int32
	var u, Q, R, S, v, T, U, V, W, X, w, Y, x, Z, aa, ab int32
	var ac, n, ad, c, ae, af, y int32
	z = m.G0
	d = z - 16
	m.G0 = d
	b = Fn16447(m, 9358)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	if b == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(p) < 2 {
		goto c
	}
	q = p - 2
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	e = E<<8 | F
	if uint32(q) < uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q - e
	r = i + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + e
	if e != 0 {
		goto g
	}
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	Fn16460(m, Z, 9020)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+656)) = b
	y = 1
i:
	m.G0 = d + 16
	return y
b:
	Fn16460(m, b, 9020)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn16987(m, c)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		y = 0
		goto i
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9359
	goto e
f:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8987079, 2690, 8546726)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	Fn13931(m, l0, 80, 524303, o, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	goto b
c:
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8987079, 2695, 8546726)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 50, 159, n, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = n
	goto b
g:
	j = e
	f = r
j:
	if j != 1 {
		goto k
	}
l:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8987079, 2705, 8546726)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	Fn13931(m, l0, 50, 159, k, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = k
	goto b
m:
	t = f + 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	h = Fn16985(m, d+12, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 0 {
		goto n
	}
	u = g + t
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != Q {
		goto o
	}
	U = Fn16457(m, b, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto p
	}
	x = s - g
	if x != 0 {
		j = x
		f = u
		goto j
	}
	goto h
k:
	s = j - 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = G | H<<8
	if uint32(g) <= uint32(s) {
		goto m
	}
	goto l
n:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8987079, 2711, 8546726)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	Fn13931(m, l0, 50, 524301, l, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = l
	goto b
o:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8987079, 2715, 8546726)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 0
	Fn13931(m, l0, 50, 131, v, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = h
	goto b
p:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8987079, 2720, 8546726)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = 0
	Fn13931(m, l0, 80, 524303, w, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = h
	goto b
}
func Fn14240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, H, s, t, u, v, I, g, w, h, J, K, L, N, i, O int32
	var P, Q, d, R, S, j, T, U, x, b, k, y, z, V, W, e int32
	var X, A, B, C, f, Y, D, E, l, n, o, p, q, Z, aa, F int32
	var ab, c, r, ac int32
	var ad, ae int64
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < 0 {
		goto g
	}
	if l0 == 0 {
		goto h
	}
	s = -2
	t = 121
	u = 280
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		o = s
		p = t
		q = u
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if I == 0 {
		o = s
		p = t
		q = u
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto i
	}
	if g == 0 {
		goto j
	}
k:
	h = 0
	J = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 2, l1, l2, h, h, 1, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = J
l:
	if i <= 0 {
		c = i
		goto b
	}
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if O == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	d = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 < d {
		goto o
	}
	if l2 == 0 {
		b = d
		goto c
	}
	if d != 0 {
		b = d
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if S&128 != 0 {
		b = 0
		goto c
	}
	j = 0
	T = Fn14237(m, l0, 2, j, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto p
	}
	x = -1
q:
	b = x
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y == 0 {
		goto r
	}
	if k == 0 {
		goto s
	}
t:
	z = 0
	V = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 130, l1, l2, z, z, b, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = V
u:
	if e <= 0 {
		c = e
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = X
	E = e
v:
	if uint32(D) <= uint32(l2) {
		c = E
		goto b
	}
	l = 310
	n = 786691
e:
	o = -1
	p = n
	q = l
d:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8987039, q, 8642398)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 32, p, F, F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = o
b:
	r = c
f:
	ac = m.G0
	m.G0 = ac + 32
	return r
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	l = 276
	n = 786690
	goto e
j:
	if l2 < 0 {
		goto w
	}
	L = m.T0[w].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 2, l1, l2, 0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = L
	goto l
i:
	if g != 0 {
		goto k
	}
	goto m
a:
	return 0
w:
	r = -1
	goto f
n:
	l = 288
	n = 120
	goto e
o:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ad + ae
	b = d
	goto c
p:
	x = j
	goto q
s:
	A = -1
	if l2 < 0 {
		c = A
		goto b
	}
	if 0 < b {
		goto x
	}
	C = b
y:
	f = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 130, l1, l2, 0, C)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f <= 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	D = f
	E = 1
	goto v
r:
	if k != 0 {
		goto t
	}
	e = b
	goto u
x:
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if B < 0 {
		c = A
		goto b
	}
	C = B
	goto y
z:
	r = f
	goto f
}
func Fn14246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, C, c, D, E, p, F, q, G, H, I, r, J, K, L, s int32
	var N, g, t, h, O, P, Q, R, i, S, T, U, u, V, W, X int32
	var e, Y, d, j, k, v, w, Z, aa, ab, l, n, x, y, z, A int32
	var f, ac, B, b int32
	o = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	if l0 == o {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 0 {
		goto d
	}
e:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8987039, 571, 8508441)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 32, 121, r, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = -2
b:
	m.G0 = c + 16
	return b
c:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8987039, 567, 8508441)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 32, 786690, p, p)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		b = -1
		goto b
	}
a:
	return 0
f:
	if l2 < 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto h
	}
	if g == 0 {
		goto i
	}
j:
	h = 0
	O = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 5, l1, l2, h, h, 1, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = O
k:
	if i <= 0 {
		b = i
		goto b
	}
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+28))
	e = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if e <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	d = 1
	j = e
o:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
		goto p
	}
	if k == 0 {
		goto q
	}
r:
	w = 0
	Z = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 133, l1, l2, w, w, d, c+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = Z
	n = ab
s:
	if uint32(l2) < uint32(n) {
		goto t
	}
	x = n
u:
	if 0 < l {
		goto v
	}
	y = l
w:
	b = y
	goto b
d:
	G = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if G != 0 {
		goto f
	}
	goto e
g:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8987039, 576, 8508441)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 32, 125, s, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = -1
	goto b
i:
	Q = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 5, l1, l2, 0, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = Q
	goto k
h:
	if g != 0 {
		goto j
	}
	goto l
m:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8987039, 587, 8508441)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 32, 120, u, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	b = -1
	goto b
n:
	d = e
	j = 0
	goto o
q:
	z = 0
	if z < d {
		goto x
	}
	A = d
y:
	f = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 133, l1, l2, z, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f <= 0 {
		b = f
		goto b
	}
	if uint32(l2) < uint32(f) {
		goto z
	}
	B = f
A:
	b = B
	goto b
p:
	if k != 0 {
		goto r
	}
	l = d
	n = j
	goto s
t:
	x = -1
	goto u
v:
	y = x
	goto w
x:
	A = j
	goto y
z:
	B = -1
	goto A
}
func Fn14380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ch, T, U, ci, V, d, W, n, cj, ck, X, aK, Y, Z, aL int32
	var aM, f, g, h, aN, o, aa, ab, ac, aO, aP, aQ, v, ad, ae, af int32
	var ag, p, aR, w, ah, aS, aT, q, x, y, z, A, ai, aj, aU, B int32
	var C, aV, aW, ak, al, am, aX, aY, cl, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, an, a7, ao, a8, i, j, ap, a9, cm, ba, bb, bc, bd, cn, be int32
	var aq, co, bf, ar, cp, bg, as, bh, bi, bj, at, D, cq, au, cr, b int32
	var bk, bl, E, F, cs, ct, k, l, c, av, bm, aw, bn, r, s, bo int32
	var bp, ax, bq, br, ay, bs, bt, bu, bv, bw, G, cu, bx, az, by, aA int32
	var bz, aB, bA, bB, bC, bD, bE, H, bF, cv, I, bG, bH, aC, aD, J int32
	var bI, bJ, cw, K, bK, bL, cx, L, bM, bN, bO, bP, t, bQ, cy, N int32
	var bR, aE, aF, O, bS, bT, cz, P, bU, bV, cA, Q, bW, bX, bY, e int32
	var aG, cB, cC, cD, cE, cF, cG, bZ, b0, b1 int32
	var b2, b3, cH, cI, b4, cJ, cK, R, b5, cL, cM, b6, cN, cO, b7, aH int64
	var b8, b9, cP, cQ, ca, aI, cb, cR, cS, cc, cT, cU, S, cd, cV, cW int64
	var ce, cX, cY, cf, cg, aJ int64
	_ = ci
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if u == ch {
		goto f
	}
	au = 0
	cr = m.G0
	b = cr - 16
	if l2 != 0 {
		goto g
	}
	bk = au
h:
	if bk == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cs&4 == 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k < l {
		goto l
	}
	c = l
m:
	if c <= 0 {
		H = au
		goto n
	}
	av = F
	bm = au
	aw = E
	bn = c
o:
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	s = *(*int32)(unsafe.Add(a, uint32(aw)))
	bo = r ^ s
	bp = 31
	ax = (r - s ^ s | bo ^ r) >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	bq = -1
	br = ax ^ bq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	ay = (s ^ (r ^ (s - r) | bo)) >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bs = ay ^ bq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	bt = 1
	bu = bs&(ax|bm&br) | ay&bt
	bv = 4
	bw = bn - bt
	if bw != 0 {
		av = av + bv
		bm = bu
		aw = aw + bv
		bn = bw
		goto o
	}
	H = bu
n:
	if k <= l {
		t = H
		goto c
	}
	bF = k - c
	if bF&1 != 0 {
		goto p
	}
	aC = H
	aD = c
q:
	if bF == 1 {
		t = aC
		goto c
	}
	J = F + aD<<2
	bI = k - aD
	bJ = aC
r:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if cw != 0 {
		goto s
	}
	K = -1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	bK = -1
	bL = K ^ bK
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	cx = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if cx != 0 {
		goto u
	}
	L = bK
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	bM = L ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	bN = 1
	bO = bM&bN | L&(bL&bN|bJ&K)
	bP = bI - 2
	if bP != 0 {
		J = J + 8
		bI = bP
		bJ = bO
		goto r
	}
	t = bO
c:
	if l <= k {
		e = t
		goto a
	}
	bQ = l - c
	if bQ&1 != 0 {
		goto w
	}
	aE = t
	aF = c
x:
	if bQ == 1 {
		e = aE
		goto a
	}
	O = E + aF<<2
	bS = l - aF
	bT = aE
y:
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	if cz != 0 {
		goto z
	}
	P = -1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	bU = -1
	bV = P ^ bU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV
	cA = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if cA != 0 {
		goto B
	}
	Q = bU
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	bW = Q ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	bX = bW | Q&(bV|bT&P)
	bY = bS - 2
	if bY != 0 {
		O = O + 8
		bS = bY
		bT = bX
		goto y
	}
	e = bX
a:
	aG = e
D:
	if 0 < aG {
		goto E
	}
	if aG < 0 {
		goto F
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bZ
	b0 = 1
	b1 = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b1
	return b0
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ci = base.B2i32(T < U)
	if T < U {
		goto H
	}
	V = l2
I:
	d = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if T < U {
		goto J
	}
	W = l1
K:
	n = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cj = Fn14345(m, l0, n+1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if cj == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	if n == 0 {
		b0 = 1
		b1 = u
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = d << 2
	Y = X + aK
	Z = *(*int32)(unsafe.Add(a, uint32(W)))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	b2 = 0
	aM = 0
	if d <= aM {
		goto M
	}
	if 4 <= uint32(d) {
		goto N
	}
	ad = X
	ae = Z
	af = aL
	ag = d
	b8 = b2
O:
	b9 = b8
	p = aM
	aR = ag
P:
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(af+p))))
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(ae+p))))
	ca = cP + (b9 + cQ)
	*(*uint32)(unsafe.Add(a, uint32(ad+p))) = uint32(ca)
	aI = int64(uint64(ca) >> 32)
	w = p + 4
	ah = aR - 1
	if ah != 0 {
		b9 = aI
		p = w
		aR = ah
		goto P
	}
	if uint32(ag) < 4 {
		aJ = aI
		goto d
	}
	aS = 0
	aT = aS
	cb = aI
	q = aS
Q:
	x = q + (ad + w)
	y = q + (af + w)
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	z = q + (ae + w)
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	cc = cR + (cb + cS)
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(cc)
	A = 4
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(y+A))))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(z+A))))
	S = 32
	cd = cT + (cU + int64(uint64(cc)>>(uint(S)%64)))
	*(*uint32)(unsafe.Add(a, uint32(x+A))) = uint32(cd)
	ai = 8
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(y+ai))))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(z+ai))))
	ce = cV + (cW + int64(uint64(cd)>>(uint(S)%64)))
	*(*uint32)(unsafe.Add(a, uint32(x+ai))) = uint32(ce)
	aj = 12
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(y+aj))))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(z+aj))))
	cf = cX + (cY + int64(uint64(ce)>>(uint(S)%64)))
	*(*uint32)(unsafe.Add(a, uint32(x+aj))) = uint32(cf)
	cg = int64(uint64(cf) >> (uint(S) % 64))
	aU = aT + A
	if ah != aU {
		aT = aU
		cb = cg
		q = q + 16
		goto Q
	}
	aJ = cg
d:
	B = base.I32_wrap_i64(aJ)
R:
	C = n - d
	if C == 0 {
		at = Y
		D = B
		goto e
	}
	aV = Z + aK
	aW = C & 3
	if aW != 0 {
		goto S
	}
	an = Y
	a7 = aV
	ao = B
	a8 = C
T:
	if 4294967292 < uint32(d-n) {
		at = an
		D = ao
		goto e
	}
	i = an
	j = a7
	ap = ao
	a9 = a8
U:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = cm + ap
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	bb = 4
	bc = 0
	bd = base.B2i32(ba == bc) & ap
	cn = *(*int32)(unsafe.Add(a, uint32(j+bb)))
	be = bd + cn
	*(*int32)(unsafe.Add(a, uint32(i+bb))) = be
	if be != 0 {
		goto V
	}
	aq = bd
W:
	co = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bf = aq + co
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bf
	if bf != 0 {
		goto X
	}
	ar = aq
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bg = ar + cp
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bg
	if bg != 0 {
		goto Z
	}
	as = ar
aa:
	bh = 16
	bi = i + bh
	bj = a9 - 4
	if bj != 0 {
		i = bi
		j = j + bh
		ap = as
		a9 = bj
		goto U
	}
	at = bi
	D = as
e:
	*(*int32)(unsafe.Add(a, uint32(at))) = D
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cq + D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	return 1
H:
	V = l1
	goto I
J:
	W = l2
	goto K
b:
	return 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	return 0
M:
	B = 0
	goto R
N:
	f = X
	g = Z
	h = aL
	aN = d
	b3 = b2
ab:
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	b4 = cH + (b3 + cI)
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(b4)
	o = 4
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(h+o))))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(g+o))))
	R = 32
	b5 = cJ + cK + int64(uint64(b4)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+o))) = uint32(b5)
	aa = 8
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(h+aa))))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(g+aa))))
	b6 = cL + cM + int64(uint64(b5)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+aa))) = uint32(b6)
	ab = 12
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(h+ab))))
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(g+ab))))
	b7 = cN + cO + int64(uint64(b6)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+ab))) = uint32(b7)
	aH = int64(uint64(b7) >> (uint(R) % 64))
	ac = 16
	aO = f + ac
	aP = h + ac
	aQ = g + ac
	v = aN - o
	if uint32(o) <= uint32(v) {
		f = aO
		g = aQ
		h = aP
		aN = v
		b3 = aH
		goto ab
	}
	if v == 0 {
		aJ = aH
		goto d
	}
	ad = aO
	ae = aQ
	af = aP
	ag = v
	b8 = aH
	goto O
S:
	ak = Y
	al = aV
	am = B
	aX = aW
	aY = C
ac:
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	aZ = cl + am
	*(*int32)(unsafe.Add(a, uint32(ak))) = aZ
	a0 = 4
	a1 = ak + a0
	a2 = al + a0
	a3 = 1
	a4 = aY - a3
	a5 = base.B2i32(aZ == 0) & am
	a6 = aX - a3
	if a6 != 0 {
		ak = a1
		al = a2
		am = a5
		aX = a6
		aY = a4
		goto ac
	}
	an = a1
	a7 = a2
	ao = a5
	a8 = a4
	goto T
V:
	aq = bc
	goto W
X:
	ar = 0
	goto Y
Z:
	as = 0
	goto aa
g:
	bk = l1
	goto h
i:
	bl = 0
	aG = base.B2i32(l2 == bl) - base.B2i32(l1 == bl)
	goto D
ad:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bx = G - cu
	if bx != 0 {
		e = bx
		goto a
	}
	az = 0
	if G <= az {
		e = az
		goto a
	}
	by = G<<2 - 4
	aA = by + E
	bz = G + 1
	aB = F + by
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bA == bB {
		goto af
	}
	if uint32(bB) < uint32(bA) {
		goto ag
	}
	bE = -1
ah:
	e = bE
	goto a
j:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if ct&4 == 0 {
		goto ad
	}
	goto k
l:
	c = k
	goto m
af:
	bC = 4
	bD = bz - 1
	if 2 <= bD {
		aA = aA - bC
		bz = bD
		aB = aB - bC
		goto ae
	}
	e = az
	goto a
ag:
	bE = 1
	goto ah
p:
	cv = *(*int32)(unsafe.Add(a, uint32(F+c<<2)))
	if cv != 0 {
		goto ai
	}
	I = -1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	bG = I ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	bH = 1
	aC = bG&bH | I&H
	aD = c + bH
	goto q
ai:
	I = 0
	goto aj
s:
	K = 0
	goto t
u:
	L = 0
	goto v
w:
	cy = *(*int32)(unsafe.Add(a, uint32(E+c<<2)))
	if cy != 0 {
		goto ak
	}
	N = -1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	bR = N ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	aE = bR | N&t
	aF = c + 1
	goto x
ak:
	N = 0
	goto al
z:
	P = 0
	goto A
B:
	Q = 0
	goto C
E:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cC = Fn14381(m, l0, l1, l2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cB
	return cC
F:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cF = Fn14381(m, l0, l2, l1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cE
	return cF
}
func Fn14383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ch, T, U, ci, V, d, W, n, cj, ck, X, aK, Y, Z, aL int32
	var aM, f, g, h, aN, o, aa, ab, ac, aO, aP, aQ, v, ad, ae, af int32
	var ag, p, aR, w, ah, aS, aT, q, x, y, z, A, ai, aj, aU, B int32
	var C, aV, aW, ak, al, am, aX, aY, cl, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, an, a7, ao, a8, i, j, ap, a9, cm, ba, bb, bc, bd, cn, be int32
	var aq, co, bf, ar, cp, bg, as, bh, bi, bj, at, D, cq, au, cr, b int32
	var bk, bl, E, F, cs, ct, k, l, c, av, bm, aw, bn, r, s, bo int32
	var bp, ax, bq, br, ay, bs, bt, bu, bv, bw, G, cu, bx, az, by, aA int32
	var bz, aB, bA, bB, bC, bD, bE, H, bF, cv, I, bG, bH, aC, aD, J int32
	var bI, bJ, cw, K, bK, bL, cx, L, bM, bN, bO, bP, t, bQ, cy, N int32
	var bR, aE, aF, O, bS, bT, cz, P, bU, bV, cA, Q, bW, bX, bY, e int32
	var aG, cB, cC, cD, cE, cF, cG, bZ, b0, b1 int32
	var b2, b3, cH, cI, b4, cJ, cK, R, b5, cL, cM, b6, cN, cO, b7, aH int64
	var b8, b9, cP, cQ, ca, aI, cb, cR, cS, cc, cT, cU, S, cd, cV, cW int64
	var ce, cX, cY, cf, cg, aJ int64
	_ = ci
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if u != ch {
		goto f
	}
	au = 0
	cr = m.G0
	b = cr - 16
	if l2 != 0 {
		goto g
	}
	bk = au
h:
	if bk == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cs&4 == 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k < l {
		goto l
	}
	c = l
m:
	if c <= 0 {
		H = au
		goto n
	}
	av = F
	bm = au
	aw = E
	bn = c
o:
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	s = *(*int32)(unsafe.Add(a, uint32(aw)))
	bo = r ^ s
	bp = 31
	ax = (r - s ^ s | bo ^ r) >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	bq = -1
	br = ax ^ bq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	ay = (s ^ (r ^ (s - r) | bo)) >> (uint(bp) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bs = ay ^ bq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	bt = 1
	bu = bs&(ax|bm&br) | ay&bt
	bv = 4
	bw = bn - bt
	if bw != 0 {
		av = av + bv
		bm = bu
		aw = aw + bv
		bn = bw
		goto o
	}
	H = bu
n:
	if k <= l {
		t = H
		goto c
	}
	bF = k - c
	if bF&1 != 0 {
		goto p
	}
	aC = H
	aD = c
q:
	if bF == 1 {
		t = aC
		goto c
	}
	J = F + aD<<2
	bI = k - aD
	bJ = aC
r:
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	if cw != 0 {
		goto s
	}
	K = -1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	bK = -1
	bL = K ^ bK
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	cx = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if cx != 0 {
		goto u
	}
	L = bK
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	bM = L ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	bN = 1
	bO = bM&bN | L&(bL&bN|bJ&K)
	bP = bI - 2
	if bP != 0 {
		J = J + 8
		bI = bP
		bJ = bO
		goto r
	}
	t = bO
c:
	if l <= k {
		e = t
		goto a
	}
	bQ = l - c
	if bQ&1 != 0 {
		goto w
	}
	aE = t
	aF = c
x:
	if bQ == 1 {
		e = aE
		goto a
	}
	O = E + aF<<2
	bS = l - aF
	bT = aE
y:
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	if cz != 0 {
		goto z
	}
	P = -1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	bU = -1
	bV = P ^ bU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV
	cA = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if cA != 0 {
		goto B
	}
	Q = bU
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	bW = Q ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW
	bX = bW | Q&(bV|bT&P)
	bY = bS - 2
	if bY != 0 {
		O = O + 8
		bS = bY
		bT = bX
		goto y
	}
	e = bX
a:
	aG = e
D:
	if 0 < aG {
		goto E
	}
	if aG < 0 {
		goto F
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bZ
	b0 = 1
	b1 = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b1
	return b0
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ci = base.B2i32(T < U)
	if T < U {
		goto H
	}
	V = l2
I:
	d = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if T < U {
		goto J
	}
	W = l1
K:
	n = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cj = Fn14345(m, l0, n+1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if cj == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	if n == 0 {
		b0 = 1
		b1 = u
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = d << 2
	Y = X + aK
	Z = *(*int32)(unsafe.Add(a, uint32(W)))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	b2 = 0
	aM = 0
	if d <= aM {
		goto M
	}
	if 4 <= uint32(d) {
		goto N
	}
	ad = X
	ae = Z
	af = aL
	ag = d
	b8 = b2
O:
	b9 = b8
	p = aM
	aR = ag
P:
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(af+p))))
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(ae+p))))
	ca = cP + (b9 + cQ)
	*(*uint32)(unsafe.Add(a, uint32(ad+p))) = uint32(ca)
	aI = int64(uint64(ca) >> 32)
	w = p + 4
	ah = aR - 1
	if ah != 0 {
		b9 = aI
		p = w
		aR = ah
		goto P
	}
	if uint32(ag) < 4 {
		aJ = aI
		goto d
	}
	aS = 0
	aT = aS
	cb = aI
	q = aS
Q:
	x = q + (ad + w)
	y = q + (af + w)
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	z = q + (ae + w)
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	cc = cR + (cb + cS)
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(cc)
	A = 4
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(y+A))))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(z+A))))
	S = 32
	cd = cT + (cU + int64(uint64(cc)>>(uint(S)%64)))
	*(*uint32)(unsafe.Add(a, uint32(x+A))) = uint32(cd)
	ai = 8
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(y+ai))))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(z+ai))))
	ce = cV + (cW + int64(uint64(cd)>>(uint(S)%64)))
	*(*uint32)(unsafe.Add(a, uint32(x+ai))) = uint32(ce)
	aj = 12
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(y+aj))))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(z+aj))))
	cf = cX + (cY + int64(uint64(ce)>>(uint(S)%64)))
	*(*uint32)(unsafe.Add(a, uint32(x+aj))) = uint32(cf)
	cg = int64(uint64(cf) >> (uint(S) % 64))
	aU = aT + A
	if ah != aU {
		aT = aU
		cb = cg
		q = q + 16
		goto Q
	}
	aJ = cg
d:
	B = base.I32_wrap_i64(aJ)
R:
	C = n - d
	if C == 0 {
		at = Y
		D = B
		goto e
	}
	aV = Z + aK
	aW = C & 3
	if aW != 0 {
		goto S
	}
	an = Y
	a7 = aV
	ao = B
	a8 = C
T:
	if 4294967292 < uint32(d-n) {
		at = an
		D = ao
		goto e
	}
	i = an
	j = a7
	ap = ao
	a9 = a8
U:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = cm + ap
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	bb = 4
	bc = 0
	bd = base.B2i32(ba == bc) & ap
	cn = *(*int32)(unsafe.Add(a, uint32(j+bb)))
	be = bd + cn
	*(*int32)(unsafe.Add(a, uint32(i+bb))) = be
	if be != 0 {
		goto V
	}
	aq = bd
W:
	co = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bf = aq + co
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bf
	if bf != 0 {
		goto X
	}
	ar = aq
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bg = ar + cp
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bg
	if bg != 0 {
		goto Z
	}
	as = ar
aa:
	bh = 16
	bi = i + bh
	bj = a9 - 4
	if bj != 0 {
		i = bi
		j = j + bh
		ap = as
		a9 = bj
		goto U
	}
	at = bi
	D = as
e:
	*(*int32)(unsafe.Add(a, uint32(at))) = D
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cq + D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	return 1
H:
	V = l1
	goto I
J:
	W = l2
	goto K
b:
	return 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	return 0
M:
	B = 0
	goto R
N:
	f = X
	g = Z
	h = aL
	aN = d
	b3 = b2
ab:
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	b4 = cH + (b3 + cI)
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(b4)
	o = 4
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(h+o))))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(g+o))))
	R = 32
	b5 = cJ + cK + int64(uint64(b4)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+o))) = uint32(b5)
	aa = 8
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(h+aa))))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(g+aa))))
	b6 = cL + cM + int64(uint64(b5)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+aa))) = uint32(b6)
	ab = 12
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(h+ab))))
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(g+ab))))
	b7 = cN + cO + int64(uint64(b6)>>(uint(R)%64))
	*(*uint32)(unsafe.Add(a, uint32(f+ab))) = uint32(b7)
	aH = int64(uint64(b7) >> (uint(R) % 64))
	ac = 16
	aO = f + ac
	aP = h + ac
	aQ = g + ac
	v = aN - o
	if uint32(o) <= uint32(v) {
		f = aO
		g = aQ
		h = aP
		aN = v
		b3 = aH
		goto ab
	}
	if v == 0 {
		aJ = aH
		goto d
	}
	ad = aO
	ae = aQ
	af = aP
	ag = v
	b8 = aH
	goto O
S:
	ak = Y
	al = aV
	am = B
	aX = aW
	aY = C
ac:
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	aZ = cl + am
	*(*int32)(unsafe.Add(a, uint32(ak))) = aZ
	a0 = 4
	a1 = ak + a0
	a2 = al + a0
	a3 = 1
	a4 = aY - a3
	a5 = base.B2i32(aZ == 0) & am
	a6 = aX - a3
	if a6 != 0 {
		ak = a1
		al = a2
		am = a5
		aX = a6
		aY = a4
		goto ac
	}
	an = a1
	a7 = a2
	ao = a5
	a8 = a4
	goto T
V:
	aq = bc
	goto W
X:
	ar = 0
	goto Y
Z:
	as = 0
	goto aa
g:
	bk = l1
	goto h
i:
	bl = 0
	aG = base.B2i32(l2 == bl) - base.B2i32(l1 == bl)
	goto D
ad:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bx = G - cu
	if bx != 0 {
		e = bx
		goto a
	}
	az = 0
	if G <= az {
		e = az
		goto a
	}
	by = G<<2 - 4
	aA = by + E
	bz = G + 1
	aB = F + by
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bA == bB {
		goto af
	}
	if uint32(bB) < uint32(bA) {
		goto ag
	}
	bE = -1
ah:
	e = bE
	goto a
j:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if ct&4 == 0 {
		goto ad
	}
	goto k
l:
	c = k
	goto m
af:
	bC = 4
	bD = bz - 1
	if 2 <= bD {
		aA = aA - bC
		bz = bD
		aB = aB - bC
		goto ae
	}
	e = az
	goto a
ag:
	bE = 1
	goto ah
p:
	cv = *(*int32)(unsafe.Add(a, uint32(F+c<<2)))
	if cv != 0 {
		goto ai
	}
	I = -1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	bG = I ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	bH = 1
	aC = bG&bH | I&H
	aD = c + bH
	goto q
ai:
	I = 0
	goto aj
s:
	K = 0
	goto t
u:
	L = 0
	goto v
w:
	cy = *(*int32)(unsafe.Add(a, uint32(E+c<<2)))
	if cy != 0 {
		goto ak
	}
	N = -1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	bR = N ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	aE = bR | N&t
	aF = c + 1
	goto x
ak:
	N = 0
	goto al
z:
	P = 0
	goto A
B:
	Q = 0
	goto C
E:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cC = Fn14381(m, l0, l1, l2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cB
	return cC
F:
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cF = Fn14381(m, l0, l2, l1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.B2i32(cE == 0)
	return cF
}
func Fn14483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, aG, q, b, aH, r, y, c, k, aI, J, aJ, aK, aL, aM, K int32
	var aN, L, aO, N, O, P, Q, R, S, T, U, V, W, X, Y, z int32
	var Z, aa, ab, aP, aQ, A, j, aR, ac, l, aS, aT, ad, ae, g, af int32
	var B, aU, ag, ah, ai, C, D, aV, E, aj, ak, n, s, t, u, aW int32
	var al, aX, aY, am, aZ, an, h, ao, F, ap, aq, d, ar, a0, as, G int32
	var H, at, I, au, av, v, w, aw, ax, a1, a2, a3, o, a4, ay, a5 int32
	var az, aA, e, a6, aB, aC, aD, x, p, a7, aE, a8, a9, ba, aF, bb int32
	var f int32
	i = 0
	aG = m.G0
	q = aG - 16
	m.G0 = q
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == i {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = aH
g:
	if l1 == 0 {
		f = i
		goto a
	}
	if l2 < 0 {
		f = i
		goto a
	}
	if b == 0 {
		f = i
		goto a
	}
	if r == 0 {
		f = i
		goto a
	}
	y = l1
	c = l2
	k = i
b:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aI {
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
	case 5, 6:
		goto m
	default:
		goto b
	}
f:
	r = 0
	goto g
a:
	m.G0 = q + 16
	return f
m:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bb & -16
	f = 0
	goto a
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a7 & -16
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a8 = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a9 | ba&15
	if 0 < p {
		goto o
	}
	aF = x
p:
	f = aF
	goto a
c:
	goto n
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c < az {
		goto q
	}
	aA = az
r:
	e = Fn14242(m, r, y, aA)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto d
	}
	if e <= 0 {
		x = e
		p = k
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB - e
	aC = c - e
	if e == aB {
		goto s
	}
t:
	aD = e + k
	if aC != 0 {
		y = y + e
		c = aC
		k = aD
		goto b
	}
	x = e
	p = aD
	goto c
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = Fn14242(m, r, a1+a2, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
	if o <= 0 {
		x = o
		p = k
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay - o
	if o != ay {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto b
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c < 0 {
		goto v
	}
	O = 1
	if 31 <= N {
		goto w
	}
	T = O
x:
	U = T + 1
	if uint32(c) < 128 {
		z = U
		goto y
	}
	V = U
	W = c
z:
	X = V + 1
	Y = int32(uint32(W) >> 8)
	if Y != 0 {
		V = X
		W = Y
		goto z
	}
	z = X
y:
	if c^2147483647 <= z {
		goto A
	}
	Z = c + z
B:
	aa = Z
C:
	ab = aa - c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP < ab {
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aQ
	A = q + 12
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = aR&192 | 0
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	if j <= 30 {
		goto E
	}
	aT = ac | 31
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aT)
	ad = -1
	ae = j
F:
	g = ad + 1
	af = int32(uint32(ae) >> 7)
	if af != 0 {
		ad = g
		ae = af
		goto F
	}
	B = g + l
	aU = j & 127
	*(*uint8)(unsafe.Add(a, uint32(B+1))) = uint8(aU)
	if g == 0 {
		goto e
	}
	ag = g & 3
	if ag != 0 {
		goto G
	}
	aj = j
	ak = g
H:
	if uint32(g) < 4 {
		goto e
	}
	n = aj
	s = ak - 3
I:
	t = s + l
	u = 128
	aW = int32(uint32(n)>>14) | u
	*(*uint8)(unsafe.Add(a, uint32(t+2))) = uint8(aW)
	al = 3
	aX = int32(uint32(n)>>7) | u
	*(*uint8)(unsafe.Add(a, uint32(t+al))) = uint8(aX)
	aY = int32(uint32(n)>>21) | u
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(aY)
	am = int32(uint32(n) >> 28)
	aZ = am | u
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aZ)
	an = 4
	if an < s+al {
		n = am
		s = s - an
		goto I
	}
e:
	h = B + 2
J:
	if 128 <= c {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(A))) = h + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	goto b
i:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	L = Fn14484(m, l0, b, aN, 2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto d
	}
	if 0 < L {
		goto b
	}
	x = L
	p = k
	goto c
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J == 0 {
		goto M
	}
	aJ = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+48, b+52, b+60)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	if aJ == 0 {
		aL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aL & -16
		f = -1
		goto a
	}
M:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM <= 0 {
		goto N
	}
	K = 1
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	goto b
d:
	return 0
N:
	K = 2
	goto O
v:
	aa = -1
	goto C
w:
	P = N
	Q = O
P:
	R = Q + 1
	S = int32(uint32(P) >> 7)
	if S != 0 {
		P = S
		Q = R
		goto P
	}
	T = R
	goto x
A:
	Z = -1
	goto B
D:
	f = -1
	goto a
E:
	aS = ac | j&31
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aS)
	h = l + 1
	goto J
G:
	ah = 0
	ai = j
	C = ah
Q:
	D = int32(uint32(ai) >> 7)
	aV = D | 128
	*(*uint8)(unsafe.Add(a, uint32(C+B))) = uint8(aV)
	E = C - 1
	if ah-ag != E {
		ai = D
		C = E
		goto Q
	}
	aj = D
	ak = g + E
	goto H
K:
	ao = 0
	F = 1
	ap = c
R:
	aq = 1
	d = ao + aq
	ar = int32(uint32(ap) >> 8)
	if ar != 0 {
		ao = d
		F = F + aq
		ap = ar
		goto R
	}
	a0 = d | 128
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a0)
	if d&3 != 0 {
		goto S
	}
	au = c
	av = d
T:
	if 3 <= uint32(d-1) {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(A))) = d + h + 1
	goto L
S:
	as = 0
	G = c
	H = as
W:
	*(*uint8)(unsafe.Add(a, uint32(H+(d+h)))) = uint8(G)
	at = int32(uint32(G) >> 8)
	I = H - 1
	if as-F&3 != I {
		G = at
		H = I
		goto W
	}
	au = at
	av = d + I
	goto T
U:
	v = au
	w = av - 3
X:
	aw = 8
	*(*int32)(unsafe.Add(a, uint32(w+h))) = int32(uint32((v^base.I32_rotr(v, int32(16)))&-16711936)>>(uint(aw)%32)) ^ base.I32_rotr(v, aw)
	ax = 4
	if ax < w+3 {
		v = 0
		w = w - ax
		goto X
	}
	goto V
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5 + o
	goto b
q:
	aA = c
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	goto t
o:
	aF = p
	goto p
}
func Fn14864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, D, i, E, F, j, G, k, H, I, J, l, K, L, n, o int32
	var N, O, p, P, b, Q, f, R, c, q, S, T, U, V, W, r int32
	var s, X, Y, Z, aa, ab, ac, ad, t, u, ae, af, ag, ah, ai, aj int32
	var g, v, ak, al, am, an, e, w, x, y, ao, ap, aq, z, ar, as int32
	var d, at, A, h, B, au int32
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto k
	}
	if l3 != 0 {
		goto l
	}
	i = 0
m:
	if i == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if H != 406 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L == k {
		goto p
	}
q:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8987316, 864, 8631348)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 16, 101, p, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = 0
e:
	B = h
r:
	au = m.G0
	m.G0 = au + 32
	return B
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = l2
	goto m
n:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8981101, 492, 8542783)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 16, 786690, j, j)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		B = 0
		goto r
	}
a:
	return 0
o:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8987316, 860, 8631348)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 16, 786689, l, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	goto e
d:
	b = 0
	if l4 != 0 {
		c = l4
		q = b
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = Fn14312(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f != 0 {
		c = f
		q = f
		goto f
	}
	A = 0
s:
	h = A
	goto e
p:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == 0 {
		goto d
	}
	if n == o {
		goto d
	}
	goto q
f:
	if l2 == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = Fn14384(m, S, l2, T, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		d = b
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(W)+144))
	if r == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, s, s, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		d = b
		goto b
	}
g:
	if l3 == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ab = Fn14384(m, Z, l3, aa, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		d = b
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(ad)+144))
	if t == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, u, u, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		d = b
		goto b
	}
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ai = Fn14384(m, ag, 23344248, ah, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		d = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = 0
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ak != 1 {
		e = v
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != 1 {
		e = v
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = base.B2i32(an == 0)
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+144))
	if x == 0 {
		goto c
	}
	if e == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)+152))
	if y == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, ao, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	d = b
b:
	Fn14316(m, q)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = d
	goto s
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e
	d = 1
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, z, z, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		d = b
		goto b
	}
	goto c
	goto c
}
func Fn14869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a4, a5, a6, a7, i, ae, s, k, a8, H, a9, b, af, ba, e, c int32
	var bb, f, bc, o, bd, I, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, J, bZ, g, ag, ah, t, u, b0, b1, l, n int32
	var h, K, ai, L, aj, p, q, ak, al, N, am, an, O, ao, ap, aq int32
	var ar, as, v, b2, at, P, au, Q, av, R, aw, ax, ay, az, aA, w int32
	var aB, b3, x, aC, aD, S, T, y, aE, aF, b4, z, aG, aH, b5, A int32
	var aI, aJ, aK, aL, r, aM, b6, B, aN, U, V, C, aO, aP, b7, D int32
	var aQ, aR, b8, E, aS, aT, aU, j, aV, d, aW, b9, aX, W, ca, F int32
	var aY, G, X, Y, aZ, a0, cb, cc, Z, aa, ab, a1, cd, ce, ac, cf int32
	var cg, a2, a3, ch, ad, ci int32
	a4 = m.G0
	m.G0 = a4 - 32
	a5 = m.G0
	if a5 < 0 {
		goto j
	}
	a6 = Fn14808(m, l0, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(ae)+132))
	k = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if l2 != 0 {
		b = l2
		af = 0
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	H = Fn14312(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if H != 0 {
		b = H
		af = H
		goto d
	}
	ad = -1
e:
	ci = m.G0
	m.G0 = ci + 32
	return ad
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	ad = 1
	goto e
d:
	Fn14317(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = -1
	c = Fn14319(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = Fn14319(m, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	o = Fn14319(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	I = Fn14319(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if I == 0 {
		d = e
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, bf, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		d = e
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bi == 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bO = Fn14387(m, c, c, bN, i)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		d = e
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, c, bQ, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		d = e
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bU = Fn14387(m, c, c, bT, i)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		d = e
		goto b
	}
m:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bX = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, bW, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		d = e
		goto b
	}
	J = 0
	bZ = m.G0
	g = bZ - 16
	if c != 0 {
		goto n
	}
	ag = J
o:
	if ag == 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if b0&4 == 0 {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l < n {
		goto s
	}
	h = n
t:
	if h <= 0 {
		w = J
		goto u
	}
	K = u
	ai = J
	L = t
	aj = h
v:
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	ak = p ^ q
	al = 31
	N = (p - q ^ q | ak ^ p) >> (uint(al) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	am = -1
	an = N ^ am
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	O = (q ^ (p ^ (q - p) | ak)) >> (uint(al) % 32)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	ao = O ^ am
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ao
	ap = 1
	aq = ao&(N|ai&an) | O&ap
	ar = 4
	as = aj - ap
	if as != 0 {
		K = K + ar
		ai = aq
		L = L + ar
		aj = as
		goto v
	}
	w = aq
u:
	if l <= n {
		r = w
		goto f
	}
	aB = l - h
	if aB&1 != 0 {
		goto w
	}
	S = w
	T = h
x:
	if aB == 1 {
		r = S
		goto f
	}
	y = u + T<<2
	aE = l - T
	aF = S
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b4 != 0 {
		goto z
	}
	z = -1
A:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	aG = -1
	aH = z ^ aG
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	b5 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if b5 != 0 {
		goto B
	}
	A = aG
C:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	aI = A ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	aJ = 1
	aK = aI&aJ | A&(aH&aJ|aF&z)
	aL = aE - 2
	if aL != 0 {
		y = y + 8
		aE = aL
		aF = aK
		goto y
	}
	r = aK
f:
	if n <= l {
		j = r
		goto c
	}
	aM = n - h
	if aM&1 != 0 {
		goto D
	}
	U = r
	V = h
E:
	if aM == 1 {
		j = U
		goto c
	}
	C = t + V<<2
	aO = n - V
	aP = U
F:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if b7 != 0 {
		goto G
	}
	D = -1
H:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	aQ = -1
	aR = D ^ aQ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	b8 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if b8 != 0 {
		goto I
	}
	E = aQ
J:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	aS = E ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aS
	aT = aS | E&(aR|aP&D)
	aU = aO - 2
	if aU != 0 {
		C = C + 8
		aO = aU
		aP = aT
		goto F
	}
	j = aT
c:
	aV = j
K:
	d = base.B2i32(aV == 0)
b:
	if b != 0 {
		goto L
	}
g:
	Fn14316(m, af)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ad = d
	goto e
l:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bk = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, bj, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		d = e
		goto b
	}
	bm = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, o, f, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		d = e
		goto b
	}
	bo = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, I, o, f, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		d = e
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bq != 0 {
		goto M
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bB = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, o, bA, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		d = e
		goto b
	}
	bD = Fn14387(m, c, c, f, i)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		d = e
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, c, bF, b)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		d = e
		goto b
	}
N:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bJ = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, bI, I, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		d = e
		goto b
	}
	bL = Fn14387(m, c, c, f, i)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto m
	}
	d = e
	goto b
M:
	br = Fn14393(m, f, o, i)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		d = e
		goto b
	}
	bt = Fn14387(m, f, f, o, i)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		d = e
		goto b
	}
	bv = Fn14390(m, c, c, f, i)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		d = e
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, c, c, bx, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto N
	}
	d = e
	goto b
n:
	ag = f
	goto o
p:
	ah = 0
	aV = base.B2i32(c == ah) - base.B2i32(f == ah)
	goto K
O:
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = v - b2
	if at != 0 {
		j = at
		goto c
	}
	P = 0
	if v <= P {
		j = P
		goto c
	}
	au = v<<2 - 4
	Q = au + t
	av = v + 1
	R = u + au
P:
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aw == ax {
		goto Q
	}
	if uint32(ax) < uint32(aw) {
		goto R
	}
	aA = -1
S:
	j = aA
	goto c
q:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if b1&4 == 0 {
		goto O
	}
	goto r
s:
	h = l
	goto t
Q:
	ay = 4
	az = av - 1
	if 2 <= az {
		Q = Q - ay
		av = az
		R = R - ay
		goto P
	}
	j = P
	goto c
R:
	aA = 1
	goto S
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(u+h<<2)))
	if b3 != 0 {
		goto T
	}
	x = -1
U:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	aC = x ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aC
	aD = 1
	S = aC&aD | x&w
	T = h + aD
	goto x
T:
	x = 0
	goto U
z:
	z = 0
	goto A
B:
	A = 0
	goto C
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(t+h<<2)))
	if b6 != 0 {
		goto V
	}
	B = -1
W:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	aN = B ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aN
	U = aN | B&r
	V = h + 1
	goto E
V:
	B = 0
	goto W
G:
	D = 0
	goto H
I:
	E = 0
	goto J
L:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aW != 0 {
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aX = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(ca+aX<<2)))
	if uint32(W) <= uint32(F) {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = W - F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY - G
	X = 1
	Y = (aY - X) & 15
	if G&X == 0 {
		Z = G
		aa = Y
		goto i
	}
	aZ = 1
	a0 = G - aZ
	if Y != 0 {
		Z = a0
		aa = Y - aZ
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	Z = a0
	aa = 15
i:
	if W == F+X {
		goto h
	}
	ab = aa
	a1 = Z
Y:
	if ab == 0 {
		goto Z
	}
	ac = ab - 1
aa:
	if ac != 0 {
		goto ab
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	a2 = 15
ac:
	a3 = a1 - 2
	if a3 != 0 {
		ab = a2
		a1 = a3
		goto Y
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW - 1
	goto g
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	ac = 15
	goto aa
ab:
	a2 = ac - 1
	goto ac
}
func Fn14976(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, t, e, b, u, v, w, j, x, y, z, A, B, k, C, D int32
	var E, F, G, H, l, I, J, n, K, L, N, g, O, d, P, Q int32
	var R, h, S, T, o, U, V, W, p, X, Y, Z, aa, ab, ac, ad int32
	var q, ae, af, ag, ah, r, ai, aj, ak, al, i, am, c, an, ao, s int32
	f = 0
	t = m.G0
	e = t - 32
	m.G0 = e
	b = Fn14131(m, 23371688)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	y = Fn16961(m, l0, 23438188, e, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = Fn14081(m, D, e, 20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if J != 0 {
		goto c
	}
	n = Fn14131(m, 23371608)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if n != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8986757, 93, 8473795)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 54, 524342, g, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = g
b:
	Fn16555(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14969(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = 0
g:
	m.G0 = e + 32
	return s
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8986757, 75, 8473795)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 54, 524342, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = f
	goto b
e:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8986757, 79, 8473795)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 54, 524299, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = f
	goto b
f:
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8986757, 83, 8473795)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 54, 524301, l, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = f
	goto b
c:
	d = Fn14131(m, 23550984)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 4
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = Fn16988(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	if o == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = Fn16457(m, Z, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Fn14084(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = Fn14082(m, l0+4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = r
	if r != 0 {
		s = b
		goto g
	}
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8986757, 114, 8473795)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 54, 524301, i, i)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = i
	goto b
h:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8986757, 97, 8473795)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 54, 524301, h, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = h
	goto b
i:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8986757, 102, 8473795)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 54, 524299, p, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = d
	goto b
j:
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8986757, 106, 8473795)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 54, 524303, q, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn15122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var H, b, s, I, t, J, K, n, L, o, h, N, O, P, e, u int32
	var Q, v, c, w, x, p, y, z, R, S, T, U, V, W, X, f int32
	var A, Y, B, q, C, Z, i, aa, ab, D, ac, ad, ae, af, ag, ah int32
	var d, ai, aj, E, ak, al, am, r, an, g, ao, ap, aq, ar, F, G int32
	var j, k, l, as, at int32
	_, _ = S, T
	H = m.G0
	b = H - 96
	m.G0 = b
	s = Fn16077(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if s != 0 {
		goto h
	}
i:
	if l0 == 0 {
		goto j
	}
	T = Fn14042(m, b+16, 80, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
k:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8985447, 114, 8419443)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	Fn14961(m, 6, 121, 8560376, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	F = 0
l:
	G = 0
	j = F
	k = G
	l = G
b:
	Fn15057(m, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15012(m, k)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.G0 = b + 96
	return l
d:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = 0
	if l1 == C {
		i = 0
		goto e
	}
	if l2 != -1 {
		i = l2
		goto e
	}
	Z = Fn27955(m, l1)
	a = m.M
	i = Z
e:
	if q == -1 {
		d = C
		goto f
	}
	aa = Fn16069(m, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	D = Fn15078(m, l6, aa, l7)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if D != 0 {
		d = D
		goto f
	}
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8985447, 127, 8419443)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn16069(m, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14961(m, 6, 160, af, 0)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		F = 0
		goto l
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	t = *(*int32)(unsafe.Add(a, _consts[70]))
	if t != 0 {
		goto m
	}
n:
	u = Fn16079(m, b+16, 23375936, 34, 24, 9804)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u != 0 {
		f = u
		goto d
	}
	goto i
m:
	Fn16464(m, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[70]))
	n = Fn16455(m, K, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[70]))
	h = 0
	if o == h {
		e = h
		goto c
	}
	if n < 0 {
		e = h
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if N <= n {
		e = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O+n<<2)))
	e = P
c:
	if e != 0 {
		f = e
		goto d
	}
	goto n
j:
	v = b + 16
	c = 0
o:
	w = v + c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	if x == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	p = c + 1
	if 79 != p {
		c = p
		goto o
	}
	y = v + p
	z = c + 9081040
q:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(R)
	S = Fn27955(m, z)
	a = m.M
	goto k
p:
	y = w
	z = 9081039 + c
	goto q
f:
	if B == -1 {
		goto r
	}
	ai = Fn16069(m, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = Fn15034(m, l6, ai, l7)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if E != 0 {
		g = E
		goto g
	}
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8985447, 137, 8419443)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 6, 161, r, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = d
	k = r
	l = 0
	goto b
g:
	if A != 0 {
		goto s
	}
	aq = m.T0[Y].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l4, l1, i, l3, d, g, l5)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = d
	k = g
	l = aq
	goto b
r:
	g = 0
	goto g
s:
	ao = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l4, l1, i, l3, d, g, l5, l6, l7)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = d
	k = g
	l = ao
	goto b
}
func Fn15340(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, b, al, am, an, ao, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P, Q, c, R, S, T, U, V int32
	var W, X, Y, Z, r, s, d, e, f, aa, ap, ab, aq, g, ar, t int32
	var as, ac, p, u, at, h, ad, au, v, av, aw, i, ax, ay, ae, az int32
	var j, af, aA, ag, aB, aC, k, aD, aE, aF, l, aG, aH, ah, aI, n int32
	var aJ, aK, aL, o, aM, ai, aN, aO, q, aP, aQ, aR, aS, aT int32
	var aj, aU, aV, aW int64
	ak = m.G0
	b = ak - 336
	m.G0 = b
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aj
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aW
	al = base.I32_wrap_i64(aj) & 248
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+335)))
	an = am&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(an)
	Fn15326(m, b+144, b+304)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+184))
	x = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w + x
	y = *(*int32)(unsafe.Add(a, uint32(b)+188))
	z = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y + z
	A = *(*int32)(unsafe.Add(a, uint32(b)+192))
	B = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A + B
	C = *(*int32)(unsafe.Add(a, uint32(b)+196))
	D = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + D
	E = *(*int32)(unsafe.Add(a, uint32(b)+200))
	F = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E + F
	G = *(*int32)(unsafe.Add(a, uint32(b)+204))
	H = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G + H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x - w
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z - y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B - A
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D - C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F - E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H - G
	I = *(*int32)(unsafe.Add(a, uint32(b)+208))
	J = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I + J
	K = *(*int32)(unsafe.Add(a, uint32(b)+212))
	L = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K + L
	N = *(*int32)(unsafe.Add(a, uint32(b)+216))
	O = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N + O
	P = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P + Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J - I
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L - K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O - N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q - P
	Fn15333(m, b, b+48)
	a = m.M
	c = b + 96
	Fn15331(m, c, c, b)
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
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = 19
	d = 25
	e = 26
	f = ((R+(S+(T+(U+(V+(W+(X+(Y+(Z+(r*s+16777216)>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32))>>(uint(d)%32))>>(uint(e)%32)+r)>>(uint(d)%32)*s + Z
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	aa = 16
	ap = int32(uint32(f) >> (uint(aa) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(ap)
	ab = 8
	aq = int32(uint32(f) >> (uint(ab) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aq)
	g = Y + f>>(uint(e)%32)
	ar = int32(uint32(g) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(ar)
	t = 6
	as = int32(uint32(g) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(as)
	ac = 24
	p = 3
	u = 2
	at = int32(uint32(f)>>(uint(ac)%32))&p | g<<(uint(u)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(at)
	h = X + g>>(uint(d)%32)
	ad = 13
	au = int32(uint32(h) >> (uint(ad) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(au)
	v = 5
	av = int32(uint32(h) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(av)
	aw = h<<(uint(p)%32) | int32(uint32(g&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(aw)
	i = W + h>>(uint(e)%32)
	ax = int32(uint32(i) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(ax)
	ay = int32(uint32(i) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(ay)
	ae = 21
	az = i<<(uint(v)%32) | int32(uint32(h&65011712)>>(uint(ae)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(az)
	j = V + i>>(uint(d)%32)
	af = 18
	aA = int32(uint32(j) >> (uint(af) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aA)
	ag = 10
	aB = int32(uint32(j) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(aB)
	aC = int32(uint32(j) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(aC)
	k = U + j>>(uint(e)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(k)
	aD = j<<(uint(t)%32) | int32(uint32(i&33030144)>>(uint(s)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aD)
	aE = int32(uint32(k) >> (uint(aa) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(aE)
	aF = int32(uint32(k) >> (uint(ab) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aF)
	l = T + k>>(uint(d)%32)
	aG = int32(uint32(l) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(aG)
	aH = int32(uint32(l) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aH)
	ah = 1
	aI = int32(uint32(k)>>(uint(ac)%32))&ah | l<<(uint(ah)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aI)
	n = S + l>>(uint(e)%32)
	aJ = int32(uint32(n) >> (uint(ad) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aJ)
	aK = int32(uint32(n) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(aK)
	aL = n<<(uint(p)%32) | int32(uint32(l&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aL)
	o = R + n>>(uint(d)%32)
	aM = int32(uint32(o) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(aM)
	ai = 4
	aN = int32(uint32(o) >> (uint(ai) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aN)
	aO = o<<(uint(ai)%32) | int32(uint32(n&31457280)>>(uint(ae)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aO)
	q = r + o>>(uint(e)%32)
	aP = int32(uint32(q) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(aP)
	aQ = int32(uint32(q) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(aQ)
	aR = int32(uint32(q&33292288) >> (uint(af) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(aR)
	aS = q<<(uint(t)%32) | int32(uint32(o&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aS)
	Fn15844(m, b+304, 32)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		m.G0 = b + 336
		return
	}
a:
	return
}
func Fn15629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var l, u, b, v, w, n, x, o, y, i, z, A, c, p, q, d int32
	var r, s, B, e, C, f, D, g, E, h, F, j, G, H, I, J int32
	var k int32
	var K, L, N, O, P, Q, R, S, T, U, t, V, W int64
	l = 0
	u = m.G0
	b = u - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l5
	if 4294967296 <= uint64(l5|l6) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 33554432
	o = Fn15434(m, l9, 9021818, l10)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = Fn15430(m, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15436(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i == 0 {
		k = l
		goto b
	}
	c = b + 32
	if l0 != 0 {
		goto d
	}
	p = 9355702
e:
	if l0 != 0 {
		goto f
	}
	q = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 8512440
	d = b + 12
	if l2 != 0 {
		goto h
	}
	r = 9355702
i:
	if l2 != 0 {
		goto j
	}
	s = 0
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8473094
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	K = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = L
	e = b + 12
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967288
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8690105
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	N = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	f = b + 12
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967288
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 192
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(f))) = 8622652
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	P = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = Q
	g = b + 12
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = -4294967288
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 184
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = 8631466
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	R = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	h = b + 12
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -4294967288
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(h))) = 8539558
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	T = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = U
	j = b + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(j))) = t
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
	V = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	H = Fn15432(m, i, l7, l8, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15431(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = base.B2i32(H == 1)
b:
	m.G0 = b + 208
	return k
c:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8975189, 50, 8419255)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 6, 187, n, n)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = l
		goto b
	}
a:
	return 0
d:
	p = l0
	goto e
f:
	q = l1
	goto g
h:
	r = l2
	goto i
j:
	s = l3
	goto k
}
func Fn16055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, s, b, t, u, v, w, x, y, f, z, A, B, C, h, D int32
	var E, F, G, i, H, I, J, K, j, L, N, O, P, k, Q, R int32
	var S, T, l, U, V, W, X, n, Y, Z, aa, ab, o, ac, ad, ae int32
	var af, p, ag, ah, ai, aj, q, ak, al, am, an, r, ao, ap, e, aq int32
	var d, g int32
	c = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	if l0 == c {
		g = c
		goto d
	}
	t = Fn16044(m, 25699232, 10192)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		g = c
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[72]))
	if v == 0 {
		g = c
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[73]))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		g = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = l1 & -32769
	y = *(*int32)(unsafe.Add(a, _consts[74]))
	f = Fn15738(m, y, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		d = c
		goto b
	}
	if l1&32768 != 0 {
		e = f
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if A == 0 {
		e = f
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int32)(unsafe.Add(a, _consts[74]))
	h = Fn15738(m, C, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h == 0 {
		d = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if E == 0 {
		e = h
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int32)(unsafe.Add(a, _consts[74]))
	i = Fn15738(m, G, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i == 0 {
		d = c
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if I == 0 {
		e = i
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int32)(unsafe.Add(a, _consts[74]))
	j = Fn15738(m, K, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if N == 0 {
		e = j
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int32)(unsafe.Add(a, _consts[74]))
	k = Fn15738(m, P, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if k == 0 {
		d = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if R == 0 {
		e = k
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int32)(unsafe.Add(a, _consts[74]))
	l = Fn15738(m, T, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l == 0 {
		d = c
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if V == 0 {
		e = l
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int32)(unsafe.Add(a, _consts[74]))
	n = Fn15738(m, X, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if n == 0 {
		d = c
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if Z == 0 {
		e = n
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[74]))
	o = Fn15738(m, ab, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if o == 0 {
		d = c
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ad == 0 {
		e = o
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int32)(unsafe.Add(a, _consts[74]))
	p = Fn15738(m, af, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if p == 0 {
		d = c
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ah == 0 {
		e = p
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[74]))
	q = Fn15738(m, aj, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if q == 0 {
		d = c
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if al == 0 {
		e = q
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int32)(unsafe.Add(a, _consts[74]))
	r = Fn15738(m, an, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if r == 0 {
		d = c
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ap != 0 {
		d = c
		goto b
	}
	e = r
c:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = aq
b:
	g = d
d:
	m.G0 = b + 16
	return g
a:
	return 0
}
func Fn16125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, N, b, s, O, t, c, P, u, i, j, k, v, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, C, ab, e, l, w, n, ac, ad int32
	var D, x, E, F, y, o, p, G, f, q, z, A, H, ae, af, I int32
	var B, J, K, g, r, ag, d, ah, ai, L, aj, ak int32
	h = 0
	N = m.G0
	b = N - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l0 == h {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = O
g:
	if s < 65 {
		goto h
	}
	Fn15797(m, 9089875, 8972859, 92)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = 0
	goto g
h:
	if uint32(t) < 17 {
		goto i
	}
	Fn15797(m, 9089984, 8972859, 93)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if l3 != 0 {
		goto j
	}
	L = s
k:
	m.G0 = b + 80
	return L
j:
	c = Fn15015(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto b
	}
	u = l5
	i = s
	j = t
	k = h
	v = h
l:
	Q = Fn15022(m, c, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = 0
		goto b
	}
	if v == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn15023(m, c, b+16, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto d
	}
	d = 0
b:
	Fn15016(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15844(m, b+16, 64)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		L = d
		goto k
	}
a:
	return 0
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = ag
	goto b
d:
	V = Fn15023(m, c, l3, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = 0
		goto b
	}
	if l2 == 0 {
		goto n
	}
	X = Fn15023(m, c, l2, 8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		d = 0
		goto b
	}
n:
	Z = Fn15025(m, c, b+16, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		d = 0
		goto b
	}
	if i == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = u
	l = 0
	w = i
	n = ab
p:
	if l == n {
		y = e
		o = w
		p = n
		goto e
	}
	if e != 0 {
		goto q
	}
	D = n
	x = 0
r:
	E = 1
	F = w - E
	if F != 0 {
		e = x
		l = l + E
		w = F
		n = D
		goto p
	}
	y = x
	o = 0
	p = i
e:
	if j == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == G {
		g = j
		r = k
		goto c
	}
	f = k
	q = p
	z = j
	A = G
t:
	if q == A {
		goto u
	}
	H = 0
	if f != 0 {
		goto v
	}
	I = A
	B = H
w:
	J = 1
	K = z - J
	if K != 0 {
		f = B
		q = q + J
		z = K
		A = I
		goto t
	}
	g = H
	r = B
c:
	if o|g != 0 {
		u = y
		i = o
		j = g
		k = r
		v = v + 1
		goto l
	}
	goto m
o:
	C = 0
	y = u
	o = C
	p = C
	goto e
q:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+l))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = ad
	x = e + 1
	goto r
s:
	g = 0
	r = k
	goto c
u:
	g = z
	r = f
	goto c
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+16+q))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = af
	B = f + 1
	goto w
}
func Fn16628(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, H, ax, I, ay, J, l, d, c, K, az, L, o, s, aA, aB int32
	var aC, i, b, w, t, aD, aE, aF, j, aG, N, O, aH, aI, p, u int32
	var aJ, P, Q, aK, aL, k, x, aM, R, y, aN, S, T, U, V, aO int32
	var W, z, aP, X, Y, Z, aa, aQ, ab, A, aR, ac, ad, ae, af, ag int32
	var aS, h, aT, aU, aV, aW, B, aX, aY, ah, aZ, q, a0, a1, a2, ai int32
	var a3, a4, aj, C, a5, ak, al, am, an, a6, ao, D, E, v, a7, a8 int32
	var a9, n, ba, ap, aq, ar, bb, as, F, bc, at, au, av, aw, e, f int32
	var g, bd, be, G int32
	r = 0
	H = 1
	if l0 == r {
		G = H
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ax {
	case 0:
		G = H
		goto c
	case 1:
		goto l
	default:
	}
m:
	return 0
c:
	return G
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ay
o:
	if J == 0 {
		goto m
	}
	l = r
	d = r
	c = r
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	L = az
r:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L-1 <= l {
		goto s
	}
	s = 0
	if o == s {
		i = s
		goto d
	}
	if l < 0 {
		i = s
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if aA <= l {
		i = s
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+l<<2)))
	i = aC
d:
	b = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = l + 1
	if w == b {
		j = b
		goto e
	}
	if t < 0 {
		j = b
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if aD <= t {
		j = b
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+t<<2)))
	j = aF
e:
	if i == 0 {
		e = b
		f = d
		g = c
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	switch aG {
	case 0:
		goto t
	case 1:
		goto u
	default:
		e = b
		f = d
		g = c
	}
b:
	Fn14084(m, g)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn14339(m, f)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	G = e
	goto c
n:
	J = -1
	goto o
s:
	if o == 0 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = a6
w:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = ao - 1
	v = 0
	if D == v {
		n = v
		goto f
	}
	if E < 0 {
		n = v
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a7 <= E {
		n = v
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+E<<2)))
	n = a9
f:
	if n == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if ba != 1 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	as = 256
	F = bb & as
	bc = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if F != bc&as {
		goto x
	}
	au = Fn14088(m, aq, ar)
	a = m.M
	if F != 0 {
		goto y
	}
	av = au
z:
	aw = av
A:
	if 0 < aw {
		e = 0
		f = d
		g = c
		goto b
	}
g:
	e = 1
	f = d
	g = c
	goto b
q:
	L = -1
	goto r
h:
	if j == 0 {
		e = b
		f = d
		g = c
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	switch aJ {
	case 0:
		goto B
	case 1:
		goto C
	default:
		e = b
		f = d
		g = c
		goto b
	}
u:
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	p = aI
	u = aH
	goto h
t:
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = N
	u = N
	goto h
i:
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = 256
	y = aM & R
	aN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if y != aN&R {
		goto D
	}
	T = Fn14088(m, p, k)
	a = m.M
	if y != 0 {
		goto E
	}
	U = T
F:
	V = U
G:
	if 0 <= V {
		e = b
		f = d
		g = c
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	W = 256
	z = aO & W
	aP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if z != aP&W {
		goto H
	}
	Y = Fn14088(m, p, u)
	a = m.M
	if z != 0 {
		goto I
	}
	Z = Y
J:
	aa = Z
K:
	if 0 < aa {
		e = b
		f = d
		g = c
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = 256
	A = aQ & ab
	aR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if A != aR&ab {
		goto L
	}
	ad = Fn14088(m, k, x)
	a = m.M
	if A != 0 {
		goto M
	}
	ae = ad
N:
	af = ae
O:
	if 0 < af {
		e = b
		f = d
		g = c
		goto b
	}
	if d != 0 {
		h = d
		goto j
	}
	ag = Fn14340(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ag != 0 {
		h = ag
		goto j
	}
	B = 0
k:
	Fn14959(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn14960(m, 8985825, 301, 8718836)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ah = 0
	Fn14961(m, 34, 524291, ah, ah)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = b
	f = B
	g = c
	goto b
C:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = aL
	x = aK
	goto i
B:
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = P
	x = P
	goto i
D:
	if y != 0 {
		goto P
	}
	S = 1
Q:
	V = S
	goto G
P:
	S = -1
	goto Q
E:
	U = 0 - T
	goto F
H:
	if z != 0 {
		goto R
	}
	X = 1
S:
	aa = X
	goto K
R:
	X = -1
	goto S
I:
	Z = 0 - Y
	goto J
L:
	if A != 0 {
		goto T
	}
	ac = 1
U:
	af = ac
	goto O
T:
	ac = -1
	goto U
M:
	ae = 0 - ad
	goto N
V:
	q = Fn14034(m, h, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if q == 0 {
		goto W
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aj = 256
	C = a4 & aj
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if C != a5&aj {
		goto X
	}
	al = Fn14088(m, q, k)
	a = m.M
	if C != 0 {
		goto Y
	}
	am = al
Z:
	an = am
aa:
	if an < 0 {
		l = t
		d = h
		c = q
		goto p
	}
	e = b
	f = h
	g = q
	goto b
j:
	aT = Fn14035(m, u, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		B = h
		goto k
	}
	aV = Fn14429(m, h, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto V
	}
	B = h
	goto k
a:
	return 0
W:
	Fn14959(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn14960(m, 8985825, 307, 8718836)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 34, 524301, ai, ai)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = b
	f = h
	g = c
	goto b
X:
	if C != 0 {
		goto ab
	}
	ak = 1
ac:
	an = ak
	goto aa
ab:
	ak = -1
	goto ac
Y:
	am = 0 - al
	goto Z
v:
	ao = -1
	goto w
x:
	if F != 0 {
		goto ad
	}
	at = 1
ae:
	aw = at
	goto A
ad:
	at = -1
	goto ae
y:
	av = 0 - au
	goto z
}
func Fn16798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var r, l, B, Q, C, s, D, E, h, t, n, u, v, R, w, x int32
	var c, S, T, F, i, b, e, o, U, V, W, f, X, Y, Z, aa int32
	var ab, ac, G, ad, p, j, ae, H, af, ag, g, d, I, ah, J, K int32
	var ai, q, L, k, aj, y, ak, al, am, an, z, A, ao, N, O, ap int32
	var P int32
	r = 1
	l = l3 & -32769
	B = 22
	switch l4 - r {
	case 0:
		h = l
		t = B
		n = 10673
		u = 48
		v = r
		goto f
	case 1:
		goto h
	default:
	}
	E = 0
	h = l
	t = 4
	n = 10676
	u = E
	v = E
f:
	if l2 == 0 {
		goto i
	}
	w = l2
j:
	x = 0
	c = Fn16848(m, l0, 85, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	if c == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	F = T
l:
	if 0 < F {
		goto m
	}
	K = x
n:
	Fn16557(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if h&1 != 0 {
		goto d
	}
	if K == 0 {
		goto d
	}
	return 0
h:
	if 2 <= uint32(l2) {
		goto o
	}
	s = l
p:
	if s&2 != 0 {
		goto q
	}
	D = 10675
r:
	h = s
	t = B
	n = D
	u = 13
	v = r
	goto f
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Q == 46 {
		goto s
	}
	C = 0
t:
	s = C | l
	goto p
s:
	C = 32768
	goto t
q:
	D = 10674
	goto r
i:
	R = Fn27955(m, l1)
	a = m.M
	w = R
	goto j
d:
	if base.B2i32(v == 0)|int32(uint32(h&32)>>5) != 0 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	L = -1
v:
	k = Fn16953(m, q, u, L)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if k < 0 {
		P = 0
		goto w
	}
	y = 0
	if q == y {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	al = Fn16461(m, ak)
	a = m.M
	if k < 0 {
		z = y
		goto g
	}
	if al <= k {
		z = y
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = Fn16462(m, am, k)
	a = m.M
	z = an
g:
	A = z
y:
	if A == 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A)+4))
	N = ao
A:
	O = Fn16803(m, N, -1, n, h, l1, w, l6)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if O == 0 {
		L = k
		goto v
	}
	P = O
w:
	return P
b:
	return 0
k:
	F = -1
	goto l
m:
	i = x
	b = t
	e = 0
B:
	o = 0
	if c == o {
		f = o
		goto e
	}
	if i < 0 {
		f = o
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= i {
		f = o
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V+i<<2)))
	f = W
e:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	switch X {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
		g = b
		d = e
	case 7:
		goto F
	}
a:
	I = i + 1
	if c == 0 {
		goto G
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	J = ah
H:
	if I < J {
		i = I
		b = g
		e = d
		goto B
	}
	K = d
	goto n
c:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	H = Fn16803(m, ae, j, n, h, l1, w, l6)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if H == 0 {
		g = j
		d = 1
		goto a
	}
	Fn16557(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	return H
D:
	if l4 != 1 {
		g = b
		d = e
		goto a
	}
	p = f
	j = b
	goto c
F:
	if l4 != 7 {
		g = b
		d = e
		goto a
	}
	p = f
	j = b
	goto c
E:
	if l4 == 2 {
		p = f
		j = b
		goto c
	}
	g = b
	d = e
	goto a
C:
	if l4 != 0 {
		g = b
		d = e
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = Fn16077(m, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if l5 != 1208 {
		g = b
		d = e
		goto a
	}
	if aa != 1208 {
		g = b
		d = e
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if ad == 12 {
		p = G
		j = 0
		goto c
	}
	g = b
	d = e
	goto a
G:
	J = -1
	goto H
u:
	return 0
x:
	A = 0
	goto y
z:
	N = 0
	goto A
}
func Fn18414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var au, e, av, aw, i, ax, c, ay, az, aA, j, aB, k, R, aC, aD int32
	var l, aE, f, n, S, T, aF, aG, o, aH, p, U, aI, aJ, q, aK int32
	var r, d, aL, aM, s, aN, t, u, v, aO, V, aP, w, g, W, X int32
	var Y, x, Z, aa, y, z, ab, ac, A, B, ad, C, D, ae, E, F int32
	var af, ag, ah, ai, aj, ak, al, am, aQ, G, an, ao, H, ap, I, J int32
	var aq, K, L, ar, N, O, as, at, P, h, aR, aS, aT, aU, aV, aW int32
	var aX, aY, b, aZ, a0, Q int32
	_ = aZ
	au = m.G0
	e = au - 16
	m.G0 = e
	if l3 != 0 {
		goto i
	}
	c = Fn17066(m, l0, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	if l2 == 0 {
		goto k
	}
	if l4&1 == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if R != 0 {
		f = R
		n = 8411301
		goto c
	}
	Fn14959(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn14960(m, 8974891, 140, 8435601)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 57, 221, l, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b = l
b:
	aZ = Fn14230(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Q = b
d:
	m.G0 = e + 16
	return Q
i:
	Fn14959(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14960(m, 8974891, 713, 8855045)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 524550, i, i)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		Q = i
		goto d
	}
a:
	return 0
j:
	Q = 0
	goto d
k:
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8974891, 126, 8435601)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 786690, j, j)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b = j
	goto b
c:
	S = 0
	if l4&3 == S {
		p = S
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if T != 0 {
		p = T
		goto e
	}
	Fn14959(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn14960(m, 8974891, 147, 8435601)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 220, o, o)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b = o
	goto b
m:
	f = k
	n = l4 << 29 >> 31 & 8517493
	goto c
l:
	k = 0
	if l4&2 == k {
		goto m
	}
	f = k
	n = 8411316
	goto c
e:
	if l4&4 == 0 {
		r = 0
		goto f
	}
	U = l2 + 8
	if U != 0 {
		r = U
		goto f
	}
	Fn14959(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14960(m, 8974891, 154, 8435601)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 57, 226, q, q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b = q
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		goto n
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = u - 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aO&4 != 0 {
		goto o
	}
	if u == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(aQ+v<<2)))
	an = 0
	ao = 16
	H = int32(uint32(G) >> (uint(ao) % 32))
	if H != 0 {
		goto q
	}
	ap = an
r:
	if H != 0 {
		goto s
	}
	I = G
t:
	J = int32(uint32(I) >> 8)
	if J != 0 {
		goto u
	}
	aq = 0
v:
	if J != 0 {
		goto w
	}
	K = I
x:
	L = int32(uint32(K) >> 4)
	if L != 0 {
		goto y
	}
	ar = 0
z:
	if L != 0 {
		goto A
	}
	N = K
B:
	O = int32(uint32(N) >> 2)
	if O != 0 {
		goto C
	}
	as = 0
D:
	if O != 0 {
		goto E
	}
	at = N
F:
	P = v<<5 | base.B2i32(G != an) | ap | aq | ar | as + base.B2i32(1 < uint32(at))
g:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	h = 0
	aR = Fn14268(m, c, 9343581, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR <= 0 {
		b = h
		goto b
	}
	if f != 0 {
		goto G
	}
H:
	if p != 0 {
		goto I
	}
J:
	if r != 0 {
		goto K
	}
h:
	b = 1
	goto b
n:
	Fn14959(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn14960(m, 8974891, 161, 8435601)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 57, 158, s, s)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	b = s
	goto b
o:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < V {
		goto L
	}
	al = t
M:
	if u != 0 {
		goto N
	}
	am = 0
O:
	P = am
	goto g
L:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	w = aP
	g = v
	W = t
	X = V
	Y = t
P:
	if g != 0 {
		goto Q
	}
	x = -1
R:
	Z = 0
	aa = 16
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	z = int32(uint32(y) >> (uint(aa) % 32))
	if z != 0 {
		goto S
	}
	ab = Z
T:
	ac = 0
	if z != 0 {
		goto U
	}
	A = y
V:
	B = int32(uint32(A) >> 8)
	if B != 0 {
		goto W
	}
	ad = ac
X:
	if B != 0 {
		goto Y
	}
	C = A
Z:
	D = int32(uint32(C) >> 4)
	if D != 0 {
		goto aa
	}
	ae = 0
ab:
	if D != 0 {
		goto ac
	}
	E = C
ad:
	F = int32(uint32(E) >> 2)
	if F != 0 {
		goto ae
	}
	af = 0
af:
	if F != 0 {
		goto ag
	}
	ag = E
ah:
	if g != 0 {
		goto ai
	}
	ah = ab | base.B2i32(y != ac) | ad | ae | af + base.B2i32(1 < uint32(ag))
aj:
	ai = (x^-1)&32 + W + ah
	aj = 1
	ak = X - aj
	if ak != 0 {
		w = w + 4
		g = g - aj
		W = ai
		X = ak
		Y = x
		goto P
	}
	al = ai
	goto M
Q:
	x = Y
	goto R
S:
	ab = aa
	goto T
U:
	A = z
	goto V
W:
	ad = 8
	goto X
Y:
	C = B
	goto Z
aa:
	ae = 4
	goto ab
ac:
	E = D
	goto ad
ae:
	af = 2
	goto af
ag:
	ag = F
	goto ah
ai:
	ah = Z
	goto aj
N:
	am = al
	goto O
p:
	P = 0
	goto g
q:
	ap = ao
	goto r
s:
	I = H
	goto t
u:
	aq = 8
	goto v
w:
	K = J
	goto x
y:
	ar = 4
	goto z
A:
	N = L
	goto B
C:
	as = 2
	goto D
E:
	at = O
	goto F
G:
	aT = Fn15132(m, c, 9156766, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = h
		goto b
	}
	goto H
I:
	aV = Fn15132(m, c, 9297334, p)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		b = h
		goto b
	}
	goto J
K:
	aX = Fn15134(m, c, r)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		b = h
		goto b
	}
	goto h
	goto h
}
func Fn18937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, y, z, A, b, B, q, g, C, r, s, D, E, h, F, t int32
	var G, H, e, I, J, K, c, L, N, O, u, v, P, w, Q, R int32
	var S, T, i, U, V, j, W, X, k, Y, Z, l, aa, ab, f, n int32
	var o, ac, ad, ae, x int32
	var p int64
	d = 0
	if l0 == d {
		f = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if y != 0 {
		f = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if z == 0 {
		goto f
	}
g:
	b = Fn15855(m, l0, 128, 8980122, 1720)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		f = d
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == q {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C != 0 {
		goto h
	}
	s = l1 & -2
i:
	switch s&3 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto e
	default:
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if U == 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if W == 0 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if Y == 0 {
		goto p
	}
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aa == 0 {
		goto r
	}
s:
	f = b
b:
	x = f
t:
	return x
e:
	Fn15841(m, b, 8980122, 1756)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = 0
	goto t
d:
	Fn15841(m, o, 8980122, 1587)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15841(m, n, 8980122, 1588)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A != 0 {
		f = d
		goto b
	}
	goto g
a:
	return 0
u:
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 56
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + T<<9
	goto c
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	e = Fn15855(m, g, H, 8980122, 1743)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c = Fn15838(m, K, 8980122, 1744)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		n = c
		o = e
		goto d
	}
	if c == 0 {
		n = c
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 56
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+40))
	u = O << 9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + u
	v = c + u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if w != 0 {
		goto v
	}
w:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if R == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 32
	goto c
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	h = Fn15855(m, g, E, 8980122, 1739)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h != 0 {
		goto u
	}
	t = 0
	n = t
	o = t
	goto d
h:
	if l1&1 != 0 {
		goto x
	}
	r = l1
y:
	s = r
	goto i
x:
	r = l1 & -3
	goto y
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	base.MemoryCopy(m, c, Q, w)
	goto w
l:
	V = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = V + 1
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = X + 1
	goto o
p:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = Z + 1
	goto q
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = ab + 1
	goto s
}
func Fn19233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, u, b, q, l, i, f, g, h, v, w, x, y, z, A, B int32
	var C, D, p, E, F, G, c, d, e, r, s, H, I, n, t, J int32
	var K, L, N, O, P, j int32
	var k int64
	o = 0
	u = m.G0
	b = u - 352
	m.G0 = b
	if l0 == o {
		goto h
	}
	if l1 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto d
	}
	l = l1
	i = q
	f = o
	g = o
	h = o
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch v - 100 {
	case 0:
		goto j
	default:
		c = f
		d = g
		e = h
	case 10:
		goto k
	case 12:
		goto l
	}
a:
	r = l + 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		l = r
		i = s
		f = c
		g = d
		h = e
		goto i
	}
	if c == 0 {
		goto f
	}
	H = Fn15912(m, c, l0+20)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H != 0 {
		goto f
	}
	j = 0
c:
	m.G0 = b + 352
	return j
h:
	j = 0
	goto c
d:
	j = 1
	goto c
e:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn14960(m, 8966238, p, 8612351)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	j = 0
	goto c
l:
	D = Fn27948(m, 8549525, i+1)
	a = m.M
	if D != 0 {
		c = f
		d = g
		e = h
		goto a
	}
	if g == 0 {
		c = f
		d = l
		e = h
		goto a
	}
	p = 226
	goto e
k:
	C = Fn27948(m, 8808750, i+1)
	a = m.M
	if C != 0 {
		c = f
		d = g
		e = h
		goto a
	}
	if f == 0 {
		c = l
		d = g
		e = h
		goto a
	}
	p = 215
	goto e
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if w != 105 {
		c = f
		d = g
		e = h
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if x != 103 {
		c = f
		d = g
		e = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if y != 101 {
		c = f
		d = g
		e = h
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if z != 115 {
		c = f
		d = g
		e = h
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if A != 116 {
		c = f
		d = g
		e = h
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if B != 0 {
		c = f
		d = g
		e = h
		goto a
	}
	if h == 0 {
		c = f
		d = g
		e = l
		goto a
	}
	p = 186
	goto e
b:
	return 0
f:
	if e == 0 {
		goto d
	}
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+336)) = uint16(n)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b + 288
	t = b + 16
	base.MemoryFill(m, t, n, int32(256))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	J = Fn15924(m, e, b+284, 50)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		j = n
		goto c
	}
	if d != 0 {
		goto m
	}
g:
	O = Fn19251(m, l0, b+288, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto d
	}
	j = n
	goto c
m:
	L = Fn15924(m, d, b+12, 256)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		j = n
		goto c
	}
	goto g
	goto g
}
func Fn19433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var e, i, j, f, k, a, b, g, d, l, n, o, h, p int32
	e = 18
	if l2 <= 1093 {
		goto d
	}
	switch l2 - 1094 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	default:
	case 49:
		goto k
	}
c:
	Fn14959(m)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn14960(m, 8979550, 271, 9199576)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	h = 0
	Fn14961(m, 4, 116, h, h)
	c = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	return 0
a:
	g = l4 + a
	d = Fn15838(m, g, 8979550, 275)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if d == 0 {
		goto l
	}
	if a != 0 {
		goto m
	}
n:
	if l4 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(c, uint32(l1))) = g
	*(*int32)(unsafe.Add(c, uint32(l0))) = d
	return 1
q:
	a = e
	b = 23713792
	goto a
j:
	a = 19
	b = 23714176
	goto a
i:
	a = 19
	b = 23714144
	goto a
h:
	a = 19
	b = 23714112
	goto a
g:
	a = 19
	b = 23714080
	goto a
f:
	a = 19
	b = 23714048
	goto a
e:
	a = 19
	b = 23714016
	goto a
r:
	a = 19
	b = 23713984
	goto a
s:
	a = 19
	b = 23713952
	goto a
t:
	a = 19
	b = 23713920
	goto a
u:
	a = 19
	b = 23713888
	goto a
v:
	a = 15
	b = 23713858
	goto a
k:
	a = e
	b = 23713840
	goto a
w:
	a = 15
	b = 23713810
	goto a
x:
	Fn14959(m)
	c = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	Fn14960(m, 8979550, 265, 9199576)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	f = 0
	Fn14961(m, 4, 117, f, f)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return 0
d:
	if l2 <= 116 {
		goto y
	}
	switch l2 - 672 {
	case 0:
		goto t
	case 1:
		goto s
	case 2:
		goto r
	case 3:
		goto u
	default:
	}
	if l2 == 117 {
		goto w
	}
	if l2 == 257 {
		a = e
		b = 23713760
		goto a
	}
	goto c
y:
	switch l2 {
	case 0:
		goto x
	case 1, 2, 3:
		goto c
	case 4:
		goto q
	default:
	}
	if l2 == 64 {
		goto v
	}
	if l2 != 95 {
		goto c
	}
	a = 14
	b = 23713736
	goto a
b:
	return 0
l:
	return 0
m:
	base.MemoryCopy(m, d, b, a)
	goto n
o:
	base.MemoryCopy(m, d+a, l3, l4)
	goto p
}
func Fn19461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, E, l, k, F, G, b, H, I, J, K, e, L, N, O int32
	var P, Q, n, o, R, S, p, T, U, V, W, X, Y, q, Z, r int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, s, f, t, u, v, g int32
	var w, x, ak, al, am, an, ao, ap, y, h, z, A, B, i, C, D int32
	var aq, ar, as, j int32
	_, _ = al, ar
	d = m.G0
	c = d + -64
	m.G0 = c
	if l2 == 0 {
		goto e
	}
	l = l2
f:
	k = 1
	if l1 == 0 {
		j = k
		goto c
	}
	F = Fn27955(m, l1)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15034(m, G, l1, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	e = Fn19435(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	if b == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = 1
	o = int32(uint32(Q)>>(uint(n)%32)) & n
j:
	if o != 0 {
		goto k
	}
	U = Fn19462(m, l0, l1, 0, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	if 50 <= uint32(F) {
		goto l
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if q&2 == 0 {
		goto m
	}
	if q&4 == 0 {
		goto n
	}
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15016(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15012(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	y = l0 + 32
	h = 0
p:
	z = y + h
	A = l1 + h
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(B)
	i = h + 1
	if 49 != i {
		h = i
		goto p
	}
	C = y + i
	D = l1 + i
r:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aq)
	ar = Fn27955(m, D)
	a = m.M
	j = k
c:
	m.G0 = c - -64
	return j
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = E
	goto f
b:
	Fn15012(m, b)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		j = 0
		goto c
	}
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8983269, 396, 8885004)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn14961(m, 57, 122, 8931784, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
h:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8983269, 402, 8885004)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	Fn14961(m, 57, 174, 8559855, d+-48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
i:
	o = 0
	goto j
k:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8983269, 413, 8885004)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 57, 183, p, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
l:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8983269, 435, 8885004)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	Fn14961(m, 57, 122, 8735992, d+-32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if Z == 0 {
		goto d
	}
	r = l0 + 32
	aa = Fn15101(m, b, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8983269, 442, 8885004)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	Fn14961(m, 57, 174, 8569395, d+-16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
d:
	Fn15012(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = k
	goto c
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ag == 0 {
		goto s
	}
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn15012(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = b
	s = l0 + 96
	f = 0
u:
	t = s + f
	u = l1 + f
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(v)
	g = f + 1
	if 49 != g {
		f = g
		goto u
	}
	w = s + g
	x = l1 + g
w:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ak)
	al = Fn27955(m, x)
	a = m.M
	goto o
s:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah + 1
	goto t
v:
	w = t
	x = u
	goto w
q:
	C = z
	D = A
	goto r
}
func Fn19855(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, i, f, j, g, k, l, n, h, o, p, q, c, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z int32
	_, _, _, _ = C, E, U, W
	if l1 != 0 {
		goto h
	}
i:
	return
h:
	b = l1
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f != 0 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn19858(m, l0, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h != 0 {
		goto q
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn20319(m, l0, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c != 0 {
		goto s
	}
t:
	if l0 == 0 {
		goto d
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(I) <= uint32(b) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(J) <= uint32(b) {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(L) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
c:
	if d != 0 {
		b = d
		goto j
	}
	goto i
k:
	Fn19857(m, l0, e)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto l
	}
a:
	return
m:
	Fn20066(m, l0, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto n
o:
	Fn20320(m, l0, g, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto p
q:
	Fn20412(m, l0, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto r
d:
	Q = *(*int32)(unsafe.Add(a, _consts[75]))
	if Q != 0 {
		goto v
	}
w:
	Y = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[Y].(func(*base.Module, int32))(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
s:
	if l0 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(r) <= uint32(c) {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(s) <= uint32(c) {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(u) {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	goto b
f:
	y = *(*int32)(unsafe.Add(a, _consts[75]))
	if y != 0 {
		goto y
	}
z:
	G = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto t
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if w == 0 {
		goto f
	}
	Fn19856(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
x:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto b
y:
	z = *(*int32)(unsafe.Add(a, _consts[77]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = 25702016
	D = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = D - A
	E = 25702052
	F = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = F - 1
	goto z
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if O == 0 {
		goto d
	}
	Fn19856(m, l0, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
u:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto c
v:
	R = *(*int32)(unsafe.Add(a, _consts[77]))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 25702016
	V = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = V - S
	W = 25702052
	X = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = X - 1
	goto w
}
func Fn20167(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, F, c, a, G, H, I, J, K, L, N, O, x, d, y, z int32
	var A, B, e, P, Q, R, C, D, E int32
	f = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	g = f & 255
	if 0 <= f {
		c = g
		a = l1
	} else {
		h = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
		i = g<<7&16256 | h&127
		if 0 <= h {
			c = i
			a = l1 + 1
		} else {
			j = int32(*(*int8)(unsafe.Add(b, uint32(l1)+2)))
			k = j&127 | i<<7
			if 0 <= j {
				c = k
				a = l1 + 2
			} else {
				l = int32(*(*int8)(unsafe.Add(b, uint32(l1)+3)))
				n = l&127 | k<<7
				if 0 <= l {
					c = n
					a = l1 + 3
				} else {
					o = int32(*(*int8)(unsafe.Add(b, uint32(l1)+4)))
					p = o&127 | n<<7
					if 0 <= o {
						c = p
						a = l1 + 4
					} else {
						q = int32(*(*int8)(unsafe.Add(b, uint32(l1)+5)))
						r = q&127 | p<<7
						if 0 <= q {
							c = r
							a = l1 + 5
						} else {
							s = int32(*(*int8)(unsafe.Add(b, uint32(l1)+6)))
							t = s&127 | r<<7
							if 0 <= s {
								c = t
								a = l1 + 6
							} else {
								u = int32(*(*int8)(unsafe.Add(b, uint32(l1)+7)))
								v = 7
								w = u&127 | t<<(uint(v)%32)
								if 0 <= u {
									c = w
									a = l1 + v
								} else {
									F = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
									c = F&127 | w<<7
									a = l1 + 8
								}
							}
						}
					}
				}
			}
		}
	}
	G = int32(*(*int8)(unsafe.Add(b, uint32(a)+1)))
	if 0 <= G {
		d = a + 2
	} else {
		H = int32(*(*int8)(unsafe.Add(b, uint32(a)+2)))
		if 0 <= H {
			d = a + 3
		} else {
			I = int32(*(*int8)(unsafe.Add(b, uint32(a)+3)))
			if 0 <= I {
				d = a + 4
			} else {
				J = int32(*(*int8)(unsafe.Add(b, uint32(a)+4)))
				if 0 <= J {
					d = a + 5
				} else {
					K = int32(*(*int8)(unsafe.Add(b, uint32(a)+5)))
					if 0 <= K {
						d = a + 6
					} else {
						L = int32(*(*int8)(unsafe.Add(b, uint32(a)+6)))
						if 0 <= L {
							d = a + 7
						} else {
							N = int32(*(*int8)(unsafe.Add(b, uint32(a)+7)))
							if 0 <= N {
								d = a + 8
							} else {
								O = int32(*(*int8)(unsafe.Add(b, uint32(a)+8)))
								if O < 0 {
									x = 10
								} else {
									x = 9
								}
								d = a + x
							}
						}
					}
				}
			}
		}
	}
	y = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+14)))
	if uint32(c) <= uint32(y) {
		z = 4
		A = c - l1 + d
		if uint32(A) <= uint32(z) {
			B = z
		} else {
			B = A
		}
		E = B
	} else {
		e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
		P = *(*int32)(unsafe.Add(b, uint32(l0)+52))
		Q = *(*int32)(unsafe.Add(b, uint32(P)+40))
		R = base.I32_rem_u_s(c-e, Q-4)
		C = e + R
		if uint32(y) < uint32(C) {
			D = e
		} else {
			D = C
		}
		E = d - l1 + D + 4
	}
	return E & 65535
}
func Fn20203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, f, j, k, b, l, c, n, g, o, p, h, d, q, r int32
	var s, t, u, v, x, w int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	i = base.I32_extend8_s(e)
	if 0 <= i {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(e)
		return 1
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if 0 <= f {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(f)&255 | base.I64_extend_i32_u(i)&127<<7
		return 2
	}
	j = f & 255
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	b = (k&127 | e<<14) & 2080895
	if 0 <= k {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(b | j<<7&16256)
		return 3
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	c = (l&127 | j<<14) & 2080895
	if 0 <= l {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(c | b<<7)
		return 4
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	g = n | b<<14
	o = base.I32_extend8_s(n)
	if 0 <= o {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(g|c<<7) | base.I64_extend_i32_u(int32(uint32(b)>>18))<<32
		return 5
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+5)))
	h = p&255 | c<<14
	d = c | b<<7
	if 0 <= p {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(h|g<<7&266354560) | base.I64_extend_i32_u(int32(uint32(d)>>18))<<32
		return 6
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+6)))
	r = q&255 | g<<14
	if 0 <= q {
		s = 7
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(r&-266354561|h<<(uint(s)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(d)>>11))<<32
		return s
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(l0)+7)))
	u = t&255 | h<<14
	v = r & 2080895
	if 0 <= t {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(u&-266354561|v<<7) | base.I64_extend_i32_u(int32(uint32(d)>>4))<<32
		return 8
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	w = 15
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(u<<8&532709120|(x|v<<(uint(w)%32))) | base.I64_extend_i32_u(int32(uint32(o)>>3)&w|d<<4)<<32
	return 9
}
func Fn20276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, O, e, t, u, j, P, v, c, b, Q, R, S, w, T, x int32
	var y, z, U, V, A, B, W, C, d, D, E, f, k, l, n, X int32
	var F, G, H, Y, I, Z, aa, g, h, J, o, ab, p, ac, K, ad int32
	var ae, af, ag, ah, ai, aj, L, q, ak, N, al, am, i int32
	var an, ao, r int64
	s = 0
	O = m.G0
	e = O - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= s {
		goto c
	}
	u = t
	j = s
e:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = P + j
	c = *(*int32)(unsafe.Add(a, uint32(v+48)))
	if c != 0 {
		goto f
	}
g:
	C = u - 1
	if C != 0 {
		u = C
		j = j + 56
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d < 2 {
		goto c
	}
	D = 2
	E = 4
	f = d
	k = d<<1 - D
	l = d<<(uint(D)%32) - E
	n = d<<3 - E
h:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = base.I32_div_s(X, int32(2))
	if F < f {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = Y + n
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	aa = *(*int32)(unsafe.Add(a, uint32(I-4)))
	g = Z
	h = aa
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = J + h*56
	ab = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if ab == 0 {
		q = g
		goto d
	}
	p = J + g*56
	ac = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ac == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(o)+32))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+20))
	af = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(K)+40))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, K, e+12, ad, ae, af, ag)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai <= 0 {
		goto l
	}
	L = g
m:
	q = L
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(ak+l))) = q
	N = 2
	if uint32(N) < uint32(f) {
		f = f - 1
		k = k - N
		l = l - 4
		n = n - 8
		goto h
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+23)))
	i = am
b:
	m.G0 = e + 16
	return i
f:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = Fn20276(m, b, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if w != 0 {
		i = w
		goto b
	}
	an = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x != 0 {
		goto n
	}
	y = b - -64
	z = Fn20334(m, R, y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	if z != 0 {
		i = z
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	A = V
	r = 0
o:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an + r
	B = Fn20335(m, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if B != 0 {
		i = B
		goto b
	}
	goto g
a:
	return 0
n:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+72))
	A = x
	r = ao
	goto o
i:
	G = 1
	H = k - F<<(uint(G)%32)
	g = H + G
	h = H
	goto j
k:
	q = h
	goto d
l:
	L = h
	goto m
}
func Fn20298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, c, I, J, s, K, L, t, N, k, u, O, l, v, n, P int32
	var d, f, g, w, Q, x, R, h, b, S, T, U, y, z, V, W int32
	var A, X, B, o, C, Y, D, E, p, Z, aa, q, F, r, e, ab int32
	var i, ac, ad, ae, G, j int32
	H = m.G0
	c = H - 16
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	t = Fn20297(m, s, K, l1, 0, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t != 0 {
		j = t
		goto b
	}
	k = I + J
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(u+O)))
	v = 8
	n = *(*int32)(unsafe.Add(a, uint32(s)+52))
	P = *(*int32)(unsafe.Add(a, uint32(n)+40))
	d = int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(v)%32)) ^ base.I32_rotr(l, v)
	f = u
	g = P - 4
d:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+220))
	x = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, d, c+12, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x != 0 {
		j = x
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = *(*int32)(unsafe.Add(a, uint32(h)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if S == d {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	if d == 1 {
		goto f
	}
	y = 0
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(y)
	z = h
h:
	V = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if V == 1 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 82563
	*(*int32)(unsafe.Add(a, uint32(c))) = 8645452
	A = 11
	Fn19851(m, A, 9005116, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = A
	F = d
	r = g
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if ab&32 != 0 {
		goto l
	}
	Fn19910(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	if q != 0 {
		j = q
		goto b
	}
	G = f + r
	if G < k {
		d = F
		f = G
		g = r
		goto d
	}
	j = 0
b:
	m.G0 = c + 16
	return j
a:
	return 0
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z = T
	goto h
f:
	y = 100
	goto g
m:
	if uint32(f+g) < uint32(k) {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D = Y
	E = d
	p = k - f
o:
	Z = Fn20297(m, b, D+4, l1, f, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = Z
	F = E
	r = p
	goto k
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if W == 0 {
		goto m
	}
	goto j
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 8
	D = B
	E = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(C)%32)) ^ base.I32_rotr(o, C)
	p = g
	goto o
l:
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+144))
	*(*int32)(unsafe.Add(a, uint32(i)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+128))
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = ad - 1
	goto c
}
func Fn20411(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, k, e, g, c, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, h, D, E, b, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, i, Y, Z int32
	var j, aa int32
	_, _, _, _ = x, z, R, T
	f = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == f {
		goto d
	}
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if 0 < k {
		goto i
	}
	b = d
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(F) <= uint32(b) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(G) <= uint32(b) {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(I) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if X != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if i == 0 {
		goto f
	}
	Fn20066(m, l0, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if Z != 0 {
		goto d
	}
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+34)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if aa != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 0
d:
	return
i:
	e = d
	g = f
l:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto c
	}
	if l0 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(l) <= uint32(c) {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(n) <= uint32(c) {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(p) {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
c:
	h = g + 1
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if h < D {
		e = e + 12
		g = h
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = E
	goto j
g:
	t = *(*int32)(unsafe.Add(a, _consts[75]))
	if t != 0 {
		goto n
	}
o:
	B = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if r == 0 {
		goto g
	}
	Fn19856(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto c
a:
	return
n:
	u = *(*int32)(unsafe.Add(a, _consts[77]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25702016
	y = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = y - v
	z = 25702052
	A = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = A - 1
	goto o
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if K != 0 {
		goto p
	}
	if b == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[75]))
	if N != 0 {
		goto q
	}
r:
	V = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[V].(func(*base.Module, int32))(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
p:
	Fn19856(m, l0, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
q:
	O = *(*int32)(unsafe.Add(a, _consts[77]))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 25702016
	S = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = S - P
	T = 25702052
	U = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = U - 1
	goto r
}
func Fn20473(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, f, b, e, o, g, h, j, p, q, r, k, s, t, u int32
	var v, i, w, x, y, z, l, A, B, c, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T int32
	_, _ = O, Q
	n = m.G0
	d = n - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto c
	}
	if l2 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Fn19917(m, l0, 8569604, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = d + 32
	return
j:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = Fn20513(m, b, x, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l != 0 {
		goto k
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto b
	}
	if b == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(C) <= uint32(c) {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(D) <= uint32(c) {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(F) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	Fn19917(m, l0, 8569623, d+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
n:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u == 0 {
		goto g
	}
	i = 8796223
	goto d
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = l2
o:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 0
p:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+o))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g+f))))
	if h == j {
		goto q
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[80]))))
	if q != r {
		goto r
	}
s:
	g = g + 1
	goto p
r:
	k = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if k != 0 {
		e = k
		goto o
	}
	goto i
q:
	if h != 0 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto n
	}
	i = 8796298
	goto d
a:
	return
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if v != 0 {
		goto j
	}
	i = 8664673
	goto d
k:
	A = Fn20513(m, b, l, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = A
	goto l
e:
	J = *(*int32)(unsafe.Add(a, _consts[75]))
	if J != 0 {
		goto t
	}
u:
	S = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[S].(func(*base.Module, int32))(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if H == 0 {
		goto e
	}
	Fn19856(m, b, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto b
t:
	K = *(*int32)(unsafe.Add(a, _consts[77]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 25702016
	P = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = P - L
	Q = 25702052
	R = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, _consts[79])) = R - 1
	goto u
}
func Fn20569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, F, h, G, H, t, f, I, u, v, j, J, K, L, w, k int32
	var x, i, l, N, y, z, O, P, e, Q, n, R, S, o, A, T int32
	var U, V, W, d, p, X, q, Y, B, C, Z, aa, ab, ac, D, ad int32
	var c int32
	var ae, af, ag, E, ah, ai, r, g int64
	var s float64
	_ = V
	b = 0
	F = m.G0
	h = F - 16
	m.G0 = h
	if l0 == b {
		c = b
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if G&8 != 0 {
		D = l0
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch H - 157 {
	case 0:
		goto j
	default:
		c = b
	case 16:
		goto k
	case 17:
		B = l0
		goto f
	}
a:
	m.G0 = h + 16
	return c
e:
	ad = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	c = 1
	goto a
f:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aa = Fn20569(m, Z, h+12, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		c = b
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0 - ac
	c = 1
	goto a
j:
	if l2 == 0 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		c = b
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+34)))
	if K&128 != 0 {
		c = b
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+220))
	w = 1
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+32)))
	if 31 < k {
		goto l
	}
	x = w << (uint(k-w) % 32)
m:
	*(*int32)(unsafe.Add(a, uint32(j)+220)) = L | x
	i = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	if l == i {
		d = i
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+100))
	y = N + k*40
	z = y - 24
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if O&1 != 0 {
		d = i
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	e = Fn19932(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if e == 0 {
		d = i
		goto d
	}
	n = y - 40
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if R&144 != 0 {
		goto n
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	ae = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	A = o & -4097
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(A)
	if o&18 == 0 {
		goto g
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if T&32 != 0 {
		goto g
	}
	U = A | 16384
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(U)
	V = Fn19993(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
g:
	d = e
d:
	if d == 0 {
		c = b
		goto a
	}
	ag = int64(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if int64(1)<<(uint(ag)%64)&1347440720 == 0 {
		q = b
		goto h
	}
	E = 0
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if p&36 != 0 {
		goto p
	}
	if p&8 != 0 {
		goto q
	}
	if p&18 == 0 {
		r = E
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X == 0 {
		r = E
		goto i
	}
	ai = Fn19868(m, d)
	a = m.M
	r = ai
i:
	g = r
c:
	if 2147483647 < uint64(g) {
		q = b
		goto h
	}
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(g)
	q = 1
h:
	Fn19980(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	c = q
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		c = b
		goto a
	}
	f = t
r:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if I&8 != 0 {
		D = f
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if u != 173 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v != 0 {
		f = v
		goto r
	}
	c = b
	goto a
s:
	if u != 174 {
		c = b
		goto a
	}
	B = f
	goto f
l:
	x = -2147483648
	goto m
b:
	return 0
n:
	Fn19922(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto o
p:
	ah = *(*int64)(unsafe.Add(a, uint32(d)))
	g = ah
	goto c
q:
	s = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(s, float64(-9.223372036854775e+18)) != 0 {
		goto t
	}
	if base.F64_gt(s, float64(9.223372036854775e+18)) != 0 {
		goto u
	}
	g = base.I64_trunc_sat_f64_s(s)
	goto c
t:
	g = int64(-9223372036854775807 - 1)
	goto c
u:
	g = 9223372036854775807
	goto c
}
func Fn20665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, s, t, u, v, w, e, x, f, y, z, A, g, B, C int32
	var D, E, h, F, G, i, H, I, j, k, l, J, K, L, N, n int32
	var O, P, o, p, Q, q, R, S, r, T, c int32
	_, _, _, _, _, _ = y, B, F, H, K, O
	b = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d&b != 0 {
		c = b
		goto a
	}
	if d&2 != 0 {
		goto g
	}
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch t - 43 {
	case 0, 1:
		goto i
	case 2, 3, 8, 9, 115, 129, 132, 134:
		c = b
		goto a
	default:
	case 6:
		goto j
	case 7:
		goto k
	case 10, 11, 12, 13, 14, 15:
		goto l
	case 125:
		goto m
	}
d:
	c = 0
a:
	return c
g:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if s != 0 {
		c = b
		goto a
	}
	goto h
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Q != 168 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if q == 0 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+43)))
	if R == 1 {
		c = b
		goto a
	}
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if S != 168 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if r == 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r)+43)))
	if T == 1 {
		c = b
		goto a
	}
	goto d
j:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto n
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if k == 0 {
		goto c
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if J != 0 {
		goto c
	}
	K = Fn20461(m, l0, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if N == 0 {
		goto c
	}
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(n)
	if l == n {
		goto c
	}
	O = Fn20461(m, l0, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
c:
	return 1
k:
	if d&4096 != 0 {
		c = b
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E <= 0 {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 0 {
		c = b
		goto a
	}
	F = Fn20461(m, l0, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	return 1
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		c = b
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if x != 0 {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = Fn20461(m, l0, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if A == 0 {
		c = b
		goto a
	}
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(g)
	if f == g {
		c = b
		goto a
	}
	B = Fn20461(m, l0, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	return 1
m:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if u != v {
		c = b
		goto a
	}
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(w)
	return 2
b:
	return 0
n:
	H = Fn20461(m, l0, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn20788(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, G, H, c, s, I, J, h, K, L, N, O, l, t, P, u int64
	var Q, b, R, d, n, S, T, v, g, U, V, W, X, i, f, w int32
	var o, j, x, y, p, e, z, A, B, C, D, E, F, Y, Z, k int32
	var aa, ab, ac int32
	var q float64
	_ = X
	r = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = Fn19983(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if n&36 != 0 {
		goto e
	}
	if n&8 != 0 {
		goto f
	}
	if n&18 == 0 {
		c = r
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == 0 {
		c = r
		goto a
	}
	T = m.G0
	v = 16
	g = T - v
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	X = Fn20042(m, U, g+8, V, W)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + v
	c = H
a:
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if s == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = base.I32_wrap_i64(c)
	if i <= f {
		l = s
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = (i - f) & 3
	if o != 0 {
		goto h
	}
	p = f
i:
	if uint32(f-i) <= 4294967292 {
		goto j
	}
k:
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	l = O
c:
	t = l + 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E == 0 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if uint64(t) <= uint64(base.I64_extend_i32_s(E)*(base.I64_extend_i32_u(F)&255+1)) {
		goto d
	}
	Y = F + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = *(*int64)(unsafe.Add(a, uint32(Z)))
	u = base.I64_extend_i32_u(base.B2i32(P != 0))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if aa&144 != 0 {
		goto l
	}
	ac = 4
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(k))) = u
d:
	return
b:
	return
e:
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	c = G
	goto a
f:
	q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(q, float64(-9.223372036854775e+18)) != 0 {
		goto m
	}
	if base.F64_gt(q, float64(9.223372036854775e+18)) != 0 {
		goto n
	}
	c = base.I64_trunc_sat_f64_s(q)
	goto a
m:
	c = int64(-9223372036854775807 - 1)
	goto a
n:
	c = 9223372036854775807
	goto a
g:
	l = 0
	goto c
h:
	j = w + f<<3
	x = o
o:
	I = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j))) = I + 1
	y = x - 1
	if y != 0 {
		j = j + 8
		x = y
		goto o
	}
	p = f + o
	goto i
j:
	e = w + p<<3
	z = i - p
p:
	J = *(*int64)(unsafe.Add(a, uint32(e)))
	h = 1
	*(*int64)(unsafe.Add(a, uint32(e))) = J + h
	A = e + 8
	K = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(A))) = K + h
	B = e + 16
	L = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(B))) = L + h
	C = e + 24
	N = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(C))) = N + h
	D = z - 4
	if D != 0 {
		e = e + 32
		z = D
		goto p
	}
	goto k
l:
	Fn19920(m, k, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	return
}
func Fn20970(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, f, o, p, z, A, B, C, D, b, h, k, E, F, q, G int32
	var H, I, c, g, r, s, J, K, L, N, O, d, i, l, P, Q int32
	var t, R, S, T, e, U, V, W, u, X, Y, j, Z, aa, v, w int32
	var x, ab int32
	var y, ac, ad int64
	n = 0
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	p = 514
	if o&p != p {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if z != 1 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = f
	h = A
e:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if k&2 == 0 {
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if E != 1 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = F
b:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	s = 514
	if r&s != s {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if J != 1 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = g
	i = K
h:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if l&2 == 0 {
		goto i
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if P != 1 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = Q
c:
	if h != 0 {
		goto k
	}
l:
	Fn19995(m, l0, i, e, 1, -1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
d:
	if o&1 != 0 {
		b = f
		h = n
		goto e
	}
	B = Fn19870(m, f, 1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l2)))
		b = D
		h = B
		goto e
	}
a:
	return
f:
	if k&16 != 0 {
		goto m
	}
	if k&1 != 0 {
		c = 0
		goto b
	}
	H = Fn19987(m, b, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k&1024 == 0 {
		c = q
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	c = G + q
	goto b
g:
	if r&1 != 0 {
		d = g
		i = n
		goto h
	}
	L = Fn19870(m, g, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = O
	i = L
	goto h
i:
	if l&16 != 0 {
		goto n
	}
	if l&1 != 0 {
		e = 0
		goto c
	}
	S = Fn19987(m, d, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
	goto c
n:
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l&1024 == 0 {
		e = t
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	e = R + t
	goto c
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = Fn19861(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto p
	}
q:
	Fn19997(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if U != 0 {
		goto o
	}
	goto l
r:
	ac = *(*int64)(unsafe.Add(a, uint32(u)+64))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(u)+56))
	*(*int64)(unsafe.Add(a, uint32(j))) = ad
	v = j + 16
	if c != 0 {
		goto s
	}
t:
	w = v + c
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	if i == x {
		goto j
	}
	if e == 0 {
		goto j
	}
	base.MemoryCopy(m, w+1, i, e)
j:
	Fn19995(m, l0, j, base.I32_wrap_i64(y), 0, 14029)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return
p:
	y = base.I64_extend_i32_s(c) + base.I64_extend_i32_s(e) + 17
	j = Fn19863(m, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if j != 0 {
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, v, h, c)
	goto t
}
func Fn21085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, j, k, f, l, b, n, c, o, g, p, q, h, d, r int32
	var s, t, u, v, w, y, x int32
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if 0 <= e {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(e) & 255
		return 1
	}
	i = 255
	j = e & i
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	f = k & i
	if 0 <= k {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(j<<7&16256 | f)
		return 2
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	b = (l&127 | j<<14) & 2080895
	if 0 <= l {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(b | f<<7&16256)
		return 3
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	c = (f<<14 | n&127) & 2080895
	if 0 <= n {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(c | b<<7)
		return 4
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	g = o | b<<14
	p = base.I32_extend8_s(o)
	if 0 <= p {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(g|c<<7) | base.I64_extend_i32_u(int32(uint32(b)>>18))<<32
		return 5
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+5)))
	h = q&255 | c<<14
	d = c | b<<7
	if 0 <= q {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(h|g<<7&266354560) | base.I64_extend_i32_u(int32(uint32(d)>>18))<<32
		return 6
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+6)))
	s = r&255 | g<<14
	if 0 <= r {
		t = 7
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(s&-266354561|h<<(uint(t)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(d)>>11))<<32
		return t
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+7)))
	v = u&255 | h<<14
	w = s & 2080895
	if 0 <= u {
		*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(v&-266354561|w<<7) | base.I64_extend_i32_u(int32(uint32(d)>>4))<<32
		return 8
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	x = 15
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(v<<8&532709120|(y|w<<(uint(x)%32))) | base.I64_extend_i32_u(int32(uint32(p)>>3)&x|d<<4)<<32
	return 9
}
func Fn21094(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, a2, b, V, W, X, k, Y, B, a3, a4, i, l, C, c, q int32
	var Z, r, a5, aa, ab, ac, ad, d, D, ae, af, ag, E, ah, n, ai int32
	var s, aj, F, ak, al, G, t, am, an, ao, ap, aq, ar, a6, as, e int32
	var a7, u, v, j, f, H, at, au, av, I, aw, o, ax, w, ay, J int32
	var az, aA, K, x, aB, aC, aD, aE, aF, aG, a8, aH, g, aI, aJ, a9 int32
	var ba, aK, L, bb, aL, N, aM, y, bc, z, bd, h, be, bf, bg, aN int32
	var aO, aP, O, aQ, bh, aR, P, bi, bj, bk, A, aS, Q, aT, aU, aV int32
	var bl, bm, R, S, T, aW, aX, bn, p int32
	var aY, aZ, bo, bp, bq, a0, a1 int64
	U = 0
	a2 = m.G0
	b = a2 - 16
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if W < X {
		goto j
	}
	k = X
k:
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	Y = base.I32_wrap_i64(aY)
	if k <= Y {
		y = U
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(V)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+68))
	i = Y
	l = U
	C = 0
	aZ = aY
l:
	c = i + B
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = base.I32_extend8_s(q)
	if base.B2i32(a4 != 1) == 0 {
		goto m
	}
	if 0 <= Z {
		u = q
		v = 1
		goto e
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	ac = ab & 255
	if 0 <= ab {
		goto n
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= ad {
		goto o
	}
	d = b + 8
	D = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= D {
		goto p
	}
	ae = 255
	af = D & ae
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	E = ag & ae
	if 0 <= ag {
		goto q
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	n = (ah&127 | af<<14) & 2080895
	if 0 <= ah {
		goto r
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	s = (E<<14 | ai&127) & 2080895
	if 0 <= ai {
		goto s
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	F = aj | n<<14
	ak = base.I32_extend8_s(aj)
	if 0 <= ak {
		goto t
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	G = al&255 | s<<14
	t = s | n<<7
	if 0 <= al {
		goto u
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	an = am&255 | F<<14
	if 0 <= am {
		goto v
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	aq = ap&255 | G<<14
	ar = an & 2080895
	if 0 <= ap {
		goto w
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	as = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(aq<<8&532709120|(a6|ar<<(uint(as)%32))) | base.I64_extend_i32_u(int32(uint32(ak)>>3)&as|t<<4)<<32
	e = 9
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = a7 & 2147483647
	v = e
e:
	j = i + v + int32(uint32(u)>>1)
f:
	if k <= j {
		y = l
		goto d
	}
	f = j + B
	H = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= H {
		goto x
	}
	at = 255
	au = H & at
	av = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	I = av & at
	if 0 <= av {
		goto y
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	o = (aw&127 | au<<14) & 2080895
	if 0 <= aw {
		goto z
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	w = (I<<14 | ax&127) & 2080895
	if 0 <= ax {
		goto A
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	J = ay | o<<14
	az = base.I32_extend8_s(ay)
	if 0 <= az {
		goto B
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	K = aA&255 | w<<14
	x = w | o<<7
	if 0 <= aA {
		goto C
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	aC = aB&255 | J<<14
	if 0 <= aB {
		goto D
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	aF = aE&255 | K<<14
	aG = aC & 2080895
	if 0 <= aE {
		goto E
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	aH = 15
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aF<<8&532709120|(a8|aG<<(uint(aH)%32))) | base.I64_extend_i32_u(int32(uint32(az)>>3)&aH|x<<4)<<32
	g = 9
b:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = bo + bp
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if l < aJ {
		goto F
	}
	a9 = Fn19861(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto g
	}
	if a9 == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	y = l
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = y
	bc = m.G0
	z = bc - 16
	m.G0 = z
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bd == 0 {
		goto I
	}
J:
	m.G0 = z + 16
	m.G0 = b + 16
	return
j:
	k = W
	goto k
K:
	y = aM
	goto d
m:
	if Z != 0 {
		j = i
		goto f
	}
	r = i + 1
	if k <= r {
		goto L
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(r+B))))
	if a5 != 0 {
		goto M
	}
	aa = i + 2
N:
	j = aa
	goto f
L:
	j = r
	goto f
M:
	aa = r
	goto N
n:
	u = q<<7&16256 | ac
	v = 2
	goto e
o:
	u = ac<<7&16256 | q<<14&2080768 | ad
	v = 3
	goto e
p:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(D) & 255
	e = 1
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(af<<7&16256 | E)
	e = 2
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(n | E<<7&16256)
	e = 3
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(s | n<<7)
	e = 4
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(F|s<<7) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	e = 5
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(G|F<<7&266354560) | base.I64_extend_i32_u(int32(uint32(t)>>18))<<32
	e = 6
	goto a
v:
	ao = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(an&-266354561|G<<(uint(ao)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(t)>>11))<<32
	e = ao
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(aq&-266354561|ar<<7) | base.I64_extend_i32_u(int32(uint32(t)>>4))<<32
	e = 8
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(H) & 255
	g = 1
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(au<<7&16256 | I)
	g = 2
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(o | I<<7&16256)
	g = 3
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(w | o<<7)
	g = 4
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(J|w<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
	g = 5
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(K|J<<7&266354560) | base.I64_extend_i32_u(int32(uint32(x)>>18))<<32
	g = 6
	goto b
D:
	aD = 7
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aC&-266354561|K<<(uint(aD)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(x)>>11))<<32
	g = aD
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aF&-266354561|aG<<7) | base.I64_extend_i32_u(int32(uint32(x)>>4))<<32
	g = 8
	goto b
F:
	aL = aI
	a0 = aZ
O:
	N = j + g
	a1 = base.I64_extend_i32_s(N)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = a1
	*(*uint32)(unsafe.Add(a, uint32(aL+C))) = uint32(a0)
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	aM = l + 1
	if N < k {
		i = N
		l = aM
		C = C + 4
		aZ = a1
		goto l
	}
	goto K
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = aK
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = L
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aL = L
	a0 = bq
	goto O
g:
	return
G:
	aK = aJ + 8
	L = Fn19865(m, aI, base.I64_extend_i32_s(aK)<<2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto g
	}
	if L != 0 {
		goto P
	}
	goto H
I:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+68))
	if bf == 1 {
		goto Q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	A = bk + h
	aS = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	Q = aS & 255
	if 0 <= aS {
		goto R
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	aU = aT & 255
	if 0 <= aT {
		goto S
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(A)+2)))
	if 0 <= aV {
		goto T
	}
	bl = Fn21085(m, A, z+8)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	R = bl
	S = bm & 2147483647
h:
	T = S
	aW = R + h
U:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = int32(uint32(T) >> (uint(aX) % 32))
	bn = T & aX
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(bn)
	p = aW
c:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_s(p)
	goto J
Q:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if aN < aP {
		goto V
	}
	O = aP
W:
	if O <= h {
		goto X
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+h))))
	if bh != 0 {
		goto Y
	}
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(aR)
	P = h + aR
	if O <= P {
		goto i
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(P+aQ))))
	if bi != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	p = h + 2
	goto c
V:
	O = aN
	goto W
X:
	p = h
	goto c
Y:
	p = h
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 0
	p = P
	goto c
R:
	T = Q
	aW = h + 1
	goto U
S:
	R = 2
	S = Q<<7&16256 | aU
	goto h
T:
	R = 3
	S = aU<<7&16256 | Q<<14&2080768 | aV
	goto h
}
func Fn21138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, x, c, e, d, i, q, j, y, r, z, A, B, k, C, D int32
	var s, t, E, F, G, H, I, J, K, b, L, N, O, P, l, Q int32
	var g, n, R, u, S, T, U int32
	var f, V, W, h, X, o, Y, v, w int64
	p = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	if l3 == p {
		goto b
	}
	e = l4 - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	if e == 0 {
		goto b
	}
	q = e + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(q) <= uint32(j) {
		goto g
	}
	if j != 0 {
		goto h
	}
	r = 64
i:
	f = base.I64_extend_i32_s(r)
j:
	if uint64(f) < uint64(base.I64_extend_i32_u(q)) {
		f = f << 1
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = Fn19861(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	k = Fn19865(m, z, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*uint32)(unsafe.Add(a, uint32(d)+28)) = uint32(f)
	D = *(*int32)(unsafe.Add(a, uint32(d)+24))
	s = D
	t = k
k:
	if e != 0 {
		goto l
	}
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E + e
b:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	H = Fn21091(m, F, G, c+12, c)
	a = m.M
	if H == 0 {
		goto d
	}
n:
	m.G0 = c + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = i
	t = y
	goto k
h:
	r = j
	goto i
a:
	return
l:
	base.MemoryCopy(m, s+t, l3+1, e)
	goto m
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if I != 0 {
		goto e
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int64)(unsafe.Add(a, uint32(b)+8))
	X = *(*int64)(unsafe.Add(a, uint32(b)))
	if h != X {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = Fn19861(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto f
	}
	if h == 0 {
		goto p
	}
	o = h << 1
q:
	l = Fn19865(m, N, o*24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g = l
	v = Y
r:
	n = 24
	*(*int64)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(v)*n))) = V
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g+R*n)+8)) = W
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w + 1
	u = g + base.I32_wrap_i64(w)*n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = K
e:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	U = Fn21091(m, S, T, c+12, c)
	a = m.M
	if U == 0 {
		goto d
	}
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto e
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = L
	v = h
	goto r
p:
	o = 64
	goto q
}
func Fn21296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, e, k, l, f, A, n, B, C, o, D, p, E, q, r, F int32
	var g, G, s, H, I, c, J, K, L, N, d, O, P, t, Q, R int32
	var S, T, U, V, u, W, X, Y, Z, aa, v, ab, ac, ad, ae, af int32
	var ag, w, ah, b int32
	var ai, h, aj, i, x, y, j int64
	z = m.G0
	e = z - 16
	m.G0 = e
	if 1 < uint32(l1) {
		b = 43
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k+l1<<2)+192))
	if l != 0 {
		goto g
	}
h:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(B)
i:
	b = 0
a:
	m.G0 = e + 16
	return b
j:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(C)
	o = k + l1<<4 + 224
	ai = *(*int64)(unsafe.Add(a, uint32(o)))
	if ai <= 0 {
		goto k
	}
	p = 1
l:
	if p == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 0
	r = q + l1<<4 + 224
	aj = *(*int64)(unsafe.Add(a, uint32(r)))
	if aj == h {
		j = h
		goto d
	}
	i = *(*int64)(unsafe.Add(a, uint32(q)+256))
	if i <= 0 {
		j = h
		goto d
	}
	F = Fn21693(m, l0)
	a = m.M
	x = Fn22134(m, F, r)
	a = m.M
	if x == i {
		goto n
	}
	y = i - x
o:
	j = y
d:
	if 0 <= j {
		goto e
	}
	g = 28
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if G&8 == 0 {
		b = g
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if s != 0 {
		goto p
	}
q:
	Fn21450(m, l0, 8437496, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	b = g
	goto a
g:
	f = l
r:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if A&3 == 1 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n != 0 {
		f = n
		goto r
	}
	goto h
e:
	c = f
s:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if J&2 == 0 {
		goto t
	}
u:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 0 {
		c = w
		goto s
	}
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ah)
	goto i
k:
	D = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = base.B2i32(0 < D)
	goto l
m:
	Fn21382(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto e
	}
b:
	return 0
n:
	y = -1
	goto o
p:
	H = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if H <= 0 {
		b = g
		goto a
	}
	goto q
t:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	d = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, c, l0, e+15)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if d != 0 {
		goto v
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if U == 0 {
		goto w
	}
	if l0 == 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aa&8 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if v != 0 {
		goto x
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if ad <= 0 {
		goto c
	}
	Fn21452(m, l0, c, 8402956, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	ag = af | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ag)
	goto u
v:
	if l0 == 0 {
		b = d
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if P&8 == 0 {
		b = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if t != 0 {
		goto y
	}
z:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S <= 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	Fn21452(m, l0, c, 8956563, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = d
	goto a
y:
	Q = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if Q <= 0 {
		b = d
		goto a
	}
	goto z
w:
	if l0 == 0 {
		b = d
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if V&8 == 0 {
		b = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if u != 0 {
		goto A
	}
B:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y <= 0 {
		b = d
		goto a
	}
	Fn21452(m, l0, c, 8479278, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	b = d
	goto a
A:
	W = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if W <= 0 {
		b = d
		goto a
	}
	goto B
x:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ab <= 0 {
		goto c
	}
	goto f
	goto f
}
func Fn21365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, b, Z, aa, e, w, ab, ac, x, ad, ae, af, y, f, ag, z int32
	var A, B, C, D, ah, g, ai, aj, ak, al, E, am, j, F, G, H int32
	var an, I, J, K, ao, ap, o, L, N, aq, p, q, O, ar, P, r int32
	var h, as, Q, s, at, R, au, S, T, U, av, aw, V, ax, ay, t int32
	var c, u, az, aA, v, aB, aC, W, d, k, aD, aE, X, aF, aG, aH int32
	var aI, aJ, l, i, aK, aL, n int32
	Y = m.G0
	b = Y - 128
	m.G0 = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if Z&1 != 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	x = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, w, l1, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if x != 0 {
		n = x
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ae != 1 {
		n = 0
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	switch af {
	case 0:
		goto i
	case 1:
		goto f
	default:
	}
j:
	Fn21905(m, e+4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 0
	i = base.B2i32(aJ == 2)
d:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(i)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	aL = aK&254 | i
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(aL)
	n = l
c:
	m.G0 = b + 128
	return n
h:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aa)
	n = 0
	goto c
a:
	return 0
l:
	l = v
	i = 0
	goto d
f:
	c = e + 4
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	goto j
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if z != 0 {
		g = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if A != 0 {
		g = A
		goto b
	}
	if ag == 1 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if C != 0 {
		g = C
		goto b
	}
	D = 12
p:
	ah = *(*int32)(unsafe.Add(a, uint32(D+f)))
	g = ah
b:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+22)))
	if ai&1 != 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = Fn21316(m, al, l1, b+27, b+28)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if E != 0 {
		l = E
		i = 0
		goto d
	}
	j = l1 + 780
	F = 60
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+62)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[81]))))
	J = I & F
	K = *(*int32)(unsafe.Add(a, uint32(H+J<<2)))
	if K == G {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	o = J
	L = K
	N = G
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+ao))))
	if aq == F {
		r = L
		goto g
	}
	p = 0
	q = (o + 1) & I
	O = *(*int32)(unsafe.Add(a, uint32(H+q<<2)))
	if O == p {
		r = p
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q+ap))))
	P = N + 1
	if uint32(P&255) <= uint32(ar) {
		o = q
		L = O
		N = P
		goto s
	}
	r = p
g:
	h = r
t:
	if h != 0 {
		goto u
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	S = b + 74
	T = au
	U = b + 28
v:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+122)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	if T&1 != 0 {
		goto w
	}
	V = 9177647
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	ax = Fn22104(m, y+4, 9350134, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	t = ax
y:
	if t != 0 {
		l = t
		i = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto f
o:
	B = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if B != 0 {
		g = B
		goto b
	}
	D = 20
	goto p
q:
	aj = Fn22102(m, y+4, 9350435, 15)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = aj
	goto y
r:
	h = 0
	goto t
u:
	as = m.G0
	Q = 16
	s = as - Q
	m.G0 = s
	at = Fn22109(m, 1, h, s+12)
	a = m.M
	m.G0 = s + Q
	R = base.B2i32(0 < at) ^ 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(R)
	S = h
	T = R
	U = h
	goto v
w:
	V = 9166542
	goto x
m:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	v = Fn21306(m, az, l1, aA, u, b+28)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if v != 81 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = 0
A:
	d = u - W
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(k) < uint32(d) {
		goto e
	}
	if d == k {
		goto e
	}
	if d == 0 {
		goto B
	}
	if d != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+d))) = uint8(aG)
e:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH != 0 {
		goto k
	}
	goto n
z:
	if v != 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = aC
	goto A
B:
	if k != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto e
E:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(aE)
	goto F
C:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, X, X+(k-d), d)
	goto D
}
func Fn21408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, l, H, r, s, b, n, I, J, K, t, L, u, N, v int32
	var O, w, x, y, P, e, Q, z, i, A, R, S, T, U, d, c int32
	var B, j, o, C, V, D, W, X, Y, E, g, Z, F, aa, ab, ac int32
	var ad, f, ae, af, p, ag, ah, k int32
	var q int64
	G = m.G0
	h = G - 16
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l == 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if H&32 == 0 {
		goto d
	}
	b = l + 56
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if I&32 == 0 {
		goto f
	}
	Fn21430(m, n, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	t = 1
	L = K | t
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(L)
	u = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	N = Fn27955(m, u)
	a = m.M
	v = Fn21484(m, b, u, N+t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if v != 0 {
		d = v
		goto g
	}
	w = 27
	x = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	y = Fn27955(m, x)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[82]))
	e = m.T0[P].(func(*base.Module, int32, int32) int32)(m, 1, y+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if e == 0 {
		f = w
		goto b
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	i = y + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	A = e + 20
	if i != 0 {
		goto j
	}
k:
	R = Fn21482(m, b, A, i, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		d = e
		goto g
	}
	T = *(*int32)(unsafe.Add(a, _consts[83]))
	m.T0[T].(func(*base.Module, int32))(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = w
b:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	af = ae & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(af)
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		k = f
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if ag&32 == 0 {
		k = f
		goto c
	}
	Fn21432(m, p, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = f
c:
	m.G0 = h + 16
	return k
l:
	k = 2
	goto c
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == 0 {
		goto l
	}
	b = s + 368
	goto e
m:
	b = r + 368
	goto e
a:
	return 0
g:
	c = l1 + 68
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = j + 12
	if j != 0 {
		goto o
	}
	C = d
p:
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	if j != 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = c
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = X | 8388608
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q + 1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	g = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if Z&8 == g {
		f = g
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if F != 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, _consts[84]))
	if ac <= 0 {
		f = g
		goto b
	}
s:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(h))) = q
	Fn21455(m, l0, 8521071, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = g
	goto b
j:
	base.MemoryCopy(m, A, x, i)
	goto k
n:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	goto h
o:
	C = o
	goto p
i:
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	goto i
q:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c
	goto i
r:
	aa = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aa <= 0 {
		f = g
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[84]))
	if 0 < ab {
		goto s
	}
	f = g
	goto b
}
func Fn21633(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, B, d, C, D, E, r, c, e, i, F, s, G, H, I, J int32
	var j, K, t, L, N, O, P, k, Q, u, R, S, T, U, b, l int32
	var o, v, h, p, V, w, x, y, z, W, X, Y, Z, A, q, n int32
	var aa, ab, ac, ad, ae, f int32
	var af, ag, ah int64
	g = 0
	B = m.G0
	d = B - 48
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	if C == g {
		f = g
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+488)))
	if D&16 != 0 {
		f = g
		goto b
	}
	Fn21637(m, l0, d+40, d+36)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	c = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c < 0 {
		goto f
	}
	if r < 0 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(l0)+440))
	ag = *(*int64)(unsafe.Add(a, uint32(d)+40))
	if af == ag {
		f = g
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if k == 0 {
		b = c
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1032)))
	if Q&8 == 0 {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+2024))
	if u != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, _consts[84]))
	if T <= 0 {
		b = c
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	Fn21455(m, k, 8498437, d+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	b = c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = b
	ah = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+440)) = ah
	l = 0
	o = d + 28
	v = 16409
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(l)
	if l0 == l {
		goto d
	}
	if l0 == 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	if h == 0 {
		goto j
	}
	p = h << 1
k:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(p+(l0+84)))))
	if v == V {
		goto d
	}
	w = p - 2
	if w != 0 {
		p = w
		goto k
	}
	if 14 < uint32(h) {
		goto d
	}
	x = h
l:
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(l0+x<<(uint(y)%32))+86)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(o))) = l0
	z = h + y
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(z)
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(z)
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	A = d + 28
	q = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if q == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	if n == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if aa != 764702 {
		goto e
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(n)+84)))
	if uint32(ab) < uint32(q) {
		goto e
	}
	ac = q - 1
	*(*uint16)(unsafe.Add(a, uint32(n)+84)) = uint16(ac)
e:
	if Y != -1 {
		f = l
		goto b
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+488)))
	ae = ad | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+488)) = uint16(ae)
	f = 11
b:
	m.G0 = d + 48
	return f
c:
	return 0
f:
	if r < 0 {
		f = g
		goto b
	}
	e = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if i == 0 {
		b = e
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1032)))
	if F&8 == 0 {
		b = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+2024))
	if s != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[84]))
	if I <= 0 {
		b = e
		goto a
	}
n:
	Fn21455(m, i, 8621329, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	b = e
	goto a
m:
	G = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if G <= 0 {
		b = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[84]))
	if 0 < H {
		goto n
	}
	b = e
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if j == 0 {
		b = c
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1032)))
	if K&8 == 0 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+2024))
	if t != 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, _consts[84]))
	if O <= 0 {
		b = c
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Fn21455(m, j, 8806064, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	b = c
	goto a
o:
	L = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if L <= 0 {
		b = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[84]))
	if 0 < N {
		goto p
	}
	b = c
	goto a
h:
	R = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if R <= 0 {
		b = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[84]))
	if 0 < S {
		goto i
	}
	b = c
	goto a
j:
	x = l
	goto l
}
func Fn22441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, V, W, X, s, e, t, u, g, h, v, w, i, x, Y, j int32
	var c, k, y, z, A, B, C, D, E, F, b, G, l, H, I, J int32
	var n, K, L, N, d, f, O, Z, o, aa, p, ab, P, ac, ad, ae int32
	var Q, R, S, q, T, af, ag, ah, U int32
	r = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if X != 0 {
		goto c
	}
	s = 3
d:
	e = V << (uint(s) % 32)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if t <= 0 {
		goto a
	}
	u = e << 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = u - g
	if h <= 0 {
		goto a
	}
	v = h & 7
	w = g - u
	i = r
e:
	x = 2
	Y = *(*int32)(unsafe.Add(a, uint32(l2+i<<(uint(x)%32))))
	j = Y + g<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(j-x))))
	if v != 0 {
		goto f
	}
	E = j
	F = h
g:
	if base.B2i32(4294967288 < uint32(w)) == 0 {
		goto h
	}
i:
	I = i + 1
	if I != t {
		i = I
		goto e
	}
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if J <= 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	n = 0
j:
	K = n << 2
	L = *(*int32)(unsafe.Add(a, uint32(l2+K)))
	N = *(*int32)(unsafe.Add(a, uint32(l3+K)))
	if e != 1 {
		goto k
	}
	q = L
	T = N
l:
	af = int32(*(*int16)(unsafe.Add(a, uint32(q))))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(q)+2)))
	ah = int32(uint32(af+ag) >> 1)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(ah)
m:
	U = n + 1
	if U != J {
		n = U
		goto j
	}
b:
	return
c:
	s = r
	goto d
f:
	k = j
	y = w
	z = v
n:
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(c)
	A = 1
	B = y + A
	C = k + 2
	D = z - A
	if D != 0 {
		k = C
		y = B
		z = D
		goto n
	}
	E = C
	F = 0 - B
	goto g
h:
	b = E
	G = F + 8
o:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(c)
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(b+l))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(c)
	H = G - l
	if l < H {
		b = b + 16
		G = H
		goto o
	}
	goto i
k:
	d = L
	f = N
	O = e & -2
p:
	Z = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	o = 2
	aa = int32(*(*int16)(unsafe.Add(a, uint32(d+o))))
	p = 1
	ab = int32(uint32(Z+aa) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ab)
	P = 4
	ac = int32(*(*int16)(unsafe.Add(a, uint32(d+P))))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(d+6))))
	ae = int32(uint32(ac+ad+p) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f+o))) = uint16(ae)
	Q = f + P
	R = d + 8
	S = O - o
	if S != 0 {
		d = R
		f = Q
		O = S
		goto p
	}
	if e&1 == 0 {
		goto m
	}
	q = R
	T = Q
	goto l
}
func Fn22446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, V, W, X, s, e, t, u, g, h, v, w, i, x, Y, j int32
	var c, k, y, z, A, B, C, D, E, F, b, G, l, H, I, J int32
	var n, K, L, N, d, f, O, Z, o, aa, p, ab, P, ac, ad, ae int32
	var Q, R, S, q, T, af, ag, ah, U int32
	r = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if X != 0 {
		goto c
	}
	s = 3
d:
	e = V << (uint(s) % 32)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if t <= 0 {
		goto a
	}
	u = e << 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = u - g
	if h <= 0 {
		goto a
	}
	v = h & 7
	w = g - u
	i = r
e:
	x = 2
	Y = *(*int32)(unsafe.Add(a, uint32(l2+i<<(uint(x)%32))))
	j = Y + g<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(j-x))))
	if v != 0 {
		goto f
	}
	E = j
	F = h
g:
	if base.B2i32(4294967288 < uint32(w)) == 0 {
		goto h
	}
i:
	I = i + 1
	if I != t {
		i = I
		goto e
	}
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if J <= 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	n = 0
j:
	K = n << 2
	L = *(*int32)(unsafe.Add(a, uint32(l2+K)))
	N = *(*int32)(unsafe.Add(a, uint32(l3+K)))
	if e != 1 {
		goto k
	}
	q = L
	T = N
l:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	ah = int32(uint32(af+ag) >> 1)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(ah)
m:
	U = n + 1
	if U != J {
		n = U
		goto j
	}
b:
	return
c:
	s = r
	goto d
f:
	k = j
	y = w
	z = v
n:
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(c)
	A = 1
	B = y + A
	C = k + 2
	D = z - A
	if D != 0 {
		k = C
		y = B
		z = D
		goto n
	}
	E = C
	F = 0 - B
	goto g
h:
	b = E
	G = F + 8
o:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(c)
	l = 8
	*(*uint16)(unsafe.Add(a, uint32(b+l))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(c)
	H = G - l
	if l < H {
		b = b + 16
		G = H
		goto o
	}
	goto i
k:
	d = L
	f = N
	O = e & -2
p:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	o = 2
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d+o))))
	p = 1
	ab = int32(uint32(Z+aa) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ab)
	P = 4
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d+P))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	ae = int32(uint32(ac+ad+p) >> (uint(p) % 32))
	*(*uint16)(unsafe.Add(a, uint32(f+o))) = uint16(ae)
	Q = f + P
	R = d + 8
	S = O - o
	if S != 0 {
		d = R
		f = Q
		O = S
		goto p
	}
	if e&1 == 0 {
		goto m
	}
	q = R
	T = Q
	goto l
}
func Fn22562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, E, F, G, H, i, j, I, J, K, L, N, O, P, Q, b int32
	var e, k, R, l, S, T, U, n, V, W, X, Y, o, p, q, c int32
	var f, r, d, s, t, u, Z, v, aa, ab, w, ac, ad, ae, g, x int32
	var y, z, af, ag, ah, A, ai, aj, B, ak, C, D, al int32
	h = 0
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < h {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+428))
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if j <= i {
		goto f
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		goto e
	}
	D = 0
h:
	al = m.G0
	m.G0 = al + 32
	return D
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < P {
		goto i
	}
j:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	B = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(B) < uint32(ak) {
		goto k
	}
	C = 4
l:
	D = C
	goto h
f:
	if i != j {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(J) < uint32(I) {
		goto c
	}
	goto g
b:
	return 0
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	b = Q
	e = h
m:
	k = e << 2
	R = *(*int32)(unsafe.Add(a, uint32(H+136+k)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+28))
	n = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, R, l*S, l, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(W) < uint32(G-1) {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = base.I32_rem_u_s(Y, o)
	if p != 0 {
		goto o
	}
	q = o
p:
	c = q
q:
	if c <= 0 {
		goto a
	}
	f = l1 + k
	r = 0
	if c != 1 {
		goto r
	}
	x = r
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		goto a
	}
	z = x << 2
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(z+af)))
	ah = *(*int32)(unsafe.Add(a, uint32(z+n)))
	base.MemoryCopy(m, ag, ah, y)
a:
	A = e + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A < ai {
		b = b + 84
		e = A
		goto m
	}
	goto j
n:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = X
	goto q
o:
	q = p
	goto p
r:
	d = 4
	s = r
t:
	t = d + n
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u != 0 {
		goto u
	}
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w != 0 {
		goto w
	}
x:
	g = s + 2
	if c&2147483646 != g {
		d = d + 8
		s = g
		goto t
	}
	if c&1 == 0 {
		goto a
	}
	x = g
	goto s
u:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	v = 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z+d-v)))
	ab = *(*int32)(unsafe.Add(a, uint32(t-v)))
	base.MemoryCopy(m, aa, ab, u)
	goto v
w:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+d)))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	base.MemoryCopy(m, ad, ae, w)
	goto x
k:
	C = 3
	goto l
}
func Fn22625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, V, q, W, r, X, s, t, c, g, u, v, w, x, y, z int32
	var b, h, k, l, A, Y, Z, d, B, aa, e, C, ab, n, ac, ad int32
	var D, ae, E, F, af, G, ag, H, ah, I, ai, o, aj, ak, al, J int32
	var K, L, N, O, f, P, Q, R, am, an, i, p, ao, S, T, ap int32
	var aq, ar, U, as, at, au, av, aw int32
	j = l2 << 2
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(j+V)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(W+j)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(X+j)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	u = *(*int32)(unsafe.Add(a, uint32(g)+52))
	v = *(*int32)(unsafe.Add(a, uint32(g)+48))
	w = *(*int32)(unsafe.Add(a, uint32(g)+44))
	x = *(*int32)(unsafe.Add(a, uint32(g)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = int32(uint32(y) >> 1)
	if z != 0 {
		b = t
		h = s
		k = q
		l = r
		A = z
		for {
			Y = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			Z = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			d = 2
			B = Z << (uint(d) % 32)
			aa = *(*int32)(unsafe.Add(a, uint32(x+B)))
			e = 1
			C = c + aa<<(uint(e)%32)
			ab = int32(*(*int16)(unsafe.Add(a, uint32(h))))
			n = ab << (uint(e) % 32)
			ac = int32(*(*uint16)(unsafe.Add(a, uint32(C+n))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ac)
			ad = *(*int32)(unsafe.Add(a, uint32(B+v)))
			D = Y << (uint(d) % 32)
			ae = *(*int32)(unsafe.Add(a, uint32(u+D)))
			E = 16
			F = c + (ad+ae)>>(uint(E)%32)<<(uint(e)%32)
			af = int32(*(*uint16)(unsafe.Add(a, uint32(F+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(af)
			G = 4
			ag = *(*int32)(unsafe.Add(a, uint32(D+w)))
			H = c + ag<<(uint(e)%32)
			ah = int32(*(*uint16)(unsafe.Add(a, uint32(H+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+G))) = uint16(ah)
			I = 4095
			*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(I)
			ai = int32(*(*int16)(unsafe.Add(a, uint32(h+d))))
			o = ai << (uint(e) % 32)
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(C+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(aj)
			ak = int32(*(*uint16)(unsafe.Add(a, uint32(o+F))))
			*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(ak)
			al = int32(*(*uint16)(unsafe.Add(a, uint32(o+H))))
			*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(al)
			*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(I)
			J = h + G
			K = b + E
			L = k + d
			N = l + d
			O = A - e
			if O != 0 {
				b = K
				h = J
				k = L
				l = N
				A = O
				continue
			}
			break
			break
		}
		f = K
		P = J
		Q = L
		R = N
	} else {
		f = t
		P = s
		Q = q
		R = r
	}
	if y&1 != 0 {
		am = int32(*(*int16)(unsafe.Add(a, uint32(R))))
		an = int32(*(*int16)(unsafe.Add(a, uint32(P))))
		i = 1
		p = an << (uint(i) % 32)
		ao = int32(*(*int16)(unsafe.Add(a, uint32(Q))))
		S = 2
		T = ao << (uint(S) % 32)
		ap = *(*int32)(unsafe.Add(a, uint32(x+T)))
		aq = int32(*(*uint16)(unsafe.Add(a, uint32(p+(c+ap<<(uint(i)%32))))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aq)
		ar = *(*int32)(unsafe.Add(a, uint32(T+v)))
		U = am << (uint(S) % 32)
		as = *(*int32)(unsafe.Add(a, uint32(u+U)))
		at = int32(*(*uint16)(unsafe.Add(a, uint32(c+(ar+as)>>16<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(at)
		au = *(*int32)(unsafe.Add(a, uint32(U+w)))
		av = int32(*(*uint16)(unsafe.Add(a, uint32(c+au<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(av)
		aw = 4095
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aw)
	} else {
	}
	return
}
func Fn22627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, V, q, W, r, X, s, t, c, g, u, v, w, x, y, z int32
	var b, h, k, l, A, Y, B, Z, d, C, aa, e, D, ab, n, ac int32
	var ad, E, ae, F, G, af, ag, H, ah, I, ai, o, aj, ak, al, J int32
	var K, L, N, O, f, P, Q, R, am, an, i, p, ao, S, T, ap int32
	var aq, ar, U, as, at, au, av, aw int32
	j = l2 << 2
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(j+V)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(W+j)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(X+j)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	u = *(*int32)(unsafe.Add(a, uint32(g)+52))
	v = *(*int32)(unsafe.Add(a, uint32(g)+48))
	w = *(*int32)(unsafe.Add(a, uint32(g)+44))
	x = *(*int32)(unsafe.Add(a, uint32(g)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = int32(uint32(y) >> 1)
	if z != 0 {
		b = t
		h = s
		k = q
		l = r
		A = z
		for {
			Y = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			B = 4
			Z = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			d = 2
			C = Z << (uint(d) % 32)
			aa = *(*int32)(unsafe.Add(a, uint32(x+C)))
			e = 1
			D = c + aa<<(uint(e)%32)
			ab = int32(*(*int16)(unsafe.Add(a, uint32(h))))
			n = ab << (uint(e) % 32)
			ac = int32(*(*uint16)(unsafe.Add(a, uint32(D+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+B))) = uint16(ac)
			ad = *(*int32)(unsafe.Add(a, uint32(C+v)))
			E = Y << (uint(d) % 32)
			ae = *(*int32)(unsafe.Add(a, uint32(u+E)))
			F = 16
			G = c + (ad+ae)>>(uint(F)%32)<<(uint(e)%32)
			af = int32(*(*uint16)(unsafe.Add(a, uint32(G+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(af)
			ag = *(*int32)(unsafe.Add(a, uint32(E+w)))
			H = c + ag<<(uint(e)%32)
			ah = int32(*(*uint16)(unsafe.Add(a, uint32(H+n))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ah)
			I = 4095
			*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(I)
			ai = int32(*(*int16)(unsafe.Add(a, uint32(h+d))))
			o = ai << (uint(e) % 32)
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(D+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(aj)
			ak = int32(*(*uint16)(unsafe.Add(a, uint32(o+G))))
			*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(ak)
			al = int32(*(*uint16)(unsafe.Add(a, uint32(o+H))))
			*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(al)
			*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(I)
			J = h + B
			K = b + F
			L = k + d
			N = l + d
			O = A - e
			if O != 0 {
				b = K
				h = J
				k = L
				l = N
				A = O
				continue
			}
			break
			break
		}
		f = K
		P = J
		Q = L
		R = N
	} else {
		f = t
		P = s
		Q = q
		R = r
	}
	if y&1 != 0 {
		am = int32(*(*int16)(unsafe.Add(a, uint32(R))))
		an = int32(*(*int16)(unsafe.Add(a, uint32(P))))
		i = 1
		p = an << (uint(i) % 32)
		ao = int32(*(*int16)(unsafe.Add(a, uint32(Q))))
		S = 2
		T = ao << (uint(S) % 32)
		ap = *(*int32)(unsafe.Add(a, uint32(x+T)))
		aq = int32(*(*uint16)(unsafe.Add(a, uint32(p+(c+ap<<(uint(i)%32))))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aq)
		ar = *(*int32)(unsafe.Add(a, uint32(T+v)))
		U = am << (uint(S) % 32)
		as = *(*int32)(unsafe.Add(a, uint32(u+U)))
		at = int32(*(*uint16)(unsafe.Add(a, uint32(c+(ar+as)>>16<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(at)
		au = *(*int32)(unsafe.Add(a, uint32(U+w)))
		av = int32(*(*uint16)(unsafe.Add(a, uint32(c+au<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(av)
		aw = 4095
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aw)
	} else {
	}
	return
}
func Fn22628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, V, q, W, r, X, s, t, c, g, u, v, w, x, y, z int32
	var b, h, k, l, A, Y, Z, d, B, aa, e, C, ab, n, ac, D int32
	var ad, E, ae, F, G, af, ag, H, ah, I, ai, o, aj, ak, al, J int32
	var K, L, N, O, f, P, Q, R, am, an, i, p, ao, S, T, ap int32
	var aq, ar, U, as, at, au, av, aw int32
	j = l2 << 2
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(j+V)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(W+j)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(X+j)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	u = *(*int32)(unsafe.Add(a, uint32(g)+52))
	v = *(*int32)(unsafe.Add(a, uint32(g)+48))
	w = *(*int32)(unsafe.Add(a, uint32(g)+44))
	x = *(*int32)(unsafe.Add(a, uint32(g)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = int32(uint32(y) >> 1)
	if z != 0 {
		b = t
		h = s
		k = q
		l = r
		A = z
		for {
			Y = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			Z = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			d = 2
			B = Z << (uint(d) % 32)
			aa = *(*int32)(unsafe.Add(a, uint32(x+B)))
			e = 1
			C = c + aa<<(uint(e)%32)
			ab = int32(*(*int16)(unsafe.Add(a, uint32(h))))
			n = ab << (uint(e) % 32)
			ac = int32(*(*uint16)(unsafe.Add(a, uint32(C+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(ac)
			D = 4
			ad = *(*int32)(unsafe.Add(a, uint32(B+v)))
			E = Y << (uint(d) % 32)
			ae = *(*int32)(unsafe.Add(a, uint32(u+E)))
			F = 16
			G = c + (ad+ae)>>(uint(F)%32)<<(uint(e)%32)
			af = int32(*(*uint16)(unsafe.Add(a, uint32(G+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+D))) = uint16(af)
			ag = *(*int32)(unsafe.Add(a, uint32(E+w)))
			H = c + ag<<(uint(e)%32)
			ah = int32(*(*uint16)(unsafe.Add(a, uint32(H+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(ah)
			I = 4095
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(I)
			ai = int32(*(*int16)(unsafe.Add(a, uint32(h+d))))
			o = ai << (uint(e) % 32)
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(C+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(aj)
			ak = int32(*(*uint16)(unsafe.Add(a, uint32(o+G))))
			*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(ak)
			al = int32(*(*uint16)(unsafe.Add(a, uint32(o+H))))
			*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(al)
			*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(I)
			J = h + D
			K = b + F
			L = k + d
			N = l + d
			O = A - e
			if O != 0 {
				b = K
				h = J
				k = L
				l = N
				A = O
				continue
			}
			break
			break
		}
		f = K
		P = J
		Q = L
		R = N
	} else {
		f = t
		P = s
		Q = q
		R = r
	}
	if y&1 != 0 {
		am = int32(*(*int16)(unsafe.Add(a, uint32(R))))
		an = int32(*(*int16)(unsafe.Add(a, uint32(P))))
		i = 1
		p = an << (uint(i) % 32)
		ao = int32(*(*int16)(unsafe.Add(a, uint32(Q))))
		S = 2
		T = ao << (uint(S) % 32)
		ap = *(*int32)(unsafe.Add(a, uint32(x+T)))
		aq = int32(*(*uint16)(unsafe.Add(a, uint32(p+(c+ap<<(uint(i)%32))))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aq)
		ar = *(*int32)(unsafe.Add(a, uint32(T+v)))
		U = am << (uint(S) % 32)
		as = *(*int32)(unsafe.Add(a, uint32(u+U)))
		at = int32(*(*uint16)(unsafe.Add(a, uint32(c+(ar+as)>>16<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(at)
		au = *(*int32)(unsafe.Add(a, uint32(U+w)))
		av = int32(*(*uint16)(unsafe.Add(a, uint32(c+au<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(av)
		aw = 4095
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aw)
	} else {
	}
	return
}
func Fn22629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, V, q, W, r, X, s, t, c, g, u, v, w, x, y, z int32
	var b, h, k, l, A, Y, d, Z, B, aa, e, C, ab, n, ac, D int32
	var ad, E, ae, F, G, af, ag, H, ah, I, ai, o, aj, ak, al, J int32
	var K, L, N, O, f, P, Q, R, am, an, i, p, ao, S, T, ap int32
	var aq, ar, U, as, at, au, av, aw int32
	j = l2 << 2
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(j+V)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(W+j)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(X+j)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	u = *(*int32)(unsafe.Add(a, uint32(g)+52))
	v = *(*int32)(unsafe.Add(a, uint32(g)+48))
	w = *(*int32)(unsafe.Add(a, uint32(g)+44))
	x = *(*int32)(unsafe.Add(a, uint32(g)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = int32(uint32(y) >> 1)
	if z != 0 {
		b = t
		h = s
		k = q
		l = r
		A = z
		for {
			Y = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			d = 2
			Z = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			B = Z << (uint(d) % 32)
			aa = *(*int32)(unsafe.Add(a, uint32(x+B)))
			e = 1
			C = c + aa<<(uint(e)%32)
			ab = int32(*(*int16)(unsafe.Add(a, uint32(h))))
			n = ab << (uint(e) % 32)
			ac = int32(*(*uint16)(unsafe.Add(a, uint32(C+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(ac)
			D = 4
			ad = *(*int32)(unsafe.Add(a, uint32(B+v)))
			E = Y << (uint(d) % 32)
			ae = *(*int32)(unsafe.Add(a, uint32(u+E)))
			F = 16
			G = c + (ad+ae)>>(uint(F)%32)<<(uint(e)%32)
			af = int32(*(*uint16)(unsafe.Add(a, uint32(G+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+D))) = uint16(af)
			ag = *(*int32)(unsafe.Add(a, uint32(E+w)))
			H = c + ag<<(uint(e)%32)
			ah = int32(*(*uint16)(unsafe.Add(a, uint32(H+n))))
			*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(ah)
			I = 4095
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(I)
			ai = int32(*(*int16)(unsafe.Add(a, uint32(h+d))))
			o = ai << (uint(e) % 32)
			aj = int32(*(*uint16)(unsafe.Add(a, uint32(C+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(aj)
			ak = int32(*(*uint16)(unsafe.Add(a, uint32(o+G))))
			*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(ak)
			al = int32(*(*uint16)(unsafe.Add(a, uint32(o+H))))
			*(*uint16)(unsafe.Add(a, uint32(b+14))) = uint16(al)
			*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(I)
			J = h + D
			K = b + F
			L = k + d
			N = l + d
			O = A - e
			if O != 0 {
				b = K
				h = J
				k = L
				l = N
				A = O
				continue
			}
			break
			break
		}
		f = K
		P = J
		Q = L
		R = N
	} else {
		f = t
		P = s
		Q = q
		R = r
	}
	if y&1 != 0 {
		am = int32(*(*int16)(unsafe.Add(a, uint32(R))))
		an = int32(*(*int16)(unsafe.Add(a, uint32(P))))
		i = 1
		p = an << (uint(i) % 32)
		ao = int32(*(*int16)(unsafe.Add(a, uint32(Q))))
		S = 2
		T = ao << (uint(S) % 32)
		ap = *(*int32)(unsafe.Add(a, uint32(x+T)))
		aq = int32(*(*uint16)(unsafe.Add(a, uint32(p+(c+ap<<(uint(i)%32))))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(aq)
		ar = *(*int32)(unsafe.Add(a, uint32(T+v)))
		U = am << (uint(S) % 32)
		as = *(*int32)(unsafe.Add(a, uint32(u+U)))
		at = int32(*(*uint16)(unsafe.Add(a, uint32(c+(ar+as)>>16<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(at)
		au = *(*int32)(unsafe.Add(a, uint32(U+w)))
		av = int32(*(*uint16)(unsafe.Add(a, uint32(c+au<<(uint(i)%32)+p))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(av)
		aw = 4095
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aw)
	} else {
	}
	return
}
func Fn23076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, B, b, C, p, D, q, r, k, c, E, s, F, t, G, H int32
	var I, J, K, e, L, u, v, w, h, x, N, O, P, f, Q, R int32
	var S, T, y, U, z, i, V, W, X, A, Y, l, Z, aa, ab, n int32
	var ac, ad, ae, af, ag, ah, o, ai, aj, g, ak, al, am, an, ao, ap int32
	var j int32
	_, _, _, _, _ = aa, ai, ak, am, ao
	d = 0
	B = m.G0
	b = B - 320
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == d {
		j = d
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p < 0 {
		j = d
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if q < 0 {
		goto f
	}
	r = q >> 5
g:
	if r <= p {
		j = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 23949056
	k = b + 316
	c = Fn23990(m, b+104)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	t = *(*int32)(unsafe.Add(a, uint32(F)+996))
	if t != 0 {
		f = t
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+156))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = Fn23983(m, G+8, J, 1, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	h = *(*int32)(unsafe.Add(a, uint32(w)+996))
	if h != 0 {
		goto i
	}
	x = e
j:
	*(*int32)(unsafe.Add(a, uint32(w)+996)) = x
	if h == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.T0[O].(func(*base.Module, int32))(m, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = h
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if 0 < Q {
		g = d
		goto b
	}
	Fn23987(m, f, l1, s, c, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if 0 < S {
		g = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	y = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+64))
	z = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if base.B2i32(T&256 == y)&base.B2i32(y < U) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = z + s
	g = d
b:
	ak = Fn26647(m, c+136)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn26647(m, c+72)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn23530(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = g
c:
	m.G0 = b + 320
	return j
f:
	r = D
	goto g
a:
	return 0
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	v = *(*int32)(unsafe.Add(a, uint32(u)+996))
	*(*int32)(unsafe.Add(a, uint32(u)+996)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 7
	f = v
	goto d
i:
	x = h
	goto j
k:
	f = e
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = z
	i = Fn23174(m, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn23994(m, c, i, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = Fn25405(m, 112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if A == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + 200
	n = Fn22960(m, A, i, b+4, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ae <= 0 {
		o = n
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.T0[ag].(func(*base.Module, int32))(m, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = 0
e:
	ai = Fn23181(m, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = o
	goto b
m:
	l = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if l < Z {
		o = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 7
	aa = Fn23181(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = l
	goto b
}
func Fn23649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, B, C, D, E, o, am, an, ao, p, F, G, H int32
	var I, J, ap, q, aq, r, s, t, K, L, N, O, P, ar, u, as int32
	var v, at, w, Q, R, S, T, U, au, x, av, y, e, z, V, W int32
	var X, Y, Z, aw, A, ax, f, ay, az, aA, aa, ab, ac, h, ad, aB int32
	var aC, aD, aE, aF, g, ae, aG, i, aH, aI, aJ, aK, aL, j, af, aM int32
	var aN, aO, aP, aQ, aR, aS, k, ag, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, ah, c, a2, l, a3, a4, a5, a6, a7, d, n, ai, a8, a9, ba int32
	var bb, bc, bd int32
	_, _, _, _, _ = aE, aK, aP, aR, aW
	aj = m.G0
	b = aj - 112
	m.G0 = b
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch ak {
	case 0:
		D = 9355702
		goto c
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = Fn26784(m, 8473429, E, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < an {
		goto t
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l2)+10)))
	if p == -1 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if F != 0 {
		goto v
	}
	I = -1
	if p < 0 {
		q = I
		goto e
	}
	J = int32(*(*int16)(unsafe.Add(a, uint32(l2)+8)))
	if J < 0 {
		q = I
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[85])))
	q = ap + J
e:
	aq = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[86])))
	r = aq
f:
	s = Fn27955(m, r)
	a = m.M
	if s < 8 {
		goto g
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(l2)+10)))
	if t == -1 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if K != 0 {
		goto x
	}
	O = -1
	if t < 0 {
		u = O
		goto h
	}
	P = int32(*(*int16)(unsafe.Add(a, uint32(l2)+8)))
	if P < 0 {
		u = O
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[85])))
	u = ar + P
h:
	as = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[86])))
	v = as
i:
	at = Fn27948(m, v+s-7, 8643035)
	a = m.M
	if at != 0 {
		goto g
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(l2)+10)))
	if w == -1 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Q != 0 {
		goto z
	}
	T = -1
	if w < 0 {
		x = T
		goto j
	}
	U = int32(*(*int16)(unsafe.Add(a, uint32(l2)+8)))
	if U < 0 {
		x = T
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[85])))
	x = au + U
j:
	av = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[86])))
	y = av
k:
	aa = s - 7
	ab = y
A:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 65
	h = b + 48
	ad = 9212329
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	aB = Fn27955(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = Fn25397(m, b+56, aC, aD, l3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = b + 40
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l2)+10)))
	if ae == -1 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[87])))
	i = aG
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	if i == 0 {
		goto D
	}
	aH = Fn27955(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aH
E:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = Fn25397(m, b+56, aI, aJ, l3)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	j = b + 32
	af = 9215187
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	aM = Fn27955(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aP = Fn25397(m, b+56, aN, aO, l3)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn25397(m, b+56, ab, aa, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	k = b + 24
	ag = 8615050
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	aT = Fn27955(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = Fn25397(m, b+56, aU, aV, l3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = Fn26785(m, o, aZ, b+16, b+20)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ah <= 0 {
		goto F
	}
	a9 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
G:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if ba == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn25407(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
l:
	if o != 0 {
		goto H
	}
m:
	m.G0 = b + 112
	return
c:
	E = D
	goto d
r:
	D = l1 + 19
	goto c
s:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	B = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if B != 0 {
		goto I
	}
	C = 9355702
J:
	E = C
	goto d
I:
	C = B
	goto J
a:
	return
t:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	goto l
g:
	e = b + 56
	z = int32(*(*int8)(unsafe.Add(a, uint32(l2)+10)))
	if z == -1 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if V != 0 {
		goto L
	}
	Y = -1
	if z < 0 {
		A = Y
		goto n
	}
	Z = int32(*(*int16)(unsafe.Add(a, uint32(l2)+8)))
	if Z < 0 {
		A = Y
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[85])))
	A = aw + Z
n:
	ax = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[86])))
	f = ax
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f == 0 {
		goto M
	}
	ay = Fn27955(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ay
N:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = az
	ab = aA
	goto A
u:
	r = 9355702
	goto f
v:
	G = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if G != 0 {
		goto O
	}
	H = 9355702
P:
	r = H
	goto f
O:
	H = G
	goto P
w:
	v = 9355702
	goto i
x:
	L = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if L != 0 {
		goto Q
	}
	N = 9355702
R:
	v = N
	goto i
Q:
	N = L
	goto R
y:
	y = 9355702
	goto k
z:
	R = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	if R != 0 {
		goto S
	}
	S = 9355702
T:
	y = S
	goto k
S:
	S = R
	goto T
K:
	f = 9355702
	goto o
L:
	W = *(*int32)(unsafe.Add(a, uint32(V)+52))
	if W != 0 {
		goto U
	}
	X = 9355702
V:
	f = X
	goto o
U:
	X = W
	goto V
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto N
B:
	i = 9355702
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a2 = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	l = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if l == 0 {
		goto W
	}
	if c < -1 {
		goto b
	}
	if 0&base.B2i32(c == -1) != 0 {
		goto b
	}
	if c == -1 {
		goto X
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l+c<<1))))
	if a4 != 0 {
		goto b
	}
	d = c
	n = 8
p:
	if d <= 1023 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	ai = n | -32
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	goto G
W:
	a3 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(a3)
	goto q
X:
	if c != -1 {
		d = c
		n = 8
		goto p
	}
	a6 = Fn26892(m, l)
	a = m.M
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	d = a6
	n = a7
	goto p
b:
	a5 = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(a5)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto q
Y:
	ai = n&31 | d<<5
	goto Z
H:
	Fn26767(m, o)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn24253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, d, au, av, aw, ax, ay, az, aA, aB, i, aC, s, L, b, aD int32
	var e, aE, aF, aG, aH, N, aI, aJ, O, t, P, Q, R, S, u, j int32
	var T, U, V, v, k, W, X, w, Y, Z, l, x, y, aK, n, z int32
	var aL, aM, aa, ab, A, aN, o, ac, ad, ae, aO, B, aP, aQ, aR, aS int32
	var aT, aU, aV int32
	var c, p, af, ag, g, q, ah float64
	var h, C, f, ai, aj, ak, al, D, am, an, ao, E, F, G, ap, aq int64
	var H, I, r, J, ar, K, as int64
	_ = aU
	at = m.G0
	d = at - 16
	m.G0 = d
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		goto d
	}
	i = l1
o:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+72))
	s = aC
p:
	L = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if L == 0 {
		goto f
	}
	b = L
q:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch aD {
	case 0:
		o = 1
		goto g
	default:
	case 21:
		e = 0
		goto a
	case 22:
		goto r
	case 23:
		goto s
	case 24:
		goto t
	case 25:
		goto u
	case 26, 27:
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 16
	return
f:
	aU = Fn26640(m, l0, i+4)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 23927650
	aO = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	B = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if B == 0 {
		goto w
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(B+10))))
	if aQ != 0 {
		goto x
	}
	aS = 168
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 6
i:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	goto h
b:
	return
y:
	if o != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if ae != 0 {
		i = ae
		goto o
	}
	goto d
z:
	if o == 0 {
		goto A
	}
B:
	goto y
g:
	if o != 0 {
		goto C
	}
D:
	goto z
a:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	c = m.T0[aF].(func(*base.Module, int32, int32) float64)(m, l2, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if base.F64_ne(c, base.F64_floor(c)) != 0 {
		goto E
	}
	N = 0
F:
	if N != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aI == 1 {
		goto G
	}
	q = c
H:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if x == 0 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y <= 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	n = aK
	z = 0
J:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.F64_ge(q, base.F64_convert_i32_s(aL)) == 0 {
		goto j
	}
	if z+1 < y {
		goto K
	}
	ah = float64(0)
L:
	if base.F64_ge(ah, q) == 0 {
		goto j
	}
	A = 1
k:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	o = A ^ base.B2i32(aN != 0)
	goto g
r:
	e = 1
	goto a
v:
	e = 6
	goto a
u:
	e = 3
	goto a
t:
	e = 4
	goto a
s:
	e = 2
	goto a
I:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = base.B2i32(ab == -1) | base.F64_eq(q, base.F64_convert_i32_s(ab))
	goto k
e:
	A = 0
	goto k
E:
	N = aH
	goto F
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = base.F64_convert_i32_s(aJ)
	h = base.I64_reinterpret_f64(p)
	C = h << 1
	if C == 0 {
		goto l
	}
	if base.F64_ne(p, p) != 0 {
		goto l
	}
	f = base.I64_reinterpret_f64(c)
	O = 2047
	t = base.I32_wrap_i64(int64(uint64(f)>>52)) & O
	if t != O {
		goto M
	}
l:
	af = base.F64_mul(c, p)
	g = base.F64_div(af, af)
c:
	q = g
	goto H
M:
	ai = f << 1
	if uint64(ai) <= uint64(C) {
		goto N
	}
	P = base.I32_wrap_i64(int64(uint64(h)>>52)) & 2047
	if t == 0 {
		goto O
	}
	j = t
	D = f&4503599627370495 | 4503599627370496
P:
	if P == 0 {
		goto Q
	}
	k = P
	E = h&4503599627370495 | 4503599627370496
R:
	if k < j {
		goto S
	}
	H = D
	w = j
T:
	I = H - E
	if I < 0 {
		r = H
		goto m
	}
	if I != 0 {
		r = I
		goto m
	}
	g = base.F64_mul(c, float64(0))
	goto c
N:
	if C == ai {
		goto U
	}
	ag = c
V:
	g = ag
	goto c
U:
	ag = base.F64_mul(c, float64(0))
	goto V
O:
	Q = 0
	aj = f << 12
	if 0 <= aj {
		goto W
	}
	u = Q
X:
	j = u
	D = f << (uint(base.I64_extend_i32_u(1-u)) % 64)
	goto P
W:
	ak = aj
	R = Q
Y:
	S = R - 1
	al = ak << 1
	if 0 <= al {
		ak = al
		R = S
		goto Y
	}
	u = S
	goto X
Q:
	T = 0
	am = h << 12
	if 0 <= am {
		goto Z
	}
	v = T
aa:
	k = v
	E = h << (uint(base.I64_extend_i32_u(1-v)) % 64)
	goto R
Z:
	an = am
	U = T
ab:
	V = U - 1
	ao = an << 1
	if 0 <= ao {
		an = ao
		U = V
		goto ab
	}
	v = V
	goto aa
S:
	F = D
	W = j
ac:
	G = F - E
	if G < 0 {
		ap = F
		goto n
	}
	if G != 0 {
		ap = G
		goto n
	}
	g = base.F64_mul(c, float64(0))
	goto c
ad:
	H = aq
	w = k
	goto T
n:
	aq = ap << 1
	X = W - 1
	if k < X {
		F = aq
		W = X
		goto ac
	}
	goto ad
m:
	if uint64(r) <= 4503599627370495 {
		goto ae
	}
	K = r
	l = w
af:
	if 0 < l {
		goto ag
	}
	as = int64(uint64(K) >> (uint(base.I64_extend_i32_u(1-l)) % 64))
ah:
	g = base.F64_reinterpret_i64(as | f&int64(-9223372036854775807-1))
	goto c
ae:
	J = r
	Y = w
ai:
	Z = Y - 1
	ar = J << 1
	if uint64(J) < 2251799813685248 {
		J = ar
		Y = Z
		goto ai
	}
	K = ar
	l = Z
	goto af
ag:
	as = K - 4503599627370496 | base.I64_extend_i32_u(l)<<52
	goto ah
j:
	aa = z + 2
	if aa < y {
		n = n + 8
		z = aa
		goto J
	}
	goto e
K:
	aM = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ah = base.F64_convert_i32_s(aM)
	goto L
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac != 0 {
		b = ac
		goto q
	}
	goto D
A:
	ad = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ad != 0 {
		s = ad
		goto p
	}
	goto B
w:
	aP = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aP)
	goto i
x:
	aR = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aR)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto i
}
func Fn24564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	var e, w, x, V, y, k, W, z, X, l, n, o, p, A, h, B int32
	var q, r, C, Y, i, Z, s, D, E, F, aa, G, ab, H, I, J int32
	var K, t, u, ac, v, L, M, ad, N, j, a, c, f, O, P, b int32
	var Q, R, ae, S, T, af, ag, ah, d, U, g int32
	e = l5 + l6
	if 86400000 <= e {
		goto d
	}
	if 0 <= e {
		j = l0
		a = l3
		c = l4
		f = e
		goto c
	}
	I = l0
	J = l3
	K = l4
	t = e
e:
	u = J - 1
	ac = base.B2i32(base.I32_extend8_s(u) <= 0)
	if base.I32_extend8_s(u) <= 0 {
		goto f
	}
	v = u
g:
	L = t + 86400000
	M = I - ac
	ad = base.I32_rem_s(base.I32_extend8_s(K)+5, int32(7))
	N = ad + 1
	if uint32(t) < 4208567296 {
		I = M
		J = v
		K = N
		t = L
		goto e
	}
	j = M
	a = v
	c = N
	f = L
c:
	O = base.I32_extend8_s(j)
	if O < l8 {
		g = -1
		goto b
	}
	P = 1
	if l8 < O {
		g = P
		goto b
	}
	if l10 < l1 {
		goto h
	}
	b = l1
i:
	switch l7 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
		d = 0
	}
a:
	U = base.I32_extend8_s(a)
	if U < d {
		goto n
	}
	if d < U {
		g = P
		goto b
	}
	if f < l11 {
		g = -1
		goto b
	}
	g = base.B2i32(l11 < f)
b:
	return g
d:
	w = 86400000
	x = l5 + l6 - w
	V = base.I32_div_u_s(x, w)
	if V&1 == 0 {
		goto o
	}
	l = l0
	n = l3
	o = l4
	p = e
p:
	if uint32(x) < 86400000 {
		j = l
		a = n
		c = o
		f = p
		goto c
	}
	A = l
	h = n
	B = o
	q = p
q:
	r = 1
	C = 2
	Y = base.B2i32(l1 < base.I32_extend8_s(h+r))
	if l1 < base.I32_extend8_s(h+r) {
		goto r
	}
	i = h + C
s:
	Z = base.B2i32(l1 < base.I32_extend8_s(i))
	if l1 < base.I32_extend8_s(i) {
		goto t
	}
	s = i
u:
	D = A + Y + Z
	E = q - 172800000
	F = 7
	aa = base.I32_rem_s(base.I32_extend8_s(B), F)
	G = 1
	ab = base.I32_rem_s(base.I32_extend8_s(aa+G), F)
	H = ab + G
	if 259199999 < q {
		A = D
		h = s
		B = H
		q = E
		goto q
	}
	j = D
	a = s
	c = H
	f = E
	goto c
o:
	y = 1
	k = l3 + y
	W = base.B2i32(l1 < base.I32_extend8_s(k))
	if l1 < base.I32_extend8_s(k) {
		goto v
	}
	z = k
w:
	X = base.I32_rem_s(l4, int32(7))
	l = l0 + W
	n = z
	o = X + 1
	p = e - 86400000
	goto p
v:
	z = y
	goto w
r:
	i = C
	goto s
t:
	s = r
	goto u
f:
	v = l2
	goto g
h:
	b = l10
	goto i
m:
	ah = base.I32_rem_s(base.I32_extend8_s(c)+(b-l9)-base.I32_extend8_s(a)+49, int32(7))
	d = b - ah
	goto a
l:
	ag = base.I32_rem_s(base.I32_extend8_s(a)+(l9-(b+base.I32_extend8_s(c)))+49, int32(7))
	d = ag + b
	goto a
k:
	Q = b * 7
	if 0 < b {
		goto x
	}
	S = 7
	T = l1 + S
	af = base.I32_rem_s(T+base.I32_extend8_s(c)-(l9+base.I32_extend8_s(a)), S)
	d = T + Q - af
	goto a
j:
	d = b
	goto a
x:
	R = 7
	ae = base.I32_rem_s(base.I32_extend8_s(a)+(l9+base.I32_extend8_s(c^-1))+R, R)
	d = Q + ae - 6
	goto a
n:
	return -1
}
func Fn24599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, B, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, c, bu int32
	var ag, C, ah, bv, D, h, E, ai, i, bw, aj, ak, al, am, bx, F int32
	var G, by, an, ao, ap, bz, aq, j, g, H, bA, ar, I, bB, as, k int32
	var at, au, J, av, bC, K, aw, ax, ay, L, az, l, bD, aA, aB, n int32
	var o, N, O, bE, e, bF, aC, P, p, Q, aD, aE, aF, R, aG, S int32
	var T, bG, bH, aH, d, bI, aI, aJ, bJ, f, q, aK, aL, bK, aM, bL int32
	var aN, U, bM, V, aO, bN, aP, bO, r, aQ, aR, bP, aS, bQ, aT, W int32
	var bR, X, aU, bS, aV, bT, s, t, aW, aX, bU, aY, bV, aZ, Y, bW int32
	var Z, a0, bX, a1, bY, u, a2, a3, bZ, a4, b0, a5, aa, b1, ab, a6 int32
	var b2, a7, b3, v, ac, a8, b4, a9, ba, b5, b6, b7, w, ad, b8, b9 int32
	var ca, x, bb, bc, cb, bd, cc, be, ae, cd, af, bf, ce, bg, cf, y int32
	var z, cg, ch, ci, cj, bh, ck, cl, A int32
	_, _, _, _, _ = bG, b9, cg, ci, ck
	bi = m.G0
	b = bi - 160
	m.G0 = b
	B = 3
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bj {
		A = B
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	bm = m.T0[bl].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 3 {
		A = B
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+156, l3)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bs {
		A = B
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c = Fn26634(m, b+92, bq, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ag = 0
	C = 17
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ah&1 != 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = base.I32_extend16_s(ah)
	if D < 0 {
		goto p
	}
	h = D >> 5
q:
	if ag < h {
		goto r
	}
	E = h
s:
	ai = h - E
	if C < ai {
		goto t
	}
	i = ai
u:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = 23936480
	if C != i {
		goto v
	}
	ak = 1
	if i == 0 {
		F = ak
		goto k
	}
	if D&2 != 0 {
		goto w
	}
	al = bw
x:
	am = E<<1 + al
	if am == aj {
		F = ak
		goto k
	}
	bx = Fn26903(m, am, aj, i)
	a = m.M
	F = base.B2i32(bx == 0)
k:
	G = F
l:
	if G != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23936480
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	bh = 3
z:
	ck = Fn26647(m, c)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	A = bh
b:
	m.G0 = b + 160
	return A
a:
	return 0
o:
	G = 0
	goto l
p:
	h = bv
	goto q
r:
	E = ag
	goto s
t:
	i = C
	goto u
v:
	G = 0
	goto l
w:
	al = c + 6
	goto x
y:
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23936480
	if an < 0 {
		goto A
	}
	ao = an >> 5
B:
	if ao < 18 {
		goto c
	}
	ap = 47
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aq < 0 {
		goto C
	}
	j = aq >> 5
D:
	if 17 <= j {
		goto E
	}
	g = j
F:
	H = j - g
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ar&2 != 0 {
		goto G
	}
	I = bA
H:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = base.I32_extend16_s(ar)
	if as < 0 {
		goto I
	}
	k = as >> 5
J:
	if g < k {
		goto K
	}
	at = k
L:
	au = 0
	if au <= g {
		goto M
	}
	J = au
N:
	av = 0
	bC = m.G0
	K = bC - 16
	m.G0 = K
	*(*uint16)(unsafe.Add(a, uint32(K)+14)) = uint16(ap)
	aw = k - J
	if H < aw {
		goto O
	}
	ax = aw
P:
	ay = 0
	if ay <= H {
		goto Q
	}
	L = ay
R:
	if L <= 0 {
		n = av
		goto m
	}
	az = L << 1
	l = I + J<<1
S:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if ap == bD {
		goto T
	}
	aA = 2
	aB = az - aA
	if aB != 0 {
		az = aB
		l = l + aA
		goto S
	}
	n = av
m:
	m.G0 = K + 16
	if n != 0 {
		goto U
	}
	o = -1
V:
	if o < 18 {
		goto c
	}
	N = 17
	O = o - N
	bE = m.G0
	e = bE - 16
	m.G0 = e
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	P = base.I32_extend16_s(aC)
	if P < 0 {
		goto W
	}
	p = P >> 5
X:
	if N < p {
		goto Y
	}
	Q = p
Z:
	if aC&17 == 0 {
		goto aa
	}
ab:
	S = -2
	T = c + 6
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T + Q<<1
	bG = Fn26636(m, b+28, 0, e+12, S)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bH
	m.G0 = e + 16
	aH = 0
	d = l0 + 376
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aI < aH {
		goto ac
	}
	aJ = aI >> 5
ad:
	Fn23933(m, d, c, o+1, aJ)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	f = l0 + 244
	q = b + 28
	aK = 0
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if aL&1 != 0 {
		goto ae
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if aM&1 != 0 {
		r = aK
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aN = base.I32_extend16_s(aL)
	if aN < 0 {
		goto af
	}
	U = aN >> 5
ag:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	V = base.I32_extend16_s(aM)
	if V < 0 {
		goto ah
	}
	aO = V >> 5
ai:
	if U != aO {
		r = aK
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if V&2 != 0 {
		goto aj
	}
	aP = bN
ak:
	bO = Fn26659(m, f, aP, U)
	a = m.M
	r = base.B2i32(bO != 0)
d:
	if r&1 != 0 {
		goto al
	}
am:
	t = b + 28
	aW = 0
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if aX&1 != 0 {
		goto an
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if aY&1 != 0 {
		u = aW
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = base.I32_extend16_s(aX)
	if aZ < 0 {
		goto ao
	}
	Y = aZ >> 5
ap:
	bW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Z = base.I32_extend16_s(aY)
	if Z < 0 {
		goto aq
	}
	a0 = Z >> 5
ar:
	if Y != a0 {
		u = aW
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if Z&2 != 0 {
		goto as
	}
	a1 = bX
at:
	bY = Fn26659(m, f, a1, Y)
	a = m.M
	u = base.B2i32(bY != 0)
e:
	if (u^-1)&1 == 0 {
		goto f
	}
	a2 = 0
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if a3&1 != 0 {
		goto au
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if a4&1 != 0 {
		v = a2
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = base.I32_extend16_s(a3)
	if a5 < 0 {
		goto av
	}
	aa = a5 >> 5
aw:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = base.I32_extend16_s(a4)
	if ab < 0 {
		goto ax
	}
	a6 = ab >> 5
ay:
	if aa != a6 {
		v = a2
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab&2 != 0 {
		goto az
	}
	a7 = b2
aA:
	b3 = Fn26659(m, l1, a7, aa)
	a = m.M
	v = base.B2i32(b3 != 0)
g:
	if v&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23935712
	ac = b + 28
	a8 = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(ac)+4)))
	if a9 < a8 {
		goto aB
	}
	ba = a9 >> 5
aC:
	b5 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	b6 = Fn26661(m, ac, a8, ba, b5, 0, 9)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	if b6 == 0 {
		goto aD
	}
	w = l0 + 308
	ad = 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+312)))
	if b8&ad != 0 {
		goto aE
	}
	x = b + 28
	bb = 0
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if bc&1 != 0 {
		goto aF
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if bd&1 != 0 {
		y = bb
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	be = base.I32_extend16_s(bc)
	if be < 0 {
		goto aG
	}
	ae = be >> 5
aH:
	cd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	af = base.I32_extend16_s(bd)
	if af < 0 {
		goto aI
	}
	bf = af >> 5
aJ:
	if ae != bf {
		y = bb
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if af&2 != 0 {
		goto aK
	}
	bg = ce
aL:
	cf = Fn26659(m, w, bg, ae)
	a = m.M
	y = base.B2i32(cf != 0)
h:
	if y&1 == 0 {
		goto f
	}
	z = ad
i:
	cg = Fn26647(m, b+28)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bh = z
	goto z
A:
	ao = by
	goto B
C:
	j = bz
	goto D
E:
	g = 17
	goto F
G:
	I = c + 6
	goto H
I:
	k = bB
	goto J
K:
	at = g
	goto L
M:
	J = at
	goto N
O:
	ax = H
	goto P
Q:
	L = ax
	goto R
T:
	n = l
	goto m
U:
	o = (n - I) >> 1
	goto V
W:
	p = bF
	goto X
Y:
	Q = N
	goto Z
aa:
	aD = p - Q
	if O < aD {
		goto aM
	}
	aE = aD
aN:
	aF = 0
	if aF <= O {
		goto aO
	}
	R = aF
aP:
	if P&2 != 0 {
		goto aQ
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aG != 0 {
		S = R
		T = aG
		goto n
	}
	goto ab
aM:
	aE = O
	goto aN
aO:
	R = aE
	goto aP
aQ:
	S = R
	T = c + 6
	goto n
ac:
	aJ = bI
	goto ad
f:
	ci = Fn26647(m, b+28)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto c
ae:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	r = bK
	goto d
af:
	U = bL
	goto ag
ah:
	aO = bM
	goto ai
aj:
	aP = b + 34
	goto ak
al:
	aQ = 0
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aR&1 != 0 {
		goto aR
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aS&1 != 0 {
		s = aQ
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = base.I32_extend16_s(aR)
	if aT < 0 {
		goto aS
	}
	W = aT >> 5
aT:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = base.I32_extend16_s(aS)
	if X < 0 {
		goto aU
	}
	aU = X >> 5
aV:
	if W != aU {
		s = aQ
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X&2 != 0 {
		goto aW
	}
	aV = bS
aX:
	bT = Fn26659(m, l1, aV, W)
	a = m.M
	s = base.B2i32(bT != 0)
j:
	if (s^-1)&1 != 0 {
		z = aH
		goto i
	}
	goto am
aR:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	s = bP
	goto j
aS:
	W = bQ
	goto aT
aU:
	aU = bR
	goto aV
aW:
	aV = l0 + 382
	goto aX
an:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	u = bU
	goto e
ao:
	Y = bV
	goto ap
aq:
	a0 = bW
	goto ar
as:
	a1 = b + 34
	goto at
au:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	v = bZ
	goto g
av:
	aa = b0
	goto aw
ax:
	a6 = b1
	goto ay
az:
	a7 = l0 + 382
	goto aA
aB:
	ba = b4
	goto aC
aD:
	z = 2
	goto i
aE:
	b9 = Fn26653(m, w, b+28)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	z = ad
	goto i
aF:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	y = cb
	goto h
aG:
	ae = cc
	goto aH
aI:
	bf = cd
	goto aJ
aK:
	bg = b + 34
	goto aL
}
func Fn25331(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, c, q, i, j, d, r, e, s, k, f, t, g, u, b, v int32
	var w, l, x, n, o, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, h, ao int32
	var ap, aq, ar, as int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = y, B, E, J, O, R, W, aa, ad, ai, am, ap, ar
	p = m.G0
	c = p + -64
	m.G0 = c
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	i = 31
	j = l0 >> (uint(i) % 32)
	d = l0 ^ j - j
	r = base.I32_div_u_s(d, int32(3600000))
	e = r & 255
	s = base.I32_div_u_s(d, int32(60000))
	k = 60
	f = base.I32_rem_u_s(s&65535, k)
	t = base.I32_div_u_s(d, int32(1000))
	g = base.I32_rem_u_s(t, k)
	u = m.G0
	b = u - 16
	m.G0 = b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&1 != 0 {
		goto d
	}
e:
	l = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if n < l {
		goto f
	}
	o = n >> 5
g:
	y = Fn26644(m, c, l, o, 23948132, 0, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e|f == 0 {
		goto b
	}
	if int32(uint32(l0)>>(uint(i)%32)) != 0 {
		goto h
	}
	D = 43
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(D)
	E = Fn26628(m, c, b+14, 0, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	G = base.I32_rem_u_s(e, int32(100))
	H = base.I32_div_u_s(G, int32(10))
	I = H | 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(I)
	J = Fn26628(m, c, b+14, 0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = base.I32_rem_u_s(e, int32(10))
	N = L | 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(N)
	O = Fn26628(m, c, b+14, 0, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(Q)
	R = Fn26628(m, c, b+14, 0, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = base.I32_rem_u_s(f, int32(100))
	U = base.I32_div_u_s(T, int32(10))
	V = U | 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(V)
	W = Fn26628(m, c, b+14, 0, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = base.I32_rem_u_s(f, int32(10))
	Z = Y | 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(Z)
	aa = Fn26628(m, c, b+14, 0, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	ac = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ac)
	ad = Fn26628(m, c, b+14, 0, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = base.I32_rem_u_s(g, int32(100))
	ag = base.I32_div_u_s(af, int32(10))
	ah = ag | 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ah)
	ai = Fn26628(m, c, b+14, 0, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = base.I32_rem_u_s(g, int32(10))
	al = ak | 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(al)
	am = Fn26628(m, c, b+14, 0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	h = Fn25405(m, 136)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if h != 0 {
		goto j
	}
c:
	ar = Fn26647(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.G0 = c - -64
	return h
d:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(w)
	goto e
f:
	o = x
	goto g
a:
	return 0
h:
	A = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(A)
	B = Fn26628(m, c, b+14, 0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	ap = Fn24556(m, h, l0, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, D, E, F, G, H, I, J, K, t, L, n, N, g int32
	var O, P, u, Q, o, R, S, e, i, p, j, T, U, V, W, X int32
	var Y, c, v, Z, aa, w, ab, ac, ad, ae, af, x, ag, ah, y, ai int32
	var h, aj, z, ak, k, al, A, am, q, an, ao, l int32
	var ap, r, f, d, s, aq int64
	_, _, _ = I, Z, an
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Fn26919(m, C, base.I64_extend_i32_s(l1))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	F = Fn26916(m, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 32 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	t = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	ap = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	n = -1
	r = -1
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	g = Fn26916(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g != -1 {
		goto h
	}
	v = n
	s = r
i:
	Z = Fn23371(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if s < 0 {
		l = 0
		goto c
	}
	w = 1
	switch v - w {
	case 0:
		goto j
	case 1:
		l = w
		goto c
	default:
	}
k:
	l = 0
c:
	m.G0 = b + 16
	return l
a:
	return 0
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	I = Fn26915(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
h:
	if 65536 <= g {
		goto l
	}
	u = g
m:
	Q = Fn26065(m, b, u)
	a = m.M
	o = Q
n:
	if o < 2 {
		c = n
		d = r
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	f = Fn26918(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	p = i & 65535
	if i < 0 {
		goto o
	}
	if uint32(i) <= 16447 {
		goto p
	}
	if uint32(i) <= 32703 {
		goto q
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	c = X | Y<<16
	d = f
b:
	if o&1 != 0 {
		n = c
		r = d
		goto g
	}
	v = c
	s = d
	goto i
l:
	P = Fn26065(m, b, (int32(uint32(g)>>10)+55232)&65535)
	a = m.M
	if P&1 == 0 {
		o = 0
		goto n
	}
	u = g&1023 | 56320
	goto m
o:
	j = p & 32767
	if uint32(j) < 16384 {
		c = j
		d = f
		goto b
	}
	if j == 32767 {
		U = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
		V = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
		c = U | V<<16
		d = f
		goto b
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	c = T | j<<16 - 1073741824
	d = f
	goto b
p:
	c = int32(uint32(p)>>6) - 1
	d = f
	goto b
q:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	c = W | p<<10&33488896 - 16842752
	d = f
	goto b
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ac == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Fn26919(m, ad, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	x = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	aq = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	y = Fn26915(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if y == -1 {
		goto r
	}
	h = y
s:
	if 65536 <= h {
		goto t
	}
	z = h
u:
	ak = Fn26065(m, b, z)
	a = m.M
	k = ak
v:
	if k&1 == 0 {
		q = k
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	A = Fn26915(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if A != -1 {
		h = A
		goto s
	}
	q = k
d:
	an = Fn23371(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = base.B2i32(q != 0)
	goto c
r:
	q = 3
	goto d
t:
	aj = Fn26065(m, b, (int32(uint32(h)>>10)+55232)&65535)
	a = m.M
	if aj&1 == 0 {
		k = 0
		goto v
	}
	z = h&1023 | 56320
	goto u
}
func Fn25491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, an, b, ao, q, ap, aq, ar, as, at, au, av, z, A, r, s int32
	var h, l, B, C, D, E, F, G, H, I, J, K, t, u, aw, v int32
	var ax, ay, w, az, L, aA, N, n, O, i, P, Q, R, S, e, T int32
	var U, x, y, V, aB, W, X, Y, Z, aa, ab, ac, c, d, ad, aC int32
	var ae, aD, af, aE, ag, aF, o, aG, aH, aI, aJ, ah, j, ai, aj, ak int32
	var al, f, aK, aL, aM, am, aN, aO, p, aP, aQ, aR, k int32
	var aS int64
	g = 0
	an = m.G0
	b = an - 128
	m.G0 = b
	if l5 == g {
		k = g
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ao {
		k = g
		goto b
	}
	if 0 <= l4 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	k = g
b:
	m.G0 = b + 128
	return k
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 81
	if l1 == q {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ap == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	aq = Fn27955(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	aS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = aS
	Fn26427(m, b+16, l0, b, l5)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn25392(m, b+72, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if at == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25407(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	if l1 == 0 {
		goto o
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if A != 0 {
		goto p
	}
	I = z
q:
	if I&255 != 0 {
		goto r
	}
	J = 0
s:
	K = J
t:
	t = K
h:
	if t == 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = Fn25487(m, 8764595, l2, 23950016, l1, am, am, l3, l4, l5)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	p = aN
i:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if aP == 0 {
		k = p
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn25407(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	k = p
	goto b
m:
	if l3 != 0 {
		goto g
	}
	if l4 == 0 {
		goto g
	}
	goto n
a:
	return 0
o:
	t = -1
	goto h
p:
	r = l1 + 1
	s = 23949997
	h = z
	l = A
v:
	if h&255 == 0 {
		goto w
	}
	if uint32((l-65)&255) < 26 {
		goto x
	}
	B = l
y:
	C = 255
	if uint32((h-65)&C) < 26 {
		goto z
	}
	D = h
A:
	E = B&C - D&255
	if E != 0 {
		K = E
		goto t
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	H = 1
	if G != 0 {
		r = r + H
		s = s + H
		h = F
		l = G
		goto v
	}
	I = F
	goto q
w:
	t = 1
	goto h
x:
	B = l | 32
	goto y
z:
	D = h | 32
	goto A
r:
	J = -1
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	u = Fn26784(m, 8581621, l2, l5)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	v = Fn26792(m, u, 23950005, 0, l5)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w = Fn26786(m, v, ay, 0, l5)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = Fn26782(m, w, 1, b+16, l5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < N {
		goto B
	}
C:
	if L != 0 {
		goto D
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if e <= l4 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	f = e
c:
	if w != 0 {
		goto F
	}
G:
	if v != 0 {
		goto H
	}
j:
	if u == 0 {
		p = f
		goto i
	}
	Fn26767(m, u)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	p = f
	goto i
B:
	if N != 2 {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -127
	goto C
D:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if !(n <= l4) {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 15
		f = n
		goto c
	}
	if n <= 0 {
		goto k
	}
	O = n << 1
	if O == 0 {
		goto k
	}
	base.MemoryCopy(m, l3, L, O)
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l5 == 0 {
		goto d
	}
	if i < 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < P {
		goto d
	}
	if i < l4 {
		goto I
	}
	if l4 == i {
		goto J
	}
	R = 15
K:
	S = R
L:
	*(*int32)(unsafe.Add(a, uint32(l5))) = S
d:
	f = i
	goto c
I:
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+i<<1))) = uint16(Q)
	if P == -124 {
		S = Q
		goto L
	}
	goto d
J:
	R = -124
	goto K
E:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e <= 0 {
		goto l
	}
	U = e & 7
	if U == 0 {
		goto M
	}
	x = T
	y = l3
	V = U
N:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aB)
	W = y + 2
	X = 1
	Y = x + X
	Z = V - X
	if Z != 0 {
		x = Y
		y = W
		V = Z
		goto N
	}
	aa = Y
	ab = W
	ac = e & -8
O:
	if uint32(e) < 8 {
		goto l
	}
	c = aa
	d = ab
	ad = ac + 8
P:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aC)
	ae = 2
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	*(*uint16)(unsafe.Add(a, uint32(d+ae))) = uint16(aD)
	af = 4
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c+ae))))
	*(*uint16)(unsafe.Add(a, uint32(d+af))) = uint16(aE)
	ag = 6
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*uint16)(unsafe.Add(a, uint32(d+ag))) = uint16(aF)
	o = 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+af))))
	*(*uint16)(unsafe.Add(a, uint32(d+o))) = uint16(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+ag))))
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(aJ)
	ah = ad - o
	if o < ah {
		c = c + o
		d = d + 16
		ad = ah
		goto P
	}
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if l5 == 0 {
		goto e
	}
	if j < 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < ai {
		goto e
	}
	if j < l4 {
		goto Q
	}
	if l4 == j {
		goto R
	}
	ak = 15
S:
	al = ak
T:
	*(*int32)(unsafe.Add(a, uint32(l5))) = al
e:
	f = j
	goto c
M:
	aa = T
	ab = l3
	ac = e
	goto O
Q:
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+j<<1))) = uint16(aj)
	if ai == -124 {
		al = aj
		goto T
	}
	goto e
R:
	ak = -124
	goto S
F:
	Fn26767(m, w)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto G
H:
	Fn26767(m, v)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn26279(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, d, i, j, e, b, O, t, y, P, z, u, c, k, f, A int32
	var Q, B, v, l, n, C, D, p, E, F, o, G, H, I, g, q int32
	var R, S, h, w, J, x, K, L, r, s int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = N - d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = int32(*(*int8)(unsafe.Add(a, uint32(b)+36)))
	if O <= 0 {
		c = e
		k = i
		f = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if t == 0 {
		c = e
		k = i
		f = d
		goto a
	}
	if uint32(j) <= uint32(e) {
		c = e
		k = i
		f = d
		goto a
	}
	if i == 0 {
		goto g
	}
	if t&-2 != 194 {
		goto c
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -65 < y {
		goto c
	}
	P = y | t<<6
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(P)
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	u = 1
	c = e + u
	k = i - u
	f = d + u
a:
	if uint32(c) < uint32(j) {
		goto h
	}
	v = j
i:
	if uint32(c) < uint32(v) {
		goto j
	}
	g = c
	q = f
k:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < R {
		r = g
		s = q
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(S) <= uint32(g) {
		r = g
		s = q
		goto b
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(h)
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h & 255
	if 0 <= h {
		x = w
		goto d
	}
	if 50 < uint32((h+62)&255) {
		x = 0
		goto d
	}
	if 4294967279 < uint32(h) {
		goto l
	}
	J = 2
m:
	x = base.B2i32(4294967263 < uint32(h)) + J
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	r = g + w
	s = q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -127
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	return
h:
	A = j - 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32((Q+62)&255) < 51 {
		goto n
	}
	B = j
o:
	v = B
	goto i
n:
	B = A
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	r = K
	s = L
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l2))) = -127
	return
j:
	if k <= 0 {
		K = c
		L = f
		goto e
	}
	l = c
	n = f
	C = k + 1
p:
	D = l + 1
	p = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 0 <= p {
		goto q
	}
	if p&-2 != -62 {
		goto f
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if -65 < E {
		goto f
	}
	F = E | p<<6
	o = l + 2
r:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(F)
	if uint32(o) < uint32(v) {
		goto s
	}
	g = o
	q = n + 1
	goto k
q:
	F = p
	o = D
	goto r
s:
	G = 1
	H = n + G
	I = C - G
	if I < 2 {
		K = o
		L = H
		goto e
	}
	l = o
	n = H
	C = I
	goto p
l:
	J = 3
	goto m
}
func Fn26591(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, B, C, o, b, D, e, E, F, f, g, G, c, h, H int32
	var I, J, K, p, i, q, j, r, k, s, l, t, n, u, L, v int32
	var N, O, P, Q, R, S, T, U, w, V, x, W, y int32
	var d int64
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 0 {
		goto g
	}
	y = 0
h:
	return y
g:
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	if A == 2 {
		goto c
	}
	B = Fn26496(m, 25707792)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o <= 0 {
		goto i
	}
	w = o
j:
	*(*int32)(unsafe.Add(a, _consts[90])) = w
	Fn26497(m, 25707792)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	W = *(*int32)(unsafe.Add(a, _consts[91]))
	y = W
	goto h
c:
	x = *(*int32)(unsafe.Add(a, _consts[90]))
	if x <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	goto d
a:
	return 0
i:
	b = Fn25405(m, 32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	e = Fn26350(m, 0, 8429849, 8729266, 18076, b, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < F {
		goto b
	}
	f = 0
	if e == f {
		c = f
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g == 0 {
		c = f
		goto e
	}
	G = Fn26336(m, g)
	a = m.M
	c = G + g
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h <= 39 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = Fn26315(m, 0, 2, c+h, H-h, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < K {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p < i {
		goto m
	}
	q = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i < j {
		goto o
	}
	r = 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j < k {
		goto q
	}
	s = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k < l {
		goto s
	}
	t = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l < n {
		goto u
	}
	u = 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	L = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if n < L {
		goto w
	}
	v = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
b:
	*(*int32)(unsafe.Add(a, _consts[91])) = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N <= 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn26356(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn25407(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn24872(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = 0
f:
	Fn26125(m, 20, 18075)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = U
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, _consts[91])) = 0
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto b
m:
	q = c + p
	goto n
o:
	r = c + i
	goto p
q:
	s = c + j
	goto r
s:
	t = c + k
	goto t
u:
	u = c + l
	goto v
w:
	v = c + n
	goto x
}
func Fn26950(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var v, aE, J, n, U, aF, aG, K, w, o, L, x, aH, V, aI, aJ int32
	var aK, W, y, X, aL, aM, Y, aN, aO, N, Z, h, i, aa, p, aP int32
	var q, z, O, aQ, A, aR, ab, ac, c, d, P, ad, aS, ae, af, ag int32
	var e, j, r, ah, aT, aU, Q, B, s, R, C, aV, ai, aW, aX, aY int32
	var aj, D, ak, aZ, a0, al, a1, a2, S, am, an, ao, ap, aq int32
	var ar, as, at, k, E, t, F, au, f, a3, av, aw, ax, ay, T, az int64
	var G, b, a4, aA, aB, aC, l, H, u, I, aD, g, a5 int64
	_ = aP
	v = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aE <= v {
		goto l
	}
	aq = v
m:
	return aq
l:
	if l4 < 0 {
		goto g
	}
	if l2 < l1 {
		goto g
	}
	J = 0
	if base.B2i32(l3 == J)&base.B2i32(l4 != J) == J {
		goto n
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	return 0
n:
	ar = 0
	if l1 < ar {
		f = ar
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	as = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if l1 < as {
		goto o
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 <= at {
		f = at
		goto a
	}
	K = base.I32_wrap_i64(l1)
	if 2147483615 < uint64(l1) {
		goto p
	}
	w = K + 32
q:
	o = base.I32_wrap_i64(as)
	if o < w {
		goto r
	}
	y = o
s:
	if l1 == 0 {
		t = l1
		goto h
	}
	X = n + K<<1
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if aL&-1024 != 56320 {
		t = l1
		goto h
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(X-2))))
	t = l1 - base.I64_extend_i32_u(base.B2i32(aM&64512 == 55296))
h:
	if y == 2147483647 {
		goto t
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(n+y<<1-2))))
	N = y - base.B2i32(aO&64512 == 55296)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(N)
	f = t
a:
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(f)
	a3 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if !(f < a3) {
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	i = base.I32_wrap_i64(av)
	if 0 <= i {
		goto u
	}
	ay = 0
	if ay < l2 {
		goto v
	}
	T = ay
w:
	if 2147483647 <= T {
		goto x
	}
	az = T
y:
	p = base.I32_wrap_i64(az)
z:
	if p <= h {
		goto A
	}
	aP = base.B2i32(0 <= i)
	G = base.I64_extend_i32_s(h)
	q = v
	z = Z + h<<1
	O = l3
B:
	if 0 <= i {
		goto i
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aQ != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = G
	A = q + h
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A
	c = q
	d = A
	P = A
j:
	if d <= 0 {
		e = c
		j = d
		goto c
	}
	if uint32(P) <= uint32(d) {
		e = c
		j = d
		goto c
	}
	ad = Z + d<<1
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ad-2))))
	if aS&-1024 != 55296 {
		e = c
		j = d
		goto c
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if ae&64512 != 56320 {
		e = c
		j = d
		goto c
	}
	if c < l4 {
		goto C
	}
	ag = c
D:
	e = ag
	j = d + 1
c:
	b = base.I64_extend_i32_s(j)
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if b <= a4 {
		goto E
	}
	aA = 0
	if b < aA {
		g = aA
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if b < aB {
		goto F
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 <= aC {
		g = aC
		goto b
	}
	Q = base.I32_wrap_i64(b)
	if 2147483615 < uint64(b) {
		goto G
	}
	B = Q + 32
H:
	s = base.I32_wrap_i64(aB)
	if s < B {
		goto I
	}
	D = s
J:
	if b == 0 {
		u = b
		goto k
	}
	ak = r + Q<<1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if aZ&-1024 != 56320 {
		u = b
		goto k
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ak-2))))
	u = b - base.I64_extend_i32_u(base.B2i32(a0&64512 == 55296))
k:
	if D == 2147483647 {
		goto K
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(r+D<<1-2))))
	S = D - base.B2i32(a2&64512 == 55296)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_s(S)
	g = u
b:
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(g)
	a5 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if !(g < a5) {
	}
L:
	if l5 == 0 {
		goto d
	}
	if e < 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < am {
		goto d
	}
	if e < l4 {
		goto M
	}
	if l4 == e {
		goto N
	}
	ao = 15
O:
	ap = ao
P:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ap
d:
	aq = e
	goto m
o:
	if l1 == 0 {
		goto Q
	}
	U = n + base.I32_wrap_i64(l1)<<1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if aF&-1024 != 56320 {
		goto R
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(U-2))))
	f = l1 - base.I64_extend_i32_u(base.B2i32(aG&64512 == 55296))
	goto a
Q:
	f = l1
	goto a
R:
	f = l1
	goto a
p:
	w = 2147483647
	goto q
r:
	L = n + o<<1
	x = o
	k = base.I64_extend_i32_s(o)
S:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if aH == 0 {
		goto T
	}
	W = x + 1
	if w != W {
		L = L + 2
		x = W
		k = k + 1
		goto S
	}
	y = w
	goto s
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	if k <= l1 {
		E = k
		goto e
	}
	if l1 == 0 {
		E = l1
		goto e
	}
	V = n + K<<1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if aI&-1024 != 56320 {
		E = l1
		goto e
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(V-2))))
	E = l1 - base.I64_extend_i32_u(base.B2i32(aJ&64512 == 55296))
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK & -3
	f = E
	goto a
t:
	Y = 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Y
	F = 2147483647
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN & -3
	if F <= t {
		goto U
	}
	au = t
V:
	f = au
	goto a
U:
	au = F
	goto V
u:
	aw = av & 2147483647
	if uint64(l2) < uint64(aw) {
		goto W
	}
	ax = aw
X:
	if 0 <= l2 {
		goto Y
	}
	aa = 0
Z:
	p = aa
	goto z
W:
	ax = l2
	goto X
Y:
	aa = base.I32_wrap_i64(ax)
	goto Z
v:
	T = l2
	goto w
x:
	az = 2147483647
	goto y
A:
	c = v
	d = h
	P = i
	goto j
aa:
	c = p - h
	d = p
	P = i
	goto j
i:
	if q < l4 {
		goto ab
	}
	if 0 <= i {
		goto ac
	}
ad:
	ab = 2
	ac = q + 1
	if h-p+ac != 0 {
		G = G + 1
		q = ac
		z = z + ab
		O = O + ab
		goto B
	}
ac:
	goto aa
ab:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(aR)
	goto ad
C:
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(l3+c<<(uint(af)%32)))) = uint16(ae)
	ag = c + af
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	goto L
F:
	if b == 0 {
		goto ae
	}
	ah = r + base.I32_wrap_i64(b)<<1
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if aT&-1024 != 56320 {
		goto af
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ah-2))))
	g = b - base.I64_extend_i32_u(base.B2i32(aU&64512 == 55296))
	goto b
ae:
	g = b
	goto b
af:
	g = b
	goto b
G:
	B = 2147483647
	goto H
I:
	R = r + s<<1
	C = s
	l = base.I64_extend_i32_s(s)
ag:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if aV == 0 {
		goto ah
	}
	aj = C + 1
	if B != aj {
		R = R + 2
		C = aj
		l = l + 1
		goto ag
	}
	D = B
	goto J
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	if l <= b {
		H = l
		goto f
	}
	if b == 0 {
		H = b
		goto f
	}
	ai = r + Q<<1
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if aW&-1024 != 56320 {
		H = b
		goto f
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ai-2))))
	H = b - base.I64_extend_i32_u(base.B2i32(aX&64512 == 55296))
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY & -3
	g = H
	goto b
K:
	al = 2147483647
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = al
	I = 2147483647
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = al
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a1 & -3
	if I <= u {
		goto ai
	}
	aD = u
aj:
	g = aD
	goto b
ai:
	aD = I
	goto aj
M:
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+e<<1))) = uint16(an)
	if am == -124 {
		ap = an
		goto P
	}
	goto d
N:
	ao = -124
	goto O
}
func Fn27134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, Q, R, v, D, E, e, F, G, w, b, n, H, f, I int32
	var x, J, S, g, o, T, p, y, q, K, r, h, d, i, z, L int32
	var A, N, O, B, C, j, k, s, t, P, u int32
	c = 0
	if l0 == c {
		u = c
		goto a
	}
	l = Fn27955(m, l0)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q != 92 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if R != 120 {
		goto d
	}
	v = 1
	D = int32(uint32(l-2) >> (uint(v) % 32))
	if uint32(D) <= uint32(v) {
		goto h
	}
	E = D
i:
	e = Fn27977(m, E)
	a = m.M
	if e == 0 {
		u = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if F != 0 {
		goto j
	}
	K = e
k:
	s = K - e
	t = e
e:
	P = Fn27980(m, t, s+1)
	a = m.M
	if P == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	u = P
a:
	return u
d:
	r = Fn27977(m, l+1)
	a = m.M
	if r == 0 {
		u = c
		goto a
	}
	if l == 0 {
		s = c
		t = r
		goto e
	}
	h = c
	d = c
m:
	i = h + 1
	z = l0 + h
	L = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if L != 92 {
		B = L
		C = i
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i))))
	if A == 92 {
		goto n
	}
	if A&252 != 48 {
		goto o
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(z+2))))
	if N&248 != 48 {
		goto p
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	if O&248 != 48 {
		goto q
	}
	B = A<<6 + N<<3 + O + 80
	C = h + 4
f:
	*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(B)
	j = C
	k = d + 1
b:
	if uint32(j) < uint32(l) {
		h = j
		d = k
		goto m
	}
	s = k
	t = r
	goto e
h:
	E = v
	goto i
j:
	G = F
	w = l0 + 2
	b = e
r:
	n = w + 1
	H = G & 255
	if 126 < uint32(H) {
		goto s
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if f == 0 {
		goto t
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[92]))))
	if I == 255 {
		goto u
	}
	x = w + 2
	if 126 < uint32(f) {
		g = x
		o = b
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[92]))))
	if J == 255 {
		g = x
		o = b
		goto c
	}
	S = J | I<<4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	g = x
	o = b + 1
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	p = T
	y = g
	q = o
g:
	if p&255 != 0 {
		G = p
		w = y
		b = q
		goto r
	}
	K = q
	goto k
s:
	g = n
	o = b
	goto c
t:
	p = f
	y = n
	q = b
	goto g
u:
	p = f
	y = n
	q = b
	goto g
n:
	B = 92
	C = h + 2
	goto f
o:
	j = i
	k = d
	goto b
p:
	j = i
	k = d
	goto b
q:
	j = i
	k = d
	goto b
l:
	Fn27978(m, t)
	a = m.M
	return 0
}
func Fn27392(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, B, x, q, C, y, r, g, D, h, i, j, k, l, E, n int64
	var s, F, G, H, I, J, aI, aJ, aK, K, L, N, aL int64
	var O, z, aM, P, Q, aN, aO, R, aP, aQ, aR, aS, aT, S, T, U int32
	var V, t, d, W, X, Y, Z, aa, aU, c, aV, ab, aW, aX, aY, ac int32
	var ad, ae, af, ag, ah, ai, aZ, a0, a1, a2, aj, b, ak, al, A, am int32
	var an, e, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, o, az, u int32
	var aA, aB, a3, aC, aD, aE, aF, aG, a4, p, f, a5, v, a6, a7, a8 int32
	var aH int32
	w = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if w != 0 {
		O = l0 - -64
		z = base.I32_wrap_i64(w)
		aM = 1
		*(*uint8)(unsafe.Add(a, uint32(O+z))) = uint8(aM)
		if 15 < uint64(w+1) {
		} else {
			P = 15 - z
			if P == 0 {
			} else {
				base.MemoryFill(m, l0+z+65, int32(0), P)
			}
		}
		Q = l0 + 80
		aN = 1
		*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aN)
		aO = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
		if aO != 0 {
			R = 0
		} else {
			R = 16777216
		}
		aP = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		aQ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		aR = *(*int32)(unsafe.Add(a, uint32(l0+28)))
		aS = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		aT = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		S = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		B = base.I64_extend_i32_u(T)
		U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		x = base.I64_extend_i32_u(U)
		V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		q = base.I64_extend_i32_u(V)
		t = 5
		C = base.I64_extend_i32_u(U * t)
		y = base.I64_extend_i32_u(T * t)
		r = base.I64_extend_i32_u(S * t)
		g = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
		d = O
		D = 16
		W = aT
		X = aP
		Y = aQ
		Z = aR
		aa = aS
		for {
			aU = *(*int32)(unsafe.Add(a, uint32(d+3)))
			c = 67108863
			h = base.I64_extend_i32_u(int32(uint32(aU)>>2)&c + aa)
			aV = *(*int32)(unsafe.Add(a, uint32(d)))
			i = base.I64_extend_i32_u(aV&c + W)
			ab = 6
			aW = *(*int32)(unsafe.Add(a, uint32(d+ab)))
			j = base.I64_extend_i32_u(int32(uint32(aW)>>4)&c + Z)
			aX = *(*int32)(unsafe.Add(a, uint32(d+9)))
			k = base.I64_extend_i32_u(int32(uint32(aX)>>(uint(ab)%32)) + Y)
			aY = *(*int32)(unsafe.Add(a, uint32(d+12)))
			l = base.I64_extend_i32_u(X + R + int32(uint32(aY)>>8))
			E = h*r + i*g + j*y + k*C + l*base.I64_extend_i32_u(V*t)
			n = 26
			s = 4294967295
			F = h*g + i*q + j*r + k*y + l*C + int64(uint64(E)>>(uint(n)%64))&s
			G = h*q + i*x + j*g + k*r + l*y + int64(uint64(F)>>(uint(n)%64))&s
			H = h*x + i*B + j*q + k*g + l*r + int64(uint64(G)>>(uint(n)%64))&s
			I = h*B + i*base.I64_extend_i32_u(S) + j*x + k*q + l*g + int64(uint64(H)>>(uint(n)%64))&s
			ac = base.I32_wrap_i64(int64(uint64(I)>>(uint(n)%64)))*5 + base.I32_wrap_i64(E)&c
			ad = int32(uint32(ac)>>26) + base.I32_wrap_i64(F)&c
			ae = base.I32_wrap_i64(G) & c
			af = base.I32_wrap_i64(H) & c
			ag = base.I32_wrap_i64(I) & c
			ah = ac & c
			J = D - 16
			if 15 < uint64(J) {
				d = d + 16
				D = J
				W = ah
				X = ag
				Y = af
				Z = ae
				aa = ad
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l0+36))) = ag
		*(*int32)(unsafe.Add(a, uint32(l0+32))) = af
		*(*int32)(unsafe.Add(a, uint32(l0+28))) = ae
		*(*int32)(unsafe.Add(a, uint32(l0+24))) = ad
		*(*int32)(unsafe.Add(a, uint32(l0+20))) = ah
	} else {
	}
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(l0+52))))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(l0+48))))
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(l0+44))))
	ai = 20
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	b = 26
	ak = a2 + int32(uint32(aj)>>(uint(b)%32))
	al = a1 + int32(uint32(ak)>>(uint(b)%32))
	A = a0 + int32(uint32(al)>>(uint(b)%32))
	am = 5
	an = aZ + int32(uint32(A)>>(uint(b)%32))*am
	e = 67108863
	ao = an & e
	ap = ao + am
	aq = aj&e + int32(uint32(an)>>(uint(b)%32))
	ar = int32(uint32(ap)>>(uint(b)%32)) + aq
	as = ak & e
	at = int32(uint32(ar)>>(uint(b)%32)) + as
	au = al & e
	av = int32(uint32(at)>>(uint(b)%32)) + au
	aw = int32(uint32(av)>>(uint(b)%32)) + A&e
	ax = aw - 67108864
	ay = 31
	o = ax >> (uint(ay) % 32)
	az = int32(uint32(ax)>>(uint(ay)%32)) - 1
	u = az & e
	aA = o&aq | u&ar
	aB = aA<<(uint(b)%32) | (u&ap | o&ao)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aC = aB + a3
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	aD = o&as | u&at
	K = base.I64_extend_i32_u(base.B2i32(uint32(aC) < uint32(aB))) + (aK + base.I64_extend_i32_u(int32(uint32(aA)>>6)|aD<<(uint(ai)%32)))
	*(*uint32)(unsafe.Add(a, uint32(l1+4))) = uint32(K)
	aE = 8
	aF = o&au | u&av
	aG = 12
	L = 32
	N = aJ + base.I64_extend_i32_u(aF<<14|int32(uint32(aD)>>(uint(aG)%32))) + int64(uint64(K)>>(uint(L)%64))
	*(*uint32)(unsafe.Add(a, uint32(l1+aE))) = uint32(N)
	aL = aI + base.I64_extend_i32_u((az&aw|o&A)<<(uint(aE)%32)|int32(uint32(aF)>>18)) + int64(uint64(N)>>(uint(L)%64))
	*(*uint32)(unsafe.Add(a, uint32(l1+aG))) = uint32(aL)
	a4 = m.G0
	p = a4 - 16
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l0
	f = 0
	for {
		a5 = *(*int32)(unsafe.Add(a, uint32(p)+12))
		v = 0
		*(*uint8)(unsafe.Add(a, uint32(a5+f))) = uint8(v)
		a6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
		*(*uint8)(unsafe.Add(a, uint32(a6+f+1))) = uint8(v)
		a7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
		*(*uint8)(unsafe.Add(a, uint32(a7+f+2))) = uint8(v)
		a8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
		*(*uint8)(unsafe.Add(a, uint32(a8+f+3))) = uint8(v)
		aH = f + 4
		if 88 != aH {
			f = aH
			continue
		}
		break
		break
	}
	return
}
func Fn27959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, L, r, s, h, N, t, O, u, v, i, P, w, Q, j int32
	var x, k, R, y, S, z, T, b, c, d, g, ad, A, l, n, B int32
	var U, C, V, W, D, o, p, E, X, Y, Z, F, q, G, aa, H int32
	var ab, ac, I, e, f int32
	if (l0^l1)&3 != 0 {
		goto h
	}
	J = 0
	K = base.B2i32(l2 != J)
	if l1&3 == J {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	if L == 0 {
		goto k
	}
	r = 1
	s = l0 + r
	h = l2 - r
	N = 0
	t = l1 + r
	if t&3 == N {
		goto c
	}
	if h == 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(O)
	if O == 0 {
		e = h
		f = s
		goto a
	}
	u = 2
	v = l0 + u
	i = l2 - u
	P = 0
	w = l1 + u
	if w&3 == P {
		goto d
	}
	if i == 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(Q)
	if Q == 0 {
		e = i
		f = v
		goto a
	}
	j = 3
	x = l0 + j
	k = l2 - j
	R = 0
	y = l1 + j
	if y&j == R {
		goto e
	}
	if k == 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(S)
	if S == 0 {
		e = k
		f = x
		goto a
	}
	z = 4
	T = l2 - z
	b = T
	c = l0 + z
	d = l1 + z
	g = base.B2i32(T != 0)
b:
	if g == 0 {
		I = c
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ad == 0 {
		goto l
	}
	if uint32(b) < 4 {
		o = b
		p = c
		E = d
		goto g
	}
	A = b
	l = c
	n = d
m:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	U = -2139062144
	if (16843008-B|B)&U != U {
		X = A
		Y = l
		Z = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	C = 4
	V = l + C
	W = n + C
	D = A - C
	if 3 < uint32(D) {
		A = D
		l = V
		n = W
		goto m
	}
	o = D
	p = V
	E = W
g:
	if o == 0 {
		I = p
		goto f
	}
	X = o
	Y = p
	Z = E
n:
	F = X
	q = Y
	G = Z
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aa)
	if aa == 0 {
		goto p
	}
	H = 1
	ab = q + H
	ac = F - H
	if ac != 0 {
		F = ac
		q = ab
		G = G + H
		goto o
	}
	I = ab
f:
	e = 0
	f = I
a:
	if e != 0 {
		goto q
	}
r:
	return l0
h:
	o = l2
	p = l0
	E = l1
	goto g
i:
	b = l2
	c = l0
	d = l1
	g = K
	goto b
j:
	b = l2
	c = l0
	d = l1
	g = K
	goto b
k:
	e = l2
	f = l0
	goto a
c:
	b = h
	c = s
	d = t
	g = base.B2i32(h != N)
	goto b
d:
	b = i
	c = v
	d = w
	g = base.B2i32(i != P)
	goto b
e:
	b = k
	c = x
	d = y
	g = base.B2i32(k != R)
	goto b
l:
	e = b
	f = c
	goto a
p:
	e = F
	f = q
	goto a
q:
	base.MemoryFill(m, f, int32(0), e)
	goto r
}
