//go:build !arm64 && !amd64

package p131

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p130"
	"unsafe"
)

func Fn929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, b, x, y, k, l, c, aa, z, ab, s, n, t, u, ac, ad int32
	var A, ae, af, ag, ah, ai, B, C, D, i, aj, ak, v, al, am, an int32
	var ao, E, F, ap, aq, ar, as, G, H, at, I, au, av, d, aw, o int32
	var J, ax, ay, az, p, K, w, L, N, aA, e, f, aB, O, P, j int32
	var aC, aD, aE, aF, Q, R, S, T, U, aG, V, aH, aI, g, aJ, q int32
	var W, aK, aL, X, aM, aN, aO, Y, Z, h int32
	r = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == r {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x == 0 {
		goto h
	}
	y = x
	k = r
	l = 1
i:
	c = Fn9145(m, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z == 0 {
		e = k
		f = l
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if ab != 0 {
		e = k
		f = l
		goto c
	}
	s = z
	n = 0
	t = k
	u = l
j:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	switch ac {
	case 0:
		goto k
	case 1:
		B = s
		goto d
	default:
	}
	e = s + t
	f = u
c:
	Fn9147(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O != 0 {
		y = O
		k = e
		l = f
		goto i
	}
	P = e
	j = f
l:
	if l5&2 == 0 {
		h = j
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if aC != 1 {
		h = j
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	if aD != 0 {
		h = j
		goto b
	}
	aE = Fn12126(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(R) <= uint32(Q) {
		h = j
		goto b
	}
	S = R
	T = Q
	U = aE
m:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	V = S - T
	aH = Fn9495(m, aG, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	g = Fn9144(m, l0, aH, V, 1, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if g != q {
		goto n
	}
o:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	X = 2
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	if U|aM != 0 {
		h = X
		goto b
	}
	aN = Fn12126(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(Y) < uint32(Z) {
		S = Z
		T = Y
		U = aN
		goto m
	}
	h = X
b:
	if l4 != 0 {
		goto p
	}
q:
	return h
g:
	return 0
h:
	P = r
	j = 1
	goto l
a:
	return 0
r:
	e = w
	f = p
	goto c
d:
	C = B - n
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(C) < uint32(D) {
		goto s
	}
	i = D
t:
	if i != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	v = Fn12126(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = base.B2i32(v != 4)
	if am == 0 {
		goto w
	}
	if v == 0 {
		goto e
	}
	F = 0
	Fn8924(m, F, 8, 8924762, F)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn9147(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return 0
x:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = ai
	goto d
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	A = 1
	ae = Fn12124(m, b, int32(uint32(ad)>>(uint(A)%32))&A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto x
	}
	Fn9147(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return 0
s:
	i = C
	goto t
u:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, aj, ak+n, i)
	goto v
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(H) < uint32(G) {
		goto y
	}
	if v != 4 {
		p = u
		goto f
	}
	Fn9147(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return 2
w:
	Fn12127(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if ao&1 != 0 {
		goto z
	}
	E = 2
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(E)
	goto e
z:
	E = 0
	goto A
f:
	K = i - ar
	w = K + t
	L = K + n
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(N) <= uint32(L) {
		e = w
		f = p
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	if aA == 0 {
		s = N
		n = L
		t = w
		u = p
		goto j
	}
	goto r
y:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	I = G - H
	au = Fn9495(m, at, I)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = Fn9144(m, l0, au, I, 1, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d != o {
		goto B
	}
C:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	p = 2
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	if o != 0 {
		goto D
	}
	J = l3
E:
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	goto C
D:
	J = o
	goto E
n:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	if q != 0 {
		goto F
	}
	W = l3
G:
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = g
	goto o
F:
	W = q
	goto G
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = P
	goto q
}
func Fn996(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, D, E, b, F, G, H, I, J, K, L, N, O, P, Q int32
	var d, f, R, S, T, U, g, V, W, X, h, i, Y, j, k, Z int32
	var l, n, aa, o, p, ab, q, ac, ad, r, s, e, ae, t, af, ag int32
	var u, v, ah, ai, aj, ak, w, x, al, am, an, ao, y, z, ap, aq int32
	var ar, as, A, B, at int32
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto c
	}
	b = Fn21954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	G = Fn11253(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9572(m, l1, 8617201, 14, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9572(m, l1, 8849653, 3, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9572(m, l1, 8544423, 8, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11256(m, 29)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	d = -232
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	R = Fn27955(m, f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9574(m, c, f, R, base.B2i32(S&T != 0))
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = d + 8
	if g != 0 {
		d = g
		goto e
	}
	Fn9579(m, l1, 8442193, 12, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9572(m, l1, 8617197, 18, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		goto f
	}
	i = 9355702
g:
	Fn9577(m, l1, 8670099, 7, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != 0 {
		goto h
	}
	k = 9355702
i:
	Fn9577(m, l1, 8439047, 4, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l != 0 {
		goto j
	}
	n = 9355702
k:
	Fn9577(m, l1, 8668461, 11, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o != 0 {
		goto l
	}
	p = 9355702
m:
	Fn9577(m, l1, 8668212, 12, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ac = Fn11253(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		goto n
	}
o:
	Fn9579(m, l1, 8532028, 9, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if ag == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if u != 0 {
		goto p
	}
	v = 9355702
q:
	Fn9577(m, l1, 8544598, 4, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9572(m, l1, 8690531, 8, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(ak) < 2 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w != 0 {
		goto r
	}
	x = 9355702
s:
	Fn9577(m, l1, 8687624, 6, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(am) < 3 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9572(m, l1, 8690540, 13, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y != 0 {
		goto t
	}
	z = 9355702
u:
	Fn9577(m, l1, 8668551, 14, z)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(aq) < 4 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9572(m, l1, 8690554, 14, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A != 0 {
		goto v
	}
	B = 9355702
w:
	Fn9577(m, l1, 8668536, 14, B)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	Fn9523(m)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	i = h
	goto g
h:
	k = j
	goto i
j:
	n = l
	goto k
l:
	p = o
	goto m
n:
	s = r
	e = q + 4
x:
	Fn9592(m, c, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t != 0 {
		s = t
		e = e + 4
		goto x
	}
	goto o
p:
	v = u
	goto q
r:
	x = w
	goto s
t:
	z = y
	goto u
v:
	B = A
	goto w
}
func Fn1039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, I, af, i, ag, j, b, ah, ai, k, aj, J, ak, s, t, K int32
	var L, N, l, O, n, P, al, u, am, an, ao, f, c, ap, v, o int32
	var aq, Q, ar, w, x, R, S, T, p, U, q, V, as, y, z, d int32
	var at, A, g, au, av, W, aw, h, ax, ay, X, az, B, C, D, aA int32
	var e, aB, aC, Y, aD, aE, aF, E, Z, F, r, aG, aH, aI, G, aa int32
	var aJ, aK, aL, H, aM, ab, ac, ad, aN int32
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 2 {
		goto k
	}
	j = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 8 {
		goto l
	}
	u = b
m:
	if u == 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Fn9525(m, 3, 1, an+16, 0, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return
k:
	I = 2
	Fn9524(m, I, I)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = 0
	Fn9525(m, 1, i, i, i, i)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		return
	}
a:
	return
c:
	f = l0 - -64
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ap == 8 {
		goto o
	}
	H = c
p:
	if H == 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ab = 0
	ac = aM + 16
	ad = 3
r:
	Fn9525(m, ad, 2, ac, ab, f)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	return
l:
	if b == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if k == b {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aj&1 != 0 {
		goto s
	}
	N = k
t:
	l = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(l == b)
	if l == b {
		n = O
		goto d
	}
	if l != 0 {
		N = l
		goto t
	}
	n = O
d:
	P = n
u:
	if P != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	u = al
	goto m
s:
	J = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if J == 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)+288))
	s = ak
	t = J - 1
w:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == b)
	if K == b {
		n = L
		goto d
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto w
	}
	n = L
	goto d
v:
	P = 0
	goto u
n:
	Fn9525(m, 9, 1, 0, 18, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return
o:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		y = v
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if o == c {
		y = v
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aq&1 != 0 {
		goto x
	}
	T = o
y:
	p = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = base.B2i32(p == c)
	if p == c {
		q = U
		goto e
	}
	if p != 0 {
		T = p
		goto y
	}
	q = U
e:
	V = q
z:
	if V == 0 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	y = as
f:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	d = y - 504
	Fn981(m, d, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if g != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if h != 0 {
		goto D
	}
E:
	B = 0
	base.MemoryFill(m, d+192, B, int32(257))
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = B
	C = *(*int32)(unsafe.Add(a, uint32(z-56)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = m.G0
	e = aA - 16
	m.G0 = e
	aB = Fn21334(m, e+8, C, B, e+4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if C == 0 {
		goto g
	}
	if aB == 0 {
		goto g
	}
	Y = 2
	if D == 0 {
		E = Y
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if aD != -1059136595 {
		E = Y
		goto h
	}
	aE = Fn21631(m, C, D)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	E = aE
h:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
g:
	Z = e + 8
	F = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	if F == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if r == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if aG != 764702 {
		goto b
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(r)+84)))
	if uint32(aH) < uint32(F) {
		goto b
	}
	aI = F - 1
	*(*uint16)(unsafe.Add(a, uint32(r)+84)) = uint16(aI)
b:
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(z-4))) = G
	if G == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	return
A:
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	H = aL
	goto p
x:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if Q == 0 {
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+288))
	w = ar
	x = Q - 1
I:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == c)
	if R == c {
		q = S
		goto e
	}
	if x != 0 {
		w = w + 4
		x = x - 1
		goto I
	}
	q = S
	goto e
H:
	V = 0
	goto z
B:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if au&64 != 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	W = av - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto i
	}
	Fn9438(m, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 0
	goto C
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ax&64 != 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	X = ay - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto j
	}
	Fn9438(m, h)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 0
	goto E
F:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ + 1
	Fn11514(m, z-52, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto G
q:
	ab = 18
	ac = 0
	ad = 9
	goto r
}
func Fn1809(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, E, b, o, r, F, p, G, H, s, I, J, t, h, u, K int32
	var v, L, N, O, q, w, x, y, z, A, B, P, i, j, k, l int32
	var Q, d, n, R, f, g, S, C, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, D, e, ae, af, ag, ah, ai, aj int32
	_, _ = W, ab
	c = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 516
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-4) <= 4294967292 {
		goto i
	}
	p = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 4 {
		goto j
	}
	s = 1
	I = Fn9548(m, p, b+12, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto g
	}
	i = 9
	j = p
	k = s
	l = c
f:
	Fn9525(m, i, k, 0, l, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch S {
	case 0:
		goto k
	case 1:
		e = 25535872
		goto b
	case 2:
		goto l
	default:
	case 4:
		goto m
	case 5:
		goto n
	}
	Fn9533(m, 1, 8470052, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	if aj != 0 {
		goto c
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
e:
	if q != 0 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(n-512) < 12 {
		f = d
		g = c
		goto d
	}
	if n == 1024 {
		f = d
		g = c
		goto d
	}
	if uint32(n-256) < 22 {
		f = d
		g = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn8924(m, 0, 2, 8958707, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
q:
	d = base.B2i32(B != 0)
	goto e
r:
	d = 0
	goto e
i:
	r = 1
	Fn9524(m, r, 3)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		i = r
		j = c
		k = c
		l = c
		goto f
	}
a:
	return
g:
	t = 1
	if o == t {
		f = t
		g = c
		goto d
	}
	h = l0 - -64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if u != 7 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	q = O
t:
	w = 1
	if o != 3 {
		d = w
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if x == 3 {
		d = w
		goto e
	}
	y = 2
	if x == y {
		goto r
	}
	z = 3
	A = l0 + 80
	B = Fn9545(m, A, z)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if B != 2 {
		goto q
	}
	i = 9
	j = A
	k = z
	l = y
	goto f
j:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	goto g
h:
	q = 0
	goto t
s:
	if u == 4 {
		goto u
	}
	v = 2
	L = Fn9548(m, h, b+8, v)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
	i = 9
	j = h
	k = v
	l = 8
	goto f
u:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	goto h
p:
	f = d
	g = q
	goto d
b:
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	if ae != 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if af != 7 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1810(m, e, g, ag, l1, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
m:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if Y == 1 {
		goto v
	}
w:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if ad != 0 {
		goto x
	}
	D = 25633704
y:
	e = D
	goto b
n:
	C = 25535920
	T = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if T != 1 {
		e = C
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+292))
	W = Fn9854(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = C
	goto b
l:
	e = 25535888
	goto b
k:
	e = 25535856
	goto b
v:
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+296))
	ab = Fn9854(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto w
x:
	D = 25535904
	goto y
}
func Fn1865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, b, ad, I, ae, l, af, n, c, ag, ah, o, ai, J, aj, y int32
	var z, K, L, N, p, O, q, P, ak, A, al, am, an, B, ao, ap int32
	var aq, ar, Q, as, C, at, au, av, aw, R, ax, D, ay, az, aA, aB int32
	var S, aC, E, aD, aE, aF, aG, T, aH, r, aI, s, aJ, t, aK, u int32
	var aL, aM, e, U, aN, h, V, d, f, v, w, i, aO, aP, aQ, W int32
	var aR, X, aS, Y, aT, Z, F, g, j, x, aa, G, k, ab, H int32
	ac = m.G0
	b = ac - 80
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ad != 5 {
		goto l
	}
	n = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 8 {
		goto m
	}
	A = c
n:
	if A == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn9525(m, 3, 1, am+16, 0, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
l:
	I = 5
	Fn9524(m, I, I)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = 0
	Fn9525(m, 1, l, l, l, l)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	return
d:
	B = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 4 {
		goto p
	}
	aq = Fn9548(m, B, b+76, 2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto f
	}
	Q = 0
	Fn9525(m, 9, 2, Q, Q, B)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
m:
	if c == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if o == c {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ai&1 != 0 {
		goto q
	}
	N = o
r:
	p = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(p == c)
	if p == c {
		q = O
		goto e
	}
	if p != 0 {
		N = p
		goto r
	}
	q = O
e:
	P = q
s:
	if P != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, _consts[9]))
	A = ak
	goto n
q:
	J = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if J == 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+288))
	y = aj
	z = J - 1
u:
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	L = base.B2i32(K == c)
	if K == c {
		q = L
		goto e
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto u
	}
	q = L
	goto e
t:
	P = 0
	goto s
o:
	Fn9525(m, 9, 1, 0, 18, n)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
f:
	C = l0 + 80
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if at == 4 {
		goto v
	}
	av = Fn9548(m, C, b+72, 3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto g
	}
	R = 0
	Fn9525(m, 9, 3, R, R, C)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
p:
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	goto f
g:
	D = l0 + 96
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ay == 4 {
		goto w
	}
	aA = Fn9548(m, D, b+68, 4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto h
	}
	S = 0
	Fn9525(m, 9, 4, S, S, D)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
v:
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	goto g
h:
	E = l0 + 112
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aD == 4 {
		goto x
	}
	aF = Fn9548(m, E, b - -64, 5)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto i
	}
	T = 0
	Fn9525(m, 9, 5, T, T, E)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
w:
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	goto h
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 256 <= uint32(r) {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 256 <= uint32(s) {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 256 <= uint32(t) {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 128 <= uint32(u) {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(aM-8)))
	U = 0
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if aN == U {
		goto C
	}
	H = s<<8 + r<<16 + t + u<<24
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto b
x:
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 255
	Fn9533(m, 2, 9236711, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9533(m, 3, 9236711, b+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9533(m, 4, 9236711, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 127
	Fn9533(m, 5, 9236711, b+48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
C:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < h {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h + 1
	G = h
F:
	k = e + G<<2
	*(*int32)(unsafe.Add(a, uint32(k+1040))) = s
	*(*int32)(unsafe.Add(a, uint32(k+16))) = r
	*(*int32)(unsafe.Add(a, uint32(k+2064))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11]))) = u
	*(*int32)(unsafe.Add(a, uint32(k+3088))) = 0
	H = G
	goto j
k:
	H = ab
	goto j
D:
	V = -1
	d = e + 6200
	f = U
	v = V
	w = V
	i = 260100
G:
	aO = *(*int32)(unsafe.Add(a, uint32(d-3112)))
	if aO != 0 {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	if f == aP {
		g = v
		j = w
		x = i
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d-5160)))
	W = aQ - s
	aR = *(*int32)(unsafe.Add(a, uint32(d-6184)))
	X = aR - r
	aS = *(*int32)(unsafe.Add(a, uint32(d-4136)))
	Y = aS - t
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aT - u
	F = W*W + X*X + Y*Y + Z*Z
	if i <= F {
		g = v
		j = w
		x = i
		goto c
	}
	if F != 0 {
		g = v
		j = f
		x = F
		goto c
	}
	ab = f
	goto k
I:
	if g != -1 {
		G = g
		goto F
	}
	if h == 256 {
		ab = j
		goto k
	}
	goto E
c:
	aa = f + 1
	if h != aa {
		d = d + 4
		f = aa
		v = g
		w = j
		i = x
		goto G
	}
	goto I
H:
	g = f
	j = w
	x = i
	goto c
}
func Fn1866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, b, ac, D, ad, e, ae, f, c, af, ag, g, ah, E, ai, k int32
	var l, F, G, H, h, I, i, J, aj, n, ak, al, am, o, an, ao int32
	var ap, aq, K, ar, p, as, at, au, av, L, aw, q, ax, ay, az, aA int32
	var N, aB, r, aC, aD, aE, aF, O, aG, s, aH, t, aI, u, aJ, v int32
	var aK, aL, w, x, aM, P, d, y, z, j, A, aN, aO, Q, aP, R int32
	var aQ, S, aR, T, U, V, W, X, Y, B, Z, aa, C int32
	ab = m.G0
	b = ab - 80
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac != 5 {
		goto j
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 8 {
		goto k
	}
	n = c
l:
	if n == 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, al+16, 0, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
j:
	D = 5
	Fn9524(m, D, D)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto b
	}
a:
	return
c:
	o = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an == 4 {
		goto n
	}
	ap = Fn9548(m, o, b+76, 2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto e
	}
	K = 0
	Fn9525(m, 9, 2, K, K, o)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
k:
	if c == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if g == c {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ah&1 != 0 {
		goto o
	}
	H = g
p:
	h = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(h == c)
	if h == c {
		i = I
		goto d
	}
	if h != 0 {
		H = h
		goto p
	}
	i = I
d:
	J = i
q:
	if J != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	n = aj
	goto l
o:
	E = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if E == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+288))
	k = ai
	l = E - 1
s:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = base.B2i32(F == c)
	if F == c {
		i = G
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto s
	}
	i = G
	goto d
r:
	J = 0
	goto q
m:
	Fn9525(m, 9, 1, 0, 18, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
e:
	p = l0 + 80
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if as == 4 {
		goto t
	}
	au = Fn9548(m, p, b+72, 3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto f
	}
	L = 0
	Fn9525(m, 9, 3, L, L, p)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
n:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	goto e
f:
	q = l0 + 96
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ax == 4 {
		goto u
	}
	az = Fn9548(m, q, b+68, 4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto g
	}
	N = 0
	Fn9525(m, 9, 4, N, N, q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
t:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	goto f
g:
	r = l0 + 112
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aC == 4 {
		goto v
	}
	aE = Fn9548(m, r, b - -64, 5)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto h
	}
	O = 0
	Fn9525(m, 9, 5, O, O, r)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
u:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 256 <= uint32(s) {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 256 <= uint32(t) {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 256 <= uint32(u) {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 128 <= uint32(v) {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(aL-8)))
	x = 0
	aM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	if aM == x {
		goto A
	}
	C = t<<8 + s<<16 + u + v<<24
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	goto b
v:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = 255
	Fn9533(m, 2, 9236711, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9533(m, 3, 9236711, b+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9533(m, 4, 9236711, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 127
	Fn9533(m, 5, 9236711, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
B:
	d = w + 6200
	y = 1
	z = -1
	j = x
	A = x
C:
	aN = *(*int32)(unsafe.Add(a, uint32(d-3112)))
	if aN == 0 {
		goto D
	}
	Y = y
	B = z
	Z = j
E:
	aa = A + 1
	if P != aa {
		d = d + 4
		y = Y
		z = B
		j = Z
		A = aa
		goto C
	}
	C = B
	goto i
A:
	P = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 0 < P {
		goto B
	}
	C = -1
	goto i
D:
	aO = *(*int32)(unsafe.Add(a, uint32(d-5160)))
	Q = aO - t
	aP = *(*int32)(unsafe.Add(a, uint32(d-6184)))
	R = aP - s
	aQ = *(*int32)(unsafe.Add(a, uint32(d-4136)))
	S = aQ - u
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aR - v
	U = Q*Q + R*R + S*S + T*T
	V = y | base.B2i32(U < j)
	if V != 0 {
		goto F
	}
	W = j
G:
	if V != 0 {
		goto H
	}
	X = z
I:
	Y = 0
	B = X
	Z = W
	goto E
F:
	W = U
	goto G
H:
	X = A
	goto I
}
func Fn2239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, T, b, A, B, C, D, E, F, G, H, i, l, I, J, n int32
	var e, U, V, o, K, p, L, f, q, g, r, c, s, j, t, N int32
	var u, d, v, h, w, k, x, O, y, W, X, P, Q, R, S int32
	var Y, Z, aa, ab, ac, ad, ae, af int64
	z = 0
	T = m.G0
	b = T - 320
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z
	for {
		l = *(*int32)(unsafe.Add(a, uint32(l1+i)))
		I = 8
		*(*int32)(unsafe.Add(a, uint32(b+256+i))) = int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(I)%32)) ^ base.I32_rotr(l, I)
		J = i + 4
		if J != 64 {
			i = J
			continue
		}
		break
		break
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	n = 0
	for {
		e = b + n
		U = *(*int32)(unsafe.Add(a, uint32(e)))
		V = *(*int32)(unsafe.Add(a, uint32(e+36)))
		o = *(*int32)(unsafe.Add(a, uint32(e+56)))
		K = 4
		p = *(*int32)(unsafe.Add(a, uint32(e+K)))
		*(*int32)(unsafe.Add(a, uint32(e - -64))) = U + (V + (base.I32_rotl(o, int32(15)) ^ base.I32_rotl(o, int32(13)) ^ int32(uint32(o)>>10))) + (base.I32_rotl(p, int32(25)) ^ base.I32_rotl(p, int32(14)) ^ int32(uint32(p)>>3))
		L = n + K
		if L != 192 {
			n = L
			continue
		}
		break
		break
	}
	q = F
	r = G
	s = D
	t = z
	u = A
	v = H
	w = B
	x = C
	y = E
	f = q
	g = r
	c = s
	j = t
	N = u
	d = v
	h = w
	k = x
	O = y
	for {
		W = *(*int32)(unsafe.Add(a, uint32(b+j)))
		X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
		P = W + (X + (N + (base.I32_rotl(c, int32(26)) ^ base.I32_rotl(c, int32(21)) ^ base.I32_rotl(c, int32(7))) + ((k^h)&c ^ h)))
		Q = P + (base.I32_rotl(d, int32(30)) ^ base.I32_rotl(d, int32(19)) ^ base.I32_rotl(d, int32(10)) + (d&(g^f) ^ g&f))
		R = P + O
		S = j + 4
		if S != 256 {
			q = g
			r = d
			s = R
			t = S
			u = h
			v = Q
			w = k
			x = c
			y = f
			f = q
			g = r
			c = s
			j = t
			N = u
			d = v
			h = w
			k = x
			O = y
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h + A
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B + k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + C
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R + D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + G
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + H
	base.MemoryFill(m, b+256, int32(0), int32(64))
	m.G0 = b + 320
	return
}
func Fn2245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, b, j, z, n, f, A, B, k, o, C int32
	var D, E, F, G, H, I, J, K, c, L, N, O, P, Q, R, S int64
	var Z, aa, p, q, g, r, d, s, h, t, T, u, e, v, i, w int64
	var l, x, U, y, ab, ac, V, W, X int64
	Y = m.G0
	b = Y - 768
	m.G0 = b
	D = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	E = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	H = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	j = -128
	for {
		c = *(*int64)(unsafe.Add(a, uint32(l1+j+128)))
		L = 56
		N = 65280
		O = 40
		P = 16711680
		Q = 24
		R = 4278190080
		S = 8
		*(*int64)(unsafe.Add(a, uint32(j+b+768))) = c<<(uint(L)%64) | c&N<<(uint(O)%64) | (c&P<<(uint(Q)%64) | c&R<<(uint(S)%64)) | (int64(uint64(c)>>(uint(S)%64))&R | int64(uint64(c)>>(uint(Q)%64))&P | (int64(uint64(c)>>(uint(O)%64))&N | int64(uint64(c)>>(uint(L)%64))))
		z = j + 8
		if z != 0 {
			j = z
			continue
		}
		break
		break
	}
	base.MemoryCopy(m, b, b+640, int32(128))
	n = 0
	for {
		f = n + b
		Z = *(*int64)(unsafe.Add(a, uint32(f)))
		aa = *(*int64)(unsafe.Add(a, uint32(f+72)))
		p = *(*int64)(unsafe.Add(a, uint32(f+112)))
		A = 8
		q = *(*int64)(unsafe.Add(a, uint32(f+A)))
		*(*int64)(unsafe.Add(a, uint32(f+128))) = Z + (aa + (base.I64_rotl(p, int64(45)) ^ base.I64_rotl(p, int64(3)) ^ int64(uint64(p)>>6))) + (base.I64_rotl(q, int64(63)) ^ base.I64_rotl(q, int64(56)) ^ int64(uint64(q)>>7))
		B = n + A
		if B != 512 {
			n = B
			continue
		}
		break
		break
	}
	r = J
	o = 0
	s = G
	t = I
	u = D
	v = K
	w = E
	x = F
	y = H
	g = r
	k = o
	d = s
	h = t
	T = u
	e = v
	i = w
	l = x
	U = y
	for {
		ab = *(*int64)(unsafe.Add(a, uint32(k+b)))
		ac = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
		V = ab + (ac + (T + (base.I64_rotl(d, int64(50)) ^ base.I64_rotl(d, int64(46)) ^ base.I64_rotl(d, int64(23))) + ((l^i)&d ^ i)))
		W = V + (base.I64_rotl(e, int64(36)) ^ base.I64_rotl(e, int64(30)) ^ base.I64_rotl(e, int64(25)) + (e&(g^h) ^ g&h))
		X = V + U
		C = k + 8
		if C != 640 {
			r = e
			o = C
			s = X
			t = g
			u = i
			v = W
			w = l
			x = d
			y = h
			g = r
			k = o
			d = s
			h = t
			T = u
			e = v
			i = w
			l = x
			U = y
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = i + D
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = E + l
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d + F
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X + G
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h + H
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g + I
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e + J
	*(*int64)(unsafe.Add(a, uint32(l0))) = W + K
	base.MemoryFill(m, b+640, int32(0), int32(128))
	m.G0 = b + 768
	return
}
func Fn2526(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, ay, f, w, az, x, aA, aB, O, P, aC, y, z, d, aD, aE int32
	var Q, R, aF, A, b, S, B, aG, aH, T, aI, aJ, q, aK, U, V int32
	var aL, W, r, X, aM, aN, Y, C, c, aO, Z, D, E, aa, F, ab int32
	var ac, aP, ad, G, h, aQ, s, aR, aS, ae, e, aT, t, aU, aV, af int32
	var ag, i, j, u, v, ah, ai, aW, H, I, aX, aj, ak, al, am, J int32
	var K, aY, an, ao, ap, g, aZ, a0, aq, L, ar, as, a1, at, N, au int32
	var av, a2, aw, ax, k, l, n, o, a3 int32
	p = 0
	ay = m.G0
	f = ay - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-5) <= 4294967292 {
		goto q
	}
	x = l0 + 48
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aA == 6 {
		goto r
	}
	O = 1
	P = Fn9542(m, x, O)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if P == 0 {
		aw = x
		ax = O
		goto f
	}
	y = P
s:
	z = l0 - -64
	d = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aD == 6 {
		goto t
	}
	Q = 2
	R = Fn9542(m, z, Q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if R == 0 {
		aw = z
		ax = Q
		goto f
	}
	A = R
u:
	b = *(*int32)(unsafe.Add(a, uint32(A)+12))
	S = 9355702
	if w == 2 {
		C = S
		goto e
	}
	B = l0 + 80
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aG == 4 {
		goto v
	}
	T = 3
	aI = Fn9548(m, B, f+12, T)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto g
	}
	k = B
	l = T
	n = 0
	o = 9
c:
	Fn9525(m, o, l, 0, n, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
q:
	Fn9524(m, 2, 4)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		k = p
		l = p
		n = p
		o = 1
		goto c
	}
a:
	return
f:
	k = aw
	l = ax
	n = 4
	o = 9
	goto c
r:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aB
	goto s
t:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aE
	goto u
e:
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == -2147483648 {
		goto h
	}
	if 0 <= c {
		goto w
	}
	if 0-c <= d {
		goto i
	}
h:
	Fn9533(m, 3, 9235878, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
g:
	if w != 4 {
		C = S
		goto e
	}
	q = l0 + 96
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aK != 6 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if W != 0 {
		r = W
		goto j
	}
	Y = 0
y:
	C = Y + 16
	goto e
v:
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	goto g
j:
	X = 16
	aM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = Fn27955(m, r+X)
	a = m.M
	if aM == aN {
		Y = r
		goto y
	}
	k = q
	l = 4
	n = X
	o = 9
	goto c
x:
	U = 4
	V = Fn9542(m, q, U)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if V != 0 {
		r = V
		goto j
	}
	k = q
	l = U
	n = 16
	o = 9
	goto c
i:
	Z = 16
	D = A + Z
	E = y + Z
	aa = 0
	if d == aa {
		goto z
	}
	F = aa
A:
	ab = E + F
	ac = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if ac < 0 {
		goto k
	}
	if ac == 13 {
		goto B
	}
C:
	ad = F + 1
	if d != ad {
		F = ad
		goto A
	}
	G = d
l:
	if G < 0 {
		goto m
	}
	h = Fn9495(m, D, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if b != 0 {
		goto D
	}
E:
	e = Fn9495(m, E, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if d != 0 {
		goto F
	}
G:
	if 0 <= c {
		goto H
	}
	ag = e + d
	if uint32(0-c) < uint32(b) {
		goto I
	}
	i = e
	j = ag + c
J:
	if b == 1 {
		goto K
	}
	u = i
	v = j
L:
	if uint32(u) <= uint32(v) {
		goto M
	}
	g = -1
d:
	Fn9438(m, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn9438(m, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if 0 <= g {
		goto N
	}
	aq = 0
	if b == aq {
		goto O
	}
	L = aq
P:
	ar = D + L
	as = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if as < 0 {
		goto n
	}
	if as == 13 {
		goto Q
	}
R:
	at = L + 1
	if b != at {
		L = at
		goto P
	}
	N = b
o:
	if N < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	if d < c {
		goto h
	}
	goto i
m:
	au = 1
	av = Fn2538(m, E, d, D, b, c, 0, au, au, C)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if 0 <= av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	G = d
	goto l
k:
	G = -1
	goto l
B:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ab+1))))
	if aP == 10 {
		goto k
	}
	goto C
D:
	s = h
T:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aS)
	ae = s + 1
	if uint32(ae) < uint32(h+b) {
		s = ae
		goto T
	}
	goto E
F:
	t = e
U:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aV)
	af = t + 1
	if uint32(af) < uint32(e+d) {
		t = af
		goto U
	}
	goto G
p:
	g = ap
	goto d
M:
	al = 0
	if al < c {
		goto V
	}
	am = al
W:
	J = v
	K = v + am - u
X:
	aY = Fn27942(m, J, h, b)
	a = m.M
	if aY == 0 {
		goto Y
	}
	an = 1
	ao = J - an
	if uint32(u) <= uint32(ao) {
		J = ao
		K = K - an
		goto X
	}
	ap = -1
	goto p
K:
	if uint32(j) < uint32(i) {
		goto Z
	}
	ah = 0
	if ah < c {
		goto aa
	}
	ai = ah
ab:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	H = j
	I = j + ai - i
ac:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aW == aX {
		goto ad
	}
	aj = 1
	ak = H - aj
	if uint32(i) <= uint32(ak) {
		H = ak
		I = I - aj
		goto ac
	}
	ap = -1
	goto p
H:
	i = e + c
	j = e + d - b
	goto J
I:
	u = e
	v = ag - b
	goto L
Z:
	g = -1
	goto d
aa:
	ai = c
	goto ab
ad:
	g = I
	goto d
V:
	am = c
	goto W
Y:
	g = K
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
O:
	N = b
	goto o
n:
	N = -1
	goto o
Q:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+1))))
	if a1 == 10 {
		goto n
	}
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	goto b
}
func Fn2534(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, V, b, x, W, y, X, n, Y, Z, z, A, aa, B, C, D int32
	var E, ab, c, F, ac, G, ad, H, ae, f, af, I, d, ag, ah, J int32
	var ai, aj, ak, K, al, g, o, e, p, q, r, s, L, N, h, i int32
	var j, am, an, ao, ap, k, O, P, Q, t, u, R, aq, v, S, T int32
	var w, U, ar, as, at, au, av int32
	l = 0
	V = m.G0
	b = V - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	x = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != x {
		goto f
	}
	n = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto g
	}
	z = 1
	A = Fn9542(m, n, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if A != 0 {
		c = A
		goto b
	}
	B = n
	C = z
	D = 9
	E = 4
h:
	Fn9525(m, D, C, 0, E, B)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F == 0 {
		goto i
	}
	G = Fn26928(m, 0, c+16, base.I64_extend_i32_u(F), b+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < H {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = Fn2541(m, b+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Fn9485(m, I&-8+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	Fn26021(m, f, G, b+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	J = d + 16
	ai = Fn26025(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = Fn24945(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if K == -1 {
		goto d
	}
	o = J
	p = K
	r = ak
	g = o
	e = p
	q = r
k:
	s = q - e
	if s <= 0 {
		w = g
		goto e
	}
	L = s & 3
	N = 0
	if uint32(e-q) <= 4294967292 {
		goto l
	}
	P = g
	Q = N
m:
	t = P
	u = c + 16 + (Q + e)
	R = L
n:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aq)
	v = 1
	S = t + v
	T = R - v
	if T != 0 {
		t = S
		u = u + v
		R = T
		goto n
	}
	w = S
e:
	U = Fn24945(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if U != -1 {
		o = w
		p = U
		r = e
		g = o
		e = p
		q = r
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(J+as))) = uint8(at)
	Fn23931(m, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
o:
	Fn26927(m, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
f:
	y = 1
	Fn9524(m, y, y)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		B = l
		C = l
		D = x
		E = 0
		goto h
	}
a:
	return
g:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	c = Z
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ac = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	goto c
j:
	*(*int32)(unsafe.Add(a, _consts[17])) = H
	Fn2372(m, 0, 8436000)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto o
l:
	h = N
p:
	i = g + h
	j = h + (c + e)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j+17))))
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j+18))))
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j+19))))
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(ap)
	k = h + 4
	if s&2147483644 != k {
		h = k
		goto p
	}
	O = g + k
	if L == 0 {
		w = O
		goto e
	}
	P = O
	Q = k
	goto m
}
func Fn2599(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, K, c, L, N, O, P, Q, R, S, b, T, U, s, V, d int32
	var t, u, v, w, x, g, W, h, i, X, Y, y, j, Z, z, e int32
	var A, k, l, n, o, aa, ab, ac, ad, ae, af, p, ag, ah, B, C int32
	var ai, aj, ak, al, am, an, ao, ap, q, D, f, aq, ar, as, E, F int32
	var G, H, at, au, av, I, aw int32
	var J int64
	_, _ = ag, au
	r = 0
	K = m.G0
	c = K - 48
	m.G0 = c
	Fn2371(m, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	if P == 2 {
		goto c
	}
	Q = Fn26496(m, 25705804)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = m.G0
	b = S - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23949056
	Fn25481(m, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[19]))
	s = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V <= s {
		goto i
	}
	d = s
j:
	*(*int32)(unsafe.Add(a, _consts[20])) = d
	if d != 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, _consts[21]))
	z = Z
l:
	if z == 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	if e <= 0 {
		goto d
	}
	A = 36
	k = e*A - A
	l = e<<2 - 4
	n = e + 1
n:
	o = 0
	aa = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23949056
	Fn25481(m, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ac {
		p = o
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[19]))
	if ad < n-2 {
		p = o
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[22]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+l)))
	p = af
e:
	ag = Fn25516(m, k+aa, p, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = 1
	C = n - B
	if uint32(B) < uint32(C) {
		k = k - 36
		l = l - 4
		n = C
		goto n
	}
d:
	Fn26125(m, 9, 17495)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.G0 = b + 16
	Fn26497(m, 25705804)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	ak = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c+44))) = ak
	al = *(*int32)(unsafe.Add(a, _consts[21]))
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	an = Fn11256(m, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ap <= 0 {
		goto b
	}
	q = al
	D = 0
o:
	f = Fn25528(m, c+8, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	switch ar {
	case 0:
		G = 9355702
		goto f
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = c + 48
	return
h:
	Fn9523(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	d = U
	goto j
k:
	t = -1
	J = base.I64_extend_i32_u(d) * 36
	u = base.I32_wrap_i64(J)
	v = u + 4
	if uint32(v) < uint32(u) {
		goto r
	}
	w = v
s:
	if base.I32_wrap_i64(int64(uint64(J)>>32)) != 0 {
		goto t
	}
	x = w
u:
	g = Fn25405(m, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if g != 0 {
		goto v
	}
	j = r
w:
	*(*int32)(unsafe.Add(a, _consts[21])) = j
	z = j
	goto l
r:
	w = t
	goto s
t:
	x = t
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	h = g + 4
	i = h
x:
	X = Fn25525(m, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 36
	if X+y != h+d*36 {
		i = i + y
		goto x
	}
	j = h
	goto w
m:
	*(*int32)(unsafe.Add(a, _consts[20])) = 0
	goto d
g:
	Fn9592(m, l1, H)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn25523(m, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	I = D + 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if I < aw {
		q = q + 36
		D = I
		goto o
	}
	goto b
f:
	H = G
	goto g
p:
	G = f + 19
	goto f
q:
	as = *(*int32)(unsafe.Add(a, uint32(f)+28))
	E = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if E != 0 {
		goto y
	}
	F = 9355702
z:
	H = F
	goto g
y:
	F = E
	goto z
}
func Fn2661(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, y, b, z, A, B, C, n, o, D, E, h, F, G, i, p int32
	var H, q, I, r, J, s, K, L, c, N, O, P, Q, t, j, u int32
	var R, f, S, k, T, g, U, e, V, W, X, Y, Z, l, aa, v int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, w, am, x, an, ao int32
	_, _, _, _ = N, ad, ai, an
	d = 0
	y = m.G0
	b = y - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	Fn2371(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	C = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	n = 16
	*(*int32)(unsafe.Add(a, uint32(b+n))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 104
	if B == 8 {
		goto f
	}
	o = 0
g:
	D = Fn9561(m, A, o, 8533135, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 29 <= uint32(h) {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	p = i - 16
	Fn2371(m, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = i - 8
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if I == 0 {
		goto i
	}
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 24307284
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = i - 12
	N = Fn2390(m, b+32, K, L, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[17])) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Q {
		goto j
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	j = base.I32_extend16_s(t)
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if t&17 != 0 {
		f = d
		goto e
	}
	if j&2 != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f = R
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j < 0 {
		goto l
	}
	k = j >> 5
m:
	T = m.G0
	g = T - 2512
	m.G0 = g
	if c == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < U {
		goto b
	}
	if u == 0 {
		goto d
	}
	if 28 < uint32(h) {
		goto d
	}
	if f == 0 {
		goto d
	}
	if -2 < k {
		goto n
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
b:
	m.G0 = g + 2512
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[17])) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al <= 0 {
		goto o
	}
	w = 8781762
p:
	Fn2379(m, p, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	x = s
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	an = Fn26647(m, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	m.G0 = b + 112
	return
a:
	return
f:
	o = l0 + n
	goto g
h:
	Fn2376(m, 1, 8781816)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
i:
	r = 0
	Fn11869(m, r, 8597536, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
o:
	x = 3
	goto q
j:
	w = 9173146
	goto p
k:
	f = b + 38
	goto e
l:
	k = S
	goto m
n:
	e = Fn12103(m, u, 23915624, 23892336, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if e == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+156))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = Fn23030(m, g+76, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = Fn26634(m, g+12, f, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn23033(m, l, h, v)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26647(m, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+164))
	m.T0[ag].(func(*base.Module, int32, int32))(m, e, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn23028(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 16
	goto b
}
func Fn2663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, H, b, I, J, K, L, t, N, O, P, k, l, Q, u, R int32
	var v, S, T, U, V, f, W, X, Y, Z, aa, w, n, x, ab, e int32
	var ac, o, y, ad, g, p, z, ae, d, q, c, A, af, ag, B, i int32
	var C, ah, D, E, r, j, F, s, ai, G, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	var ax int64
	_, _, _, _ = W, am, ap, av
	h = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h
	base.MemoryFill(m, b+112, h, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	Fn2371(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	L = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 184
	if K == 8 {
		goto i
	}
	t = 0
j:
	N = Fn9561(m, J, t, 8556645, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(P)))
	l = k - 16
	Fn2371(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = k - 8
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if R == 0 {
		goto k
	}
	T = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 24307284
	U = *(*int32)(unsafe.Add(a, uint32(b)+188))
	V = *(*int32)(unsafe.Add(a, uint32(b)+184))
	f = k - 12
	W = Fn2390(m, b+44, U, V, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[17])) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < Z {
		goto l
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	n = base.I32_extend16_s(w)
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	if w&17 != 0 {
		e = 0
		goto c
	}
	if n&2 != 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = ab
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n < 0 {
		goto n
	}
	o = n >> 5
o:
	y = b + 112
	ad = m.G0
	g = ad - 144
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = 0
	if o == -1 {
		goto p
	}
	d = o
q:
	if f != 0 {
		goto r
	}
	q = g + 140
s:
	c = g + 4
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	if e == A {
		goto t
	}
	if d < d {
		goto d
	}
	if d < -1 {
		goto d
	}
	if 0 <= d {
		goto u
	}
d:
	ag = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
e:
	if x == 0 {
		goto f
	}
	s = Fn12103(m, x, 23915624, 23892336, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	if y != 0 {
		goto v
	}
	G = g + 68
w:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+280))
	m.T0[ak].(func(*base.Module, int32, int32, int32, int32))(m, s, c, G, q)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
x:
	am = Fn26647(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.G0 = g + 144
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ao {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
g:
	av = Fn26647(m, b+44)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = b + 192
	return
a:
	return
i:
	t = l0 + 16
	goto j
k:
	v = 0
	Fn11869(m, v, 8597536, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
l:
	Fn2379(m, l, 9172954)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
m:
	e = b + 50
	goto c
n:
	o = ac
	goto o
p:
	p = 0
z:
	z = p + 2
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(e+p))))
	if ae != 0 {
		p = z
		goto z
	}
	d = (z - 2) >> 1
	goto q
r:
	q = f
	goto s
t:
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(af)
	goto e
u:
	if d == -1 {
		goto A
	}
	j = d
B:
	if j <= 1023 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	F = 65504
D:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	goto e
A:
	if d == 0 {
		r = e
		goto h
	}
	B = d << 1
	i = e
	C = B
E:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if ah == 0 {
		r = i
		goto h
	}
	D = 2
	E = C - D
	if E != 0 {
		i = i + D
		C = E
		goto E
	}
	r = e + B
h:
	j = (r - e) >> 1
	goto B
C:
	F = j << 5
	goto D
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = 16
	goto x
v:
	G = y
	goto w
y:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ap = Fn11843(m, b+40, 0, 8954108, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2379(m, l, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9438(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
}
func Fn2675(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, x, b, y, z, A, B, l, C, D, E, e, g, F, n, G int32
	var o, H, I, J, c, K, L, N, O, h, p, i, q, P, f, Q int32
	var j, r, R, s, S, T, U, V, W, t, X, Y, Z, aa, ab, ac int32
	var ad, ae, u, v, af, ag, ah, ai, aj, ak, k, w, al, am, an int32
	var ao int64
	_, _ = V, Z
	d = 0
	x = m.G0
	b = x - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	base.MemoryFill(m, b+40, d, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn2371(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	B = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 120
	if A == 8 {
		goto e
	}
	l = 0
f:
	C = Fn9561(m, z, l, 8556645, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	g = e - 32
	Fn2371(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = e - 24
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if G == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+124))
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c = e - 28
	Fn2363(m, b+112, b+116, I, J, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[17])) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < N {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i = *(*int32)(unsafe.Add(a, uint32(b)+116))
	q = b + 40
	P = m.G0
	f = P - 144
	m.G0 = f
	if c == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Q {
		goto c
	}
	if h == 0 {
		goto d
	}
	if i < -1 {
		goto d
	}
	j = 0
	if base.B2i32(p == j)&base.B2i32(i != j) == j {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
c:
	m.G0 = f + 144
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t != 0 {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Y {
		goto l
	}
	u = e - 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		goto m
	}
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ai = Fn9495(m, ag, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(e-16))) = ak
	k = e - 12
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 128
	return
a:
	return
e:
	l = l0 + 16
	goto f
g:
	o = 0
	Fn11869(m, o, 8597791, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	Fn2379(m, g, 9172954)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	r = Fn26634(m, f+8, p, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if q != 0 {
		goto q
	}
	s = f + 72
r:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+44))
	m.T0[T].(func(*base.Module, int32, int32, int32, int32))(m, h, r, s, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26647(m, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
q:
	s = q
	goto r
j:
	Fn9438(m, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto k
l:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	Z = Fn11843(m, b+32, 0, 8954158, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2379(m, g, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	Fn9438(m, v)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
o:
	Fn11312(m, w)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn9438(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto p
}
func Fn2862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, K, c, L, s, t, N, n, O, P, u, Q, R, o, S, T int32
	var v, U, V, w, x, y, z, A, B, W, j, d, b, f, g, C int32
	var D, X, E, p, F, Y, q, G, H, r, Z, I, e, k, h, i int32
	var aa, J, ab, ac int32
	l = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	Fn2371(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-3) <= 4294967293 {
		goto f
	}
	n = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 4 {
		goto g
	}
	u = 1
	Q = Fn9548(m, n, c+12, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		w = n
		x = u
		goto h
	}
i:
	if t == 1 {
		goto d
	}
	o = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 4 {
		goto j
	}
	v = 2
	U = Fn9548(m, o, c+8, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto d
	}
	w = o
	x = v
h:
	y = w
	z = x
	A = 9
k:
	B = 0
	Fn9525(m, A, z, B, B, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	return
a:
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b < d {
		e = d
		goto b
	}
	if uint32(b) < 76 {
		f = 3
		g = 0
		goto c
	}
	if uint32(b) < 4096 {
		e = d
		goto b
	}
	if uint32(b) < 4123 {
		goto l
	}
	if uint32(b) < 8192 {
		e = d
		goto b
	}
	if b == 8192 {
		goto m
	}
	if uint32(b) < 12288 {
		e = d
		goto b
	}
	if b == 12288 {
		goto n
	}
	if uint32(b) < 16384 {
		e = d
		goto b
	}
	if uint32(b) < 16398 {
		goto o
	}
	if b&2147483646 != 28672 {
		e = d
		goto b
	}
	f = 251
	g = -28672
c:
	C = 0
	if j < C {
		k = C
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32((b+g)<<3+f<<2)+uint32(_consts[25])))
	X = int32(*(*int8)(unsafe.Add(a, uint32(D)+uint32(_consts[26]))))
	if X <= j {
		e = d
		goto b
	}
	E = D + 24011729
	if j != 0 {
		goto q
	}
	r = E
r:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Z != 0 {
		goto s
	}
	I = 0
t:
	e = I
b:
	k = e
p:
	if k != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = 1
	Fn2372(m, 0, 8825094)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
f:
	Fn9524(m, 1, 2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = l
	z = l
	A = s
	goto k
g:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	goto d
l:
	f = 157
	g = -4096
	goto c
m:
	f = 213
	g = -8192
	goto c
n:
	f = 217
	g = -12288
	goto c
o:
	f = 221
	g = -16384
	goto c
q:
	p = E
	F = j + 1
v:
	Y = Fn27955(m, p)
	a = m.M
	q = 1
	G = Y + p + q
	H = F - q
	if uint32(q) < uint32(H) {
		p = G
		F = H
		goto v
	}
	r = G
	goto r
s:
	I = r
	goto t
u:
	h = Fn27955(m, k)
	a = m.M
	i = Fn9485(m, h&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	J = i + 16
	if h != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(h+J))) = uint8(ab)
	goto e
w:
	base.MemoryCopy(m, J, k, h)
	goto x
}
func Fn3233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, b, o, p, C, D, E, f, q, F, G, r, H, I, J int32
	var g, h, K, L, s, N, t, u, O, v, P, Q, R, i, d, S int32
	var T, w, U, j, k, V, x, W, X, y, Y, Z, z, aa, l, A int32
	var ab, ac, ad, n, B int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(e) < uint32(l2) {
		goto b
	}
	B = e
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	return 0
b:
	c = e
d:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b) <= 127 {
		goto e
	}
	if uint32(b) <= 2047 {
		goto f
	}
	if uint32(b) <= 65535 {
		goto g
	}
	if uint32(b) <= 1114111 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aa) < uint32(l+A) {
		goto j
	}
	if l != 0 {
		goto k
	}
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + ad
a:
	n = c + 4
	if uint32(n) < uint32(l2) {
		c = n
		goto d
	}
	B = n
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(C) < uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
		D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*uint8)(unsafe.Add(a, uint32(D+o))) = uint8(b)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 15
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if !(uint32(E) < uint32(f+2)) {
		q = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + q
		F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		G = int32(uint32(b)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(F+f))) = uint8(G)
		r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + q
		H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		I = b&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(r+H))) = uint8(I)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 15
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if !(uint32(J) < uint32(g+3)) {
		h = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + h
		K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		L = int32(uint32(b)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(K+g))) = uint8(L)
		s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + h
		N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		t = 63
		u = 128
		O = int32(uint32(b)>>6)&t | u
		*(*uint8)(unsafe.Add(a, uint32(s+N))) = uint8(O)
		v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + h
		P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Q = b&t | u
		*(*uint8)(unsafe.Add(a, uint32(v+P))) = uint8(Q)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 15
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if !(uint32(R) < uint32(i+4)) {
		d = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + d
		S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		T = int32(uint32(b)>>18) | 240
		*(*uint8)(unsafe.Add(a, uint32(S+i))) = uint8(T)
		w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + d
		U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		j = 63
		k = 128
		V = int32(uint32(b)>>12)&j | k
		*(*uint8)(unsafe.Add(a, uint32(w+U))) = uint8(V)
		x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + d
		W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		X = int32(uint32(b)>>6)&j | k
		*(*uint8)(unsafe.Add(a, uint32(x+W))) = uint8(X)
		y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + d
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Z = b&j | k
		*(*uint8)(unsafe.Add(a, uint32(y+Y))) = uint8(Z)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 15
i:
	return 1
j:
	return 15
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ab+A, z, l)
	goto l
}
func Fn3384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, t, u, v, w, x, h, y, z, A, B, C, i, D, E int32
	var F, j, G, H, c, I, J, K, L, N, O, P, g, Q, k, R int32
	var S, l, T, n, o, U, V, p, W, X, d, Y, Z, aa, q, ab int32
	var ac, ad, b, ae int32
	var e, f int64
	r = m.G0
	m.G0 = r - 32
	s = m.G0
	if s < 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch t {
	case 0:
		goto d
	default:
	case 9, 10, 12, 13, 32:
		goto e
	case 34:
		goto f
	case 39:
		goto g
	case 62:
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2533
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(q)+44))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = ab | 4
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, ac, l1, 27)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = l1
b:
	ae = m.G0
	m.G0 = ae + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if L != 1 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, N, O, 14)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+44))
	k = Q | 4
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = k
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if R&16 != 0 {
		goto j
	}
	Fn3365(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	T = *(*int32)(unsafe.Add(a, uint32(l)+44))
	n = l
	o = T
k:
	if o&1 != 0 {
		goto l
	}
	p = n
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto n
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa
	b = l2
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = y | 4
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, z, l1, 24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if B&16 == 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if D&1 != 0 {
		goto q
	}
	j = i
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto s
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = K
	b = l1 + 1
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, w, l1, 30)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2539
	b = l1 + 1
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, u, l1, 30)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2538
	b = l1 + 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2537
	b = l1 + 1
	goto b
a:
	return 0
o:
	Fn3365(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto p
q:
	Fn3366(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = F
	goto r
s:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if J == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
j:
	n = g
	o = k
	goto k
l:
	Fn3366(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = V
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if Z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
}
func Fn3701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, e, q, D, r, s, af, t, h, i, E, F, G, H, I, J int32
	var u, ag, ah, K, L, v, j, N, O, w, P, f, Q, k, R, S int32
	var T, x, U, V, ai, d, W, l, aj, ak, al, am, X, Y, y, z int32
	var A, B, Z, g, c, C, n, an, b, ao, aa, ap, aq, ar, as, ab int32
	var ac, at, au, ad, o, p, av int32
	ae = m.G0
	e = ae - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = 3
	r = q << (uint(D) % 32) & 24
	s = int32(uint32(r)>>(uint(D)%32)) + l1
	if uint32(s) < 165191048 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 223338299418
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	Fn11865(m, 1, 9228203, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = base.I32_div_u_s(s*26+52, int32(19))
	t = af + 2
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h-i) < uint32(t) {
		goto e
	}
	v = i
	j = h
f:
	N = int32(uint32(q) >> 8)
	O = q & 252
	if l1 != 0 {
		goto g
	}
	g = v
	c = N
	C = O
	n = r
h:
	if l3 == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	if 73 <= uint32(C) {
		goto i
	}
	b = g
j:
	if n == 8 {
		goto k
	}
	ar = 61
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c<<2&60)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(as)
	ab = 4
	ac = 63
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(ab)%32))&ac)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&ac)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(au)
	o = b + ab
	p = j
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	m.G0 = e + 16
	return
e:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	F = 1
	G = h - E - 16
	H = int32(uint32(G) >> (uint(F) % 32))
	if uint32(t) < uint32(H) {
		goto l
	}
	I = t
m:
	J = I + G
	u = Fn9502(m, E, F, J, 17)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if u == 0 {
		o = i
		p = h
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	K = 16
	L = u + K
	v = L + (i - ah) - K
	j = L + J
	goto f
l:
	I = H
	goto m
b:
	return
g:
	w = l0
	P = l1
	f = v
	Q = N
	k = O
	R = r
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	T = 8
	x = Q << (uint(T) % 32)
	U = S | x
	V = R + T
	if V == 24 {
		goto o
	}
	y = f
	z = U
	A = k
	B = V
p:
	Z = P - 1
	if Z != 0 {
		w = w + 4
		P = Z
		f = y
		Q = z
		k = A
		R = B
		goto n
	}
	g = y
	c = z
	C = A
	n = B
	goto h
o:
	if 73 <= uint32(k) {
		goto q
	}
	d = f
	W = k
r:
	l = 63
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(S&l)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U)>>6)&l)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>12)&l)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>18)&l)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(am)
	X = 4
	Y = 0
	y = d + X
	z = Y
	A = W + X
	B = Y
	goto p
q:
	ai = 2573
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ai)
	d = f + 2
	W = 0
	goto r
c:
	ad = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = int32(uint32(n)>>(uint(ad)%32))&ad | C&-4 | c<<8
	o = g
	p = j
	goto a
i:
	an = 2573
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(an)
	b = g + 2
	goto j
k:
	ao = 15677
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(ao)
	aa = 4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c<<(uint(aa)%32)&48)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>2)&63)+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aq)
	o = b + aa
	p = j
	goto a
}
func Fn4656(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, t, W, f, X, g, c, Y, Z, h, aa, u, ab, k, l, v int32
	var w, x, i, y, j, z, ac, n, ad, ae, af, o, ag, ah, A, ai int32
	var aj, B, p, ak, al, C, am, an, D, ao, b, E, ap, q, aq, ar int32
	var e, as, at, F, au, G, H, I, J, av, aw, K, ax, L, ay, az int32
	var aA, aB, N, aC, O, aD, aE, aF, aG, r, aH, P, aI, d, Q, R int32
	var S, T, aJ, aK, aL, U, aM, s int32
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 3 {
		goto l
	}
	g = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 8 {
		goto m
	}
	n = c
n:
	if n == 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, ae+16, 0, g)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
l:
	t = 3
	Fn9524(m, t, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		return
	}
a:
	return
b:
	o = l0 - -64
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ag == 6 {
		goto p
	}
	A = Fn9542(m, o, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if A != 0 {
		B = A
		goto e
	}
	Fn9525(m, 9, 2, 0, 4, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
m:
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if h == c {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aa&1 != 0 {
		goto q
	}
	x = h
r:
	i = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(i == c)
	if i == c {
		j = y
		goto c
	}
	if i != 0 {
		x = i
		goto r
	}
	j = y
c:
	z = j
s:
	if z != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[28]))
	n = ac
	goto n
q:
	u = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if u == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+288))
	k = ab
	l = u - 1
u:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = base.B2i32(v == c)
	if v == c {
		j = w
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto u
	}
	j = w
	goto c
t:
	z = 0
	goto s
o:
	Fn9525(m, 9, 1, 0, 18, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
e:
	p = l0 + 80
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ak == 6 {
		goto v
	}
	C = Fn9542(m, p, 3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if C != 0 {
		D = C
		goto f
	}
	Fn9525(m, 9, 3, 0, 4, p)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return
p:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	B = ah
	goto e
f:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	b = *(*int32)(unsafe.Add(a, uint32(ao-16)))
	if b == 0 {
		goto w
	}
	q = 0
	if b == q {
		e = q
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if aq == 1 {
		e = q
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+275)))
	e = ar
g:
	if e != 0 {
		goto h
	}
	as = Fn27124(m, b, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != -1 {
		goto h
	}
	F = 0
	Fn8924(m, F, 8, 8853183, F)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
v:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	D = al
	goto f
w:
	E = 0
	Fn11869(m, E, 8915501, E)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
h:
	G = 16
	H = B + G
	I = D + G
	J = Fn27096(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if J != 0 {
		goto x
	}
y:
	L = 0
	ay = Fn27090(m, b, H, I, L, L)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto z
	}
	if e == 0 {
		goto d
	}
	aF = Fn27126(m, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	s = aF
i:
	switch s + 1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
x:
	Fn27076(m, J)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = 0
	Fn8924(m, K, 8, 9105924, K)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto y
d:
	r = Fn27126(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	switch r + 1 {
	case 0:
		goto C
	case 1:
		goto j
	default:
	}
	P = 10000
	aI = m.G0
	d = aI - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Q = 1000000
	R = base.I32_div_u_s(P, Q)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(R)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = (P - R*Q) * 1000
	S = Fn27707(m, d)
	a = m.M
	if S != 0 {
		goto D
	}
E:
	m.G0 = d + 16
	goto d
z:
	if e != 0 {
		goto F
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if aA&2 == 0 {
		goto k
	}
	if b == 0 {
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	N = aB
H:
	if N == 0 {
		goto k
	}
	Fn27062(m, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
k:
	O = 0
	aD = Fn27090(m, b, H, I, O, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
G:
	N = 1
	goto H
j:
	aK = Fn27124(m, b, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		s = r
		goto i
	}
	U = 0
	Fn8924(m, U, 8, 8853225, U)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	s = r
	goto i
C:
	T = 0
	Fn8924(m, T, 8, 8609577, T)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto j
D:
	*(*int32)(unsafe.Add(a, _consts[30])) = S
	goto E
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn4759(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, C, b, D, E, F, k, G, H, e, h, I, l, J, K, f int32
	var n, o, L, N, p, O, P, q, i, j, r, Q, R, S, s, T int32
	var U, c, V, t, u, W, v, d, w, X, Y, x, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, y, ai, z, aj, ak, A, al, B, am, an, ao int32
	var ap, aq int32
	_, _, _, _, _, _, _, _ = J, L, O, T, ab, ae, aj, an
	g = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 72
	E = Fn9560(m, D, 9289588, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(k)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	e = k - H
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto f
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(h)+228)))
	if f&128 != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = f & 96
	if j == 0 {
		goto d
	}
	if i|q == 0 {
		goto d
	}
	if i != 0 {
		goto h
	}
	r = 2
i:
	Fn9533(m, r, 8681613, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
f:
	I = *(*int32)(unsafe.Add(a, _consts[31]))
	l = 0
	J = Fn10001(m, I, l, 8490495, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	if f&64 != 0 {
		goto j
	}
	p = 0
	O = Fn10001(m, n, p, 8779013, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
j:
	o = 0
	L = Fn10001(m, n, o, 8778659, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
d:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if R == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if j != 0 {
		goto l
	}
	c = Fn4839(m, i, q, b+68)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t != 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(u)+228)))
	v = u
	d = c
	w = W
n:
	if w&256 == 0 {
		z = v
		goto e
	}
	X = Fn4880(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if X != -1 {
		z = x
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[34]))
	ab = Fn10001(m, aa, 0, 8787063, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
h:
	r = 1
	goto i
k:
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	s = 0
	T = Fn10001(m, S, s, 9202335, s)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
e:
	aj = Fn4817(m, z, d, 1, b+68)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if j != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&64 != 0 {
		goto c
	}
	if A&128 != 0 {
		goto o
	}
	Fn9438(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	ad = *(*int32)(unsafe.Add(a, _consts[32]))
	ae = Fn10001(m, ad, 0, 8580213, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9438(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y&64 != 0 {
		goto b
	}
	if y&128 != 0 {
		goto q
	}
	Fn9438(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
l:
	v = h
	d = g
	w = f
	goto n
q:
	Fn27978(m, c)
	a = m.M
	goto b
o:
	Fn27978(m, d)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	am = *(*int32)(unsafe.Add(a, _consts[34]))
	an = Fn10001(m, am, 0, 8580213, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn9438(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5258(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, N, c, l, v, O, P, w, n, Q, R, S, T, U, b, V int32
	var W, X, Y, Z, aa, x, ab, d, h, ac, y, ad, z, ae, af, ag int32
	var o, A, ah, ai, aj, ak, B, C, al, am, i, an, D, E, p, e int32
	var q, g, F, r, G, H, j, k, I, J, ao, ap, s, aq, ar, f int32
	var as, at, K, au, t, av, L, aw int32
	_, _ = W, al
	u = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == u {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if P&8 == 0 {
		goto h
	}
	w = 10
i:
	n = 0
	Fn9525(m, w, l, n, n, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
h:
	R = Fn5307(m, l0+48, l, c+4, c+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if T == 8 {
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, _consts[35]))
	W = Fn9980(m, V, 8413189, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	v = 1
	Fn9524(m, v, -1)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		w = v
		goto i
	}
a:
	return
n:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if ac&2 != 0 {
		goto o
	}
	ah = Fn5446(m, b, h, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 <= ah {
		goto e
	}
	Fn9438(m, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	Y = Fn5545(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 0 <= Y {
		goto n
	}
	Fn5012(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(U-8)))
	if b != 0 {
		goto p
	}
	goto k
l:
	Fn9438(m, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto m
e:
	Fn9438(m, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if B == 0 {
		goto q
	}
	if B&2 != 0 {
		goto f
	}
	i = Fn5458(m, b, c+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if i != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y != 0 {
		goto t
	}
u:
	Fn11741(m, b+136, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+140))
	o = ag
	A = af
v:
	if d != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + o
	goto e
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+144))
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(ad-z) {
		o = z
		A = y
		goto v
	}
	goto u
w:
	base.MemoryCopy(m, o+A, h, d)
	goto x
q:
	C = 0
	al = Fn5554(m, l0, l1, b, C, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
f:
	s = Fn5549(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 3825
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(ar)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if as != 10 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if L&65280 == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aw + 1
	goto b
r:
	D = 9121617
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if E == 0 {
		goto z
	}
	p = i + 1
	e = D
	q = 6
	g = E
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != F {
		j = e
		k = g
		goto c
	}
	if F == 0 {
		j = e
		k = g
		goto c
	}
	if q == 0 {
		j = e
		k = g
		goto c
	}
	r = 1
	G = e + r
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if H != 0 {
		p = p + r
		e = G
		q = q - r
		g = H
		goto A
	}
	j = G
	k = 0
c:
	I = j
	J = k
B:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	Fn9438(m, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if J-ao == 0 {
		goto f
	}
	goto s
z:
	I = D
	J = 0
	goto B
y:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if K&65280 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
	goto b
}
func Fn5387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, bh, ar, as, d, bi, bj, b, at, bk, bl, e, bm, au, av, P int32
	var Q, aw, bn, ax, bo, ay, R, az, S, bp, bq, T, f, aA, br, aB int32
	var bs, bt, bu, aC, U, aD, V, i, j, W, bv, bw, aE, aF, aG, z int32
	var A, bx, by, bz, aH, X, aI, Y, k, l, Z, bA, bB, aJ, aK, aL int32
	var B, C, bC, bD, bE, aM, bF, n, bG, bH, bI, bJ, aN, bK, g, o int32
	var aO, aa, aP, ab, p, q, ac, bL, bM, aQ, aR, aS, D, E, bN, bO int32
	var bP, aT, ad, aU, ae, r, s, af, bQ, bR, aV, aW, aX, F, G, bS int32
	var bT, bU, aY, ag, aZ, ah, t, u, ai, bV, bW, a0, a1, a2, H, I int32
	var bX, bY, bZ, a3, aj, a4, ak, v, w, al, b0, b1, a5, a6, a7, J int32
	var K, b2, b3, b4, a8, am, a9, an, x, y, ao, b5, b6, ba, bb, bc int32
	var L, N, b7, b8, b9, bd, ap, ca, cb, cc, cd, be, ce, O, h, bf int32
	var cf, bg, cg, c int32
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aq != 0 {
		goto v
	}
w:
	ap = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ca == ap {
		c = ap
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cb != 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cc != 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cd == 0 {
		c = ap
		goto b
	}
k:
	be = 0
	Fn8924(m, be, 2, 9091059, be)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto c
	}
	O = -1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h == 0 {
		c = O
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bf&64 != 0 {
		c = O
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	bg = cf - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		c = O
		goto b
	}
	if bf&128 != 0 {
		goto x
	}
	Fn9438(m, h)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto c
	}
	c = O
b:
	return c
v:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = 0
	as = aq
	d = bh
y:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bi&4 != 0 {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b = bj
	at = d + 24
A:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch bk {
	case 0:
		goto a
	default:
		e = d
	case 10:
		goto B
	}
C:
	if b != 0 {
		goto D
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bK != 6 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	o = g + 16
	aO = 8877410
	aa = 0
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aP == aa {
		D = aO
		E = aa
		goto d
	}
	ab = g + 17
	p = aO
	q = aP
E:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ac == 0 {
		goto F
	}
	if q == ac {
		goto l
	}
	bL = Fn27806(m, q)
	a = m.M
	bM = Fn27806(m, ac)
	a = m.M
	if bL == bM {
		goto l
	}
	D = p
	E = q
d:
	bN = Fn27806(m, E)
	a = m.M
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bP = Fn27806(m, bO)
	a = m.M
	if bN-bP == 0 {
		goto G
	}
	aT = 8443292
	ad = 0
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aU == ad {
		F = aT
		G = ad
		goto e
	}
	ae = g + 17
	r = aT
	s = aU
H:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if af == 0 {
		goto I
	}
	if s == af {
		goto m
	}
	bQ = Fn27806(m, s)
	a = m.M
	bR = Fn27806(m, af)
	a = m.M
	if bQ == bR {
		goto m
	}
	F = r
	G = s
e:
	bS = Fn27806(m, G)
	a = m.M
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bU = Fn27806(m, bT)
	a = m.M
	if bS-bU == 0 {
		goto J
	}
	aY = 8739663
	ag = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aZ == ag {
		H = aY
		I = ag
		goto f
	}
	ah = g + 17
	t = aY
	u = aZ
K:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ai == 0 {
		goto L
	}
	if u == ai {
		goto n
	}
	bV = Fn27806(m, u)
	a = m.M
	bW = Fn27806(m, ai)
	a = m.M
	if bV == bW {
		goto n
	}
	H = t
	I = u
f:
	bX = Fn27806(m, I)
	a = m.M
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bZ = Fn27806(m, bY)
	a = m.M
	if bX-bZ == 0 {
		goto M
	}
	a3 = 8962193
	aj = 0
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a4 == aj {
		J = a3
		K = aj
		goto g
	}
	ak = g + 17
	v = a3
	w = a4
N:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if al == 0 {
		goto O
	}
	if w == al {
		goto o
	}
	b0 = Fn27806(m, w)
	a = m.M
	b1 = Fn27806(m, al)
	a = m.M
	if b0 == b1 {
		goto o
	}
	J = v
	K = w
g:
	b2 = Fn27806(m, K)
	a = m.M
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	b4 = Fn27806(m, b3)
	a = m.M
	if b2-b4 == 0 {
		goto P
	}
	a8 = 8962162
	am = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a9 == am {
		L = a8
		N = am
		goto h
	}
	an = g + 17
	x = a8
	y = a9
Q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ao == 0 {
		goto R
	}
	if y == ao {
		goto p
	}
	b5 = Fn27806(m, y)
	a = m.M
	b6 = Fn27806(m, ao)
	a = m.M
	if b5 == b6 {
		goto p
	}
	L = x
	N = y
h:
	b7 = Fn27806(m, N)
	a = m.M
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	b9 = Fn27806(m, b8)
	a = m.M
	if b7-b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 2
a:
	bd = as - 1
	if bd != 0 {
		ar = b
		as = bd
		d = at
		goto y
	}
	goto w
z:
	b = ar
	at = d + 16
	goto A
B:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	e = bl + 8
	goto C
D:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bm != 5 {
		goto q
	}
	au = b + 16
	av = 9022587
	if au == av {
		goto S
	}
	P = au
	Q = av
	aw = 5
T:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[15]))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[15]))))
	if ax == ay {
		goto U
	}
	S = ax - ay
r:
	if S != 0 {
		goto q
	}
	bp = Fn5388(m, e, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	if bp != -1 {
		goto a
	}
	T = -1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f == 0 {
		c = T
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA&64 != 0 {
		c = T
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = br - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		c = T
		goto b
	}
	if aA&128 != 0 {
		goto V
	}
	Fn9438(m, f)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	return -1
q:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch bu - 5 {
	case 0:
		goto W
	default:
		goto a
	case 4:
		goto X
	}
S:
	S = 0
	goto r
Y:
	S = 0
	goto r
U:
	R = 1
	az = aw - R
	if az != 0 {
		P = P + R
		Q = Q + R
		aw = az
		goto T
	}
	goto Y
c:
	return 0
V:
	Fn27978(m, f)
	a = m.M
	return -1
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aM
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bF == 6 {
		goto Z
	}
	bI = Fn11646(m, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	aN = bI
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aN
	goto a
X:
	aH = 8443301
	X = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if aI == X {
		B = aH
		C = X
		goto i
	}
	Y = b + 17
	k = aH
	l = aI
ab:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Z == 0 {
		goto ac
	}
	if l == Z {
		goto t
	}
	bA = Fn27806(m, l)
	a = m.M
	bB = Fn27806(m, Z)
	a = m.M
	if bA == bB {
		goto t
	}
	B = k
	C = l
i:
	bC = Fn27806(m, C)
	a = m.M
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bE = Fn27806(m, bD)
	a = m.M
	if bC-bE != 0 {
		goto a
	}
	aM = 2
	goto s
W:
	aC = 8805701
	U = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if aD == U {
		z = aC
		A = U
		goto j
	}
	V = b + 17
	i = aC
	j = aD
ad:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if W == 0 {
		goto ae
	}
	if j == W {
		goto u
	}
	bv = Fn27806(m, j)
	a = m.M
	bw = Fn27806(m, W)
	a = m.M
	if bv == bw {
		goto u
	}
	z = i
	A = j
j:
	bx = Fn27806(m, A)
	a = m.M
	by = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bz = Fn27806(m, by)
	a = m.M
	if bx-bz != 0 {
		goto a
	}
	aM = 1
	goto s
af:
	z = aF
	A = U
	goto j
ae:
	z = i
	A = j
	goto j
u:
	aE = 1
	aF = i + aE
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aG != 0 {
		V = V + aE
		i = aF
		j = aG
		goto ad
	}
	goto af
ag:
	B = aK
	C = X
	goto i
ac:
	B = k
	C = l
	goto i
t:
	aJ = 1
	aK = k + aJ
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aL != 0 {
		Y = Y + aJ
		k = aK
		l = aL
		goto ab
	}
	goto ag
Z:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bG&64 != 0 {
		aN = n
		goto aa
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bH + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = n
	goto a
ah:
	D = aR
	E = aa
	goto d
F:
	D = p
	E = q
	goto d
l:
	aQ = 1
	aR = p + aQ
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aS != 0 {
		ab = ab + aQ
		p = aR
		q = aS
		goto E
	}
	goto ah
G:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
ai:
	F = aW
	G = ad
	goto e
I:
	F = r
	G = s
	goto e
m:
	aV = 1
	aW = r + aV
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aX != 0 {
		ae = ae + aV
		r = aW
		s = aX
		goto H
	}
	goto ai
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	goto a
aj:
	H = a1
	I = ag
	goto f
L:
	H = t
	I = u
	goto f
n:
	a0 = 1
	a1 = t + a0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a2 != 0 {
		ah = ah + a0
		t = a1
		u = a2
		goto K
	}
	goto aj
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
ak:
	J = a6
	K = aj
	goto g
O:
	J = v
	K = w
	goto g
o:
	a5 = 1
	a6 = v + a5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a7 != 0 {
		ak = ak + a5
		v = a6
		w = a7
		goto N
	}
	goto ak
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 1
	goto a
al:
	L = bb
	N = am
	goto h
R:
	L = x
	N = y
	goto h
p:
	ba = 1
	bb = x + ba
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bc != 0 {
		an = an + ba
		x = bb
		y = bc
		goto Q
	}
	goto al
x:
	Fn27978(m, h)
	a = m.M
	return -1
}
func Fn5389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, az, b, aA, H, aB, aC, I, aD, aE, aF, aG, aH, aI, aJ, J int32
	var aK, aL, K, L, N, O, P, aM, aN, aO, aP, f, c, s, k, aQ int32
	var Q, g, R, d, aR, S, T, l, U, t, u, aS, aT, V, n, W int32
	var aU, v, X, Y, Z, aa, w, aV, ab, aW, ac, o, ad, x, y, aX int32
	var aY, ae, p, af, aZ, z, ag, ah, ai, aj, A, a0, ak, a1, al, am int32
	var B, an, C, D, a2, ao, q, ap, aq, E, a3, a4, F, ar, as, G int32
	var a5, at, a6, e, a7, au, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, h, av, bl, aw, bm, ax, bn, bo, ay, bp, bq, br, bs int32
	var bt, r int32
	var i int64
	var bu float64
	j = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+102)) = uint16(j)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 124
	H = -1
	aB = Fn9560(m, aA, 8993370, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == -1 {
		r = H
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	aE = Fn5387(m, aD, b+56)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == -1 {
		r = H
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	J = 0
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aL != 0 {
		goto i
	}
	K = J
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L != 0 {
		goto k
	}
	N = 0
l:
	O = aG + (aH + aI) + base.B2i32(aJ != J) + K + N + 4
	P = base.B2i32(L != 0)
m:
	aM = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b+40, O, l2, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn5473(m, l1, b+124, b+112)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if l5 != 0 {
		goto n
	}
	au = 0
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn5441(m, b+40, a8, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn5441(m, b+40, bb, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+88))
	Fn5476(m, b+40, base.I32_trunc_sat_f64_s(bu))
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5441(m, b+40, bf, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn5385(m, l1, b+40, au, b+56)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if aO != 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if av&64 != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = bl - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto c
	}
	if av&128 != 0 {
		goto r
	}
	Fn9438(m, h)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
c:
	ax = 0
	if base.B2i32(l5 == ax)|base.B2i32(P == ax) != 0 {
		goto f
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+102)))
	if bn == bo {
		goto f
	}
	ay = 0
	Fn8924(m, ay, 2, 8454495, ay)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9438(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	r = -1
e:
	m.G0 = b + 128
	return r
a:
	return 0
h:
	O = 4
	P = j
	goto m
i:
	K = aK | 2
	goto j
k:
	N = 2
	goto l
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	s = 0
	if c <= s {
		g = s
		goto g
	}
	k = s
s:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+k))))
	if aQ == 123 {
		g = k
		goto g
	}
	Q = k + 1
	if c != Q {
		k = Q
		goto s
	}
t:
	if c <= 0 {
		goto u
	}
	T = 0
	if c != 1 {
		goto v
	}
	aa = f
	w = T
w:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = 8
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((aV^int32(uint32(w&65280)>>(uint(ab)%32)))<<1)+uint32(_consts[36]))))
	e = aW ^ w<<(uint(ab)%32)
b:
	a7 = e & 16383
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(a7)
	au = b + 102
	goto o
x:
	if d <= 0 {
		goto y
	}
	al = f + g
	am = 0
	if d != 1 {
		goto z
	}
	as = al
	G = am
A:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	at = 8
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32((a5^int32(uint32(G&65280)>>(uint(at)%32)))<<1)+uint32(_consts[36]))))
	e = a6 ^ G<<(uint(at)%32)
	goto b
d:
	if c <= 0 {
		goto B
	}
	ac = 0
	if c != 1 {
		goto C
	}
	aj = f
	A = ac
D:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ak = 8
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32((a0^int32(uint32(A&65280)>>(uint(ak)%32)))<<1)+uint32(_consts[36]))))
	e = a1 ^ A<<(uint(ak)%32)
	goto b
E:
	if g^-1+c == d {
		goto d
	}
	if d != 0 {
		goto x
	}
	goto d
g:
	if c == g {
		goto t
	}
	R = g + 1
	if c <= R {
		goto d
	}
	d = 0
F:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+(f+R)))))
	if aR == 125 {
		goto E
	}
	S = d + 1
	if g^-1+c != S {
		d = S
		goto F
	}
	goto d
u:
	e = 0
	goto b
v:
	l = f
	U = c & 2147483646
	t = T
G:
	u = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l+u))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	V = 65280
	n = 8
	W = int32(*(*uint16)(unsafe.Add(a, uint32((aT^int32(uint32(t&V)>>(uint(n)%32)))<<(uint(u)%32))+uint32(_consts[36]))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32((aS^int32(uint32((W^t<<(uint(n)%32))&V)>>(uint(n)%32)))<<(uint(u)%32))+uint32(_consts[36]))))
	v = aU ^ W<<(uint(n)%32)
	X = 2
	Y = l + X
	Z = U - X
	if Z != 0 {
		l = Y
		U = Z
		t = v
		goto G
	}
	if c&1 == 0 {
		e = v
		goto b
	}
	aa = Y
	w = v
	goto w
B:
	e = 0
	goto b
C:
	o = f
	ad = c & 2147483646
	x = ac
H:
	y = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(o+y))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ae = 65280
	p = 8
	af = int32(*(*uint16)(unsafe.Add(a, uint32((aY^int32(uint32(x&ae)>>(uint(p)%32)))<<(uint(y)%32))+uint32(_consts[36]))))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32((aX^int32(uint32((af^x<<(uint(p)%32))&ae)>>(uint(p)%32)))<<(uint(y)%32))+uint32(_consts[36]))))
	z = aZ ^ af<<(uint(p)%32)
	ag = 2
	ah = o + ag
	ai = ad - ag
	if ai != 0 {
		o = ah
		ad = ai
		x = z
		goto H
	}
	if c&1 == 0 {
		e = z
		goto b
	}
	aj = ah
	A = z
	goto D
y:
	e = 0
	goto b
z:
	B = al
	an = d & 2147483646
	C = am
I:
	D = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(B+D))))
	ao = 65280
	q = 8
	ap = int32(*(*uint16)(unsafe.Add(a, uint32((a2^int32(uint32(C&ao)>>(uint(q)%32)))<<(uint(D)%32))+uint32(_consts[36]))))
	aq = 2
	E = B + aq
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((ap^C<<(uint(q)%32))&ao)>>(uint(q)%32))^a3)<<(uint(D)%32))+uint32(_consts[36]))))
	F = a4 ^ ap<<(uint(q)%32)
	ar = an - aq
	if ar != 0 {
		B = E
		an = ar
		C = F
		goto I
	}
	if d&1 == 0 {
		e = F
		goto b
	}
	as = E
	G = F
	goto A
p:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9438(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto q
r:
	Fn27978(m, h)
	a = m.M
	goto c
f:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bt
	r = 0
	goto e
}
func Fn5468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, an, b, i, D, E, s, d, e, t, ao, ap, F, G, H, j int32
	var k, aq, ar, as, I, u, J, v, f, g, w, at, au, K, L, N int32
	var l, n, av, aw, ax, o, ay, O, az, aA, aB, P, Q, aC, aD, h int32
	var x, R, aE, aF, aG, S, aH, T, aI, U, V, p, aJ, aK, W, y int32
	var c, aL, aM, X, aN, Y, aO, aP, aQ, Z, aR, aa, aS, aT, z, ab int32
	var ac, aU, aV, aW, ad, aX, aY, aZ, A, ae, af, a0, a1, a2, ag, a3 int32
	var ah, a4, a5, ai, a6, aj, B, a7, a8, ak, a9, ba, q, bb, C, bc int32
	var al, bd, be, am int32
	var bf int64
	_ = aY
	r = 0
	an = m.G0
	b = an - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	D = 8875316
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if E == r {
		j = D
		k = r
		goto b
	}
	s = i + 1
	d = D
	e = E
o:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t == 0 {
		goto p
	}
	if e == t {
		goto e
	}
	ao = Fn27806(m, e)
	a = m.M
	ap = Fn27806(m, t)
	a = m.M
	if ao == ap {
		goto e
	}
	j = d
	k = e
b:
	aq = Fn27806(m, k)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	as = Fn27806(m, ar)
	a = m.M
	if aq-as != 0 {
		goto q
	}
	o = 2
r:
	ay = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if ay != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2+o<<2)+76))
	if O == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(O)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = az
f:
	aA = Fn11253(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = P - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	if P != 0 {
		goto s
	}
t:
	Fn9438(m, l4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aj = l2 + o<<2
	B = *(*int32)(unsafe.Add(a, uint32(aj)+76))
	if B == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if a7 != 0 {
		goto g
	}
	Fn11312(m, B)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ak = aj + 76
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	Fn9438(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bb != 10 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+12))
	al = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	if al&65280 != 0 {
		goto v
	}
w:
	Fn11796(m, b+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
x:
	am = 0
y:
	m.G0 = b + 32
	return am
z:
	j = G
	k = r
	goto b
p:
	j = d
	k = e
	goto b
e:
	F = 1
	G = d + F
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if H != 0 {
		s = s + F
		d = G
		e = H
		goto o
	}
	goto z
q:
	I = 8875329
	u = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if J == u {
		l = I
		n = u
		goto c
	}
	v = i + 1
	f = I
	g = J
A:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w == 0 {
		goto B
	}
	if g == w {
		goto h
	}
	at = Fn27806(m, g)
	a = m.M
	au = Fn27806(m, w)
	a = m.M
	if at == au {
		goto h
	}
	l = f
	n = g
c:
	av = Fn27806(m, n)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ax = Fn27806(m, aw)
	a = m.M
	o = base.B2i32(av-ax == 0)
	goto r
C:
	l = L
	n = u
	goto c
B:
	l = f
	n = g
	goto c
h:
	K = 1
	L = f + K
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if N != 0 {
		v = v + K
		f = L
		g = N
		goto A
	}
	goto C
a:
	return 0
s:
	Q = l2 + o<<2 + 76
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aC = Fn5467(m, l2, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto E
	}
F:
	Fn9438(m, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aM == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aN - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
i:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if aQ == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aR - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	am = -1
	goto y
G:
	z = 0
	ab = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ab == z {
		A = z
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aV = Fn11250(m, ab, ac+16, aU)
	a = m.M
	if aV == 0 {
		A = z
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aY = Fn11310(m, aW, ad+16, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	A = 1
k:
	ae = 16
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	Fn9574(m, b+ae, af+ae, a0, A)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if a2 == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ai - 1
	if ai != 0 {
		goto D
	}
	goto t
E:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	x = 1
	R = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aE&4 != 0 {
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T+(aI|x)<<2)))
	if U == -1 {
		y = R
		goto d
	}
	V = U
I:
	p = V + T
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aJ != x {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aK != 0 {
		goto m
	}
	c = p
n:
	if c != 0 {
		goto G
	}
	goto F
d:
	c = y
	goto n
H:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(x) < uint32(aF) {
		goto J
	}
K:
	c = 0
	goto n
J:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	S = aG + 16
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if aH != 0 {
		y = S
		goto d
	}
	goto K
L:
	y = R
	goto d
m:
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W != -1 {
		V = W
		goto I
	}
	goto L
u:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto x
v:
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bd + 1
	goto w
}
func Fn5838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, j, d, v, w, k, x, y, z, A, B, C, D, E int32
	var l, F, n, G, H, I, o, J, K, p, L, q, N, O, g, P int32
	var Q, R, S, T, U, r, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av int32
	var s, f, aw, h, t, i, ax, u int64
	_, _, _ = y, aa, ai
	e = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	d = j - 83312
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v)+120)))
	k = base.B2i32(w != 1)
	*(*uint16)(unsafe.Add(a, uint32(j-83304))) = uint16(k)
	if k == e {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-48))) = c + -24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -16
	B = Fn9560(m, A, 8719061, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = Fn5565(m, D, c+-25)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	l = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if F == l {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+152)))
	if G&2 != 0 {
		goto h
	}
	o = l
i:
	f = s
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J == 7 {
		goto k
	}
	t = f
l:
	g = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S = Fn5321(m, c+-4, g, g, g, t, P, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = Fn5837(m, d, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if r < 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = Fn5927(m, d, r, W, S)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 0 {
		goto n
	}
	ae = Fn5958(m, l1, d, 0, c+-40)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != -1 {
		goto o
	}
p:
	ah = *(*int32)(unsafe.Add(a, _consts[37]))
	ai = Fn9980(m, ah, 8850914, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9438(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b - -64
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[37]))
	y = Fn9980(m, x, 8854079, 0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	H = Fn5473(m, n, c+-8, c+-12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = base.B2i32(H == 0)
	goto i
q:
	if o == 0 {
		goto r
	}
	u = i
s:
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5564(m, au, u)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if K == 0 {
		h = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	q = L - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		h = f
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	h = aw
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	t = h
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	Z = *(*int32)(unsafe.Add(a, _consts[37]))
	aa = Fn9980(m, Z, 8850887, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9438(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9438(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+152))
	if ap&1 == 0 {
		goto d
	}
	if i == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if ar == 0 {
		f = i
		goto j
	}
d:
	goto q
o:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ag == 7 {
		goto t
	}
	goto p
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9438(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = ax
	goto s
}
func Fn5872(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, C, b, d, D, n, E, g, F, G, o, H, I, h, J, K int32
	var p, L, N, i, q, O, r, P, Q, j, k, s, t, u, v, R int32
	var S, w, T, U, x, V, e, l, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, y, am, an, ao, ap, c, aq, ar int32
	var as, z, at, A, au, B, av int32
	_ = ak
	f = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 4 {
		goto g
	}
	g = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto h
	}
	o = 2
	H = Fn9548(m, g, b+28, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		j = g
		k = o
		goto c
	}
i:
	h = l0 + 80
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == 4 {
		goto j
	}
	p = 3
	L = Fn9548(m, h, b+24, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		j = h
		k = p
		goto c
	}
k:
	i = l0 + 96
	q = 4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if O == q {
		goto l
	}
	P = Fn9548(m, i, b+20, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto m
	}
	j = i
	k = q
c:
	s = j
	t = k
	u = 9
n:
	v = 0
	Fn9525(m, u, t, v, v, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if T < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U < 0 {
		goto e
	}
	if 0 <= w {
		goto o
	}
e:
	x = 0
	Fn8924(m, x, 2, 8777197, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = S
	goto d
g:
	n = 4
	Fn9524(m, n, n)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		s = f
		t = f
		u = 1
		goto n
	}
a:
	return
h:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	goto k
l:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	w = r
	goto d
o:
	e = d - 83312
	l = Fn5837(m, e, l0+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l < 0 {
		goto p
	}
	Fn5440(m, b+8, 3, 9099178, 7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5476(m, b+8, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5476(m, b+8, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn5476(m, b+8, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = Fn5909(m, e, l, af, ag, 42)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah < 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an)+120)))
	if ao != 1 {
		goto r
	}
	c = Fn9459(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(as)
	z = d - 17756
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if at == 0 {
		goto s
	}
	A = d - 17752
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(A))) = c
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		goto b
	}
	Fn9438(m, B)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	aj = *(*int32)(unsafe.Add(a, _consts[37]))
	ak = Fn9980(m, aj, 8850971, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	Fn9438(m, y)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto u
r:
	Fn5953(m, l0, l1, e, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto f
}
func Fn6049(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, F, d, r, s, G, H, t, I, u, b, J, v, w, l, K int32
	var e, L, N, n, O, P, Q, R, f, o, S, x, g, T, U, y int32
	var p, V, h, W, X, i, Y, Z, aa, ab, c, q, ac, z, j, A int32
	var ad, ae, B, C, af, k, ag, ah, D int32
	_, _ = Q, aa
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if r == 0 {
		goto c
	}
	u = d - 32
	b = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = J & 262144
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == 0 {
		goto d
	}
	if v == 0 {
		goto e
	}
	p = Fn9469(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.MemoryCopy(m, p, b, int32(156))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if W&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = h
	i = p
h:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	Z = *(*int32)(unsafe.Add(a, _consts[39]))
	aa = Fn9569(m, l1, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(c-16))) = i
	*(*int32)(unsafe.Add(a, uint32(c-12))) = w
	if Y != 0 {
		goto i
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = j
	A = 6
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ad&64 != 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
	B = 262
l:
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = k
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ag&64 != 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
	D = 262
n:
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = D
o:
	return
b:
	Fn9523(m)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return
	}
a:
	return
c:
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	if s != 0 {
		goto p
	}
q:
	t = 0
	Fn11869(m, t, 8491073, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
p:
	G = *(*int32)(unsafe.Add(a, uint32(s)+16))
	H = *(*int32)(unsafe.Add(a, _consts[38]))
	if G == H {
		goto o
	}
	goto q
d:
	if v == 0 {
		goto r
	}
	l = Fn9469(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.MemoryCopy(m, l, b, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if L&64 == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e
	n = l
u:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	P = *(*int32)(unsafe.Add(a, _consts[40]))
	Q = Fn9569(m, l1, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f-16))) = n
	*(*int64)(unsafe.Add(a, uint32(f-12))) = 4294967296
	if O != 0 {
		goto v
	}
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = g
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if T&64 != 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	y = 262
y:
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = y
	return
r:
	n = b
	goto u
s:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
	goto t
v:
	o = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(f-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(f-32))) = o
	goto w
x:
	y = 6
	goto y
e:
	i = b
	goto h
f:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(u)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(c-32))) = q
	goto j
k:
	B = A
	goto l
m:
	D = A
	goto n
}
func Fn6716(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, f, Y, Z, l, u, n, G, aa, ab, v, ac, H, w, x, y int32
	var ad, o, I, J, K, L, c, ae, g, af, N, ag, ah, d, z, ai int32
	var h, e, A, p, O, P, q, Q, B, aj, R, ak, C, al, r, s int32
	var S, b, am, D, E, F, t, an, T, i, j, k, ao, U, ap, aq int32
	var ar, V, as, at, au, W, av, aw int32
	X = m.G0
	f = X - 16
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = l - 4152
	n = *(*int32)(unsafe.Add(a, uint32(u)))
	if n == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l-4148)))
	if ab != 1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l-4128)))
	if v == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac != 23125776 {
		goto c
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	w = f + 12
	x = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if x == H {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if y == 0 {
		goto e
	}
	if w == 0 {
		K = y
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)+60))
	I = ad
	J = y
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	K = J
l:
	L = K
n:
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == 0 {
		goto o
	}
	g = Fn9485(m, c&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	N = g + 16
	if c != 0 {
		goto p
	}
q:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(c+N))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	h = ah
	e = g
	A = 22
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	P = base.B2i32(p != 0) & base.B2i32(uint32(p) < uint32(O))
	if P != 0 {
		goto r
	}
	q = h + 16
s:
	if P != 0 {
		goto t
	}
	Q = 0
u:
	B = O + Q
	if A&64 != 0 {
		r = B
		s = q
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	R = aj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		r = B
		s = q
		goto d
	}
	Fn9438(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = B
	s = q
d:
	S = 0
	b = Fn7854(m, s, r, S, S)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = b + 16
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = 0
	if E == F {
		i = F
		goto g
	}
	t = E
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t+(D-1)))))
	if 46 != an {
		goto w
	}
	i = D + t - 1
g:
	if i != 0 {
		goto x
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if at&64 != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	W = au - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	aw = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
b:
	m.G0 = f + 16
	return
j:
	Fn9523(m)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto b
	}
a:
	return
k:
	G = 0
	Fn11869(m, G, 8894106, G)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
i:
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	r = al
	s = C + 16
	goto d
c:
	d = *(*int32)(unsafe.Add(a, uint32(l-4160)))
	if d == 0 {
		C = n
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&64 != 0 {
		h = n
		e = d
		A = z
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
	h = n
	e = d
	A = z
	goto f
e:
	o = 0
	if w == o {
		L = o
		goto n
	}
	I = o
	J = o
	goto m
o:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	C = ae
	goto i
p:
	base.MemoryCopy(m, N, L, c)
	goto q
r:
	q = h + p + 17
	goto s
t:
	Q = p ^ -1
	goto u
w:
	T = t - 1
	if T != 0 {
		t = T
		goto v
	}
	i = F
	goto g
x:
	j = E + (i - D ^ -1)
	k = Fn9485(m, j&-8+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	U = k + 16
	if j != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(j+U))) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aq&64 != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	V = ar - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
y:
	base.MemoryCopy(m, U, i+1, j)
	goto z
}
func Fn6837(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, r, C, D, E, s, F, G, H, I, g, j, J, k, K int32
	var l, L, N, O, n, t, P, Q, e, R, o, u, S, T, U, V int32
	var W, v, X, Y, Z, p, q, aa, c, d, ab, ac, ad, h, ae, af int32
	var i, ag, w, x, y, z, ah, ai, aj, f, ak, A int32
	_ = L
	B = m.G0
	b = B - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(r-24)))
	s = *(*int32)(unsafe.Add(a, uint32(E)))
	F = Fn8035(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	H = *(*int32)(unsafe.Add(a, uint32(r-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	Fn8030(m, b+40, b+24, b+20)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	g = s
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j != 0 {
		goto g
	}
	l = 1
h:
	L = Fn11736(m, b+40, l, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = l
	t = O
i:
	P = 58
	*(*uint8)(unsafe.Add(a, uint32(n+t+15))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = n
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if u&65280 != 0 {
		goto l
	}
m:
	Fn8030(m, b+40, b, b+20)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = W - 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	if v != 0 {
		goto n
	}
	Fn9438(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn8037(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if p != 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, _consts[16]))
	f = aj
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ak&64 != 0 {
		goto p
	}
	A = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
r:
	m.G0 = b + 48
	return
e:
	Fn9523(m)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto r
	}
a:
	return
g:
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(k) < uint32(K) {
		n = k
		t = j
		goto i
	}
	l = k
	goto h
j:
	R = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = R + 1
	goto k
l:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
	goto m
n:
	g = e
	goto f
o:
	q = 0
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(p+aa)+16)) = uint8(q)
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == q {
		f = q
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ab) <= uint32(d) {
		goto s
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad != 1 {
		goto d
	}
	h = Fn9490(m, c, 1, d, 24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	af = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = af & -513
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	f = h
	goto b
s:
	f = c
	goto b
d:
	i = Fn9485(m, d&-8+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(d) < uint32(w) {
		goto t
	}
	x = w
u:
	y = x + 1
	if y != 0 {
		goto v
	}
w:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	f = i
	goto b
t:
	x = d
	goto u
v:
	z = 16
	base.MemoryCopy(m, i+z, c+z, y)
	goto w
x:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai - 1
	goto y
p:
	A = 6
	goto q
}
func Fn7677(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, b, j, U, d, V, k, W, X, Y, Z, u, l, aa, ab, ac int32
	var ad, v, ae, n, w, x, e, c, af, ag, y, ah, z, ai, o, p int32
	var A, B, C, f, D, g, E, aj, F, G, ak, al, H, am, an, ao int32
	var ap, aq, ar, I, as, at, q, J, K, L, au, N, r, av, aw, O int32
	var h, s, ax, P, t, i, Q, ay, az, aA, R, aB int32
	var aC, aD, aE, S, aF float64
	T = m.G0
	b = T - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-4) <= 4294967292 {
		goto k
	}
	k = l0 + 48
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W&254 == 4 {
		goto l
	}
	X = Fn9552(m, k, b+12, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto f
	}
	Fn9525(m, 9, 1, 0, 22, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
k:
	Fn9524(m, 1, 3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto b
	}
a:
	return
f:
	u = 1
	if j == u {
		r = u
		goto c
	}
	l = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 4 {
		goto m
	}
	ac = Fn9548(m, l, b+8, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto g
	}
	v = 0
	Fn9525(m, 9, 2, v, v, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	goto f
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if Q != 4 {
		goto i
	}
	if t < 0 {
		goto i
	}
	aC = Fn11645(m, i)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = aC
	goto b
d:
	if uint32(h-1) < 8 {
		P = h
		t = s
		goto h
	}
	Fn9533(m, 3, 9248864, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 1 < uint32(aw) {
		goto n
	}
	O = 0
o:
	h = r
	s = O
	goto d
g:
	if j != 3 {
		r = 1
		goto c
	}
	n = l0 + 80
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if w == 8 {
		goto p
	}
	F = w
q:
	if F&255 == 4 {
		goto r
	}
	am = Fn9548(m, n, b+4, 3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, _consts[41]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	Fn9525(m, 7, 3, aq+16, 0, n)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	goto g
j:
	au = *(*int32)(unsafe.Add(a, uint32(K-8)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[42]))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	h = N
	s = L
	goto d
t:
	I = 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(I) < uint32(at) {
		goto u
	}
	q = 0
v:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if J == 0 {
		P = I
		t = q
		goto h
	}
	K = J
	L = q
	goto j
p:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(x)+16))
	c = *(*int32)(unsafe.Add(a, _consts[41]))
	if e == c {
		goto w
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ah&1 != 0 {
		goto x
	}
	C = e
y:
	f = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(f == c)
	if f == c {
		g = D
		goto e
	}
	if f != 0 {
		C = f
		goto y
	}
	g = D
e:
	E = g
z:
	if E != 0 {
		goto t
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	F = aj
	goto q
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 1 < uint32(ag) {
		goto A
	}
	y = 0
B:
	K = x
	L = y
	goto j
A:
	y = af
	goto B
x:
	z = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if z == 0 {
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+288))
	o = ai
	p = z - 1
D:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = base.B2i32(A == c)
	if A == c {
		g = B
		goto e
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto D
	}
	g = B
	goto e
C:
	E = 0
	goto z
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 1 < uint32(al) {
		goto E
	}
	H = 0
F:
	h = G
	s = H
	goto d
E:
	H = ak
	goto F
s:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = ao
	goto c
u:
	q = as
	goto v
n:
	O = av
	goto o
i:
	if Q == 5 {
		goto G
	}
	aE = Fn11645(m, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = aA
	S = aE
H:
	aF = Fn7673(m, S, t, R)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = aF
	goto b
G:
	aD = *(*float64)(unsafe.Add(a, uint32(i)))
	R = P
	S = aD
	goto H
}
func Fn7770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, C, b, s, t, D, j, E, F, u, v, G, g, w, x, y int32
	var z, A, H, k, l, n, o, I, h, e, c, p, q, i, B, d int32
	var J, K, L, f, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y int64
	r = 0
	C = m.G0
	b = C - 112
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s-3) <= 4294967293 {
		goto g
	}
	j = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto h
	}
	u = 1
	v = Fn9542(m, j, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v != 0 {
		g = v
		goto c
	}
	k = 9
	l = 4
	n = j
	o = u
d:
	Fn9525(m, k, o, 0, l, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	m.G0 = b + 112
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1009589776
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = -1167088121787636991
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = int32(uint32(e) >> 29)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e << 3
	c = g + 16
	if uint32(e) < 64 {
		i = w
		goto f
	}
	P = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	Fn7771(m, b+20, b+48)
	a = m.M
	if uint32(e) < 128 {
		i = 64
		goto f
	}
	p = 127
i:
	Fn7771(m, b+20, p+g-47)
	a = m.M
	q = p - -64
	if uint32(q) < uint32(e) {
		p = q
		goto i
	}
	i = q - 63
f:
	B = e - i
	if B != 0 {
		goto j
	}
k:
	Fn7772(m, b, b+20)
	a = m.M
	if h != 0 {
		goto l
	}
	f = Fn9464(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 171798691840
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn11767(m, f+16, b, 20)
	a = m.M
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(f+56))) = uint8(O)
	goto e
m:
	h = base.B2i32(A != 0)
	goto b
n:
	h = 0
	goto b
g:
	t = 1
	Fn9524(m, t, 2)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		k = t
		l = 0
		n = r
		o = r
		goto d
	}
a:
	return
c:
	w = 0
	if s == 1 {
		h = w
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == 3 {
		h = 1
		goto b
	}
	y = 2
	if x == y {
		goto n
	}
	z = l0 - -64
	A = Fn9545(m, z, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if A != 2 {
		goto m
	}
	k = 9
	l = y
	n = z
	o = 2
	goto d
h:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	g = F
	goto c
j:
	base.MemoryCopy(m, b+48, c+i, B)
	goto k
l:
	d = Fn9461(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	X = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Y
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	goto e
}
func Fn8038(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, B, o, C, j, D, E, p, f, F, G, q, H, I, r int32
	var s, k, J, l, K, L, N, O, P, t, Q, R, e, S, T, U int32
	var u, V, n, W, b, d, X, Y, Z, h, aa, ab, i, ac, v, w int32
	var x, y, ad, ae, af, g, ag, z int32
	_ = O
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 1 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[43]))
	if E == 0 {
		goto f
	}
g:
	f = Fn9463(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn11252(m, f, 16, 1104, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = q
	H = *(*int32)(unsafe.Add(a, _consts[43]))
	if H != 0 {
		k = f
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = f
	r = f
	s = 1
i:
	*(*int32)(unsafe.Add(a, _consts[45])) = s
	k = r
h:
	Fn8031(m, c+8, l0+48, k, 0, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, _consts[43]))
	if N == 0 {
		goto l
	}
m:
	Fn11312(m, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn9438(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
n:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	if S != 0 {
		goto o
	}
	if e != 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, _consts[16]))
	g = af
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ag&64 != 0 {
		goto q
	}
	z = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
b:
	m.G0 = c + 16
	return
e:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn9525(m, 1, j, j, j, j)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	return
s:
	I = *(*int32)(unsafe.Add(a, _consts[44]))
	r = I
	s = p + 1
	goto i
f:
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	if p != 0 {
		goto s
	}
	goto g
j:
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l+K)+16)) = uint8(L)
	goto k
l:
	O = 25552660
	P = *(*int32)(unsafe.Add(a, _consts[45]))
	t = P - 1
	*(*int32)(unsafe.Add(a, _consts[45])) = t
	if t != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	goto m
o:
	if e == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	u = U - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto b
	}
	Fn9438(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
p:
	n = 0
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(e+W)+16)) = uint8(n)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b == n {
		g = n
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(X) <= uint32(d) {
		goto t
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Y&64 != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z != 1 {
		goto d
	}
	h = Fn9490(m, b, 1, d, 24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab & -513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = h
	goto c
t:
	g = b
	goto c
d:
	i = Fn9485(m, d&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(v) {
		goto u
	}
	w = v
v:
	x = w + 1
	if x != 0 {
		goto w
	}
x:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ad&64 == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = i
	goto c
u:
	w = d
	goto v
w:
	y = 16
	base.MemoryCopy(m, i+y, b+y, x)
	goto x
y:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae - 1
	goto z
q:
	z = 6
	goto r
}
func Fn8271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, Z, f, aa, ab, k, ac, o, z, g, ad, i, d, G, p, ae int32
	var H, q, af, I, J, r, ag, K, ah, b, ai, aj, ak, al, am, an int32
	var ao, L, ap, aq, ar, l, as, A, N, B, h, at, j, e, O, s int32
	var au, P, t, av, Q, R, u, aw, S, ax, c, ay, az, aA, aB, aC int32
	var T, aD, aE, aF, C, v, aG, U, w, V, W, n, aH, D, aI, E int32
	var x, aJ, X, y, F int32
	if uint32(l2) <= uint32(l1) {
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Z != 91 {
		goto h
	}
	W = l1 + 1
	n = Fn8269(m, l0, W, l2, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = W
	if uint32(l2) <= uint32(n) {
		F = l2
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aI != 58 {
		goto j
	}
	E = n + 1
	if uint32(l2) <= uint32(E) {
		y = l2
		goto e
	}
	x = E
k:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 9 < uint32((aJ-48)&255) {
		goto l
	}
	X = x + 1
	if X != l2 {
		x = X
		goto k
	}
	y = l2
e:
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = E
	return y
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = l2
	return l2
d:
	return F
h:
	f = l1
m:
	if uint32(l2) <= uint32(f) {
		goto n
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch ao - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto o
	default:
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = f
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, l3, 4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = l
	N = 0
	if l == N {
		T = N
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	h = *(*int32)(unsafe.Add(a, uint32(A)+20))
	at = m.G0
	j = at - 16
	m.G0 = j
	e = 1
	if l == 0 {
		c = e
		goto a
	}
	if B == 0 {
		c = e
		goto a
	}
	if uint32(h) <= uint32(B) {
		c = e
		goto a
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(O)
	s = Fn8242(m, j+12, B, h)
	a = m.M
	if s == O {
		c = e
		goto a
	}
	if uint32(h) <= uint32(s) {
		c = e
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if au != 46 {
		c = e
		goto a
	}
	P = j + 12
	Fn8243(m, P, l)
	a = m.M
	t = Fn8242(m, P, s+1, h)
	a = m.M
	if t == 0 {
		c = e
		goto a
	}
	if uint32(h) <= uint32(t) {
		c = e
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if av != 46 {
		c = e
		goto a
	}
	Q = j + 12
	R = 1
	Fn8243(m, Q, l+R)
	a = m.M
	u = Fn8242(m, Q, t+R, h)
	a = m.M
	if u == 0 {
		c = e
		goto a
	}
	if uint32(h) <= uint32(u) {
		c = e
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aw != 46 {
		c = e
		goto a
	}
	S = j + 12
	Fn8243(m, S, l+2)
	a = m.M
	ax = Fn8242(m, S, u+1, h)
	a = m.M
	if ax != h {
		c = e
		goto a
	}
	Fn8243(m, j+12, l+3)
	a = m.M
	c = 0
a:
	m.G0 = j + 16
	if c != 0 {
		goto q
	}
r:
	T = 1
p:
	if T == 0 {
		goto s
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aF != 58 {
		goto t
	}
	C = f + 1
	if uint32(l2) <= uint32(C) {
		w = l2
		goto f
	}
	v = C
u:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 9 < uint32((aG-48)&255) {
		goto v
	}
	U = v + 1
	if U != l2 {
		v = U
		goto u
	}
	w = l2
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = C
	F = w
	goto d
w:
	return 0
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = f
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	k = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l3, 4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = k
	if k != 0 {
		goto x
	}
	Fn8267(m, o, l3)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
		return 0
	}
c:
	return 0
x:
	z = *(*int32)(unsafe.Add(a, uint32(o)+16))
	g = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ad = m.G0
	i = ad - 16
	m.G0 = i
	d = 1
	if k == 0 {
		b = d
		goto b
	}
	if z == 0 {
		b = d
		goto b
	}
	if uint32(g) <= uint32(z) {
		b = d
		goto b
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(G)
	p = Fn8242(m, i+12, z, g)
	a = m.M
	if p == G {
		b = d
		goto b
	}
	if uint32(g) <= uint32(p) {
		b = d
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ae != 46 {
		b = d
		goto b
	}
	H = i + 12
	Fn8243(m, H, k)
	a = m.M
	q = Fn8242(m, H, p+1, g)
	a = m.M
	if q == 0 {
		b = d
		goto b
	}
	if uint32(g) <= uint32(q) {
		b = d
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if af != 46 {
		b = d
		goto b
	}
	I = i + 12
	J = 1
	Fn8243(m, I, k+J)
	a = m.M
	r = Fn8242(m, I, q+J, g)
	a = m.M
	if r == 0 {
		b = d
		goto b
	}
	if uint32(g) <= uint32(r) {
		b = d
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ag != 46 {
		b = d
		goto b
	}
	K = i + 12
	Fn8243(m, K, k+2)
	a = m.M
	ah = Fn8242(m, K, r+1, g)
	a = m.M
	if ah != g {
		b = d
		goto b
	}
	Fn8243(m, i+12, k+3)
	a = m.M
	b = 0
b:
	m.G0 = i + 16
	if b == 0 {
		F = l2
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[ak].(func(*base.Module, int32, int32))(m, l3, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(am)+24)) = 0
	return l2
o:
	L = Fn8270(m, l0, f, l2, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	if L != 0 {
		f = L
		goto m
	}
	goto w
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aA].(func(*base.Module, int32, int32))(m, l3, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = 0
	goto r
s:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, aD, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 3
	return 0
t:
	return f
v:
	w = v
	goto f
i:
	return 0
j:
	return n
l:
	y = x
	goto e
}
func Fn8282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var T, i, y, z, g, U, V, W, X, Y, h, b, Z, aa, p, ab int32
	var q, ac, r, A, ad, e, s, ae, af, ag, B, C, D, j, k, E int32
	var ah, F, ai, aj, ak, t, G, u, al, am, an, ao, v, ap, aq, ar int32
	var as, H, I, at, au, J, av, aw, ax, ay, az, K, aA, L, aB, w int32
	var aC, aD, aE, f, aF, aG, d, N, l, aH, O, n, aI, P, Q, o int32
	var aJ, R, aK, aL, x, aM, S, aN, c int32
	var aO int64
	T = m.G0
	i = T - 16
	m.G0 = i
	y = 2
	if l0 == 0 {
		c = y
		goto a
	}
	z = 0
	if base.B2i32(l2 == z) == base.B2i32(l3 != z) {
		c = y
		goto a
	}
	if l4 == 0 {
		goto p
	}
	g = 0
	if l4 == g {
		h = g
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if U == 0 {
		h = g
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if V == 0 {
		h = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if W == 0 {
		h = g
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if X == 0 {
		h = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	h = base.B2i32(Y != 0)
d:
	if h == 1 {
		b = l4
		goto i
	}
	c = 10
a:
	m.G0 = i + 16
	return c
i:
	if l2 == 0 {
		goto q
	}
	switch l1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
e:
	if l0 == 0 {
		goto v
	}
	F = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai != 0 {
		t = F
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj != 0 {
		t = F
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = base.B2i32(ak != 0)
j:
	G = t
w:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u != 0 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ap != 1 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v == aq {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[ar].(func(*base.Module, int32, int32))(m, b, v)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	H = 20
z:
	*(*int32)(unsafe.Add(a, uint32(H+l0))) = 0
y:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I != 0 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[av].(func(*base.Module, int32, int32))(m, b, J)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
l:
	if l2 == 0 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aA == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	w = 3
	aC = Fn8228(m, l0+16, i+8, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if aC == 0 {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	switch l1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
f:
	c = 0
	goto a
p:
	b = 25489312
	goto i
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z != 0 {
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aa == 0 {
		goto e
	}
	c = 15
	goto a
H:
	c = 14
	goto a
s:
	E = Fn8285(m, l2, l3, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if E != 0 {
		c = E
		goto a
	}
	goto e
u:
	if l2 == 0 {
		goto I
	}
	if l3 == 0 {
		goto J
	}
	if uint32(l3) <= uint32(l2) {
		j = 1
		goto g
	}
	e = l2
K:
	s = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch ae - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		B = e
		goto m
	default:
		j = s
	case 4:
		goto L
	}
g:
	k = j
h:
	if k != 0 {
		goto e
	}
	c = 1
	goto a
t:
	A = Fn8286(m, l2, l3, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if A == 0 {
		goto e
	}
	c = A
	goto a
r:
	p = 0
	ab = m.G0
	q = ab - 16
	m.G0 = q
	if l2 == p {
		r = p
		goto n
	}
	if l3 == 0 {
		r = p
		goto n
	}
	ac = Fn8241(m, q+12, l2, l3)
	a = m.M
	r = base.B2i32(ac == 0)
n:
	m.G0 = q + 16
	if r != 0 {
		goto e
	}
	c = 1
	goto a
c:
	return 0
I:
	k = 0
	goto h
J:
	k = 0
	goto h
M:
	j = C
	goto g
m:
	C = 1
	D = B + C
	if uint32(D) < uint32(l3) {
		e = D
		goto K
	}
	goto M
L:
	if l3-e < 3 {
		goto N
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch af - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto O
	default:
		j = s
		goto g
	}
N:
	k = 0
	goto h
O:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	switch ag - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		B = e + 2
		goto m
	default:
		j = s
		goto g
	}
v:
	G = 0
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if al != 1 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if u == am {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[an].(func(*base.Module, int32, int32))(m, b, u)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	H = 36
	goto z
A:
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.T0[at].(func(*base.Module, int32, int32))(m, b, I)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto l
B:
	if G != 1 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ax != 0 {
		goto P
	}
Q:
	ay = Fn8237(m, l0, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay != 1 {
		goto R
	}
	K = 0
S:
	c = K
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
	goto Q
R:
	K = 3
	goto S
C:
	L = Fn8258(m, l0, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	if L != 0 {
		c = L
		goto a
	}
	goto D
G:
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aO
	goto f
F:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	x = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, b, 16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	if x == 0 {
		c = w
		goto a
	}
	S = Fn8284(m, x, l2, l3, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	if S == 0 {
		goto f
	}
	c = S
	goto a
E:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	f = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b, 4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	if f == 0 {
		c = w
		goto a
	}
	aG = m.G0
	d = aG - 16
	m.G0 = d
	if f == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	if uint32(l3) <= uint32(l2) {
		goto b
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(N)
	l = Fn8242(m, d+12, l2, l3)
	a = m.M
	if l == N {
		goto b
	}
	if uint32(l3) <= uint32(l) {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aH != 46 {
		goto b
	}
	O = d + 12
	Fn8243(m, O, f)
	a = m.M
	n = Fn8242(m, O, l+1, l3)
	a = m.M
	if n == 0 {
		goto b
	}
	if uint32(l3) <= uint32(n) {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aI != 46 {
		goto b
	}
	P = d + 12
	Q = 1
	Fn8243(m, P, f+Q)
	a = m.M
	o = Fn8242(m, P, n+Q, l3)
	a = m.M
	if o == 0 {
		goto b
	}
	if uint32(l3) <= uint32(o) {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aJ != 46 {
		goto b
	}
	R = d + 12
	Fn8243(m, R, f+2)
	a = m.M
	aK = Fn8242(m, R, o+1, l3)
	a = m.M
	if aK != l3 {
		goto b
	}
	Fn8243(m, d+12, f+3)
	a = m.M
b:
	m.G0 = d + 16
	goto f
	goto f
}
func Fn8313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, b, K, g, L, N, h, O, P, i, j, Q, R, k, S, T int32
	var l, n, o, U, V, p, W, X, q, r, Y, Z, s, aa, ab, t int32
	var u, ac, ad, v, ae, af, w, x, y, ag, c, ah, ai, d, aj, ak int32
	var e, al, am, f, an, ao, z, ap, A, aq, ar, as, B, at, C, au int32
	var av, aw, D, ax, E, ay, az, aA, F, aB, G, aC, aD, aE, H, aF int32
	var I, aG, aH int32
	J = m.G0
	b = J - 96
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if K == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 280
	g = 2
	if l1 != 0 {
		goto h
	}
	j = g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l2 != 0 {
		goto j
	}
	n = g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = 2
	if l3 != 0 {
		goto l
	}
	r = o
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	if l4 != 0 {
		goto n
	}
	u = o
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	if l5 != 0 {
		goto p
	}
	x = 2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	if ag&4 == 0 {
		e = y
		goto c
	}
	c = Fn9469(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	base.MemoryCopy(m, c, ai, int32(156))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aj&64 != 0 {
		e = c
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
	e = c
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	f = 0
	Fn10032(m, e, al, am, f, 6, b, f, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if ao == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ap - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if as == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	C = at - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if aw == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ax - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9438(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	if aA == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aB = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aB - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9438(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
g:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	if aE == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aF - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9438(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
h:
	L = Fn27955(m, l1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn8306(m, l1, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if P&64 != 0 {
		goto r
	}
	i = 262
s:
	j = i
	goto i
a:
	return
r:
	i = 6
	goto s
j:
	Q = Fn27955(m, l2)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn8306(m, l2, Q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if T&64 != 0 {
		goto t
	}
	l = 262
u:
	n = l
	goto k
t:
	l = 6
	goto u
l:
	U = Fn27955(m, l3)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = Fn8306(m, l3, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if X&64 != 0 {
		goto v
	}
	q = 262
w:
	r = q
	goto m
v:
	q = 6
	goto w
n:
	Y = Fn27955(m, l4)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = Fn8306(m, l4, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ab&64 != 0 {
		goto x
	}
	t = 262
y:
	u = t
	goto o
x:
	t = 6
	goto y
p:
	ac = Fn27955(m, l5)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = Fn8306(m, l5, ac, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if af&64 != 0 {
		goto z
	}
	w = 262
A:
	x = w
	goto q
z:
	w = 6
	goto A
}
func Fn8534(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, ac, ad, ae, af, ag, n, b, ah, ai, w, aj, o, c, x, y int32
	var p, z, ak, A, e, j, q, al, am, r, B, an, k, C, f, D int32
	var s, d, E, F, G, H, h, g, ao, I, t, J, i, K, ap, aq int32
	var L, ar, N, O, l, P, Q, R, as, at, S, T, au, av, U, aw int32
	var V, W, ax int32
	var X, ay, Y, Z, az, u, aa, aA int64
	var ab float64
	v = 0
	ac = m.G0
	m.G0 = ac - 32
	ad = m.G0
	if ad < v {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(ag-32)))
	if n != 0 {
		goto h
	}
i:
	Fn11873(m, 8490889, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	ax = m.G0
	m.G0 = ax + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn9523(m)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	return
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
	if ai == 1 {
		goto k
	}
	o = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == 0 {
		goto l
	}
	y = x
	p = v
m:
	z = p << 2
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z+ak)))
	if A != 0 {
		goto n
	}
	k = y
o:
	C = p + 1
	if uint32(C) < uint32(k) {
		y = k
		p = C
		goto m
	}
	f = k
p:
	D = 1
	if uint32(f) < 257 {
		l = D
		goto c
	}
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ab = base.F64_convert_i64_u(Y)
	if base.F64_ge(ab, base.F64_mul(base.F64_convert_i32_u(f), float64(0.01))) != 0 {
		l = D
		goto c
	}
	s = f
q:
	d = int32(uint32(s) >> 1)
	if uint32(s) < 514 {
		goto r
	}
	if base.F64_gt(base.F64_mul(base.F64_convert_i32_u(d), float64(0.01)), ab) != 0 {
		s = d
		goto q
	}
r:
	if f == d {
		l = 1
		goto c
	}
	E = 4
	F = 0
	if d == F {
		h = F
		goto e
	}
	Z = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(E)
	G = base.I32_wrap_i64(Z)
	if uint32(d|E) < 65536 {
		h = G
		goto e
	}
	if base.I32_wrap_i64(int64(uint64(Z)>>32)) != 0 {
		goto s
	}
	H = G
t:
	h = H
e:
	g = Fn27977(m, h)
	a = m.M
	if g == 0 {
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	if ao&3 == 0 {
		goto d
	}
	if h == 0 {
		goto d
	}
	base.MemoryFill(m, g, int32(0), h)
d:
	if g != 0 {
		goto u
	}
	O = 0
	if o != 0 {
		goto v
	}
w:
	l = O
c:
	P = l
x:
	if P != 0 {
		goto y
	}
	V = -1
z:
	if V != 0 {
		goto A
	}
	W = 3
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	goto b
h:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if b != 0 {
		goto j
	}
	goto i
k:
	w = 0
	Fn11869(m, w, 8915667, w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
l:
	f = 0
	goto p
n:
	e = A
	j = 0
C:
	X = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if X == -1 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X
	am = *(*int32)(unsafe.Add(a, uint32(e)+24))
	r = am
	B = e
E:
	if r != 0 {
		e = r
		j = B
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	k = an
	goto o
D:
	q = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j != 0 {
		goto F
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(al+z))) = q
G:
	Fn27978(m, e)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ay - 1
	r = q
	B = j
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = q
	goto G
s:
	H = -1
	goto t
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Y != 0 {
		goto H
	}
I:
	Fn27978(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	P = 1
	goto x
H:
	t = 0
J:
	J = *(*int32)(unsafe.Add(a, uint32(I+t<<2)))
	if J != 0 {
		goto K
	}
L:
	N = t + 1
	if N != f {
		t = N
		goto J
	}
	goto I
K:
	i = J
M:
	K = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aq = base.I32_rem_u_s(ap, d)
	L = g + aq<<2
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	if K != 0 {
		i = K
		goto M
	}
	goto L
v:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o))) = 14
	goto w
y:
	Q = 0
	az = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if az != 0 {
		goto N
	}
	T = Q
O:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if au == 1 {
		goto P
	}
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	V = 0 | T
	goto z
N:
	R = Q
	u = 0
R:
	as = Fn27676(m, b, u, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = as | R
	aa = u + 1
	aA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint64(aa) < uint64(aA) {
		R = S
		u = aa
		goto R
	}
	T = S
	goto O
P:
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn27670(m, av)
	a = m.M
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	goto Q
A:
	W = 2
	goto B
}
func Fn8967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, N, b, o, p, O, q, P, Q, R, j, r, s, S, t, T int32
	var k, e, U, V, u, W, v, w, X, Y, Z, x, y, l, z, A int32
	var B, aa, ab, n, f, ac, C, ad, D, ae, E, F, G, h, H, af int32
	var g, ag, ah, I, ai, J, aj, K, ak, L, al, am, c int32
	var i int64
	_, _ = P, Q
	d = 0
	N = m.G0
	b = N - 128
	m.G0 = b
	if l0 == d {
		goto f
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l1
	o = *(*int32)(unsafe.Add(a, _consts[46]))
	if o != -1 {
		j = o
		goto e
	}
	p = Fn12002(m, 2, 5)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == -1 {
		goto g
	}
	P = 25491364
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	Q = Fn12021(m, p)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[46]))
	j = R
e:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = base.B2i32(j != r)
	s = Fn12026(m, l0, r, b+96, b+92)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x != 0 {
		goto i
	}
	if l3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn8924(m, 0, 2, 9234095, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 128
	return c
f:
	c = d
	goto b
a:
	return 0
g:
	q = 1
	*(*int32)(unsafe.Add(a, _consts[46])) = q
	j = q
	goto e
h:
	t = s + 10
	if uint32(t) <= 8 {
		goto k
	}
	k = 8589576
l:
	if l3 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	Fn8924(m, 0, 2, 8575732, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = d
	goto b
k:
	T = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[47])))
	k = T
	goto l
m:
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if U&64 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto c
	}
	Fn9438(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	v = 0
	w = Fn11845(m, v, 8575732, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w + 16
	Fn8924(m, 0, 2, 8580213, b - -64)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = v
	goto b
i:
	y = x
	l = d
n:
	z = l + 1
	A = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if A != 0 {
		y = A
		l = z
		goto n
	}
	B = Fn9488(m, l+2, 4, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	n = B
	f = ab
o:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = Fn9485(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if D != 0 {
		goto p
	}
q:
	E = n + 4
	F = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if F != 0 {
		n = E
		f = F
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if G != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	c = z
	goto b
p:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+20))
	base.MemoryCopy(m, C, ae, D)
	goto q
r:
	h = G
t:
	H = *(*int32)(unsafe.Add(a, uint32(h)+28))
	af = *(*int32)(unsafe.Add(a, uint32(h)+24))
	Fn27978(m, af)
	a = m.M
	Fn27978(m, h)
	a = m.M
	if H != 0 {
		h = H
		goto t
	}
	goto s
j:
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g == 0 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag&64 != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	I = ah - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto d
	}
	Fn9438(m, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	J = 0
	aj = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	K = Fn11845(m, J, 8950543, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = K
	L = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + L
	Fn8924(m, 0, 2, 8580213, b+L)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = J
	goto b
}
func Fn9428(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, aJ, e, z, aK, L, aL, aM, c, d, aN, N, b, O, aO, aP int32
	var aQ, h, P, aR, aS, Q, aT, R, S, T, U, A, i, aU, aV, V int32
	var aW, aX, j, W, aY, X, aZ, a0, k, Y, Z, l, aa, f, a1, ab int32
	var ac, a2, B, ad, ae, a3, af, a4, a5, n, o, ag, p, q, ah, a6 int32
	var ai, a7, aj, C, D, E, ak, al, a8, a9, am, an, F, r, ao, G int32
	var H, ap, aq, ba, ar, bb, as, at, I, s, bc, bd, au, be, av, aw int32
	var t, ax, g, bf, ay, az, bg, aA, J, aB, bh, aC, bi, bj, u, v int32
	var aD, w, x, aE, bk, K, aF, aG, bl, bm, aH, aI int32
	y = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = aJ + l2*56
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if z == y {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = 2
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c = y
	d = y
f:
	aN = *(*int32)(unsafe.Add(a, uint32(aL+aM<<(uint(L)%32)+c)))
	if l1 == aN {
		goto g
	}
	aI = d + 1
	if z != aI {
		c = c + 4
		d = aI
		goto f
	}
b:
	return
g:
	N = *(*int32)(unsafe.Add(a, uint32(aK+l2<<(uint(L)%32))))
	if N != 0 {
		goto h
	}
	K = z
i:
	aF = K - 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aF
	if uint32(aF) <= uint32(d) {
		goto b
	}
	aG = (K-d)<<2 - 4
	if aG == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = bl + bm<<2 + c
	base.MemoryCopy(m, aH, aH+4, aG)
	goto b
h:
	b = N
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 <= O {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	am = *(*int32)(unsafe.Add(a, uint32(a9+c)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F = an + c
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	G = ao - 1
	if uint32(d) < uint32(G) {
		goto l
	}
	if G == 0 {
		goto m
	}
	as = an
n:
	at = 0
	I = at
	s = at
o:
	bc = *(*int32)(unsafe.Add(a, uint32(s+as)))
	if r == bc {
		goto p
	}
	au = I + 1
	if G != au {
		I = au
		s = s + 4
		goto o
	}
m:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = be + r<<5
	aw = av + 20
	t = *(*int32)(unsafe.Add(a, uint32(av)+20))
	ax = base.B2i32(t == 0)
	if t == 0 {
		w = ax
		x = aw
		goto c
	}
	if b == t {
		w = ax
		x = aw
		goto c
	}
	g = t
q:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bf < 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+56))
	u = bj
s:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = base.B2i32(v == 0)
	if v == 0 {
		w = aD
		x = u
		goto c
	}
	if b != v {
		g = v
		goto q
	}
	w = aD
	x = u
c:
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = am
a:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE != 0 {
		b = aE
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	K = bk
	goto i
k:
	if l1 != O {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	h = 0
	Fn9429(m, l0, aO, aQ, h)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = base.B2i32(h <= aS)
	if Q == h {
		goto t
	}
	T = 1
u:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	A = h
v:
	i = *(*int32)(unsafe.Add(a, uint32(U+A<<2)))
	if Q == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	k = aX
d:
	Y = P + i<<5
	Z = Y + 20
	l = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aa = base.B2i32(l == 0)
	if l == 0 {
		p = Z
		q = aa
		goto e
	}
	if b == l {
		p = Z
		q = aa
		goto e
	}
	f = l
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a1 < 0 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	n = a5
z:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = base.B2i32(o == 0)
	if o == 0 {
		p = n
		q = ag
		goto e
	}
	if b != o {
		f = o
		goto x
	}
	p = n
	q = ag
e:
	if q == 0 {
		goto A
	}
B:
	ah = A + 1
	if ah != T {
		A = ah
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ai = a6
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aj = a7 + ai<<2
	C = *(*int32)(unsafe.Add(a, uint32(aj)))
	if b != C {
		goto D
	}
	ak = C
	al = aj
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = -1
	*(*int32)(unsafe.Add(a, uint32(P+aR<<5)+16)) = 0
	goto a
t:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	S = *(*int32)(unsafe.Add(a, uint32(aT+R*56)+20))
	if S == 0 {
		ai = R
		goto C
	}
	T = S
	goto u
F:
	j = 0
	W = V
G:
	aY = *(*int32)(unsafe.Add(a, uint32(j+U)))
	if aY == i {
		goto H
	}
	X = W - 1
	if X != 0 {
		j = j + 4
		W = X
		goto G
	}
	k = 0
	goto d
w:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	V = *(*int32)(unsafe.Add(a, uint32(aU+aV*56)+20))
	if V != 0 {
		goto F
	}
	k = 0
	goto d
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+j)))
	k = a0
	goto d
y:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(f)+64))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if i != a2 {
		goto I
	}
	af = ab
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	n = a4 + af<<2
	goto z
I:
	B = ac + 4
	ad = ab
K:
	ae = ad + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if i != a3 {
		B = B + 4
		ad = ae
		goto K
	}
	af = ae
	goto J
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	goto B
D:
	D = C
L:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != b {
		D = E
		goto L
	}
	ak = E
	al = D
	goto E
l:
	H = (ao+(0-d))<<2 - 4
	ap = 0
	aq = base.B2i32(H == ap)
	if aq == ap {
		goto M
	}
N:
	if aq == 0 {
		goto O
	}
P:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	as = bb
	goto n
M:
	base.MemoryCopy(m, F, F+4, H)
	goto N
O:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar = ba + c
	base.MemoryCopy(m, ar, ar+4, H)
	goto P
p:
	if uint32(I) < uint32(d) {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bd+s))) = am
	goto a
r:
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(g)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(az)))
	if r != bg {
		goto Q
	}
	aC = ay
R:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+56))
	u = bi + aC<<2
	goto s
Q:
	aA = ay
	J = az + 4
S:
	aB = aA + 1
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if bh != r {
		aA = aB
		J = J + 4
		goto S
	}
	aC = aB
	goto R
}
func Fn9450(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, k, l, b, A, f, n, o, B, d, C, D, h, c, p int32
	var E, i, F, q, g, G, r, s, t, e, u, H, v, I, w, J int32
	var x, K, L, N, O, P, Q, R, S, T, U, V, j, W, X, Y int32
	var Z, aa, ab int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto d
	}
	if l1&2097151 == 0 {
		goto e
	}
	Fn9435(m, 8903246)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = m.G0
	m.G0 = ab + 32
	return
b:
	if c != 0 {
		goto g
	}
h:
	Fn9435(m, 8903246)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn9435(m, 8903246)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn9435(m, 8903246)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn9435(m, 9238065)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn9435(m, 8903246)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn9435(m, 8903246)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn9435(m, 8903246)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if k != 0 {
		goto o
	}
p:
	Fn9435(m, 8903246)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	l = l0 + 168
	b = k
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 == A {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 0 {
		b = x
		goto q
	}
	goto p
r:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = f + 8
	if f != 0 {
		goto s
	}
	o = l
t:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B != b {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto u
	}
v:
	if f != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	h = d
x:
	if h != 0 {
		goto y
	}
z:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = b & 2097151
	if p == 0 {
		goto A
	}
	i = b & -2097152
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F != l0 {
		goto l
	}
	q = int32(uint32(p) >> 12)
	g = *(*int32)(unsafe.Add(a, uint32(i|q<<2)+432))
	if g < 0 {
		goto B
	}
	if uint32(g) <= 1073741823 {
		goto j
	}
	if b&4095 != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = g & 1023
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I - w<<12
	Fn9451(m, l0, i, q, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
s:
	o = n
	goto t
u:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C != b {
		goto m
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = D
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	goto z
A:
	Fn9450(m, l0, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	return
B:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = g << 2 & 124
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G - s
	t = l0 + r
	e = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if b == e {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	u = b + s - 4
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 8
	*(*int32)(unsafe.Add(a, uint32(u))) = H ^ (u ^ (int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(v)%32)) ^ base.I32_rotr(e, v)))
	*(*int32)(unsafe.Add(a, uint32(t+20))) = b
	goto b
C:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(c) <= uint32(V) {
		goto D
	}
	Fn9435(m, 8903246)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	T = *(*int32)(unsafe.Add(a, _consts[49]))
	if (T-1)&c == 0 {
		goto C
	}
	goto h
D:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto E
	}
	Fn27978(m, l1)
	a = m.M
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = Y - c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z - c
	goto f
E:
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[W].(func(*base.Module, int32, int32, int32))(m, j, l1, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, e, n, o, p, c, g, f, h, i, j, k, q, r, s int32
	var t, u, v, w, d int32
	_ = u
	l = m.G0
	b = l - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto b
	}
	c = Fn27982(m, 2097152, l1)
	a = m.M
	if c == 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
e:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if w == 0 {
		d = c
		goto a
	}
	d = c
a:
	m.G0 = b + 16
	return d
b:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, e, l1, 2097152)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		d = o
		goto a
	}
f:
	return 0
c:
	g = 0
	f = *(*int32)(unsafe.Add(a, _consts[30]))
	h = *(*int32)(unsafe.Add(a, _consts[50]))
	if h == g {
		goto g
	}
	j = h
h:
	if uint32(f) <= 76 {
		goto i
	}
	k = 0
j:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[51]))))
	r = *(*int32)(unsafe.Add(a, uint32(j)+20))
	s = Fn27816(m, q+24457136, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	t = *(*int32)(unsafe.Add(a, _consts[52]))
	u = Fn27900(m, t, 9311865, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto f
	}
	d = g
	goto a
g:
	i = 25709480
	*(*int32)(unsafe.Add(a, _consts[50])) = i
	j = i
	goto h
i:
	k = f
	goto j
d:
	base.MemoryFill(m, c, int32(0), l1)
	goto e
}
func Fn9814(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, h, K, L, k, N, l, O, n, P, Q, R, S, o, T int32
	var U, p, V, W, e, q, X, r, Y, Z, aa, s, t, u, ab, d int32
	var v, ac, ad, ae, w, af, ag, ah, ai, x, y, z, A, aj, B, ak int32
	var f, C, al, D, am, an, ao, E, ap, F, g, i, aq, ar, j, as int32
	var at, G, H, I, au, av, aw, ax, ay, az int32
	var c int64
	_, _, _, _ = Z, ah, an, au
	J = m.G0
	b = J - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 48
	if L&16 != 0 {
		goto e
	}
	k = 216
f:
	N = *(*int32)(unsafe.Add(a, uint32(K+k)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if O&64 != 0 {
		goto g
	}
	n = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if P&8 != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23159960
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	F = *(*int32)(unsafe.Add(a, _consts[54]))
	if F == 0 {
		goto c
	}
	g = F
k:
	i = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if aq == 8 {
		goto l
	}
	if i != 0 {
		H = i
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if j != 0 {
		goto n
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if G != 0 {
		g = G
		goto k
	}
c:
	H = 0
m:
	I = H
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	au = Fn10030(m, b - -64, b+44)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[54]))
	Fn10755(m, aw, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11796(m, ay+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.G0 = b + 112
	return
e:
	k = 220
	goto f
g:
	n = 6
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = Fn11256(m, R+S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	Fn11264(m, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if u == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)+16))
	d = ab
	v = u * 24
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if ac != 0 {
		goto s
	}
t:
	x = 24
	y = v - x
	if y != 0 {
		d = d + x
		v = y
		goto r
	}
	goto b
a:
	return
p:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = *(*int32)(unsafe.Add(a, _consts[54]))
	e = W + 48
	q = p
u:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if X != 0 {
		goto v
	}
w:
	Z = Fn11301(m, V, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = q - 1
	if s != 0 {
		e = e + 16
		q = s
		goto u
	}
	goto q
v:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	goto w
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if ae != 0 {
		goto x
	}
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = Fn11284(m, ag, ad, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto t
x:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
	goto y
j:
	A = Fn11256(m, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[54]))
	f = ak + 48
	C = B
z:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if al != 0 {
		goto A
	}
B:
	an = Fn11301(m, A, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = C - 1
	if E != 0 {
		f = f + 16
		C = E
		goto z
	}
	goto b
A:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = am + 1
	goto B
l:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	I = ar
	goto o
n:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if as != 1 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if at != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn10089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, d, s, t, u, v, g, w, h, x, y, i, z, A, B, C int32
	var j, D, E, F, G, H, I, e, J, K, L, k, N, l, O, P int32
	var Q, n, R, S, T, o, U, V, W, X, Y, c int32
	var b, p, f, q float64
	r = m.G0
	d = r - 16
	m.G0 = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch s {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	case 5:
		goto m
	case 9:
		goto n
	}
	Fn10540(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	c = 1
b:
	m.G0 = d + 16
	return c
d:
	Fn11314(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	c = 4
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	c = 4
	goto b
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&64 == 0 {
		goto o
	}
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	Fn11863(m, 2, 9241943, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if S&64 == 0 {
		goto q
	}
f:
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	if U != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	c = 4
	goto b
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if F&64 == 0 {
		goto r
	}
s:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto t
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto u
	}
	e = base.I32_trunc_sat_f64_s(b)
g:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_eq(b, base.F64_convert_i32_s(e)) != 0 {
		goto e
	}
	Fn11643(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if K&64 == 0 {
		goto v
	}
w:
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	if N != 0 {
		goto x
	}
	l = 4
y:
	c = l
	goto b
h:
	if i&64 == 0 {
		goto z
	}
A:
	Fn11863(m, 8192, 8940111, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if B&64 == 0 {
		goto B
	}
C:
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	c = 6
	goto b
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = y
	goto h
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if t&64 == 0 {
		goto D
	}
E:
	Fn10093(m, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g&64 == 0 {
		goto F
	}
G:
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	if x == 0 {
		i = g
		goto h
	}
	goto c
D:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	goto E
a:
	return 0
F:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = w - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h == 0 {
		goto d
	}
	goto G
z:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	goto A
B:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if j == 0 {
		goto d
	}
	goto C
r:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + 1
	goto s
t:
	Fn11644(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	goto g
u:
	Fn11644(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), p)), b)
	if base.F64_lt(f, float64(0)) != 0 {
		goto H
	}
	q = f
I:
	e = base.I32_trunc_sat_f64_u(q)
	goto g
H:
	q = base.F64_add(base.F64_ceil(f), p)
	goto I
v:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = L - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	if k == 0 {
		goto d
	}
	goto w
x:
	l = 1
	goto y
o:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P + 1
	goto p
q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = T - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if o == 0 {
		goto d
	}
	goto f
	goto f
}
func Fn10371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, C, c, t, u, D, E, g, h, v, w, F, G, b, k, H int32
	var I, l, J, K, L, d, n, N, O, i, P, Q, R, S, o, x int32
	var T, U, e, p, V, W, X, Y, Z, aa, f, ab, q, ac, ad, r int32
	var y, ae, af, ag, ah, z, ai, aj, ak, s, al, A, am, B, an, ao int32
	var ap int32
	_ = Z
	j = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	D = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if D == j {
		goto i
	}
	g = u
j:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if v&6 != 0 {
		goto k
	}
	switch v - 1 {
	case 0:
		goto l
	default:
		b = j
	case 7:
		goto m
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if H == 6 {
		goto n
	}
	l = Fn11641(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l != 0 {
		d = l
		n = l
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K&6 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 0
b:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aj&6 == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if al == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	B = am - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return ap + 56
i:
	Fn10097(m, t, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		g = 25636024
		goto j
	}
a:
	return 0
k:
	b = l0 + h
	goto d
m:
	w = l0 + h
	F = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if F != 0 {
		b = w
		goto d
	}
	Fn10097(m, h, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = 25636024
	goto d
l:
	b = h
	goto d
f:
	N = *(*int32)(unsafe.Add(a, uint32(k)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+36))
	i = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, n, 2, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i != 0 {
		goto o
	}
	Fn10366(m, k, n, c, b, l1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ag&64 != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ah - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto b
	}
	Fn9438(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 0
	n = I
	goto f
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch Q - 10 {
	case 0:
		goto p
	default:
		e = i
	case 5:
		goto q
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if V&33554431 == 0 {
		goto g
	}
	Fn10365(m, p, e, b, l1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = e
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + ad
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if y&65280 == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	goto c
p:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	x = o + 8
	T = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if T == 0 {
		e = x
		goto r
	}
	Fn10346(m, o, b, l1, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = x
	goto h
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 1
	goto c
g:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[55])))
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, e, e, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = e
	goto h
}
func Fn10522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, e, S, T, f, c, x, g, o, l, U, p, q, j, y, r int32
	var z, s, A, t, B, C, D, u, V, E, v, F, G, n, W, h int32
	var X, Y, Z, aa, ab, ac, H, ad, I, ae, af, ag, ah, ai, aj, i int32
	var ak, al, J, am, an, ao, ap, aq, k, ar, as, at, au, av, aw, K int32
	var ax, L, ay, az, d, N, aA, aB, aC, aD, aE, O int32
	var b, P, w, Q float64
	_, _ = at, aC
	R = m.G0
	e = R - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + T
	c = l0 + S
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x != 6 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < o {
		k = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o <= 47 {
		goto j
	}
k:
	p = g + 16
	q = e + 12
	j = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(y == 45)
	z = p + r
	s = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		h = j
		goto d
	}
	A = l - r
	if 10 < A {
		h = j
		goto d
	}
	if base.B2i32(A == 10)&base.B2i32(51 <= s) != 0 {
		h = j
		goto d
	}
	t = s - 48
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if y == 45 {
		goto l
	}
	B = 1
m:
	if l != B {
		goto n
	}
	n = t
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if W == 45 {
		goto p
	}
	if n < 0 {
		h = j
		goto d
	}
q:
	h = 1
d:
	if h == 0 {
		k = g
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = X
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	aC = Fn11302(m, aB, N, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
e:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = aE + 28
s:
	m.G0 = e + 16
	return O
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	N = d
	goto r
t:
	Fn10540(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aw == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ax - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0+ar)))
	at = Fn11285(m, as, k, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
u:
	Fn10093(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[16]))
	k = aq
	goto c
v:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	Fn11863(m, 2, 9241943, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	d = ao
	goto b
w:
	d = 1
	goto b
x:
	d = 0
	goto b
y:
	b = *(*float64)(unsafe.Add(a, uint32(c)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto z
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto A
	}
	i = base.I32_trunc_sat_f64_s(b)
f:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		d = i
		goto b
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		d = i
		goto b
	}
	if base.F64_eq(b, base.F64_convert_i32_s(i)) != 0 {
		d = i
		goto b
	}
	Fn11643(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = i
	goto b
B:
	Fn11863(m, 8192, 8940111, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	if ab != 0 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, _consts[16]))
	k = ah
	goto c
D:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	c = Z + 8
	goto h
E:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	d = Y
	goto b
i:
	switch x {
	case 0:
		goto u
	case 1:
		goto B
	case 2:
		goto x
	case 3:
		goto w
	case 4:
		goto E
	case 5:
		goto y
	default:
		goto t
	case 9:
		goto v
	case 10:
		goto D
	}
j:
	if o != 45 {
		k = g
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((U-58)&255) < 246 {
		k = g
		goto c
	}
	goto k
l:
	B = 2
	goto m
n:
	C = r ^ -1 + l
	D = t
	u = z + 1
F:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	E = (V - 48) & 255
	if 9 < uint32(E) {
		h = j
		goto d
	}
	v = D*10 + E
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	F = 1
	G = C - F
	if G != 0 {
		C = G
		D = v
		u = u + F
		goto F
	}
	n = v
	goto o
p:
	if n-1 < 0 {
		h = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - n
	goto q
a:
	return 0
C:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ac == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ad - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = ag
	goto s
z:
	Fn11644(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	i = 0
	goto f
A:
	Fn11644(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	P = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), P)), b)
	if base.F64_lt(w, float64(0)) != 0 {
		goto G
	}
	Q = w
H:
	i = base.I32_trunc_sat_f64_u(Q)
	goto f
G:
	Q = base.F64_add(base.F64_ceil(w), P)
	goto H
}
func Fn10635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, H, k, s, t, I, g, u, J, K, b, h, v, w, L int32
	var x, i, N, O, y, P, d, l, Q, R, n, S, T, U, e, V int32
	var W, j, X, Y, Z, aa, ab, z, ac, ad, A, ae, af, ag, o, ah int32
	var B, ai, C, aj, ak, al, D, am, p, an, E, ao, f, ap, q, r int32
	var aq, F, ar, as, at int32
	var au int64
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + H
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if s == 12 {
		goto i
	}
	g = k
	u = s
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + K
	h = l0 + J
	v = u & 255
	if v != 8 {
		goto k
	}
	x = g
l:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if N == 6 {
		goto m
	}
	y = Fn11646(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = y
	l = y
n:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	n = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l, 2, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ab != 15 {
		z = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
b:
	if d == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ah == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ai - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if am == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	E = an - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	if E != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ap != 12 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	F = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if F&65280 == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ar + 1
g:
	Fn11795(m, p)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return at + 28
i:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	g = t
	u = I
	goto j
h:
	Fn10314(m, g, h, l1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	goto b
k:
	if v != 10 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if L != 8 {
		goto h
	}
	x = w + 8
	goto l
m:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	d = 0
	l = O
	goto n
a:
	return 0
o:
	T = *(*int32)(unsafe.Add(a, uint32(i)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	e = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l, 2, c, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if b == e {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	if aa == 0 {
		z = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if W != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if X != 1 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(e))) = au
	Fn9481(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, f, n, o, J, p, q, r, s, t, K, L, g, u int32
	var N, O, P, Q, R, h, S, T, c, v, U, V, W, b, X, Y int32
	var Z, w, aa, ab, x, y, z, ac, i, A, ad, e, ae, B, af, ag int32
	var d, C, ah, ai, j, k, aj, D, ak, al, l, am, E, an, F, ao int32
	var ap, aq, ar int32
	var as, at int64
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + I
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if n != 8 {
		goto h
	}
	p = f
i:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if t == 0 {
		goto j
	}
	g = s
	u = t
k:
	if u&255 != 6 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	v = N
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(q)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	b = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, v, 3, 0, l0+U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	w = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+ab != b {
		goto n
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ag != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C - 1
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	D = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if D&65280 == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ak + 1
a:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if am == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	F = an - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
d:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = m.G0
	m.G0 = ar + 32
	return aq + 28
g:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h = Fn11641(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if h != 0 {
		c = h
		v = h
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto a
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+O)+8)))
	if P == 0 {
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 1
	goto a
h:
	if n != 10 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if J != 8 {
		goto e
	}
	p = o + 8
	goto i
j:
	Fn10097(m, r, l0)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
		g = 25636024
		u = L
		goto k
	}
b:
	return 0
p:
	Fn10093(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto q
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x&65280 == 0 {
		e = b
		goto f
	}
	if x&255 == 10 {
		goto r
	}
	i = b
s:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ad + 1
	e = i
f:
	as = *(*int64)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + ae
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(B))) = as
	goto a
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = y + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if ac == 0 {
		e = z
		goto f
	}
	i = z
	goto s
o:
	at = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	Fn9481(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, f, s, R, S, t, u, T, U, V, W, v, w, x, X, Y int32
	var y, Z, aa, z, ab, l, c, A, h, ac, B, ad, n, o, C, D int32
	var E, i, F, j, G, ae, b, H, af, ag, e, ah, ai, p, aj, ak int32
	var al, I, q, am, J, an, ao, K, L, ap, aq, ar, N, as, k, g int32
	var at, O, au, av, aw, r, ax, P, ay, az, aA, aB, d int32
	_, _ = R, an
	Q = m.G0
	f = Q - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	if s == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(W+v&-2)))
	if w == 0 {
		goto i
	}
	l = s
	c = w
	A = v
j:
	h = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if c != h {
		goto k
	}
	b = l
l:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = H
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af == H {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ah == 0 {
		r = e
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ai != 10 {
		k = e
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aj == 0 {
		goto n
	}
	Fn10100(m, e, f, 2, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aB + 28
c:
	m.G0 = f + 16
	return d
h:
	R = 25491588
	S = *(*int32)(unsafe.Add(a, _consts[57]))
	t = S - 1
	*(*int32)(unsafe.Add(a, _consts[57])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto o
	}
p:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if T != 1 {
		d = u
		goto c
	}
	U = Fn10119(m, l0, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
	goto c
o:
	*(*int32)(unsafe.Add(a, _consts[57])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
a:
	return 0
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	y = Fn10048(m, X, Y, 384)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(aa+z&-2))) = y
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	l = ab
	c = y
	A = z
	goto j
m:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	P = ax - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P == 0 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if az&-1008 != 0 {
		goto b
	}
	Fn11207(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	O = at - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O == 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if av&-1008 != 0 {
		goto b
	}
	Fn11207(m, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
n:
	N = p + 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if as == 0 {
		r = N
		goto e
	}
	k = N
	goto f
g:
	if I&1 != 0 {
		goto s
	}
	an = 25491588
	ao = *(*int32)(unsafe.Add(a, _consts[57]))
	K = ao - 1
	*(*int32)(unsafe.Add(a, _consts[57])) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto t
	}
u:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if ap != 1 {
		d = L
		goto c
	}
	aq = Fn10119(m, l0, L)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = aq
	goto c
v:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = al
	goto g
k:
	if c == 0 {
		I = A
		goto g
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ac&1 != 0 {
		goto w
	}
	E = h
x:
	i = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(i == c)
	if i == c {
		j = F
		goto d
	}
	if i != 0 {
		E = i
		goto x
	}
	j = F
d:
	G = j
y:
	if G == 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	b = ae
	goto l
w:
	B = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if B == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+288))
	n = ad
	o = B - 1
A:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	D = base.B2i32(C == c)
	if C == c {
		j = D
		goto d
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto A
	}
	j = D
	goto d
z:
	G = 0
	goto y
s:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if am == 149 {
		d = q
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = q
	J = 25636712
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	d = J
	goto c
t:
	*(*int32)(unsafe.Add(a, _consts[57])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto u
r:
	Fn11795(m, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
q:
	Fn11591(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, U, V, W, k, X, w, Y, Z, l, aa, x, ab, y, ac, ad int32
	var ae, z, af, c, A, ag, ah, ai, aj, b, ak, al, am, an, n, ao int32
	var B, ap, C, aq, ar, as, at, o, au, av, D, aw, ax, p, ay, E int32
	var az, F, aA, aB, aC, aD, G, H, e, aE, I, aF, q, r, J, K int32
	var L, f, N, g, O, aG, s, h, i, aH, P, aI, aJ, Q, R, S int32
	var t, aK, u, aL, aM, d, T, aN, aO, aP, j, aQ int32
	v = 0
	U = m.G0
	m.G0 = U - 32
	V = m.G0
	if V < v {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if X != 6 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if A != 0 {
		goto l
	}
	ai = Fn11576(m, c, z, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	b = ai
m:
	if b == 0 {
		goto n
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if at != 2 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if o&1 != 0 {
		goto o
	}
	D = o
p:
	if D != 0 {
		goto d
	}
	Fn10109(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ay == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	F = az - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aC&16 != 0 {
		s = c
		h = v
		goto f
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aD != 8 {
		goto g
	}
	G = 776
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if c == e {
		goto q
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aE&1 != 0 {
		goto r
	}
	L = e
s:
	f = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(f == c)
	if f == c {
		g = N
		goto b
	}
	if f != 0 {
		L = f
		goto s
	}
	g = N
b:
	O = g
t:
	if O == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = aG
	h = G
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	P = i + aH + 3
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aI != 1 {
		goto u
	}
	S = P
v:
	t = S << 4
	aK = *(*int32)(unsafe.Add(a, _consts[60]))
	u = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(aK-u) < uint32(t) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = u + t
	d = u
	T = h
x:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aN
	j = l1 + 28
c:
	aQ = m.G0
	m.G0 = aQ + 32
	return j
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	w = 0
	Fn11869(m, w, 8757181, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aa == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = ae
	goto c
a:
	return 0
l:
	ag = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	b = ag
	goto m
n:
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	if ak == 0 {
		goto y
	}
z:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ao == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ap - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
i:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = as
	goto c
y:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn10083(m, c, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto z
o:
	au = *(*int32)(unsafe.Add(a, _consts[62]))
	av = *(*int32)(unsafe.Add(a, uint32(au+o)))
	D = av
	goto p
g:
	Fn10084(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = aP
	goto c
q:
	s = H
	h = G
	goto f
r:
	I = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if I == 0 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+288))
	q = aF
	r = I - 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = base.B2i32(J == c)
	if J == c {
		g = K
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto B
	}
	g = K
	goto b
A:
	O = 0
	goto t
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(Q) < uint32(i) {
		goto C
	}
	R = i
D:
	S = aJ + P - R
	goto v
C:
	R = Q
	goto D
w:
	aL = Fn10053(m, t)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = aL
	T = h | 262144
	goto x
}
func Fn10785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, e, N, O, P, Q, R, j, k, s, S, t, l, u, g, h int32
	var T, v, U, V, w, n, x, o, d, W, X, Y, i, Z, y, aa int32
	var ab, z, b, A, ac, ad, ae, B, C, p, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, c, f, ap, aq, D, ar, E, as, at, F, G, au int32
	var av, aw, H, I, ax, J, ay, az, q int32
	var r, aA, K float64
	_, _, _ = P, as, av
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if N&10 != 0 {
		goto j
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if O&16 == 0 {
		goto k
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = R
m:
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = *(*int32)(unsafe.Add(a, uint32(k+(s|S)<<2)))
	if t == -1 {
		goto n
	}
	l = t + k
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u == e {
		o = l
		goto e
	}
	g = l
	h = u
o:
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if T != s {
		goto c
	}
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != U {
		goto c
	}
	V = Fn27942(m, h+16, e+16, v)
	a = m.M
	if V == 0 {
		o = g
		goto e
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w == -1 {
		goto p
	}
	n = w + k
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != e {
		g = n
		h = x
		goto o
	}
	o = n
e:
	d = o
f:
	if d == 0 {
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X == 12 {
		goto r
	}
	i = d
s:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if Z&1 == 0 {
		goto t
	}
	b = i
u:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if base.B2i32(A != 10) == 0 {
		goto v
	}
	switch A - 3 {
	case 0:
		goto b
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	default:
	}
C:
	c = 0
a:
	f = c ^ 1
g:
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	if ap != 0 {
		goto D
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D != 18 {
		goto E
	}
	if f&1 != 0 {
		goto F
	}
	as = 25491588
	at = *(*int32)(unsafe.Add(a, _consts[57]))
	F = at - 1
	*(*int32)(unsafe.Add(a, _consts[57])) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if F == 0 {
		goto G
	}
H:
	au = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if au == 1 {
		J = G
		goto h
	}
	q = G
i:
	return q
j:
	j = 25636192
	goto m
k:
	P = Fn10050(m)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto l
	}
d:
	return 0
n:
	d = 0
	goto f
p:
	d = 0
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = W
	goto g
r:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	i = Y
	goto s
t:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if y == 10 {
		goto I
	}
	z = y
J:
	f = base.B2i32(1 < uint32(z&255))
	goto g
I:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	z = ab
	goto J
v:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	b = ac + 8
	goto u
B:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	c = base.B2i32(ao != 0)
	goto a
A:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if ak == 3283 {
		goto K
	}
	al = Fn11660(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	c = al
	goto a
z:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	c = base.B2i32(ah != 0)
	goto a
b:
	c = 1
	goto a
y:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if 1 < uint32(C) {
		goto b
	}
	p = 0
	if C == p {
		c = p
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if af == 48 {
		c = p
		goto a
	}
	goto b
x:
	r = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(r, r) != 0 {
		goto L
	}
	K = r
M:
	if base.F64_ne(K, float64(0)) != 0 {
		goto b
	}
	goto C
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(ad != 0)
	goto a
L:
	Fn11636(m, 18)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)))
	K = aA
	goto M
K:
	c = 1
	goto a
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aq
h:
	ay = Fn10119(m, l0, J)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	q = ay
	goto i
N:
	if f&1 == 0 {
		goto O
	}
	av = 25491588
	aw = *(*int32)(unsafe.Add(a, _consts[57]))
	H = aw - 1
	*(*int32)(unsafe.Add(a, _consts[57])) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if H == 0 {
		goto P
	}
Q:
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if ax != 1 {
		q = I
		goto i
	}
	J = I
	goto h
E:
	if D == 34 {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f&1 != 0 {
		goto R
	}
	E = 2
S:
	*(*int32)(unsafe.Add(a, uint32(l0+ar)+8)) = E
	return l1 + 28
R:
	E = 3
	goto S
F:
	return l1 + 56
G:
	*(*int32)(unsafe.Add(a, _consts[57])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto H
O:
	return l1 + 56
P:
	*(*int32)(unsafe.Add(a, _consts[57])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto Q
}
func Fn10934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, x, y, z, A, B, C, e, k, D, E, F, c, l, G, H int32
	var g, I, n, J, o, K, L, d, N, O, p, P, h, Q, q, R int32
	var r, S, T, f, i, U, s, V, W, j, X, t, Y, u, Z, aa int32
	var ab, v, ac, ad, w int32
	var ae, af int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if x&2 != 0 {
		goto d
	}
	Fn11796(m, b+56)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + C
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+5)))
	if E&16 != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if k&255 == 10 {
		goto f
	}
	af = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	v = ab + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
d:
	y = Fn10924(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return y
	}
a:
	return 0
e:
	if k&255 == 12 {
		goto i
	}
	c = e
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if G == 1 {
		goto k
	}
	if l&255 != 10 {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	p = L
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if Q == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	r = R - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	c = F
	goto j
l:
	d = Fn9460(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	ae = *(*int64)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	p = d
	goto n
k:
	if l&255 == 10 {
		goto m
	}
	Fn11863(m, 8, 8870686, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	if n&65280 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	goto c
f:
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if s&65280 != 0 {
		goto o
	}
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if X == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	u = Y - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
o:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	goto p
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + ad
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 1
	goto h
}
func Fn10943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, A, B, C, D, E, n, c, g, F, G, o, H, I, d, J int32
	var K, p, L, N, e, q, h, i, O, r, P, Q, R, s, S, t int32
	var u, v, T, U, j, w, V, f, k, W, l, X, Y, x, y, Z int32
	var aa, ab, z int32
	var ac, ad int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if A&2 != 0 {
		goto d
	}
	Fn11796(m, b+56)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+5)))
	if G&16 != 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
	e = c
	q = g
g:
	if q&255 == 10 {
		goto h
	}
	ad = *(*int64)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if R == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if v == 0 {
		goto i
	}
	j = u
	w = v
j:
	if w&255 == 10 {
		goto k
	}
	f = j
l:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if l&65280 != 0 {
		goto m
	}
	x = l
n:
	if x&255 != 4 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y <= Z {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
d:
	B = Fn10924(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return B
	}
a:
	return 0
e:
	switch g {
	case 0:
		goto q
	default:
	case 10:
		goto r
	}
s:
	d = Fn9460(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	ac = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	p = d
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto s
r:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	p = I
	goto t
f:
	Fn10097(m, n, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	e = 25636024
	q = N
	goto g
h:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if r&65280 == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
	goto b
i:
	Fn10097(m, t, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	j = 25636024
	w = U
	goto j
k:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	f = V + 8
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	x = Y
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 1
	goto p
}
func Fn11575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, i, j, aW, ab, k, aX, aY, ac, b, l, ad, ae, af, y, z int32
	var aZ, a0, ag, ah, a1, A, a2, ai, aj, a3, a4, B, C, a5, ak, D int32
	var al, n, o, a6, am, a7, a8, an, E, ao, F, p, a9, ap, ba, aq int32
	var g, ar, bb, bc, G, H, bd, as, I, at, q, r, be, au, bf, bg int32
	var av, J, aw, K, s, ax, e, L, ay, c, bh, az, N, O, P, bi int32
	var aA, d, bj, aB, aC, t, aD, u, aE, aF, aG, bk, bl, Q, R, bm int32
	var aH, S, aI, v, w, bn, aJ, bo, bp, aK, T, aL, U, x, V, bq int32
	var br, h, aM, aN, aO, aP, W, X, aQ, Y, aR, bs, aS, bt, aT, bu int32
	var f, bv, bw, aU, bx, Z, by, aV, bz, bA int32
	_, _, _ = a3, bb, bk
	aa = 0
	i = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == aa {
		goto t
	}
	ap = j + 16
	ba = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aq = ba + 44
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ar == 0 {
		goto u
	}
	G = ar
v:
	H = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = *(*int32)(unsafe.Add(a, uint32(H+(bd|G)<<2)))
	if as == -1 {
		goto w
	}
	I = as + H
	at = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if at == g {
		K = I
		goto h
	}
	q = I
	r = at
x:
	be = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if be != G {
		goto d
	}
	if r == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if au != bf {
		goto d
	}
	bg = Fn27942(m, r+16, g+16, au)
	a = m.M
	if bg == 0 {
		K = q
		goto h
	}
d:
	av = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if av == -1 {
		goto y
	}
	J = av + H
	aw = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aw != g {
		q = J
		r = aw
		goto x
	}
	K = J
h:
	s = K
i:
	if s == 0 {
		Z = ap
		goto e
	}
	ax = s
	e = g
	L = ap
	ay = aa
z:
	c = *(*int32)(unsafe.Add(a, uint32(ax)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bh&14 == 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, _consts[54]))
	if az != 0 {
		goto B
	}
C:
	d = 0
j:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == bj {
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aB&8 == 0 {
		aN = aB
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	t = 0
	if d == t {
		h = t
		goto c
	}
	if aC == d {
		h = t
		goto c
	}
	aD = aC
E:
	u = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if u != d {
		goto F
	}
	aE = 0
G:
	if aE != 0 {
		aD = u
		goto E
	}
	if u == 0 {
		h = t
		goto c
	}
	aF = d + 44
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aG == 0 {
		goto H
	}
	Q = aG
I:
	R = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(R+(bm|Q)<<2)))
	if aH == -1 {
		goto J
	}
	S = aH + R
	aI = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aI == e {
		U = S
		goto l
	}
	v = S
	w = aI
K:
	bn = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bn != Q {
		goto f
	}
	if w == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aJ != bo {
		goto f
	}
	bp = Fn27942(m, w+16, e+16, aJ)
	a = m.M
	if bp == 0 {
		U = v
		goto l
	}
f:
	aK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aK == -1 {
		goto L
	}
	T = aK + R
	aL = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aL != e {
		v = T
		w = aL
		goto K
	}
	U = T
l:
	x = U
m:
	if x == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if bq&4 == 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if br == d {
		h = V
		goto c
	}
n:
	h = 0
c:
	if h != 0 {
		f = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aM&1 == 0 {
		aN = aM
		goto k
	}
	f = c
a:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bv&64 == 0 {
		aU = f
		goto M
	}
	Fn11574(m, f)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
o:
	aU = 0
M:
	if l2 != 0 {
		goto p
	}
	if ay == 0 {
		goto p
	}
	Fn9438(m, e)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
p:
	m.G0 = i
	return aU
e:
	by = *(*int32)(unsafe.Add(a, uint32(Z)))
	aV = *(*int32)(unsafe.Add(a, uint32(by)+216))
	if aV == 0 {
		goto N
	}
	bz = Fn11568(m, aV, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	m.G0 = i
	return bz
t:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = aW & -8
	k = ab + 24
	if 32769 <= uint32(k) {
		goto O
	}
	ac = i - (ab+39)&-16
	m.G0 = ac
	b = ac
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	ad = 16
	ae = b + ad
	af = l1 + ad
	if l != 0 {
		goto Q
	}
R:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+l))) = uint8(a1)
	A = j + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ai = a2 + 44
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj == 0 {
		goto S
	}
	B = aj
T:
	C = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(C+(a5|B)<<2)))
	if ak == -1 {
		goto U
	}
	D = ak + C
	al = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if al == b {
		F = D
		goto q
	}
	n = D
	o = al
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a6 != B {
		goto g
	}
	if o == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if am != a7 {
		goto g
	}
	a8 = Fn27942(m, o+16, b+16, am)
	a = m.M
	if a8 == 0 {
		F = n
		goto q
	}
g:
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if an == -1 {
		goto W
	}
	E = an + C
	ao = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ao != b {
		n = E
		o = ao
		goto V
	}
	F = E
q:
	p = F
r:
	if p != 0 {
		goto X
	}
	if uint32(k) < 32769 {
		Z = A
		goto e
	}
	Fn9438(m, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	Z = A
	goto e
O:
	aX = Fn9485(m, k)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		b = aX
		goto P
	}
b:
	return 0
Q:
	y = af
	z = ae
Y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(a0)
	ag = 1
	ah = y + ag
	if uint32(ah) < uint32(af+l) {
		y = ah
		z = z + ag
		goto Y
	}
	goto R
S:
	a3 = Fn11765(m, b)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = a4
	goto T
U:
	p = 0
	goto r
W:
	p = 0
	goto r
X:
	ax = p
	e = b
	L = A
	ay = base.B2i32(32768 < uint32(k))
	goto z
u:
	bb = Fn11765(m, g)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = bc
	goto v
w:
	s = 0
	goto i
y:
	s = 0
	goto i
A:
	f = c
	goto a
B:
	N = az
Z:
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O != 0 {
		goto aa
	}
ab:
	aA = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if aA != 0 {
		N = aA
		goto Z
	}
	goto C
aa:
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bi != 1 {
		d = P
		goto j
	}
	if P != 0 {
		d = P
		goto j
	}
	goto ab
D:
	f = c
	goto a
k:
	if aN&4 != 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aO != 0 {
		goto ac
	}
	aP = c
ad:
	W = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if W != 0 {
		goto ae
	}
af:
	if d == 0 {
		goto s
	}
	Y = d
ag:
	if Y == W {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aR != 0 {
		Y = aR
		goto ag
	}
s:
	bs = *(*int32)(unsafe.Add(a, uint32(L)))
	aS = *(*int32)(unsafe.Add(a, uint32(bs)+216))
	if aS == 0 {
		goto ai
	}
	aT = Fn11568(m, aS, l1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if aT == 0 {
		goto o
	}
	f = aT
	goto a
F:
	aE = u
	goto G
H:
	bk = Fn11765(m, e)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = bl
	goto I
J:
	x = 0
	goto m
L:
	x = 0
	goto m
ac:
	aP = aO
	goto ad
ae:
	X = W
aj:
	if X == d {
		goto ak
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if aQ != 0 {
		X = aQ
		goto aj
	}
	goto af
ak:
	f = c
	goto a
ah:
	f = c
	goto a
ai:
	Fn11573(m, c, l1, d)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	goto o
N:
	m.G0 = i
	return 0
}
func Fn12260(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, f, L, u, A, ab, ac, b, h, ad, d, n, ae, B, C, D int32
	var q, af, ag, ah, ai, v, w, g, i, N, aj, O, ak, al, am, E int32
	var an, P, ao, x, ap, aq, ar, c, o, r, j, as, at, au, Q, R int32
	var F, av, S, aw, ax, ay, az, s, T, e, p, aA, G, H, I, t int32
	var aB, aC, aD, aE, y, z, J, k, U, aF, V, aG, aH, aI, W, aJ int32
	var aK, X, K, aL, Y, Z, aM, aN, l int32
	_, _ = ae, aA
	aa = m.G0
	f = aa - 128
	m.G0 = f
	L = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if L&524288 != 0 {
		goto k
	}
	u = 50000
l:
	A = int32(uint32(L)>>17) & 1
	ab = Fn12335(m, l0, f+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = ab
	h = 0
m:
	ad = Fn12258(m, b, A)
	a = m.M
	if ad == 0 {
		goto n
	}
	if b <= 127 {
		goto o
	}
	d = f + 16 + h
	n = 0
	if d == n {
		v = n
		goto c
	}
	if b < 0 {
		v = n
		goto c
	}
	if 128 <= uint32(b) {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	v = 1
c:
	w = v
d:
	g = w + h
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	N = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aj == 10 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = al + 1
s:
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N + am
	E = Fn12335(m, l0, f+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if g < 100 {
		b = E
		h = g
		goto m
	}
	P = g << 1
	ao = *(*int32)(unsafe.Add(a, _consts[63]))
	x = m.T0[ao].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if x == 0 {
		goto t
	}
	if g != 0 {
		goto u
	}
v:
	ar = Fn12258(m, E, A)
	a = m.M
	if ar == 0 {
		goto w
	}
	c = E
	o = g
	r = x
	j = P
x:
	if o+10 <= j {
		goto y
	}
	if uint32(u) <= uint32(j) {
		goto z
	}
	Q = 1
	R = int32(uint32(j+Q) >> (uint(Q) % 32))
	if u-R < j {
		goto A
	}
	F = R + j
B:
	av = *(*int32)(unsafe.Add(a, _consts[64]))
	S = m.T0[av].(func(*base.Module, int32, int32) int32)(m, r, F)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if S != 0 {
		s = S
		T = F
		goto g
	}
	Fn12324(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[ay].(func(*base.Module, int32))(m, r)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	l = 0
b:
	m.G0 = f + 128
	return l
k:
	u = 10000000
	goto l
a:
	return 0
n:
	Y = 0
	if h == Y {
		l = Y
		goto b
	}
	Z = Fn12621(m, f+16, h)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if Z != 0 {
		l = Z
		goto b
	}
	Fn12324(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = 0
	goto b
o:
	*(*uint8)(unsafe.Add(a, uint32(f+16+h))) = uint8(b)
	g = h + 1
	goto q
p:
	ae = base.B2i32(uint32(b) < 2048)
	if uint32(b) < 2048 {
		goto C
	}
	if uint32(b) < 65536 {
		goto D
	}
	if 1114111 < uint32(b) {
		v = n
		goto c
	}
	B = 1
	C = 240
	D = 18
	q = 12
h:
	af = C | int32(uint32(b)>>(uint(D)%32))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(af)
	ag = int32(uint32(b)>>(uint(q)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ag)
	if uint32(b) < 2048 {
		goto E
	}
	ah = int32(uint32(b)>>(uint(q-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ah)
	if B == 0 {
		goto F
	}
	ai = int32(uint32(b)>>(uint(q-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ai)
	w = d + 4 - d
	goto d
C:
	B = n
	C = 192
	D = 6
	q = 0
	goto h
D:
	B = n
	C = 224
	D = 12
	q = 6
	goto h
E:
	w = d + 2 - d
	goto d
F:
	w = d + 3 - d
	goto d
r:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = O
	ak = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ak + O
	goto s
t:
	Fn12324(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = 0
	goto b
u:
	base.MemoryCopy(m, x, f+16, g)
	goto v
i:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(X+K))) = uint8(aL)
	l = K
	goto b
w:
	X = g
	K = x
	goto i
G:
	X = J
	K = s
	goto i
g:
	if c <= 127 {
		goto H
	}
	e = o + s
	p = 0
	if e == p {
		y = p
		goto e
	}
	if c < 0 {
		y = p
		goto e
	}
	if 128 <= uint32(c) {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	y = 1
e:
	z = y
f:
	J = z + o
J:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aF == 10 {
		goto K
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = aH + 1
L:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U + aI
	W = Fn12335(m, l0, f+12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn12258(m, W, A)
	a = m.M
	if aK != 0 {
		c = W
		o = J
		r = s
		j = T
		goto x
	}
	goto G
y:
	s = r
	T = j
	goto g
z:
	Fn12329(m, l0, 110, 8686602)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[at].(func(*base.Module, int32))(m, r)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = 0
	goto b
A:
	F = u
	goto B
H:
	*(*uint8)(unsafe.Add(a, uint32(o+s))) = uint8(c)
	J = o + 1
	goto J
I:
	aA = base.B2i32(uint32(c) < 2048)
	if uint32(c) < 2048 {
		goto M
	}
	if uint32(c) < 65536 {
		goto N
	}
	if 1114111 < uint32(c) {
		y = p
		goto e
	}
	G = 1
	H = 240
	I = 18
	t = 12
j:
	aB = H | int32(uint32(c)>>(uint(I)%32))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aB)
	aC = int32(uint32(c)>>(uint(t)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aC)
	if uint32(c) < 2048 {
		goto O
	}
	aD = int32(uint32(c)>>(uint(t-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aD)
	if G == 0 {
		goto P
	}
	aE = int32(uint32(c)>>(uint(t-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aE)
	z = e + 4 - e
	goto f
M:
	G = p
	H = 192
	I = 6
	t = 0
	goto j
N:
	G = p
	H = 224
	I = 12
	t = 6
	goto j
O:
	z = e + 2 - e
	goto f
P:
	z = e + 3 - e
	goto f
K:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aG + V
	goto L
}
func Fn12444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, aG, o, aH, A, h, aI, B, C, D, Z, aJ, aa, i, ab, f int32
	var aK, E, F, G, ac, aL, ad, j, aM, p, H, I, ae, aN, af, k int32
	var ag, e, aO, ah, ai, aj, aP, ak, aQ, aR, J, aS, aT, g, l, al int32
	var q, am, aU, r, an, K, s, ao, aV, L, ap, N, O, aq, aW, ar int32
	var t, as, P, at, aX, u, Q, R, au, aY, S, aZ, a0, v, av, aw int32
	var w, ax, T, U, V, ay, a1, az, n, aA, a2, a3, W, aB, a4, x int32
	var X, a5, a6, Y, aC, a7, y, aD, aE, z, a8, a9, ba, bb, d, bc int32
	var bd, be, aF, b int32
	_ = aZ
	c = 0
	aG = m.G0
	o = aG - 16
	m.G0 = o
	if l0 == c {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aH != 1 {
		b = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A == 0 {
		goto h
	}
	if l2 == 0 {
		goto u
	}
	f = A
v:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aK == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E == l1 {
		goto w
	}
	if E == 0 {
		goto x
	}
	if l1 == 0 {
		goto y
	}
	F = E
	G = l1
z:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ac != aL {
		goto A
	}
	ad = 1
	if ac != 0 {
		F = F + ad
		G = G + ad
		goto z
	}
	j = 1
d:
	if j == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+36))
	p = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if l2 == p {
		goto B
	}
	if p == l2 {
		goto C
	}
	if p == 0 {
		goto D
	}
	if l2 == 0 {
		goto E
	}
	H = p
	I = l2
F:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ae != aN {
		goto G
	}
	af = 1
	if ae != 0 {
		H = H + af
		I = I + af
		goto F
	}
	k = 1
e:
	if k == 0 {
		goto i
	}
	b = f
a:
	m.G0 = o + 16
	return b
h:
	if l3 == 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == 0 {
		b = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aO == 0 {
		b = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ah == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ai == 0 {
		goto l
	}
	aj = Fn12622(m, ai)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aj == 0 {
		b = c
		goto a
	}
	ak = Fn12636(m, aj, 9158226)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if ak == 0 {
		b = c
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = Fn12636(m, ak, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if J != 0 {
		g = J
		l = J
		goto m
	}
	b = c
	goto a
u:
	h = A
H:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if aI != 0 {
		goto I
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B == l1 {
		goto J
	}
	if B == 0 {
		goto K
	}
	if l1 == 0 {
		goto L
	}
	C = B
	D = l1
M:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if Z != aJ {
		goto N
	}
	aa = 1
	if Z != 0 {
		C = C + aa
		D = D + aa
		goto M
	}
	i = 1
f:
	if i != 0 {
		b = h
		goto a
	}
I:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ab != 0 {
		h = ab
		goto H
	}
	goto h
J:
	i = 1
	goto f
K:
	i = 0
	goto f
L:
	i = 0
	goto f
N:
	i = 0
	goto f
i:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ag != 0 {
		f = ag
		goto v
	}
	goto h
w:
	j = 1
	goto d
x:
	j = 0
	goto d
y:
	j = 0
	goto d
A:
	j = 0
	goto d
B:
	b = f
	goto a
C:
	k = 1
	goto e
D:
	k = 0
	goto e
E:
	k = 0
	goto e
G:
	k = 0
	goto e
m:
	if l2 == 0 {
		goto O
	}
	ap = 8873668
	if l2 == ap {
		goto P
	}
	if l2 == 0 {
		goto Q
	}
	N = l2
	O = ap
R:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aq != aW {
		goto S
	}
	ar = 1
	if aq != 0 {
		N = N + ar
		O = O + ar
		goto R
	}
	t = 1
j:
	if t != 0 {
		goto T
	}
	aZ = Fn12477(m, l0, o+12)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if v != 0 {
		goto U
	}
	if l == 0 {
		b = c
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[ba].(func(*base.Module, int32))(m, l)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	b = c
	goto a
l:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = aT
	l = c
	goto m
b:
	return 0
c:
	if l != 0 {
		goto V
	}
W:
	if d == 0 {
		b = c
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if be != 0 {
		goto X
	}
	aF = 0
Y:
	b = aF
	goto a
O:
	al = *(*int32)(unsafe.Add(a, uint32(e)+44))
	q = 0
	if al == q {
		r = q
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+44))
	if am == 0 {
		r = q
		goto n
	}
	aU = Fn12231(m, am, l1, q, g)
	a = m.M
	r = aU
n:
	if r != 0 {
		d = r
		goto c
	}
	an = 0
	K = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if K == an {
		d = an
		goto c
	}
	s = 0
	if K == s {
		L = s
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(K)+44))
	if ao == 0 {
		L = s
		goto o
	}
	aV = Fn12231(m, ao, l1, s, g)
	a = m.M
	L = aV
o:
	d = L
	goto c
P:
	t = 1
	goto j
Q:
	t = 0
	goto j
S:
	t = 0
	goto j
T:
	as = *(*int32)(unsafe.Add(a, uint32(e)+44))
	P = 0
	if as == P {
		u = P
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+44))
	if at == 0 {
		u = P
		goto p
	}
	aX = Fn12231(m, at, l1, 8708488, g)
	a = m.M
	u = aX
p:
	if u != 0 {
		d = u
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if Q == 0 {
		goto Z
	}
	R = 0
	if Q == R {
		S = R
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	if au == 0 {
		S = R
		goto q
	}
	aY = Fn12231(m, au, l1, 8708488, g)
	a = m.M
	S = aY
q:
	d = S
	goto c
Z:
	d = 0
	goto c
U:
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if aw == av {
		z = av
		goto k
	}
	w = v
	ax = aw
aa:
	T = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if T == l2 {
		goto ab
	}
	if T == 0 {
		goto ac
	}
	if l2 == 0 {
		goto ad
	}
	U = T
	V = l2
ae:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ay != a1 {
		goto af
	}
	az = 1
	if ay != 0 {
		U = U + az
		V = V + az
		goto ae
	}
	n = 1
g:
	if n == 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	W = 0
	if aA == W {
		x = W
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+44))
	if aB == 0 {
		x = W
		goto s
	}
	a4 = Fn12231(m, aB, l1, a3, g)
	a = m.M
	x = a4
s:
	if x != 0 {
		z = x
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if X == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Y = 0
	if X == Y {
		y = Y
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(X)+44))
	if aC == 0 {
		y = Y
		goto t
	}
	a7 = Fn12231(m, aC, l1, a6, g)
	a = m.M
	y = a7
t:
	if y != 0 {
		z = y
		goto k
	}
r:
	aD = w + 4
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != 0 {
		w = aD
		ax = aE
		goto aa
	}
	z = 0
k:
	a8 = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[a8].(func(*base.Module, int32))(m, v)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	d = z
	goto c
ab:
	n = 1
	goto g
ac:
	n = 0
	goto g
ad:
	n = 0
	goto g
af:
	n = 0
	goto g
V:
	bc = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[bc].(func(*base.Module, int32))(m, l)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	goto W
X:
	aF = d
	goto Y
}
func Fn12900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, g, l, aB, X, aC, Y, t, u, aD, d, v, w, x, y, Z int32
	var aE, aa, h, i, aF, ab, ac, ad, z, A, B, ae, aG, af, j, ag int32
	var ah, aH, C, D, E, aI, b, aJ, aK, ai, aL, aM, F, G, aN, H int32
	var aO, aP, n, o, aQ, aj, I, aR, ak, al, J, aS, am, e, K, aT int32
	var aU, L, an, aV, aW, aX, N, aY, k, aZ, a0, ao, O, ap, a1, aq int32
	var ar, a2, as, P, Q, R, a3, a4, a5, p, a6, a7, S, a8, at, f int32
	var a9, ba, au, T, av, bb, aw, ax, bc, ay, U, V, W, bd, be, bf int32
	var q, r, az, aA, bg, bh, c int32
	s = 0
	g = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aB <= s {
		c = g
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC != 0 {
		goto n
	}
	if X <= 0 {
		c = g
		goto a
	}
	C = l
	D = s
	E = 0
o:
	aI = *(*int32)(unsafe.Add(a, uint32(C)+28))
	b = *(*int32)(unsafe.Add(a, uint32(aI+D)))
	if b != 0 {
		goto p
	}
	L = C
q:
	an = E + 1
	aV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if an < aV {
		C = L
		D = D + 4
		E = an
		goto o
	}
	c = g
a:
	return c
h:
	aA = 0
	bg = *(*int32)(unsafe.Add(a, uint32(r)+28))
	*(*int32)(unsafe.Add(a, uint32(bg+az<<2))) = aA
	bh = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bh - 1
	c = aA
	goto a
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = Fn12422(m, a6, a7, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	at = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = at
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	au = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if au != 0 {
		goto r
	}
	ay = f
	U = S
	V = at
s:
	if U != 0 {
		goto t
	}
	W = S
u:
	if W != 0 {
		goto v
	}
	q = ay
w:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = a9
	if V != 0 {
		c = V
		goto a
	}
	r = q
	az = u
	goto h
n:
	if X <= 0 {
		c = g
		goto a
	}
	Y = l
	t = s
	u = 0
x:
	aD = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	d = *(*int32)(unsafe.Add(a, uint32(aD+t)))
	if d == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v == w {
		goto y
	}
	if v == 0 {
		goto z
	}
	if w == 0 {
		goto A
	}
	x = v
	y = w
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if Z != aE {
		goto C
	}
	aa = 1
	if Z != 0 {
		x = x + aa
		y = y + aa
		goto B
	}
	h = 1
e:
	if h == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto D
	}
E:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ab != 0 {
		ad = ab
		goto j
	}
	goto i
F:
	c = g
	goto a
d:
	ag = u + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aH = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ag < aH {
		Y = ah
		t = t + 4
		u = ag
		goto x
	}
	goto F
y:
	h = 1
	goto e
z:
	h = 0
	goto e
A:
	h = 0
	goto e
C:
	h = 0
	goto e
j:
	z = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if i == z {
		goto G
	}
	if i == 0 {
		goto H
	}
	if z == 0 {
		goto I
	}
	A = i
	B = z
J:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ae != aG {
		goto K
	}
	af = 1
	if ae != 0 {
		A = A + af
		B = B + af
		goto J
	}
	j = 1
f:
	if j != 0 {
		goto i
	}
	goto d
L:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ac == 0 {
		goto d
	}
	ad = ac
	goto j
D:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aF != 0 {
		goto L
	}
	goto E
G:
	j = 1
	goto f
H:
	j = 0
	goto f
I:
	j = 0
	goto f
K:
	j = 0
	goto f
M:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = Fn12422(m, aW, aX, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = N
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ao == 0 {
		goto N
	}
	O = ao
O:
	ap = Fn12902(m, l0, O)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if ap == 0 {
		goto P
	}
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	as = ar
	P = ap
	Q = a2
R:
	if Q != 0 {
		goto S
	}
	R = N
T:
	if R != 0 {
		goto U
	}
	p = as
V:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aZ
	if P != 0 {
		c = P
		goto a
	}
	r = p
	az = E
	goto h
p:
	aJ = m.G0
	m.G0 = aJ - 32
	aK = m.G0
	if aK < 0 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = Fn12625(m, ai, aL)
	a = m.M
	if aM != 0 {
		goto k
	}
	K = 0
l:
	aT = m.G0
	m.G0 = aT + 32
	if K != 0 {
		goto M
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	L = aU
	goto q
W:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aN == 0 {
		goto X
	}
	H = 0
	if G == H {
		e = H
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aP = Fn12625(m, F, aO)
	a = m.M
	if aP == 0 {
		e = H
		goto c
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if n == 0 {
		goto g
	}
	o = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	switch aQ - 2 {
	case 0:
		goto Y
	default:
		e = o
	case 15:
		goto Z
	}
c:
	K = e
	goto l
X:
	if G == 0 {
		goto m
	}
	K = 0
	goto l
g:
	e = 1
	goto c
Z:
	al = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if al == 0 {
		e = o
		goto c
	}
	J = al
aa:
	aS = Fn12901(m, J, b)
	a = m.M
	if aS != 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)+32))
	if am != 0 {
		J = am
		goto aa
	}
	e = o
	goto c
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aj == 0 {
		goto g
	}
	I = aj
ab:
	aR = Fn12901(m, I, b)
	a = m.M
	if aR != 0 {
		e = o
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if ak != 0 {
		I = ak
		goto ab
	}
	goto g
b:
	return 0
N:
	as = k
	P = 0
	Q = N
	goto R
P:
	aq = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if aq != 0 {
		O = aq
		goto O
	}
	goto Q
S:
	R = Q
	goto T
U:
	a3 = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[a3].(func(*base.Module, int32))(m, R)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	p = a5
	goto V
r:
	T = au
ac:
	av = Fn12902(m, l0, T)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if av == 0 {
		goto ad
	}
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bc = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	ay = ax
	U = bc
	V = av
	goto s
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if aw != 0 {
		T = aw
		goto ac
	}
	goto ae
t:
	W = U
	goto u
v:
	bd = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[bd].(func(*base.Module, int32))(m, W)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = bf
	goto w
}
func Fn12930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var c, P, b, Q, r, R, s, t, u, k, j, v, w, S, T, U int32
	var x, V, y, z, W, A, B, C, X, f, g, D, h, d, e, i int32
	var E, F, G, Y, Z, aa, ab, H, ac, I, l, n, ad, o, p, ae int32
	var q, af, ag, J, K, L, ah, N, O, ai, aj, ak, al, am, an, ao int32
	var ap int32
	_ = Z
	c = 0
	P = m.G0
	b = P - 48
	m.G0 = b
	if l0 == c {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch Q - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
d:
	m.G0 = b + 48
	return
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if E != 0 {
		goto j
	}
	l = d
	n = e
k:
	if n != 0 {
		o = l
		p = n
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = l
	p = ad
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l7
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	ae = m.G0
	q = ae - 16
	m.G0 = q
	af = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if af == 2 {
		goto f
	}
	if l1 != 1 {
		goto l
	}
	J = 12
m:
	K = *(*int32)(unsafe.Add(a, uint32(J+l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K|L != 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, _consts[66]))
	N = ah
	O = 25695192
o:
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	aj = Fn12205(m, L, N, ai, l0, h, 17, l2, l1, p, o, l6, l7, l8, 0, i, l5, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if 0 <= aj {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = al + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, am, an, ao, 17, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
f:
	m.G0 = q + 16
	goto d
b:
	D = 0
	h = D
	d = f
	e = g
	i = D
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	Fn12946(m, l0, l3, l2, l1, l6, l7, l8, l5, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto d
i:
	if l4 == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x != 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if y == 0 {
		f = l4
		g = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if z == 0 {
		f = l4
		g = c
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = 0
	B = l4
	C = W
r:
	h = A
	d = B
	e = C
	i = c
	goto a
p:
	r = 0
	if l3 != 0 {
		h = l3
		d = r
		e = c
		i = c
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if R < 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if s == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		h = t
		d = r
		e = c
		i = c
		goto a
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if u == 0 {
		goto s
	}
	k = 0
	j = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if j == k {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if w != 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+32))
	U = *(*int32)(unsafe.Add(a, uint32(j)+28))
	h = k
	d = U
	e = v
	i = T
	goto a
s:
	f = 0
	g = c
	goto b
t:
	A = k
	B = 0
	C = c
	goto r
u:
	S = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f = S
	g = v
	goto b
q:
	V = *(*int32)(unsafe.Add(a, uint32(x)+72))
	f = l4
	g = V
	goto b
c:
	return
j:
	if d != 0 {
		goto v
	}
	F = 0
w:
	if F != 0 {
		o = d
		p = e
		goto e
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	Z = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, Y, b+40, b+44)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e != 0 {
		goto x
	}
	H = ab
y:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if d != 0 {
		goto z
	}
	I = ac
A:
	l = I
	n = H
	goto k
v:
	F = e
	goto w
x:
	H = e
	goto y
z:
	I = d
	goto A
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ag + 1
	J = 8
	goto m
n:
	N = K
	O = l0 + 4
	goto o
}
func Fn12935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, n, C, D, E, F, G, e, h, H, i, j, o int32
	var I, c, J, K, L, N, p, O, P, Q, R, S, f, q, r, T int32
	var U, V, W, X, Y, s, Z, aa, ab, t, ac, ad, k, l, ae, af int32
	var ag, ah, ai, u, aj, v, ak, w, al, am, an, d, x, ao, g, ap int32
	var y, aq, ar int32
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn12939(m, b+12, l0, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn12636(m, B, 9292502)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch D - 4 {
	case 0, 1:
		goto j
	default:
	case 10:
		goto k
	case 11:
		goto l
	}
c:
	e = 9292961
d:
	h = Fn12636(m, n, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if i&256 != 0 {
		j = 8813855
		goto f
	}
	if i&64 != 0 {
		j = 8809618
		goto f
	}
	if i&128 == 0 {
		c = h
		goto m
	}
	j = 8811478
f:
	o = Fn12636(m, h, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	c = o
m:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch J - 4 {
	case 0, 1:
		goto n
	default:
	case 10:
		goto o
	case 11:
		goto p
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = Fn12636(m, c, 9272110)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	P = *(*int32)(unsafe.Add(a, uint32(l4)+88))
	if P != 0 {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l4)+112))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto r
	}
s:
	if q == 0 {
		goto t
	}
	V = Fn12622(m, 8389264)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn12636(m, V, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = Fn12636(m, X, 8389010)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f == 0 {
		t = s
		goto g
	}
	aa = Fn12636(m, s, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = aa
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if k != 0 {
		goto v
	}
	l = 0
h:
	ae = Fn12622(m, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = Fn12642(m, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	u = Fn12636(m, ag, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = Fn12636(m, u, 9272111)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == 0 {
		d = v
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[al].(func(*base.Module, int32))(m, w)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = an
b:
	x = Fn12636(m, d, 9343065)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	g = 0
	Fn12930(m, l0, 2, l1, l2, g, x, l3, g, g, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != 0 {
		goto w
	}
i:
	m.G0 = b + 16
	return
a:
	return
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+60)))
	if G&1 != 0 {
		goto c
	}
	e = 9292101
	goto d
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+48)))
	if F&2 != 0 {
		goto c
	}
	e = 9292101
	goto d
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+48)))
	if E&8 != 0 {
		goto c
	}
	e = 9292101
	goto d
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+60)))
	if N&1 == 0 {
		d = c
		goto b
	}
	goto e
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+48)))
	if L&2 != 0 {
		goto e
	}
	d = c
	goto b
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+48)))
	if K&8 != 0 {
		goto e
	}
	d = c
	goto b
q:
	Q = Fn12636(m, p, 9156941)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	l = S
	goto h
r:
	T = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[T].(func(*base.Module, int32))(m, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto s
g:
	ac = Fn12636(m, t, 9245950)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = ac
	goto u
t:
	if f != 0 {
		l = f
		goto h
	}
	t = 0
	goto g
w:
	aq = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[aq].(func(*base.Module, int32))(m, y)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn13090(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, b int32
	c = 0
	d = Fn13085(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d < 0 {
		b = c
		goto a
	}
	switch l0 - 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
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
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	case 12:
		goto o
	case 13:
		goto p
	case 14:
		goto q
	case 15:
		goto r
	case 16:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	case 21:
		goto x
	case 22:
		goto y
	case 23:
		goto z
	case 24:
		goto A
	case 25:
		goto B
	case 26:
		goto C
	case 27:
		goto D
	case 28:
		goto E
	case 29:
		goto F
	case 30:
		goto G
	case 31:
		goto H
	case 32:
		goto I
	case 33:
		goto J
	case 34:
		goto K
	case 35:
		goto L
	case 36:
		goto M
	case 37:
		goto N
	case 38:
		goto O
	case 39:
		goto P
	case 40:
		goto Q
	case 41:
		goto R
	case 42:
		goto S
	case 43:
		goto T
	case 44:
		goto U
	case 45:
		goto V
	default:
		b = c
	}
a:
	return b
b:
	return 0
U:
	aa = *(*int32)(unsafe.Add(a, _consts[111]))
	b = aa
	goto a
T:
	Z = *(*int32)(unsafe.Add(a, _consts[110]))
	return Z
S:
	Y = *(*int32)(unsafe.Add(a, _consts[109]))
	return Y
R:
	X = *(*int32)(unsafe.Add(a, _consts[108]))
	return X
Q:
	W = *(*int32)(unsafe.Add(a, _consts[107]))
	return W
P:
	V = *(*int32)(unsafe.Add(a, _consts[106]))
	return V
O:
	U = *(*int32)(unsafe.Add(a, _consts[105]))
	return U
N:
	T = *(*int32)(unsafe.Add(a, _consts[104]))
	return T
M:
	S = *(*int32)(unsafe.Add(a, _consts[103]))
	return S
L:
	R = *(*int32)(unsafe.Add(a, _consts[102]))
	return R
K:
	Q = *(*int32)(unsafe.Add(a, _consts[101]))
	return Q
J:
	P = *(*int32)(unsafe.Add(a, _consts[100]))
	return P
I:
	O = *(*int32)(unsafe.Add(a, _consts[99]))
	return O
H:
	N = *(*int32)(unsafe.Add(a, _consts[98]))
	return N
G:
	L = *(*int32)(unsafe.Add(a, _consts[97]))
	return L
F:
	K = *(*int32)(unsafe.Add(a, _consts[96]))
	return K
E:
	J = *(*int32)(unsafe.Add(a, _consts[95]))
	return J
D:
	I = *(*int32)(unsafe.Add(a, _consts[94]))
	return I
C:
	H = *(*int32)(unsafe.Add(a, _consts[93]))
	return H
B:
	G = *(*int32)(unsafe.Add(a, _consts[92]))
	return G
A:
	F = *(*int32)(unsafe.Add(a, _consts[91]))
	return F
z:
	E = *(*int32)(unsafe.Add(a, _consts[90]))
	return E
y:
	D = *(*int32)(unsafe.Add(a, _consts[89]))
	return D
x:
	C = *(*int32)(unsafe.Add(a, _consts[88]))
	return C
w:
	B = *(*int32)(unsafe.Add(a, _consts[87]))
	return B
v:
	A = *(*int32)(unsafe.Add(a, _consts[86]))
	return A
u:
	z = *(*int32)(unsafe.Add(a, _consts[85]))
	return z
t:
	y = *(*int32)(unsafe.Add(a, _consts[84]))
	return y
s:
	x = *(*int32)(unsafe.Add(a, _consts[83]))
	return x
r:
	w = *(*int32)(unsafe.Add(a, _consts[82]))
	return w
q:
	v = *(*int32)(unsafe.Add(a, _consts[81]))
	return v
p:
	u = *(*int32)(unsafe.Add(a, _consts[80]))
	return u
o:
	t = *(*int32)(unsafe.Add(a, _consts[79]))
	return t
n:
	s = *(*int32)(unsafe.Add(a, _consts[78]))
	return s
m:
	r = *(*int32)(unsafe.Add(a, _consts[77]))
	return r
l:
	q = *(*int32)(unsafe.Add(a, _consts[76]))
	return q
k:
	p = *(*int32)(unsafe.Add(a, _consts[75]))
	return p
j:
	o = *(*int32)(unsafe.Add(a, _consts[74]))
	return o
i:
	n = *(*int32)(unsafe.Add(a, _consts[73]))
	return n
h:
	l = *(*int32)(unsafe.Add(a, _consts[72]))
	return l
g:
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	return k
f:
	j = *(*int32)(unsafe.Add(a, _consts[70]))
	return j
e:
	i = *(*int32)(unsafe.Add(a, _consts[69]))
	return i
d:
	h = *(*int32)(unsafe.Add(a, _consts[68]))
	return h
c:
	g = *(*int32)(unsafe.Add(a, _consts[67]))
	return g
V:
	f = *(*int32)(unsafe.Add(a, _consts[112]))
	return f
}
func Fn13674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var D, b, s, E, q, F, d, G, H, e, I, J, t, K, L, u int32
	var N, O, P, Q, v, R, n, f, w, S, x, T, g, U, h, V int32
	var i, W, o, j, X, c, k, y, Y, z, Z, p, r, aa, A, ab int32
	var ac, ad, ae, B, af, l int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, C, as, at int64
	D = m.G0
	b = D - 192
	m.G0 = b
	s = Fn15434(m, l0, 9100257, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	q = Fn15109(m, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = Fn15430(m, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15436(m, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	if d == e {
		l = e
		goto b
	}
	if 250 <= uint32(l5) {
		goto d
	}
	u = Fn15111(m, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if u <= 0 {
		goto e
	}
	n = b + 32
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = 8854400
	f = b + 8
	w = 0
	if q == w {
		x = w
		goto f
	}
	S = Fn27955(m, q)
	a = m.M
	x = S
f:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8445505
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ah
	g = b + 8
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 23324110
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	h = b + 8
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 23324114
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(h))) = 8417330
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = al
	i = b + 8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(i))) = 8714720
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	o = b + 132
	if l6 != 0 {
		goto g
	}
	c = o
h:
	if l1 != 0 {
		goto i
	}
	p = c
j:
	r = b + 8
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(r))) = C
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aa
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = at
	A = Fn15432(m, d, l8, l9, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15431(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l10 == 0 {
		goto c
	}
	if 0 < A {
		goto c
	}
	Fn14959(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn14960(m, 8986401, 98, 8420383)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 20, 786691, B, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	l = base.B2i32(0 < A)
b:
	m.G0 = b + 192
	return l
a:
	return 0
d:
	if l10 != 0 {
		goto k
	}
l:
	Fn15431(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = e
	goto b
k:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8986401, 59, 8420383)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 20, 367, t, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto l
e:
	Fn15431(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l10 == 0 {
		l = e
		goto b
	}
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8986401, 68, 8420383)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 20, 786691, v, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = e
	goto b
g:
	j = b + 8
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l7
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(j))) = 8998211
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = X
	ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = ap
	c = b + 152
	goto h
i:
	k = b + 8
	y = 0
	if l1 == y {
		z = y
		goto m
	}
	Y = Fn27955(m, l1)
	a = m.M
	z = Y
m:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(k))) = 8549431
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	p = c + 20
	goto j
}
func Fn13684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	a := m.M
	var d, w, x, y, k, z, A, B, C, D, E, F, G, e, H, I int32
	var J, K, L, l, n, N, o, p, q, O, P, f, Q, r, R, c int32
	var S, T, U, V, g, s, W, X, Y, t, Z, aa, h, ab, ac, ad int32
	var ae, af, u, ag, ah, i, ai, aj, ak, al, am, an, b, j, ao, v int32
	d = Fn15111(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d <= 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(k)+672))
	B = Fn13674(m, z, A, l1, l5, l7, l8, l6, d, l9, d, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto j
	}
	F = Fn15101(m, l2, 9081039)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l3 != 855 {
		goto d
	}
	if l4 == 0 {
		goto d
	}
	if F == 0 {
		goto d
	}
	e = Fn15111(m, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < e {
		goto k
	}
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8986401, 388, 8426785)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	b = 786691
c:
	j = 0
	Fn13931(m, l0, 80, b, j, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	v = j
l:
	return v
a:
	return 0
i:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8986401, 370, 8426785)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = 524294
	goto c
j:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8986401, 117, 8884203)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	if uint32(g) < 17 {
		goto g
	}
	s = Fn15838(m, g, 8986401, 437)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l12))) = s
	if s != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8986401, 439, 8426785)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = 786688
	goto c
h:
	V = *(*int32)(unsafe.Add(a, uint32(l13)))
	g = V
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(l14))) = e
	*(*int32)(unsafe.Add(a, uint32(l13))) = e
	U = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	*(*int32)(unsafe.Add(a, uint32(l11))) = U
	goto h
d:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l11))) = K
	if l2 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	l = L & 983047
n:
	if l == 7 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l14))) = 16
	if l2 == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c = R
q:
	if 0 <= c {
		goto r
	}
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8986401, 429, 8426785)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = 524294
	goto c
m:
	l = 0
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l13))) = 12
	n = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if n != 0 {
		f = n
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	o = *(*int32)(unsafe.Add(a, uint32(N)+716))
	if o != 0 {
		f = o
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if p != 0 {
		goto s
	}
t:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8986401, 411, 8426785)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = 524294
	goto c
e:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if Q&196608 != 0 {
		goto u
	}
	r = 16
v:
	*(*int32)(unsafe.Add(a, uint32(l14))) = r
	goto h
s:
	q = *(*int32)(unsafe.Add(a, uint32(p)+716))
	if q != 0 {
		f = q
		goto e
	}
	goto t
u:
	r = 8
	goto v
p:
	c = 0
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l13))) = c
	g = c
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)+672))
	h = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l11)))
	ac = Fn13674(m, Z, aa, l1, l9, 23324110, 3, h, h, l10, ab, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+672))
	i = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l12)))
	aj = *(*int32)(unsafe.Add(a, uint32(l13)))
	ak = Fn13674(m, ag, ah, l1, l9, 23324121, 2, i, i, ai, aj, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		v = 1
		goto l
	}
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8986401, 117, 8884203)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
w:
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8986401, 117, 8884203)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, I, b, p, u, J, v, K, h, L, N, O, c, f, P, Q int32
	var R, g, S, T, w, U, x, V, W, X, y, Y, Z, aa, z, A int32
	var ab, ac, B, k, ad, C, ae, af, D, ag, q, ah, E, r, ai, F int32
	var s, l, n, t, aj, ak, al, am, o, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, d, e, ay, G int32
	var i, az, H, aA, aB int64
	j = 0
	I = m.G0
	b = I - 96
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	u = Fn15113(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= u {
		goto g
	}
	G = j
h:
	m.G0 = b + 96
	return G
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	v = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+2588))
	if K == v {
		goto i
	}
	c = p
	f = v
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2454))
	*(*int32)(unsafe.Add(a, uint32(b)+74)) = Z
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2458)))
	*(*uint16)(unsafe.Add(a, uint32(b)+78)) = uint16(aa)
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	A = 8
	ab = z<<(uint(A)%32) | int32(uint32(z)>>(uint(A)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(ab)
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(ac)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	k = 8
	ad = B<<(uint(k)%32) | int32(uint32(B)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+81)) = uint16(ad)
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	ae = C<<(uint(k)%32) | int32(uint32(C)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+83)) = uint16(ae)
	if l3 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	if af != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2476))
	if D == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	q = ag
n:
	if q == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)+16))
	E = ah & 983047
p:
	if E != 2 {
		goto c
	}
	r = 1
	if c == 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ai
r:
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(s-672) < 4 {
		l = r
		goto d
	}
	if s == 4 {
		l = r
		goto d
	}
	if s == 64 {
		l = r
		goto d
	}
	l = 0
d:
	if l == 0 {
		goto c
	}
	n = b + 32
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(n))) = 8773024
	t = b + 12
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	H = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(t))) = H
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	aA = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aB
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = Fn15651(m, ak, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto c
	}
	d = 0
	e = f
b:
	Fn15016(m, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = d
	goto h
i:
	h = Fn15015(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 0 {
		goto s
	}
	N = Fn15031(m, h, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = j
		e = h
		goto b
	}
	c = h
	f = h
	goto j
s:
	d = j
	e = 0
	goto b
t:
	az = *(*int64)(unsafe.Add(a, uint32(l0+2452)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	goto l
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+2592))
	if Q == 0 {
		goto t
	}
	R = m.G0
	g = R - 48
	m.G0 = g
	i = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(g))) = i
	if c == 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if V != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8975110, 723, 8702846)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 6, 132, y, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	m.G0 = g + 48
	d = j
	e = f
	goto b
u:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8975110, 718, 8702846)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 6, 786690, w, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
c:
	o = 0
	an = Fn15480(m, c, b+72, 13)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an <= 0 {
		d = o
		e = f
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = Fn15480(m, c, ap, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar <= 0 {
		d = o
		e = f
		goto b
	}
	at = Fn15482(m, c, l2, b+92)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= 0 {
		d = o
		e = f
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av == 0 {
		goto v
	}
f:
	d = 1
	e = f
	goto b
m:
	q = 0
	goto n
o:
	E = 0
	goto p
q:
	F = 0
	goto r
v:
	aw = Fn13768(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		d = o
		e = f
		goto b
	}
	goto f
	goto f
}
func Fn13967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, ak, k, al, am, Q, I, R, an, ao, J, l, S, T, U, K int32
	var ap, h, aq, V, b, ar, W, as, at, L, n, au, av, N, o, aw int32
	var X, Y, ax, ay, az, Z, aa, ab, aA, c, aB, aC, aD, aE, aF, aG int32
	var aH, O, p, ac, q, ad, r, ae, P, af, i, aI, aJ, aK, aL, aM int32
	var aN, aO, s, j int32
	var d, t, u, v, w, x, y, z, ag, e, ah, f, A, B, C, D int64
	var E, F, G, ai, g, aj int64
	H = 0
	ak = m.G0
	k = ak - 16
	m.G0 = k
	if l2 == 257 {
		goto f
	}
	al = Fn15872(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto f
	}
	j = H
b:
	m.G0 = k + 16
	return j
f:
	Q = k + 12
	I = 0
	if Q == I {
		J = I
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if R == 0 {
		J = I
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(Q))) = an - ao
	J = 1
g:
	if J == 0 {
		j = H
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l < 0 {
		j = H
		goto b
	}
	if l2 == 257 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l
	S = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	T = l - 12
	*(*int32)(unsafe.Add(a, uint32(S)+304)) = T
	*(*int32)(unsafe.Add(a, uint32(S)+292)) = T
	if l2 == 3 {
		goto h
	}
m:
	U = base.B2i32(l2 == 257)
	K = 0
	ap = m.G0
	h = ap - 16
	m.G0 = h
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if aq != 0 {
		s = K
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	b = Fn15839(m, 40, 8977267, 76)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if b == 0 {
		s = K
		goto d
	}
	if V == 0 {
		L = K
		goto i
	}
	W = Fn15838(m, V, 8977267, 80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if W != 0 {
		L = W
		goto i
	}
	Fn15841(m, b, 8977267, 81)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	s = 0
d:
	m.G0 = h + 16
	if s != 0 {
		goto h
	}
	j = 0
	goto b
a:
	return 0
h:
	j = 1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	n = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if n != 0 {
		goto n
	}
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	o = *(*int32)(unsafe.Add(a, uint32(N)+292))
	if l2 == 257 {
		goto p
	}
	if o+12 != n {
		goto j
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(N)+296)))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(Y)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N)+288)))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	Z = 1
	aa = Y<<(uint(Z)%32) - U
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(aa)
	ab = 8
	aA = int32(uint32(aa) >> (uint(ab) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(aA)
	c = Fn13346(m, h+ab, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if c == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	O = *(*int32)(unsafe.Add(a, uint32(aH)+276))
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	if p != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	i = c
c:
	if i != 0 {
		s = Z
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15841(m, aI, 8977267, 109)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15841(m, aK, 8977267, 110)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15841(m, b, 8977267, 111)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn13347(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto e
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	base.MemoryCopy(m, L, av, n)
	goto o
j:
	Fn13960(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto e
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aw == 256 {
		goto t
	}
	X = 1
u:
	if X+o == n {
		goto q
	}
	goto j
t:
	X = 3
	goto u
r:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15841(m, aC, 8977267, 109)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15841(m, aE, 8977267, 110)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn15841(m, b, 8977267, 111)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c
	i = c
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	if P == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = c
	i = c
	goto c
x:
	q = p
	ad = ac
y:
	if ad == 0 {
		goto z
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		goto v
	}
	f = *(*int64)(unsafe.Add(a, uint32(r)))
	A = 56
	B = 65280
	C = 40
	D = 16711680
	E = 24
	F = 4278190080
	G = 8
	ai = f<<(uint(A)%64) | f&B<<(uint(C)%64) | (f&D<<(uint(E)%64) | f&F<<(uint(G)%64)) | (int64(uint64(f)>>(uint(G)%64))&F | int64(uint64(f)>>(uint(E)%64))&D | (int64(uint64(f)>>(uint(C)%64))&B | int64(uint64(f)>>(uint(A)%64))))
	g = *(*int64)(unsafe.Add(a, uint32(c)))
	aj = g<<(uint(A)%64) | g&B<<(uint(C)%64) | (g&D<<(uint(E)%64) | g&F<<(uint(G)%64)) | (int64(uint64(g)>>(uint(G)%64))&F | int64(uint64(g)>>(uint(E)%64))&D | (int64(uint64(g)>>(uint(C)%64))&B | int64(uint64(g)>>(uint(A)%64))))
	ae = base.B2i32(uint64(aj) < uint64(ai)) - base.B2i32(uint64(ai) < uint64(aj))
	if ae <= 0 {
		q = r
		ad = ae
		goto y
	}
	P = q
	af = r
	goto k
s:
	d = *(*int64)(unsafe.Add(a, uint32(p)))
	t = 56
	u = 65280
	v = 40
	w = 16711680
	x = 24
	y = 4278190080
	z = 8
	ag = d<<(uint(t)%64) | d&u<<(uint(v)%64) | (d&w<<(uint(x)%64) | d&y<<(uint(z)%64)) | (int64(uint64(d)>>(uint(z)%64))&y | int64(uint64(d)>>(uint(x)%64))&w | (int64(uint64(d)>>(uint(v)%64))&u | int64(uint64(d)>>(uint(t)%64))))
	e = *(*int64)(unsafe.Add(a, uint32(c)))
	ah = e<<(uint(t)%64) | e&u<<(uint(v)%64) | (e&w<<(uint(x)%64) | e&y<<(uint(z)%64)) | (int64(uint64(e)>>(uint(z)%64))&y | int64(uint64(e)>>(uint(x)%64))&w | (int64(uint64(e)>>(uint(v)%64))&u | int64(uint64(e)>>(uint(t)%64))))
	ac = base.B2i32(uint64(ah) < uint64(ag)) - base.B2i32(uint64(ag) < uint64(ah))
	if ac <= 0 {
		goto x
	}
	P = 0
	af = p
	goto k
z:
	i = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	i = c
	goto c
}
func Fn14008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, c, x, e, y, z, A, B, f, C, D, E, F, G, H int32
	var I, g, J, K, h, L, N, i, O, P, j, k, Q, l, n, o int32
	var p, R, S, q, T, r, s, U, V, W, X, Y, Z, aa, ab, t int32
	var ac, u, ad, ae, af, ag, ah, ai, aj, ak, b, d, al int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto g
	}
	c = 2
	x = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch x - 1 {
	case 0:
		goto d
	default:
		b = c
	case 20:
		goto h
	case 22:
		goto i
	case 23:
		goto j
	case 36:
		goto k
	case 38:
		goto l
	case 49:
		goto m
	}
a:
	d = b
c:
	al = m.G0
	m.G0 = al + 32
	return d
g:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+116))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+40)))
	if ak&8 == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	d = 2
	goto c
d:
	u = 1
	ad = Fn13989(m, l0, u, u)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	b = ad
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if base.B2i32(r&2048 == 0)&base.B2i32(s != 9) != 0 {
		b = c
		goto a
	}
	if r&8192 == 0 {
		goto d
	}
	if s == 12 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+2232))
	if U != 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 12
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+116))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l0, 161)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto o
	}
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn14960(m, 8977723, 977, 8719880)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	t = 0
	Fn13931(m, l0, 80, 786691, t, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	d = 0
	goto c
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)+116))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+40)))
	if Q&8 != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if l < 772 {
		goto f
	}
	if l != 65536 {
		b = c
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	p = *(*int32)(unsafe.Add(a, uint32(o)+716))
	if p == 0 {
		goto p
	}
	if n == p {
		goto e
	}
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn14960(m, 8977723, 946, 8719880)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	q = 0
	Fn13931(m, l0, 80, 786691, q, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	d = 0
	goto c
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(g)+116))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+40)))
	if K&8 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	d = 2
	goto c
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+116))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+40)))
	if I&8 == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 1
	d = 2
	goto c
i:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+116))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+40)))
	if E&8 == f {
		b = c
		goto a
	}
	Fn13322(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	d = 2
	goto c
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+116))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+40)))
	if A&8 == e {
		b = c
		goto a
	}
	Fn13322(m, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		d = 2
		goto c
	}
b:
	return 0
q:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h < 772 {
		b = c
		goto a
	}
	if h == 65536 {
		b = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[113])))
	if L != 0 {
		b = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2136))
	if N != 0 {
		b = c
		goto a
	}
	i = 0
	O = Fn13989(m, l0, i, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	d = O
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(o)+716)) = n
	goto e
o:
	d = 3
	goto c
n:
	d = 0
	goto c
}
func Fn14045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, d, x, y, z, f, A, n, o, B, C, g, p, q, D int32
	var E, r, h, F, i, G, b, j, s, H, I, t, J, K, k, L int32
	var N, O, P, Q, R, S, T, u, U, V, W, v, X, Y, Z, aa int32
	var ab, ac, l, ad, e int32
	w = m.G0
	c = w - 32
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	if l2 <= 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto c
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(l2+d-1))))
	if 0 <= x {
		goto g
	}
c:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8976585, 260, 9029077)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 13, 216, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = f
b:
	m.G0 = c + 32
	return e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	o = Fn16077(m, c+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o == 0 {
		goto h
	}
	v = Fn16067(m, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l0 != 0 {
		goto i
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa + l2
	e = v
	goto b
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8976585, 290, 9029077)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 13, 216, l, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = l
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C == 128 {
		goto e
	}
	if l2 != 1 {
		goto k
	}
l:
	if l0 == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if F&1 != 0 {
		b = h
		goto m
	}
f:
	i = Fn15839(m, 24, 8976585, 352)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 1
	b = i
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if j != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn15841(m, j, 8976585, 309)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = Fn15838(m, l2, 8976585, 310)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K | 8
	k = t
q:
	if l2 != 0 {
		goto r
	}
s:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if L&4 != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l0 != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2 + s
	e = b
	goto b
k:
	g = d
	p = l2 - 1
x:
	q = g + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if D == 128 {
		goto y
	}
z:
	r = p - 1
	if r != 0 {
		g = q
		p = r
		goto x
	}
	goto l
y:
	E = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= E {
		goto e
	}
	goto z
d:
	e = 0
	goto b
p:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8976585, 335, 9029077)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 13, l2, u, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l0 != 0 {
		goto A
	}
B:
	Fn14046(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l2 <= H {
		k = j
		goto q
	}
	goto o
r:
	base.MemoryCopy(m, k, s, l2)
	goto s
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, N, 8976585, 318)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, P, 8976585, 319)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R & -5
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto w
A:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V == b {
		goto d
	}
	goto B
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn14046(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	goto j
}
func Fn14497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, j, A, B, C, q, D, f, E, F, b, k, G, H, I, r int32
	var J, c, K, d, L, l, N, O, g, P, Q, R, h, S, T, s int32
	var U, V, W, X, Y, Z, t, aa, n, o, ab, ac, ad, ae, af, e int32
	var ag, ah, u, ai, aj, ak, v, al, am, p, w, an, ao, ap, aq, ar int32
	var x, y, z, as, at, au, av, aw, ax int32
	_, _, _, _, _, _, _ = ab, ad, al, ao, as, au, aw
	i = 0
	j = Fn14229(m, 23371868)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	f = Fn14252(m, j, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l3&4096 != 0 {
		goto g
	}
	aq = Fn14482(m, l4, f, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = aq
h:
	y = x
i:
	z = 0
	as = Fn14237(m, f, 11, z, z)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn14253(m, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn14230(m, j)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		return y
	}
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8985010, 112, 9201279)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 13, 524320, q, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
g:
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if k != 0 {
		goto j
	}
k:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8983920, 67, 9100081)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 13, 202, r, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = i
e:
	m.G0 = b + 16
	if e == 0 {
		goto l
	}
	aj = Fn14496(m, l2, e, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = 0
	al = Fn14237(m, e, 11, v, v)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	p = e
m:
	w = Fn14253(m, p)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn14230(m, p)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if w != f {
		p = w
		goto m
	}
	x = aj
	goto h
n:
	c = Fn15839(m, 24, 8983920, 70)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = Fn14229(m, 23348572)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	l = Fn14252(m, d, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	O = m.G0
	g = O - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 9532
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 9531
	P = Fn14237(m, d, 149, 0, g+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.G0 = g + 16
	if P <= 0 {
		goto c
	}
	R = m.G0
	h = R - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 9534
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 9533
	S = Fn14237(m, d, 151, 0, h+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = h + 16
	if S <= 0 {
		goto c
	}
	s = 0
	U = Fn14237(m, d, 153, s, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	W = *(*int32)(unsafe.Add(a, uint32(k)+16))
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, 10, b+12, l4, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		n = d
		o = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	e = t
	goto e
j:
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if G != 0 {
		goto n
	}
	goto k
d:
	ab = Fn14253(m, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn14230(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15841(m, o, 8983920, 125)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = i
	goto e
b:
	n = i
	o = c
	goto d
c:
	n = d
	o = c
	goto d
l:
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14960(m, 8985010, 79, 8700093)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 13, 524295, u, u)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = 0
	goto i
}
func Fn14554(m *base.Module, l0 int32) {
	a := m.M
	var p, S, T, r, s, t, U, V, W, X, Y, Z, aa, u, ab, v int32
	var ac, d, ad, ae, af, w, f, k, ag, ah, ai, g, x, aj, y, z int32
	var c, ak, A, al, B, C, am, an, D, ao, ap, aq, ar, as, e, at int32
	var E, h, l, au, av, aw, b, ax, ay, az, aA, aB, aC, F, aD, G int32
	var aE, aF, aG, aH, aI, aJ, H, aK, I, aL, J, aM, aN, aO, K, n int32
	var L, aP, N, i, q, o, aQ, aR, aS, j, aT, aU, aV, aW, O, P int32
	var aX, Q, aY, aZ, R, a0 int32
	_, _, _, _ = U, ad, aE, aV
	p = 0
	if l0 != 0 {
		goto i
	}
	r = p
	s = 0
j:
	if l0 != 0 {
		goto k
	}
	t = 0
l:
	U = Fn14963(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = Fn16077(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 22 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		d = p
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)+20))
	d = ac
f:
	ad = Fn14964(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	w = af
o:
	if 0 < w {
		goto p
	}
q:
	z = 0
	if l0 != 0 {
		goto r
	}
	c = z
s:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = Fn16077(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if A == 1059 {
		goto t
	}
	B = 0
u:
	if A == 23 {
		goto v
	}
	C = B
w:
	switch C - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	Fn14959(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14960(m, 8974657, 57, 8808534)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 46, 107, D, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = z
g:
	if e == 0 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	E = at
A:
	if 0 < E {
		goto B
	}
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = Fn16077(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	switch J - 22 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	if J != 1059 {
		goto F
	}
E:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if K == 0 {
		goto h
	}
	n = K
G:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if L == 0 {
		goto H
	}
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aP
I:
	if N <= 0 {
		goto h
	}
	i = 0
J:
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 0
	if q == o {
		j = o
		goto c
	}
	if i < 0 {
		j = o
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aQ <= i {
		j = o
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+i<<2)))
	j = aS
c:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if aT == 0 {
		goto K
	}
L:
	O = i + 1
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if P == 0 {
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aX
N:
	if O < Q {
		i = O
		goto J
	}
h:
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = S
	s = T
	goto j
k:
	t = l0 + 8
	goto l
a:
	return
m:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8985513, 30, 8921459)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 46, 108, u, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = p
	goto f
n:
	w = -1
	goto o
p:
	f = 0
O:
	k = 0
	if d == k {
		g = k
		goto d
	}
	if f < 0 {
		g = k
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag <= f {
		g = k
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+f<<2)))
	g = ai
d:
	if g != 0 {
		goto P
	}
Q:
	x = f + 1
	if d == 0 {
		goto R
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	y = aj
S:
	if x < y {
		f = x
		goto O
	}
	goto q
P:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = t
	goto Q
R:
	y = -1
	goto S
r:
	c = l0 + 8
	goto s
y:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	e = as
	goto g
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	e = aq
	goto g
t:
	B = 2
	goto u
v:
	C = 1
	goto w
z:
	E = -1
	goto A
B:
	h = 0
T:
	l = 0
	if e == l {
		b = l
		goto e
	}
	if h < 0 {
		b = l
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if au <= h {
		b = l
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av+h<<2)))
	b = aw
e:
	if b == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch ax {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	default:
	case 5:
		goto Y
	}
b:
	H = h + 1
	if e == 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	I = aK
aa:
	if H < I {
		h = H
		goto T
	}
	goto C
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ)+44)) = c
	goto b
X:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = c
	goto b
W:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aG)+24)) = c
	goto b
U:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = c
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if c == 0 {
		goto ab
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	F = aC
ac:
	if c == 0 {
		goto ad
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = aD
ae:
	aE = Fn17030(m, aB, F, G)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
V:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ay)+28)) = c
	goto b
ab:
	F = 0
	goto ac
ad:
	G = 0
	goto ae
Z:
	I = -1
	goto aa
F:
	Fn14959(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn14960(m, 8986778, 507, 8552413)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	R = 0
	Fn14961(m, 46, 152, R, R)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	return
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = aN + 12
	goto G
H:
	N = -1
	goto I
K:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aV = Fn17030(m, aU, s, r)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto L
M:
	Q = -1
	goto N
}
func Fn14706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, af, cq, b, aL, cr int32
	var n, cs, o, ct, h, cu, i, cv, g, cw, p, cx, j, cy, C, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, ag, cS, e, aM, aN, D, E, cT, cU, s, t, k, ah, aO int32
	var ai, aP, w, x, aQ, aR, aj, aS, aT, ak, aU, aV, aW, aX, aY, F int32
	var cV, aZ, al, a0, am, a1, an, a2, a3, a4, a5, a6, G, a7, cW, H int32
	var a8, a9, ao, ap, I, ba, bb, cX, J, bc, bd, cY, K, be, bf, bg int32
	var bh, y, bi, cZ, L, bj, aq, ar, N, bk, bl, c0, O, bm, bn, c1 int32
	var P, bo, bp, bq, q, br, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, as, dl, f, bs, bt, Q, R int32
	var dm, dn, u, v, l, at, bu, au, bv, z, A, bw, bx, av, by, bz int32
	var aw, bA, bB, bC, bD, bE, S, do, bF, ax, bG, ay, bH, az, bI, bJ int32
	var bK, bL, bM, T, bN, dp, U, bO, bP, aA, aB, V, bQ, bR, dq, W int32
	var bS, bT, dr, X, bU, bV, bW, bX, B, bY, ds, Y, bZ, aC, aD, Z int32
	var b0, b1, dt, aa, b2, b3, du, ab, b4, b5, b6, r, b7, dv, dw, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, d, b8, dZ, b9, aE int32
	var d0, ac, ca, ad, aF, aG, cb, cc, d1, d2, aH, aI, aJ, cd, d3, d4 int32
	var aK, d5, d6, ce, cf, d7, ae, d8 int32
	c = 0
	cg = m.G0
	m.G0 = cg - 32
	ch = m.G0
	if ch < c {
		goto m
	}
	ci = Fn14808(m, l0, l2)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto n
	}
	cm = Fn14808(m, l0, l3)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto o
	}
	if l4 != 0 {
		b = l4
		aL = c
		goto f
	}
	af = Fn14313(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if af != 0 {
		b = af
		aL = af
		goto f
	}
	ae = 0
e:
	d8 = m.G0
	m.G0 = d8 + 32
	return ae
m:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
n:
	ck = Fn14791(m, l1, l3)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ae = base.B2i32(ck != 0)
	goto e
o:
	co = Fn14791(m, l1, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ae = base.B2i32(co != 0)
	goto e
f:
	Fn14317(m, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	n = Fn14319(m, b)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	o = Fn14319(m, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	h = Fn14319(m, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	i = Fn14319(m, b)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	g = Fn14319(m, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	p = Fn14319(m, b)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	j = Fn14319(m, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	C = Fn14319(m, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if C == 0 {
		d = c
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if cA != 0 {
		goto p
	}
	cH = Fn14807(m, l0, l2, n, o, b)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		d = c
		goto b
	}
q:
	cJ = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if cJ != 0 {
		goto r
	}
	cQ = Fn14807(m, l0, l3, h, i, b)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		d = c
		goto b
	}
s:
	ag = 0
	cS = m.G0
	e = cS - 16
	if h != 0 {
		goto t
	}
	aM = ag
u:
	if aM == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if cT&4 == 0 {
		goto w
	}
x:
	s = *(*int32)(unsafe.Add(a, uint32(n)+4))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if s < t {
		goto y
	}
	k = t
z:
	if k <= 0 {
		G = ag
		goto A
	}
	ah = E
	aO = ag
	ai = D
	aP = k
B:
	w = *(*int32)(unsafe.Add(a, uint32(ah)))
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	aQ = w ^ x
	aR = 31
	aj = (w - x ^ x | aQ ^ w) >> (uint(aR) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	aS = -1
	aT = aj ^ aS
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	ak = (x ^ (w ^ (x - w) | aQ)) >> (uint(aR) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	aU = ak ^ aS
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU
	aV = 1
	aW = aU&(aj|aO&aT) | ak&aV
	aX = 4
	aY = aP - aV
	if aY != 0 {
		ah = ah + aX
		aO = aW
		ai = ai + aX
		aP = aY
		goto B
	}
	G = aW
A:
	if s <= t {
		y = G
		goto g
	}
	a7 = s - k
	if a7&1 != 0 {
		goto C
	}
	ao = G
	ap = k
D:
	if a7 == 1 {
		y = ao
		goto g
	}
	I = E + ap<<2
	ba = s - ap
	bb = ao
E:
	cX = *(*int32)(unsafe.Add(a, uint32(I)))
	if cX != 0 {
		goto F
	}
	J = -1
G:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	bc = -1
	bd = J ^ bc
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bd
	cY = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if cY != 0 {
		goto H
	}
	K = bc
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	be = K ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = be
	bf = 1
	bg = be&bf | K&(bd&bf|bb&J)
	bh = ba - 2
	if bh != 0 {
		I = I + 8
		ba = bh
		bb = bg
		goto E
	}
	y = bg
g:
	if t <= s {
		q = y
		goto c
	}
	bi = t - k
	if bi&1 != 0 {
		goto J
	}
	aq = y
	ar = k
K:
	if bi == 1 {
		q = aq
		goto c
	}
	N = D + ar<<2
	bk = t - ar
	bl = aq
L:
	c0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if c0 != 0 {
		goto M
	}
	O = -1
N:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	bm = -1
	bn = O ^ bm
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bn
	c1 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if c1 != 0 {
		goto O
	}
	P = bm
P:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	bo = P ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bo
	bp = bo | P&(bn|bl&O)
	bq = bk - 2
	if bq != 0 {
		N = N + 8
		bk = bq
		bl = bp
		goto L
	}
	q = bp
c:
	br = q
Q:
	if br != 0 {
		goto R
	}
	as = 0
	dl = m.G0
	f = dl - 16
	if i != 0 {
		goto S
	}
	bs = as
T:
	if bs == 0 {
		goto U
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if dm&4 == 0 {
		goto V
	}
W:
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if u < v {
		goto X
	}
	l = v
Y:
	if l <= 0 {
		T = as
		goto Z
	}
	at = R
	bu = as
	au = Q
	bv = l
aa:
	z = *(*int32)(unsafe.Add(a, uint32(at)))
	A = *(*int32)(unsafe.Add(a, uint32(au)))
	bw = z ^ A
	bx = 31
	av = (z - A ^ A | bw ^ z) >> (uint(bx) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av
	by = -1
	bz = av ^ by
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bz
	aw = (A ^ (z ^ (A - z) | bw)) >> (uint(bx) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aw
	bA = aw ^ by
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bA
	bB = 1
	bC = bA&(av|bu&bz) | aw&bB
	bD = 4
	bE = bv - bB
	if bE != 0 {
		at = at + bD
		bu = bC
		au = au + bD
		bv = bE
		goto aa
	}
	T = bC
Z:
	if u <= v {
		B = T
		goto h
	}
	bN = u - l
	if bN&1 != 0 {
		goto ab
	}
	aA = T
	aB = l
ac:
	if bN == 1 {
		B = aA
		goto h
	}
	V = R + aB<<2
	bQ = u - aB
	bR = aA
ad:
	dq = *(*int32)(unsafe.Add(a, uint32(V)))
	if dq != 0 {
		goto ae
	}
	W = -1
af:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	bS = -1
	bT = W ^ bS
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bT
	dr = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if dr != 0 {
		goto ag
	}
	X = bS
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	bU = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bU
	bV = 1
	bW = bU&bV | X&(bT&bV|bR&W)
	bX = bQ - 2
	if bX != 0 {
		V = V + 8
		bQ = bX
		bR = bW
		goto ad
	}
	B = bW
h:
	if v <= u {
		r = B
		goto d
	}
	bY = v - l
	if bY&1 != 0 {
		goto ai
	}
	aC = B
	aD = l
aj:
	if bY == 1 {
		r = aC
		goto d
	}
	Z = Q + aD<<2
	b0 = v - aD
	b1 = aC
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dt != 0 {
		goto al
	}
	aa = -1
am:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	b2 = -1
	b3 = aa ^ b2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b3
	du = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if du != 0 {
		goto an
	}
	ab = b2
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ab
	b4 = ab ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b4
	b5 = b4 | ab&(b3|b1&aa)
	b6 = b0 - 2
	if b6 != 0 {
		Z = Z + 8
		b0 = b6
		b1 = b5
		goto ak
	}
	r = b5
d:
	b7 = r
ap:
	if b7 == 0 {
		goto aq
	}
ar:
	dw = Fn14804(m, l0, l1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	d = base.B2i32(dw != 0)
b:
	if b != 0 {
		goto as
	}
i:
	Fn14316(m, aL)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ae = d
	goto e
p:
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cC = Fn14344(m, n, cB)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		d = c
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cF = Fn14344(m, o, cE)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		goto q
	}
	d = c
	goto b
r:
	cK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cL = Fn14344(m, h, cK)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		d = c
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cO = Fn14344(m, i, cN)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto s
	}
	d = c
	goto b
j:
	dN = Fn14684(m, p, h, g)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		d = c
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+128))
	dR = m.T0[dQ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, p, p, j, b)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		d = c
		goto b
	}
	dT = Fn14684(m, p, p, g)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT == 0 {
		d = c
		goto b
	}
	dV = Fn14684(m, p, p, i)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		d = c
		goto b
	}
	dX = Fn14805(m, l0, l1, g, p, b)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	d = base.B2i32(dX != 0)
	goto b
t:
	aM = n
	goto u
v:
	aN = 0
	br = base.B2i32(h == aN) - base.B2i32(n == aN)
	goto Q
at:
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aZ = F - cV
	if aZ != 0 {
		q = aZ
		goto c
	}
	al = 0
	if F <= al {
		q = al
		goto c
	}
	a0 = F<<2 - 4
	am = a0 + D
	a1 = F + 1
	an = E + a0
au:
	a2 = *(*int32)(unsafe.Add(a, uint32(an)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a2 == a3 {
		goto av
	}
	if uint32(a3) < uint32(a2) {
		goto aw
	}
	a6 = -1
ax:
	q = a6
	goto c
w:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if cU&4 == 0 {
		goto at
	}
	goto x
y:
	k = s
	goto z
av:
	a4 = 4
	a5 = a1 - 1
	if 2 <= a5 {
		am = am - a4
		a1 = a5
		an = an - a4
		goto au
	}
	q = al
	goto c
aw:
	a6 = 1
	goto ax
C:
	cW = *(*int32)(unsafe.Add(a, uint32(E+k<<2)))
	if cW != 0 {
		goto ay
	}
	H = -1
az:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	a8 = H ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a8
	a9 = 1
	ao = a8&a9 | H&G
	ap = k + a9
	goto D
ay:
	H = 0
	goto az
F:
	J = 0
	goto G
H:
	K = 0
	goto I
J:
	cZ = *(*int32)(unsafe.Add(a, uint32(D+k<<2)))
	if cZ != 0 {
		goto aA
	}
	L = -1
aB:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	bj = L ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bj
	aq = bj | L&y
	ar = k + 1
	goto K
aA:
	L = 0
	goto aB
M:
	O = 0
	goto N
O:
	P = 0
	goto P
R:
	c2 = Fn14684(m, C, n, h)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		d = c
		goto b
	}
	c4 = Fn14684(m, j, o, i)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		d = c
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+136))
	c8 = m.T0[c7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, j, j, C, b)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 0 {
		d = c
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+132))
	dc = m.T0[db].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, j, b)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc == 0 {
		d = c
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	df = Fn14684(m, g, g, de)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		d = c
		goto b
	}
	dh = Fn14684(m, g, g, j)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		d = c
		goto b
	}
	dj = Fn14684(m, g, g, C)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj != 0 {
		goto j
	}
	d = c
	goto b
aC:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+136))
	dA = m.T0[dz].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, j, i, h, b)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA == 0 {
		d = c
		goto b
	}
	dC = Fn14684(m, j, j, h)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC == 0 {
		d = c
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+132))
	dG = m.T0[dF].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, j, b)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG == 0 {
		d = c
		goto b
	}
	dI = Fn14684(m, g, g, j)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		d = c
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dL = Fn14684(m, g, g, dK)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		d = c
		goto b
	}
	goto j
S:
	bs = o
	goto T
U:
	bt = 0
	b7 = base.B2i32(i == bt) - base.B2i32(o == bt)
	goto ap
aD:
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	do = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bF = S - do
	if bF != 0 {
		r = bF
		goto d
	}
	ax = 0
	if S <= ax {
		r = ax
		goto d
	}
	bG = S<<2 - 4
	ay = bG + Q
	bH = S + 1
	az = R + bG
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(az)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bI == bJ {
		goto aF
	}
	if uint32(bJ) < uint32(bI) {
		goto aG
	}
	bM = -1
aH:
	r = bM
	goto d
V:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if dn&4 == 0 {
		goto aD
	}
	goto W
X:
	l = u
	goto Y
aF:
	bK = 4
	bL = bH - 1
	if 2 <= bL {
		ay = ay - bK
		bH = bL
		az = az - bK
		goto aE
	}
	r = ax
	goto d
aG:
	bM = 1
	goto aH
ab:
	dp = *(*int32)(unsafe.Add(a, uint32(R+l<<2)))
	if dp != 0 {
		goto aI
	}
	U = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	bO = U ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bO
	bP = 1
	aA = bO&bP | U&T
	aB = l + bP
	goto ac
aI:
	U = 0
	goto aJ
ae:
	W = 0
	goto af
ag:
	X = 0
	goto ah
ai:
	ds = *(*int32)(unsafe.Add(a, uint32(Q+l<<2)))
	if ds != 0 {
		goto aK
	}
	Y = -1
aL:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	bZ = Y ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bZ
	aC = bZ | Y&B
	aD = l + 1
	goto aj
aK:
	Y = 0
	goto aL
al:
	aa = 0
	goto am
an:
	ab = 0
	goto ao
aq:
	dv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(dv == 0) == 0 {
		goto aC
	}
	goto ar
as:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b8 != 0 {
		goto aM
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b9 = dZ - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b9
	aE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(d0+b9<<2)))
	if uint32(aE) <= uint32(ac) {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = aE - ac
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ca - ad
	aF = 1
	aG = (ca - aF) & 15
	if ad&aF == 0 {
		aH = ad
		aI = aG
		goto l
	}
	cb = 1
	cc = ad - cb
	if aG != 0 {
		aH = cc
		aI = aG - cb
		goto l
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2
	aH = cc
	aI = 15
l:
	if aE == ac+aF {
		goto k
	}
	aJ = aI
	cd = aH
aN:
	if aJ == 0 {
		goto aO
	}
	aK = aJ - 1
aP:
	if aK != 0 {
		goto aQ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6
	ce = 15
aR:
	cf = cd - 2
	if cf != 0 {
		aJ = ce
		cd = cf
		goto aN
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	goto i
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 - 1
	goto i
aO:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d4
	aK = 15
	goto aP
aQ:
	ce = aK - 1
	goto aR
}
func Fn14731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, F, g, G, c, H, q, r, I, b, l, J, K, L, h, N int32
	var O, P, n, s, Q, R, S, o, T, U, t, u, v, V, W, w int32
	var X, x, Y, Z, y, k, z, aa, ab, ac, ad, ae, af, ag, A, ah int32
	var B, C, ai, aj, ak, al, am, an, ao, D, ap, aq, ar, as, at, au int32
	var d, e, f, av, aw, E, ax, i, ay, az, aA, p int32
	j = 0
	F = m.G0
	g = F - 16
	m.G0 = g
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	c = Fn14112(m, j, g+12, l2, 23369948)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		p = j
		goto e
	}
	if l0 != 0 {
		goto j
	}
k:
	r = Fn14756(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r != 0 {
		b = r
		goto f
	}
	d = 0
	e = 524304
	f = 940
b:
	Fn14959(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14960(m, 8988728, f, 8410979)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 16, e, E, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = d
c:
	if l0 != 0 {
		goto l
	}
g:
	Fn14757(m, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
m:
	Fn14126(m, c, 23369948)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	p = 0
e:
	m.G0 = g + 16
	return p
a:
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != 0 {
		goto n
	}
	if l == 0 {
		goto h
	}
	n = l
i:
	s = 0
	Q = Fn14664(m, n, s, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+8))
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		k = j
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		k = j
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+160))
	if v == 0 {
		goto q
	}
	x = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, b, T, U)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if x != 1 {
		k = x
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z + y
	k = y
d:
	z = k
r:
	if z == 0 {
		i = b
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ab == 1172 {
		goto s
	}
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14788(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = Fn14790(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	B = 524304
	if A == 0 {
		d = b
		e = B
		f = 985
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	D = *(*int32)(unsafe.Add(a, uint32(ao)+176))
	if D == 0 {
		i = b
		goto c
	}
	ap = m.T0[D].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		i = b
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar | 2
v:
	if l0 != 0 {
		goto w
	}
x:
	Fn14126(m, c, 23369948)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au + 1
	p = b
	goto e
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		b = q
		goto f
	}
	goto k
h:
	d = b
	e = 524304
	f = 955
	goto b
n:
	Fn14786(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = Fn14729(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if h == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 1 {
		n = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	n = h
	goto i
o:
	d = b
	e = 129
	f = 961
	goto b
p:
	d = b
	e = 125
	f = 975
	goto b
q:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8972899, 959, 8426702)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 16, 786689, w, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = 0
	goto r
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac | 4
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad + 1
	goto t
u:
	ai = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = Fn14778(m, b, ai, ak, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto v
	}
	d = b
	e = B
	f = 996
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto x
l:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ay == i {
		goto m
	}
	goto g
	goto g
}
func Fn15046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, U, A, B, C, f, l, V, W, D, q, e, h, r, s, E int32
	var F, G, H, X, Y, n, Z, aa, t, u, ab, ac, ad, I, i, j int32
	var J, K, L, ae, b, k, g, N, O, af, ag, v, ah, w, x, ai int32
	var aj, ak, P, Q, R, S, al, am, an, o, ao, y, z, ap, aq, ar int32
	var T, c, d, as int32
	p = 0
	if l0 == p {
		f = 23375088
		l = 23374832
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		A = U & 2
		if A != 0 {
			B = 23374576
		} else {
			B = 23375088
		}
		if A != 0 {
			C = 23374320
		} else {
			C = 23374832
		}
		f = B
		l = C
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	W = base.I32_div_s(V, int32(4))
	D = 3
	q = W * D
	if l3 < D {
		b = l1
		k = 0
		g = p
		N = 2
	} else {
		e = l1
		h = 0
		r = p
		for {
			s = l2 + h
			E = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
			F = 2
			G = int32(*(*uint8)(unsafe.Add(a, uint32(s+F))))
			H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
			X = int32(*(*uint8)(unsafe.Add(a, uint32(l+H))))
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(X)
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+G))))
			*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(Y)
			n = 4
			Z = int32(*(*uint8)(unsafe.Add(a, uint32(f+H<<(uint(n)%32)&48+int32(uint32(E)>>(uint(n)%32))))))
			*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(Z)
			aa = int32(*(*uint8)(unsafe.Add(a, uint32(f+E<<(uint(F)%32)&60+int32(uint32(G)>>6)))))
			*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aa)
			t = r + n
			u = e + n
			if l0 == 0 {
				i = u
				j = t
			} else {
				ab = base.I32_rem_s(h+(q+3), int32(48))
				if ab != 0 {
					i = u
					j = t
				} else {
					ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
					if ac&1 != 0 {
						i = u
						j = t
					} else {
						ad = 10
						*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(ad)
						I = 5
						i = e + I
						j = r + I
					}
				}
			}
			J = h + 3
			if h+5 < l3 {
				e = i
				h = J
				r = j
				continue
			}
			break
			break
		}
		K = 3
		L = l3 - K
		ae = base.I32_rem_u_s(L, K)
		b = i
		k = J
		g = j
		N = L - ae + 5
	}
	switch k ^ -1 + l3 {
	case 0:
		O = int32(*(*uint8)(unsafe.Add(a, uint32(l2+k))))
		af = 15677
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(af)
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(O+l))))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ag)
		v = 4
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(f+O<<(uint(v)%32)&48))))
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ah)
		w = g + v
		x = b + v
		if l0 == 0 {
			c = w
			d = x
		} else {
			ai = base.I32_rem_s(k+q+1, int32(48))
			if ai != 0 {
				c = w
				d = x
			} else {
				aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
				if aj&1 != 0 {
					c = w
					d = x
				} else {
					ak = 10
					*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ak)
					P = 5
					c = g + P
					d = b + P
				}
			}
		}
	case 1:
		Q = l2 + k
		R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
		S = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
		al = 61
		*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(al)
		am = int32(*(*uint8)(unsafe.Add(a, uint32(S+l))))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(am)
		an = int32(*(*uint8)(unsafe.Add(a, uint32(f+R<<2&60))))
		*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(an)
		o = 4
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+S<<(uint(o)%32)&48+int32(uint32(R)>>(uint(o)%32))))))
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ao)
		y = g + o
		z = b + o
		if l0 == 0 {
			c = y
			d = z
		} else {
			ap = base.I32_rem_s(N+q, int32(48))
			if ap != 0 {
				c = y
				d = z
			} else {
				aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
				if aq&1 != 0 {
					c = y
					d = z
				} else {
					ar = 10
					*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ar)
					T = 5
					c = g + T
					d = b + T
				}
			}
		}
	default:
		c = g
		d = b
	}
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(as)
	return c
}
func Fn15329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, dZ, n, r, b, t, q, c, d0, u, d1, v, d2, w, d3, x int32
	var d4, y, d5, z, d6, A, d7, B, d8, C, d9, D, ea, E, eb, F int32
	var ec, G, ed, H, ee, I, ef, J, eg, K, eh, L, ei, ej, N, ek int32
	var O, el, P, em, Q, en, R, eo, S, ep, T, eq, U, er, V, es int32
	var et, W, d, X, eu, Y, ev, Z, ew, aa, ex, ab, ey, ac, ez, ad int32
	var eA, ae, eB, af, eC, ag, eD, ah, eE, ai, eF, aj, eG, ak, eH, al int32
	var eI, am, eJ, an, eK, ao, eL, ap, eM, aq, eN, ar, eO, as, eP, at int32
	var eQ, au, eR, av, eS, aw, eT, ax, eU, ay, eV, az, eW, eX, aA, e int32
	var aB, eY, aC, eZ, aD, e0, aE, e1, aF, e2, aG, e3, aH, e4, aI, e5 int32
	var aJ, e6, aK, e7, aL, e8, aM, e9, aN, fa, aO, fb, aP, fc, aQ, fd int32
	var aR, fe, aS, ff, aT, fg, aU, fh, aV, fi, aW, fj, aX, fk, aY, fl int32
	var aZ, fm, a0, fn, a1, fo, a2, fp, a3, fq, fr, a4, f, a5, fs, a6 int32
	var ft, a7, fu, a8, fv, a9, fw, ba, fx, bb, fy, bc, fz, bd, fA, be int32
	var fB, bf, fC, bg, fD, bh, fE, bi, fF, bj, fG, bk, fH, bl, fI, bm int32
	var fJ, bn, fK, bo, fL, bp, fM, bq, fN, br, fO, bs, fP, bt, fQ, bu int32
	var fR, bv, fS, bw, fT, bx, fU, fV, by, g, bz, fW, bA, fX, bB, fY int32
	var bC, fZ, bD, f0, bE, f1, bF, f2, bG, f3, bH, f4, bI, f5, bJ, f6 int32
	var bK, f7, bL, f8, bM, f9, bN, ga, bO, gb, bP, gc, bQ, gd, bR, ge int32
	var bS, gf, bT, gg, bU, gh, bV, gi, bW, gj, bX, gk, bY, gl, bZ, gm int32
	var b0, gn, b1, gp, gq, b2, h, b3, gr, b4, gs, b5, gt, b6, gu, b7 int32
	var gv, b8, gw, b9, gx, ca, gy, cb, gz, cc, gA, cd, gB, ce, gC, cf int32
	var gD, cg, gE, ch, gF, ci, gG, cj, gH, ck, gI, cl, gJ, cm, gK, cn int32
	var gL, co, gM, cp, gN, cq, gO, cr, gP, cs, gQ, ct, gR, cu, gS, cv int32
	var gT, gU, cw, i, cx, gV, cy, gW, cz, gX, cA, gY, cB, gZ, cC, g0 int32
	var cD, g1, cE, g2, cF, g3, cG, g4, cH, g5, cI, g6, cJ, g7, cK, g8 int32
	var cL, g9, cM, ha, cN, hb, cO, hc, cP, hd, cQ, he, cR, hf, cS, hg int32
	var cT, hh, cU, hi, cV, hj, cW, hk, cX, hl, cY, hm, cZ, hn, ho, c0 int32
	var j, c1, hp, c2, hq, c3, hr, c4, hs, c5, ht, c6, hu, c7, hv, c8 int32
	var hw, c9, hx, da, hy, db, hz, dc, hA, dd, hB, de, hC, df, hD, dg int32
	var hE, dh, hF, di, hG, dj, hH, dk, hI, dl, hJ, dm, hK, dn, hL, do int32
	var hM, dp, hN, dq, hO, dr, hP, ds, hQ, dt, hR, hS, du, p, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, k, l, dv, h3, dw, h4, dx, h5 int32
	var dy, h6, dz, h7, dA, h8, dB, h9, dC, ia, dD, ib, dE, ic, dF, id int32
	var dG, ie, dH, ig, dI, ih, dJ, ii, dK, ij, dL, ik, dM, il, dN, im int32
	var dO, in, dP, io, dQ, ip, dR, iq, dS, ir, dT, is, dU, it, dV, iu int32
	var dW, iv, dX, iw, ix, dY int32
	var o, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	s = 0
	dZ = m.G0
	n = dZ - 128
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 4294967296
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = o
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = o
	b = l1 * 960
	t = 31
	q = l2 - l2&(l2>>(uint(t)%32))<<(uint(r)%32)
	c = s - int32(uint32((q^r)&255-r)>>(uint(t)%32))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c&(r^d0) ^ r
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (u^d1)&c ^ u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (v^d2)&c ^ v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (w^d3)&c ^ w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (x^d4)&c ^ x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (y^d5)&c ^ y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (z^d6)&c ^ z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (A^d7)&c ^ A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (B^d8)&c ^ B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (C^d9)&c ^ C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (D^ea)&c ^ D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (E^eb)&c ^ E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (F^ec)&c ^ F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (G^ed)&c ^ G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (H^ee)&c ^ H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (I^ef)&c ^ I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (J^eg)&c ^ J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (K^eh)&c ^ K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (L^ei)&c ^ L
	ej = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (s^ej)&c ^ s
	N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (N^ek)&c ^ N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	el = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (O^el)&c ^ O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	em = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (P^em)&c ^ P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	en = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (Q^en)&c ^ Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (R^eo)&c ^ R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (S^ep)&c ^ S
	T = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (T^eq)&c ^ T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	er = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (U^er)&c ^ U
	V = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	es = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (V^es)&c ^ V
	et = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (et^W)&c ^ W
	d = 0 - int32(uint32((q^2)&255-1)>>31)
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d&(X^eu) ^ X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (Y^ev)&d ^ Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (Z^ew)&d ^ Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (aa^ex)&d ^ aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (ab^ey)&d ^ ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (ac^ez)&d ^ ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (ad^eA)&d ^ ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (ae^eB)&d ^ ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (af^eC)&d ^ af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (ag^eD)&d ^ ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (ah^eE)&d ^ ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (ai^eF)&d ^ ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (aj^eG)&d ^ aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (ak^eH)&d ^ ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (al^eI)&d ^ al
	am = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (am^eJ)&d ^ am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (an^eK)&d ^ an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (ao^eL)&d ^ ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (ap^eM)&d ^ ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (aq^eN)&d ^ aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (ar^eO)&d ^ ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (as^eP)&d ^ as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (at^eQ)&d ^ at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (au^eR)&d ^ au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (av^eS)&d ^ av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (aw^eT)&d ^ aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (ax^eU)&d ^ ax
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (ay^eV)&d ^ ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (az^eW)&d ^ az
	eX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (eX^aA)&d ^ aA
	e = 0 - int32(uint32((q^3)&255-1)>>31)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e&(aB^eY) ^ aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (aC^eZ)&e ^ aC
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (aD^e0)&e ^ aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (aE^e1)&e ^ aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (aF^e2)&e ^ aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (aG^e3)&e ^ aG
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (aH^e4)&e ^ aH
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (aI^e5)&e ^ aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (aJ^e6)&e ^ aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (aK^e7)&e ^ aK
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (aL^e8)&e ^ aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (aM^e9)&e ^ aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (aN^fa)&e ^ aN
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (aO^fb)&e ^ aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (aP^fc)&e ^ aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (aQ^fd)&e ^ aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (aR^fe)&e ^ aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (aS^ff)&e ^ aS
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (aT^fg)&e ^ aT
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (aU^fh)&e ^ aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (aV^fi)&e ^ aV
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (aW^fj)&e ^ aW
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (aX^fk)&e ^ aX
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (aY^fl)&e ^ aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (aZ^fm)&e ^ aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (a0^fn)&e ^ a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (a1^fo)&e ^ a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (a2^fp)&e ^ a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (a3^fq)&e ^ a3
	fr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (fr^a4)&e ^ a4
	f = 0 - int32(uint32((q^4)&255-1)>>31)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f&(a5^fs) ^ a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (a6^ft)&f ^ a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (a7^fu)&f ^ a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (a8^fv)&f ^ a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (a9^fw)&f ^ a9
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (ba^fx)&f ^ ba
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (bb^fy)&f ^ bb
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (bc^fz)&f ^ bc
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (bd^fA)&f ^ bd
	be = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (be^fB)&f ^ be
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (bf^fC)&f ^ bf
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (bg^fD)&f ^ bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (bh^fE)&f ^ bh
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (bi^fF)&f ^ bi
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (bj^fG)&f ^ bj
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (bk^fH)&f ^ bk
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (bl^fI)&f ^ bl
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (bm^fJ)&f ^ bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (bn^fK)&f ^ bn
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (bo^fL)&f ^ bo
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (bp^fM)&f ^ bp
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (bq^fN)&f ^ bq
	br = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (br^fO)&f ^ br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (bs^fP)&f ^ bs
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (bt^fQ)&f ^ bt
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (bu^fR)&f ^ bu
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (bv^fS)&f ^ bv
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (bw^fT)&f ^ bw
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (bx^fU)&f ^ bx
	fV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (fV^by)&f ^ by
	g = 0 - int32(uint32((q^5)&255-1)>>31)
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g&(bz^fW) ^ bz
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (bA^fX)&g ^ bA
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (bB^fY)&g ^ bB
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (bC^fZ)&g ^ bC
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (bD^f0)&g ^ bD
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (bE^f1)&g ^ bE
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (bF^f2)&g ^ bF
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (bG^f3)&g ^ bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (bH^f4)&g ^ bH
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (bI^f5)&g ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (bJ^f6)&g ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (bK^f7)&g ^ bK
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (bL^f8)&g ^ bL
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (bM^f9)&g ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (bN^ga)&g ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (bO^gb)&g ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (bP^gc)&g ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (bQ^gd)&g ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (bR^ge)&g ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (bS^gf)&g ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (bT^gg)&g ^ bT
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (bU^gh)&g ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (bV^gi)&g ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (bW^gj)&g ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (bX^gk)&g ^ bX
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (bY^gl)&g ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (bZ^gm)&g ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (b0^gn)&g ^ b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (b1^gp)&g ^ b1
	gq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (gq^b2)&g ^ b2
	h = 0 - int32(uint32((q^6)&255-1)>>31)
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h&(b3^gr) ^ b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (b4^gs)&h ^ b4
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (b5^gt)&h ^ b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (b6^gu)&h ^ b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (b7^gv)&h ^ b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (b8^gw)&h ^ b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (b9^gx)&h ^ b9
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (ca^gy)&h ^ ca
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (cb^gz)&h ^ cb
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (cc^gA)&h ^ cc
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (cd^gB)&h ^ cd
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (ce^gC)&h ^ ce
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (cf^gD)&h ^ cf
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (cg^gE)&h ^ cg
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (ch^gF)&h ^ ch
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (ci^gG)&h ^ ci
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (cj^gH)&h ^ cj
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (ck^gI)&h ^ ck
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (cl^gJ)&h ^ cl
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (cm^gK)&h ^ cm
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (cn^gL)&h ^ cn
	co = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (co^gM)&h ^ co
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (cp^gN)&h ^ cp
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (cq^gO)&h ^ cq
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (cr^gP)&h ^ cr
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (cs^gQ)&h ^ cs
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (ct^gR)&h ^ ct
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (cu^gS)&h ^ cu
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (cv^gT)&h ^ cv
	gU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (gU^cw)&h ^ cw
	i = 0 - int32(uint32((q^7)&255-1)>>31)
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i&(cx^gV) ^ cx
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (cy^gW)&i ^ cy
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (cz^gX)&i ^ cz
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (cA^gY)&i ^ cA
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (cB^gZ)&i ^ cB
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (cC^g0)&i ^ cC
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (cD^g1)&i ^ cD
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (cE^g2)&i ^ cE
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (cF^g3)&i ^ cF
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (cG^g4)&i ^ cG
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (cH^g5)&i ^ cH
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (cI^g6)&i ^ cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (cJ^g7)&i ^ cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (cK^g8)&i ^ cK
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (cL^g9)&i ^ cL
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (cM^ha)&i ^ cM
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (cN^hb)&i ^ cN
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (cO^hc)&i ^ cO
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (cP^hd)&i ^ cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	he = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (cQ^he)&i ^ cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (cR^hf)&i ^ cR
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (cS^hg)&i ^ cS
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (cT^hh)&i ^ cT
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (cU^hi)&i ^ cU
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (cV^hj)&i ^ cV
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (cW^hk)&i ^ cW
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (cX^hl)&i ^ cX
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (cY^hm)&i ^ cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (cZ^hn)&i ^ cZ
	ho = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (ho^c0)&i ^ c0
	j = 0 - int32(uint32((q^8)&255-1)>>31)
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j&(c1^hp) ^ c1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (c2^hq)&j ^ c2
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (c3^hr)&j ^ c3
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (c4^hs)&j ^ c4
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (c5^ht)&j ^ c5
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (c6^hu)&j ^ c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (c7^hv)&j ^ c7
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (c8^hw)&j ^ c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (c9^hx)&j ^ c9
	da = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (da^hy)&j ^ da
	db = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (db^hz)&j ^ db
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (dc^hA)&j ^ dc
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (dd^hB)&j ^ dd
	de = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (de^hC)&j ^ de
	df = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (df^hD)&j ^ df
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	hE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (dg^hE)&j ^ dg
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (dh^hF)&j ^ dh
	di = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (di^hG)&j ^ di
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (dj^hH)&j ^ dj
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (dk^hI)&j ^ dk
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (dl^hJ)&j ^ dl
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (dm^hK)&j ^ dm
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (dn^hL)&j ^ dn
	do = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (do^hM)&j ^ do
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (dp^hN)&j ^ dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	hO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (dq^hO)&j ^ dq
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (dr^hP)&j ^ dr
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (ds^hQ)&j ^ ds
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (dt^hR)&j ^ dt
	hS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[353])))
	du = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (hS^du)&j ^ du
	iy = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+80)) = iH
	p = 0
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = p - hT
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(n)+92)) = p - hU
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = p - hV
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(n)+100)) = p - hW
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+104)) = p - hX
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = p - hY
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(n)+112)) = p - hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(n)+116)) = p - h0
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(n)+120)) = p - h1
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(n)+124)) = p - h2
	k = n + 8
	l = p - int32(uint32(l2&128)>>7)
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	h3 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l&(dv^h3) ^ dv
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (dw^h4)&l ^ dw
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (dx^h5)&l ^ dx
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (dy^h6)&l ^ dy
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (dz^h7)&l ^ dz
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (dA^h8)&l ^ dA
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (dB^h9)&l ^ dB
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ia = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (dC^ia)&l ^ dC
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ib = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (dD^ib)&l ^ dD
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ic = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (dE^ic)&l ^ dE
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	id = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (dF^id)&l ^ dF
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ie = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (dG^ie)&l ^ dG
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ig = *(*int32)(unsafe.Add(a, uint32(k)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (dH^ig)&l ^ dH
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ih = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (dI^ih)&l ^ dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ii = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (dJ^ii)&l ^ dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ij = *(*int32)(unsafe.Add(a, uint32(k)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (dK^ij)&l ^ dK
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ik = *(*int32)(unsafe.Add(a, uint32(k)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (dL^ik)&l ^ dL
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	il = *(*int32)(unsafe.Add(a, uint32(k)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (dM^il)&l ^ dM
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	im = *(*int32)(unsafe.Add(a, uint32(k)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (dN^im)&l ^ dN
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	in = *(*int32)(unsafe.Add(a, uint32(k)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (dO^in)&l ^ dO
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	io = *(*int32)(unsafe.Add(a, uint32(k)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (dP^io)&l ^ dP
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ip = *(*int32)(unsafe.Add(a, uint32(k)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (dQ^ip)&l ^ dQ
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iq = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (dR^iq)&l ^ dR
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ir = *(*int32)(unsafe.Add(a, uint32(k)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (dS^ir)&l ^ dS
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	is = *(*int32)(unsafe.Add(a, uint32(k)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (dT^is)&l ^ dT
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	it = *(*int32)(unsafe.Add(a, uint32(k)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (dU^it)&l ^ dU
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	iu = *(*int32)(unsafe.Add(a, uint32(k)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (dV^iu)&l ^ dV
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	iv = *(*int32)(unsafe.Add(a, uint32(k)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (dW^iv)&l ^ dW
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iw = *(*int32)(unsafe.Add(a, uint32(k)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (dX^iw)&l ^ dX
	ix = *(*int32)(unsafe.Add(a, uint32(k)+116))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (ix^dY)&l ^ dY
	m.G0 = n + 128
	return
}
func Fn15334(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, w, x, y, z, A, B, C, p, q, b, c, d, D, N int32
	var E, O, e, P, r, Q, F, n, s, R, f, G, S, t, T, U int32
	var g, V, W, H, X, h, I, Y, J, Z, aa, i, ab, ac, ad, j int32
	var ae, af, K, ag, k, ah, ai, aj, l, ak, L, al, am, o, an, ao int32
	var ap, aq int32
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = 19
	b = 25
	c = 26
	d = ((u+(v+(w+(x+(y+(z+(A+(B+(C+(p*q+16777216)>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32))>>(uint(b)%32))>>(uint(c)%32)+p)>>(uint(b)%32)*q + C
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	D = 16
	N = int32(uint32(d) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(N)
	E = 8
	O = int32(uint32(d) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(O)
	e = B + d>>(uint(c)%32)
	P = int32(uint32(e) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(P)
	r = 6
	Q = int32(uint32(e) >> (uint(r) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(Q)
	F = 24
	n = 3
	s = 2
	R = int32(uint32(d)>>(uint(F)%32))&n | e<<(uint(s)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(R)
	f = A + e>>(uint(b)%32)
	G = 13
	S = int32(uint32(f) >> (uint(G) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	t = 5
	T = int32(uint32(f) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(T)
	U = f<<(uint(n)%32) | int32(uint32(e&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(U)
	g = z + f>>(uint(c)%32)
	V = int32(uint32(g) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(V)
	W = int32(uint32(g) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(W)
	H = 21
	X = g<<(uint(t)%32) | int32(uint32(f&65011712)>>(uint(H)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(X)
	h = y + g>>(uint(b)%32)
	I = 18
	Y = int32(uint32(h) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(Y)
	J = 10
	Z = int32(uint32(h) >> (uint(J) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(Z)
	aa = int32(uint32(h) >> (uint(s) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(aa)
	i = x + h>>(uint(c)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(i)
	ab = h<<(uint(r)%32) | int32(uint32(g&33030144)>>(uint(q)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ab)
	ac = int32(uint32(i) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ac)
	ad = int32(uint32(i) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ad)
	j = w + i>>(uint(b)%32)
	ae = int32(uint32(j) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ae)
	af = int32(uint32(j) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(af)
	K = 1
	ag = int32(uint32(i)>>(uint(F)%32))&K | j<<(uint(K)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ag)
	k = v + j>>(uint(c)%32)
	ah = int32(uint32(k) >> (uint(G) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(ah)
	ai = int32(uint32(k) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(ai)
	aj = k<<(uint(n)%32) | int32(uint32(j&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aj)
	l = u + k>>(uint(b)%32)
	ak = int32(uint32(l) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ak)
	L = 4
	al = int32(uint32(l) >> (uint(L) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(al)
	am = l<<(uint(L)%32) | int32(uint32(k&31457280)>>(uint(H)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(am)
	o = p + l>>(uint(c)%32)
	an = int32(uint32(o) >> (uint(J) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(an)
	ao = int32(uint32(o) >> (uint(s) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(ao)
	ap = int32(uint32(o&33292288) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(ap)
	aq = o<<(uint(r)%32) | int32(uint32(l&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aq)
	return
}
func Fn15349(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var F, G, b, H, c, I, d, h, J, K, L, N, x, O, P, Q int64
	var R, y, S, T, U, V, z, W, X, Y, Z, A, aa, ab, ac, ad int64
	var B, ae, af, ag, ah, C, ai, aj, ak, al, D, e, f, i, j, k int64
	var g, l, n, o, p, q, r, s, t, u, v, w, E int64
	F = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	G = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	b = 32
	H = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	c = 40
	I = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	d = 48
	h = F | G<<(uint(b)%64) | H<<(uint(c)%64) | I<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	J = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+7)))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	x = J | K<<(uint(b)%64) | L<<(uint(c)%64) | N<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	O = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+14)))
	P = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	y = O | P<<(uint(b)%64) | Q<<(uint(c)%64) | R<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y
	S = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+21)))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	z = S | T<<(uint(b)%64) | U<<(uint(c)%64) | V<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	A = W | X<<(uint(b)%64) | Y<<(uint(c)%64) | Z<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = A
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+35)))
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+39)))
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	B = aa | ab<<(uint(b)%64) | ac<<(uint(c)%64) | ad<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = B
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+42)))
	af = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	C = ae | af<<(uint(b)%64) | ag<<(uint(c)%64) | ah<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = C
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+49)))
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	al = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	D = ai | (aj<<(uint(b)%64) | ak<<(uint(c)%64)) | al&255<<(uint(d)%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = D
	e = 72057594037927935
	f = 1
	i = base.I64_extend_i32_u(base.B2i32(uint64(h-e) < uint64(h))) - f
	j = i + x
	k = i + base.I64_extend_i32_u(base.B2i32(uint64(j) < uint64(i))) + base.I64_extend_i32_u(base.B2i32(uint64(j-e) < uint64(j))) - f
	g = 63
	l = k + y
	n = k>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(l) < uint64(k))) + base.I64_extend_i32_u(base.B2i32(uint64(l-e) < uint64(l))) - f
	o = n + z
	p = n>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(o) < uint64(n))) + base.I64_extend_i32_u(base.B2i32(uint64(o-e) < uint64(o))) - f
	q = p + A
	r = p>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(q) < uint64(p))) + base.I64_extend_i32_u(base.B2i32(uint64(q-72057594037927934) < uint64(q))) - f
	s = r + B
	t = r>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(r))) + base.I64_extend_i32_u(base.B2i32(uint64(s-e) < uint64(s))) - f
	u = t + C&e
	v = t>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(t))) + base.I64_extend_i32_u(base.B2i32(uint64(u-e) < uint64(u))) - f
	w = v + D
	if v>>(uint(g)%64)+base.I64_extend_i32_u(base.B2i32(uint64(w) < uint64(v)))+base.I64_extend_i32_u(base.B2i32(uint64(w-e) < uint64(w))) != f {
		E = -1
	} else {
		E = 0
	}
	return E
}
func Fn15495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var W, b, j, X, e, Y, u, n, v, Z, w, x, y, z, A, o int32
	var B, aa, C, D, E, F, g, G, ab, H, f, h, I, ac, J, ad int32
	var k, p, ae, c, af, K, L, N, ag, ah, ai, O, P, aj, ak, al int32
	var am, q, Q, an, ao, r, ap, i, aq, R, ar, as, at, au, av, aw int32
	var ax, ay, az, S, l, aA, aB, aC, aD, T, aE, d, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, s, aO, t, aP, U int32
	var aQ, aR, V, aS, aT int64
	W = m.G0
	b = W - 96
	m.G0 = b
	j = Fn15496(m, l0, 9128487, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if l10 != 0 {
		goto h
	}
i:
	if j != 0 {
		goto j
	}
	U = 0
k:
	m.G0 = b + 96
	return U
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l10))) = 0
	goto i
j:
	if l2 != 0 {
		goto l
	}
	f = b + 32
m:
	if l1 != 0 {
		goto n
	}
	k = f
o:
	p = b + 8
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(p))) = V
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ae
	aS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = aT
	c = Fn15486(m, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+64))
	if L == 0 {
		q = K
		goto c
	}
	N = 0
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = m.T0[L].(func(*base.Module, int32, int32) int32)(m, ag, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		d = N
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+64))
	if P == 0 {
		q = O
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.T0[P].(func(*base.Module, int32, int32) int32)(m, aj, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		d = N
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	q = am
c:
	Q = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if Q == 0 {
		goto q
	}
	i = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l4|l5 != 0 {
		goto r
	}
	R = l6
s:
	ar = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, aq, R, l5, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		d = i
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+36))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, l6, l7)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		d = i
		goto b
	}
	ay = Fn15492(m, c, l8, b+28, l9)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		d = i
		goto b
	}
	if l8 != 0 {
		T = l8
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = Fn15838(m, S, 8987335, 318)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if l == 0 {
		d = i
		goto b
	}
	aB = Fn15492(m, c, l, 0, S)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		T = l
		goto d
	}
	Fn15841(m, l, 8987335, 320)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = i
b:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	m.T0[aH].(func(*base.Module, int32))(m, aF)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn15498(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15841(m, c, 8987335, 47)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	t = d
e:
	Fn15498(m, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	U = t
	goto k
t:
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8987335, 284, 8972100)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 6, 524550, s, s)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	t = s
	goto e
l:
	e = Fn15499(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == 0 {
		goto f
	}
	n = e
	v = u
u:
	Z = Fn27948(m, 8445505, v)
	a = m.M
	if Z == 0 {
		goto v
	}
	w = n + 20
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		n = w
		v = x
		goto u
	}
f:
	y = 0
w:
	if y == 0 {
		goto x
	}
	F = 8445505
y:
	g = b + 32
	G = 0
	if l2 == G {
		H = G
		goto z
	}
	ab = Fn27955(m, l2)
	a = m.M
	H = ab
z:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	f = b + 52
	goto m
v:
	y = n
	goto w
x:
	z = 8607473
	if e == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == 0 {
		goto g
	}
	o = e
	B = A
A:
	aa = Fn27948(m, z, B)
	a = m.M
	if aa == 0 {
		goto B
	}
	C = o + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		o = C
		B = D
		goto A
	}
g:
	E = 0
C:
	if E == 0 {
		goto t
	}
	F = z
	goto y
B:
	E = o
	goto C
n:
	h = b + 8
	I = 0
	if l1 == I {
		J = I
		goto D
	}
	ac = Fn27955(m, l1)
	a = m.M
	J = ac
D:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8549431
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = aR
	k = f + 20
	goto o
p:
	t = 0
	goto e
q:
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8987335, 119, 8474818)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 524294, 524556, r, r)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = r
	goto b
r:
	R = l4
	goto s
d:
	if l10 != 0 {
		goto E
	}
F:
	d = T
	goto b
E:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l10))) = aE
	goto F
}
func Fn15920(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c int64
	var r, d, s, t, e, u, f, g, v, w, x, h, y, o, z, A int32
	var i, B, C, D, j, E, p, F, G, q, H, I, J, k, K, L int32
	var N, l, O, P, Q, n, R, b int32
	c = l1
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c
	if l0 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 1 {
		goto e
	}
	if c < 0 {
		goto c
	}
	if f != 2 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch B - 4 {
	case 0:
		goto g
	default:
	case 4:
		goto h
	}
	p = 8
	F = Fn15910(m, l0, d+p, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = F
b:
	m.G0 = d + 16
	return b
d:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8977195, 780, 9180524)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 15, 786690, e, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = e
		goto b
	}
a:
	return 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch v - 4 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
	o = 8
	z = Fn15910(m, l0, d+o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	b = 1
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	b = 1
	goto b
j:
	if uint64(c+2147483648) <= 4294967295 {
		goto l
	}
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977195, 797, 9180524)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 15, 126, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = h
	goto b
l:
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	b = 1
	goto b
c:
	if f == 3 {
		goto m
	}
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8977195, 851, 9180524)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 15, 129, n, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = n
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	b = 1
	goto b
h:
	*(*int64)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	b = 1
	goto b
g:
	if uint64(c) <= 4294967295 {
		goto n
	}
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8977195, 819, 9180524)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 15, 126, j, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = j
	goto b
n:
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	b = 1
	goto b
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H == 8 {
		goto p
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8977195, 847, 9180524)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 15, 130, l, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = l
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	b = 1
	goto b
p:
	if uint64(c+9007199254740991) <= 18014398509481982 {
		goto q
	}
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8977195, 844, 9180524)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 15, 123, k, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = k
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i64_s(c)
	b = 1
	goto b
}
func Fn16515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, x, c, y, z, p, A, b, B, C, D, E, F, q, G, r int32
	var H, I, J, h, K, L, N, i, O, P, s, Q, R, S, T, U int32
	var V, W, X, t, Y, Z, aa, j, ab, u, ac, ad, ae, af, g, v int32
	var ag, w, ah, ai, aj, ak, al, am, k, an, ao, l, ap, aq, ar, n int32
	var as, at, au, av, aw, o, ax, ay, az, aA, aB, d, e, aC, aD, aE int32
	var aF int32
	_, _, _, _, _, _ = L, Q, ac, ah, aj, aE
	f = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if l1 == f {
		goto d
	}
	b = Fn14229(m, 23329300)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8985100, 107, 8420288)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 11, 524320, q, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = f
	e = b
b:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn17028(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn14230(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.G0 = c + 16
	return d
d:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8985100, 100, 8420288)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 11, 786690, p, p)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		d = f
		e = f
		goto b
	}
a:
	return 0
g:
	r = Fn17031(m, l3, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	if r == 0 {
		goto h
	}
	switch l2 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14960(m, 8985100, 160, 8420288)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 11, 100, n, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = n
	e = b
	goto b
e:
	C = Fn14237(m, b, 108, 3, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < C {
		goto g
	}
	goto f
h:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8985100, 113, 8420288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 11, 524301, h, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = h
	e = b
	goto b
j:
	at = Fn16959(m, b, c+12)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = Fn16863(m, ay, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
	e = b
	goto b
i:
	L = Fn14963(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = 0
	O = Fn16153(m, b, c+12, i, 9355702)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto l
	}
	g = i
m:
	v = Fn14952(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if v < 0 {
		goto n
	}
	w = 8388607
o:
	if w&v != 108 {
		goto c
	}
	if g == 0 {
		goto c
	}
	ah = Fn14964(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = g
	e = b
	goto b
l:
	s = i
p:
	Q = Fn14966(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = Fn16863(m, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn17028(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = Fn17031(m, l3, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if t == 0 {
		goto r
	}
	u = s + 1
	ac = Fn14963(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn16153(m, b, c+12, 0, 9355702)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		s = u
		goto p
	}
	g = u
	goto m
q:
	d = 0
	e = b
	goto b
r:
	Fn14959(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn14960(m, 8985100, 147, 8420288)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 11, 524301, j, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = j
	e = b
	goto b
c:
	aj = Fn14966(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if g == 0 {
		goto s
	}
	Fn14960(m, 8985100, 129, 8420288)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 11, 524297, l, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = l
	e = b
	goto b
n:
	w = 2147483647
	goto o
s:
	Fn14960(m, 8985100, 127, 8420288)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 11, 135, k, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = k
	e = b
	goto b
k:
	Fn14959(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14960(m, 8985100, 155, 8420288)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 11, 135, o, o)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = o
	e = b
	goto b
}
func Fn16783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, N, O, P, v, r, g, k, Q, R, S, f, e, w, T int32
	var U, d, V, W, x, X, y, z, A, Y, Z, B, aa, C, s, l int32
	var ab, ac, ad, n, ae, af, o, ag, ah, ai, aj, D, ak, E, h, t int32
	var p, al, am, an, i, ao, ap, aq, ar, q, as, at, au, av, F, G int32
	var aw, H, ax, ay, az, u, aA, aB, aC, aD, aE, aF, I, J, aG, K int32
	var L, aH, c int32
	j = m.G0
	b = j + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	N = Fn14268(m, l2, 9337008, j+-16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N <= 0 {
		goto j
	}
	if l1 == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = P
l:
	if v <= 0 {
		c = 1
		goto b
	}
	r = l3 + 4
	g = 0
m:
	k = 0
	if l1 == k {
		f = k
		goto c
	}
	if g < 0 {
		f = k
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q <= g {
		f = k
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+g<<2)))
	f = S
c:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	U = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	d = 0
	V = Fn14268(m, l2, 9308003, j+-32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= 0 {
		c = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	y = X
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	z = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if 1 < y {
		goto p
	}
	A = z
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	Y = Fn14268(m, l2, 9295777, j+-48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y <= 0 {
		c = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aa
s:
	if C <= 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = 0
	if s == l {
		n = l
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if ab <= l {
		n = l
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+0)))
	n = ad
g:
	if n == 0 {
		goto t
	}
u:
	o = Fn16791(m, 0, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if o == 0 {
		goto v
	}
	ah = Fn14245(m, l2, o)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah <= 0 {
		L = o
		goto h
	}
	Fn15841(m, o, 8985419, 53)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ak
x:
	if E < 2 {
		goto e
	}
	h = 1
y:
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = 0
	if t == p {
		i = p
		goto f
	}
	if h < 0 {
		i = p
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if al <= h {
		i = p
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am+h<<2)))
	i = an
f:
	ao = Fn14245(m, l2, 9298037)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao <= 0 {
		goto z
	}
	if i != 0 {
		goto i
	}
	aq = Fn14245(m, l2, 9235638)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 < aq {
		goto i
	}
	c = d
b:
	m.G0 = b - -64
	return c
a:
	return 0
j:
	c = 0
	goto b
k:
	v = -1
	goto l
A:
	Fn15841(m, L, 8985419, 50)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = d
	goto b
h:
	goto A
d:
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u != 0 {
		goto B
	}
C:
	aE = Fn14245(m, l2, 9355079)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		c = 0
		goto b
	}
	I = 1
	J = g + I
	if l1 == 0 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = aG
E:
	if J < K {
		g = J
		goto m
	}
	c = I
	goto b
n:
	y = -1
	goto o
p:
	A = 8580241
	goto q
e:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ax == 0 {
		goto d
	}
	ay = Fn14245(m, l2, 9355080)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay <= 0 {
		c = d
		goto b
	}
	goto d
r:
	C = -1
	goto s
t:
	ae = Fn14245(m, l2, 9235638)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		c = d
		goto b
	}
	goto u
v:
	c = d
	goto b
w:
	E = -1
	goto x
z:
	c = d
	goto b
i:
	q = Fn16791(m, 0, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if q == 0 {
		c = d
		goto b
	}
	at = Fn14245(m, l2, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= 0 {
		L = q
		goto h
	}
	Fn15841(m, q, 8985419, 53)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	F = h + 1
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G == 0 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aw
G:
	if F < H {
		h = F
		goto y
	}
	goto e
F:
	H = -1
	goto G
B:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	aC = Fn14268(m, l2, 8557905, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC < 0 {
		c = 0
		goto b
	}
	goto C
D:
	K = -1
	goto E
}
func Fn16828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, aa, ab, ac, ad, ae, af, I, J, z, K, L, f, A, N, B int32
	var ag, ah, g, O, ai, aj, C, D, E, P, Q, R, F, S, h, T int32
	var i int32
	var b, j, k, l, n, o, p, q, U, c, V, d, r, s, t, u int64
	var v, w, x, W, e, X, Y, Z, G, H int64
	_, _ = aa, ac
	y = 0
	if l0 == l1 {
		i = y
		goto a
	}
	aa = Fn16720(m, l0, -1, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = Fn16720(m, l1, -1, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+134)))
	if ae&16 != 0 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+134)))
	if af&16 != 0 {
		goto b
	}
	b = *(*int64)(unsafe.Add(a, uint32(l0)+180))
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	U = b<<(uint(j)%64) | b&k<<(uint(l)%64) | (b&n<<(uint(o)%64) | b&p<<(uint(q)%64)) | (int64(uint64(b)>>(uint(q)%64))&p | int64(uint64(b)>>(uint(o)%64))&n | (int64(uint64(b)>>(uint(l)%64))&k | int64(uint64(b)>>(uint(j)%64))))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+180))
	V = c<<(uint(j)%64) | c&k<<(uint(l)%64) | (c&n<<(uint(o)%64) | c&p<<(uint(q)%64)) | (int64(uint64(c)>>(uint(q)%64))&p | int64(uint64(c)>>(uint(o)%64))&n | (int64(uint64(c)>>(uint(l)%64))&k | int64(uint64(c)>>(uint(j)%64))))
	if U != V {
		G = V
		H = U
		goto d
	}
	I = 188
	d = *(*int64)(unsafe.Add(a, uint32(l0+I)))
	r = 56
	s = 65280
	t = 40
	u = 16711680
	v = 24
	w = 4278190080
	x = 8
	W = d<<(uint(r)%64) | d&s<<(uint(t)%64) | (d&u<<(uint(v)%64) | d&w<<(uint(x)%64)) | (int64(uint64(d)>>(uint(x)%64))&w | int64(uint64(d)>>(uint(v)%64))&u | (int64(uint64(d)>>(uint(t)%64))&s | int64(uint64(d)>>(uint(r)%64))))
	e = *(*int64)(unsafe.Add(a, uint32(l1+I)))
	X = e<<(uint(r)%64) | e&s<<(uint(t)%64) | (e&u<<(uint(v)%64) | e&w<<(uint(x)%64)) | (int64(uint64(e)>>(uint(x)%64))&w | int64(uint64(e)>>(uint(v)%64))&u | (int64(uint64(e)>>(uint(t)%64))&s | int64(uint64(e)>>(uint(r)%64))))
	if W != X {
		G = X
		H = W
		goto d
	}
	J = 196
	z = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	K = 16
	L = -16711936
	f = 8
	Y = base.I64_extend_i32_u(int32(uint32((z^base.I32_rotr(z, K))&L)>>(uint(f)%32)) ^ base.I32_rotr(z, f))
	A = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	Z = base.I64_extend_i32_u(int32(uint32((A^base.I32_rotr(A, K))&L)>>(uint(f)%32)) ^ base.I32_rotr(A, f))
	if Y == Z {
		B = 0
		goto f
	}
	G = Z
	H = Y
d:
	if uint64(H) < uint64(G) {
		goto g
	}
	N = 1
h:
	B = N
f:
	if B == 0 {
		goto b
	}
	return B | 1
a:
	return i
c:
	return 0
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if ag != 0 {
		i = y
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if ah != 0 {
		i = y
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if g < O {
		goto i
	}
	if O < g {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	C = 0
	if g == C {
		h = C
		goto e
	}
	D = ai
	E = aj
	P = g
k:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if Q == R {
		goto l
	}
	h = Q - R
e:
	T = 0
	i = base.B2i32(T < h) - base.B2i32(h < T)
	goto a
g:
	N = -1
	goto h
i:
	return -1
j:
	return 1
l:
	F = 1
	S = P - F
	if S != 0 {
		D = D + F
		E = E + F
		P = S
		goto k
	}
	h = C
	goto e
}
func Fn17931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, r, e, s, t, u, v, w, x, y, z, f, A, B, ah int32
	var ai, C, D, g, E, F, G, H, h, I, J, aj, i, j, k, l int32
	var c, n, K, L, ak, N, O, P, Q, R, S, T, U, V, o, W int32
	var X, al, Y, am, an, Z, aa, p, ab, ac, ad, ae, q, af, ag, ao int32
	b = 0
	d = 23647792
	for {
		r = l0 + b
		e = 2
		s = l2 + b
		t = int32(*(*uint16)(unsafe.Add(a, uint32(s+e))))
		u = l1 + b
		v = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
		w = int32(*(*uint16)(unsafe.Add(a, uint32(u+e))))
		x = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
		y = t*v + w*x
		z = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(y)*5039)>>24))*62207 + y
		f = base.I32_extend16_s(z - 3329)
		A = 0
		if A < f {
			B = f
		} else {
			B = A
		}
		ah = int32(uint32(f)>>15)&z | B
		*(*uint16)(unsafe.Add(a, uint32(r+e))) = uint16(ah)
		ai = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
		C = t * w
		D = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(C)*5039)>>24))*62207 + C
		g = base.I32_extend16_s(D - 3329)
		E = 0
		if E < g {
			F = g
		} else {
			F = E
		}
		G = ai*((int32(uint32(g)>>15)&D|F)&65535) + v*x
		H = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(G)*5039)>>24))*62207 + G
		h = base.I32_extend16_s(H - 3329)
		I = 0
		if I < h {
			J = h
		} else {
			J = I
		}
		aj = int32(uint32(h)>>15)&H | J
		*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(aj)
		if uint32(b) < 508 {
			b = b + 4
			d = d + 2
			continue
		}
		break
		break
	}
	if 2 <= l3 {
		i = l1
		j = l2
		k = l3
		for {
			l = 512
			c = l
			n = 23647792
			for {
				K = l0 + c
				L = K - 510
				ak = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
				N = j + c
				O = 2
				P = int32(*(*uint16)(unsafe.Add(a, uint32(N+O))))
				Q = i + c
				R = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
				S = int32(*(*uint16)(unsafe.Add(a, uint32(Q+O))))
				T = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
				U = ak + (P*R + S*T)
				V = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(U)*5039)>>24))*62207 + U
				o = base.I32_extend16_s(V - 3329)
				W = 0
				if W < o {
					X = o
				} else {
					X = W
				}
				al = int32(uint32(o)>>15)&V | X
				*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(al)
				Y = K - 512
				am = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
				an = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
				Z = P * S
				aa = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(Z)*5039)>>24))*62207 + Z
				p = base.I32_extend16_s(aa - 3329)
				ab = 0
				if ab < p {
					ac = p
				} else {
					ac = ab
				}
				ad = am + T*R + an*((int32(uint32(p)>>15)&aa|ac)&65535)
				ae = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ad)*5039)>>24))*62207 + ad
				q = base.I32_extend16_s(ae - 3329)
				af = 0
				if af < q {
					ag = q
				} else {
					ag = af
				}
				ao = int32(uint32(q)>>15)&ae | ag
				*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(ao)
				if uint32(c-512) < 508 {
					c = c + 4
					n = n + 2
					continue
				}
				break
				break
			}
			if 2 < k {
				i = i + l
				j = j + l
				k = k - 1
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn19850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var v, V, b, d, w, x, f, W, X, o, Y, y, z, k, p, A int32
	var l, B, q, C, g, D, h, i, r, E, Z, aa, F, G, ab, ac int32
	var H, I, J, K, L, N, O, s, P, e, Q, t, u, ad, R, ae int32
	var n, S, af, ag, j, T, U, c int32
	_ = aa
	v = 0
	V = m.G0
	b = V - 208
	m.G0 = b
	if uint32(l1) < uint32(l6) {
		c = v
		goto a
	}
	if 64 < uint32(l6) {
		c = v
		goto a
	}
	if l6 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = d - l6
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	if l5 == 1 {
		goto d
	}
	f = 0
	W = Fn16293(m, l8, b, l6, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W <= 0 {
		c = f
		goto a
	}
	if l3 == 0 {
		c = f
		goto a
	}
	if l4 == 0 {
		c = f
		goto a
	}
	o = Fn15838(m, l6, 8986115, 245)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	if o == 0 {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	y = 0
	z = -64
	k = b - z + (z-b)&48
	if l6 != 0 {
		goto e
	}
f:
	p = l6 | 256
	A = l1 - p
	if uint32(A) <= uint32(l1) {
		goto g
	}
	l = 0
h:
	if uint32(l) < uint32(l1) {
		goto i
	}
	O = y
j:
	s = l7 & 255
	P = s ^ -1
	e = O
	Q = l6
	t = b
	u = o
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k+(e|32)))))
	R = e & -33
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k+R))))
	if e == R {
		goto l
	}
	n = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	S = n ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = S
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P
	ag = af&P | s&(ad&S|n&ae)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ag)
	j = 1
	T = e + j
	U = Q - j
	if U != 0 {
		e = (T - l6) & (-2 - e) >> 31 & T
		Q = U
		t = t + j
		u = u + j
		goto k
	}
	c = j
a:
	m.G0 = b + 208
	return c
c:
	c = base.B2i32(l7 != 0)
	goto a
d:
	if l3 != 0 {
		goto n
	}
o:
	x = 1
	if l4 == 0 {
		c = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	c = x
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2 + w
	goto o
b:
	return 0
e:
	base.MemoryFill(m, k, int32(0), l6)
	goto f
g:
	l = A
	goto h
i:
	if uint32(l1) < uint32(p) {
		goto p
	}
	B = p
q:
	q = 0
	C = y
	g = q
	D = q
	h = l
	i = B
	r = l2 + l
r:
	E = g + k
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aa = base.B2i32(i == l1+l6-d)
	if i == l1+l6-d {
		goto s
	}
	F = D
t:
	G = (h + (q - d) ^ d | (h ^ d) ^ h) >> 31 & F
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ac = Z | G&ab
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ac)
	H = 1
	if i == l1+l6-d {
		goto u
	}
	I = 0
v:
	J = C | I
	K = 1
	L = g + K
	N = i - K
	if N != 0 {
		C = J
		g = (L - l6) & (-2 - g) >> 31 & L
		D = G
		h = h + H
		i = N
		r = r + H
		goto r
	}
	O = J
	goto j
p:
	B = l1
	goto q
s:
	F = -1
	goto t
u:
	I = g
	goto v
l:
	n = 255
	goto m
}
func Fn19852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, c, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, d, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	_, _, _, _, _, _ = t, v, K, N, af, ah
	if l1 == 0 {
		goto d
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if e != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Fn19855(m, l0, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto b
	}
	if l0 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(b) {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(i) <= uint32(b) {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(k) {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto c
	}
	if l0 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(z) <= uint32(c) {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(A) <= uint32(c) {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(C) {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto m
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn19858(m, l0, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l0 == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(U) <= uint32(l1) {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(V) <= uint32(l1) {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(X) {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
d:
	return
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[354]))
	if p != 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, _consts[355]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if n == 0 {
		goto e
	}
	Fn19856(m, l0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
p:
	q = *(*int32)(unsafe.Add(a, _consts[356]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25702016
	u = *(*int32)(unsafe.Add(a, _consts[357]))
	*(*int32)(unsafe.Add(a, _consts[357])) = u - r
	v = 25702052
	w = *(*int32)(unsafe.Add(a, _consts[358]))
	*(*int32)(unsafe.Add(a, _consts[358])) = w - 1
	goto q
g:
	G = *(*int32)(unsafe.Add(a, _consts[354]))
	if G != 0 {
		goto r
	}
s:
	P = *(*int32)(unsafe.Add(a, _consts[355]))
	m.T0[P].(func(*base.Module, int32))(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if E == 0 {
		goto g
	}
	Fn19856(m, l0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto c
r:
	H = *(*int32)(unsafe.Add(a, _consts[356]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 25702016
	L = *(*int32)(unsafe.Add(a, _consts[357]))
	*(*int32)(unsafe.Add(a, _consts[357])) = L - I
	N = 25702052
	O = *(*int32)(unsafe.Add(a, _consts[358]))
	*(*int32)(unsafe.Add(a, _consts[358])) = O - 1
	goto s
m:
	Fn19857(m, l0, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
i:
	ab = *(*int32)(unsafe.Add(a, _consts[354]))
	if ab != 0 {
		goto t
	}
u:
	aj = *(*int32)(unsafe.Add(a, _consts[355]))
	m.T0[aj].(func(*base.Module, int32))(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if Z == 0 {
		goto i
	}
	Fn19856(m, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
t:
	ac = *(*int32)(unsafe.Add(a, _consts[356]))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 25702016
	ag = *(*int32)(unsafe.Add(a, _consts[357]))
	*(*int32)(unsafe.Add(a, _consts[357])) = ag - ad
	ah = 25702052
	ai = *(*int32)(unsafe.Add(a, _consts[358]))
	*(*int32)(unsafe.Add(a, _consts[358])) = ai - 1
	goto u
}
func Fn20097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, y, j, z, A, B, e, C, D, E, F, G, f, H, I, J int32
	var g, K, L, k, N, O, P, Q, R, l, S, n, T, o, p, c int32
	var U, q, V, b, d, h, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, r, aj, i, ak, al, s int32
	var t, u, v, w int64
	_, _, _ = I, ad, af
	x = *(*int32)(unsafe.Add(a, _consts[354]))
	if x != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[362]))
	k = m.T0[L].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if k != 0 {
		b = k
		goto c
	}
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if O != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P != 0 {
		goto b
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < R {
		goto h
	}
i:
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(l)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = S + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if n == l {
		goto b
	}
	Fn19917(m, n, 8397341, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 7
	p = *(*int32)(unsafe.Add(a, uint32(o)+168))
	if p == 0 {
		goto b
	}
	c = p
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	U = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U + 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if q != 0 {
		c = q
		goto j
	}
b:
	Fn19864(m, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = 1
f:
	ak = Fn19916(m, l0, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	s = ak
k:
	return s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14029
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = Fn20096(m, l0, l1, l2, 1, l3, 14052, d, d, d, d, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X == 0 {
		goto l
	}
m:
	if h != 0 {
		i = h
		goto f
	}
	r = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if aj == r {
		s = r
		goto k
	}
	i = h
	goto f
g:
	y = *(*int32)(unsafe.Add(a, _consts[359]))
	j = m.T0[y].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[360]))
	if uint32(A) <= 11 {
		goto n
	}
o:
	t = *(*int64)(unsafe.Add(a, _consts[361]))
	if t <= 0 {
		goto d
	}
	u = base.I64_extend_i32_s(j)
	v = int64(*(*uint32)(unsafe.Add(a, _consts[357])))
	if t-u <= v {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[363])) = 0
d:
	B = *(*int32)(unsafe.Add(a, _consts[362]))
	e = m.T0[B].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[356]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[357]))
	f = E + G
	*(*int32)(unsafe.Add(a, _consts[357])) = f
	H = *(*int32)(unsafe.Add(a, _consts[364]))
	if uint32(H) < uint32(f) {
		goto q
	}
r:
	I = 25702052
	J = *(*int32)(unsafe.Add(a, _consts[358]))
	g = J + 1
	*(*int32)(unsafe.Add(a, _consts[358])) = g
	K = *(*int32)(unsafe.Add(a, _consts[365]))
	if uint32(g) <= uint32(K) {
		b = e
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[365])) = g
	b = e
	goto c
a:
	return 0
n:
	*(*int32)(unsafe.Add(a, _consts[360])) = 12
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[363])) = 1
	w = *(*int64)(unsafe.Add(a, _consts[366]))
	if w == 0 {
		goto d
	}
	if v < w-u {
		goto d
	}
	goto e
q:
	*(*int32)(unsafe.Add(a, _consts[364])) = f
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto i
l:
	Fn19864(m, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[354]))
	if Z != 0 {
		goto s
	}
t:
	ah = *(*int32)(unsafe.Add(a, _consts[355]))
	m.T0[ah].(func(*base.Module, int32))(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto m
s:
	aa = *(*int32)(unsafe.Add(a, _consts[356]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25702016
	ae = *(*int32)(unsafe.Add(a, _consts[357]))
	*(*int32)(unsafe.Add(a, _consts[357])) = ae - ab
	af = 25702052
	ag = *(*int32)(unsafe.Add(a, _consts[358]))
	*(*int32)(unsafe.Add(a, _consts[358])) = ag - 1
	goto t
}
func Fn20480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, u, e, b, H, v, n, I, f, g, h, w, x, J, y, z int32
	var A, K, B, o, L, c, p, C, q, r, s, D, N, O, E, i int32
	var t, F, P, Q, j, d, R, S, T, U, V, W, X, G, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, k int32
	_, _ = ac, ae
	l = -1
	if l1 == 0 {
		k = l
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		k = l
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = Fn19876(m, l0, base.I64_extend_i32_u(e)+1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if b == 0 {
		k = l
		goto a
	}
	if e != 0 {
		goto i
	}
j:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(e+b))) = uint8(v)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(n)+uint32(_consts[367]))))
	if I < v {
		goto k
	}
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = B - 1
	if B <= 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = o
	p = L + o<<4
n:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C == 0 {
		goto d
	}
	q = C
	r = b
o:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s == D {
		goto p
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[368]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[368]))))
	if N != O {
		goto d
	}
q:
	E = 1
	q = q + E
	r = r + E
	goto o
a:
	return k
b:
	return 0
i:
	base.MemoryCopy(m, b, u, e)
	goto j
k:
	if n == 91 {
		goto r
	}
	f = n
s:
	g = 1
	h = b
t:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	if f == w {
		goto u
	}
	y = g
	z = w
v:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(z)
	A = 1
	g = y + A
	h = h + A
	goto t
r:
	f = 93
	goto s
w:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(K)
	goto l
u:
	x = g + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b+x))))
	if f != J {
		goto w
	}
	y = x
	z = f
	goto v
e:
	Y = *(*int32)(unsafe.Add(a, _consts[354]))
	if Y != 0 {
		goto x
	}
y:
	ag = *(*int32)(unsafe.Add(a, _consts[355]))
	m.T0[ag].(func(*base.Module, int32))(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	k = G
	goto a
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(R) <= uint32(b) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(S) <= uint32(b) {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(U) {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
	return d
m:
	d = o
	goto f
A:
	if l0 == 0 {
		G = j
		goto e
	}
	d = j
	goto f
c:
	goto A
d:
	if c != 0 {
		goto h
	}
	i = 0
B:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[369]))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i+b))))
	if t == F {
		goto C
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[368]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[368]))))
	if P != Q {
		goto h
	}
D:
	i = i + 1
	goto B
p:
	if s != 0 {
		goto q
	}
	j = c
	goto c
h:
	if 0 < c {
		c = c - 1
		p = p - 16
		goto n
	}
	j = -1
	goto c
C:
	if t != 0 {
		goto D
	}
	j = 0
	goto c
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if W == 0 {
		G = d
		goto e
	}
	Fn19856(m, l0, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	return d
z:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	return d
x:
	Z = *(*int32)(unsafe.Add(a, _consts[356]))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = 25702016
	ad = *(*int32)(unsafe.Add(a, _consts[357]))
	*(*int32)(unsafe.Add(a, _consts[357])) = ad - aa
	ae = 25702052
	af = *(*int32)(unsafe.Add(a, _consts[358]))
	*(*int32)(unsafe.Add(a, _consts[358])) = af - 1
	goto y
}
func Fn21113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, ag, ah, d, ai, H, aj, r, s, e, t, u, j, k, l, I int32
	var v, J, K, w, L, x, f, g, y, N, z, A, c, O, P, B int32
	var C, h, i, Q, R, S, T, U, ak, al, am, an, ao, ap, aq, ar int32
	var as, at int32
	var V, W, X, n, D, b, E, o, F, Y, G, Z, aa, ab, ac, au int64
	var av, aw, ax, ay, az, aA, aB, aC, p, ad, q, ae int64
	_, _ = ao, aq
	af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if af != 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ag = Fn19861(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto g
	}
h:
	if !(V <= 0) {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
		return
	}
d:
	return
i:
	H = base.I32_wrap_i64(W)
	if H != 0 {
		goto j
	}
k:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X < 2 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = aj
	D = X
	E = 1
	t = d
	r = s
	n = D
	b = E
	e = t
l:
	if 0 < n {
		goto m
	}
	q = n
n:
	ae = b << 1
	if ae < q {
		s = e
		D = q
		E = ae
		t = r
		r = s
		n = D
		b = E
		e = t
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e == T {
		goto b
	}
	U = base.I32_wrap_i64(q) * 24
	if U == 0 {
		goto b
	}
	base.MemoryCopy(m, T, e, U)
b:
	ak = *(*int32)(unsafe.Add(a, _consts[354]))
	if ak != 0 {
		goto o
	}
p:
	as = *(*int32)(unsafe.Add(a, _consts[355]))
	m.T0[as].(func(*base.Module, int32))(m, d)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto d
	}
a:
	return
g:
	W = V * 24
	d = Fn19863(m, W)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	goto h
j:
	base.MemoryFill(m, d, int32(0), H)
	goto k
m:
	o = n
	F = 0
	u = 0
q:
	Y = o - F
	if b < Y {
		goto r
	}
	G = Y
s:
	Z = o - (F + base.I64_extend32_s(G))
	if b < Z {
		goto t
	}
	aa = Z
u:
	j = base.I32_wrap_i64(aa)
	k = base.I32_wrap_i64(G)
	l = 0
	I = base.B2i32(l < k)
	if base.B2i32(I == l)&base.B2i32(j <= l) == l {
		goto v
	}
	p = o
w:
	S = u + base.I32_wrap_i64(b)<<1
	ad = base.I64_extend_i32_s(S)
	if ad < p {
		o = p
		F = ad
		u = S
		goto q
	}
	q = p
	goto n
r:
	G = b
	goto s
t:
	aa = b
	goto u
v:
	v = 0
	J = 24
	K = u * J
	w = r + K
	L = w + k*J
	x = base.B2i32(v < j)
	f = v
	g = v
	y = I
e:
	N = 24
	z = g * N
	A = f * N
	c = z + (K + e + A)
	if x&1 == 0 {
		goto f
	}
	if y&1 == 0 {
		goto c
	}
	O = w + A
	ab = *(*int64)(unsafe.Add(a, uint32(O)))
	P = L + z
	ac = *(*int64)(unsafe.Add(a, uint32(P)))
	if ab < ac {
		goto f
	}
	if ab != ac {
		goto c
	}
	au = *(*int64)(unsafe.Add(a, uint32(O)+8))
	av = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if av < au {
		goto c
	}
f:
	B = w + A
	aw = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ay
	h = f + 1
	i = g
x:
	Q = base.B2i32(i < j)
	R = base.B2i32(h < k)
	if h < k {
		x = Q
		f = h
		g = i
		y = R
		goto e
	}
	if i < j {
		x = Q
		f = h
		g = i
		y = R
		goto e
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	p = aC
	goto w
c:
	C = L + z
	az = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aB
	h = f
	i = g + 1
	goto x
o:
	al = *(*int32)(unsafe.Add(a, _consts[356]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25702016
	ap = *(*int32)(unsafe.Add(a, _consts[357]))
	*(*int32)(unsafe.Add(a, _consts[357])) = ap - am
	aq = 25702052
	ar = *(*int32)(unsafe.Add(a, _consts[358]))
	*(*int32)(unsafe.Add(a, _consts[358])) = ar - 1
	goto p
}
func Fn21156(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var y, am, f, an, z, ao, ap, b, aq, ar, i, as, at, au, av, aw int32
	var A, ax, B, C, ay, D, az, aA, E, F, G, aB, aC, aD, H, p int32
	var I, aE, j, g, J, c, K, q, L, N, O, d, r, P, Q, R int32
	var s, S, h, T, k, U, t, V, W, u, l, X, Y, Z, aa, ab int32
	var ac, aF, ad, e, aG, n, ae, af, ag, v, w, aH, ah, aI, x, aJ int32
	var aK, aL, aM, aN, o, ai, aj, ak int32
	var aO, al int64
	y = 0
	am = m.G0
	f = am - 16
	m.G0 = f
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(an)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	ao = Fn20998(m, l0, 9, f+4, y)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b != 0 {
		goto f
	}
	ak = ao
g:
	m.G0 = f + 16
	return ak
a:
	return 0
f:
	aq = Fn20025(m, b, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if as&144 != 0 {
		goto h
	}
	au = 4
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(au)
	*(*int64)(unsafe.Add(a, uint32(i))) = l1
d:
	av = Fn19905(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 100 {
		v = 1
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if A != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	C = 25
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = C
	Fn19925(m, B, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	D = 23766712
k:
	az = Fn19983(m, D)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if F == 0 {
		goto l
	}
m:
	aC = Fn19916(m, E, F)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	H = aC
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	p = 0
	I = Fn20021(m, b, p)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if 0 < z {
		goto o
	}
	ag = p
p:
	v = base.B2i32(ag != I)
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < aO {
		goto q
	}
r:
	ah = Fn19915(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(aJ)
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	aK = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(aK)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	if ah == x {
		goto s
	}
t:
	aM = Fn19916(m, w, ah)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	o = aM
u:
	if o != 0 {
		goto v
	}
	ai = 267
w:
	if v != 0 {
		goto x
	}
	aj = o
y:
	ak = aj
	goto g
h:
	Fn19920(m, i, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
i:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b)+144)))
	if ax != 0 {
		D = A
		goto k
	}
	goto j
l:
	G = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if aB == G {
		H = G
		goto n
	}
	goto m
o:
	j = p
	g = l2
	J = z
z:
	if I <= j {
		v = 1
		goto e
	}
	c = j + az
	K = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	q = K & 255
	if 0 <= K {
		goto A
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	N = L & 255
	if 0 <= L {
		goto B
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if 0 <= O {
		goto C
	}
	d = f + 8
	r = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 0 <= r {
		goto D
	}
	P = 255
	Q = r & P
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	s = R & P
	if 0 <= R {
		goto E
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	h = (S&127 | Q<<14) & 2080895
	if 0 <= S {
		goto F
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	k = (s<<14 | T&127) & 2080895
	if 0 <= T {
		goto G
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	t = U | h<<14
	V = base.I32_extend8_s(U)
	if 0 <= V {
		goto H
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	u = W&255 | k<<14
	l = k | h<<7
	if 0 <= W {
		goto I
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	Y = X&255 | t<<14
	if 0 <= X {
		goto J
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	ab = aa&255 | u<<14
	ac = Y & 2080895
	if 0 <= aa {
		goto K
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ad = 15
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ab<<8&532709120|(aF|ac<<(uint(ad)%32))) | base.I64_extend_i32_u(int32(uint32(V)>>3)&ad|l<<4)<<32
	e = 9
b:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = aG & 2147483647
	n = e
c:
	ae = j + n
	af = J - 1
	if af != 0 {
		j = ae
		g = g + 4
		J = af
		goto z
	}
	ag = ae
	goto p
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	n = 1
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = q<<7&16256 | N
	n = 2
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = N<<7&16256 | q<<14&2080768 | O
	n = 3
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(r) & 255
	e = 1
	goto b
E:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(Q<<7&16256 | s)
	e = 2
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(h | s<<7&16256)
	e = 3
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(k | h<<7)
	e = 4
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(t|k<<7) | base.I64_extend_i32_u(int32(uint32(h)>>18))<<32
	e = 5
	goto b
I:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(u|t<<7&266354560) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
	e = 6
	goto b
J:
	Z = 7
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(Y&-266354561|u<<(uint(Z)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(l)>>11))<<32
	e = Z
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ab&-266354561|ac<<7) | base.I64_extend_i32_u(int32(uint32(l)>>4))<<32
	e = 8
	goto b
q:
	Fn19914(m, w, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto r
s:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if aL == 0 {
		o = 0
		goto u
	}
	goto t
v:
	ai = o
	goto w
x:
	aj = ai
	goto y
}
func Fn21201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, E, b, F, G, H, I, p, n, J, r, s, K, t, u, L int32
	var N, O, P, Q, R, S, T, U, V, W, v, i, g, X, Y, Z int32
	var aa, w, o, x, ab, h, c, d, j, ac, ad, y, ae, af, ag, z int32
	var ah, ai, A, aj, ak, al, am, an, B, ao, ap, aq, ar, q, e, as int32
	var at, au, C, av, aw, k, l, D int32
	var ax, ay, az, aA int64
	_, _, _, _, _, _, _ = R, T, ac, ah, ak, aq, at
	f = 0
	E = m.G0
	b = E - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if F != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	n = Fn20993(m, b+44, 9266793, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = 0
	u = Fn19904(m, K, n, -1, 128, t, b+40, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[354]))
	if N != 0 {
		goto f
	}
g:
	V = *(*int32)(unsafe.Add(a, _consts[355]))
	m.T0[V].(func(*base.Module, int32))(m, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	if u != v {
		goto h
	}
	i = 0
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g == 0 {
		goto j
	}
	X = Fn19905(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 100 {
		h = i
		c = g
		d = f
		goto b
	}
	ay = Fn19906(m, g, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if w == 0 {
		h = i
		c = g
		d = f
		goto b
	}
	o = w
k:
	az = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if ay != az {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	h = i
	c = g
	d = ab
b:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	if h != 0 {
		goto m
	}
	if d == 0 {
		goto n
	}
	A = Fn21011(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if A != 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	B = 7
	ao = Fn19861(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto p
	}
	q = an<<4 + 88
	e = Fn19863(m, base.I64_extend_i32_u(q))
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if e == 0 {
		goto q
	}
	if q != 0 {
		goto r
	}
s:
	C = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = C + aw<<3
	k = 0
	l = e
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	D = k
t:
	m.G0 = b + 48
	return D
d:
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(ax, int64(32))
	G = Fn19881(m, 8562009, b+32)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
		D = 1
		goto t
	}
a:
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r != 1 {
		goto u
	}
	s = 0
v:
	h = s
	c = f
	d = f
	goto b
u:
	s = r
	goto v
f:
	O = *(*int32)(unsafe.Add(a, _consts[356]))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 25702016
	S = *(*int32)(unsafe.Add(a, _consts[357]))
	*(*int32)(unsafe.Add(a, _consts[357])) = S - P
	T = 25702052
	U = *(*int32)(unsafe.Add(a, _consts[358]))
	*(*int32)(unsafe.Add(a, _consts[358])) = U - 1
	goto g
h:
	i = u
	goto i
j:
	h = i
	c = 0
	d = f
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if x != 0 {
		o = x
		goto k
	}
	h = i
	c = g
	d = f
	goto b
m:
	ac = Fn19911(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = h
	l = j
	goto c
n:
	y = Fn19911(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if y == 0 {
		goto w
	}
	z = y
x:
	ah = Fn19911(m, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	k = z
	l = j
	goto c
w:
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(aA, int64(32))
	af = Fn19881(m, 8562277, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	z = 1
	goto x
o:
	ak = Fn19911(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = A
	l = j
	goto c
p:
	aq = Fn19911(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = B
	l = j
	goto c
q:
	at = Fn19911(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = B
	l = j
	goto c
r:
	base.MemoryFill(m, e, int32(0), q)
	goto s
}
func Fn21701(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, p, q, C, D, r, s, E, t, F, G, H, I, J, u int32
	var c, v, w, K, x, L, N, O, P, Q, R, y, S, T, U, V int32
	var z, W int32
	var X, Y, f, Z, aa, d, ab, ac, g, ad, ae, h, af, ag, i, ah int64
	var ai, j, aj, ak, al, am, k, an, ao, e, ap, aq, l, ar, as, n int64
	var at, A, o, au int64
	B = m.G0
	b = B - 48
	m.G0 = b
	switch l1 - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		c = 1376
		goto b
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	default:
	}
	if l0 == 0 {
		goto a
	}
c:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if R&8 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if y != 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, _consts[370]))
	if U <= 0 {
		goto a
	}
t:
	if uint32(l1) <= 10 {
		goto u
	}
	z = 9138219
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	Fn21455(m, l0, 8483222, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
a:
	m.G0 = b + 48
	return
b:
	v = l0 + c
	w = l0 + 1072
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(w)))
	l = ap - aq
	if 9223372036853 < l {
		goto w
	}
	if l < -9223372036853 {
		goto x
	}
	ar = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	as = int64(*(*int32)(unsafe.Add(a, uint32(w)+8)))
	n = ar + l*1000000 - as
e:
	at = *(*int64)(unsafe.Add(a, uint32(l0)+1328))
	A = n - at
	if A <= 1 {
		goto y
	}
	o = A
z:
	au = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(v))) = o + au
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if K&8 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if x != 0 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, _consts[370]))
	if O <= 0 {
		goto a
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	P = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	Fn21455(m, l0, 8499002, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	goto a
m:
	c = 1384
	goto b
r:
	u = l0 + 1072
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(u)))
	k = al - am
	if 9223372036853 < k {
		goto C
	}
	if k < -9223372036853 {
		goto D
	}
	an = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	ao = int64(*(*int32)(unsafe.Add(a, uint32(u)+8)))
	e = an + k*1000000 - ao
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+1336)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+1344)) = e
	goto c
q:
	c = 1416
	goto b
p:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if s&32 != 0 {
		goto E
	}
	J = s | 32
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(J)
	c = 1408
	goto b
o:
	c = 1400
	goto b
n:
	c = 1392
	goto b
l:
	r = l0 + 1072
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	ag = *(*int64)(unsafe.Add(a, uint32(r)))
	i = af - ag
	if 9223372036853 < i {
		goto F
	}
	if i < -9223372036853 {
		goto G
	}
	ah = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	ai = int64(*(*int32)(unsafe.Add(a, uint32(r)+8)))
	j = ah + i*1000000 - ai
g:
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+1336))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+1368))
	*(*int64)(unsafe.Add(a, uint32(l0)+1368)) = j - aj + ak
	goto c
k:
	q = l0 + 1072
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(q)))
	g = ab - ac
	if 9223372036853 < g {
		goto H
	}
	if g < -9223372036853 {
		goto I
	}
	ad = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	ae = int64(*(*int32)(unsafe.Add(a, uint32(q)+8)))
	h = ad + g*1000000 - ae
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+1328)) = h
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	D = C & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(D)
	goto c
j:
	p = l0 + 1072
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	Y = *(*int64)(unsafe.Add(a, uint32(p)))
	f = X - Y
	if 9223372036853 < f {
		goto J
	}
	if f < -9223372036853 {
		goto K
	}
	Z = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	aa = int64(*(*int32)(unsafe.Add(a, uint32(p)+8)))
	d = Z + f*1000000 - aa
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+1320)) = d
	goto c
J:
	d = 9223372036854775807
	goto i
K:
	d = int64(-9223372036854775807 - 1)
	goto i
H:
	h = 9223372036854775807
	goto h
I:
	h = int64(-9223372036854775807 - 1)
	goto h
F:
	j = 9223372036854775807
	goto g
G:
	j = int64(-9223372036854775807 - 1)
	goto g
E:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if E&8 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if t != 0 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, _consts[370]))
	if H <= 0 {
		goto a
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9060005
	Fn21455(m, l0, 8916443, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	goto a
L:
	F = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if F <= 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[370]))
	if 0 < G {
		goto M
	}
	goto a
d:
	return
C:
	e = 9223372036854775807
	goto f
D:
	e = int64(-9223372036854775807 - 1)
	goto f
w:
	n = 9223372036854775807
	goto e
x:
	n = int64(-9223372036854775807 - 1)
	goto e
y:
	o = 1
	goto z
A:
	L = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if L <= 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[370]))
	if 0 < N {
		goto B
	}
	goto a
s:
	S = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if S <= 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[370]))
	if 0 < T {
		goto t
	}
	goto a
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[371])))
	z = V
	goto v
}
func Fn21704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, h, s, i, j, k, t, u, v, J, l, w, x, y, z, A int32
	var B, C, K int32
	var L, N, o, O, P, b, c, Q, R, S, d, e, T, U, V, D int64
	var E, F, f, n, g, W, X, Y, Z, G, p, aa, ab, q, ac, H int64
	var I int64
	r = l0 + 1072
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(r)))
	o = L - N
	if 9223372036853 < o {
		goto e
	}
	if o < -9223372036853 {
		goto f
	}
	O = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
	P = int64(*(*int32)(unsafe.Add(a, uint32(r)+8)))
	b = O + o*1000000 - P
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+1360)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l0)+1200))
	if 0 < b {
		goto g
	}
	D = 1000000
	E = c * D
	*(*int64)(unsafe.Add(a, uint32(l0)+1208)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	f = F
	n = E
	g = F * D
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+1104)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1520))
	if h == 0 {
		goto h
	}
	i = l0 + 1472
	j = base.I32_rem_u_s(h, int32(6))
	if j != 0 {
		goto i
	}
	k = 5
j:
	t = i + k<<3
	W = *(*int64)(unsafe.Add(a, uint32(t)))
	if 1000000 <= b-W {
		goto k
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if J&2 == 0 {
		goto l
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0)+1304))
	if X == 0 {
		goto m
	}
n:
	l = k
	w = h
o:
	x = l << 3
	Y = *(*int64)(unsafe.Add(a, uint32(i+x)))
	y = l + 1
	if uint32(y) < 6 {
		goto p
	}
	z = l - 5
q:
	if 6 <= uint32(w) {
		goto r
	}
	A = 0
s:
	B = A << 3
	Z = *(*int64)(unsafe.Add(a, uint32(i+B)))
	G = Y - Z
	if G <= 1 {
		goto t
	}
	p = G
u:
	C = l0 + 1424
	aa = *(*int64)(unsafe.Add(a, uint32(C+x)))
	ab = *(*int64)(unsafe.Add(a, uint32(B+C)))
	q = aa - ab
	if 9223372036855 <= q {
		goto v
	}
	ac = base.I64_div_s(q*1000000, p)
	H = ac
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+1304)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+1352))
	if I < 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if K&2 != 0 {
		goto b
	}
	if 1000000 <= b-I {
		goto b
	}
	return 0
e:
	b = 9223372036854775807
	goto c
f:
	b = int64(-9223372036854775807 - 1)
	goto c
g:
	if c <= 9223372036853 {
		goto x
	}
	if uint64(b) < 1000000 {
		d = 9223372036854775807
		goto d
	}
	R = base.I64_div_u_s(b, int64(1000000))
	S = base.I64_div_u_s(c, R)
	d = S
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+1208)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	if e <= 9223372036853 {
		goto y
	}
	if uint64(b) < 1000000 {
		f = e
		n = d
		g = 9223372036854775807
		goto a
	}
	U = base.I64_div_u_s(b, int64(1000000))
	V = base.I64_div_u_s(e, U)
	f = e
	n = d
	g = V
	goto a
x:
	Q = base.I64_div_s(c*1000000, b)
	d = Q
	goto d
y:
	T = base.I64_div_s(e*1000000, b)
	f = e
	n = d
	g = T
	goto a
h:
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+1472)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+1352)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+1424)) = c + f
	*(*int64)(unsafe.Add(a, uint32(l0)+1304)) = g + n
	return s
i:
	k = j - 1
	goto j
k:
	u = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1520)) = u
	v = j << 3
	*(*int64)(unsafe.Add(a, uint32(l0+v)+1424)) = c + f
	*(*int64)(unsafe.Add(a, uint32(v+i))) = b
	l = j
	w = u
	goto o
l:
	return 0
m:
	*(*int64)(unsafe.Add(a, uint32(t))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+k<<3+1424))) = c + f
	goto n
p:
	z = y
	goto q
r:
	A = z
	goto s
t:
	p = 1
	goto u
v:
	H = base.I64_trunc_sat_f64_s(base.F64_div(base.F64_mul(base.F64_convert_i64_u(q), float64(1e+06)), base.F64_convert_i64_u(p)))
	goto w
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+1352)) = b
	return 1
}
func Fn21743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var K, L, c, N, t, O, P, f, Q, R, j, S, T, u, U, V int32
	var g, v, k, W, X, w, Y, x, y, z, d, h, Z, l, aa, ab int32
	var A, ac, B, i, C, n, ad, ae, D, af, E, F, G, o, H, I int32
	var p, ag, ah, ai, aj, ak, J, q, al, am, an, ao, r, ap, aq, ar int32
	var as, e, s, at, au, av, aw, b, ax int32
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = Fn21941(m, N, 8673079)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if t == 0 {
		goto h
	}
	if l2&1 == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t)+116)))
	if P != 65 {
		goto d
	}
	if l4 == 0 {
		o = l3
		goto e
	}
	f = l2 & -129
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Q == 1 {
		goto i
	}
j:
	g = Fn27941(m, l3, 13, l4)
	a = m.M
	if g == 0 {
		H = l3
		I = l4
		goto f
	}
	v = g - l3
	if l3 != g {
		goto k
	}
l:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(x)
	y = g + x
	z = l4 + (v ^ -1)
	if z == 0 {
		o = y
		goto e
	}
	d = y
	h = z
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z != 10 {
		goto n
	}
o:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(B)
	i = Fn27941(m, d, 13, h)
	a = m.M
	if i == B {
		H = d
		I = h
		goto f
	}
	C = i - d
	if d != i {
		goto p
	}
q:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	F = i + E
	G = h + (C ^ -1)
	if G != 0 {
		d = F
		h = G
		goto m
	}
	o = F
e:
	if l2&128 != 0 {
		goto r
	}
	b = 0
a:
	ax = m.G0
	m.G0 = ax + 32
	return b
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
h:
	b = 2
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s == 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, s, l2, l3, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	b = av
	goto a
c:
	b = e
	goto a
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ak == 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r == 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, r, l2, o, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	e = ar
	goto c
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p == 0 {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, p, l2, H, I)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	b = ai
	goto a
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if R != 10 {
		goto w
	}
x:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(V)
	goto j
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	u = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, j, f, 23804436, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if u != 0 {
		e = u
		goto c
	}
	goto x
y:
	b = 23
	goto a
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	w = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, k, f, l3, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if w != 0 {
		e = w
		goto c
	}
	goto l
z:
	b = 23
	goto a
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	A = m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l, f, 23804436, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if A != 0 {
		e = A
		goto c
	}
	goto o
A:
	b = 23
	goto a
p:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	D = m.T0[ae].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, n, f, d, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if D != 0 {
		e = D
		goto c
	}
	goto q
B:
	b = 23
	goto a
v:
	b = 23
	goto a
t:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(J)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == J {
		goto C
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	an = m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, q, l2, 23804436, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	b = an
	goto a
C:
	b = 23
	goto a
u:
	b = 23
	goto a
s:
	b = 23
	goto a
}
func Fn21846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, O, b, g, P, Q, l, u, v, d, h, n, R, w, x, y int32
	var z, S, T, o, U, A, p, j, V, W, X, Y, B, Z, aa, ab int32
	var ac, ad, ae, q, C, D, e, i, r, af, E, F, G, H, ag, ah int32
	var s, ai, I, t, k, aj, ak, al, am, J, an, ao, ap, aq, ar, as int32
	var at, K, L, au, av, N, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var c int32
	f = 0
	O = m.G0
	b = O - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
		c = f
	}
b:
	m.G0 = b + 80
	return c
m:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	aF = aE & 254
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(aF)
	c = f
	goto b
l:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	aD = aC & 247
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(aD)
	c = f
	goto b
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if P&4 == 0 {
		c = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if Q != 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if ae != 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if as == 14623 {
		goto p
	}
q:
	Fn21447(m, l0, 8835686, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = 65
	goto b
j:
	c = 0
	goto b
n:
	l = b + 72
	u = 0
	v = 16402
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(u)
	if l0 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+84)))
	if h == 0 {
		goto r
	}
	n = h << 1
s:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(n+(d+84)))))
	if v == R {
		goto d
	}
	w = n - 2
	if w != 0 {
		n = w
		goto s
	}
	if 14 < uint32(h) {
		goto d
	}
	x = h
t:
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(d+x<<(uint(y)%32))+86)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	z = h + y
	*(*uint16)(unsafe.Add(a, uint32(d)+84)) = uint16(z)
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(z)
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	o = m.T0[T].(func(*base.Module, int32, int64, int32) int32)(m, S, 0, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = b + 72
	p = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if p == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	if j == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V != 764702 {
		goto e
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(j)+84)))
	if uint32(W) < uint32(p) {
		goto e
	}
	X = p - 1
	*(*uint16)(unsafe.Add(a, uint32(j)+84)) = uint16(X)
e:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if Y&8 == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if B != 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, _consts[372]))
	if ab <= 0 {
		goto f
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	Fn21456(m, l0, 8959729, b - -64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	if o == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	Fn21447(m, l0, 8954721, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = 65
	goto b
r:
	x = u
	goto t
a:
	return 0
u:
	Z = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if Z <= 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, _consts[372]))
	if 0 < aa {
		goto v
	}
	goto f
o:
	q = b + 72
	C = 0
	D = 16400
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(C)
	if l0 == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto g
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	if i == 0 {
		goto w
	}
	r = i << 1
x:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(r+(e+84)))))
	if D == af {
		goto g
	}
	E = r - 2
	if E != 0 {
		r = E
		goto x
	}
	if 14 < uint32(i) {
		goto g
	}
	F = i
y:
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(e+F<<(uint(G)%32))+86)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	H = i + G
	*(*uint16)(unsafe.Add(a, uint32(e)+84)) = uint16(H)
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(H)
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	s = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	I = b + 72
	t = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if t == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	if k == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if aj != 764702 {
		goto h
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(k)+84)))
	if uint32(ak) < uint32(t) {
		goto h
	}
	al = t - 1
	*(*uint16)(unsafe.Add(a, uint32(k)+84)) = uint16(al)
h:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if am&8 == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if J != 0 {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, _consts[372]))
	if ap <= 0 {
		goto i
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	Fn21456(m, l0, 8959690, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
i:
	if s == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	Fn21447(m, l0, 8954688, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = 65
	goto b
w:
	F = C
	goto y
z:
	an = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if an <= 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, _consts[372]))
	if 0 < ao {
		goto A
	}
	goto i
p:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	K = 0
	L = Fn27908(m, at, K, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if av&8 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if N != 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, _consts[372]))
	if ay <= 0 {
		goto c
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	az = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	Fn21456(m, l0, 9240751, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	if L != -1 {
		c = f
		goto b
	}
	goto q
B:
	aw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aw <= 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[372]))
	if 0 < ax {
		goto C
	}
	goto c
	goto c
}
func Fn22508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, ae, af, ag, ah, ai, aj, q, r, s, e, t, u, v, w, x int32
	var g, ak, f, al, H, I, am, an, ao, ap, aq, y, z, A, B, C int32
	var h, J, i, j, k, d, D, K, L, ar, c, as, l, N, O, at int32
	var au, n, P, av, aw, E, ax, ay, Q, az, aA, aB, aC, R, F, S int32
	var T, U, V, W, X, Y, Z, aa, o, ab, aD, p, aE, ac, ad, aF int32
	var aG, aH, aI, aJ, G int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		ae = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		af = *(*int32)(unsafe.Add(a, uint32(ae&3<<2)+uint32(_consts[373])))
		ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ai = *(*int32)(unsafe.Add(a, uint32(l1)))
		aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		q = l2
		r = l3
		s = l4
		e = af
		t = aj
		for {
			u = q << 2
			v = *(*int32)(unsafe.Add(a, uint32(ag+u)))
			w = *(*int32)(unsafe.Add(a, uint32(u+ah)))
			x = *(*int32)(unsafe.Add(a, uint32(u+ai)))
			g = *(*int32)(unsafe.Add(a, uint32(r)))
			if g&3 != 0 {
				ak = int32(*(*int16)(unsafe.Add(a, uint32(w))))
				f = 1
				al = int32(*(*uint16)(unsafe.Add(a, uint32(b+e&254+ak<<(uint(f)%32)))))
				H = 3
				I = b + e&255<<(uint(f)%32)
				am = int32(*(*int16)(unsafe.Add(a, uint32(x))))
				an = int32(*(*uint16)(unsafe.Add(a, uint32(I+am<<(uint(f)%32)))))
				ao = int32(*(*int16)(unsafe.Add(a, uint32(v))))
				ap = int32(*(*int16)(unsafe.Add(a, uint32(I+ao<<(uint(f)%32)))))
				aq = al<<(uint(H)%32)&2016 | an<<8&63488 | int32(uint32(ap)>>(uint(H)%32))
				*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aq)
				y = 2
				z = v + y
				A = w + y
				B = x + y
				C = g + 4
				h = t - f
			} else {
				z = v
				A = w
				B = x
				C = g
				h = t
			}
			J = int32(uint32(h) >> 1)
			if J != 0 {
				i = z
				j = A
				k = B
				d = e
				D = C
				K = J
				for {
					L = 254
					ar = int32(*(*int16)(unsafe.Add(a, uint32(j))))
					c = 1
					as = int32(*(*uint16)(unsafe.Add(a, uint32(b+d&L+ar<<(uint(c)%32)))))
					l = 3
					N = 2016
					O = b + d&255<<(uint(c)%32)
					at = int32(*(*int16)(unsafe.Add(a, uint32(k))))
					au = int32(*(*uint16)(unsafe.Add(a, uint32(O+at<<(uint(c)%32)))))
					n = 8
					P = 63488
					av = int32(*(*int16)(unsafe.Add(a, uint32(i))))
					aw = int32(*(*int16)(unsafe.Add(a, uint32(O+av<<(uint(c)%32)))))
					E = 2
					ax = int32(*(*int16)(unsafe.Add(a, uint32(j+E))))
					ay = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(d)>>(uint(n)%32))&L+ax<<(uint(c)%32)))))
					Q = b + int32(uint32(d)>>7)&510
					az = int32(*(*int16)(unsafe.Add(a, uint32(k+E))))
					aA = int32(*(*uint16)(unsafe.Add(a, uint32(Q+az<<(uint(c)%32)))))
					aB = int32(*(*int16)(unsafe.Add(a, uint32(i+E))))
					aC = int32(*(*int16)(unsafe.Add(a, uint32(Q+aB<<(uint(c)%32)))))
					R = 16
					*(*int32)(unsafe.Add(a, uint32(D))) = as<<(uint(l)%32)&N | au<<(uint(n)%32)&P | int32(uint32(aw)>>(uint(l)%32)) | (ay<<(uint(l)%32)&N|aA<<(uint(n)%32)&P|int32(uint32(aC)>>(uint(l)%32)))<<(uint(R)%32)
					F = 4
					S = i + F
					T = j + F
					U = k + F
					V = D + n
					W = base.I32_rotl(d, R)
					X = K - c
					if X != 0 {
						i = S
						j = T
						k = U
						d = W
						D = V
						K = X
						continue
					}
					break
					break
				}
				Y = S
				Z = T
				aa = U
				o = W
				ab = V
			} else {
				Y = z
				Z = A
				aa = B
				o = e
				ab = C
			}
			if h&1 != 0 {
				aD = int32(*(*int16)(unsafe.Add(a, uint32(Z))))
				p = 1
				aE = int32(*(*uint16)(unsafe.Add(a, uint32(b+o&254+aD<<(uint(p)%32)))))
				ac = 3
				ad = b + o&255<<(uint(p)%32)
				aF = int32(*(*int16)(unsafe.Add(a, uint32(aa))))
				aG = int32(*(*uint16)(unsafe.Add(a, uint32(ad+aF<<(uint(p)%32)))))
				aH = int32(*(*int16)(unsafe.Add(a, uint32(Y))))
				aI = int32(*(*int16)(unsafe.Add(a, uint32(ad+aH<<(uint(p)%32)))))
				aJ = aE<<(uint(ac)%32)&2016 | aG<<8&63488 | int32(uint32(aI)>>(uint(ac)%32))
				*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(aJ)
			} else {
			}
			G = 1
			if uint32(G) < uint32(s) {
				q = q + G
				r = r + 4
				s = s - G
				e = o
				t = h
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, ae, af, ag, ah, ai, aj, q, r, s, e, t, u, v, w, x int32
	var g, ak, f, al, H, I, am, an, ao, ap, aq, y, z, A, B, C int32
	var h, J, i, j, k, d, D, K, l, L, E, ar, c, as, n, N int32
	var O, at, au, P, av, aw, Q, ax, ay, R, az, aA, aB, aC, F, S int32
	var T, U, V, W, X, Y, Z, aa, o, ab, aD, p, aE, ac, ad, aF int32
	var aG, aH, aI, aJ, G int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		ae = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		af = *(*int32)(unsafe.Add(a, uint32(ae&3<<2)+uint32(_consts[374])))
		ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		ai = *(*int32)(unsafe.Add(a, uint32(l1)))
		aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		q = l2
		r = l3
		s = l4
		e = af
		t = aj
		for {
			u = q << 2
			v = *(*int32)(unsafe.Add(a, uint32(ag+u)))
			w = *(*int32)(unsafe.Add(a, uint32(u+ah)))
			x = *(*int32)(unsafe.Add(a, uint32(u+ai)))
			g = *(*int32)(unsafe.Add(a, uint32(r)))
			if g&3 != 0 {
				ak = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
				f = 1
				al = int32(*(*uint16)(unsafe.Add(a, uint32(b+e&254+ak<<(uint(f)%32)))))
				H = 3
				I = b + e&255<<(uint(f)%32)
				am = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
				an = int32(*(*uint16)(unsafe.Add(a, uint32(I+am<<(uint(f)%32)))))
				ao = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
				ap = int32(*(*uint16)(unsafe.Add(a, uint32(I+ao<<(uint(f)%32)))))
				aq = al<<(uint(H)%32)&2016 | an<<8&63488 | int32(uint32(ap)>>(uint(H)%32))
				*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aq)
				y = 2
				z = v + y
				A = w + y
				B = x + y
				C = g + 4
				h = t - f
			} else {
				z = v
				A = w
				B = x
				C = g
				h = t
			}
			J = int32(uint32(h) >> 1)
			if J != 0 {
				i = z
				j = A
				k = B
				d = e
				D = C
				K = J
				for {
					l = 8
					L = 254
					E = 2
					ar = int32(*(*uint16)(unsafe.Add(a, uint32(j+E))))
					c = 1
					as = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(d)>>(uint(l)%32))&L+ar<<(uint(c)%32)))))
					n = 3
					N = 2016
					O = b + int32(uint32(d)>>7)&510
					at = int32(*(*uint16)(unsafe.Add(a, uint32(k+E))))
					au = int32(*(*uint16)(unsafe.Add(a, uint32(O+at<<(uint(c)%32)))))
					P = 63488
					av = int32(*(*uint16)(unsafe.Add(a, uint32(i+E))))
					aw = int32(*(*uint16)(unsafe.Add(a, uint32(O+av<<(uint(c)%32)))))
					Q = 16
					ax = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
					ay = int32(*(*uint16)(unsafe.Add(a, uint32(b+d&L+ax<<(uint(c)%32)))))
					R = b + d&255<<(uint(c)%32)
					az = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
					aA = int32(*(*uint16)(unsafe.Add(a, uint32(R+az<<(uint(c)%32)))))
					aB = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
					aC = int32(*(*uint16)(unsafe.Add(a, uint32(R+aB<<(uint(c)%32)))))
					*(*int32)(unsafe.Add(a, uint32(D))) = (as<<(uint(n)%32)&N|au<<(uint(l)%32)&P|int32(uint32(aw)>>(uint(n)%32)))<<(uint(Q)%32) | (ay<<(uint(n)%32)&N | aA<<(uint(l)%32)&P | int32(uint32(aC)>>(uint(n)%32)))
					F = 4
					S = i + F
					T = j + F
					U = k + F
					V = D + l
					W = base.I32_rotl(d, Q)
					X = K - c
					if X != 0 {
						i = S
						j = T
						k = U
						d = W
						D = V
						K = X
						continue
					}
					break
					break
				}
				Y = S
				Z = T
				aa = U
				o = W
				ab = V
			} else {
				Y = z
				Z = A
				aa = B
				o = e
				ab = C
			}
			if h&1 != 0 {
				aD = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
				p = 1
				aE = int32(*(*uint16)(unsafe.Add(a, uint32(b+o&254+aD<<(uint(p)%32)))))
				ac = 3
				ad = b + o&255<<(uint(p)%32)
				aF = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
				aG = int32(*(*uint16)(unsafe.Add(a, uint32(ad+aF<<(uint(p)%32)))))
				aH = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
				aI = int32(*(*uint16)(unsafe.Add(a, uint32(ad+aH<<(uint(p)%32)))))
				aJ = aE<<(uint(ac)%32)&2016 | aG<<8&63488 | int32(uint32(aI)>>(uint(ac)%32))
				*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(aJ)
			} else {
			}
			G = 1
			if uint32(G) < uint32(s) {
				q = q + G
				r = r + 4
				s = s - G
				e = o
				t = h
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn23511(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, p, q, r, B, g, C, ai, D, s, t, d, E, h int32
	var F, aj, G, ak, i, al, am, H, I, J, an, K, L, N, j, c int32
	var O, u, v, P, Q, k, R, S, T, l, w, x, U, V, ao, ap int32
	var W, X, Y, Z, aa, y, z, ab, n, A, ac, aq, ad, ae, af, ag int32
	var o, ah int32
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if e <= f {
		goto e
	}
	p = e - f
	q = p + b
	if 128 < q {
		goto a
	}
	if b <= 0 {
		goto b
	}
	if b&3 == 0 {
		goto f
	}
	r = 2
	B = b & 3
	g = l0 + b<<(uint(r)%32)
	C = B
g:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g+(e<<(uint(r)%32)-f<<(uint(r)%32))))) = ai
	D = C - 1
	if D != 0 {
		g = g - 4
		C = D
		goto g
	}
	s = b - B
h:
	if uint32(b) < 4 {
		goto b
	}
	t = 2
	d = s<<(uint(t)%32) + l0 - 12
	E = s + 4
i:
	h = d + (e<<(uint(t)%32) - f<<(uint(t)%32))
	F = 12
	aj = *(*int32)(unsafe.Add(a, uint32(d+F)))
	*(*int32)(unsafe.Add(a, uint32(h+F))) = aj
	G = 8
	ak = *(*int32)(unsafe.Add(a, uint32(d+G)))
	*(*int32)(unsafe.Add(a, uint32(h+G))) = ak
	i = 4
	al = *(*int32)(unsafe.Add(a, uint32(d+i)))
	*(*int32)(unsafe.Add(a, uint32(h+i))) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	H = E - i
	if i < H {
		d = d - 16
		E = H
		goto i
	}
b:
	I = p << 2
	if I != 0 {
		goto j
	}
k:
	J = e - p
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(J)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(q)
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	K = q
	L = J
	N = an
l:
	j = base.I32_extend16_s(L)
	c = base.I32_extend16_s(K)
	O = j + c
	u = base.I32_extend16_s(N)
	v = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	P = u + v
	if P < O {
		goto m
	}
	Q = P
n:
	if 128 <= Q-j {
		goto a
	}
	k = u - j
	if k <= c {
		goto c
	}
	R = (k - c) << 2
	if R == 0 {
		goto c
	}
	base.MemoryFill(m, l0+c<<2+4, int32(0), R)
c:
	if v <= 0 {
		o = k
		goto d
	}
	S = 2
	T = 4
	l = u<<(uint(S)%32) - j<<(uint(S)%32) + l0 + T
	w = l1 + T
	x = k
	U = 0
	V = v
o:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if x < c {
		goto p
	}
	W = 0
q:
	X = ao + (W + U)
	*(*int32)(unsafe.Add(a, uint32(l))) = X & 268435455
	Y = 4
	Z = l + Y
	aa = 1
	y = x + aa
	z = int32(uint32(X) >> 28)
	ab = V - aa
	if ab != 0 {
		l = Z
		w = w + Y
		x = y
		U = z
		V = ab
		goto o
	}
	if z == 0 {
		o = y
		goto d
	}
	n = Z
	A = y
	ac = z
r:
	if A < c {
		goto s
	}
	ad = 0
t:
	ae = ad + ac
	*(*int32)(unsafe.Add(a, uint32(n))) = ae & 268435455
	af = A + 1
	ag = int32(uint32(ae) >> 28)
	if ag != 0 {
		n = n + 4
		A = af
		ac = ag
		goto r
	}
	o = af
d:
	if c < o {
		goto u
	}
	ah = c
v:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ah)
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = b
	L = e
	N = f
	goto l
f:
	s = b
	goto h
j:
	base.MemoryFill(m, l0+4, int32(0), I)
	goto k
m:
	Q = O
	goto n
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	W = ap
	goto q
s:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = aq
	goto t
u:
	ah = o
	goto v
}
func Fn24109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, Y, b, Z, aa, B, C, D, E, e, k, o, d, f, ab, F int32
	var p, ac, ad, G, ae, af, ag, ah, ai, H, I, q, r, aj, ak, l int32
	var g, h, J, K, s, n, c, L, i, al, N, O, am, an, ao, t int32
	var ap, aq, ar, as, at, au, av, aw, ax, P, Q, u, v, ay, az, w int32
	var x, R, S, y, z int32
	var aA, aB, T, U, V, aC, aD int64
	var W, j, X float64
	_, _, _, _ = ah, aj, aw, ay
	A = 0
	Y = m.G0
	b = Y - 128
	m.G0 = b
	Fn23188(m, l6, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 63 < l5 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if B < 0 {
		goto i
	}
	C = B >> 5
j:
	if C == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -4294967296
	D = 23988876
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aA
	E = l5 + 1
	e = l4
	k = l0 + 80
	o = 0
	d = A
	f = -1
k:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if ab == 0 {
		l = e
		g = d
		h = f
		goto c
	}
	F = int32(1) << (uint(o) % 32)
	if e&F != 0 {
		l = e
		g = d
		h = f
		goto c
	}
	p = Fn23174(m, b+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	G = int32(int64(e) | int64(F))
	ae = Fn24218(m, ad, l1, b+104, 0, l3, G, E, p)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		q = d
		r = f
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag <= d {
		q = d
		r = f
		goto d
	}
	ah = Fn23178(m, l6, p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	q = H
	r = I
d:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aB
	aj = Fn23181(m, p)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = G
	g = q
	h = r
c:
	J = o + 1
	if J != 6 {
		e = l
		k = k + 4
		o = J
		d = g
		f = h
		goto k
	}
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(l3)&9223372036854775807)) == 0 {
		goto l
	}
	V = 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s <= 0 {
		y = g
		z = h
		goto e
	}
	n = s<<2 - 4
	c = g
	L = s + 1
	i = h
n:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if N < 0 {
		goto o
	}
	O = N >> 5
p:
	if O <= c {
		y = c
		z = i
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if am == 0 {
		goto q
	}
f:
	t = Fn23174(m, b+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+n)))
	as = int32(*(*int8)(unsafe.Add(a, uint32(l0)+120)))
	at = Fn24218(m, ar, l1, b+104, as, l3, l, E, t)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		u = c
		v = i
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av <= c {
		u = c
		v = i
		goto g
	}
	aw = Fn23178(m, l6, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	u = P
	v = Q
g:
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aD
	ay = Fn23181(m, t)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	w = u
	x = v
r:
	R = 1
	S = L - R
	if uint32(R) < uint32(S) {
		n = n - 4
		c = w
		L = S
		i = x
		goto n
	}
	y = w
	z = x
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
b:
	m.G0 = b + 128
	return
a:
	return
i:
	C = aa
	goto j
l:
	W = float64(-1.8014398509481984e+16)
	if base.F64_lt(l3, W) != 0 {
		j = W
		goto h
	}
	if base.F64_gt(l3, float64(1.8014398509481984e+16)) == 0 {
		j = l3
		goto h
	}
	j = float64(1.8014398509481984e+16)
h:
	K = base.F64_lt(j, float64(0))
	if K != 0 {
		goto s
	}
	X = j
t:
	T = base.I64_trunc_sat_f64_s(base.F64_floor(X))
	if K != 0 {
		goto u
	}
	U = T
v:
	V = U
	goto m
s:
	X = base.F64_neg(j)
	goto t
u:
	U = 0 - T
	goto v
o:
	O = al
	goto p
q:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ao = *(*int32)(unsafe.Add(a, uint32(an+n)))
	aC = *(*int64)(unsafe.Add(a, uint32(ao)))
	if V <= aC {
		w = c
		x = i
		goto r
	}
	goto f
	goto f
}
func Fn24216(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var X, ba, b, bb, Y, e, c, bc, Z, bd, be, t, i, u, j, bf int32
	var bg, v, bh, k, aa, ab, w, ac, ad, ae, af, ag, ah, d, x, ai int32
	var bi, aj, y, ak, al, h, am, z, an, l, bj, bk, A, bl, n, ao int32
	var ap, B, aq, ar, as, at, au, av, o, aw, ax, ay, bm, bn, az, aA int32
	var C, aB, bo, f, bp, aC, D, p, aD, aE, E, aF, F, aG, G, H int32
	var bq, br, I, bs, aH, aI, bt, bu, bv, bw, aJ, bx, aK, aL, aM, J int32
	var aN, by, K, bz, aO, aP, bA, bB, bC, bD, L, bE, g, bF, aQ, N int32
	var q, O, aR, aS, aT, P, aU, Q, R, bG, bH, S, bI, aV, aW, bJ int32
	var bK, bL, bM, bN, aX, aY, bO, aZ, a0, T, U, r, bP, a1, bQ, bR int32
	var bS, s, bT, a2, bU, bV, bW int32
	var a3, V, W, a4, a5, a6, a7, a8, a9, bX int64
	_, _, _, _, _, _, _, _, _ = bd, bq, bt, bv, bA, bC, bG, bJ, bL
	X = 0
	ba = m.G0
	b = ba + -64
	m.G0 = b
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if Y < X {
		goto f
	}
	e = Y >> 5
g:
	c = l0 + 16
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bc == 0 {
		goto h
	}
	t = -1
	i = e & (e >> 31)
	u = e - i
	j = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if j&1 != 0 {
		d = t
		goto b
	}
	bf = int32(*(*uint16)(unsafe.Add(a, _consts[375])))
	if bf == 0 {
		d = t
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j&2 != 0 {
		goto i
	}
	v = bg
j:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j < 0 {
		goto k
	}
	k = j >> 5
l:
	if i < k {
		goto m
	}
	aa = k
n:
	ab = 0
	if ab <= i {
		goto o
	}
	w = ab
p:
	ac = k - w
	if u < ac {
		goto q
	}
	ad = ac
r:
	ae = 0
	if ae <= u {
		goto s
	}
	af = ae
t:
	ag = Fn26890(m, v+w<<1, af, 23927194, t)
	a = m.M
	if ag != 0 {
		goto u
	}
	ah = -1
v:
	d = ah
b:
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	ai = x >> 5
	if d < 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x < 0 {
		goto x
	}
	y = ai
y:
	if d < y {
		goto z
	}
	ak = y
A:
	al = aj
	h = ak
B:
	if x < 0 {
		goto C
	}
	am = ai
D:
	z = am - h
	an = -1
	l = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if l&1 != 0 {
		o = an
		goto c
	}
	bj = int32(*(*uint16)(unsafe.Add(a, _consts[376])))
	if bj == 0 {
		o = an
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l&2 != 0 {
		goto E
	}
	A = bk
F:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l < 0 {
		goto G
	}
	n = l >> 5
H:
	if h < n {
		goto I
	}
	ao = n
J:
	ap = 0
	if ap <= h {
		goto K
	}
	B = ap
L:
	aq = n - B
	if z < aq {
		goto M
	}
	ar = aq
N:
	as = 0
	if as <= z {
		goto O
	}
	at = as
P:
	au = Fn26890(m, A+B<<1, at, 23927200, -1)
	a = m.M
	if au != 0 {
		goto Q
	}
	av = -1
R:
	o = av
c:
	aw = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	ax = 0
	ay = 5
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	az = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if az < ax {
		goto S
	}
	aA = az >> (uint(ay) % 32)
T:
	if o < aA-1 {
		goto U
	}
V:
	if aw < ax {
		goto W
	}
	aJ = aw >> (uint(ay) % 32)
X:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if aK == 0 {
		goto Y
	}
	a3 = base.I64_extend_i32_u(aK)
	if aL&1 != 0 {
		goto Z
	}
	V = 1
aa:
	aM = int32(uint32(aL) >> 1)
	if aM != 0 {
		goto ab
	}
	a8 = V
ac:
	a9 = a8
ad:
	bX = base.I64_div_u_s(l1, a9)
	Fn24230(m, b, bx, base.I32_wrap_i64(bX), l5)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	K = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aO < K {
		goto ae
	}
	aP = aO >> 5
af:
	bA = Fn26684(m, l2, l3, K, b, K, aP)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn26647(m, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if 0 < d {
		goto ag
	}
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aX < 0 {
		goto ai
	}
	aY = aX >> 5
aj:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aZ < 0 {
		goto ak
	}
	a0 = aZ >> 5
al:
	T = aY + aJ - a0
	U = d
am:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if r != 0 {
		goto an
	}
ao:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s != 0 {
		goto ap
	}
aq:
	m.G0 = b - -64
	return
f:
	e = bb
	goto g
h:
	Z = 0
	bd = Fn26684(m, l2, l3, Z, c, Z, e)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		T = X
		U = e
		goto am
	}
a:
	return
i:
	v = l0 + 22
	goto j
k:
	k = bh
	goto l
m:
	aa = i
	goto n
o:
	w = aa
	goto p
q:
	ad = u
	goto r
s:
	af = ad
	goto t
u:
	ah = (ag - v) >> 1
	goto v
w:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	al = bi
	h = 0
	goto B
x:
	y = aj
	goto y
z:
	ak = d
	goto A
C:
	am = al
	goto D
E:
	A = l0 + 22
	goto F
G:
	n = bl
	goto H
I:
	ao = h
	goto J
K:
	B = ao
	goto L
M:
	ar = z
	goto N
O:
	at = ar
	goto P
Q:
	av = (au - A) >> 1
	goto R
S:
	aA = bn
	goto T
U:
	C = o + 2
	aB = 2147483647
	bo = m.G0
	f = bo - 16
	m.G0 = f
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	D = base.I32_extend16_s(aC)
	if D < 0 {
		goto ar
	}
	p = D >> 5
as:
	if C < p {
		goto at
	}
	aD = p
au:
	aE = 0
	if aE <= C {
		goto av
	}
	E = aE
aw:
	if aC&17 == 0 {
		goto ax
	}
ay:
	G = -2
	H = l0 + 22
d:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H + E<<1
	bq = Fn26636(m, b, 0, f+12, G)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = br
	m.G0 = f + 16
	I = 0
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aH = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aH < I {
		goto az
	}
	aI = aH >> 5
aA:
	bt = Fn26684(m, l2, l3, I, b, I, aI)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn26647(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto V
ar:
	p = bp
	goto as
at:
	aD = C
	goto au
av:
	E = aD
	goto aw
ax:
	aF = p - E
	if aB < aF {
		goto aB
	}
	F = aF
aC:
	if D&2 != 0 {
		goto aD
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aG != 0 {
		G = F
		H = aG
		goto d
	}
	goto ay
aB:
	F = aB
	goto aC
aD:
	G = F
	H = l0 + 22
	goto d
az:
	aI = bs
	goto aA
W:
	aJ = bm
	goto X
Y:
	a9 = 0
	goto ad
Z:
	V = a3
	goto aa
ab:
	J = aM
	W = a3
	a4 = V
aE:
	a5 = W * W
	if J&1 != 0 {
		goto aF
	}
	a6 = 1
aG:
	a7 = a6 * a4
	aN = int32(uint32(J)>>1) & 32767
	if aN != 0 {
		J = aN
		W = a5
		a4 = a7
		goto aE
	}
	a8 = a7
	goto ac
aF:
	a6 = a5
	goto aG
ae:
	aP = bz
	goto af
ag:
	L = 0
	bE = m.G0
	g = bE - 16
	m.G0 = g
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	N = base.I32_extend16_s(aQ)
	if N < L {
		goto aH
	}
	q = N >> 5
aI:
	if L < q {
		goto aJ
	}
	O = q
aK:
	if aQ&17 == 0 {
		goto aL
	}
aM:
	Q = -2
	R = l0 + 22
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R + O<<1
	bG = Fn26636(m, b, 0, g+12, Q)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bH
	m.G0 = g + 16
	S = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aV < S {
		goto aN
	}
	aW = aV >> 5
aO:
	bJ = Fn26684(m, l2, l3, S, b, S, aW)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = Fn26647(m, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto ah
aH:
	q = bF
	goto aI
aJ:
	O = L
	goto aK
aL:
	aR = q - O
	if d < aR {
		goto aP
	}
	aS = aR
aQ:
	aT = 0
	if aT <= d {
		goto aR
	}
	P = aT
aS:
	if N&2 != 0 {
		goto aT
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aU != 0 {
		Q = P
		R = aU
		goto e
	}
	goto aM
aP:
	aS = d
	goto aQ
aR:
	P = aS
	goto aS
aT:
	Q = P
	R = l0 + 22
	goto e
aN:
	aW = bI
	goto aO
ai:
	aY = bN
	goto aj
ak:
	a0 = bO
	goto al
an:
	bP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if U < bP {
		goto aU
	}
	a1 = 0
aV:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+24))
	m.T0[bR].(func(*base.Module, int32, int64, int32, int32, int32, int32))(m, r, l1, l2, l3-a1, l4, l5)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto ao
aU:
	a1 = T
	goto aV
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if U < bT {
		goto aW
	}
	a2 = 0
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+24))
	m.T0[bV].(func(*base.Module, int32, int64, int32, int32, int32, int32))(m, s, l1, l2, l3-a2, l4, l5)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto aq
aW:
	a2 = T
	goto aX
}
func Fn24396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, Q, g, R, w, h, e, S, c, q, r, x, y, z, T, i int64
	var s, U, t, V, A, B, W, u, X, C, Y, Z, D, aa, ab, E int32
	var F, ac, ad, ae, G, k, l, b, H, af, I, J, d, K, ag, L int32
	var ah, N, O, P, n, o, p, v, ai, aj, f int32
	_, _, _ = ad, ag, ah
	j = 0
	s = 0
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s < U {
		f = s
		goto a
	}
	if l2 == 1280 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if l1 < 0 {
		c = j
		goto d
	}
	if C <= l1 {
		c = j
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	S = *(*int64)(unsafe.Add(a, uint32(Y+l1<<3)))
	c = S
d:
	if 1278 < uint32(l2-1) {
		G = s
		goto e
	}
	Z = base.B2i32(l3 == 1)
	if l3 == 1 {
		goto k
	}
	q = 32
l:
	if c&q != 0 {
		G = Z
		goto e
	}
	D = l0 + 472
	if l3 == 1 {
		goto m
	}
	r = c
n:
	if l1 < 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aa <= l1 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(ab+l1<<3))) = q | r
f:
	E = int32(uint32(base.I32_wrap_i64(r))>>8) & 1048575
	x = base.I64_extend_i32_s(l3)
	F = Fn24395(m, l0, l1, E, x|base.I64_extend_i32_u(l2)<<48, l4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if l3 == 1 {
		goto o
	}
	y = 0
p:
	ad = Fn24395(m, l0, F, E, y|x|360287970189639680, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	return F
a:
	return f
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if l1 < 0 {
		g = j
		goto g
	}
	if t <= l1 {
		g = j
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	Q = *(*int64)(unsafe.Add(a, uint32(V+l1<<3)))
	g = Q
g:
	A = base.I32_wrap_i64(g)
	if l3 <= A&3 {
		goto q
	}
	if l3 == 1 {
		goto r
	}
	if g&32 == 0 {
		f = l1
		goto a
	}
s:
	B = int32(uint32(A)>>8) & 1048575
	if B < t {
		goto t
	}
	w = 0
u:
	h = w
b:
	u = int32(uint32(base.I32_wrap_i64(h))>>8) & 1048575
	if t <= u {
		h = 0
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	e = *(*int64)(unsafe.Add(a, uint32(X+u<<3)))
	if e&8 != 0 {
		h = e
		goto b
	}
	if uint64(e) < 360287970189639680 {
		h = e
		goto b
	}
	if l3 < base.I32_wrap_i64(e)&3 {
		h = e
		goto b
	}
	f = u
	goto a
q:
	return l1
r:
	if g&64 != 0 {
		goto s
	}
	f = l1
	goto a
t:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	R = *(*int64)(unsafe.Add(a, uint32(W+B<<3)))
	w = R
	goto u
e:
	k = l1
	z = c
	l = G
v:
	b = int32(uint32(base.I32_wrap_i64(z))>>8) & 1048575
	if b == 0 {
		v = k
		goto h
	}
	H = 0
	if b < C {
		goto w
	}
	i = 0
x:
	I = base.I32_wrap_i64(i) & 3
	if l3 < I {
		n = l
		o = H
		p = b
		goto i
	}
	if uint32(I) < uint32(l3) {
		v = k
		goto h
	}
	if i&8 != 0 {
		n = l
		o = H
		p = b
		goto i
	}
	J = 0
	d = base.I32_wrap_i64(int64(uint64(i) >> 48))
	if uint32(l2) < uint32(d) {
		goto y
	}
	K = J
z:
	ag = base.B2i32(l2 == d)
	if l2 == d {
		goto A
	}
	L = K
B:
	ah = base.B2i32(uint32(d) < uint32(l2))
	if uint32(d) < uint32(l2) {
		goto C
	}
	N = L
D:
	if l2 == d {
		goto E
	}
	O = l
F:
	if uint32(d) < uint32(l2) {
		goto G
	}
	P = k
H:
	n = O
	o = N
	p = P
i:
	if o == 0 {
		k = p
		z = i
		l = n
		goto v
	}
	if o != 3 {
		f = n
		goto a
	}
	v = p
h:
	ai = Fn24395(m, l0, v, b, base.I64_extend_i32_s(l3)|base.I64_extend_i32_u(l2)<<48, l4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	f = ai
	goto a
k:
	q = 64
	goto l
m:
	r = c & -33
	goto n
c:
	return 0
o:
	y = c & 32
	goto p
w:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	T = *(*int64)(unsafe.Add(a, uint32(af+b<<3)))
	i = T
	goto x
y:
	K = 3
	goto z
A:
	L = 1
	goto B
C:
	N = J
	goto D
E:
	O = b
	goto F
G:
	P = b
	goto H
}
func Fn24626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, X, e, Y, o, Z, E, aa, ab, F, ac, ad, ae, b, af, ag int32
	var ah, G, H, ai, aj, y, ak, al, am, an, p, j, ao, ap, I, aq int32
	var ar, J, q, K, d, f, g, k, h, as, at, z, L, au, N, av int32
	var r, O, s, A, aw, i, t, u, ax, B, P, ay, Q, az, aA, aB int32
	var aC, aD, aE, aF, v, l, w, n, R, aG, C, S, T, U, aH, aI int32
	var aJ, aK int32
	var x, V, W, D float64
	_, _ = aB, aE
	c = 0
	X = m.G0
	e = X - 16
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c < Y {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l1 == o {
		p = l1
		j = c
		goto g
	}
	if o == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z-E)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(F-E)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ab == ad {
		p = l1
		j = c
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b = m.T0[ae].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	x = Fn22818(m, l1, l4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ah <= 0 {
		goto m
	}
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	Fn22815(m, b, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	p = b
	j = b
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+104))
	I = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, l4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if J < 0 {
		goto n
	}
	q = J >> 5
o:
	if q <= 0 {
		goto h
	}
	K = l0 + 98
	d = 0
	f = c
	g = c
	k = c
	h = c
p:
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < as {
		C = f
		S = g
		T = h
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if z < 0 {
		goto r
	}
	L = z >> 5
s:
	if uint32(d) < uint32(L) {
		goto t
	}
	r = 65535
u:
	O = 65535
	s = r & O
	A = h & O
	if s == A {
		i = f
		t = g
		goto i
	}
	if f <= 0 {
		i = f
		t = g
		goto i
	}
	Fn24627(m, l0, l2, A, f, I, g, A, l3, p, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = 0
	t = g + 1
i:
	if s == 39 {
		goto v
	}
	if k != 0 {
		goto d
	}
	if 127 < uint32(s) {
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[377]))))
	if aD == 0 {
		goto d
	}
	v = d
	l = i + 1
	w = 0
	n = r
e:
	R = v + 1
	if R < q {
		d = R
		f = l
		g = t
		k = w
		h = n
		goto p
	}
	C = l
	S = t
	T = n
q:
	if C <= 0 {
		goto h
	}
	U = T & 65535
	Fn24627(m, l0, l2, U, C, I, S, U, l3, p, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	if j == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m.T0[aJ].(func(*base.Module, int32))(m, j)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	return l2
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto c
k:
	Fn24609(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
m:
	V = float64(1.838821689216e+17)
	if base.F64_gt(x, V) != 0 {
		goto x
	}
	W = float64(-1.84303902528e+17)
	if base.F64_lt(x, W) != 0 {
		goto y
	}
	ai = Fn25718(m, x)
	a = m.M
	if ai != 0 {
		goto w
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	D = x
	y = aj
j:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = D
	ak = y&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(ak)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	al = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(al)
	goto b
x:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if G&16 != 0 {
		D = V
		y = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
y:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if H&16 != 0 {
		D = W
		y = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto b
n:
	q = ar
	goto o
r:
	L = at
	goto s
t:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if z&2 != 0 {
		goto z
	}
	N = au
A:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+N))))
	r = av
	goto u
z:
	N = K
	goto A
v:
	u = d + 1
	if q <= u {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if B < 0 {
		goto B
	}
	P = B >> 5
C:
	if uint32(P) <= uint32(u) {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B&2 != 0 {
		goto D
	}
	Q = ay
E:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1+Q))))
	if az != 39 {
		goto f
	}
	aA = 39
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(aA)
	aB = Fn26628(m, l2, e+12, 0, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	v = u
	l = i
	w = k
	n = h
	goto e
f:
	v = d
	l = i
	w = base.B2i32(k == 0)
	n = h
	goto e
B:
	P = ax
	goto C
D:
	Q = K
	goto E
d:
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(r)
	aE = Fn26628(m, l2, e+14, 0, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	v = d
	l = i
	w = k
	n = h
	goto e
}
func Fn24742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var H, b, I, J, l, c, K, L, N, n, O, o, p, P, Q, R int32
	var q, g, r, s, t, S, u, h, d, v, T, U, w, e, f, x int32
	var y, i, V, z, j, W, X, A, Y, B, C, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, D, k, aj, ak, al, E, F, am, an, ao, ap int32
	var aq, ar, G int32
	_, _, _, _, _, _, _ = P, Z, ad, ah, ak, an, aq
	H = m.G0
	b = H - 16
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < I {
		goto g
	}
	l = l0 >> 31
	c = l0 ^ l - l
	if l2 == 0 {
		goto c
	}
	if 1000 <= uint32(c) {
		goto h
	}
i:
	K = 90
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if L&1 != 0 {
		goto j
	}
k:
	n = 0
	O = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l5)+4)))
	if o < n {
		goto l
	}
	p = o >> 5
m:
	P = Fn26644(m, l5, n, p, b, 0, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	Fn26629(m, l5)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		goto b
	}
a:
	return
c:
	if 86400000 <= uint32(c) {
		goto n
	}
	q = 3600000
	g = base.I32_div_u_s(c, q)
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	r = c - g*q
	s = 60000
	t = base.I32_div_u_s(r, s)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	S = base.I32_div_u_s((r-t*s)&65535, int32(1000))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	u = 2
	if l4 != 0 {
		goto o
	}
	h = u
p:
	d = base.B2i32(l3 == 0)
	if uint32(d) < uint32(h) {
		goto q
	}
	f = u
r:
	x = 43
	if 0 <= l0 {
		j = x
		goto e
	}
	y = f
	i = b
s:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if V == 0 {
		goto t
	}
	j = 45
e:
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(j)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if W&1 != 0 {
		goto u
	}
v:
	A = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l5)+4)))
	if B < A {
		goto w
	}
	C = B >> 5
x:
	Z = Fn26644(m, l5, A, C, b+14, 0, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = base.I32_div_u_s(c, int32(36000000))
	ac = ab | 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ac)
	ad = Fn26628(m, l5, b+14, 0, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = base.I32_rem_u_s(g, int32(10))
	ag = af | 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ag)
	ah = Fn26628(m, l5, b+14, 0, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if f == 1 {
		goto b
	}
	D = f - 1
	k = b + 4
y:
	if l1 == 0 {
		goto z
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = base.I32_div_s(E, int32(10))
	am = F + 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(am)
	an = Fn26628(m, l5, b+14, 0, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = E - F*10 + 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ap)
	aq = Fn26628(m, l5, b+14, 0, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	G = D - 1
	if G != 0 {
		D = G
		k = k + 4
		goto y
	}
	goto b
h:
	if l4 == 0 {
		goto c
	}
	if 59999 < uint32(c) {
		goto c
	}
	goto i
j:
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(l5)+4)) = uint16(N)
	goto k
l:
	p = O
	goto m
n:
	Fn26629(m, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto b
o:
	h = 1
	goto p
q:
	if l4 != 0 {
		goto A
	}
	v = 8
B:
	T = *(*int32)(unsafe.Add(a, uint32(b+v)))
	if T != 0 {
		e = h
		goto d
	}
	if l3 == 0 {
		goto C
	}
	if l4 != 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U != 0 {
		goto E
	}
	w = d
F:
	e = w
d:
	f = e + 1
	goto r
A:
	v = 4
	goto B
C:
	e = d
	goto d
D:
	e = d
	goto d
E:
	w = 1
	goto F
t:
	z = y - 1
	if z != 0 {
		y = z
		i = i + 4
		goto s
	}
	j = x
	goto e
u:
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(l5)+4)) = uint16(X)
	goto v
w:
	C = Y
	goto x
z:
	aj = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aj)
	ak = Fn26628(m, l5, b+14, 0, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn25635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, W, X, Y, Z, aa, j, ab, z, ac, A, B, n, C int32
	var D, ad, o, E, F, ae, G, af, H, ag, k, I, b, ah, J, ai int32
	var p, aj, ak, al, am, an, q, ao, ap, g, r, s, K, L, N, O int32
	var P, t, u, v, Q, R, S, h, l, T, w, x, U, V, aq, i int32
	var d, y int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = -1
	if l1&-1024 == 55296 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(l1) <= 65535 {
		goto g
	}
	if uint32(l1) <= 1114111 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = ag - 1
c:
	I = 1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(W+k<<(uint(I)%32)))))
	if b == I {
		d = e
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if uint32(b) < uint32(ah) {
		goto i
	}
	if 64511 < uint32(b) {
		d = e
		goto a
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	if uint32(b) < uint32(ak) {
		d = e
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+36))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	q = al + (am+(b-an))&-2
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if uint32(ao) <= uint32(b) {
		g = q
		goto d
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	g = q + ap&31<<1 + 2
d:
	if 1114111 < uint32(l2) {
		d = e
		goto a
	}
	if uint32(l2) <= 13311 {
		goto j
	}
	R = l2 << 6 & 65472
	S = (int32(uint32(l2)>>9) + 13312) & 32766
	h = g
e:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(l) < uint32(S) {
		goto k
	}
	w = -1
	if S != l&32766 {
		i = w
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if uint32(x) < uint32(R) {
		goto l
	}
	if R != x&65472 {
		i = w
		goto b
	}
	U = h
	V = x << 16 & 4128768
m:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	i = V | aq
b:
	d = i >> 1
a:
	y = d
f:
	return y
g:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X+int32(uint32(l1)>>5)&134217726))))
	k = Y + l1&63
	goto c
h:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if Z <= l1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	if ab != 0 {
		goto o
	}
	z = 2040
p:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(j+l1>>14<<1+z))))
	A = int32(*(*int16)(unsafe.Add(a, uint32(j+int32(uint32(l1)>>8)&62+ac<<1))))
	B = A & 65535
	n = int32(uint32(l1) >> 4)
	C = n & 31
	if 0 <= A {
		goto q
	}
	o = 1
	E = 2
	F = j + B&32767<<(uint(o)%32) + n&24<<(uint(o)%32) + int32(uint32(C)>>(uint(E)%32))&6
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	G = n & 7 << (uint(o) % 32)
	af = int32(*(*uint16)(unsafe.Add(a, uint32(F+G)+2)))
	H = ae<<(uint(G+E)%32)&196608 | af
r:
	k = H + l1&15
	goto c
n:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = aa - 2
	goto c
o:
	z = 128
	goto p
q:
	D = 1
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(j+C<<(uint(D)%32)+B<<(uint(D)%32)))))
	H = ad
	goto r
i:
	if b == 2 {
		goto s
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if J == b {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = ai + b&65534
	if uint32(b) <= uint32(J) {
		g = p
		goto d
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	g = p + aj&31<<1 + 2
	goto d
s:
	if 20 < uint32(l2-4449) {
		d = e
		goto a
	}
	y = (l1*21+l2)*28 - 2639516
	goto f
t:
	if 26 < uint32(l2-4520) {
		d = e
		goto a
	}
	y = l1 + l2 - 4519
	goto f
j:
	r = l2 << 1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(s) < uint32(r) {
		goto u
	}
	u = s
	v = g
v:
	if r != u&32766 {
		i = -1
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	if u&1 == 0 {
		i = Q
		goto b
	}
	U = v
	V = Q << 16
	goto m
u:
	K = s
	L = g
w:
	N = 1
	O = L + K&N<<(uint(N)%32)
	P = O + 4
	t = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if uint32(t) < uint32(r) {
		K = t
		L = P
		goto w
	}
	u = t
	v = P
	goto v
k:
	T = 1
	h = h + l&T<<(uint(T)%32) + 4
	goto e
l:
	if base.I32_extend16_s(l) < 0 {
		i = w
		goto b
	}
	h = h + 6
	goto e
}
func Fn25838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, b, aj, C, ak, al, am, an, ao, r, ap, D, j, E, aq, s int32
	var k, t, F, G, H, e, ar, I, l, as, u, v, J, K, w, L int32
	var x, N, O, P, Q, R, f, S, at, au, av, T, aw, y, z, ax int32
	var A, c, U, g, B, V, ay, az, aA, h, W, aB, X, Y, aC, n int32
	var Z, d, aD, aE, aF, aG, aH, aa, ab, aI, aJ, o, ac, aK, aL, aM int32
	var aN, aO, ad, aP, aQ, aR, i, aS, ae, aT, p, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, af, ag, a2, q, ah, a3, a4, a5, a6 int32
	var a7, a8, a9 int64
	_ = aN
	ai = m.G0
	b = ai - 16
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	C = Fn26376(m, aj, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if C != 0 {
		goto i
	}
	if l3 != 0 {
		h = l3
		goto e
	}
	r = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if D < r {
		goto j
	}
	j = D >> 5
k:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if E&1 != 0 {
		f = 255
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = base.I32_extend16_s(E)
	if s < 0 {
		goto l
	}
	k = s >> 5
m:
	if r < k {
		goto n
	}
	t = k
o:
	F = k - t
	if j < F {
		goto p
	}
	G = F
q:
	H = 0
	if H <= j {
		goto r
	}
	e = H
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = 24039374
	l = Fn26892(m, 24039374)
	a = m.M
	as = base.B2i32(e < l)
	u = base.B2i32(l < e) - as
	if e < l {
		goto t
	}
	v = l
u:
	if v <= 0 {
		f = u
		goto c
	}
	if s&2 != 0 {
		goto v
	}
	J = ar
w:
	K = t<<1 + J
	if K == I {
		f = u
		goto c
	}
	w = K
	L = v + 1
	x = I
x:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if N == O {
		goto y
	}
	f = int32(uint32(N-O)>>15) | 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24039374
	if base.I32_extend8_s(f) == 0 {
		goto z
	}
	T = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if y < T {
		goto A
	}
	z = y >> 5
B:
	if uint32(z) <= uint32(T) {
		g = 65535
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y&2 != 0 {
		goto C
	}
	A = ax
D:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(A+0))))
	if c&63488 != 55296 {
		g = c
		goto d
	}
	if c&1024 == 0 {
		goto E
	}
	g = c
d:
	B = g
F:
	V = Fn25405(m, 152)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if V == 0 {
		goto f
	}
	az = Fn26529(m, V, B, B)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	h = az
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	W = Fn25405(m, 120)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if W != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 0 < aI {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ
	o = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if o == 0 {
		goto g
	}
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+40)) = uint16(ac)
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(ac)
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(o))) = a8
g:
	aK = Fn26540(m, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn24872(m, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
i:
	if l3 != 0 {
		goto I
	}
J:
	ao = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ao
	goto b
I:
	al = Fn26540(m, l3)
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
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = d
	aN = Fn26653(m, d+24, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ad)+116))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	Fn27004(m, aP, d, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	i = Fn25405(m, 8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ae = Fn25405(m, 64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ae != 0 {
		goto L
	}
h:
	Fn25407(m, i)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn26540(m, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn24872(m, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 0 < a2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 7
	q = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if q == 0 {
		goto b
	}
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(q)+40)) = uint16(ah)
	*(*uint16)(unsafe.Add(a, uint32(q)+8)) = uint16(ah)
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(q))) = a9
	goto b
G:
	d = Fn25825(m, W, 1, b+12)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aE <= 0 {
		goto K
	}
	aF = Fn25826(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn24872(m, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto H
f:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 0 < aC {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 7
	n = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if n == 0 {
		goto b
	}
	Z = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+40)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(Z)
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(n))) = a7
	goto b
j:
	j = ap
	goto k
l:
	k = aq
	goto m
n:
	t = r
	goto o
p:
	G = j
	goto q
r:
	e = G
	goto s
t:
	v = e
	goto u
v:
	J = l1 + 6
	goto w
y:
	P = 2
	Q = 1
	R = L - Q
	if Q < R {
		w = w + P
		L = R
		x = x + P
		goto x
	}
	f = u
	goto c
z:
	S = Fn25405(m, 152)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if S == 0 {
		goto f
	}
	au = Fn26529(m, S, 0, 1114111)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = au
	goto e
A:
	z = aw
	goto B
C:
	A = l1 + 6
	goto D
E:
	if 1 == z {
		g = c
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	if U&64512 != 56320 {
		g = c
		goto d
	}
	B = c<<10 + U - 56613888
	goto F
M:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	Fn26378(m, a3, p, i, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
L:
	p = Fn26640(m, ae, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if i != 0 {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m.T0[aW].(func(*base.Module, int32))(m, p)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn26165(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bH, v, bI, b, c, aG, aH, aI, bJ, k, bK, r, bL, aJ, bM, bN int32
	var O, w, aK, P, aL, aM, aN, aO, aP, aQ, Q, aR, d, aS, l, aT int32
	var aU, aV, aW, bO, s, aX, aY, aZ, bP, a0, a1, bQ, bR, bS, bT, a2 int32
	var bU, bV, bW, x, y, a3, z, R, a4, o, S, T, U, V, bX, W int32
	var X, A, Y, Z, aa, ab, ac, bY, ad, ae, af, B, ag, ah, ai, aj int32
	var ak, t, C, j, a5, a6, al, a7, am, bZ, an, a8, a9, ba, bb, bc int32
	var bd, e, be, f, b0, bf, b1, bg, b2, bh, b3, bi, b4, bj, b5, bk int32
	var b6, bl, b7, D, bm, p, bn, E, ao, bo, n, F, ap, aq, ar, b8 int32
	var as, at, G, au, av, aw, ax, ay, b9, az, aA, aB, H, aC, I, J int32
	var K, L, q, u, g, bp, bq, aD, br, aE, ca, aF, bs, bt, bu, bv int32
	var bw, bx, h, by, i, cb, bz, cc, bA, cd, bB, ce, bC, cf, bD, cg int32
	var bE, ch, bF, ci, N, bG int32
	bH = m.G0
	v = bH - 16
	m.G0 = v
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bI {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = int32(*(*int8)(unsafe.Add(a, uint32(b)+61)))
	if c == 0 {
		goto a
	}
	if c < 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(bT)+52))
	if a2 != 0 {
		goto p
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if bV == 0 {
		goto g
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+112)))
	if 255 < uint32(bW) {
		goto g
	}
	x = b + 66
	y = 1
	a3 = l0 + 16
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = l0 + 24
	a4 = 0
	o = *(*int32)(unsafe.Add(a, uint32(a3)))
	if R == a4 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		goto h
	}
	if uint32(o) < uint32(z) {
		goto q
	}
	ah = x
	ai = o
	aj = y
	ak = S
i:
	*(*int32)(unsafe.Add(a, uint32(R))) = ak
	t = ah
	C = ai
	j = aj
c:
	*(*int32)(unsafe.Add(a, uint32(a3))) = C
	if 0 < j {
		goto r
	}
a:
	m.G0 = v + 16
	return
o:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aG
	aH = v + 12
	aI = aG - c<<1
	bJ = m.G0
	k = bJ - 16
	m.G0 = k
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bK {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = l0 + 16
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn26132(m, bL, aJ, bM, aH, aI, 0, l1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if w == r {
		goto j
	}
	aK = (w - r) & 7
	if aK == 0 {
		goto s
	}
	P = O
	aL = r
	aM = aK
t:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	aN = 1
	aO = aL + aN
	aP = P + 4
	aQ = aM - aN
	if aQ != 0 {
		P = aP
		aL = aO
		aM = aQ
		goto t
	}
	Q = aP
	aR = aO
u:
	if uint32(r-w) <= 4294967288 {
		goto v
	}
	aW = Q
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aW
j:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bO != 15 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(s)+63)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s + aX + 76
	if 31 < aX {
		goto k
	}
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+63)) = uint8(aY)
	aZ = s + 108
	Fn26132(m, s, k+12, aZ, aH, aI, aY, k+8)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bQ = a1 - a0 - 76
	*(*uint8)(unsafe.Add(a, uint32(a0)+63)) = uint8(bQ)
	if uint32(aZ) <= uint32(a1) {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bR != 15 {
		goto d
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
d:
	m.G0 = k + 16
	goto a
e:
	return
s:
	Q = O
	aR = r
	goto u
v:
	d = Q
	aS = aR
x:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d+28))) = l
	*(*int32)(unsafe.Add(a, uint32(d+24))) = l
	*(*int32)(unsafe.Add(a, uint32(d+20))) = l
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l
	*(*int32)(unsafe.Add(a, uint32(d+12))) = l
	aT = 8
	*(*int32)(unsafe.Add(a, uint32(d+aT))) = l
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l
	aU = d + 32
	aV = aS + aT
	if aV != w {
		d = aU
		aS = aV
		goto x
	}
	aW = aU
	goto w
p:
	m.T0[a2].(func(*base.Module, int32, int32, int32))(m, l0, 0, l1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto e
	}
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = l0 + 16
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = l0 + 24
	bo = 0
	n = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ao == bo {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(ao)))
	if F == 0 {
		goto l
	}
	if c <= 0 {
		goto y
	}
	if uint32(n) < uint32(E) {
		goto z
	}
	I = p
	J = n
	K = c
	L = F
f:
	*(*int32)(unsafe.Add(a, uint32(ao))) = L
	q = I
	u = J
	g = K
b:
	*(*int32)(unsafe.Add(a, uint32(bn))) = u
	if 0 < g {
		goto A
	}
B:
	goto a
q:
	Z = x
	aa = y
	ab = o
	ac = S
C:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(ac))) = a4
	ad = 1
	ae = aa - ad
	af = ac + 4
	B = ab + ad
	ag = Z + ad
	if uint32(aa) < 2 {
		ah = ag
		ai = B
		aj = ae
		ak = af
		goto i
	}
	if uint32(B) < uint32(z) {
		Z = ag
		aa = ae
		ab = B
		ac = af
		goto C
	}
	ah = ag
	ai = B
	aj = ae
	ak = af
	goto i
h:
	if uint32(z) <= uint32(o) {
		goto D
	}
	T = x
	U = y
	V = o
E:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bX)
	W = 1
	X = U - W
	A = V + W
	Y = T + W
	if uint32(U) < 2 {
		t = Y
		C = A
		j = X
		goto c
	}
	if uint32(A) < uint32(z) {
		T = Y
		U = X
		V = A
		goto E
	}
	t = Y
	C = A
	j = X
	goto c
D:
	t = x
	C = o
	j = y
	goto c
r:
	if b == 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(j)
	a5 = b + 76
	a6 = j & 7
	if a6 == 0 {
		goto F
	}
	al = t
	a7 = a6
	am = a5
G:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bZ)
	an = 1
	a8 = am + an
	a9 = al + an
	ba = a7 - an
	if ba != 0 {
		al = a9
		a7 = ba
		am = a8
		goto G
	}
	bb = a9
	bc = a8
	bd = j & -8
H:
	if uint32(j) < 8 {
		goto m
	}
	e = bb
	be = bd + 8
	f = bc
I:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b0)
	bf = 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+bf))))
	*(*uint8)(unsafe.Add(a, uint32(f+bf))) = uint8(b1)
	bg = 2
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+bg))))
	*(*uint8)(unsafe.Add(a, uint32(f+bg))) = uint8(b2)
	bh = 3
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+bh))))
	*(*uint8)(unsafe.Add(a, uint32(f+bh))) = uint8(b3)
	bi = 4
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+bi))))
	*(*uint8)(unsafe.Add(a, uint32(f+bi))) = uint8(b4)
	bj = 5
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+bj))))
	*(*uint8)(unsafe.Add(a, uint32(f+bj))) = uint8(b5)
	bk = 6
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+bk))))
	*(*uint8)(unsafe.Add(a, uint32(f+bk))) = uint8(b6)
	bl = 7
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+bl))))
	*(*uint8)(unsafe.Add(a, uint32(f+bl))) = uint8(b7)
	D = 8
	bm = be - D
	if D < bm {
		e = e + D
		be = bm
		f = f + D
		goto I
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto a
F:
	bb = t
	bc = a5
	bd = j
	goto H
z:
	av = p
	aw = c
	ax = n
	ay = F
J:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(ay))) = bo
	az = 1
	aA = aw - az
	aB = ay + 4
	H = ax + az
	aC = av + az
	if uint32(aw) < 2 {
		I = aC
		J = H
		K = aA
		L = aB
		goto f
	}
	if uint32(H) < uint32(E) {
		av = aC
		aw = aA
		ax = H
		ay = aB
		goto J
	}
	I = aC
	J = H
	K = aA
	L = aB
	goto f
l:
	if c <= 0 {
		goto K
	}
	if uint32(E) <= uint32(n) {
		goto L
	}
	ap = p
	aq = c
	ar = n
M:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(b8)
	as = 1
	at = aq - as
	G = ar + as
	au = ap + as
	if uint32(aq) < 2 {
		q = au
		u = G
		g = at
		goto b
	}
	if uint32(G) < uint32(E) {
		ap = au
		aq = at
		ar = G
		goto M
	}
	q = au
	u = G
	g = at
	goto b
y:
	I = p
	J = n
	K = c
	L = F
	goto f
K:
	q = p
	u = n
	g = c
	goto b
L:
	q = p
	u = n
	g = c
	goto b
A:
	if b == 0 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(g)
	bp = b + 76
	bq = g & 7
	if bq == 0 {
		goto N
	}
	aD = q
	br = bq
	aE = bp
O:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(ca)
	aF = 1
	bs = aE + aF
	bt = aD + aF
	bu = br - aF
	if bu != 0 {
		aD = bt
		br = bu
		aE = bs
		goto O
	}
	bv = bt
	bw = bs
	bx = g & -8
P:
	if uint32(g) < 8 {
		goto n
	}
	h = bv
	by = bx + 8
	i = bw
Q:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cb)
	bz = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(h+bz))))
	*(*uint8)(unsafe.Add(a, uint32(i+bz))) = uint8(cc)
	bA = 2
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(h+bA))))
	*(*uint8)(unsafe.Add(a, uint32(i+bA))) = uint8(cd)
	bB = 3
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h+bB))))
	*(*uint8)(unsafe.Add(a, uint32(i+bB))) = uint8(ce)
	bC = 4
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(h+bC))))
	*(*uint8)(unsafe.Add(a, uint32(i+bC))) = uint8(cf)
	bD = 5
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(h+bD))))
	*(*uint8)(unsafe.Add(a, uint32(i+bD))) = uint8(cg)
	bE = 6
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(h+bE))))
	*(*uint8)(unsafe.Add(a, uint32(i+bE))) = uint8(ch)
	bF = 7
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(h+bF))))
	*(*uint8)(unsafe.Add(a, uint32(i+bF))) = uint8(ci)
	N = 8
	bG = by - N
	if N < bG {
		h = h + N
		by = bG
		i = i + N
		goto Q
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto B
N:
	bv = q
	bw = bp
	bx = g
	goto P
}
func Fn26933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, E, n, b, F, G, r, H, s, t, o, I, f, g, J, K int32
	var L, u, v, N, c, h, O, P, Q, w, x, R, d, i, S, T int32
	var U, y, z, V, e, j, W, X, Y, A, B, Z, k, l, aa, ab int32
	var ac, C, D, ad, p int32
	q = 0
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q < E {
		p = q
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b = Fn26926(m, l0, n, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < G {
		p = b
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s < t {
		goto n
	}
	o = t
o:
	if o != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	if n <= 0 {
		goto b
	}
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	base.MemoryCopy(m, r, I, n)
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(f) < uint32(g) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(g+J) <= uint32(f) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u = K
	v = g
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + (f - v)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	c = N
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(h) < uint32(c) {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(c+O) <= uint32(h) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = P
	x = c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w + (h - x)
	R = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	d = R
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(i) < uint32(d) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(d+S) <= uint32(i) {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y = T
	z = d
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y + (i - z)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	e = V
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(j) < uint32(e) {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(e+W) <= uint32(j) {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A = X
	B = e
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A + (j - B)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	k = Z
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(l) < uint32(k) {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(k+aa) <= uint32(l) {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C = k
	D = ab
v:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + (l - C)
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad & -33
	p = b
a:
	return p
m:
	return 0
n:
	o = s
	goto o
p:
	base.MemoryCopy(m, b, l1, o)
	goto q
c:
	if uint32(f) < uint32(l1) {
		c = g
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l1+L) <= uint32(f) {
		c = g
		goto d
	}
	u = b
	v = l1
	goto r
e:
	if uint32(h) < uint32(l1) {
		d = c
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l1+Q) <= uint32(h) {
		d = c
		goto f
	}
	w = b
	x = l1
	goto s
g:
	if uint32(i) < uint32(l1) {
		e = d
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l1+U) <= uint32(i) {
		e = d
		goto h
	}
	y = b
	z = l1
	goto t
i:
	if uint32(j) < uint32(l1) {
		k = e
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l1+Y) <= uint32(j) {
		k = e
		goto j
	}
	A = b
	B = l1
	goto u
k:
	if uint32(l) < uint32(l1) {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l1+ac) <= uint32(l) {
		goto l
	}
	C = l1
	D = b
	goto v
}
func Fn27179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, C, D, E, F, G, d, p, q, H, I, r, J, s, K int32
	var L, t, N, u, f, O, v, g, e, P, Q, R, S, T, U, V int32
	var W, X, w, x, h, i, Y, Z, y, aa, j, k, l, n, ab, ac int32
	var ad, ae, af, c, ag, ah, ai, z, aj, ak, A, al, am, an, o int32
	_, _, _, _, _ = R, W, Y, Z, am
	B = m.G0
	b = B - 1424
	m.G0 = b
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+478)))
	if C != 0 {
		goto j
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+141)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+476)))
	if E != 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+477)))
	if F != 0 {
		goto c
	}
	G = m.G0
	d = G - 256
	m.G0 = d
	p = 128
	base.MemoryFill(m, d+p, int32(0), p)
	q = d + 129
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	I = H | 16
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(I)
	r = Fn12084(m, 0, d+128, b+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = r
	s = -1
	if r != 0 {
		f = s
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	if int32(uint32(K)>>4)&1 != 0 {
		goto k
	}
	u = 0
l:
	*(*uint8)(unsafe.Add(a, uint32(b+140))) = uint8(u)
	f = 0
d:
	m.G0 = d + 256
	if 0 <= f {
		goto c
	}
	o = -1
e:
	m.G0 = b + 1424
	return o
j:
	o = l2
	goto e
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	v = 0
	g = Fn12016(m, O, l1, l2, v)
	a = m.M
	if v <= g {
		l = g
		n = 0
		goto f
	}
	e = *(*int32)(unsafe.Add(a, _consts[30]))
	switch e - 6 {
	case 0, 21:
		l = g
		n = e
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		goto g
	case 9:
		goto m
	default:
	}
	if e != 64 {
		goto g
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+141)) = uint8(P)
m:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+478)) = uint8(Q)
	R = Fn27314(m, b+400, 1024, 9215811, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
n:
	w = b + 400
	x = 9355080
	h = 1024
	i = Fn27249(m, w, h)
	a = m.M
	if i == h {
		goto o
	}
	Z = Fn27954(m, w+i, x, h-i)
	a = m.M
p:
	y = b + 400
	aa = Fn27955(m, y)
	a = m.M
	j = aa + 1
	k = Fn27977(m, j)
	a = m.M
	if k == 0 {
		goto h
	}
	if j == 0 {
		goto h
	}
	base.MemoryCopy(m, k, y, j)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = k
	l = l2
	n = e
f:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+476)))
	if ab != 0 {
		goto i
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+477)))
	if ac != 0 {
		goto i
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+141)))
	af = m.G0
	c = af - 272
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, _consts[30]))
	if ad != 0 {
		goto b
	}
	if ae == 0 {
		goto b
	}
	ah = Fn12085(m, c+140)
	a = m.M
	if ah != 0 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+141))))
	if int32(uint32(ai)>>4)&1 == 0 {
		goto b
	}
	base.MemoryFill(m, c+12, int32(0), int32(128))
	z = c + 13
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ak = aj | 16
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ak)
	A = Fn12086(m, c+12, -1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if A < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+268))) = A
b:
	am = Fn12084(m, 2, b+12, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = ag
	m.G0 = c + 272
i:
	*(*int32)(unsafe.Add(a, _consts[30])) = n
	o = l
	goto e
a:
	return 0
k:
	L = Fn12085(m, d)
	a = m.M
	if L != 0 {
		f = s
		goto d
	}
	t = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d+t))))
	u = base.B2i32(int32(uint32(N)>>4)&t != 0)
	goto l
g:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+478)) = uint8(T)
	U = Fn27317(m, e, b+144, 256)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	W = Fn27314(m, b+400, 1024, 8571673, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	Y = Fn27955(m, x)
	a = m.M
	goto p
	goto b
}
func Fn27341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, i, j, c, f, d, s, g, e, k, h, t, u, l int32
	var v, w, n, x, o, p, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	q = m.G0
	b = q - 176
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 4
	P = *(*int64)(unsafe.Add(a, uint32(l1+i)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = P
	j = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = b
	f = j
	d = i
	for {
		if d&3 != 0 {
			n = f
		} else {
			s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>2))+uint32(_consts[378]))))
			g = 24
			e = base.I32_rotl(f, g)
			k = 8
			h = 255
			t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(k)%32))&h)+uint32(_consts[379]))))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(e&h)+uint32(_consts[379]))))
			l = 16
			v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(l)%32))&h)+uint32(_consts[379]))))
			w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(g)%32)))+uint32(_consts[379]))))
			n = s ^ (t<<(uint(k)%32) | u | v<<(uint(l)%32) | w<<(uint(g)%32))
		}
		x = *(*int32)(unsafe.Add(a, uint32(c)))
		o = n ^ x
		*(*int32)(unsafe.Add(a, uint32(c+16))) = o
		p = d + 1
		if p != 44 {
			c = c + 4
			f = o
			d = p
			continue
		}
		break
		break
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	Q = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0+4))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0+28))) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0+36))) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0+52))) = W
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0 - -64))) = A
	X = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0+68))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0+76))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0+84))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0+100))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0+108))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0+116))) = ad
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l0+124))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0+132))) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0+136))) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0+140))) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0+144))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0+148))) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0+152))) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l0+156))) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0+160))) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = N
	O = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(l0+172))) = O
	m.G0 = b + 176
	return
}
func Fn27491(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32) int32 {
	a := m.M
	var c, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, aT, t, ae int64
	var cp, b, af, ag, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var u, ah, ai, v, aj, ak, a6, w, a7, a8, a9, ba, x, bb, bc, bd int32
	var be, d, y, e, al, f, bf, z, am, bg, g, an, A, B, C, ao int32
	var D, ap, bh, aq, bi, ar, E, F, as, bj, bk, at, G, H, au, bl int32
	var av, I, J, aw, bm, bn, p, bo, ax, bp, cq, bq, cr, cs, ay, ct int32
	var cu, cv, br, cw, bs, cx, l, bt, cy, bu, cz, bv, cA, bw, cB, bx int32
	var cC, by, cD, cE, bz, bA, bB, az, aA, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, K, aB, aC, L, aD, aE, bP, N, bQ, bR int32
	var bS, bT, O, bU, bV, bW, bX, h, P, i, aF, j, bY, Q, aG, bZ int32
	var k, aH, R, S, T, aI, U, aJ, b0, aK, b1, aL, V, W, aM, b2 int32
	var b3, aN, X, Y, aO, b4, aP, Z, aa, aQ, b5, b6, b7, q, b8, b9 int32
	var cF, ca, cG, cH, aR, cI, cJ, cK, aS, ab, cL, cM, cN, cO, r, n int32
	var cP, ac, cQ, cR, cS, cb, cT, s, o, cU, ad, cV, cW, cX, cc int32
	c = l4
	cp = m.G0
	b = cp - 112
	m.G0 = b
	if l2 != 0 {
		goto b
	}
c:
	m.G0 = b + 112
	return 0
b:
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l5)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ch
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(c)
	ci = int64(uint64(c) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(ci)
	cj = int64(uint64(c) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(b)+110)) = uint8(cj)
	ck = int64(uint64(c) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(b)+109)) = uint8(ck)
	cl = int64(uint64(c) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(cl)
	cm = int64(uint64(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(cm)
	cn = int64(uint64(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(cn)
	co = int64(uint64(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(co)
	if 64 <= uint64(l2) {
		goto d
	}
	az = l0
	aA = l1
	ae = l2
e:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bH = *(*int32)(unsafe.Add(a, uint32(b+96)))
	bI = *(*int32)(unsafe.Add(a, uint32(b+100)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b+104)))
	bK = *(*int32)(unsafe.Add(a, uint32(b+108)))
	bL = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bN = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bO = *(*int32)(unsafe.Add(a, uint32(b+20)))
	K = 2036477234
	aB = bO
	aC = bL
	L = 1634760805
	aD = bD
	aE = bH
	bP = bI
	N = 1797285236
	bQ = bE
	bR = bF
	bS = bG
	bT = bJ
	O = 857760878
	bU = bN
	bV = bK
	bW = bM
	bX = bC
f:
	h = 7
	P = base.I32_rotl(aB+L, h) ^ bS
	i = 9
	aF = base.I32_rotl(P+L, i) ^ bT
	j = 13
	bY = base.I32_rotl(aF+P, j) ^ aB
	Q = bR ^ base.I32_rotl(aC+N, h)
	aG = base.I32_rotl(Q+N, i) ^ bP
	bZ = base.I32_rotl(aG+Q, j) ^ aC
	k = 18
	aH = base.I32_rotl(bZ+aG, k) ^ N
	R = base.I32_rotl(K+aE, h) ^ bW
	S = bY ^ base.I32_rotl(aH+R, h)
	T = base.I32_rotl(aD+O, h) ^ bV
	aI = base.I32_rotl(T+O, i) ^ bU
	U = base.I32_rotl(S+aH, i) ^ aI
	aJ = base.I32_rotl(U+S, j) ^ R
	b0 = base.I32_rotl(aJ+U, k) ^ aH
	aK = base.I32_rotl(K+R, i) ^ bQ
	b1 = base.I32_rotl(R+aK, j) ^ aE
	aL = base.I32_rotl(b1+aK, k) ^ K
	V = base.I32_rotl(aL+T, h) ^ bZ
	W = base.I32_rotl(V+aL, i) ^ aF
	aM = base.I32_rotl(W+V, j) ^ T
	b2 = base.I32_rotl(aM+W, k) ^ aL
	b3 = base.I32_rotl(T+aI, j) ^ aD
	aN = base.I32_rotl(aI+b3, k) ^ O
	X = base.I32_rotl(aN+P, h) ^ b1
	Y = aG ^ base.I32_rotl(X+aN, i)
	aO = base.I32_rotl(Y+X, j) ^ P
	b4 = base.I32_rotl(aO+Y, k) ^ aN
	aP = base.I32_rotl(aF+bY, k) ^ L
	Z = base.I32_rotl(aP+Q, h) ^ b3
	aa = base.I32_rotl(Z+aP, i) ^ aK
	aQ = base.I32_rotl(aa+Z, j) ^ Q
	b5 = base.I32_rotl(aQ+aa, k) ^ aP
	b6 = bX + 2
	if uint32(b6) < 20 {
		K = b2
		aB = S
		aC = V
		L = b5
		aD = Z
		aE = X
		bP = Y
		N = b0
		bQ = aa
		bR = aQ
		bS = aO
		bT = W
		O = b4
		bU = U
		bV = aM
		bW = aJ
		bX = b6
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+92))) = b0 + 1797285236
	*(*int32)(unsafe.Add(a, uint32(b+88))) = aJ + bM
	*(*int32)(unsafe.Add(a, uint32(b+84))) = U + bN
	*(*int32)(unsafe.Add(a, uint32(b+80))) = S + bO
	*(*int32)(unsafe.Add(a, uint32(b+76))) = V + bL
	*(*int32)(unsafe.Add(a, uint32(b+72))) = b2 + 2036477234
	*(*int32)(unsafe.Add(a, uint32(b+68))) = aM + bK
	*(*int32)(unsafe.Add(a, uint32(b+64))) = W + bJ
	*(*int32)(unsafe.Add(a, uint32(b+60))) = Y + bI
	*(*int32)(unsafe.Add(a, uint32(b+56))) = X + bH
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b4 + 857760878
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aO + bG
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aQ + bF
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aa + bE
	*(*int32)(unsafe.Add(a, uint32(b+36))) = Z + bD
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b5 + 1634760805
	if ae != 1 {
		goto g
	}
	ab = bC
h:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b+32+ab))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aA+ab))))
	cN = cL ^ cM
	*(*uint8)(unsafe.Add(a, uint32(az+ab))) = uint8(cN)
a:
	cO = m.G0
	r = cO - 16
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b + 32
	n = 0
i:
	cP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(cP+n))) = uint8(ac)
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(cQ+n+1))) = uint8(ac)
	cR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(cR+n+2))) = uint8(ac)
	cS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(cS+n+3))) = uint8(ac)
	cb = n + 4
	if 64 != cb {
		n = cb
		goto i
	}
	cT = m.G0
	s = cT - 16
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	o = 0
j:
	cU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(cU+o))) = uint8(ad)
	cV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cV+o+1))) = uint8(ad)
	cW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cW+o+2))) = uint8(ad)
	cX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cX+o+3))) = uint8(ad)
	cc = o + 4
	if 32 != cc {
		o = cc
		goto j
	}
	goto c
d:
	af = l0
	ag = l1
	aT = l2
k:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+96)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+100)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b+104)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+108)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	u = 2036477234
	ah = a5
	ai = a2
	v = 1634760805
	aj = aU
	ak = aY
	a6 = aZ
	w = 1797285236
	a7 = aV
	a8 = aW
	a9 = aX
	ba = a0
	x = 857760878
	bb = a4
	bc = a1
	bd = a3
	be = 0
l:
	d = 7
	y = base.I32_rotl(ah+v, d) ^ a9
	e = 9
	al = base.I32_rotl(y+v, e) ^ ba
	f = 13
	bf = base.I32_rotl(al+y, f) ^ ah
	z = a8 ^ base.I32_rotl(ai+w, d)
	am = base.I32_rotl(z+w, e) ^ a6
	bg = base.I32_rotl(am+z, f) ^ ai
	g = 18
	an = base.I32_rotl(bg+am, g) ^ w
	A = base.I32_rotl(u+ak, d) ^ bd
	B = bf ^ base.I32_rotl(an+A, d)
	C = base.I32_rotl(aj+x, d) ^ bc
	ao = base.I32_rotl(C+x, e) ^ bb
	D = base.I32_rotl(B+an, e) ^ ao
	ap = base.I32_rotl(D+B, f) ^ A
	bh = base.I32_rotl(ap+D, g) ^ an
	aq = base.I32_rotl(u+A, e) ^ a7
	bi = base.I32_rotl(A+aq, f) ^ ak
	ar = base.I32_rotl(bi+aq, g) ^ u
	E = base.I32_rotl(ar+C, d) ^ bg
	F = base.I32_rotl(E+ar, e) ^ al
	as = base.I32_rotl(F+E, f) ^ C
	bj = base.I32_rotl(as+F, g) ^ ar
	bk = base.I32_rotl(C+ao, f) ^ aj
	at = base.I32_rotl(ao+bk, g) ^ x
	G = base.I32_rotl(at+y, d) ^ bi
	H = am ^ base.I32_rotl(G+at, e)
	au = base.I32_rotl(H+G, f) ^ y
	bl = base.I32_rotl(au+H, g) ^ at
	av = base.I32_rotl(al+bf, g) ^ v
	I = base.I32_rotl(av+z, d) ^ bk
	J = base.I32_rotl(I+av, e) ^ aq
	aw = base.I32_rotl(J+I, f) ^ z
	bm = base.I32_rotl(aw+J, g) ^ av
	bn = be + 2
	if uint32(bn) < 20 {
		u = bj
		ah = B
		ai = E
		v = bm
		aj = I
		ak = G
		a6 = H
		w = bh
		a7 = J
		a8 = aw
		a9 = au
		ba = F
		x = bl
		bb = D
		bc = as
		bd = ap
		be = bn
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+92))) = bh + 1797285236
	*(*int32)(unsafe.Add(a, uint32(b+88))) = ap + a3
	*(*int32)(unsafe.Add(a, uint32(b+84))) = D + a4
	*(*int32)(unsafe.Add(a, uint32(b+80))) = B + a5
	*(*int32)(unsafe.Add(a, uint32(b+76))) = E + a2
	*(*int32)(unsafe.Add(a, uint32(b+72))) = bj + 2036477234
	*(*int32)(unsafe.Add(a, uint32(b+68))) = as + a1
	*(*int32)(unsafe.Add(a, uint32(b+64))) = F + a0
	*(*int32)(unsafe.Add(a, uint32(b+60))) = H + aZ
	*(*int32)(unsafe.Add(a, uint32(b+56))) = G + aY
	*(*int32)(unsafe.Add(a, uint32(b+52))) = bl + 857760878
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au + aX
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aw + aW
	*(*int32)(unsafe.Add(a, uint32(b+40))) = J + aV
	*(*int32)(unsafe.Add(a, uint32(b+36))) = I + aU
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bm + 1634760805
	p = -64
m:
	bo = af + p
	ax = -64
	bp = b + 32 + p
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bp-ax))))
	bq = ag + p
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bq-ax))))
	cs = cq ^ cr
	*(*uint8)(unsafe.Add(a, uint32(bo-ax))) = uint8(cs)
	ay = 65
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bp+ay))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bq+ay))))
	cv = ct ^ cu
	*(*uint8)(unsafe.Add(a, uint32(bo+ay))) = uint8(cv)
	br = p + 2
	if br != 0 {
		p = br
		goto m
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	bs = cw + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bs)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	l = 8
	bt = cx + int32(uint32(bs)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(bt)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+106)))
	bu = cy + int32(uint32(bt)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(bu)
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	bv = cz + int32(uint32(bu)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(bv)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	bw = cA + int32(uint32(bv)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(bw)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+109)))
	bx = cB + int32(uint32(bw)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+109)) = uint8(bx)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+110)))
	by = cC + int32(uint32(bx)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+110)) = uint8(by)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	cE = cD + int32(uint32(by)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(cE)
	bz = -64
	bA = ag - bz
	bB = af - bz
	t = aT + -64
	if 63 < uint64(t) {
		af = bB
		ag = bA
		aT = t
		goto k
	}
	if t == 0 {
		goto a
	}
	az = bB
	aA = bA
	ae = t
	goto e
g:
	b7 = base.I32_wrap_i64(ae)
	q = 0
n:
	b8 = az + q
	b9 = b + 32 + q
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ca = aA + q
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	cH = cF ^ cG
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(cH)
	aR = 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b9+aR))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ca+aR))))
	cK = cI ^ cJ
	*(*uint8)(unsafe.Add(a, uint32(b8+aR))) = uint8(cK)
	aS = q + 2
	if b7&62 != aS {
		q = aS
		goto n
	}
	if b7&1 == 0 {
		goto a
	}
	ab = aS
	goto h
}
func Fn27671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aC, s, aD, x, aE, j, t, b, u, c, Q, k, y, aF, z int32
	var A, v, aG, aH, R, aI, l, g, h, S, T, U, d, e, i, V int32
	var W, X, Y, Z, aa, ab, n, ac, ad, B, w, ae, p, C, D, af int32
	var E, ag, aJ, ah, ai, aj, ak, aK, al, am, an, F, G, ao, ap, aq int32
	var aL, ar, as, at, H, q, I, J, au, o, aM, f, aN, aO, av, aw int32
	var aP, aQ, aR, K, ax, ay, az, aA, aB, L, r, N, aS, O, aT, aU int32
	_ = aF
	P = 0
	if l0 == P {
		goto l
	}
	if l2&64 != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aC == 0 {
		goto m
	}
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&128 != 0 {
		goto o
	}
	if ac != 4 {
		goto d
	}
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ad != 0 {
		N = ad
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = l0 + 16
	ae = 0
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if p != 0 {
		goto q
	}
	if w == 0 {
		L = P
		goto e
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	r = aB
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	if r != 0 {
		N = r
		goto g
	}
	return 0
d:
	if l1 != 0 {
		goto r
	}
s:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aU
f:
	return O
l:
	if l1 == 0 {
		O = 24456053
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return 24456053
m:
	s = 0
	if l0 == s {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aD == 0 {
		goto t
	}
i:
	goto n
t:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if x == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 0
	t = 1
	b = s
v:
	u = j + aE
	c = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 0 <= base.I32_extend8_s(c) {
		goto w
	}
	k = 1
	y = 0
	aF = base.B2i32(c&224 == 192)
	if c&224 == 192 {
		z = y
		A = k
		goto j
	}
	if c&240 == 224 {
		goto x
	}
	if c&248 != 240 {
		goto y
	}
	z = y
	A = 3
j:
	v = A + j
	if uint32(x) <= uint32(v) {
		goto z
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	if -64 <= aG {
		goto A
	}
	if c&224 == 192 {
		goto B
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	if -65 < aH {
		goto C
	}
	if z != 0 {
		goto D
	}
	R = 0
	aI = int32(*(*int8)(unsafe.Add(a, uint32(u)+3)))
	if -64 <= aI {
		d = R
		e = b
		i = k
		goto a
	}
	l = v
	g = R
	h = b
b:
	S = l + 1
	if uint32(S) < uint32(x) {
		j = S
		t = g
		b = h
		goto v
	}
	T = g
	U = h
E:
	d = T
	e = U
	i = 0
a:
	switch s {
	case 0:
		goto F
	case 1:
		goto G
	case 2, 3:
		goto H
	default:
		n = 4
	case 5:
		goto I
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	goto i
u:
	T = 1
	U = s
	goto E
w:
	if 31 < uint32(c) {
		l = j
		g = t
		h = b
		goto b
	}
	if int32(1)<<(uint(c)%32)&9728 != 0 {
		goto J
	}
	Q = 0
K:
	if Q != 0 {
		l = j
		g = t
		h = b
		goto b
	}
	l = j
	g = t
	h = 1
	goto b
J:
	Q = base.B2i32(uint32(c) <= 13)
	goto K
x:
	z = 1
	A = 2
	goto j
y:
	d = y
	e = b
	i = k
	goto a
z:
	d = 0
	e = b
	i = k
	goto a
A:
	d = 0
	e = b
	i = k
	goto a
B:
	l = v
	g = 0
	h = b
	goto b
C:
	d = 0
	e = b
	i = k
	goto a
D:
	l = v
	g = 0
	h = b
	goto b
I:
	n = 5
	goto c
F:
	Y = 1
	if (d^-1|e)&Y == 0 {
		n = Y
		goto c
	}
	Z = 4
	if d&e != 0 {
		goto L
	}
	aa = 3
M:
	if i != 0 {
		goto N
	}
	ab = aa
O:
	n = ab
	goto c
G:
	if e != 0 {
		goto P
	}
	W = 1
Q:
	if d != 0 {
		goto R
	}
	X = 5
S:
	n = X
	goto c
H:
	if i != 0 {
		goto T
	}
	V = 2
U:
	n = V
	goto c
T:
	V = 5
	goto U
P:
	W = 5
	goto Q
R:
	X = W
	goto S
L:
	aa = Z
	goto M
N:
	ab = Z
	goto O
o:
	if 2 <= uint32(ac-1) {
		goto p
	}
	goto d
g:
	if l1 == 0 {
		O = N
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aS
	O = N
	goto f
e:
	r = L
	goto h
q:
	C = 1
	if p != C {
		goto V
	}
	ao = ae
	ap = C
W:
	aq = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ao+B))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<(uint(aq)%32))+uint32(_consts[380]))))
	if uint32(ar) < 2048 {
		goto X
	}
	as = 3
Y:
	if uint32(ar) < 128 {
		goto Z
	}
	at = as
aa:
	H = at + ap
ab:
	q = Fn27977(m, H)
	a = m.M
	if q != 0 {
		goto ac
	}
	if l3 != 0 {
		goto ad
	}
ae:
	r = 0
	goto h
V:
	D = ae
	af = C
af:
	E = 1
	ag = D + B
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ag+E))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<(uint(E)%32))+uint32(_consts[380]))))
	if uint32(ah) < 2048 {
		goto ag
	}
	ai = 3
ah:
	if uint32(ah) < 128 {
		goto ai
	}
	aj = ai
aj:
	ak = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(ak)%32))+uint32(_consts[380]))))
	if uint32(al) < 2048 {
		goto ak
	}
	am = 3
al:
	if uint32(al) < 128 {
		goto am
	}
	an = am
an:
	F = aj + (an + af)
	G = D + 2
	if p&-2 != G {
		D = G
		af = F
		goto af
	}
	if p&1 == 0 {
		H = F
		goto ab
	}
	ao = G
	ap = F
	goto W
ag:
	ai = 2
	goto ah
ai:
	aj = E
	goto aj
ak:
	am = 2
	goto al
am:
	an = ak
	goto an
X:
	as = 2
	goto Y
Z:
	at = aq
	goto aa
ac:
	I = B
	J = 0
	au = p
ao:
	o = J + q
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[380]))))
	if uint32(f) <= 127 {
		goto ap
	}
	if uint32(f) <= 2047 {
		goto aq
	}
	av = 63
	aw = 128
	aP = f&av | aw
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(aP)
	aQ = int32(uint32(f)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aQ)
	aR = int32(uint32(f)>>6)&av | aw
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(aR)
	K = 3
k:
	ax = 1
	ay = au - ax
	if ay != 0 {
		I = I + ax
		J = K + J
		au = ay
		goto ao
	}
	az = H - 1
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(q+az))) = uint8(aA)
	if w == aA {
		L = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	L = q
	goto e
ap:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(f)
	K = 1
	goto k
aq:
	aN = f&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(aN)
	aO = int32(uint32(f)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aO)
	K = 2
	goto k
ad:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 14
	goto ae
r:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	goto s
}
